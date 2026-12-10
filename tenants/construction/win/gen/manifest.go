package gen

type obsEntry struct {
	Tenant   string `json:"tenant"`
	Key      string `json:"key"`
	WorldID  string `json:"world_id,omitempty"`
	Expect   string `json:"expect"`
	Entity   string `json:"entity"`
	Semantic string `json:"semantic"`
	Source   string `json:"source"`
	On       string `json:"on"`
	ValueL   string `json:"value_l"`
	Approx   bool   `json:"approx"`
}

type quarEntry struct {
	Tenant  string `json:"tenant"`
	Key     string `json:"key"`
	WorldID string `json:"world_id,omitempty"`
	Expect  string `json:"expect"`
	Reason  string `json:"reason"`
}

func entryFor(tenant, key string, r record) any {
	if r.quarantined() {
		return quarEntry{Tenant: tenant, Key: key, WorldID: r.ID, Expect: "quarantine", Reason: r.Reason}
	}
	return obsEntry{Tenant: tenant, Key: key, WorldID: r.ID, Expect: "observation", Entity: r.Entity,
		Semantic: r.Semantic, Source: r.Source, On: r.On, ValueL: r.ValueL, Approx: r.Approx}
}

func baseEntry(tenant, file, id, entity, semantic, source, on, valueL, reason string) any {
	key := file + "#" + id
	if reason != "" {
		return quarEntry{Tenant: tenant, Key: key, Expect: "quarantine", Reason: reason}
	}
	return obsEntry{Tenant: tenant, Key: key, Expect: "observation", Entity: entity,
		Semantic: semantic, Source: source, On: on, ValueL: valueL}
}
