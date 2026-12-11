package workflow

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/overlay"
)

var (
	ErrGraphInvalid = errors.New("workflow: invalid graph")
	ErrUnknownKind  = errors.New("workflow: no executor registered for node kind")
)

type NodeStatus string

const (
	StatusExecuted   NodeStatus = "executed"
	StatusSkipped    NodeStatus = "skipped"
	StatusFailed     NodeStatus = "failed"
	StatusNotStarted NodeStatus = "not_started"
)

type StepResult struct {
	Output       any
	Handles      []string
	StopPipeline bool
}

type NodeExecutor func(ctx context.Context, node Node, state map[string]any) (StepResult, error)

type StepRecord struct {
	NodeID string     `json:"node_id"`
	Kind   NodeKind   `json:"kind"`
	Status NodeStatus `json:"status"`
	Output any        `json:"output,omitempty"`
	Error  string     `json:"error,omitempty"`
}

type RunResult struct {
	Data  map[string]any
	Steps []StepRecord
}

type Runner struct {
	executors map[NodeKind]NodeExecutor
}

func NewRunner() *Runner {
	return &Runner{executors: make(map[NodeKind]NodeExecutor)}
}

func (r *Runner) Register(kind NodeKind, fn NodeExecutor) {
	r.executors[kind] = fn
}

func TopoOrder(g Graph) ([]Node, error) {
	inDeg := make(map[string]int, len(g.Nodes))
	adj := make(map[string][]string, len(g.Nodes))
	for _, n := range g.Nodes {
		inDeg[n.ID] = 0
	}
	for _, e := range g.Edges {
		adj[e.From] = append(adj[e.From], e.To)
		inDeg[e.To]++
	}
	done := make(map[string]bool, len(g.Nodes))
	order := make([]Node, 0, len(g.Nodes))
	for len(order) < len(g.Nodes) {
		progressed := false
		for _, n := range g.Nodes {
			if done[n.ID] || inDeg[n.ID] > 0 {
				continue
			}
			done[n.ID] = true
			order = append(order, n)
			for _, dst := range adj[n.ID] {
				inDeg[dst]--
			}
			progressed = true
			break
		}
		if !progressed {
			return nil, ErrGraphInvalid
		}
	}
	return order, nil
}

type runOptions struct {
	runID            string
	prior            []StepRecord
	approvalRequired map[string]bool
	resumeAt         string
	failFastOnErr    bool
}

func (r *Runner) Execute(ctx context.Context, g Graph, initial map[string]any) (RunResult, error) {
	res, err := r.runEngine(ctx, g, initial, runOptions{})
	return res.RunResult, err
}

func (r *Runner) runEngine(ctx context.Context, g Graph, initial map[string]any, opt runOptions) (InterruptibleResult, error) {
	if issues := ValidateGraph(g); HasErrors(issues) {
		return InterruptibleResult{}, fmt.Errorf("%w: %s", ErrGraphInvalid, issues[0].Message)
	}
	order, err := TopoOrder(g)
	if err != nil {
		return InterruptibleResult{}, err
	}

	outEdges := make(map[string][]Edge, len(g.Nodes))
	inSources := make(map[string]map[string]struct{}, len(g.Nodes))
	for _, e := range g.Edges {
		outEdges[e.From] = append(outEdges[e.From], e)
		if inSources[e.To] == nil {
			inSources[e.To] = make(map[string]struct{})
		}
		inSources[e.To][e.From] = struct{}{}
	}

	activeIn := make(map[string]map[string]struct{}, len(g.Nodes))
	activate := func(fromID string, handles []string) {
		wanted := make(map[string]bool, len(handles))
		for _, h := range handles {
			wanted[h] = true
		}
		for _, e := range outEdges[fromID] {
			h := e.FromHandle
			if h == "" {
				h = MainHandle
			}
			if !wanted[h] {
				continue
			}
			if activeIn[e.To] == nil {
				activeIn[e.To] = make(map[string]struct{})
			}
			activeIn[e.To][fromID] = struct{}{}
		}
	}

	data := make(map[string]any, len(initial)+len(g.Nodes))
	for k, v := range initial {
		data[k] = v
	}
	ov, hasOverlay := overlay.FromContext(ctx)
	steps := make([]StepRecord, 0, len(opt.prior)+len(order))
	steps = append(steps, opt.prior...)
	stopped := false
	skipUntilResume := opt.resumeAt != ""

	for _, n := range order {
		if err := ctx.Err(); err != nil {
			return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, err
		}
		if skipUntilResume {
			if n.ID != opt.resumeAt {
				activate(n.ID, []string{MainHandle})
				continue
			}
			skipUntilResume = false
		}
		if stopped {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusNotStarted})
			continue
		}
		if !isNodeActive(n, inSources[n.ID], activeIn[n.ID]) {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusSkipped})
			continue
		}
		if n.Disabled {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusSkipped})
			if !routingKinds[n.Kind] {
				activate(n.ID, []string{MainHandle})
			}
			continue
		}
		if hasOverlay && ov.SkipSideEffects && (sideEffectKinds[n.Kind] || n.Kind == NodeDebounce) {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusSkipped})
			activate(n.ID, []string{MainHandle})
			continue
		}
		if opt.approvalRequired[n.ID] {
			cp := &Checkpoint{
				RunID:         opt.runID,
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
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusFailed, Error: ErrUnknownKind.Error()})
			return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, fmt.Errorf("%w: %s", ErrUnknownKind, n.Kind)
		}
		res, err := execFn(ctx, n, data)
		if err != nil {
			steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusFailed, Error: err.Error()})
			if opt.failFastOnErr {
				return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, err
			}
			stopped = true
			continue
		}
		data[n.ID] = res.Output
		steps = append(steps, StepRecord{NodeID: n.ID, Kind: n.Kind, Status: StatusExecuted, Output: res.Output})
		if res.StopPipeline {
			stopped = true
			continue
		}
		handles := res.Handles
		if len(handles) == 0 {
			handles = []string{MainHandle}
		}
		activate(n.ID, handles)
	}
	return InterruptibleResult{RunResult: RunResult{Data: data, Steps: steps}}, nil
}

func isNodeActive(n Node, expected, got map[string]struct{}) bool {
	if len(expected) == 0 {
		return true
	}
	if n.Join == JoinAll {
		return len(got) >= len(expected)
	}
	return len(got) > 0
}
