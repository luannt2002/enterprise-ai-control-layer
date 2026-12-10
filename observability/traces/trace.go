package traces

import (
	"sync"
	"time"
)

type Span struct {
	Name string `json:"name"`
	Ms   int64  `json:"ms"`
}

type Trace struct {
	mu    sync.Mutex
	spans []Span
	start time.Time
	now   func() time.Time
}

func New(now func() time.Time) *Trace {
	if now == nil {
		now = time.Now
	}
	return &Trace{start: now(), now: now}
}

func Measure[T any](t *Trace, name string, fn func() (T, error)) (T, error) {
	s := t.now()
	v, err := fn()
	t.add(name, t.now().Sub(s))
	return v, err
}

func Measure2[T any](t *Trace, name string, fn func() (T, bool)) (T, bool) {
	s := t.now()
	v, ok := fn()
	t.add(name, t.now().Sub(s))
	return v, ok
}

func (t *Trace) Do(name string, fn func() error) error {
	s := t.now()
	err := fn()
	t.add(name, t.now().Sub(s))
	return err
}

func (t *Trace) add(name string, d time.Duration) {
	t.mu.Lock()
	t.spans = append(t.spans, Span{Name: name, Ms: d.Milliseconds()})
	t.mu.Unlock()
}

func (t *Trace) Spans() []Span {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Span(nil), t.spans...)
}

func (t *Trace) TotalMs() int64 { return t.now().Sub(t.start).Milliseconds() }

func (t *Trace) Unaccounted() int64 {
	var sum int64
	for _, s := range t.Spans() {
		sum += s.Ms
	}
	if u := t.TotalMs() - sum; u > 0 {
		return u
	}
	return 0
}
