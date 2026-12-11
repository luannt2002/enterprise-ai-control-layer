package workflow

import (
	"context"
	"maps"
)

type Checkpoint struct {
	RunID         string         `json:"run_id"`
	PendingNodeID string         `json:"pending_node_id"`
	Reason        string         `json:"reason"`
	Data          map[string]any `json:"data"`
	Completed     []StepRecord   `json:"completed"`
}

type InterruptibleResult struct {
	RunResult
	Paused     bool
	Checkpoint *Checkpoint
}

func (r *Runner) ExecuteInterruptible(ctx context.Context, runID string, g Graph, initial map[string]any, approvalRequired map[string]bool) (InterruptibleResult, error) {
	return r.runEngine(ctx, g, initial, runOptions{
		runID:            runID,
		approvalRequired: approvalRequired,
		failFastOnErr:    true,
	})
}

func (r *Runner) ResumeFromCheckpoint(ctx context.Context, g Graph, cp Checkpoint, approved bool) (InterruptibleResult, error) {
	if !approved {
		steps := append([]StepRecord(nil), cp.Completed...)
		steps = append(steps, StepRecord{NodeID: cp.PendingNodeID, Status: StatusSkipped, Error: "rejected by human reviewer"})
		return InterruptibleResult{RunResult: RunResult{Data: maps.Clone(cp.Data), Steps: steps}}, nil
	}
	return r.runEngine(ctx, g, cp.Data, runOptions{
		runID:         cp.RunID,
		prior:         cp.Completed,
		resumeAt:      cp.PendingNodeID,
		failFastOnErr: true,
	})
}
