package router

import (
	"maps"
	"slices"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

func narrow(cls intent.Result, def intent.Def, pr contracts.Principal, pol policy.Policy, parent ParentType, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	it := cls.Intent
	if len(cls.Candidates) == 0 {
		return it, contracts.Narrowing{}
	}
	slot := entitySlotName(def)
	if slot == "" {
		return it, contracts.Narrowing{}
	}
	if cur, ok := it.Slots[slot]; ok && cur.Entity != nil {
		return narrowByParent(it, slot, cur.Entity, cls.Candidates, parent, lineage)
	}
	return narrowByScope(it, slot, cls.Candidates, pr, pol, lineage)
}

func entitySlotName(def intent.Def) string {
	for _, sd := range def.Slots {
		if sd.From == "entity" {
			return sd.Name
		}
	}
	return ""
}

func narrowByParent(it contracts.Intent, slot string, cur *contracts.EntityRef, candidates []contracts.EntityRef, parent ParentType, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	if parent.Type == "" || cur.Type != parent.Type {
		return it, contracts.Narrowing{}
	}
	var keep []contracts.EntityRef
	for _, c := range candidates {
		if slices.Contains(lineage(c), cur.Key) {
			keep = append(keep, c)
		}
	}
	nar := contracts.Narrowing{
		Slot: slot, By: parent.Type, ByLabel: parent.Label,
		Before: keysOf(candidates), After: keysOf(keep),
	}
	slots := maps.Clone(it.Slots)
	if len(keep) != 1 {
		delete(slots, slot)
		it.Slots = slots
		it.Missing = append(slices.Clone(it.Missing), slot)
		return it, nar
	}
	return assignNarrowedSlot(it, slots, slot, keep[0], nar)
}

func narrowByScope(it contracts.Intent, slot string, candidates []contracts.EntityRef, pr contracts.Principal, pol policy.Policy, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	var keep []contracts.EntityRef
	for _, c := range candidates {
		if pol.InScope(pr, lineage(c)) {
			keep = append(keep, c)
		}
	}
	nar := contracts.Narrowing{
		Slot: slot, By: contracts.NarrowByScope,
		Before: keysOf(candidates), After: keysOf(keep),
	}
	if len(keep) != 1 {
		return it, nar
	}
	it.Missing = slices.DeleteFunc(slices.Clone(it.Missing), func(m string) bool { return m == slot })
	slots := make(map[string]contracts.Slot, len(it.Slots)+1)
	maps.Copy(slots, it.Slots)
	return assignNarrowedSlot(it, slots, slot, keep[0], nar)
}

func assignNarrowedSlot(it contracts.Intent, slots map[string]contracts.Slot, slot string, ref contracts.EntityRef, nar contracts.Narrowing) (contracts.Intent, contracts.Narrowing) {
	slots[slot] = contracts.Slot{Name: slot, Entity: &ref}
	it.Slots = slots
	nar.Chosen = ref.Key
	return it, nar
}

func keysOf(refs []contracts.EntityRef) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Key
	}
	return out
}
