package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-workflow/internal/checkpoint"
	"github.com/LYH2263/go-workflow/internal/engine"
)

func TestBug10_ResumeRespectsCancel(t *testing.T) {
	cp := checkpoint.NewMemoryStore()
	runID := "run-resume-cancel"
	_ = cp.Save(&checkpoint.Record{
		RunID: runID, WorkflowID: "resume", Valid: true,
		Order: []string{"a", "b"}, Completed: []string{"a"},
		Names: map[string]string{"a": "a", "b": "b"},
	})
	o := engine.New()
	o.SetCheckpointStore(cp)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := o.Resume(ctx, runID, "resume")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled to abort Resume pipeline, got %v", err)
	}
}
