package models

import (
	"context"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type HedgedGateway struct {
	Primary    Gateway
	Backup     Gateway
	HedgeDelay time.Duration
}

type hedgeOutcome struct {
	draft contracts.Draft
	err   error
}

func (h *HedgedGateway) Generate(ctx context.Context, req Request) (contracts.Draft, error) {
	if h.Primary == nil {
		return contracts.Draft{}, contracts.Errorf(contracts.FaultCode, "hedged gateway missing primary")
	}
	if h.Backup == nil || h.HedgeDelay <= 0 {
		return h.Primary.Generate(ctx, req)
	}

	pCtx, pCancel := context.WithCancel(ctx)
	defer pCancel()
	bCtx, bCancel := context.WithCancel(ctx)
	defer bCancel()

	ch := make(chan hedgeOutcome, 2)
	go func() {
		d, err := h.Primary.Generate(pCtx, req)
		ch <- hedgeOutcome{draft: d, err: err}
	}()

	timer := time.NewTimer(h.HedgeDelay)
	defer timer.Stop()

	select {
	case res := <-ch:
		if res.err == nil {
			return res.draft, nil
		}
		return h.Backup.Generate(bCtx, req)
	case <-ctx.Done():
		return contracts.Draft{}, ctx.Err()
	case <-timer.C:
		go func() {
			d, err := h.Backup.Generate(bCtx, req)
			ch <- hedgeOutcome{draft: d, err: err}
		}()
	}

	first := <-ch
	if first.err == nil {
		pCancel()
		bCancel()
		return first.draft, nil
	}
	second := <-ch
	if second.err == nil {
		return second.draft, nil
	}
	return contracts.Draft{}, first.err
}
