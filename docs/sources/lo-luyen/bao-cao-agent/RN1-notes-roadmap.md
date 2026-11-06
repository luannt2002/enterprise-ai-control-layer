# RN1 — Ghi chú roadmap + luồng EAIS trong `notes/eais` (21/10 → 05/11), đọc trọn

> Agent RN1, 05/11/2026. Chỉ đọc. Đọc 20/20 tệp bằng tool Read, từ dòng 1 tới dòng cuối (9.737 dòng).
> Đối chiếu mã: báo cáo B1 §3, B2 §3, B3 §0/§3, B4 §3 (đã đọc mục "Luồng") + `git show f24c0e9:<tệp>` / `git log` ở repo EAIS (lệnh ghi ở §8).
> Nhãn: `[ĐỌC]` thấy trong tệp · `[SUY RA]` suy luận của RN1 · `[đối chiếu …]` đã so với mã/B# · `[chưa đối chiếu]`.
> Ký hiệu tệp `F01…F20` (bảng §1); `F07:120` = tệp F07 dòng 120. Phần case khách: "phần case/ngoại lệ, bỏ".

## 0. Tóm tắt

- Roadmap EAIS **không có một tệp nào đang đúng cả bản đồ lẫn trạng thái**. Bản đồ hiện hành trong repo là `docs/ROADMAP-DAY-DU.md` (D-RM-01, 21/10) với định nghĩa §1 đã bị **ADR-0013 (24/10)** thay; trạng thái chính thức (`STATUS.md`) dừng 25/10; giai đoạn 26/10–05/11 chỉ có trong ghi chú `notes/eais` (F15:41-52) [ĐỌC].
- Hướng đi "đổi 4 lần trong 4 ngày" (EAIS → EACL/V3 → roadmap đầy đủ → MVP trước → gộp), vNext là lần thứ 5 (F03:168-169, F14:35-45), rồi đổi tiếp 2 lần: **base core** (27/10) và **áp cho tenant thật** (27/10 tối → 05/11), rồi **dừng để audit lại** (05/11).
- Hôm nay (f24c0e9): lõi hỏi S0–S10, lệnh C0–C7 (1 tool), nạp, RAG lai theo pack **có mã**; WORKFLOW/EVENT **0 mã**; **MVP M1–M5 = 0/5**; xác thực thật **không có**; 24 commit chưa push; bot thật chạy mã **ngoài main** (F16:15-26) [đối chiếu B1 §3.1, B3 §3.6, `git log c4f6f6e..f24c0e9`].
- Jev: mọi tệp trong danh sách ghi **đúng** B0 4 · B1 23 · Jev 24 · B4 25 /30, không qua cổng −30 % (F04:176-182, F15:63,90). **0 tệp ghi "Jev thua luật"** (§6.3).

---

## 1. Bảng phủ

| # | tệp (`notes/eais/…`) | dòng | đọc trọn? | ngày · mốc | vai trò trong roadmap |
|---|---|---|---|---|---|
| F01 | `z-luannt-audit-eacl-2110.md` | 860 | Có (1–860) | 21/10 · acd09c8 | audit hướng EACL/V3; đề xuất thu nhỏ thành kiến trúc tham chiếu (tiền thân ADR-0013) |
| F02 | `z-luannt-eais-vnext-2410.md` | 1316 | Có (1–1316) | 24/10 · 3f1bf7e | ĐỀ BÀI audit vNext (A0–A7, phương án A/B/C, 5 showcase) — không phải kết quả |
| F03 | `z-luannt-eais-vnext-audit-2410/BAO-CAO.md` | 2103 | Có (1–2103) | 24/10 · 3f1bf7e | KẾT QUẢ audit vNext ⇒ B′, lát L0–L9, ADR 0013–0017 đề xuất |
| F04 | `z-luannt-eais-jev-audit-2410.md` | 439 | Có (1–439) | 24/10 · nhánh rag/1-quyet-dinh | thí nghiệm model quyết định ở S4 ⇒ NO_JEV_NOW; nguồn D-RAG-02/03 |
| F05 | `z-luannt-eais-rag-bao-cao-2410.md` | 127 | Có (1–127) | 24/10 · rag/0-viec | báo cáo một lượt RAG (vết S6, khôi phục dấu, mục không tồn tại) |
| F06 | `z-luannt-eais-rag-open-source-audit-2410.md` | 479 | Có (1–479) | 24/10 · 3733fe1 | so RAG với dự án ngoài; roadmap R0–R7 gắn nấc RAG-0…8 |
| F07 | `z-luannt-eais-audit-mindset-2610.md` | 455 | Có (1–455) | 26/10 · 71d0207+gói | chấm luồng L1–L9 theo thước QuânIT; gói P/E/R/I/M/O |
| F08 | `z-luannt-eais-audit-tinh-nang-2610.md` | 330 | Có (1–330) | 26/10 · c4f6f6e+v5 | audit tính năng; trạng thái RAG-0…8; RC-0…6 |
| F09 | `z-luannt-eais-plan-rag-crm-2610.md` | 396 | Có (1–396) | 26/10 · c4f6f6e | PLAN case study RAG (RC-0…RC-6) + khung CRM |
| F10 | `z-luannt-eais-v6-gia-tri-2610.md` | 245 | Có (1–245) | 26–27/10 | đợt v6 đo từng món; "evidence_sufficiency" là cổng năng lực đóng |
| F11 | `z-luannt-eais-rag-audit-nghiep-vu-v1.md` | 388 | Có (1–388) | 23/10 · 39fbfa2 | audit nghiệp vụ RAG 3 bot (phụ lục dữ liệu khách — bỏ); gốc nhu cầu "dữ liệu có cấu trúc" |
| F12 | `z-luannt-eais-audit-luong-tier-2710.md` | 198 | Có (1–198) | 27/10 · pr2 | tier T1–T5 + kế hoạch base core B0–B3 |
| F13 | `z-luannt-eais-base-core-plan-2710.md` | 195 | Có (1–195) | 27/10 | PLAN base core (duyệt 27/10); §8–9 case khách — bỏ |
| F14 | `z-luannt-eais-lich-su-phat-trien-0511.md` | 237 | Có (1–237) | 05/11 · f24c0e9 | lịch sử 20/10→05/11 — xương sống dòng thời gian |
| F15 | `z-luannt-eais-audit-roadmap-tich-hop-0511.md` | 183 | Có (1–183) | 05/11 · f24c0e9 | ĐỀ XUẤT "một lò, ba tầng"; chấm 24 câu |
| F16 | `z-luannt-eais-audit-tinh-nang-E-kiem-ke-0511.md` | 299 | Có (1–299) | 05/11 · f24c0e9 | kiểm kê tính năng P1–P7 × L1–L9; MVP 0/5 |
| F17 | `z-luannt-eais-ban-do-module-0511.md` | 621 | Có (1–621) | 05/11 · f24c0e9 | bản đồ 41 package; bảng ADR; tóm ROADMAP-DAY-DU / ROADMAP-RAG |
| F18 | `z-luannt-eais-agentic-rag-A-nghien-cuu-0511.md` | 513 | Có (1–513) | 05/11 | nghiên cứu ngoài về agentic RAG |
| F19 | `z-luannt-eais-agentic-rag-B-eais-hien-co-0511.md` | 230 | Có (1–230) | 05/11 · w-prov | EAIS có gì cho agentic RAG; bảng D-RAG-00…10 |
| F20 | `z-luannt-eais-agentic-rag-C-tong-hop-0511.md` | 123 | Có (1–123) | 05/11 | tổng hợp: agentic = RAG-8, nấc 0–3 (ĐỀ XUẤT) |
| | **Tổng** | **9.737** | **20/20** | | |

---

## 2. Dòng thời gian của hướng đi (cái gì còn đúng hôm nay)

| # | Thời điểm | Hướng / định nghĩa | Nguồn | Hôm nay |
|---|---|---|---|---|
| H0 | ≤ 19/10 | Video QuânIT (ca "4k lít dầu qua Zalo") → dịch vụ answer cũ RAG → đề xuất rộng bị thu hẹp 19/10 21:01 | F01:90-97, F14:51-55 | lịch sử; ngoài git (F03:137-138) |
| H1 | 20/10 10:43 | **EAIS = Enterprise AI Systems; WIN MVP** "Enterprise Truth & Routing Proof": chỉ QUERY, Fuel, S0–S10, cổng G1–G7 (ADR-0001) | F14:53-61, F03:152 | khung S0–S10, RLS, bộ 117 ca **còn sống**; phần "chỉ QUERY" bị ADR-0013 thay (F17:403) [đối chiếu B1 §3.1] |
| H2 | 20/10 18:58 → 21/10 | **EACL V3**: lớp kiểm soát cho app có sẵn, MVP Customer Ops Job A/B, R0–R12, Fuel lùi làm benchmark R1 (D-V3-00, D-V3-09) | F01:97,158-168 | **bị thay**: D-RM-01 thay vai trò roadmap V3 R0–R12 [đối chiếu `git show f24c0e9:docs/CHO-QUYET-DINH.md` dòng 29]; module Go vẫn mang tên EACL (F14:70) |
| H3 | 21/10 18:03–19:19 | **D-RM-01 roadmap "phạm vi rộng nhất"** `ROADMAP-DAY-DU.md`: 7 mặt phẳng P1–P7, luồng L0–L10, chế độ A/B, cổng QuânIT 9 câu, Phase 0a–10; **D-RM-02** về lại tên EAIS | F14:71-72, F17:419-442 | **bản đồ còn hiện hành**, nhưng §1 định nghĩa bị ADR-0013 thay, cột trạng thái đứng ở 21/10 (F15:46) |
| H4 | 22/10 | **D-MVP-00** MVP trước: 5 khối M1–M5; **D-AI-00** cổng trước AI; **D-RM-04 = A** mở Giai đoạn II sau H4; **D-RAG-00** ROADMAP-RAG làm tham khảo; `cmd/eais`, CI; ADR-0011 (Phase 1), ADR-0012 (Phase 0a) | F14:83, F16:145-155 | MVP **0/5**; D-AI-00 bị D-RAG-06/08 vượt (F12:178) |
| H5 | 23–24/10 | chạy song song nhiều nhánh (355 commit ngày 23/10): RAG, vết, 0a, vòng S4; thí nghiệm Jev ⇒ **NO_JEV_NOW**; **D-RAG-01/04/05** gộp hết về main ⇒ 3f1bf7e | F14:84-85, F04:20 | gộp còn sống; Jev **không có trong mã** [đối chiếu B1 §3.2: "(DECIDE) không nơi nào gọi"] |
| H6 | 24/10 16:29 → 25/10 | **vNext / ADR-0013**: "EAIS — Enterprise AI Integration Reference Architecture" = lõi kiểm soát + module tuỳ chọn + case study; Fuel là case study; **B′** (cổng trước, tách tại chỗ, dời sau); ADR-0014…0017; lát L1–L6; push `c4f6f6e` | F03:19-26, F14:73,86-87, F17:413-417 | **định nghĩa hiện hành**; `core/policy`, `examples/01`, `examples/02`, `LICENSE` có ở f24c0e9 [đối chiếu `git ls-tree f24c0e9`]; cây `modules/` chưa dời (F17:415) |
| H7 | 26/10 | **Case study RAG ưu tiên 1, CRM ưu tiên 2** (RC-0…RC-6); đợt v5/v6 rút giá trị RAG; D-RAG-06 (viết lại), D-RAG-07 (chấm đoạn bóng), D-RAG-08 (model S8 theo pack), D-AI-05 vòng hẹp S4 | F09:13-31,264-273, F10, CHO:58-60 | RC chưa tới RC-5 [SUY RA từ F14:121-123]; D-AI-05 (gói M) **chưa lên main** [đối chiếu `git log c4f6f6e..f24c0e9`: 0 commit gói M] |
| H8 | 27/10 | **Base core B0→B3** (tier T1–T5): "một doanh nghiệp, một kênh"; duyệt "bắt đầu làm ngầm" | F12:143-158, F13:15-19 | B0 dở; **B1 xác thực thật chưa** [đối chiếu B3 §3.6]; B2/B3 chưa |
| H9 | 27/10 tối → 30/10 | **Áp cho tenant thật** (phần case — bỏ chi tiết): S8 model theo pack (D-RAG-08 đường 1), cầu chat vào repo, **cầu lai = D-RAG-08 đường 2 làm Ở CẦU**, đường ảnh, **D-RAG-09 truy hồi lai theo pack** ⇒ `f24c0e9` | F14:97-107 | trên main, **chưa push** (F14:14) [đối chiếu `git log`] |
| H10 | 31/10 → 05/11 | vá ở cây **w-prov chưa commit**: `answer_mode` "kiến thức nghề", `/v1/evidence`, 9 khoá pack, D-RAG-10; bot thật chạy binary từ w-prov | F16:243-270, F14:15-16 | **ngoài main** [đối chiếu B1 §3.3, B3 §3.6] |
| H11 | 05/11 | **dừng case, audit lại EAIS**: kiểm kê E, thước M (24 câu), ĐỀ XUẤT "một lò, ba tầng" (8 đường module), agentic RAG = RAG-8 chưa mở | F14:123,158, F15:116-175, F20:7-22 | **ĐỀ XUẤT, chưa duyệt** |

---

## 3. Luồng roadmap theo tài liệu — các pha theo thứ tự

Có **năm trục chồng lên nhau**, viết ở năm thời điểm. Trục (A) là trục chính thức trong repo; (B)–(E) là các trục con / thay thế.

### 3.A Roadmap chính thức: `ROADMAP-DAY-DU.md` (D-RM-01 + D-MVP-00) — MVP M1–M5 rồi Phase 0a–10

Nguồn khung: `git show f24c0e9:docs/ROADMAP-DAY-DU.md` dòng 305-362 (§5b, §6) + F16:145-155 + F17:419-442. Thứ tự: **MVP RA (cả 5 khối) trước mọi phase khác** (§5b.2).

| Pha | Mục tiêu | Năng lực mở | Cổng ra (ĐẠT khi) | Phụ thuộc | Hôm nay | ID danh mục |
|---|---|---|---|---|---|---|
| **M1** app + vết | `cmd/eais` HTTP, một lệnh dựng, CI có PG, vết mọi lượt | lối vào HTTP, vết bền, `eais trace` | smoke E2E từ clone sạch **và** người đọc vết chỉ đúng tầng sai ≥ 90 % | — | **CHƯA**: đọc vết 78,9 % (F16:149) · mã có [đối chiếu B3 §3.2] | 5.5, 6.5 |
| **M2** báo cáo ngày (Phase 0a) | tin Zalo/tệp → bản ghi có cờ ≈/đính chính/kế hoạch, không cộng đôi | kho báo cáo ngày, TR1–TR3, HELD | độ chính xác ≥ SLA trên bộ 0a độc lập; dòng L1, S2 của CỔNG TRƯỚC AI | ADR-0012 | **CHƯA**: `execution/reports` 0 importer (F16:150) [đối chiếu B3 §0: grep importer = 0]; bộ 0a BLOCKED | 2.6, 6.1 |
| **M3** hỏi số đúng nghĩa (Phase 0b) | đóng Fuel QUERY: cổng phán quyết, vòng S4, H4 một lần | S0–S10 đúng nghĩa | báo cáo H4; dòng S3–S7, S9 đạt | ADR-0009/0010, D-AI-02/05 | **CHƯA**: S4 sai đầu tiên 8,4 % > 5 %; H6 BLOCKED; D-AI-05 chưa làm (F16:151,296) | 4.1, 4.3, 5.1 |
| **M4** chênh lệch → đúng một phiếu (lát Phase 1) | lệnh có quyền, chống trùng, đọc lại, audit | C0–C7, UNKNOWN ≠ FAILED | ca âm đỏ đúng; đúng một phiếu | ADR-0011, D-RM-04 | **CHƯA**: P1 153/157, Q-P1-15 mở (F16:152) · mã có 1 tool [đối chiếu B3 §3.3] | 2.6, 5.4 |
| **M5** CỔNG TRƯỚC AI | mọi dòng có lệnh chứng minh | — | ghi "CỔNG TRƯỚC AI ĐẠT" | D-AI-00/01 | **CHƯA** (F16:153) | 5.1, 5.6, 6.3 |
| Phase **1** hành động có kiểm soát | đúng một phiếu, đủ 4 loại tương tác | lệnh ghi | như M4 | M3 (D-RM-04 = A) | mã có, 1 tool (F16:77) | 2.6 |
| Phase **2** workflow | điều tra → duyệt → đóng, người trong vòng | máy trạng thái bền | phục hồi sau khởi động lại | Phase 1 | **0 mã** (F16:79) [đối chiếu B1 §3.1: route khác ⇒ FaultCode] | 6.5 |
| Phase **3** event | sự kiện nạp / đính chính / kế hoạch / muộn | EVENT + outbox | sửa lỗi im lặng L1 có ca âm | Phase 1 | **0 mã** (F16:80) | 6.5 |
| Phase **4a–4d** thực tế DN | tách tenant/ngành/kênh; CRM chế độ A; 4 kiểu DN; ngành thứ ba | đa tenant, adapter app | lõi ≈ 0 dòng sửa (`git diff --stat`) | MVP | 4a 0 (1 tenant/tiến trình F16:139); 4b 0 mã (F16:78); 4d chỉ bộ ca (F16:126) | 6.4 |
| Phase **5** cứng hoá | HTTP API, **xác thực thật**, hạn mức, ngân sách, CI có PG | vận hành thật | — | MVP | một phần: HTTP + CI có; **xác thực thật, ngân sách không có** (F16:23) [đối chiếu B3 §3.6] | 6.4, 6.2 |
| Phase **6** AI nâng cao | model hiểu ý định, PDF/OCR, rerank, model local | vai model chuyên | ca chứng minh | S4 vẫn là sàn sau ADR-0010 | một phần: rerank/lai, PDF thư viện; model S4 **không** (NO_JEV_NOW) [đối chiếu B1 §3.2] | 4.2, 4.4, 4.5, 3.5 |
| Phase **7** agent có biên | khi luồng cố định không quyết được | Agent | ca chứng minh | §19 | **0 mã**; route AGENT chặn lúc nạp (F19:16) | 2.2, 3.10, T8 |
| Phase **8** tích hợp chuẩn | connector Zalo/email/CRM/ERP, webhook, MCP | — | ≥ 2 bên dùng thật | Phase 5 | chỉ cầu webhook `cmd/chatbridge` (F16:140-141) [đối chiếu B4 §3.1] | 2.4 |
| Phase **9** scale / **10** toàn cảnh | HA/DR/queue; ≥ 3 ngành | — | số đo vượt đồng bộ | tất cả | **0** | 6.2, 6.5 |

### 3.B Trục RAG: nấc RAG-0…RAG-8 (`ROADMAP-RAG.md`, D-RAG-00) và case study RC-0…RC-6 (F09)

Luật: nấc sau mở khi nấc trước đạt — đã bị vượt ("làm RAG-6 khi RAG-1 chưa đạt", F08:176).

| Nấc / bước | Mục tiêu / cổng ra | Trạng thái (nguồn) | Đối chiếu mã | ID danh mục |
|---|---|---|---|---|
| RAG-0 · RC-0, RC-1 | việc + bộ ca + 2 baseline; bộ giữ lại MỚI băm trước | ĐẠT theo chữ; thiếu người nghiệp vụ (F08:168, F19:46) | — | 3.8, 5.1 |
| RAG-1 · RC-3 | nạp không mất chữ; PDF công khai qua app | MỘT PHẦN: app nạp Markdown; PDF chỉ thư viện (F16:94) | [đối chiếu B3 §3.4: `rag.LoadMarkdown`] | 3.2 |
| RAG-2 | cắt có kiểm (theo cấu trúc, bảng lặp header) | MỘT PHẦN (F08:172) | [chưa đối chiếu] | 3.2 |
| RAG-3 · RC-2 | truy hồi + lọc quyền/phiên bản TRƯỚC chấm; câu tri thức tới được RAG (dự phòng S4 B1, D-RAG-02) | lọc trước chấm có; B1 bật theo pack `knowledge_fallback`; **D-RAG-02 chưa quyết** (F19:66-67) | [đối chiếu B2 §3.2 bước 3-5; B1 §3.1 S4 `fallbackIntent`] | 3.3, 3.6, 4.1 |
| RAG-4 · RC-2b | sinh câu có kiểm; "đoạn có trả lời câu hỏi không" | S8 model theo pack (D-RAG-08); **"đủ bằng chứng" CHƯA có** — cổng năng lực đang đóng (F10:159, F20:71) | [đối chiếu B1 §3.2 ANSWER; DECIDE không gọi] | 3.7, 5.5, 5.3 |
| RAG-5 · RC-5 | bộ giữ lại chạy MỘT lần, thắng baseline = "RAG RA" | ĐẠT kỹ thuật ở mốc 23/10 (S7 87/92) nhưng chưa người nghiệm thu (F17:463) | — | 3.8, 5.2 |
| RAG-6 · RC-4 | vector/rerank/làm giàu đoạn theo bằng chứng | **lai trong app theo pack (D-RAG-09)**; 0 pack repo bật (F16:92) | [đối chiếu B2 H1–H14; B3 §3.1 `a.embed` trước khi nghe] | 3.4, 3.5, 3.9 |
| RAG-7 · RC-6 | vận hành, nhãn lỗi bên thứ ba, chi phí | MỘT PHẦN (F19:53) | [đối chiếu B1 §3.2 `transientThirdParty` ở w-prov] | 6.2 |
| **RAG-8** | agentic / graph / multimodal — chỉ khi có ca RAG-0…6 không giải được + số đo | **CHƯA MỞ, chưa có ca ghi lại** (F19:13,54) | 0 mã | 3.10 |

Trục R0–R7 của F06:381-394 (gắn RAG-0…8) là bản đề xuất 24/10: R0 nền+bộ giữ lại mới → R1 toàn vẹn → R2 cắt split-then-merge → R4/R6 → R5 → (R3, R7 DEFER). **Không thấy tài liệu sau 24/10 nhắc lại trục R0–R7** [ĐỌC: F08–F20] ⇒ coi như bị RC-0…6 (F09) thay [SUY RA].

### 3.C vNext lát L0–L9 (F03:1929-1941, ADR-0014/0015)

| Lát | Việc | Cổng ra | Hôm nay | ID |
|---|---|---|---|---|
| L0 | ghim nền 3f1bf7e | tập tên test = 2.398 | xong (F03:1931) | 5.6 |
| L1 | **cổng trước**: kiến trúc denylist + từ miền, so thân test, SKIP có lý do, neo đột biến | mỗi cổng đỏ ≥ 1 lần khi phá | làm 24/10 (F14:86); `TestSharedCodeHasNoDomainLiterals`, `so-than` có (F17:251,255) | 5.6 |
| L2 | sửa hẹp S4CS-02 rồi **H6 MỘT lần** | 7/7 không còn RESOLVED; H6 đã chạy | "khoá sau 3 vòng" (F14:86); **H6 BLOCKED** (F16:122) | 4.1 |
| L3 | sự thật tài liệu + LICENSE | 0 câu "HIỆN CÓ/0 dòng" mâu thuẫn | LICENSE có [đối chiếu `git ls-tree f24c0e9`]; tài liệu vẫn lệch 13–20 chỗ (F16:201-217, F17:531-556) | — |
| L4 | `core/policy` + bỏ tên hãng | `go list -deps ./execution/commands` không có `intelligence/` | `core/policy` có [đối chiếu git ls-tree] | 6.4 |
| L5 | Fuel xuống case study tại chỗ + pack thứ hai | `git diff --stat` lõi = 0 khi thêm pack | `examples/02-sme-minimal` có [đối chiếu git ls-tree]; "pack thứ hai chạy lùi cần 7 tệp lõi" (F12:42) ⇒ cổng "= 0 tệp lõi" **chưa chứng minh** | 6.5 |
| L6 | ranh giới RAG (`LoadDocuments`, báo bản bị giữ, chỉ nhúng bản phục vụ được) | example không đọc construction | có (`LoadDocuments` F17:178; H1 `releasable`) [đối chiếu B2 §3.2 H1] | 3.6 |
| L7 | CRM companion | DONE chỉ sau đọc lại | **0 mã** (F16:78) | 2.6 |
| L8 / L9 | thêm example; sẵn sàng mở nguồn, người ngoài chạy được | CI GitHub xanh; 1 người ngoài | CI xanh trên 7339ff4; người ngoài **chưa** (F14:87, F03:1975) | — |
| HOÃN | dời `modules/query`, `modules/rag`, `case-studies/` | sau pack thứ hai qua cổng | **chưa dời** (F17:415) | — |

### 3.D Base core B0–B3 + tier T1–T5 (F12, F13; duyệt 27/10)

| Bậc | Gồm | Cổng ra (máy kiểm) | Hôm nay | ID |
|---|---|---|---|---|
| **B0** giữ của + đóng lỗi âm thầm | T1-1 commit P/R/E/I/M/D-RAG-09(cũ); T1-2…T1-5 TDD; T1-6 cầu vào repo; T1-7 STATUS sinh từ lệnh | `cong.sh` rc 0; mỗi lỗi T1 test đỏ trước/xanh sau + đột biến; STATUS khớp `git log` (F13:97-103) | **DỞ**: P/R/E/I + cầu đã commit; **M chưa**; STATUS dừng 25/10 [đối chiếu `git log c4f6f6e..f24c0e9`; F15:50] | 5.6, 6.1 |
| **B1** một DN, một kênh | T2-1 xác thực thật; T2-2 S8 sinh câu + trả lời chung có nhãn + lịch sử PG + cầu `MODE=eais`; T2-3 pack chỉ-tài-liệu; T2-4 vận hành | E2E Zalo → cầu → `/v1/ask` có trích dẫn hoặc chung có nhãn; khởi động lại nhớ; backup | S8 đường 1 có; **xác thực thật không**; lịch sử RAM (F16:71); cầu mặc định `MODE=llm` vòng lõi [đối chiếu B3 §3.6, B4 §3.1 dòng 6] | 6.4, 3.7 |
| **B2** dữ liệu sống | lệnh đọc/đổi trạng thái; nạp gia tăng + connector; 0a nối app | ca âm nạp gia tăng | **chưa** (nạp vẫn thay toàn bộ, B3 §3.4) | 2.6 |
| **B3** nghiệm thu MVP | M1–M5 RA, holdout, người nghiệp vụ | — | **chưa** | 5.1, 5.2 |
| T4 / T5 | workflow, event, đa tenant, connector, HA · Agent, sổ model, Tool Gateway | "không làm trong base core" (F12:154) | 0 | 6.5, T8 |

### 3.E Đề xuất 05/11 (CHƯA duyệt)

- **"Một lò, ba tầng"** (F15:116-156): Tầng 1 lõi kiểm soát giữ nguyên · Tầng 2 **8 đường module** V Kiểm chứng (5.1–5.6) · T Tool tất định (2.6) · R Truy hồi (3.9) · E Bằng chứng (5.5) · C Compute (6.2) · M Định tuyến model (4.4) · A Agentic RAG (3.10) · L Train (T8) · Tầng 3 case study là nơi luyện. **Giai đoạn 0** (0.1–0.7) trước mọi nấc mới; thứ tự V,C → E → R/T → M,A,L (F15:155).
- **Agentic RAG nấc 0–3** (F20:61-91): P0 bộ câu thật gắn nhãn → P1 đo đường thuần → P1b nấc 0 đồ có sẵn + sửa S4/S5 → P2 router → P3 vòng sửa có trần → P4 vòng agent (chạy bóng). "Hôm nay CHƯA đủ điều kiện mở nấc vòng agent" (F20:17-18).

---

## 4. Các lần đổi hướng

| Ngày | Quyết định | Từ → sang | Lý do (theo tệp) | Hiệu lực hôm nay |
|---|---|---|---|---|
| 19/10 21:01 | thu hẹp đề xuất | đề xuất rộng (lệnh, duyệt, thể thao) → WIN MVP chỉ QUERY | theo yêu cầu (F14:54-55) | phần "chỉ QUERY" bị ADR-0013 thay (F17:403) |
| 20/10 18:58 | D-V3-00 | EAIS (Enterprise AI Systems) → **EACL** V3, MVP Customer Ops, Fuel = R1 | "Enterprise AI Systems quá rộng" (F03:773) | **bị thay** bởi D-RM-01 (CHO dòng 29 tại f24c0e9); module Go giữ tên EACL (F14:70) |
| 21/10 09:29 | `88f4dcc` | module/định danh → EACL; **sửa tại chỗ migration 0001** | đổi danh tính | module path còn; bài học "không sửa migration đã áp" → ADR-0017 (F03:176,1856) |
| 21/10 18:03 | **D-RM-01** | V3 R0–R12 → roadmap "phạm vi rộng nhất" 2 chế độ, Phase 0a–10 | (lý do chi tiết ở CHO, chưa đọc trọn) | bản đồ hiện hành; §1 bị ADR-0013 thay (F15:46) |
| 21/10 18:06–19:19 | **D-RM-02** | EACL → **EAIS**, giữ link git | — | hiệu lực |
| 22/10 | **D-MVP-00**, **D-AI-00**, D-RM-04 = A | roadmap rộng → **MVP trước** (M1–M5); kiểm phần không-AI trước khi chi tiền model | lời chủ dự án (CHO dòng 31-32, 36) | MVP 0/5; D-AI-00 bị D-RAG-06/08 vượt, quan hệ chưa ghi (F12:178) |
| 22/10 → 24/10 | D-RAG-00 → **D-RAG-01/04/05** | "không mở mã RAG trước MVP" → gộp mã RAG + mọi nhánh về main | chủ dự án "merge hết" (CHO dòng 53-55) | vế "không mở mã" đã bị thay (F19:64) |
| 24/10 | **NO_JEV_NOW** | (thử) model quyết định ở S4 → không đưa vào app | không qua cổng −30 % lỗi; nút thắt là luật + cấu hình vai (F04:20,26-28) | hiệu lực [đối chiếu B1 §3.2] |
| 24/10 16:29 | **ADR-0013** (+0014–0017) | "Platform / phạm vi rộng nhất" → **kiến trúc tham chiếu** lõi + module + case study; B′ | 4 lần đổi hướng/4 ngày; 1 pack; Fuel WIN 0/7; 0 người dùng (F03:168-169,1986) | **hiện hành**; CLAUDE §9 vẫn "Platform" (F14:75) |
| 26/10 | ưu tiên mới | vNext lát L7 CRM → **case study RAG trước, CRM sau** | RAG có nhiều nhất; chặn lớn nhất là router (F09:15-31) | dở; bị chen bởi base core + tenant thật [SUY RA] |
| 26/10 | D-RAG-06/07/08 | app chỉ model giả → mở **vai REWRITE** và **vai ANSWER theo pack**; chấm đoạn chỉ bóng | biết im yếu nhất; bot hội thoại (F10:154-159; CHO dòng 59-60) | 06, 08(1) có mã [đối chiếu B1 §3.2]; 07 chỉ bộ đo |
| 27/10 | **base core B0–B3** | case study / module → **"một doanh nghiệp, một kênh"** | lõi chạy thật nhưng dev, một tenant; bot Zalo đi vòng EAIS (F12:8-21) | B0 dở; B1 xác thực chưa |
| 27/10 tối | tenant thật | base core → áp cho tenant thật đầu tiên | chủ dự án giao (F13:160) — **phần case, bỏ** | đã dừng 05/11 (F14:123) |
| 28/10 | cầu lai | D-RAG-08 đường 2 (trả lời chung có nhãn, TRONG EAIS) → làm **Ở CẦU**, ngoài luồng hỏi | — (F14:105,129) | được nhận là gốc lỗi **G1** (F14:129); cầu thành "bộ não thứ hai" (F15:103) |
| 29/10 | giữ EAIS gác trước | — | chủ dự án quyết (F14:118) | hiệu lực |
| 30/10 | **D-RAG-09 (mới)** | từ khoá → **truy hồi lai bật theo pack** | câu tiếng Việt không chạm tài liệu tiếng Anh bằng từ khoá (CHO dòng 178) | mã có ở f24c0e9; 0 pack repo bật (F16:22) |
| 30/10 | **D-MVP-01** (ĐỀ XUẤT) | MVP Fuel M1–M5 → M1 + M5 + vận hành + quy trình tri thức của tenant thật | việc thật khác MVP trên giấy (F14:155-156) | **chưa commit, chưa quyết** (F16:227) |
| 02/11 | D-RAG-10 | thêm `knowledge_k`, `whole_tables`, max_tokens, hạn chờ | — | **chỉ ở CHO của w-prov** (F16:258) |
| 05/11 | dừng case; ĐỀ XUẤT "một lò, ba tầng" | vá case → audit lại EAIS theo mindset | 9 ngày vá trong khuôn sai (F14:125-132) | ĐỀ XUẤT (F15:13) |

---

## 5. Luồng chạy — tài liệu nói gì, khớp hay lệch với mã

| Luồng | Tài liệu (mới nhất) | Mã (B1–B4) | Khớp? |
|---|---|---|---|
| **S0–S10 hỏi** | F14:195-196, F17:270-334: S0 kiểm → S1 tenant từ token → S2 → S3 → S4 luật (+ dò chỉ mục, viết lại nếu pack bật) → S5 router quyền/phạm vi → S6 số liệu (0 model) hoặc truy hồi → S7 → S8 mẫu/trích/model → S9 → S10 vết; lưu vết hỏng thì không giao | B1 §3.1 bảng S0–S10, cùng số dòng `ask.go:118,123-127,134-136,138-143,146-178,193-206,251-322,323-368` | **khớp** [đối chiếu B1 §3.1]. Tệp cũ **lỗi thời**: F01:346 "model chỉ gọi ở `ask.go:520`"; F03:517-519, F06:21-24, F12:14 "app chỉ từ khoá + Extractive" — nay có 4 vai REWRITE/ANSWER/EMBED/RERANK bật theo pack + env (B1 §3.2) |
| S4 model (Jev) | NO_JEV_NOW (F04) | "(DECIDE) không nơi nào gọi" (B1 §3.2) | **khớp** |
| S8 chế độ "kiến thức nghề" | F19:100, F16:251 [w-prov] | B1 §3.3 `answer_mode bang_chung_va_kien_thuc_nghe`, `TypedClaims` ở w-prov | **khớp**, nhưng **chưa commit** và CHO main ghi D-RAG-08 đường 2 "CHƯA làm" (F19:191) |
| `plan.Steps` | F17:561: dựng nhưng luồng chỉ rẽ theo `plan.Route` | B1 §3.1 S6–S9 `switch plan.Route` | khớp |
| **C0–C7 lệnh** | F03:388-424, F17:336-354: C0 → C1 → C3 → C4 → C4b → C5 → C6 một giao dịch → C7 đọc lại; UNKNOWN thật | B3 §3.3: tất định, 0 model, chỉ khi kho PG + `tools.yaml` | **khớp**; chỉ 1 tool (F16:77) |
| **Nạp** | F17:356-376: băm → `ingestion.Ingest` → cách ly có lý do → TR2/TR3 → lưu cách ly trước → thay toàn bộ 1 giao dịch → nhúng nếu lai | B3 §3.4: cùng chuỗi, `embed` là bước mạng duy nhất | **khớp**; 0a `execution/reports` **không nối** (B3 §0) — mọi tài liệu đều ghi đúng điều này |
| **RAG** | F17:310-334; F19:80-104: lọc quyền/phiên bản trước chấm → biết im (mục không tồn tại, chủ đề) → từ khoá hoặc lai RRF + rerank → ngưỡng → S7 lọc `AsksOf` → S8 → S9 | B2 §3.2 bước 0–9 + H1–H14; [w-prov] W thay H14 | **khớp**. Điểm tài liệu ít nói: bật lai với `MinScore > 0` thì **luật chủ đề bị bỏ** (B2 bước 7a) — chỉ F05:79-82 nói ngầm ("luật chủ đề không thêm gì khi đã có rerank"); embed/rerank lỗi **không lùi về từ khoá** (B2 §3.2) |
| **Cầu chat** | F14:200, F19:20, F20:101-102: phần "đa bước", ảnh, tệp, kho nằm NGOÀI lõi | B4 §3.1–3.2: đường ảnh, `MODE=llm` mặc định, chân dự phòng 4b, và ở w-prov tệp/hội thoại/đề nhiều câu đều **vòng lõi**; chỉ câu chữ ở phòng EAIS đi trọn S0–S10 | **khớp** |
| **HTTP** | F03:290-296 (5 route), F16:250 (`/v1/evidence` w-prov) | B3 §3.6: 5 route + `/v1/evidence` [w-prov] không vết, không S4/S8/S9 | **khớp**; xác thực chỉ dev ở mọi tài liệu từ 24/10 → nay vẫn vậy |

---

## 6. Mâu thuẫn

### 6.1 Giữa tài liệu với nhau

1. **Mã "D-RAG-09" mang HAI nghĩa.** Ghi chú 26–27/10: "HYBRID số liệu trống vẫn nối quy trình" (F10:232, F12:37,169, F13:74). Repo f24c0e9 + ghi chú 05/11: "truy hồi lai (embedding/rerank) theo pack, mới 30/10" (CHO dòng 178 tại f24c0e9; F14:107; F16:239). Nghĩa cũ **không có commit nào trên main** [đối chiếu `git log c4f6f6e..f24c0e9` + grep CHO]. Đọc ghi chú cũ sẽ hiểu sai D-RAG-09.
2. **D-RAG-08 đường (2)**: CHO main ghi "CHƯA làm" (F19:72,191) · F14:105 ghi "làm Ở CẦU" · w-prov có chế độ "kiến thức nghề" (F19:191, F20:95-97). Ba trạng thái cho một quyết định.
3. **Định nghĩa sản phẩm**: ADR-0013 "kiến trúc tham chiếu" ↔ CLAUDE §9 "Multi-tenant Platform" ↔ ROADMAP-DAY-DU §0 "phạm vi rộng nhất" (F14:75,155; F17:538). **MVP trên giấy** (Fuel, chế độ B) ↔ việc thật (bot tri thức một tenant) (F14:155-156).
4. **Trạng thái nấc RAG**: F08:47 "thực chất RAG-4 một phần" (26/10) ↔ F17:461-465 (theo ROADMAP-RAG mốc 23/10: RAG-5 ĐẠT kỹ thuật) ↔ F19:56 "RAG-6 một phần" (05/11). Ba thước khác nhau.
5. **"7/92 câu tới S8" = lỗi router**: F06:31, F09:19-20 dùng số này như lỗi S4 thuần; F04:26-28 đã đính chính là **trộn lỗi S4 với cấu hình vai** (12/16 vai thiếu `documents.read`).
6. **D-AI-00 ↔ D-RAG-06/08**: cấm model trả tiền trước CỔNG TRƯỚC AI nhưng đã mở model trong app khi cổng chưa đạt (F12:178, F16:155); quan hệ chưa ghi vào CHO (F13:95 giao việc ghi, chưa thấy làm [chưa đối chiếu CHO trọn]).
7. **Trùng ký hiệu dễ đọc nhầm** [ĐỌC]: L0–L10 = luồng (ROADMAP-DAY-DU) · L0–L9 = lát vNext (F03) · B0–B4 = phương án S4 (F04) · B0–B3 = bậc base core (F12) · B1–B4 = báo cáo lò luyện · R0–R12 (V3) · R0–R7 (F06) · R1–R22 (ca RAG, F09) · RC-0…6 · P1–P7 mặt phẳng · P1–P10 nguyên tắc CLAUDE · gói P (F07) · P0–P5 (case).
8. **Tệp 27/10 bị vượt nhanh**: F12:14 "serve chỉ dùng model giả; D-RAG-08 = 0 dòng mã" — đúng lúc viết, sai từ 27/10 22:15 (`9720b78`) [đối chiếu `git log`].

### 6.2 Giữa tài liệu và mã

1. `ROADMAP-DAY-DU.md` §5/§6 còn ghi P4 "0 dòng", "không `cmd/`, không CI", "không HTTP" (F16:212, F17:547) ↔ có `cmd/eais`, C0–C7, CI [đối chiếu B3 §3.2–3.3].
2. Dòng trạng thái ADR-0010 "ĐỀ XUẤT, chưa áp mã", ADR-0011 "Mã chưa viết", ADR-0012 "chưa có dòng mã" ↔ mã đã ở main (F03 F-038 :1695-1711; F17:410-412).
3. README "app KHÔNG có đường lai" ↔ `app.go:161-210` nối lai theo pack (F16:206) [đối chiếu B2 §3.2, B3 §3.1].
4. ADR-0016 "RAG chỉ áp bộ lọc được trao" ↔ RAG vẫn tự đọc vai (`visible(d, pr)`) (F17:551; F19:35) [đối chiếu B2 §3.2 bước 3, `rag.go:776-778`].
5. D-RAG-10 "hạn chờ 120 s" ↔ w-prov 600 s (F19:190).
6. Cờ `answer_model` / `hybrid_retrieval` có trong lõi nhưng **0 pack trong repo bật** ⇒ không ví dụ, không hồi quy cho D-RAG-03/06/08/09 (F16:216, F17:566).
7. Bot thật chạy binary từ w-prov, không truy về commit (F14:16, F16:25,262-270).
8. Sổ nợ 24/10 hẹn thêm `document_vectors` vào `Ready` khi nối lai; đã nối mà chưa thêm (F16:214) [khớp danh mục 6.4 "Ready kiểm 11/16 bảng" (B3)].

### 6.3 Kiểm "Jev thua luật"

Lệnh: `grep -nE -i 'jev|B0|B1 ' <20 tệp> | grep -iE 'thua|thắng|luật thuần|luật B1|/30'` (chạy ở `notes/eais`) → 9 dòng; đã đọc từng dòng.
- **0 tệp ghi "Jev thua luật".** Số đúng ở F04:176-182 và F15:63,90; khớp `git show f24c0e9:docs/ROADMAP-RAG.md` dòng 647-656 (B0 4 · B1 23 · B2/B3 24 · B4 25; "KHÔNG ĐẠT — B2 bớt 1/7 lỗi so với B1 (14 %)").
- Hai chỗ cần biết: F15:90 gọi B1 là **"luật B1"** — B1 là dò chỉ mục tất định, không phải luật thuần B0 (lệch chữ, không đảo kết luận). F04:426 "hiện thua 4 câu" là **Jev THAY rerank** (27 vs 31/36), một phép so khác, đúng.
- Lưu ý thêm trong F04:20,211: B1 bản đã chạy có lỗi đẩy câu số liệu sang tài liệu; bản sửa "ước ~21/30, **CHƯA ĐO**".

---

## 7. Quyết định đang treo (CHỜ chủ dự án)

| # | Câu | Nguồn |
|---|---|---|
| 1 | **Vai trò EAIS: A hẹp / B lò tham chiếu / C chứa hết** (khuyến nghị B) | F15:160-175 |
| 2 | **D-MVP-01** đổi đích MVP (chưa commit) | F16:155,227 |
| 3 | **D-RM-03** người nghiệp vụ thật ký độ chính xác — "Chưa có" | CHO dòng 38 (f24c0e9); F15:83; F12:167 |
| 4 | **D-RAG-02** vai ACL kho ≠ policy | F19:66; F04:26-30 |
| 5 | Xác thực bậc 1: khoá API theo principal hay OIDC (Q6 vNext) | F12:162; F13:114; F03:1990 |
| 6 | Bot chuyển `MODE=eais` khi D-RAG-08 xong | F12:163; F13:114 |
| 7 | 0a có nằm trong base core | F12:164; F13:121 |
| 8 | Đa tenant một tiến trình: B1 hay T4 | F12:165; F13:114 |
| 9 | Push 24 commit / tách việc case ra khỏi lõi trước | F12:166; F15:133; F14:14 |
| 10 | Postgres dùng một lần cho 221 test PG (phương án a) | F15:134 |
| 11 | "Đủ bằng chứng": bên thứ ba (PA-C) hay model tự host (PA-D) | F07:240,255; F10:159 |
| 12 | Khoá theo số chứng từ khi nạp · "1 490 lít" · thiết kế lại câu xác nhận (ADR-0009) | F07:256-258 |
| 13 | S6 dữ liệu có cấu trúc (bảng giá/tồn) — chạm lõi S6 | F11:99; F05:125 |
| 14 | Router S4 phương án (a)/(b)/(c) (ROADMAP-RAG §10.2) | F06:468 |
| 15 | W-G7 chi tiền + bộ chấm v2 khoá + chấm mù (D-G7-15/16) | F12:97; F17:405-407 |
| 16 | Chạy H6 / bộ 0a (BLOCKED: tệp ca không có trên máy) | F03:996-997, 1985; F16:122 |
| 17 | Q-P1-15 (cổng M4) | F16:152 |
| 18 | Đưa D-RAG-08 đường 2 vào EAIS (bước 10 KHONG-DAT ×3, cờ tắt) | F14:123; F20:95-97 |
| 19 | Mở RAG-8: cần P0 bộ câu nhiều bước của chính mình | F20:17-18,86 |
| — | Đã trả lời (để khỏi hỏi lại): LICENSE (Q4) — có `LICENSE` ở f24c0e9 [đối chiếu git ls-tree]; D-RM-04 = A (CHO dòng 36); Q1–Q5 của F01:825-839 bị D-RM-01/ADR-0013 vượt [SUY RA] | |

---

## 8. Chưa đọc / không chắc

- **Đã đọc trọn 20/20 tệp** (bảng §1). Ngoài danh sách chỉ mở: mục "Luồng" của B1 (§3), B2 (§3), B3 (đầu + §3), B4 (§3); danh mục học (§B, 3.10, T4, T6–T8, D–G); và bằng `git` ở repo EAIS: `git log -1 f24c0e9`, `git ls-tree f24c0e9 docs/adr/ core/ examples/` và gốc, `git show f24c0e9:docs/ROADMAP-DAY-DU.md` dòng 305-362, `git show f24c0e9:docs/CHO-QUYET-DINH.md` (grep các dòng D-RAG/D-AI/D-MVP/D-RM, dòng 60), `git show f24c0e9:docs/ROADMAP-RAG.md` dòng 640-660, `git log c4f6f6e..f24c0e9`.
- **Không chắc / chưa đối chiếu:**
  - Ánh xạ pha → ID danh mục học là của RN1 [SUY RA].
  - Lý do chi tiết của D-RM-01 (CHO dòng 29 chỉ đọc 200 ký tự đầu).
  - Nghĩa cũ "D-RAG-09 HYBRID" có trong CHO của w-prov không [chưa đối chiếu].
  - Lịch sử hội thoại của lớp viết lại lưu RAM hay PG ở w-prov (F16:71 nói RAM ở main) [chưa đối chiếu w-prov].
  - Hầu hết số trong các tệp (H1/H3/H4, 78,9 %, S7 87/92, test 2.462…) là số của tài liệu; RN1 không chạy lại.
  - Trục R0–R7 (F06) có bị bỏ chính thức không: chỉ suy từ việc không tệp nào sau 24/10 nhắc lại.
  - Tệp `…-audit-tinh-nang-M-mindset-0511.md` (thước 24 câu) không trong danh sách — chỉ biết qua F15:75-112.

---

## Phụ lục — Sổ ghi từng tệp (ghi ngay khi đọc)

### F01 `z-luannt-audit-eacl-2110.md` (860 dòng, 21/10, HEAD acd09c8)
- Tên thời đó là **EACL**; dòng dõi: QuânIT video → dịch vụ answer cũ (RAG Go+Python) → **Fuel/WIN** (19–20/10, chứng minh "lớp tất định thắng RAG-trung-tâm") → **EACL V3** (20/10 18:58: lớp kiểm soát cho app có sẵn, MVP Customer Ops Job A/B, Fuel lùi về benchmark R1) `:90-97` [ĐỌC].
- V3 đã duyệt: D-V3-00 (tên EACL, MVP Customer Ops, Fuel=R1), D-V3-09 (R2 chưa làm khi G7 còn đường găng) `:158-168`; gói R0 mơ hồ.
- Trạng thái 21/10: chỉ đường ĐỌC; route TOOL/WORKFLOW/AGENT trả FaultCode; không có `cmd/`, không HTTP server, không CI `:206-207`; W-G7 bị chặn `scorerFrozen=false` `:205`; 0/7 cổng độc lập `:595`; H1 89/104, H3 109/134 `:209`.
- F4: S4 (hiểu câu) là sàn — H1 13/15, H3 20/25 ca sai đầu tiên ở S4 → ADR-0010 (ĐỀ XUẤT lúc đó) `:249-255`; F5 lõi chung thực chất là lõi Fuel `:257-266`; F6 nửa "kiểm soát hành động" 0 dòng mã `:268-271`.
- Cổng: Fuel W-G1…W-G7 `:581-586`; V3 G1–G6 `:588-590`; R1…R12 (R2–R6 Customer Ops, R7 trích lõi, R8–R10 dùng lại, R11–12 hardening) `:665-682`.
- Khuyến nghị (ĐỀ XUẤT): **thu nhỏ thành kiến trúc tham chiếu + vài thư viện kiểm soát; treo giả thuyết platform**; Agent/MCP/queue BỎ khỏi MVP; RAG tài liệu khách HOÃN tới R3-08 đỏ `:665-682,726`. Q1–Q5 cho chủ dự án `:825-839`.
- Luồng hỏi lúc đó: model chỉ gọi ở `ask.go:520` (RAG/HYBRID) `:346`; không xác thực, Principal do bên gọi dựng `:338`.

### F02 `z-luannt-eais-vnext-2410.md` (1316 dòng, 24/10) — MASTER PROMPT giao agent, KHÔNG phải kết quả
- Là đề cương/prompt audit, mốc `3f1bf7e`, người soạn "không chạy code repo" `:4-7` [ĐỌC]. Số 2.398 test / H1 96/104, H3 122/134, H4 109/119 / smoke 21/21 là **repo-reported** `:296`.
- **Đổi tên/đổi định nghĩa:** "EAIS — Enterprise AI Integration Reference Architecture"; open-source reference architecture, fork / companion service, KHÔNG SaaS `:5-6,78-82,749-757`. Hai mode: A Integration (app giữ sự thật), B Self-managed `:84-88`; ba journey LEARN/FORK/COMPANION `:759-764`. Tên cũ "Enterprise AI Systems" thôi là định nghĩa mặc định `:1142,1150`.
- Pha audit A0→A7 (baseline → khảo cổ git → runtime → test → phân lớp → 5 showcase → so 3 phương án → kế hoạch migration) `:102-505`; cổng audit G-A0…G-A8 `:628-640`; cổng làm X8 G0…G7 (G6 thi công chỉ khi duyệt: PR1 tên → PR2 seam hợp đồng → PR3 tách RAG → PR4 tách Fuel → PR5 CRM companion → PR6 hướng dẫn fork) `:1212-1261`.
- 3 phương án: A giữ + docs; **B tách dần (giả thuyết mặc định)**; C viết lại sạch `:441-469`. "Không rewrite cho tới khi audit chứng minh" `:739`.
- Phân lớp đề xuất: base/core · modules (RAG là **module tuỳ chọn**) · adapters · examples · case-studies (**Fuel là case study**) · research `:766-807`. Cây thư mục đích `core/ modules/rag adapters/ examples/ case-studies/` `:811-906` [ĐỀ XUẤT, chưa đối chiếu mã — mã f24c0e9 KHÔNG có `modules/`, xem B1–B4 tên gói].
- 5 showcase: SME cơ khí kho/báo giá (B) · CRM companion (A) · inbox đa kênh + chat nội bộ (A) · Fuel xây dựng (B) · tài liệu B2B/SOP (RAG) `:410-428,1100-1134`.
- 11 luật giữ RAG (ACL trước truy hồi, không lùi im lặng, model tuỳ chọn, RAG chạy không cần Fuel…) `:536-551`.
- Luồng đích vẽ lại: QUERY · RAG + ingest riêng · COMMAND (UNKNOWN≠FAILED) · WORKFLOW · EVENT · HYBRID (RAG lỗi giữ phần số) · tenant provisioning `:920-1094`.
- Việc mở nêu tên: S4CS-02, H6 (holdout khoá), bộ 0a, R-01, M1 trace 78,9 %, RAG routing `:298-306`.

### F03 `z-luannt-eais-vnext-audit-2410/BAO-CAO.md` (2103 dòng, 24/10, mốc 3f1bf7e) — KẾT QUẢ audit vNext (trả lời F02)
- Phán quyết: **B′ = giữ + tách dần tại chỗ, KHÔNG viết lại; sửa 3 cổng mù TRƯỚC; sửa S4CS-02 rồi chạy H6 đúng 1 lần** `:19-26,1789-1798`. Điểm A 3,20 · B 3,90 · C 2,55 `:1787` [INFERRED trong tệp].
- **Kỷ nguyên git E0–E11** (20→24/10, 676 commit) `:149-162`: E1 WIN MVP chỉ QUERY/Fuel (G1–G7) → E2 V3 trên giấy (EACL, Customer Ops) → E3 đổi danh tính EACL, ADR-0009 → E4 D-RM-01 roadmap đầy đủ 2 chế độ + QuânIT 9 câu, D-RM-02 đổi lại EAIS → E5 D-MVP-00, M1 = vết + kho vết + `cmd/eais` + CI → E6 COMMAND C0–C7 (P1 153/157) → E7 sự thật dữ liệu/che bí mật/vết S8–S10 → E8 RAG (phiên bản, ACL trước IDF, S7 87/92, lai mặc định TẮT) → E9 vòng S4 (mang S4CS-02) → E10 Phase 0a (kho báo cáo, không reachable) → E11 hợp nhất.
- **"Hướng sản phẩm đổi 4 lần trong 4 ngày": EAIS → EACL/V3 → EAIS + roadmap đầy đủ → MVP trước → gộp; vNext là lần 5** `:168-169`.
- ADR ở HEAD `:190-201`: 0001 WIN (chưa ghi SUPERSEDED), 0005 G7 (chưa chạy), 0006 holdout, 0007 bộ chấm v2 ĐỀ XUẤT, 0009 cổng phán quyết, **0010 S4 "ĐỀ XUẤT chưa áp mã" nhưng mã đã vào main**, 0011 Phase 1 CHỐT, 0012 Phase 0a.
- Độ chín luồng ở 3f1bf7e `:302-312`: QUERY/HYBRID/COMMAND/INGEST REACHABLE+FAILURE_TESTED; RAG REACHABLE nhưng **app chỉ từ khoá + Extractive, lai/nhúng/model thật chỉ ở evals** `:517-519`; dự phòng S4 DEFINED không reachable `:309`; 0a không reachable `:310`; WORKFLOW/EVENT NOT_FOUND `:311`.
- Kernel vNext "đã tồn tại" (Principal, Policy, commands.Result, Evidence, traces.Record) `:1820-1832`; ranh giới module đề xuất `core/ modules/{query,rag,command,reports} adapters/ examples/ case-studies/fuel` `:1836-1846`.
- Lát L0–L9 + HOÃN dời thư mục `:1929-1941`; ADR đề xuất 0013–0017 `:1848-1856`; Q1–Q13 `:1983-1997`; G-A6 (≥2 miền) KHÔNG ĐẠT, chỉ 1 pack `:964,1517-1532`.
- Phát hiện then chốt: F-001 S4CS-02 tái hiện 7/7; F-014 cổng CI SKIP đỏ; F-017 nhúng gửi bản nháp; F-019 Load xoá fact khi nạp chỉ tài liệu; F-020 số RAG là số bộ đo; F-034 cổng so tên mù đổi oracle; F-039 chỉ H6/0a sạch `:1013-1748`.

### F04 `z-luannt-eais-jev-audit-2410.md` (439 dòng, 24/10, nhánh `rag/1-quyet-dinh` 9352182 gốc main 5ea3ae3)
- Câu hỏi đúng: "EAIS cần quyết định ngữ nghĩa nào mà phần mềm tất định chưa làm tốt" `:15`.
- **Số S4 trên bộ độc lập 64 câu (30 câu tri thức) — GHI ĐÚNG:** B0 4 · B1 dò chỉ mục 23 · B2/B3 (Jev) 24 · B4 (B1 rồi Jev) 25 /30; "chỉ bớt 1–2/7 lỗi, **không qua cổng khai trước (−30 % lỗi)**" → `NO_JEV_NOW` `:20,176-182,423` [ĐỌC]. KHÔNG có câu "Jev thua luật". Chữ "thua" duy nhất là **Jev THAY rerank 27/36 < rerank thật 31/36** `:22,248-249,270-272` — so sánh khác, đúng.
- Lưu ý trong tệp: B1 bản đã chạy có lỗi đẩy 9/9 câu số liệu sang tài liệu, bản sửa "ước ~21/30, CHƯA ĐO" `:20,201,211`.
- Phát hiện đắt nhất: 12/16 vai ACL kho thiếu trong policy ⇒ S5 chặn câu tri thức; số "7/92 câu S7 tới S8" trộn lỗi S4 với lỗi cấu hình vai `:26-28`.
- Quyết định đề xuất: GO D-RAG-02 (sửa vai), D-RAG-03 (bật B1) ; chấm đoạn bổ sung rerank = `RAG_JUDGE_EXPERIMENT` chế độ bóng; thay rerank = REJECT; L1 phân loại loại tin khi nạp = sau MVP `:30,352-359,419-426`.
- Ma trận L0–L10 (L0 nhận việc · L1 nạp tin · L2 S4 · L3 lệnh · L4 workflow · L5 event · L6 RAG · L7 kiểm soát · L8 chứng minh · L9 vận hành · L10 điều phối) `:95-109` — đây là đánh số LUỒNG của ROADMAP-DAY-DU, khác "L0–L7" của lò luyện và "L0–L9" lát của F03.
- Trạng thái lúc đó: app chạy luật S4 + từ khoá + model trích; IntentFallback "MỚI, tắt" `:117,124`.
- [đối chiếu B1 §3.1]: ở f24c0e9 S4 có `fallbackIntent` dò chỉ mục (`ask.go:149-153`, `du_phong_s4.go:87`) ⇒ B1 đã vào luồng (khi pack bật `knowledge_fallback`); Jev KHÔNG có (B1 §3.2: "(DECIDE) không nơi nào gọi").

### F05 `z-luannt-eais-rag-bao-cao-2410.md` (127 dòng, 24/10 sáng, nhánh `rag/0-viec` 8c72fe2→3733fe1)
- Báo cáo một lượt làm RAG (ROADMAP-RAG §6.7): (1) vết S6 đủ cho route tri thức — `RetrievalReport`, `traces.Why.Execute`; cố ý KHÔNG đếm tài liệu bị loại vì vai/phạm vi ("không có = không được xem") `:7-35`; (2) `restoreDiacritics` khôi phục dấu theo CẶP từ cho câu không dấu, chỉ đường lai `:37-75`; (3) `missingSections` "mục không tồn tại ⇒ im" `:77-99`; (4) bảng dài gom theo ngân sách — KHÔNG làm vì chưa có ca trượt `:101-103`.
- Phát hiện: ngưỡng rerank một mình không tách được "biết im"; luật chủ đề từ khoá không thêm gì khi đã có rerank `:79-82`.
- Bên thứ ba: embedding hết số dư 24/10 ~10:30 ⇒ đo động cơ thật bị chặn `:109`.
- [đối chiếu B2 §3.2]: `missingSections` (`rag.go:814-817,:1023`), `restoreDiacritics` (H4 `semantic.go:134-136`), "luật chủ đề bị bỏ khi MinScore>0" (`rag.go:818-820`) — **khớp, còn sống ở f24c0e9**.

### F06 `z-luannt-eais-rag-open-source-audit-2410.md` (479 dòng, 24/10, EAIS `rag/0-viec` 3733fe1) — phần so dự án ngoài: bỏ, chỉ lấy phần EAIS
- Kết luận: không tích hợp mã dự án ngoài; học vài ý tất định `:15-19,41-47`.
- RAG EAIS lúc đó `:21-24,59-63`: app chỉ từ khoá IDF (không phải BM25 `:88`) + `Extractive`; lai/nhúng/rerank/LLM chỉ ở `evals/rag`; nạp app chỉ Markdown; router S4 chỉ bắt từ khoá ⇒ "7/92 câu S7 tới S8" `:31`; nhúng gửi bản nháp ra ngoài `:30`.
- Số đo đã có `:121-123`: S7 độc lập top-3 87/92; lai động cơ thật 83/92 (chỉ evals); bộ giữ lại U3b 34→39/55.
- **Roadmap RAG gắn vào RAG-0…RAG-8 của `docs/ROADMAP-RAG.md`** `:381-394`: R0 nền+bộ giữ lại mới (RAG-0/5) → R1 toàn vẹn dữ liệu (RAG-1) → R2 cắt đoạn split-then-merge + cổng SC/BI (RAG-2) → (R4 truy hồi BM25/cue RAG-3/6, R6 vận hành RAG-7: công bố nguyên tử, tự nhúng, GC) → R5 sinh có căn cứ (RAG-4, cần chủ dự án) ; R3 adaptive, R7 nâng cao (RAG-8: graph, định tuyến thích ứng…) DEFER.
- Quyết định `:437-458`: KEEP lọc trước chấm, U3b, vector trong PG + cosine Go; IMPROVE chỉ nhúng bản căn cứ, công bố nguyên tử; REJECT chọn cắt bằng metric nội tại / LLM; DEFER pgvector, graph, OCR bằng LLM.
- Treo: router S4 phương án (a)/(b)/(c) "chủ dự án quyết (ROADMAP-RAG §10.2)" `:468`; nhà cung cấp embedding (hết số dư) `:466`; mở động cơ thật trong app = quyết định §9.3 `:390`.
- [đối chiếu B1/B2]: ở f24c0e9 app ĐÃ có đường lai (`semantic.go` hybrid, bật bằng pack `hybrid_retrieval`), embed trước khi nghe (B3 §3.1), ANSWER = `Model.Generate` bọc `answerFallback` (B1 §3.2), REWRITE `hoi_thoai.go` ⇒ "app chỉ từ khoá + Extractive" **ĐÃ BỊ THAY**. Nhúng bản nháp: B2 H1 `releasable` "bản nháp/chờ soát KHÔNG được gửi ra nhà cung cấp" ⇒ F-017 **đã sửa** [đối chiếu B2 §3.2 H1].

### F07 `z-luannt-eais-audit-mindset-2610.md` (455 dòng, 26/10 16:30, main local `71d0207` = v5 + gói P/E/R chưa gộp, I/M ở cây riêng)
- Chấm từng LUỒNG theo thước QuânIT (4 vấn đề lõi, cổng 9 câu, 7 bất biến, bảng test 20 dòng) `:5-11,31-43`: L3 Lệnh ✅ · L7 Kiểm soát ✅ · 0a báo cáo ngày ✅ nhưng **chưa nối app** · L2 Số liệu 🟡 (câu xác nhận 19/30 ca đỏ; kỳ không đọc được ⇒ hôm nay) · L1 Nạp 🟡 · **L6 RAG ❌ ở tầng trả lời — không biết im (54/69 bỏ đoạn đáp án vẫn trả lời; đúng 53 % trên bộ độc lập)** · L8 🟡 · L9 🟡 · cổng 9 câu câu 1/8 ❌ mọi luồng (không khách thật).
- Kết luận: mindset không sai; lỗi là "đoán im lặng" và "tất định trước áp quá phạm vi" ở đúng chỗ "đoạn có trả lời câu hỏi không" `:45-53`.
- Gói việc đang chạy 26/10: P (câu lai chỉ tra vế tri thức), E (bộ đo: E1 cổng hồi quy theo tên, E2 chấm số theo giá trị, E5 cặp đối chứng, E7 đường model), R (PDF, trích nhiều đoạn, `ten`), I (nạp: thiếu tệp, cộng đôi), M (kỳ thời gian, vết S4), O (vết lượt bị từ chối, bộ đếm — chưa làm) `:12-15,188-216`.
- 4 câu treo cho chủ dự án `:254-258`: (1) bên thứ ba hay model tự host cho "đủ bằng chứng"; (2) khoá theo số chứng từ khi nạp; (3) "1 490 lít"; (4) thiết kế lại câu xác nhận thành đợt riêng.
- Biết im PA-A (loại con số tiền/%/lần — tất định) → PA-B (ý định không an toàn) → PA-C (model chấm đoạn chế độ bóng, cần duyệt) → PA-D (rerank tự host) `:316-325,369-405`.
- Thứ tự giao gói S-A, S-G1, S-PACK, S-DEPS, S-NHAN; PA-C chờ duyệt `:446-455`. Lệch wiring app (nhớ 3 lượt) vs bộ đo (5 lượt) `:346-351`.
- D-RAG-06: lớp viết lại câu hỏi bằng model, "chỉ khi bật" `:111` [đối chiếu B1 §3.2: REWRITE ở `hoi_thoai.go:106`, bật khi pack `knowledge_fallback` + env — **khớp**]. 0a [đối chiếu B3 §0: `execution/reports` 0 importer — **vẫn chưa nối ở f24c0e9**]. "Model chấm đoạn" [B1 §3.2: không có vai DECIDE được gọi — **chưa có**].

### F08 `z-luannt-eais-audit-tinh-nang-2610.md` (330 dòng, 26/10, HEAD c4f6f6e + v5 chưa commit)
- Vỏ kiểm soát chạy đúng (tenant/RLS FORCE 16/16, quyền trước đọc, vết bền, C0–C7 đúng một lần, 0 lời gọi model route số) `:22-26`; hỏng ở "hiểu đúng và nói đúng": 7 lỗi trả sai mà tự tin (kỳ ⇒ hôm nay; CALC dự án; thiếu tệp xoá im lặng; cộng đôi; RAG ~53–55 % đúng; điểm từ khoá không tách bẫy; sai nghĩa) `:28-38`.
- v5 hồi quy H1 96→95, H3 122→121, H4 109→108 vì luật "từ chung" + tách câu nhiều ý chạy cho mọi pack; cổng 2.530 test không chấm H1/H3/H4 `:40-44`.
- **Nấc RAG-0…RAG-8 (của `docs/ROADMAP-RAG.md`)** `:166-178`: RAG-0 ĐẠT theo chữ; RAG-1..RAG-6 MỘT PHẦN; RAG-7 CHƯA; RAG-8 CHƯA (đúng: chưa cần). "Đã làm RAG-6 khi RAG-1 chưa đạt (vượt luật nấc sau mở khi nấc trước đạt)" `:176`. Thực chất "RAG-4 một phần" `:47`.
- **Case study RC-0…RC-6, còn 6 cổng tới "RA"** `:180-191` (RC-0 hợp đồng+kho; RC-1 bộ giữ lại mới phủ R1–R22; RC-2 `serve` chạy pack ví dụ + D-RAG-02; RC-2b kiểm "đoạn trả lời câu hỏi" mọi đường; RC-3 nạp kho công khai qua app; RC-5 baseline + chạy một lần). Ca R1–R22: 13 ĐẠT, 5 TRƯỢT, 4 MỘT PHẦN — "ca kiểm soát tất định đạt, ca hiểu câu / biết im trượt" `:191`.
- Đổi mã quyết định D-RAG-04 → **D-RAG-06** (lớp viết lại) `:5-6`; README :307 lệch: đường model duy nhất là lớp viết lại D-RAG-06 (cần pack `knowledge_fallback` + `EAIS_REWRITE_PROVIDER`) `:200`; tính năng v5 (dò kho, viết lại) chưa chạy qua `serve` vì pack ví dụ thiếu `sources.yaml` `:91`.
- 0a: R-01 ĐÃ SỬA (14.700 thao tác 0 lỗi 40P01) nhưng vẫn CHƯA nối app `:82`.
- Thứ tự việc A (chặn hồi quy trước commit v5) → B (lỗi trả sai tự tin) → C (RAG: S9 miễn số câu hỏi, bộ đo, cặp đối chứng, trích nhiều đoạn, BM25, chấm đoạn bằng model — cần quyết bên thứ ba) → D vận hành → E dọn tệp `:287-318`. §7 đề xuất LƯU TRỮ vnext-2410, vnext-audit, rag-bao-cao, rag-audit-nghiep-vu-v1 `:255` (⇒ các tệp đó bị coi là cũ từ 26/10).

### F09 `z-luannt-eais-plan-rag-crm-2610.md` (396 dòng, 26/10, main c4f6f6e) — PLAN case study RAG (ưu tiên 1) + CRM (ưu tiên 2)
- Nguồn tự nêu: **ADR-0013 (định nghĩa sản phẩm), ADR-0015 (ranh giới module)** như đã có; "EAIS hôm nay là kiến trúc tham chiếu: lõi kiểm soát + module QUERY/RAG + ví dụ/case study (ADR-0013)" `:8,15` ⇒ vNext B′ đã được duyệt và thi công một phần trước 26/10 [SUY RA].
- Năm lớp ADR-0015: Lõi `core/contracts, core/decimal, core/policy, core/tenant/meta, observability/traces`; Module QUERY `core/pipeline, intelligence/{intent,router}, data/*, reliability/validation`; Module RAG `intelligence/rag`; Adapter `platform/pgstore, intelligence/models, cmd/eais`; Ví dụ `examples/01-knowledge-base, examples/02-sme-minimal, tenants/construction` `:76-86` — ranh giới theo NHÃN, thư mục KHÔNG dời (khớp B′ "dời sau cùng").
- Chặn lớn nhất là ROUTER S4, không phải truy hồi: S7 top-3 83/92 nhưng 7/92 tới S8 `:19-20`.
- Thăm dò 26 ca lỗi RAG production: 16 ĐẠT / 10 TRƯỢT ở c4f6f6e → bản v5 23/26 `:21-28,221-241,365`. Lỗ nặng nhất: trả lời TỰ TIN có trích dẫn nhưng SAI câu hỏi (P01, P16, P11/P17, P21) `:23-28`.
- **Bước RC-0…RC-6 (thứ tự bắt buộc, cổng nhị phân, ánh xạ nấc RAG)** `:264-273`: RC-0 job+kho+hợp đồng (RAG-0) → RC-1 bộ giữ lại MỚI (RAG-0) → RC-2 câu tri thức tới được RAG trong app: bật `KnowledgeProbe` sau cờ + D-RAG-02 (RAG-3/4) → RC-2b cổng "đoạn có trả lời câu hỏi không" (RAG-4) → RC-3 nạp PDF công khai qua app (RAG-1/2) → RC-4 bật đường lai trong app (RAG-6, tuỳ quyết định) → RC-5 chạy bộ giữ lại MỘT lần, thắng 2 baseline = "case study RAG RA" (RAG-5) → RC-6 đóng gói (RAG-7 một phần).
- Quyết định cần trước RC-2: D1 kho chính; D2 = D-RAG-03 bật dự phòng S4; D3 = D-RAG-02 vai; D4 mở model thật/đường lai trong app; D5 F-021 `:281-287`.
- CRM: luật cứng 26/10 — hệ CRM nội bộ chỉ là nguồn tham khảo đọc, EAIS không một chữ nào về nó; làm sau RAG; điều kiện Q6 xác thực thật + seam lệnh ghi qua HTTP `:307-322`.
- §10 kết quả v5 (40 tệp CHƯA commit lúc viết): đã đưa lớp luật biết im / câu dẫn / khử trùng / cổng nạp chặn câu lệnh / lọc thuộc tính / tách nhiều ý / mốc thời gian / **lớp viết lại D-RAG-06** / dò kho D-RAG-03 / `eais gaps` `:334-358`. Bộ giữ lại 60 câu: main 21 → luật 30 → +model viết lại 32 `:368`; biết im vẫn yếu nhất 8/15 `:370,375`.
- [đối chiếu B1 §3.1–3.2]: `fallbackIntent`/dò chỉ mục, `rewrite` `hoi_thoai.go`, `confirmClaims`, lọc `AsksOf` ở S7, `sameLead` có ở f24c0e9 ⇒ v5 **đã vào main**. Bước "đoạn có trả lời câu hỏi không" bằng model: KHÔNG có vai đó trong mã (B1: DECIDE không gọi).

### F10 `z-luannt-eais-v6-gia-tri-2610.md` (245 dòng, 26–27/10) — đợt v6: rút giá trị + đo từng món
- Giao thức khai trước, gói E/P/R/I/M/O/H, thứ tự gộp E → P → R → I → M → O, món không có lợi đo được thì BỎ `:5-48`.
- Quyết từng món `:54-75`: giữ P1a/P1b/P2/P4, E1–E6, R P-1/P-3, R2, R4, R5; **bỏ** P3 (kiểm "đoạn trả lời câu hỏi" bằng độ phủ từ), R1 BM25, R P-2 (ưu tiên mục nêu tên — do bộ đo sai nhãn).
- **Gốc lỗi RAG biết im** `:154-159`: "thiếu trường 'đủ bằng chứng' (evidence_sufficiency) — một quyết định cổng năng lực đang ĐÓNG, không phải lỗi mã"; app cấm nhúng/xếp lại/model sinh theo **D-AI-00, D-AI-02** `:158`; bằng chứng để mở đã đủ theo luật P7.
- L2: 19/30 ca đỏ là câu xác nhận (ADR-0009) `:183`; "năm ngoái" ⇒ hôm nay `:189`.
- Soát độc lập lượt 1–2: P/R/M KHONG-DAT nhiều lần (P1: S9 miễn mọi số người hỏi gõ ⇒ model thật xác nhận số SAI vẫn RESOLVED) `:86-135`.
- 27/10: M lượt 2 + **D-RAG-09** (HYBRID số liệu trống vẫn nối quy trình) `:212-241`; cổng 2.592 test; còn: soát lượt 3 ⇒ commit P → R → E → I → M lên main ở máy (không push) ⇒ holdout-2610b chạy một lần `:245`.
- [chưa đối chiếu từng món với f24c0e9; B1 §3.1: `ask.go:700-704` thoát sớm câu đòi LƯỢNG, `:739-742` HYBRID giữ phần số, `:754-785` lọc đoạn `AsksOf` — phù hợp P/R đã vào main].

### F11 `z-luannt-eais-rag-audit-nghiep-vu-v1.md` (388 dòng, 23/10 tối, nhánh `rag/0-viec` 39fbfa2) — audit nghiệp vụ RAG trên 3 bot cũ (1 công khai + 2 dữ liệu khách)
- Phần dữ liệu khách (2 bot, Phụ lục B `:224-388`) và từng câu (Phụ lục A `:113-222`): **phần case/ngoại lệ, bỏ**.
- Kết luận mang tính roadmap `:17-33,53-72`: con số chung trộn 3 loại câu; phần lớn câu của bot thương mại KHÔNG phải câu RAG mà là **dữ liệu có cấu trúc** (giá/tồn/liệt kê/tính) ⇒ "EAIS MVP không có đường dữ liệu có cấu trúc cho bảng giá/tồn" — việc của tầng dữ liệu + S6, không phải sửa RAG. Lỗi RAG số 1 = **cắt đoạn mỗi dòng một đoạn** ⇒ U3b (đường dẫn mục).
- Định nghĩa ĐẠT từng thành phần (nạp, cắt, S2, S4/S5, quyền, S6, phiên bản, S8, S9, S10, bộ ca) `:35-51`: chỉ "Quyền/tenant" ĐẠT.
- Thứ tự việc `:91-102`: bộ ca chặt → U3b → lexicon theo miền → pack theo miền → **bảng giá/tồn thành dữ liệu có cấu trúc (chạm lõi S6, CẦN chủ dự án)** → S8/S9 → vá kiểm capability nhánh "không khớp ý định" (lỗ an ninh core, CẦN quyết) → động cơ thật trên dữ liệu khách (CẦN quyết).
- Ghi chú lịch sử: đây là gốc của quyết định "S6 dữ liệu có cấu trúc" còn treo ở F05 `:125` và F06 `:451`. [chưa đối chiếu: đường "dữ liệu có cấu trúc cho bảng giá" — B1–B4 không nêu; S6 SQL ở f24c0e9 là `Metrics.Query` trên `Facts` số theo ngày (B1 §3.1) ⇒ chưa có đường bảng giá/tồn tổng quát].

### F12 `z-luannt-eais-audit-luong-tier-2710.md` (198 dòng, 27/10, cây pr2 = main 71d0207 + gói chưa commit) — **gốc khái niệm "base core"**
- Hiện trạng 27/10 `:8-21`: lõi Ask S0–S10 đủ 11 chặng, 7 route chạy; serve **chỉ model giả Extractive**, D-RAG-08 = 0 dòng mã `:14`; tri thức trên serve chỉ markdown + từ khoá `:16`; 1 lệnh chỉ tạo `:17`; token dev loopback `:18`; PG tmpfs `:19`; **MVP M1–M5 CHƯA RA** (M1 78,9 % < 90 %; M2 BLOCKED; M3/M4/M5 chưa đạt) `:20`; **bot Zalo thật chạy VÒNG QUA EAIS (cầu `MODE=llm`)** `:21`.
- Mã có mà chưa nối: `execution/reports`, Semantic/Embedder/Reranker, Decide, Messages, `rag.Collect`, `Ask.Replay`, examples 01/02 `:23-29`.
- **Tier T1–T5** `:50-58`: T1 hỏng âm thầm/né kiểm soát · T2 base core (một DN, một kênh) · T3 nghiệm thu (M1–M5) · T4 mở rộng nền tảng (workflow Phase 2, event Phase 3, đa tenant 4a/4c/4d, connector Phase 8, HA Phase 9) · T5 đích xa (Agent Phase 7, sổ vòng đời model, Tool Gateway, Phase 10).
- Việc T1-1…T1-7 `:64-72` (giữ của = commit P/R/E/I/M/D-RAG-09; ghi chú suy luận tới câu trả lời; S9 đối số mọi đoạn; che bí mật; nguồn chat gửi lại/đính chính/kế hoạch; **cầu chat vào repo + cổng phủ**; một nguồn trạng thái). T2-1…T2-7 `:76-84` (xác thực thật; **S8 sinh câu D-RAG-08 + trả lời chung có nhãn + lịch sử PG**; pack chỉ-tài-liệu; vận hành tối thiểu; lệnh dùng được; nạp sống; 0a nối app).
- **Kế hoạch base core B0–B3** `:147-152`: B0 giữ của + đóng lỗi âm thầm (2–3 ngày) → B1 một DN một kênh có tài liệu, E2E Zalo → chat-crm → cầu `eais` → `/v1/ask` (1–2 tuần) → B2 dữ liệu sống → B3 nghiệm thu MVP. T4/T5 KHÔNG làm trong base core `:154`.
- Khớp chốt chủ dự án "dùng LLM thuần vài hôm rồi mới phân tích" `:156-158`.
- 6 quyết định treo `:160-169`: xác thực bậc 1; bot chuyển `MODE=eais` khi D-RAG-08 xong; 0a có trong base core; đa tenant một tiến trình; push GitHub; người nghiệp vụ thật. Đang chạy theo quyết định suy diễn: D-RAG-09, Q-P1-10.
- Mâu thuẫn: **D-AI-00 cấm model trả tiền trước CỔNG TRƯỚC AI, nhưng D-RAG-06/08 mở model trong app khi cổng chưa đạt** `:178`.
- [đối chiếu B1 §3.2 + B4 §3.1]: ở f24c0e9 ANSWER = `Model.Generate` bọc `answerFallback` ⇒ D-RAG-08 **đã có mã**; `cmd/chatbridge` **đã vào repo** (B4 sổ cái 2A) ⇒ T1-6 phần "vào repo" xong; cầu vẫn có đường `MODE=llm` mặc định đi vòng lõi (B4 §3.1 dòng 6) ⇒ phần "bot đi qua EAIS" CHƯA trọn. `execution/reports` vẫn 0 importer (B3 §0).

### F13 `z-luannt-eais-base-core-plan-2710.md` (195 dòng, 27/10) — PLAN base core B0 → B3 (chủ dự án duyệt 27/10 "bắt đầu làm ngầm" `:19`)
- Mục tiêu: một DN, một kênh dùng EAIS hằng ngày; trả lời có trích dẫn HOẶC **trả lời chung có nhãn**; vết đủ; không hỏng âm thầm `:17`.
- Ràng buộc máy ép: ≤2 agent, worktree giao nhau 0, `cong.sh` rc 0, soát = phiên riêng không Edit, `TestKhongTenHangTrongMa` `:21-31`.
- **B0** `:33-103`: Đợt 1 soát lượt 3 (R3) ∥ T1-6 cầu chat vào repo (13 mục soát + cổng phủ `cmd/chatbridge`); Đợt 2 commit lần lượt P → R → E → I → M → D-RAG-09 → cầu; Đợt 3 TDD T1-4 bí mật, T1-5 nguồn chat, T1-2 nhãn suy luận, T1-3 S9 đúng đoạn; Đợt 4 T1-7 STATUS sinh từ lệnh + ghi quan hệ D-AI-00 với D-RAG-06/08 vào CHO. Cổng ra B0 `:97-103`.
- **B1** (phác) `:105-114`: T2-1 khoá API theo principal, bỏ `-dev`; **T2-2 S8 sinh câu D-RAG-08 + trả lời chung gắn nhãn + lịch sử PG + cầu chuyển `MODE=eais`**; T2-3 pack chỉ-tài-liệu + pdf/txt/docx + API tải; T2-4 vận hành. Mặc định nếu chủ dự án không trả lời: khoá API; chuyển `eais` khi D-RAG-08 qua soát; đa tenant để T4 `:114`.
- **B2/B3** `:116-127`: B2 lệnh đọc/đổi trạng thái, nạp gia tăng + connector, 0a (chờ phạm vi); B3 cổng trước AI từng chặng, M1 ≥90 %, bộ chấm v2, holdout-2610b, người nghiệp vụ.
- §8–§9 nhánh tenant khách (KO-1…KO-6, K1–K6) `:160-195`: **phần case/ngoại lệ, bỏ** — chỉ ghi: đây là chỗ tenant khách đầu tiên chen vào lộ trình base core ngay 27/10 tối; KO-3 = định tuyến THEO PHÒNG ở cầu, KO-5a = D-RAG-08 model ở S8 trong `serve` `:172,188`.
- [đối chiếu B3 §3.6 + B4]: `serve` vẫn bắt `-dev`, token dev (B3 §3.6 "Không có cơ chế xác thực cho môi trường thật") ⇒ **T2-1 CHƯA làm**; cầu định tuyến theo phòng EAIS_ROOMS (B4 §3.1 dòng 4) ⇒ KO-3 có; ANSWER model có ⇒ T2-2 phần S8 có; lịch sử hội thoại: B1 §3.3 "`History` chỉ khác nil khi lớp viết lại bật" [chưa đối chiếu có lưu PG hay RAM].

### F14 `z-luannt-eais-lich-su-phat-trien-0511.md` (237 dòng, 05/11, bản 2 đã soát) — **xương sống dòng thời gian**
- Mốc `:6-16`: commit đầu `d70ebc8`/`977168c` 20/10 10:43; **main = `f24c0e9` 30/10 12:07** ("D-RAG-09 — combo embedding/rerank/LLM theo vai, bật theo pack"); `origin/main` = `c4f6f6e` 25/10 ⇒ **24 commit chưa push** (6 lõi chung 26–27/10 + 18 cho tenant thật); w-prov: 36 tệp .go sửa (+1.938/−205) + 42 tệp mới CHƯA commit; **bot thật chạy binary dựng từ w-prov, không truy được về commit** `:16`.
- Một trang `:35-45`: 19–20/10 RA ĐỜI (WIN MVP, chỉ QUERY, Fuel, G1–G7) → 20–24/10 NỞ RA (7 mặt phẳng, 11 luồng, Phase 0–10, đổi tên 4 lần, 355 commit ngày 23/10) → 24–25/10 THU LẠI (audit vNext ⇒ ADR-0013, Fuel xuống case study, push c4f6f6e) → 26–30/10 RAG v5 + gói P/R/E/I rồi ÁP CHO TENANT THẬT (mở model S8, cầu, cầu lai, ảnh, truy hồi lai) → 31/10–05/11 vá ở w-prov ⇒ dừng case để audit lại.
- Định nghĩa đầu tiên: WIN MVP — Enterprise Truth & Routing Proof, chỉ QUERY, 7 cổng `:53-55`; tài liệu nền: `CLAUDE.md` P1–P10 + S0–S10, `01-architecture.md` (QUERY/COMMAND/EVENT; S0–S10/C0–C7/E0–E6), `05-master-roadmap.md` Phase 0–10, 422 REQ `:56-58`.
- **Tên 4 lần** `:65-75`: EAIS (Enterprise AI Systems) 20/10 → EACL 20/10 18:58 → D-RM-01 roadmap phạm vi rộng nhất (7 mặt phẳng P1–P7, luồng L0–L10, chế độ A/B, QuânIT 9 câu) 21/10 18:03 → D-RM-02 về lại EAIS 21/10 18:06–19:19 → **ADR-0013 24/10 16:29** "Enterprise AI Integration Reference Architecture". `CLAUDE.md` §9 vẫn "Platform"; ROADMAP-DAY-DU §0 còn "phạm vi rộng nhất" `:75`.
- Đợt 20–25/10 `:79-87`: 22/10 `cmd/eais` + CI PG + ADR-0011 Phase 1 + ADR-0012 Phase 0a + ROADMAP-RAG/D-RAG-00 + **D-MVP-00 (MVP 5 khối M1–M5)**; 24/10 gộp 20 nhánh (D-RAG-05) ⇒ 3f1bf7e; 24/10 chiều audit vNext ⇒ **ADR-0013…0017, lát L1 cổng, L2 S4CS-02, L3 tài liệu + MIT, L4 `core/policy` + hết tên hãng, L5 Fuel xuống case study + `examples/02-sme-minimal`, L6 ranh giới RAG**; 25/10 gộp vNext `b1d160c`, CI GitHub xanh `7339ff4`, `c4f6f6e` (cuối đã push).
- Đợt tenant thật `:97-107`: `71d0207` RAG v5 · 27/10 P/R/E/I + **D-AI-05, D-RAG-07, D-RAG-08** · `cmd/chatbridge` · **S8 sinh câu bằng model theo pack (D-RAG-08 đường 1)** · 28/10 **cầu lai = D-RAG-08 đường 2 làm Ở CẦU, ngoài luồng hỏi EAIS** · 29/10 đường ảnh ở cầu · 30/10 **D-RAG-09 truy hồi lai bật theo pack** (`f24c0e9`).
- Vận hành case `:114-123` — phần case, bỏ chi tiết; chỉ giữ: 28/10 cùng 10 câu thật EAIS 0/10 vs model thuần 6/10; 29/10 chủ dự án quyết **giữ EAIS gác trước**; 04/11 lộ trình L (0a–12); 05/11 bước 10 KHONG-DAT ×3 → **tạm dừng case để audit lại EAIS**.
- **Gốc G1–G4** `:127-132`: G1 lời giải đã quyết (D-RAG-08 đường 2) làm NGOÀI hệ, không đưa về; G2 thứ tự sai (đưa đường 2 vào EAIS ở bước 10 sau tinh chỉnh); G3 đo không cùng câu; G4 luật "2 vòng" bị vượt.
- Hiện tại `:141-159`: L1/L2/L3/L6 có mã đầu–cuối; **L4 WORKFLOW, L5 EVENT 0 mã**; **MVP M1–M5: 0/5**; 3 vai model bật theo pack, **0 pack trong repo bật `answer_model`/`hybrid_retrieval`**; chưa xác thực thật, ngân sách, backup/HA, đa tenant. Định nghĩa lệch: ADR-0013 "tham chiếu" vs CLAUDE §9 "Platform"; MVP trên giấy là Fuel (chế độ B) còn việc thật là bot tri thức một tenant `:155-156`.
- Bốn luồng đầu–cuối (a) số liệu (b) RAG (c) lệnh C0–C7 (d) nạp `:191-198` [đối chiếu B1 §3.1, B3 §3.2–3.4 — khớp]. Mức hiểu 6.280/35.944 dòng (17,5 %) `:216`. Dừng mọi dịch vụ 05/11 15:58, bot khách tắt `:235-237`.

### F15 `z-luannt-eais-audit-roadmap-tich-hop-0511.md` (183 dòng, 05/11, main f24c0e9 đọc bằng `git show`) — ĐỀ XUẤT "một lò, ba tầng", chưa soát độc lập `:13,183`
- **Tệp roadmap trong repo và hiệu lực** `:41-52`: `docs/ROADMAP.md` (2.214 dòng) không còn hiện hành từ tối 21/10; **`docs/ROADMAP-DAY-DU.md` HIỆN HÀNH từ 21/10 (D-RM-01) nhưng định nghĩa §1 bị ADR-0013 thay, cột trạng thái §6 không cập nhật sau 21/10**; `docs/ROADMAP-RAG.md` ĐỀ XUẤT, thứ tự bị D-RAG-01/04/05 thay, có nấc RAG-0…RAG-8; `docs/05-master-roadmap.md` lịch sử (Phase 0–10 gốc 20/10); **ADR-0013 = định nghĩa hiện hành**; STATUS commit cuối 25/10. ⇒ "không tài liệu nào phản ánh 26/10–05/11".
- 8 chủ đề × mindset/roadmap/mã `:58-67`: Agentic RAG = RAG-8 + Phase 7, **0 dòng mã, đúng chủ ý**; Agent Verification mạnh quy trình thiếu số đo; Tool tất định C0–C7 mạnh nhất; Model routing một phần (S4/S5 tất định, 3 vai bật theo pack+env); Retrieval mạnh (RRF+rerank+pgvector+viết lại, 0 pack bật); Evidence mạnh; Compute một phần (đếm token, không tiền/ngân sách/cache); Train 0, đúng chủ ý.
- **Jev ghi ĐÚNG** `:63,90`: Jev 24/30 > B1 23/30, B0 4/30, B4 25/30, không qua cổng −30 % ⇒ NO_JEV_NOW ("sửa theo soát O2 05/11"). Lưu ý chữ `:90` gọi "luật B1" — B1 là dò chỉ mục tất định, không phải luật thuần (B0) [lệch chữ nhỏ, không đảo kết luận].
- **Chấm 24 câu (thước M)**: ĐẠT 11 · KHÔNG ĐẠT 12 · CHƯA CHẤM 1; MVP 0/5 `:75-112`.
- **Roadmap tích hợp ĐỀ XUẤT** `:116-156`: Tầng 1 lõi kiểm soát (giữ nguyên, ADR-0013) · Tầng 2 **8 đường module V/T/R/E/C/M/A/L**, mỗi đường có nấc, mở nấc qua cổng chung Q1–Q5 + P7/§19 · Tầng 3 case study = nơi luyện · NGOÀI: learning-with/OmniHub/CLAUDE.md chỉ cấp mindset. **Giai đoạn 0** (0.1 đưa 24 commit qua CI sau khi tách việc case ra khỏi lõi; 0.2 chạy 221 test PG trên Postgres dùng một lần; 0.3 STATUS; 0.4 soát mù; 0.5 pass^3 + chi phí/câu ĐẠT; 0.6 bộ đếm đường "tắt mềm"; 0.7 đồng ý tenant) — **chưa mở nấc mới nào tới khi 0.1–0.5 xong** `:130-139,174`. Thứ tự mặc định V,C → E → R/T → M,A,L `:155`.
- Quyết định treo: **A/B/C vai trò EAIS** (khuyến nghị B "lò tham chiếu") `:160-175`; phương án (a) Postgres dùng một lần đang chờ `:134`.

### F16 `z-luannt-eais-audit-tinh-nang-E-kiem-ke-0511.md` (299 dòng, 05/11, f24c0e9; soát độc lập DAT kèm sửa `:294-299`)
- Kiểm kê theo **mặt phẳng P1–P7 × luồng L1–L9** (đúng khung ROADMAP-DAY-DU): P1·L1 dữ liệu `:32-47` · P3·L2 QUERY `:49-71` · P4·L3/L4/L5 `:73-81` · P2·L6 RAG `:83-97` · P5·L7 kiểm soát `:99-113` · P6·L8 chứng minh `:115-126` · P7·L9 vận hành `:128-141`.
- Mười dòng chính `:15-26`: test 2.462 tên — 2.236/1/225 (221 skip vì không PG; fail = môi trường); luồng có mã đầu–cuối L1/L2/L3(1 tool)/L6; **L4 WORKFLOW, L5 EVENT KHÔNG CÓ**; **MVP 0/5**; 3 vai model bật theo pack+env, 0 pack repo bật; xác thực thật/hạn mức/ngân sách/backup/HA KHÔNG CÓ; 24 commit chưa qua CI; **bot 18580 chạy mã ngoài main (`POST /v1/evidence`)**.
- **MVP M1–M5 = định nghĩa trong `docs/ROADMAP-DAY-DU.md` §5b :313-317** `:145-155`: M1 app + vết (smoke + đọc vết ≥ 90 %) · M2 báo cáo ngày 0a · M3 hỏi số đúng nghĩa 0b (H4, dòng S3–S7/S9) · M4 chênh lệch → đúng một phiếu · M5 CỔNG TRƯỚC AI ĐẠT. Tất cả **CHƯA**. "Model đã vào app trước khi M5 đạt" `:155`.
- **D-MVP-01 (ĐỀ XUẤT 30/10, CHƯA commit, CHƯA quyết)**: đổi đích MVP = M1 + M5 + nền vận hành + quy trình tri thức của tenant thật; dời M2–M4 `:155,227`. **D-RAG-10 (đã quyết 02/11)** chỉ có ở CHO trong w-prov ⇒ hai bản CHO lệch nhau `:258`.
- D-RAG-07 = model chấm đoạn chế độ bóng, CHỈ ĐO, không vào app `:97`; D-AI-05 vòng hẹp S4 chưa làm `:55` (sửa bằng chứng ở `:296`).
- Ngoài main: 24 commit (RAG v5+P/R/E/I · cầu chat · S8 model + S9 đối tượng · truy hồi lai · quyết định) `:231-239`; w-prov 84 mục: `/v1/evidence`, `answer_mode bang_chung_va_kien_thuc_nghe`, 9 khoá pack mới, `Claim.Kind`, S9 theo kiểu ý, `number_kinds` `:243-258`.
- Tài liệu lệch mã 13 chỗ `:201-217` (README "KHÔNG có đường lai" vs đã nối; ROADMAP-DAY-DU :86,89,180,207 "P4 0 dòng, không cmd/, không CI"; ADR-0010/0011 dòng trạng thái cũ…).
- [đối chiếu B1 §3.3, B3 §3.6]: w-prov `answer_mode`, `TypedClaims`, `/v1/evidence` — **khớp** (B1, B3 đọc cùng cây).

### F17 `z-luannt-eais-ban-do-module-0511.md` (621 dòng, 05/11, f24c0e9, agent chỉ đọc) — bản đồ 41 package + tóm tài liệu repo
- Độ phủ tự đo: 10 gói đọc / 7 một phần / 24 lướt; 6.280/35.944 dòng (17,5 %); 0 dòng test `:11-27`.
- Lớp đích theo ADR-0015 §5 ghi cho từng gói `:52-94` (lõi: `core/policy`, `core/tenant/meta`, `core/contracts`, `core/decimal`, `observability/traces`; module query; module rag; module command; module reports; adapter; ứng dụng; case study `win/*`) — **cây thư mục CHƯA dời** (ADR-0015:5-6,74-75) `:415`.
- Bốn đường đầu–cuối (a)(b)(c)(d) với tệp:dòng `:270-376` — [đối chiếu B1 §3.1, B2 §3.2, B3 §3.2–3.4: **khớp số dòng** (ask.go:118, 123-127, 134-136, 138-140, 146-147, 251, 700-704, 789-793; server.go:251-261…)].
- **Bảng ADR 0001–0017 và trạng thái hiện hành** `:401-417`: 0001 phần "chỉ QUERY" bị 0013 thay; 0002 TẠM; 0005 ĐÃ DUYỆT (G7 CHẶN); 0006 CHỐT; 0007 ĐỀ XUẤT chưa làm; 0008 CHỐT TẠM; 0009 CHỐT + KHOÁ 22/10; 0010 mã ở main, KHOÁ sau vòng 3, dòng "ĐỀ XUẤT" lỗi thời; 0011 CHỐT 22/10; 0012 ĐỀ XUẤT, mã ở main chưa nối binary; **0013 CHẤP NHẬN 24/10; 0014 CHẤP NHẬN (cổng trước tách sau); 0015 CHẤP NHẬN (5 lớp, luật ≥2 miền), cây chưa dời; 0016 CHẤP NHẬN, thi công một phần; 0017 CHẤP NHẬN + đã thi công**. ADR-0003/0004 không có tệp.
- **ROADMAP-DAY-DU** `:419-442`: luồng **L0–L10** (L0 cổng QuânIT 9 câu → hợp đồng → chọn A/B → lát mỏng; L1 nạp 10 bước; L2 S0–S10; L3 COMMAND; L4 WORKFLOW; L5 EVENT; L6 RAG; L7 kiểm soát; L8 chứng minh; L9 vận hành; L10 điều phối người–agent); **§5b MVP = 5 khối M1–M5, MVP RA = cả 5 đạt (:309-323)**; **§6 sáu giai đoạn Phase 0a–10 (:342-359)**; §9 D-RM-03 cần người nghiệp vụ thật; §12 câu mở D-RM-03, D-RM-04 (đã trả lời A), W-G7.
- **ROADMAP-RAG** nấc RAG-0…RAG-8 `:444-468`; [REPO mốc 23/10]: RAG-0…4 có mã, RAG-5 ĐẠT kỹ thuật (S7 87/92) chưa nghiệm thu người, RAG-6 lai có, RAG-7 một phần, RAG-8 chưa; tầng sai đầu tiên = router S4/S5.
- STATUS (cuối 25/10) M1–M5 chi tiết `:478-488`.
- Tài liệu khác mã 20 chỗ `:531-556` (CLAUDE §9 "Platform"; 01-architecture STALE từ bff56c4; ADR-0011 "Mã chưa viết"; ADR-0012 D2 nói mở rộng ingestion nhưng mã ở gói mới `execution/reports` theo Q-0A-12=b; ADR-0013 "một pack" nay 3 pack; ADR-0016 mục 2 chưa trọn; STATUS không nhắc D-RAG-08/09/chatbridge…). Chỗ dễ hiểu sai `:558-574` (`plan.Steps` dựng nhưng không chạy; `Confidence` S4 =1; `EntryType` chỉ khai; 0 pack repo bật model/lai).

### F18 `z-luannt-eais-agentic-rag-A-nghien-cuu-0511.md` (513 dòng, 05/11) — nghiên cứu nền NGOÀI (không về mã EAIS) — chỉ giữ phần dính roadmap
- Định nghĩa: workflow = code quyết bước; agent = LLM quyết bước/tool `:16,43-65`; nhiều thứ gọi là agentic RAG thật ra là workflow (router, chấm-rồi-rẽ) `:17`.
- Thắng ở câu đa bước/khó tìm; thua hoặc hoà ở câu đơn, tốn 2,7–3,9× token, trễ ~1,5×; agent chỉ-prompt trên model nhỏ có thể thua RAG thường `:18-21,280-294` [số của nguồn ngoài, chưa tự đo].
- Rủi ro: tiêm lệnh gián tiếp; tra nhiều làm GIẢM khả năng từ chối; khó tái lập `:22-23,300-323`.
- **Mẫu "agentic RAG có kiểm soát" (ĐỀ XUẤT, suy luận, chưa đọc mã EAIS)** `:327-428`: T0 cổng tất định → T1 router → T2 vòng sửa có trần kiểu CRAG → T3 vòng agent có trần sau cờ tenant → T4 kiểm cuối tất định → T5 vết; thứ tự P0 bộ câu riêng theo lớp → P1 đo đường hiện tại → P2 vòng sửa có trần → P3 router → P4 vòng agent chạy bóng `:410-419`.
- Danh mục học: 3.10 Agentic RAG ứng với đúng phần này.

### F19 `z-luannt-eais-agentic-rag-B-eais-hien-co-0511.md` (230 dòng, 05/11, đọc cây **w-prov** — số dòng là của w-prov, lệch HEAD)
- RAG là capability sau `KnowledgeRetriever` `:12`; **EAIS ở "RAG-6 một phần"; RAG-8 (agentic) CHƯA mở, cổng vào = ca nghiệp vụ RAG-0…6 không giải được + số đo, chưa ca nào ghi** `:13,40-56`.
- Luồng tri thức là MỘT LƯỢT cố định, không vòng lặp do model quyết; gateway không có vòng gọi tool; route AGENT có tên nhưng bị chặn lúc nạp `:14-16,80-104`.
- **Bảng D-RAG-00…10 (nguồn CHO)** `:58-76`: 00 roadmap RAG tham khảo, vế "không mở mã trước MVP" bị 01/04/05 thay · 01 gộp RAG vào main (24/10) · **02 vai ACL kho ≠ policy — CHƯA QUYẾT** (ADR-0016 mục 3 chưa làm) · 03 dự phòng S4 B1 bật theo pack `knowledge_fallback` (đã làm) · 04 gộp nhánh thí nghiệm · 05 gộp mọi nhánh · 06 lớp viết lại (đã làm) · 07 model chấm đoạn chỉ chế độ bóng, chỉ bộ đo · **08 ANSWER ở S8: đường (1) đã làm; đường (2) "LLM khi không có tài liệu" CHO ghi CHƯA làm** · 09 embedding + rerank theo pack (mã có, chưa bật tenant thật) · 10 [CHƯA commit] `knowledge_k`, `whole_tables`, max_tokens, hạn chờ 120 s. "Không D-RAG nào nói về agent"; ADR-0001 cấm Agent trước G7, ADR-0013 thay một phần `:76`.
- Đã có mảnh agentic cần (viết lại có rào, tách ý, dò chỉ mục, lịch sử, S9, chống chèn lệnh, `/v1/evidence`…) `:108-128`; thiếu vòng tool, tool tra cứu, trần bước/token, vết từng bước tool, kiểm chèn lệnh giữa vòng `:132-150`. Đề xuất chỗ cắm: (b) "chế độ" trong `answerKnowledge` theo cờ pack, không thêm route `:145`.
- Điểm mù: tầng sai đầu tiên là S4/S5 ⇒ agent đặt sau S5 không cứu câu bị chặn trước S5 `:19,156`.
- Mâu thuẫn M1–M9 `:186-198`: **M2 D-RAG-08 đường (2) "CHƯA làm" (CHO) vs w-prov đã có chế độ `bang_chung_va_kien_thuc_nghe` + cầu có LLM dự phòng**; M1 D-RAG-10 120 s vs mã 600 s; M3/M4/M5 ROADMAP-DAY-DU/ROADMAP-RAG lỗi thời.
- [đối chiếu B1 §3.3]: chế độ `answer_mode` ở w-prov — khớp. [B1 §3.2] DECIDE không nơi nào gọi — khớp "S4d chỉ bộ đo".

### F20 `z-luannt-eais-agentic-rag-C-tong-hop-0511.md` (123 dòng, 05/11) — tổng hợp A + B (ĐỀ XUẤT)
- Agentic RAG = model tự quyết trong một vòng (tra gì, tra lại, gọi tool khác); RAG thuần = một đường cố định `:9-10`.
- EAIS đã chừa chỗ: RAG là capability sau interface; agentic ở nấc **RAG-8**; hiện ở khoảng RAG-6; route AGENT chặn lúc nạp; gateway chưa gọi tool `:11-13`.
- **ĐỀ XUẤT**: tích hợp ĐƯỢC, agentic **đứng trên** RAG thuần (dùng lại `KnowledgeRetriever` làm tool), bật theo cờ pack; đi theo nấc: **nấc 0** đồ có sẵn + sửa S4/S5 → **nấc 1** router → **nấc 2** vòng sửa có trần (kiểu CRAG, code điều khiển) → **nấc 3** vòng agent (RAG-8); nấc 2–3 đổi ranh giới lõi ⇒ §34 + ADR; **"Hôm nay CHƯA đủ điều kiện mở nấc vòng agent"** `:14-18,61-91`.
- Gợi ý khoá pack `retrieval_mode: thuan | dinh_tuyen | sua_co_tran | agent`, `agent_budget` (chưa chốt) `:84-85`.
- Với case tenant (phần case — chỉ giữ ý roadmap): nhu cầu số 1 là **chế độ trả lời** (D-RAG-08 đường 2 trong EAIS), **không phải** agentic RAG; cảnh báo lặp gốc G1 nếu mở thêm năng lực ở cầu `:93-102`.
- Đã kiểm: lượt `go test` của điều phối 05/11 03:11 xanh 2.699 tên (số của tệp, RN1 không chạy) `:120`.
