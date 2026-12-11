package workflow

import (
	"context"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/overlay"
)

func TestValidateGraphCatchesCycleChainedAIAndOrphanSideEffect(t *testing.T) {
	cyc := Graph{
		Purpose: PurposeChat,
		Nodes:   []Node{{ID: "a", Kind: NodeTransform}, {ID: "b", Kind: NodeTransform}},
		Edges:   []Edge{{From: "a", To: "b"}, {From: "b", To: "a"}},
	}
	if !HasErrors(ValidateGraph(cyc)) {
		t.Fatal("expected cycle validation error")
	}

	chainedAI := Graph{
		Purpose: PurposeChat,
		Nodes:   []Node{{ID: "ai1", Kind: NodeAICall}, {ID: "ai2", Kind: NodeAICall}},
		Edges:   []Edge{{From: "ai1", To: "ai2"}},
	}
	if !HasErrors(ValidateGraph(chainedAI)) {
		t.Fatal("expected chained ai_call validation error")
	}

	orphanWebhook := Graph{
		Purpose: PurposeChat,
		Nodes:   []Node{{ID: "n1", Kind: NodeTransform}, {ID: "hook", Kind: NodeWebhook}},
	}
	if !HasErrors(ValidateGraph(orphanWebhook)) {
		t.Fatal("expected orphan side-effect node validation error")
	}
}

func TestRunnerDiamondJoinOverlaySkipAndJSONRepair(t *testing.T) {
	g := Graph{
		Purpose: PurposeChat,
		Nodes: []Node{
			{ID: "gate", Kind: NodeBranch},
			{ID: "hook", Kind: NodeWebhook},
			{ID: "merge", Kind: NodeTransform, Join: JoinAll},
		},
		Edges: []Edge{
			{From: "gate", To: "hook", FromHandle: "true"},
			{From: "gate", To: "merge", FromHandle: "true"},
			{From: "gate", To: "merge", FromHandle: "false"},
			{From: "hook", To: "merge", FromHandle: MainHandle},
		},
	}

	r := NewRunner()
	r.Register(NodeBranch, func(_ context.Context, _ Node, _ map[string]any) (StepResult, error) {
		return StepResult{Output: "routed", Handles: []string{"true"}}, nil
	})
	hookCalled := false
	r.Register(NodeWebhook, func(_ context.Context, _ Node, _ map[string]any) (StepResult, error) {
		hookCalled = true
		return StepResult{Output: "sent"}, nil
	})
	r.Register(NodeTransform, func(_ context.Context, _ Node, _ map[string]any) (StepResult, error) {
		return StepResult{Output: "merged"}, nil
	})

	ctx := overlay.WithOverlay(context.Background(), overlay.ContextOverlay{SkipSideEffects: true})
	res, err := r.Execute(ctx, g, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if hookCalled {
		t.Fatal("expected webhook skipped under sandbox overlay")
	}
	if res.Data["merge"] != "merged" {
		t.Fatalf("expected diamond JoinAll merge node to execute, got %+v", res.Steps)
	}

	var parsed struct {
		Name string `json:"name"`
		Qty  int    `json:"qty"`
	}
	messy := "Here is the payload:\n{\n  /* note */\n  “name”: “Widget”,\n  \"qty\": 3,\n}\nThanks!"
	if err := RepairAndUnmarshal(messy, &parsed); err != nil {
		t.Fatalf("RepairAndUnmarshal: %v", err)
	}
	if parsed.Name != "Widget" || parsed.Qty != 3 {
		t.Fatalf("unexpected parsed struct: %+v", parsed)
	}
}
