package reports

import (
	"fmt"
)

func checkAcceptable(n *Record, d Decision) error {
	if n.Entity == "" || n.OccurredOn == "" || n.Value.Number == "" || n.Value.Unit == "" {
		return refuseWith(ErrInvalidItem, "bản được nhận sau %s phải có thực thể, ngày xảy ra, lượng và đơn vị (BB6: không nhận bản đoán)", d)
	}
	return nil
}

func (c *opctx) acceptRecord(r *Record, n Record, d Decision, actor, why string, bump bool) error {
	if err := checkAcceptable(&n, d); err != nil {
		return err
	}
	from := r.Disposition
	oldSlot, hadSlot := slotOf(r)
	moved := groupOf(r) != groupOf(&n) || !r.SentAt.Equal(n.SentAt)
	c.touch(r)
	n.Disposition, n.Reason, n.DuplicateOf = DispAccepted, "", ""
	n.Detail = fmt.Sprintf("%s bởi %s: %s", d, actor, why)
	c.stamp(&n, d, actor)
	if bump {
		n.Version = r.Version + 1
	}
	if moved {
		n.ReviewedPairs = nil
	}
	*r = n
	if moved && hadSlot {
		if err := c.purgePairsAbout(r.Key, oldSlot); err != nil {
			return err
		}
	}
	c.commit(r)
	if bump {
		c.versions = append(c.versions, versionOf(r))
	}
	c.hist(r, EventDecision, from, actor, r.Detail, d)
	return nil
}

func (c *opctx) decideApply(r *Record, cmd Command, actor, why string) error {
	target := cleanText(cmd.Target)
	if target == "" {
		target = r.Corrects
	}
	if target == "" {
		return refuseWith(ErrInvalidItem, "APPLY thiếu bản gốc (Target) và bản đính chính không ghi corrects")
	}
	if target == r.Key {
		return refuseWith(ErrInvalidItem, "bản đính chính không thể thay chính nó")
	}
	t, err := c.getLocked(target)
	if err != nil {
		return err
	}
	if t == nil {
		return refuseWith(ErrNotFound, "bản gốc %q không có", clip(target))
	}
	switch t.Disposition {
	case DispAccepted, DispHeld, DispRejected:
	default:
		return refuseWith(ErrDecisionNotAllowed, "bản gốc %s đang %s: không thay được", t.Key, t.Disposition)
	}
	n := r.clone()
	n.Kind, n.Corrects = KindOccurred, t.Key
	if err := checkAcceptable(&n, DecApply); err != nil {
		return err
	}
	from := t.Disposition
	c.touch(t)
	t.Disposition, t.SupersededBy = DispSuperseded, r.Key
	t.Detail = fmt.Sprintf("bị thay bởi đính chính %s (APPLY bởi %s): %s", r.Key, actor, why)
	c.commit(t)
	c.hist(t, EventSuperseded, from, actor, t.Detail, DecApply)
	return c.acceptRecord(r, n, DecApply, actor, why, true)
}

func (c *opctx) purgePairsAbout(key string, s slotKey) error {
	recs, err := c.slotRecs(s)
	if err != nil {
		return err
	}
	for _, q := range recs {
		if q.Key == key || !q.reviewedWith(key) {
			continue
		}
		c.touch(q)
		var kept []string
		for _, k := range q.ReviewedPairs {
			if k != key {
				kept = append(kept, k)
			}
		}
		q.ReviewedPairs = kept
		c.commit(q)
		c.hist(q, EventPairReset, q.Disposition, ActorTR3, fmt.Sprintf("cặp đã xét với %s bị xoá vì nội dung của %s đổi (cặp đã xét là về nội dung cũ)", key, key), "")
	}
	return nil
}

func (c *opctx) retract(key, actor, why string) error {
	key, actor, why = cleanText(key), cleanText(actor), cleanText(why)
	r, err := c.getLocked(key)
	if err != nil {
		return err
	}
	if r == nil {
		return inputErr(ErrNotFound, "unit_key %q", key)
	}
	if actor == "" {
		return inputErr(ErrDecisionNotAllowed, "thu hồi thiếu người thực hiện (audit cần ai)")
	}
	if r.Disposition == DispRetracted || r.Disposition == DispSuperseded {
		return inputErr(ErrDecisionNotAllowed, "bản %s đã %s: không thu hồi lại", r.Key, r.Disposition)
	}
	c.cause = "thu hồi bản " + r.Key
	from := r.Disposition
	c.touch(r)
	r.Disposition = DispRetracted
	r.Detail = fmt.Sprintf("thu hồi bởi %s: %s", actor, why)
	c.commit(r)
	c.hist(r, EventRetracted, from, actor, r.Detail, "")
	return c.settle()
}

func (c *opctx) amend(key string, it Item, actor, why string) error {
	key, actor, why = cleanText(key), cleanText(actor), cleanText(why)
	r, err := c.getLocked(key)
	if err != nil {
		return err
	}
	if r == nil {
		return inputErr(ErrNotFound, "unit_key %q", key)
	}
	if actor == "" {
		return inputErr(ErrDecisionNotAllowed, "sửa tin thiếu người thực hiện (audit cần ai)")
	}
	if r.Disposition == DispRetracted || r.Disposition == DispSuperseded {
		return inputErr(ErrDecisionNotAllowed, "bản %s đã %s: không sửa", r.Key, r.Disposition)
	}
	it = it.sanitized()
	it.Key = r.Key
	if err := it.validate(); err != nil {
		return err
	}
	hash, fp := contentHashOf(it.Raw), fingerprintOf(c.tenant, it)
	n := c.newRecord(it, hash, fp)
	if hash == r.ContentHash && groupOf(n) == groupOf(r) && n.SentAt.Equal(r.SentAt) && n.Kind == r.Kind && n.Approx == r.Approx &&
		n.Disposition == r.Disposition && n.Reason == r.Reason && n.Entity == r.Entity {
		return inputErr(ErrDecisionNotAllowed, "nội dung sửa của bản %s không đổi so với phiên bản hiện hành: không thêm phiên bản", r.Key)
	}
	c.cause = "sửa tin bản " + r.Key
	from := r.Disposition
	oldSlot, hadSlot := slotOf(r)
	moved := groupOf(r) != groupOf(n) || !r.SentAt.Equal(n.SentAt)
	c.touch(r)
	n.Version = r.Version + 1
	n.DecidedBy, n.DecidedAt, n.Decision = r.DecidedBy, r.DecidedAt, r.Decision
	if !moved {
		n.ReviewedPairs = append([]string(nil), r.ReviewedPairs...)
	}
	*r = *n
	if moved && hadSlot {
		if err := c.purgePairsAbout(r.Key, oldSlot); err != nil {
			return err
		}
	}
	c.commit(r)
	c.versions = append(c.versions, versionOf(r))
	c.hist(r, EventAmended, from, actor, fmt.Sprintf("sửa tin, phiên bản %d: %s", r.Version, why), "")
	return c.settle()
}
