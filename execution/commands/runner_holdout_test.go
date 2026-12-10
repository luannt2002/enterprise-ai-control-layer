//go:build giulai

package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDropRunHoldout(t *testing.T) {
	need := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			t.Fatalf("thiếu biến môi trường %s (xem chú thích đầu tệp)", name)
		}
		return v
	}
	cfg := chayCfg{
		Cases:        need("EAIS_GIULAI_CA"),
		World:        need("EAIS_GIULAI_THEGIOI"),
		WantCasesSHA: need("EAIS_GIULAI_SHA256_CA"),
		WantWorldSHA: need("EAIS_GIULAI_SHA256_THEGIOI"),
		Pack:         os.Getenv("EAIS_GIULAI_PACK"),
		Overlay:      os.Getenv("EAIS_GIULAI_OVERLAY"),
		Seed:         42,
	}
	if cfg.Pack == "" {
		cfg.Pack = filepath.Join("..", "..", "tenants", "construction", "pack")
	}
	sum, err := fileSHA(cfg.Cases)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkWantSHA("tệp ca", sum, cfg.WantCasesSHA); err != nil {
		t.Fatal(err)
	}
	cs, err := loadCaseSet(cfg.Cases)
	if err != nil {
		t.Fatal(err)
	}
	wd, err := worldFor(cfg)
	if err != nil {
		t.Fatal(err)
	}
	nen := os.Getenv("EAIS_GIULAI_NEN")
	if nen == "" {
		nen = "ca-hai"
	}
	var reports []*chayReport
	if nen == "bonho" || nen == "ca-hai" {
		t.Run("bo_nho", func(t *testing.T) {
			reports = append(reports, runCaseSet(t, cs, wd, newMemBackend(wd)))
		})
	}
	if nen == "pg" || nen == "ca-hai" {
		t.Run("pg", func(t *testing.T) {
			admin, app := os.Getenv("EAIS_PG_ADMIN_DSN"), os.Getenv("EAIS_PG_DSN")
			if admin == "" || app == "" {
				t.Fatal("nền pg cần EAIS_PG_ADMIN_DSN và EAIS_PG_DSN (PG riêng của lần chạy): thiếu thì ca ĐỎ, không bỏ qua")
			}
			e := newScratchEnv(t, "giulai")
			be := newPGBackend(e, wd)
			for _, tn := range wd.order {
				if err := be.loadData(tn); err != nil {
					t.Fatalf("nạp dữ liệu hạt giống của %s vào PG: %v", tn, err)
				}
			}
			reports = append(reports, runCaseSet(t, cs, wd, be))
		})
	}
	if nen != "bonho" && nen != "pg" && nen != "ca-hai" {
		t.Fatalf("EAIS_GIULAI_NEN %q không hợp lệ (bonho | pg | ca-hai)", nen)
	}
	for _, r := range reports {
		t.Log("\n" + r.render())
	}
	if p := os.Getenv("EAIS_GIULAI_BAO_CAO"); p != "" {
		for _, r := range reports {
			writeReport(t, p+"-"+r.Backend+".json", []*chayReport{r})
		}
	}
}
