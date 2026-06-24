package benchmark

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

type mockExperiment struct {
	fail bool
}

func (m *mockExperiment) Name() string {
	return "mock-exp"
}

func (m *mockExperiment) Run(ctx context.Context, cfg experiment.Config) (experiment.Result, error) {
	if m.fail {
		return experiment.Result{}, errors.New("mock failure")
	}
	return experiment.Result{
		Experiment: "mock-exp",
		Throughput: 123.4,
		Timestamp:  time.Now(),
	}, nil
}

func TestDefaultExecutor_Execute(t *testing.T) {
	exec := NewDefaultExecutor()
	exp := &mockExperiment{}
	cfg := experiment.Config{Name: "mock-exp"}

	res, err := exec.Execute(context.Background(), exp, cfg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.Experiment != "mock-exp" || res.Throughput != 123.4 {
		t.Errorf("unexpected execution result: %+v", res)
	}

	// Test failure handling
	expFail := &mockExperiment{fail: true}
	_, err = exec.Execute(context.Background(), expFail, cfg)
	if err == nil {
		t.Errorf("expected error from failed experiment run, got nil")
	}
}
