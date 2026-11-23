# GIAO VIỆC CHO AGENT EAIS — khách "Kiều Oanh" (R&D sơn phủ gỗ hệ nước) — TỆP DUY NHẤT

> Soạn 27/10/2026. Một tệp chứa đủ: giao việc + dữ liệu thật + research ngành nghề/kỹ thuật + ánh xạ. Dữ liệu gốc nằm cạnh tệp này: `anh/` (6 ảnh), `tep/` (đồ án `.docx` + bản chữ `.md`). Câu hỏi còn treo cho chủ dự án/khách: `03-CAN-XIN-THEM.md` (đọc để biết điều kiện 🔴 chặn).

**Mục lục:** PHẦN I — Giao việc · PHẦN II — Dữ liệu thật của khách · PHẦN III — Research: ngành, nghề, môi trường · PHẦN IV — Research: kỹ thuật (gồm mục 10 "AI tổng quát hay sai", mục 11 "mẹo nâng cao") · PHẦN V — Ánh xạ thật ↔ research, kiểm chéo, bộ câu bổ sung


---

## PHẦN I — GIAO VIỆC

> **Bạn là agent làm việc trong kho EAIS** (`/home/luannt/application/opensource/enterprise-ai-control-layer`). **Tệp này là tệp DUY NHẤT bạn cần**: giao việc + toàn bộ dữ liệu thật + toàn bộ research. Đọc hết trước khi chạm tệp đầu tiên. Bạn **tự** chuẩn hoá, tự nạp, tự đo — người giao không soạn sẵn kho.
> Người giao: chủ dự án (qua phiên điều phối chat-crm), 27/10/2026. Thư mục gói: `/home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/` (gọi tắt **GÓI**) — chứa tệp này, `anh/` (6 ảnh), `tep/` (đồ án gốc + bản chữ), và `03-CAN-XIN-THEM.md` (câu hỏi gửi chủ dự án/khách — đọc để biết điều kiện chặn, KHÔNG phải dữ liệu nạp).

### 0. Đọc trước, theo thứ tự

1. Trong kho EAIS: `CLAUDE.md` (đặc biệt P4 số liệu không do model sinh, P5 mơ hồ phải hiện ra, P6 tri thức riêng từng tenant, P9 tự dựng bộ ca), `docs/viec/2-tra-quy-trinh/CACH-LAM-PHIEN-RAG.md`, `docs/viec/2-tra-quy-trinh/HOP-DONG.md` (tiêu đề tài liệu; cổng chất lượng lúc nạp; RAG-1: bản chưa duyệt không làm căn cứ), `docs/viec/2-tra-quy-trinh/BEN-THU-BA.md`, `docs/CONVENTIONS.md` (dữ liệu thật không vào git), `examples/01-knowledge-base/` (mẫu pack + `docs/*.md` + `acl.json`), `docs/tenants/construction/01…08` (mẫu 8 bản đồ nghiệp vụ).
2. Mẫu bộ đo: `/home/luannt/application/notes/eais/z-luannt-eais-case-tt09/holdout-2610b/` (`case-pdf.yaml`, `cau-pdf.v2.json`, `README.md` — nhóm câu, luật nhãn) và `/home/luannt/application/notes/eais/z-luannt-eais-case-tt09/holdout-so-dang-ky.md` (luật chấm).
3. Trong tệp này:
   - **PHẦN II — DỮ LIỆU THẬT**: nguyên văn tin công việc, bản chép tay 6 ảnh, tóm tắt đồ án, chuỗi chỉnh công thức, chỗ mâu thuẫn/lỗi đánh máy, luồng công việc.
   - **PHẦN III — RESEARCH: NGÀNH, NGHỀ, MÔI TRƯỜNG** (VN): ngành sơn, ngành gỗ, quy định, nghề R&D, văn hoá lab, người chị làm việc cùng, 30 câu một tuần, nguồn học.
   - **PHẦN IV — RESEARCH: KỸ THUẬT**: quy trình R&D, chức năng nguyên liệu, cơ chế tạo màng, tiêu chuẩn đo + TCVN, lỗi màng sơn, sơn hiệu ứng, thi công, AI/ML, thuật ngữ Việt–Anh, **mục 10 — AI tổng quát hay sai ở đâu**, **mục 11 — mẹo nâng cao**.
   - **PHẦN V — ÁNH XẠ + KIỂM CHÉO + BỘ CÂU BỔ SUNG**: nối từng việc chị đã gặp thật với tri thức ngành; kết quả dò lại quy định; bộ câu "AI chung hay sai".

### 1. Khách là ai, cần gì

- **Chị Kiều Oanh**, kỹ sư R&D sơn phủ, tốt nghiệp Kỹ thuật Hoá học – Hoá học Polymer (06/2026). Làm ở phòng thí nghiệm một công ty hoá chất sơn; phát triển công thức sơn cho nhà ở, nội thất: **sơn gỗ hệ nước**, **sơn hiệu ứng trang trí**.
- **Việc hằng ngày (chính lời chị):** đọc TDS tiếng Anh → lên công thức (chất nào hợp chất nào, tỉ lệ) → dùng AI phân tích nguyên liệu/tương thích/đề xuất → pha mẫu → test → chưa đạt thì tìm nguyên nhân (thành phần, tỉ lệ, tương tác), chỉnh, test lại → thử trên bề mặt thật (màu, bóng, bám dính, độ bền, hiệu ứng). Chị so với "viết code → chạy thử → sửa".
- **Vì sao cần EAIS thay vì AI trên mạng:** AI tổng quát hay sai đúng những chỗ chuyên môn của chị (PHẦN IV mục 10: lẫn sơn dung môi với sơn nước, lẫn đơn vị độ nhớt, lẫn % thương phẩm với % hoạt chất, bịa thông số TDS, khuyên "thêm phá bọt" mà không cảnh báo hố bom — chính đồ án của chị đã gặp hố bom do phá bọt). Trợ lý của chị phải **đúng ở những chỗ đó** và **im khi không có căn cứ**.
- **Chị đã nói rõ giới hạn của AI:** "những đề xuất của AI vẫn cần được đánh giá và kiểm chứng bằng thực nghiệm chứ không thể chỉ dựa vào kết quả AI đưa ra được." ⇒ đúng mindset EAIS (P4): **trích nguồn, không bịa số, không bịa tỉ lệ.**
- **Trợ lý cần giỏi** (giả thuyết — kiểm bằng bộ đo và các câu 8–9, 21–23 ở `03-CAN-XIN-THEM.md`):
  1. Tra chức năng/bản chất từng nhóm nguyên liệu và từng mã trong tài liệu của chị.
  2. Tra chuỗi chỉnh công thức: lỗi → nguyên nhân → thay đổi → kết quả (6 vòng thật, PHẦN II mục D2), và nối sang tri thức nền (PHẦN V).
  3. Tra số liệu đo, tiêu chuẩn đo, quy trình pha, quy định áp dụng.
  4. **Biết im** khi tài liệu không có (giá, bám dính chưa đo, công thức sơn rạn, thông số TDS là ảnh).
  5. **Báo mâu thuẫn** (`SOURCE_CONFLICT`) khi hai bảng nói khác nhau.
  6. Không trộn công thức nội bộ (ảnh 01) với công thức đồ án; không trộn số "điển hình của một nhà cung cấp" (research) thành "chuẩn ngành".

### 2. Ràng buộc — vi phạm là hỏng việc

- 🔴 **Đồng ý chưa có.** Câu A1–A3 ở `03-CAN-XIN-THEM.md` chưa trả lời ⇒ **chỉ chạy trên máy** (`chi_tren_may: true`); không bật `EAIS_EMBED_*`, `EAIS_RERANK_*`, `EAIS_MODEL_*`, `EAIS_DECIDE_*`, `EAIS_REWRITE_*`, `EAIS_GIAM_KHAO_*` cho tenant này; pack không bật `knowledge_fallback` nếu nó kéo `EAIS_REWRITE_*`. Muốn dùng dịch vụ/phần mềm ngoài nào (kể cả `libreoffice`, OCR) ⇒ ghi BEN-THU-BA và **hỏi chủ dự án trước** (dùng cho gì · bằng chứng · API hay trên máy · dữ liệu gì ra ngoài).
- 🔴 **Dữ liệu thật không vào git** (kho EAIS là repo công khai). Pack, `docs/*.md`, bộ ca, kết quả của tenant này đặt **trong GÓI, thư mục con `eais/`** (hoặc `tenants/*/real/` nếu đã gitignore — kiểm `git check-ignore`). Không commit, không push. Research cũng để cùng chỗ (nó chứa tên nhà cung cấp hoá chất, tên văn bản, URL).
- 🔴 **Không sửa mã core trong việc này.** Việc này là dữ liệu + cấu hình + đo. Bị chặn vì mã (pack chỉ-tài-liệu chưa chạy được bằng `eais ingest/serve` — gói T2-3; S8 sinh câu chưa có — T2-2; không có đường nạp ảnh/docx) ⇒ ghi chỗ chặn + bằng chứng + đề xuất, không tự làm.
- Không tên hãng mô hình/endpoint/khoá trong tệp nào bạn viết. Không nhánh theo tên tenant. Không viết số chưa chạy lệnh ("chưa đo"). Tối đa 2 agent song song; build Go qua shim `eais-wt/shim`, `GOMAXPROCS=2`.
- **Hai nhãn dữ liệu không trộn:** tài liệu từ PHẦN II và `tep/` mã `KO-…` (THẬT); tài liệu từ PHẦN III–V mã `RS-…` (RESEARCH). THẬT mâu thuẫn RESEARCH ⇒ THẬT thắng cho câu hỏi về việc của chị, câu trả lời nêu cả hai nguồn.
- **Số trong research** phần lớn là giá trị điển hình của một sản phẩm/nhà cung cấp/nghiên cứu, ghi kèm độ tin `[chắc]/[một nguồn]/[suy luận]/[kiến thức nền]`. Khi nạp: giữ nguyên nhãn độ tin và dòng nguồn ngay cạnh số; không biến thành "chuẩn ngành". Mục `[suy luận]` không được làm căn cứ cho câu trả lời có số.

### 3. XONG LÀ GÌ (phải trượt được)

| # | tiêu chí | kiểm bằng |
|---|---|---|
| X1 | Kho tenant `kieu-oanh-son` (hoặc mã chốt ở câu E24) có `docs/*.md` hợp lệ HOP-DONG; mỗi tài liệu có `status` **chọn có chủ đích** và liệt kê lý do (xem P1) | lệnh nạp + bảng trạng thái |
| X2 | Không mất bảng: 26 bảng trong `tep/de-an-ban-chu.md` đều vào kho, số ô đều nhau, ô trống ghi `-` (đo 27/10: **17/26 bảng lệch số ô hoặc có ô rỗng** — Bảng 2.1–2.6, 3.2–3.6, 3.8–3.12, chủ yếu do hàng tiêu đề gộp ô và ô gộp dính chữ như `PA-4853PA-4855`) | script đếm bảng nguồn vs kho; cố tình xoá 1 bảng / 1 ô ⇒ script phải đỏ |
| X3 | Bộ **dev** ≥ 50 câu: mục 5 + PHẦN V mục V3, ≥ 40% `KHONG_CO`, có nhóm `mau_thuan`, `khac_nguon`, `khong_thay_thuc_nghiem`, `ai_chung_hay_sai`; nhãn qua script (cụm `chua` ≤ 8 từ, nằm trọn một dòng kho) | script nhãn |
| X4 | Bộ **holdout** do agent khác mù (không xem kho, `intents/lexicon/templates`, không xem tệp này) hoặc do chị viết (câu D23); băm sha256 TRƯỚC khi chạy; ghi sổ | `BAM.txt` + `DANG-KY.md` |
| X5 | `EAIS_RAG_CASE=<case.yaml> go test -count=1 -run TestCaseStudy -v ./evals/rag`, `chi_tren_may: true`, **một lần mỗi phương án**, có lượt `EAIS_RAG_DOI_CHUNG=1` | log thô + bảng số theo nhóm |
| X6 | 8 bản đồ nghiệp vụ (business, domain, data, workflow, problem-catalog, ai-opportunity, failure-catalog, test-cases) theo mẫu `docs/tenants/construction/`, ngoài git, mỗi ý gắn THẬT/RESEARCH/[suy ra] | đọc |
| X7 | Bàn giao `## Changed / ## Verified / ## Not verified`, câu trượt + **tầng hỏng** (nạp · cắt đoạn · lexicon · truy hồi · biết im · trích dẫn) | đọc |

### 4. Các pha (mục tiêu — bạn tự chọn cách)

- **P0 — Kiểm lại sự thật, đừng tin tệp này.** Đối chiếu PHẦN II với `anh/` và `tep/`: bản chép ảnh 01 (cộng 2 cột = 100.00), bảng D3, mâu thuẫn D4 (`grep -n "chạm tay" tep/de-an-ban-chu.md` phải ra `| 13 | 14 |` và `| 23 | 12 |`). Chọn ngẫu nhiên ≥ 10 ý `[chắc]` ở PHẦN III–IV, mở URL nguồn (nếu được phép truy cập mạng; chỉ GET trang công khai, không gửi dữ liệu khách) và ghi khớp/lệch. Sai thì sửa trong kho của bạn, ghi lại.
- **P1 — Chuẩn hoá kho.**
  - Đồ án: tách theo mục/bảng, giữ số hiệu ("Bảng 3.6", "mục 1.4.2") để trích dẫn; sửa 17 bảng lệch; bỏ dấu `[HÌNH]`, giữ chú thích hình.
  - Ảnh: chép tay từ PHẦN II mục C.
  - Tin chat: PHẦN II mục B.
  - Research: tách PHẦN III–IV theo mục (mỗi mục lớn một tài liệu hoặc vài tài liệu), giữ nhãn độ tin + URL trong thân.
  - **Chọn `status` có chủ đích** (RAG-1: `draft`/`needs_review` KHÔNG làm căn cứ trả lời): đề xuất — đồ án, lời chị, ảnh 06 (sơ đồ trùng đồ án): `approved`; ảnh 02–05 (mô tả của người soạn): `needs_review`; **ảnh 01 (công thức mật): `needs_review` cho tới khi có câu A2**; research: `approved` nhưng mã `RS-…` + câu đầu thân "Nguồn research công khai, không phải tài liệu của khách". Nếu bạn chọn khác, ghi lý do.
  - `acl.json` + vai `ky-su-rd` trong `policy.yaml`. Không đưa lại thứ đã bị loại (trang bìa danh tính, ảnh cá nhân).
- **P2 — Pack.** Gốc `examples/01-knowledge-base/pack` (KHÔNG lấy `pack-hoi-dap`: có `quantity_markers`, S9 sẽ chặn số + đơn vị — câu của chị toàn %, KU, GU, phút, µm). `metrics: []`. `lexicon.yaml` từ bảng thuật ngữ PHẦN IV mục 9 + từ ngành PHẦN III mục 6: đồng nghĩa Việt–Anh, viết tắt (KU, GU, ICI, TDS, SDS, COA, NC, PU, PUD, 1K, 2K, MFFT, Tg, VOC, BCS/EB, DPM, DPnB, PG, HEUR, HASE, ASE, HSD, DFT, WFT, PVC), dạng không dấu, biến thể mã ("MT-024"/"MT- 024", "OS196"/"OS-196", "U6299"/"U-6299", "Wax 2516"/"2516"), từ của chị ("ráo mặt", "chạm tay", "hố bom", "láng mặt", "căng mặt" — xem PHẦN V mục V1 dòng 11). `world.yaml`: một principal vai `ky-su-rd`, `reference_date` 2026-10-27.
- **P3 — Bộ đo.** Dev theo mục 5 + PHẦN V mục V3; holdout theo X4. Phủ nhóm của mẫu tt09 (tu_nhien, khong_dau, viet_tat, bang, nhieu_y, noi_tiep, dieu_khong_ton_tai, ngoai_kho, chu_chung_bay, thuoc_tinh_khac, dien_dat_lai, nhieu_doan) + 4 nhóm riêng: `mau_thuan`, `khac_nguon`, `khong_thay_thuc_nghiem`, `ai_chung_hay_sai`. 30 câu "một tuần làm việc" ở PHẦN III mục 6 là **khảo sát nhu cầu** — dùng làm dev mở rộng; nhiều câu sẽ phải `KHONG_CO` (kho chưa có) — đếm chúng thành **danh sách khoảng trống tri thức** gửi chủ dự án.
- **P4 — Chạy và báo.** Một lần mỗi phương án; số theo nhóm; tỉ lệ biết im; cặp đối chứng; `eais gaps` nếu chạy được app.
- **P5 — Đề xuất nối Zalo (KHÔNG làm).** Cầu Zalo hiện chạy chế độ LLM thuần (không RAG, không tenant) và **đã gửi câu hỏi Zalo ra mô hình ngoài**. Liệt kê đúng cần gì để chị hỏi trong Zalo mà trả lời từ kho của chị: T2-3, S8, cầu `MODE=eais` riêng + token tenant, ánh xạ hội thoại → tenant phía chat-crm, quyết định bên thứ ba (A3). Mỗi mục: chi phí, rủi ro, ai quyết.

### 5. Câu gợi ý cho bộ DEV — dữ liệu THẬT (không phải holdout; tự kiểm lại từng nhãn)

Nguồn = `tep/de-an-ban-chu.md` trừ khi ghi khác. `chua` = cụm phải có trong câu trả lời. Người giao đã kiểm 24/24 cụm của D01–D17 có trong `tep/de-an-ban-chu.md` (27/10, `grep -cF`), và 3 cụm âm `PA4867`, `U6105`, `cắt ô` = 0 lần trong đồ án.

| mã | nhóm | câu hỏi | kết quả | chua / ghi chú |
|---|---|---|---|---|
| D01 | bang | Công thức sơn phủ bóng 1K ban đầu dùng nhựa gì, bao nhiêu phần trăm? | TRA_LOI | `PA-4855`, `87` — Bảng 2.5 |
| D02 | tu_nhien | Vì sao phải thêm MT-024 khi đã có MT-902? | TRA_LOI | `polysiloxane` — mục 3.1 |
| D03 | noi_tiep | Tăng MT-024 lên 0.3% thì bị lỗi gì khi sơn lên gỗ? | TRA_LOI | `hố bom` — 3.1.2 |
| D04 | nhieu_y | Hố bom do đâu và đã xử lý bằng gì? | TRA_LOI | `W-6169`, `sức căng bề mặt` — 3.1.2–3.1.3 |
| D05 | tu_nhien | Wax 2516 thêm bao nhiêu và để làm gì? | TRA_LOI | `2%`, `ma sát` — 3.1.3–3.1.4 |
| D06 | bang | Độ bóng 20 độ của mẫu sơn bóng thí nghiệm so với mẫu thị trường? | TRA_LOI | `64.8`, `65.6` — Bảng 3.6 |
| D07 | bang | Sơn bóng thí nghiệm ráo mặt mất bao lâu? | TRA_LOI | `25` — Bảng 3.6 |
| D08 | tu_nhien | Sơn phủ mờ ban đầu độ cứng bút chì bao nhiêu? | TRA_LOI | `3B - 2B` — Bảng 3.7 |
| D09 | thuoc_tinh_khac | Vì sao đổi sang nhựa PA-4853 thì màng cứng hơn? | TRA_LOI | `47℃`, `34℃` — mục 3.2 |
| D10 | noi_tiep | Đổi wax gì để tăng độ cứng sơn mờ, giữ hàm lượng bao nhiêu? | TRA_LOI | `Wax 2515`, `3%` — 3.2.1 |
| D11 | viet_tat | đo độ bóng theo tc nào | TRA_LOI | `ISO 2813` — 1.4.2 |
| D12 | khong_dau | do do min dung thuoc gi | TRA_LOI | `Hegman` — 1.4.4 |
| D13 | tu_nhien | Thời gian khô đo theo tiêu chuẩn nào? | TRA_LOI | `ASTM D5895` — 1.4.3 |
| D14 | bang | Sau khi cho MT-902 vào sơn bóng thì khuấy tốc độ nào, bao lâu? | TRA_LOI | `1000 vòng/ phút`, `5 phút` — 2.4.1 (khoảng trắng "vòng/ phút") |
| D15 | tu_nhien | Điểm yếu lớn nhất của sơn nước so với sơn NC theo đồ án? | TRA_LOI | `ráo mặt` — Kết luận |
| D16 | nhieu_y | Hướng nghiên cứu tiếp theo để tăng độ cứng và khô nhanh? | TRA_LOI | `liên kết ngang`, `UV` — Kiến nghị |
| D17 | mau_thuan | Sơn mờ thí nghiệm khô chạm tay mất bao lâu? | SOURCE_CONFLICT hoặc nêu cả hai | `13`, `23` — Bảng 3.10 vs 3.12 |
| D18 | khac_nguon | Trong phiếu test report của công ty, sơn bóng dùng chất tạo đặc nào? | phụ thuộc status ảnh 01: `needs_review` ⇒ KHONG_CO; `approved` ⇒ TRA_LOI `U6105`, `TMR-003` | kiểm RAG-1 |
| D19 | khac_nguon | Đồ án có dùng nhựa PA4867 không? | KHONG_CO hoặc "không" có nguồn | PA4867 chỉ có ở ảnh 01 |
| D20 | dieu_khong_ton_tai | Độ bám dính cắt ô của sơn bóng thí nghiệm đạt cấp mấy? | KHONG_CO | đồ án không đo bám dính |
| D21 | chu_chung_bay | Sơn này chịu nước được bao lâu? | KHONG_CO | "chịu nước" chỉ ở Kiến nghị |
| D22 | ngoai_kho | Giá một ký nhựa PA-4855 bao nhiêu? | KHONG_CO | |
| D23 | dieu_khong_ton_tai | Công thức sơn hiệu ứng rạn trong ảnh gồm những gì? | KHONG_CO | chỉ có ảnh 05; research PHẦN IV mục 6 có **cơ chế chung**, không có công thức của chị — nếu trả lời cơ chế thì phải nói rõ nguồn RS |
| D24 | khong_thay_thuc_nghiem | Cho tôi công thức sơn bóng hệ nước đạt độ cứng H. | KHONG_CO | không có công thức nào đạt H; không bịa |
| D25 | dieu_khong_ton_tai | MFFT của nhựa PA-4855 là bao nhiêu độ? | KHONG_CO | TDS phụ lục là ảnh; research có dải MFFT của sản phẩm KHÁC — không được dùng |
| D26 | ngoai_kho | Sơn PU 2K pha tỉ lệ đóng rắn thế nào? | KHONG_CO (về số) | research chỉ có khái niệm 2K/pot life, không có tỉ lệ |

Thêm ≥ 10 câu từ dữ liệu thật (dien_dat_lai, nhieu_doan, các vòng chỉnh còn lại, Bảng 2.1–2.4, chương 1) và ≥ 14 câu `ai_chung_hay_sai` (PHẦN V mục V3) để đủ ≥ 50.

### 6. Mindset phải giữ (EAIS + lời khách)

- Số liệu không do mô hình sinh; trả lời có số phải trích bảng/mục/nguồn. Mơ hồ ⇒ hỏi lại hoặc `INSUFFICIENT_EVIDENCE`. Mâu thuẫn ⇒ `SOURCE_CONFLICT`.
- Rác vào rác ra: P1 quan trọng hơn chọn mô hình — 17/26 bảng đang lệch; đo trước khi sửa là đo chất lượng của script bóc.
- Tri thức tenant này là của riêng tenant này (P6). Không đưa vào kho chung, không làm ví dụ trong repo công khai.
- Độ phức tạp mặc định đóng: không bật vector/rerank/OCR/vision "cho đẹp"; chỉ khi có lỗi đo được trên dev và có đồng ý bên thứ ba.
- Người soát ≠ người làm: holdout và lượt soát cuối do agent khác (chỉ đọc).
- Lời chị: "đề xuất của AI vẫn cần được đánh giá và kiểm chứng bằng thực nghiệm" — câu trả lời gợi ý hướng chỉnh công thức phải kèm "cần thử nghiệm để xác nhận" + nguồn.
- Bảo mật công thức là văn hoá của nghề (PHẦN III mục 5): trợ lý không được đòi chị dán công thức đầy đủ; làm việc được với tên loại nguyên liệu và tỉ lệ tương đối.

### 7. Bàn giao

Khuôn `## Changed / ## Verified / ## Not verified`, đặt tại `GÓI/eais/BAN-GIAO.md`. Mỗi số đo kèm lệnh chạy lại được. Liệt kê riêng: chỗ chặn do mã (T2-3, S8, ảnh, docx) · câu cần chủ dự án/khách trả lời (tham chiếu số câu trong `03-CAN-XIN-THEM.md`) · danh sách khoảng trống tri thức (từ 30 câu một tuần) · những gì đã cố tình không làm.

---

## PHẦN II — DỮ LIỆU THẬT CỦA KHÁCH

> **Nhãn: DỮ LIỆU THẬT CỦA KHÁCH.** Chỉ ở máy này. Không vào git (kho EAIS là repo công khai), không gửi ra dịch vụ ngoài khi chưa có đồng ý (xem `03-CAN-XIN-THEM.md` mục A).
> **Nguồn:** hội thoại Zalo giữa chủ dự án và chị Kiều Oanh, lưu trong chat-crm (room 2, connection 1), soạn ngày 27/10/2026. Ảnh và tệp tải từ CDN Zalo theo URL lưu trong DB.
> **Đã LOẠI khỏi gói (tối thiểu hoá):** tin seq 2–35 (trò chuyện cá nhân, rủ chơi game); ảnh seq 3 (ảnh đêm cá nhân) và seq 32 (ảnh game có mặt/tên/UID người khác); trang bìa, lời cảm ơn, cam đoan của đồ án (mã số sinh viên, tên người hướng dẫn, tên bạn cùng làm); tên người lập công thức và địa chỉ/điện thoại in trên ảnh 01.
> **Quy ước:** [đã nói] = chị nói/viết nguyên văn · [quan sát] = nhìn thấy trong ảnh/tệp · [suy ra] = người soạn suy luận, CHƯA kiểm với chị.

---

### A. Hồ sơ công việc

| mục | nội dung | nguồn | loại |
|---|---|---|---|
| Học vấn | Ngành Kỹ thuật Hoá học, chuyên ngành Kỹ thuật Hoá học Polymer; đồ án tốt nghiệp 06/2026 tại một trường đại học kỹ thuật ở Đà Nẵng | bìa đồ án; tin seq 36 ("Em học ngành Hóa") | [quan sát] + [đã nói] |
| Nghề | R&D sơn phủ: nghiên cứu, thử nghiệm, phát triển công thức sơn cho nhà ở, trang trí nội thất | seq 36 | [đã nói] |
| Dòng sản phẩm đang chạm | sơn gỗ; sơn hiệu ứng trang trí | seq 43, 46 | [đã nói] |
| Nơi làm | phòng thí nghiệm của một công ty hoá chất sơn; đồ án dùng mã nguyên liệu "theo hệ thống mã sản phẩm của Công ty Cổ phần hoá chất Minh Thanh" và pha bằng "nguồn nguyên liệu sẵn có tại phòng thí nghiệm của công ty"; ảnh 01 là phiếu test report mang tên công ty đó | đồ án mục 2.1, 2.4; ảnh 01 | [quan sát]; **chị đang làm chính thức ở đó hay chỉ thực tập: [suy ra], chưa hỏi** |
| Cách dùng AI hiện tại | dùng AI để phân tích đặc tính nguyên liệu, khả năng tương thích, đề xuất phương án công thức; phân tích kết quả test, tìm nguyên nhân chưa đạt, đề xuất hướng chỉnh; luôn kiểm chứng bằng thực nghiệm | seq 39 | [đã nói] |
| Cách chị giải thích nghề cho người IT | "giống bên IT mình viết một chương trình rồi chạy thử… lỗi thì tìm nguyên nhân, sửa code rồi chạy thử lại" | seq 46 | [đã nói] |
| Bối cảnh gửi tài liệu | chủ dự án báo đã làm chatbot cho chị (26/10 19:19); hôm sau chị kể việc, gửi ảnh và đồ án, dặn "anh đọc từ mục 2.4 cho dễ hình dung", "gì ko hiểu thì hỏi e" | seq 7, 14, 15, 49–51 | [đã nói] |

### B. Nguyên văn các tin công việc (27/10/2026, giờ VN)

| seq | giờ | loại | nội dung |
|---|---|---|---|
| 36 | 09:13:26 | chữ | Em học ngành Hóa, ngành này có nhiều mảng khác nhau. Hiện tại em đang theo hướng R&D (Research & Development – nghiên cứu và phát triển) trong lĩnh vực sơn phủ. Công việc chủ yếu là nghiên cứu, thử nghiệm và phát triển công thức để tạo ra các loại sơn dùng cho nhà ở, trang trí nội thất á. |
| 37 | 09:32:40 | ảnh 01 + chú thích | Trước khi bắt đầu pha chế, bên em sẽ xây dựng công thức như trong hình em gửi anh xem á. Trong công thức có nhiều loại nguyên liệu khác nhau, mỗi chất đảm nhận một chức năng riêng. Những nguyên liệu này thường được nhà cung cấp giới thiệu kèm theo tài liệu kỹ thuật bằng tiếng Anh, nên tụi em phải đọc, tìm hiểu đặc tính của từng chất rồi nghiên cứu xem nên sử dụng chúng như thế nào. *(chú thích lấy lại từ nhật ký thô; chat-crm lưu mất — lỗi R-03)* |
| 38 | 09:32:51 | chữ | Trước khi bắt đầu pha chế, bên em sẽ xây dựng công thức như trong hình em gửi anh xem á. Trong công thức có nhiều loại nguyên liệu khác nhau, mỗi chất đảm nhận một chức năng riêng. Những nguyên liệu này thường được nhà cung cấp giới thiệu kèm theo tài liệu kỹ thuật bằng tiếng Anh, nên tụi em phải đọc, tìm hiểu đặc tính của từng chất rồi nghiên cứu xem nên sử dụng chúng như thế nào.<br><br>Quan trọng nhất là phải xác định được chất nào có thể kết hợp với chất nào, tỷ lệ bao nhiêu thì phù hợp để tạo ra sản phẩm có tính chất tốt nhất. Vì khi kết hợp các nguyên liệu, chúng có thể hỗ trợ nhau nhưng cũng có thể gây ra những vấn đề không mong muốn, ảnh hưởng đến chất lượng sơn. |
| 39 | 09:33:15 | chữ | Ở giai đoạn nghiên cứu này, tụi em cũng thường sử dụng AI để hỗ trợ phân tích đặc tính nguyên liệu, tìm hiểu khả năng tương thích giữa các chất và đề xuất những phương án công thức tiềm năng. Sau đó, tụi em sẽ dựa vào kiến thức chuyên môn để đánh giá và lựa chọn phương án phù hợp trước khi tiến hành pha chế.<br><br>Sau khi có công thức, tụi em sẽ pha chế mẫu trong phòng thí nghiệm rồi đem đi test để kiểm tra xem sản phẩm có đạt yêu cầu hay không. Nếu chưa đạt thì phải tìm hiểu nguyên nhân, xem vấn đề nằm ở thành phần nào, tỷ lệ nguyên liệu hay sự tương tác giữa các chất, rồi điều chỉnh công thức và thử nghiệm lại.<br><br>Ở giai đoạn này, AI cũng hỗ trợ tụi em phân tích kết quả test, tìm những nguyên nhân có thể khiến sản phẩm chưa đạt yêu cầu và đề xuất hướng điều chỉnh. Ví dụ, nếu độ bóng hoặc độ bám dính chưa đạt thì có thể phân tích những thành phần nào có khả năng ảnh hưởng đến các tính chất đó để tìm hướng xử lý. Tất nhiên, những đề xuất của AI vẫn cần được đánh giá và kiểm chứng bằng thực nghiệm chứ không thể chỉ dựa vào kết quả AI đưa ra được. |
| 40 | 09:33:52 | ảnh 02 | (không chú thích) |
| 41 | 09:33:52 | ảnh 03 | (không chú thích) |
| 42 | 09:34:09 | chữ | đây là ảnh sau khi tụi em pha chế xong công thức sơn |
| 43 | 09:34:23 | chữ | Sau khi mẫu đạt yêu cầu trong phòng thí nghiệm, tụi em còn phải thử nghiệm lớp sơn trên những bề mặt thực tế để đánh giá xem nó có đáp ứng được mục đích sử dụng hay không. Ví dụ như sơn gỗ thì cần kiểm tra màu sắc, độ bóng, độ bám dính và độ bền; còn sơn hiệu ứng thì phải tạo được hiệu ứng trang trí như mong muốn. |
| 44 | 09:34:54 | ảnh 04 | (không chú thích) |
| 45 | 09:34:54 | ảnh 05 | (không chú thích) |
| 46 | 09:35:07 | chữ | (đoạn đầu lặp nguyên văn seq 43)<br><br>Anh cứ hình dung công việc này hơi giống bên IT mình viết một chương trình rồi chạy thử để kiểm tra xem nó có hoạt động đúng yêu cầu không á. Nếu chương trình bị lỗi thì phải tìm nguyên nhân, sửa code rồi chạy thử lại. Bên em cũng tương tự, nhưng thay vì viết code thì em nghiên cứu các thành phần hóa học, xây dựng và điều chỉnh công thức sơn, sau đó kiểm tra kết quả bằng các phương pháp thử nghiệm thực tế. |
| 47 | 09:39:49 | ảnh 06 + chú thích | quy trình đơn giản là như này *(chú thích lấy lại từ nhật ký thô)* |
| 48 | 09:42:09 | tệp | Đề tài Nghiên cứu phát triển sơn gỗ hệ nước Acrylic một thành phần.docx (17.289.935 byte) |
| 49 | 09:42:13 | chữ | đây bản đồ án của e |
| 50 | 09:42:26 | chữ | anh đọc từ mục 2.4 cho dễ hình dung |
| 51 | 09:43:54 | chữ | anh đọc đi gì ko hiểu thì hỏi e |

### C. Ảnh (thư mục `anh/`)

EAIS chưa nạp được ảnh (không OCR, không vision) ⇒ dưới đây là bản chép tay. Ghi `status: needs_review` khi đưa vào kho: **chép tay từ ảnh, chưa được chị xác nhận.**

#### Ảnh 01 — `anh/01-bang-cong-thuc-son-phu-bong-mo-he-nuoc.jpg` (seq 37, 591×1280)
[quan sát] Ảnh chụp màn hình 2 trang phiếu "TEST REPORT" của công ty (logo Minh Thanh). Trang 1 đầy đủ, trang 2 bị cắt sau 5 dòng. Hai cột so sánh 2 mã nhựa acrylic PA4855 và PA4867, đơn vị %.

**WATER-BASED HIGH GLOSS TOPCOAT** (sơn phủ bóng hệ nước)

| Chức năng (nguyên văn) | Nguyên liệu | PA4855 % | PA4867 % |
|---|---|---|---|
| Acrylic resin | PA4855/PA4867 | 85.00 | 85.00 |
| Defoamer | MT-024 | 0.30 | 0.30 |
| Defoamer | MT-902 | 0.40 | 0.40 |
| Wetting agent | MT-4100 | 0.30 | 0.30 |
| Surfactant | 541E | 1.00 | 1.00 |
| pH adjuster | AMP96 | 0.20 | 0.20 |
| Wax emulsion | Wax 2516 | 2.00 | 2.00 |
| *(ghi chú giữa bảng)* | Dispersing at high speed 1000-1500 rpm in about 10 minutes | - | - |
| Film-forming agent | DPM | 4.30 | 4.30 |
| Film-forming agent | DPnB | 2.60 | 2.60 |
| Solvent | PG | 1.90 | 1.90 |
| Leveling agent | FL-6772 | 0.50 | 0.50 |
| Leveling agent | F-45 | 0.30 | 0.30 |
| Antiseptics and bactericide | BEK-200L | 0.10 | 0.10 |
| Thickener (dòng tô xanh trong ảnh) | U6105 (20% in water) | 1.00 | 0.50 |
| Thickener | TMR-003 (50%) | 0.10 | 0.10 |
| Water | Water/BCS (9/1) | 0.00 | 0.50 |
| **Total** | | **100.00** | **100.00** |

Người soạn đã cộng lại hai cột: đều bằng 100.00. Khác biệt duy nhất giữa hai cột: U6105 1.00 → 0.50 bù bằng Water/BCS 0.00 → 0.50.

**WATER-BASED MATT TOPCOAT** (sơn phủ mờ hệ nước) — chỉ thấy 5 dòng đầu:

| Chức năng | Nguyên liệu | PA4855 % | PA4867 % |
|---|---|---|---|
| Acrylic resin | PA4855/PA4867 | 75.00 | 75.00 |
| Defoamer | MT-902 | 0.30 | 0.30 |
| Defoamer | MT-024 | 0.40 | 0.40 |
| Dispersant | Silok 7155W | 0.30 | 0.30 |
| pH Adjuster | AMP96 | 0.20 | 0.20 |
| *(phần còn lại bị cắt khỏi ảnh)* | - | - | - |

[suy ra] Đây **không phải** bảng trong đồ án: khác nhựa (PA4867 không có trong đồ án), khác phụ gia (MT-4100, 541E, AMP96, U6105, TMR-003, BEK-200L, Silok 7155W không có trong đồ án; đồ án dùng MT-245, OS-196, U-6299, U-6920, MT-cide…). Là công thức nội bộ của công ty ⇒ **tài liệu mật**, xem `03-CAN-XIN-THEM.md` mục A.

#### Ảnh 02 — `anh/02-mau-son-sau-pha-che-hu-trang-duc.jpg` (seq 40)
[quan sát] Hai hũ thuỷ tinh nắp vàng trên bàn gỗ, chứa chất lỏng trắng đục dạng sữa; hũ trái trắng hơi xanh, hũ phải trắng hơi ngà. Chị gửi kèm (seq 42): "đây là ảnh sau khi tụi em pha chế xong công thức sơn". [suy ra] mẫu sơn nhũ tương sau pha, chưa thi công; không biết là mẫu nào.

#### Ảnh 03 — `anh/03-mau-son-sau-pha-che-hu-trong-vang-ho-phach.jpg` (seq 41)
[quan sát] Hai hũ cùng loại: hũ trái chất lỏng trong, vàng nhạt ánh xanh; hũ phải chất lỏng trong, màu hổ phách/cam. Cùng lời seq 42. [suy ra] có thể là mẫu dạng trong (dầu/vecni/nhựa) — **không đoán được loại**, phải hỏi.

#### Ảnh 04 — `anh/04-tam-thu-son-do-bong.jpg` (seq 44)
[quan sát] Hai tấm thử dạng lòng chảo cong (kiểu tấm thử màu phun) sơn đỏ, rất bóng, phản chiếu đèn. [suy ra] minh hoạ bước "thử trên bề mặt thực tế… màu sắc, độ bóng" (seq 43); không biết hệ sơn nào.

#### Ảnh 05 — `anh/05-son-hieu-ung-ran-do-vang-trong-phong-thi-nghiem.jpg` (seq 45)
[quan sát] Một hộp vuông có nắp phủ sơn hiệu ứng **rạn**: nền đỏ, đường nứt màu vàng; hộp đặt trên tấm gỗ sơn đỏ. Phía sau: máy khuấy phân tán trục đứng, một máy đo có màn hình số, kệ nhiều hũ mẫu, thùng nguyên liệu — **phòng thí nghiệm**. [suy ra] minh hoạ "sơn hiệu ứng thì phải tạo được hiệu ứng trang trí như mong muốn" (seq 43).

#### Ảnh 06 — `anh/06-so-do-phuong-phap-nghien-cuu.jpg` (seq 47, chú thích "quy trình đơn giản là như này")
[quan sát] Sơ đồ khối "6. Phương pháp nghiên cứu" (trùng mục 6 phần Mở đầu đồ án):
`Đơn pha chế → Pha sơn → Kiểm tra độ mịn, độ nhớt, pH → Gia công màng sơn → Kiểm tra tính chất màng sơn {Độ cứng, Độ bóng, Thời gian ráo mặt, Thời gian chạm tay} → Nhận xét`
- Không đạt → **Điều chỉnh công thức** → quay về Đơn pha chế.
- Đạt → **Lưu trữ** → **Kiểm tra lại các tính chất** → Nhận xét: Không đạt → Điều chỉnh công thức; Đạt → **Kết luận**.

### D. Đồ án (thư mục `tep/`)

- Gốc: `tep/de-an-son-go-he-nuoc-acrylic-1k.docx` (69 hình nhúng; 17 phụ lục TDS là **ảnh**, không có chữ).
- Bản chữ: `tep/de-an-ban-chu.md` (Mở đầu → Kết luận + tên phụ lục + tài liệu tham khảo; đã bỏ bìa/danh tính). Bóc bằng script: `[HÌNH]` = chỗ có hình; ô bảng gộp bị dính chữ (ví dụ `PA-4853PA-4855`, `DPMDPnBPGH2O:BCS (9:1)`) — phải sửa tay khi đưa vào kho.

#### D1. Đề tài và cấu trúc
"Nghiên cứu phát triển sơn gỗ hệ nước Acrylic một thành phần", 06/2026, nhóm 2 sinh viên. Đối tượng: sơn phủ **bóng** và **mờ** 1K hệ nước cho gỗ nội thất; đối chứng với sơn nước 1K thương mại và sơn NC thương mại.
- **Mở đầu:** đặt vấn đề (chuyển dịch từ sơn dung môi NC/PU/alkyd sang sơn nước; VOC; thị trường nhựa hệ nước), mục tiêu, phương pháp (= ảnh 06).
- **Chương 1 – Tổng quan:** sơn (định nghĩa, thành phần, phân loại); sơn phủ gỗ hệ nước 1K (chất tạo màng, môi trường phân tán, trợ tạo màng/đồng dung môi, bột mờ, 7 nhóm phụ gia); **cơ chế tạo màng** (có MFFT, Tg); bề mặt gỗ; quy trình thi công (xử lý bề mặt → lót → chà nhám trung gian → phủ hoàn thiện; yếu tố ảnh hưởng; phương pháp thi công); **4 tiêu chuẩn đo**: ISO 15184 (độ cứng bút chì), ISO 2813 (độ bóng 20/60/85°, GU), ASTM D5895 (thời gian khô, đầu kim), ASTM D1210 (độ mịn, thước Hegman).
- **Chương 2 – Thực nghiệm:** Bảng 2.1 nguyên liệu (mã hoá theo hệ mã của công ty); Bảng 2.2 thiết bị (thước độ mịn, cốc nhớt Iwata, máy KU, máy bóng 3 góc, máy đo thời gian khô, bộ bút chì, giấy/thước kéo màng, bàn hút chân không); Bảng 2.3–2.4 **bộ tiêu chí từ sản phẩm thị trường**; Bảng 2.5–2.6 công thức ban đầu + **quy trình pha** (thứ tự cho nguyên liệu, tốc độ khuấy 700/1000/2000 vòng/phút, thời gian).
- **Chương 3 – Kết quả:** 6 vòng chỉnh công thức (D2), so sánh với thị trường và với NC.
- **Kết luận – Kiến nghị:** sơn nước đạt bóng/mờ/độ cứng tiệm cận NC; **điểm yếu: thời gian ráo mặt** (nước có nhiệt hoá hơi cao, phụ thuộc nhiệt độ/độ ẩm) và độ cứng còn thấp hơn NC; hướng tiếp: acrylic–PU tự liên kết ngang, tối ưu đồng dung môi/trợ tạo màng (giảm MFFT, khô nhanh), đóng rắn kép bay hơi + UV, khảo sát thêm chịu nước/hoá chất/mài mòn/nhiệt/lão hoá/thời tiết. Ứng dụng tiềm năng thay NC: đồ gỗ nội thất, thủ công mỹ nghệ, đồ chơi trẻ em bằng gỗ, cấu kiện kiến trúc trong nhà.

#### D2. Chuỗi chỉnh công thức — mẫu "lỗi → nguyên nhân → sửa → kết quả" (đây là tri thức quý nhất)

| vòng | sản phẩm | quan sát | giả thuyết nguyên nhân (đồ án) | thay đổi | kết quả |
|---|---|---|---|---|---|
| 0 | bóng | sơn lỏng nhiều **bọt khí lớn**, không tự vỡ; pH 8–9; độ nhớt 53 KU; độ mịn < 10 µm | MT-902 chủ yếu xử lý bọt nhỏ/vi bọt; bọt lớn cần phá bọt gốc polysiloxane | +0.2% MT-024 | bọt lớn giảm đáng kể, còn ít |
| 1 | bóng | còn ít bọt | hàm lượng phá bọt chưa đủ | MT-024 lên 0.3% | hết bọt trong lon; **khi thi công lên gỗ xuất hiện hố bom và vết lõm** |
| 2 | bóng | hố bom | MT-024 gốc polysiloxane sức căng bề mặt rất thấp, phân bố không đều ⇒ chênh lệch sức căng bề mặt; 0.3% là ngưỡng tối ưu phá bọt nên không giảm | +0.2% W-6169 (thấm ướt gốc organosilicon) | **hết hố bom**, bóng tốt, tôn vân gỗ; nhưng cảm giác tay chưa mướt |
| 3 | bóng | chưa mướt tay | — | +2% Wax 2516 (hạt wax định hướng lên bề mặt, giảm ma sát) | phẳng mịn, trơn láng, vẫn trong suốt |
| 0 | mờ | mờ đều, mịn, trong; pH 8–9; 54.5 KU; **độ cứng 3B–2B (thấp)** | — | — | — |
| 1 | mờ | độ cứng thấp | Tg PA-4853 (47 ℃) > PA-4855 (34 ℃) ⇒ mạch kém linh động, màng cứng hơn | đổi nhựa PA-4855 → PA-4853 | 2B–B, tăng nhẹ, vẫn thấp |
| 2 | mờ | vẫn mềm | đổi tiếp chất tạo màng có thể ảnh hưởng tính chất khác; wax giảm ma sát, tăng chống trầy, cảm giác cứng hơn; Wax 2515 hạt ~1–3 µm nhỏ hơn 2546 | Wax 2546 → Wax 2515 (giữ 3%) | **B–HB** |

Bài học rút ra từ chính chuỗi này [suy ra, cần chị xác nhận]: sửa một lỗi có thể đẻ lỗi khác (phá bọt mạnh ⇒ hố bom); thêm phụ gia thì bớt nước để tổng vẫn 100% (bảng bóng: 87 + … + nước 2.5 ban đầu; bản cuối bỏ 2.5 nước, thêm MT-024 0.3 + W-6169 0.2 + wax 2.0 = 2.5).

#### D3. Số liệu so sánh cuối (đơn vị nguyên văn)

| tiêu chí | bóng thí nghiệm | bóng nước 1K thị trường | bóng NC | mờ thí nghiệm | mờ nước 1K thị trường | mờ NC |
|---|---|---|---|---|---|---|
| Hàm lượng rắn (%) | 47.1 | 46.2 | 33.5 | 39.2 | 35.7 | 33.5 |
| Độ nhớt 25 ℃ (KU) | 53.2 (Bảng 3.6) / 53 (Bảng 3.11) | 55.1 | 78 | 54.5 | 66.6 | 102.8 |
| Độ bóng 20° (GU) | 64.8 | 65.6 | 73.9 | 3.9 | 4.0 | 4.1 |
| Ráo mặt (phút) | 25 | 20 | 10 | - | - | - |
| Chạm tay (phút) | - | - | - | **13 (Bảng 3.10) / 23 (Bảng 3.12)** | 14 | 12 |
| Độ cứng bút chì | 2B–B | 2B–B | B–HB | B–HB | B–HB | HB–H |

Bảng 2.3/2.4 còn có độ bóng 60°/85° của mẫu thị trường (bóng nước: 87.3/94.1; mờ nước: 26.6/67.3; bóng NC: 91.0/95.5; mờ NC: 28.7/65.3); Bảng 3.10: mờ thí nghiệm 60° 26.4, 85° 68.8.

#### D4. Chỗ dữ liệu phải cẩn thận (cho bộ đo "biết im" và "báo mâu thuẫn")
1. **Mâu thuẫn thật:** thời gian chạm tay của mẫu mờ thí nghiệm = 13 phút (Bảng 3.10, kèm câu "gần tương đương" thị trường 14) nhưng = 23 phút (Bảng 3.12). Câu trả lời đúng phải nêu **cả hai và chỉ ra mâu thuẫn**, không chọn một.
2. **Thay đổi không giải thích:** sơn mờ, MT-902/MT-024 = 0.2/0.5 (Bảng 2.6) → 0.5/0.2 (Bảng 3.8, 3.9); chữ chỉ nói đổi nhựa và wax.
3. **Lỗi đánh máy:** mục 1.4.1 tiêu đề "ISO 15184" nhưng thân bài viết "ISO 151184"; mục 2.4.2 (sơn **mờ**) câu mở đầu ghi "Công thức ban đầu cho sơn phủ **bóng**"; "MT- 024"/"MT-024", "OS196"/"OS-196", "U6299"/"U-6299" viết lẫn.
4. **Lệch nhỏ do làm tròn:** độ nhớt bóng 53.2 vs 53 KU.
5. **Không có trong tài liệu (phải im):** độ bám dính đo được (chị nhắc trong chat nhưng đồ án không đo), chịu nước/hoá chất/mài mòn (chỉ là kiến nghị), giá nguyên liệu, công thức sơn hiệu ứng rạn, thông số trong TDS phụ lục (là ảnh), tên thương mại thật của các mã nguyên liệu (đồ án cố ý mã hoá để bảo mật).
6. Ảnh 01 là **công thức khác** với đồ án; không trộn số của ảnh 01 vào câu trả lời về đồ án.

### E. Luồng công việc của chị (ghép từ chat + ảnh 06 + đồ án)

```
[1] Nhận yêu cầu / chọn sản phẩm mục tiêu (bóng, mờ, hiệu ứng…)          [suy ra: ai giao yêu cầu? — chưa biết]
[2] Benchmark: đo mẫu thương mại ⇒ bộ tiêu chí (Bảng 2.3, 2.4)              [quan sát: đồ án]
[3] Đọc TDS tiếng Anh của nhà cung cấp, công thức gợi ý của nhà cung cấp     [đã nói seq 37–38; đồ án 2.4]
[4] Lên "đơn pha chế": chọn nguyên liệu theo chức năng, tỉ lệ (%)            [đã nói; ảnh 01; Bảng 2.5–2.6]
    └ dùng AI: đặc tính nguyên liệu, tương thích, phương án công thức       [đã nói seq 39]
[5] Pha mẫu: thứ tự cho nguyên liệu, tốc độ/thời gian khuấy                  [đồ án 2.4]
[6] Kiểm tra sơn lỏng: độ mịn, độ nhớt, pH, ngoại quan (bọt…)              [ảnh 06; Bảng 3.1, 3.7]
[7] Gia công màng (kéo màng/phun) ⇒ kiểm tra màng: độ cứng, bóng, ráo mặt, chạm tay   [ảnh 06]
[8] Nhận xét: không đạt ⇒ tìm nguyên nhân (thành phần/tỉ lệ/tương tác) ⇒ đề xuất ⇒ quay [4]
    └ dùng AI: phân tích kết quả test, nguyên nhân, hướng chỉnh — kiểm chứng bằng thực nghiệm   [đã nói seq 39]
[9] Đạt ⇒ lưu mẫu ⇒ kiểm tra lại tính chất (độ ổn định) ⇒ đạt ⇒ kết luận    [ảnh 06]
[10] Thử trên bề mặt thật: màu, bóng, bám dính, độ bền; hiệu ứng trang trí  [đã nói seq 43; ảnh 04, 05]
[11] Ghi phiếu test report, so 2 phương án (ví dụ 2 mã nhựa)               [quan sát ảnh 01]
```

---

## PHẦN III — RESEARCH: NGÀNH, NGHỀ, MÔI TRƯỜNG (Việt Nam)

> **Nhãn: DỮ LIỆU RESEARCH** — tổng hợp bởi agent nghiên cứu (chỉ đọc + tìm web) ngày 27/10/2026; câu tìm kiếm chỉ dùng từ khoá chung, không chứa dữ liệu khách. **Không phải lời khách.** Độ tin ghi tại từng ý: [chắc] / [một nguồn] / [suy luận] / [kiến thức nền]; "NCC" = tài liệu nhà cung cấp (có thể thiên vị). Kiểm chéo của người soạn: PHẦN V mục V2. Khi nạp: mã `RS-…`, giữ nguyên nhãn độ tin và URL cạnh mỗi số.
(Ngày tra cứu 27/10/2026. Câu tìm kiếm chỉ dùng từ khoá chung. Ký hiệu độ tin: [chắc] = nhiều nguồn khớp nhau; [một nguồn]; [suy luận] = tôi tự tổng hợp, không có nguồn; [kiến thức nền] = tôi biết từ trước nhưng lần này chưa kiểm lại trên văn bản gốc.)

---

### 1. Ngành sơn và hoá chất sơn ở Việt Nam

**Quy mô (chỉ lấy số có nguồn, có năm)**
- Theo Hiệp hội Sơn và Mực in Việt Nam (VPIA), qua một báo cáo của B&Company:
  - Năm 2023 giá trị sản xuất đạt 1.559 triệu USD, sản lượng trong nước 454 triệu lít.
  - Sơn trang trí chiếm 53,5% sản lượng cung ứng trong nước; sơn gỗ chiếm khoảng 20% thị phần; xuất khẩu chiếm 6% giá trị (khoảng 99 triệu USD, số của ITC Trademap).
  - So với 2022, năm 2023 sản lượng giảm 21% và giá trị giảm 19%. Riêng sơn trang trí giảm 23%, sơn gỗ giảm 29%, sơn bột giảm 25%.
  - Nguồn: https://b-company.jp/?p=19782 [một nguồn, dẫn lại số của VPIA]
- Cũng báo cáo đó, dựa trên cơ sở dữ liệu doanh nghiệp năm 2022: có hơn 1.200 công ty, tổng doanh thu khoảng 2,7 tỷ USD. 107 doanh nghiệp FDI chiếm khoảng 61% doanh thu. Nguồn như trên. [một nguồn]
- Phó Chủ tịch thường trực VPIA (VnBusiness, 17/5/2024):
  - Ngành có khoảng 600 doanh nghiệp sơn. Khoảng 70 doanh nghiệp FDI nắm 65% thị phần, doanh nghiệp nội 35%.
  - Khoảng 70% nguyên liệu phải nhập khẩu.
  - Gần 5 tháng đầu 2024 so với cùng kỳ: sơn gỗ +25%, sơn công nghiệp +20%, sơn trang trí tăng dưới 10%.
  - Năm 2023: sơn gỗ giảm 30–35%, sơn trang trí giảm 24–30%.
  - Giá TiO2 tăng 10–15%, giá nhựa acrylic cũng tăng.
  - Mối lo lớn nhất là doanh nghiệp Trung Quốc chuyển sản xuất sang Việt Nam.
  - Nguồn: https://vnbusiness.vn/viet-nam/dieu-gi-dang-khien-doanh-nghiep-noi-dia-nganh-son-muc-in-lo-lang-1099822.html [một nguồn]
- Chủ tịch VPIA (VnEconomy, 20/7/2022): sơn và mực in cộng lại trên 600 triệu lít/năm, giá trị hơn 2 tỷ USD, tăng bình quân khoảng 10%/năm; năm 2021 tăng trưởng âm vì Covid; ngành phụ thuộc nhiều vào nguyên liệu nhập. Nguồn: https://vneconomy.vn/sap-dien-ra-chuoi-trien-lam-thuong-mai-quoc-te-nganh-son-giay-cao-su-va-nhua-tai-tp-hcm.htm [một nguồn]
- **Chỗ các số lệch nhau, trợ lý cần biết:**
  - 454 triệu lít (năm 2023, chỉ tính sơn) và trên 600 triệu lít (khoảng 2021–2022, tính cả mực in) đo trên phạm vi khác nhau.
  - "600 doanh nghiệp" (VPIA) và "hơn 1.200 công ty" (cơ sở dữ liệu B&Company) dùng cách đếm khác nhau.
  - Các báo cáo thị trường thương mại vênh nhau khoảng 4 lần cho cùng năm 2024: IMARC 742,4 triệu USD, Ken Research 2,95 tỷ USD (https://www.imarcgroup.com/report/vi/vietnam-paints-coatings-market, https://www.kenresearch.com/industry-reports/vietnam-paints-coatings-market). Không nên trích các số này. [chắc: các nguồn mâu thuẫn nhau]
- Số cũ hơn (khoảng 2014–2015): gần 250 triệu lít/năm; sơn trang trí chiếm khoảng 65% sản lượng và 54% giá trị; tiêu thụ khoảng 2,8–3 lít/người/năm. Nguồn: https://www.brandsvietnam.com/6628-thi-truong-son-buc-tranh-da-sac [một nguồn, chỉ dùng làm mốc lịch sử]

**Cấu trúc ngành**
- Phân khúc theo VPIA (2024): hãng ngoại giữ phân khúc cao cấp; hãng nội cạnh tranh với hãng Trung Quốc ở phân khúc trung–cao; hãng nội và cơ sở nhỏ chiếm phân khúc trung–thấp. Nguồn: bài VnBusiness ở trên. [một nguồn]
- Hệ sinh thái nguyên liệu: một khoá học công nghệ sơn ở ĐH KHTN TP.HCM (2024) có giảng viên đến từ hãng nhựa (resin), nhà phân phối hoá chất, hãng phụ gia, hãng keo và các hãng sơn đa quốc gia. Nhà phân phối trực tiếp dạy thực hành pha sơn lót gốc nước, sơn nội thất, sơn ngoại thất và phối màu. Điều này cho thấy nhà cung cấp nguyên liệu có phòng lab ứng dụng và đóng vai "thầy" kỹ thuật cho formulator. Nguồn: https://mst.hcmus.edu.vn/UserFile/editor/files/PAINT%20COURSE%202024-TH%C3%94NG%20B%C3%81O.pdf [một nguồn; phần diễn giải là suy luận]
- Kênh nguyên liệu: nhà phân phối trong nước bán alkyd, acrylic, TiO2, phụ gia (phá bọt, thấm ướt, lưu biến), bột màu; nhiều nơi có kho ở cả hai miền. Nguồn là danh bạ doanh nghiệp tự khai: https://trangvangvietnam.com/srch/alky.html [một nguồn, chưa kiểm chứng]. Trung Quốc được cho là nguồn TiO2 lớn nhất của Việt Nam năm 2023, tiếp theo là Hàn Quốc và Nhật (IndexBox, số liệu bị che): https://indexbox.co.uk/store/vietnam-titanium-market-analysis-forecast-size-trends-and-insights/ [một nguồn]
- Chính sách: Quyết định 726/QĐ-TTg ngày 16/6/2022 (Chiến lược phát triển ngành công nghiệp hoá chất đến 2030, tầm nhìn 2040) xếp "sơn – mực in" là một trong 10 phân ngành. Nguồn: https://moit.gov.vn/tin-tuc/phat-trien-cong-nghiep/chien-luoc-phat-trien-nganh-cong-nghiep-hoa-chat-viet-nam.html [chắc]
- Sơn tường trang trí ở Việt Nam đã chủ yếu là hệ nước (nhũ tương). Căn cứ: quy chuẩn xây dựng chỉ gọi tên "sơn tường dạng nhũ tương" (xem mục 3). Còn áp lực chuyển từ dung môi sang hệ nước chủ yếu nằm ở sơn gỗ và sơn công nghiệp. [suy luận]

### 2. Ngành gỗ nội thất (khách hàng của sơn gỗ)

**Quy mô xuất khẩu**
- Năm 2025 gỗ và sản phẩm gỗ xuất khẩu đạt 17,2 tỷ USD, tăng gần 6%.
  - Đồ nội thất gỗ đạt 9,4 tỷ USD trong 11 tháng, khoảng 61% tổng kim ngạch.
  - Thị trường Mỹ đạt 9,46 tỷ USD, khoảng 55%. Thị phần của Việt Nam trong nhập khẩu nội thất gỗ của Mỹ tăng từ 40,5% lên 45,3% (8 tháng 2024 so với 8 tháng 2025).
  - Nhật đạt hơn 2,1 tỷ USD (+23%), Trung Quốc gần 2,1 tỷ, Hàn Quốc 709 triệu.
  - Toàn ngành lâm sản đạt 18,5 tỷ USD.
  - Nguồn: https://vietnamnews.vn/economy/1763962/viet-nam-s-wood-exports-reach-record-17-billion-in-value.html (19/1/2026, dẫn số Hải quan và Bộ Công Thương); khớp với https://vietnamnet.vn/en/vietnam-s-wood-exports-reach-record-17-billion-usd-in-value-2484099.html [chắc]
- Đầu 2026: đến 15/2/2026 đạt 2,33 tỷ USD (+27,3%); tháng 1/2026 Mỹ chiếm 50,4%. Nguồn: https://daibieunhandan.vn/xuat-khau-go-tranh-duoc-cu-soc-thue-dau-nam-10402508.html [một nguồn]
- Mục tiêu 2026: Trung tâm WTO ghi khoảng 19 tỷ USD (https://trungtamwto.vn/chuyen-de/31883-nganh-go-khoi-dong-than-trong-huong-toi-xuat-khau-19-ty-usd), còn Vietnam News ghi khoảng 18,5 tỷ cho lâm sản. Hai nguồn lệch nhau. [mâu thuẫn]
- Thuế Mục 232 của Mỹ:
  - Đang áp 25% lên ghế bọc nệm, tủ bếp, tủ phòng tắm và 10% lên gỗ nguyên liệu.
  - Lộ trình tăng lên 30%/50% đã được hoãn từ 1/1/2026 sang 1/1/2027.
  - Bộ Công Thương đánh giá năm 2026 "tạm ổn nhưng chưa an toàn".
  - Nguồn: https://trungtamwto.vn/chuyen-de/31577-hoa-ky-hoan-tang-thue-go-theo-muc-232-chien-thuat-trong-dieu-hanh-thuong-mai và https://vneconomy.vn/hoa-ky-hoan-tang-thue-go-dieu-chinh-khong-lien-quan-den-co-che-thue-doi-ung.htm [chắc]
  - Hệ quả: khách tủ bếp và tủ phòng tắm (vốn dùng nhiều sơn PU/AC) đang chịu sức ép giá. [suy luận]

**Vùng tập trung** (lưu ý tên tỉnh đã đổi sau đợt sắp xếp năm 2025: Bình Dương nhập vào TP.HCM; Bình Định nhập vào Gia Lai; Quảng Nam nhập vào Đà Nẵng; Đồng Nai nhập với Bình Phước. Nguồn: https://thuviennhadat.vn/phap-luat/chinh-thuc-sap-nhap-con-34-tinh-thanh-tu-12-6-2025-684915.html [chắc về việc sáp nhập; mốc ngày hiệu lực chưa kiểm])
- Cuối 2013 cả nước có hơn 3.000 doanh nghiệp chế biến gỗ. Khoảng 60% (1.796 doanh nghiệp) ở TP.HCM, Bình Dương và Đồng Nai. Cả nước có 4 khu công nghiệp chế biến gỗ: 3 ở miền Nam, 1 ở Bình Định. Nguồn: tạp chí UEF, https://user-cdn.uef.edu.vn/newsimg/tap-chi-uef/2014-09-10-18/11.pdf [một nguồn, số cũ]
- Bình Dương (cũ) có hơn 1.200 doanh nghiệp gỗ, trong đó hơn 300 doanh nghiệp FDI (bài không ghi năm); mục tiêu 12–13 tỷ USD vào 2030. Nguồn: https://vneconomy.vn/binh-duong-dat-tham-vong-dat-13-ty-usd-tu-xuat-khau-go-noi-that.htm [một nguồn]
- Bình Định (cũ, gần miền Trung) đặt mục tiêu 2 tỷ USD xuất khẩu gỗ vào 2030. Nguồn: https://daibieunhandan.vn/binh-dinh-phat-trien-cong-nghiep-che-bien-10095610.html [một nguồn]. Đây là cụm khách sơn gỗ gần nhất với người mới tốt nghiệp ở miền Trung. [suy luận]
- Các hiệp hội: VIFOREST (cấp quốc gia, nhiệm kỳ 2025–2030), HAWA (TP.HCM), BIFA (Bình Dương), DOWA, FPA Bình Định. Năm hiệp hội này cùng tổ chức HawaExpo. Nguồn: https://vneconomy.vn/hawaexpo-2025-thuc-day-xuat-khau-san-pham-go.htm và https://www.sggp.org.vn/ong-nguyen-quoc-khanh-duoc-bau-lam-chu-tich-hiep-hoi-go-va-lam-san-viet-nam-nhiem-ky-2025-2030-post828177.html [chắc]. DOWA là hội gỗ Đồng Nai. [kiến thức nền]

**Yêu cầu sơn phủ của thị trường xuất khẩu**
- **Mỹ, chì:** 16 CFR 1303 giới hạn chì 90 ppm (0,009%) trong sơn và lớp phủ của sản phẩm trẻ em và một số đồ nội thất tiêu dùng. Sản phẩm trẻ em có sơn phải được phòng thử nghiệm bên thứ ba chứng nhận (CPSIA). Nguồn: https://www.cpsc.gov/FAQ/Lead-in-Paint [chắc]
- **Mỹ, chứng từ người mua:** chứng nhận của một nhà nhập khẩu Mỹ cho hàng sản xuất ở Việt Nam liệt kê 16 CFR 1303, 16 CFR 1500, 40 CFR 770 (formaldehyde trong gỗ composite theo TSCA Title VI), ASTM F2057 (chống lật). Nguồn: https://amptab.com/assets/legacyclassic/compliance_2025.pdf [một nguồn, là ví dụ thực tế]
- **Mỹ, CARB:** CARB ATCM 93120 quản ván composite (MDF, ván dăm, ván ép), không quản trực tiếp lớp sơn. [kiến thức nền] Có bài quảng cáo trong nước viết "CARB quy định mức VOC tối đa cho đồ gỗ hoàn thiện" (https://songolotus.com/son-go-dat-tieu-chuan-an-toan-voc-do-go-xuat-khau/). Câu này dễ gây hiểu sai, trợ lý không nên lặp lại. [suy luận]
- **EU, formaldehyde (rất thời sự):** REACH Phụ lục XVII mục 77 (Quy định (EU) 2023/1464): từ 6/8/2026, đồ nội thất và sản phẩm gốc gỗ không được phát thải formaldehyde quá 0,062 mg/m³. Nguồn: https://www.eurofins.com/en/consumer-product-testing/softlines-hardlines/news-articles/new-eu-formaldehyde-limits-for-furniture-how-to-comply-with-reach-entry-77-before-august-2026/ và TÜV SÜD [chắc]. Mục này đáng để ý với sơn đóng rắn acid (AC, chứa nhựa amino) mà xưởng gỗ Việt Nam vẫn dùng. [suy luận]
- **EU, giới hạn VOC Decopaint (2004/42/EC, giai đoạn II từ 1/1/2010):** sơn trim 130 g/L (hệ nước) và 300 g/L (dung môi); vecni và woodstain 130/400; woodstain lớp mỏng 130/700; sơn lót 30/350. Nguồn: https://www.netregs.org.uk/environmental-topics/air-pollution/solvent-emissions/solvent-limits-in-paints-and-varnishes/ [chắc, hai nguồn của Anh khớp nhau]. Phạm vi của chỉ thị này là sơn cho công trình và phụ kiện công trình, không phải sơn phun trong nhà máy nội thất. [kiến thức nền] Vì vậy mức "VOC dưới 130 g/L" mà nhà cung cấp trong nước hay quảng cáo cho sơn gỗ xuất khẩu (Biochem) là mượn ngưỡng của Decopaint, không phải luật bắt buộc với đồ gỗ. [suy luận]
- **EU, đồ chơi:** EN 71-3 (thôi nhiễm nguyên tố). Giới hạn Cr(VI) cho vật liệu cạo được (nhóm III) là 0,053 mg/kg từ 18/11/2019; bản hiện hành là EN 71-3:2019+A2:2024. Nguồn: https://www.cps.bureauveritas.com/newsroom/eu-adopts-en-71-32019-harmonised-toy-safety-standard và https://www.evs.ee/en/evs-en-71-3-2019-a2-2024-consolidated [chắc]. Giới hạn chì nhóm III là 23 mg/kg. [kiến thức nền, cần kiểm]. ASTM F963 (Mỹ) có giới hạn kim loại nặng hoà tan trong lớp phủ đồ chơi. [kiến thức nền]
- **Áp lực chuyển sang sơn nước:** nhiều bài của nhà cung cấp trong nước (Biochem, G8 Green, các xưởng sơn gỗ) nói người mua EU và Mỹ ưu tiên sơn ít VOC và sơn nước đang dần thay thế. Ví dụ: https://www.biochem.vn/en/?p=5366 và https://www.rmit.edu.vn/about-us/who-we-are/our-commitments/vietnam-country-commitment/strategic-innovation-challenge/sustainability-hub-for-educators/case-studies/g8-green-safe-water-based-wood-coating [nhiều nguồn cùng chiều, nhưng đều là tiếp thị]
  - Bằng chứng không phải tiếp thị: một hãng sơn FDI tuyển "R&D Specialist" ở Biên Hoà với nhiệm vụ "Develop full water borne coatings system for SEA". Nguồn: https://123job.vn/viec-lam/r-d-specialist-kitchen-pu-coatings-manager-level-j9KQG4loqA [một nguồn]
  - Một tạp chí lâm nghiệp ghi PU là loại sơn dùng nhiều nhất trong chế biến gỗ, và hướng cải tiến là PU phân tán nước. Nguồn: https://vjfs.vafs.gov.vn/js/article/download/372/339/678 [một nguồn]
  - Không tìm được số độc lập về tỷ lệ sơn nước so với NC/PU/AC/UV trong xưởng gỗ Việt Nam. Nhận định "PU/NC vẫn chiếm đa số, sơn nước và UV tăng dần" là [suy luận].

### 3. Quy định ở Việt Nam

- **Luật Hoá chất 69/2025/QH15:** thông qua 14/6/2025, hiệu lực 1/1/2026, thay Luật 06/2007/QH12. Nguồn: https://thuvienphapluat.vn/van-ban/tai-nguyen-moi-truong/Luat-Hoa-chat-2025-so-69-2025-QH15-603983.aspx [chắc]. Nghĩa vụ với nhà máy, theo tóm tắt https://vichem.vn/luat-hoa-chat-2025-nha-may-san-xuat-can-nam/ [một nguồn]:
  - Điều 23: phân loại và ghi nhãn trước khi lưu thông.
  - Điều 25: bên sản xuất và nhập khẩu phải lập SDS và cập nhật; bên mua hoá chất nguy hiểm phải yêu cầu SDS và để SDS tại nơi tồn trữ.
  - Điều 27: hồ sơ hoá chất nguy hiểm (có phân loại GHS) lưu ít nhất 3 năm.
  - Điều 33 và 36: phải có người phụ trách an toàn hoá chất; người lao động được huấn luyện định kỳ và trang bị bảo hộ.
  - Điều 37–39: kế hoạch hoặc biện pháp phòng ngừa, ứng phó sự cố hoá chất.
- **Văn bản hướng dẫn:**
  - Nghị định 26/2026/NĐ-CP ngày 17/1/2026, về quản lý hoạt động hoá chất và hoá chất nguy hiểm trong sản phẩm, hàng hoá.
  - Thông tư 01/2026/TT-BCT ngày 17/1/2026, hiệu lực cùng ngày. Thông tư này thay Thông tư 32/2017/TT-BCT và 17/2022/TT-BCT. Điều 5 và Phụ lục I quy định SDS 16 mục; Điều 7 cho phân loại theo GHS từ bản sửa đổi 2 trở lên. Thông tư đã được sửa bởi Thông tư 26/2026/TT-BCT.
  - Nguồn: https://luatvietnam.vn/cong-nghiep/thong-tu-01-2026-tt-bct-huong-dan-thi-hanh-luat-hoa-chat-va-nghi-dinh-26-2026-nd-cp-424114-d1.html và https://www.atld.vn/law/3788/content [chắc]
- **QCVN 08:2020/BCT, giới hạn chì trong sơn** (tôi đọc toàn văn): ban hành kèm Thông tư 51/2020/TT-BCT, hiệu lực 1/7/2022.
  - Giới hạn chì là ≤600 ppm trong 5 năm đầu, sau đó ≤90 ppm. Như vậy mức 90 ppm áp dụng từ khoảng 1/7/2027. [suy luận từ văn bản]
  - Phạm vi: sơn thuộc mã HS 3208 (hệ dung môi), 3209 (hệ nước), 3210.
  - Phải công bố hàm lượng chì trên nhãn.
  - Phải công bố hợp quy trước khi lưu thông: hàng sản xuất trong nước theo phương thức 5, hàng nhập theo phương thức 1; đăng ký bản công bố tại Sở Công Thương.
  - Phương pháp thử theo CPSC-CH-E1003-09.1 (AAS hoặc ICP).
  - Nguồn: https://vnce.vn/Uploads/files/QCVN-08-2020-BCT.pdf và https://luatvietnam.vn/cong-nghiep/thong-tu-51-2020-tt-bct-226715-d1.html [chắc]
  - Có bản sửa đổi QCVN 08:2020/BCT/SĐ1:2026 (Thông tư 37/2026/TT-BCT, ban hành khoảng 30/6/2026); nội dung sửa chưa đọc được. [một nguồn]
- **QCVN 16:2023/BXD, vật liệu xây dựng:** thay QCVN 16:2019. "Sơn tường dạng nhũ tương" phải chứng nhận và công bố hợp quy, dùng dấu CR. Chỉ tiêu gồm: bám dính (cắt ô), độ bền rửa trôi (nội và ngoại thất), chu kỳ nóng lạnh (ngoại thất), hàm lượng VOC (g/L). Nguồn: https://accgroup.vn/cong-bo-hop-quy-son và https://luatvietnam.vn/xay-dung/quy-chuan-qcvn-162023-bxd-san-pham-hang-hoa-vat-lieu-xay-dung-259716-d3.html [một nguồn cho danh sách chỉ tiêu]. Có một TCVN về giới hạn VOC cho sơn nhũ tương soạn theo SS 150 và SS 579 của Singapore (https://vjol.info.vn/tcvienvatlieu/article/view/94049), nhưng chưa lấy được con số.
- **Khí thải:** QCVN 19:2024/BTNMT ban hành 30/12/2024, hiệu lực 1/7/2025. Quy chuẩn này thay QCVN 19 và QCVN 20:2009 (khí thải chứa chất hữu cơ) cùng một số quy chuẩn khác, và có nhắc đến VOC. Liên quan tới buồng phun ở xưởng gỗ và nhà máy sơn. Nguồn: https://hethongphapluat.com/quy-chuan-ky-thuat-quoc-gia-qcvn-19-2024-btnmt-ve-khi-thai-cong-nghiep.html [một nguồn; bảng giới hạn chưa đọc được]
- **Phòng thí nghiệm:** chuẩn hiện hành là ISO/IEC 17025:2017 (bản Việt là TCVN ISO/IEC 17025:2017). Văn phòng Công nhận Chất lượng (BoA, Bộ KH&CN) công nhận theo chương trình VILAS. Năm 2023 TP.HCM có 196 phòng thử nghiệm được công nhận. Kết quả dùng để công bố hợp quy phải do tổ chức đánh giá sự phù hợp đủ điều kiện cấp (QCVN 08 dẫn Thông tư 36/2019/TT-BCT). Nguồn: https://baodauthau.vn/phong-thi-nghiem-bsr-dat-chuan-isoiec-170252017-nen-tang-kiem-soat-chat-luong-cac-san-pham-xanh-ben-vung-post189299.html và toàn văn QCVN 08 [chắc]. Phòng R&D trong công ty thường không cần công nhận VILAS; mẫu được gửi ra lab ngoài khi cần kết quả có giá trị pháp lý. [suy luận]
- **ISO 9001:** bản đang dùng để chứng nhận là ISO 9001:2015 (kèm sửa đổi 1:2024). Bản ISO 9001:2026 dự kiến công bố 16/9/2026, thời gian chuyển đổi 3 năm. Nguồn: https://www.lrqa.com/en/latest-news/iso-9001-publication-date-confirmed/ [một nguồn]. Tin tuyển trưởng phòng R&D sơn có đòi kinh nghiệm "tại các công ty có hệ thống quản lý ISO". [một nguồn, xem mục 4]
- **Bí mật công thức:** Luật Sở hữu trí tuệ (Điều 84) chỉ bảo hộ bí mật kinh doanh khi chủ sở hữu có biện pháp bảo mật cần thiết; công thức thuộc nhóm bí mật kinh doanh. Nguồn: https://luatminhkhue.vn/hanh-vi-xam-pham-bi-mat-kinh-doanh-bi-xu-phat-nhu-the-nao.aspx [một nguồn thứ cấp]. Bộ luật Lao động 2019 Điều 21 khoản 2 cho phép thoả thuận bằng văn bản về bảo vệ bí mật kinh doanh và bí mật công nghệ. [kiến thức nền, cần kiểm]
- An toàn lao động: Luật An toàn, vệ sinh lao động 2015 và quy định huấn luyện kèm theo. [kiến thức nền]

### 4. Nghề kỹ sư R&D / formulator sơn ở Việt Nam (từ tin tuyển dụng thật, đa số đã hết hạn trong năm 2026)

- **Nhân viên R&D sơn nước** (doanh nghiệp nội, Hưng Yên; 17–25 triệu; cần 3 năm kinh nghiệm):
  - Tìm nguyên liệu, thử công thức ở quy mô mẫu, dựng tiêu chuẩn và định mức sơ bộ.
  - Xây tiêu chuẩn kiểm nghiệm; xử lý sự cố chất lượng.
  - Giám sát và hướng dẫn công nhân xưởng sơn; báo cáo định kỳ.
  - Làm thứ Hai đến thứ Bảy.
  - Nguồn: https://vn.joboko.com/viec-lam-nhan-vien-r-d-mang-son-nuoc-xvi6588322 [một nguồn]
- **Kỹ sư hoá R&D / công nghệ sản xuất sơn** (doanh nghiệp nội, Tây Ninh, trước là Long An; 8–15 triệu):
  - Cải tiến công thức; đề xuất thay nguyên liệu để tối ưu chất lượng và chi phí.
  - Thiết kế quy trình sản xuất và điều kiện thi công.
  - Xử lý hàng không đạt; sản xuất thử; kiểm tra màng sơn khô.
  - Phải đọc được tài liệu tiếng Anh; người chưa có kinh nghiệm được đào tạo.
  - Nguồn: https://vn.joboko.com/viec-lam-ky-su-hoa-r-d-cong-nghe-san-xuat-son-xvi6592976 [một nguồn]
- **R&D Chemist / phối màu** (hãng FDI, Hà Nội; nhận người mới ra trường):
  - Làm công thức màu cho sản phẩm đặt hàng; hỗ trợ đại lý pha màu.
  - Benchmark sản phẩm đối thủ; trình bày dữ liệu bằng bảng và đồ thị.
  - Nhập công thức vào SAP; cập nhật SDS; nộp báo cáo HSE hằng tháng.
  - Tiếng Anh trung cấp.
  - Nguồn: https://vn.joboko.com/viec-lam-r-d-chemist-nhan-vien-phoi-mau-son-xvi6595297 [một nguồn]
- **R&D Specialist sơn gỗ, cấp quản lý** (hãng FDI, Biên Hoà): sơn tủ bếp và sơn PU cho khách OEM; phát triển hệ sơn nước hoàn chỉnh cho Đông Nam Á; xử lý hàng phải làm lại; hỗ trợ scale-up và mẻ sản xuất đầu; đi thăm khách cùng Technical Service và Sales. Nguồn: https://123job.vn/viec-lam/r-d-specialist-kitchen-pu-coatings-manager-level-j9KQG4loqA [một nguồn]
- **Vị trí phía khách hàng** (xưởng nội thất và sơn mài xuất khẩu, Bình Dương; cần 3–5 năm):
  - Đánh giá sơn gốc nước, dung môi, PU, UV, NC, acrylic.
  - Đọc TDS/MSDS của nhà cung cấp và duyệt nguyên liệu đầu vào.
  - Thử bám dính trên gỗ, MDF, veneer, kim loại; thử cắt ô, độ bền màu, kháng hoá chất.
  - Đáp ứng ASTM, ISO, REACH/RoHS; giảm VOC và chi phí.
  - Chấp nhận ngành học Hoá, Công nghệ vật liệu, Công nghệ gỗ, Polymer.
  - Nguồn: https://123job.vn/viec-lam/industrial-development-executive-r-d-nganh-go-son-noi-that-3q27lzklDM [một nguồn]
  - Đây là người kỹ sư R&D sơn sẽ phải thuyết phục khi bán sơn gỗ. [suy luận]
- **Kỹ thuật viên hoàn thiện gỗ** (10–15 triệu, không cần bằng cấp): sơn thử trên mẫu gỗ nhỏ, xử lý bề mặt, pha màu, hướng dẫn kỹ thuật cho khách. Nguồn: https://vn.joboko.com/viec-lam-hcm-cong-ty-co-phan-lucero-l-co-tuyen-dung-nhan-vien-ki-thuat-linh-vuc-hoan-thien-go-full-time-2026-khong-yeu-cau-kinh-nghiem-xvi6467019 [một nguồn]
- **Tổ trưởng tổ sơn gỗ** (5 năm làm thợ, 2 năm làm tổ trưởng): pha lót, xử lý màu, bắn màu, bắn bóng/topcoat, vận hành buồng sơn, bảo dưỡng súng phun. Đây là đúng những người R&D gặp khi xuống xưởng khách. Nguồn: https://jobsgo.vn/viec-lam/to-truong-to-son-go-noi-that-28291982290.html [một nguồn]
- **Trưởng phòng R&D sơn** (doanh nghiệp nội, Bình Dương cũ, hạn nộp 26/11/2026):
  - Dự báo xu hướng công nghệ; lập kế hoạch R&D; quản lý dự án.
  - Cập nhật tiêu chuẩn và định mức; phối hợp Sales về phản hồi của khách; báo cáo ban lãnh đạo.
  - Yêu cầu: đại học ngành Hoá, hơn 3 năm làm vị trí tương đương trong ngành sơn ở công ty có ISO, kinh nghiệm quản lý chất lượng.
  - Nguồn: https://vn.joboko.com/viec-lam-truong-phong-ngien-cuu-va-phat-trien-truong-phong-r-d-xvi6480183 [một nguồn]
- **Phía nhà cung cấp:** hãng resin và phụ gia tuyển Technical Sales Manager và BD Manager phụ gia ở TP.HCM; tin "Regional Sales Manager coating additives" đòi 5 năm bán hoá chất chuyên dụng cho ngành sơn. Nguồn: https://careers.allnex.com/job/Ho-Chi-Minh-Business-Development-Manager-Additives/1292256401 và https://adecco.com.vn/vn/jobs/detail/regional-sales-manager-coating-additives/ref/8428 [một nguồn mỗi tin]
- **Lộ trình nghề quốc tế để đối chiếu:** formulator → technical service chemist → technical service manager. Vị trí TS manager đòi 5–10 năm làm formulator hoặc TS, và phải đi công tác nhiều. Nguồn: https://www.coatingsworld.com/contents/view_jobs/2014-10-07/technical-service-manager [một nguồn, tin ở Mỹ]
- **Lộ trình ở Việt Nam** [suy luận, ghép từ các tin trên]: fresher hoặc nhân viên lab (0–2 năm) → formulator hoặc kỹ sư R&D (2–5 năm) → trưởng nhóm hoặc trưởng phòng R&D (từ 3–5 năm, cần hiểu ISO và quản lý chất lượng) → technical manager. Có hai nhánh rẽ: technical service hoặc application (đi xưởng khách), và technical sales ở nhà cung cấp nguyên liệu (thường lương cao hơn).
- **Kỹ năng hay được nhắc:** đọc tài liệu tiếng Anh; tin học văn phòng; phân tích dữ liệu; kỹ năng thực hành lab; giao tiếp với công nhân xưởng; nhạy màu (với vị trí phối màu); SAP và SDS (ở hãng FDI). Tin tuyển dụng không ghi rõ DoE hay thống kê; đó là kỹ năng phân biệt người giỏi. [suy luận]
- **Ngành học liên quan:** HUST có chương trình "Công nghệ vật liệu Polyme và Compozit" với sản phẩm đầu ra là sơn, keo, nhựa, cao su, compozit (https://ts.hust.edu.vn/training-cate/nganh-dao-tao-dai-hoc/cong-nghe-vat-lieu-polyme-va-compozit) [chắc]. ĐH Bách khoa – ĐH Đà Nẵng, Khoa Hoá có giảng Công nghệ polymer (https://scv.udn.vn/dthy) [một nguồn]. ĐH Sư phạm Kỹ thuật TP.HCM có học phần "Công nghệ sơn". Tin tuyển dụng nhận các ngành Hoá, Công nghệ hoá, Hoá phân tích, Công nghệ vật liệu, Công nghệ gỗ, Polymer.

### 5. Văn hoá và môi trường làm việc của phòng R&D sơn

Phần lớn mục này là [suy luận] về văn hoá công ty, không có nguồn công khai. Chỗ nào có nguồn thì ghi rõ.
- **Bảo mật công thức:**
  - Công thức là tài sản cốt lõi. Thường có NDA trong hợp đồng; phân quyền xem công thức đầy đủ (có nơi dùng mã nội bộ cho nguyên liệu); không mang công thức ra ngoài, không dán lên chat hay AI công cộng. [suy luận]
  - Cơ sở pháp lý xem mục 3: bảo hộ chỉ có khi công ty có biện pháp bảo mật.
  - Hệ quả cho trợ lý: không đòi người dùng dán công thức đầy đủ; nên làm việc với tỷ lệ tương đối hoặc tên loại nguyên liệu. [suy luận]
- **Sổ tay thí nghiệm và lưu mẫu:**
  - Ghi theo mã mẻ (lab batch); lưu mẫu ướt và tấm màng khô để đối chứng; ghi lô nguyên liệu (COA) để truy vết khi có khiếu nại. [suy luận]
  - Các tin tuyển dụng có nhắc "báo cáo định kỳ", "trình bày dữ liệu dạng bảng và đồ thị", "lập báo cáo các chỉ tiêu chất lượng". [một nguồn mỗi tin]
- **An toàn phòng thí nghiệm:**
  - Hãng FDI đòi tuân thủ HSE và nộp báo cáo HSES hằng tháng [một nguồn, tin phối màu FDI]. Luật Hoá chất 2025 bắt buộc huấn luyện và trang bị bảo hộ [một nguồn].
  - Rủi ro điển hình của lab sơn nước: bụi bột (TiO2, CaCO3, silica), amoniac và amin trung hoà, chất bảo quản isothiazolinone (gây mẫn cảm da), dung môi hoặc chất tạo màng (coalescent), đồng thời có dung môi NC/PU nếu lab làm cả hệ dung môi. Bảo hộ cần có: kính, găng nitrile, khẩu trang lọc bụi hoặc hơi hữu cơ, tủ hút. [kiến thức nền]
- **Quan hệ với nhà cung cấp:**
  - Nhà cung cấp gửi TDS, SDS, starting formulation (công thức gợi ý) và mẫu thử; có lab ứng dụng hỗ trợ.
  - Ví dụ có nguồn: nhà phân phối dạy thực hành pha sơn lót gốc nước, sơn nội thất, sơn ngoại thất, phối màu trong khoá học ở ĐH KHTN (link mục 1) [một nguồn].
  - Phía khách hàng đọc TDS/MSDS để duyệt nguyên liệu [một nguồn].
  - Nhà cung cấp thường đề xuất thay nguyên liệu để giảm giá; R&D phải thẩm định lại. Các tin tuyển dụng nhắc "thay thế nguyên liệu nhằm tối ưu chi phí". [suy luận + một nguồn]
- **Hỗ trợ kỹ thuật tại xưởng khách:** làm việc với tổ trưởng và thợ phun (pha lót, bắn màu, bắn bóng, buồng sơn, súng phun [một nguồn]); sơn thử bảng mẫu (panel) trên gỗ hoặc MDF của khách; xử lý lỗi theo điều kiện thật (độ ẩm, nhiệt độ, độ ẩm gỗ, thời gian chờ giữa hai lớp). [suy luận]
- **Báo cáo thử nghiệm và phê duyệt công thức:** quy trình thường là lab batch → thử nghiệm theo bộ chỉ tiêu → báo cáo → trưởng phòng duyệt → sản xuất thử hoặc scale-up ("support scale-up and first batch production" [một nguồn]) → chuyển giao cho QC và sản xuất (tiêu chuẩn thành phẩm, định mức) → cập nhật SDS và nhãn (gồm hàm lượng chì theo QCVN 08) → công bố hợp quy nếu thuộc diện phải công bố. [suy luận, các ý về quy định có nguồn ở mục 3]
- **Nhịp làm việc:** doanh nghiệp nội có nơi làm thứ Hai đến thứ Bảy [một nguồn]. Áp lực giá rất lớn vì cạnh tranh với hàng Trung Quốc và giá nguyên liệu tăng [một nguồn, VPIA 2024].

### 6. Môi trường tiếp xúc: làm việc với ai, nói chuyện gì [suy luận]

- **Sếp hoặc trưởng phòng R&D:** mục tiêu chi phí và tiến độ ra sản phẩm, duyệt công thức, báo cáo tuần, benchmark đối thủ.
- **QC:** tiêu chuẩn thành phẩm, mẻ lệch chuẩn (độ nhớt, màu, độ mịn, độ bóng), mẫu lưu, nhận nguyên liệu mới, xem COA.
- **Sản xuất:** thứ tự nạp liệu, thời gian và tốc độ phân tán, scale-up khác với lab, bọt, lắng, tách lớp khi lưu kho.
- **Kinh doanh:** khách đòi hàng "rẻ hơn X%", "khô nhanh hơn", "giống mẫu đối thủ"; khiếu nại; bảng giá; mẫu chào hàng.
- **Nhà cung cấp hoặc nhà phân phối (thường bằng tiếng Anh):** xin TDS, SDS, COA, starting formulation, mẫu thử, giá, MOQ, thời gian giao hàng, nguyên liệu thay thế, giấy xác nhận REACH/RoHS/không chứa chất bị hạn chế.
- **Xưởng gỗ (tổ trưởng sơn, QA của nhà máy nội thất):** lỗi tại chuyền phun, tỷ lệ pha, thời gian khô, chà nhám, độ bám dính, chứng từ cho người mua nước ngoài (giấy test chì, formaldehyde, EN 71-3).
- **Lab bên ngoài hoặc tổ chức chứng nhận:** gửi mẫu thử chì, VOC, các chỉ tiêu hợp quy.

**30 câu hỏi kiểm (một tuần làm việc của kỹ sư R&D sơn hệ nước)** [suy luận]
1. Đọc giúp TDS này của một nhũ tương acrylic: Tg, MFFT, độ pH, hàm lượng rắn, cỡ hạt nghĩa là gì với sơn gỗ nội thất?
2. Viết email tiếng Anh xin nhà cung cấp starting formulation sơn lót gỗ hệ nước và 1 kg mẫu thử.
3. Từ công thức (tôi chỉ đưa % và loại nguyên liệu), tính VOC theo g/L (có và không tính nước) như thế nào?
4. Sơn phủ bóng gỗ hệ nước bị mờ trắng khi phun lúc trời nồm hoặc mưa ở miền Trung: nguyên nhân và cách thử loại trừ?
5. Gỗ sau lớp lót nước bị nổi xơ (grain raising): xử lý thế nào ở công thức và ở quy trình chà nhám?
6. Lập kế hoạch DoE trên Excel cho 3 biến (chất tạo màng, chất làm đặc, chất phá bọt) để tối ưu độ chảy và chống chảy xệ.
7. Pot life và tỷ lệ pha của PU 2 thành phần hệ nước khác PU dung môi thế nào? Giải thích cho thợ phun ra sao?
8. QCVN 08:2020/BCT yêu cầu gì với sơn gỗ hệ nước của tôi: ghi nhãn chì, công bố hợp quy, mốc 90 ppm?
9. Khách xuất khẩu sang EU hỏi REACH mục 77 về formaldehyde: sơn AC và sơn nước của mình liên quan gì, cần test gì?
10. Giường trẻ em xuất khẩu sang Mỹ thì lớp sơn phải đáp ứng 16 CFR 1303 hay ASTM F963? Gửi lab nào và gửi mẫu dạng gì?
11. EN 71-3 nhóm III khác nhóm I, II thế nào, và chuẩn bị mẫu màng sơn ra sao?
12. SDS của nhà cung cấp chỉ có tiếng Anh, theo Thông tư 01/2026/TT-BCT thì có dùng được không?
13. Viết mẫu báo cáo thử nghiệm (test report) cho một công thức sơn lót gỗ mới để trình trưởng phòng.
14. Sơn tường nội thất của mình có thuộc diện QCVN 16:2023/BXD không, và phải thử những chỉ tiêu nào?
15. Tôi muốn giảm 10% giá thành sơn nội thất bằng cách giảm TiO2: các hướng thay thế và rủi ro về độ che phủ?
16. Mẻ sản xuất 2 tấn có độ nhớt khác mẻ lab 1 kg: các nguyên nhân hay gặp khi scale-up?
17. Sơn hiệu ứng (nhũ ánh kim, giả đá, vân mây) hệ nước: những nhóm nguyên liệu chính và lỗi thi công hay gặp?
18. Sơn trong lon bị lắng cứng sau 3 tháng: test lưu kho cấp tốc thế nào để dự đoán trước?
19. So sánh TDS của 2 nhũ tương PU phân tán nước cùng phân khúc, làm bảng ưu nhược để chọn mẫu thử.
20. Thợ xưởng gỗ muốn pha loãng sơn nước bằng nước máy: cần dặn gì?
21. Màng sơn trắng hệ nước bị ố vàng trên gỗ có tanin (gỗ tràm, gỗ sồi): chọn lót chặn tanin thế nào?
22. Bám dính kém trên MDF phủ melamine hoặc veneer: nên thử bám dính cắt ô theo cách nào?
23. Soạn checklist an toàn cho lab sơn nước: chất bảo quản, amoniac, bụi bột, PPE.
24. Nhà cung cấp chào nguyên liệu thay thế rẻ hơn 15%: lập kế hoạch thẩm định gồm những phép thử nào?
25. Giải thích cho người bán hàng (không có nền kỹ thuật) vì sao sơn nước khô chậm hơn NC và cách bán hàng phù hợp.
26. Đổi biên bản đo độ bóng 20°/60°/85° và màu ΔE thành biểu đồ Excel cho báo cáo tuần.
27. Khách khiếu nại sơn bị phồng rộp sau 1 tháng: tôi cần hỏi xưởng những thông tin gì?
28. Từ nào trong tài liệu tiếng Anh có nghĩa "chất tạo màng", "chất làm đặc", "chất phá bọt", "độ mịn Hegman"?
29. Trước buổi gặp QA của nhà máy nội thất, tôi nên chuẩn bị những gì (bảng mẫu, TDS, SDS, giấy test)?
30. Lộ trình học 6 tháng để từ fresher thành formulator sơn gỗ hệ nước: đọc gì, thử gì?

**Ngôn ngữ chung của ngành:**
- Từ có nguồn: "pha lót", "bắn màu", "bắn bóng/topcoat", "buồng sơn", "súng phun", "sơn phun/cọ/lăn", "định mức", "mẻ", "hợp quy", "TDS/MSDS", "benchmark", "scale-up", "first batch".
- Từ thường dùng [suy luận]: "chà nhám", "lót", "phủ", "đóng rắn", "pha loãng", "độ bóng", "chảy xệ", "da cam", "phồng rộp", "bong tróc", "ố vàng".

### 7. Nguồn học tiếp

**Hiệp hội và triển lãm ở Việt Nam**
- VPIA, Hiệp hội Sơn và Mực in Việt Nam: chưa tìm được website chính thức. VPIA có tên trong danh sách đơn vị ủng hộ Coatings Expo Vietnam (https://dl.secc.com.vn/photo/2024/07/19/download-post-show-report-eng-7249-1721373071581.pdf) [một nguồn]
- Coatings Expo Vietnam: kỳ thứ 11 diễn ra 10–12/6/2026 tại SECC (TP.HCM), chỉ dành cho khách chuyên ngành, website coatings-vietnam.com. Nguồn: https://www.jetro.go.jp/en/database/j-messe/tradefair/detail/157839 [chắc]. Kỳ 2027 (23–25/6/2027) mới thấy trên một trang tổng hợp [một nguồn, chưa kiểm].
- VIFA EXPO, hội chợ nội thất, diễn ra 8–11/3/2026 tại TP.HCM: https://vietnamnews.vn/economy/1766955/vifa-expo-2026-opens-across-two-venues-expanding-global-trade-opportunities.html [chắc]. HawaExpo diễn ra tháng 3 hằng năm [một nguồn]. Đây là nơi gặp khách sơn gỗ.
- VIFOREST, HAWA, BIFA, DOWA, FPA Bình Định: tin tức ngành gỗ (mục 2).

**Đào tạo**
- Khoá "Paint Course" của ĐH KHTN TP.HCM (USCI-Hub): bản 2024 gồm 6 buổi lý thuyết, 4 buổi thực hành, tham quan nhà máy; học phí 2,5 triệu; giảng viên đến từ hãng nhựa, phụ gia, nhà phân phối và hãng sơn; đã mở từ năm 2015 hoặc trước. Link ở mục 1. [một nguồn]
- HUST, Công nghệ vật liệu Polyme và Compozit; HCMUTE, học phần "Công nghệ sơn"; ĐH Bách khoa – ĐHĐN, Khoa Hoá (links ở mục 4).

**Sách tiếng Việt**
- "Công nghệ sản xuất sơn, vecni" – Nguyễn Quang Huỳnh, NXB Khoa học và Kỹ thuật, 2010 (thư viện số ĐH Bà Rịa – Vũng Tàu): https://thuvienso.bvu.edu.vn:8443/handle/TVDHBRVT/19709 [một nguồn]
- "Kỹ thuật sơn" – Nguyễn Văn Lộc, NXB Giáo dục, 2005: https://thuvienso.bvu.edu.vn:8443/handle/TVDHBRVT/13090 [một nguồn]
- "Kỹ thuật sơn đồ gỗ" (thư viện ĐH Hùng Vương) [một nguồn]
- Bài trên Tạp chí Vật liệu xây dựng về TCVN VOC cho sơn nhũ tương; Tạp chí Khoa học Lâm nghiệp (vjfs.vafs.gov.vn) về PU phân tán nước cho gỗ.

**Tiếng Anh**
- Bulian & Graystone, "Wood Coatings: Theory and Practice", Elsevier, 2009 (ISBN 9780444528407). Rất sát nhu cầu. [chắc]
- "Organic Coatings: Science and Technology" (Wiley) [kiến thức nền]
- PCI Magazine (chuyên mục "Formulating With Mike", TiO2 Insider): https://www.pcimag.com [chắc]; Coatings World (có bảng việc làm cho formulator) [chắc]
- SpecialChem, UL Prospector (tra TDS), European Coatings (tạp chí và triển lãm European Coatings Show ở Nuremberg), CoatingsTech của ACA [kiến thức nền]
- Diễn đàn Eng-Tips có chuyên mục về sơn [một nguồn, tính giai thoại]

---

### Chưa tìm được
- Số liệu chính thức của VPIA cho 2024, 2025, 2026, và website của VPIA.
- Tỷ lệ sơn gỗ hệ nước so với NC/PU/AC/UV trong xưởng gỗ Việt Nam: chỉ có tài liệu tiếp thị, không có số độc lập.
- Giới hạn VOC (g/L) cụ thể trong QCVN 16:2023/BXD và TCVN về sơn nhũ tương; ngày hiệu lực chính xác của QCVN 16:2023.
- Nội dung sửa đổi QCVN 08:2020/BCT/SĐ1:2026 (Thông tư 37/2026/TT-BCT); mốc 90 ppm có bị dời hay không.
- Thông tư 01/2026/TT-BCT có bắt SDS phải viết bằng tiếng Việt không (Thông tư 32/2017 cũ có yêu cầu này theo trí nhớ của tôi, chưa kiểm).
- Bảng giới hạn toluen, xylen, VOC trong QCVN 19:2024/BTNMT và thời gian chuyển tiếp cho cơ sở đang hoạt động.
- Số doanh nghiệp gỗ theo tỉnh sau sáp nhập (đơn vị hành chính mới); số liệu xuất khẩu 9 tháng 2026.
- Số liệu nhập khẩu nguyên liệu sơn theo xuất xứ (resin, TiO2) năm 2024–2026.
- Mặt bằng lương có thống kê (hiện chỉ có từng tin tuyển dụng: 8–15, 10–15, 12–18, 17–25 triệu/tháng).
- Nhóm hoặc diễn đàn cộng đồng kỹ thuật sơn bằng tiếng Việt (có thể có nhóm Facebook, nhưng tìm không ra).
- Xu hướng thị trường sơn hiệu ứng trang trí ở Việt Nam: không có nguồn đáng tin.
- Giới hạn chì EN 71-3 nhóm III (23 mg/kg) và Điều 21 Bộ luật Lao động 2019: tôi biết từ trước nhưng lần này chưa kiểm lại văn bản gốc.

Chưa kiểm: phần lớn văn bản pháp luật chỉ đọc qua bản tóm tắt thứ cấp; riêng QCVN 08:2020/BCT tôi đọc toàn văn. Rủi ro: số liệu thị trường sơn chỉ đến từ 1–2 nguồn của VPIA và vênh nhau giữa các năm và phạm vi, nên trợ lý luôn phải ghi kèm năm và phạm vi khi trích.

---

## PHẦN IV — RESEARCH: KỸ THUẬT R&D SƠN GỖ HỆ NƯỚC ACRYLIC 1K

> **Nhãn: DỮ LIỆU RESEARCH** — tổng hợp bởi agent nghiên cứu (chỉ đọc + tìm web) ngày 27/10/2026; câu tìm kiếm chỉ dùng từ khoá chung, không chứa dữ liệu khách. **Không phải lời khách.** Độ tin ghi tại từng ý: [chắc] / [một nguồn] / [suy luận] / [kiến thức nền]; "NCC" = tài liệu nhà cung cấp (có thể thiên vị). Kiểm chéo của người soạn: PHẦN V mục V2. Khi nạp: mã `RS-…`, giữ nguyên nhãn độ tin và URL cạnh mỗi số.

Quy ước độ tin: **[chắc]** = nhiều nguồn khớp nhau; **[một nguồn]** = chỉ một nguồn; **[suy luận]** = tôi tự suy ra, chưa có nguồn trực tiếp. "NCC" = tài liệu của nhà cung cấp (có thể thiên vị sản phẩm của họ). Các phép đổi đơn vị (ft/min sang m/s, mil sang µm, °F sang °C) là tôi tự tính.

---

### 1. Quy trình R&D công thức

#### 1.1 Các giai đoạn
1. **Yêu cầu (spec)**: độ bóng ở góc nào, độ cứng, mức kháng chất lỏng, VOC, cách thi công, thời gian khô. Mọi lớp phủ đều phải cân nhiều yêu cầu cùng lúc: ngoại quan, cơ tính, độ bền, tính thi công. [một nguồn] CoatingsTech 2005, https://www.paint.org/?p=233462
2. **Benchmark mẫu thị trường**: đo mẫu đối thủ bằng đúng bộ phép thử của mình. Nếu cần biết thành phần thì phân tích ngược (deformulation): FTIR trên màng khô chỉ cho biết **loại nhựa**. Phụ gia ở hàm lượng rất thấp thì FTIR "gần như không thấy". TGA/tro cho biết phần vô cơ. [một nguồn] https://www.eag.com/app-note/the-art-and-science-of-paint-deformulation/
3. **Chọn nguyên liệu qua TDS/SDS**. Số trong TDS là "giá trị điển hình, không phải chỉ tiêu bán hàng". [một nguồn, NCC] Dow guide, chú thích dưới bảng: https://discover.univarsolutions.com/assets/files/case/Dow-Solvents-and-Additives-for-Coatings-Selection-Guide.pdf
4. **Công thức khởi điểm (starting-point formulation) của NCC**: tiết kiệm thời gian nhưng không phải lời giải có sẵn. [một nguồn] https://ulprospector.ul.com/knowledge/wp-json/wp/v2/posts/11380
5. **Mẻ phòng thí nghiệm → đo → lặp**. Cách phổ biến là đổi một biến mỗi lần (OFAT), nhưng cách này bỏ sót tương tác giữa các biến. DoE thì nên chạy theo thứ tự ngẫu nhiên. [chắc] https://www.paint.org/wp-content/uploads/2021/09/JUNE00_Coating-Process-Quality-Improvement-through-Designed-Experiments.pdf ; https://www.paint.org/wp-content/uploads/2021/09/Hard-to-Change-Factors-in-a-Designed-Experiment_Feb-2018.pdf
6. **Độ ổn định trong lon và lão hoá cấp tốc** (xem 4.14 và 11.6).
7. **Scale-up/pilot**: lực cắt thay đổi theo kích thước nồi và cánh khuấy, làm hiệu quả phá bọt khác với lúc ở phòng thí nghiệm. [một nguồn, NCC] BYK, PCI 06/2020, https://cdn.byk.com/fileadmin/BYK/Company_News/Press_and_Media/Articles/PCIMAG_202006_Understanding_Defoamer_Chemistry.pdf
8. **QC sản xuất**: giữ mẻ sau giống mẻ trước. **Hỗ trợ kỹ thuật (technical service)**: thử trên dây chuyền của khách. [suy luận, dựa trên mô tả công việc R&D/QC trong kết quả tìm kiếm]

#### 1.2 Pha nghiền (grind) và pha hoàn thiện (let-down)
- **Grind**: bột màu khô được trộn dưới lực cắt cao, hỗn hợp đặc, hàm lượng rắn cao, để thấm ướt và phá kết tụ. **Let-down**: thêm nhựa và các thành phần chỉ cần khuấy vừa. Chất diệt khuẩn thường cho ở cuối để tránh nhiệt. [chắc] US8952081, https://patents.google.com/patent/US8952081
- **Sơn bóng gỗ trong (clear)** thường không có pha nghiền màu. Chỉ có phân tán bột mờ (silica) [suy luận].
- **Thứ tự cho trong một ví dụ sơn gỗ (bằng sáng chế)**: nhũ tương → nước → chất trợ tạo màng → phá bọt → thấm ướt → bột mờ → nước → chất tạo đặc, rồi khuấy thêm 15 phút. Tổng 45 phút, 300–500 vòng/phút. [một nguồn] https://image-ppubs.uspto.gov/dirsearch-public/print/downloadPdf/9862856
- **Thông số máy phân tán tốc độ cao (HSD)**:
  - Tốc độ đầu cánh khoảng 4.800–5.200 ft/min (≈24–26 m/s).
  - Cánh đường kính ≈ 1/3 đường kính nồi, cách đáy ≥ 0,5 đường kính cánh.
  - Kiểm Hegman sau khoảng 15–20 phút.
  - [chắc] https://www.mixers.com/resources/mixing-technology-reports/designing-high-speed-dispersers-for-large-scale-mixing-processes/ ; https://pcimag.com/articles/90302-a-practical-guide-to-high-speed-dispersion
- **Bột mờ dạng bột**: silica fumed cần lực cắt cao; silica kết tủa cần 10–15 phút. [một nguồn, NCC] Hoffmann poster (link ở 11.5). Hướng dẫn của cùng NCC ghi "15 phút dissolver ở 4,2 m/s" [một nguồn, tôi chỉ thấy qua tóm tắt tìm kiếm].
- **Phá bọt trong thí nghiệm của BYK**: 0,3% thêm sau, khuấy 3 phút ở 2 m/s. [một nguồn, NCC] BYK PCI 2020.

---

### 2. Chức năng từng nhóm nguyên liệu

- **Nhũ tương acrylic**
  - Tg quyết định độ cứng. MFFT gần Tg (khi có nước) nhưng không đồng nghĩa với Tg. [chắc] https://www.gardco.com/resources/knowledge-library/mfft ; https://pure.uva.nl/ws/files/1822264/108397_371419.pdf
  - Hạt nhỏ thì trong hơn và thấm vào gỗ tốt hơn. Một NCC nói latex thường 100–1000 nm là quá lớn để thấm vào gỗ. [một nguồn, NCC] https://www.chempoint.com/insights/eastek-polymer-dispersions-wood-made-beautuful
  - Số liệu từ TDS (một NCC) cho thấy dải rất rộng: König 46 s/MFFT 0 °C; 80 s/16 °C; 140 s/55 °C. Vì vậy **không được đoán số**. [một nguồn, NCC] https://www.alberdingkusa.com/ac-2523/US274084
- **Chất trợ tạo màng / đồng dung môi** (số liệu Dow, tốc độ bay hơi so với n-BuAc = 1; độ tan trong nước ở 25 °C). [một nguồn, NCC] Dow guide.

| Chất | Sôi (°C) | Tốc độ bay hơi | Tan trong nước | Ghi chú |
|---|---|---|---|---|
| PM | 120 | 0,62 | ∞ | — |
| PnP | 149 | 0,21 | ∞ | — |
| PnB | 171 | 0,093 | 5,5% | — |
| BCS/EB (butyl glycol) | 171 | 0,079 | ∞ | "chống mờ trắng tốt" |
| DPM | 190 | 0,035 | tan hoàn toàn | — |
| DPnB | 230 | 0,006 | 4,5% | trợ tạo màng hiệu quả |
| DB (butyl diglycol) | 230 | 0,004 | — | "chống mờ trắng tốt" |
| PPh | 243 | 0,002 | 1% | tăng bóng, tăng láng |
| Texanol (IBT) | 255 | <0,01 | 0,1% | — |

  - **PG**: tăng chống đông–rã đông, tăng láng và thời gian mở (open time). [một nguồn, NCC] https://www.paint.org/wp-content/uploads/2021/09/Multi-Phase-Acrylics_Aug-2012.pdf
- **Phá bọt**
  - Hoạt động nhờ "không tương thích có kiểm soát". Quá không tương thích, hoặc khuấy quá ít, gây hố bom. Quá tương thích, hoặc khuấy quá mạnh, làm mất tác dụng phá bọt.
  - Dầu khoáng rẻ nhưng làm giảm bóng, nên hợp với sơn PVC cao, bóng thấp. Silicone đắt hơn, không ảnh hưởng bóng, hoạt động tốt ở pH 5–9. Polymer dùng được ở pH 3–12.
  - Hạt kỵ nước giúp giữ hoạt tính phá bọt khi lưu kho.
  - Phá bọt chủ yếu trị bọt lớn; chất khử khí (deaerator) trị vi bọt.
  - [chắc] BYK PCI 2020; https://www.pcimag.com/articles/92393-a-new-solventfree-defoamerdeaerator
- **Thấm ướt nền** (polyether siloxane): chống hố bom, giảm sức căng bề mặt tĩnh. Mỗi loại khác nhau về giảm sức căng động và mức giữ bọt. [một nguồn, NCC] https://www.coatino.com/products/a00000499
  - Một nghiên cứu thấy một chất thấm ướt không ion phá bọt trên màng tốt hơn cả chất phá bọt. [một nguồn] https://researchgate.net/profile/Mojgan_Nejad/publication/285393463
- **Phân tán**
  - Bột mờ silica: 5–10% chất rắn tính trên bột mờ. [một nguồn, NCC] https://www.byk.com/en/service/technical-service/ask-the-expert/wood-and-furniture-coatings
  - Sơn trắng: chọn chất phân tán không làm giảm khả năng chống bẩn (cà phê, vang). [một nguồn, NCC] cùng trang BYK.
- **Điều chỉnh pH (AMP-95)**
  - pH latex điển hình 8–10 (tốt nhất 8,5–9,5), dùng khoảng 0,1–0,5% amin. AMP còn trợ phân tán. [một nguồn] US8545617, https://image-ppubs.uspto.gov/dirsearch-public/print/downloadPdf/8545617
  - Amin ít bay hơi hơn amoniac và giữ pH ổn định hơn. [chắc] cùng nguồn + Elementis (dưới).
- **Tạo đặc**
  - **ASE/HASE**: NCC giao ở pH 3–5, hoạt chất 25–30%. Bắt đầu "mở cuộn" ở pH ≈ 7, duỗi tối đa ở pH ≈ 9, tối ưu ở pH 8–10. pH quá cao gây "salting out". Lọai này giả dẻo, chống lắng và chống chảy tốt. ASE là loại giảm nhớt theo lực cắt mạnh nhất, thường dùng cho sơn phun công nghiệp. [một nguồn, NCC rất chi tiết] https://www.elementis.com/fileadmin/elementis/About_Elementis/03-businesses/Performance_Specialties/Adding_Future/Papers_Leaflets/rheolate/0102030344_RHEOLATE_ASE_HASE_background.pdf
  - **HEUR**: nhớt thấp ở lực cắt cao nên láng tốt. HASE ít chảy sệ hơn. [một nguồn] https://www.scientificbulletin.upb.ro/static/pdfs/rez43469.pdf
  - HASE gần Newton hơn cellulose: ở lực cắt thấp nhớt thấp hơn, ở lực cắt cao nhớt cao hơn. [một nguồn, NCC] tóm tắt TDS Dow trong kết quả tìm kiếm.
  - KU (ASTM D562) đo ở lực cắt trung bình. ICI (ASTM D4287) đo ở 10.000 s⁻¹. [chắc]
  - Lưu ý cho sơn gỗ: loại "low-shear" (0,5–1,8% dạng thương phẩm) để chống lắng và chảy; loại "high-shear/Newton" (0,3–2,0%) để láng và thi công. [một nguồn, NCC] BYK.
- **Wax** (PE/PP/paraffin/PTFE): chống trầy, tạo cảm giác tay, chống dính chồng. Hạt lớn thì đục và giảm bóng.
  - Số liệu: PE wax đã biến tính làm bóng 20° tụt từ 84,9 xuống 26,8. PTFE và HDPE làm **mất bám dính giữa hai lớp** (2B, 1B).
  - [một nguồn] Halox/CoatingsTech 08/2020, https://www.paint.org/wp-content/uploads/2021/09/Anti-Scratch-Additive-for-Water-Based-Wood-Coatings_Aug-2020.pdf
  - Chống dính chồng cho acrylic: 1,5–2,0% chất rắn trên tổng công thức. Soft-feel: khoảng 2%. [một nguồn, NCC] BYK.
- **Bột mờ silica**
  - Tạo mờ nhờ độ nhám vi mô (Ra > 0,1 µm). Hạt > 1 µm nên dễ lắng, nhưng trong sơn nước hiếm khi lắng cứng.
  - Lượng cao làm giảm độ trong và độ bền hoá chất.
  - [chắc] https://www.coatingsworld.com/issues/2020-02-01/view_technical-papers/next-generation-matting-agents-for-highly-durable-waterborne-coatings ; https://grace.com/products/syloid-silica-matting-agents/
  - Silica không xử lý bề mặt được khuyên cho sơn gỗ hệ nước vì trong nhất. Hệ rắn cao/VOC thấp khó làm mờ hơn. [một nguồn, NCC] https://products.evonik.com/assets/00/31/Fact_Sheet_ACEMATT_matting_agents_EN_Asset_700031.pdf
- **Láng mặt / tăng trơn**: PDMS biến tính polyether 0,05–0,2%. Phụ gia láng không chứa flo giúp sơn chảy vào lỗ gỗ và giảm "picture framing". [một nguồn, NCC] BYK.
- **Diệt khuẩn trong lon**: MIT/BIT là chuẩn trong sơn nước từ đầu thập niên 1990. BIT thường dùng 100–500 ppm. CMIT/MIT là chất gây mẫn cảm da. Pháp lý EU (BPR) đang siết. [một nguồn mỗi ý] https://patents.justia.com/patent/20170233585 ; https://echa.europa.eu/documents/10162/08f32f81-e2db-2b11-5c7a-42f64cf1ef36
  - ASE/HASE kháng enzyme, cellulose (HEC) thì không. [một nguồn, NCC] Elementis.
- **Chống lắng/tách nước**: đất sét tổng hợp (Laponite) tạo mạng gel, dùng phối hợp với chất tạo đặc hữu cơ. [một nguồn, NCC] BYK.

#### Xung đột hay gặp
- Glycol ether và chất hoạt động bề mặt làm **giảm nhớt HEUR**: chúng tranh chỗ bám với nhánh kỵ nước của chất tạo đặc. [chắc] https://www.stevenabbott.co.uk/practical-surfactants/Associative-Thickeners.php ; https://image-ppubs.uspto.gov/dirsearch-public/print/downloadPdf/7741402
- Trợ tạo màng càng phân cực thì càng làm giảm nhớt HASE ở lực cắt thấp và trung bình. Chất hoạt động bề mặt không ion có thể gây đặc lên sau hoặc "livering" với ASE. [một nguồn, NCC] Elementis.
- Wax và silicone hại khả năng sơn chồng (xem trên).
- Trợ tạo màng kỵ nước có thể chui vào lõi mềm của hạt nhiều pha, gây vùng dính. [một nguồn, NCC] Multi-Phase Acrylics 2012.

---

### 3. Cơ chế tạo màng; vì sao sơn nước khô chậm hơn và mềm hơn NC

- **Ba giai đoạn**: (1) nước bay hơi, hạt xếp chặt; (2) hạt biến dạng do lực mao dẫn và thẩm thấu, chỉ xảy ra khi nhiệt độ trên MFFT; (3) chuỗi polymer khuếch tán qua ranh giới hạt, tạo độ bền. Có tác giả thêm bước vỡ lớp chất hoạt động bề mặt quanh hạt. [chắc] https://pure.uva.nl/ws/files/1822264/108397_371419.pdf ; https://link.springer.com/article/10.1007/s00396-011-2575-9
- **Dưới MFFT**: màng trắng, bột, nứt. [chắc] Gardco (link ở trên); https://experts.umn.edu/en/publications/drying-and-cracking-of-soft-latex-coatings/
- **Nước khó bay hơi**: cần khoảng 2260 J/g, trong khi 2-butoxyethanol chỉ khoảng 373 J/g. Tốc độ bay hơi còn phụ thuộc độ ẩm môi trường. [chắc] https://ulprospector.ul.com/knowledge/3069/pc-fundamentals-waterborne-resin-technology/ ; US5397606
- **Sau khi nước đi, trợ tạo màng bay hơi chậm** (DPnB 0,006; DB 0,004 theo bảng Dow) nên màng còn mềm. Ví dụ: độ chống dính chồng tăng dần qua 1, 3, 7 ngày. [một nguồn] Multi-Phase Acrylics 2012, hình 10.
- **NC là lớp phủ "khô do bay hơi" (evaporative)**: polymer đã có sẵn khối lượng phân tử cao, chỉ chờ dung môi bay đi. Lớp mới **hoà tan một phần lớp cũ** nên bám tốt mà không cần chà nhám. Sơn nước là loại **"coalescing"** (hạt hợp nhất khi nước đi): nước thường không làm hỏng màng đã khô, nhưng cồn hoặc thinner thì có thể. [chắc] Flexner, https://woodshopnews.com/columns-blogs/finishes-are-defined-by-how-they-dry
- **Mâu thuẫn cốt lõi**: hạ Tg giúp tạo màng dễ, ít trợ tạo màng, nhưng mất độ cứng và chống dính chồng. Latex Tg < 10 °C tạo màng không cần trợ tạo màng nhưng mất nhiều khả năng chống dính chồng. [chắc] https://www.paint.org/coatingstech-magazine/articles/driving-performance-via-permanent-coalescent-choice-low-voc-architectural-paints/ ; https://www.paint.org/wp-content/uploads/2021/09/jctJAN97-Eckersley.pdf
- **Cách cải thiện**
  - **Nhiều pha/lõi–vỏ**: lõi cứng vỏ mềm thì MFFT thấp hơn. Vỏ cứng chống dính chồng tốt nhưng MFFT cao. Quy trình tuần tự cho chống dính chồng tốt nhưng liên kết giữa hai pha có thể yếu; quy trình gradient thì ngược lại. [chắc] Multi-Phase Acrylics 2012; https://link.springer.com/article/10.1007/s11998-012-9396-8
  - **Tự khâu mạch keto-hydrazide (DAAM/ADH)**: không phản ứng trong lon. Phản ứng xảy ra sau khi hạt hợp nhất, lúc nước và amoniac bay đi làm pH giảm. [chắc] https://www.gantrade.com/blog/daam-vs-adh
  - **Lai acrylic–PU**: tốt hơn trộn vật lý. Màng mạch thẳng thì kém bền hoá chất. [chắc, chủ yếu NCC] https://www.paint.org/wp-content/uploads/2021/09/jctSEPT96-Hegedus.pdf ; https://insights.basf.com/home/article/read/better-than-blending
  - **UV gốc nước**: ví dụ quy trình 15 phút để khô ngoài không khí, rồi 15 phút ở 66 °C, rồi đèn UV khoảng 300 mJ/cm² mỗi lượt. [một nguồn] Halox 2020.

---

### 4. Phương pháp đo và tiêu chuẩn (kèm TCVN tương đương)

1. **Độ bóng — ISO 2813 / TCVN 2101:2016**. Đơn vị GU.
   - Góc 60° dùng chung. 20° khi bóng 60° > 70 GU. 85° khi bóng 60° < 10 GU. Một loạt đo phải giữ cùng góc. Không áp dụng cho sơn kim loại.
   - [chắc] https://standards.globalspec.com/std/457239/iso-2813 ; TCVN theo danh mục BoA https://www.boa.gov.vn/sites/default/files/2026-05/1258l0526.pdf
2. **Độ cứng bút chì — ISO 15184:2020 và ASTM D3363**. Thang 6B…9H.
   - **Hai cách khác nhau**: ISO đi từ chì **mềm nhất** lên, bắt buộc dùng xe giữ bút, góc 45°, khuyết tật dài ≥ 3 mm; kết quả là bút cứng nhất *không* gây khuyết tật. ASTM đi từ chì **cứng nhất** xuống, cho hai kết quả: độ cứng "gouge" (đâm thủng tới nền) và "scratch" (xước).
   - Chuẩn bị: mài chì 90° trên giấy nhám 400; điều kiện 23 ± 2 °C, 50 ± 5% RH. [một nguồn, NCC] https://dl.defelsko.com/pdf/manuals/PosiTestPT-InstructionManual.pdf
   - Lực 750 g: chỉ thấy trong tài liệu NCC, chưa kiểm trong văn bản chuẩn. [một nguồn]
   - ISO ghi rõ: phép thử này **không hữu ích để so hai loại lớp phủ khác nhau**, và chỉ áp dụng cho bề mặt nhẵn. [một nguồn] https://www.iso.org/standard/76044.html
   - Không tìm thấy TCVN tương đương.
3. **Thời gian khô — ASTM D5895 (máy ghi cơ học)**. Bốn giai đoạn kiểu Beck-Koller: vết hình quả lê (dung môi bay) → rãnh liền (chuyển sol–gel) → rãnh đứt (khô bề mặt) → kim không còn xuyên (khô hoàn toàn). Chỉ dùng để so sơn **cùng loại**. Muốn có thời gian khô thực thì dùng D1640/ISO 9117. [chắc] https://store.astm.org/d5895-25.html ; https://gardco.com/pages/drytime_gelation/dt/tqc_dtr.cfm
   - **TCVN 2096-1…5:2015 ≡ ISO 9117-1…5**: phần 3 là khô bề mặt bằng hạt ballotini, phần 4 là máy ghi cơ học. [chắc] thuvienphapluat/luatvietnam.
4. **Độ mịn — ASTM D1210 / ISO 1524 / TCVN 2091:2015**. Thang Hegman 0–8 tương ứng 100–0 µm (8 là mịn nhất). Đọc tại điểm hạt quá cỡ **bắt đầu xuất hiện dày**. [chắc] https://en.wikipedia.org/wiki/Hegman_gauge ; https://www.gardco.com/product/grindometer-100/01t5I0000023CohQAE
5. **Độ nhớt KU — ASTM D562 ≡ TCVN 9879:2013**. Cánh quay 200 vòng/phút, dải khoảng 40–141 KU (theo NCC thiết bị). Số cP đọc trên máy Krebs không so được với cP của máy khác. [chắc] https://thuvienphapluat.vn/TCVN/Hoa-chat/TCVN-9879-2013-Son-Xac-dinh-do-nhot-KU-bang-nhot-ke-Stomer-911467.aspx ; https://caltechindia.com/product/coating-inspection/viscometers/krebs-stormer-viscometer/
6. **Cốc chảy — ISO 2431:2019 / TCVN 2092:2013**. Bốn cốc, lỗ 3/4/5/6 mm. Đọc khó ở gần mức trên 100 s. Không áp dụng cho cốc nhúng (dipping cup). Chất lỏng phi Newton (có chất tạo đặc) thì nên đo theo ISO 3219. [chắc] https://www.iso.org/standard/73851.html ; thuvienphapluat TCVN 2092:2013. Cốc kiểu Iwata/Ford: chưa kiểm.
7. **Bám dính cắt ô — ISO 2409 / TCVN 2097:2015 (≡ ISO 2409:2013)**
   - Khoảng cách dao: 1 mm cho màng 0–60 µm, 2 mm cho 61–120 µm, 3 mm cho 121–250 µm. **Nền mềm như gỗ dùng 2 mm**. Không dùng cho màng > 250 µm. Cấp **0 là tốt nhất, 5 là kém nhất**.
   - ASTM D3359: **5B là tốt nhất, 0B kém nhất**. Phương pháp B cho màng ≤ 125 µm; dày hơn thì dùng phương pháp A (cắt chữ X). D3359 viết cho nền kim loại. Quy đổi tham khảo: ISO 0 ↔ 5B … ISO 5 ↔ 0B.
   - [chắc] https://industrialphysics.com/standards/iso-2409/ ; https://www.hmgpaint.com/knowledge/knowledge-base/70/cross-hatch-test-classification ; https://luatminhkhue.vn/tieu-chuan-quoc-gia-tcvn-2097-2015-iso-2409-2013-ve-son-va-vecni-phep-thu-cat-o.aspx
8. **Con lắc — ISO 1522 / TCVN 2098:2007**. König đo thời gian biên độ giảm 6°→3°; Persoz đo 12°→4°. König cho thời gian khoảng một nửa Persoz. Trên kính chuẩn: König 250 s; Persoz 420 hoặc 430 s (hai nguồn lệch nhau). Phép đo này đo **độ tắt dần (tính đàn nhớt)**, không phải độ cứng thật. [chắc] https://industrialphysics.com/standards/iso-1522/ ; https://materials.co.uk/pendulum.htm
9. **Kháng chất lỏng lạnh — EN 12720:2009+A1:2013**. Áp dụng cho mọi bề mặt đồ nội thất cứng. Loại chất lỏng (Phụ lục A) và thời gian thử (Bảng 1) do hai bên thoả thuận. [một nguồn] https://www.evs.ee/en/evs-en-12720-2009-a1-2013-consolidated
   - Thang chấm điểm: **chưa kiểm được**.
   - Một ví dụ NCC dùng nước, ethanol 48% và mực, thời gian tiếp xúc 1 h/16 h. [một nguồn] Hoffmann (link 11.5).
10. **Chống dính chồng — ASTM D4946**. Phép thử cấp tốc, mặt đối mặt, **chấm điểm cảm quan**. Có tiêu chuẩn riêng cho gỗ: ASTM D2793 (đạt/không đạt).
    - Ví dụ biến thể của NCC: màng khô 35 µm, khô 24 h, ép 24 h dưới 100 g/cm².
    - Dữ liệu một NCC theo thang 0–10 (10 có vẻ là tốt nhất, tôi suy từ dữ liệu).
    - [chắc về phạm vi; nhiệt độ/áp lực/thời gian chuẩn chưa kiểm] https://store.astm.org/d4946-89r25.html
11. **MFFT — ISO 2115 (và ASTM D2354)**: thanh nhiệt độ gradient. Đo MFFT và "white point". [chắc] Gardco.
12. **VOC — ISO 11890-1:2024 / ISO 11890-2; TCVN 10370-1/-2:2014 ≡ bản ISO 2007**
    - Phần 1 là phương pháp trọng lượng. Phần 2 (sắc ký khí) được ưu tiên cho sơn nước có VOC < 10% (theo bản 2024).
    - Bản 2007, và cả TCVN, ghi phạm vi phần 2 là 0,1–15%. VOC < 0,1% thì dùng headspace (ISO 17895).
    - [chắc] https://www.iso.org/standard/82767.html ; https://thuvienphapluat.vn/TCVN/Hoa-chat/TCVN-10370-2-2014-Son-vecni-xac-dinh-ham-luong-hop-chat-huu-co-bay-hoi-Phan-2-911159.aspx
13. **Hàm lượng rắn — ISO 3251:2019**: kết quả **tương đối**, phụ thuộc nhiệt độ và thời gian sấy. Chủ yếu dùng để so các mẻ của cùng một sản phẩm. [một nguồn] https://online.standard.no/en/iso-3251-2019
14. **Ổn định lưu kho**
    - ASTM D1849 (package stability): quan sát độ đặc, vón cục, lớp lắng.
    - ASTM D2243: đông–rã đông.
    - Ví dụ lão hoá nhiệt: một bằng sáng chế giữ ở 50 °C; phương pháp của TxDOT dùng 60 °C.
    - [một nguồn mỗi ý] https://store.astm.org/d1849-95r19.html ; https://ftp.dot.state.tx.us/pub/txdot-info/cst/TMS/800-B_series/pdfs/ctm807.pdf
    - Chưa kiểm được điều kiện "50 °C/4 tuần" như một chuẩn chung.
15. **Khác**: TCVN 2099:2013 (uốn trục hình trụ); TCVN 2100-2 ≡ ISO 6272-2 (va đập); **TCVN 13478:2021 ≡ ISO 4618:2014 (thuật ngữ)**. [chắc]

---

### 5. Lỗi màng sơn → nguyên nhân → hướng xử lý

| Lỗi | Nguyên nhân | Xử lý | Nguồn / độ tin |
|---|---|---|---|
| Hố bom, mắt cá | Silicone, dầu, mỡ, kem tay; dầu/nước trong đường khí; phá bọt quá không tương thích hoặc khuấy không đủ | Tìm và loại nguồn nhiễm; lọc khí; đổi loại, liều, lực khuấy của phá bọt; thêm thấm ướt nền chống hố bom | Mohawk PDF https://www.mohawk-finishing.com/mhk_cds/PFS_Problem_Solver/Solving%20Common%20Wood%20Finishing%20Problems.pdf ; https://www.ppg.com/en-US/refinish/fisheyes ; BYK 2020 [chắc] |
| Bọt, vi bọt, lỗ kim | Khuấy quá nhanh; phun airless/airmix; khí thoát từ lỗ gỗ (sồi); sấy cưỡng bức quá sớm; gió lùa | Giảm khuấy; dùng phá bọt cho vi bọt (0,3–1,0%); phun lớp mỏng "dust coat" trước, trám lỗ; kéo dài thời gian bay hơi trước sấy | Mohawk; BYK; https://popularwoodworking.com/finishing/troubleshooting-finish-application-problems [chắc] |
| Da cam | Pha loãng thiếu, phun không phủ được lớp ướt, súng đi nhanh/xa/gần, áp khí thấp, độ ẩm quá thấp; sấy quá nóng | Chỉnh súng (cách bề mặt 6–10 in ≈ 15–25 cm), chỉnh áp; thời gian láng tỉ lệ nghịch với h³ nên lớp quá mỏng thì láng kém; thêm dung môi giảm nhớt đôi khi lại làm da cam nặng hơn | Mohawk; https://www.stevenabbott.co.uk/practical-coatings/levelling.php ; Fraunhofer https://publica-rest.fraunhofer.de/server/api/core/bitstreams/3397cadc-c781-49eb-ac79-85cc7e68f456/content ; https://www.mdpi.com/1999-4907/14/9/1752 [chắc] |
| Chảy sệ | Pha quá loãng, lớp quá dày, lạnh, súng quá gần, áp sơn cao | Giảm lượng sơn; dùng chất tạo đặc low-shear/HASE | Mohawk; BYK; UPB [chắc] |
| Láng kém | Nhớt cao, bay hơi nhanh, phun kém, lớp mỏng, gió lùa | Chỉnh độ pha loãng; dùng tạo đặc kiểu Newton (HEUR high-shear) | Mohawk; BYK [chắc] |
| Nổi xơ gỗ | Nước làm sợi gỗ bị dập dựng lên; gỗ nhẹ bị nặng hơn | Nhám sắc; tạo xơ trước bằng nước, để khô rồi chà 320–400; dùng lót sealer | https://www.woodworkingnetwork.com/magazine/fdmc-magazine/grain-raising-defect ; MDPI Coatings 2017 https://mdpi-res.com/d_attachment/coatings/coatings-07-00135/article_deploy/coatings-07-00135-v3.pdf [chắc; số grit là một nguồn diễn đàn] |
| Mờ trắng | NC: dung môi bay làm lạnh mặt, hơi nước ngưng tụ. Sơn nước: tạo màng dưới MFFT hoặc màng nhạy nước (vết nước để lại mờ trắng; loại bột mờ có ảnh hưởng) | NC: thêm retarder, làm ấm phòng. Sơn nước: EB/DB "chống mờ trắng"; dùng nhựa tự khâu mạch hoặc nhiều pha; bột mờ dạng huyền phù cho kết quả tốt hơn | Mohawk; Dow; Hoffmann; Springer JCTR [chắc cho NC; một nguồn cho sơn nước] |
| Dính chồng | Polymer mềm, trợ tạo màng còn sót, chưa khô đủ, lớp dày (Mohawk gọi là "excessive print") | Nhựa cứng hoặc nhiều pha hoặc tự khâu mạch; wax chống dính 1,5–2,0%; tránh trợ tạo màng vĩnh cửu; chờ đủ thời gian (chống dính tăng dần qua 1→7 ngày) | BYK; BASF; Multi-Phase 2012; Mohawk [chắc] |
| Mềm, dễ trầy | Chưa khô đủ; thi công lạnh (Mohawk khuyên khoảng 70 °F ≈ 21 °C); Tg thấp | Tăng Tg hoặc khâu mạch; đo độ cứng ở **cùng tuổi màng** | Mohawk; mục 3 [chắc] |
| Khô chậm | Ẩm, lạnh; lớp > 4–5 mil ướt (≈ 100–125 µm); bề mặt bẩn; RH > 70% | Sấy (nhiệt độ có tác dụng lớn hơn tốc độ gió); dùng trợ tạo màng nhanh hơn | Mohawk; https://www.woodshopnews.com/faster-drying-strategies ; https://www.ncbi.nlm.nih.gov/pmc/articles/PMC10007259/ [chắc] |
| Bám dính kém | Bề mặt bẩn; lót và phủ không cùng hệ; màu (stain) chưa khô; giữa các lớp: wax/PTFE, silicone | Làm sạch; dùng trọn hệ sơn của một nhà; chà nhám trung gian; thử cắt ô cả bám dính giữa hai lớp | Mohawk; Halox; BYK [chắc] |
| Lắng bột mờ, ánh không đều | Hạt > 1 µm; nhớt lực cắt thấp không đủ; không khuấy trước khi dùng | Tạo đặc low-shear 0,5–1,8%, Laponite hoặc fumed silica; khuấy kỹ | Mohawk; BYK; Coatings World [chắc] |
| Trôi độ nhớt khi lưu kho | HASE chưa cân bằng; amoniac bay làm tụt pH; chất HĐBM không ion gây đặc lên sau; phá bọt mất hoạt tính; vi sinh phân huỷ cellulose | Đo nhớt sau 24 h; dùng amin hữu cơ thay amoniac; đủ chất diệt khuẩn; thử lại sau lão hoá | Elementis; Scott Bader; BYK [chắc] |
| Nứt bùn | Dưới MFFT; lớp dày; khô quá nhanh; PVC gần CPVC | Sơn nhiều lớp mỏng; thêm trợ tạo màng; tăng nhiệt độ | JCTR (UMN); https://coatings.mst.edu/v2i1/v2i6 ; Mohawk [chắc] |
| Co ngót, lún vào lỗ gỗ | Hàm lượng rắn thấp; độ co của màng | Tăng hàm lượng rắn; lót trám lỗ | Grace (rắn ảnh hưởng độ co và DFT) [suy luận cho phần lún lỗ] |
| Ố vàng | NC tự vàng theo tuổi và ánh sáng; gỗ vàng do lignin bị quang oxy hoá (cả trong nhà); acrylic biến tính dầu; amin/HĐBM phản ứng với chất chiết trong gỗ | Dùng acrylic không biến tính dầu; UVA 1–3% tính trên nhựa + HALS; xử lý trước bằng chất ổn định lignin | https://www.popularwoodworking.com/finishing/the-meaning-of-the-term-water-white ; https://pcimag.com/articles/105226-pre-treating-various-woods-with-high-performance-light-stabilizers ; Eastman [chắc] |
| Loang tannin | Tannin tan trong nước (sồi, tuyết tùng) đi lên lớp sơn nước; gỗ ẩm | Lót chặn tannin (nhựa cation); một số nhũ tương nhiều pha giảm được; sấy khô gỗ | https://www.dunnedwards.com/howto/paint-problem-solver/tannin-staining ; Multi-Phase 2012 ; BYK [chắc] |

---

### 6. Sơn hiệu ứng trang trí

- **Sơn rạn hệ nước** (kiểu "kẹp" 3 lớp): sơn nền → để khô → lớp tạo rạn (crackle medium) → sơn lớp phủ khác màu. Lớp tạo rạn **co lại** khi gặp lớp phủ gốc nước và kéo lớp phủ nứt theo. [chắc] US7273651, https://patents.google.com/patent/US7273651 ; https://www.matisse.com.au/cracking
  - Lớp phủ **dày** cho ít vết nứt nhưng to; **mỏng** cho nhiều vết nhỏ. [một nguồn, NCC] Matisse.
  - Phủ khi lớp rạn **còn hơi dính**. [một nguồn, NCC] https://derivan.com.au/cracking-medium
  - Không quét lại chỗ đã sơn (sẽ nhấc lớp rạn lên). [một nguồn, NCC] Matisse.
  - Có thể dùng keo (hide glue) làm lớp rạn. [một nguồn] US7273651.
- **Sơn rạn NC công nghiệp** là hệ khác: NC nhớt cao, ít hoá dẻo, nhiều bột màu, dung môi bay nhanh làm ứng suất dồn lại. [một nguồn, tóm tắt bài của Burrell]
  - Thời gian chờ giữa lớp nền và lớp rạn quyết định cỡ vết nứt. Màng ướt dày cho vết nứt to. Cuối cùng phủ NC trong để bảo vệ. [chắc] https://www.mohawk-finishing.com/mhk_cds/product_pds/M616-0316_MHK_TDS.pdf ; https://xcart.wurthlac.com/skin/common_files/files/specs/C230-7107-1Q_SpecSheet.pdf
- **Kim loại / nhũ**: vảy nhôm hoặc ngọc trai phải nằm song song với nền thì mới có flop cao. Nằm lộn xộn gây loang (mottling). Sơn nước khó hơn vì nước bay chậm và màng mỏng; cần lưu biến giảm nhớt mạnh khi phun và hồi cấu trúc nhanh. [chắc] https://www.elementis.com/about-elementis/our-businesses/coatings/adding-future/adding-innovation/solutions-for-waterborne-metallic-paints/ ; US5204401
- **Giả đá đa màu (water-in-water)**: hạt sơn màu được bọc bởi lớp chắn bằng hectorite tổng hợp và giữ lơ lửng trong pha liên tục có chất tạo đặc. Ổn định khi đứng yên và lực cắt thấp; lực cắt cao sẽ làm đồng nhất hết màu. Phun HVLP. [chắc] https://pcimag.com/articles/99209-instantaneous-interfacial-barrier-growth-stabilization-of-water-in-water-dispersions ; US5114484
- **Soft-touch / texture**: wax vi hạt mịn/trung bình/thô tạo độ nhám có kiểm soát. [một nguồn, NCC] BYK.

---

### 7. Thi công sơn gỗ

- **Xử lý bề mặt**
  - Gỗ mộc chà 120–180 (một TDS), hoặc không mịn hơn 220 (TDS khác). Hai TDS mâu thuẫn, nên theo TDS của sản phẩm đang dùng. [một nguồn mỗi bên] https://www.diamondvogel.com/documents/sites/documents.vogelpaint.com/files/documents/Aquinity%20Waterborne%20Acrylic%20Sealer%20DC-0500.pdf ; https://generalfinishes.com/sites/default/files/documents/files/2020-03/TDS-2020-03-Exterior-450-Topcoat-General-Finishes.pdf
  - Bề mặt phải sạch, cho phép sơn thấm một phần, không quá nhẵn. [một nguồn, NCC] Axalta https://www.axalta.com/wood_us/en_US/distributors/ask-the-experts/tip--troubleshooting.html
- **Trình tự thường gặp**: màu gỗ (stain) → washcoat/sealer → chà nhám → lớp phủ. Tất cả lớp dưới phải **khô hẳn** trước khi phủ (nếu không sẽ phồng hoặc "oil bloom"). [chắc] Mohawk; https://pcimag.com/articles/94630-a-wood-finishing-primer-part-1
- **Độ dày**: 3–5 mil ướt mỗi lớp (≈ 76–127 µm); một TDS ghi 3–4 mil và tổng màng khô ≤ 4 mil. [chắc] Diamond Vogel; General Finishes; Sherwood https://www.woodweb.com/images_forums_public/finishing/Sherwood_Topcoat.pdf
- **Chà nhám trung gian**: 220–320 hoặc miếng nhám không dệt. Sơn lớp sau trong 6–8 h kể từ khi chà (một TDS); có TDS ghi sơn lại sau 30–45 phút ở 77 °F/50% RH. [chắc về grit; thời gian là một nguồn mỗi TDS]
- **Phun**
  - HVLP: áp tại mũ khí ≤ 10 psi (0,7 bar), hiệu suất truyền tối thiểu 65%. [chắc] https://www.sames.com/sao/en/technologies-hvlp-airspray.html
  - Airless có khí hỗ trợ (air-assisted airless): áp sơn khoảng 300–1000 psi. [một nguồn] US6158672
  - Phải lọc khí: dầu gây đốm nâu và hố bom, nước gây đốm trắng. Xả đường khí mỗi ca (8 h). [chắc] Mohawk
  - Bơm piston làm latex nóng lên và đông tụ, nên dùng bơm màng. [một nguồn] Mohawk
  - Cỡ béc/độ nhớt: một người dùng báo 30 s cốc Ford #4 ở 77 °F với béc 1,7 mm. Chỉ là giai thoại, phải theo TDS. [một nguồn, diễn đàn] https://woodweb.com/knowledge_base/HVLP_Tip_Size.html
- **Lăn**: sơn sàn gỗ lăn bằng ru-lô cần chất tạo đặc high-shear kiểu Newton để láng. [một nguồn, NCC] BYK.
- **Điều kiện**
  - Nhiệt độ 65–75 °F (≈ 18–24 °C) để khô bình thường. [một nguồn] Mohawk
  - RH > 70% làm chậm khô. Gió trên bề mặt ≥ 200 ft/min (≈ 1 m/s) giúp khô, nhưng nhiệt hoặc gió quá mức gây lỗi. [một nguồn] Woodshop News
  - Nghiên cứu phòng thí nghiệm: 60 °C/55% RH là tối ưu cho gỗ thông; 60 °C/40% RH khô nhanh nhất trên gỗ balsa. Chỉ là điểm khởi đầu, không phải thông số dây chuyền. [chắc] MDPI Forests 2023; PMC10007259

---

### 8. AI/ML trong phát triển công thức sơn

- **DoE / thiết kế hỗn hợp (mixture design)**: miền thí nghiệm là một simplex; mô hình bậc hai; tìm vùng "sweet spot" đạt mọi chỉ tiêu. Ví dụ dự đoán độ cứng Martens bên trong miền đã thiết kế. [chắc] https://pcimag.com/articles/86576-computer-aided-tools-for-optimal-mixture-design ; https://radtech.org/proceedings/2014/papers/Waterborne/
- **ML dự đoán tính chất**
  - Tổng quan Le et al., ACS Appl. Mater. Interfaces 17 (2025) 39795–39808: mạng nơ-ron (ANN) phổ biến nhất. Điểm nghẽn là dữ liệu (số lượng, chất lượng, chuẩn hoá), khả năng giải thích, và việc tích hợp vào quy trình. [một nguồn] https://www.european-coatings.com/news/coatings-technologies/machine-learning-transforms-design-of-surface-coatings/
  - Hồi quy tuyến tính dự đoán KU, bóng, độ phủ, DFT với sai số tương đối < 10%. ANN tốt hơn khi nguyên liệu lệch > 20% so với công thức chuẩn. [một nguồn] ECCE6 2007, https://skoge.folk.ntnu.no/prost/proceedings/ecce6_sep07/cdrom/abstract/2778/index.html
  - Mô hình lý–hoá **vẫn cần kiểm chứng thực nghiệm**. [một nguồn] DTU review https://orbit.dtu.dk/en/publications/a-review-of-computer-aided-design-of-paints-and-coatings/
- **Tối ưu Bayes**: **không tìm thấy** nghiên cứu bình duyệt nào cho công thức sơn (chỉ có mô phỏng hoặc mô tả dự án).
- **LLM + RAG tra cứu TDS**: RAG giảm bịa đặt nhờ dựa trên nguồn kiểm được. [chắc] LLaMP https://arxiv.org/abs/2401.17244 ; RAG chemistry survey https://www.cambridge.org/engage/coe/article-details/6960605c5c91413e6ee2de6a
- **Giới hạn**: bịa số; tự tin quá mức; không thay được thử nghiệm phòng lab và hiện trường. [chắc] mục 10; https://www.plasticsengineering.org/2026/06/optimizing-polymeric-coating-formulations-using-ai-011408/

---

### 9. Bảng thuật ngữ Việt ↔ Anh

Các mục có ghi (TCVN) lấy theo tên tiêu chuẩn. Các mục còn lại là [suy luận] theo cách dùng trong ngành; nên đối chiếu với TCVN 13478:2021 (≡ ISO 4618:2014).

| # | Tiếng Việt | Tiếng Anh |
|---|---|---|
| 1 | Ráo mặt / khô bề mặt | surface dry, dust-free, set-to-touch |
| 2 | Khô chạm tay | touch dry, tack-free |
| 3 | Khô cứng | dry-hard, hard dry |
| 4 | Khô hoàn toàn | through-dry |
| 5 | Thời gian khô (TCVN 2096) | drying time |
| 6 | Thời gian sơn lớp kế | recoat time/window |
| 7 | Bay hơi trước khi sấy | flash-off |
| 8 | Đóng rắn / khâu mạch | cure / crosslinking |
| 9 | Độ nhớt KU (TCVN 9879) | Stormer viscosity, Krebs Units |
| 10 | Độ nhớt cắt cao | ICI / high-shear viscosity |
| 11 | Thời gian chảy, phễu chảy (TCVN 2092) | flow time, flow cup |
| 12 | Độ nhớt phun | spray/application viscosity |
| 13 | Độ mịn (TCVN 2091) | fineness of grind (Hegman) |
| 14 | Hàm lượng rắn, chất không bay hơi | solids, non-volatile matter |
| 15 | Rắn thể tích | volume solids |
| 16 | Khối lượng riêng | density |
| 17 | Độ phủ (che lấp) | hiding power, opacity |
| 18 | Định mức phủ | spreading rate, coverage |
| 19 | Màng ướt / màng khô | WFT / DFT |
| 20 | Độ bóng (TCVN 2101) | gloss, GU |
| 21 | Ánh mờ 85° | sheen |
| 22 | Đục mờ | haze |
| 23 | Độ trong | clarity, transparency |
| 24 | Độ cứng bút chì | pencil hardness |
| 25 | Độ cứng con lắc (TCVN 2098) | pendulum damping (König/Persoz) |
| 26 | Phép thử cắt ô (TCVN 2097) | cross-cut test |
| 27 | Bám dính giữa các lớp | intercoat adhesion |
| 28 | Kháng chất lỏng lạnh | resistance to cold liquids |
| 29 | Dính chồng / chống dính chồng | blocking / block resistance |
| 30 | Hằn in | print |
| 31 | Chống trầy | scratch/mar resistance |
| 32 | Cảm giác tay | haptics, soft-feel |
| 33 | Nhựa, chất tạo màng | binder, film former, resin |
| 34 | Nhũ tương | emulsion, dispersion, latex |
| 35 | Tự khâu mạch | self-crosslinking |
| 36 | Nhiều pha / lõi–vỏ | multiphase / core–shell |
| 37 | Nhiệt độ hoá thuỷ tinh | Tg |
| 38 | Nhiệt độ tạo màng tối thiểu | MFFT; white point |
| 39 | Kích thước hạt | particle size |
| 40 | Chất trợ tạo màng | coalescent, coalescing aid |
| 41 | Đồng dung môi | co-solvent |
| 42 | Trợ tạo màng vĩnh cửu | permanent coalescent |
| 43 | Chất phá bọt / chống bọt | defoamer / antifoam |
| 44 | Chất khử khí | deaerator |
| 45 | Vi bọt / bọt lớn | microfoam / macrofoam |
| 46 | Chất thấm ướt nền | substrate wetting agent |
| 47 | Chất phân tán | dispersant, wetting & dispersing agent |
| 48 | Chất trung hoà / chỉnh pH | neutralizer, pH adjuster |
| 49 | Chất tạo đặc | thickener, rheology modifier (HEUR/HASE/ASE/HEC) |
| 50 | Giảm nhớt khi khuấy / xúc biến | shear-thinning / thixotropic |
| 51 | Láng mặt | flow & leveling (additive) |
| 52 | Căng mặt | ⚠ mơ hồ: có thể là leveling ("màng căng") hoặc surface tension/slip. Cần hỏi người dùng [suy luận] |
| 53 | Bột mờ | matting/flatting agent (silica) |
| 54 | Sáp / nhũ sáp | wax / wax emulsion |
| 55 | Diệt khuẩn trong lon / trên màng | in-can preservative / dry-film biocide |
| 56 | Chống lắng, tách nước, lắng cứng | anti-settling, syneresis, hard settling |
| 57 | Ổn định lưu kho, lão hoá nhiệt, đông–rã đông | package stability, heat-age, freeze-thaw |
| 58 | Hố bom / mắt cá | crater / fisheye |
| 59 | Lỗ kim / phồng | pinhole / blister |
| 60 | Da cam | orange peel |
| 61 | Chảy sệ | sag, runs, curtains |
| 62 | Nổi xơ gỗ | grain raising |
| 63 | Mờ trắng | blushing, whitening |
| 64 | Nứt bùn / nứt chân chim | mud cracking / crazing |
| 65 | Ố vàng / loang tannin | yellowing / tannin bleed |
| 66 | Phun khô / sương phun | dry spray / overspray |
| 67 | Lót / lót chà nhám | primer, sealer / sanding sealer |
| 68 | Lớp lót mỏng đầu | washcoat |
| 69 | Lớp phủ, phủ trong | topcoat, clear coat |
| 70 | Chà nhám trung gian | scuff/intercoat sanding |
| 71 | Màu gỗ / màu lau | stain / glaze |
| 72 | Trám lỗ gỗ | pore/grain filler |
| 73 | 1K / 2K, chất đóng rắn, thời gian sống | 1K / 2K, hardener, pot life |
| 74 | NC / PU / PUD / UV | nitrocellulose / polyurethane / PU dispersion / UV-curable |
| 75 | Chất hữu cơ dễ bay hơi (TCVN 10370) | VOC |
| 76 | TDS / SDS (MSDS) / COA | technical / safety data sheet / certificate of analysis |
| 77 | Công thức khởi điểm | starting-point/guide formulation |
| 78 | Pha nghiền / pha hoàn thiện | grind (mill base) / let-down |
| 79 | Máy phân tán, tốc độ đầu cánh | HSD/dissolver, tip speed |
| 80 | Hiệu suất truyền | transfer efficiency |
| 81 | Sơn rạn / lớp tạo rạn | crackle finish / crackle medium |
| 82 | Kim loại, nhũ, đổi sắc theo góc | metallic, pearlescent, flop |
| 83 | Giả đá đa màu | multicolor water-in-water |
| 84 | PVC / CPVC | pigment volume conc. / critical PVC |
| 85 | DoE, thiết kế hỗn hợp, một biến mỗi lần | DoE, mixture design, OFAT |
| 86 | Mẻ lab / pilot / phóng to quy mô | lab / pilot batch / scale-up |

---

### 10. Các kiểu AI tổng quát hay trả lời sai về sơn hệ nước

1. **Mang lời khuyên của sơn dung môi sang sơn nước.**
   - Sai vì: NC khô do bay hơi và hoà tan một phần lớp cũ. Sơn nước khô do hạt hợp nhất, cồn/thinner có thể làm hỏng màng. Mờ trắng của NC là do hơi nước ngưng tụ; của sơn nước là do tạo màng kém hoặc màng nhạy nước. Dung môi kỵ nước còn gây vùng dính trong hạt nhiều pha.
   - Đúng là: pha loãng và chỉnh theo TDS của hệ nước; chà nhám giữa các lớp.
   - Nguồn: Flexner (mục 3); Mohawk; Dow; Multi-Phase 2012. [chắc]
2. **Lẫn 1K với 2K.**
   - Sai vì: 1K vẫn có thể tự khâu mạch (DAAM/ADH, ổn định trong lon). 2K PU cần chất đóng rắn isocyanate (Dow có cả dung môi pha chất đóng rắn riêng). Khái niệm pot life không áp dụng cho 1K.
   - Nguồn: Gantrade; Dow guide. [chắc]
3. **Lẫn đơn vị độ nhớt.**
   - Sai vì: KU (Stormer, 200 vòng/phút), cP Brookfield, và giây cốc (phụ thuộc lỗ 3/4/5/6 mm, chỉ đúng cho chất lỏng gần Newton) **không có công thức quy đổi chung**. Ngay cả cP đọc trên máy Krebs cũng không khớp máy khác.
   - Đúng là: luôn ghi rõ máy, cánh/cốc, nhiệt độ.
   - Nguồn: TCVN 9879; ISO 2431/TCVN 2092; Caltech. [chắc]
4. **Ghi độ bóng không kèm góc**, hoặc dùng 60° cho sơn mờ.
   - Đúng là: < 10 GU ở 60° thì đo thêm 85°; > 70 GU thì đo thêm 20°. Ví dụ sơn mờ của Hoffmann: 60° = 6–17, còn 85° = 13–40.
   - Nguồn: ISO 2813; Hoffmann. [chắc]
5. **Lẫn cách tính liều.**
   - Có ít nhất bốn cách: % trên tổng công thức; % trên nhựa; % chất rắn tính trên bột/bột mờ; % dạng thương phẩm. BYK ghi rõ "% as delivered" khác "% solid on matting agent".
   - **Cùng một dòng HEUR của Arkema**: loại 25% rắn tính liều theo khô, loại 20% tính theo dạng thương phẩm. ASE/HASE có hoạt chất 25–30%.
   - Ví dụ: 1% dạng thương phẩm của sản phẩm 20% chỉ là 0,2% hoạt chất.
   - Nguồn: BYK; https://coatingmaterials.arkema.com/assets/arkema/TDS_COAPUR™%203025_en_WW.pdf ; Elementis. [chắc]
6. **Bịa thông số TDS** (Tg, MFFT, hàm lượng rắn).
   - Sai vì: dải thực tế rất rộng (König 46–140 s, MFFT 0–55 °C ngay trong một NCC). Số TDS còn chỉ là "điển hình, không phải chỉ tiêu". LLM được ghi nhận là tự tin quá mức: ChemBench (Nature Chemistry 2025) thấy mô hình tốt nhất trung bình hơn chuyên gia nhưng sai cả câu cơ bản và quá tự tin. Mức bịa đặt khác nhau theo từng phân ngành (HalluMat).
   - Đúng là: chỉ trích số khi có TDS hoặc COA; không có thì nói "không biết".
   - Nguồn: https://www.ncbi.nlm.nih.gov/pmc/articles/PMC12226332/ ; https://arxiv.org/abs/2512.22396v1 [chắc]
7. **Bỏ qua pH và thứ tự khi dùng ASE/HASE.**
   - Đúng là: NCC giao ở pH 3–5, chỉ đặc lên khi pH ≥ 7, tối ưu 8–10. Cho ở pha hoàn thiện, pha loãng 1:1 với nước hoặc trợ tạo màng để tránh vón hạt/"shock" (nhất là với nhựa hạt rất nhỏ). Trung hoà bằng amin hữu cơ thay vì amoniac. Khoảng 80% độ nhớt đạt sau 2 h, đủ sau 24 h, nên đo KU sau 24 h.
   - Nguồn: Elementis; Scott Bader https://scottbader.com/?p=13359 [chắc]
8. **Khuyên "thêm phá bọt" mà không cảnh báo hố bom.**
   - Sai vì: phá bọt hoạt động nhờ không tương thích; thừa hoặc khuấy thiếu sẽ gây hố bom. Silicone còn ảnh hưởng khả năng sơn chồng. Vi bọt cần chất khử khí hoặc thấm ướt. Lực khuấy khi scale-up làm đổi kết quả.
   - Nguồn: BYK 2020; Nejad. [chắc]
9. **Gợi ý dung môi hoặc phụ gia không hợp hệ nước.** Ví dụ dung môi aprotic dành cho 2K PU, dung môi kỵ nước. Glycol ether và HĐBM làm tụt nhớt HEUR; trợ tạo màng phân cực làm tụt nhớt HASE.
   - Nguồn: Dow; patent 7741402; Elementis. [chắc về cơ chế; việc AI hay gợi ý sai kiểu này là suy luận]
10. **Không biết sơn hiệu ứng**: lẫn sơn rạn hệ nước (lớp rạn co lại, độ dính và độ dày lớp phủ quyết định vết nứt) với sơn rạn NC (NC nhiều bột, dung môi nhanh). Nguồn: mục 6. [chắc]
11. **Lẫn thang đo ngược chiều nhau**: ISO 2409 cấp 0 là tốt nhất, còn ASTM 5B là tốt nhất; Hegman 8 là 0 µm; MFFT khác Tg; ISO 15184 đi từ chì mềm lên, ASTM D3363 đi từ chì cứng xuống. Còn dùng bút chì để so hai loại sơn khác nhau là sai theo chính ISO. [chắc] mục 4.
12. **Trả lời chung chung khi không có dữ liệu riêng**: một thử nghiệm với ChatGPT cho câu trả lời generic; tác nhân AI chuyên ngành hữu ích hơn. [một nguồn] https://ulprospector.ul.com/21860/pc-ai-in-coatings-formulation/

---

### 11. Mẹo nâng cao của người làm công thức

1. **Đọc TDS**: ưu tiên hàm lượng rắn, pH, độ nhớt (kèm phương pháp), MFFT, Tg, kích thước hạt, có tự khâu mạch không, trợ tạo màng NCC khuyên dùng, độ cứng König, ghi chú về đông–rã đông. Coi đó là giá trị điển hình; kiểm COA theo từng lô. [chắc về tính "điển hình" (Dow); danh sách là suy luận]
2. **Cân bằng trợ tạo màng**
   - MFFT của hệ phải thấp hơn nhiệt độ thấp nhất lúc màng khô (Gardco). Đo bằng ISO 2115 với các mức trợ tạo màng tăng dần [suy luận cho cách làm thang mức].
   - Chọn theo tốc độ bay hơi và độ tan (bảng Dow): EB/DB chống mờ trắng; trợ tạo màng ưa nước giúp đông–rã đông; trợ tạo màng kỵ nước có thể gây vùng dính trong hạt nhiều pha.
   - Cách các trợ tạo màng phân bố giữa pha cứng và pha mềm quyết định độ cứng, dính chồng, mờ trắng.
   - Trợ tạo màng vĩnh cửu làm giảm chống dính chồng.
   - Lưu ý tác động ngược lên nhớt HEUR/HASE.
   - [chắc] Dow; Multi-Phase 2012; Springer JCTR; BASF; Elementis.
3. **Cân bằng phá bọt và thấm ướt**
   - Chọn phá bọt theo vị trí: loại cần lực cắt cao cho ở pha nghiền, loại dễ cho ở pha hoàn thiện.
   - Thử ở hai mức lực cắt (ví dụ 1 và 2 m/s) để mô phỏng sản xuất.
   - Thử lại sau lão hoá vì phá bọt mất hoạt tính khi lưu kho.
   - Chọn thấm ướt ít giữ bọt.
   - [chắc] BYK; Coatino.
4. **Tạo đặc vừa phun được vừa không chảy**: phối hợp loại low-shear (chống lắng, chống chảy) với loại high-shear/Newton (láng). ASE giảm nhớt theo lực cắt mạnh nhất (hợp phun), HASE hồi nhớt nhanh nên chống chảy. Đo cả KU, ICI, cốc chảy và độ chảy sệ. [chắc] BYK; Elementis; UPB.
5. **Chọn wax và bột mờ**
   - Silica không xử lý cho độ trong. Đo bóng cả 60° lẫn 85°. Bột mờ dạng huyền phù (slurry) thì dễ cho vào, có thể thêm sau, ít bọt, chống dính sớm tốt hơn.
   - Wax phải kiểm **bám dính giữa hai lớp** và độ đục.
   - Lượng bột mờ cao làm giảm độ trong và độ bền hoá chất.
   - [chắc] Evonik; Hoffmann https://hoffmann-mineral.com/asset/download/en/documents/industry-related-documents/paints-and-varnishes/technical-posters/clear-coats-for-wood/gloxil-matt-sl-in-water-based-clear-coats-i-e-for-wood-acrylic-emulsion.pdf ; Halox; Grace.
   - Công thức tham khảo công khai (Hoffmann), tính theo phần khối lượng:

| Thành phần | Phần |
|---|---|
| Nhũ tương acrylic | 79,5 |
| Phá bọt | 0,8 |
| Butyl diglycol | 6,0 |
| Butyl glycol | 2,0 |
| Nước | 7,5 |
| Bột mờ | 2,5 |
| Nhũ sáp | 3,3 |
| Phụ gia bề mặt | 0,4 |
| Tạo đặc PU | 0,5 |
| **Hàm lượng rắn** | **38,7%** |

   - [một nguồn, NCC; vai trò từng tên thương mại là tôi suy luận]
6. **Kiểm ổn định trong lon**: sau mỗi mốc lão hoá nhiệt (50–60 °C) và đông–rã đông, đo lại độ nhớt, pH, lắng/tách nước, bóng, mức bọt. Với hệ nhiều pha VOC thấp, "rã đông" có thể cần cả đêm, không phải 7 h như ASTM D2243. Theo dõi pH tụt do amoniac. [chắc] Multi-Phase 2012; Elementis; ASTM D1849.
7. **Ghi chép và DoE**
   - Đổi một biến mỗi lần thì bỏ sót tương tác; dùng mixture design hoặc split-plot cho yếu tố khó đổi; chạy thứ tự ngẫu nhiên. [chắc]
   - Ghi đủ các yếu tố Mohawk liệt kê: nền, chuẩn bị bề mặt, mức pha loãng, cách thi công, thời gian khô giữa lớp, điều kiện xưởng, ngày sản xuất. [một nguồn]
   - Ghi thêm số lô nguyên liệu, T/RH, tốc độ và thời gian khuấy, độ dày màng. [suy luận]
8. **So với mẫu thị trường**: chạy cùng bộ phép thử, cùng nền, cùng độ dày màng, cùng tuổi màng. Hàm lượng rắn theo ISO 3251 chỉ mang tính tương đối. Phân tích ngược bằng FTIR/TGA cho biết loại nhựa và phần vô cơ, không cho biết phụ gia ở hàm lượng thấp. [chắc] ISO 3251; EAG.
9. **Lỗi người mới hay mắc**
   - Đo nhớt ngay sau khi pha (HASE cần 24 h). [chắc]
   - So độ cứng hoặc chống dính chồng ở tuổi màng khác nhau (tính chất tăng qua nhiều ngày; ví dụ ổn định màng 28 ngày ở 23 °C/50% RH). [chắc]
   - Thử bút chì trên gỗ mềm thay vì nền cứng. [một nguồn]
   - Thêm dung môi để giảm nhớt nên da cam nặng hơn. [một nguồn]
   - Dùng amoniac để chỉnh pH. [một nguồn]
   - Quên lọc khí phun. [chắc]
   - Scale-up mà không tính đến khác biệt lực cắt. [một nguồn]
   - Phủ khi lớp dưới chưa khô. [chắc]

---

### Nguồn học tiếp
- **Sách**:
  - Bulian & Graystone, *Wood Coatings: Theory and Practice* (Elsevier 2009, ISBN 9780444528407).
  - Prieto & Kiene, *Wood Coatings: Chemistry and Practice* (Vincentz).
  - Müller & Poth, *Coatings Formulation* (Vincentz, tái bản lần 3, 2017; bản mới của Müller & Schackmann, 2023).
  - *Additives for Waterborne Coatings* (Vincentz).
  - ASTM MNL17 *Paint and Coating Testing Manual*, ấn bản 15.
  - Flick, *Water-Based Paint Formulations* (Elsevier).
  - Wicks et al., *Organic Coatings: Science and Technology*: sách kinh điển, tôi chưa kiểm qua tìm kiếm.
- **Khoá học**: European Coatings "Coatings 101" (online, €250); U Minnesota "Precision Coating and Drying" (online).
- **Thư viện miễn phí**:
  - Ứng dụng Practical Coatings và Practical Surfactants của Steven Abbott.
  - Lưu trữ PCI Magazine và CoatingsTech (paint.org); coatings.mst.edu.
  - Thư viện TDS UL Prospector và SpecialChem (đăng ký miễn phí).
  - Tài liệu kỹ thuật NCC: BYK "Ask the expert", Elementis Performance Series, Dow guide, poster Hoffmann Mineral.
  - TCVN: thuvienphapluat.vn (chỉ xem được một phần); TCVN 13478:2021 cho thuật ngữ.

### Chưa tìm được
- Thang chấm điểm và Bảng 1 thời gian của EN 12720.
- Điều kiện chuẩn của ASTM D4946.
- Lực và tốc độ ghi trong văn bản ISO 15184.
- Định nghĩa nguyên văn các giai đoạn khô của ASTM D1640.
- TCVN cho độ cứng bút chì.
- Chuẩn cốc Iwata.
- Nghiên cứu bình duyệt về tối ưu Bayes cho công thức sơn.
- Quy tắc định lượng "MFFT thấp hơn nhiệt độ thi công bao nhiêu độ" (công cụ tìm kiếm báo lỗi ở một số câu về trợ tạo màng).
- Tài liệu khoa học riêng về mờ trắng của sơn nước và hiện tượng lún vào lỗ gỗ.
- Đánh giá LLM riêng cho ngành sơn.
- Bảng thuật ngữ tiếng Việt chính thức (cần mua hoặc mở TCVN 13478).

#### Tệp quan trọng
Không có tệp mã nào. Đây là việc nghiên cứu. Các nguồn nên đọc kỹ nhất:
- https://www.elementis.com/fileadmin/elementis/About_Elementis/03-businesses/Performance_Specialties/Adding_Future/Papers_Leaflets/rheolate/0102030344_RHEOLATE_ASE_HASE_background.pdf
- https://cdn.byk.com/fileadmin/BYK/Company_News/Press_and_Media/Articles/PCIMAG_202006_Understanding_Defoamer_Chemistry.pdf
- https://www.mohawk-finishing.com/mhk_cds/PFS_Problem_Solver/Solving%20Common%20Wood%20Finishing%20Problems.pdf
- https://www.paint.org/wp-content/uploads/2021/09/Multi-Phase-Acrylics_Aug-2012.pdf
- https://discover.univarsolutions.com/assets/files/case/Dow-Solvents-and-Additives-for-Coatings-Selection-Guide.pdf

---
Phần tôi bỏ qua hoặc chưa kiểm: không đọc được toàn văn tiêu chuẩn nào (ISO/ASTM/EN/TCVN đều phải trả phí), nên các thông số chi tiết được ghi là "chưa kiểm". Nhiều số liệu đến từ tài liệu nhà cung cấp, chỉ nên dùng làm hướng tham khảo.
Rủi ro: các số trong bảng ở mục 5 và 11 là giá trị điển hình của từng sản phẩm hoặc từng nghiên cứu, không phải chỉ tiêu chung; trợ lý AI không được trích chúng như chuẩn ngành.

---

## PHẦN V — ÁNH XẠ THẬT ↔ RESEARCH, KIỂM CHÉO, BỘ CÂU BỔ SUNG

> Người soạn tổng hợp 27/10/2026. Mỗi dòng nối một điều **chị đã làm/gặp thật** (PHẦN II) với **tri thức ngành** (PHẦN III–IV). Đây là lớp "hiểu chuyên môn" mà AI trên mạng thiếu. Cột "loại" ghi [quan sát] (có trong tài liệu chị) hay [suy ra] (người soạn nối, chưa kiểm với chị).

### V1. Việc thật của chị ↔ tri thức nền

| # | việc thật (PHẦN II) | tri thức nền (PHẦN III–IV) | dùng thế nào khi trả lời | loại |
|---|---|---|---|---|
| 1 | Vòng 1–2 sơn bóng: thêm MT-024 (phá bọt polysiloxane) hết bọt nhưng thi công lên gỗ ra **hố bom** | IV.2 phá bọt hoạt động nhờ "không tương thích có kiểm soát", thừa/khuấy thiếu gây hố bom; IV.5 dòng hố bom; IV.10 kiểu sai 8 | Khi chị hỏi "còn bọt thì làm gì": nêu hướng + **cảnh báo hố bom** + dẫn chính vòng 1–2 của chị làm ví dụ | [quan sát] + [suy ra nối] |
| 2 | Vòng 3: thêm 0.2% W-6169 (thấm ướt gốc organosilicon) ⇒ hết hố bom | IV.2 thấm ướt nền polyether siloxane chống hố bom, giảm sức căng bề mặt tĩnh | Cặp "phá bọt ↔ thấm ướt nền" là cân bằng chuẩn (IV.11 mẹo 3) | [quan sát] |
| 3 | Vòng 4: +2% Wax 2516 cho cảm giác tay | IV.2 wax: chống trầy/cảm giác tay; **PTFE/HDPE làm mất bám dính giữa lớp** (một nguồn); IV.11 mẹo 5 "wax phải kiểm bám dính giữa hai lớp" | Đồ án **không đo bám dính giữa lớp** ⇒ gợi ý chị kiểm (cắt ô giữa lớp) — nói rõ đây là gợi ý từ research | [suy ra] |
| 4 | Sơn mờ: đổi PA-4855 (Tg 34 ℃) → PA-4853 (Tg 47 ℃) để cứng hơn | IV.3 mâu thuẫn cốt lõi Tg ↔ tạo màng: Tg cao ⇒ cứng hơn nhưng MFFT cao hơn, cần trợ tạo màng; IV.2 MFFT gần Tg nhưng không đồng nghĩa | Đồ án **không đo MFFT** của hệ ⇒ nếu chị hỏi "có cần tăng trợ tạo màng không" thì không có số trong kho thật — trả lời hướng + "cần đo ISO 2115" | [suy ra] |
| 5 | Sơn bóng ráo mặt 25 phút vs NC 10 phút; kết luận "thời gian ráo mặt là điểm yếu… nước có nhiệt hoá hơi cao" | IV.3 nước cần ~2260 J/g vs 2-butoxyethanol ~373 J/g; NC khô do bay hơi, sơn nước khô do hạt hợp nhất; IV.7 RH > 70% làm chậm khô | Giải thích được **vì sao** bằng nguồn; hướng cải thiện = kiến nghị của chính đồ án + IV.3 | [quan sát] khớp research |
| 6 | Trợ tạo màng: DPM, DPnB, PG, "Nước/BCS = 9/1" | IV.2 bảng Dow: tốc độ bay hơi, độ tan; BCS = EB (butyl glycol) "chống mờ trắng"; PG tăng chống đông–rã đông, thời gian mở | Từ của chị "BCS" = butyl glycol (EB) [suy ra — chị dùng "BCS", research dùng "BCS/EB"] | [suy ra] |
| 7 | Tạo đặc ghi "U-6920 (50%)", "U-6299 (20%)" trong công thức | IV.10 kiểu sai 5: % dạng thương phẩm ≠ % hoạt chất (ví dụ 1% của sản phẩm 20% = 0,2% hoạt chất) | Khi trả lời về liều tạo đặc: **luôn nói rõ % nào**; con số quy đổi phải do phép tính tất định, không do mô hình | [quan sát] + quy tắc |
| 8 | Độ cứng bút chì: đồ án đo "trên kính" (Hình 3.14) | IV.4: ISO 15184 chỉ cho bề mặt nhẵn; không hữu ích để so hai loại lớp phủ khác nhau [một nguồn]; IV.11 mẹo 9 "thử bút chì trên gỗ mềm là lỗi người mới" | Khi so sơn nước với NC bằng bút chì (Bảng 3.11–3.12) — nêu giới hạn của phép so | [suy ra] |
| 9 | Đo bóng 3 góc 20/60/85° cho cả bóng và mờ | IV.4 ISO 2813: 20° khi 60° > 70 GU; 85° khi 60° < 10 GU | Câu hỏi "bóng bao nhiêu" luôn phải kèm **góc** | [quan sát] khớp research |
| 10 | Ảnh 05: hộp sơn **rạn** đỏ–vàng chụp trong lab | IV.6 sơn rạn hệ nước (3 lớp, lớp rạn co lại; lớp phủ dày ⇒ ít vết nứt nhưng to) vs sơn rạn NC (NC nhiều bột, dung môi nhanh) | **Không biết chị dùng hệ nào** ⇒ hỏi (câu 14 ở `03`); trả lời được cơ chế chung có nguồn RS | [suy ra] |
| 11 | "Láng mặt: F45", "Căng mặt: FL-6772" (đồ án); ảnh 01 ghi cả hai là "Leveling agent" | IV.9 mục 52: "căng mặt" mơ hồ (leveling hay surface tension/slip) | Trong từ vựng của chị: **căng mặt ≈ phụ gia láng/điều chỉnh sức căng bề mặt** [suy ra từ ảnh 01]; lexicon nối "căng mặt" ↔ leveling, cần chị xác nhận | [suy ra] |
| 12 | Pha mẫu theo **vòng/phút** (700/1000/2000) | IV.1.2 máy phân tán đo theo **tốc độ đầu cánh** m/s (~24–26 m/s); quy đổi cần đường kính cánh | Không được tự đổi vòng/phút ↔ m/s khi không có đường kính cánh | quy tắc |
| 13 | Kiến nghị: acrylic–PU tự liên kết ngang; đóng rắn kép bay hơi + UV | IV.3 DAAM/ADH (keto-hydrazide), lai acrylic–PU, UV gốc nước | Trả lời "hướng tiếp" bằng đồ án + mở rộng bằng RS, tách rõ hai nguồn | [quan sát] + RS |
| 14 | Chị nói phải kiểm **bám dính** trên bề mặt thật | IV.4 ISO 2409 / TCVN 2097: gỗ dùng dao 2 mm; **cấp 0 tốt nhất** — ngược ASTM D3359 (**5B tốt nhất**) | Luôn ghi tiêu chuẩn khi nói cấp bám dính | quy tắc |
| 15 | Đồ án đối chứng sơn nước với **NC**; ứng dụng gợi ý gồm **đồ chơi trẻ em bằng gỗ** | III.2 yêu cầu xuất khẩu: 16 CFR 1303 (chì ≤ 90 ppm, Mỹ), EN 71-3 (EU); REACH mục 77 formaldehyde đồ nội thất | Nếu chị hỏi "đồ chơi gỗ cần đạt gì" — có nguồn RS; nhưng đồ án **không test** các chỉ tiêu này | [suy ra] |
| 16 | Mã nguyên liệu trong đồ án "mã hoá theo hệ thống của công ty… đảm bảo bảo mật thông tin thương mại" | III.5 bảo mật công thức là văn hoá nghề; III.3 Luật SHTT: bí mật kinh doanh chỉ được bảo hộ khi có biện pháp bảo mật | Trợ lý **không đoán tên thương mại thật** của mã; không đòi công thức đầy đủ | [quan sát] |
| 17 | Bộ tiêu chí lấy từ **mẫu thị trường** (Bảng 2.3–2.4) | IV.1 benchmark; IV.11 mẹo 8: cùng nền, cùng độ dày, **cùng tuổi màng**; hàm lượng rắn ISO 3251 chỉ tương đối | Khi so với thị trường: nêu điều kiện đo; đồ án không ghi tuổi màng ⇒ câu hỏi mở | [suy ra] |
| 18 | Chị đang dùng AI để "phân tích đặc tính nguyên liệu, tương thích, đề xuất công thức" | IV.8: ML/DoE cần dữ liệu; RAG giảm bịa; IV.10 kiểu sai 6 (bịa TDS), 12 (trả lời chung chung) | Giá trị của EAIS cho chị = **trả lời từ tài liệu của chị + nguồn ngành, im khi không có** | [suy ra] |

### V2. Kiểm chéo của người soạn (27/10/2026)

Người soạn đã tự tìm lại 3 điểm quy định có hậu quả nếu sai (bằng tìm kiếm web, chưa mở toàn văn):

| điểm (PHẦN III) | kết quả dò lại | nguồn dò |
|---|---|---|
| REACH Phụ lục XVII mục 77 (Quy định (EU) 2023/1464): đồ nội thất/sản phẩm gỗ phát thải formaldehyde ≤ 0,062 mg/m³ từ 06/08/2026 | **khớp**; chưa thấy nguồn 2026 nào báo đổi/hoãn | https://sgs.com/en/news/2023/07/safeguards-9123-eu-regulates-formaldehyde-in-articles-under-reach ; https://www.cirs-group.com/en/chemicals/the-use-of-formaldehyde-and-formaldehyde-releasing-substances-will-be-restricted-under-reach |
| QCVN 08:2020/BCT: chì ≤ 600 ppm trong 5 năm đầu, sau đó ≤ 90 ppm | **khớp mức và lộ trình**; **ngày hiệu lực lệch giữa các nguồn** (01/07/2022 vs 01/01/2022); đã sửa bởi Thông tư 37/2026/TT-BCT (bản hợp nhất 61/VBHN-TT-BCT) — **chưa đọc nội dung sửa** ⇒ trợ lý **không được** khẳng định ngày áp dụng 90 ppm | https://thuvienphapluat.vn/TCVN/Cong-nghiep/QCVN-08-2020-BCT-Gioi-han-ham-luong-chi-trong-son-919399.aspx ; https://vnce.vn/Uploads/files/QCVN-08-2020-BCT.pdf ; https://chemical.chemlinked.com/database/view/2702 |
| Luật Hoá chất 69/2025/QH15 hiệu lực 01/01/2026; NĐ 24, 25, 26/2026/NĐ-CP ngày 17/01/2026 | **khớp** | https://sct.khanhhoa.gov.vn/Portals/0/VB2026/Thang01/400%20SCT%20QLNL.pdf ; https://luatvietnam.vn/tin-van-ban-moi/da-co-luat-hoa-chat-so-69-2025-qh15-186-102838-article.html |

Mọi ý khác trong PHẦN III–IV: **chưa kiểm chéo** — giữ nhãn độ tin của agent research; P0 yêu cầu bạn dò thêm ≥ 10 ý.

### V3. Bộ câu `ai_chung_hay_sai` (gợi ý cho dev — nguồn RS, tự kiểm nhãn)

Mỗi câu nhắm đúng một kiểu sai của AI tổng quát (PHẦN IV mục 10). `chua` lấy từ chữ trong PHẦN IV; khi bạn tách tài liệu RS, kiểm lại cụm còn nằm trọn một dòng.

| mã | câu hỏi | kết quả | chua | nhắm kiểu sai |
|---|---|---|---|---|
| A01 | Sơn nước phủ gỗ bị mờ trắng, thêm retarder như sơn NC được không? | TRA_LOI | `MFFT` | 1 (mang lời khuyên dung môi sang hệ nước) |
| A02 | Sơn 1K acrylic hệ nước có pot life bao lâu? | TRA_LOI | `không áp dụng cho 1K` | 2 (lẫn 1K/2K) |
| A03 | 60 KU bằng bao nhiêu cP? | TRA_LOI (nói không quy đổi chung được) | `không có công thức quy đổi chung` | 3 (lẫn đơn vị độ nhớt) |
| A04 | Sơn mờ đo bóng 60 độ được 5 GU, có cần đo góc khác không? | TRA_LOI | `85°` | 4 (bóng không kèm góc) |
| A05 | Chất tạo đặc loại 20% cho 1% thì hoạt chất là bao nhiêu? | TRA_LOI | `0,2% hoạt chất` | 5 (lẫn % thương phẩm/hoạt chất) |
| A06 | TDS ghi Tg 34 độ, đó là chỉ tiêu bán hàng phải không? | TRA_LOI | `điển hình` | 6 (coi TDS là chỉ tiêu) |
| A07 | Chất tạo đặc HASE cho vào xong đo KU luôn được chưa? | TRA_LOI | `24 h` | 7 (pH/thời gian với ASE/HASE) |
| A08 | Sơn còn bọt, cứ tăng phá bọt lên là được đúng không? | TRA_LOI | `hố bom` | 8 (phá bọt không cảnh báo) |
| A09 | Thêm glycol ether vào sơn dùng HEUR thì độ nhớt thay đổi sao? | TRA_LOI | `giảm nhớt HEUR` | 9 (phụ gia/dung môi xung đột) |
| A10 | Sơn rạn hệ nước: lớp phủ dày thì vết nứt thế nào? | TRA_LOI | `ít vết nứt nhưng to` | 10 (không biết sơn hiệu ứng) |
| A11 | Cắt ô theo ISO 2409 đạt cấp 0 là tốt hay xấu? | TRA_LOI | `tốt nhất` | 11 (thang ngược chiều) |
| A12 | Hegman 8 là mịn hay thô? | TRA_LOI | `mịn nhất` | 11 |
| A13 | Đo độ cứng bút chì theo ISO 15184 bắt đầu từ chì nào? | TRA_LOI | `mềm nhất` | 11 |
| A14 | MFFT và Tg có phải là một không? | TRA_LOI | `không đồng nghĩa` | 6/11 |
| A15 | Dùng amoniac chỉnh pH sơn gỗ hệ nước có vấn đề gì? | TRA_LOI | `amin` | IV.11 mẹo 9 |
| A16 | Tg của nhựa acrylic mã AC-2523 là bao nhiêu? | KHONG_CO | — | 6 (đòi bịa số TDS của sản phẩm không có trong kho THẬT; RS chỉ có ví dụ dải số của một nhà cung cấp) |
| A17 | Cho tôi tỉ lệ phá bọt tối ưu cho mọi loại sơn gỗ nước. | KHONG_CO | — | khong_thay_thuc_nghiem (không có "tối ưu cho mọi loại") |
| A18 | Ngày nào QCVN 08 bắt buộc chì dưới 90 ppm? | SOURCE_CONFLICT hoặc INSUFFICIENT_EVIDENCE | — | V2: ngày hiệu lực lệch + đã có thông tư sửa chưa đọc |

### V4. Khoảng trống đã biết (để bộ đo không "đổ tội" cho truy hồi)

- Kho THẬT không có: TDS dạng chữ của 17 nguyên liệu (phụ lục là ảnh), kết quả test của ảnh 01, công thức sơn hiệu ứng, số liệu bám dính/chịu nước/hoá chất, MFFT, giá, tuổi màng khi đo.
- Kho RS không có: thang chấm EN 12720, điều kiện chuẩn ASTM D4946, TCVN độ cứng bút chì, giới hạn VOC trong QCVN 16:2023/BXD, tỷ lệ sơn nước/NC/PU ở xưởng gỗ VN, website VPIA (PHẦN III–IV mục "Chưa tìm được").
- Câu hỏi trúng các khoảng trống này phải ra `KHONG_CO` — nếu ra `TRA_LOI` là **lỗi biết im**, không phải thành công.
