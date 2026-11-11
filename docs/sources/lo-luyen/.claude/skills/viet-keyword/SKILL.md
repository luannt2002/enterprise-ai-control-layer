---
name: viet-keyword
description: Phần riêng của lò luyện EAIS khi viết, sửa hoặc soát một tệp keyword (docs/sources/lo-luyen/keyword/NN-*.md) hay thêm thí nghiệm vào lab/kwNN — đường dẫn, đánh số, commit đối chiếu, cách gọi subllm, sự thật về subllm. Luôn dùng CÙNG skill hoc-sau-keyword (khuôn, quy trình 9 bước, thang bằng chứng, hợp đồng thí nghiệm).
---

# Viết keyword trong lò luyện EAIS: phần riêng của lò

**Chuẩn chung** (khuôn tệp, quy trình 9 bước, thang bằng chứng, hợp đồng thí nghiệm, luật số, tự soát, bài học đã trả giá) nằm ở skill [`hoc-sau-keyword`](../hoc-sau-keyword/SKILL.md). Đọc nó trước.

Tệp này chỉ giữ những gì **riêng của lò**.

## 1. Lò ở đâu, đánh số thế nào

- **Roadmap duy nhất:** `docs/sources/lo-luyen/README.md`.
  - Mục 1.5 là thứ tự 5 chặng.
  - Mục 2 là **phiếu đặc tả** của từng keyword: tệp sâu phải phủ đủ AC của phiếu, không thêm ngoài phiếu mà không sửa phiếu.
- **Số keyword** theo `README.md`. Đổi số thì sửa mọi tệp cùng lúc (cả `lab/04-ROADMAP-LAB.md`).
- **Tham chiếu chéo:**
  - trong tệp: `5.2.4`;
  - sang tệp khác: `01: 5.2.7` hoặc `(keyword 08)`;
  - sang roadmap cũ: `roadmap 2.6`.
- **Người đọc:** chủ dự án, backend Go/Postgres. Đã chê bản nông là "nói ngu". Ví dụ phải trong miền thật: kho dầu, phiếu, định mức.

## 2. Nguồn phải đọc (bước 2 của chuẩn chung)

- Phiếu của keyword ở `README.md` mục 2.
- Phần **3 tệp hiểu** nuôi keyword này (`README.md` mục 1.7):
  - `nguon/learning-with/z-luannt-learning-with-hieu-toan-bo-0511.md`;
  - `nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md`;
  - `~/application/notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md`.
- Mục tương ứng trong `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` và `nguon/00-DANH-MUC-HIEU-TU-GOC.md`.
- Các tệp keyword đứng trước, để nối và không lặp.

## 3. Đối chiếu mã và câu trích

- **EAIS:**
  - `git -C ~/application/opensource/enterprise-ai-control-layer show f24c0e9:<tệp> | grep -n '<mẫu>'`, rồi `sed -n 'a,bp'`;
  - ghi `tệp:dòng @f24c0e9` kèm nhãn mức bằng chứng.
- **Câu về đường đi trong mã** ("câu X dừng ở bước nào", "bộ kiểm nào chặn", "phát lại có gọi model không"): ghi đủ **chuỗi đã đọc**, từng mắt một `tệp:dòng` (hàm gọi → hàm được gọi → điều kiện quyết định). Chuỗi chưa đọc hết, hay có điều kiện phụ thuộc dữ liệu (pack, lexicon), thì:
  - chạy một test dò trên bản `git archive f24c0e9` ở thư mục nháp (không sửa repo), ghi lệnh và kết quả, mức `TEST_VERIFIED`; hoặc
  - ghi rõ phần đã đọc là `SOURCE_VERIFIED` và phần còn lại là `UNKNOWN`, không viết thành sự thật.
  - Chú thích trong mã EAIS là lời khai, không phải bằng chứng: đọc dòng mã ngay dưới nó (ca `ask.go:471` ghi "phát lại không gọi model" mà chỉ tắt lớp viết lại).
  - **Sửa một câu cơ chế sai thì tìm cả lò câu cùng ý** (`grep` theo ý chính, ví dụ `grep -n 'SKIP' keyword/*.md README.md`) và sửa cùng lượt. *Đã trả giá 09/11:* vòng 8 sửa "CI cấm mọi SKIP" ở tệp 08, vòng 9 bắt lại đúng câu đó ở 14, 15, 17.
  - *Đã trả giá 09/11:* ba vòng soát đều bắt lỗi lớp này (Subjects tắt, `BindClaims` chỉ ở route số liệu, câu 8a của tệp 03 bị sửa sai một lần vì chưa đọc tới `Dimensions`); cổng máy chỉ bắt được hình thức.
- **Mindset:**
  - `grep -n` trong `~/application/opensource/learning-with` (commit `873e975`);
  - nhãn rút gọn: `qit/NN:dòng`, `lt/NN:dòng`;
  - TD trong repo đó tên là "một anh đi trước".
- **Thêm ở mục 5.6:** bảng "Luồng EAIS liên quan" gồm luồng L0–L10, bước S0–S10 và C0–C7, và 4 luồng a–d (`README.md` mục 1.2).
- **Thêm ở mục 5.7:** bảng "Khung của anh" gồm Q1–Q5, chuỗi Goal-first, 5 năng lực, Known / Unknown (`README.md` mục 1.7, phiếu 16).

## 4. Mã thí nghiệm của lò

- Đặt ở `lab/kwNN/<ten>/main.go`: module `lo`, Go 1.22, chỉ dùng thư viện chuẩn, khoảng ≤ 120 dòng mỗi tệp `.go` (dài hơn thì tách tệp thứ hai trong cùng gói theo đường nối tự nhiên: máy chủ giả, ca mẫu, phần gọi mạng).
- **Bảng luật đóng** (README 6.1, cổng `lab/cong/dotbien`): mỗi luật của bộ kiểm mà tệp keyword khẳng định phải có ít nhất một dòng trong `dotbien.tsv`, cột 7 là tên luật, kèm một test giữ nó. Tệp keyword không khẳng định luật nào ngoài bảng; luật không đáng giữ thì ghi `shortcut:` trong mã và không nói tới trong tệp.
- **Quét đột biến tự sinh trước khi gửi soát:** `python3 -I log/cong-cu/tusinh.py lab` (từ gốc lò). Công cụ sinh đột biến theo các kiểu người soát hay dùng (bỏ `ToLower` / `TrimSpace`, đếm byte thay ký tự, bỏ neo regex, bớt lựa chọn hay đổi lượng từ trong regex, lệch biên so sánh, lùi biên số, tắt một vế hay cả nhánh của điều kiện, chỉ duyệt phần tử đầu, bớt phần tử của danh sách đóng, bớt ký tự trong tập ký tự, bỏ một câu lệnh), chạy toàn bộ test của gói, in đột biến còn sống. Mỗi đột biến sống: phá luật trong bảng hay điều tệp khẳng định thì thêm ca test và dòng `dotbien.tsv`; còn lại ghi tương đương hay ngoài bảng ở `log/NHAT-KY.md`. Công cụ không thay người soát: đột biến theo nghĩa (đổi công thức, đổi chỗ gọi) vẫn phải tự nghĩ.
  - *Đã trả giá 09/11:* từ vòng 4, lỗi lặp lại nhiều nhất là đột biến biên do người soát tự nghĩ (vòng 8: 12 trong 16 lỗi "nên sửa"); vá theo từng phát hiện thì vòng sau lại lộ biên khác. Lượt quét đầu ra 146 đột biến sống / 634; xét xong, nhiều lỗ thật nằm ngoài những gì người soát đã chỉ (kw01 câu cụt, kw05 khuôn không neo, kw12 không gửi lại kết quả tool).
- Chạy bằng `GOTOOLCHAIN=local go run ./kwNN/<ten>`. **Không** đặt `GOFLAGS=-mod=mod`.
- Ngẫu nhiên thì dùng seed cố định (`rand.NewPCG`). Không lặp map để in.
- Gỡ đột biến bằng bản sao, không dùng `git checkout`.
- Không ghi tên hãng, model, endpoint trong mã lab, kể cả comment. CI **không** bắt giúp: cổng tên hãng (`ten_hang_test.go:105`) bỏ qua `docs/`. Trước khi commit, quét các tệp mã của lò bằng chính danh sách băm `tenHangSHA256` trong cổng đó (đã trả giá 06/11: lọt một tên hãng trong comment `lab/kw11/cache`).

## 5. Gọi subllm

- **Mẫu lệnh:** `jq -n … | curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @-`, chỉ dùng `$LO_PROVIDER` / `$LO_MODEL`.
- **Người viết không gọi subllm thật:** gọi thật là lộ đáp án và tốn tiền của chủ dự án.
  - Chạy khô bằng một hàm `curl()` giả, trong script ở thư mục nháp.
  - Phần giải thích nói điều **thường** thấy, và nói kết quả nào cũng hợp lệ.
  - Thí nghiệm gắn **SMOKE** khi n < 20 mỗi điều kiện.
- **Mẫu đã đúng:**
  - câu trả lời nhiều dòng: dùng `jq -c` hoặc `gsub("\n";" ")` trước `uniq -c`;
  - mã HTTP lấy bằng `-o tệp -w '%{http_code}'`, không `cut` chung với thân.
- Đầu ra lưu ở `lab/runs/kwNN-*.txt`.

**Sự thật về subllm** (theo `subllm/README.md` @`3e467b4`, 06/11/2026; `docs/tich-hop-ung-dung.md` đã bị xoá ở commit này). **Mỗi sự thật subllm trong tệp keyword ghi kèm commit subllm** (`@3e467b4`), vì subllm đổi nhanh hơn EAIS:
- **Kiểu backend:** `codex`, `openai_compat` (hãng nào do `BASE_URL` trong `.env`), `claude_cli` (thử nghiệm, README `:308`). Kiểu `claude`, `gemini` **không còn**.
- **Đọc:** `provider` (bắt buộc; thiếu → 400, tên lạ → 404), `model`, `messages`, `stream`, `reasoning_effort` (README `:133`).
- **Bỏ qua, vẫn 200** (đo trên `codex`, README `:361-366`): `temperature`, `top_p`, `tools` (không bao giờ có `tool_calls`). `max_tokens`: `codex` bỏ qua, `openai_compat` chuyển lên, `claude_cli` trả 400.
- **Không có:** embedding, rerank, `n > 1`, `logprobs`, `response_format`.
- **Vai** (README `:184-186`): `codex` nhận `system`, `developer`, `user`, `assistant`; vai khác (`tool`…) → 400. `openai_compat` chuyển nguyên `messages` lên upstream.
- Không lưu hội thoại (`:172`). Stream không có `usage` (`:210`).
- **Lỗi** (bảng README `:263-278`): 400 yêu cầu sai · 401 sai khoá · 403 gọi từ trình duyệt (hoặc Host lạ khi chưa đặt khoá) · 404 `provider` không có · 405 sai phương thức · 413 thân > 64 MiB · 429 hạn mức (`Retry-After` nếu upstream gửi) · 501 `/v1/models` với kiểu không liệt kê được · 502 upstream lỗi.
- `GET /healthz` trả `ok`; `GET /v1/providers` liệt kê provider đang bật.
- **Bản đang chạy có thể cũ hơn repo.** Lúc 06/11 17:00, cổng 18080 còn chạy bản dựng 02/11 (kiểu `gemini`, `claude`) cho tới khi phiên subllm chuyển. Trước khi viết hay dạy một sự thật subllm, kiểm trên bản đang chạy: `curl -s http://127.0.0.1:18080/v1/providers`.

## 6. Số đã kiểm, dùng lại được

- **Thinking Machines** (Horace He, 10/09/2025, https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/):
  - 1.000 lần ở temperature 0 trên Qwen3-235B ra 80 bản khác nhau;
  - trùng 102 token đầu, rẽ ở token 103;
  - nguyên nhân: thiếu batch invariance.
- **Prompt caching** (tài liệu Anthropic, mở ngày 05/11/2026, ghi ở tệp hiểu 3 §12.7):
  - ghi cache TTL 5 phút = 1,25× giá input; TTL 1 giờ = 2×; đọc cache = 0,1×;
  - tối thiểu 512–4.096 token tuỳ model; prompt ngắn hơn **không được cache và không báo lỗi**.

## 7. Sau khi viết

Cập nhật `README.md` của lò:
- dòng trạng thái của phiếu (**ĐÃ VIẾT**);
- mục 0.

## 8. Cấm riêng của lò

- Mở `lab/.env`, `holdout*`, `notes/eais/z-luannt-eais-case-*`.
- Ghi tên khách thật. Tenant thật ghi là "tenant thật đầu tiên".
- Dùng `rm -rf` trong kịch bản thử: bị chặn quyền. Dùng thư mục nháp và ghi đè.
- Web: chỉ mở trang gốc công khai để kiểm spec hoặc số, ghi ngày mở; không gửi dữ liệu dự án ra ngoài.
