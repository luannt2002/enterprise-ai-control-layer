package reports

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

func totalsOf(recs []Record) []Total {
	type k struct{ e, d, u string }
	acc := map[k]*Total{}
	for i := range recs {
		r := &recs[i]
		if r.Disposition != DispAccepted || r.Kind != KindOccurred || r.Entity == "" || r.OccurredOn == "" || r.Value.Number == "" {
			continue
		}
		key := k{r.Entity, r.OccurredOn, r.Value.Unit}
		t := acc[key]
		if t == nil {
			t = &Total{Entity: r.Entity, OccurredOn: r.OccurredOn, Unit: r.Value.Unit, Number: "0"}
			acc[key] = t
		}
		if n, err := decimal.Add(t.Number, r.Value.Number); err == nil {
			t.Number = n
		}
		t.Count++
		t.Approx = t.Approx || r.Approx
	}
	out := make([]Total, 0, len(acc))
	for _, t := range acc {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Entity != b.Entity {
			return a.Entity < b.Entity
		}
		if a.OccurredOn != b.OccurredOn {
			return a.OccurredOn < b.OccurredOn
		}
		return a.Unit < b.Unit
	})
	return out
}

func deliverBatch(ctx context.Context, st Store, items []Item) (Receipt, error) {
	batch := uuid.NewString()
	entries := make([]DeliveryEntry, 0, len(items))
	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return BuildReceipt(batch, entries), err
		}
		e, err := st.Deliver(ctx, batch, i+1, it)
		if err != nil {
			return BuildReceipt(batch, entries), fmt.Errorf("đơn vị thứ %d (%s): %w", i+1, it.Key, err)
		}
		entries = append(entries, e)
	}
	return BuildReceipt(batch, entries), nil
}

const maxAttempts = 8

func mergeLocks(a, b []lockRef) []lockRef {
	seen := map[lockRef]bool{}
	var out []lockRef
	for _, l := range append(append([]lockRef(nil), a...), b...) {
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	return out
}

func retryOp(attempt func(want []lockRef) error) error {
	var want []lockRef
	for i := 0; i < maxAttempts; i++ {
		err := attempt(want)
		var rl *relockError
		switch {
		case errors.As(err, &rl):
			want = mergeLocks(want, rl.locks)
		case errors.Is(err, errKeyRace):
		default:
			return err
		}
	}
	return contracts.Errorf(contracts.FaultData, "thao tác bị bỏ và chạy lại quá "+strconv.Itoa(maxAttempts)+" lần vì va chạm khoá")
}
