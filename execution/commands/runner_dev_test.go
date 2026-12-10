package commands

import (
	"os"
	"testing"
)

func loadDev(t *testing.T) (*caseSet, *worlds) {
	t.Helper()
	cs, err := loadCaseSet(devCfg().Cases)
	if err != nil {
		t.Fatal(err)
	}
	return cs, loadDevWorld(t)
}

func reportPath(label string) string {
	if p := os.Getenv("EAIS_CHAY_BAO_CAO"); p != "" {
		return p + "-" + label + ".json"
	}
	return ""
}

func TestCasePhatTrienDropSmall(t *testing.T) {
	cs, wd := loadDev(t)
	rp := runCaseSet(t, cs, wd, newMemBackend(wd))
	t.Log("\n" + rp.render())
	writeReport(t, reportPath(rp.Backend), []*chayReport{rp})
}

func TestCaPhatTrienPG(t *testing.T) {
	cs, wd := loadDev(t)
	e := newScratchEnv(t, "chay")
	be := newPGBackend(e, wd)
	for _, tn := range wd.order {
		if err := be.loadData(tn); err != nil {
			t.Fatalf("nạp dữ liệu hạt giống của %s vào PG: %v", tn, err)
		}
	}
	rp := runCaseSet(t, cs, wd, be)
	t.Log("\n" + rp.render())
	writeReport(t, reportPath(rp.Backend), []*chayReport{rp})
}
