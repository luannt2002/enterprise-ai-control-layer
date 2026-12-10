package intent

import (
	"fmt"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func Compile(defs []Def, termKnown, metricKnown func(string) bool) (*Set, error) {
	var errs []string
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	seen := map[string]bool{}
	for _, d := range defs {
		if d.Name == "" {
			fail("ý định thiếu name")
			continue
		}
		if seen[d.Name] {
			fail("ý định %s khai báo hai lần", d.Name)
		}
		seen[d.Name] = true
		if !contracts.RouteKind(d.Route).Valid() {
			fail("ý định %s: route %q không thuộc 12 route", d.Name, d.Route)
		} else if !Installed(contracts.RouteKind(d.Route)) {
			fail("ý định %s: route %s chưa cài trong luồng hỏi (đã cài: %s)", d.Name, d.Route, installedList())
		}
		if d.Capability == "" && !responseOnly(contracts.RouteKind(d.Route)) {
			fail("ý định %s: route %s chạm dữ liệu/model nhưng không khai capability", d.Name, d.Route)
		}
		if len(d.Keywords) == 0 {
			fail("ý định %s không có keywords nào — luật không thể khớp", d.Name)
		}
		for _, t := range d.Terms {
			if !termKnown(t) {
				fail("ý định %s: term %q chưa khai báo trong lexicon", d.Name, t)
			}
		}
		for t, m := range d.MetricByTerm {
			if !termKnown(t) {
				fail("ý định %s: metric_by_term dùng term %q chưa khai báo", d.Name, t)
			}
			if !metricKnown(m) {
				fail("ý định %s: chỉ số %q chưa khai báo trong metrics", d.Name, m)
			}
		}
		if d.Derived != "" && !metricKnown(d.Derived) {
			fail("ý định %s: chỉ số dẫn xuất %q chưa khai báo", d.Name, d.Derived)
		}
		for _, s := range d.Slots {
			if s.From != "entity" && s.From != "period" {
				fail("ý định %s: khe %s có from %q (chỉ nhận entity|period)", d.Name, s.Name, s.From)
			}
			if s.Default != "" && s.Default != "today" && s.Default != "this_month" {
				fail("ý định %s: khe %s default %q (chỉ nhận today|this_month)", d.Name, s.Name, s.Default)
			}
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("intents không hợp lệ:\n  - %s", strings.Join(errs, "\n  - "))
	}
	s := &Set{
		defs:   defs,
		byName: make(map[string]Def, len(defs)),
		names:  make([]string, 0, len(defs)),
	}
	for _, d := range defs {
		s.byName[d.Name] = d
		s.names = append(s.names, d.Name)
		if contracts.RouteKind(d.Route) == contracts.RouteSQLQuery && !d.Weak {
			s.metricKeywords = append(s.metricKeywords, d.Keywords...)
		}
		if d.Weak {
			s.weakKeywords = append(s.weakKeywords, d.Keywords...)
		}
	}
	return s, nil
}

func topPriority(defs []Def) []string {
	best := 0
	for i, d := range defs {
		if i == 0 || d.Priority > best {
			best = d.Priority
		}
	}
	var out []string
	for _, d := range defs {
		if d.Priority == best {
			out = append(out, d.Name)
		}
	}
	return out
}

func Installed(r contracts.RouteKind) bool { return r.Implemented() }

func installedList() string {
	names := make([]string, len(contracts.ImplementedRoutes))
	for i, r := range contracts.ImplementedRoutes {
		names[i] = string(r)
	}
	return strings.Join(names, ", ")
}

func responseOnly(r contracts.RouteKind) bool {
	return r == contracts.RouteClarification || r == contracts.RouteReject
}

func (s *Set) MetricKeywords() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.metricKeywords)
}

func (s *Set) WeakKeywords() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.weakKeywords)
}

func (s *Set) Names() []string {
	if s == nil {
		return nil
	}
	return slices.Clone(s.names)
}

func (s *Set) Def(name string) (Def, bool) {
	if s == nil {
		return Def{}, false
	}
	if s.byName != nil {
		d, ok := s.byName[name]
		return d, ok
	}
	for _, d := range s.defs {
		if d.Name == name {
			return d, true
		}
	}
	return Def{}, false
}
