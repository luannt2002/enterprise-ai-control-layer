# Nhật ký lò luyện: chỉ ghi thêm, mục mới nhất ở CUỐI

> - Số nào có nguồn thì ghi kèm nguồn: lệnh, tệp, hoặc báo cáo.
> - Số lấy từ báo cáo agent là **lời khai**. Chỉ số trong ngoặc `[ĐO]` là số mình đã chạy lại. `[ĐÃ CHẠY, không lưu đầu ra]` = đã chạy nhưng không còn đầu ra để đối chiếu.

---

## 05/11/2026: khởi động

**Yêu cầu của chủ dự án:**
- Hiểu "100 %" AI agent, LLM, MCP, Jev và RAG theo mindset QIT, LT, TD.
- Dùng EAIS làm đáp án.
- Lò để tự làm lại, không xây OmniHub.

**Đợt 1, đọc lần đầu:**
- A1–A4 đọc lõi EAIS, phần ứng dụng, cách làm việc của 6 repo, hạ tầng AI.
- O1 (Opus) đề xuất chương trình L0–L8 (20 bài), với thước đo `kiem` ở bài thứ hai.
- O2 soát 4 tệp: **KHONG-DAT**. Jev bị nói ngược thành "thua luật", và đề xuất dọn tệp làm mất nguồn. Đã sửa 25 chỗ.

**Đợt 2, đọc trọn mã (B1–B4):**
- EAIS f24c0e9 có 117/117 tệp mã chạy.
- Độ phủ đo bằng `cong-cu/do_phu.py`: đếm dòng mà tool Read trả về trong transcript. Đã kiểm theo cả hai chiều. Đầu ra `do_phu` **chưa lưu** vào `log/`; các bảng "dòng đọc" dưới đây là theo lời khai trong báo cáo agent.

| mã | dòng đọc |
|---|---|
| B1 | 8.912 + w-prov 1.035 |
| B2 | 10.966 |
| B3 | 8.990 + 680 dòng cổng |
| B4 | 7.689 + 1.460 |

**Đợt 3, repo vệ tinh (C1–C5):**

| mã | đọc gì | dòng đọc |
|---|---|---|
| C1 | answer + chunking | 18.721 |
| C2 | C-1 / AdapChunk | 25.373 |
| C3 | dew, đường chính | 16.058 |
| C4 | jev-research | 36.313 |
| C5 | 77 tệp mindset (learning-with / OmniHub) | 14.986 |

**Chủ dự án thu hẹp phạm vi:** "chỉ luồng của roadmap". Bỏ các đợt E, F, G, H, I (docs case khách, test, script, biến thể eais-wt); xem `HANG-DOI.md`. Đợt 2b (ragbot, hindsight, rea, pitboard, sigforge) tạm hoãn.

**Đợt 4, roadmap:**

| mã | đọc gì | dòng đọc |
|---|---|---|
| RM1 | tài liệu gốc | 4.974/4.975 |
| RM2 | kiến trúc | 4.888 |
| RM3 | 15 ADR + hợp đồng | 7.310/7.311 |
| RN1 | notes về roadmap | 9.737 |

Sau đó gộp:
- `01-LUONG-ROADMAP-EAIS.md`: O4 KHONG-DAT → sửa → DAT.
- `00` và `02`: O3 KHONG-DAT (lộ đáp án ở phiếu, nhãn 📝/💡 bị viết thành lời QIT, mục 3.0 dạy sai, hai định nghĩa "đã hiểu") → sửa → còn sót một chữ tên hãng → đã sửa.

**Chủ dự án chốt (05/11 tối):**
- Bỏ bot và luồng chat-crm ("kệ đi").
- Lò gọi LLM qua subllm.
- All-in multi-agent, phân tích bản chất từ lõi ra ngoài.

**Đợt 6, bản chất (D0–D4):**
- Gộp thành `03-BAN-CHAT-TU-LOI-RA-NGOAI.md`.
- O5 soát hai vòng, cả hai KHONG-DAT:
  - vòng 1: 4 lỗi chặn;
  - vòng 2: 2 lỗi chặn, đều do sửa nửa vời (theo lời điều phối; báo cáo vòng 2 không lưu).
- Đã sửa theo đúng câu O5 đề xuất. **Chưa soát vòng 3.**
- Phát hiện khái niệm: các vòng không lồng đều như củ hành. V2a, V2b và V4 phần lớn bù thẳng cho V0.

**Mẫu lỗi đã đếm:**
- Cả 4 tệp tổng hợp đều KHONG-DAT ở lượt soát đầu, chủ yếu cùng lớp lỗi: trích sai dòng, và khẳng định vượt quá điều đã đo; riêng 00/02 còn lộ đáp án và sai nhãn.
- Theo luật "2 vòng cùng lớp lỗi ⇒ xét lại khuôn", mình **đề xuất dừng viết tài liệu, chuyển sang Buổi 0 + L0.1**.

## 06/11/2026: chốt roadmap lab, chuyển vào repo EAIS

**Roadmap lab:**
- `04-ROADMAP-LAB.md` (phiếu) và `04-DAP-AN-LAB.md` (đáp án) viết từ O1 cùng các báo cáo C và D.
- Audit: AU1, AU2, AU3 KHONG-DAT (AU3 không có lỗi chặn); AU4 là bản đối chiếu, không có dòng kết luận. Các lỗi chính (từ AU1, AU2):
  - lộ đáp án ở phiếu;
  - phép phá của L6.1 cho ra xanh giả;
  - phép phá của L0.2 không làm đỏ;
  - L5.2 không có nguồn điểm.
- Đã viết lại. **Chưa soát vòng 2.**

**subllm:**
- Chủ dự án: "ai bật cũng được".
- Đã bật với môi trường sạch (`env -i`, chỉ HOME, LANG, PATH).
- Trạng thái: [ĐO, đo lại 10:58 và lưu ở `log/trang-thai-dich-vu-repo-0611.txt`] `127.0.0.1:18080`, pid 811596, `/healthz` 200.
- Giới hạn đã đọc từ docs subllm:
  - chỉ đọc 6 field; `temperature`, `top_p`, `tools` bị bỏ qua (bảng field bị bỏ qua đo trên kiểu codex);
  - không có logprobs, không có embedding;
  - vai `tool` trả 400.

**Chuyển thư mục.** Chủ dự án: "viết hết luồng, docs, roadmap, log vào dự án EAIS".
- `notes/lo-luyen/` chuyển sang `docs/sources/lo-luyen/`; chỗ cũ để lại symlink.
- [ĐO] `git check-ignore` báo `.gitignore:5 docs/sources/`, tức không lên git.
- Đã tạo `log/`, gồm: hàng đợi, công cụ đo, brief, danh sách tệp, ảnh cổng nền.

**Cổng EAIS** (`GOPROXY=off GOTOOLCHAIN=go1.26.4`, 7 test cổng gốc):
- [ĐO] Trước khi chuyển (`cong-nen-truoc-chuyen-0611.txt`): 6 PASS, 1 FAIL.
  - Test đỏ là `TestDanhTinhChiConEAIS`, do `docs/DEBUG-LO-TRINH.md` (8 lần).
  - Đây là **ĐỎ-NỀN**: tệp có sẵn, chưa commit, không phải của lò.
- [ĐO] Sau khi chuyển (`cong-nen-sau-chuyen-0611.txt`): trùng **theo tên** và trùng kết quả với ảnh trước. Không có đỏ mới.
- [ĐO] `git status --short` của EAIS vẫn đúng 3 dòng cũ:
  - `M docs/CHO-QUYET-DINH.md`
  - `?? docs/DEBUG-LO-TRINH.md`
  - `?? docs/audit/`

**Lỗi của mình, tự bắt được:**
- Buổi 0 từng ghi `go env -w GOTOOLCHAIN=local`. Đặt toàn máy thì EAIS (đòi `go 1.26.0`) không build được với go1.22.2 có sẵn. Đã sửa: chỉ dùng `GOTOOLCHAIN=local` cho từng lệnh của lò.
- README bản đầu có một dòng trỏ tới `SO.md` không tồn tại, và ghi khoảng 50 báo cáo trong khi thật là 33. Đã sửa.

**Repo EAIS:**
- [ĐÃ CHẠY, không lưu đầu ra] Lần đầu ngày 06/11: API trả 200 (public).
- [ĐO, lưu ở `log/trang-thai-dich-vu-repo-0611.txt`] Sau khi chủ dự án báo đã đổi: API trả 404 khi chưa đăng nhập, tức đã private.

**Chờ chủ dự án chốt:**
1. Chỗ đặt code lab (README §4). Khuyến nghị đặt ở `lab/` trong thư mục này, kèm sửa một dòng ở cổng kiến trúc.
2. Postgres dùng một lần (`docker run --rm`), khi tới L2.2.
3. Có tạm dừng Pilot OmniHub không.

## 06/11/2026 (tiếp): chuyển notes/learning-with sang repo learning-with

- Chủ dự án yêu cầu chuyển các tệp md trong `notes/` sang `opensource/learning-with`.
- Đã chuyển `notes/learning-with/` (5 tệp) sang `opensource/learning-with/ghi-chu-rieng/`. Chỗ cũ để lại symlink, nên các đường dẫn `notes/learning-with/…` trong lò vẫn mở được.
- Repo learning-with lúc đó là **PUBLIC** (theo memory); đo 10:58 API không token trả 404, tức nay đã private (`log/trang-thai-dich-vu-repo-0611.txt`). Các tệp này có tên nội bộ. Vì vậy:
  - Thư mục bị git bỏ qua bằng `.git/info/exclude`: chỉ có hiệu lực trên máy này, không đổi tệp nào git đang theo dõi.
  - [ĐÃ CHẠY, không lưu đầu ra; trạng thái nay đã đổi] `git check-ignore` báo đúng dòng `.git/info/exclude:7`.
  - [ĐÃ CHẠY, không lưu đầu ra] `git status --short` giống hệt trước khi chuyển (vẫn 5 tệp lauren-tan đang sửa).
- Trước khi chuyển, đã tìm symlink trỏ vào `notes/learning-with`: [ĐÃ CHẠY, không lưu đầu ra] không có cái nào.
- **Sửa lại cùng ngày:** chủ dự án nói `learning-with` là repo riêng, ghi chú không để ở đó.
  - Đã chuyển 5 tệp sang `lo-luyen/nguon/learning-with/` trong EAIS.
  - Đã trỏ lại symlink `notes/learning-with` về chỗ mới.
  - Đã gỡ dòng exclude khỏi repo learning-with. [ĐÃ CHẠY, không lưu đầu ra] `git status` của learning-with vẫn như trước.

## 06/11/2026 (tiếp): chốt chỗ đặt lab, dựng khung Buổi 0

- Chủ dự án chọn (a): `lab/` đặt trong lò, kèm sửa 1 dòng ở EAIS.
- **Sửa ở EAIS** (`architecture_test.go`, hàm `sharedGoFiles`): bỏ qua `docs/sources`. **Chưa commit.**
  - Tệp thử chứa "lít dầu" đặt trong `lab/`: trước khi sửa ĐỎ [ĐÃ CHẠY, không lưu đầu ra], sau khi sửa XANH [ĐO, chạy lại 10:58, lưu ở `log/cong-kien-truc-sau-sua-0611.txt`].
  - [ĐO, cùng tệp log] Tệp thử y hệt đặt ở `docs/zz_probe_gate/`: sau khi sửa vẫn ĐỎ.
  - Đã gỡ cả hai tệp thử.
  - [ĐO, cùng tệp log] 7 cổng gốc: 6 PASS, 1 ĐỎ-NỀN `TestDanhTinhChiConEAIS` (`docs/DEBUG-LO-TRINH.md`), giống ảnh trước khi sửa.
  - [ĐÃ CHẠY, không lưu đầu ra] `gofmt -l` sạch.
- **Dựng `lab/`:**
  - `GOTOOLCHAIN=local go mod init lo` (go 1.22.2);
  - các thư mục `core/ wire/ cases/ runs/ cmd/`;
  - `SO.md` theo khuôn: các ô Đoán và kết quả phá cổng để trống cho chủ dự án;
  - `.claude/settings.json` có deny `Edit(/core/**)`, **chưa phá thử**: đó là bước 3 của chủ dự án;
  - `.env` quyền 600, bị git bỏ qua.
- Lab có `git init` riêng, commit `cc0c9aa`, không có remote.
- **Repo learning-with** (cùng ngày):
  - push `b6b5bcc`: bài 15 QIT "Code Tay Lại Sau Thời AI";
  - push `d5af9e6`: lauren-tan;
  - push `873e975`: chuẩn hoá bài 15 vào LUONG-MINDSET và README.
  - Soát độc lập: hai vòng cho mỗi đợt, vòng 1 đều KHONG-DAT, vòng 2 DAT (báo cáo cả hai vòng: `bao-cao-agent/LW1-*`, `LW2-*`).
- Sửa lỗ ở phiếu 04: L0.1 phép phá 4 đòi "trần tổng trong .env" nhưng danh sách khoá ở Buổi 0 thiếu khoá đó. Đã thêm `LO_TIMEOUT_TOTAL_S` vào phiếu và `lab/.env`.

## 06/11/2026 (tiếp): audit toàn bộ lò (AU5, 5 người soát chỉ đọc)

- Chia việc, không giao nhau:
  - A: phiếu 04, README, lab/ (Opus);
  - B: đáp án 04 (Opus);
  - C: 03, vòng 3 (Sonnet);
  - D: 00 (Sonnet);
  - E: 01, 02, nhật ký (Sonnet).
- Báo cáo lưu ở `bao-cao-agent/AU5A…AU5E` (mỗi tệp gồm mọi vòng).
- Lịch sử chuyển khỏi 00 (theo AU5D N14):
  - bản "sáu nhịp phỏng theo O1" đã bỏ vì lệch bản gốc và mâu thuẫn với 02 (soát O3);
  - một bản trước ghi nhầm `policy.go:68` `Holding` là ngưỡng, thật ra là hàm quyền, đã sửa.
- **Kết quả AU5** (mỗi tệp báo cáo gồm mọi vòng):

  | Tệp | Kết quả | Báo cáo |
  |---|---|---|
  | 03 | vòng 5 DAT | `AU5C-*` |
  | 04-DAP-AN | vòng 3 DAT | `AU5B-*` |
  | 01, 02, nhật ký | vòng 2 DAT | `AU5E-*` |
  | 00 | vòng 5 DAT | `AU5D-*` |
  | phiếu 04, README, `lab/` | vòng 8 DAT | `AU5A-*` |

- **Phiếu 04: số lỗi chặn qua các vòng** là 18 → 4 → 2 → 1 → 1 → 3 → 2 → 0.
  - Từ vòng 3, các lỗi chặn đều cùng một lớp: đường lộ đáp án.
  - Lặp 4 vòng ⇒ **đổi khuôn** (theo luật "2 vòng cùng lớp lỗi ⇒ xét lại khuôn"): một luật đọc DUY NHẤT ở README §1.
  - Luật đọc là kỷ luật, không phải cổng máy. Cổng thật là Đoán được commit trước khi chạy, cộng ô "đã lộ".
- **Kiểm trước khi đẩy** (`log/kiem-truoc-push-0611.txt`, chưa có Postgres):
  - [ĐO] `go vet` sạch; gofmt sạch.
  - [ĐO] 34 gói `ok`. Gói đỏ duy nhất là `TestDanhTinhChiConEAIS`, do `docs/DEBUG-LO-TRINH.md` không được git theo dõi (đỏ nền của máy này).
  - Test cần Postgres, cổng WIN và smoke E2E: CHƯA ĐO ở máy.
- **Commit vào EAIS** (theo lệnh chủ dự án "đẩy thẳng main"):
  - `d0d9554`: cổng kiến trúc bỏ qua `docs/sources`.
  - Commit tiếp theo: lò, cùng `.gitignore` chỉ mở `docs/sources/lo-luyen` (trừ `lab/` và `log/phu/*.files`).
- **Tác dụng phụ của mình, đã gỡ:**
  - Lượt kiểm 11:08 chạy với `GOFLAGS=-mod=mod`, nên go tự sửa `go.mod` của EAIS: bỏ `// indirect` ở `go-pdf/fpdf` và `xuri/excelize/v2`.
  - Đã khôi phục `go.mod` về bản HEAD (`git show HEAD:go.mod > go.mod`); không đưa vào commit.
  - **Observed (ngoài phạm vi):** `go.mod` ở HEAD ghi hai thư viện mà mã import trực tiếp là `// indirect`.
  - **Impact:** không làm hỏng build, vì CI chạy `-mod` mặc định.
  - **Suggested follow-up:** chạy `go mod tidy` trong một commit riêng nếu chủ dự án muốn.
- **Khép phạm vi roadmap (chủ dự án 06/11: commit + push trước khi làm lab):**
  - `b0f7190`: audit 30/10 (`docs/audit/EAIS-AUDIT-2026-10-30.md`) và dòng D-MVP-01 (ĐỀ XUẤT) trong `CHO-QUYET-DINH.md`.
  - Sổ tay debug riêng `docs/DEBUG-LO-TRINH.md` (21/10, lộ trình học V0–V9, còn chữ "EACL") chuyển nguyên văn sang `nguon/DEBUG-LO-TRINH-2110.md` theo lựa chọn của chủ dự án.
    - Cổng danh tính bỏ qua `docs/sources`, nên CI xanh và đỏ nền trên máy cũng hết: [ĐO] 7/7 cổng PASS (`log/cong-sau-khep-pham-vi-0611.txt`).
    - Ba tài liệu cũ (`docs/PROMPT-DOI-TEN-VA-LUONG-MOI.md`, `docs/bao-cao/2026-10-21-phan-hoi-doi-ten.md`, `docs/bao-cao/2026-10-24-vnext-audit/BAO-CAO.md`) còn nhắc đường dẫn cũ như một sự kiện lịch sử; không sửa.

## 06/11/2026 (tiếp): đổi hướng "hiểu trước, thực hành sau"

- **Chủ dự án nhận xét:** roadmap lab "xàm", không đúng yêu cầu gốc. Lab bắt code ngay từ bài đầu, tức vẫn là coding-first, trong khi anh xin thoát coding-first và hiểu bản chất trước.
- **Gốc của lệch** (💡): chương trình O1 lấy "số bài code ĐẠT" làm thước hiểu. Các vòng soát chỉ chấm "phiếu đúng và không lộ đáp án", chưa ai chấm "đúng yêu cầu của chủ dự án".
- **Làm lại:**
  - một tệp chính `ROADMAP-HIEU-TU-GOC-DEN-NGON.md`: Bước 0 mindset làm la bàn → Tầng 0–7 hiểu, không code → Tầng 8 cổng đóng → Thực hành;
  - số mục khớp 00; có bảng tra đủ mọi thứ chủ dự án từng nêu;
  - README §1 đổi cửa vào; 00, 02, 03, 04 trỏ về tệp chính; tệp nháp `HIEU-KHAI-NIEM-TU-GOC.md` đã gộp vào và xoá.
- **Soát AU6** (`bao-cao-agent/AU6-*`), chấm hai trục: đúng yêu cầu gốc và đúng sự thật.
  - Vòng 1: KHONG-DAT, 10 lỗi chặn. Gồm 4 chỗ dạy sai EAIS: trần thời gian, 4 vai model, "model chỉ ở S8", trích dẫn phép đo PG17. Còn lại: Jev thiếu ý, thiếu khung 4 mindset, mindset mỏng, thiếu luồng L0–L10, mindset đặt cuối, 00 còn thứ tự cũ.
  - Vòng 2: 1 lỗi chặn (L10 ghi sai tình trạng).
  - **Vòng 3: DAT.**

## 06/11/2026 (tiếp): đưa lab/ vào repo EAIS

- Chủ dự án chọn đưa `lab/` vào repo EAIS, thay cho git riêng.
- Git riêng của lab (3 commit khung `cc0c9aa` → `1b5d803`) được cất vào scratchpad của phiên (`lab-git-backup-0611`), không mang lịch sử theo. Scratchpad có thể bị dọn khi phiên kết thúc.
- `.gitignore` EAIS bỏ dòng loại `lab/`. `lab/.env` vẫn bị loại nhờ `lab/.gitignore`. `log/phu/*.files` vẫn bị loại.
- Hệ quả: CI của EAIS kiểm cả `.go` của lab (gofmt, cổng tên nhà cung cấp). `go test ./...` của EAIS không chạy vào lab, vì lab có `go.mod` riêng.

## 06/11 tối — soát lại 01–05 theo skill hoc-sau-keyword (sau lượt soát ngoài của tệp 02, 03)

- Nguồn soát ngoài: `~/application/z-luannt-1222121212.md` dòng 724–1361 (agent khác, không có repo). Đã kiểm từng phát hiện trên tệp thật trước khi sửa.
- Lỗi thật đã sửa: 02 "hơn 99 %" → 96,6 % (10.140 / 10.500, hằng số `lab/kw02/hoithoai/main.go`); 02 thiếu điều kiện cache; 03 ví dụ định mức trái luật EAIS.
- Phát hiện mới khi đọc mã: EAIS @f24c0e9 chặn MỌI lượng thuộc chiều đo của chỉ số nghiệp vụ lấy từ tài liệu, kể cả định mức (`reliability/validation/knowledge.go:329-349`, gọi ở `core/pipeline/ask.go:835`, chiều lấy ở `:1105-1116`). Câu hỏi thiết kế chờ chủ dự án.
- `lab/kw03/kiemso`: "4.000" / "4,000" báo mơ hồ. `go test` xanh; đột biến tắt phát hiện mơ hồ → 2 test đỏ, rc=1; gỡ đột biến → xanh. Đầu ra 7 câu mẫu không đổi (`diff` rỗng).
- Skill: thêm `hoc-sau-keyword` (chuẩn chung); `viet-keyword` chỉ còn phần riêng của lò.
- Chưa commit. Chưa soát độc lập.


## 06/11 tối — chuẩn bị commit: đính chính cổng tên hãng

- Đính chính mục trên ("CI của EAIS kiểm cả `.go` của lab (gofmt, cổng tên nhà cung cấp)"): **chỉ đúng với gofmt**. `TestKhongTenHangTrongMa` bỏ mọi tệp có tiền tố `docs/` (`ten_hang_test.go:107`).
- Bằng chứng: tệp tạm `lab/kw15/ghep/zz_pha_cong.go` chứa 3 tên hãng, đã stage → cổng vẫn `ok`. Cùng 3 từ đó có trong danh sách băm của cổng (3/3). Tệp tạm đã gỡ khỏi stage và chuyển ra scratchpad.
- Quét 58 tệp mã của lò bằng danh sách băm của cổng: 1 tệp có tên hãng (comment dòng 1 `lab/kw11/cache/main.go`) → đã đổi thành "nhà cung cấp model". Quét lại: 0.
- Sửa câu sai ở keyword 14 (3 chỗ), `lab/04-ROADMAP-LAB.md` (2 chỗ), skill `viet-keyword`. Đề xuất cho cổng ghi ở `HANG-DOI.md` (sửa ngoài lò, chờ chủ dự án).

## 06/11 đêm — viết xong 16, 17; tệp 13 đủ 3 thí nghiệm

- Đếm máy theo khuôn `hoc-sau-keyword` trên 01–15: 15/15 đủ 16 mục; tệp 13 chỉ có 2 thí nghiệm → thêm TN3 `lab/kw13/haitang` (hai tầng kiểm host / server, bảng chân trị; 2 đột biến đỏ).
- 16 Mindset build: `lab/kw16/phieu` (lint phiếu không tên công nghệ), `lab/kw16/khuon` (so cùng câu + luật dừng vá); 3 đột biến đỏ.
- 17 Kinh nghiệm: sổ 12 ca thật (`lab/kw17/soca`): quy trình 10, VALIDATION 1, INFRASTRUCTURE 1, MODEL 0. TN2 đo lò: +8.887 dòng keyword commit 06/11, sổ học 0 dòng Đoán. TN3 `lab/kw17/tenhang`: cổng tên hãng cục bộ dùng danh sách băm của cổng EAIS, quét 68 tệp mã của lò; phá thử bằng tệp tạm → đỏ, gỡ → xanh.
- Chưa soát độc lập tệp nào. Việc kế tiếp đúng (TN2 tệp 17): chủ dự án làm Buổi 0 và tệp 01, không viết thêm.

## 06/11 tối muộn — soát độc lập vòng 1: 17/17 KHÔNG ĐẠT

- 3 người soát (phiên Plan, không có Edit/Write; prompt mù, không kèm lý lẽ người viết), chấm 2 trục: yêu cầu gốc + sự thật. Sau soát `git status` chỉ có tệp của người viết ⇒ người soát không sửa gì.
- Trích dẫn `tệp:dòng` EAIS: 07–12 sai 0; 01–06 sai 2 (06 dải `ROADMAP-RAG:641-656`, 03 mô tả `ask.go:658-668`); 13–17 sai 5 (`ten_hang_test.go:107` → `:105` lan 3 tệp + skill; `pipeline.go:55-58` → `:56-59`; `ADR-0013:19-21`, `:24-28`; `STATUS` P1 4 ca đỏ chứ không phải 2). Khối đầu ra chạy lại: lệch ở `kw05/dexuat` (không tất định, 1/12 lần), 15 TN2 (app.go:670/671), 17 TN2 (khuôn in).
- Nhóm 1, DẠY SAI CƠ CHẾ (sửa trước khi chủ dự án học): 03 trộn bộ kiểm S9 của nhánh số liệu và nhánh tri thức · 06 AC1 "model chỉ chạy khi luật không nhận ra" sai với luồng (b) (`hoi_thoai.go:74-87`) · 07 TN2 lỗi lộ / im sai sinh ra từ cách xếp hoà điểm; TN4 vai superuser vượt RLS kể cả FORCE; test chỉ có vế từ chối · 09 lý do cosine lấy từ embedding đồ chơi · 10 coi lít lấy từ tài liệu là đáp án đúng (trái `ForbidDimensions`) · 11 tỉ lệ 0,80 ẩn · 12 `soNgoaiVet` tách "1.240", vòng subllm không đọc `finish_reason` · 13 client cũ gãy ở kiểm phiên bản chứ không ở `initialize` · 15, 16 gán lời người ghi cho TD; 15 dùng nhầm "7 chủ đề" làm 5 năng lực · subllm `3e467b4` đã đổi kiểu provider và xoá `docs/` ⇒ 01, 02, 04, 05, skill `viet-keyword` cũ.
- Nhóm 2, KHUÔN CHUNG: không thí nghiệm nào có "cổng quyết định"; 01–05 thiếu bảng luồng a–d và Q1–Q5; 13–17 thiếu bước S/C kèm `tệp:dòng`; 5.6 dán một nhãn cho mọi dòng; TN gọi model trả phí thiếu bước "chạy 1 lần, xem usage, có trần" (01 TN5, 03, 08 TN4); bộ kiểm thiếu AMBIGUOUS / test / đột biến (kw04/client, kw05, kw12/vong, kw14/brief, kw16); số keyword cũ ở 01, 04, 05; phiếu README chưa theo AC thêm (13, 17).
- Thứ tự sửa: nhóm 1 → nhóm 2 → soát độc lập vòng 2 (người soát mới). Hai vòng KHÔNG ĐẠT cùng lớp lỗi ⇒ dừng vá, xét lại khuôn (luật của chủ dự án câu 5).

## 06/11 tối muộn — nhóm 2 (khuôn chung) sau soát vòng 1

- 65/65 thí nghiệm: cổng quyết định (số nào → kết luận gì), chỗ lưu đầu ra thô `lab/runs/kwNN-tnM.txt`, bước chi phí cho lời gọi trả phí (14 thí nghiệm thêm, 4 đã có sẵn); 38 thí nghiệm thêm vế đỏ (đối chứng cho thí nghiệm đo model thật; "không áp dụng" có lý do cho giấy bút) ⇒ 65/65 có vế đỏ.
- 17/17 tệp: khối "khi nào các điều trên sai hoặc không áp dụng" cuối 5.2 (skill mục 4 ý 5).
- 01–05: thêm luồng a–d kèm `tệp:dòng` và dòng Q2; 13, 14, 16, 17: thêm bước S / C kèm `tệp:dòng` vào bảng luồng.
- Sửa nhỏ: số keyword cũ (01, 04, 05); 0,95^30 = 0,21; trần chờ 30 s / 60 s (`server.go:217-218`); `countUsage` đếm cả lỗi, nơi gọi `app.go:555-557`, `:613-615`; 19 việc RAG nâng `SOURCE_VERIFIED`; nhãn `ci.yml:4` hạ `DOC_CLAIM`; câu QIT `qit/03:86`, `:109` ghi đúng ngữ cảnh; ca 429 là cận trên; phiếu 13 (AC1–AC6), 17 (AC2–AC5); 01 DoD thêm giờ đọc thật.
- Test mới: `kw04/client` (5 kịch bản, 2 đột biến đỏ), `kw10/rrf` ca mà cộng thô thua (đột biến cộng thô đỏ). Lab: 27 gói ok, gofmt 0, tên hãng 0 / 70 tệp, khuôn 16/16 cả 17 tệp.
- Chưa làm: nhãn bằng chứng từng dòng ở 5.6 (mới hạ nhãn các dòng dựa trên comment); dòng SELF REVIEW riêng cho 01–13; TN2 tệp 13 chưa có mã riêng (dùng vế đỏ của TN1).

## 06/11 đêm — soát độc lập vòng 2 (@`fe5d89e`): 17/17 KHÔNG ĐẠT ⇒ DỪNG VÁ, chờ chủ dự án chọn khuôn

- 3 người soát mới, chỉ đọc, mù; `git status` sạch sau soát. Trích dẫn gần như đúng (01–12: 1 lệch / ~100; 13–17: 1 sai / ~80); khối đầu ra chạy lại gần như khớp. Hỏng ở thiết kế, không ở số.
- **Lớp lỗi lặp qua 2 vòng** (luật chủ dự án câu 5 ⇒ dừng vá):
  1. hợp đồng thí nghiệm 9 điểm thiếu (v1: cổng quyết định; v2: cố định / một biến / cỡ mẫu / dọn; trần chi phí mâu thuẫn kịch bản; tên tệp "Lưu" khác lệnh `tee`);
  2. bộ kiểm thiếu ca mơ hồ (v2: kw04, kw05, kw07/acl + che, kw08/ketcuc, kw10/tangloi, kw13/mcp, kw17/soca);
  3. sai cơ chế so với nguồn (v2: 03 `Subjects` tắt vì pack không khai `exclusive_subjects`; 09 EAIS không lùi về từ khoá (`semantic.go:40-41`), `confirmClaims` chỉ nhánh số liệu; 11 lớp viết lại chạy cả khi luật nhận ra câu tri thức — lỗi đã sửa ở 06 mà không lan; 14 **chặn**: luật `Edit` phủ cả lệnh shell Claude nhận diện được (README plugin code-modernization :124-126, lò trích ở roadmap lab :86), tệp dạy ngược; 06 cổng "14 %" tính trên B1 có lỗi; 17 "MODEL 0" nói quá);
  4. trích dẫn trôi do chính lần sửa (`server.go:217/218` lệch 1; `lo-luyen/CLAUDE.md:26` → `:34` sau khi chèn bảng phạm vi);
  5. nhãn nguồn TD còn sai (14, 16: "diễn giải lại" là 💡 người ghi `lt/07:32`).
- Không sửa gì sau vòng 2. Lỗi "chặn" đã biết (14) và các lỗi cơ chế ghi ở đây để không mất khi chọn khuôn.

## 09/11 — khuôn A ("làm tất cả"): cổng máy trước, rồi sửa hết lỗi vòng 2 trên 17 tệp + README

- Chủ dự án chọn: dựng cổng máy trước, áp cho cả 17 tệp và README cùng lúc, rồi soát độc lập vòng 3.
- **Cổng 1, `lab/cong/hopdong`:** mỗi "#### Thí nghiệm" ở 5.5 phải đủ hợp đồng (skill `hoc-sau-keyword` §6); phần chung theo nhóm ở `README.md` 6.1; nhóm không tất định phải tự ghi Thay đổi, Cỡ mẫu, Chi phí (có `trần **N**`, có chạy khô); tên tệp Lưu phải khớp lệnh `tee`; cổng quyết định ≥ 2 kết cục; kiểu lạ hay trường lặp là MƠ HỒ. Lần chạy đầu chặn **141** chỗ trên 65 thí nghiệm; nay 0. Đột biến (bỏ luật hai kết cục; kiểu lạ cho qua): test đỏ đúng ca.
- **Cổng 2, `lab/cong/trichdan` + sổ `so.tsv`:** mọi `tệp:dòng` của 17 tệp và README trỏ tới dòng có thật, có nội dung, ở đúng bản (EAIS @`f24c0e9`, learning-with @`873e975`, subllm @`3e467b4`); `:N` chỉ được dùng sau tên tệp trên cùng dòng; sổ giữ sự thật dùng chung. Lần chạy đầu chặn **68** chỗ; nay 0 trên **688** trích dẫn, **99** mục sổ. Trong lượt sửa nó còn bắt một đường dẫn sai do chính mình gõ (`intelligence/rag/knowledge.go`).
- Đo 09/11: 40 chương trình `lab/kw*/*/main.go` chạy hai lần, 39 ra giống từng byte (`kw04/client` khác số cổng ngẫu nhiên). Đây là căn cứ cho "tất định" ở hợp đồng chung.
- Sửa theo đủ ba bản soát vòng 2 (đọc lại nguyên văn từ bản ghi phiên, không theo trí nhớ): mỗi tệp có một dòng 5.11 ngày 09/11. Bộ kiểm có thêm ca mơ hồ, mỗi ca có đột biến đỏ đúng lý do: kw01/bigram, kw04/client, kw05/dexuat (2 ca), kw07/acl, kw07/che, kw08/ketcuc, kw10/tangloi, kw13/mcp, kw14/longcung, kw15/ghep, kw17/soca. Thêm test luật ≤ 15 dòng cho kw14/brief.
- Một nhận xét vòng 2 sai và không sửa: "chữ suýt không có ở `~/.claude/CLAUDE.md:37`". Dòng 37 có câu "Suýt tối ưu nhầm tầng nguyên một đêm."
- `gofmt -l` rỗng, `go vet ./...` sạch, `go test ./...` của lab xanh, `kw17/tenhang`: 75 tệp, 0 tên hãng. CHƯA commit (README §6: chỉ commit khi chủ dự án ra lệnh cho đúng lần đó).

## 09/11 tối — soát độc lập vòng 3 (sau khuôn A): 2/17 ĐẠT (06, 07); README KHÔNG ĐẠT ⇒ DỪNG VÁ, chờ chủ dự án chọn khuôn

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối phiên ở cả 3 (`24095d80…`). Đột biến chạy trên bản chép trong thư mục nháp.
- **Khuôn A chữa được ba lớp:** trích dẫn ≈ 383 `tệp:dòng` kiểm / 3 sai nội dung (14:376, 15:578, 08 ask.go:466-474), 0 lệch dòng; câu trích qit/lt 108 kiểm / 0 sai chữ; khối đầu ra ≈ 53 chạy lại / 0 lệch nội dung; hợp đồng thí nghiệm không còn bị nêu là thiếu trường.
- **Lớp còn lặp (vòng 2 → vòng 3), cổng máy không bắt vì là nội dung:**
  1. sai cơ chế so với mã (≈ 12): 10 **chặn** (S9 tri thức không có `BindClaims`; chỉ route số liệu, `ask.go:661`); 03 câu 8a (`asksFactQuantity` cần chiều đo từ `Dimensions`, câu không có "dầu", không số: lỗi do lượt sửa này đưa vào); 08 phát lại vẫn gọi model S8; 08/09 `BindClaims`, HYBRID; 02 "26 token vừa chỗ" (còn 22) và vòng `| tee` mất biến; 05 cổng `jq` nhận chữ thừa phía sau; README:62 "0 hoặc 1 lời gọi mỗi ý"; README 6.1 xếp "EAIS thật" vào nhóm Go 1.22.2;
  2. bộ kiểm thiếu ca âm / mơ hồ, luật không có test (≈ 15): kw03/kiemso ("38.0" thành 380, "4,000,000" bị bỏ qua), kw01/bigram (đổ N không gắn máy), kw09/cache (đột biến ngưỡng = 0 sống sót), kw08/theoten, kw09/doimodel, kw10/catdoan, kw13/haitang, kw13 lược đồ đóng (sống sót), kw14/brief (hai dòng "Xong khi"), kw15/ghep S9 (sống sót), kw16/phieu ≤ 10 dòng (sống sót), kw17/soca keyword (sống sót), kw17/tenhang;
  3. tệp lệch phiếu (≈ 8): DoD 03, 04, 05, 12, 13; 05 thiếu "thực thi bền"; 12 mất phanh tiền; 17 có 12 ca, phiếu 9 ca;
  4. nhãn (≈ 5): 📝 bị gắn 💡 ở 11, 12, 16; bảng nhãn riêng của 16 lệch README;
  5. câu "đột biến đỏ" sai (≈ 5): 08 SKIP, 13 tenant (đỏ sai lý do), 13 "tắt từng kiểm", 03:280, 01:515.
- Đột biến người soát chạy: 55 / 47 đỏ đúng lý do, 2 đỏ sai lý do, 5 sống sót, 1 build failed (bỏ).
- Một nhận xét lệ: người soát 01–06 có một lệnh `git grep` in ra một dòng của `docs/g7/holdout-h3/h3.yaml`; họ ghi không mở, không dùng.
- Theo luật câu 5: không vá gì sau vòng 3. Ba bản soát đầy đủ nằm trong bản ghi phiên.

## 09/11 khuya — chủ dự án chọn khuôn A+ ("làm đi"): ngưỡng ≥ 12/17 ĐẠT, 0 lỗi chặn, hạn hết 11/11; không đạt ⇒ khuôn B

- **Ba cổng mới, mỗi cổng đã chặn lỗi thật trước khi xanh:**
  - cổng nhãn (trong `lab/cong/trichdan`): nhãn 🎙 / 💬 / 💡 của trích dẫn learning-with phải khớp dấu trên dòng nguồn (dòng mở đầu 💡 / 📝 là ghi chú người ghi). Lần đầu chặn 7 chỗ, sau khi tìm nhãn theo vế còn 4 lỗi thật (06, 11 ×2, 12), đã sửa;
  - `lab/cong/dotbien`: 72 đột biến, mỗi đột biến phá đúng một luật của bộ kiểm và phải làm đúng test đã khai đỏ, không phải `build failed`; mọi gói lab có test có ít nhất một dòng; 74 chỗ tài liệu nhắc `dotbien:<id>`. Lúc dựng nó bắt 3 đột biến không biên dịch và 1 dòng khai sai test (`kw10-rrf`). Chạy 33 giây;
  - `lab/cong/phieu`: AC, DoD (dải AC, bài lab), Postgres, từng mục "Gồm" của phiếu phải có trong tệp. Lần đầu chặn 37 chỗ (DoD 04, 05; phiếu 17 lệch; "thực thi bền" thiếu ở 05; mục roadmap cũ).
- **Lớp sai cơ chế** (cổng không bắt): luật "chuỗi đọc" vào skill `viet-keyword` §3. Câu 8a của tệp 03 được **chạy thật** bằng test dò trên bản `git archive f24c0e9` ở thư mục nháp: `Dimensions` của câu rỗng, nên không thoát ở `asksFactQuantity`; bản sửa vòng 2 sai, người soát vòng 3 đúng.
- Bộ kiểm có thêm ca âm / ca mơ hồ / test luật (theo bản soát vòng 3): kw01/bigram, kw03/kiemso, kw05/ghimotlan, kw08/theoten, kw09/cache, kw09/doimodel, kw10/catdoan, kw13/mcp, kw13/haitang, kw14/brief (2), kw15/ghep (2), kw16/phieu, kw17/soca, kw17/tenhang. Đầu ra chương trình không đổi, trừ kw01/bigram (thêm 2 dòng MƠ HỒ, khối đầu ra 01 TN4 đã chép lại).
- Hai ĐỀ XUẤT cho EAIS ghi ở `log/HANG-DOI.md` (chú thích phát lại ở `ask.go:471` nói quá; S9 tài liệu không ràng số theo từng ý). Lò không sửa EAIS.
- Bốn cổng xanh: 65 thí nghiệm · 750 trích dẫn, 99 mục sổ · 72 đột biến · 17 phiếu. `go test ./...` của lab xanh, `gofmt -l` rỗng, `go vet` sạch, `kw17/tenhang` 80 tệp, 0 tên hãng. CHƯA commit.

## 09/11 khuya — soát độc lập vòng 4: 0/17 ĐẠT, README KHÔNG ĐẠT ⇒ khuôn B (đóng băng nội dung)

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối phiên ở cả 3 (`3c0b8e5d…`). Lần này người soát được tự nghĩ đột biến và viết test dò trên bản `git archive f24c0e9` ở thư mục nháp.
- Ngưỡng chủ dự án chọn (≥ 12/17 ĐẠT, 0 lỗi chặn; lớp sai cơ chế còn ở ≥ 5 tệp thì sang khuôn B): trượt. Sai cơ chế còn ở 02, 03, 05, 06, 07, 08, 10, 12, 14, 15 và README. Lỗi chặn duy nhất: câu 8a tệp 03, **lần thứ ba** sai cùng một lớp.
- Hình thức giữ được: tệp:dòng ≈ 390 kiểm / 0 trỏ sai dòng (vài chỗ trỏ vào chú thích thay cho mã); câu trích qit/lt ≈ 110 / 0 sai; khối đầu ra ≈ 47 chạy lại / 2 lệch nhỏ; chạy khô các kịch bản subllm khớp trần (chỉ còn lời gọi "chạy trước").
- Lớp mới lộ ra: **luật đã viết mà không test nào giữ**. Người soát tự nghĩ 35 đột biến: 3 đỏ đúng lý do, 32 sống sót. Cổng `dotbien` chỉ bảo đảm mỗi gói có ít nhất một đột biến, không bảo đảm mỗi luật.
- Khuôn B đã làm: sửa câu sai cơ chế, mỗi câu **tự đo lại** (test dò của người soát chép sang bản archive của mình và chạy; test có sẵn `TestCompareG7McNemar`, `TestRouteChuaCaiBiChanLucNap`: PASS):
  - 03 câu 8a: `REJECT OUT_OF_SCOPE` ở S4, 0 lời gọi model; chỉ câu có "quy định" mới vào nhánh tài liệu và bị `ForbidDimensions` chặn;
  - 05, 06: "máy 03" ra `CLARIFICATION` (DZ-03 / EX-03); câu không khớp ý định ra `REJECT`, không hỏi lại;
  - 02: tối đa 3 đoạn **mỗi ý** (câu 2 ý: 2 lời gọi S8);
  - 07 `Sanitize` không gấp chữ toàn chiều rộng; 08 McNemar dưới 10 cặp vẫn cho qua kèm lý do; phát lại hôm nay dùng `Extractive`; 10 đường từ khoá xét phiên bản sau khi chấm; 12 và README route AGENT bị chặn lúc nạp;
  - 14, 15: cổng `TestKhongCoDuongGoiModelThat` không soát model dùng ở bước nào; dự phòng S4 nhúng câu hỏi khi pack bật `knowledge_fallback` (đo: 1 lời gọi Embed);
  - 08, 14, 17: câu "14 lượt chỉ ghi vào tệp báo cáo" sửa theo đúng nguồn (`/tmp`, sổ holdout, Bash chưa kết luận);
  - README: S9 nhánh tri thức không kiểm chủ thể khi pack không khai; mô tả cổng `trichdan`, `dotbien` sửa cho khớp mã.
- Hạ nhãn `TEST_VERIFIED` quá mức ở 04, 07, 09, 11, 12, 13. Khoảng 45 mục còn lại ghi ở "Lỗi đã biết" cuối 5.10 của 17 tệp, không sửa.
- Bốn cổng xanh sau khuôn B: 65 thí nghiệm · 808 trích dẫn, 99 mục sổ · 72 đột biến (tài liệu nhắc 79 lần) · 17 phiếu. `go test ./...` lab xanh, `gofmt` rỗng, `vet` sạch, `kw17/tenhang` 80 tệp, 0 tên hãng. CHƯA commit.
- Một nhận xét lệ còn treo từ vòng 3: một dòng holdout `docs/g7/holdout-h3/h3.yaml` từng hiện trong đầu ra lệnh của người soát; không ai mở tệp đó.

## 09/11 đêm — chủ dự án: "làm hết đi chuẩn đi" ⇒ bỏ đóng băng khuôn B, sửa hết lỗi vòng 4

- Lab, mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien.tsv` (72 → 110 dòng, chạy cả bảng: mọi đột biến đỏ đúng test đã khai, không `build failed`). Gói chạm: kw01/bigram, kw03/kiemso, kw04/client, kw05/dexuat, kw06/luat, kw07/acl, kw07/che, kw07/tenant, kw08/ketcuc, kw08/theoten, kw09/vecto, kw09/cache, kw10/catdoan, kw10/tangloi, kw11/tiencau, kw11/cache, kw12/vong, kw13/haitang, kw13/mcp, kw14/brief, kw15/ghep, kw16/khuon, kw16/phieu, kw17/soca.
- Sửa mã lab theo lỗi thật (không chỉ thêm test): kw01/bigram không còn báo mơ hồ oan câu "máy 03 đổ 400 lít và máy 07 đổ 380 lít"; kw03/kiemso đọc bằng chứng không kiểu Việt thành NaN (trước thành 0, câu "đổ 0 lít" lọt); kw04/client đọc `Retry-After` dạng ngày giờ HTTP, giá trị không đọc được là MƠ HỒ; kw06/luat in riêng hai lối không chắc; kw13/haitang dùng lược đồ đóng.
- Tách tệp quá dài (skill `viet-keyword` §4, khoảng ≤ 120 dòng): kw03/kiemso, kw04/client, kw05/dexuat, kw12/vong, kw15/ghep. Đầu ra của từng chương trình so lại với khối đầu ra trong tệp keyword: khớp (trừ số cổng của máy chủ giả ở kw04).
- Tài liệu: dẫn chú thích đổi thành dẫn mã (01, 02, 03, 07, 08, 09, 10, 12, 15); lời gọi "chạy 1 lần trước" ở dòng Chi phí đổi thành chạy khô (README 6.1), không còn lời gọi ngoài trần; bỏ `cd lab` khỏi 17 khối Làm, README 6.1 ghi thư mục chạy; 15 TN2, TN3 và 17 TN2 thay bằng đầu ra thô chạy lại 09/11 (17 TN2 nay đọc mọi số từ git ở một mốc giờ: 9926 dòng ở `e02f986`).
- Cổng `trichdan` có tiền tố `lw/` (tệp ở gốc learning-with) và cổng nhãn áp cho nó: phá thử (đổi `lw/LUONG-MINDSET.md:32` thành `:31`) thì cổng đỏ 2 chỗ; trả lại thì xanh. Lần phá đầu cổng KHÔNG đỏ vì cổng nhãn chỉ xét `qit/`, `lt/`: đã sửa, có ca trong `TestKiemNhan`.
- Mỗi tệp: khối "Lỗi đã biết" thành "Lỗi soát vòng 4: đã sửa", mỗi mục kèm test hay `dotbien:` làm bằng chứng; nhãn `TEST_VERIFIED` ở 04, 07, 09, 11, 12, 13 ghi lại cho khớp.
- Đo lại 09/11: 40 chương trình chạy hai lần, 39 giống từng byte, `kw04/client` chỉ khác số cổng. Bốn cổng xanh: 65 thí nghiệm · 816 trích dẫn, 99 mục sổ · 110 đột biến (tài liệu nhắc 126 lần) · 17 phiếu. `go test ./...` lab xanh, `gofmt -l` rỗng, `go vet` sạch, `kw17/tenhang` 86 tệp, 0 tên hãng.
- Việc kế: commit (3 commit, không push), rồi soát độc lập vòng 5, cùng ngưỡng (≥ 12/17 ĐẠT, 0 lỗi chặn).

## 09/11 đêm — soát độc lập vòng 5: 3/17 ĐẠT, 0 lỗi chặn ⇒ khuôn B

- 3 người soát mới, chỉ đọc, mù (loại Plan, thư mục nháp `soat5-1/2/3`); băm `git status --short` đầu = cuối ở cả 3 (`8910e913…`).
- ĐẠT: 06, 11, 17 (còn lỗi nhỏ). KHÔNG ĐẠT: 01, 02, 03, 04, 05, 07, 08, 09, 10, 12, 13, 14, 15, 16 và README (một trong ba người soát chấm trượt phần phiếu 01–06). Vòng trước: 2/17 (vòng 3), 0/17 (vòng 4). Ngưỡng ≥ 12/17 trượt.
- Hai lớp lỗi còn lại, cùng lớp với vòng 4:
  - **câu sai cơ chế**: 01 (EAIS gọi thẳng subllm thì 400 vì thiếu `provider`), 02 (lý do chọn 3 đoạn không có nguồn), 03 + README phiếu 03 (định mức có **hai** chốt: `ask.go:700` trước truy xuất khi câu đòi lượng nghiệp vụ, rồi S9), 05 (thứ tự cổng; C2 bị bỏ qua), 08 (thiếu `Subjects`), 09 (S9 không kiểm phủ định), 10 (`ForbidDimensions` chỉ chặn chiều đo của chỉ số pack), 13 (mô tả đột biến cũ), 15 (cổng "4 vai" không ép chỗ dùng model; HYBRID có nhúng ở S6), README (C2, HYBRID, mục 4.4 ở hai phiếu);
  - **luật không có test giữ**: người soát tự nghĩ 28 đột biến, 5 đỏ đúng lý do, 1 đỏ sai lý do, 22 sống sót.
- Khuôn B đã làm: sửa mọi câu sai cơ chế ở trên, mỗi câu tự kiểm lại trước khi sửa (test dò `TestSoat5DinhMuc` trên bản `git archive f24c0e9`: không chữ "dầu" ⇒ `SYSTEM_FAILURE`, 1 lời gọi model, `QUANTITY_FROM_DOCUMENT`; có "dầu" ⇒ `INSUFFICIENT_EVIDENCE`, 0 lời gọi; đọc `chat.go:105-110`, `subllm/README.md:269`, `ask.go:846`, `pipeline.go:407`; chạy lại đột biến `kw13-server-tenant`: 4 test đỏ). Hạ nhãn `TEST_VERIFIED` của `kw14/longcung`. 17 TN3 sửa số 80 → 86.
- Cổng `dotbien` có thêm luật "đỏ vì panic là sai lý do" (`TestChayPhanBietDungSai` có ca panic: đỏ trước khi sửa cổng, xanh sau); dòng `kw01-khong-may` đổi để đỏ ở assertion, không panic.
- Lỗi còn lại ghi "Lỗi soát vòng 5: chưa sửa" cuối 5.10 của 17 tệp.
- **ĐỀ XUẤT, chờ chủ dự án chọn** (luật `~/.claude/CLAUDE.md` câu 5: 2 vòng KHÔNG ĐẠT cùng lớp lỗi ⇒ dừng vá, chủ dự án chọn khuôn): vòng 3 → 4 → 5 là 2 → 0 → 3 / 17; mỗi vòng người soát tự nghĩ đột biến mới và tìm thêm luật sống (vòng 4: 32, vòng 5: 22), nên "mọi luật có test giữ" là thước không có đáy. Các hướng: (A) dừng vá, sang Buổi 0, đọc kèm mục lỗi cuối 5.10; (B) thêm một vòng sửa, có hạn ngày và ngưỡng mới; (C) đổi thước ĐẠT, ví dụ mỗi tệp khai bảng luật đóng và chỉ chấm luật trong bảng.

## 09/11 khuya — chủ dự án: "ABC làm hết" ⇒ C (thước mới), B (sửa hết lỗi vòng 5), A (chuẩn bị Buổi 0)

- **C, thước ĐẠT mới:** `dotbien.tsv` có cột 7 "tên luật"; các tên luật của một gói là **bảng luật đóng** của gói. Cổng `dotbien` đòi đủ 7 cột, tên luật không rỗng (`TestDocDoiTenLuat`). Người soát tính đột biến tự nghĩ còn sống là lỗi chỉ khi nó phá luật trong bảng hay phá điều tệp keyword khẳng định; còn lại ghi "ngoài bảng". Ghi ở README 6.1 và skill `viet-keyword` §4. Ngưỡng và hạn của B do người viết đặt (chủ dự án chưa nêu): ≥ 12/17 ĐẠT, 0 lỗi chặn, hạn 11/11; trượt thì dừng vá, sang Buổi 0.
- **B:** sửa hết "Lỗi soát vòng 5": test + dòng bảng cho mọi luật đột biến sống mà tệp khẳng định (bảng 110 → 139 dòng, 119 luật, cả bảng đỏ đúng lý do); sửa mã lab có lỗi thật: kw01 chữ sau "đổ", kw03 số mục "#3", kw04 `Retry-After` chỉ đọc khi sắp thử lại, kw05 lược đồ đóng ở cấp ngoài (khoá lạ, khoá khác hoa thường), kw16 mục ghi hai lần; tách thêm kw01 bigram, bpe; kw06 `jevgia` đổi tên `modelgia`. Tài liệu: dẫn mã thay chú thích (02, 07, 09, 10), chuỗi đọc (05 sổ lệnh, 07 `serve`, 09 `confirmClaims`), nhãn 📝 (03, 16, 17), AC3 của 11.
- Đo lại: 40 chương trình chạy hai lần, 39 giống từng byte (`kw04/client` khác số cổng). Bốn cổng xanh: 65 thí nghiệm · 885 trích dẫn, 99 mục sổ · 139 đột biến, 119 luật · 17 phiếu. `go test ./...` lab xanh, `gofmt -l` rỗng, `go vet` sạch, `kw17/tenhang` 89 tệp, 0 tên hãng. CHƯA commit.
- **A:** Buổi 0 là việc của người học (viết mù "Đoán", tự phá cổng); người viết chỉ chuẩn bị, không làm thay.

## 09/11 khuya — soát độc lập vòng 6 (thước bảng luật đóng): 4/17 ĐẠT, README ĐẠT, 0 lỗi chặn ⇒ dừng vá, sang Buổi 0

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối ở cả 3 (`f3d834a6…`). Người soát 13–17 không tạo tệp nháp nào nên 19 đột biến tự nghĩ của họ chỉ kiểm bằng đọc mã (ghi "đọc mã, chưa chạy" trong 5.10).
- ĐẠT: 02, 04, 05, 06 và README (cả ba người soát). KHÔNG ĐẠT: 01, 03, 07–17. Dãy vòng 3 → 6: 2 → 0 → 3 → 4 / 17.
- Lỗi "nên sửa" còn lại, hai lớp:
  - câu sai hay thiếu cơ chế EAIS: 01 (lớp viết lại S4 gửi kèm lịch sử), 03 (`ForbidDimensions` chặn cả câu 7; `Subjects` coi đoạn nêu cả hai đối tượng là khớp), 11 (nhúng, xếp lại không vào số đếm tiền; người viết `git grep` lại: đúng), 13 (mục 2.4 roadmap cũ: server con nhận biến môi trường), 15 (route chưa nối bị chặn lúc nạp pack), 17 ("xong ảo" là chữ của tệp hiểu 3, nhãn 📝 sai);
  - luật trong bảng mà mỗi test chỉ ghim một biên: đột biến ở biên khác vẫn sống (07, 08, 09, 10, 12, 13, 14, 15, 16, 17).
- Theo luật đã báo trước vòng 6 (`~/.claude/CLAUDE.md` câu 5; ngưỡng do người viết đặt vì chủ dự án chưa nêu): **dừng vá**. Lỗi vòng 6 ghi "Lỗi soát vòng 6: chưa sửa" cuối 5.10 của 17 tệp, không sửa. Bước kế: Buổi 0 (việc của người học).
- Nhận xét về thước C (cả ba người soát nêu): bảng luật đóng làm việc chấm hữu hạn, nhưng "một luật một test" chỉ ghim một biên, và điều tệp khẳng định mà không có dòng trong bảng thì cổng không bắt. ĐỀ XUẤT nếu chủ dự án muốn vòng sau: mỗi luật hai ca biên; cổng dò câu "test … giữ" trong tệp phải có dòng bảng.
- CHƯA commit.

## 09/11 khuya — chủ dự án: "làm chuẩn hết" ⇒ sửa hết lỗi vòng 6

- Bỏ lệnh dừng vá theo lời chủ dự án; ngưỡng giữ như cũ (≥ 12/17 ĐẠT, 0 lỗi chặn, hạn 11/11; người viết đặt).
- Lab: mỗi luật mà đột biến vòng 6 còn sống có thêm **ca biên** và dòng bảng (139 → 161 đột biến, 124 luật; cả bảng đỏ đúng lý do): kw03 "#12", kw07 mọi nhãn khoá + token lạ, kw08 SKIP → SKIP, kw09 một bên không gian rỗng, kw10 đáp án giữa chuỗi, kw12 bốn tên tool lạ, kw13 phiên bản mới hơn + tenant mặc định + host cho phép, kw14 `core/` lồng sâu, kw15 biên 500 + quyền tài liệu (token mới `tok-kt`), kw16 chữ hoa + dấu câu + hai bước đầu dãy, kw17 `§` + đuôi tệp + chữ thường; thêm kw02 công thức ngân sách, kw04 trần mỗi lần gửi, kw05 "Args" và lời báo tất định. `kw17/tenhang`, `kw05/dexuat` nay duyệt theo tên, không lặp map để in.
- Tài liệu: câu cơ chế sửa theo mã (01 lớp viết lại gửi lịch sử; 03 câu 7 và lối tắt `Subjects`; 11 nhúng, xếp lại không được đếm; 13 rủi ro server con thừa kế biến môi trường; 13, 15 route chặn lúc nạp pack; 17 "xong ảo" là 💡); dẫn mã thay chú thích (09, 10); nhãn `DOC_CLAIM` (05, 08, 10); DoD 15–17 có ô "Đoán"; README: bảng Q1–Q5 theo khai báo của từng tệp, hàng AI model có S6, phiếu 07 đạt 05 và 06.
- Còn lại (nhỏ, giữ, ghi cuối 5.10): 01 luật "máy gần nhất" của bigram; 06 dòng in hai lối chưa có test riêng; 16 "agent" không có kênh MƠ HỒ.
- CHƯA commit. Việc kế: soát vòng 7.

## 09/11 khuya — soát độc lập vòng 7: 4/17 ĐẠT, README ĐẠT, 1 lỗi chặn ⇒ sửa tiếp (chủ dự án: "làm chuẩn hết")

- 3 người soát mới, chỉ đọc, mù; lần này bắt buộc chạy đột biến thật trong thư mục nháp. Băm `git status --short` đầu = cuối ở cả 3 (`f3d834a6…`). Một người soát gõ nhầm lệnh có `rm -f /dev/null`: bộ phân loại quyền chặn, không chạy.
- ĐẠT: 01, 02, 06, 10 và README. Dãy vòng 3 → 7: 2 → 0 → 3 → 4 → 4. Theo `~/.claude/CLAUDE.md` câu 5 ("2 bước liên tiếp không tăng ⇒ dừng vá"), vòng 6 → 7 là bước không tăng thứ nhất; vòng 8 không tăng thì dừng, chờ chủ dự án chọn khuôn.
- Lỗi chặn (03): câu "S3 trả 'không tìm thấy máy 09'" sai; người viết đo lại bằng test dò: S3 không nhận ra thực thể, quyết định ở S4 / S5 (từ chối hay hỏi lại), 0 lời gọi model.
- Câu cơ chế khác đã đo lại rồi sửa: 04 hạn ghi phản hồi không cắt xử lý (test Go: hạn 1 s, xử lý 3 s ⇒ chờ 3,0 s, `EOF`); 11 số lời gọi trong vết đếm cả bản trích nguyên văn (test EAIS `ask-rag-usage` chạy `ok`); 13 `cmd.Env` nil khác rỗng (chạy chương trình nhỏ); 15 pack mẫu trong repo bật `knowledge_fallback`, test chế độ bật có và chạy `ok`.
- Lab: bảng đột biến 161 → 191 dòng, 124 → 136 luật, cả bảng đỏ đúng lý do. Lớp lỗi chủ đạo vẫn là test chỉ ghim một biên; lần này siết theo lớp ở chỗ được chỉ: so nguyên văn đầu ra (`kw07/che`), đếm đúng số bước (`kw12/vong`), ca gần trùng (`kw09/cache` tenant "ab", `kw15/ghep` "55"), ba ngăn kết cục (`kw08/ketcuc`). Sửa mã lab có lỗi thật: `kw05/dexuat` sổ chống trùng thiếu tenant (rò chéo tenant), `kw04/client` `Retry-After` âm, `kw17/soca` keyword "0a".
- CHƯA commit. Việc kế: soát vòng 8.

## 09/11 khuya — soát độc lập vòng 8: 5/17 ĐẠT, README ĐẠT, 0 lỗi chặn ⇒ sửa tiếp, đổi cách sửa sang quét đột biến tự sinh

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối ở cả 3 (`ff96968d…`). Người soát 2 báo `cp -r` chép theo `lab/.env` vào thư mục nháp: 8 bản chép ở `scratchpad/soat*/lab/.env` đã ghi đè thành rỗng (không đọc nội dung); prompt từ người soát 3 trở đi chép bằng `tar --exclude='.env*'`. Người soát 3 lỡ một lệnh `git grep` quên loại `holdout*`, in 5 dòng của `docs/g7/holdout-p1/p1.yaml`; không dùng nội dung đó.
- ĐẠT: 01, 05, 06, 09, 10 và README (cả ba người soát). Dãy vòng 3 → 8: 2 → 0 → 3 → 4 → 4 → 5. Có tăng nên luật "2 bước liên tiếp không tăng" không kích hoạt; chủ dự án đã bảo "làm chuẩn hết".
- 16 lỗi "nên sửa": 3 câu sai cơ chế (03 S3 "kiểm thực thể có tồn tại"; 07 `\b` và chữ toàn chiều rộng nói ngược chú thích `ask.go:335-338`; 08 CI có danh sách SKIP được phép, 4 test), 1 số đếm cũ (13), 12 đột biến biên người soát tự nghĩ còn sống. Câu cơ chế: người viết tự đo hay tự đọc mã trước khi sửa (test dò `TestViet8TienDeTriThuc` trên archive: "Quy định cấp dầu cho máy 09 thế nào?" ra `calls=1`).
- **Đổi cách sửa lớp "đột biến biên":** vá theo từng phát hiện thì vòng sau lại lộ biên khác ⇒ công cụ `log/cong-cu/tusinh.py` sinh đột biến theo các kiểu người soát hay dùng, chạy toàn bộ test của gói, in đột biến sống; luật mới ở skill `viet-keyword` §4 (chạy trước khi gửi soát). Phá thử: công cụ tìm lại được hai đột biến người soát 3 đã nêu (bỏ neo `reKeyword`, tắt vế `tuan`).
  - Lượt 1: 634 đột biến, 146 sống. Lượt 2 (thêm kiểu "tắt một vế"): 754, 130 sống. Lượt 3 (sau khi thêm test): 771 đột biến, 561 đỏ, 86 không biên dịch, **124 sống, đã xét hết**; 11 cái mới của lượt 3 lộ thêm một lỗi thật ở kw01 (đã sửa, xem 01 mục 5.10). Quét lại riêng kw01 sau lần sửa đó: 80 đột biến, 26 sống (16 ở mô hình `main.go`; 10 ở `kiem.go`, đều tương đương: `i+1 < len(w)` sau dấu chấm canh, `i > 0` thành `i > 1` khi nhóm máy còn rỗng).
  - Lỗ thật tìm được nhờ quét, ngoài những gì người soát chỉ: kw01 câu cụt sau "đổ" bị bỏ qua, "máy 03 và 07" gán im cho máy 03, "… và 07 đổ 380" báo sai cho máy 03 (sửa mã); kw03 "40 km"; kw04 500, `Retry-After: 0`; kw05 khuôn tham số không neo, một tham số hỏng, định mức biên 400; kw07 giá trị IDF, thứ tự xếp; kw09 hai mục cùng trả lời, cùng tên khác số chiều, vector 0 vế đầu; kw10 mục chỉ có tiêu đề, im vì không tìm thấy; kw11 ngưỡng 1.024, lượt đầu ghi; kw12 không 200, không gửi lại kết quả tool; kw13 params rỗng / "1"; kw14 tool khác Bash có cờ script; kw15 máy không có dữ liệu, một từ khoá tri thức; kw16 thiếu từng mục ra đúng một lỗi; kw17 nguồn chỉ dấu cách.
  - 124 đột biến sống còn lại, đã xét, không phá luật trong bảng hay điều tệp khẳng định: **tương đương** (ví dụ `<` thành `<=` trong hàm so của `sort.Slice`, `>=` thành `>` khi giá trị biên không xảy ra, `i+1 < len(w)` sau khi có dấu chấm canh, chặn vector 0 khi phép chia ra NaN rồi so sai vẫn trượt); **hàm minh hoạ cách làm sai** (`theoGanGio`, `demXanh`, `chamTheoLoiKhai`, `loc` của kw07, `catCoDinh`, `theoThan`); **chỉ đổi đầu ra `main`** (mô hình bigram, `diem` của kw10, thứ tự `sort.Strings(loi)`); **máy chủ giả**; **biên số thực không dựng chính xác được** (cosine đúng 0,90). Danh sách đầy đủ: `python3 -I log/cong-cu/tusinh.py lab` (lệnh tái lập, khoảng 10 phút vì test kw04 có chờ thật).
- Hai lỗi của chính người viết, cổng máy bắt: (1) kịch bản `429-khong` của máy chủ giả kw04 thiếu mã trạng thái ⇒ handler sập, test xanh vì lý do sai — cổng `dotbien` báo đột biến `Retry-After: 0` sống; (2) chép `execution/commands/pipeline.go:642-643` từ báo cáo người soát mà không mở — cổng `trichdan` báo dòng rỗng; đúng là `:645-648`.
- Lab: bảng đột biến 191 → 243 dòng, 136 → 150 luật, cả bảng đỏ đúng lý do; trích dẫn 1.041, sổ 99 mục; 65 thí nghiệm; `gofmt`, `vet`, `go test ./...` sạch. Số đột biến ghi cứng ở 13 thay bằng lệnh đếm.
- CHƯA commit. Việc kế: soát vòng 9 (prompt `scratchpad/soat9-N-prompt.txt`, cùng ngưỡng ≥ 12/17 ĐẠT, 0 lỗi chặn).

## 09/11 khuya — soát độc lập vòng 9: 2/17 ĐẠT, README ĐẠT, 0 lỗi chặn ⇒ sửa hết lỗi vòng 9, DỪNG phóng vòng 10, chờ chủ dự án chọn thước

- 3 người soát mới, chỉ đọc, mù, chép lab bằng `tar --exclude='.env*'`; băm `git status --short` đầu = cuối ở cả 3 (`503761c2…`).
- ĐẠT: 02, 11 và README (cả ba người soát). Năm tệp ĐẠT ở vòng 8 (01, 05, 06, 09, 10) đều trượt ở vòng 9.
- Dãy ĐẠT theo sổ này (không theo trí nhớ): vòng 3 {06, 07} · 4 {} · 5 {06, 11, 17} · 6 {02, 04, 05, 06} · 7 {01, 02, 06, 10} · 8 {01, 05, 06, 09, 10} · 9 {02, 11}. Đếm: 2 → 0 → 3 → 4 → 4 → 5 → 2. Không tệp nào ĐẠT bền: 06 ĐẠT bốn vòng liền rồi trượt; mỗi lần trượt là vì người soát mới tự nghĩ được một đột biến biên khác.
- 20 lỗi "nên sửa" của vòng 9, chia ba lớp:
  - **4 lỗi thật của mã lab** (bộ kiểm cho kết quả sai trên đầu vào hợp lý; mã cũ làm ca test mới đỏ, mã mới xanh): kw07 che không che khoá trong JSON và `Authorization: Basic`; kw08 digest CI rỗng thành CONTRADICTED; kw09 "khối?" trúng cache sai đơn vị; kw16 "chưa rõ." lọt lint.
  - **4 câu sai trong tài liệu:** 01 vế đỏ TN1 làm người học kết luận oan (đo lại 23 → 8 token); 14, 15 "CI cấm SKIP" (cùng câu đã sửa ở 08 vòng 8 mà người viết không tìm sang tệp khác — luật mới ở skill `viet-keyword` §3); 17 "cần người xem" chỉ thấy khi `-v`.
  - **12 biên chưa có ca test** (luật đúng, test chỉ ghim một biên): 01 cờ đã-gắn, 03 số mơ hồ có trong bằng chứng, 04 mã 504, 05 quyền trước sổ lệnh, 06 chữ hoa giữa câu, 09 số một chữ số, 10 hạng n, 12 mã 429 / 201 và `finish_reason` rỗng, 13 phiên bản trên `tools/call`, 14 mọi ký hiệu ngưỡng, 17 keyword thứ hai.
- Đã sửa hết cả ba lớp và các lỗi nhỏ. Lab: bảng đột biến 243 → 263 dòng, 150 → 151 luật, cả bảng đỏ đúng lý do; trích dẫn 1.077, sổ 99; 65 thí nghiệm; `gofmt`, `vet`, `go test ./...` sạch. Cổng bắt 4 lỗi của chính người viết trong lượt này: một test không phân biệt được đột biến (kw09, câu quá ngắn), hai dòng bảng lệch sau khi sửa mã (kw16), `vector.go:116` là dòng rỗng, ba số dòng trần thiếu tên tệp.
- Công cụ `tusinh.py` thêm kiểu "chỉ duyệt phần tử đầu" (người soát 3 chỉ ra).
- **Vì sao dừng ở đây:** theo `~/.claude/CLAUDE.md` câu 5, vòng 8 → 9 là bước không tăng (giảm 5 → 2), và lớp lỗi "biên chưa có ca" đã lặp từ vòng 4. Ngưỡng ≥ 12/17 (người viết đặt) không đến gần hơn qua 7 vòng. Người viết không phóng vòng 10 khi chưa có lời chủ dự án.
- **ĐỀ XUẤT (chờ chủ dự án):** đổi thước ĐẠT thành: 0 câu sai cơ chế EAIS hay sai về lab, 0 lỗi thật của mã lab, bốn cổng xanh, quét tự sinh đã xét hết; đột biến biên tự nghĩ còn sống (luật đúng, chỉ thiếu ca) ghi mức **nhỏ** và thêm ca, không làm tệp trượt. Lý do: vòng 9 vẫn tìm được 8 lỗi thật, nên soát vẫn đáng làm; nhưng 12 / 20 là biên, và chính lớp này quyết định ĐẠT hay không.
- CHƯA commit.

## 10/11 — chủ dự án: "tiếp tục … làm chuẩn" ⇒ giữ thước cũ, quét đột biến tự sinh trước vòng 10

- Chủ dự án không chọn đổi thước ⇒ giữ thước bảng luật đóng (ĐỀ XUẤT đổi thước ở mục vòng 9 vẫn treo, chưa áp).
- Sửa ở tầng công cụ cho lớp "biên chưa có ca": `log/cong-cu/tusinh.py` thêm 4 kiểu đột biến lấy từ những gì người soát vòng 9 đã dùng (tắt nhánh một vế, lùi biên số / tên, bớt lựa chọn hay đổi lượng từ trong regex, bớt ký tự trong tập). Phá thử: 4 kiểu bắt lại đúng các ví dụ của vòng 9 (`(≥|≤|…)`, `\d+`, `p >= n`, `case x.moHo:`).
- Lượt quét: 1.105 đột biến, 764 đỏ, 160 không biên dịch, 181 sống; 116 sống đã xét ở vòng 8; 65 mới. Xét 65: hàm minh hoạ cách làm sai (`congTho`, `loc`, `theoGanGio`, `diem` của kw10), máy chủ giả, tương đương (`len(ids) > k-1` khi cắt `ids[:k]`, hằng thời gian ±1 ms, chặn `\b` của bộ che chỉ làm che dư, tie-break độ dài khi không có khoá trùng tiền tố, S9 nhánh số liệu của kw15, vòng thử của bên gọi ngây thơ kw05) — để lại; 21 phá luật trong bảng hay điều tệp khẳng định — thêm ca test và dòng bảng (cuối 5.10 của 01, 03, 04, 05, 09, 10, 12, 14).
- Lab: bảng đột biến 263 → 284 dòng, 151 → 160 luật, cả bảng đỏ đúng lý do (cổng 252 s). Ba tệp `.go` vẫn hơi quá 120 dòng (`kw13/mcp` 124, `kw15/ghep` 124, `kw17/tenhang` 128), để lại.
- Số đếm ghi cứng lệch do người viết: tệp 04 "16 ca" sau khi thêm 504 ở vòng 9 → đếm lại bằng máy (nay 19 ca).
- CHƯA commit. Việc kế: soát vòng 10, cùng thước, cùng ngưỡng.

## 10/11 — soát độc lập vòng 10: 7/17 ĐẠT, 0 lỗi chặn ⇒ sửa hết lỗi vòng 10

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối ở cả 3 (`adb05505…`).
- ĐẠT: 01, 02, 05, 06, 09, 10, 11. README KHÔNG ĐẠT ở 2 / 3 người soát: dòng "Đang ở đâu" còn ghi "chờ anh chọn thước" sau khi đã ghi giữ thước (lỗi người viết: sửa nhật ký mà quên sửa README và dòng đầu 17 tệp). Dãy vòng 3 → 10: 2 → 0 → 3 → 4 → 4 → 5 → 2 → 7.
- Lỗi "nên sửa" vòng 10, ba lớp:
  - **lỗi thật của mã lab** (mã cũ làm ca test mới đỏ, mã mới xanh, đầu ra `main` không đổi): kw03 `\b` của Go chỉ là biên ASCII nên "3 kỳ" thành 3000, "400 kể cả" thành 400000 (nay bỏ hậu tố "k" khi ngay sau là chữ cái, kể cả có dấu; bỏ `\b` thừa); kw15 so chuỗi con "máy 03" nên "Máy 031" trả số máy 03, câu hai máy chỉ trả máy 03 (nay đọc nguyên mã máy, hai máy thì hỏi lại; dữ liệu giả tách sang `du_lieu.go`). Ba lỗi "nhỏ" cũng là lỗi thật, sửa luôn: kw07 tên khoá ghép (`access_token=`) không bị che; kw13 khoá lạ xếp trước `tenant` làm thông báo không nói tenant; kw14 đường dẫn không chuẩn hoá (`./core/x.go`).
  - **trạng thái cũ** ở README và 17 tệp (đã sửa: dòng đầu mang kết quả vòng 10, "chờ soát vòng 11").
  - **biên chưa có ca** (luật đúng, test chỉ ghim một phía): kw03 "4 K" qua `kiem`; kw04 `content_filter`, 200 mà JSON hỏng; kw07 khoá trần 64 ký tự; kw08 rỗng mà hộp thư có thư; kw12 số 1–2 chữ số, mã máy "05"; kw13 tool `doc_so_dau_v2`; kw14 băm lẫn `src/core/`; kw15 S9 lấy câu hỏi làm bằng chứng; kw16 câu chung gồm câu mới làm sai, SMOKE xét trước luật dừng; kw17 nguồn một chữ số. Thêm cả hai biên "ngoài bảng" mà tệp dựa vào (kw02 xét tiếp đoạn sau khi một đoạn không vừa; kw05 `lay_dau` đọc theo tenant người hỏi — rò tenant ở tool đọc).
- Quét lại 5 gói vừa sửa mã: 204 đột biến, 4 sống chưa từng xét; 2 tương đương (`\b` trước tiền tố tên khoá; `\d{2,}` mã máy khi dữ liệu chỉ có máy 03), 2 thêm ca (K hoa trước chữ có dấu; khoá lạ xếp sau `may`, `tuan`).
- Cổng bắt lỗi của người viết trong lượt này: `kw03-hau-to-k` thành tương đương sau khi kiểm tra mới bao luôn `\b` (đã trỏ sang kiểm tra mới); câu 5.10 của 16 đặt `lt/01:52` cạnh dấu 🎙 (cổng nhãn).
- Lab: bảng đột biến 284 → 307 dòng, 160 → 164 luật; trích dẫn 1.087, sổ 99; 65 thí nghiệm; tệp mã quét tên hãng 105, 0 có tên hãng.
- CHƯA commit. Việc kế: soát vòng 11, cùng thước, cùng ngưỡng.

## 10/11 — soát độc lập vòng 11: 6/17 ĐẠT ⇒ sửa hết lỗi vòng 11, DỪNG phóng vòng 12, chờ chủ dự án chọn bước kế

- 3 người soát mới, chỉ đọc, mù; băm `git status --short` đầu = cuối ở cả 3 (`96ec7145…`).
- ĐẠT: 02, 05, 06, 08, 11, 12; README ĐẠT ở 2 / 3 người soát (người thứ ba bắt câu cơ chế S4). Dãy vòng 3 → 11: 2 → 0 → 3 → 4 → 4 → 5 → 2 → 7 → 6. Không tệp nào ĐẠT bền qua hai vòng liền nhau trừ 02, 05, 06 (vòng 10 và 11).
- Lỗi "nên sửa" vòng 11 (khoảng 18), đã sửa hết, chia lớp:
  - **câu sai cơ chế EAIS (5):** 03 EAIS đọc "4.000", "4,000" là nghìn (`decimal.go:22-24`, `:81-83`; test `TestParseLocaleNumber` chạy: `ok`), không phải "chưa có luật"; 04 luồng tri thức không phải đường duy nhất có lời gọi model; 10 luật chủ đề không chặn "định mức dầu máy bay" (test dò: RAG, gọi model 1 lần, S9 chặn vì lượng lít); 15 và README: S4 cũng nhúng và xếp lại khi dò (`hoi_thoai.go:136-139`, `semantic.go:188-193`). Người viết đọc mã hay chạy test dò cho từng câu trước khi sửa.
  - **lỗi thật của mã lab (3):** kw07 mẫu `khoá=giá trị` nuốt "Bearer", JSON / map `Authorization: Basic` lọt, mật khẩu có dấu cách chỉ che chữ đầu (mã cũ làm 5 / 6 ca mới đỏ); kw09 chữ NFD tách "không" (gặp dấu tổ hợp thì trượt cache); kw15 câu không nói máy trả "không có dữ liệu" thay vì hỏi lại.
  - **lỗi người viết:** 14 số dòng `kw14/longcung` lệch sau khi thêm `path` ở vòng 10 (cổng trích dẫn không bắt vì dòng mới vẫn có chữ); cổng `dotbien` bắt `kw07-token-la` thành tương đương sau khi thêm kiểm "token không mang tenant" (test cũ chỉ đòi "có lỗi" → siết đòi đúng "không hợp lệ").
  - **biên chưa có ca:** còn lại; hai luật cốt lõi lần đầu có dòng bảng ("đổ N khác kho" của kw01, "số không có trong bằng chứng" của kw03).
- Lab: bảng đột biến 307 → 325 dòng, 164 → 168 luật, cả bảng đỏ đúng lý do; trích dẫn 1.126; 65 thí nghiệm; quét tên hãng 107 tệp, 0 có tên hãng.
- **Vì sao dừng:** ngưỡng ≥ 12/17 (người viết đặt) với hạn 11/11 không đạt được: 9 vòng chưa vòng nào quá 7/17; vòng 10 → 11 không tăng (7 → 6). Mỗi vòng ba người soát tốn khoảng 1,5 triệu token. Vòng vẫn tìm được lỗi thật (vòng 10: 5 lỗi mã, vòng 11: 3 lỗi mã và 5 câu sai cơ chế), nên soát vẫn có giá trị; cái không hội tụ là số tệp ĐẠT, vì mỗi người soát mới nghĩ ra biên khác.
- **ĐỀ XUẤT (chờ chủ dự án):** dừng soát cả lò theo vòng; chuyển sang Buổi 0 (việc người học); từ đây soát **theo keyword, khi anh học tới tệp đó**, với thước: ĐẠT = 0 câu sai cơ chế EAIS hay sai về lab, 0 lỗi thật của mã lab, bốn cổng xanh; đột biến biên tự nghĩ còn sống (luật đúng, chỉ thiếu ca) ghi mức nhỏ và thêm ca. Tính thử thước này trên vòng 11: 02, 05, 06, 08, 11, 12 cộng 01, 13, 16, 17 = 10 / 17 (không phải 17 / 17: 03, 04, 07, 09, 10, 14, 15 và README còn lỗi thật hay sai cơ chế ở vòng này).
- CHƯA commit.

## 11/11 — BÁO CÁO TRẠNG THÁI LÒ (chủ dự án: "viết hết report đang làm và đồng bộ lên git")

**Lò là gì.** Cửa vào duy nhất `README.md`: roadmap 5 chặng, 17 phiếu keyword (User story · Pre · AC · DoD · Gồm). 17 tệp sâu ở `keyword/`, mỗi tệp đi tới luồng EAIS thật (S0–S10, C0–C7, luồng a–d), mọi `tệp:dòng` dẫn EAIS @`f24c0e9`, câu trích learning-with @`873e975`. Lab Go ở `lab/` (module `lo`, Go 1.22, `GOTOOLCHAIN=local`): 40 chương trình `kwNN/*/main.go`, 20 bài lab (`lab/04-ROADMAP-LAB.md`).

**Đã xong:**
- 17 tệp keyword và README viết đủ khuôn; sửa qua 11 vòng soát độc lập (mỗi vòng 3 người soát chỉ đọc, mù, chạy đột biến thật trong thư mục nháp; băm `git status` đầu = cuối ở mọi người soát).
- Bốn cổng máy ở `lab/cong/` (chỉ kiểm hình thức): `hopdong` (65 thí nghiệm ở 17 tệp), `trichdan` (1.126 trích dẫn, 99 mục sổ `so.tsv`, cổng nhãn 🎙 / 💬 / 📝 / 💡 kể cả `lw/`), `dotbien` (325 dòng, 168 luật = bảng luật đóng, mọi đột biến đỏ đúng lý do, panic / build hỏng tính là sai lý do), `phieu` (phiếu ↔ tệp).
- Công cụ `log/cong-cu/tusinh.py`: sinh đột biến theo các kiểu người soát hay dùng, chạy trước mỗi lần gửi soát (skill `viet-keyword` §4).
- Lệnh tái lập (từ `lab/`): `GOTOOLCHAIN=local go test -count=1 ./...` → mọi gói `ok`, cổng `dotbien` khoảng 280 s; `gofmt -l .` rỗng; `go vet ./...` sạch; `go run ./kw17/tenhang` → 107 tệp mã, 0 tệp có tên hãng.

**Kết quả soát (số tệp ĐẠT / 17, thước bảng luật đóng từ vòng 6):**

| Vòng | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 |
|---|---|---|---|---|---|---|---|---|---|
| ĐẠT | 2 | 0 | 3 | 4 | 4 | 5 | 2 | 7 | 6 |

Vòng 11 ĐẠT: 02, 05, 06, 08, 11, 12; README ĐẠT ở 2 / 3 người soát. Mọi lỗi vòng 11 đã sửa (mục vòng 11 ở trên). Không vòng nào có lỗi chặn từ vòng 8.

**Giá trị soát vẫn còn:** vòng 10 bắt 5 lỗi thật của mã lab, vòng 11 bắt 3 lỗi mã và 5 câu sai cơ chế EAIS; người viết đo lại từng câu cơ chế (đọc mã hay test dò trên `git archive f24c0e9`) trước khi sửa. **Cái không hội tụ:** số tệp ĐẠT, vì mỗi người soát mới nghĩ ra một biên khác (lớp "biên chưa có ca").

**Đề xuất cho EAIS** (không phải việc phiên lò; nằm ở `log/HANG-DOI.md`): `EAIS-REPLAY-CHU-THICH` (chú thích `ask.go:471` nói quá mã), `EAIS-S9-THEO-Y` (S9 nhánh tài liệu không ràng số theo từng ý), cùng các mục cũ (mở rộng cổng tên hãng sang `docs/`).

**Chưa xong / đang chờ chủ dự án:**
- Chọn bước kế (ĐỀ XUẤT ở mục vòng 11): A dừng soát cả lò, sang Buổi 0, soát theo keyword khi học tới với thước "0 sai cơ chế + 0 lỗi mã + cổng xanh, biên = nhỏ" (tính thử vòng 11: 10 / 17) · B soát tiếp thước cũ · C dừng soát.
- Buổi 0 là việc người học: điền `lab/.env` (không lên git), viết mù dòng Đoán, 3 phép phá cổng `core/` (`lab/04-ROADMAP-LAB.md` §3). Bài lab: chưa làm bài nào.
- Các thí nghiệm cần subllm hay Postgres dùng một lần chưa chạy (người viết không gọi subllm thật; Postgres phải hỏi trước).

**Ngoài git, cố ý:** `lab/.env` và `.env` gốc (khoá), `log/phu/*.files` (đường dẫn máy có tên thư mục case khách) — theo `.gitignore`.
