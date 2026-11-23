---
name: lo-luyen-dua-tren-eais
description: "Chủ dự án muốn \"lò luyện đơn\" để hiểu 100% AI agent/LLM/MCP/Jev/RAG bằng cách tự làm lại, EAIS là đáp án; mới dùng AI qua prompt; 05/11 có bản O1 (L0–L8, 20 bài) + đợt đọc 100% mã EAIS"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-09T23:00:00.000Z
---

05/11/2026 tối: chủ dự án tự nói **chỉ mới dùng AI bằng prompt**, chưa hiểu agent / LLM / MCP / Jev / router / tool calling nằm ở đâu. Muốn lò luyện cho chính mình từ mức thấp nhất, theo mindset QIT / LT / TD; đòi "hiểu hết 100%". Không xây OmniHub, chỉ rút cách học.

**Tài liệu (đều ở `notes/`, chưa commit, chưa có GO dựng lò):**
- `learning-with/z-luannt-giai-phau-he-ai-va-lo-luyen-0511.md`: bảng trong/ngoài LLM, mổ 4 luồng, roadmap P0–P11 (12 dòng: 11 pha xây + P10 chỉ đọc).
- `lo-luyen/bao-cao-agent/`:
  - A1–A4 (đọc EAIS lõi/ứng dụng, cách làm việc, hạ tầng AI);
  - **O1** = chương trình độc lập L0–L8, 20 bài bắt buộc, thước đo `kiem` ở bài thứ 2;
  - **O2** = soát 4 tệp → KHONG-DAT (Jev bị nói ngược + đề xuất dọn làm mất nguồn), đã sửa 25 chỗ;
  - **B1–B4** = đợt đọc trọn 117/117 tệp mã chạy + phần w-prov.
- **Hai con số tách nhau** (O1 phản biện, mình đồng ý):
  - "máy đã đọc X% mã EAIS" = để soạn đáp án đúng; đo bằng `scratchpad/phu/do_phu.py` đếm dòng tool Read trả về trong transcript agent, đã kiểm cả 2 chiều.
  - "anh hiểu 100%" = **số bài ĐẠT / 20** do `kiem` ký; không đếm dòng đọc, giờ, token.
- **Sự thật đã đo:**
  - EAIS f24c0e9 có 35.944 dòng Go không-test, 117 tệp, 1.320 hàm Test.
  - Trước B1–B4 mới đọc 45,5 %.
  - w-prov = f24c0e9 + chưa commit (+1.938 dòng sửa, 12 tệp mới / 2.495 dòng).
- **Kết quả Jev S4 (dễ nói ngược):**
  - Số: B0 luật thuần 4 · B1 dò chỉ mục 23 · Jev 24 · B4 25 / 30.
  - **NO_JEV_NOW là vì không qua cổng −30 % lỗi** (chỉ bớt 1/7 lỗi), KHÔNG phải vì "thua luật".
- O1 khuyên bắt đầu như sau:
  - **L0.1 gọi LLM thô bằng Go net/http**;
  - **L0.2 tự viết `kiem`** (PASS/FAIL/INCONCLUSIVE, băm bộ ca, trần ngân sách);
  - MCP để tới L4 (tự viết JSON-RPC stdio), agent tới L3;
  - Jev chỉ là nhánh tuỳ chọn.
- Thư mục lò `opensource/lo-luyen-ai` **chưa tồn tại** (ĐỀ XUẤT).
- Các bài cần PG17 (L2.2, L7.3) và cần khoá LLM: hỏi trước, chỉ dữ liệu giả.

**Why:** người học cần thấy bên trong. Đếm dòng đọc là đo hoạt động; hiểu thật chỉ đo được bằng bài tự làm, có nhánh nền, có phép phá đỏ.
**How to apply:**
- Khi chủ dự án nói "bắt đầu lò", dựng Buổi 0 + L0.1 theo O1 §4.2.
- Mọi tên test/tệp làm đáp án phải `git grep` lại ở f24c0e9.
- Nhắc chủ dự án chọn một chương trình học tại một thời điểm (đang có Pilot S1 OmniHub + case khách).
- Liên quan [[eais-audit-0511-trang-thai]], [[khuon-bai-toan-truoc-khi-va]], [[omnihub-repo]].

**Cập nhật 05/11 tối:**
- Ba tệp người học đọc nằm ở `notes/lo-luyen/`:
  - `00-DANH-MUC-HIEU-TU-GOC.md` (bản đồ / đáp án T0–T8, ~650 dòng);
  - `01-LUONG-ROADMAP-EAIS.md` (agent TH đang gộp);
  - `02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md` (PHIẾU: chỉ câu hỏi, đáp án tra ở 00).
- Hàng đợi và cách đo độ phủ: `scratchpad/phu/HANG-DOI.md`, `do_phu.py` (đếm dòng tool Read trả về trong transcript).
- **Đã đọc trọn, máy đo được:**
  - EAIS 117/117 tệp mã chạy;
  - mindset 77 tệp;
  - `dew` đường chính, `jev-research`, `answer`, chunking ×3;
  - tài liệu roadmap: RM1–RM3, RN1.
- Chủ dự án chốt: **chỉ luồng + roadmap**. Bỏ docs case khách, ngoại lệ, đọc thân test, biến thể eais-wt. Đợt 2b (ragbot, hindsight, rea, pitboard, sigforge) tạm hoãn.
- **Khung chủ dự án tự mang về** (8 bước Goal-first…, 5 năng lực, 4 ô Known/Unknown) KHÔNG có trong learning-with ⇒ không gán cho QIT/LT/TD.
- **Nhãn:** 📝 / 🎬 / 💡 không được viết thành "QIT nói". "What is good?" là 🎬 (qit/14). Bản chuẩn là "Bốn luật luôn bật" (LUONG:28), không phải 9.
- **Rủi ro khuôn (đo 05/11):** lò có 20 md / 6.334 dòng, 0 `.go`, giống OmniHub (14 vòng / 12.093 dòng / 0 `.go`). Bước đúng tiếp theo là Buổi 0 + L0.1, không đọc thêm.
- **Soát độc lập 05/11 tối:**
  - 00 + 02: O3 KHONG-DAT (lộ đáp án ở phiếu, nhãn 📝/💡 thành lời QIT, 3.0 dạy sai, 2 định nghĩa "đã hiểu") → sửa → còn sót 1 chữ tên hãng → đã sửa.
  - 01: O4 KHONG-DAT → sửa → DAT.
  - Bản soát lưu ở `bao-cao-agent/O3-*`, `O4-*`.
- **Phát hiện cần chủ dự án quyết** (ghi ở 01 §5.1 A6): theo ghi chú `notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md:119-122,134-135`, bot thật gửi tài liệu tenant ra **bên nhúng thứ ba từ 30/10, chưa có đồng ý ghi lại của khách**; giấy (CHO:178) vẫn ghi "chờ tenant đồng ý".
- **Chủ dự án chốt 05/11 tối:**
  - **bỏ qua bot / luồng chat-crm** (kể cả vụ dữ liệu ra bên nhúng thứ ba: "kệ đi"), không nhắc lại;
  - **lò gọi LLM qua subllm** (trả lời câu t0-1);
  - all-in multi-agent phân tích **bản chất từng vòng lõi → ngoài** (đợt 6: D0–D4 → gộp `03-BAN-CHAT-TU-LOI-RA-NGOAI.md`).
- **Đợt 6 xong 05/11 ~22:30:** có `03-BAN-CHAT-TU-LOI-RA-NGOAI.md` (đáp án phần bản chất, 5 vòng V0–V4).
  - O5 vòng 1 chấm KHONG-DAT (4 chặn), vòng 2 chấm KHONG-DAT (2 chặn: sửa nửa vời) → đã sửa theo đúng câu O5 đề xuất; **chưa soát vòng 3**.
  - **Mẫu lỗi đã đếm:** cả 4 tệp tổng hợp (00/02, 01, 03, cộng O2 trước đó) đều KHONG-DAT ở lượt soát đầu, cùng lớp lỗi (trích sai dòng, khẳng định vượt quá điều đã đo).
  - ⇒ Theo luật "2 vòng cùng lớp lỗi ⇒ xét lại khuôn", **đề xuất dừng viết tài liệu, chuyển sang Buổi 0 + L0.1**, chờ chủ dự án chọn.
  - Lò lúc 22:11: 33 md / 9.144 dòng / 0 `.go`.
- **Phát hiện khái niệm từ soát O5:** các vòng KHÔNG lồng đều như củ hành. V2a, V2b, V4 phần lớn bù thẳng V0; V3 bù V2; V4 bù V3 chỉ ở vế thước đo, tiền và người ký.
- **06/11, roadmap lab chốt bản sau audit:**
  - `04-ROADMAP-LAB.md` là **phiếu** (20 bài L0.1→L7.3 + L6.3 / L8 đóng; Buổi 0 viết mù trước khi đọc).
  - `04-DAP-AN-LAB.md` là **đáp án**: hiểu gì, EAIS `tệp:dòng`, mindset, bảng phủ, nhật ký audit.
  - Audit AU1–AU4 đều KHONG-DAT (lộ đáp án; L6.1 phá xanh giả; L0.2 phá không đỏ; L5.2 không có nguồn điểm). Đã sửa hết bằng cách viết lại; **chưa soát vòng 2**.
  - Sự thật máy đã đo: `GOTOOLCHAIN=auto` (phải đặt local); pgx v5.5.5 đòi Go 1.19 (đã có trong cache); image `postgres:17` có sẵn.
  - subllm chỉ đọc 6 field (temperature, tools bị bỏ qua; không có logprobs / embedding); vai `tool` → 400.
  - **Còn chờ chủ dự án:** ai bật subllm; Postgres dùng một lần (`docker run --rm`); có tạm dừng Pilot OmniHub không.
- **06/11, CHUYỂN CHỖ:** lò giờ nằm ở `opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/` (gitignored qua `.gitignore:5`). `notes/lo-luyen` là symlink trỏ về đây.
  - Đọc `README.md` trước: thứ tự dùng, hệ ID (0.1–6.6 · L0.1–L8 · V0–V4 · S0–S10 · C0–C7 · K1–K26 · mã báo cáo), §4 chỗ đặt code lab.
  - Nhật ký chỉ ghi thêm ở `log/NHAT-KY.md`; công cụ đo ở `log/cong-cu/`.
  - Cổng EAIS sau khi chuyển: 6 PASS, 1 ĐỎ-NỀN (`TestDanhTinhChiConEAIS` do `docs/DEBUG-LO-TRINH.md`, không phải của lò).
  - Repo EAIS đã private: 06/11 trả 404.
  - **Bẫy:** `architecture_test.go` `sharedGoFiles` quét mọi tệp `.go`, kể cả tệp không theo dõi, và cấm chữ miền nghề. Đặt code lab `.go` trong repo thì `go test .` đỏ, trừ khi thêm 1 dòng bỏ qua `docs/sources`. Chủ dự án chưa chốt (a) `lab/` + 1 dòng, hay (b) để ngoài repo.
  - **Bẫy:** đừng `go env -w GOTOOLCHAIN=local`, vì EAIS đòi Go 1.26. Chỉ đặt cho từng lệnh của lò.
- **06/11, chốt lab:** `docs/sources/lo-luyen/lab/` (git riêng cục bộ, commit `cc0c9aa`). EAIS `architecture_test.go` thêm `|| path == "docs/sources"`, **CHƯA commit**, đã chứng minh bằng bảng chân trị 2 tệp thử. Buổi 0 còn: chủ dự án tự phá cổng `core/` (bước 3), viết mù 4 con số và commit (bước 5), điền `.env` (provider/model/đơn giá). Sau đó mới tới L0.1.
- **06/11 chiều, AU5 + push:** audit 5 người soát chỉ đọc; mọi tệp DAT (03 v5, đáp án v3, 01/02/nhật ký v2, 00 v5, phiếu/README/lab v8). Lớp lỗi "đường lộ đáp án" lặp 4 vòng ⇒ đổi khuôn: **MỘT luật đọc duy nhất ở README §1** (kỷ luật, không phải cổng máy; cổng thật = Đoán commit trước + ô "đã lộ"). Báo cáo `bao-cao-agent/AU5A…E` (mọi vòng).
  - Chủ dự án chọn "đẩy thẳng main": EAIS `d0d9554` (cổng kiến trúc bỏ qua docs/sources) + `15950e1` (lò; .gitignore chỉ mở docs/sources/lo-luyen, loại lab/ và log/phu/*.files) đã push qua SSH alias `git@github.com-luannt2002:…` (remote origin là HTTPS, không auth được). Push kéo theo 24 commit cũ chưa từng CI ⇒ **CI chưa xem được** (máy không có gh, repo private).
  - **Bẫy:** đừng chạy `go vet/test ./...` của EAIS với `GOFLAGS=-mod=mod`: go tự sửa go.mod (bỏ `// indirect` ở fpdf, excelize). Đã khôi phục. go.mod HEAD có 2 dep trực tiếp ghi indirect (follow-up `go mod tidy` riêng, chưa làm).
  - pgx v5.5.5 thiếu x/crypto v0.17.0 + x/text v0.14.0 trong cache ⇒ lò dùng `lib/pq@v1.10.9`.
  - Lab: git riêng `cc0c9aa` → `6dd7d59` → `1b5d803`. Buổi 0 còn: điền .env, 3 phép phá cổng (phá 3 trên core2/), viết mù `Đoán: a=…d=`, commit.
- **06/11 khép phạm vi roadmap:** push thêm `b0f7190` (audit 30/10 + D-MVP-01 ĐỀ XUẤT) và `f0a2835` (sổ debug riêng `docs/DEBUG-LO-TRINH.md` chuyển nguyên văn vào `lo-luyen/nguon/DEBUG-LO-TRINH-2110.md`, theo lựa chọn chủ dự án). EAIS main = f0a2835, cây sạch, **7/7 cổng gốc PASS** (hết đỏ nền danh tính). Lab commit trong git riêng của `lab/`, không lẫn EAIS.
- **06/11 đổi hướng: HIỂU TRƯỚC, THỰC HÀNH SAU.** Tệp chính `ROADMAP-HIEU-TU-GOC-DEN-NGON.md` (Bước 0 mindset → T0–T7 hiểu, không code → T8 cổng đóng → Thực hành = 04 lab). Soát AU6 3 vòng → DAT; push `596800d`. Bẫy đã sửa: trần thật 10 s/30 s (không 60), 4 vai EAIS không gồm Jev, mặc định 0 lời gọi model (S4/S6/S8 khi bật), L10 = quy trình điều phối đang chạy.
- **06/11: lab/ nay nằm TRONG repo EAIS** (chủ dự án chọn), push `a16ff7d`. Git riêng cũ của lab (3 commit khung) cất ở scratchpad phiên (`lab-git-backup-0611`, có thể mất). `lab/.env` và `log/phu/*.files` vẫn bị loại. CI EAIS kiểm gofmt + tên nhà cung cấp trong .go của lab ⇒ `gofmt -w` trước commit, tên provider/model chỉ ở .env; commit lab tách riêng `lab: …`.
- **06/11 tối: 17 TỆP KEYWORD, MỘT CỬA VÀO.** Chủ dự án đòi mỗi khái niệm một tệp sâu (lý thuyết + thực hành), khuôn **User story / Pre-condition / AC / DoD / Description (5.1 Diagram …)**, và **một người viết, không dùng agent phụ**.
  - Mục lục duy nhất: `lo-luyen/keyword/README.md`. Gồm 17 tệp = 14 khái niệm (01 LLM · 02 Context · 03 Hallucination · 04 API · 05 Tool · 06 Agent · 07 MCP · 08 Skills & Harness · 09 Embedding · 10 RAG · 11 Router/Jev · 12 Eval · 13 Compute-aware · 14 Multi-tenant & an ninh) + 3 ghép (15 EAIS ghép lại · 16 Mindset build · 17 Kinh nghiệm ca hỏng thật). Bảng phủ 57 mục roadmap + L0–L10 nằm trong README đó. Bài cuối nằm ở lab, cổng đóng là một mục của README.
  - Đã viết 01–05 (CHƯA commit, CHƯA soát độc lập); mã ở `lab/kw01..kw05` (chạy được, gofmt/vet sạch; kw03 có test + đột biến đỏ).
  - Cách viết: skill `lo-luyen/.claude/skills/viet-keyword/SKILL.md` (thay `log/phu/chung-keyword.md`).
  - **Chủ dự án gửi bài HBR "workslop" và nói làm việc không hiệu quả.** Tự soát: viết nhanh hơn người đọc (2.921 dòng / 5 tệp khi người đọc chưa xong 01), nhiều cửa vào chồng nhau (README lò vẫn ghi ROADMAP-HIEU là tệp chính), đổi khuôn giữa chừng. Chủ dự án bảo **tạm dừng viết**, hiểu luồng, viết lại theo luồng mới. Việc còn treo: dọn một cửa vào (README lò trỏ keyword/README; 00/01/02/03/ROADMAP-HIEU sang nguon/?) — chưa làm, chờ chủ dự án.

**06/11 chiều muộn — chốt cấu trúc một cửa (chủ dự án: "chuẩn hết ở đây", "đập EAIS để hiểu từng cái"):**
- Cửa vào DUY NHẤT = `lo-luyen/README.md` (roadmap + 17 phiếu theo khuôn User story/Pre-condition/AC/DoD/Description+Diagram). `keyword/README.md` chỉ còn 3 dòng trỏ lên.
- Thứ tự = đập EAIS, 5 chặng: 1 lõi (01–04) · 2 vỏ tất định (05 Tool, 06 Router/Jev, 07 Multi-tenant, 08 Eval) · 3 tri thức + tiền (09, 10, 11 Compute) · 4 vùng đóng + build (12 Agent, 13 MCP, 14 Skills&Harness) · 5 ghép (15–17). Đã đổi số tham chiếu trong 01–05 (19 chỗ).
- Lab (20 bài L0.1–L7.3) chia vào 5 chặng; `lab/04-ROADMAP-LAB.md` §0 đã theo thứ tự mới.
- Đã chuyển 00–03, ROADMAP-HIEU, bao-cao-agent vào `nguon/`; 04-ROADMAP-LAB, 04-DAP-AN-LAB vào `lab/` (giữ tên).
- 3 tệp hiểu (EAIS lịch sử ở notes/eais, learning-with + video QIT ở nguon/learning-with) đã đọc trọn và nối vào README mục 1.7; TD = "anh đi trước" (chỉ có 3 ý lt/07:25–35).
- Bắt được lỗi nhờ đọc lại tệp 3: spec MCP 2026-07-28 bỏ bắt tay initialize (server/discover) — phiếu 13 đã sửa.
- Vẫn CHƯA commit. Tệp sâu 06–17 chưa viết.
- 06/11 tối: skill chuẩn chung `lo-luyen/.claude/skills/hoc-sau-keyword/SKILL.md` (khuôn, 9 bước, thang bằng chứng THEORY→RUNTIME_VERIFIED/UNKNOWN, hợp đồng thí nghiệm, SMOKE khi n<20, bài học đã trả giá); `viet-keyword` chỉ giữ phần riêng của lò. 01–05 đã soát lại theo chuẩn này (5.10, 5.11, nhãn bằng chứng). Phát hiện chờ chủ dự án: EAIS chặn cả định mức lít lấy từ tài liệu (knowledge.go:329-349).


**06/11 đêm — 01–15 đã COMMIT (15 commit `0d7c784`…`5577239` trên main, chỉ chạm lò), CHƯA PUSH:** chủ dự án nói repo EAIS đã private, bảo "chuẩn hết rồi commit hết lên". Lệnh push qua SSH alias bị classifier chế độ auto từ chối ⇒ chủ dự án tự push hoặc cấp quyền. 16–17 chưa viết.
- **Cổng tên hãng `TestKhongTenHangTrongMa` bỏ qua mọi tệp `docs/`** (`ten_hang_test.go:107`) ⇒ CI KHÔNG quét mã lab (dòng trên "CI kiểm tên nhà cung cấp trong .go của lab" là SAI; chỉ gofmt đúng). Phá thử bằng tệp tạm 3 tên hãng: cổng vẫn ok. Trước commit lò phải tự quét bằng danh sách băm `tenHangSHA256` (đã lọt 1 tên hãng trong comment `lab/kw11/cache`, đã bỏ). ĐỀ XUẤT mở rộng cổng ở `log/HANG-DOI.md`.
- Commit lò: chẻ chuyển tệp · skill · 01–05 · mỗi keyword 06–15 một commit · README · log; message `lò: …` + dòng `Cổng:`.
- **06/11 khuya: 01–17 ĐÃ VIẾT + COMMIT** (thêm `586ebac` 13 TN3 · `3a69748` 16 · `c16e9ca` 17 · `e02f986` README); 19 commit trước origin, **chưa push** (classifier chặn; chủ dự án tự push qua SSH alias). Chưa soát độc lập tệp nào. Cổng tên hãng cục bộ cho lò: `lab/kw17/tenhang` (dùng danh sách băm của `ten_hang_test.go`). TN2 tệp 17 đo: +8.887 dòng keyword / 0 dòng sổ học ⇒ việc kế là chủ dự án làm Buổi 0 + tệp 01, KHÔNG viết thêm; soát độc lập 17 tệp là việc còn lại của người viết.
- **06/11 khuya: ĐÃ PUSH** theo lệnh chủ dự án: `a16ff7d..e02f986` qua SSH alias; `ls-remote` main = e02f986. CI trên GitHub chưa xem được (máy không có gh).

**Trạng thái 09/11 (khuôn B):** soát độc lập vòng 1–4 của 17 tệp keyword đều KHÔNG ĐẠT (vòng 4: 0/17). Chủ dự án đã chọn ngưỡng ≥ 12/17 ĐẠT + 0 lỗi chặn, trượt thì khuôn B ⇒ nội dung **đóng băng**: chỉ sửa câu sai cơ chế, còn lại ghi "Lỗi đã biết" cuối 5.10 mỗi tệp; bước kế là **Buổi 0** (người học). 63 tệp CHƯA commit (README §6: chỉ commit khi chủ dự án ra lệnh lần đó). Bốn cổng máy ở `lab/cong` (hopdong · trichdan + nhãn + sổ `so.tsv` · dotbien · phieu) chỉ kiểm hình thức; lớp lỗi cổng không bắt là **sai cơ chế** (câu về đường đi trong mã) và **luật không có test giữ**. Câu cơ chế phải đo bằng test dò trên `git archive f24c0e9` ở scratchpad (hàm thử `congTrinhHoi` của `core/pipeline`), không suy từ chú thích. Xem [[khuon-bai-toan-truoc-khi-va]], [[cham-2-lop-dat-khong-dat]].

**Cập nhật 09/11 đêm (bỏ khuôn B):** chủ dự án nói "làm hết đi chuẩn đi" ⇒ sửa hết ~45 mục "Lỗi đã biết": mỗi luật có đột biến sống thì thêm test + dòng `dotbien.tsv` (72 → 110 dòng, cả bảng đỏ đúng lý do); sửa mã lab có lỗi thật (kw01 bigram, kw03 NaN, kw04 Retry-After ngày giờ HTTP, kw06 hai lối không chắc, kw13 haitang lược đồ đóng); tách 5 tệp lab > 120 dòng; dẫn chú thích → dẫn mã; "chạy 1 lời gọi trước" → chạy khô; bỏ `cd lab`; cổng `trichdan` có tiền tố `lw/` (cổng nhãn lúc đầu bỏ sót nó, phá thử mới lộ). Khối 5.10 mỗi tệp đổi thành "Lỗi soát vòng 4: đã sửa". **Vẫn CHƯA commit** (luật [[khong-commit-khi-chua-cho-phep]]: "làm hết" không phải lệnh commit). Soát vòng 5 (3 người, cùng ngưỡng ≥ 12/17 + 0 chặn) chạy 09/11 đêm; prompt mẫu ở scratchpad `soat5-N-prompt.txt`.
- **Vòng 5 (09/11 đêm): 3/17 ĐẠT** (06, 11, 17), 0 chặn ⇒ khuôn B lần 2: đã sửa câu sai cơ chế (định mức có HAI chốt `ask.go:700` + S9; EAIS→subllm thiếu `provider` = 400; S9 không kiểm phủ định; `ForbidDimensions` chỉ chiều của chỉ số pack; cổng "4 vai" không ép chỗ dùng), lỗi còn lại ở "Lỗi soát vòng 5: chưa sửa" cuối 5.10. Cổng `dotbien` nay coi panic là đỏ sai lý do. Đang chờ chủ dự án chọn A (Buổi 0) / B (thêm vòng, có hạn + ngưỡng) / C (đổi thước ĐẠT); ĐỀ XUẤT A. Vẫn CHƯA commit.
- **09/11 khuya, chủ dự án "ABC làm hết":** C = bảng luật đóng (cột 7 `dotbien.tsv`, cổng đòi đủ; 139 đột biến, 119 luật); B = sửa hết lỗi vòng 5; vòng 6: **4/17 ĐẠT** (02, 04, 05, 06), README ĐẠT, 0 chặn ⇒ dừng vá theo ngưỡng người viết tự đặt (≥ 12/17, hạn 11/11), lỗi vòng 6 ghi "chưa sửa" cuối 5.10; A = Buổi 0 là việc người học (Đoán mù, 3 phép phá cổng `core/`). Dãy vòng 3→6: 2→0→3→4. Bài học thước C: một luật một test chỉ ghim một biên. 86 đường chưa commit; chờ "commit".
- **09/11 khuya, "làm chuẩn hết":** bỏ dừng vá; sửa hết lỗi vòng 6 (161 đột biến / 124 luật; câu cơ chế 01, 03, 11, 13, 15, 17). Soát vòng 7 đang chạy (prompt `soat7-N-prompt.txt`: người soát PHẢI chạy đột biến thật trong thư mục nháp). Còn nhỏ giữ: 01 luật "máy gần nhất", 06 dòng in, 16 "agent". CHƯA commit.
- **Vòng 7: 4/17** (01, 02, 06, 10), 1 chặn (03 "S3 không tìm thấy máy 09": sai, đo lại bằng test dò). Đã sửa hết; 191 đột biến / 136 luật. Vòng 8 đang chạy: theo câu 5 CLAUDE.md, vòng 8 không tăng (≤ 4) ⇒ dừng vá, hỏi chủ dự án chọn khuôn (ĐỀ XUẤT: DAT = 0 câu cơ chế sai + cổng xanh; đột biến tự nghĩ sống → hàng đợi test). CHƯA commit.
- **Vòng 8: 5/17** (01, 05, 06, 09, 10), README ĐẠT ×3, 0 chặn ⇒ có tăng, sửa tiếp. Lớp lỗi chủ đạo: đột biến biên người soát tự nghĩ (12/16 "nên sửa"). Sửa ở tầng cao hơn: công cụ `log/cong-cu/tusinh.py` sinh đột biến theo kiểu người soát hay dùng (bỏ ToLower/TrimSpace, byte/rune, bỏ neo, lệch biên, tắt một vế, bớt phần tử, bỏ câu lệnh), chạy toàn bộ test gói, in đột biến sống; luật mới ở skill viet-keyword §4 (chạy trước khi gửi soát). Lượt 1: 146 sống / 634; xét xong thêm test + 43 dòng bảng (242 dòng / 150 luật). Bẫy: kw04 `429-khong` thiếu mã trạng thái ⇒ handler sập, test xanh sai lý do — cổng dotbien bắt. Bẫy: chép `tệp:dòng` từ báo cáo người soát mà không mở ⇒ cổng trichdan bắt (`pipeline.go:642` rỗng). Prompt soát vòng 9: `scratchpad/soat9-N-prompt.txt` (chép lab bằng tar, bỏ `.env*`). CHƯA commit.
- **Vòng 9: 2/17** (02, 11), README ĐẠT, 0 chặn; 5 tệp ĐẠT vòng 8 đều trượt. Dãy 3→9: 2,0,3,4,4,5,2 (sổ: log/NHAT-KY.md). 20 nên sửa = 4 lỗi thật mã lab (kw07 che JSON/Basic, kw08 digest rỗng, kw09 "khối?", kw16 "chưa rõ.") + 4 câu sai (01 vế đỏ TN1; 14/15/17 "CI cấm SKIP" — sửa ở 08 mà không lan, luật mới skill §3) + 12 biên. Đã sửa hết; bảng 263 dòng / 151 luật; 4 cổng xanh. **DỪNG phóng vòng 10**, hỏi chủ dự án chọn thước (ĐỀ XUẤT: biên thiếu ca = nhỏ, ĐẠT = 0 sai cơ chế + 0 lỗi thật + cổng xanh + quét tự sinh đã xét). Prompt soát: scratchpad/soat9-N-prompt.txt (đổi soat9→soat10). CHƯA commit.
- **10/11:** chủ dự án "tiếp tục … làm chuẩn" (không chọn đổi thước) ⇒ giữ thước cũ; tusinh.py thêm 4 kiểu (tắt nhánh, lùi biên, regex bớt lựa chọn/lượng từ, bớt ký tự tập); quét 1.105 đột biến, 65 sống mới, 21 thêm test; bảng 284 dòng / 160 luật xanh. Soát vòng 10 đang chạy (prompt soat10-N). CHƯA commit.
- **Vòng 10 (10/11): 7/17** (01, 02, 05, 06, 09, 10, 11); dãy 3→10: 2,0,3,4,4,5,2,7. Lỗi thật đã sửa: kw03 `\b` ASCII ("3 kỳ"→3000), kw15 "máy 031", kw07 tên khoá ghép, kw13 thông báo tenant, kw14 path.Clean. Bẫy: sửa nhật ký mà quên README + dòng đầu 17 tệp (README trượt). Bảng 307 dòng / 164 luật xanh. Soát vòng 11 (prompt soat11-N). Bản chép làm việc: scratchpad/viet10 (có NHAT-KY.md lạc vào viet10/keyword — đừng đồng bộ ngược). CHƯA commit.
- **Vòng 11 (10/11): 6/17** (02, 05, 06, 08, 11, 12); dãy 3→11: 2,0,3,4,4,5,2,7,6. Đã sửa hết (5 câu sai cơ chế: 03 EAIS đọc "4.000" là nghìn; 04; 10 luật chủ đề không chặn "máy bay"; 15/README S4 nhúng+xếp lại khi dò; 3 lỗi mã: kw07 Bearer/JSON, kw09 NFD, kw15 thiếu máy). Bảng 325 dòng / 168 luật, 4 cổng xanh. **DỪNG vòng 12**, hỏi chủ dự án: ĐỀ XUẤT dừng soát cả lò, sang Buổi 0, soát theo keyword khi học tới, thước = 0 sai cơ chế + 0 lỗi mã + cổng xanh, biên = nhỏ (tính thử vòng 11: 10/17). Bản chép làm việc: scratchpad/viet11. Bẫy: sửa mã lab xong phải dò lại `kwNN/...:dòng` trong tệp (cổng chỉ kiểm dòng có chữ). CHƯA commit.
- **11/11 ĐÃ COMMIT + PUSH** (chủ dự án: "viết hết report… đồng bộ lên git"): 3 commit mới 0b0c83a (lab) · 1236918 (17 keyword, README, skill) · 49b9c32 (nhật ký + báo cáo trạng thái 11/11 + HANG-DOI), cùng 19 commit cũ chưa push → remote main = 49b9c32 (ls-remote khớp). Ngoài git cố ý: .env, lab/.env, log/phu/*.files. Fixture `sk_live_` trong kw07/che/bien_test.go đã tách sau tiền tố. Báo cáo trạng thái ở cuối log/NHAT-KY.md. CI chưa xem (máy không có gh). Vẫn chờ chủ dự án chọn A/B/C.
- **11/11 (2): chủ dự án "đưa hết lên git, đừng giấu gì, git private"** (đã kiểm repo private: GitHub 404 khi không đăng nhập) ⇒ `git add -f` lab/.env (8 biến cấu hình, 0 khoá) + 40 log/phu/*.files (0 dòng giống khoá; có tên thư mục case khách) → commit 1c7d6fa, push, remote = 1c7d6fa. Không sửa .gitignore. CHƯA đưa `.env` gốc EAIS (434 dòng, 17 dòng khoá/mật khẩu/DSN thật): hỏi chủ dự án trước vì đẩy khoá vào lịch sử git khó gỡ.
- **11/11 (3): chủ dự án "đưa 100% logic, giá trị biến thì đừng"** ⇒ e1ac1b6 (push, remote khớp): .env.example gốc thêm 36 biến (tên + chú thích, không giá trị; chú thích đã bỏ 1 khoá thật nằm trong chú thích, mẩu khoá, tên tenant khách, tên hãng); lab/.env.example; `git rm --cached` lab/.env (vẫn ở máy). Prompt hệ thống 228 dòng của cầu chat coi là giá trị, không lên. Commit 1c7d6fa trong lịch sử còn giá trị lab/.env (URL, provider, model, đơn giá; không khoá) — gỡ khỏi lịch sử cần force-push main, đang hỏi chủ dự án. Bài học: chú thích trong .env có thể chứa khoá thật — luôn quét cả dòng #.
