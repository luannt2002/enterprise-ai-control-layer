package pgstore

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type stubVectorBackend struct {
	called bool
}

func (s *stubVectorBackend) Load(_ context.Context, _ pgx.Tx, _ string) (map[string][]float32, []string, error) {
	s.called = true
	return map[string][]float32{}, nil, nil
}
func (s *stubVectorBackend) Upsert(_ context.Context, _ pgx.Tx, _ contracts.TenantID, _ string, _ []VectorRecord) error {
	s.called = true
	return nil
}
func (s *stubVectorBackend) PruneUnused(_ context.Context, _ pgx.Tx, _ contracts.TenantID, _ string, _ []string) (int, error) {
	return 0, nil
}
func (s *stubVectorBackend) PruneOtherSpaces(_ context.Context, _ pgx.Tx, _ contracts.TenantID, _ string) (int, error) {
	return 0, nil
}

func TestStoreVectorBackendDefaultsAndAllowsOCPOverride(t *testing.T) {
	st := &Store{}
	if _, ok := st.vectors().(ArrayVectorBackend); !ok {
		t.Fatalf("expected default ArrayVectorBackend, got %T", st.vectors())
	}
	custom := &stubVectorBackend{}
	st.VectorBackend = custom
	if _, _, err := st.vectors().Load(context.Background(), nil, "s1"); err != nil || !custom.called {
		t.Fatalf("expected custom VectorBackend override to be invoked")
	}
}
