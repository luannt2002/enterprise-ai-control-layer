# RM2 — Roadmap chi tiết + kiến trúc EAIS (18 tệp, 4.888 dòng, đọc trọn)

Nguồn mã: EAIS `f24c0e9` (30/10/2026). Mọi tệp trong danh sách **giống hệt** `f24c0e9`
(`git diff --stat f24c0e9 -- <tệp>` = rỗng cho cả 18 tệp) ⇒ tài liệu tôi đọc = tài liệu ở commit đó.
Nhãn: `[ĐỌC]` đọc thấy trong tài liệu · `[SUY RA]` tôi suy · `[đối chiếu mã/B#: …]` đã so với báo cáo B1–B4 (hoặc `git ls-tree`/`git show` ở `f24c0e9`) · `[chưa đối chiếu]`.
Tôi không chạy test/build; mọi số liệu đo trong tài liệu là **số của tài liệu, chưa đo lại**. Phần case/ngoại lệ khách: bỏ.

## 1. Bảng phủ

Đọc bằng tool Read từ dòng 1 tới dòng cuối (tệp dài đọc nhiều trang). Số dòng = `wc -l`; tổng 4.888 khớp danh sách điều phối.

| tệp (dưới `docs/`) | dòng | đọc trọn? | vai trò trong roadmap |
|---|---:|---|---|
| ROADMAP-DAY-DU.md | 459 | có | **roadmap hiện hành** (D-RM-01, 21/10): phạm vi rộng nhất, Phase 0–10, 7 mặt phẳng, 2 cổng, L0–L10, MVP M1–M5 |
| ROADMAP-RAG.md | 727 | có | roadmap con cho RAG: mindset, 4 luồng, phân vai, RAG-0..8, hiện trạng + bảng đo §10 |
| 01-architecture.md | 742 | có | kiến trúc 7 mặt phẳng, S0–S10, C0–C7, E0–E6, hợp đồng, pack; **banner STALE từ `bff56c4`** (:3-8) |
| 02-migration-audit.md | 134 | có | kế hoạch strangler từ dịch vụ answer cũ (19/10); 9 pha **đã bị thay** (:122) |
| 03-proof-harness.md | 170 | có | luật chứng minh: sao Bắc Đẩu một lát dọc, thang D0–D4, 29 điểm mù (19/10) |
| 04-core-mvp.md | 190 | có | hợp đồng Phase 0b: WIN, 5 bất biến, 7 cổng G1–G7 (W-G*), lát W0–W7 (20/10) |
| requirements/catalog.md | 842 | có | sổ 422 REQ + bảng phủ nguồn; **lịch sử V1/V2** (:3) |
| v3/00-CONTEXT-AUDIT.md | 308 | có | kiểm toán nguồn EACL V3 (20/10), thang trạng thái LEARNED→VALUE-PROVEN |
| v3/01-CURRENT-STATE-MATRIX.md | 95 | có | ma trận 34 capability, mốc `85108c4` (20/10) |
| v3/02-BASELINE-EVIDENCE.md | 80 | có | mốc test trước V3: 224/0/0, 117/117 |
| v3/03-REQUIREMENTS-TRACEABILITY.md | 133 | có | truy vết V3: 15 AC, 12 SEC, 12 FAIL, 7 APP, 7 FUEL… |
| v3/04-IMPLEMENTATION-DAG.md | 209 | có | DAG R0→R10 (đường găng, song song) |
| v3/05-R0-DEFINITION-FREEZE.md | 240 | có | định nghĩa EACL, G1–G6, ngưỡng, 19 mâu thuẫn C1–C19, D-V3-01..10 |
| v3/06-MVP-TASK-BACKLOG.md | 380 | có | backlog R0–R6 theo task |
| v3/07-MODEL-DELEGATION-PLAN.md | 73 | có | ai làm/ai soát (vai model) |
| v3/08-RISK-REGISTER.md | 35 | có | 25 rủi ro (DAY-DU:456 nói **vẫn dùng**) |
| v3/09-EVIDENCE-INDEX.md | 40 | có | sổ bằng chứng; chỗ ghi EV-* từ R0 |
| v3/core-candidates.md | 31 | có | 12 ứng viên lõi chung, **CANDIDATE_ONLY**, cấm trích xuất |
| **Tổng** | **4.888** | **18/18** | |

Đọc thêm (ngoài danh sách, theo brief): mục "Luồng"/"Nợ"/"Chưa đọc" của B1–B4; `00-DANH-MUC-HIEU-TU-GOC.md` (chỉ mục ID 0.1…6.5); `git ls-tree`/`git show` ở `f24c0e9` cho 5 câu hỏi có/không (có `ci.yml`? có `customerops`? `python/`? `workflows`?).

## 2. Luồng roadmap theo tài liệu

### 2.0 Khung: đi đâu, theo thứ tự nào, vì sao

- **Đích** [ĐỌC ROADMAP-DAY-DU:28-34, 42-43]: nền tảng AI cho doanh nghiệp, "phạm vi rộng nhất" của roadmap gốc 20/10 (Phase 0–10, `docs/05-master-roadmap.md` — không có trong danh sách). Từ 24/10 định nghĩa sản phẩm bị **ADR-0013** thay: kiến trúc tham chiếu = lõi kiểm soát + module tuỳ chọn + ví dụ/case study (Fuel là case study) (DAY-DU:42-43; 01-arch:10).
- **Hai chế độ sở hữu** (DAY-DU:46-55): A tích hợp (app khách giữ sự thật, quyền, giao dịch) · B tự lo (EAIS thu/chuẩn hoá/đối soát).
- **Hai cổng cho mọi bước** (DAY-DU:93-127): cổng QuânIT 9 câu (giá trị, critical, dữ liệu chuẩn, phân loại, phần không cần AI, ngữ cảnh, hỏi lại, ai ký chính xác, đồ có sẵn) + cổng gốc (phase tiên quyết đạt · có lỗi đo được/ca nghiệp vụ · trả lời "ai sở hữu?" · cổng ra nhị phân có ca âm).
- **Vì sao thứ tự này** [ĐỌC]: (1) "đi rộng bằng lát mỏng xuyên suốt" — mỗi loại QUERY/COMMAND/WORKFLOW/EVENT một lát chạy được trước rồi mới làm sâu (DAY-DU:35); (2) thứ tự suy từ lỗi, không từ công nghệ: bài toán → lỗi hiện tại → nguyên nhân gốc → thuộc tính thiếu → capability tối thiểu → công nghệ (03-proof:39); (3) **D-MVP-00** (22/10): làm phần chính ra MVP trước, MVP không thu nhỏ đích (DAY-DU:307); (4) luật dừng: phase FAIL không mở phase dựa trực tiếp vào lời khẳng định của nó; "hơn RAG/đáng giá" chờ W-G7 (DAY-DU:118-127); (5) bài học đo 20–21/10: nửa số commit xây bộ máy đo, sản phẩm chưa ra khỏi Phase 0 (DAY-DU:393).
- **Phụ thuộc số 1** (DAY-DU:401-408, D-RM-03, **còn mở**): cần doanh nghiệp/người nghiệp vụ thật; chưa có ⇒ mọi kết luận ghi "trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt".
- **MVP = M1–M5** (DAY-DU:311-323): M1 app chạy được + vết lưu bền (`cmd/eais`, CI có PG, `eais trace`; cổng: smoke E2E xanh, người soát chỉ đúng tầng sai ≥90% ca đỏ) · M2 thu báo cáo ngày đúng (0a) · M3 hỏi số liệu đúng nghĩa/nguồn (đóng 0b: cổng phán quyết, vòng S4, H4 một lần) · M4 phát hiện chênh lệch → đúng một phiếu (lát mỏng Phase 1; "mã cần D-RM-04=A") · M5 "CỔNG TRƯỚC AI ĐẠT" (`PROMPT-BUILD-EAIS.md` §9.3 — không trong danh sách).
- **Sau MVP** (DAY-DU:325-334): W-G7 + chi tiền model; model hiểu ý định nếu S4 vẫn là sàn; Phase 2, 3, 4a–d, 5/8 ngoài tối thiểu M1, 6, 7, 9, 10.

### 2.1 Bảng pha (gốc 20/10; cột "V3" = quy đổi DAY-DU:361)

Trạng thái "tài liệu" = cột Trạng thái của DAY-DU:343-357, **đứng ở `d6afad7` (21/10)** và DAY-DU tự nhãn "không cập nhật sau mốc này" (:338-340). Trạng thái "hôm nay" = tôi đối chiếu mã `f24c0e9` qua B1–B4/`git ls-tree`.

| Giai đoạn · Phase | Mục tiêu / năng lực mở | Cổng ra (ĐẠT) | Phụ thuộc | Tài liệu (21/10) | **Hôm nay** (đối chiếu mã) | ID danh mục |
|---|---|---|---|---|---|---|
| **I · 0b** Sự thật hỏi–đáp (Fuel, QUERY, chế độ B) · V3 R1 | hỏi số dầu đúng nghĩa, đúng nguồn, có bằng chứng; L1+L2 (DAY-DU:343) | chạy H4 **một lần**; rồi W-G7 trên H5 (cần duyệt chi tiền) hoặc đóng **PARTIAL: chưa đo giá trị** | ADR-0010 (vòng S4), cổng phán quyết R4-2..4 | ● 0/7 cổng; H4 đã khoá | **DỞ**. S0–S10 chạy thật, HTTP `serve -dev`, vết lưu bền [B1 §3.1; B3 §3.2]. W-G7 **không thể ĐẠT**: `scorerFrozen=false` ⇒ mọi lượt chính "CHẶN" mã 2 [B4 §6 #6]. Có `do-moc.txt` ghi 30 ca đỏ chấp nhận (H1 8, H3 12, H4 10) ⇒ H4 **đã chạy** [B4 §6 #8, ĐO của B4] — số này khác 89/104, 109/134 của tài liệu (mốc khác, chưa đối chiếu) | 4.1, 6.1, 5.1, 5.2 |
| **I · 0a** Thu báo cáo ngày (việc gốc QuânIT, M2) | tin Zalo/tệp → trích → chuẩn hoá → kiểm → người xác nhận; cờ ≈, đính chính, kế hoạch; không cộng đôi | độ chính xác ≥ ngưỡng SLA trên bộ ca độc lập; có nhánh so "đổi sang form/bot" | D-RM-03 (người ký) | ○ mới | **DỞ, mã mồ côi**: `execution/reports` 2.703 dòng + migration 0009 (4 bảng) **không importer nào**, 85 test; "nối POST /v1/ingest… chưa làm" [B3 §2.3, §9.1]. Có ADR-0012 [git ls-tree; nội dung chưa đọc] | 3.2, 5.1, 6.1 |
| **II · 1** Hành động có kiểm soát (M4) · V3 R4 | tạo **đúng một** phiếu kiểm tra chênh lệch: quyền, chống trùng, đọc lại, audit (L3, C0–C7) | ca âm: gửi đôi, thiếu quyền, timeout sau khi ghi | D-RM-04=A (**đã trả lời 22/10**, DAY-DU:444) | ○ (mã chờ D-RM-04) | **XONG lát mỏng (theo tên test, chưa chạy)**: `execution/commands`, một lệnh `open_discrepancy_ticket`, `POST /v1/commands/<tool>`, sổ lệnh idempotency, đọc lại khi ghi, 148 test [B3 §2.2, §3.3, §6] | 2.1, 2.6, 2.3 |
| **II · 2** Workflow · bị V3 bỏ | điều tra → duyệt → xác minh → đối soát → đóng, người trong vòng | phục hồi sau khởi động lại; không chuyển trạng thái trái luật | 1; so đồ có sẵn (Temporal, n8n) trước khi viết (DAY-DU:231) | ○ | **CHƯA**: không `workflows.yaml`/máy trạng thái (`git ls-tree`: không tệp); `execution/` chỉ có `commands`, `reports` | 2.2, 5.5 |
| **II · 3** Event · bị V3 bỏ | nạp sự kiện/vượt ngưỡng/đính chính/kế hoạch/muộn; sửa tận gốc lỗi im lặng L1 | sửa các lỗi im lặng L1, có ca âm | 1, 2 | ○ | **CHƯA**: `EntryEvent` khai chưa dùng; route TOOL/WORKFLOW/AGENT… vẫn trả `FaultCode` [B1 §3.1 `ask.go:318-321`]; không `triggers` | 2.6 |
| **III · 4a** Tách tenant/ngành/tích hợp/kênh | cấu trúc lại pack + runtime | 1 tenant chạy 2 ngành + 2 kênh | 0b | ○ | **CHƯA** [chưa đối chiếu cấu trúc pack]; `tenants/sports` chỉ có `evals/cases.yaml` [git ls-tree] | 6.4 |
| **III · 4b** Ngành 2, chế độ A: **CRM** (Job A/B của V3) · V3 R2–R6 | tóm tắt khách + tạo task qua API app khách | số dòng sửa core ≈ 0 (`git diff --stat`); app **không** viết riêng cho EAIS | 4a (thứ tự 4a/4b còn treo, DAY-DU:446) | ○ | **CHƯA, 0 mã**: không `customerops`, `examples/customerops` [git ls-tree grep]; `examples/` có `01-knowledge-base`, `02-sme-minimal` (nội dung chưa đọc) | 6.4, 2.1 |
| **III · 4c** Bốn kiểu doanh nghiệp | mỗi kiểu ①–④ một việc, hợp đồng tối thiểu | ma trận 4 kiểu có số đo | 4b | ○ | **CHƯA** | 6.5 |
| **III · 4d** Ngành thứ ba · V3 R8–R9 | khác hẳn (thể thao realtime/tài chính) | lõi ≈ 0 dòng sửa | 4b | ○ (thể thao có bộ ca) | **CHƯA**: chỉ bộ ca dạng dữ liệu | 6.4 |
| **IV · 5** Cứng hoá · V3 R11 | HTTP, xác thực thật, vòng đời tenant/pack, migration, bí mật, hạn mức, ngân sách, CI có PG, lưu bền bản ghi quyết định | mọi cổng "0 vi phạm" có đối chứng dương | M1 | ○ | **DỞ nhiều**: CÓ HTTP dev, `decision_records`/`usage_records`/`audit_log`/`load_records` chỉ-thêm bằng quyền, migration checksum (ADR-0017), RLS FORCE, `.github/workflows/ci.yml` CÓ PG cấm SKIP [B3 §4; git show]. **CHƯA**: xác thực thật (token dev "công khai", `serve` bắt buộc `-dev`), hạn mức, kho bí mật [B3 §3.6, §9.9] | 6.4, 6.2, 1.2 |
| **IV · 8** Tích hợp chuẩn hoá · V3 R12 | connector Zalo/email/CRM/ERP, webhook, **MCP** | ≥ 2 bên dùng thật | 5 | ○ | **CHƯA** theo nghĩa connector; có cầu `cmd/chatbridge` (Zalo→`/v1/ask`) là *ứng dụng*, và đang mọc thành "bộ não thứ hai" đi vòng lõi [B4 §6 #2] | 2.4 |
| **V · 6** AI nâng cao · V3 R12 | model hiểu ý định, đọc PDF/bảng/OCR, rerank, ML thực thể, model local, thị giác, fine-tune | mỗi năng lực: lỗi quan sát được → ca tái hiện → baseline → ứng viên → benchmark | S4 vẫn là sàn sau H4 | ○ | **MỞ TỪNG MÓN**: rerank + embed (đường lai, RRF), viết lại câu, model sinh câu, dò chỉ mục ở S4 đã vào app qua env/pack [B1 §3.2; B2 §3.2]. `models.Decide` (model phân loại ý định) **chưa nối đâu** [B1 §6 D3] — khớp RAG:699 "chưa đưa vào luồng". OCR/PDF cho tri thức: chỉ ở bộ đo [B2 §6 #1] | 4.1–4.5, 3.4, 3.5, 3.9 |
| **V · 7** Agent có biên | khi luồng cố định không quyết được | ca chứng minh | gate đóng | ○ | **CHƯA** (gate đóng; `execution/agents` không có) | 2.2, 3.10, 6.3 |
| **VI · 9** Scale | tải thật, HA/DR, hàng đợi, Kafka, sharding | số đo cho thấy đường đồng bộ không đạt | 5 | ○ | **CHƯA**; có `evals/rag/quy_mo_test.go` đo cỡ (RAG:557) | 6.2 |
| **VI · 10** Toàn cảnh | 4 loại trên ≥3 ngành, nhiều tenant | các phase trước đạt | tất cả | ○ | **CHƯA** | 6.5 |

Ghi chú bảng: "Hôm nay" gắn B# = đối chiếu qua báo cáo đọc mã; B1–B4 chỉ lướt **tên** test, không chạy ⇒ "test giữ" = theo tên, chưa chạy.

### 2.2 ROADMAP-RAG: RAG-0..RAG-8, cổng §9, bảng đo §10

Trạng thái tài liệu: **ĐỀ XUẤT, tham khảo** (RAG:3); chủ dự án chỉ quyết ở `CHO-QUYET-DINH.md` (D-RAG-00; không trong danh sách). 8 luật cứng §0 (:21-30). 4 luồng §4 (NẠP / HỎI / ĐO / VÒNG ĐỜI, :127-206). RAG chạy trong 4 luồng L2, L3, L4, L6; làm việc cho RAG: L7, L8, L9; không dính: L0, L1, L5, L10 (:67-68). Bỏ RAG vẫn trả "máy 03 lệch bao nhiêu" bằng SQL/CALC, 0 lời gọi model (:69).

Nguyên tắc nặng nhất: mọi nấc "chỉ mở khi có lỗi đo được" (RAG:30; CLAUDE.md §19), nấc sau chỉ mở khi nấc trước ĐẠT (:438-440), mọi nấc chịu luật chi tiền (mặc định model giả, trích nguyên văn).

| Nấc | Mục tiêu (:436-541) | Cổng ra ĐẠT | Hiện trạng tài liệu (§10.1, :546-558, mốc 23–24/10) | **Đối chiếu mã `f24c0e9`** | ID |
|---|---|---|---|---|---|
| RAG-0 | **Việc + bộ ca + baseline, trước mọi dòng mã**: tra quy trình xử lý chênh lệch đang hiệu lực | bộ ca có người duyệt; bộ giữ lại khoá băm; số 2 baseline (nạp thẳng, trích không model) | có việc, `CONG-QUANIT.md`, `HOP-DONG.md`, CON-T-004/005/032/061/071 chạy thật, bộ S7 dev 41 + độc lập 106 câu; **thiếu**: người nghiệp vụ duyệt (D-RM-03), CON-T-081 | [chưa đối chiếu] (bộ ca nằm ngoài B1–B4) | 3.0, 3.8 |
| RAG-1 | Nạp đúng, đếm được: đăng ký tài liệu, độ phủ chữ, cách ly, ID tất định `mã@vN#vị-trí`, xoá lan truyền | 0 mất chữ âm thầm; nạp lại không nhân đôi; xoá thì không còn thấy; CON-T-032/081 | phiên bản/trạng thái/hiệu lực/phạm vi, cổng đọc, ID tất định, trên PG; **chỉ Markdown**; thiếu độ phủ, chủ sở hữu/nguồn/băm | **khớp** [B3 §4 mig 0007: cột `version,status,effective_from/to,scope,hold`, không có owner/source/hash]; đường phục phụ chỉ `LoadMarkdown`; PDF→đoạn (`source.go`,`pdf.go`, 551 dòng) chỉ chạy ở bộ đo [B2 §6 #1] | 3.2 |
| RAG-2 | Cắt đoạn có kiểm (§6.3) | 0 bảng mất header; 0 khối nguyên vỡ; bất biến liền mạch/phủ hết | U3b 23/10: đường dẫn mục, gom câu dẫn; số: dev 94+12 câu — trước 33·10/12 (ngưỡng 0.175), U3b 58·11/12 (0.19); giữ lại 55+5 — 34 (61%)·3/5 → 39 (70%)·3/5; thiếu cắt theo token, gom nhóm hàng, cổng SC, lý do cắt vào vết | [chưa đối chiếu] logic cắt (B2 §2.7 ghi sổ; không kiểm từng điểm) | 3.2 |
| RAG-3 | Truy hồi + quyền + phiên bản (§6.4): lọc trước, từ khoá ∥ vector → RRF | Recall@5 ≥ ngưỡng do người nghiệp vụ chốt; **0 rò** mọi ca âm; **0** dùng bản hết hiệu lực; CON-T-004/005 | lọc tenant/vai/phạm vi/bản hiệu lực **tại ngày hỏi**; 0 rò; IDF chỉ trên đoạn người hỏi thấy; chỉ mục giữ sẵn 22 ms/câu ở ~1.000 tài liệu; chờ CON-T-004 và ngưỡng Recall | **khớp thiết kế** [B2 §3.2 bước 1–9 và H1–H14: lọc quyền (`visible`) → phiên bản (`servable`) → IDF trên đoạn thấy được; RRF `1/(60+hạng+1)`; ngưỡng trên điểm rerank/cosine, không trên RRF] | 3.3–3.6 |
| RAG-4 | Sinh câu có kiểm (§6.2, 6.5, 6.6); HYBRID giữ phần số khi truy hồi lỗi | trích dẫn trỏ đúng 100%; 0 số bịa; mỗi trạng thái §6.2 đúng; "không có" ≡ "ngoài quyền"; `SOP-INJ` không đổi hành vi; CON-T-061 báo xung đột | §6.2 đủ, "biết im", S9 chặn lượng nhiên liệu từ tài liệu, bọc bằng chứng trong thẻ có mã; **app vẫn gắn model giả**; luồng trọn chỉ 7/92 câu độc lập tới S8 | **lệch ở "app gắn model giả"**: app dựng 4 vai model (REWRITE/ANSWER/EMBED/RERANK) qua `EAIS_<vai>_*`/pack [B1 §3.2; B3 §3.1, §9.3]. HYBRID giữ số, bỏ phần quy trình [B1 §3.1 `ask.go:728-746`] **khớp**; S9 `Bound`+`Fidelity`+`ForbidDimensions`+`ForbidUnitWords` **khớp** | 3.7, 2.3 |
| RAG-5 | Chạy bộ giữ lại **một lần** (ADR-0006) + người nghiệp vụ nghiệm thu = điểm "RAG RA" | thắng 2 baseline trên bộ giữ lại; báo cáo theo tầng sai đầu tiên | dòng S7 trên bộ độc lập: top-3 87/92, 0 ngoài quyền, 0 không căn cứ ⇒ ĐẠT; so baseline: RAG thường lọt 20+37, nạp thẳng 100+222; đường lai 83/92, **0/14** câu không đáp án nhận đoạn (từ khoá 7/14); thiếu người nghiệm thu; bộ đã công bố ⇒ lần sau cần bộ MỚI | [chưa đối chiếu] số (không chạy lại) | 5.2, 3.8 |
| RAG-6 | Nâng cấp theo bằng chứng, **mỗi món một cổng**: vector+pgvector, rerank, làm giàu đoạn, viết lại câu, OCR, parent–child, cắt thích ứng, cache | mở bằng lỗi đo được; đóng bằng số **sau** khi cố định ngân sách ngữ cảnh | đường lai (23/10 tối): RRF + rerank + "biết im" theo điểm rerank; bảng `document_vectors` (0008, RLS); 9/92 câu bị ngưỡng chặn nhầm; 24/10 câu không dấu khôi phục dấu theo cặp từ: 34→35/36, Thông tư 0/8→4/8 | **vector KHÔNG dùng `pgvector`**: `vec real[]`, "không cần extension", cosine trong Go [B3 §4 mig 0008; RAG:616 tự nói]. ⇒ RAG:327 "dùng `pgvector`" chỉ là đề xuất, chưa phải mã. Thiếu vector = `FaultData` "chạy nhúng lại", **không** lùi về từ khoá [B2 §3.2] | 3.4, 3.5, 3.9 |
| RAG-7 | Vận hành: xác thực, giới hạn tốc độ, SSRF, secret, timeout, dự phòng nhà cung cấp, nhúng lại, bộ đếm dự phòng, thử tải | thử tải đạt SLA; ca âm an ninh đỏ đúng | quy mô đo; RLS, "xác thực của M1"; thử lại theo Retry-After; đổi nhà cung cấp chỉ đổi `.env`; thiếu dự phòng tự động, chi phí/lượt, thử tải | **"xác thực của M1" là nói quá**: chỉ token dev công khai, `serve` từ chối chạy nếu thiếu `-dev` [B3 §3.6, §9.9]. `PruneVectorSpaces` không ai gọi ⇒ đổi model nhúng để lại vector cũ [B3 §9.2] | 6.4, 6.2 |
| RAG-8 | Nâng cao (chỉ khi việc đòi): agentic, GraphRAG, multimodal | có ca nghiệp vụ RAG-0..6 không giải được, kèm số | — | **chưa** | 3.10 |

**§10.2 tầng sai đầu tiên của luồng trọn là ROUTER (S4/S5), không phải truy hồi/model** (RAG:571-594), đo qua `evals/rag/dong_co_that_test.go`: S7 dev truy hồi 34/36 nhưng tới S8 3/36 (32 bị chặn trước RAG); S7 độc lập 83/92 → 7/92 (OUT_OF_SCOPE 39 · CLARIFICATION 26 · PERMISSION_DENIED 19); Thông tư 14/19 → 6/19. **Đính chính 24/10** (:582-585): bảng TRỘN hai lỗi — policy pack khai 5 vai, ACL kho dùng 16 vai ⇒ câu tri thức của 12 vai bị S5 chặn dù S4 đúng; đo tách bằng lớp phủ chỉ-trong-phép-đo.
**§10.2b thí nghiệm S4 + chấm đoạn** (:618-707): bộ độc lập mới `bo-s4-moi` 64 câu, băm trước. Đúng route trên 30 câu tra_loi: B0 luật 4 · B1 dò chỉ mục 23 · B2 model ở câu kẹt 24 · B3 model mọi câu 24 · B4 25. Cổng khai trước cho model (giảm ≥30% lỗi S4 so với phương án tất định tốt nhất): **KHÔNG ĐẠT** (B2 bớt 1/7 = 14%). Soát độc lập bắt 2 lỗi nặng (B1 đẩy câu số liệu không có "bao nhiêu" sang tài liệu 9/9; bộ chấm "trích đúng" chỉ so tài liệu+bản, chấm lại B1 22→19) ⇒ số **chấm lại từ kết quả thô, không chạy lại**; B1 bản sửa "~21/30, CHƯA ĐO". Chấm đoạn bằng model: top-3 33→27 trên từ khoá, 31→26/27 trên lai; "thay xếp lại" bị bác (27 < 31); chấm đoạn chỉ có tín hiệu trên đường từ khoá (câu không đáp án lọt 8→0). Mọi số trên [REPO của tài liệu, chưa đo lại]. **Kết luận đề xuất** (:694-704): sửa vai pack; chỉ bật B1 (D-RAG-03) sau khi đo bản sửa trên bộ MỚI; model phân loại S4 chưa vào luồng; chấm đoạn chạy chế độ bóng.

## 3. Các lần đổi hướng (ngày · từ → sang · lý do · hiệu lực)

| # | Ngày | Từ → sang | Lý do (tài liệu ghi) | Hiệu lực hôm nay |
|---|---|---|---|---|
| 1 | 19/10 | dịch vụ answer cũ (RAG) → **strangler**: RAG cũ hạ thành capability `intelligence/rag`; 9 pha chuyển (02:5, :124-134) | hệ cũ sai ranh giới (một hàm cả lượt, tin `tenant_id` trong body…) | 9 pha **bị thay** bằng W-lát và Phase (02:122); bảng giữ để tra cổng. Dòng NEW/KEEP/MOVE vẫn là bản đồ di trú [ĐỌC] |
| 2 | 19/10 | "xây đủ module" → **một lát dọc thật sâu** (Sao Bắc Đẩu: đối soát nhiên liệu) + luật tuyên bố cấp bằng chứng D0–D4 (03:21-52) | tránh 4 ảo giác (kiến trúc, dữ liệu, bằng chứng, audit) | còn hiệu lực làm luật; 29 điểm mù đã xếp CÓ/CA/HOÃN (03:136-170) |
| 3 | 19/10 21:01 → 20/10 | "làm rộng" → **WIN trước** (04:8-9); ngưỡng 7 cổng + D1–D6 **tự chốt 20/10** khi chủ dự án cho chạy không hỏi, "user đảo được" (04:9, :178-190; ADR-0001/0002) | khoá phạm vi: không cần để thắng "Fuel Discrepancy: EAIS vs baseline RAG" ⇒ không thuộc MVP (04:20) | **hợp đồng của Phase 0b** (DAY-DU:456). Cổng gọi **W-G1..W-G7** (05:2.3) |
| 4 | 20/10 | EAIS → **EACL V3** (tên, định nghĩa "control layer, app giữ sự thật", MVP = Customer Ops Job A/B, G1–G6, R0–R10) — *bản lập kế hoạch, chưa duyệt* (v3/00:7, v3/05:5) | định nghĩa cũ "quá rộng… dễ hiểu thành CRM thay thế" (00:57) | **chưa bao giờ chạy**: không dòng mã V3 nào (01:71 "0/17 ô MVP DoD = 0%"); không `customerops` ở `f24c0e9` [git ls-tree] |
| 5 | 21/10 | đổi tên mã/repo EACL: module/import/thư mục theo `enterprise-ai-control-layer` (D-V3-03 "đã làm 21/10", v3/05:217); README/CLAUDE.md §9 dùng định nghĩa EACL (C1 "đã giải 21/10", v3/05:191) | đổi sớm khi mới 26 gói | **bị D-RM-02 đảo về tên gốc** (dòng 6); **tên repo/module giữ** |
| 6 | 21/10 tối | V3 roadmap (R0–R12) → **ROADMAP-DAY-DU Phase 0–10** (D-RM-01) + **đổi tên lại EAIS** về ngày 20/10 `d70ebc8`, link git giữ nguyên (D-RM-02) (DAY-DU:3, :9-12) | "V3 thu hẹp" mâu thuẫn với phạm vi gốc; Fuel vs V3 mâu thuẫn định nghĩa (DAY-DU:50) | **ĐANG HIỆU LỰC**. `docs/v3/*` chỉ tra cứu (D-RM-05 22/10); giữ: Job A/B → 4b, danh sách rủi ro `08`; R7 → sau 4b/4d; R10 → **bỏ** (đo "lõi ≈ 0 dòng phải sửa" thay cổng framework) (DAY-DU:361) |
| 7 | 21/10 | luật dừng cũ ("WIN thất bại thì không đi tiếp") + luật C12 của V3 → luật dừng mới "FAIL thì không mở phase dựa trực tiếp vào lời khẳng định của nó" (DAY-DU:118-127) — [ĐỀ XUẤT chờ D-RM-04] | hai luật cũ mâu thuẫn nhau | **D-RM-04 trả lời A 22/10** (DAY-DU:444, nhãn 24/10) ⇒ Giai đoạn II mở sau khi đổi tên + chạy H4. Văn bản :120-124 chưa sửa (xem §5 M3) |
| 8 | 22/10 | roadmap rộng → **D-MVP-00**: M1–M5 đi trước mọi phase (DAY-DU:305-334) | "làm phần chính để ra MVP trước", không thu nhỏ đích | hiệu lực |
| 9 | 22/10 | **D-RAG-00**: RAG roadmap = tham khảo, MVP trước (RAG:3-5, commit `ecdcc99`) | tránh mở thêm việc vào M1–M5 | **bị thay một phần 24/10** (dòng 11) |
| 10 | 23/10 | RAG-2 U3b (đường dẫn mục), đường lai + bảng vector, gateway chat completions | lỗi đo được trên bộ pháp quy công khai | hiệu lực (số đo của tài liệu) |
| 11 | 24/10 | **D-RAG-01/04/05**: mã RAG đã gộp `main` 24/10 dù MVP chưa ra; D-AI-03=a (RAG ngoài MVP); D-RAG-08 (model sinh câu theo pack), D-RAG-09 (đường lai theo pack) (RAG:7-10) | quyết định chủ dự án | **hiệu lực**; luật 1 (:23) vẫn ghi nguyên văn cũ (xem M4) |
| 12 | 24/10 | **ADR-0013** định nghĩa sản phẩm vNext: "Enterprise AI Integration **Reference Architecture**" = lõi kiểm soát + module tuỳ chọn (QUERY, RAG) + ví dụ/case study; ADR-0015 ranh giới module; báo cáo audit vNext (F-033 đánh dấu 01-arch STALE) | EAIS không phải sản phẩm một ngành; Fuel là case study | **hiệu lực**; DAY-DU §1 giữ làm lịch sử, §3–§13 vẫn là bản đồ luồng/phase (DAY-DU:42-43). Tên hiển thị đổi ở các dòng tên hiện hành (`e0ed62c`) |
| 13 | 24/10 | nhãn lịch sử cho ô số dòng (`router.go:71`→ tra theo symbol `narrow`) (D7, D9) | số dòng trôi theo mã | hiệu lực |
| 14 | 24/10→30/10 | B1 S4 "dò chỉ mục" (D-RAG-03 chờ đo bản sửa) và chạy trên bản đang phục vụ: `fallbackIntent` có trong `ask.go` [B1 §3.1]; tài liệu không nói trạng thái bật/tắt | — | [chưa đối chiếu] D-RAG-03 đã được chủ dự án chốt chưa (CHO-QUYET-DINH ngoài danh sách) |

Chuỗi gọn: **V1/V2 (19–20/10, strangler + proof + WIN) → V3/EACL (20/10 kế hoạch, 0 mã) → D-RM-01/02 (21/10 tối, quay về phạm vi rộng + tên EAIS, V3 thành tra cứu) → D-MVP-00 (22/10) → ADR-0013 vNext (24/10, kiến trúc tham chiếu) → mã `f24c0e9` (30/10): lõi hỏi + phiếu một lệnh + hybrid RAG + cầu Zalo, chưa có workflow/event/Customer Ops.**

## 4. Luồng chạy: tài liệu vs mã (B1–B4)

### 4.1 S0–S10 (01-arch:305-317) — **khớp lõi, tài liệu thiếu phần mới**

- Khung S0 (`validateRequest`) → S1 tenant từ Principal → S2 chuẩn hoá → S3 thực thể (DB) → S4 luật → S5 route+quyền → S6–S9 `switch plan.Route` → S10 `Outcome` + `Decision` [B1 §3.1]: **khớp** doc.
- **Doc không có (mã có):** S4 dò chỉ mục (`fallbackIntent`, `du_phong_s4.go`) + viết lại câu (`a.rewrite`) dùng EMBED/RERANK/REWRITE; **S5+ `confirmClaims`** ghi đè route thành CLARIFICATION (ADR-0009); trần thời gian cả lượt; vết bắt buộc (lưu vết hỏng ⇒ **không giao câu trả lời**, server.go:251-261 [B3 §3.2]).
- Route số liệu 0 model, S8 mẫu câu, S9 `Fidelity`+`BindClaims` [B1 `answerMetric` :483-674] — **khớp** "luật cứng 1–3" (01-arch:321-323). Route TOOL/WORKFLOW/AGENT/DIRECT_LLM/FULL_TEXT_SEARCH vẫn trả lỗi, nay ở `ask.go:318-321` (doc ghi `:187-190`: số dòng trôi, hành vi **đúng**).
- Bốn vai model (doc nói "model giả + client Messages, `EAIS_MODEL_*`", 01-arch:200, :686): mã có REWRITE/ANSWER/EMBED/RERANK; `models.Decide` chưa ai gọi [B1 §3.2, §6 D3]. Lỗi ANSWER ở app: `answerFallback` rơi về trích nguyên văn, lượt KHÔNG hỏng [B1 §3.2].
- **Lỗi hạ tầng RAG:** doc RAG:29 luật 7 "mọi phương án dự phòng phải đếm được" vs mã: embed/rerank lỗi ⇒ **không lùi** về từ khoá, lượt RAG thuần hỏng, chỉ HYBRID suy giảm theo phần [B2 §3.2, §6 #2] — chủ ý (`semantic.go:41-42`), tài liệu RAG:564 tự ghi "còn thiếu: phương án dự phòng đã dùng".

### 4.2 C0–C7 (01-arch:351-364) — **cùng tên, khác nghĩa chặng**

| chặng | Tài liệu (01-arch:354-358) | Mã [B3 §2.2] |
|---|---|---|
| C0 | accept (xác thực, idempotency key) | accept (`Request` đúng 4 trường: `command_id, subject_key, metric, day`) |
| C1 | tenant | tenant |
| C2 | hiểu lệnh (model chỉ trích tham số khi cổng mở) | **skipped** (không hiểu câu tự do) |
| C3 | kiểm schema tham số | params |
| C4 | quyền RBAC/ABAC | 3 lớp đóng mặc định: capability + `metrics.read` cùng một vai + phạm vi thực thể; "không tồn tại/ngoài phạm vi/khoá lạ" cùng thông báo |
| (C4b) | — | tra sổ lệnh `(caller, command_id)`: cùng vân tay ⇒ phát lại, khác ⇒ `IDEMPOTENCY_KEY_REUSED` |
| C5 | **workflow engine**: guard + chuyển trạng thái, MỘT giao dịch | **rules** (R3 xung đột ngang quyền, R4 `cmp<=0`⇒NO_DISCREPANCY, R5 phiếu OPEN trùng); không có engine |
| C6 | tool có tác dụng phụ (idempotent, timeout, kiểm kết quả) | `WriteTicket` đúng một lần: phiếu + sổ lệnh + audit EXECUTED trong **1 giao dịch** |
| C7 | audit + thông báo + trả trạng thái | **verify**: đọc lại bằng giao dịch MỚI, so từng trường; lệch ⇒ `VERIFY_MISMATCH` + audit |

⇒ Phase 1 đã đưa idempotency, đọc lại, phân loại lỗi `ErrCommitUnknown` (ghi xong mất phản hồi ⇒ "không biết") vào mã trên miền Fuel [B3 §2.2] — tương ứng ý V3-AC10/11/13, V3-FAIL-09/10/11 nhưng **không phải Customer Ops** [SUY RA]. E0–E6: **không có mã** (không `triggers`).

### 4.3 Nạp dữ liệu (I1–I4, 01-arch:496-566; L1 :266-290)

- `eais ingest`/`POST /v1/ingest` [B3 §3.4]: băm thư mục → `Ingest` (đọc nguồn, cách ly) → `LoadDirectory` → `rag.LoadMarkdown` → băm lại (đổi ⇒ lỗi) → **`SaveQuarantine`** → `LoadWithVersion` (một giao dịch: xoá tenant + nạp lại + 1 dòng `load_records`) → `embed` (mạng). Gate: cùng tenant **và** `fullAccess` (server.go:488-490).
- **Lệch doc:** 01-arch:70, :283 "cách ly chỉ trong RAM", "không lưu bền" ⇒ mã có `quarantine_records` (mig 0003) + `SaveQuarantine`. **Khớp:** "nạp một lần, thay toàn bộ" (`Load` xoá + nạp lại).
- 5 định dạng đọc (csv, xlsx, json, jsonl, pdf_lines) + `pdftotext`: [chưa đối chiếu B2 §2.2 từng định dạng]. Lỗi im lặng L1 (≈ mất cờ, đính chính, kế hoạch, gửi lại): doc nói chưa sửa tận gốc (đợi Phase 3); `execution/reports` (0a) là nơi dự định sửa (TR1/TR2/TR3 khử trùng) nhưng **chưa nối** [B3 §2.3].
- Bốn tầng OBSERVATION→MEASUREMENT→FACT→DERIVED (01-arch:500-518): doc tự ghi chỉ có OBSERVATION→FACT, DERIVED tính lúc hỏi — [chưa đối chiếu B2 §2.4].

### 4.4 RAG (RAG:127-206, §4) — **khớp thiết kế, khác ở vector/đường lùi**

- Luồng HỎI doc: lọc trước (tenant/ACL/phiên bản/hiệu lực tại ngày hỏi) → tìm ∥ → RRF → rerank (ngưỡng trên **điểm rerank**, không trên RRF) → chọn → quyết trước model (0 đoạn/xung đột/lỗi ⇒ mẫu câu, 0 model) → sinh (delimiter, escape) → S9 → trả. Mã [B2 §3.2 H1–H14; B1 `answerKnowledge`]: **khớp từng bước**; thêm luật "mục không tồn tại" (`missingSections`), phục dấu câu không dấu theo cặp từ, thông báo phiên bản khi tài liệu khớp nhất không có đúng 1 bản (`VersionNotice`).
- Khác: vector là `real[]` cosine trong Go, không `pgvector` (RAG:327 đề xuất ≠ mã); baseline G7 luôn từ khoá (`baseline.go:69`) ⇒ so EAIS-lai với baseline-từ-khoá [B2 §6 #4, SUY RA].
- Luồng NẠP [A]–[I] (RAG:134-156): trên đường phục vụ chỉ `LoadMarkdown`; PDF/OCR/độ phủ chữ chỉ ở bộ đo [B2 §6 #1] — **khớp** RAG:551 "chỉ Markdown".
- Luồng ĐO / VÒNG ĐỜI: bộ giữ lại khoá băm + đột biến + soát độc lập có thật (DAY-DU:279); luồng đổi model vector (RAG:203) — `PruneVectorSpaces` **không chạy** [B3 §9.2]; cache câu trả lời (RAG:205) — [chưa đối chiếu].

## 5. Mâu thuẫn

**Giữa tài liệu với mã** (`f24c0e9`)
- **A1 (lớn nhất).** DAY-DU:36 "Hiện chỉ Phase 0b có mã", :86/:218 "P4/L3 = 0 dòng", :89/:288 "không có CI", :36 "0/7 cổng", 01-arch:73-76 "P4 0 dòng mã thi hành; audit/lưu bền/chi phí chưa có; HTTP chưa có; cmd/eais, execution/ ĐÍCH" **vs mã**: `cmd/eais` 7 tệp + `execution/commands` (C0–C7, 148 test) + `execution/reports` (mồ côi) + 16 bảng trong 11 migration (3 bảng vết/chi phí/audit chỉ-thêm bằng quyền) + `.github/workflows/ci.yml` có PG cấm SKIP (từ 22/10, commit `3693fda`/`d24e84f`). Cả hai tệp **tự gắn nhãn STALE/không cập nhật** (DAY-DU:338-340, :414; 01-arch:3-8) nhưng chỉ ở §6/§10 và đầu tệp — §0 câu 5, §3, §5 L3/L9 **không** gắn nhãn riêng.
- **A2.** 01-arch:614 "`documents` có bản/trạng thái… từ `0005_tai_lieu_phien_ban.sql`" vs thư mục `db/migrations`: `0005_audit_va_tenant.sql`, `0007_tai_lieu_phien_ban.sql` [git ls-tree] ⇒ **số hiệu migration lệch**. Cũng "4 bảng" (:614) vs 16 bảng [B3 §4]; "tools.yaml ĐÍCH" (:648) vs `tenants/construction/pack/tools.yaml` + `LoadTools` [git ls-tree; B3 §2.2].
- **A3.** RAG:554 "app vẫn gắn model giả" vs 4 vai model qua env/pack [B1 §3.2]; RAG:557 "xác thực của M1" vs chỉ token dev công khai [B3 §3.6, §9.9]; RAG:327 "pgvector" vs `real[]`.
- **A4.** Cổng "WIN": tài liệu nói "H4 đã khoá, chạy một lần" (DAY-DU:343) vs mã `g7run` **không thể** cho ĐẠT (`scorerFrozen=false`): cổng chưa từng CHO QUA, chỉ từng CHẶN — vi phạm CLAUDE.md §1 "cổng cả hai chiều" [B4 §6 #6].
- **A5.** 04-core-mvp:83 "lối vào chỉ QUERY qua CLI `eais ask`/`eais eval`" vs CLI thật: `serve`, `migrate`, `ingest`, `trace`, `trace diff`, `quarantine`, `gaps` — không có `ask`/`eval` [B3 §3.6; git ls-tree `cmd/eais` không thấy tệp lệnh `ask`/`eval`] (đọc theo tên tệp, chưa đọc `main.go`).
- **A6.** 01-arch:73 và :313 trích `ask.go:187-190`; mã nay `ask.go:318-321` (hành vi đúng). Mẫu lặp: số dòng trong tài liệu trôi (DAY-DU:396 tự nhận).
- **A7.** Đã sửa hay chưa — dùng như "còn đúng": 01-arch:285 "tin gửi lại có thể bị cộng đôi — chưa tái lập đầu-cuối" (`aggregate` cộng mọi fact cùng nguồn cùng ngày) [chưa đối chiếu B2 §2.4; B2 nợ #6 chỉ nói `aggregate: last` không test].

**Giữa tài liệu với nhau**
- **M1.** Bốn định nghĩa/tên sản phẩm cùng lúc: DAY-DU:28 "nền tảng multi-tenant" (+ CLAUDE.md §9) · ADR-0013 "reference architecture" (01-arch:10, DAY-DU:42) · EACL V3 "control layer, app giữ sự thật" (v3/05:2.1; chỉ còn là chế độ A) · EAIS "Enterprise AI Systems" 19/10. DAY-DU §0 câu 1 vẫn chữ cũ trong khi §1 mang ghi chú ADR-0013.
- **M2.** Bốn hệ cổng cùng tồn tại: **W-G1..W-G7** (Fuel, 04), **G1–G6** (V3), **M1–M5** (MVP) và **CỔNG TRƯỚC AI** (`PROMPT-BUILD` §9.3). V3 05:2.3 đã đổi tên cổng cũ thành W-G*; DAY-DU:361 quy đổi R→Phase. Số "0/7" (DAY-DU:343: cổng đạt trọn trên dữ liệu độc lập) khác "vô điều kiện 3/7 (G1,G3,G4)" của v3/01:74 — khác mốc và khác cách đếm, **không cộng được**.
- **M3.** D-RM-04: DAY-DU:120-124 "Cho tới khi có D-RM-04, Giai đoạn II **chỉ làm phần giấy**", :316 "Mã cần D-RM-04 = A", :323 "Chưa có D-RM-04 = A thì … thiếu M4" **vs** :444 "đã trả lời A ngày 22/10" (nhãn 24/10); 01-arch:22, :239-241, :364-365, :381, :403 "Mã chờ D-RM-04". Dòng chữ cũ vẫn nằm trong tệp; mã Phase 1 đã có.
- **M4.** RAG:5 và :23 (luật cứng 1) "không mở mã RAG trước khi MVP ra" vs RAG:7-10 "đã bị D-RAG-01/04/05 thay" — tệp tự gắn nhãn, nhưng luật 1 giữ nguyên chữ; DAY-DU:254 "Theo D-RAG-00, phần này làm sau MVP" không nhãn.
- **M5.** Tổng yêu cầu: DAY-DU:459 "422 yêu cầu, chỉ 38 có lý do trực tiếp từ video" · catalog.md:98 "422, 294 MVP" · 04-core-mvp:22 "`phase: MVP` **không phải** phạm vi WIN" — ba cách đếm khác nhau; con số **38** [chưa đối chiếu] (nguồn trong `catalog.yaml`, ngoài danh sách). Tôi cộng tay cột "Tổng" và "MVP" của catalog.md:68-98: 422 và 294 **khớp**.
- **M6.** V3 loại Phase 2 Workflow và Phase 3 Event (v3/05:163 "V3 dùng workflow của app"); DAY-DU giữ chúng ("bị V3 bỏ", DAY-DU:346-347, :357). Đã giải bằng D-RM-01 nhưng V3 06 (backlog) vẫn mô tả R3–R6 như "hợp đồng giao việc", dù DAY-DU:456 chỉ còn "tham khảo".
- **M7.** Thứ tự làm 4b vs 4a **chưa quyết** (DAY-DU:446); V3 DAG đặt app tham chiếu Customer Ops (R2) đầu đường găng (v3/04:55). DAY-DU đặt nó ở Phase 4b, sau cả II ⇒ đường găng V3 không còn hiệu lực.
- **M8.** v3/04 "R1 là nhánh song song với R2" (v3/04:67) và "Opus agent" (v3/05 C10, D-V3-05) — ràng buộc box dùng chung của tác giả cũ; hiện không còn ý nghĩa vận hành [SUY RA].

## 6. Sổ yêu cầu: yêu cầu nào có test giữ, yêu cầu nào chỉ trên giấy

**Giới hạn đọc trước:** `catalog.md` là bảng đếm + bảng phủ nguồn; trạng thái kiểm (`verification.kind` ∈ test/eval/review/none) nằm ở `catalog.yaml` — **ngoài danh sách, chưa đọc**. Vì vậy với 422 REQ tôi **không** nêu được REQ nào có test ở mức từng mã.

Đọc được (catalog.md):
- 422 REQ (294 MVP · 74 V1 · 8 V2 · 10 PROD · 26 GATED · 10 NA) [ĐỌC :68-98; cộng tay khớp]. Tệp đã đóng băng "Historical artifact" (:3); truy vết hiện hành = `v3/03`; từ 21/10 truy vết "hiện hành" thực tế là các cổng WIN + test theo tên ở 01-arch.
- **26 GATED + 10 NA là "chỉ trên giấy" theo thiết kế** (Phụ lục C :802-841): agent (AGT-001..006), MCP (MCP-002..006), thị giác (CV-001..003), rerank/ML (ENT-009, RAG-014, RAG-020, RAG-021), WFL-003 (engine ngoài, ADR-0004), RT-004, TRN-003, EVL-026 (dữ liệu thật ẩn danh)… Luật: mỗi GATED cần **test âm chứng minh cổng chặn** (:45) — [chưa đối chiếu] có test âm đó hay chưa.
- Luật 1 (:40): "mọi thay đổi kiến trúc trỏ về REQ"; tôi **không** thấy `REQ-*` trong 01-arch/DAY-DU (chỉ ADR/D-xx) ⇒ luật này không còn được bám ở tài liệu hiện hành [SUY RA từ đọc].

Truy vết V3 (v3/03) — **68 dòng yêu cầu** (tôi đếm: AC 15 + SEC 12 + FAIL 12 + APP 7 + FUEL 7 + OBS/COST/VAL/GOV 11 + POST 4):
- **Có test giữ** (trên **Fuel**, mức FAILURE_TESTED/VERIFIED ở mốc 20/10): `V3-FUEL-01` hồi quy 224/0/0, 117/117 (v3/03:94); SEC-01 tenant lấy từ Principal, SEC-02 quyền lọc trước, SEC-04 chèn lệnh SOP, `V3-FAIL-01`, `-03` (tương tự Fuel). Mã chạy hôm nay [B1–B3, chưa chạy lại]: tenant từ ctx, `TestRequestTypesHaveNoTenantField`, ACL tài liệu, `Allows` đóng mặc định, ca chèn lệnh.
- **Chỉ trên giấy cho Customer Ops:** toàn bộ **15 V3-AC** (`NOT_FOUND`, v3/03:28-42), 7 `V3-APP`, 12 `V3-FAIL` (trừ hai ca có tương tự Fuel), `V3-FUEL-03/04/06/07` (B1 LLM trực tiếp, ước chi phí, báo cáo R1, đội đỏ ~40 ca) — `NOT_FOUND`; `V3-FUEL-05` chạy model thật = `BLOCKED` (D-V3-01/02). **Mã Customer Ops = 0 dòng** ở `f24c0e9` [git ls-tree].
- **Ca phát hiện lệch giữa "bộ ca đạt" và "lỗi thật"** (v3/02 §4, v3/01 ghi chú 1): `OBS-01` (ghi chú xung đột sai phạm vi ở câu tổng; ca 115 vẫn ĐẠT) — việc `TASK-R1-02`; **trạng thái đã sửa chưa: [chưa đối chiếu]** (`templates.yaml` `conflict_note` không đọc).
- **Bất biến V3 I1–I13 hôm nay** [SUY RA từ B1/B3]: I1, I2, I4, I8, I9 FAILURE-TESTED trên Fuel (v3/00:128-136); I7 (thực thi kiểm lại quyền, idempotent, đọc lại) **nay có mã** cho phiếu (C4 + C4b + C7) — v3/00 ghi NOT_FOUND ở 20/10; I13 (fail-closed) quan sát được: `lineageErr` ⇒ lượt hỏng, `loadedVersion` lỗi ⇒ đóng mặc định [B1 §3.1; B3 §9.14] — nhưng chưa có test bơm lỗi riêng cho kho quyền/policy (v3/03:59 SEC-12).
- **29 điểm mù** (03-proof §8): tài liệu xếp CÓ/CA/HOÃN. Ví dụ hôm nay: #15 kiểm claim theo nghĩa ("CA ưu tiên") → ADR-0009 cổng phán quyết + `BindClaims`/`Fidelity` có mã [B1]; #14 prompt injection → ca `SOP-INJ` [RAG:62]; #11 tái lập → `pack_version` + `CodeVersion` vào bản ghi quyết định [B3 §3.2]; #4 vòng đời định danh ("CA ưu tiên") → v3/06 DEFERRED "máy đổi dự án giữa kỳ" — **vẫn chưa** [chưa đối chiếu mã `sourceoftruth`].
- **Lõi chung** (`v3/core-candidates.md`): 12 ứng viên, tất cả `CANDIDATE_ONLY`, trích xuất lõi **cấm** cho tới khi có miền thứ hai chạy (:3-11). Với 0 mã Customer Ops, điều kiện nâng ứng viên lên lõi chưa thể đạt. Rủi ro rò rỉ miền **cao**: #4 ràng buộc claim, #5 thẩm quyền trong cùng nghĩa, #10 pack.

## 7. Quyết định đang treo (CHỜ chủ dự án)

Chỉ liệt kê những gì **trong 18 tệp** còn mở; `CHO-QUYET-DINH.md` (nguồn thật của D-xx) **không trong danh sách** nên trạng thái cập nhật hôm nay là [chưa đối chiếu].

| ID | Câu hỏi | tệp:dòng | Ghi chú |
|---|---|---|---|
| **D-RM-03** | doanh nghiệp/người nghiệp vụ thật nào ký độ chính xác? | DAY-DU:401-408, :443; RAG:93, :593-594, :725 | **phụ thuộc số 1**; chặn: nghiệm thu RAG-5, ngưỡng Recall (RAG-3), cổng QuânIT câu 8, mọi "đạt trên dữ liệu thật" |
| **D-G7-8, D-G7-18 + câu cho phép chi tiền** | W-G7 có chạy không (trần 15 USD duyệt có điều kiện) | DAY-DU:445 | đồng thời chặn "tuyên bố hơn RAG" (DAY-DU:126); tương đương D-V3-01/02 (v3/05:215-216) |
| D-G7-12, D-G7-16, D-G7-11 | người nghiệp vụ / điều kiện G2,G5,G6 | DAY-DU:376; v3/01:74 | còn treo khi viết |
| Thứ tự Giai đoạn III | 4b (CRM) trước hay sau 4a | DAY-DU:446 | |
| **D-RAG-03** | bật B1 (dò chỉ mục ở S4) sau khi đo bản sửa trên bộ MỚI có nhiều câu số liệu nói tự nhiên | RAG:698, :588-591 | đề xuất (b): "S4 không khớp ý định nào ⇒ hỏi chỉ mục với ngưỡng biết im"; (a) thêm từ khoá, (c) model — bị vướng §9.3 |
| Mở động cơ thật (model thật) trong app (§9.3) | chi tiền model | RAG:592, :568-569 | ⇒ [SUY RA] một phần đã mở qua D-RAG-08/09; [chưa đối chiếu] |
| Cấu hình vai của pack (5 vai khai vs 16 vai ACL kho) | chủ dự án/team | RAG:582-585, :696 | việc pack, không phải S4 |
| Tài liệu thật (U5: PDF/DOCX/scan) | = D-RM-03 | RAG:593 | |
| D-V3-01..10 | model+trần, ngưỡng, B0, … | v3/05:211-224 | **phần lớn đã bị thay/đã làm**: 03 đã làm 21/10; 06 (CLAUDE.md §9) C1 giải 21/10; 08 (commit docs/v3: `git log` cho thấy commit 22/10) — còn "mồ côi" nếu Customer Ops không làm |
| Câu đã trả lời, ghi để khỏi hỏi lại | D-RM-04 = **A** (22/10, DAY-DU:444) | | RAG:727 (ai xem vết có số tài liệu bị loại): **đã quyết** ở §6.7 (không đếm theo quyền vào vết lượt) |

## 8. Chưa đọc / không chắc

| điều | vì sao | cách kiểm |
|---|---|---|
| `docs/CHO-QUYET-DINH.md`, `STATUS.md`, `ROADMAP.md`, `05-master-roadmap.md`, `PROMPT-BUILD-EAIS.md`, `adr/0009..0017`, `docs/viec/*`, `catalog.yaml` | ngoài danh sách (luật cứng 3) | điều phối giao tiếp nếu cần; trước hết `CHO-QUYET-DINH.md` để chốt D-RAG-03/D-RAG-08/09 |
| Mọi "ĐẠT/số đo" của DAY-DU §10, RAG §10, 02-baseline (224/0/0, 117/117) | số của tài liệu, tôi không chạy | chạy lệnh trong `02-BASELINE-EVIDENCE.md` §2; `go test -run TestS4PhuongAn`… theo RAG:706 |
| "test giữ" cho từng khẳng định | B1–B4 chỉ lướt **tên** test | đột biến bằng bản sao (không `git checkout`) rồi `go test -run <Tên>` |
| H4 đã chạy/kết quả hiện tại (so với "H4 đã khoá") | chỉ thấy `do-moc.txt` qua B4 | đọc `winreport` + `do-moc.txt` |
| `OBS-01` đã sửa chưa | không mở `templates.yaml` | `git show f24c0e9:tenants/construction/pack/templates.yaml` |
| D-RAG-03 có bật ở bản đang phục vụ không | không đọc pack/env | pack khách (`.env`/pack cấm mở) — hỏi chủ dự án |
| Cache câu trả lời, `Confidence` tài liệu, router HTTP (`chi`) | không có trong B1–B4 | grep trong mã |
| `examples/01-knowledge-base`, `02-sme-minimal` thuộc nấc nào (4c?) | chỉ thấy tên thư mục | đọc README của chúng |
| `w-prov` (phần chưa commit: `answer_mode` chuyên gia, `/v1/evidence`) | ngoài `f24c0e9`; tài liệu RM2 mô tả `f24c0e9` | xem B1 §3.3, B3 §3.6, B4 §3.2 |
| Quy đổi ID danh mục (cột cuối §2.1/§2.2) | tôi ghép theo tiêu đề danh mục, không có bảng map chính thức | [SUY RA] — kiểm trực tiếp `00-DANH-MUC` §C |
