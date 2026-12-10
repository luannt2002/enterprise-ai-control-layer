package main

import (
	"flag"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/evals"
	"github.com/luannt2002/enterprise-ai-control-layer/evals/baseline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"math"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
)

const blockedLine = "G7: CHẶN — chưa có model thật; đây là chạy thử ống nối bằng model giả tất định, KHÔNG phải bằng chứng G7"

const scorerFrozen = false

const (
	contractThinking = "between_tools"
	contractEffort   = "medium"

	contractBudgetUSD = 15.0

	contractMaxTokens  = 1024
	contractMaxRetries = 2

	contractSmoke = 3
)

const (
	officialEndpointSHA256 = "85f13dfe69cdbb330d13438aeb5c3242dfa646d8a5e4e28ac81e7056b6ee2fb4"
	contractModelSHA256    = "c13e66682022f86247ee30b2336ba8d28a498e2b2f683b85dd5290315ceb7949"
)

func contractModel() string {
	if m := os.Getenv("EAIS_G7_MODEL"); textSHA256(m) == contractModelSHA256 {
		return m
	}
	return ""
}

func officialEndpoint() string {
	if e := os.Getenv("EAIS_G7_ENDPOINT"); textSHA256(canonEndpoint(e)) == officialEndpointSHA256 {
		return e
	}
	return ""
}

func priceTable() (map[string][2]float64, error) {
	out := map[string][2]float64{}
	for i, part := range strings.Split(os.Getenv("EAIS_G7_PRICES"), ";") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		model, prices, ok := strings.Cut(part, "=")
		in, outp, ok2 := strings.Cut(prices, "/")
		model = strings.TrimSpace(model)
		a, errA := strconv.ParseFloat(strings.TrimSpace(in), 64)
		b, errB := strconv.ParseFloat(strings.TrimSpace(outp), 64)
		_, dup := out[model]

		if !ok || !ok2 || model == "" || dup || errA != nil || errB != nil || !(a >= 0) || !(b >= 0) || math.IsInf(a, 0) || math.IsInf(b, 0) {
			return nil, fmt.Errorf("EAIS_G7_PRICES mục thứ %d: phải là model=giá vào/giá ra (USD / triệu token, số không âm), model không trùng", i+1)
		}
		out[model] = [2]float64{a, b}
	}
	return out, nil
}

const (
	unfrozenLine  = "G7: CHẶN — bộ chấm nội dung chưa đóng băng (ADR-0007; bộ chấm v1 đã bị phá); KHÔNG phải bằng chứng G7"
	fullGradeLine = "G7: CHẶN — -grade full chấm cả nhãn kiến trúc của EAIS, chỉ để chẩn đoán; KHÔNG phải tiêu chí G7"
)

type verdictInput struct {
	pass, fake, dry, frozen, contentGrade, contractParams bool
}

func verdict(rule string, in verdictInput) (string, int) {
	switch {
	case in.fake:
		return "phán quyết theo luật: " + rule + "\n" + blockedLine, 2
	case in.dry:
		return "phán quyết theo luật: " + rule + "\n" + dryLine, 2
	case !in.frozen:
		return "phán quyết theo luật: " + rule + "\n" + unfrozenLine, 2
	case !in.contentGrade:
		return "phán quyết theo luật: " + rule + "\n" + fullGradeLine, 2
	case !in.contractParams:
		return "phán quyết theo luật: " + rule + "\n" + paramsLine(), 2
	case in.pass:
		return "G7: " + rule, 0
	}
	return "G7: " + rule, 1
}

func paramsLine() string {
	return "G7: CHẶN — model / tham số khác hợp đồng §4 (" + contractModel() + ", thinking " + contractThinking + ", effort " + contractEffort + "); KHÔNG phải bằng chứng G7"
}

func isOfficialEndpoint(raw string) bool {
	return officialEndpoint() != "" && textSHA256(canonEndpoint(raw)) == officialEndpointSHA256
}

func canonEndpoint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Port() != "" && u.Port() != "443") {
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
}

const dryLine = "G7: CHẠY KHÔ — endpoint không phải API chính thức của nhà cung cấp; KHÔNG phải bằng chứng G7"

var quantityUnits = []string{"L", "lít", "lit", "m3", "m³", "khối"}

const (
	gradeContent = "content"
	gradeFull    = "full"
)

type config struct {
	data, pack, world, cases, tenant, provider, grade string
	systems, manifest, out, contract                  string
	k, topK, smoke                                    int
	pilot                                             bool
	budget                                            float64
}

func main() {
	var cfg config
	flag.StringVar(&cfg.data, "data", "", "thư mục dữ liệu do bộ sinh xuất ra")
	flag.StringVar(&cfg.pack, "pack", "tenants/construction/pack", "pack của tenant")
	flag.StringVar(&cfg.world, "world", "tenants/construction/win/world.yaml", "world.yaml")
	flag.StringVar(&cfg.cases, "cases", "tenants/construction/win/cases-*.yaml", "các tệp ca WIN")
	flag.StringVar(&cfg.tenant, "tenant", "abc-infra", "tenant được chấm")
	flag.IntVar(&cfg.k, "k", evals.G7MinRuns, "số lượt mỗi hệ")
	flag.IntVar(&cfg.topK, "topk", baseline.DefaultTopK, "số đoạn baseline RAG đưa cho model mỗi câu hỏi")
	flag.StringVar(&cfg.grade, "grade", gradeContent, `cách chấm từng ca: "content" (theo nội dung câu trả lời, mặc định) hoặc "full" (nguyên kết quả RunWin)`)
	flag.StringVar(&cfg.provider, "provider", "", `provider model, ghi đè EAIS_MODEL_PROVIDER; rỗng hoặc "extractive" = model giả tất định, G7 CHẶN`)
	flag.StringVar(&cfg.systems, "systems", sysB2Plus+","+sysB1, `baseline so với EAIS, phân cách dấu phẩy: "b2plus", "b1" (cổng); "b2", "b2pp", "b2oracle" (chỉ báo cáo)`)
	flag.StringVar(&cfg.manifest, "manifest", "", "hồ sơ ca có b1_window của từng ca (bắt buộc cho B1)")
	flag.StringVar(&cfg.out, "out", "", "thư mục ghi bằng chứng thô: manifest.json, raw-runs.jsonl, scored.jsonl, aggregate.json, failures.jsonl, cost.json, ket-qua.md")
	flag.StringVar(&cfg.contract, "contract", "docs/g7/HOP-DONG-G7.md", "hợp đồng G7 — băm vào manifest")
	flag.BoolVar(&cfg.pilot, "pilot", false, "lượt pilot (ADR-0006 §6): cần -k 5; in k của lượt chính theo luật đăng ký trước")
	flag.Float64Var(&cfg.budget, "budget", 15, "trần chi tiêu USD cho lần chạy (hợp đồng G7 §9); chạm trần thì dừng gọi model, lần chạy VÔ HIỆU")
	flag.IntVar(&cfg.smoke, "smoke", 0, "thử khói: chạy N ca đầu MỘT lượt mỗi hệ để kiểm provider nhận tham số, rồi thoát")
	flag.Parse()
	if cfg.data == "" || cfg.k < 1 || cfg.topK < 1 || cfg.smoke < 0 || (cfg.pilot && cfg.k != 5) || (cfg.grade != gradeContent && cfg.grade != gradeFull) {
		fmt.Fprintln(os.Stderr, `thiếu -data, hoặc -k < 1, hoặc -topk < 1, hoặc -smoke < 0, hoặc -pilot mà -k khác 5, hoặc -grade không phải "content" / "full"`)
		os.Exit(2)
	}
	os.Exit(run(cfg))
}

func stopBeforeModel(blocked []string, fake, free bool) bool {
	return len(blocked) > 0 && !fake && !free
}

func contractDeviations(cfg config, gw models.Gateway) []string {
	if bg, ok := gw.(*budgetGateway); ok {
		gw = bg.inner
	}
	g, ok := gw.(*models.Messages)
	if !ok {
		return []string{"không phải client model thật"}
	}
	var out []string
	if contractModel() == "" {
		out = append(out, "EAIS_G7_MODEL chưa đặt hoặc không khớp băm model của hợp đồng §4")
	}
	if g.Model != contractModel() || g.Thinking != contractThinking || g.Effort != contractEffort {
		out = append(out, fmt.Sprintf("model %q / thinking %q / effort %q, hợp đồng %q / %q / %q", g.Model, g.Thinking, g.Effort, contractModel(), contractThinking, contractEffort))
	}
	if g.MaxTokens != contractMaxTokens {
		out = append(out, fmt.Sprintf("max_tokens %d, hợp đồng %d", g.MaxTokens, contractMaxTokens))
	}
	if g.Temperature != nil {
		out = append(out, "có gửi temperature, hợp đồng: không gửi")
	}
	if g.MaxRetries != contractMaxRetries {
		out = append(out, fmt.Sprintf("thử lại %d lần, hợp đồng %d", g.MaxRetries, contractMaxRetries))
	}
	if cfg.topK != baseline.DefaultTopK {
		out = append(out, fmt.Sprintf("top-k %d, hợp đồng %d", cfg.topK, baseline.DefaultTopK))
	}
	return out
}

func preflightReal(cfg config, gw models.Gateway) []string {
	reasons := contractDeviations(cfg, gw)
	if cfg.smoke > 0 {

		if cfg.smoke > contractSmoke {
			reasons = append(reasons, fmt.Sprintf("-smoke %d: hợp đồng thử khói %d ca", cfg.smoke, contractSmoke))
		}
		if cfg.out != "" {
			if err := probeWritable(cfg.out); err != nil {
				reasons = append(reasons, "thư mục -out không ghi được: "+err.Error())
			}
		}
		return reasons
	}
	if cfg.grade != gradeContent {
		reasons = append(reasons, "-grade khác content: không phải tiêu chí G7")
	}
	if !cfg.pilot {
		if !scorerFrozen {
			reasons = append(reasons, "bộ chấm nội dung chưa đóng băng (ADR-0007): lượt chính không thể ra kết luận G7")
		}
		if cfg.k != 3 && cfg.k != 5 {
			reasons = append(reasons, fmt.Sprintf("-k %d: hợp đồng §5 chỉ 3 hoặc 5", cfg.k))
		}

		if systems, err := parseSystems(cfg.systems); err == nil {
			for _, g := range gateSystems {
				if !slices.Contains(systems, g) {
					reasons = append(reasons, "lượt chính thiếu hệ cổng "+g+" trong -systems: gatePass đòi mọi hệ cổng nên lượt này chắc chắn KHÔNG ĐẠT")
				}
			}
		}
	}
	if cfg.out == "" {
		reasons = append(reasons, "thiếu -out: lượt thật phải lưu bằng chứng thô (hợp đồng §11)")
	} else if err := probeWritable(cfg.out); err != nil {
		reasons = append(reasons, "thư mục -out không ghi được: "+err.Error())
	}
	return reasons
}

func probeWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".kiem-ghi-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return err
	}
	return os.Remove(name)
}
