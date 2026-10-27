package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// I1 đầu–cuối trên PG: `eais ingest` thay toàn bộ dữ liệu của tenant, nên lần nạp có nguồn đã khai mà mất tệp (bỏ sensor.csv) phải thoát
// khác 0, nói nguồn và tệp thiếu, và để nguyên fact cũ của nguồn đó trong kho. Trước bản sửa: thoát 0, không cảnh báo, mất mọi fact cảm biến.
func TestNapThieuTepNguonKhongXoaDuLieuCu(t *testing.T) {
	st, _ := openPG(t)
	tn := uniqTenant("nap-thieu-tep")
	packDir, dataRoot := tenantFixtures(t, tn)
	if code, out, errs := runCLI("ingest", "-pack", packDir, "-data", dataRoot); code != 0 {
		t.Fatalf("lần nạp đủ tệp = %d:\n%s%s", code, out, errs)
	}
	ctx := contracts.WithTenant(context.Background(), contracts.TenantID(tn))
	from, to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	before, err := st.Facts(ctx, "measured_consumption", nil, from, to)
	if err != nil || len(before) == 0 {
		t.Fatalf("sau lần nạp đủ tệp phải có fact cảm biến: %d (%v)", len(before), err)
	}
	if err := os.Remove(filepath.Join(dataRoot, tn, "sensor.csv")); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runCLI("ingest", "-pack", packDir, "-data", dataRoot)
	if code == 0 || !strings.Contains(errs, "fuel_sensor") || !strings.Contains(errs, "sensor.csv") {
		t.Fatalf("nạp khi thiếu sensor.csv = %d, muốn khác 0 và nêu nguồn fuel_sensor, tệp sensor.csv:\n%s%s", code, out, errs)
	}
	after, err := st.Facts(ctx, "measured_consumption", nil, from, to)
	if err != nil || len(after) != len(before) {
		t.Fatalf("fact cảm biến sau lần nạp thiếu tệp = %d (%v), muốn giữ nguyên %d", len(after), err, len(before))
	}
}
