# Lộ trình debug EACL — 12 vòng, đi dần từng tầng

> **Viết cho:** Luân, để nhớ đang debug tới đâu và vòng sau làm gì.
> **Vai:** phiên debug chỉ chạy, trace, giải thích. Không sửa code. Thấy lỗi thì ghi một tệp vào `docs/debug-handoff/` cho phiên BUILD.
> **Liên quan:** `docs/ROADMAP.md` (Phần 5: thẻ học V0–V9; §3.3: luồng S0–S10) · `docs/PROMPT-BUILD-EACL.md` (vai của phiên BUILD).
> **Mốc bắt đầu:** `ac98cf4` (code giống `8280f40`), 21/10/2026.

## 1. Vì sao debug theo trục V0–V9

Roadmap của EACL có hai trục:
- **R0 → R12:** thứ tự team **xây**. Hiện chỉ R1 (bài dầu Fuel) có code chạy được; R2–R12 chưa có dòng code nào.
- **V0 → V9:** thứ tự **học**, mỗi vòng một tầng.

Vì vậy debug đi theo **V0 → V9 trên code R1**, cộng hai vòng nâng cao: tổng **12 mục**.

## 2. Mục lục

| # | Vòng | Câu / kịch bản chạy và trace | Chặng, tệp chính | Hiểu xong khi nói được… | Trạng thái |
|---|---|---|---|---|---|
| 0 | **V0** Bản chất, đường chạy | câu chuẩn đi S0 → S10 | `core/pipeline/ask.go` | câu đi qua tầng nào, ai quyết từng bước, vì sao 0 lời gọi model | [ ] đang làm |
| 1 | **V1** Dữ liệu thô → quan sát / cách ly | R-023 "400 triệu lít"; "chiều thêm 2k"; "báo nhầm 3k"; "mai cần 4k" | `data/ingestion/`, `pack/sources.yaml` | "nguồn nói X" khác "X đã xảy ra"; vì sao lỗi nằm ở **phía nạp** | [ ] |
| 2 | **V2** Biểu diễn (S2) | 8 cách viết một lượng | `data/normalization/` | mỗi cách viết thành giá trị gì; vì sao `≈` mất cờ ước lượng | [ ] |
| 3 | **V3** Thực thể (S3) | 4 tên của EX-03; "máy 07"; đổi người hỏi | `data/entityresolution/` | gộp nhầm khác tách nhầm thế nào; lúc hỏi thì hỏi lại, lúc nạp thì ghi đè | [ ] |
| 4 | **V4** Ý định + câu xác nhận — **SÀN** | đổi động từ; "con số 3850"; phủ định; ca đỏ thật của H3 | `intelligence/intent/`, `pack/intents.yaml`, `core/pipeline/claim.go` | vì sao 20/25 ca đỏ H3 nằm ở đây; vì sao "thêm từ khoá" chưa phải lời giải | [ ] |
| 5 | **V5** Thẩm quyền, xung đột, thời gian (S6) | ERP lệch phiếu kho; EX-07 lệch trong dung sai; "hôm qua", "hôm nay", "19/10" | `data/sourceoftruth/`, `pack/metrics.yaml` | ai được quyền nói con số nào; đó là chính sách của nghiệp vụ, không phải code | [ ] |
| 6 | **V6** Route → truy xuất → ngữ cảnh (S5–S7) | câu số liệu / câu tính / câu tài liệu / câu ghép; hai người bị chặn ở hai bước | `intelligence/router/`, `intelligence/rag/` | vì sao kiểm quyền trước khi đọc; RAG ở đây là từ khoá | [ ] |
| 7 | **V7** Model + kiểm đầu ra (S8–S9) | phá bản nháp của model giả; "5.000 liters"; HYBRID bị chặn mà vẫn Pass | `intelligence/models/`, `reliability/validation/` | bộ kiểm bắt được gì và **không** bắt được gì | [ ] |
| 8 | **V8** Quyền, tenant, vết | nạp **2 tenant** và thử rò rỉ thật; BYPASSRLS; phát lại | `platform/pgstore/`, `db/migrations/`, `observability/traces/` | vì sao "0 rò rỉ" hiện chưa chứng minh được gì | [ ] |
| 9 | **V9** Đánh giá | tự viết câu trả lời sai mà bộ chấm WIN vẫn cho đạt; đọc bảng H1 / H3 | `evals/`, `tenants/construction/win/` | ai chấm người chấm; vì sao mỗi bộ giữ lại chỉ dùng một lần | [ ] |
| A | **Nâng cao: hành động (R4)** | chưa có code: đi máy trạng thái trên giấy | `ROADMAP.md` §3.4 | "gửi request" khác "việc đã xảy ra đúng" | [ ] |
| B | **Theo sau BUILD** | mỗi đợt push đổi hành vi: chạy lại câu cũ ở mốc mới, so vết | tệp team đổi | hệ đổi vì sao, ở tầng nào | lặp lại |

## 3. Cách đi một vòng (5 bước)

1. **Đoán trước:** nói kết quả mình nghĩ hệ sẽ trả, và vì sao.
2. **Chạy chương trình thăm dò** (§5): in bản ghi quyết định từng chặng.
3. **Đọc vết:** tìm tầng đầu tiên lệch so với dự đoán. Phân biệt **lỗi gây ra** (tầng làm sai) với **lỗi không bắt được** (tầng sau lẽ ra phải chặn mà không chặn).
4. **Trả lời 1–3 câu tự hỏi,** chưa xem đáp án; rồi chạy thật để đối chiếu.
5. **Thấy lỗi:** ghi `docs/debug-handoff/<ngày>-<số>-<tóm-tắt>.md` theo khuôn ở `docs/debug-handoff/README.md`.

Nhãn khi ghi chép: [ĐO] tự chạy · [CODE] đọc code · [REPO] tài liệu repo tự ghi · [SUY] suy luận.

## 4. Chi tiết từng vòng

### Vòng 0 — V0: bản chất, đường chạy

- **Chạy:**
  - "Hôm qua máy 03 được cấp 4k dầu đúng không?" (câu chuẩn);
  - "Quy trình xử lý chênh lệch nhiên liệu là gì?" (để thấy đường tài liệu, có gọi model giả);
  - "chào buổi sáng" (để thấy câu không khớp gì).
- **Xem trong vết:** `normalized`, `entities`, `intent`, `slots`, `route`, `evidence`, `verdict`, số lời gọi model.
- **Đã thấy ở `ac98cf4`** [ĐO]: câu chuẩn ra RESOLVED, 0 lời gọi model; S2 đọc "03" thành `number:03=3`; bằng chứng R-004 (3.850), R-005 (3.900). Phát hiện handoff 01: 3 số "các số khác cùng kỳ" không có trong trích dẫn.
- **Tự hỏi:**
  1. "03" bị đọc thành số 3. Vì sao câu trả lời không thành "không phải 3 L"? Tầng nào "cứu" nó?
  2. Muốn ERP thành nguồn chuẩn cho dầu cấp thì sửa ở đâu: code hay tệp nào? Câu trả lời đổi thành gì?
  3. Đổi "được cấp" thành "đốt": chặng nào đổi, chặng nào giữ nguyên?

### Vòng 1 — V1: dữ liệu thô → quan sát / cách ly

- **Chạy:** chương trình thăm dò với cờ in kết quả nạp (sẽ thêm khi tới vòng này):
  - lần R-023 (400 triệu lít) trong `warehouse.csv` tới cách ly;
  - lần R-002 "chiều thêm 2k" (không tên máy) tới quan sát của EX-03.
- **Bơm dữ liệu vào bản sao** (không sửa repo), thêm 1 dòng vào `messages.jsonl` của bản sao:
  - "hôm qua báo nhầm, máy 03 là 3k" gửi 20/10 → đã đo: thành 3.000 L đội báo **của ngày 20/10**: sai im lặng;
  - "mai cần 4k máy 03" gửi 19/10 → nạp như việc đã xảy ra.
- **Tự hỏi:**
  1. Tin "kho vừa cấp máy 03 4k" sẽ thành chỉ số nào?
  2. Với nhóm báo cáo thật ở doanh nghiệp: nên đọc chữ tự do, hay đổi cách báo (form, bot có trường lượng)?
  3. Bài "4k" có 5 tầng (biểu diễn, đơn vị, trạng thái sự kiện, đối tượng-thời gian, thẩm quyền). Bộ nạp giải được mấy tầng?

### Vòng 2 — V2: biểu diễn (S2)

- **Chạy:** cùng câu xác nhận với 8 cách viết lượng: "4k", "4.000 lít", "bốn ngàn lít", "4 m3", "4. lít", "3 850 lít", "một tỷ hai lít", "khoảng 4k".
- **Xem trong vết:** dòng `normalized` (kiểu, giá trị, đơn vị); câu trả lời có phán quyết không.
- **Tự hỏi:** chuẩn hoá đúng "4k = 4.000 L" đã đủ chưa, khi chưa biết đó là lượng cấp hay lượng đốt? "máy 03" và "03 lít" khác nhau ở đâu đối với một bộ luật?

### Vòng 3 — V3: thực thể (S3)

- **Chạy:** cùng một câu với 4 tên của EX-03 ("máy 03", "EX-03", "EX003", "Machine 03"). "máy 07" bằng `u-director` rồi bằng `u-eng-a` (scope `PRJ-A`).
- **Xem trong vết:** `entities`; câu mơ hồ ghi dạng `?id|id`.
- **Tự hỏi:** gộp nhầm hai máy và tách nhầm một máy, cái nào nguy hiểm hơn? Ai trong doanh nghiệp giữ danh mục mã máy?

### Vòng 4 — V4: ý định + câu xác nhận (SÀN)

- **Chạy:**
  - giữ máy, giữ ngày, đổi động từ: "được cấp", "đốt", "đội báo", "được xuất";
  - bốn câu xác nhận: số trần "được cấp 3850", "con số 3850", "không được cấp 3850 L", "được cấp 3850 L dầu";
  - 2 ca đỏ của H3 (H3 đã chạy và công bố nên được đọc), chọn khi tới vòng này.
- **Xem trong vết:** `intent`, `slots`; câu trả lời có "Chưa kết luận…" hay không.
- **Tự hỏi:** tầng sai đầu tiên của "được xuất 4k" ở đâu? Nếu mở classifier, đầu ra của nó phải qua kiểm gì để vẫn là "model đề xuất, phần mềm quyết"? Vì sao cổng phán quyết trên H3 mất 12 phán quyết đúng mà không chặn được lỗi nào?

### Vòng 5 — V5: thẩm quyền, xung đột, thời gian (S6)

- **Chạy:**
  - "Hôm qua máy 03 được cấp bao nhiêu dầu?" (ERP 3.900 lệch phiếu kho 3.850, vượt dung sai);
  - "Hôm qua máy xúc 07 được cấp bao nhiêu dầu?" (ERP 1.510 lệch 1.500, **trong** dung sai);
  - cùng câu với "hôm nay", "19/10".
- **Xem trong vết:** `evidence`; câu trả lời có dòng "Nguồn khác lệch số" không.
- **Tự hỏi:** nếu ERP mới là nguồn chuẩn thì câu nào đổi? Tin "hôm qua báo nhầm, là 3k" nên gắn vào ngày nào?

### Vòng 6 — V6: route → truy xuất → ngữ cảnh (S5–S7)

- **Chạy:**
  - câu số liệu → `SQL_QUERY`;
  - "EX-03 hôm qua kho xuất và cảm biến chênh bao nhiêu?" → câu tính;
  - câu quy trình → RAG;
  - câu ghép số liệu + quy trình → `HYBRID_RETRIEVAL`;
  - `u-driver` (không có quyền gì) và `u-eng-b` (sai dự án) hỏi cùng một câu.
- **Xem trong vết:** `route`, `outcome`; chặn ở bước nào.
- **Tự hỏi:** router hỏi lại vì mơ hồ **trước** khi kiểm quyền, nhưng kiểm quyền **trước** khi hỏi lại vì thiếu khe. Thứ tự đó có làm lộ gì không?

### Vòng 7 — V7: model + kiểm đầu ra (S8–S9)

- **Chạy:** (cần thêm vào chương trình thăm dò một model giả trả bản nháp do mình viết) bản nháp chèn số lạ; trích ID bằng chứng bịa; "5.000 liters"; câu ghép mà phần tài liệu bị chặn.
- **Xem trong vết:** `verdict` dạng `false|…|MÃ`.
- **Tự hỏi:** viết một câu trả lời sai mà cả 4 bộ kiểm của nhánh tài liệu đều cho qua.

### Vòng 8 — V8: quyền, tenant, vết

- **Chạy:** (cần thêm vào chương trình thăm dò việc nạp **cả tenant B**) hỏi bằng người của tenant A về dữ liệu tenant B; nếu có Docker thì chạy thêm đường PostgreSQL; phát lại bản ghi quyết định.
- **Tự hỏi:** số "0 rò rỉ" nào có đối chứng dương? Sau một sự cố thật, bản ghi quyết định còn thiếu trường nào?

### Vòng 9 — V9: đánh giá

- **Chạy:** một tệp ca tự viết cho `winreport`, trong đó câu trả lời sai vẫn ĐẠT (ví dụ số so bằng chuỗi con: "3.850" khớp trong "13.850"). Đọc `docs/g7/holdout/ket-qua-h1/`, `docs/g7/holdout-h3/ket-qua-h3/`.
- **Tự hỏi:** vì sao mỗi bộ giữ lại chỉ dùng được một lần? Câu "EACL hơn RAG" cần tối thiểu gì để là bằng chứng chứ không phải lời khai?

### Vòng A — hành động (R4, chưa có code)

Đi máy trạng thái ở `ROADMAP.md` §3.4 bằng một ví dụ: "Tạo task follow-up cho Acme vào thứ Hai". Tự hỏi: trường nào model được đề xuất, trường nào phần mềm phải tạo? Timeout sau khi ghi thì làm gì?

### Vòng B — theo sau BUILD (lặp lại)

Mỗi lần pull thấy team đổi hành vi (đọc `docs/bao-cao/TIEN-DO-BUILD.md`): chạy lại các câu đã ghi trong nhật ký ở mốc mới, so vết cũ và mới, rồi hỏi "đổi ở tầng nào, vì sao".

## 5. Công cụ: chương trình thăm dò (ngoài repo)

Chương trình dựng pipeline giống `tenants/construction/win/winrun` rồi in bản ghi quyết định của **một** câu hỏi. Nó nằm ngoài repo, nên không sửa repo.

**Sinh dữ liệu (một lần):**

```bash
cd <thư mục repo>
go run ./tenants/construction/win/gen/cmd/gen -world tenants/construction/win/world.yaml -out /tmp/win -profile functional -seed 42
```

**Dựng chương trình** (thư mục tạm ngoài repo, ví dụ `/tmp/eacl-probe`):

```bash
mkdir -p /tmp/eacl-probe && cd /tmp/eacl-probe
cat > go.mod <<EOF
module debugprobe

go 1.26.0

toolchain go1.26.4

require github.com/luannt2002/enterprise-ai-control-layer v0.0.0

replace github.com/luannt2002/enterprise-ai-control-layer => <thư mục repo>
EOF
cp <thư mục repo>/go.sum .
# tạo main.go như dưới, rồi:
GOFLAGS=-mod=mod GOPROXY=off go mod tidy -e   # máy có mạng thì bỏ GOPROXY=off
go build -o probe .
```

**Chạy:**

```bash
./probe -repo <thư mục repo> -data /tmp/win -q "Hôm qua máy 03 được cấp 4k dầu đúng không?"
./probe -repo <thư mục repo> -data /tmp/win -who u-eng-a -role site_engineer -scope PRJ-A -q "Hôm qua máy 07 được cấp bao nhiêu dầu?"
```

**`main.go`:**

```go
// Chương trình thăm dò CHỈ ĐỌC: dựng pipeline giống winrun rồi in bản ghi quyết định từng chặng.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func main() {
	repo := flag.String("repo", "", "thư mục repo EACL")
	data := flag.String("data", "", "thư mục dữ liệu do bộ sinh xuất ra")
	who := flag.String("who", "u-director", "principal")
	role := flag.String("role", "director", "vai của principal")
	scope := flag.String("scope", "", "entity_scope (nếu có)")
	q := flag.String("q", "", "câu hỏi")
	flag.Parse()
	ctx := context.Background()
	pack := filepath.Join(*repo, "tenants/construction/pack")
	rt, err := tenant.Load(pack)
	must(err)
	sm, err := ingestion.LoadSources(filepath.Join(pack, "sources.yaml"), rt)
	must(err)
	dir := filepath.Join(*data, "abc-infra")
	res, err := ingestion.Ingest(ctx, dir, rt, sm, ingestion.PdfToText{})
	must(err)
	directory, err := ingestion.LoadDirectory(dir, sm)
	must(err)
	docs, err := rag.LoadMarkdown(filepath.Join(dir, "docs"), "abc-infra")
	must(err)
	ref, err := time.ParseInLocation("2006-01-02", "2026-10-20", rt.Location)
	must(err)
	now := ref.Add(10 * time.Hour) // giống winrun: 20/10 10:00 giờ tenant
	model := &models.Extractive{}
	ask := &pipeline.Ask{RT: rt, Deps: pipeline.Deps{Directory: directory, Facts: res.Facts(),
		Knowledge: rag.NewMemoryIndex("abc-infra", docs), Model: model, Now: func() time.Time { return now }}}
	pr := contracts.Principal{ID: *who, TenantID: "abc-infra", Kind: contracts.PrincipalUser, Roles: []string{*role}}
	if *scope != "" {
		pr.Attributes = map[string]string{"entity_scope": *scope}
	}
	out, err := ask.Handle(ctx, pr, contracts.AskRequest{ConversationID: "debug", MessageID: "debug", Text: *q})
	fmt.Printf("nạp: %d quan sát, %d cách ly; lời gọi model: %d; lỗi: %v\n", len(res.Observations), len(res.Quarantined), model.Calls(), err)
	b, _ := json.MarshalIndent(out.Decision, "", "  ")
	fmt.Println(string(b))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

Hai điểm khác `winrun`, không phải lỗi của hệ: `data_version` rỗng (`winrun` gán băm manifest), `code_version` là "(devel)".

## 6. Nhật ký debug

| Ngày | Mốc | Vòng | Câu / kịch bản | Thấy gì | Handoff |
|---|---|---|---|---|---|
| 21/10 | `ac98cf4` | 0 | "Hôm qua máy 03 được cấp 4k dầu đúng không?" | RESOLVED, 0 lời gọi model; "03" → số 3 ở S2 nhưng không ảnh hưởng câu này; 3 số "các số khác cùng kỳ" thiếu trong trích dẫn | `2026-10-21-01` |
| 21/10 | `1c8005b`, `8280f40` | 1–2 (đo trước) | bơm "báo nhầm 3k", "mai cần 4k", tin gửi lại; "≈", "một tỷ hai" | xem `ROADMAP.md` Phụ lục B #20–26 | chưa ghi |
