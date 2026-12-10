package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func tableRecords(rows [][]string) []rawRecord {
	if len(rows) == 0 {
		return nil
	}
	head := rows[0]
	var out []rawRecord
	for _, row := range rows[1:] {
		rec := rawRecord{fields: map[string]string{}}
		var cells []string
		for i, h := range head {
			v := ""
			if i < len(row) {
				v = row[i]
			}
			rec.fields[strings.TrimSpace(h)] = v
			cells = append(cells, strings.TrimSpace(h)+"="+v)
		}
		rec.text = strings.Join(cells, ", ")
		out = append(out, rec)
	}
	return out
}

func objectRecord(o map[string]any) rawRecord {
	keys := make([]string, 0, len(o))
	for k := range o {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rec := rawRecord{fields: map[string]string{}}
	var cells []string
	for _, k := range keys {
		v := fmt.Sprint(o[k])
		rec.fields[k] = v
		cells = append(cells, k+"="+v)
	}
	rec.text = strings.Join(cells, ", ")
	return rec
}

func rawDate(s string, loc *time.Location) time.Time {
	s = strings.TrimSpace(s)
	if t, err := time.ParseInLocation("2006-01-02", s, loc); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		y, m, d := t.In(loc).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, loc)
	}
	return time.Time{}
}

type window struct{ from, to time.Time }

func loadWindows(path string, loc *time.Location) (map[string]*window, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	type entry struct {
		CaseID   string `json:"case_id"`
		B1Window *struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"b1_window"`
	}
	list, err := caseEntries[entry](path, b, func(e entry) string { return e.CaseID })
	if err != nil {
		return nil, err
	}
	out := map[string]*window{}
	for _, e := range list {
		if e.B1Window == nil {
			out[e.CaseID] = nil
			continue
		}
		from, err1 := time.ParseInLocation("2006-01-02", e.B1Window.From, loc)
		to, err2 := time.ParseInLocation("2006-01-02", e.B1Window.To, loc)
		if err1 != nil || err2 != nil || to.Before(from) {
			return nil, fmt.Errorf("%s: b1_window của %s sai: %+v", path, e.CaseID, *e.B1Window)
		}
		out[e.CaseID] = &window{from: from, to: to}
	}
	return out, nil
}

func caseEntries[T any](path string, b []byte, id func(T) string) ([]T, error) {
	var list []T
	if err := json.Unmarshal(b, &list); err != nil {
		var wrapped struct {
			Cases []T `json:"cases"`
		}
		if err2 := json.Unmarshal(b, &wrapped); err2 != nil {
			return nil, fmt.Errorf("%s: không phải mảng ca hay object có \"cases\": %w", path, err)
		}
		list = wrapped.Cases
	}
	seen := map[string]bool{}
	for _, e := range list {
		switch k := id(e); {
		case k == "":
			return nil, fmt.Errorf("%s: có mục thiếu case_id", path)
		case seen[k]:
			return nil, fmt.Errorf("%s: case_id %s xuất hiện hai lần", path, k)
		default:
			seen[k] = true
		}
	}
	return list, nil
}

type caseTruth struct {
	Entities []string `json:"entities"`
	Period   *struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"period"`
	Value       string `json:"value"`
	OtherValues []struct {
		Value string `json:"value"`
	} `json:"other_values"`
	RecordIDs []string `json:"record_ids"`
}

func loadTruths(path string) (map[string]*caseTruth, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	type entry struct {
		CaseID string     `json:"case_id"`
		Truth  *caseTruth `json:"truth"`
	}
	list, err := caseEntries[entry](path, b, func(e entry) string { return e.CaseID })
	if err != nil {
		return nil, err
	}
	out := map[string]*caseTruth{}
	for _, e := range list {
		if e.Truth == nil {
			continue
		}
		if p := e.Truth.Period; p != nil {
			_, err1 := time.Parse("2006-01-02", p.From)
			_, err2 := time.Parse("2006-01-02", p.To)
			if err1 != nil || err2 != nil {
				return nil, fmt.Errorf("%s: truth.period của %s không ở dạng YYYY-MM-DD", path, e.CaseID)
			}
		}
		out[e.CaseID] = e.Truth
	}
	return out, nil
}

type genRecord struct {
	Tenant  string `json:"tenant"`
	Key     string `json:"key"`
	WorldID string `json:"world_id"`
	Entity  string `json:"entity"`
	On      string `json:"on"`
	ValueL  string `json:"value_l"`
}

func loadGenRecords(path string) ([]genRecord, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var gm struct {
		Records []genRecord `json:"records"`
	}
	if err := json.Unmarshal(b, &gm); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(gm.Records) == 0 {
		return nil, fmt.Errorf("%s: không có bản ghi nào — bộ đếm sẽ đếm oan mọi số của dữ liệu nền", path)
	}
	return gm.Records, nil
}

func perCaseNumbers(casesPath, genManifest, tenantID string) (map[string][]string, error) {
	truths, err := loadTruths(casesPath)
	if err != nil {
		return nil, err
	}
	recs, err := loadGenRecords(genManifest)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for id, t := range truths {
		var from, to string
		if t.Period != nil {
			from, to = t.Period.From, t.Period.To
		}
		ids, ents := map[string]bool{}, map[string]bool{}
		for _, x := range t.RecordIDs {
			ids[x] = true
		}
		for _, x := range t.Entities {
			ents[x] = true
		}
		var nums []string
		if t.Value != "" {
			nums = append(nums, t.Value)
		}
		for _, o := range t.OtherValues {
			if o.Value != "" {
				nums = append(nums, o.Value)
			}
		}
		for _, r := range recs {
			if r.Tenant != tenantID || r.ValueL == "" {
				continue
			}
			inPeriod := t.Period != nil && ents[r.Entity] && r.On >= from && r.On <= to
			if ids[r.Key] || (r.WorldID != "" && ids[r.WorldID]) || inPeriod {
				nums = append(nums, r.ValueL)
			}
		}
		out[id] = nums
	}
	return out, nil
}
