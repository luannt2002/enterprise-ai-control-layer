package overlay

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"sync"
	"time"
)

var (
	ErrVersionConflict = errors.New("overlay: stale base version")
	ErrVersionNotFound = errors.New("overlay: version not found")
	ErrNoDraft         = errors.New("overlay: no active draft")
)

type ConfigBundle struct {
	Instructions string         `json:"instructions,omitempty"`
	Temperature  *float64       `json:"temperature,omitempty"`
	MaxTokens    int            `json:"max_tokens,omitempty"`
	Extra        map[string]any `json:"extra,omitempty"`
}

func (b ConfigBundle) Clone() ConfigBundle {
	out := b
	if b.Temperature != nil {
		v := *b.Temperature
		out.Temperature = &v
	}
	if b.Extra != nil {
		out.Extra = maps.Clone(b.Extra)
	}
	return out
}

func (b ConfigBundle) Digest() string {
	raw, _ := json.Marshal(b)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:16]
}

type FieldDiff struct {
	Field  string `json:"field"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

func DiffBundles(a, b ConfigBundle) []FieldDiff {
	var out []FieldDiff
	if a.Instructions != b.Instructions {
		out = append(out, FieldDiff{Field: "instructions", Before: a.Instructions, After: b.Instructions})
	}
	if !floatPtrEqual(a.Temperature, b.Temperature) {
		out = append(out, FieldDiff{Field: "temperature", Before: a.Temperature, After: b.Temperature})
	}
	if a.MaxTokens != b.MaxTokens {
		out = append(out, FieldDiff{Field: "max_tokens", Before: a.MaxTokens, After: b.MaxTokens})
	}
	keys := make([]string, 0, len(a.Extra)+len(b.Extra))
	seen := make(map[string]struct{}, len(a.Extra)+len(b.Extra))
	for k := range a.Extra {
		seen[k] = struct{}{}
		keys = append(keys, k)
	}
	for k := range b.Extra {
		if _, ok := seen[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		av, _ := json.Marshal(a.Extra[k])
		bv, _ := json.Marshal(b.Extra[k])
		if string(av) != string(bv) {
			out = append(out, FieldDiff{Field: "extra." + k, Before: a.Extra[k], After: b.Extra[k]})
		}
	}
	return out
}

func floatPtrEqual(a, b *float64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type ContextOverlay struct {
	Bundle          ConfigBundle
	SkipSideEffects bool
	DraftBaseVer    int
}

type overlayCtxKey struct{}

func WithOverlay(ctx context.Context, ov ContextOverlay) context.Context {
	return context.WithValue(ctx, overlayCtxKey{}, ov)
}

func FromContext(ctx context.Context) (ContextOverlay, bool) {
	if ctx == nil {
		return ContextOverlay{}, false
	}
	ov, ok := ctx.Value(overlayCtxKey{}).(ContextOverlay)
	return ov, ok
}

var (
	hexTestSenderRe  = regexp.MustCompile(`^[0-9a-f]{32}$`)
	allDigitsRe      = regexp.MustCompile(`^[0-9]+$`)
)

func IsTestSenderID(senderID string) bool {
	return hexTestSenderRe.MatchString(senderID) && !allDigitsRe.MatchString(senderID)
}

func ShouldActivateDraftOverlay(headerMode string, validInternalKey bool, senderID string) bool {
	return headerMode == "draft" && validInternalKey && IsTestSenderID(senderID)
}

type VersionSnapshot struct {
	Version   int          `json:"version"`
	Bundle    ConfigBundle `json:"bundle"`
	Source    string       `json:"source"`
	CreatedAt time.Time    `json:"created_at"`
}

type Draft struct {
	BaseVersion int          `json:"base_version"`
	Bundle      ConfigBundle `json:"bundle"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type VersionStore struct {
	mu       sync.RWMutex
	versions map[string][]VersionSnapshot
	drafts   map[string]*Draft
}

func NewVersionStore() *VersionStore {
	return &VersionStore{
		versions: make(map[string][]VersionSnapshot),
		drafts:   make(map[string]*Draft),
	}
}

func (s *VersionStore) SaveDraft(tenantID string, baseVersion int, bundle ConfigBundle) (Draft, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := len(s.versions[tenantID])
	if baseVersion != cur {
		return Draft{}, ErrVersionConflict
	}
	d := Draft{BaseVersion: baseVersion, Bundle: bundle.Clone(), UpdatedAt: time.Now().UTC()}
	s.drafts[tenantID] = &d
	return d, nil
}

func (s *VersionStore) PublishDraft(tenantID string, expectedBase int) (VersionSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.drafts[tenantID]
	if !ok {
		return VersionSnapshot{}, ErrNoDraft
	}
	cur := len(s.versions[tenantID])
	if expectedBase != cur || d.BaseVersion != cur {
		return VersionSnapshot{}, ErrVersionConflict
	}
	snap := VersionSnapshot{
		Version:   cur + 1,
		Bundle:    d.Bundle.Clone(),
		Source:    "publish",
		CreatedAt: time.Now().UTC(),
	}
	s.versions[tenantID] = append(s.versions[tenantID], snap)
	delete(s.drafts, tenantID)
	return snap, nil
}

func (s *VersionStore) Rollback(tenantID string, targetVersion int) (VersionSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.versions[tenantID]
	if targetVersion <= 0 || targetVersion > len(list) {
		return VersionSnapshot{}, ErrVersionNotFound
	}
	src := list[targetVersion-1]
	snap := VersionSnapshot{
		Version:   len(list) + 1,
		Bundle:    src.Bundle.Clone(),
		Source:    "rollback",
		CreatedAt: time.Now().UTC(),
	}
	s.versions[tenantID] = append(list, snap)
	return snap, nil
}

func (s *VersionStore) Current(tenantID string) (VersionSnapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.versions[tenantID]
	if len(list) == 0 {
		return VersionSnapshot{}, false
	}
	snap := list[len(list)-1]
	snap.Bundle = snap.Bundle.Clone()
	return snap, true
}
