package workflow

import (
	"context"
	"fmt"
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
	return r.runFrom(ctx, runID, g, initial, nil, approvalRequired, "")
}

func (r *Runner) ResumeFromCheckpoint(ctx context.Context, g Graph, cp Checkpoint, approved bool) (InterruptibleResult, error) {
	if !approved {
		steps := append([]StepRecord(nil), cp.Completed...)
		steps = append(steps, StepRecord{NodeID: cp.PendingNodeID, Status: StatusSkipped, Error: "rejected by human reviewer"})
		return InterruptibleResult{RunResult: RunResult{Data: maps.Clone(cp.Data), Steps: steps}}, nil
	}
	return r.runFrom(ctx, cp.RunID, g, cp.Data, cp.Completed, nil, cp.PendingNodeID)
}

func (r *Runner) runFrom(ctx context.Context, runID string, g Graph, initial map[string]any, prior []StepRecord, approvalRequired map[string]bool, resumeAt string) (InterruptibleResult, error) {
	if issues := ValidateGraph(g); HasErrors(issues) {
		return InterruptibleResult{}, fmt.Errorf("%w: %s", ErrGraphInvalid, issues[0].Message)
	}
	order, err := TopoOrder(g)
	if err != nil {
		return InterruptibleResult{}, err
	}
	data := make(map[string]any, len(initial)+len(order))
	for k, v := range initial {
		data[k] = v
	}
	steps := append([]StepRecord(nil), prior...)
	skipUntilResume := resumeAt != ""

	for _, n := range order {
		if skipUntilResume {
			if n.ID != resumeAt {
				continue
			}
			skipUntilResume = false
		}
		if approvalRequired[n.ID] {
			cp := &Checkpoint{
				RunID:         runID,
				PendingNodeID: n.ID,
				Reason:        "human approval required before executing " + n.ID,
				Data:          maps.Clone(data),
				Completed:     append([]StepRecord(nil), steps...),
			}
			return InterruptibleResult{
				RunResult:  RunResult{Data: data, Steps: steps},
				Paused:     true,
				Checkpoint: cp,
			}, nil
		}
		execFn, ok := r.executors[n.Kind]
		if !ok {
			return InterruptibleResult{}, fmt.Errorf("%w: %s", ErrUnknownKind, n.Kind)
		}
		res, err := execFn(ctx, n, data)
		if err != nil {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusFailed, Error: err.Error()})
			return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, err
		}
		data[n.ID] = res.Output
		steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusExecuted, Output: res.Output})
		if res.StopPipeline {
			break
		}
	}
	return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, nil
}
