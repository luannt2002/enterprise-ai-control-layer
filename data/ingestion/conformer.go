package ingestion

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type conformer struct {
	ctx  context.Context
	rt   *tenant.Runtime
	spec SourceSpec
	def  interface {
		InRange(string) error
	}
	ix          *index
	dir         entityresolution.MemoryDirectory
	compiledDir *entityresolution.CompiledIndex
	free        FreeTextEntity
	classifier  MessageClassifier
	dedup       *Deduplicator
	last        map[string]string
}

func (c *conformer) field(r map[string]string, k string) string {
	if col := c.spec.Fields[k]; col != "" {
		return strings.TrimSpace(r[col])
	}
	return strings.TrimSpace(r[k])
}

func (c *conformer) add(res *Result, rel string, f FileSpec, r map[string]string) {
	key := rel + "#" + c.field(r, "record_id")
	quarantine := func(reason, detail string) {
		res.Quarantined = append(res.Quarantined, Quarantine{Key: key, Tenant: c.rt.Meta.Tenant, Source: c.spec.Type, Reason: reason, Detail: detail})
	}

	if c.dedup.MarkKey(key) {
		quarantine(ReasonDuplicate, "khoá bản ghi trùng một bản ghi trước đó trong cùng tệp")
		return
	}
	if p := r[rowProblem]; p != "" {
		quarantine(ReasonUnparseable, p)
		return
	}
	var (
		on, at         time.Time
		entity, sender string
		value          contracts.Value
		raw            string
		note           string
		content        string
	)
	switch {
	case f.Format == "pdf_lines" || c.spec.FreeText:
		raw, sender = c.field(r, "text"), c.field(r, "sender")
		d, t, err := c.freeTextDate(rel, f, r)
		if err != nil {
			quarantine(ReasonUnparseable, err.Error())
			return
		}
		on, at = d, t
		var reason, detail string
		entity, value, note, reason, detail = c.freeText(raw, sender, on)
		if reason != "" {
			quarantine(reason, detail)
			return
		}
		content = raw
	default:
		code := c.field(r, "entity")
		raw = strings.TrimSpace(c.field(r, "quantity") + " " + c.field(r, "unit"))
		id, ok := c.ix.sourceIDs[c.spec.EntityNamespace][entityresolution.Key(code)]
		if !ok {
			quarantine(ReasonUnknownEntity, fmt.Sprintf("mã %q không có trong %s", code, c.spec.EntityNamespace))
			return
		}
		entity = id
		d, err := time.ParseInLocation("2006-01-02", c.field(r, "date"), c.rt.Location)
		if err != nil {
			quarantine(ReasonUnparseable, "ngày "+c.field(r, "date"))
			return
		}
		on = d
		qty := c.field(r, "quantity")
		if qty == "" {
			quarantine(ReasonMissingValue, "ô lượng trống")
			return
		}
		v, reason, detail := c.quantity(strings.TrimSpace(qty+" "+c.field(r, "unit")), nil, true)
		if reason == ReasonMissingValue {
			reason = ReasonUnparseable
		}
		if reason != "" {
			quarantine(reason, detail)
			return
		}
		value = v
		content = code + " " + raw
	}
	if err := c.def.InRange(value.Number); err != nil {
		quarantine(ReasonOutOfRange, err.Error())
		return
	}

	if at.IsZero() {
		if first, dup := c.dedup.CheckTR2(c.spec.Type, on, c.field(r, "record_id"), content, key); dup {
			quarantine(ReasonDuplicate, "cùng loại nguồn, ngày, mã nguồn và nội dung với "+first+" (bản ghi xuất ở hai tệp, chỉ tính một lần)")
			return
		}
	}
	res.Observations = append(res.Observations, Observation{
		Key: key, Tenant: c.rt.Meta.Tenant, Entity: entity, Metric: c.spec.Metric, Source: c.spec.Type,
		On: on, Value: value, Raw: raw, Note: note, Sender: sender, SentAt: at,
	})
}

func (c *conformer) freeTextDate(rel string, f FileSpec, r map[string]string) (day, at time.Time, err error) {
	if f.Format == "pdf_lines" {
		base := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		day, err = time.ParseInLocation("2006-01-02", base, c.rt.Location)
		return day, at, err
	}
	if s := c.field(r, "datetime"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return day, at, fmt.Errorf("thời điểm %q: %w", s, err)
		}
		l := t.In(c.rt.Location)
		return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, c.rt.Location), t, nil
	}
	day, err = time.ParseInLocation("2006-01-02", c.field(r, "date"), c.rt.Location)
	return day, at, err
}

func (c *conformer) freeText(text, sender string, on time.Time) (entity string, v contracts.Value, note, reason, detail string) {
	in := c.rt.Normalizer.Normalize(text, normalization.Options{Now: on})
	if c.classifier != nil {
		cls := c.classifier.Classify(in)
		switch cls.Kind {
		case KindCorrection:
			return "", v, "", ReasonCorrectionMessage, fmt.Sprintf("tin mang dấu hiệu đính chính (%q): cần người đối soát, không tự cộng dồn", cls.Matched)
		case KindPlan:
			return "", v, "", ReasonPlanMessage, fmt.Sprintf("tin mang dấu hiệu kế hoạch / dự kiến (%q): chưa phải quan sát đã xảy ra", cls.Matched)
		}
	}
	var res contracts.Resolution
	if c.compiledDir != nil {
		res = c.compiledDir.Resolve(in)
	} else {
		var err error
		res, err = entityresolution.Resolve(c.ctx, c.dir, in, c.free.Type)
		if err != nil {
			return "", v, "", ReasonUnparseable, err.Error()
		}
	}
	if len(res.Ambiguous) > 0 {
		return "", v, "", ReasonAmbiguousEntity, fmt.Sprintf("cụm %q khớp nhiều %s", res.Ambiguous[0].Mention, c.free.Label)
	}
	ids := map[string]bool{}
	var exclude [][2]int
	for _, e := range res.Entities {
		ids[e.ID] = true
		exclude = append(exclude, [2]int{e.Start, e.End})
	}
	carryKey := sender + "|" + on.Format("2006-01-02")
	switch len(ids) {
	case 1:
		for id := range ids {
			entity = id
		}
		if c.spec.CarryEntity && sender != "" {
			c.last[carryKey] = entity
		}
	case 0:
		prev, ok := c.last[carryKey]
		if !c.spec.CarryEntity || sender == "" || !ok {
			return "", v, "", ReasonUnknownEntity, "tin không nhắc " + c.free.Label + " nào"
		}
		entity, note = prev, c.free.Label+" kế thừa từ tin trước của "+sender+" cùng ngày"
	default:
		return "", v, "", ReasonAmbiguousEntity, "một tin nhắc nhiều " + c.free.Label
	}
	v, reason, detail = c.quantity(text, exclude, false)
	return entity, v, note, reason, detail
}

func (c *conformer) quantity(text string, exclude [][2]int, cell bool) (contracts.Value, string, string) {
	in := c.rt.Normalizer.Normalize(text, normalization.Options{Cell: cell})
	var cands []contracts.Span
	for _, sp := range in.Spans {
		if sp.Kind != contracts.ValueQuantity && sp.Kind != contracts.ValueNumber {
			continue
		}
		inside := false
		for _, x := range exclude {
			if normalization.GroupSplitsName(sp, x[0], x[1]) {
				return contracts.Value{}, ReasonUnparseable, fmt.Sprintf("nhóm nghìn %q chồng lên tên %s %q: số đầu là số hiệu hay phần đầu của lượng", sp.Raw, c.free.Label, in.Raw[x[0]:x[1]])
			}
			inside = inside || (sp.Start < x[1] && sp.End > x[0])
		}
		if !inside {
			cands = append(cands, sp)
		}
	}
	switch len(cands) {
	case 0:
		return contracts.Value{}, ReasonMissingValue, "không thấy lượng trong " + fmt.Sprintf("%q", text)
	case 1:
	default:
		return contracts.Value{}, ReasonUnparseable, fmt.Sprintf("có %d lượng trong %q", len(cands), text)
	}
	v := cands[0].Value
	if v.Kind == contracts.ValueNumber || v.Unit == "" {
		if c.spec.DefaultUnit == "" {
			return contracts.Value{}, ReasonUnparseable, "số trần không có đơn vị: " + text
		}
		v.Kind, v.Unit = contracts.ValueQuantity, c.spec.DefaultUnit
	}
	unit := c.metricUnit()
	if v.Unit != unit {
		cv, err := c.rt.Normalizer.Convert(v, unit)
		if err != nil {
			return contracts.Value{}, ReasonUnitDimension, err.Error()
		}
		v = cv
	}
	if normalization.UncertainGroup(cands[0]) {
		return contracts.Value{}, ReasonUnparseable, fmt.Sprintf("nhóm nghìn %q chưa phân định: một lượng, hay số hiệu đứng trước một lượng", cands[0].Raw)
	}
	return v, "", ""
}

func (c *conformer) metricUnit() string {
	d, _ := c.rt.Metrics.Metric(c.spec.Metric)
	return d.Unit
}
