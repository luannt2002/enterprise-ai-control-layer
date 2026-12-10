package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/commands"
)

func TestPackThatWithToolCommand(t *testing.T) {
	pack := repoPath("tenants/construction/pack")
	rt, err := tenant.Load(pack)
	if err != nil {
		t.Fatal(err)
	}
	tools, err := commands.LoadTools(pack, rt.Policy, rt.Metrics)
	if err != nil {
		t.Fatalf("tools.yaml của pack thật phải nạp được: %v", err)
	}
	if got := tools.Names(); !slices.Equal(got, []string{commands.CommandOpenDiscrepancyTicket}) {
		t.Fatalf("tool của pack thật = %v, muốn đúng [%s] (Q-P1-3: Phase 1 chỉ một lệnh)", got, commands.CommandOpenDiscrepancyTicket)
	}
	tool, _ := tools.Get(commands.CommandOpenDiscrepancyTicket)
	if tool.Capability != "tickets.create" || !slices.Equal(tool.Metrics, []string{"issue_vs_measured"}) || tool.MinAbsDiff != "0" || tool.Timeout != 0 {
		t.Fatalf("tool %+v: muốn capability tickets.create, metrics [issue_vs_measured] (Q-P1-3), min_abs_diff 0 (Q-P1-2), chưa có timeout", tool)
	}

	for role, def := range rt.Policy.Roles {
		wantCreate := role == "director" || role == "accountant" || role == "project_manager"
		if got := slices.Contains(def.Capabilities, tool.Capability); got != wantCreate {
			t.Errorf("vai %s: có %s = %v, muốn %v (Q-P1-1)", role, tool.Capability, got, wantCreate)
		}
		if wantCreate && !slices.Contains(def.Capabilities, commands.CapMetricsRead) {
			t.Errorf("vai %s có %s mà thiếu %s", role, tool.Capability, commands.CapMetricsRead)
		}
	}
}

func TestToolsYamlThresholdIsDemoOnly(t *testing.T) {
	b, err := os.ReadFile(repoPath("tenants/construction/pack/tools.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "chưa có giá trị nghiệp vụ (D-RM-03)") {
		t.Fatal(`tools.yaml phải ghi đúng chữ "chưa có giá trị nghiệp vụ (D-RM-03)" cạnh min_abs_diff (Q-P1-2)`)
	}
}

func mutatePack(t *testing.T, packDir, file, from, to string) {
	t.Helper()
	p := filepath.Join(packDir, file)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		t.Fatalf("%s không có %q để sửa", file, from)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNewAppConfigCommandHongNoKhoiLine(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		from    string
		to      string
		wantErr []string
	}{
		{"luật 1: tool không khai capability", "tools.yaml", "capability: tickets.create", `capability: ""`, []string{"open_discrepancy_ticket", "capability"}},
		{"luật 2: vai có tickets.create mà thiếu metrics.read", "policy.yaml", "driver: {capabilities: []", "driver: {capabilities: [tickets.create]", []string{"driver", "metrics.read"}},
		{"luật 3: chỉ số của tool không phải chỉ số dẫn xuất", "tools.yaml", "metrics: [issue_vs_measured]", "metrics: [issued_fuel]", []string{"issued_fuel", "dẫn xuất"}},
		{"luật 3: chỉ số của tool không khai ở metrics.yaml", "tools.yaml", "metrics: [issue_vs_measured]", "metrics: [khong_co]", []string{"khong_co"}},
		{"khoá lạ (gõ nhầm không được thành giá trị rỗng)", "tools.yaml", "capability:", "capabilty:", []string{"capabilty"}},
		{"tên tool chưa cài trong gói", "tools.yaml", "name: open_discrepancy_ticket", "name: close_ticket", []string{"close_ticket", "chưa cài"}},
		{"min_abs_diff âm vô hiệu hoá R4", "tools.yaml", `min_abs_diff: "0"`, `min_abs_diff: "-1"`, []string{"min_abs_diff"}},
		{"timeout âm", "tools.yaml", `min_abs_diff: "0"`, "min_abs_diff: \"0\"\n    timeout: -5s", []string{"timeout"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tenantID := uniqTenant("lenh-hong")
			packDir, dataRoot := tenantFixtures(t, tenantID)
			mutatePack(t, packDir, c.file, c.from, c.to)
			a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler))
			if err == nil {
				t.Fatal("cấu hình lệnh hỏng mà newApp vẫn dựng được ứng dụng: serve sẽ chạy với lệnh sai quyền")
			}
			if a != nil {
				t.Errorf("lỗi nạp thì không trả app nào, được %v", a)
			}
			for _, w := range c.wantErr {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("lỗi %q thiếu %q", err.Error(), w)
				}
			}
		})
	}
	t.Run("YAML hỏng", func(t *testing.T) {
		packDir, dataRoot := tenantFixtures(t, uniqTenant("lenh-hong"))
		if err := os.WriteFile(filepath.Join(packDir, "tools.yaml"), []byte("tools: [\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler)); err == nil || !strings.Contains(err.Error(), "tools.yaml") {
			t.Fatalf("YAML hỏng phải làm newApp lỗi và nói tên tệp, được %v", err)
		}
	})
	t.Run("đối chứng: pack nguyên vẹn dựng được", func(t *testing.T) {
		packDir, dataRoot := tenantFixtures(t, uniqTenant("lenh-hong"))
		if _, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler)); err != nil {
			t.Fatalf("pack thật phải dựng được: %v", err)
		}
	})
}

func TestNewAppWithoutToolCommandThenWarning(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(t *testing.T, packDir string)
	}{
		{"xoá tools.yaml", func(t *testing.T, d string) {
			if err := os.Remove(filepath.Join(d, "tools.yaml")); err != nil {
				t.Fatal(err)
			}
		}},
		{"đổi tên thành tools.yml", func(t *testing.T, d string) {
			if err := os.Rename(filepath.Join(d, "tools.yaml"), filepath.Join(d, "tools.yml")); err != nil {
				t.Fatal(err)
			}
		}},
		{"tools rỗng", func(t *testing.T, d string) {
			if err := os.WriteFile(filepath.Join(d, "tools.yaml"), []byte("tools: []\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			packDir, dataRoot := tenantFixtures(t, uniqTenant("lenh-trong"))
			c.edit(t, packDir)
			var buf syncBuffer
			if _, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.NewTextHandler(&buf, nil))); err != nil {
				t.Fatalf("pack không có tool lệnh vẫn phải dựng được: %v", err)
			}
			if log := buf.String(); !strings.Contains(log, "level=WARN") || !strings.Contains(log, "không có tool lệnh") {
				t.Errorf("thiếu cảnh báo khi pack không có tool lệnh: %q", log)
			}
		})
	}
	packDir, dataRoot := tenantFixtures(t, uniqTenant("lenh-co"))
	var buf syncBuffer
	if _, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.NewTextHandler(&buf, nil))); err != nil {
		t.Fatal(err)
	}
	if log := buf.String(); strings.Contains(log, "không có tool lệnh") || !strings.Contains(log, "open_discrepancy_ticket") {
		t.Errorf("pack có tool: không cảnh báo và phải liệt kê tool đã nạp, được %q", log)
	}
}

func TestServeDevConfigCommandHongNoRun(t *testing.T) {
	openPG(t)
	packDir, dataRoot := tenantFixtures(t, uniqTenant("lenh-hong"))
	mutatePack(t, packDir, "tools.yaml", "capability: tickets.create", `capability: ""`)

	rc, stdout, stderr := runCLIFor(30*time.Second, "serve", "-dev", "-addr", "127.0.0.1:0", "-pack", packDir, "-world", repoPath("tenants/construction/win/world.yaml"), "-data", dataRoot)
	if rc != 1 || !strings.Contains(stderr, "tools.yaml") || strings.Contains(stdout, "đang nghe") {
		t.Fatalf("muốn mã 1, lý do nêu tools.yaml và KHÔNG nghe cổng; được rc=%d stdout=%q stderr=%q", rc, stdout, stderr)
	}
}
