package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

type ToolCallRequest struct {
	CallID    string
	ToolName  string
	Arguments string
}

type ToolCallResult struct {
	CallID             string
	ToolName           string
	Output             any
	CorrectionFeedback string
	Retriable          bool
	Err                error
}

type ToolHandler func(ctx context.Context, args map[string]any) (any, error)

type ToolSchemaValidator func(args map[string]any) error

type RegisteredTool struct {
	Handler  ToolHandler
	Validate ToolSchemaValidator
}

type ParallelToolDispatcher struct {
	mu         sync.RWMutex
	tools      map[string]RegisteredTool
	maxRetries int
}

func NewParallelToolDispatcher(maxRetries int) *ParallelToolDispatcher {
	if maxRetries < 0 {
		maxRetries = 2
	}
	return &ParallelToolDispatcher{
		tools:      make(map[string]RegisteredTool),
		maxRetries: maxRetries,
	}
}

func (d *ParallelToolDispatcher) Register(name string, tool RegisteredTool) {
	d.mu.Lock()
	d.tools[name] = tool
	d.mu.Unlock()
}

func (d *ParallelToolDispatcher) Dispatch(ctx context.Context, calls []ToolCallRequest, attempt int) []ToolCallResult {
	results := make([]ToolCallResult, len(calls))
	var wg sync.WaitGroup
	for i, call := range calls {
		wg.Add(1)
		go func(idx int, req ToolCallRequest) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					results[idx] = ToolCallResult{
						CallID:    req.CallID,
						ToolName:  req.ToolName,
						Err:       fmt.Errorf("tool panic: %v", r),
						Retriable: false,
					}
				}
			}()
			results[idx] = d.executeOne(ctx, req, attempt)
		}(i, call)
	}
	wg.Wait()
	return results
}

func (d *ParallelToolDispatcher) executeOne(ctx context.Context, req ToolCallRequest, attempt int) ToolCallResult {
	d.mu.RLock()
	tool, ok := d.tools[req.ToolName]
	d.mu.RUnlock()
	if !ok || tool.Handler == nil {
		return ToolCallResult{
			CallID:             req.CallID,
			ToolName:           req.ToolName,
			Err:                errors.New("unknown tool"),
			CorrectionFeedback: fmt.Sprintf("tool %q is not registered; choose an available tool", req.ToolName),
			Retriable:          attempt < d.maxRetries,
		}
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(req.Arguments), &args); err != nil {
		if rErr := RepairAndUnmarshal(req.Arguments, &args); rErr != nil {
			return ToolCallResult{
				CallID:             req.CallID,
				ToolName:           req.ToolName,
				Err:                err,
				CorrectionFeedback: fmt.Sprintf("malformed JSON arguments for %q: %v; return valid JSON object", req.ToolName, err),
				Retriable:          attempt < d.maxRetries,
			}
		}
	}
	if tool.Validate != nil {
		if err := tool.Validate(args); err != nil {
			return ToolCallResult{
				CallID:             req.CallID,
				ToolName:           req.ToolName,
				Err:                err,
				CorrectionFeedback: fmt.Sprintf("invalid arguments for %q: %v; fix fields and retry", req.ToolName, err),
				Retriable:          attempt < d.maxRetries,
			}
		}
	}
	out, err := tool.Handler(ctx, args)
	if err != nil {
		return ToolCallResult{
			CallID:             req.CallID,
			ToolName:           req.ToolName,
			Err:                err,
			CorrectionFeedback: fmt.Sprintf("tool %q failed: %v", req.ToolName, err),
			Retriable:          false,
		}
	}
	return ToolCallResult{CallID: req.CallID, ToolName: req.ToolName, Output: out}
}
