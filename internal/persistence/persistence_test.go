package persistence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

func TestJSONStore_ValidationAndCompatibility(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "go-event-lab-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store := NewJSONStore(tempDir)
	cfg := experiment.Config{
		Name:          "test-exp",
		WorkerCount:   4,
		QueueCapacity: 100,
		PayloadSize:   64,
		ProducerRate:  1000,
	}

	res := experiment.Result{
		Experiment:      "test-exp",
		Throughput:      250.5,
		AverageLatency:  5 * time.Millisecond,
		P50Latency:      4 * time.Millisecond,
		P95Latency:      8 * time.Millisecond,
		P99Latency:      10 * time.Millisecond,
		PeakMemoryBytes: 1024 * 1024,
		GCCount:         2,
		Timestamp:       time.Now(),
	}

	// 1. Save results
	if err := store.Save(cfg, res); err != nil {
		t.Fatalf("failed to save result: %v", err)
	}

	// 2. Locate file
	files, err := filepath.Glob(filepath.Join(tempDir, "*.json"))
	if err != nil {
		t.Fatalf("failed to glob temp dir: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	// 3. Read back and validate fields
	content, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("failed to read persisted file: %v", err)
	}

	var parsed experiment.BenchmarkResult
	if err := json.Unmarshal(content, &parsed); err != nil {
		t.Fatalf("failed to unmarshal persisted file: %v", err)
	}

	// Validate presence of core components
	if parsed.Experiment != "test-exp" {
		t.Errorf("expected experiment name test-exp, got %s", parsed.Experiment)
	}

	// Validate RunMetadata is populated
	meta := parsed.Metadata
	if meta.RunID == "" {
		t.Errorf("expected populated RunID, got empty string")
	}
	if meta.OS == "" {
		t.Errorf("expected populated OS, got empty string")
	}
	if meta.Arch == "" {
		t.Errorf("expected populated Arch, got empty string")
	}
	if meta.GoVersion == "" {
		t.Errorf("expected populated GoVersion, got empty string")
	}
	if meta.NumCPU <= 0 {
		t.Errorf("expected positive NumCPU, got %d", meta.NumCPU)
	}
	if meta.Timestamp.IsZero() {
		t.Errorf("expected non-zero metadata Timestamp")
	}

	// Validate configuration and results match input
	if parsed.Config.WorkerCount != cfg.WorkerCount {
		t.Errorf("config WorkerCount mismatch: expected %d, got %d", cfg.WorkerCount, parsed.Config.WorkerCount)
	}
	if parsed.Results.Throughput != res.Throughput {
		t.Errorf("result Throughput mismatch: expected %f, got %f", res.Throughput, parsed.Results.Throughput)
	}

	// 4. Backward Compatibility Check: unmarshaling a payload with extra fields should not fail
	extraJSON := []byte(`{
		"experiment": "test-exp",
		"timestamp": "2026-06-24T08:00:00Z",
		"some_new_feature_field": "unrecognized_value",
		"metadata": {
			"run_id": "run_123",
			"os": "linux",
			"arch": "amd64",
			"go_version": "go1.26.4",
			"num_cpu": 8,
			"timestamp": "2026-06-24T08:00:00Z",
			"future_meta_field": true
		}
	}`)

	var compat parsedCompat
	if err := json.Unmarshal(extraJSON, &compat); err != nil {
		t.Errorf("failed to unmarshal JSON with unrecognized fields: %v", err)
	}
}

// Minimal type for checking partial unmarshaling
type parsedCompat struct {
	Experiment string `json:"experiment"`
}
