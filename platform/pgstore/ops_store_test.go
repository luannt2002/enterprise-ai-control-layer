package pgstore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/overlay"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/quota"
)

func TestOpsStoreGuardsAndMigrationRLS(t *testing.T) {
	var nilStore *Store
	if err := nilStore.SaveIngestJob(context.Background(), IngestJobRecord{}); err == nil {
		t.Fatal("expected error on nil store SaveIngestJob")
	}
	if _, _, err := nilStore.GetIngestJob(context.Background(), "t1", "j1"); err == nil {
		t.Fatal("expected error on nil store GetIngestJob")
	}
	if _, err := nilStore.ConsumeQuota(context.Background(), "t1", "2026-12", 1, quota.QuotaConfig{MonthlyQuota: 10}); err == nil {
		t.Fatal("expected error on nil store ConsumeQuota")
	}
	if err := nilStore.SaveConfigDraft(context.Background(), "t1", 0, overlay.ConfigBundle{}); err == nil {
		t.Fatal("expected error on nil store SaveConfigDraft")
	}
	if _, err := nilStore.PublishConfigDraft(context.Background(), "t1", 0); err == nil {
		t.Fatal("expected error on nil store PublishConfigDraft")
	}
	if _, err := nilStore.SearchVectorsTopK(context.Background(), contracts.TenantID("t1"), "sp", []float32{1, 0}, 5); err == nil {
		t.Fatal("expected error on nil store SearchVectorsTopK")
	}

	raw, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "0013_multi_replica_ops.sql"))
	if err != nil {
		t.Fatalf("read migration 0013: %v", err)
	}
	sqlText := string(raw)
	for _, tbl := range []string{"eais_ingest_jobs", "eais_quota_usage", "eais_tenant_wallets", "eais_config_versions", "eais_config_drafts"} {
		if !strings.Contains(sqlText, "ALTER TABLE "+tbl+" FORCE ROW LEVEL SECURITY;") {
			t.Fatalf("migration 0013 missing FORCE ROW LEVEL SECURITY for %s", tbl)
		}
	}
}
