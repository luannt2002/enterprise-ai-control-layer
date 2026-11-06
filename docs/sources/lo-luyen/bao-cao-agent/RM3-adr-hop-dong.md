# RM3 — 15 ADR + hợp đồng thi công từng phase (đọc trọn 28 tệp, 7.311 dòng)

Phạm vi: `docs/adr/0001–0017` (15 tệp; 0003, 0004 là số giữ chỗ của bộ V3, không có tệp: ADR-0005:13) và `docs/viec/{0a-thu-bao-cao-ngay, 1-hanh-dong, 2-tra-quy-trinh, m5-cong-truoc-ai}`.
Gốc đường dẫn: `/home/luannt/application/opensource/enterprise-ai-control-layer/`. Mã đối chiếu: commit `f24c0e9` (30/10/2026).
Nhãn: `[ĐỌC]` thấy trong tài liệu · `[SUY RA]` tôi suy · `[đối chiếu mã/B#: …]` đã so với mã hoặc báo cáo B · `[chưa đối chiếu]`.
Cách làm: mọi dòng của 28 tệp đọc bằng tool Read (tệp dài chia nhiều lượt). Đối chiếu mã chỉ bằng `git ls-tree / git grep / git log` ở `f24c0e9` (đọc), cộng đọc 230 dòng đầu `B3` (mục 0–6). Không chạy build/test. Số trong báo cáo là số ghi trong tài liệu, trừ chỗ ghi `[đối chiếu …]`.
Không ghi tên hãng/model/endpoint; chỗ tài liệu nêu tên thì tôi viết chung ("một model hiện hành", "API thanh toán", "ticket có sẵn").

---

## 1. Bảng phủ

| tệp (dưới `docs/`) | dòng | đọc trọn? | vai trò trong roadmap |
|---|---|---|---|
| adr/0001-win-mvp.md | 44 | có | khoá phạm vi WIN MVP, D1–D6; sau đó bị ADR-0013 thay phần "chỉ QUERY" |
| adr/0002-win-quyet-dinh-trien-khai.md | 81 | có | D7–D18 + phân 5 tầng (CORE/PACK/TENANT/WIN-ONLY/DEV-ONLY) |
| adr/0005-g7-hop-dong-va-sua-d5.md | 164 | có | hợp đồng G7, sửa D5 (bỏ temperature 0), R1–R4 |
| adr/0006-bo-giu-lai-doc-lap.md | 213 | có | kỷ luật bộ giữ lại: DEV/REGRESSION/HOLDOUT/PILOT; H1–H3 |
| adr/0007-bo-cham-g7-v2.md | 58 | có | đề xuất bộ chấm nội dung v2 (chưa đóng băng) |
| adr/0008-tu-vung-nhom-loi.md | 39 | có | từ vựng 27 nhóm lỗi |
| adr/0009-cong-phan-quyet-cau-xac-nhan.md | 301 | có | cổng "Đúng./Không." fail-closed; 5 vòng + bước khoá |
| adr/0010-y-dinh-s4-theo-bat-bien.md | 470 | có (2 lượt Read: 1–299, 299–471) | S4 theo bất biến; H4; nợ S4; vòng sửa 23/10; ghi chú 24/10 |
| adr/0011-phase1-hanh-dong-co-kiem-soat.md | 234 | có | Phase 1: lệnh C0–C7, `execution/commands` |
| adr/0012-phase0a-thu-bao-cao-ngay.md | 322 | có (1–231, 232–323) | Phase 0a: kho bản ghi báo cáo, TR1–TR3 |
| adr/0013-dinh-nghia-san-pham-vnext.md | 64 | có | đổi định nghĩa sản phẩm: Platform → Reference Architecture |
| adr/0014-cong-truoc-tach-sau.md | 82 | có | ba cổng phải nhìn thấy thay đổi trước mọi lát tách |
| adr/0015-ranh-gioi-module.md | 107 | có | 5 lớp + luật "≥ 2 miền mới vào lõi" + cây đích (chưa dời) |
| adr/0016-chu-so-huu-acl-tai-lieu.md | 68 | có | lõi cấp bộ lọc ACL, RAG chỉ áp |
| adr/0017-danh-tinh-migration-bang-checksum.md | 87 | có | danh tính migration = tên + checksum |
| viec/0a-thu-bao-cao-ngay/HOP-DONG.md | 979 | có (7 lượt) | hợp đồng Phase 0a (bản CÓ HIỆU LỰC, giấy khoá vòng 6) |
| viec/0a-thu-bao-cao-ngay/CONG-QUANIT.md | 269 | có | 9 câu cổng QuânIT của Phase 0a |
| viec/0a-thu-bao-cao-ngay/nhap-vong-7/HOP-DONG.md | 984 | có (7 lượt) | bản nháp vòng 7, "KHÔNG CÓ HIỆU LỰC" (HOP-DONG:1-3) |
| viec/0a-thu-bao-cao-ngay/nhap-vong-7/CONG-QUANIT.md | 273 | có | như trên cho cổng QuânIT |
| viec/1-hanh-dong/HOP-DONG.md | 932 | có (6 lượt) | hợp đồng Phase 1 (khối M4) |
| viec/1-hanh-dong/CONG-QUANIT.md | 250 | có | 9 câu cổng QuânIT của Phase 1 |
| viec/2-tra-quy-trinh/HOP-DONG.md | 113 | có | hợp đồng việc 2 (RAG tra căn cứ hiệu lực) |
| viec/2-tra-quy-trinh/CONG-QUANIT.md | 96 | có | 9 câu cổng QuânIT của việc 2 |
| viec/2-tra-quy-trinh/KE-HOACH.md | 91 | có | kế hoạch đơn vị U1…U9 của RAG |
| viec/2-tra-quy-trinh/CACH-LAM-PHIEN-RAG.md | 73 | có | luồng + cổng + luật làm việc của phiên RAG |
| viec/2-tra-quy-trinh/BEN-THU-BA.md | 72 | có | bảng bên thứ ba (dịch vụ ngoài) của RAG |
| viec/2-tra-quy-trinh/S7-BO-CA-DOC-LAP.md | 179 | có | dòng S7 của CỔNG TRƯỚC AI: bộ đo + bộ độc lập |
| viec/m5-cong-truoc-ai/S9-HOP-DONG-DO.md | 666 | có (3 lượt) | giấy đo S9 (kiểm đầu ra), khối M5 |
| **tổng** | **7.311** | **28/28 tệp** | |

---

## 2. Các lần đổi hướng của roadmap (ADR theo thứ tự thời gian)

Trục thời gian `[ĐỌC]`: WIN-first (19–20/10) → hợp đồng G7 (20/10) → kỷ luật bộ giữ lại (20→21/10) → cổng phán quyết + S4 theo bất biến (21→22/10) → mở mã COMMAND/báo cáo sau H4 (22/10, D-RM-04 = A) → MVP khối M1–M5 (22–23/10) → vNext "cổng trước, tách sau" (24/10). Tên hướng sản phẩm đổi 4 lần trong 4 ngày (ADR-0013:24).

| ADR | ngày | trạng thái (đọc) | đổi hướng gì | còn khớp mã `f24c0e9`? |
|---|---|---|---|---|
| 0001 | 20/10 | CHẤP NHẬN (tự chốt khi được cho chạy tự động; chủ dự án giữ 20/10 tối) — :3-6. **Phần "chỉ QUERY, không mở COMMAND… trước khi đóng G7" bị ADR-0013 thay** (:41-44) | Từ "kiến trúc đích rộng" sang "WIN trước": chỉ QUERY, 1 bài Fuel, tenant A + canary B, 7 cổng G1–G7, bắt buộc baseline RAG (:16). D1–D6 (:20-25) | Phần phạm vi đã bị vượt đúng như ghi chú: `execution/commands`, `execution/reports` có trong cây [đối chiếu mã/B3:§2.2-2.3]. D1–D6 còn hiệu lực cho case study Fuel (:44) |
| 0002 | 20/10 | TẠM CHẤP NHẬN (:3); D18 (thứ tự duyệt khe) **chờ chủ dự án** (:35) | Sổ D7–D18 (hybrid, truy hồi trong RAM, RLS FORCE, ràng buộc claim 6 chiều…) + phân 5 tầng (:48-62). Kết luận: không quyết định nào sai tầng tới mức phải dời mã (:64) | RLS FORCE theo GUC `eais.tenant_id`: khớp [B3:§4]. D18: `slices.Sorted(maps.Keys(...))` có ở `intelligence/router/router.go:241` [đối chiếu git grep]. G1–G6 "có bằng chứng", G7 chặn (:68) |
| 0005 | 20/10 | ĐÃ DUYỆT (D-G7-1…11) — :7 | Sửa D5: **bỏ temperature 0** (model hiện hành trả 400), một model cho mọi hệ, k lượt + `pass_count/k`, baseline B1/B2+ (:54-61), luật R1–R4 (:109-125), trần 15 USD (:50); G7 PASS/PARTIAL/FAIL (:129-133) | Client không gửi tham số sampling mặc định (`intelligence/models/chat.go:27` `Temperature *float64 // nil = không gửi`) [đối chiếu git grep]. Kết quả G7 thật: **chưa có** (khoá D-G7-8 chưa cấp, CHO dòng 79) |
| 0006 | 20/10 đêm (+§10 21/10 sáng; ghi chú 24/10) | ĐÃ CHỐT, tự chốt theo ủy quyền (:3-5) | 4 tập DEV/REGRESSION/HOLDOUT/PILOT (:26-31); chia tập bằng sha256 (:70-77); cam kết băm; tiêu chí G2'/G5'/G6' (:123-137); **H3** đóng băng bằng cam kết băm (§10 :143-194) | Mô hình "cam kết băm" đã dùng: `docs/g7/holdout-{h3,h4,h6,p1,0a}/` có manifest. **H6 và 0a chỉ có `holdout-manifest.json`, không có tệp ca/kết quả** [đối chiếu git ls-tree] ⇒ chưa chạy. Ghi chú 24/10 (:202-213): cờ `content_published:false` không cập nhật; H3, H4, P1 đã công bố |
| 0007 | 21/10 rạng sáng | **ĐỀ XUẤT**, 3 câu chờ D-G7-15/16/17 (:3) | Bản 1 (một hàm chấm thuần) làm cổng, bản 2 (giao thức JSON) không làm cổng (:18-26). Số ngoài mẫu: trượt oan 4,6 %, đạt nhầm 9,0 % — **vượt ngưỡng 2 %** (:42). Hệ quả: G7 vẫn CHẶN (:49-52) | Không có mã bộ chấm v2 trong repo (mã nguyên mẫu giữ ở máy, :53); `evals/g7.go` (v1 đã vá) còn [đối chiếu git ls-tree]. CHO:86-87 còn D-G7-15/16 |
| 0008 | 20/10 đêm | ĐÃ CHỐT TẠM (:4) | Một từ vựng 27 nhóm lỗi, hợp của 3 danh sách (:26-33); không sửa `CLAUDE.md` (:34) | Tài liệu thuần; `CLAUDE.md` P10 (16 nhóm) là tập con — khớp ý ADR |
| 0009 | 21/10 → 22/10 | ĐÃ CHỐT (:4); **KHOÁ HẲN** theo lệnh ca MVP 22/10 (:298-301) | Bất biến "PHÁN QUYẾT ⇒ CLAIM ĐÃ GIẢI ĐỦ CHIỀU" (:22); cổng fail-closed, danh sách duy nhất là danh sách CHO PHÉP (:41); 5 vòng soát + bước khoá; nợ ghi, không mở vòng 5 | `core/pipeline/claim.go` có; khoá pack `claim_neutral_words` có ở `intents.yaml` [đối chiếu git grep]. Số đo (n43 215/215…) **chưa tái lập** |
| 0010 | 21/10 (ghi nhận kết quả đến 24/10) | Dòng 4 ghi **ĐỀ XUẤT, chưa áp mã** — lỗi thời; ghi chú 24/10 (:427-431): mã đã vào main (gộp `e6e335c`), S4CS-02 KHOÁ sau 3 vòng | S4 theo bất biến (a) không-khớp ≠ ngoài phạm vi, (b) ý định theo mệnh đề hỏi, (c) tập ứng viên; **H4 chạy MỘT lần: 104/119, S4 sai đầu tiên 10/119 = 8,4 % (> 5 %), 3 câu sai nghĩa không nhãn ⇒ KHÔNG ĐẠT** (:242-244). D-AI-02 = a (sửa bằng luật, không model) (:268). Nợ S4AS-09/S4BS-10/S4BS-02… còn mở (:360-368, :417-425) | `unsupported_meanings` có ở `core/tenant/pack.go`, `intelligence/intent/intent.go` [đối chiếu git grep]. **H6 (bộ chấm độc lập của vòng sửa) BLOCKED**: chỉ có manifest (CHO:57; git ls-tree) |
| 0011 | 22/10 | **CHỐT 22/10 20:2x** (:4); nhưng :225-227 "Điều kiện chuyển ĐỀ XUẤT→CHỐT… chưa trả lời giữ nguyên ĐỀ XUẤT" và :233 "Mã chưa viết"/ "SELF REVIEW" chưa dọn | **Mở mã COMMAND** (đảo hẳn "chỉ QUERY" nhờ D-RM-04 = A): một lệnh `open_discrepancy_ticket`, pipeline C0–C7 tất định ở `execution/commands`, 3 bảng, 2 tầng chống trùng, ba trị DONE/UNKNOWN/FAILED (D1–D10, :44-53); chọn A1/B1/C1/D1/E1/F1/G1 (:108-172) | **Mã có**: `execution/commands` (command/pgticket/pipeline/tools/trace — 2.044 dòng, 148 test), route `POST /v1/commands/<tool>` ở `cmd/eais/server.go:89`, migration 0004/0005, `tenants/construction/pack/tools.yaml` [đối chiếu mã/B3:§0,§2.2,§3.3,§4; git ls-tree] |
| 0012 | 22/10 → 23/10 | Dòng 4: **ĐỀ XUẤT; giấy KHOÁ vòng 6; "chưa có dòng mã nào trên main"** (:4) — lỗi thời, ghi chú 24/10 (:317-322): bước 2–3 + kho PG đã lên main (`71c6b45`, migration `0009`) | **Mở mã báo cáo ngày** (chế độ B): kho bản ghi + sổ lần giao, hai trục cờ `kind × approx`, TR1/TR2/TR3, quyền người gửi, cách ly có người nhận (D1–D10, :54-63). 6 vòng soát: vòng 1 ĐẠT CÓ GHI CHÚ, vòng 2–6 KHÔNG ĐẠT (:7-13); vòng 6 khoá giấy theo luật "tối đa 3 vòng" (:13) | `execution/reports` có (2.703 dòng, 85 test) nhưng **0 importer ngoài chính nó**; `POST /v1/ingest` vẫn gọi `Load` thay trọn [đối chiếu mã/B3:§0,§2.3,§3.4]. R-01 (chết khoá PG, nêu ở :321) được vá bằng merge `0ba1da0` (24/10) và engine khoá theo thứ tự tăng dần [đối chiếu git log + B3:§2.3 engine.go] ⇒ **ghi chú :321 đã lỗi thời** |
| 0013 | 24/10 | CHẤP NHẬN theo GO chung 24/10 (Q2 = A, Q3 = A của báo cáo audit) (:4-6) | **Định nghĩa sản phẩm đổi**: "nền tảng multi-tenant" → "kiến trúc tham chiếu chạy được" = lõi kiểm soát + module tuỳ chọn (QUERY, RAG, COMMAND) + ví dụ/case study; Fuel là case study đầu tiên (:32-37). G7 là cổng giá trị **của case study**, không còn điều kiện mở module (:44-46). Giữ định danh chạy `eais`, module path (:40-43) | `README.md:1` đã đổi tên hiển thị; `docs/CONVENTIONS.md:9` đã đổi. **`CLAUDE.md:317` vẫn là câu cũ** "Multi-tenant Enterprise AI Systems Platform" (ADR-0013:51-52 nói để chủ dự án sửa) [đối chiếu git grep]. `go.mod` module path giữ nguyên [đối chiếu git show] |
| 0014 | 24/10 | CHẤP NHẬN (:4) | Phương án B′: **cổng trước, tách sau**. 4 cổng mù đã đo (F-011/034/014/025). Cổng kiến trúc = danh sách LOẠI TRỪ (`sharedGoFiles`); thêm cổng từ miền; `so-than` so thân test; cổng SKIP; neo đột biến đặt lại (:26-54) | `architecture_test.go` có `tenantRoots`, `sharedGoFiles`, `TestSharedCodeHasNoDomainLiterals`; `scripts/cong/{cong.sh,so-than,skip-cho-phep.txt,…}` có [đối chiếu git grep/ls-tree]. `testdata/tu-mien-cho-phep.tsv` còn **4** dòng không-chú-thích (ADR nói 29 ở mốc `3f1bf7e`) — khớp luật gỡ nợ L5 (:57) [đối chiếu git show] |
| 0015 | 24/10 | CHẤP NHẬN theo GO (:4-5) | 5 lớp lõi/module/adapter/ví dụ/case study (:26-34); luật **"≥ 2 miền mới vào lõi"**, đo bằng `git diff --stat` (đích 0 tệp lõi; > 10 tệp = đảo B′) (:38-48); **cây đích chưa dời**, dời HOÃN tới khi đủ 4 điều kiện (:74) | `core/policy` đã tách (lát L4); `modules/`, `adapters/`, `case-studies/` **0 tệp**; `examples/01-knowledge-base`, `examples/02-sme-minimal` có 27 tệp; 3 `pack.yaml` (1 construction + 2 ví dụ) [đối chiếu git ls-tree]. Phép đo "số tệp lõi phải sửa khi thêm miền thứ hai" [chưa đối chiếu: ADR nói là cổng ra của L5] |
| 0016 | 24/10 | CHẤP NHẬN theo GO (:4); bảng "Trạng thái thi công" 24/10 tối (:58-68) | Lõi cấp bộ lọc, RAG chỉ áp, một bộ tên vai, vai lạ trong ACL phải hiện ra lúc nạp (:31-40) | Mục 1 làm một phần (`Policy.Holding` ở `core/policy/policy.go:68`); mục 2 chưa trọn (`intelligence/rag/rag.go:686,703` còn duyệt `pr.Roles`); **mục 3 CHƯA LÀM** (git grep không thấy kiểm vai lạ lúc nạp) — khớp đúng bảng tự khai (:62-64) [đối chiếu git grep] |
| 0017 | 24/10 | CHẤP NHẬN; mã đã thi công cùng ADR (:4) | Danh tính migration = tên tệp + checksum; không đổi số/tên/nội dung sau khi đẩy (:20-35) | `platform/pgstore/migrate.go:24-26,44` có checksum; 11 migration 0001–0011 [đối chiếu git grep/ls-tree; B3:§2.4,§4]. Đính chính (:64-87): dữ liệu bẩn làm 0010 hỏng ⇒ 0011 không áp ⇒ `Ready` chặn `serve` — "ba mắt xích là đọc mã, chưa có test chạy trọn" (:76) |

**Ghi chú ngoài bảng**
- ADR-0006:92: sự cố quy trình có thật — 15 ca (H1 8, H2 5, pilot 2) lộ gợi ý TRƯỚC commit đóng băng nhưng không bị loại; H2 không còn sạch; bù bằng độ nhạy (bỏ 8 ca H1). Tài liệu tự gọi đó là "lệch quy trình".
- ADR-0006:200 "một bộ giữ lại chỉ dùng được một lần": chuỗi thực tế H1 → H3 → H4 → P1 (đã chạy và công bố) → H6, 0a (manifest). Mỗi lần sửa mã theo bộ cũ buộc soạn bộ mới.

---

## 3. Luồng roadmap theo tài liệu của tôi (pha/việc theo thứ tự)

Thứ tự `[ĐỌC]`: **WIN (G1–G7) → chuỗi bộ giữ lại / sửa S4 (H4) → [D-RM-04 = A] → M1 (cửa vào + vết, làn 0) → M2 Phase 0a → M4 Phase 1 → M3 sửa S4 → M5 CỔNG TRƯỚC AI (S4, S7, S9…) → Phase 2 (workflow, giao người) → 3 (sự kiện) → 4a/4b (CRM, chế độ A) → 5 (xác thực thật) → 6 (model/OCR/lệnh chữ tự do) → 8 (connector)**. Các phase 2–9 chỉ xuất hiện như tham chiếu chéo trong tài liệu của tôi (ví dụ ADR-0011 "Không làm", HOP-DONG 0a §1.2); bản đồ gốc nằm ở `ROADMAP-DAY-DU.md` (ngoài phạm vi RM3) [chưa đối chiếu].
ID danh mục học (`00-DANH-MUC-HIEU-TU-GOC.md`): dùng mã tiểu mục T0–T8 (0.1…6.5) ở dòng 75–532 của danh mục.

### 3.1 WIN + G7 (ADR-0001/2/5/6/7)
- **Mục tiêu:** chứng minh EAIS hơn một RAG đơn giản trên 1 bài Fuel (ADR-0001:16).
- **Năng lực mở:** chỉ QUERY; lớp quyền, nhận thực thể, nguồn có thẩm quyền, ràng buộc claim.
- **Cổng:** G1–G7 (`docs/04-core-mvp.md` §6, nêu qua ADR); G7 PASS = R1–R3 với cả B1 và B2+ (ADR-0005:131); WIN = G1–G6 vô điều kiện + G7 PASS + scale smoke (:135).
- **Phụ thuộc:** khoá model + ngân sách (D-G7-8), bộ chấm v2 đóng băng (ADR-0007:27-33), bộ giữ lại sạch.
- **Hôm nay:** G1–G6 "có bằng chứng, G2/G5/G6 chỉ có điều kiện vì 3 ca nhiễm" (ADR-0006:15-18); **G7 chưa chạy** (ADR-0002:68; ADR-0007:49; CHO:79 [đối chiếu git show]). ADR-0013:44-46 hạ G7 thành cổng giá trị của case study, không chặn module khác.
- **ID danh mục:** 5.1 (eval), 5.2 (so hai hệ), 5.3 (LLM-judge, thiên vị), 5.6 (đột biến), 6.3 (cổng năng lực đóng).

### 3.2 Chuỗi S4 / cổng phán quyết (ADR-0009, ADR-0010)
- **Mục tiêu:** sửa lỗi cấp lớp "danh sách đóng hỏng khi THIẾU" ở cổng phán quyết (ADR-0009) và ở ý định S4 (ADR-0010:40-42).
- **Cổng ra (brief §9.3 qua ADR-0010:242):** S4 là tầng sai đầu tiên ≤ 5 %; 0 câu sai nghĩa không nhãn.
- **Hôm nay:** H4 = 104/119, S4 **KHÔNG ĐẠT** (8,4 %, 3 sai nghĩa). Vòng sửa 23/10 (D-AI-02 = a): bộ phát triển của tác giả 102 → 0 sai không nhãn (không độc lập); H1 92 → 94, H3 113 → 121, H4 104 → 110 (bộ đã công bố, không phải bằng chứng) (ADR-0010:291-296). **H6 chưa chạy (BLOCKED)**. Nợ sai-nghĩa-không-nhãn còn (S4AS-09/S4BS-10, "tiên lượng", "có ổn không", vật tư khác) (ADR-0010:360-368, :417-425).
- **ID danh mục:** 4.1 (luật trước, model sau), 4.3 (ngưỡng), 4.5 (bài học Jev).

### 3.3 Phase 0a — thu báo cáo ngày (khối M2)
- **Mục tiêu:** mỗi lần giao một đơn vị (tin/dòng/hàng) → đúng một trong 4 kết cục có lý do (ACCEPTED/HELD/QUARANTINED/DUPLICATE); bản ghi mang cờ `kind × approx`; 0 cộng đôi/gộp oan; số bằng chữ tất định (0a HD:38-44).
- **Năng lực mở:** kho bản ghi báo cáo + sổ lần giao (chỉ-thêm); chống trùng 3 mức; quyền người gửi theo máy; cách ly lưu bền, xuất báo cáo; nhánh form/bot dùng chung hợp đồng đầu ra.
- **Cổng vào (0a HD:893-915):** H4 đã chạy (đạt 22/10); D-OP-14 (bộ đọc số) vào main (có); hợp đồng `POST /v1/ingest` của M1; việc chéo làn (Q-0A-12/15); "≈" (HT-1) sửa ở main; bộ ca độc lập đóng băng.
- **Cổng ra (0a HD:746-761):** **M2 ra khi GA1–GA6 đạt**; "PHASE 0A RA" đòi thêm GA7–GA11. GA6: đúng ≥ 97 %, phủ nhận tự động ≥ 85 %, sai im lặng S1 = 0 — **ĐỀ XUẤT, không suy từ dữ liệu** (:776). 36 đột biến DB01–DB36, 84 lớp ca LC.
- **Phụ thuộc:** làn 0 (M1: cửa vào, vết `L1.*`), làn 1 ("≈", `data/normalization`), PostgreSQL (khoá tư vấn).
- **Hôm nay:** giấy KHOÁ vòng 6. Mã: kho PG + bước 2–3 đã ở main (migration `0009`, 4 bảng) nhưng **không nối vào binary** (`grep` importer = 0) và `Ready` **không kiểm 4 bảng reports** [đối chiếu mã/B3:§0,§2.3,§5]. Bộ ca giữ lại 0a: **chỉ có manifest** (a52eb67: 249 ca, 83/84 lớp) ⇒ GA1–GA11 **chưa đo** [đối chiếu git log + git ls-tree]. "≈" đã sửa (`data/normalization/engine.go:223-225`, sau 4 ca đỏ của P1).
- **ID danh mục:** 2.6 (thực thi tất định), 5.5 (evidence workflow), 6.1 (lõi tất định), 6.4 (đa tenant).

### 3.4 Phase 1 — một lệnh tạo một phiếu (khối M4)
- **Mục tiêu:** `open_discrepancy_ticket`: đúng một phiếu OPEN cho (máy, `issue_vs_measured`, ngày), có quyền, chống trùng, đọc lại, audit; 0 model (Phase 1 HD:29-45).
- **Cổng vào (ADR-0011:210-223, HD §13):** H4 chạy (đạt); hợp đồng qua soát và Q-P1 trả lời/mặc định; bộ giữ lại P1 đóng băng trước mã (đạt 22/10 20:19: 157 ca, 23 lớp); ADR CHỐT (đạt).
- **Cổng ra (HD:635-645, :699-709):** X1 gửi đôi · X2 thiếu quyền · X3 timeout sau khi ghi · X4 nguyên tử · X5 dữ liệu · X6 biên · X7 không đổi đường hỏi · X8 đột biến M1–M26 · X9 cửa vào + vết. Cộng 7 dòng điều kiện của lệnh ca. Kết luận chỉ "cổng ra **kỹ thuật** đạt trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt" (HD:709; CQ:250).
- **Phụ thuộc:** M1 (cmd/eais, `decision_records`); không phụ thuộc S4 (ADR-0011:5, D2).
- **Hôm nay:** mã ở main [đối chiếu mã/B3:§2.2,§3.3]. **Bộ P1 chạy MỘT lần 23/10: 153/157 đạt, 4 đỏ cùng một lỗi chuẩn hoá "≈"** (git log `d614395`); sau đó "≈" sửa (`engine.go:223-225`) [đối chiếu git log/grep]. Kết quả X1–X9 sau sửa và tuyên bố "M4 RA": **[chưa đối chiếu]** (cần `docs/STATUS.md`, ngoài danh sách). Điểm hở tài liệu tự ghi: K2S-05 (lỗi dữ liệu tất định hiện `STORE_UNAVAILABLE` + `retry=same_key`, HD:932); U10 (8 lớp ca chưa khai được bằng khuôn §12.1, HD:930); đường hỏi vẫn coi câu lệnh là câu hỏi (HD §1.5).
- **ID danh mục:** 2.1 (tool calling — ở đây không có model), 2.6, 5.5, 6.3.

### 3.5 Việc 2 — tra căn cứ đang hiệu lực (RAG, nấc RAG-0…5)
- **Mục tiêu:** trả đoạn trích của bản đã duyệt, hiệu lực vào ngày hỏi, kèm `mã@vN#dòng`; hoặc thông báo xung đột/không có bản hiệu lực; người không được đọc thấy như không tồn tại (RAG HD:6-10).
- **Đơn vị:** U1 (tài liệu có phiên bản/ACL/phạm vi), U2 (`evals/rag` chạy thật), U3/U3b (bảng, đường dẫn mục), U5a (cổng chất lượng đọc), U6a (PG + chỉ mục giữ sẵn), U7a (nối pipeline, 0 model), U8a/b (so 3 hệ; bộ đo S7). **Chưa:** U4a/b (định mức → CALC), U5 (DOCX/XLSX), U6b/c, U9 (vận hành) (KE-HOACH:19-43).
- **Cổng ra theo nấc (RAG HD:86-93):** RAG-0 giấy+ca+baseline mức bằng chứng (có); RAG-1 chỉ mục RAM đạt, xoá+PG thuộc U6; RAG-2 bảng đạt, đường dẫn mục U3b; RAG-3 0 rò đạt, Recall@k thuộc U8; RAG-4 U7; RAG-5 bộ giữ lại.
- **Dòng S7 (CỔNG TRƯỚC AI):** ≥ 90 % top-3, 0 ngoài quyền, 100 % có nguồn. Bộ phát triển 30/36 = 83,3 % (KHÔNG ĐẠT, số của người làm); **bộ độc lập chạy MỘT lần 23/10: EAIS 87/92 = 94,6 %, 0/0/0 ⇒ ĐẠT** nhưng luật "biết im" đổi 5/92 câu trả lời được thành "chưa có tài liệu" và câu `khong_co` vẫn nhận đoạn 7/14 (RAG thường 14/14) (S7:157-171). Sau này thêm nhánh lai (embedding/rerank/LLM theo pack) ở D-RAG-06/08/09 (BEN-THU-BA:17-20).
- **Hôm nay:** RAG vào main 24/10 (D-RAG-05; git log `3d25add`, lát L6 `f952f6e`). Cổng QuânIT: ✓5 ◐2 ✗2 (CQ:19).
- **ID danh mục:** 3.0–3.10 (RAG), 3.6 (lọc quyền, biết im), 3.8 (đo RAG), 5.3.

### 3.6 M5 — S9 kiểm đầu ra (giấy đo)
- **Mục tiêu:** biến "CHƯA CÓ BỘ CA ĐỘC LẬP" thành một lệnh in `chặn x/y; chặn oan z/w`; ngưỡng không nới: chặn ≥ 95 %, chặn oan ≤ 2 % (S9:4-5).
- **Cổng ra (S9:498-511):** (a) băm khớp; (b) đủ mẫu n_sai ≥ 100, n_đúng ≥ 150; (c) chặn oan x = 0 trên n ≥ 150 (cận 1,977 %); (d) bỏ lọt trong k_max; (e) mỗi bản SAI lọt = một lỗi S1; (f) 0 lệch kiểm chéo; (g) in riêng xám/`chua_toi`; (h0/h/h2) đột biến BC1, BC6–BC16, K1 phải đỏ trên bộ đã công bố.
- **Hôm nay:** **chưa có `s9run`, `cam-ket-bo-s9.py` hay manifest** [đối chiếu git ls-tree: chỉ có chính tệp giấy]. Q-S9-1…8 = a (CHO:43 [đối chiếu git show]). Giấy tự dự báo **lần chạy đầu ĐỎ ở T5** (S9:25, :515). S9 thật đã đổi sau giấy (`52882fe`, 27/10 "S9 kiểm đối tượng, nhãn câu model") [đối chiếu git log].
- **ID danh mục:** 5.1, 5.6, 6.3.

---

## 4. HOP-DONG / CONG-QUANIT trùng tên — mỗi bản thuộc phase nào, giống chỗ nào

| bản | phase | trạng thái ghi ở đầu tệp | có hiệu lực? |
|---|---|---|---|
| `0a-thu-bao-cao-ngay/HOP-DONG.md` (979) | Phase 0a (M2) | "GIẤY, chưa có mã"; **KHOÁ ở vòng 6** (:3,:12) | **Có** — bản chính |
| `0a…/nhap-vong-7/HOP-DONG.md` (984) | Phase 0a | banner dòng 1-3: "BẢN NHÁP VÒNG 7 — KHÔNG CÓ HIỆU LỰC", chép từ nhánh `m2/phase0a-vong7-bo` (`e747ed6`); mở lại vòng 7 là quyết định của chủ dự án | **Không** |
| `0a…/CONG-QUANIT.md` (269) | Phase 0a | như trên | Có |
| `0a…/nhap-vong-7/CONG-QUANIT.md` (273) | Phase 0a | banner "không hiệu lực" | Không |
| `1-hanh-dong/HOP-DONG.md` (932) | Phase 1 (M4) | "ĐỀ XUẤT, GIẤY, chưa áp mã" (:3) — lỗi thời so với mã | Có (ADR-0011 CHỐT) |
| `1-hanh-dong/CONG-QUANIT.md` (250) | Phase 1 | "GIẤY, chưa có mã" | Có |
| `2-tra-quy-trinh/HOP-DONG.md` (113) | việc 2, RAG | "ĐỀ XUẤT; mô tả đúng mã trên nhánh `rag/0-viec` (chưa gộp `main`)" (:3) — lỗi thời | Có |
| `2-tra-quy-trinh/CONG-QUANIT.md` (96) | việc 2, RAG | "ĐỀ XUẤT… chưa gộp `main`" (:3) | Có |
| `m5-cong-truoc-ai/S9-HOP-DONG-DO.md` (666) | M5, S9 | "ĐỀ XUẤT, GIẤY"; khoá sau soát vòng 3 (:3) | Có (giấy) |

**Giống nhau (cả ba CONG-QUANIT Phase 0a / Phase 1 / việc 2):**
- cùng khuôn 9 câu và **cùng kết quả đếm** ✓5 (câu 2, 4, 5, 6, 7) · ◐2 (câu 3, 9) · ✗2 (câu 1, 8) — 0a CQ:42; Phase 1 CQ:37; việc 2 CQ:19;
- câu 1 và 8 ✗ cùng gốc D-RM-03 ("chưa có người nghiệp vụ"); câu 3 ◐ vì dữ liệu chưa chuẩn/lỗi im lặng L1; câu 9 ◐ vì mới so một giải pháp có sẵn bằng lập luận;
- cùng câu kết luận "trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt"; cùng nhãn bằng chứng [ĐO]/[REPO]/[CODE]/[SUY]/[NGOÀI];
- cùng chuẩn "✓ = viết ra, có nguồn (giấy), khác ✓ = đã đo của Fuel" (0a CQ:33-34; Phase 1 CQ:24-29; việc 2 CQ:11);
- cả hai HOP-DONG Phase 0a và Phase 1 cùng cấu trúc: tóm tắt → việc/phạm vi → đầu vào/ra → quyền → chống trùng → ghi/audit → ca âm → cổng ra → bộ ca độc lập → câu mở → điểm chưa kiểm chứng; cùng mẫu "bộ giữ lại đóng băng bằng cam kết băm TRƯỚC mã, chạy MỘT lần" (0a HD:824-826; Phase 1 HD §12).

**Khác nhau:** phạm vi (báo cáo ngày vs lệnh vs truy hồi tài liệu); Phase 0a và Phase 1 có 9-36 đột biến đặt trước, việc 2 dùng 12 đột biến đã chạy; Phase 0a nặng nhất về chống trùng TR3 (6 vòng soát), Phase 1 nặng nhất về ranh giới COMMIT (U1 đã đo), việc 2 là bộ đo chất lượng (S7).

**`nhap-vong-7` so với bản chính (quan sát bằng mắt khi đọc, không chạy diff; chênh đúng 5 dòng, 984 vs 979):**
- `CONG-QUANIT`: chỉ khác phần đầu — banner (dòng 1-3) và dòng "Soát" (thêm kết quả vòng 6 = R6-01/R6-02 và mô tả vòng 7, :16-17); phần thân dòng 61-273 trùng nội dung với bản chính (lệch số dòng +4).
- `HOP-DONG`: banner + dòng "Soát" (:15-16); và các chỗ **đổi luật (c)** từ "danh sách nguyên nhân" sang "điều kiện theo SỰ KIỆN bản được giữ thôi được tính vì BẤT KỲ lý do gì, móc ở chỗ ghi trạng thái": §3.1 (:234), BB7 (:244), §3.8 (:393,:397), §5.6 mục 4 (c) (:482), khối "Phương án đã bỏ ở vòng 5, 6 và 7" (:498-502), §6.2 (:526,:532-537), §7.4 (c) (:562), §8 (:578), LC15 (:630), **LC84 thêm (viii)(ix)** (:723), **DB36 viết lại** (:822), **GA9 thêm phép kiểm tính chất** (:761), U8 (:977), U14(a) (:983), U15 (:984). Số lớp ca (84) và đột biến (36) giữ nguyên.
- Lý do tồn tại: vòng 6 soát tìm R6-01 (`APPLY` đính chính làm bản được giữ `SUPERSEDED` ⇒ bản bị bác rơi khỏi tổng), "lần thứ tư một vòng soát tìm thêm một nguyên nhân cho cùng bất biến" (nháp :501). Chủ dự án khoá giấy ở vòng 6 (luật tối đa 3 vòng); R6-01/02 thành nợ có mã, "chặn bằng test đỏ trong mã" (bản chính HD:12). Bản nháp được giữ để "không mất chữ" (banner :2).
- Trong cây `f24c0e9` thư mục `nhap-vong-7/` còn một tệp thứ ba `0012-phase0a-thu-bao-cao-ngay.md` — **ngoài danh sách của tôi, chưa đọc** [đối chiếu git ls-tree].

---

## 5. Luồng chạy trong hợp đồng và độ lệch với mã (theo B3 + git)

| luồng | tài liệu mô tả | khớp/lệch với mã |
|---|---|---|
| Hỏi S0–S10 | các hợp đồng chỉ dùng như nền; "không đổi" là so với commit gốc (Phase 1 HD:620-625) | `POST /v1/ask` vẫn S0–S10; mất vết thì **không giao câu trả lời** [B3:§3.2] — khớp Phase 1 HD:518 (đối lập có chủ ý với lệnh) |
| Lệnh C0–C7 | 9 bước C0, C1, C2(skipped), C3, C4, C4b, C5, C6, C7; ba trị; chống trùng 2 tầng; ghi 3 INSERT một giao dịch; đọc lại bằng giao dịch mới (Phase 1 HD:290-300, :438-457) | **Khớp**: `pipeline.go:56-59` 9 bước, C4b tra sổ lệnh, C6 một lần `WriteTicket`, C7 `diffTicket` [B3:§2.2]. Route chỉ đăng ký khi kho là PG và pack có `tools.yaml` [B3:§3.3] |
| Nạp (C/ingest) | Phase 0a đòi nạp **thêm** idempotent vào kho bản ghi; `POST /v1/ingest` nối kho bản ghi (0a HD:146, §14.1 việc 3) | **Lệch**: `app.ingest` vẫn đọc → `SaveQuarantine` → `Load` (xoá+nạp lại cả tenant) [B3:§3.4]; `execution/reports` không có importer. Chính HD 0a nói "hôm nay ingest gọi Load" (:146,:904), nên tài liệu trung thực về hiện trạng; **bước nối là việc chưa làm** |
| Vết lượt lệnh | 9 bước C0…C7 vào `decision_records` bằng `ValidStage` mở rộng (Phase 1 HD:495-519) | Có (`commands/trace.go`, `server.go:417`); **`eais trace diff` từ chối lượt lệnh** (`cli_trace.go:103-105`) — khớp U9 [B3:§2.1,§2.2] |
| RAG | truy hồi theo ACL+phạm vi+ngày, thông báo phiên bản, 0 model (RAG HD:59-70) | Đã nối pipeline (U7a). Phần "model ngoài" trong ứng dụng: mặc định tắt, bật bằng `EAIS_*` + cờ pack (BEN-THU-BA:13-20); cổng `TestKhongCoDuongGoiModelThat` [B3:§6] |
| Chủ sở hữu ACL | lõi cấp bộ lọc, RAG chỉ áp (ADR-0016) | Làm một phần, xem §2 |

---

## 6. Mâu thuẫn

**Giữa tài liệu với nhau**
1. **Tiêu đề trạng thái lỗi thời nhưng thân đã cập nhật.** ADR-0010:4 "ĐỀ XUẤT, chưa áp mã"; ADR-0011:233 "Mã chưa viết"/":225-227 giữ ĐỀ XUẤT" (khi :4 ghi CHỐT); ADR-0012:4 "chưa có dòng mã nào trên main"; Phase 1 HD:3 "chưa áp mã" (trong khi HD:446, :921, :929 ghi [ĐO] ngày 23/10 trên mã thật); việc 2 HD:3, CQ:3 "chưa gộp `main`". Chỉ ADR-0001/0006/0010/0012/0016 có "Ghi chú trạng thái 24/10"; HOP-DONG/CONG-QUANIT không có.
2. **ADR-0010 tự mâu thuẫn.** Tên và bất biến: "S4 theo bất biến, **không theo danh sách cụm đóng**" (:1, :89); nhưng vòng 23/10 nhận 4 họ nghĩa (đánh giá/cảnh báo/dự báo/báo giá) **bằng danh sách cụm theo họ** (:334-335, tự nhận "đánh đổi, không phải đóng theo bất biến"), đồng nghĩa chưa thấy 22/37 vẫn trả số (:350, :418). D-AI-04 (chấp nhận danh sách) còn CHỜ (CHO:64).
3. **Bộ giữ lại "độc lập" bị xói mòn bởi chính tài liệu.** ADR-0006:15-18 (3 ca nhiễm), :92 (15 ca lộ trước đóng băng), :200 (dùng một lần); ADR-0010:136 "H1 89→92 KHÔNG phải bằng chứng"; :294 "số H4 sau sửa chỉ đúng trong phạm vi H4 và bộ phát triển". Đồng thời các ADR vẫn dùng chữ "0 dòng khác / 0 ca đổi" như chứng cứ hồi quy.
4. **Số cổng "ĐẠT" đứng cạnh điều kiện chưa có.** S7 bộ độc lập "ĐẠT" 94,6 % (S7:165) nhưng bộ do agent soạn chạy trên **kho giả lập do người làm soạn**, và `khong_co` nhận đoạn 7/14 (S7:171); CQ việc 2 câu 1, 8 vẫn ✗. S9 giấy tự dự báo đỏ ở T5 (S9:25) nhưng ghi nhận Q-S9 = a mặc định.
5. **Câu mở: "Trả lời" trống nhưng đã trả qua mặc định.** HOP-DONG Phase 0a §15 và Phase 1 §14 để cột "Trả lời" trống; CHO:43 ghi chủ dự án chuyển lời 23/10 "đồng ý mặc định" cho Q-0A-1…12, Q-P1-1…8, Q-S9-1…8; còn Q-0A-13…16, Q-P1-9…13 mở (CHO:64). HD Phase 1 §14 chỉ có tới Q-P1-9; Q-P1-10…13 ở tệp khác (ngoài danh sách).
6. **BEN-THU-BA.md tự lệch ngày.** Đầu tệp "Cập nhật 24/10" (:4) nhưng có mục 26/10 (D-RAG-06) và 30/10 (D-RAG-09); §1 ghi "ứng dụng vẫn không gọi dịch vụ bên ngoài, model gắn cứng là model giả" (:9) trong khi bảng :16-20 mô tả ứng dụng đã nối lai/viết lại/sinh câu khi bật cờ.
7. **ADR-0013 nói "một pack" (:19) và "0 mã chế độ A"**, đúng ở mốc `3f1bf7e`; ở `f24c0e9` đã có 3 `pack.yaml` (1 construction + 2 ví dụ) [đối chiếu git ls-tree] — lịch sử, không phải lỗi, nhưng cổng "≥ 2 miền" (ADR-0015:38-48) chưa thấy số đo 0 tệp lõi ở bất kỳ tệp nào tôi đọc.
8. **Bản nháp vòng 7 và bản chính cùng câu "không mở vòng 7"** nhưng nháp mô tả luật khác ở §5.6 (c): cùng thư mục, cùng tên tệp — dễ nhầm; chỉ banner dòng 1 phân biệt.

**Giữa tài liệu và mã (`f24c0e9`)**
1. **ADR-0012:321 "R-01 còn mở" — mã đã vá** (merge `0ba1da0`, engine khoá tăng dần + `relockError`) [đối chiếu git log + B3:§2.3].
2. **Phase 0a "mã lên main" ≠ năng lực dùng được**: `execution/reports` không được binary nào import; `Ready` không kiểm 4 bảng `report_*`; `/v1/ingest` vẫn `Load` thay trọn [B3:§0,§3.4,§5]. GA10 (vết `L1.*` từng đơn vị) và đường nạp qua HTTP chưa có chủ (Q-0A-15).
3. **ADR-0016 mục 2/3** như §2 — khớp bảng tự khai nhưng chưa đóng; D-RAG-02 vẫn lộ chỉ khi đo.
4. **`CLAUDE.md:317` còn định nghĩa cũ** dù ADR-0013 CHẤP NHẬN (README đã đổi).
5. **ADR-0011 nói `tenants/sports` chỉ có bộ ca**; ADR-0015 "DOCS_ONLY" — `tenants/sports` có trong cây [đối chiếu git ls-tree] nhưng tôi không đếm pack ở đó.
6. **Nhận xét [SUY RA], cần người có thẩm quyền xác nhận:** chuỗi S4 (ADR-0009: 5 vòng + khoá; ADR-0010: H4 → vòng 1–3 → S4CS-02 3 vòng; nợ vẫn còn) khớp mẫu "2 vòng KHÔNG ĐẠT cùng lớp lỗi ⇒ xét lại khuôn" của `CLAUDE.md` gốc. Chính ADR-0010:261 viết "danh sách đóng các cụm ghép không đủ". D-AI-02 = a (luật, không model) và việc so "luật/model/hybrid" ghi BLOCKED (ADR-0010:81-85). Tôi **không** kết luận, chỉ nêu để điều phối.

---

## 7. Quyết định đang treo (CHỜ chủ dự án)

| mục | nội dung | nguồn |
|---|---|---|
| D-RM-03 | chưa có người nghiệp vụ ⇒ câu 1 và 8 ✗ ở mọi cổng QuânIT; mọi kết luận "trên dữ liệu giả lập" | 0a CQ:43; Phase 1 CQ:38; việc 2 CQ:20 |
| Q-0A-13…16 | bản rời nhóm TR3 (mặc định a: vẫn HELD); kế thừa thực thể xuyên lô (a: chỉ trong lô); ai làm việc ngoài write-set làn 4 ("chờ"); chống trùng đơn vị không có `sent_at` (a: ghi nợ) | 0a HD:954-957; CHO:64,222-224 [đối chiếu git show] |
| Q-P1-9…13 | write-set Phase 1 (mặc định "có"); Q-P1-10 phải quyết trước khi cấp nhiều vai (Phase 5) | Phase 1 HD:911; CHO:64 |
| D-OP-17 | "2k" có là ước lượng? Giữ như cũ (danh sách lệch G1) | CHO:158 [đối chiếu git show]; 0a HD:943 |
| D-AI-01, D-AI-04, D-AI-05 | D-AI-04: chấp nhận bốn họ nghĩa bằng danh sách cụm; D-AI-05: sửa hẹp S4CS-02 + chạy H6 | ADR-0010:372-373,:447-450; CHO:64 |
| H6 | bộ giữ lại chấm vòng sửa S4 chưa soạn nội dung/chạy (BLOCKED: repo chỉ có manifest) | ADR-0010:310,:450; CHO:57 |
| D-G7-8, D-G7-12…17 | khoá model (chỉ qua biến môi trường), chi tiền, hồ sơ chính sách bộ chấm v2, người chấm mù | ADR-0005:50; ADR-0007:3; CHO:64,79,86-87 |
| D-RAG-02 | 12 vai ACL không có trong policy: a thêm vai / b sửa ACL (khuyến nghị) / c giữ | ADR-0016:46-47; CHO:175 |
| F-006 / câu Q7 | HYBRID thiếu quyền tài liệu từ chối cả câu | ADR-0016:48 |
| Q2/Q3/Q5 vNext | chủ dự án chưa trả lời riêng; GO chung 24/10 | ADR-0013:5-6; ADR-0015:5 |
| `CLAUDE.md` §9, §25 | chủ dự án tự sửa (agent chỉ đề xuất diff) | ADR-0013:51-52; ADR-0015:99 |
| Nguồn Principal `service` (Q-P1-6) | bên kích hoạt tự động của M4 chưa chạy được tới khi trả lời | Phase 1 HD:86,:908 |
| K2S-05 | lỗi dữ liệu tất định ở đơn vị ghi phiếu hiện `STORE_UNAVAILABLE` + `same_key`; đề xuất `INTERNAL_ERROR` | Phase 1 HD:932 |

---

## 8. Chưa đọc / không chắc

- **Ngoài danh sách, có tham chiếu, chưa đọc:** `docs/viec/0a-…/nhap-vong-7/0012-phase0a-thu-bao-cao-ngay.md`, `docs/viec/2-tra-quy-trinh/BAN-GIAO-U7A.md`, `docs/ROADMAP-DAY-DU.md`, `docs/ROADMAP-RAG.md`, `docs/STATUS.md`, `docs/CHO-QUYET-DINH.md` (chỉ grep vài dòng bằng `git show … | grep`), `docs/bao-cao/**`, `docs/g7/**`, mọi `holdout*` (chỉ liệt kê tên tệp bằng `git ls-tree`, không mở).
- **B1, B2, B4:** không đọc; B3 đọc dòng 1–230. Các khẳng định về `core/pipeline`, `intelligence/*`, `tenants/*` dựa trên `git grep/ls-tree`, không đọc thân mã.
- **Không tái lập:** mọi con số đo trong ADR (n43 215/215, 117/H1/H3/H4, 735.000 câu, mô phỏng TR3, S7 87/92, P1 153/157 ngoài dòng tiêu đề git log) là số **ghi trong tài liệu**, chưa chạy lại. Số lớp ca 84 / đột biến 36 / 157 ca P1 / 249 ca 0a: tôi không đếm lại.
- **Nhap-vong-7 vs bản chính:** so bằng mắt khi đọc từng lượt, không chạy `diff`; có thể sót chênh lệch nhỏ ở những đoạn tôi cho là "trùng".
- **Trạng thái X1–X9 sau sửa "≈"** và tuyên bố "M4 RA"/"M2 RA": chưa đối chiếu (thiếu `STATUS.md`).
- **Cổng "≥ 2 miền" (ADR-0015)** có số đo thật không: chưa thấy.
- **Quy mô hạ tầng ADR-0017 (đính chính 0010→0011→`serve` chặn):** tài liệu tự ghi "đọc mã, chưa có test chạy trọn".
