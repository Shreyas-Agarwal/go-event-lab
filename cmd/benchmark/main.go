package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"text/tabwriter"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/experiments/backpressure"
	"github.com/Shreyas-Agarwal/go-event-lab/experiments/batching"
	"github.com/Shreyas-Agarwal/go-event-lab/experiments/queuecapacity"
	"github.com/Shreyas-Agarwal/go-event-lab/experiments/workerpool"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/benchmark"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/logging"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/persistence"
)

func main() {
	expFlag := flag.String("experiment", "workerpool", "Experiment to run (workerpool, queuecapacity, backpressure, batching, all)")
	smokeFlag := flag.Bool("smoke", false, "Run in smoke mode (shorter durations and iterations)")
	pprofFlag := flag.Bool("pprof", false, "Enable pprof profiling server on localhost:6060")
	staticGenFlag := flag.Bool("static-generator", false, "Use static, zero-allocation generator (Experiment A)")
	noMetricsFlag := flag.Bool("no-metrics", false, "Disable metrics collection in benchmark harness (Experiment B)")
	noTimeFlag := flag.Bool("no-timestamps", false, "Disable timestamp generation in generator (Experiment C)")
	flag.Parse()

	// Initialize Logger
	logger := logging.New(logging.Config{
		Level:     slog.LevelInfo,
		Format:    "text",
		AddSource: false,
	})
	slog.SetDefault(logger)

	if *pprofFlag {
		go func() {
			logger.Info("Starting pprof profiling server on localhost:6060")
			if err := http.ListenAndServe("localhost:6060", nil); err != nil {
				logger.Error("pprof server failed to start", slog.Any("error", err))
			}
		}()
	}

	logger.Info("Starting go-event-lab benchmark runner", slog.String("experiment", *expFlag), slog.Bool("smoke", *smokeFlag))

	// Setup times
	duration := 10 * time.Second
	warmup := 5 * time.Second
	iterations := 3

	if *smokeFlag {
		duration = 2 * time.Second
		warmup = 1 * time.Second
		iterations = 1
	}

	ctx := context.Background()
	store := persistence.NewJSONStore("results/raw")
	exec := benchmark.NewDefaultExecutor()
	runner := benchmark.NewDefaultRunner(exec, store)

	// Determine suites to run
	var runs []runConfig
	switch *expFlag {
	case "workerpool":
		runs = append(runs, getWorkerPoolConfigs(duration, warmup, iterations, *smokeFlag)...)
	case "queuecapacity":
		runs = append(runs, getQueueCapacityConfigs(duration, warmup, iterations, *smokeFlag)...)
	case "backpressure":
		runs = append(runs, getBackpressureConfigs(duration, warmup, iterations, *smokeFlag)...)
	case "batching":
		runs = append(runs, getBatchingConfigs(duration, warmup, iterations, *smokeFlag)...)
	case "all":
		runs = append(runs, getWorkerPoolConfigs(duration, warmup, iterations, *smokeFlag)...)
		runs = append(runs, getQueueCapacityConfigs(duration, warmup, iterations, *smokeFlag)...)
		runs = append(runs, getBackpressureConfigs(duration, warmup, iterations, *smokeFlag)...)
		runs = append(runs, getBatchingConfigs(duration, warmup, iterations, *smokeFlag)...)
	default:
		logger.Error("Unknown experiment type", slog.String("experiment", *expFlag))
		os.Exit(1)
	}

	// Inject command-line verification flags into all run configurations
	for i := range runs {
		runs[i].cfg.UseStaticGenerator = *staticGenFlag
		runs[i].cfg.DisableMetrics = *noMetricsFlag
		runs[i].cfg.DisableTimestamps = *noTimeFlag
	}

	// Execute runs and print results
	var results []experiment.Result
	for _, run := range runs {
		runID := fmt.Sprintf("run_%d", time.Now().UnixNano())
		genType := "synthetic"
		if run.cfg.UseStaticGenerator {
			genType = "static"
		}
		// Structured logger following requirements
		runLogger := logging.ExperimentLogger(logger, logging.ExperimentAttrs{
			Name:          run.cfg.Name,
			RunID:         runID,
			Workers:       run.cfg.WorkerCount,
			QueueCapacity: run.cfg.QueueCapacity,
			BatchSize:     run.cfg.BatchSize,
			PayloadSize:   run.cfg.PayloadSize,
			Generator:     genType,
		})

		runLogger.Info("Running configuration")

		res, err := runner.Run(ctx, run.exp, run.cfg)
		if err != nil {
			runLogger.Error("Run failed", slog.Any("error", err))
			os.Exit(1)
		}

		runLogger.Info("Run complete",
			slog.Float64("throughput", res.Throughput),
			slog.Duration("p50_latency", res.P50Latency),
			slog.Duration("p95_latency", res.P95Latency),
			slog.Float64("cpu_utilization", res.CPUUtilization),
			slog.Uint64("peak_memory_mb", res.PeakMemoryBytes/(1024*1024)),
		)
		results = append(results, res)
	}

	// Print summary table
	printSummary(results)
}

type runConfig struct {
	exp experiment.Experiment
	cfg experiment.Config
}

func getWorkerPoolConfigs(d, w time.Duration, iter int, smoke bool) []runConfig {
	var runs []runConfig
	exp := workerpool.NewExperiment()
	workers := []int{1, 2, 4, 8, 16, 32, 64}
	if smoke {
		workers = []int{1, 4}
	}
	for _, wc := range workers {
		runs = append(runs, runConfig{
			exp: exp,
			cfg: experiment.Config{
				Name:          "worker-pool",
				Duration:      d,
				Warmup:        w,
				Iterations:    iter,
				ProducerRate:  0,
				WorkerCount:   wc,
				QueueCapacity: 10000,
				PayloadSize:   1024,
			},
		})
	}
	return runs
}

func getQueueCapacityConfigs(d, w time.Duration, iter int, smoke bool) []runConfig {
	var runs []runConfig
	exp := queuecapacity.NewExperiment()
	caps := []int{0, 100, 1000, 10000, 100000}
	if smoke {
		caps = []int{0, 1000}
	}
	for _, qc := range caps {
		runs = append(runs, runConfig{
			exp: exp,
			cfg: experiment.Config{
				Name:          "queue-capacity",
				Duration:      d,
				Warmup:        w,
				Iterations:    iter,
				ProducerRate:  0,
				WorkerCount:   8,
				QueueCapacity: qc,
				PayloadSize:   1024,
			},
		})
	}
	return runs
}

func getBackpressureConfigs(d, w time.Duration, iter int, smoke bool) []runConfig {
	var runs []runConfig
	exp := backpressure.NewExperiment()
	caps := []int{100, 1000, 10000}
	if smoke {
		caps = []int{1000}
	}
	for _, qc := range caps {
		runs = append(runs, runConfig{
			exp: exp,
			cfg: experiment.Config{
				Name:          "backpressure",
				Duration:      d,
				Warmup:        w,
				Iterations:    iter,
				ProducerRate:  100000,
				WorkerCount:   4,
				QueueCapacity: qc,
				PayloadSize:   1024,
			},
		})
	}
	return runs
}

func getBatchingConfigs(d, w time.Duration, iter int, smoke bool) []runConfig {
	var runs []runConfig
	exp := batching.NewExperiment()
	sizes := []int{1, 10, 100, 1000}
	if smoke {
		sizes = []int{1, 100}
	}
	for _, bs := range sizes {
		runs = append(runs, runConfig{
			exp: exp,
			cfg: experiment.Config{
				Name:               "batching",
				Duration:           d,
				Warmup:             w,
				Iterations:         iter,
				ProducerRate:       0,
				WorkerCount:        8,
				QueueCapacity:      10000,
				PayloadSize:        1024,
				BatchSize:          bs,
				BatchFlushInterval: 5 * time.Millisecond,
			},
		})
	}
	return runs
}

func printSummary(results []experiment.Result) {
	fmt.Println("\n======================= BENCHMARK RUNNER SUMMARY =======================")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', tabwriter.TabIndent)
	fmt.Fprintln(w, "Experiment\tThroughput (ops/s)\tAvg Latency\tP95 Latency\tPeak Mem (MB)\tCPU %\tGCs\tCollapse Time")
	for _, res := range results {
		memMB := float64(res.PeakMemoryBytes) / (1024 * 1024)
		collapseStr := "-"
		if res.TimeToCollapse > 0 {
			collapseStr = res.TimeToCollapse.Truncate(time.Microsecond).String()
		}
		fmt.Fprintf(w, "%s\t%.2f\t%s\t%s\t%.2f\t%.1f%%\t%d\t%s\n",
			res.Experiment,
			res.Throughput,
			res.AverageLatency.Truncate(time.Microsecond),
			res.P95Latency.Truncate(time.Microsecond),
			memMB,
			res.CPUUtilization,
			res.GCCount,
			collapseStr,
		)
	}
	w.Flush()
	fmt.Println("========================================================================")
}