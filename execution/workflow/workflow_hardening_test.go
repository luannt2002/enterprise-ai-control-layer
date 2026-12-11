package workflow

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestWorkflowHardeningDispatcherPanicRecoveryAndRunnerCancel(t *testing.T) {
	disp := NewParallelToolDispatcher(-1)
	disp.Register("boom", RegisteredTool{
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			panic("unexpected nil deref")
		},
	})
	disp.Register("ok", RegisteredTool{
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return "done", nil
		},
	})

	results := disp.Dispatch(context.Background(), []ToolCallRequest{
		{CallID: "c1", ToolName: "boom", Arguments: `{}`},
		{CallID: "c2", ToolName: "ok", Arguments: `{}`},
		{CallID: "c3", ToolName: "missing", Arguments: `{}`},
	}, 0)

	if results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "tool panic") || results[0].Retriable {
		t.Fatalf("expected recovered panic error on c1, got %+v", results[0])
	}
	if results[1].Err != nil || results[1].Output != "done" {
		t.Fatalf("expected ok tool to succeed despite sibling panic, got %+v", results[1])
	}
	if results[2].Err == nil {
		t.Fatalf("expected unknown tool error on c3, got %+v", results[2])
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			disp.Register("ok", RegisteredTool{
				Handler: func(ctx context.Context, args map[string]any) (any, error) { return "ok", nil },
			})
			_ = disp.Dispatch(context.Background(), []ToolCallRequest{{CallID: "x", ToolName: "ok", Arguments: `{}`}}, 0)
		}()
	}
	wg.Wait()

	runner := NewRunner()
	called := 0
	runner.Register(NodeTransform, func(ctx context.Context, node Node, state map[string]any) (StepResult, error) {
		called++
		return StepResult{Output: "started"}, nil
	})
	g := Graph{
		Nodes: []Node{{ID: "start", Kind: NodeTransform}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runner.Execute(ctx, g, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from Runner.Execute, got %v", err)
	}
	if called != 0 {
		t.Fatalf("canceled Runner.Execute must not execute nodes, called=%d", called)
	}
}
