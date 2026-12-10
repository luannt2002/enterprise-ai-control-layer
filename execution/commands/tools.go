package commands

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
)

type Tool struct {
	Name       string   `yaml:"name"`
	Capability string   `yaml:"capability"`
	Metrics    []string `yaml:"metrics"`

	MinAbsDiff string `yaml:"min_abs_diff"`

	Timeout time.Duration `yaml:"timeout"`
}

type toolsFile struct {
	Tools []Tool `yaml:"tools"`
}

var installedCommands = []string{CommandOpenDiscrepancyTicket}

type Tools struct{ list []Tool }

func (t *Tools) Get(name string) (Tool, bool) {
	if t == nil {
		return Tool{}, false
	}
	i := slices.IndexFunc(t.list, func(x Tool) bool { return x.Name == name })
	if i < 0 {
		return Tool{}, false
	}
	return t.list[i], true
}

func (t *Tools) Names() []string {
	if t == nil {
		return nil
	}
	names := make([]string, 0, len(t.list))
	for _, x := range t.list {
		names = append(names, x.Name)
	}
	return names
}

func LoadTools(packDir string, policy policy.Policy, catalog *sourceoftruth.Catalog) (*Tools, error) {
	if catalog == nil {
		return nil, errors.New("LoadTools: thiếu danh mục chỉ số (metrics.yaml) để kiểm chéo luật 3")
	}
	var tf toolsFile
	if err := decodeStrict(filepath.Join(packDir, "tools.yaml"), &tf); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &Tools{}, nil
		}
		return nil, fmt.Errorf("pack %s: tools.yaml không hợp lệ:\n  - %w", packDir, err)
	}
	var problems []string
	seen := map[string]bool{}
	for i := range tf.Tools {
		t := &tf.Tools[i]
		label := t.Name
		switch {
		case t.Name == "":
			label = fmt.Sprintf("#%d", i+1)
			problems = append(problems, fmt.Sprintf("tool %s: thiếu name", label))
		case seen[t.Name]:
			problems = append(problems, fmt.Sprintf("tool %s: tên trùng", label))
		case !slices.Contains(installedCommands, t.Name):
			problems = append(problems, fmt.Sprintf("tool %s: chưa cài trong gói (đã cài: %s)", label, strings.Join(installedCommands, ", ")))
		}
		seen[t.Name] = true
		if t.MinAbsDiff == "" {
			t.MinAbsDiff = "0"
		}
		problems = append(problems, t.problems(label, policy, catalog)...)
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("pack %s: tools.yaml không hợp lệ:\n  - %s", packDir, strings.Join(problems, "\n  - "))
	}
	return &Tools{list: tf.Tools}, nil
}

func (t Tool) problems(label string, policy policy.Policy, catalog *sourceoftruth.Catalog) []string {
	var out []string
	bad := func(format string, a ...any) {
		out = append(out, fmt.Sprintf("tool %s: ", label)+fmt.Sprintf(format, a...))
	}
	if t.Capability == "" {
		bad("không khai capability (quên khai không được biến thành ai cũng được)")
	} else {
		for _, role := range slices.Sorted(maps.Keys(policy.Roles)) {
			caps := policy.Roles[role].Capabilities
			if slices.Contains(caps, t.Capability) && !slices.Contains(caps, CapMetricsRead) {
				bad("vai %s có %s mà thiếu %s (phiếu không được là đường vòng quyền đọc)", role, t.Capability, CapMetricsRead)
			}
		}
	}
	if len(t.Metrics) == 0 {
		bad("danh sách metrics rỗng")
	}
	for _, m := range t.Metrics {
		if _, derived := catalog.Derived(m); !derived {
			bad("chỉ số %q không phải chỉ số dẫn xuất đã khai ở metrics.yaml", m)
		}
	}
	if msg := minAbsDiffProblem(t.MinAbsDiff); msg != "" {
		bad("min_abs_diff %s", msg)
	}
	if t.Timeout < 0 {
		bad("timeout %s không được âm", t.Timeout)
	}
	return out
}

func minAbsDiffProblem(v string) string {
	n, ok := decimal.Parse(v)
	switch {
	case !ok:
		return fmt.Sprintf("%q không phải số", v)
	case n.Sign() < 0:
		return fmt.Sprintf("%q không được âm", v)
	}
	return ""
}

func decodeStrict(path string, out any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s: tệp rỗng", path)
		}
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
