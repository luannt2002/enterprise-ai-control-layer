package workflow

import (
	"context"
	"testing"
)

func TestInterruptibleCheckpointPauseAndResume(t *testing.T) {
	g := Graph{
		Purpose: PurposeSystem,
		Nodes: []Node{
			{ID: "prep", Kind: NodeTransform},
			{ID: "charge", Kind: NodeWebhook},
			{ID: "done", Kind: NodeTransform},
		},
		Edges: []Edge{
			{From: "prep", To: "charge"},
			{From: "charge", To: "done"},
		},
	}
	r := NewRunner()
	prepCalls := 0
	r.Register(NodeTransform, func(_ context.Context, n Node, _ map[string]any) (StepResult, error) {
		if n.ID == "prep" {
			prepCalls++
		}
		return StepResult{Output: n.ID + "-ok"}, nil
	})
	r.Register(NodeWebhook, func(_ context.Context, _ Node, _ map[string]any) (StepResult, error) {
		return StepResult{Output: "charged"}, nil
	})

	paused, err := r.ExecuteInterruptible(context.Background(), "run-1", g, nil, map[string]bool{"charge": true})
	if err != nil || !paused.Paused || paused.Checkpoint == nil || paused.Checkpoint.PendingNodeID != "charge" {
		t.Fatalf("expected pause at charge, got %+v, %v", paused, err)
	}

	resumed, err := r.ResumeFromCheckpoint(context.Background(), g, *paused.Checkpoint, true)
	if err != nil || resumed.Paused || resumed.Data["charge"] != "charged" || resumed.Data["done"] != "done-ok" {
		t.Fatalf("expected clean resume to completion, got %+v, %v", resumed, err)
	}
	if prepCalls != 1 {
		t.Fatalf("prep node must not re-run on resume (calls=%d)", prepCalls)
	}
}
