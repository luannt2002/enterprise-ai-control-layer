package reports

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const maxSettleRounds = 64

func (c *opctx) settle() error {
	for round := 0; round < maxSettleRounds; round++ {
		slots := c.sortedSlots()
		refs := make([]lockRef, len(slots))
		for i, s := range slots {
			refs[i] = lockRef{slot: s}
		}
		if err := c.ensureLocks(refs); err != nil {
			return err
		}
		changed := false
		for _, s := range slots {
			recs, err := c.slotRecs(s)
			if err != nil {
				return err
			}
			ch, err := c.settleSlot(recs)
			if err != nil {
				return err
			}
			changed = changed || ch
		}
		if !changed {
			return nil
		}
	}
	return contracts.Errorf(contracts.FaultCode, "TR3 không tới được điểm bất động sau "+strconv.Itoa(maxSettleRounds)+" vòng (mọi bước chỉ siết nên đáng lẽ phải dừng)")
}

func (c *opctx) settleSlot(recs []*Record) (bool, error) {
	changed := false

	for _, b := range recs {
		if b.Disposition != DispRejected || b.Decision != DecMarkDuplicate {
			continue
		}
		kept, err := c.keptOf(b, recs)
		if err != nil {
			return false, err
		}
		if keptCounts(b, kept) {
			continue
		}
		c.returnToHeld(b)
		changed = true
	}

	w := c.opt.window()
	groups := map[groupKey][]*Record{}
	var order []groupKey
	for _, r := range recs {
		if !inGroup(r) {
			continue
		}
		g := groupOf(r)
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], r)
	}
	for _, g := range order {
		list := groups[g]
		sort.Slice(list, func(i, j int) bool { return before(list[i], list[j]) })
		for i, r := range list {
			var p *Record
			if i > 0 {
				p = list[i-1]
			}
			if r.Disposition == DispAccepted {
				if p != nil && r.SentAt.Sub(p.SentAt) <= w && !r.reviewedWith(p.Key) {
					c.hold(r, p, w)
					changed = true
				}
				continue
			}
			want := ""
			if p != nil {
				want = p.Key
			}
			if r.DuplicateOf != want {
				c.relink(r, p, w)
				changed = true
			}
		}
	}
	return changed, nil
}

func (c *opctx) keptOf(b *Record, recs []*Record) (*Record, error) {
	for _, r := range recs {
		if r.Key == b.DuplicateOf {
			return r, nil
		}
	}
	if b.DuplicateOf == "" {
		return nil, nil
	}
	return c.get(b.DuplicateOf)
}

func keptCounts(b, k *Record) bool {
	if k == nil {
		return false
	}
	if k.Disposition == DispRejected && k.Decision == DecMarkDuplicate {
		return true
	}
	return inGroup(k) && groupOf(k) == groupOf(b)
}

func (c *opctx) returnToHeld(b *Record) {
	from := b.Disposition
	c.touch(b)
	b.Disposition, b.Reason = DispHeld, ReasonPossibleDuplicate
	b.Detail = "quay lại hàng chờ: bản được giữ " + b.DuplicateOf + " đã rời nhóm (" + c.leftWhy(b.DuplicateOf, b) + "); quyết định MARK_DUPLICATE cũ còn ở lịch sử"
	c.finishVerdict(b)
	c.returned[b.Key] = true
	c.commit(b)
	c.hist(b, EventReturnedToHeld, from, ActorTR3, b.Detail+c.causeSuffix(), "")
}

func (c *opctx) hold(r, p *Record, w time.Duration) {
	from := r.Disposition
	c.touch(r)
	r.Disposition, r.Reason, r.DuplicateOf = DispHeld, ReasonPossibleDuplicate, p.Key
	r.Detail = fmt.Sprintf("nghi trùng bản %s: cùng thực thể, ngày xảy ra, giá trị, đơn vị và loại, gửi cách %s (cửa sổ W = %s); chờ người quyết KEEP_BOTH hoặc MARK_DUPLICATE",
		p.Key, durationText(r.SentAt.Sub(p.SentAt)), durationText(w))
	r.Recipient = c.recipientFor(r.Entity)
	c.commit(r)
	c.hist(r, EventTR3Hold, from, ActorTR3, r.Detail+c.causeSuffix(), "")
}

func (c *opctx) relink(r, p *Record, w time.Duration) {
	old := r.DuplicateOf
	c.touch(r)
	if p == nil {
		r.DuplicateOf = ""
		r.Detail = fmt.Sprintf("bản đứng trước %s đã rời nhóm: %s; không còn bản nào để so, bản vẫn chờ người quyết (KEEP_BOTH), máy không tự nhận", old, c.leftWhy(old, r))
	} else {
		gap := r.SentAt.Sub(p.SentAt)
		r.DuplicateOf = p.Key
		r.Detail = fmt.Sprintf("nghi trùng bản %s (cách %s); bản đứng trước cũ %s đã rời nhóm hoặc đổi vị trí: %s", p.Key, durationText(gap), old, c.leftWhy(old, r))
		if gap > w {
			r.Detail += fmt.Sprintf("; cách hơn cửa sổ W = %s nhưng bản vẫn chờ người (chỉ siết, không tự nới)", durationText(w))
		}
	}
	c.commit(r)
	if !c.returned[r.Key] {
		c.hist(r, EventTR3Relink, r.Disposition, ActorTR3, r.Detail+c.causeSuffix(), "")
	}
}

func (c *opctx) leftWhy(oldKey string, r *Record) string {
	o, _ := c.get(oldKey)
	switch {
	case o == nil:
		return "không còn bản ghi"
	case o.Disposition == DispRetracted:
		return "đã thu hồi"
	case o.Disposition == DispSuperseded:
		return "bị thay bởi " + o.SupersededBy
	case o.Disposition == DispRejected:
		return "đã bị bác"
	case o.Disposition == DispQuarantined:
		return "chuyển sang cách ly"
	case o.Disposition == DispHeld && o.Reason != ReasonPossibleDuplicate:
		return "chuyển sang chờ vì " + string(o.Reason)
	case !inGroup(o) || groupOf(o) != groupOf(r):
		return "đổi nhóm (thực thể, ngày xảy ra, giá trị, đơn vị hoặc loại)"
	default:
		return "đổi vị trí trong nhóm (giờ gửi)"
	}
}

func (c *opctx) causeSuffix() string {
	if c.cause == "" {
		return ""
	}
	return "; do: " + c.cause
}
