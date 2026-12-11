package workflow

import (
	"context"
	"errors"
	"testing"
)

func TestParallelToolDispatcherAndSelfCorrectionFeedback(t *testing.T) {
	d := NewParallelToolDispatcher(2)
	d.Register("lookup", RegisteredTool{
		Validate: func(args map[string]any) error {
			if _, ok := args["sku"]; !ok {
				return errors.New("missing required field sku")
			}
			return nil
		},
		Handler: func(_ context.Context, args map[string]any) (any, error) {
			return "price:" + args["sku"].(string), nil
		},
	})

	res := d.Dispatch(context.Background(), []ToolCallRequest{
		{CallID: "c1", ToolName: "lookup", Arguments: `{“sku”: “WB1”,}`},
		{CallID: "c2", ToolName: "lookup", Arguments: `{}`},
		{CallID: "c3", ToolName: "unknown", Arguments: `{}`},
	}, 0)

	if len(res) != 3 || res[0].Err != nil || res[0].Output != "price:WB1" {
		t.Fatalf("expected c1 repaired & succeeded, got %+v", res[0])
	}
	if !res[1].Retriable || res[1].CorrectionFeedback == "" {
		t.Fatalf("expected c2 retriable correction feedback, got %+v", res[1])
	}
	if !res[2].Retriable || res[2].CorrectionFeedback == "" {
		t.Fatalf("expected c3 unknown tool feedback, got %+v", res[2])
	}
}
