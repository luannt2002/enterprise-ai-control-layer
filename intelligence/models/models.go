package models

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Request struct {
	Question string
	Evidence []contracts.Evidence

	Hybrid bool

	Secret bool

	Expert bool

	Role string
}

type Gateway interface {
	Generate(ctx context.Context, req Request) (contracts.Draft, error)
}

type Extractive struct {
	mu    sync.Mutex
	calls int
}

func (m *Extractive) Generate(_ context.Context, req Request) (contracts.Draft, error) {
	m.mu.Lock()
	m.calls++
	m.mu.Unlock()
	if len(req.Evidence) == 0 {
		return contracts.Draft{Model: "extractive", Verbatim: true}, nil
	}
	e := req.Evidence[0]
	d := contracts.Draft{Text: e.Text, Model: "extractive", Verbatim: true, Claims: []contracts.Claim{{Text: e.Text, EvidenceIDs: []string{e.ID}}}}
	head, skipped := strings.Split(e.Text, "\n"), false
	for _, x := range req.Evidence[1:] {
		lines, n := strings.Split(x.Text, "\n"), 0
		for n < len(head) && n < len(lines)-1 && lines[n] == head[n] {
			n++
		}
		rest := strings.Join(lines[n:], "\n")
		if n == 0 || !lead(lines[n-1]) || strings.TrimSpace(rest) == "" || x.Source.DocumentID != e.Source.DocumentID ||
			x.Source.DocumentVersion != e.Source.DocumentVersion {
			continue
		}
		if slices.ContainsFunc(x.Values, func(v contracts.Value) bool {
			return v.Kind == contracts.ValueQuantity || v.Kind == contracts.ValueMoney
		}) {
			skipped = true
			continue
		}
		d.Text += "\n" + rest
		d.Claims = append(d.Claims, contracts.Claim{Text: rest, EvidenceIDs: []string{x.ID}})
	}
	if skipped {
		d.Text += "\n" + skippedNote
	}
	return d, nil
}

const skippedNote = "(Còn mục khác của danh sách này bị bỏ qua vì mang số liệu không trích từ tài liệu được — xem nguyên văn tài liệu.)"

func lead(l string) bool {
	l = strings.TrimSpace(l)
	return strings.HasSuffix(l, ":") || strings.HasSuffix(l, "：")
}

func (m *Extractive) Calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

func (m *Extractive) Reset() {
	m.mu.Lock()
	m.calls = 0
	m.mu.Unlock()
}

func FromConfig(provider string) (Gateway, error) {
	switch provider {
	case "", "extractive":
		return &Extractive{}, nil
	}
	return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("provider model %q chưa được hỗ trợ", provider))
}
