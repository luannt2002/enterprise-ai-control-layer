# RM1 — Tài liệu gốc của roadmap EAIS (CLAUDE.md, README, CHANGELOG, ROADMAP.md, 05-master-roadmap, STATUS, CHO-QUYET-DINH, NAME-EVOLUTION)

Mã đối chiếu: EAIS `f24c0e9` (30/10/2026 12:07; 846 commit). Thư mục: `/home/luannt/application/opensource/enterprise-ai-control-layer` (viết tắt `EAIS/`).
Nhãn: `[ĐỌC]` thấy trong tệp · `[SUY RA]` tôi suy · `[đối chiếu mã/B#: …]` đã so với B1–B4 · `[chưa đối chiếu]`.
Số liệu (117/117, H1 96/104, 153/157…) là số CÁC TÀI LIỆU ghi; tôi KHÔNG chạy lệnh đo nào → mọi số đó là "chưa đo" lại.
Số `tệp:dòng` là số dòng của công cụ Read (dòng cuối có thể hơn `wc -l` 1 đơn vị).

---

## 1. Bảng phủ

| tệp (dưới `EAIS/`) | dòng | đọc trọn? | vai trò trong roadmap |
|---|---|---|---|
| `CLAUDE.md` | 1307 | Có (1–1308) | Hợp đồng vận hành: P1–P10 (§10), luồng Ask S0–S10 (§11), ranh giới RAG/Context/Tool/Workflow/Tenant/Pack/Go-Python (§12–18), cổng năng lực mặc định ĐÓNG (§19), sản phẩm (§9). Không chứa lộ trình pha. |
| `README.md` | 402 | Có (1–403) | "Bản đồ một-tệp": sứ mệnh, 7 mặt phẳng, luồng L0–L10, MVP M1–M5, **bảng Phase 0–10 (§4, dòng 149–175)**, toàn bộ RAG (§5), cách chạy, giới hạn. |
| `CHANGELOG.md` | 414 | Có | Dòng thời gian đã làm: 19/10 → 25/10. **Dừng ở 25/10** (xem mục 5). |
| `docs/ROADMAP.md` | 2214 | Có (13 lượt đọc, 1–2214) | "EACL × QuânIT — Roadmap hợp nhất" 21/10. **Banner dòng 3–7: KHÔNG còn là roadmap hiện hành**, giữ để tra cứu. Chứa R0–R12 (V3), V0–V9 (học), lỗi im lặng, danh mục hỏng, audit Design V1. |
| `docs/05-master-roadmap.md` | 85 | Có | Roadmap gốc 19–20/10: Phase 0–10 có điều kiện. Banner dòng 3–5: lịch sử; hiện hành là `ROADMAP-DAY-DU.md`. |
| `docs/STATUS.md` | 306 | Có | Trạng thái: khối mới nhất 25/10 ở đầu; thân là chữ 20–24/10 giữ làm lịch sử. |
| `docs/CHO-QUYET-DINH.md` | 227 | Có (working tree) | Nguồn DUY NHẤT của quyết định chủ dự án (mục 0 = đã quyết; mục 1–5 = câu + trả lời). **Bản working tree hơn `f24c0e9` đúng 1 dòng (D-MVP-01, dòng 178)** — `git diff f24c0e9 -- docs/CHO-QUYET-DINH.md`. |
| `docs/history/NAME-EVOLUTION.md` | 19 | Có | Ba lần đổi tên (EAIS → EACL → EAIS) + ADR-0013. |

Tổng: **8 tệp, 4.974 dòng (`wc -l`), đọc trọn cả 8.**
Đã đọc thêm để đối chiếu: B1 §3, §6; B2 §3, §6; B3 §0, §3, §9–11 (+§2.2–2.3); B4 §3, §6; `00-DANH-MUC` dòng 1–75 + danh sách tiêu đề ID.
Lệnh chỉ-đọc đã chạy: `git log`, `git status --short`, `git diff --stat`, `git ls-tree`, `git rev-list --count`, `wc -l`, `grep -c`.
**Không đọc**: `docs/ROADMAP-DAY-DU.md` (roadmap HIỆN HÀNH — §5b, §6–13), `ROADMAP-RAG.md`, ADR, `04-core-mvp.md` (xem mục 8).

---

## 2. Luồng roadmap theo tài liệu của tôi

### 2.0 Có BAO NHIÊU roadmap, cái nào đang hiệu lực

| # | roadmap | ngày | đánh số | hiệu lực |
|---|---|---|---|---|
| a | `05-master-roadmap.md`: Phase 0–10 "giả thuyết có điều kiện" | 19–20/10 | Phase 0…10 | Lịch sử (`05:3`); là **gốc phạm vi** của (c) (`README:174`) |
| b | `docs/ROADMAP.md` (V3): R0–R12 giao hàng + V0–V9 học | 21/10 trưa–chiều | R0…R12 | **Thay bởi (c)** từ tối 21/10 (`ROADMAP.md:3-7`; `CHO:29` D-RM-01); ADR-0003, ADR-0004 chưa từng có tệp — `git ls-tree f24c0e9 docs/adr/` chỉ có 0001, 0002, 0005…0017 |
| c | `ROADMAP-DAY-DU.md` (D-RM-01): Phase 0b/0a, 1…10, 7 mặt phẳng, L0–L10, MVP M1–M5 (§5b) | 21/10 tối | Phase 0b…10 | **HIỆN HÀNH** (`CHO:29`, `README:174`) — tôi chỉ có bản tóm của nó ở `README §1–4` |
| d | `ROADMAP-RAG.md`: RAG-0…RAG-8 | 22/10 | RAG-n | tham khảo; "MVP vẫn đi trước" (`CHO:37` D-RAG-00). Bản tóm `README §5.5` |
| e | Lát vNext L0–L9 (phương án B′) | 24–25/10 | L1…L7 | đã gộp main `b1d160c` (`STATUS:3`, `CHO:62`); không phải pha sản phẩm, là đợt dọn |

→ Luồng "pha" đúng là (c). (a) và (b) chỉ để biết nguồn gốc.

### 2.1 Luồng pha hiện hành (c), theo `README §4` (dòng 149–175)

Hai cổng cho MỌI bước (`README:151-154`) `[ĐỌC]`:
1. Cổng QuânIT (9 câu phía doanh nghiệp): giá trị thật · critical · dữ liệu chuẩn chưa · phân loại · phần nào không cần AI · gom ngữ cảnh gì · thiếu/mâu thuẫn thì hỏi lại thế nào · ai cam kết độ chính xác · đồ có sẵn giải được chưa.
2. Cổng gốc: phase tiên quyết đạt · có lỗi đo được hoặc ca nghiệp vụ đòi · trả lời được "ai sở hữu?" · cổng ra nhị phân có ca âm.

Luật dừng (`README:154`): phase FAIL thì không mở phase dựa trực tiếp vào lời khẳng định của nó; không chạy lại bộ giữ lại đã dùng (ADR-0006).

Thứ tự theo README (6 giai đoạn): **I** 0b, 0a → **II** 1, 2, 3 → **III** 4a, 4b, 4c, 4d → **IV** 5, 8 → **V** 6, 7 → **VI** 9, 10.

Mỗi pha dưới đây ghi: mục tiêu · năng lực mở · cổng vào · cổng ra · phụ thuộc · hôm nay · ID danh mục học (`00-DANH-MUC`; ánh xạ ID là `[SUY RA]` từ tiêu đề mục, tôi chỉ đọc dòng 1–75 + danh sách tiêu đề).
Chỗ "cổng ra: chưa đọc" = nằm ở `ROADMAP-DAY-DU §6–13`, tôi không mở.

**Phase 0b — Sự thật hỏi–đáp (Fuel), chế độ B** (`README:158`; WIN MVP gốc `05:36`)
- Mục tiêu: hỏi số dầu đúng nghĩa, đúng nguồn, có bằng chứng. Luận đề gốc (`05:36`): dữ liệu bẩn → câu trả lời đáng tin, truy vết được, hơn baseline RAG.
- Năng lực mở: đường QUERY S0–S10 (chuẩn hoá VN, thực thể, thẩm quyền nguồn, kiểm số S9).
- Cổng vào: luôn mở (pha đầu).
- Cổng ra: 7 cổng G1–G7 "Fuel WIN" (`README:141`; `04-core-mvp.md` §6, chưa đọc): DATA · IDENTITY · TRUTH · DECISION · CONTROL · PROOF · VALUE; WIN = 7/7 + scale smoke. G7 cần model thật + chi tiền (`CHO:25` trần 15 USD, điều kiện 8 điểm; `CHO:39` 22/10: "CHƯA cấp").
- Phụ thuộc: không.
- Hôm nay: **DỞ, chưa ra.** `README:32`: 0/7 trên bộ giữ lại độc lập; H1 96/104, H3 122/134, H4 109/119 (bộ ĐÃ công bố, không phải chấm độc lập). `STATUS:107` "0/7". Nút thắt: S4 (ý định) là sàn (`README:34`: 13/15 ca đỏ H1, 20/25 H3). H6 (bộ chấm S4) "BLOCKED — tệp ca không có trên máy" (`CHO:57`) → chưa chạy dù D-AI-05 đã có lời 26/10 (`CHO:58`). [đối chiếu mã/B1 §3.1: S0–S10 có thật tại `core/pipeline/ask.go`; số cổng chưa đo lại]
- ID: 6.1, 5.1, 5.2, 5.6, 4.1 (luật trước, model sau), 4.5.

**Phase 0a — Thu báo cáo ngày (tin Zalo → trích → chuẩn hoá → kiểm → người xác nhận), chế độ B** (`README:159`)
- Năng lực mở: thu tin có cờ (≈, đính chính, kế hoạch), cách ly có lý do, khử trùng 3 mức, quyết định của người.
- Cổng vào: các ADR-0012 + giấy khoá (luật "giấy tối đa 3 vòng soát", `CHO:44`); điều kiện cứng: bộ ca độc lập đóng băng TRƯỚC khi mở mã (HOP-DONG 0a §14.1; `CHO:45`, `CHO:50`, `CHO:227`).
- Cổng ra: M2 (`README:136`): độ chính xác ≥ SLA trên bộ độc lập; dòng L1, S2 của CỔNG TRƯỚC AI đạt. Ngưỡng đề xuất GA6: đúng ≥ 97%, phủ nhận tự động ≥ 85% (`CHO:211` Q-0A-1, "theo mặc định").
- Phụ thuộc: sửa lỗi L1 đã đo (≈, đính chính, kế hoạch… `README:83-87`).
- Hôm nay: **DỞ; mã có nhưng chưa dùng.** Bộ ca 0a đóng băng (`a52eb67`, 249 ca, `STATUS:64`); mã gộp main 24/10 (migration 0009); **bộ 0a chưa chạy** (`README:27`). [đối chiếu mã/B3 §2.3, §9.1: `execution/reports` 2.703 dòng, 0 importer ngoài chính nó, "chưa nối" vào `cmd/eais`; migration 0009 vẫn áp lên DB thật.] → khớp tài liệu (`README:378`), nhưng "M2: mã đang soát" (`README:136`) hơi lạc hậu so với "đã gộp".
- ID: 3.2 (nạp), 6.1; [không có ID riêng cho "thu báo cáo"].

**Phase 1 — Hành động có kiểm soát: "đúng MỘT phiếu kiểm tra chênh lệch"** (`README:160`)
- Năng lực mở: COMMAND C0–C7, quyền + chống trùng + đọc lại + audit; route `POST /v1/commands/<tool>`.
- Cổng vào: D-RM-04 = A (`CHO:36`): mở ngay sau khi chạy H4 một lần, KHÔNG chờ W-G7; bộ giữ lại P1 (157 ca / 23 lớp) đóng băng băm TRƯỚC khi mở mã (`STATUS:54`).
- Cổng ra: M4 (`README:138`): ca âm đỏ đúng; đúng một phiếu mỗi chênh lệch.
- Hôm nay: **DỞ.** Mã K1–K4 + C1–C7 gộp; bộ P1 chạy MỘT lần = 153/157, 4 đỏ cùng lỗi "≈", đã sửa; "M4 CHƯA RA", chờ Q-P1-15 (đo lại độc lập) (`STATUS:59-61`, `CHO:202`). [đối chiếu mã/B3 §2.2, §3.3, §3.6: C0–C7 (9 bước kể C4b), tất định 0 model, `open_discrepancy_ticket` là lệnh DUY NHẤT; route chỉ được đăng ký khi kho là PG VÀ pack có `tools.yaml`.]
- ID: 2.1, 2.3, 2.6 (tool/thực thi tất định), 6.1.

**Phase 2 Workflow · Phase 3 Event** (`README:161-162`; `05:38-39`)
- Mục tiêu: điều tra → duyệt → đối soát → đóng (máy trạng thái, người trong vòng); sự kiện nạp/vượt ngưỡng/đính chính/kế hoạch/muộn (`README:105-109`).
- Cổng vào (gốc, `05:38-39`): Phase 1 đạt + một hành động lẻ không đủ; Phase 2 đạt + ca cần hệ tự kích hoạt. Thêm: D-RM-04.
- Cổng ra: chưa đọc.
- Hôm nay: **CHƯA** (`README:105-109` "Hiện có: 0"). [đối chiếu mã/B1 §3.1: `ask.go:318-321` — route TOOL/WORKFLOW/AGENT rơi nhánh "chưa có capability".] Phase 3 là chỗ sửa tận gốc lỗi đính chính/kế hoạch của L1 (`README:109`).
- ID: 2.2 chạm một phần (vòng lặp/điều kiện dừng); không có ID workflow/event riêng.

**Phase 4a/4b/4c/4d — Tách tenant/ngành/kênh · CRM chế độ A · 4 kiểu doanh nghiệp · ngành thứ ba** (`README:163-166`)
- Mục tiêu: 4a "1 tenant chạy 2 ngành + 2 kênh"; 4b "CRM: tóm tắt khách + tạo task qua API; lõi ≈ 0 dòng phải sửa"; 4d "khác hẳn (thể thao realtime / tài chính)".
- Cổng vào (gốc `05:40`): Phase 0–2 đạt + ca nghiệp vụ cần domain thứ hai. Cổng ra gốc: số dòng sửa trong core ≈ 0 đo bằng `git diff --stat <mốc>..HEAD -- <thư mục dùng chung>` (`05:40`); ADR-0015 giữ luật "≥ 2 miền mới vào lõi" (`CHANGELOG:42`).
- Hôm nay: **CHƯA**, nhưng có hạt giống: `examples/02-sme-minimal` (pack thứ hai, `CHANGELOG:29`), `examples/01-knowledge-base` (`CHO:176`); Sports chỉ `DOCS_ONLY`/`evals` (`CHANGELOG:46`, `ROADMAP.md:147`). Hướng 4b (Customer Ops của V3) **đã bị D-RM-01 gộp**: "thành Phase 4b và 0b của roadmap mới" (`CHO:29`).
- ID: 6.4 (đa tenant), 6.1.

**Phase 5 — Cứng hoá nền tảng** (`README:167`): xác thực thật, vòng đời tenant/pack, bí mật, hạn mức, chi phí, CI, quản trị.
- Cổng vào (gốc `05:41`): Phase 4 đạt + nhu cầu vận hành thật. Ngoại lệ D-AI-00 (22/10): phần tối thiểu (`cmd/eais`, CI có PG, vết bền) làm NGAY ở "làn 0" (`CHO:31`).
- Hôm nay: **DỞ.** Có: `cmd/eais`, vết bền mọi lượt, CI có PG xanh trên `7339ff4` (`README:71`), RLS FORCE, migration theo checksum (ADR-0017). **Chưa: xác thực môi trường thật, chi phí theo lượt** (`README:69`, `README:370`). [đối chiếu mã/B3 §3.6, §9.9: `serve` chỉ chạy được với `-dev`, token dev công khai; bot thật chạy chế độ này.]
- ID: 6.4, 6.5, 6.2.

**Phase 8 — Tích hợp chuẩn hoá** (`README:168`): connector Zalo/email/CRM/ERP, webhook, MCP; gốc `05:44`: MCP chỉ khi số tích hợp/bên dùng thật đòi.
- Hôm nay: README ghi ○. **Lệch với mã:** `cmd/chatbridge` (cầu Zalo → EAIS) là một connector webhook đang chạy thật [đối chiếu mã/B4 §3.1]; không nằm trong bảng Phase của README (xem mục 5, mâu thuẫn M3).
- ID: 2.4 (MCP).

**Phase 6 — AI nâng cao** (`README:169`): model hiểu ý định (khi có bằng chứng đòi), PDF/bảng/OCR, rerank, ML thực thể, model local.
- Cổng vào: `CLAUDE.md` §19 (`CLAUDE.md:853-880`) — mỗi năng lực chỉ mở khi "luật tất định trượt trên ca đo được"; rerank khi "retrieval tốt nhưng ranking yếu". Chuỗi: lỗi quan sát được → ca tái hiện → baseline → ứng viên → benchmark → tốt hơn thì KEEP, không thì REMOVE (`05:48`).
- Hôm nay: **DỞ — chỉ phần RAG**, và đã đi nhanh hơn thứ tự: viết lại câu hỏi (D-RAG-06), S8 sinh câu (D-RAG-08), nhúng + xếp lại (D-RAG-09), bật THEO PACK. Model hiểu ý định ở S4: không vào luồng (B1–B4 thử: không thắng B1 tất định đủ cổng, `README:265`, `README:273`). [đối chiếu mã/B1 §3.2: 4 vai model nối (REWRITE, ANSWER, EMBED, RERANK); `models.Decide` KHÔNG ai gọi (B1 §6 D3).]
- ID: 0.5, 3.4, 3.5, 3.9, 4.2, 4.3, 4.4, 4.5.

**Phase 7 — Agent có biên** (`README:170`): chỉ khi luồng cố định không quyết được; "Agent ≠ thẩm quyền ≠ nguồn sự thật…" (`05:43`). Hôm nay: **CHƯA**; `CLAUDE.md` §15 + §19 đóng cổng. ID: 2.2, 3.10, 6.3.

**Phase 9 — Scale** (`README:171`): tải thật, HA/DR, hàng đợi, mở theo số đo (`05:45` "đúng trước, nhanh sau"). Hôm nay: **CHƯA**; chỉ có scale smoke (`STATUS:136`). ID: 6.2.

**Phase 10 — Toàn cảnh** (`README:172`): QUERY + COMMAND + WORKFLOW + EVENT trên ≥ 3 ngành. **CHƯA.** ID: 6.5.

### 2.2 MVP (D-MVP-00) — lát dọc cắt qua Phase 0b/0a/1/5 (`README §3`, dòng 128–145)

Nguồn duy nhất của cổng ra từng khối: `ROADMAP-DAY-DU §5b` (`CHO:41` "chủ dự án 23/10"). Chưa đọc §5b gốc; dưới đây theo bản chép ở README/STATUS.

| khối | cổng ra | hôm nay (tài liệu) | đối chiếu mã |
|---|---|---|---|
| M1 App chạy được + vết | smoke E2E xanh từ clone sạch; người chỉ đọc vết chỉ đúng tầng sai đầu tiên ≥ 90% ca đỏ | phần chạy ĐẠT (smoke 21/21); vế đọc vết **30/38 = 78,9% — CHƯA** (`README:135`, `STATUS:42`) | B3 §3.2: có vết bền, "không lưu được vết ⇒ không giao câu trả lời" — khớp |
| M2 Thu báo cáo ngày đúng | độ chính xác ≥ SLA trên bộ độc lập; L1, S2 đạt | bộ 0a băm; mã gộp; chưa chạy | B3 §9.1: mã mồ côi khỏi binary |
| M3 Hỏi số liệu đúng nghĩa, đúng nguồn | H4 + dòng S3–S7, S9; S7 NGOÀI MVP (D-AI-03 = a) | H4 104/119 (22/10) → S4 10/119 = 8,4% > 5%; S4 khoá; H6 chưa chạy | B1 §3.1 khớp luồng; H6 không phải việc B1 kiểm |
| M4 Chênh lệch → đúng một phiếu | ca âm đỏ đúng; đúng một phiếu/chênh lệch | P1 153/157, chờ Q-P1-15 | B3 §2.2 khớp |
| M5 CỔNG TRƯỚC AI | mọi dòng có lệnh chứng minh (`docs/bao-cao/CONG-TRUOC-AI.md`, chưa đọc) | S2, S3, S4, L1 chưa đạt; S5, S6 chưa có bộ độc lập | [chưa đối chiếu] |

"MVP RA" = M1–M5 đạt (`README:141`). Tại `f24c0e9`: **0/5** (`CHO:178` ghi "MVP 0/5 cổng, đường găng đứng từ 24/10").

### 2.3 Thang RAG-0…RAG-8 (bản tóm `README:243-253`, nguồn `ROADMAP-RAG.md` chưa đọc)

| nấc | đã có (tài liệu) | còn thiếu | ID |
|---|---|---|---|
| RAG-0 việc + bộ ca | bộ S7 dev 41 + độc lập 106 | người nghiệp vụ duyệt (D-RM-03) | 3.1, 3.8 |
| RAG-1 nạp | phiên bản/hiệu lực/phạm vi, cổng chất lượng | PDF/DOCX/scan thật | 3.2 |
| RAG-2 cắt | theo cấu trúc, 34 → 39/55 | cắt theo token, cổng SC/BI | 3.2 |
| RAG-3 truy hồi + quyền | lọc quyền TRƯỚC khi chấm, 0 rò | ngưỡng Recall do người chốt | 3.3, 3.6 |
| RAG-4 sinh có kiểm | §6.2; gateway; `Refused` ⇒ INSUFFICIENT | (đã nới bởi D-RAG-08) | 3.7 |
| RAG-5 nghiệm thu | top-3 87/92 [đo: từ khoá] | người nghiệp vụ; bộ MỚI | 3.8 |
| RAG-6 nâng cấp có bằng chứng | lai + xếp lại | BM25 thật, viết tắt | 3.4, 3.5 |
| RAG-7 vận hành | thử lại, đổi nhà cung cấp chỉ đổi `.env` | dự phòng tự động, chi phí/lượt | 1.2, 6.2 |
| RAG-8 nâng cao | — | chỉ khi việc đòi | 3.10 |

[đối chiếu mã/B2 §3.2: đường lai khớp (RRF k=60, Pool 30, rerank, ngưỡng "biết im", KHÔNG lùi về từ khoá khi embed/rerank lỗi).]

### 2.4 Trục "luật làm việc" xuyên mọi pha

- Failure-driven (`CLAUDE.md:997-1024`): Business Case → Failure → Reproducer → Root Cause → Missing Property → Minimal Capability → Test → Metric → Regression Gate. Cấm "Cool Tech → Add To Core".
- Cổng năng lực mặc định ĐÓNG (`CLAUDE.md:853-880`, P7 `:495-506`): Model Intent Classifier ← luật trượt ca đo được; Extraction ← có validator; Reranker ← retrieval tốt, ranking chưa; Agent ← fixed workflow không giải; MCP ← có consumer hưởng lợi; Queue/Cache ← số đo; Vision/Fine-tune ← có data + failure tái hiện. "Chưa từng bị gate từ chối phải có negative test."
- P1–P10 (`CLAUDE.md:375-569`): Model ≠ System · vỏ tất định quanh lõi xác suất · output model = đề xuất · fact từ nguồn có thẩm quyền · mơ hồ phải lộ · dùng chung nền ≠ dùng chung tri thức · phức tạp phải có bằng chứng · truy vết được · benchmark ≠ chất lượng · debug tầng trước khi đổi model.
- §14 hành động (`:681-704`): Tool Proposal → Schema → Tenant → Permission → Policy → Business Rules → Idempotency → Execute → Verify → Audit. **ADR-0011 cố ý lệch** (C4b: tra sổ lệnh sớm); chủ dự án chấp nhận, KHÔNG sửa `CLAUDE.md` (`CHO:193` Q-P1-7).
- §23 eval (`:971-994`): metric theo thành phần; không dùng LLM-as-judge làm bằng chứng duy nhất khi deterministic khả thi.
- §30 model (`:1154-1171`): không hardcode provider; model mạnh không che bug data/routing/retrieval/context/validation. Tương ứng quy tắc "tên hãng/endpoint chỉ ở `.env`" (`README:288-290`).
- Thứ bậc nguồn khi mâu thuẫn (`README:17-18`): `CHO-QUYET-DINH` > ADR > hợp đồng (`04-core-mvp`, `HOP-DONG-G7`) > `CLAUDE.md` > roadmap > README.

---

## 3. Các lần đổi hướng

| ngày (2026) | từ → sang | lý do (lời tài liệu) | hiệu lực |
|---|---|---|---|
| 19/10 21:01 | bản đề xuất rộng 20:5x (lệnh, tác vụ duyệt, thể thao) → **WIN MVP hẹp**: chỉ QUERY, 1 bài Fuel, 7 cổng (`CHANGELOG:378-380`; `05:9`) | "làm cái win trước, đạt rồi mới mở rộng" | Phase 0 vẫn là lõi; **gốc phạm vi** của roadmap hiện hành |
| 20/10 | ADR-0001: WIN = Fuel Discrepancy, KHÔNG mở COMMAND/WORKFLOW/EVENT/Agent/MCP/Python trước khi đóng G7 (`CHO:21`) | không thêm tính năng để cải thiện benchmark | **Bị thay** từng phần: D-RM-04 (22/10) và ADR-0013 |
| 20/10 10:43 | tên **EAIS — Enterprise AI Systems** (`NAME-EVOLUTION:8`) | — | tên gốc |
| 20/10 tối | G7: temperature 0 → không gửi sampling, k = 3 (D-G7-1); model chính cố định (D-G7-2); trần 15 USD đồng bộ (D-G7-3); "6/7" → "3/7 có điều kiện" sau bản soát; D-G7-11 = c (`CHO:72-74`, `:82`) | model hiện hành trả 400 với temperature; 3 kỳ vọng "trọng tài" sửa sau lần đo đầu | hiệu lực, nhưng G7 chưa chạy |
| 20/10 18:58 → duyệt D-V3-00 | **EACL — Enterprise AI Control Layer**; MVP chuyển sang Customer Ops, Fuel làm R1 (`NAME-EVOLUTION:9`; `CHO:127`) | "Enterprise AI Systems" quá rộng | **Bị thay** tối 21/10 bởi D-RM-01/02 |
| 21/10 09:29 | module/import/định danh chạy đổi sang EACL (`NAME-EVOLUTION:10`) | thi hành D-V3-03 | bị đảo ngược 21/10 18:06 |
| 21/10 14:1x | D-OP-13: H4 chấm vòng sửa S4; lượt chính W-G7 dùng H5 (`CHO:28`) | H1/H3 đã lộ thành hồi quy | hiệu lực |
| 21/10 tối | **D-RM-01**: `ROADMAP-DAY-DU` thay V3 R0–R12 và `ROADMAP.md`; D-V3-00 thành Phase 4b + 0b; D-V3-09 hết hiệu lực (`CHO:29`) | "luồng to nhất, rộng nhất để thực tế tầng doanh nghiệp, không tóm nhỏ như EACL" | **HIỆN HÀNH** |
| 21/10 tối | **D-RM-02**: đổi lại tên gốc EAIS, GIỮ link git/module (`CHO:30`; `NAME-EVOLUTION:11`) | — | hiệu lực |
| 22/10 | **D-RM-04 = A**: mã Giai đoạn II (Phase 1–3) mở ngay sau H4 một lần, không chờ W-G7 (`CHO:36`) | W-G7 bị chặn khoá model + tiền; theo B "roadmap rộng có thể đứng yên vô hạn" (`CHO:168`) | hiệu lực. **Đổi cổng**: `05:25` "WIN thất bại thì không đi tiếp" → "chạy H4 một lần" |
| 22/10 | **D-AI-00**: build ra dự án chạy được; kiểm hết phần không-AI trước khi chi tiền model; phần tối thiểu Phase 5 làm ngay (`CHO:31`) | "tránh đốt tiền ở khúc AI khi khúc trước chưa tốt" | hiệu lực; "không lời gọi model trả tiền nào trước CỔNG TRƯỚC AI" |
| 22/10 | **D-MVP-00**: MVP = M1–M5 (`CHO:32`) | "làm phần quan trọng để MVP trước" | hiệu lực, **D-MVP-01 đề xuất đổi** (30/10) |
| 22/10 | **D-RAG-00**: roadmap RAG làm tài liệu tham khảo; MVP đi trước (`CHO:37`) | — | bị thay 24/10 |
| 23/10 | D-AI-02 = a: sửa S4 bằng luật, không hạ ngưỡng, không model, chấm trên H6; D-AI-03 = a: S7 (RAG) NGOÀI MVP (`CHO:40`) | S4 trượt H4 (8,4% > 5%) | S4 khoá sau vòng 3 (`CHO:174`); xem D-AI-05 |
| 23/10 | Sửa cổng M1; "luật làm việc mới" (làm theo mặc định nếu an toàn + đảo được; giấy ≤ 3 vòng; mỗi phát hiện một commit); thứ tự M3 → M2 → M4 → M1 → 5abc → S9 (`CHO:41-51`) | lỗi lệnh ca 22/10 thiếu vế ≥ 90% | hiệu lực |
| 24/10 | **D-RAG-01**: gộp nhánh RAG vào main — **ngược** dòng 23/10 "KHÔNG gộp" (`CHO:52` vs `:53`); D-RAG-04, D-RAG-05: gộp MỌI nhánh về main, chấp nhận S4 khoá kèm S4CS-02 (`CHO:54-55`) | "main là đồng bộ mới nhất" | hiệu lực |
| 24/10 | **vNext** (B′): ADR-0013 định nghĩa lại sản phẩm = "EAIS — Enterprise AI Integration Reference Architecture"; lõi kiểm soát + module tuỳ chọn QUERY/RAG + ví dụ; Fuel xuống case study; MIT; ADR-0015/0016 (`CHO:56`; `CHANGELOG:33-47`; `NAME-EVOLUTION:12`) | audit vNext | **thay phần định nghĩa của D-RM-01**, thay ràng buộc "chỉ QUERY tới G7" của ADR-0001 (`CHANGELOG:41`) |
| 25/10 | vNext → main (`b1d160c`, `--no-ff`) (`CHO:62`) | lời chủ dự án | đã gộp |
| 26/10 | D-AI-05 = vòng ngoại lệ hẹp S4 (3 việc) (`CHO:58`); **D-RAG-06**: mở lớp viết lại câu hỏi bằng model TRONG app, "giữ cấm mọi vai model khác" (`CHO:177`); D-RAG-07: model chấm đoạn chỉ chế độ bóng, chỉ bộ đo (`CHO:59`); **D-RAG-08**: mở vai model S8 sinh câu, bật theo pack, "bot cá nhân nối với ứng dụng chat qua /v1/ask" (`CHO:60`); D-RAG-03: bật dự phòng S4 theo pack (`CHO:176`) | chủ dự án 26/10: "nối vào cái real thật" | hiệu lực; **mở dần vai model trong app trước khi CỔNG TRƯỚC AI đạt** |
| 28/10 | **D-KO-ANH**: câu có ảnh ở phòng chat bật → cầu gửi thẳng model, BỎ QUA EAIS; phá có chủ ý bất biến "dữ liệu phòng EAIS không ra model" (`CHO:63`) | duyệt 28/10 | hiệu lực, mặc định tắt |
| 30/10 | **D-RAG-09**: mở vai EMBED + RERANK trong app, bật theo pack (`CHO:179`) | tiếng Việt không chạm tài liệu tiếng Anh bằng từ khoá | hiệu lực; "chưa bật cho tenant thật nào" |
| 30/10 | **D-MVP-01 (ĐỀ XUẤT)**: đổi đích MVP = M1 + M5 + nền vận hành + quy trình chuẩn hoá tri thức của tenant; M2–M4 dời sau (`CHO:178`) | audit 30/10: MVP 0/5, "từ 26/10 sức làm dồn vào bot tài liệu cho một tenant thật" | **Chưa quyết**; dòng này CHỈ có ở working tree, KHÔNG có ở `f24c0e9` |

Tóm tắt dịch chuyển [SUY RA]: **WIN Fuel hẹp (19/10) → roadmap doanh nghiệp rộng (21/10) → MVP 5 khối + cổng trước AI (22/10) → sản phẩm = kiến trúc tham chiếu + module (24/10) → bot tri thức cho tenant thật, mở dần model trong app (26–30/10).** Hai đoạn cuối chưa có đường nào trong bảng Phase của `README §4` (README:156-172 vẫn là Fuel/nhiên liệu).

---

## 4. Luồng chạy: tài liệu mô tả vs mã

### 4.1 S0–S10 (Ask / QUERY)

Mô tả: `CLAUDE.md:573-585`; `README:89-95` (L2); `STATUS:193`. Mã: [đối chiếu mã/B1 §3.1, `core/pipeline/ask.go`].

| điểm | tài liệu | mã (B1/B2/B3) | khớp? |
|---|---|---|---|
| tên + thứ tự S0…S10 | ACCEPT → TENANT → NORMALIZE → RESOLVE → INTENT → ROUTE → EXECUTE → CONTEXT → GENERATE → VALIDATE → RESPOND | `ask.go:118-368` đúng trình tự; S0 `validateRequest`, S1 `pr.TenantID != RT.Meta.Tenant` ⇒ `FaultPolicy`, tenant từ ctx | KHỚP |
| tenant không từ thân | `CLAUDE.md:593`, `README:361` | B3 §3.2: `decodeAsk` từ chối trường tenant; B3 §11 test `TestRequestTypesHaveNoTenantField` | KHỚP |
| S4 "chỉ luật từ khoá" | `README:67` ("S4 là sàn"), `README:99` | B1 §3.1 S4: `Intents.Classify` (luật) **+** `fallbackIntent` dò chỉ mục (DB + EMBED + RERANK) **+** `a.rewrite` (REWRITE, mạng), đều bật theo pack | **LỆCH MỘT PHẦN**: bảng 7 mặt phẳng chưa nói 2 móc S4 này; `README:272` có nói D-RAG-03/B1 |
| S5 + ghi đè câu xác nhận | `README:97`: "hỏi lại khi mơ hồ" | `ask.go:207-240` `confirmClaims`: nhiều số/mốc không đọc/nhóm nghìn ⇒ GHI ĐÈ route thành CLARIFICATION | KHỚP, tài liệu chỉ tả ở cấp ADR-0009 |
| S6–S9 số liệu: 0 lời gọi model | `README:97`: "0 lời gọi model trên route số liệu" | `answerMetric` `:483-674` không gọi model; S8 dựng bằng mẫu; S9 `Fidelity` + `BindClaims` | KHỚP |
| S8 model "chỉ ở RAG/HYBRID" | `README:95` | `README:216` (cùng tệp) lại nói "câu HYBRID trích nguyên văn, không gọi model"; B1 §3.1 `answerKnowledge` phục vụ "RAG và phần tri thức của HYBRID" | **MÂU THUẪN NỘI BỘ README** (dòng 95 vs 216); mã cho HYBRID: [chưa đối chiếu hết] |
| S9 tri thức: 4 lớp kiểm | `STATUS:193`, `README:217` | `ask.go:812-851` `Bound` + `Fidelity` + `ForbidDimensions` + `ForbidUnitWords` + `Subjects` | KHỚP |
| lượt lỗi | `README:375`: lượt `Handle` lỗi chỉ để lại 1 bước vết `S?` trống | B1 §2 bẫy: `Handle` trả `Outcome{}` rỗng khi lỗi | KHỚP |
| route nối | `ROADMAP.md:423`: 12 route, 7 nối | B1 §3.1 S6–S9: CLARIFICATION, REJECT/HUMAN, SQL/CALC/HYBRID, RAG; còn lại `FaultCode` | KHỚP |
| model trong app | `README:307`: 3 đường (rewrite, answer, hybrid retrieval) mặc định tắt | B1 §3.2: 4 vai REWRITE/ANSWER/EMBED/RERANK nối; `models.Decide` không nối (B1 §6 D3); B3 §9.3: `main.go:2-4` còn viết "Mặc định KHÔNG gọi model" | KHỚP với README; **comment trong mã lỗi thời** |

### 4.2 C0–C7 (COMMAND)

- Tài liệu: `README:101-103` (L3), `STATUS:54-58`, `CLAUDE.md:687-699`.
- Mã [đối chiếu mã/B3 §2.2]: 9 bước `C0 accept, C1 tenant, C2 understand(skipped), C3 params, C4 permission, C4b ledger, C5 rules, C6 write, C7 verify`; tất định 0 model; `Request` đúng 4 trường; một lệnh duy nhất `open_discrepancy_ticket`; C4 cần cùng MỘT vai có cả capability lẫn `metrics.read` (Q11); C6 ghi đúng một lần; C7 đọc lại bằng giao dịch MỚI và so từng trường.
- Khớp. Lệch có chủ ý so với `CLAUDE.md` §14: C4b (Idempotency tách làm hai nửa) — `CHO:193`.
- README:363: lượt lệnh mất vết thì VẪN trả kết quả (ngược lượt hỏi) — B3 §3.3 khớp ("lỗi ⇒ vẫn chạy, vết khai 'không biết'").

### 4.3 Nạp dữ liệu

- Tài liệu: `README:191-205` (§5.2); `README:364`; `README:358` (`POST /v1/ingest` cho principal toàn quyền).
- Mã [đối chiếu mã/B3 §3.4]: `app.ingest`: băm thư mục → `ingestion.Ingest` (cách ly) → `LoadDirectory` → `rag.LoadMarkdown` → băm lại (đổi ⇒ lỗi) → `SaveQuarantine` → `Store.LoadWithVersion` (MỘT giao dịch: xoá tenant + nạp lại + 1 dòng `load_records`) → `embed` (mạng) → `setAsk`. Khớp với "xoá + ghi lại cả tenant trong MỘT giao dịch, cùng dòng sổ nạp".
- App chỉ nạp Markdown (`README:379`); `rag.Collect`/PDF chỉ chạy ở bộ đo [đối chiếu mã/B2 §6.1] — khớp.
- Đường nạp báo cáo ngày (Phase 0a) KHÔNG có trên `POST /v1/ingest` (B3 §2.3: "Nối POST /v1/ingest… chưa làm") — khớp `README:378`, `CHO:225` Q-0A-15.

### 4.4 RAG (S6–S9 tri thức)

- Tài liệu: `README:207-224` (§5.3).
- Mã [đối chiếu mã/B2 §3.2]: lọc tenant → ngày hỏi/phạm vi → quyền (`visible`: CÙNG một vai thoả ACL lẫn phạm vi) → bản hiệu lực → IDF chỉ trên đoạn thấy được → luật "mục không tồn tại" → (từ khoá ∥ cosine) RRF k=60 → nhóm Pool 30 → rerank → ngưỡng "biết im" → thông báo phiên bản nếu xung đột. Khớp từng khâu.
- Lệch nhỏ: README:211-212 nêu CẢ hai luật im tất định (mục không tồn tại + chủ đề ngoài kho); B2 §3.2 bước 7a: khi bật lai với `MinScore > 0`, luật "chủ đề ngoài kho" KHÔNG chạy (`rag.go:818-820`), chỉ còn ngưỡng điểm; README không nói.
- Khớp luật 7 (`README:188-189`): embed/rerank lỗi KHÔNG lùi về từ khoá, lượt RAG thuần lỗi (B2 §3.2, §6.2); chỉ HYBRID suy giảm theo phần.

### 4.5 Cửa vào + cầu chat

- HTTP: `README:353-359` vs B3 §3.6 khớp (5 route + `guardHost`). Thêm ở cây chưa commit (w-prov): `POST /v1/evidence` — không vết P8 (B3 §9.10) — **không có trong tài liệu**.
- **Đường Zalo → chat-crm → cầu → EAIS** (sợi việc thật theo `AGENTS.md`): KHÔNG có dòng nào trong `README`, `STATUS`, `CHANGELOG`, `CLAUDE.md` (đã đọc trọn cả bốn; `grep -c chatbridge` = 0 xác nhận). Chỉ `CHO:63` (D-KO-ANH) và `CHO:60`, `CHO:178` nhắc. Mã [đối chiếu mã/B4 §3.1]: 6 đường trả lời; **chỉ đường 4/5 (+ phần EAIS của 4b) đi S0–S10**; đường ảnh, MODE=llm, câu cố định đi vòng lõi. Cây chưa commit (w-prov) thêm tệp/hội thoại/từng câu đi vòng lõi (B4 §3.2).

---

## 5. Mâu thuẫn

### 5.1 Ba mâu thuẫn LỚN nhất

**M1. Lộ trình trên giấy (Fuel, M1–M5, "không model trả tiền trước CỔNG TRƯỚC AI") ≠ việc thật từ 26/10 (bot tri thức cho tenant thật, mở dần model trong app).** [ĐỌC]
- `CHO:31` D-AI-00 + `CHO:39`: không lời gọi model trả tiền trước khi CỔNG TRƯỚC AI đạt; W-G7 chưa cấp. `README:139`: M5 chưa đạt (S2–S4, L1). `README:156-172`: bảng Phase vẫn toàn nhiên liệu.
- Nhưng `CHO:58-60`, `:177`, `:179`: D-RAG-06 → 08 → 09 mở 4 vai model trong app (từng cái một, mỗi lần nới cổng `TestKhongCoDuongGoiModelThat`), D-KO-ANH (`CHO:63`) cho cầu bỏ qua EAIS. `CHO:178` D-MVP-01 (đề xuất, chưa quyết) tự thừa nhận "sức làm dồn vào bot tài liệu… M2–M4 là việc ngành nhiên liệu, không phục vụ tenant đang dùng thật".
- Mã: B1 §3.2 (4 vai nối), B4 §3.1 (cầu), B4 §6.2 ("bộ não thứ hai" ngoài EAIS, có regex ý định + truy xuất + 5 lời dặn + kiểm số, không dùng mã lõi).
- Hệ quả [SUY RA]: không tài liệu nào của tôi cho biết khi nào các vai model này được "xếp hạng" vào Phase 6 hay Phase 8; `STATUS` và `CHANGELOG` không ghi (mục 5.2 e).

**M2. Định nghĩa sản phẩm + bản đồ repo trong `CLAUDE.md` chưa theo ADR-0013 / mã.** [ĐỌC] + `git ls-tree f24c0e9` + B3 §9.3.
- `CLAUDE.md:313` "EAIS = Enterprise AI Systems"; `:316-318` "Multi-tenant Enterprise AI Systems Platform…"; `:343-351` "EAIS KHÔNG phải… RAG wrapper…". `CLAUDE.md:366-369` chỉ ghi chú tương thích với sứ mệnh 21/10.
- `README:3`, `NAME-EVOLUTION:12`, `CHANGELOG:39-41`: tên hiển thị "EAIS — Enterprise AI Integration Reference Architecture", lõi + module tuỳ chọn (RAG là module).
- `CLAUDE.md:1032-1049` đánh dấu `cmd/eais/` và `execution/` là "đích — chưa có thư mục"; `git ls-tree f24c0e9` có `cmd/chatbridge`, `cmd/eais`, `execution/commands`, `execution/reports`. B3 §9.3 đã nêu.
- Hệ quả: `CLAUDE.md` là tệp "luật" nhưng bản đồ và định nghĩa của nó lệch ADR đã chấp nhận; D-V3-06 cho phép sửa nhưng "có điều kiện" (`CHO:133`).

**M3. Nơi duy nhất ghi "đã tới đâu" không đồng bộ — trạng thái, quyết định, số migration lệch nhau giữa README, STATUS, CHO, CHANGELOG và mã.** [ĐỌC] + `git log`.
- `git rev-list --count c4f6f6e..f24c0e9` = 24 commit (26/10: 1; 27/10: 12; 28/10: 3; 29/10: 4; 30/10: 4); `git log … -- CHANGELOG.md docs/STATUS.md` = 0 commit.
- `README:23` "trạng thái 24/10 tối" nhưng thân có D-RAG-08/09 (30/10); `README:366` "Migration mới tiếp theo lấy 0010" vs `STATUS:26` "tiếp theo: 0012" vs mã: 0010, 0011 đã tồn tại (`git ls-tree`; B3 §4).
- `README:36` và `:272` coi D-RAG-03 còn chờ; `CHO:176` đã trả lời "Bật theo pack" (còn một vế đính chính 26/10 chờ quyết). `README:36` coi D-AI-05 chờ; `CHO:58` đã có lời 26/10 nhưng ô "Trả lời" ở `CHO:174` vẫn trống.
- Chi tiết các lệch khác: mục 5.2.

### 5.2 Mâu thuẫn giữa các tài liệu

a. **Ba hệ đánh số pha**: `05` Phase 0–10; `ROADMAP.md` R0–R12 (V3) với ánh xạ chéo nhiều bộ (`ROADMAP.md:792-814`); `ROADMAP-DAY-DU` Phase 0b…10. Phase 2 Workflow và Phase 3 Event "không có trong V3" (`ROADMAP.md:811`) nhưng có lại ở (c). Phase 4 của `05` = Portability (Sports) nhưng 4b/4c/4d của (c) là CRM/4 kiểu DN/ngành thứ ba.
b. **Cổng giữa pha bị đổi**: `05:25` "WIN thất bại thì không đi tiếp roadmap" + ADR-0001 (`CHO:21`) ⇄ D-RM-04 = A (`CHO:36`): mở Phase 1–3 sau "H4 một lần", không cần WIN 7/7. Cũng `CHO:45`, `CHO:50`: "dùng 'mặc định' để bỏ điều kiện… là đổi cổng, không được" (áp cho 0a). Hai chiều khác nhau: chủ dự án tự đổi cổng được, agent thì không.
c. **D-AI-00 ⇄ D-RAG-06/08/09** (M1 ở trên).
d. **`CHO:174` D-AI-05**: ô "Trả lời" trống, nhưng mục 0 `CHO:58` (26/10) đã quyết, và `CHO:55` (24/10) nêu phương án khác. **`CHO:152` D-OP-10**: ô "Trả lời" = "Chờ chủ dự án" trong khi mục 0 `CHO:27` (21/10) đã quyết. **`CHO:64` "còn mở"** không liệt kê D-RAG-02, D-MVP-01, D-OP-12 (có), D-AI-05 đã quyết nhưng vẫn ghi mở, và vẫn ghi D-G7-8 là "khoá".
e. **CHANGELOG và STATUS dừng ở 25/10** (M3); `STATUS:258` ("HTTP API, xác thực, `cmd/eais`: chưa có") là chữ 20/10 giữ làm lịch sử nhưng đứng cạnh khối 25/10 → người đọc dễ hiểu sai; `STATUS:277-306` "Việc tiếp theo (20/10 — đã thay)".
f. **`README:95` ⇄ `README:216`** (S8 HYBRID có/không gọi model).
g. **Thứ bậc nguồn**: `README:17-18` (CHO > ADR > hợp đồng > CLAUDE.md > roadmap > README) ⇄ `CLAUDE.md` §26 (CLAUDE.md gần scope > architecture > ADR…): hai thứ tự khác nhau (nhẹ).
h. **D-RAG-05 vs D-AI-05**: `CHO:55` nói "H6 chạy ngay = chấm bản còn S4CS-02; sửa hẹp trước = phương án (b)"; `CHO:57` H6 BLOCKED (tệp ca không có trên máy); `CHO:58` đã mở vòng ngoại lệ hẹp "vì H6 BLOCKED" → M3 treo từ 23/10, không có ngày nào ghi H6 chạy.
i. **Tài liệu hợp nhất cũ ⇄ mã mới**: `ROADMAP.md:71` "Chưa có `cmd/`, máy chủ HTTP, CI" (mốc `8280f40`, 21/10) — đã thành sai ngay trong ngày (banner `:3-7` đã nói không còn hiện hành).
j. **`ROADMAP.md:517` ⇄ `CHO:72`**: `04-core-mvp.md` §6 và `05` §2.4 còn "temperature 0" trong khi D-G7-1 bỏ (chính `ROADMAP.md` đã ghi).
k. **D-RAG-08 đường (2)**: `CHO:60` "CHƯA làm — chờ khách trả lời im hay gợi ý" ⇄ `README:307` "câu không tài liệu nào trả lời được CHƯA có đường trả lời bằng model"; trong khi cây chưa commit (w-prov) đã có `answer_mode` cho phép model được gọi KHÔNG kèm bằng chứng khi S6 rỗng [đối chiếu mã/B1 §3.3]. Không mâu thuẫn tại `f24c0e9`, nhưng tài liệu sẽ lỗi thời khi w-prov được commit.

### 5.3 Mâu thuẫn tài liệu ⇄ mã (chỉ những cái đã thấy ở B hoặc `git`)

| # | tài liệu | mã | nguồn |
|---|---|---|---|
| C1 | `CLAUDE.md:1032-1049` cmd/eais, execution "đích" | có thư mục | `git ls-tree f24c0e9`; B3 §9.3 |
| C2 | `README:366` migration tiếp theo 0010 | 0010, 0011 đã có | `git ls-tree f24c0e9 db/migrations`; B3 §4 |
| C3 | `README:67` P3 "chỉ luật từ khoá" | S4 có móc dò chỉ mục + viết lại bằng model (theo pack) | B1 §3.1 |
| C4 | `README:136` M2 "mã đang soát" | `execution/reports` gộp nhưng 0 importer, không nối binary | B3 §2.3, §9.1 |
| C5 | `README:168` Phase 8 ○ ("connector Zalo") | `cmd/chatbridge` chạy thật | B4 §3.1 |
| C6 | không tài liệu nào mô tả "bộ não thứ hai" của cầu | B4 §6.2: nhận ý định bằng regex + truy xuất + sinh + kiểm số + nhật ký ngoài EAIS, vượt `CLAUDE.md` §11 | B4 §6.2 |
| C7 | `README:353-359` 5 route | thêm `POST /v1/evidence` (chưa commit, không vết) | B3 §3.6, §9.10 |
| C8 | `CLAUDE.md` P8 "mọi kết quả truy được" | lượt đi cầu không qua EAIS (ảnh/MODE=llm) không có vết P8; `/v1/evidence` không vết | B4 §3.1, §3.2; B3 §9.10 |
| C9 | `README:154` luật dừng (FAIL ⇒ không mở phase dựa lời khẳng định) | Phase 1 mã đã gộp khi 0b còn 0/7 | `STATUS:107`, `STATUS:54-56` (đã được D-RM-04 cho phép) |

---

## 6. Quyết định đang treo (CHỜ chủ dự án)

Ô "Trả lời" rỗng, hoặc lời chủ dự án nói rõ còn chờ. Nguồn `CHO-QUYET-DINH.md` (working tree).

| mã | câu | dòng | ghi chú |
|---|---|---|---|
| D-MVP-01 | đổi đích MVP: A (M1 + M5 + nền vận hành + chuẩn hoá tri thức tenant; M2–M4 dời sau) / B / C | `CHO:178` | ĐỀ XUẤT 30/10; **chỉ ở working tree** |
| D-RAG-02 | 12 vai của ACL kho không có `documents.read` trong policy pack | `CHO:175` | chưa trả lời |
| D-RAG-03 (vế 26/10) | gắn hai thay đổi của `rag.Retrieve` vào cờ pack / sửa / nhận đổi (làm H1/H3/H4 −1) | `CHO:176` | "Chờ chủ dự án quyết" |
| D-AI-01 | ngưỡng CỔNG TRƯỚC AI (riêng S4 ≤ 5%) | `CHO:170` | trống |
| D-AI-04 | danh sách cụm theo họ ở pack là trần của D-AI-02 = a (4 họ: đánh giá, cảnh báo, dự báo, báo giá) | `CHO:173` | trống |
| D-AI-05 | ô bảng trống; mục 0 (26/10) đã mở vòng ngoại lệ hẹp; **H6 chưa chạy (tệp ca không có)** | `CHO:174`, `:57-58` | quyết một phần |
| D-OP-12 | luật chấm câu xác nhận chưa giải (cho H5) | `CHO:154` | "Chờ chủ dự án" |
| D-OP-10 | ô trống/"Chờ" nhưng mục 0 đã quyết 21/10 | `CHO:152` vs `:27` | chỉ cần đồng bộ ô |
| D-OP-8 | dời từ miền xây dựng ra pack | `CHO:150` | "giữ nợ có nhãn" |
| D-G7-12, 13, 14 | mâu thuẫn `04` ⇄ D7; 7 ca lộ; gấp ký tự giống cho câu hỏi | `CHO:83-85` | trống ô Trả lời |
| D-G7-15, 16, 17, 18 | hồ sơ bộ chấm v2; ai chấm mù; PASS cần bất biến 4 ô; trần chi phí | `CHO:86-89` | trống |
| D-G7-8 | khoá model do chủ môi trường đặt | `CHO:79` | quy tắc đã trả lời, khoá chưa có (`CHO:79` "chưa có biến") |
| D-H1-1, 2, 3 | cổng tính theo bộ nào; sửa 7 nhóm gốc S4; lượt chính chạy trên tập nào | `CHO:117-119` | trống (D-H1-3 thực tế đã làm theo A: H3) |
| Q-P1-9…13 | write-set Phase 1; người nhiều vai (Q-P1-10, PHẢI quyết trước Phase 5); `retry` UNKNOWN; R4/R5; C6 | `CHO:195-199` | trống |
| Q-P1-14, 15 | M5 đột biến; đo lại M4 bằng bộ P1b độc lập | `CHO:200`, `:202` | trống |
| Q-M1-01 | S8 có in đoạn đầu bản nháp bị S9 loại? | `CHO:201` | trống |
| Q-0A-13…16 | TR3 bản rời nhóm; LK7 xuyên lô; việc ngoài write-set; vân tay đơn vị không `sent_at` | `CHO:223-226` | trống |
| D-V3-04 | đo B0 (người làm tay) | `CHO:131` | hoãn tới R6 (R6 đã bị D-RM-01 thay) |
| D-RM-03 | người nghiệp vụ thật | `CHO:167` | "Chưa có" (hệ quả: mọi kết luận "trên dữ liệu giả lập") |
| D-RAG-08 đường (2) | LLM thuần khi không có tài liệu | `CHO:60` | "chờ khách trả lời im hay gợi ý" |
| D-RAG-09 | bật cho tenant thật = gửi chữ tài liệu ra 2 bên thứ ba → chờ tenant đồng ý; `EAIS_RAG_MIN_SCORE` chưa chọn | `CHO:179` | treo điều kiện |
| F-021 | công bố nguyên tử tài liệu + vector | `CHANGELOG:27`, `README:379` | "chờ quyết" |
| Chi tiền W-G7 | khoá + chi phí | `CHO:39` | "CHƯA cấp" |
| Tiêu chí G6' | chờ phê | `STATUS:105`, `ROADMAP.md:143` | `[ĐỌC]` |
| Câu đợt vNext | mục 4 `docs/bao-cao/2026-10-24-vnext-thi-cong.md` | `CHO:62` | **chưa đọc** |

Có lời đã trả (không treo, để khỏi nhầm): D-RM-01/02/04/05, D-AI-00/02/03, D-MVP-00, D-OP-9/11/13/14/15/16/17/18, D-RAG-00/01/04/05/06/07/08/09, D-KO-ANH, vNext → main, Q-S9-1…8, Q-P1-1…8, Q-0A-1…12, Q-0A-17.

---

## 7. Danh mục học: ánh xạ gợi ý pha → ID `[SUY RA]`

Từ tiêu đề mục trong `00-DANH-MUC` (chỉ đọc tiêu đề + dòng 1–75), không đọc thân.
- Lõi luồng hỏi (Phase 0b): 4.1 · 5.1 · 5.2 · 5.6 · 6.1 · 6.3.
- Truy hồi/RAG (RAG-0…8, Phase 6): 3.0 · 3.1 · 3.2 · 3.3 · 3.4 · 3.5 · 3.6 · 3.7 · 3.8 · 3.9 · 3.10.
- Hành động/COMMAND (Phase 1): 2.1 · 2.3 · 2.6.
- Agent/MCP (Phase 7, 8): 2.2 · 2.4 · 3.10.
- Đa tenant/nền tảng/scale (Phase 4, 5, 9): 6.4 · 6.5 · 6.2.
- Model/vai model trong app (D-RAG-06…09): 1.1 · 1.2 · 1.3 · 1.4 · 1.5 · 0.5 · 0.6.
- Ý định + model quyết định (S4): 4.1 · 4.2 · 4.3 · 4.4 · 4.5.
- Không có ID riêng: Workflow (Phase 2), Event (Phase 3), thu báo cáo ngày (Phase 0a), chuẩn hoá tiếng Việt (S2), thẩm quyền nguồn (S6) — khoảng trống của danh mục so với roadmap [SUY RA].

---

## 8. Chưa đọc / không chắc

1. **`docs/ROADMAP-DAY-DU.md` (roadmap hiện hành)**: toàn bộ §5b (cổng ra từng khối), §6–13 (cổng vào/ra từng pha, bài học đã đo) — tôi chỉ có bản tóm của README. Cổng ra của Phase 2–10 vì vậy ghi "chưa đọc".
2. `ROADMAP-RAG.md` (nguồn nấc RAG-0…8, §10.1–10.2 thứ tự sau MVP), `04-core-mvp.md` (7 cổng WIN), `CONG-TRUOC-AI.md`, ADR 0001–0017, `docs/bao-cao/*` (báo cáo tích hợp, vNext thi công mục 3–4 là sổ nợ + câu chờ), `docs/audit/EAIS-AUDIT-2026-10-30.md` (chưa theo dõi git, được `CHO:178` dẫn), `docs/DEBUG-LO-TRINH.md` (chưa theo dõi git).
3. Mọi số đo (117/117, 96/104, 153/157, 78,9%…) là số tài liệu ghi; **tôi không chạy lệnh đo**. Tách bạch: "Đã chứng minh" chỉ gồm các lệnh git/wc/grep nêu ở mục 1 (846 commit; 24 commit sau 25/10 không chạm CHANGELOG/STATUS; migration 0001–0011; `cmd/`, `execution/` tồn tại).
4. Đối chiếu với B1–B4 dựa vào văn bản của B; tôi không mở lại mã. B1–B4 tự khai là CHƯA chạy test/đột biến (B1 §7, B3 §10), nên cột "khớp" chỉ là khớp ĐỌC-mã, không phải khớp ĐỘNG.
5. Cây `w-prov` (chưa commit) mang `answer_mode` chuyên gia, `/v1/evidence`, các đường ảnh/tệp/hội thoại của cầu, `answerBudget = 600 s` (B1 §3.3, §6 D1; B3 §3.6, §9.11; B4 §3.2): **chưa có trong tài liệu nào** của RM1. Đây là chỗ roadmap sẽ lệch tiếp khi commit.
6. Không rõ [SUY RA, kiểm bằng cách mở DAY-DU §4.3/§9]: D-V3-04 "hoãn tới R6" còn nghĩa gì khi R6 đã bị thay; 4c "bốn kiểu doanh nghiệp" gồm kiểu nào.
7. Không rõ "nút thắt/cổng nào thật sự CHẶN": `CLAUDE.md:44-48` đòi "gate chưa từng fail phải có negative case"; B4 §6 mục 6 nêu `g7run` luôn CHẶN (`scorerFrozen=false`) — "cổng chưa từng CHO QUA". Tôi không kiểm lại.
