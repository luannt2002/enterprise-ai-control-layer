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
