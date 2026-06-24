package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

// JSONStore persists BenchmarkResult structures as JSON files.
type JSONStore struct {
	dir string
}

// NewJSONStore creates a new JSONStore with a target directory.
func NewJSONStore(dir string) *JSONStore {
	return &JSONStore{dir: dir}
}

// Save builds a BenchmarkResult, populates RunMetadata, and writes it to a JSON file.
func (s *JSONStore) Save(cfg experiment.Config, res experiment.Result) error {
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", s.dir, err)
	}

	metadata := experiment.RunMetadata{
		RunID:     fmt.Sprintf("run_%d", res.Timestamp.UnixNano()),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
		NumCPU:    runtime.NumCPU(),
		Timestamp: res.Timestamp,
	}

	benchRes := experiment.BenchmarkResult{
		Experiment: res.Experiment,
		Timestamp:  res.Timestamp,
		Metadata:   metadata,
		Config:     cfg,
		Results:    res,
	}

	data, err := json.MarshalIndent(benchRes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal benchmark result: %w", err)
	}

	filename := fmt.Sprintf("%s_%s.json", res.Experiment, res.Timestamp.Format("20060102_150405"))
	path := filepath.Join(s.dir, filename)

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	return nil
}
