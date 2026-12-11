package models

import (
	"context"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type slowGateway struct {
	name  string
	delay time.Duration
	text  string
}

func (s *slowGateway) Generate(ctx context.Context, _ Request) (contracts.Draft, error) {
	select {
	case <-time.After(s.delay):
		return contracts.Draft{Text: s.text, Model: s.name}, nil
	case <-ctx.Done():
		return contracts.Draft{}, ctx.Err()
	}
}

func TestHedgedGatewayBeatsSlowPrimary(t *testing.T) {
	h := &HedgedGateway{
		Primary:    &slowGateway{name: "slow-p", delay: 200 * time.Millisecond, text: "from primary"},
		Backup:     &slowGateway{name: "fast-b", delay: 5 * time.Millisecond, text: "from backup"},
		HedgeDelay: 15 * time.Millisecond,
	}
	draft, err := h.Generate(context.Background(), Request{Question: "q"})
	if err != nil || draft.Model != "fast-b" {
		t.Fatalf("expected backup to win hedged race, got %+v, %v", draft, err)
	}
}
