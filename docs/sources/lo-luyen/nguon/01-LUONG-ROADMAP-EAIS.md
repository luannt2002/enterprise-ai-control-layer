# 01: Luồng roadmap EAIS — đi đâu, qua đâu, đang ở đâu (05/11/2026)

> **Người đọc:** chủ dự án, làm backend Go/Postgres. Tệp này gộp 4 báo cáo RM1, RM2, RM3, RN1 (`bao-cao-agent/`), kiểm lại bằng git ở `f24c0e9` (main, 30/10 12:07).
> **Nhãn:** `[ĐÃ KIỂM: Kn]` = mình vừa chạy lệnh Kn (danh sách ở cuối tệp) · `[theo tài liệu, chưa đo lại]` = số do tài liệu ghi · `[theo RMx]` = lời khai của báo cáo, chưa kiểm lại · `[SUY RA]` = mình suy luận.
> **Viết tắt:** `DD` = `docs/ROADMAP-DAY-DU.md` · `CHO` = `docs/CHO-QUYET-DINH.md` bản `f24c0e9` · `ADR-n` = `docs/adr/n-*.md` · `F14` = `notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md` · `F15` = `…-audit-roadmap-tich-hop-0511.md` · `F09` = `notes/eais/z-luannt-eais-plan-rag-crm-2610.md` · `F13` = `notes/eais/z-luannt-eais-base-core-plan-2710.md` · `F12` = `…-audit-luong-tier-2710.md`.
> Chỉ đọc. Không chạy mã, test hay dịch vụ. Không mở `holdout*` (chỉ liệt kê tên tệp), `.env*`, dữ liệu khách.

---

## 0. Một trang

Đích hiện hành là một **kiến trúc tham chiếu chạy được** (ADR-0013). Trên giấy, đường đi là: MVP 5 khối trước, rồi 6 giai đoạn Phase 0a…10, mọi bước qua 2 cổng. Hôm nay MVP đạt 0/5. Từ 26/10 việc thật lệch sang làm bot tri thức cho một tenant thật, rồi dừng ngày 05/11 để audit lại.

| câu hỏi | trả lời | bằng chứng |
|---|---|---|
| Đi đâu | **lõi kiểm soát** (tenant, quyền, thực thi có kiểm, kết quả DONE/FAILED/UNKNOWN, bằng chứng, vết) + **module tuỳ chọn** (QUERY, RAG; COMMAND C0–C7 "đi cùng lõi", ADR-0013:35) + **case study** (Fuel là case đầu tiên, không phải sản phẩm) | ADR-0013:32-37 [ĐÃ KIỂM: K24] |
| Qua đâu | DD §5b: MVP M1–M5 phải RA trước. Sau đó DD §6: I (0b, 0a) → II (1, 2, 3) → III (4a–4d) → IV (5, 8) → V (6, 7) → VI (9, 10) | DD:305-362 [ĐÃ KIỂM: K3] |
| Đang ở đâu (mã) | **Có mã:** hỏi S0–S10 · lệnh C0–C7 (đúng 1 lệnh) · nạp · RAG lai bật theo pack · cầu chat `cmd/chatbridge`. **0 mã:** workflow, event, agent, CRM, MCP. **Xác thực:** chỉ chế độ dev | [ĐÃ KIỂM: K5, K10, K11, K15] |
| Đang ở đâu (cổng) | MVP **0/5**; CỔNG TRƯỚC AI "CHƯA ĐẠT" (cập nhật cuối 23/10); W-G7 **không thể cho qua** (`scorerFrozen = false`) | STATUS:37; `docs/bao-cao/CONG-TRUOC-AI.md:7,13-22`; `g7run/main.go:71` [ĐÃ KIỂM: K8, K16] |
| Việc thật | 26/10→04/11: bot tri thức cho tenant thật đầu tiên. Mở 4 vai model trong app theo pack; cầu chat mọc thành "bộ não thứ hai". 05/11: dừng case, có ĐỀ XUẤT "một lò, ba tầng", chưa duyệt | CHO:58-63,178; F14:123-132; F15:160-175 [ĐÃ KIỂM: K4, K17] |
| Sổ sách | STATUS và CHANGELOG dừng ở 25/10 (`c4f6f6e`). DD sửa lần cuối 24/10. 24 commit sau `origin/main` chưa push. Bot thật chạy binary dựng từ cây `w-prov` **chưa commit** | [ĐÃ KIỂM: K2, K22]; F14:14-16 |

```
          ┌──────── Cổng QuânIT (9 câu, phía doanh nghiệp) + Cổng gốc (4 điều) ── áp cho MỌI bước (DD §4) ───────┐
MVP (D-MVP-00) — lát dọc phải RA trước mọi phase khác, "không model trả tiền" (DD §5b)          hôm nay: 0/5
  ┌──────────────┬───────────────┬────────────────┬──────────────────┬─────────────────────────┐
  │ M1 app + vết │ M2 = Phase 0a │ M3 = Phase 0b  │ M4 = lát Phase 1 │ M5 CỔNG TRƯỚC AI        │
  │ ◐ đọc vết 79%│ ◐ mã mồ côi   │ ◐ S4 8,4% > 5% │ ◐ P1 153/157     │ ◐ L1,S2–S4 trượt        │
  └──────────────┴───────────────┴────────────────┴──────────────────┴─────────────────────────┘
        │ sau MVP: W-G7 + chi tiền model (CHO:39 "CHƯA cấp")
  I   Đóng nền       0b hỏi số Fuel ◐ ── 0a thu báo cáo ngày ◐
  II  Xương sống     1 lệnh có kiểm ◐ ── 2 workflow ○ ── 3 event ○            (D-RM-04=A: mở sau H4, không chờ G7)
  III Thực tế DN     4a tách tenant/ngành ○ ── 4b CRM chế độ A ○ ── 4c ○ ── 4d ngành 3 ○
  IV  Nền tảng       5 cứng hoá ◐ (CI, vết; thiếu xác thực thật) ── 8 tích hợp ◐ (chỉ cầu chat, ngoài bảng)
  V   Trí tuệ        6 AI nâng cao ◐ (chỉ RAG + vai model) ── 7 agent có biên ○
  VI  Quy mô         9 scale ○ ── 10 toàn cảnh ○
  trục con: RAG-0…8 (ROADMAP-RAG) nằm trong luồng L6 + Phase 6; hiện ở khoảng "RAG-6 một phần"; RAG-8 (agentic) chưa mở
  ●=xong ◐=dở ○=chưa
   (số trong sơ đồ là số của tài liệu, chưa đo lại)
```

---

## 1. Định nghĩa hiện hành và các lần đổi hướng

**Định nghĩa đang có hiệu lực** là ADR-0013 (24/10). Bản đồ pha đang có hiệu lực vẫn là DD (D-RM-01, 21/10). Từ 19/10 tới 05/11 hướng đi đổi 8 lần. Hai lần (base core, 05/11) **không có trong repo** ở f24c0e9, chỉ có ở ghi chú [ĐÃ KIỂM: K21: `git grep -il 'base core'` = 0]. Lần #8 (tenant thật) có dấu vết trong repo: `cmd/chatbridge` (commit `31c17b0`) và CHO:58-63,178.

| # | ngày | đổi gì | vì sao (lời tài liệu) | còn hiệu lực? | nguồn |
|---|---|---|---|---|---|
| 1 | 19/10 21:01 → 20/10 | **WIN MVP**: chỉ QUERY, 1 bài Fuel, 7 cổng W-G1…7, phải thắng một RAG đơn giản | "làm cái win trước, đạt rồi mới mở rộng" | Phần "chỉ QUERY tới khi đóng G7" **bị thay** (bởi #4 và #6). Khung S0–S10, RLS, bộ 117 ca còn dùng | ADR-0001; CHO:21; giờ 21:01 ở `docs/04-core-mvp.md:8` [ĐÃ KIỂM: K4] |
| 2 | 20/10 18:58 | **EACL V3**: lớp kiểm soát cho app có sẵn, MVP Customer Ops, R0–R12, G1–G6 | "Enterprise AI Systems" quá rộng | **Bị thay** 21/10. 0 dòng mã V3 (không có `customerops`). Tên module Go còn mang chữ EACL | `docs/v3/*`; RM2 §3 #4 |
| 3 | 21/10 tối | **D-RM-01**: roadmap "phạm vi rộng nhất" DD (7 mặt phẳng, luồng L0–L10, Phase 0a–10, 2 chế độ A/B, 2 cổng). **D-RM-02**: đổi lại tên EAIS | "làm theo luồng to nhất, rộng nhất… không tóm nhỏ như cái eacl" | **Bản đồ pha còn hiện hành.** Định nghĩa §1 bị #6 thay | CHO:29-30; DD:1-14 [ĐÃ KIỂM: K3, K4] |
| 4 | 22/10 | **D-RM-04 = A**: mở mã Giai đoạn II sau khi chạy H4 một lần, **không chờ W-G7** | W-G7 bị chặn vì thiếu khoá model và tiền | Còn hiệu lực. Đây là lần **đổi cổng** giữa các pha (luật cũ: "WIN thất bại thì không đi tiếp", `05-master-roadmap.md:25`) | CHO:36 [ĐÃ KIỂM: K4, K25] |
| 5 | 22/10 | **D-AI-00**: kiểm hết phần không-AI trước khi chi tiền model. **D-MVP-00**: MVP = M1–M5 ra trước mọi phase | "tránh đốt tiền ở khúc AI khi khúc trước chưa tốt" | D-MVP-00 còn (có đề xuất đổi: D-MVP-01). D-AI-00 bị **vượt trên thực tế** bởi D-RAG-06/08/09 (xem §5) | CHO:31-32; DD:305-334 [ĐÃ KIỂM: K3, K4] |
| 6 | 24/10 | **D-RAG-01/04/05**: gộp mọi nhánh (cả RAG) về main. **ADR-0013 vNext**: sản phẩm = kiến trúc tham chiếu; Fuel xuống làm case study; G7 chỉ còn là cổng giá trị của case Fuel. Phương án B′ "cổng trước, tách sau" (lát L0–L9) | 4 lần đổi hướng trong 4 ngày; 1 pack; Fuel 0/7; 0 người dùng | **Định nghĩa hiện hành.** Cây `modules/`, `adapters/` chưa dời (0 tệp) | ADR-0013:1-8,32-46; CHO:53-56 [ĐÃ KIỂM: K5, K24] |
| 7 | 26/10 → 27/10 | Ưu tiên case study RAG (RC-0…6). Mở vai model trong app **theo pack**: D-RAG-06 viết lại câu hỏi, D-RAG-08 S8 sinh câu. Kế hoạch **base core** B0–B3 ("một doanh nghiệp, một kênh") | "nối vào cái real thật" | D-RAG-06/08(1) có mã. Base core **chỉ có trong ghi chú**, đã bị #8 chen ngang | D-RAG-06 ở CHO:177; F12:147-154 [ĐÃ KIỂM: K4] |
| 8 | 27/10 tối → 04/11 | **Áp cho tenant thật đầu tiên**: cầu chat vào repo (27/10); cầu lai = D-RAG-08 đường (2) **làm ở cầu**, ngoài EAIS (28/10); đường ảnh bỏ qua EAIS (D-KO-ANH); D-RAG-09 truy hồi lai theo pack (30/10); sau đó vá ở `w-prov` chưa commit | việc thật của tenant | Đã dừng 05/11. D-MVP-01 (đề xuất đổi đích MVP theo việc này) **chưa quyết, chưa commit** | K17; CHO:63,178; F14:97-107 |
| 9 | 05/11 | Dừng case, audit lại EAIS. ĐỀ XUẤT "một lò, ba tầng": lõi giữ nguyên · 8 đường module sau cổng · case study là nơi luyện; Giai đoạn 0 trước mọi nấc mới | 9 ngày vá trong khuôn sai (F14 gốc G1–G4) | **ĐỀ XUẤT, chờ chủ dự án chọn A/B/C** | F15:116-175; F14:123-132 |

---

## 2. Bản đồ pha (một hệ đánh số chuẩn)

**Hệ chuẩn:** Phase 0a/0b, 1…10 của DD §6, cộng 5 khối MVP M1–M5 của DD §5b (các khối cắt ngang qua pha). Mọi hệ khác dưới đây chỉ là bản cũ, trục con hoặc đề xuất.

### 2.1 Ánh xạ từ các hệ cũ

| hệ | ở đâu | ánh xạ sang hệ chuẩn | hiệu lực |
|---|---|---|---|
| Phase 0–10 gốc | `05-master-roadmap.md` (19–20/10) | Phase 0 = 0b. Phase 4 "Portability" tách thành 4a–4d | lịch sử; gốc phạm vi (DD:454) |
| R0–R12 (V3) | `docs/v3/04`, `docs/ROADMAP.md` | R1→0b · R2–R6→4b · R7→sau 4b/4d · R8–R9→4d · R10 bỏ · R11→5, 9 · R12→6, 7, 8 (DD:361) | tra cứu (`ROADMAP.md:3-7`) [ĐÃ KIỂM: K3, K25] |
| RAG-0…RAG-8 | `docs/ROADMAP-RAG.md` | trục con của luồng L6 + Phase 6 | "ĐỀ XUẤT, tham khảo" (RAG:3) [ĐÃ KIỂM: K23] |
| lát vNext L0–L9 | ADR-0013 §4, báo cáo audit vNext §14 | **không phải pha**; là thứ tự dọn kiến trúc (cổng → S4 → tài liệu → `core/policy` → Fuel xuống case → RAG → CRM → mở nguồn) | L1–L6 đã gộp 24–25/10 (STATUS:18-21), nhưng cổng ra của L2 (H6 chưa chạy), L3 (tài liệu còn lệch, xem §5.2) và L5 ("0 tệp lõi" chưa đo) chưa đạt; L7 CRM 0 mã [theo RN1 §3.C] |
| base core B0–B3, tier T1–T5 | chỉ ghi chú F12, F13 (27/10) | B0 ≈ giữ của + M5 · B1 ≈ Phase 5 xác thực + Phase 6 S8 · B2 ≈ 0a nối app + 8 · B3 = MVP RA | không vào repo [ĐÃ KIỂM: K21] |
| RC-0…RC-6 | ghi chú F09 (26/10) | case study RAG, gắn vào RAG-0…7 | bị #8 chen ngang [theo RN1] |
| 8 đường V/T/R/E/C/M/A/L + Giai đoạn 0 | F15 (05/11) | tầng 2 "module sau cổng" của ADR-0013 | ĐỀ XUẤT |

**Phân xử:** RM1 đếm "3 hệ đánh số pha", RN1 đếm "5 trục". Cả hai đúng trong phạm vi mình đọc. Trong repo có 3 hệ pha (05, V3, DD) và 2 trục con (RAG-n, lát L0–L9). Ghi chú thêm 2 hệ (B0–B3, RC-n) và 1 đề xuất. Coi là pha chỉ DD.

### 2.2 Từng pha: mục tiêu, cổng, trạng thái hôm nay

Cổng vào chung của mọi pha là 2 cổng ở §3. Cột "cổng" dưới đây chỉ ghi điều kiện riêng. "Hôm nay" tính tại `f24c0e9`.

| pha (khối MVP) | mục tiêu · năng lực mở | cổng vào riêng → cổng ra | hôm nay · bằng chứng mã | ID danh mục |
|---|---|---|---|---|
| **M1** app + vết | `cmd/eais` HTTP, một lệnh dựng, CI có PG, vết bền mọi lượt | → smoke E2E xanh **và** người chỉ đọc vết chỉ đúng tầng sai ≥ 90 % | **DỞ.** Phần chạy đạt. Đọc vết 30/38 = 78,9 % [theo tài liệu, chưa đo lại: STATUS:42]. Mã: lưu vết hỏng ⇒ không giao câu trả lời (`server.go:251-261`, theo B3) | 5.5, 6.5 |
| **0b** (= M3) hỏi số đúng nghĩa, đúng nguồn | QUERY S0–S10: chuẩn hoá, thực thể, ý định, quyền, thẩm quyền nguồn, kiểm số S9 | H4 chạy một lần → báo cáo H4 + dòng S3–S7, S9 của CỔNG TRƯỚC AI đạt; sau MVP: W-G7 | **DỞ.** H4 đã chạy (có `chay.txt`). S4 là tầng sai đầu tiên ở 10/119 = 8,4 % > 5 % [theo tài liệu, chưa đo lại: ADR-0010:242]. H6 (bộ chấm vòng sửa) **chỉ có manifest ⇒ chưa chạy** [ĐÃ KIỂM: K9] | 4.1, 4.3, 5.1, 5.2, 6.1 |
| **0a** (= M2) thu báo cáo ngày | tin/tệp → bản ghi có cờ ≈/đính chính/kế hoạch, cách ly có lý do, không cộng đôi | giấy khoá + bộ ca băm trước mã → GA1–GA6 (M2); GA7–GA11 (Phase 0a RA) | **DỞ, mã mồ côi.** `execution/reports` có, migration 0009 có 4 bảng, nhưng **0 importer ngoài chính nó**. `/v1/ingest` vẫn thay trọn (`platform/pgstore/load.go:140` DELETE). Bộ 0a chỉ có manifest [ĐÃ KIỂM: K6, K9, K19, `git grep -n 'DELETE FROM' f24c0e9 -- platform/pgstore/load.go`] | 2.6, 3.2, 6.1 |
| **1** (= M4) hành động có kiểm soát | đúng **một** phiếu chênh lệch: quyền, chống trùng, đọc lại, audit | H4 đã chạy + bộ P1 băm trước mã → ca âm (gửi đôi, thiếu quyền, timeout sau khi ghi) đỏ đúng | **DỞ.** Mã có: C0–C7 + C4b, `POST /v1/commands/<tool>`, 1 lệnh `open_discrepancy_ticket` [ĐÃ KIỂM: K12]. Bộ P1 chạy MỘT lần: 153/157, X1 và X5 đỏ ⇒ "M4 CHƯA RA"; đo lại chờ Q-P1-15 [theo tài liệu: STATUS:58-61] | 2.1, 2.3, 2.6 |
| **2** workflow | điều tra → duyệt → đối soát → đóng, người trong vòng | Phase 1 đạt → phục hồi sau khởi động lại | **CHƯA.** Không có `workflows.yaml`; route WORKFLOW trả `FaultCode` (`ask.go:318-321`) [ĐÃ KIỂM: K5, K11] | 2.2, 5.5 |
| **3** event | sự kiện nạp/vượt ngưỡng/đính chính/muộn; sửa tận gốc lỗi im lặng của nạp | Phase 2 đạt → lỗi im lặng L1 có ca âm | **CHƯA**, 0 mã [ĐÃ KIỂM: K5] | 2.6 |
| **4a–4d** thực tế doanh nghiệp | 4a: 1 tenant chạy 2 ngành + 2 kênh · 4b: CRM chế độ A · 4c: 4 kiểu doanh nghiệp · 4d: ngành thứ ba | MVP → lõi ≈ 0 dòng phải sửa (`git diff --stat`) | **CHƯA.** Có 3 `pack.yaml` (1 case study Fuel trên dữ liệu giả lập + 2 ví dụ). `modules/`, `case-studies/` 0 tệp. Cổng "≥ 2 miền ⇒ 0 tệp lõi" chưa đo [ĐÃ KIỂM: K5] | 6.4, 6.5 |
| **5** cứng hoá | xác thực thật, vòng đời tenant/pack, bí mật, hạn mức, ngân sách, CI có PG | M1 → mọi cổng "0 vi phạm" có đối chứng dương | **DỞ.** Có: CI có PG, 16 bảng, vết/usage/audit chỉ-thêm, migration theo checksum [ĐÃ KIỂM: K19]. **Không có:** xác thực thật (`serve` từ chối nếu thiếu `-dev`), hạn mức, ngân sách [ĐÃ KIỂM: K10] | 6.4, 6.2, 1.2 |
| **8** tích hợp chuẩn | connector chat/email/CRM/ERP, webhook, MCP | Phase 5 → ≥ 2 bên dùng thật | **Lệch.** Không có MCP. `cmd/chatbridge` là webhook của sợi việc thật (theo ghi chú F14; trạng thái lúc chạy không kiểm được) nhưng **không có trong bảng pha** (`grep chatbridge` ở README/STATUS/CHANGELOG/CLAUDE/DD = 0) [ĐÃ KIỂM: K5, K20] | 2.4 |
| **6** AI nâng cao | model hiểu ý định, PDF/OCR, rerank, ML thực thể, model local | mỗi năng lực: lỗi đo được → ca tái hiện → baseline → benchmark | **DỞ, chỉ phần RAG.** Có 4 vai REWRITE/ANSWER/EMBED/RERANK bật theo pack + env. 0 pack bật `answer_model` / `hybrid_retrieval`; **pack ví dụ 01 bật `knowledge_fallback`** (`examples/01-knowledge-base/pack/intents.yaml:5`), đây là cổng phía pack của REWRITE (`app.go:134-139`) và của dự phòng S4 (`app.go:301`) [ĐÃ KIỂM: K15 sửa]. Model quyết định ý định (`models.Decide`) có nhưng **0 nơi gọi** (NO_JEV_NOW) [ĐÃ KIỂM: K7] | 3.4, 3.5, 3.9, 4.2, 4.4, 4.5 |
| **7** agent có biên | chỉ khi luồng cố định không quyết được | cổng năng lực đóng (CLAUDE §19) → ca chứng minh | **CHƯA**, đúng chủ ý: route AGENT trả `FaultCode` [ĐÃ KIỂM: K11] | 2.2, 3.10 |
| **9, 10** scale · toàn cảnh | HA/DR, hàng đợi; 4 loại tương tác trên ≥ 3 ngành | số đo đòi / mọi pha trước đạt | **CHƯA** | 6.2, 6.5 |
| **M5** CỔNG TRƯỚC AI | mọi dòng (L1, S2–S7, S9, vết, vận hành) có lệnh chứng minh | → ghi "CỔNG TRƯỚC AI ĐẠT" | **CHƯA.** Phần tóm tắt cập nhật 23/10 xếp S5 "CHƯA ĐẠT", L1 "KHÔNG ĐẠT"; S7 nằm ngoài MVP (D-AI-03) [theo tài liệu: `docs/bao-cao/CONG-TRUOC-AI.md:13-22`; bảng ở :47 là bản 22/10, đã cũ] | 5.1, 5.6, 6.3 |

**Phân xử trạng thái Phase 1:** RM2 ghi "XONG lát mỏng". RM1 và RN1 ghi "DỞ". Mở `STATUS.md:58-61`: bộ P1 có X1 và X5 đỏ ⇒ "M4 CHƯA RA", và chưa đo lại. ⇒ **Mã có, cổng ra chưa đạt = DỞ.** RM2 nhầm "có mã + có test theo tên" thành "xong" [ĐÃ KIỂM: K16].

---

## 3. Hai hệ cổng và các hệ cổng chồng nhau

Theo DD §4, mọi bước phải qua **2 cổng vào**. Ngoài ra còn ít nhất 7 hệ cổng ra khác, đặt ra ở những ngày khác nhau. Đang thật sự dùng: cổng QuânIT (trên giấy), M1–M5, cổng năng lực theo vai model, cổng kiến trúc trong CI. W-G7 tồn tại nhưng đóng cứng.

| cổng | gồm gì | nguồn | còn dùng? |
|---|---|---|---|
| **Cổng QuânIT** (cổng vào, theo việc) | 9 câu: giá trị · critical · dữ liệu chuẩn · phân loại · phần không cần AI · gom ngữ cảnh · hỏi lại · **ai ký độ chính xác** · đồ có sẵn | DD:95-109 [ĐÃ KIỂM: K3] | **Có**, trên giấy. Cả 3 hợp đồng (0a, Phase 1, việc 2 RAG) chấm cùng một kết quả ✓5 ◐2 ✗2. Câu 1 và câu 8 ✗ vì chưa có người nghiệp vụ (D-RM-03) [theo RM3 §4] |
| **Cổng gốc** (cổng vào, theo pha) | pha trước đạt · có lỗi đo được/ca nghiệp vụ · trả lời "ai sở hữu?" · cổng ra nhị phân có ca âm | DD:111-116 | Có. Vế "pha trước đạt" đã bị D-RM-04 nới cho Giai đoạn II |
| Luật dừng | phase FAIL thì không mở phase dựa trực tiếp vào lời khẳng định của nó; không chạy lại bộ giữ lại đã dùng | DD:118-127 | Có. Văn bản vẫn ghi "[ĐỀ XUẤT: chờ D-RM-04]" dù CHO:36 đã trả lời A ⇒ chữ cũ |
| **W-G1…W-G7** | DATA · IDENTITY · TRUTH · DECISION · CONTROL · PROOF · VALUE (thắng một RAG đơn giản) | `04-core-mvp.md` §6; ADR-0005 | **Đóng cứng.** Bị ADR-0013 hạ xuống thành cổng giá trị của case Fuel. `g7run` luôn CHẶN khi ADR-0007 còn ĐỀ XUẤT: cổng **chưa từng cho qua** [ĐÃ KIỂM: K8] |
| G1–G6 (V3) | 6 cổng Customer Ops | `docs/v3/05` §2.3 | **Chết**: V3 có 0 mã |
| **M1–M5** | 5 khối MVP (§2.2) | DD §5b | **Hệ chính thức của MVP.** 0/5 |
| **CỔNG TRƯỚC AI** | 10 dòng: L1, S2…S7, S9, vết, vận hành. Ngưỡng ví dụ: S4 sai đầu tiên ≤ 5 % | `PROMPT-BUILD-EAIS.md` §9.3; `docs/bao-cao/CONG-TRUOC-AI.md` | Chính là nội dung của M5. Không cập nhật từ 23/10 |
| Cổng năng lực mặc định đóng | mỗi vai model/agent/MCP chỉ mở khi có lỗi đo được | `CLAUDE.md:853` §19 | Có. Mở **từng vai theo pack** (D-RAG-06/08/09); test `TestKhongCoDuongGoiModelThat` được nới mỗi lần mở [ĐÃ KIỂM: `git log --format='%h %s' f24c0e9 -- cmd/eais/unit_test.go` → 3 commit mở vai (`71d0207`, `9720b78`, `0684a2f`); lệnh còn trả `31c17b0` (nới cho cầu chat) và 3 commit cũ] |
| Cổng kiến trúc vNext | danh sách loại trừ tệp dùng chung, cổng chữ miền, so thân test, cấm SKIP | ADR-0014; `architecture_test.go:111`; `scripts/cong/` | Có, chạy trong CI [theo RM3; tên test ĐÃ KIỂM: K26] |
| Cổng riêng từng hợp đồng | GA1–GA11 (0a) · X1–X9 (Phase 1) · RAG-n (mỗi nấc) · S9 đo chặn ≥ 95 %/oan ≤ 2 % | `docs/viec/*` | Có trên giấy. GA, S9 chưa đo; X đo 1 lần |

---

## 4. Luồng chạy trong mã: tài liệu nói gì, mã làm gì

Lõi khớp tài liệu **theo đọc mã** (B1–B4 không chạy test). Chỗ lệch là ở các móc model mở sau 24/10 và ở cầu chat, nơi tài liệu chưa ghi. Số dòng mã lấy ở `f24c0e9`.

| luồng | tài liệu nói | mã làm | lệch |
|---|---|---|---|
| **S0–S10 hỏi** (QUERY) | S0 nhận → S1 tenant (từ token) → S2 chuẩn hoá → S3 thực thể → S4 ý định (luật) → S5 route + quyền → S6 thực thi → S7 ngữ cảnh → S8 sinh → S9 kiểm → S10 trả + vết (`CLAUDE.md` §11; README:93) | Đúng thứ tự trong `core/pipeline/ask.go:118-368`. Route số liệu 0 lời gọi model (`answerMetric` :483-674). Route TOOL/WORKFLOW/AGENT/DIRECT_LLM trả `FaultCode` (:318-321) [ĐÃ KIỂM: K11; phần còn lại theo B1 §3.1] | (1) S4 có thêm **dò chỉ mục** (`du_phong_s4.go`) và **viết lại câu bằng model**, đều theo pack. Bảng 7 mặt phẳng không ghi. (2) README:93 nói "model ở RAG/HYBRID". Với **app** thì sai: `app.go:596` (`req.Hybrid`) chặn câu HYBRID khỏi model, nên README:216 đúng. Nhưng pipeline vẫn gửi phần HYBRID cho model (`ask.go:792`), và `g7run` không chặn ⇒ README:93 sai **đối với app**, không sai tuyệt đối [ĐÃ KIỂM: `git grep -n 'Hybrid' f24c0e9 -- cmd/eais/app.go core/pipeline/ask.go`] |
| **C0–C7 lệnh** (COMMAND) | `01-architecture.md:356`: **C5 = workflow engine**, guard + chuyển trạng thái | `execution/commands/pipeline.go:56-59`: 9 bước C0 accept · C1 tenant · C2 understand (bỏ qua) · C3 params · C4 permission · **C4b ledger** · C5 **rules** · C6 write · C7 verify (đọc lại bằng giao dịch mới). Tất định, 0 model [ĐÃ KIỂM: K12] | Cùng tên, khác nghĩa ở C5 (không có engine). C4b là lệch có chủ ý so với `CLAUDE.md` §14, chủ dự án đã chấp nhận (CHO:43, Q-P1-7). `01-architecture.md` tự gắn nhãn STALE (:3-6) |
| **Nạp** | DD L1: 10 bước; 0a đòi nạp **thêm** idempotent vào kho báo cáo | `app.ingest`: băm → `Ingest` (cách ly) → `LoadMarkdown` → `SaveQuarantine` → `LoadWithVersion` (xoá + nạp lại cả tenant trong MỘT giao dịch) → nhúng [theo B3 §3.4] | Đường 0a không nối (K6). App chỉ nạp Markdown; PDF chỉ ở bộ đo [theo B2]. `01-architecture.md:283` nói cách ly "chỉ trong RAM", nhưng có bảng `quarantine_records` (mig 0003) [ĐÃ KIỂM: K19] |
| **RAG** | `ROADMAP-RAG.md` §4: lọc quyền/phiên bản TRƯỚC khi chấm → từ khoá ∥ vector → RRF → rerank → ngưỡng "biết im" → sinh → S9 | Khớp từng bước (`rag.go`, `semantic.go`; ngưỡng ở `semantic.go:206-213`). Vector là `real[]`, tính cosine trong Go, không dùng pgvector. Nhúng/rerank lỗi thì **không** lùi về từ khoá [theo B2 §3.2] | RAG:327 nói "pgvector" chỉ là đề xuất. RAG:554 "app gắn model giả" đã cũ. Bật lai với `MinScore > 0` thì luật "chủ đề ngoài kho" bị bỏ; tài liệu không nói [theo B2] |
| **Cầu chat** (sợi việc thật) | **Không có trong bảng pha** và trong README gốc, STATUS, CHANGELOG, CLAUDE, DD (K20). Mô tả chỉ có ở `cmd/chatbridge/README.md` (212 dòng), CHO:60/63 và `docs/viec/2-tra-quy-trinh/BEN-THU-BA.md` [ĐÃ KIỂM: `git grep -l chatbridge f24c0e9 -- '*.md'`] | `cmd/chatbridge/bridge.go:109-133` có 6 đường. Chỉ đường "phòng EAIS" và `MODE=eais` gọi `/v1/ask`. Đường ảnh, câu cố định, mặc định `MODE=llm` và chân dự phòng **đi vòng lõi** [ĐÃ KIỂM: K14]. Cây `w-prov` thêm tệp/hội thoại/từng câu cũng vòng lõi, cộng `/v1/evidence` không vết [theo B4 §3.2; ĐÃ KIỂM: K22] | Lớn nhất: phần lớn lượt của bot thật không qua S4–S9, không có vết của EAIS (P8) |

---

## 5. Mâu thuẫn, xếp theo mức hại

Hại nhất là chỗ **giấy nói một đằng, việc thật đi một nẻo** mà không có quyết định nào ghi lại. Tiếp theo là chỗ tài liệu lệch mã, và cuối cùng là tài liệu lệch tài liệu.

### 5.1 Giấy ⇄ việc thật (hại nhất)

| # | giấy | việc thật | bằng chứng |
|---|---|---|---|
| A1 | MVP = Fuel chế độ B, M1–M5, "không cần model trả tiền" (DD:307) | 26/10–04/11 dồn sức vào bot tri thức cho tenant thật. D-MVP-01 (đổi đích MVP) chỉ có ở **cây làm việc**, chưa commit, chưa quyết | `git diff f24c0e9 -- CHO` = +1 dòng D-MVP-01 [ĐÃ KIỂM: K4] |
| A2 | D-AI-00: "không lời gọi model trả tiền nào trước khi CỔNG TRƯỚC AI đạt"; W-G7 "CHƯA cấp" | D-RAG-06 → 08 → 09 mở 4 vai model trong app khi M5 vẫn CHƯA ĐẠT. Quan hệ giữa hai dòng này chưa ghi vào CHO | CHO:31,39 vs :58-60,177-178 [ĐÃ KIỂM: K4] |
| A3 | D-RAG-08 đường (2) (model trả lời chung, có nhãn) phải nằm TRONG EAIS; CHO ghi "CHƯA làm" | Làm **ở cầu** (`8f86f8b`, 28/10), ngoài EAIS. `w-prov` có `answer_mode` nhưng chưa commit ⇒ một quyết định có 3 trạng thái | CHO:60; K17; K22 |
| A4 | Phase 8 ○; README/STATUS không có cầu chat | Cầu chạy thật, là "bộ não thứ hai" (regex ý định + gọi model + kiểm số riêng) | K14, K20 |
| A5 | "mọi kết quả truy được" (CLAUDE P8) | Bot thật chạy binary từ `w-prov` chưa commit, không truy về commit. 24 commit chưa push | F14:16; K2 |
| A6 | CHO:178: D-RAG-09 "chưa bật cho tenant thật… chờ tenant đồng ý" | Theo ghi chú F14 (`notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md:119-122`): bot thật chạy truy hồi lai qua **bên nhúng thứ ba** từ 30/10, rồi khôi phục và đổi nhà cung cấp nhúng. F14:134-135 ghi: "dữ liệu ra bên thứ ba chưa có đồng ý ghi lại của khách" | soát O4; điều phối đã đọc lại F14 |

### 5.2 Tài liệu ⇄ mã

| # | tài liệu | mã | bằng chứng |
|---|---|---|---|
| B1 | DD:36 "Hiện chỉ Phase 0b có mã" (§0, không có nhãn lỗi thời); DD §6 cột trạng thái đứng ở 21/10 (có nhãn) | có `cmd/eais`, `execution/commands`, `execution/reports`, CI | K3, K5 |
| B2 | `CLAUDE.md:313-318` "Multi-tenant Enterprise AI Systems Platform"; `:1034-1038` `cmd/eais/`, `execution/` là "đích" | ADR-0013 đã CHẤP NHẬN định nghĩa mới; thư mục đã có. ADR-0013:52-53: **chủ dự án tự sửa** CLAUDE.md | K20, K24 |
| B3 | ADR-0010:4 "ĐỀ XUẤT, chưa áp mã"; ADR-0012:4 "chưa có dòng mã nào trên main" | mã đã ở main | K24 |
| B4 | DD:343 "chạy H4 một lần rồi W-G7" | W-G7 không thể ĐẠT khi `scorerFrozen = false` | K8 |
| B5 | README:93 "S8 model ở RAG/HYBRID" | **Đối với app:** `app.go:596` (`req.Hybrid`) chặn câu HYBRID khỏi model. Pipeline vẫn gửi phần HYBRID (`ask.go:792`) | K13 |
| B6 | `01-architecture.md:356` "C5 workflow engine" | C5 = rules | K12 |

### 5.3 Tài liệu ⇄ tài liệu

| # | mâu thuẫn | phân xử |
|---|---|---|
| C1 | **Mã D-RAG-09 có 2 nghĩa.** Ghi chú 27/10: "HYBRID số liệu trống vẫn nối quy trình" (`v6-gia-tri-2610.md:232`). CHO tại `f24c0e9`: "embedding/rerank cho tenant tri thức" (CHO:178) | **Nghĩa hiện hành là nghĩa trong CHO** (30/10): commit `0684a2f` "truy hồi lai theo pack (D-RAG-09)". Không có commit nào mang tên D-RAG-09 theo nghĩa cũ [ĐÃ KIỂM: K17, K18]. Đọc ghi chú trước 30/10 thì hiểu sai |
| C2 | Số dòng CHO: RM1 ghi D-RAG-09 ở `:179`, RN1 ghi `:178` | Cả hai đúng: `f24c0e9` có 226 dòng, D-RAG-09 ở :178. Cây làm việc chèn D-MVP-01 vào :178 nên D-RAG-09 đẩy xuống :179. Tệp này dùng số dòng của `f24c0e9` [ĐÃ KIỂM: K4] |
| C3 | 4 định nghĩa cùng sống: DD §0 "nền tảng multi-tenant" · CLAUDE §9 "Platform" · ADR-0013 "kiến trúc tham chiếu" · V3 "control layer" | Thứ bậc ở README:17-18 là CHO > ADR > hợp đồng > CLAUDE > roadmap [ĐÃ KIỂM: `git show $R:README.md | sed -n 15,19p`] ⇒ **ADR-0013 thắng** |
| C4 | DD §4.3 vẫn ghi "chờ D-RM-04 … Giai đoạn II chỉ làm phần giấy" | CHO:36 đã trả lời A (22/10) ⇒ chữ trong DD đã cũ |
| C5 | Ký hiệu trùng: L0–L10 (luồng DD) · L0–L9 (lát vNext) · L0–L8 (cấp lò) · B0–B4 (phương án S4) · B0–B3 (base core) · B1–B4 (báo cáo lò) · R0–R12 / R0–R7 / R1–R22 | Khi trích phải ghi kèm tên hệ (ví dụ "lát L5", "luồng L6") |
| C6 | CHO có 2 bản lệch nhau: D-RAG-10 (02/11) chỉ có ở CHO của `w-prov` | Chưa có bản nào là "nguồn duy nhất" thật [ĐÃ KIỂM: K22] |
| C7 | Trạng thái nấc RAG: "RAG-4 một phần" (26/10) · "RAG-5 ĐẠT kỹ thuật" (ROADMAP-RAG, mốc 23/10) · "RAG-6 một phần" (05/11) | Ba thước đo khác nhau. Luật "nấc sau mở khi nấc trước đạt" đã bị vượt ⇒ coi là "đã làm tới RAG-6 khi RAG-1 chưa đạt" [theo RN1 §6.1] |

---

## 6. Quyết định đang treo

Chọn 14 câu chặn nhiều nhất từ 4 báo cáo (danh sách đầy đủ hơn ở mục "Bỏ sót đã bổ sung" bên dưới). Mọi quyết định đều do **chủ dự án** quyết, trừ chỗ ghi khác. Xếp theo thứ tự: cái nào chặn nhiều thứ nhất thì lên trước.

| # | mã · câu | tệp:dòng | ai quyết | chặn cái gì |
|---|---|---|---|---|
| 1 | Vai trò EAIS: A hẹp / **B lò tham chiếu (khuyến nghị)** / C chứa hết | F15:160-175 | chủ dự án | Giai đoạn 0 và mọi nấc module mới |
| 2 | **D-MVP-01**: đổi đích MVP thành M1 + M5 + nền vận hành + quy trình tri thức tenant; dời M2–M4 | CHO cây làm việc :178 (không có ở `f24c0e9`) | chủ dự án | định nghĩa "MVP RA"; số phận M2–M4 |
| 3 | **D-RM-03**: người nghiệp vụ thật ký độ chính xác. Hiện "Chưa có" | CHO:38; DD:401-408 | chủ dự án + doanh nghiệp | câu 1, câu 8 của mọi cổng QuânIT; RAG-5; mọi kết luận "trên dữ liệu thật" |
| 4 | W-G7: chi tiền + khoá model (D-G7-8) + bộ chấm v2 (ADR-0007, D-G7-15…17) | CHO:39,64; `g7run/main.go:71` | chủ dự án | mọi tuyên bố "hơn RAG / đáng giá" |
| 5 | **D-AI-01** ngưỡng CỔNG TRƯỚC AI · **D-AI-04** nhận 4 họ nghĩa bằng danh sách cụm · **D-AI-05** sửa hẹp S4CS-02 + **chạy H6** (BLOCKED: repo chỉ có manifest) | CHO:57,64,170,173-174 | chủ dự án (H6: người soạn bộ ca) | M3, M5 |
| 6 | **Q-P1-15** đo lại M4 bằng bộ độc lập · Q-P1-9…14 (Q-P1-10 phải quyết trước khi cấp nhiều vai) | CHO:201; STATUS:60-62 | chủ dự án | M4 RA; Phase 5 (nhiều vai) |
| 7 | **Q-0A-13…16** + nối 0a vào `/v1/ingest` | CHO:64 | chủ dự án | M2 |
| 8 | **D-RAG-02**: 12 vai trong ACL kho không có trong policy (a thêm vai / b sửa ACL / c giữ) | CHO:175 | chủ dự án (a cần D-RM-03) | câu tri thức của 12 vai bị S5 chặn |
| 9 | **D-RAG-03** vế 26/10: gắn 2 thay đổi của `rag.Retrieve` vào cờ pack, hay sửa, hay nhận | CHO:176 | chủ dự án | hồi quy H1/H3/H4 (−1 mỗi bộ, theo tài liệu) |
| 10 | **D-RAG-08 đường (2)** đưa vào EAIS (hiện làm ở cầu; `w-prov` chưa commit) | CHO:60; F14:129 (G1) | chủ dự án | bot đi trọn qua lõi; gốc lỗi G1 |
| 11 | **Hợp thức hoá sự đồng ý của tenant** cho dữ liệu tài liệu **đã** gửi ra bên nhúng thứ ba từ 30/10 (xem §5.1 A6); `EAIS_RAG_MIN_SCORE` chưa chọn | CHO:178 (giấy) ⇄ F14:119-122, 134-135 (việc thật) | **tenant** đồng ý + chủ dự án | dùng tiếp đường lai trên dữ liệu thật |
| 12 | Xác thực bậc 1: khoá API theo principal hay OIDC | `main.go:182-185`; F12:162 | chủ dự án | Phase 5; mọi triển khai ngoài loopback |
| 13 | Push 24 commit / tách việc case ra khỏi lõi trước | F14:14; F15:133 | chủ dự án | CI trên lõi; khả năng truy vết của bot |
| 14 | Thứ tự 4a/4b · D-OP-12 · D-G7-12…14 · sửa `CLAUDE.md` §9/§25 (chỉ chủ dự án sửa) | DD:446; CHO:64; ADR-0013:52-53 | chủ dự án | ít: tài liệu và Giai đoạn III |

Đã trả lời, để khỏi hỏi lại: D-RM-01/02/04/05, D-AI-00/02/03, D-MVP-00, D-RAG-00/01/04…09, D-KO-ANH, vNext → main [ĐÃ KIỂM: K4].

---

### 6.1 Bỏ sót đã bổ sung (theo soát O4, chưa kiểm lại từng dòng)
- **Quyết định treo khác:**
  - F-021: công bố tài liệu và vector cùng lúc;
  - PG dùng một lần cho 221 test cần PG (F15:134, theo ghi chú, chưa đo lại);
  - bot chuyển sang `MODE=eais`; 0a có thuộc base core không; nhiều tenant trong một tiến trình;
  - "đủ bằng chứng" theo PA-C hay PA-D;
  - S6 với dữ liệu có cấu trúc;
  - điều kiện mở RAG-8;
  - D-H1-1…3 (CHO:117-119), Q-M1-01 (CHO:200), D-OP-17, F-006/Q7 (ADR-0016:48), Q2/Q3/Q5 vNext (CHO:56; đã nhận theo "GO chung", chưa trả lời riêng), Q-P1-6, K2S-05, D-V3-04.
- **Đổi hướng bị bỏ:**
  - 19/10: strangler và lát dọc sâu D0–D4;
  - 23/10: D-AI-03 đưa RAG ra ngoài MVP, kèm thứ tự M3 → M2 → M4 → M1 và luật "giấy tối đa 3 vòng";
  - 29/10: "giữ EAIS gác trước";
  - đề xuất agentic RAG nấc 0–3.
- **Mâu thuẫn bị bỏ:**
  - ADR-0016 mục 2–3: RAG vẫn tự đọc vai;
  - ADR-0012:321 ghi R-01 còn mở, trong khi mã đã vá;
  - số migration kế tiếp lệch nhau giữa README:366 và STATUS:26;
  - CLI `ask`/`eval` trong `04-core-mvp` không tồn tại;
  - `Ready` không kiểm bảng `document_vectors`.

## 7. Roadmap EAIS nối với lò học thế nào

Lò (O1) đi từ L0 lên L8, mỗi cấp mở bằng một ca trượt có tên. EAIS thì đi ngược: nó có mã cho L1, L2, L6 trước, còn L3, L4, L7 là cổng đóng. Mẫu vật đọc theo luật đọc ở `README.md` §1 (tệp này bàn nhiều bài: đọc sau L7.3, tra sớm thì ghi "đã lộ").

| cấp lò (O1 §1) | pha / luồng EAIS | mẫu vật nên mổ (`f24c0e9`) | ID danh mục |
|---|---|---|---|
| **L0** LLM là hàm, phải đo | D-AI-00; vai model trong app (Phase 6) | `cmd/eais/app.go:595-624` (`answerFallback`: lỗi model ⇒ trích nguyên văn); `cmd/eais/unit_test.go:209` cổng đường gọi model | 1.1, 1.2, 1.5 |
| **L1** đúng khuôn ≠ đúng nghĩa; số do code sinh | Phase 0b / M3, luồng L2 | `core/pipeline/ask.go:483-674` (route số liệu, 0 model); `reliability/validation/binding.go` (S9) | 1.3, 4.1, 6.1 |
| **L2** model đề xuất, code chạy; khoá chống trùng; UNKNOWN | Phase 1 / M4, luồng L3 | `execution/commands/pipeline.go:56-59` (C0–C7 + C4b); `db/migrations/0004_phieu_chenh_lech.sql` | 2.1, 2.3, 2.6 |
| **L3** agent = vòng lặp do mình dừng | Phase 7, Phase 2 (**0 mã**) | không có mẫu dương. Mẫu "cổng đóng": `ask.go:318-321` | 2.2 |
| **L4** MCP chỉ là ổ cắm | Phase 8 (**0 mã MCP**) | `cmd/chatbridge/bridge.go:109-133` làm mẫu **phản diện**: kênh mọc thành bộ não thứ hai | 2.4 |
| **L5** quyết định có xác suất, định tuyến, chi phí | S4 (ADR-0010), Phase 6 "model hiểu ý định", Phase 5 ngân sách | `core/pipeline/du_phong_s4.go`; `intelligence/models/decide.go` (có mà 0 nơi gọi); bảng B0–B4 ở `ROADMAP-RAG.md:648-656` | 4.1–4.5, 6.2 |
| **L6** RAG là phần mềm, biết im | luồng L6, RAG-0…7, Phase 6 phần RAG | `intelligence/rag/rag.go` (lọc quyền trước khi chấm); `intelligence/rag/semantic.go:206-213` (ngưỡng biết im); `ask.go:682-878` | 3.0–3.9 |
| **L7** agentic, người chấm cũng bị kiểm | RAG-8 (chưa mở), M5, kỷ luật bộ giữ lại (ADR-0006) | `tenants/construction/win/g7run/main.go:66-71,141` (cổng chưa từng cho qua); `scripts/cong/cong.sh`; ADR-0006 | 3.10, 5.1–5.6 |
| **L8** cổng đóng | CLAUDE §19, Phase 6 (fine-tune, model local) | `CLAUDE.md:853` | 6.3, T8 |

**Mẫu vật về quy trình** (cho T7 mindset, không cho code): (1) chuỗi S4 ADR-0009 → ADR-0010: 5 vòng, rồi 3 vòng, nợ vẫn còn. Đây là mẫu "2 vòng KHONG-DAT cùng lớp ⇒ xét lại khuôn" [SUY RA, theo RM3 §6.6]. (2) `execution/reports`: 2.703 dòng mã [ĐÃ KIỂM: K27] đã gộp mà 0 importer, tức "mã lên main" ≠ "năng lực dùng được". (3) D-RAG-09 hai nghĩa: mã quyết định phải là duy nhất.

---

## 8. Chưa kiểm / không chắc

- **Không chạy test hay đột biến.** Mọi chữ "khớp" trong §4 là khớp khi đọc mã (của mình hoặc của B1–B4), không phải khớp khi chạy.
- Mọi số đo (H1/H3/H4, 104/119, 153/157, 78,9 %, S7 87/92, B0–B4 /30) là **số của tài liệu**. Mình chỉ đếm lại: 846 commit, 24 commit chưa push, 11 migration, 16 bảng, 3 pack, 0 importer, 0 nơi gọi `Decide`, 0 pack bật `answer_model` / `hybrid_retrieval` (pack ví dụ 01 có bật `knowledge_fallback`).
- **Chưa đọc trọn:** DD §2, §3, §5 L0–L10, §7–§8; `PROMPT-BUILD-EAIS.md` §9.3 (chỉ biết qua CHO:170 và `CONG-TRUOC-AI.md`); `docs/audit/EAIS-AUDIT-2026-10-30.md` (chưa theo dõi git, được D-MVP-01 dẫn).
- **Ghi chú 26/10–05/11:** chỉ kiểm F12:147-154, F14:14-16 và :123-132, F15:160-175, `v6-gia-tri-2610.md:232`. Phần còn lại lấy theo RN1.
- **Cây `w-prov`:** chỉ grep 3 điểm (`answer_mode`, D-RAG-10, `/v1/evidence`) và đếm 84 mục chưa commit. Không đọc diff.
- Theo RM3, chưa kiểm lại: ADR-0011:4 "Mã chưa viết" (lệch với :233 "Làn 0 đã gộp"); trạng thái từng mục của ADR-0016; số đo cổng "≥ 2 miền" của ADR-0015; ✓5 ◐2 ✗2 của các CONG-QUANIT.
- Cột "ID danh mục" và ánh xạ L0–L8 ↔ pha là **[SUY RA]** từ tiêu đề mục. Chưa có bảng ánh xạ chính thức.
- Lịch sử hội thoại của lớp viết lại lưu ở RAM hay PG (ở `w-prov`): chưa kiểm.

---

### Lệnh đã chạy (`E=/home/luannt/application/opensource/enterprise-ai-control-layer`, `R=f24c0e9`)

- **K1** `git -C $E log -1 --format='%h %ci %s' $R; git -C $E rev-list --count $R` ⇒ 30/10 12:07, 846.
- **K2** `git -C $E rev-list --count c4f6f6e..$R` ⇒ 24 · chạy **riêng từng tệp** `git -C $E log -1 --format='%h %cs' $R -- <tệp>` ⇒ CHANGELOG và STATUS `c4f6f6e` 2026-10-25; ROADMAP-DAY-DU `def8b9b` 2026-10-24 (chạy lại sau soát O4) · `git -C $E rev-list --count origin/main..$R` ⇒ 24 (origin/main là ref cục bộ, chưa fetch).
- **K3** `git -C $E show $R:docs/ROADMAP-DAY-DU.md | sed -n '1,14p;26,56p;93,130p;300,365p;398,459p'`.
- **K4** `git -C $E show $R:docs/CHO-QUYET-DINH.md | grep -nE 'D-RAG-0|D-MVP|D-RM-0|D-AI-0|D-KO-ANH|ADR-0001'`; `… | sed -n '29p;31p;39p;57p;60p;64p;175,178p'`; `git -C $E diff $R -- docs/CHO-QUYET-DINH.md` ⇒ +1 dòng D-MVP-01; `wc -l` 226 và 227.
- **K5** `git -C $E ls-tree --name-only $R cmd/ execution/ docs/adr/ db/migrations/ examples/ modules adapters case-studies`; `ls-tree -r … | grep 'pack\.yaml$'` ⇒ 3; `ls-tree -r --name-only … | grep -iE 'workflows?\.ya?ml|triggers|execution/agents'` ⇒ **rỗng** (chạy lại sau soát O4; bản đầu ghi nhầm kết quả).
- **K6** `git -C $E grep -l 'execution/reports"' $R -- ':!execution/reports'` ⇒ 0.
- **K7** `git -C $E grep -nE 'models\.(Decide|NewDecider)' $R -- '*.go' | grep -v _test` ⇒ 0.
- **K8** `git -C $E show $R:tenants/construction/win/g7run/main.go | grep -nE 'scorerFrozen|CHẶN'` ⇒ 14 dòng; các dòng chính `:71 const scorerFrozen = false`, `:141` CHẶN.
- **K9** `for d in h3 h4 h6 p1 0a; do echo "== $d"; git -C $E ls-tree -r --name-only $R docs/g7/holdout-$d/; done` (chỉ tên tệp, không mở nội dung) ⇒ h6, 0a chỉ có `holdout-manifest.json`.
- **K10** `git -C $E show $R:cmd/eais/main.go | sed -n '180,186p'`.
- **K11** `git -C $E show $R:core/pipeline/ask.go | sed -n '316,322p'`.
- **K12** `git -C $E show $R:execution/commands/pipeline.go | sed -n '52,62p'`; `git -C $E show $R:docs/01-architecture.md | sed -n '3,6p;356p'`.
- **K13** `git -C $E show $R:README.md | grep -n HYBRID`; `git -C $E show $R:cmd/eais/app.go | grep -n 'req.Hybrid'` ⇒ `:596` (grep "HYBRID" chữ hoa ra dòng chú thích, không ra :596; sửa sau soát O4).
- **K14** `git -C $E show $R:cmd/chatbridge/bridge.go | sed -n '96,100p;109,133p'`.
- **K15** `git -C $E grep -nE 'answer_model|hybrid_retrieval|knowledge_fallback' $R -- '*pack.yaml' '*intents.yaml'` ⇒ `examples/01-knowledge-base/pack/intents.yaml:5: knowledge_fallback: hoi_so_tay` (bản đầu của lệnh này bỏ sót `intents.yaml`, soát O4).
- **K16** `git -C $E show $R:docs/STATUS.md | sed -n '37,69p'`; `git -C $E show $R:docs/bao-cao/CONG-TRUOC-AI.md | sed -n '7p;13,22p;47p'`.
- **K17** `git -C $E log --format='%h %ad %s' --date=format:'%d/%m %H:%M' c4f6f6e..$R`.
- **K18** `N=/home/luannt/application/notes/eais; grep -n 'D-RAG-09' $N/z-luannt-eais-v6-gia-tri-2610.md $N/z-luannt-eais-audit-luong-tier-2710.md`.
- **K27** `for f in $(git -C $E ls-tree -r --name-only $R execution/reports | grep '\.go$' | grep -v _test); do git -C $E show $R:$f | wc -l; done | paste -sd+ | bc` ⇒ 2703 (dòng mã `execution/reports`, không tính test).
- **K19** `git -C $E grep -n 'CREATE TABLE' $R -- db/migrations` ⇒ 16 bảng.
- **K20** `git -C $E show $R:CLAUDE.md | sed -n '313,318p'`; `… | grep -nE 'cmd/eais|execution/'`; `grep -c chatbridge` trên README, STATUS, CHANGELOG, CLAUDE, DD ⇒ 0 cả 5.
- **K21** `git -C $E grep -il 'base core' $R` ⇒ 0.
- **K22** trong `eais-wt/w-prov` (chỉ đọc): `git log -1` ⇒ `f24c0e9`; `git status --short | wc -l` ⇒ 84; `grep -rn bang_chung_va_kien_thuc_nghe --include=*.go`; `grep -n D-RAG-10 docs/CHO-QUYET-DINH.md`.
- **K23** `git -C $E show $R:docs/ROADMAP-RAG.md | sed -n '3,10p'`; `… | grep -nE 'KHÔNG ĐẠT|B0|B1 |B4'`.
- **K24** `git -C $E show $R:docs/adr/0013-dinh-nghia-san-pham-vnext.md | sed -n '1,8p;32,46p;50,53p'`; `sed -n '3,4p'` của ADR-0010, 0011, 0012.
- **K25** `git -C $E show $R:docs/05-master-roadmap.md | sed -n '3,5p;25p'`; `git -C $E show $R:docs/ROADMAP.md | sed -n '1,7p'`.
- **K26** `git -C $E grep -n 'func TestKhongCoDuongGoiModelThat\|func TestSharedCodeHasNoDomainLiterals' $R`.
