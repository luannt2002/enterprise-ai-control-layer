package gen

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
)

func Generate(worldPath, outDir, profile string, seed uint64) error {
	spec, ok := profiles[profile]
	if !ok {
		return fmt.Errorf("hồ sơ %q không hợp lệ: chỉ nhận functional hoặc smoke", profile)
	}
	w, err := loadWorld(worldPath)
	if err != nil {
		return err
	}
	if err := checkBaseNames(w, spec.devices); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	owned := []string{"manifest.json", "variants"}
	for _, t := range w.Tenants {
		owned = append(owned, t.ID)
	}
	for _, p := range owned {
		if err := os.RemoveAll(filepath.Join(outDir, p)); err != nil {
			return err
		}
	}

	worldDates := map[string]bool{}
	for _, r := range w.Records {
		worldDates[r.On] = true
	}
	head := fmt.Sprintf("{\"version\": 1, \"reference_date\": %q, \"profile\": %q, \"seed\": %d,\n \"records\": ", w.ReferenceDate, profile, seed)
	man, err := newJSONArray(filepath.Join(outDir, "manifest.json"), head, "}\n")
	if err != nil {
		return err
	}
	for i, t := range w.Tenants {
		in := tenantInput{def: t, records: w.recordsOf(t.ID), docs: w.docsOf(t.ID), ref: w.ref}
		if i == 0 {
			in.base = &baseSpec{tenant: t.ID, devices: spec.devices, days: spec.days, ref: w.ref, skip: worldDates, rng: rand.New(rand.NewPCG(seed, 0x57494e))}
		}
		if err := writeTenant(filepath.Join(outDir, t.ID), in, man.add); err != nil {
			_ = man.close()
			return fmt.Errorf("tenant %s: %w", t.ID, err)
		}
	}
	if err := man.close(); err != nil {
		return err
	}
	return writeVariants(w, outDir)
}
