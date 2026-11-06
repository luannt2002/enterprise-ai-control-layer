# Audit EAIS — báo cáo tổng hợp (mốc `ed3f14a`, 30/10/2026)

> **Cách audit.**
> - **Người làm:** 4 agent chỉ đọc, mỗi agent một trục: A1 kiến trúc + roadmap · A2 luồng nghiệp vụ + chất lượng mã · A3 control / bảo mật / chi phí · A4 test / vận hành / tài liệu.
> - **Phản biện chéo:** mỗi agent đọc ba báo cáo còn lại, ghi mâu thuẫn, chỗ nói quá và chỗ cả bốn cùng bỏ sót.
> - **Tổng hợp:** bản này gộp 4 báo cáo và 4 bản phản biện, gỡ mâu thuẫn, loại mục không có bằng chứng.
> - **Mốc:** HEAD `ed3f14a` (29/10/2026), hơn `origin/main` 20 commit chưa push. Audit ngày 30/10/2026.
> - **Giới hạn:** không sửa / commit gì trong repo; không gọi cổng đang phục vụ khách; không đọc `.env`.
>   - Test và đột biến chạy trên bản sao (A3: `git archive HEAD`; A4: clone sạch) với PG tạm riêng.
>   - Hạ tầng sống chỉ quan sát: cờ tiến trình, cấu hình container, đếm dòng log, truy vấn ĐẾM.
> - **Nguồn số:** ghi trong ngoặc.
>   - [A1]…[A4]: agent đã chạy lệnh (lệnh nằm ở báo cáo gốc); [Ax-pb]: bản phản biện của agent đó.
>   - [ĐP]: điều phối đo. [TH]: người tổng hợp vừa chạy lại bằng lệnh chỉ đọc trong repo.
>   - Số không có nhãn [TH] là số người tổng hợp chưa tự chạy lại.
> - **Nhãn trạng thái:** ĐÃ XONG / LÀM DỞ / CHƯA LÀM.
> - **Nhãn độ chắc:**
>   - ĐÃ CHỨNG MINH: có lệnh tái lập, hoặc đã đọc trọn chuỗi mã.
>   - MỚI NGHI: kèm cách kiểm.
>   - CHƯA XÁC MINH.
> - **Phạm vi kết luận nghiệp vụ:** trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt (D-RM-03), trừ chỗ ghi "bản sống".
> - **Soát:** bản tổng hợp do một agent viết; điều phối soát lại: quét tên hãng / tên khách / đường dẫn / IP (0 chỗ), đối chiếu ngẫu nhiên 6 `tệp:dòng` với mã ở HEAD (khớp; sửa 1 đường dẫn ở báo cáo khác), thêm dòng P2-12b (đọc PDF nhiều cột) từ audit dữ liệu thật cùng ngày. Chưa có soát độc lập thứ hai.

**Đính chính đã áp khi gộp** (mâu thuẫn giữa các báo cáo: bên đúng + cách kiểm)

| # | Điều | Bên đúng | Kiểm bằng |
|---|---|---|---|
| Đ1 | Đường ảnh của cầu ở bản sống | **TẮT**: danh sách phòng đọc ảnh rỗng, cấu hình không có biến ảnh. A3-pb ghi "1 phòng" là nhầm với số phòng đi EAIS | [ĐP] dòng khởi động của cầu |
| Đ2 | 20 lượt HTTP 400 trong log EAIS sống | Điều phối gửi tay ngày 29/10 (sai tên trường / thiếu `conversation_id`). Không phải lỗi từ chat | [ĐP] |
| Đ3 | Nhãn câu dự phòng | Mặc định trong mã: "không có trong tài liệu đã nạp" (nhãn `cmd/chatbridge/main.go:46`, lời dặn model `:40`). Bản sống ghi đè thành "chưa tìm thấy trong tài liệu". Nhãn vẫn gắn cả khi EAIS chưa tra kho | [ĐP]; [TH] `answer.go:299,303`, `router.go:191-196` |
| Đ4 | Chữ PDF của tài liệu có trong app không | **Không** — chỉ có ở thư viện + bộ đo. A1 sai; A2, A4 đúng | [TH] `git show --stat fa84fa3` chỉ chạm `intelligence/rag`, `intelligence/models`. `cmd/eais/app.go:405` chỉ gọi `rag.LoadMarkdown`. PDF ở `:398` là bộ đọc số liệu Fuel, có từ trước |
| Đ5 | Migration kế tiếp | `README.md:366` sai (ghi 0010). `docs/STATUS.md:26` đúng (0012). `STATUS.md:35` (0010) nằm trong khối lịch sử đã gắn nhãn ở `:5-6`. A1, A4 đúng; A2 và A2-pb sai một nửa | [TH] `sed -n 1,40p docs/STATUS.md`; `ls db/migrations` có tới 0011 |
| Đ6 | Số biến trong `.env.example` | 40 biến `EAIS_`, 0 biến `EAIS_PG_*` / biến của cầu. A3 ghi 36 là đếm sai; kết luận "thiếu biến" vẫn đúng | [TH] `grep -c '^EAIS_' .env.example` = 40 |
| Đ7 | Số hàm `TestServerVetKhongLoBiMat*` | 2 hàm (`cmd/eais/vet_bi_mat_test.go:18,172`), không phải 3 | [TH] grep |
| Đ8 | DB tenant thật nằm trên container PG dev | **ĐÃ CHỨNG MINH.** A3 đọc DSN trong script vận hành ngoài repo; A4 khớp `code_version` của vết với băm binary đang chạy | [A3], [A4] |
| Đ9 | Cấu hình bản sống | `serve -dev`. Model S8 BẬT. Viết lại câu hỏi TẮT. Dự phòng model BẬT. Pack sống bật `answer_model` và có khai `exclusive_subjects` | [A3], [A4] (cmdline), [A3-pb], [ĐP] |
| Đ10 | R-01 (chết khoá ở 0a) | **Đã đóng**: `b1d160c` là tổ tiên của HEAD, `TestPG_R01_…` PASS. A2 P1-8 và `README.md:26,378` ghi "còn mở" là cũ | [A4]; [TH] đọc `README.md:26,378` |
| Đ11 | Bộ ca nhiều lượt cho lớp viết lại câu hỏi | Khung đo CÓ (`evals/rag/case_study_test.go:48,140,160,330-331`). Bộ ca nạp từ ngoài repo | [A2-pb] |
| Đ12 | "Mỗi commit kèm soát độc lập + đột biến" (A1 §7) | Hạ thành **lời khai**: 13/20 commit có khai. 5 commit mã 26–27/10 (`71d0207`, `96aee35`, `fa84fa3`, `b7e97a7`, `df37f46`) không khai đột biến. `docs/bao-cao/soat/` dừng ở 23/10 | [A4-pb]; [TH] `git log -1 -- docs/bao-cao/soat/` = `d6c463d` 23/10 |
| Đ13 | "Phase 5 là 0 dòng mã" (A3) | Chỉ 3 mục là 0 dòng: xác thực thật, hạn mức, ngân sách chi phí | [A1-pb] |
| Đ14 | Race detector | 0 cảnh báo trên phần KHÔNG cần PG. `observability/traces` hết giờ sau 10 phút, chưa đo được | [A4], [A2-pb] |
| Đ15 | Số test (A1 đếm `func Test`) | Cổng chạy 116 test cấp cao ở `cmd/eais`, 146 ở `execution/commands`. A1 đếm lẫn `TestMain` và test nằm sau thẻ build | [A4-pb] |

## 1. Kết luận

1. **Giai đoạn:** trước MVP.
   - MVP chưa ra (0/5 cổng); đường găng MVP đứng từ 24/10.
   - Từ 26/10, sức làm chuyển sang bot tài liệu qua cầu chat. Bot đang phục vụ một tenant thật trên hạ tầng dev.
   - Không có dòng quyết định nào đổi thứ tự ưu tiên.
2. **% hoàn thành:**

   | Phạm vi | Theo cổng | Theo thi công |
   |---|---|---|
   | MVP M1–M5 | 0/5 = 0% | ≈ 37% |
   | Phase 0b–10 | 0/15 | ≈ 15% |
   | RAG-0…8 | 1/9 | ≈ 44% |

3. **Cách tính:**
   - Thang cổng = số mốc có cổng ra đạt / tổng. Đây là số duy nhất được phép báo ra ngoài.
   - Thang thi công là của A1, là ước lượng chứ không phải số đo. Chấm mỗi mốc:
     - 1 = cổng đạt;
     - 0,5 = mã chạy, có test, cổng chưa đạt;
     - 0,25 = một phần mã, hoặc mã chưa nối;
     - 0 = giấy hoặc chưa có.
4. **3 rủi ro lớn nhất:**
   - (1) **P0-1** — dữ liệu và vết của tenant thật nằm trên PG dev: tmpfs, `trust`, chung container với DB test đang sát trần RAM. Chỉ có 1 bản sao lưu làm tay, không có lịch.
   - (2) **P1-1, P1-3, P1-4** — người thật dùng bot khi chưa có xác thực thật, và bot giữ toàn quyền. Cầu hỏi model cả khi EAIS chưa tra kho, và câu model không có vết.
   - (3) **P1-8** — 20 commit chưa push mang mã việc nội bộ mang chữ viết tắt định danh khách. Đã push lên repo công khai thì không rút lại được.
5. **3 việc làm ngay:**
   - (1) Tách PG sống: volume bền, mật khẩu, tự khởi động. Thêm sao lưu theo lịch có thử khôi phục, và giám sát tiến trình cho hai dịch vụ.
   - (2) Đổi mã việc / tên nhánh / thông điệp commit, thêm cổng tên khách, rồi push nhánh để CI chạy lần đầu trên 20 commit.
   - (3) Ở cầu: chặn bí mật ở phòng LLM, chỉ dự phòng khi EAIS đã tra kho, ghi vết bền cho mỗi lượt model. Chủ dự án đã chốt (29/10) "đã @ bot là phải trả lời" ⇒ KHÔNG tắt dự phòng; làm ba việc này trên đường dự phòng đang chạy.

## 2. Roadmap vs thực tế

Hai câu hỏi tách riêng (theo A1-pb):
- "Luồng mã chạy đầu–cuối chưa?" (A2) — có cho L2, L3.
- "Cổng ra của mốc đạt chưa?" (A1) — chưa mốc MVP nào đạt.

| Mốc | Trạng thái | Bằng chứng | Ghi chú |
|---|---|---|---|
| **M1** app + vết | LÀM DỞ | `cmd/eais/server.go:79-92` (healthz, ask, ingest, trace, commands); vết bền ở migration 0003; CI có PG (`.github/workflows/ci.yml:28-43,82-105`). Cổng cục bộ ở HEAD: 2.835 test, 0 fail, 4 skip đều trong danh sách cho phép; smoke 21/21 từ clone sạch [A4] | **Cổng CHƯA đạt.** Vế "người đọc vết chỉ đúng tầng sai ≥ 90%" = 30/38 = 78,9% (`docs/bao-cao/2026-10-23-do-nguoi-doc-vet-lan2.md`), chưa đo lại. CI chưa chạy trên 20 commit [TH `git rev-list --count origin/main..HEAD` = 20] |
| **M2** báo cáo ngày (0a) | LÀM DỞ | `execution/reports`: thư viện + kho PG (migration 0009); 0 gói ngoài test import nó [TH]. `execution/reports/doc.go:39-40` tự ghi "chưa làm" | **Cổng CHƯA đạt.** Bộ 0a BLOCKED: tệp ca không có trên máy, chỉ có manifest băm (`docs/STATUS.md:25` [TH]). Bước 4–9 của hợp đồng 0a chưa có [A1] |
| **M3** hỏi số đúng nghĩa (0b) | LÀM DỞ (bị chặn) | H4 chạy một lần: 104/119 (`docs/STATUS.md:78` [TH]). Cổng WIN ở HEAD: H1 96/104, H3 122/134, H4 109/119; 30 ca đỏ khoá theo tên [A4]. Dòng S4: 10/119 = 8,4% > 5% [A1, tài liệu] | **Cổng CHƯA đạt.** H6 BLOCKED, chỉ có manifest (`CHO:57` [TH]). Vòng ngoại lệ hẹp S4 ngày 26/10 (`CHO:58`) chưa làm. D-AI-04 chưa có câu trả lời [A1] |
| **M4** chênh lệch → một phiếu (Phase 1) | LÀM DỞ (mã xong) | `execution/commands`: 146/146 PASS trên PG [A4]; route ở `server.go:87-91`. Bộ P1 chạy một lần: 153/157, X1/X5 đỏ; nguyên nhân "≈" đã sửa ở `d43a1bf` (`CHO:200` [TH]) | **Cổng CHƯA đạt:** Q-P1-15 chưa có câu trả lời; còn chờ D-RM-04 (`ROADMAP-DAY-DU.md:323`). Smoke không gọi `/v1/commands` [A4] |
| **M5** CỔNG TRƯỚC AI | LÀM DỞ | `docs/bao-cao/CONG-TRUOC-AI.md:7,17-18`: "CHƯA ĐẠT", sửa lần cuối 23/10 (`7f8eee1`) [TH] | L1, S2–S4, vết: không đạt. S5, S6, S9: chưa có bộ độc lập. Model đã bật trong app trước khi cổng này đạt (§5 #3) |
| Phase 0b / 0a / 1 | LÀM DỞ | như M3 / M2 / M4 | — |
| Phase 2 workflow, 3 event | CHƯA LÀM | `RouteWorkflow` và `EntryEvent` (`core/contracts/contracts.go:197`) có khai nhưng 0 chỗ dùng [A1] | Cổng import / hợp đồng có khai trước mà không dùng |
| Phase 4a tenant / ngành / kênh | LÀM DỞ (bước đầu) | ADR-0015; pack thứ hai `examples/02-sme-minimal` có test [A1] | Mỗi tiến trình chỉ phục vụ một tenant, kênh gắn cứng với tenant (`cmd/eais/app.go:227`) [A1-pb B3] |
| Phase 4b–4d | CHƯA LÀM | 0 client tới app khách; `tenants/sports` chỉ có bộ ca [A1] | — |
| Phase 5 cứng hoá | LÀM DỞ | Đã có: HTTP, CI có PG, vết bền, migration checksum (ADR-0017), `Ready` kiểm RLS | 0 dòng mã cho: xác thực thật (`cmd/eais/main.go:179-182` [TH]), hạn mức, ngân sách chi phí |
| Phase 6 AI nâng cao | LÀM DỞ (làm trước MVP) | Trong app: viết lại câu hỏi (`app.go:137`, D-RAG-06, TẮT ở bản sống) và model S8 (`app.go:152`, D-RAG-08, BẬT) | Chữ PDF tài liệu chỉ có ở thư viện / bộ đo (Đ4). Chưa có model hiểu ý định, OCR |
| Phase 7 agent | CHƯA LÀM | `RouteAgent` có khai, không dùng [A1] | — |
| Phase 8 tích hợp | LÀM DỞ (làm trước MVP) | `cmd/chatbridge`: 92 test cấp cao, đều với máy giả [A4]; một tenant thật đang dùng | Cổng "≥ 2 bên dùng thật": CHƯA. Không có ADR (§5 #2) |
| Phase 9 scale, 10 toàn cảnh | CHƯA LÀM | — | — |
| RAG-0 việc, bộ ca, baseline | ĐÃ XONG (theo chữ của cổng) | `docs/viec/2-tra-quy-trinh/` (hợp đồng, bộ ca độc lập, manifest); 2 baseline [A1] | Chưa có người nghiệp vụ duyệt — cổng cho phép ghi như vậy |
| RAG-1 nạp / RAG-2 cắt đoạn | LÀM DỞ | App có: Markdown + phiên bản (0007), ID tất định, đường dẫn mục, bảng lặp header (`TestCatBang*` PASS [A4]) | PDF / SQL chỉ ở thư viện (Đ4). Chưa có DOCX, scan / OCR. Đoạn được cắt lại trong RAM ở mỗi tiến trình [A2] |
| RAG-3 truy hồi + quyền + phiên bản | LÀM DỞ (gần xong) | Lọc tenant / vai / phạm vi / hiệu lực trước khi chấm (`intelligence/rag/rag.go:773-797`); đột biến `allowed → true` làm test đỏ [A3] | Ngưỡng Recall chưa có người chốt |
| RAG-4 sinh câu có kiểm | LÀM DỞ | Model S8 `9720b78`; S9 kiểm đối tượng `52882fe` — CHỈ chạy khi pack khai `exclusive_subjects` (0 pack trong repo khai [TH]) | Chưa đo đủ các vế trên bộ độc lập với đường app |
| RAG-5 giữ lại + nghiệm thu | LÀM DỞ | Dòng S7 trên bộ độc lập 87/92 [A1, tài liệu] | Chưa nghiệm thu, chưa ghi "RAG RA" |
| RAG-6 nâng cấp theo bằng chứng | LÀM DỞ | Đường lai (vector + xếp lại) chỉ có ở `evals/rag`; app chỉ truy hồi từ khoá (`platform/pgstore/pgstore.go:31-33`) | Chờ quyết embedding (§8b #6) |
| RAG-7 vận hành | LÀM DỞ (ít) | Thử lại có trần; nhà cung cấp chỉ cấu hình qua biến môi trường | Chưa có thử tải, chi phí theo lượt ở cầu, xác thực thật |
| RAG-8 nâng cao | CHƯA LÀM | Đường ảnh của cầu gửi ảnh thẳng tới model (đang TẮT) — đó không phải truy hồi đa phương thức | — |

`ROADMAP-DAY-DU.md` §11 ("Ngay bây giờ", `:428-435`) đã làm gần hết, chỉ còn "đóng 0b" ⇒ mục này đã cũ [A1].

## 3. Sơ đồ flow thực tế (theo A2, đã sửa theo phản biện + cấu hình bản sống)

Chú giải màu: đỏ = gãy hoặc hở trên đường sống · vàng = chạy được nhưng có rủi ro · xám = có mã, đang TẮT ở bản sống.

```mermaid
flowchart TD
  U["Thành viên nhóm chat gọi bot"] --> HK["Cầu cmd/chatbridge: POST /v1/hooks/chat-question<br/>khoá Bearer so hằng thời gian, chống trùng, hàng đợi có trần<br/>bridge.go:216-359"]
  HK --> SEL{"answererFor<br/>bridge.go:114-133"}
  SEL -- "câu kèm ảnh + phòng ảnh" --> IMG["đường ảnh: tải ảnh chặn IP riêng, gửi model<br/>bridge.go:147-194 — TẮT ở bản sống"]:::tat
  SEL -- "phòng ngoài danh sách EAIS, MODE=llm" --> LLM["phòng LLM: model + lịch sử trong RAM<br/>KHÔNG có cổng bí mật — answer.go:101-110, 195-197"]:::gay
  SEL -- "phòng trong danh sách EAIS" --> EA["POST /v1/ask bằng MỘT token dev cho cả phòng<br/>answer.go:313-354"]:::canh
  EA --> AU["EAIS serve -dev: token suy từ world.yaml, vai của bot toàn quyền<br/>main.go:179-182, auth.go:99-123"]:::canh
  AU --> S03["S0–S3: thân nghiêm, tenant từ token, chuẩn hoá, thực thể<br/>server.go:348, ask.go:112-125"]
  S03 --> S45{"S4 luật ý định + S5 router<br/>intent.go:410, router.go:139"}
  S45 -- "không ý định nào khớp" --> REJ["REJECT / OUT_OF_SCOPE — 0 lần tra kho<br/>router.go:191-196"]
  S45 -- "số liệu SQL, CALC, HYBRID" --> MET["Catalog + facts có RLS, câu theo mẫu, 0 lời gọi model<br/>ask.go:483-674"]
  S45 -- "RAG" --> P4{"câu đòi lượng nghiệp vụ? luật P4<br/>ask.go:698-703"}
  P4 -- "có" --> IE["INSUFFICIENT_EVIDENCE, không gọi model"]
  P4 -- "không" --> S67["S6 từ khoá k=3, MinScore 2,0, lọc ACL + phiên bản trước khi chấm; S7 lọc đoạn<br/>rag.go:755-923, ask.go:757-785"]:::canh
  S67 --> S8["S8 model theo pack — BẬT ở bản sống<br/>model sai khuôn ⇒ trích đoạn đầu nguyên văn, app.go:528-575"]:::canh
  S8 --> S9["S9 Bound, Fidelity, Subjects<br/>ask.go:832-851"]:::canh
  S9 --> S10["S10 + vết decision_records, usage_records<br/>không lưu được vết thì không giao — server.go:251-261"]
  MET --> S10
  REJ --> S10
  IE --> S10
  S10 --> PG[("PG dev: tmpfs, trust, restart=no, chung DB test — P0-1")]:::gay
  S10 --> RES{"cầu đọc outcome + route<br/>answer.go:299, 303, 350"}
  RES -- "OUT_OF_SCOPE hoặc INSUFFICIENT_EVIDENCE, route RAG hoặc REJECT" --> FB["cầu lai: model kiến thức chung + nhãn 'chưa tìm thấy trong tài liệu'<br/>answer.go:373-396 — BẬT ở bản sống"]:::gay
  RES -- "kết cục khác" --> DL["callback, thử lại tới hạn; 1 dòng log không nội dung<br/>bridge.go:431-513"]
  EA -- "EAIS trả lỗi bất kỳ" --> BUSY["câu 'đang bận'; healthz của cầu luôn 200<br/>answer.go:340-341, bridge.go:213-215, 406-408"]:::gay
  FB --> DL
  LLM --> DL
  BUSY --> DL
  FB -.-> NT["câu model không có vết bền; vết EAIS ghi câu 'không có'<br/>decision.go không có conversation_id, message_id"]:::gay
  LLM -.-> NT
  classDef gay fill:#fde2e2,stroke:#c00,stroke-width:2px
  classDef canh fill:#fff4cc,stroke:#b80
  classDef tat fill:#eeeeee,stroke:#888,stroke-dasharray:4
```

```mermaid
flowchart LR
  IN["eais ingest hoặc POST /v1/ingest — chỉ vai toàn quyền<br/>app.go:388, server.go:494-496"] --> SRC{"pack có sources.yaml?"}
  SRC -- "có: Fuel" --> FACT["data/ingestion: dòng nguồn → quan sát hoặc cách ly<br/>ingest.go:134"]
  SRC -- "không: pack chỉ tài liệu" --> MD["rag.LoadMarkdown + acl.json<br/>app.go:405, rag.go:1138-1172"]
  MD --> ACL["lỗi đọc acl.json bị nuốt; tài liệu thiếu dòng ACL ⇒ không ai đọc, báo cáo nạp không đếm<br/>rag.go:1140, 1169; app.go:366-383"]:::canh
  MD --> QG["cổng chất lượng + câu nhắm vào trợ lý — chỉ bản có phiên bản<br/>rag.go:409-475"]
  FACT --> LD["LoadWithVersion: khoá theo tenant, THAY dữ liệu tenant trong một giao dịch<br/>load.go:116-165"]
  QG --> LD
  LD --> PG[("PG: kho tài liệu nguyên văn; đoạn cắt lại trong RAM mỗi tiến trình")]
  VEC["truy hồi lai vector + xếp lại<br/>embed.go, semantic.go, vector.go — chỉ test và evals"]:::gay -.->|chưa nối, chờ quyết embedding| PG
  SRCX["chữ PDF tài liệu, nguồn SQL<br/>pdf.go, source.go, knowledge_sql.go — chỉ test và evals"]:::gay -.->|chưa nối| MD
  R0A["Phase 0a execution/reports + bảng 0009<br/>0 gói ngoài test import — doc.go:39-40"]:::gay -.->|chưa nối| IN
  classDef gay fill:#fde2e2,stroke:#c00,stroke-width:2px
  classDef canh fill:#fff4cc,stroke:#b80
```

**Chỗ gãy** (mỗi chỗ trỏ về mục ở §4):

| # | Chỗ gãy | Mục |
|---|---|---|
| 1 | Phòng LLM gửi chuỗi giống bí mật ra model | P1-2 |
| 2 | Cầu lai hỏi model cả khi EAIS chưa tra kho (REJECT do không khớp ý định), và cả sau khi EAIS cố ý từ chối theo luật P4 | P1-3 |
| 3 | Câu model của cầu không có vết bền; vết EAIS không nối được về tin chat | P1-4 |
| 4 | EAIS lỗi ⇒ mọi phòng EAIS nhận câu "đang bận", trong khi healthz của cầu vẫn 200 | P1-7 |
| 5 | Model sai khuôn ⇒ giao đoạn đầu nguyên văn. Đường RAG chính không có cổng phủ chủ đề | P1-6 |
| 6 | Kho vết nằm trên PG dev | P0-1 |
| 7 | Ba nhánh có mã + test nhưng không nối vào app: truy hồi lai, PDF/SQL của tài liệu, Phase 0a | §2, §8b |
| 8 | Lỗi cấu hình ACL làm tài liệu vô hình mà không báo | P2-1 |

Không gãy: pack khai route chưa cài (DIRECT_LLM / TOOL / WORKFLOW / AGENT) bị chặn ngay lúc nạp (`core/tenant/pack.go:310-313`) [A2].

## 4. Lỗi và rủi ro (mức cuối cùng, sau phản biện)

**Định nghĩa mức:**
- **P0:** dữ liệu thật có thể mất hoặc lộ bất cứ lúc nào, không cần ai làm sai.
- **P1:** sai hoặc hở trên đường đang phục vụ người thật, hoặc một rủi ro không đảo ngược được sắp xảy ra. Phải sửa trước người dùng tiếp theo / trước khi push.
- **P2:** tiềm ẩn, không chạm bản sống hôm nay; hoặc là việc chất lượng / vệ sinh.

### P0

**P0-1 — Dữ liệu và vết của tenant thật nằm trên PG dev dùng chung với test.**
- **Mô tả:**
  - Container: tmpfs, `restart=no`, `pg_hba` cho `trust` mọi kết nối (kể cả siêu người dùng), trần 1 GiB RAM + 1 GiB swap.
  - Cùng container chứa các DB test (`eais_c` ≈ 1,2 GB, phình sau mỗi lượt cổng).
  - Sao lưu: 1 bản `pg_dump` tay lúc 30/10 10:21, không có lịch.
  - Hai dịch vụ sống là tiến trình mồ côi (ppid 1) trong cgroup của một phiên ứng dụng soạn thảo, không có unit giám sát nào.
- **Bằng chứng:**
  - Repo: `deploy/docker-compose.yml:1-4,18,21-23` [TH].
  - `docker inspect` (tmpfs, `policy=no`), `pg_hba` [A3].
  - 914 MiB / 1 GiB lúc 10:2x [ĐP].
  - Đỉnh RAM+swap 1.923 / 2.048 MiB; `memory.events max` tăng thêm 1.053 lần ngay trong lúc audit [A4].
  - `crontab` / timer: 0 [A3-pb]. ppid 1, 0 unit [A4-pb].
- **Tác động:**
  - Máy / Docker khởi động lại, container bị OOM, hay ai đó chạy `docker compose up` trần theo README §6 trên máy này ⇒ mất mọi `decision_records` / `usage_records` ghi sau 10:21. Dịch vụ không tự lên lại. P8 gãy mà không ai thấy.
  - Mọi tiến trình cục bộ nối được bằng `postgres` không cần mật khẩu ⇒ vượt RLS, đọc / sửa vết. Vết không có chuỗi băm nối nên sửa không để lại dấu.
- **Hướng xử lý gợi ý:**
  - PG riêng cho bản sống: volume bền, `scram-sha-256`, `restart: unless-stopped`.
  - Sao lưu theo lịch, có thử khôi phục.
  - Chuyển DB test sang container khác.
  - Unit giám sát cho hai dịch vụ.
- **Nguồn:** A3 P0-1 + A4 §5.3 + A4-pb #16 + A3-pb §3.
- **Đổi mức:** A3-pb tự hạ P0 → P1 sau khi có bản dump 10:21, kèm điều kiện "nâng lại P0 nếu không có lịch sao lưu, hoặc chưa tách PG sống khỏi PG test". Cả hai điều kiện đang đúng [ĐP] ⇒ **giữ P0**. A1-pb, A2-pb, A4-pb cũng đề nghị giữ.

### P1

| # | Mô tả | Tệp:dòng / lệnh | Tác động | Hướng xử lý gợi ý | Nguồn · đổi mức |
|---|---|---|---|---|---|
| P1-1 | Bản sống không có xác thực thật. `serve` chỉ chạy được với `-dev`; token có dạng `dev-<tenant>-<principal>`, suy ra từ `world.yaml`. Cầu dùng MỘT token cho mọi thành viên. Vai của bot thành **toàn quyền** (nạp lại = THAY dữ liệu tenant, và đọc vết của người khác), vì `fullAccess` suy quyền quản trị từ tập capability ĐỌC. Với pack chỉ tài liệu, mọi vai đọc phạm vi `all` đều thành quản trị | `cmd/eais/main.go:179-182`, `auth.go:99-123`, `server.go:489,496,556` [TH]; `cmd/chatbridge/README.md:56,144`; cmdline `serve -dev` [A3, A4]; pack sống có 2 vai, cả hai đều `documents.read` phạm vi `all` [A3] | Ranh giới xác thực = ranh giới hệ điều hành. Tiến trình chạy dưới tài khoản chủ (agent, routine) lấy được token rồi nạp lại / đọc vết. Tài khoản người thứ hai trên máy không đọc được token (home 750) — với tài khoản đó, lỗ thật là PG `trust` [A3-pb]. ACL theo người hỏi không áp ở cầu | Thêm chế độ không-dev, đọc token bí mật từ biến môi trường. Tách capability quản trị khỏi capability đọc, kèm test âm. Vai của bot không được nạp lại hay đọc vết người khác | A1 L-05, A2 P1-6, A3 P1-1, A1-pb B2. Giữ P1; A1 nâng từ CHƯA XÁC MINH lên ĐÃ CHỨNG MINH |
| P1-2 | Phòng LLM của cầu gửi chuỗi giống bí mật ra model, rồi giữ chuỗi đó trong lịch sử (đi tiếp tới 6 lượt sau). Đường EAIS / dự phòng / ảnh thì có kiểm `looksSecret` | `cmd/chatbridge/answer.go:101-110, 195-197`; đối chứng `answer.go:377`, `bridge.go:161`; `docs/viec/2-tra-quy-trinh/BEN-THU-BA.md:63` ghi "KHÔNG kiểm bí mật" nhưng không có dòng chấp nhận rủi ro; repro trên bản chép: 2/2 lời gọi model mang nguyên chuỗi [A3] | Mật khẩu / khoá dán vào câu hỏi đi ra dịch vụ bên thứ ba. Bản sống chạy `MODE=llm` cho các phòng ngoài danh sách EAIS [A3-pb] | Áp `looksSecret` ở `llmAnswerer.ask` và lúc lưu lịch sử. Đưa repro vào repo thành test | A3 P1-2. A1 §7 nói quá ("không ra ngoài ở cả cầu") — đã sửa |
| P1-3 | Cầu lai (đường 2 của D-RAG-08) đang chạy cho tenant thật, trong khi `CHO` ghi "CHƯA làm — chờ khách trả lời". Dự phòng kích hoạt khi outcome ∈ {OUT_OF_SCOPE, INSUFFICIENT_EVIDENCE} và route ∈ {RAG, REJECT}. Hai trường hợp sai: (a) REJECT vì không ý định nào khớp — EAIS **chưa tra kho**; (b) INSUFFICIENT_EVIDENCE do luật P4 (câu đòi lượng nghiệp vụ) — EAIS cố ý không gọi model, nhưng cầu lại hỏi model. Cả nhãn lẫn lời dặn đều khẳng định là đã tra kho | `docs/CHO-QUYET-DINH.md:60`; `cmd/chatbridge/answer.go:299, 303, 350-351, 373-396`; `main.go:40, 46`; `intelligence/router/router.go:191-196`; `core/pipeline/ask.go:698-703` [TH tất cả]; log cầu sống có 2 lượt "dự phòng → dùng model" [A3] | Câu "kiến thức chung" có thể trái quy trình đang có trong kho, kèm một lời nói sai về kho. Con số nghiệp vụ mà P4 đã từ chối quay lại dưới nhãn "cần kiểm chứng" | EAIS trả lý do của kết cục (đã tra kho chưa? có phải luật P4 không?). Cầu chỉ dự phòng khi "đã tra, không có", không bao giờ dự phòng sau P4. Nhãn chỉ nói điều đã biết. Ghi dòng quyết định vào `CHO` | A1 L-03 (A1-pb, A4-pb nâng: đang chạy thật) + A2-pb 3a (mới) |
| P1-4 | Câu giao thật ở đường model của cầu (dự phòng, phòng LLM) không có vết bền. `Decision` không có `conversation_id` / `message_id` / người gửi. Ở lượt dự phòng, vết EAIS ghi câu "không có", còn người dùng nhận chữ của model. Ngoại lệ P8 đã duyệt chỉ áp cho lượt ảnh (`CHO:63`), mà đường ảnh đang TẮT | `observability/traces/decision.go` có 0 lần `ConversationID` / `MessageID` [TH]; `cmd/eais/server.go:240`; `answer.go:373-396`; `bridge.go:452-453` | Không truy được câu đã giao khi có khiếu nại. Nối `message_id` ↔ `trace_id` chỉ làm được qua một tệp log thường | Thêm `conversation_id`, `message_id`, người gửi (mã số) vào vết. Cầu ghi một bản ghi bền cho mỗi lượt model (câu giao, token, `trace_id` gốc), hoặc gửi vết về EAIS | A2 P1-5 + A3 P1-4 + A1 L-03. P1 |
| P1-5 | Không hãm chi phí trên đường sống. Cầu không đọc `usage`, không có trần theo phòng / người / ngày, không có công tắc tắt model — chỉ có 8 worker, hàng đợi 256, tối đa 3 lần thử. EAIS có đếm usage mỗi lượt nhưng không có ngân sách hay trần token | `cmd/chatbridge/answer.go:147-181`, `main.go:139-140`; `cmd/eais/server.go:316-325`; `app.go:528-559` (trần thời gian 10 s, không trần token) [A3]. EAIS sống: 83 lượt, 50 lời gọi model, 34.186 token vào / 1.395 token ra. Cầu: 0 số [A3-pb] | Spam gọi bot, hoặc bên chat gửi lặp ⇒ số lời gọi model không có trần, ngoài giới hạn thông lượng. Cạn hạn mức dùng chung ⇒ mọi phòng nhận "bận". Chi phí của đường tốn nhất hiện là "chưa đo" | Đọc `usage` ở cầu. Đặt trần theo phòng / ngày. Thêm công tắc tắt model bằng biến môi trường. Báo cáo chi phí theo ngày từ `usage_records` | A3 P1-3 + A2 P2-11. A3-pb đề tách "không đếm" thành P2 — ở đây gộp làm một P1 vì cùng chỗ sửa |
| P1-6 | Độ đúng nghĩa của bot sống dựa vào ngưỡng từ khoá + một S9 chỉ kiểm số / id. Ba lỗ: (a) model trả văn xuôi / thiếu `answer` / id rỗng ⇒ giao đoạn đầu của truy hồi nguyên văn với outcome RESOLVED, có trích dẫn — kể cả khi model đã ngầm nói "không có" (ĐÃ CHỨNG MINH: `TestSinhCauModelLoiThiTrich` ok [A2]); (b) cổng phủ chủ đề `MinCover` chỉ áp ở dự phòng S4, không áp ở đường RAG chính (MỚI NGHI về tác động); (c) `Fidelity` khớp số theo giá trị, nên số trần trong đoạn "bảo kê" cho một lượng có đơn vị (MỚI NGHI) | (a) `cmd/eais/app.go:549-556, 560-575`, `intelligence/models/models.go:60-61`; (b) `intelligence/rag/rag.go:829-860`, `core/pipeline/du_phong_s4.go:45, 52-66`; (c) `reliability/validation/numeric.go:134-138`, `knowledge.go:306-327` | Đoạn lạc đề được giao như một câu trả lời có căn cứ. Câu model sai nghĩa mà dẫn id hợp lệ vẫn qua. Bản sống bật `answer_model` ⇒ áp trực tiếp [A2-pb] | (a) Model sai khuôn: chỉ trích khi đoạn qua được cổng phủ, không thì INSUFFICIENT_EVIDENCE. (b) Áp `uncovered` trước S8. (c) Số trong câu model phải khớp cả đơn vị. Đo trên bộ giữ lại MỚI | A2 P1-2, P1-3, P1-4. Vế "kiểm đối tượng tắt khi pack không khai" bỏ khỏi bản sống vì pack sống có khai [A3-pb] |
| P1-7 | Dịch vụ sống hỏng mà không ai thấy. `GET /healthz` của cầu luôn trả 200, không kiểm EAIS / model. Không có metrics. Bộ đếm `trace_save_failed` chỉ in ra khi tắt server. Mọi lỗi EAIS (400, 403, 409, 5xx) đều thành câu "đang bận, thử lại sau" | `cmd/chatbridge/bridge.go:213-215` [TH], `:24-27, 404-408` [TH]; `answer.go:340-341` [TH]; `cmd/eais/server.go:38-47` [A4] | Gặp P0-1 (PG chết) ⇒ mọi phòng EAIS câm, trong khi healthz vẫn xanh. Lỗi vĩnh viễn cũng bảo người dùng thử lại | Healthz của cầu kiểm EAIS. Phân biệt lỗi vĩnh viễn với lỗi tạm. Đếm lỗi theo lượt, đọc được lúc đang chạy | A2-pb 3b (đề P2) + A4 §5.1. **Nâng P2 → P1:** đi cùng P0-1, đây là cách duy nhất để biết dịch vụ sống đã chết |
| P1-8 | 20 commit chưa push mang **mã việc nội bộ mang chữ viết tắt định danh khách**: 48 dòng / 17 tệp (mã, test, `CHO-QUYET-DINH.md`, `BEN-THU-BA.md`), 1 thông điệp commit, 12 nhánh chỉ có ở máy. Thêm: câu mặc định trong mã dùng chung mang từ vựng ngành của tenant thật. Cổng `ten_hang_test.go` không bắt tên khách; cổng từ miền chỉ có từ Fuel | [A3-pb] `git diff origin/main..HEAD \| grep '^+' \| grep -c <mẫu>` = 48; 12 nhánh ở máy, 0 trên origin [ĐP xác nhận]; `cmd/chatbridge/main.go:52-55`; `architecture_test.go:99` | Push lên repo công khai = lộ định danh khách, không rút lại được. Luật "push chậm nhất 2 giờ" (`CHO:44` [TH]) đang đẩy về phía đó | Trước khi push: đổi mã việc / tên nhánh / thông điệp commit sang mã trung tính (chủ dự án duyệt danh sách). Thêm cổng tên khách so theo băm, như `ten_hang_test.go`. Câu mặc định chuyển ra biến môi trường | A3-pb §3 (mới) + A2 P2-12 + A1 §3c-3. P1, **chặn push** |
| P1-9 | Đường đang phục vụ người thật có lưới kiểm mỏng nhất. 20 commit (26–29/10, +13.898 dòng) chưa từng chạy CI; cầu chat chưa bao giờ qua CI. 0 test nối cầu với EAIS thật: hợp đồng chép tay ở hai nơi (hôm nay khớp từng trường). Pack sống nằm ngoài repo ⇒ 0 cổng hồi quy cho hành vi của bot. 0 danh mục đột biến cho cầu / S8 | `git rev-list --count origin/main..HEAD` = 20 [TH]; `git grep -l -E 'answer_model\|exclusive_subjects' -- '*.yaml' '*.yml' '*.json'` = 0 [TH]; `answer.go:356-365` ↔ `core/contracts/contracts.go:558-569` [A2-pb]; `scripts/cong/skip-cho-phep.txt:7` [A1-pb] | Sửa S8 / S9 / truy hồi có thể làm bot sống lệch mà cổng vẫn xanh. Cổng cục bộ ở HEAD xanh [A4] — điều đó chỉ nói mã khớp với các test hiện có | Push nhánh (sau P1-8) để CI chạy. Thêm vào repo một pack trung tính bật hai cờ trên, có bộ ca, chạy trong CI. Test của cầu mã hoá `contracts.AskResponse` thay cho `map` viết tay | A1 L-09, A1-pb B4, A4 §0.2 + §3. Xếp mức lần đầu ở bản này: P1, vì đây là đường có người dùng thật |

### P2 (gọn; tác động / hướng xử lý chi tiết ở báo cáo gốc)

| # | Mô tả | Tệp:dòng | Hướng gợi ý | Nguồn · đổi mức |
|---|---|---|---|---|
| P2-1 | Lỗi cấu hình ACL làm tài liệu vô hình mà không báo. Lỗi đọc `acl.json` bị nuốt. Tài liệu thiếu dòng ACL thì không ai đọc được. Báo cáo nạp không đếm. Vai lạ trong ACL không hiện ra lúc nạp (ADR-0016 mục 2–3 chưa làm) | `intelligence/rag/rag.go:1140-1144, 1169`, `allowed` `:685-694`; `cmd/eais/app.go:366-383` [TH]; `docs/adr/0016-…:63-64` | Lỗi đọc khác `ErrNotExist` thì coi là lỗi nạp. Đếm "N bản không vai nào đọc được" + log WARN (K5) | A2 P1-7 + A3 P2-2. **A2 / A2-pb đề P1, A3-pb đề P2 → chọn P2.** Lý do: ACL rỗng ⇒ `allowed` trả false, tức đóng mặc định, không rò (đã đọc). Nhưng dự phòng model đang BẬT nên lỗi này bị câu model che hết ⇒ việc sửa rẻ được xếp vào tuần 1 |
| P2-2 | Tiêm lệnh qua lịch sử của cầu: chữ tài liệu vào lịch sử với vai `assistant`, rồi được gửi cho model ở lượt dự phòng. Cổng chặn câu nhắm vào trợ lý chỉ áp cho bản có phiên bản | `cmd/chatbridge/answer.go:414-427` (`TestLichSuKhoCoLuotEAIS`); `rag.go:433-435` | Lưu lượt EAIS như dữ liệu có thẻ. Áp `aimsAtAssistant` cho mọi tài liệu sẽ phục vụ | A3 P2-1 + A2 P2-6. Vế phiên bản là tiềm ẩn: kho sống có 71/71 tài liệu khai phiên bản [A3-pb] |
| P2-3 | Không có chính sách PII / thời hạn lưu. Câu hỏi / câu trả lời của thành viên chat lưu vô hạn và đi ra model S8 + model của cầu | `observability/traces/sanitize.go:28-77`; `db/migrations/0003_kho_vet_ben.sql:7` | Ghi chính sách (đồng ý, thời hạn, đường ra ngoài) vào `BEN-THU-BA`. Thêm job dọn theo thời hạn | A3 P2-3; cần quyết ở §8b #6 |
| P2-4 | Ảnh `recent` không kiểm người gửi | `cmd/chatbridge/contract.go:78-84, 94-115` | Thêm trường người gửi vào hợp đồng và lọc theo nó | A3 P2-4. MỚI NGHI (phụ thuộc bên chat); đường ảnh TẮT ⇒ tiềm ẩn (Đ1) |
| P2-5 | Cầu nhận `LLM_BASE_URL` dạng http tới host bất kỳ ⇒ khoá đi qua kênh không mã hoá. EAIS thì chỉ nhận https hoặc loopback | `cmd/chatbridge/main.go:221-228`, `answer.go:155-157` ↔ `intelligence/models/messages.go:367-379` | Dùng chung luật `secureEndpoint` | A2 P2-10 = A3 P2-5 |
| P2-6 | Không truy được bản đang chạy về commit. Cả binary EAIS lẫn binary cầu đều báo `(devel)`, không có `vcs.*`. Script vận hành nằm ngoài repo, không qua review / CI. Không chứng minh được bản sống có `f0dc22b` | `go version -m` [A3, A4-pb #17]; `cmd/eais/version.go` | Build từ commit / tag, có `-ldflags`. Đưa script vận hành (đã che) vào repo | A3 P2-6 + A4-pb #17 |
| P2-7 | `load_records` không ghi AI đã nạp lại kho | `db/migrations/0006_so_nap_du_lieu.sql:19-28`; `server.go:528` | Thêm cột principal | A3 P2-7 |
| P2-8 | `usage_records` gán MỌI lời gọi của lượt cho tên model S8 | `cmd/eais/server.go:319`, `app.go:582-593` | Mỗi vai một dòng usage | A3 P2-8. Chưa sai ở bản sống vì viết lại đang TẮT |
| P2-9 | CI không quét bí mật, không chạy `govulncheck`, không chạy `-race` | `.github/workflows/ci.yml` | Thêm ba bước | A3 P2-9. Hạ độ khẩn: phần không cần PG có 0 race [A4-pb #11] |
| P2-10 | Test rò bảng + vai LOGIN sau mỗi lượt cổng: `t.Cleanup` dùng `conn` đã bị `defer` đóng, lỗi bị nuốt. Tenant thử không được dọn ⇒ `eais_c` ≈ 1,2 GB — đó là phần lớn của container sống | `platform/pgstore/knowledge_sql_test.go:26, 35, 38-41` [TH]; `docs/ops/README.md:37` ghi ngược lại ("NOLOGIN … bị xoá") | Dọn bằng kết nối mới. Cổng chạy trên PG tạm | A4 §5.2. Nối với P0-1 |
| P2-11 | Lượt lỗi giữa chừng chỉ có vết 1 bước `S?` | `observability/traces/record.go:49-60` | Ghi lại chặng cuối đã qua | A2 P2-1 |
| P2-12 | `pdftotext` chạy không gắn ctx ⇒ PDF hỏng làm treo lần nạp | `data/ingestion/readers.go:29-30` | `exec.CommandContext` | A2 P2-3 |
| P2-12b | `pdftotext -layout` cố định ⇒ sách in 2 cột bị ghép nửa câu của hai cột vào một đoạn, không báo lỗi; tên tệp NFD với ACL gõ NFC ⇒ tài liệu nạp được nhưng ACL rỗng (không ai đọc được, không cảnh báo); chữ ghép "ﬁ" và gạch mềm không được chuẩn hoá | `data/ingestion/readers.go:30` | đọc theo thứ tự đọc (không `-layout`) cho trang nhiều cột + kiểm chất lượng trích; chuẩn hoá NFC tên tệp trước khi so ACL; gấp chữ ghép / bỏ gạch mềm khi chuẩn hoá | đo trên tài liệu thật của một tenant (audit use case 30/10, ngoài repo): 70–77 % dòng của 3 sách chính là trang 2 cột |
| P2-13 | Truy hồi: điểm = tổng IDF, không có TF, không chuẩn hoá độ dài. Ngưỡng tuyệt đối 2,0. Dòng thường không có trần độ dài. Hằng số hiệu chỉnh cứng trong lõi | `rag.go:251, 652, 1083-1091`; `core/pipeline/ask.go:41, 44-46` | Chuẩn hoá điểm, chọn lại ngưỡng trên bộ phát triển rồi kiểm trên bộ mới | A2 P2-4, P2-5, P2-13 |
| P2-14 | Ngữ nghĩa từ chối lệch: từ chối mềm trong `answer` ⇒ RESOLVED. Bản nháp bị S9 chặn ⇒ SYSTEM_FAILURE, không thử lại bằng trích nguyên văn. Hai gateway chấm câu từ chối khác nhau | `intelligence/models/chat.go:96`; `app.go:560-575`; `messages.go:214-222` | Thống nhất ngữ nghĩa từ chối. Thử trích nguyên văn một lần | A2 P2-7, P2-8, P2-14. Vế từ chối mềm: MỚI NGHI |
| P2-15 | Dò S4 và lớp viết lại dùng ngày hỏi = hôm nay, còn truy xuất dùng mốc thời gian của câu | `du_phong_s4.go:95`, `hoi_thoai.go:138` ↔ `ask.go:711` | Dùng `askedMark` ở cả ba nơi | A2 P2-9 |
| P2-16 | Danh mục thực thể bị đọc lại cả bảng nhiều lần mỗi lượt hỏi số | `entityresolution/resolver.go:50, 226, 252` | Đếm truy vấn / lượt; nạp danh mục một lần mỗi lượt | A2 P2-2. Hiệu năng CHƯA ĐO |
| P2-17 | Mã chỉ test / evals dùng (`FromConfig`, `LoadDocuments`, `Collect`, `NewDecider`…). Hai bản luật vân tay TR2 tồn tại song song | `intelligence/models/models.go:113`; `data/ingestion/ingest.go:273-283` | Quyết nối, hay hạ thành gói thí nghiệm. Gom về một nguồn luật khi nối 0a | A2 P2-15, P2-16 |
| P2-18 | Cấu hình / điều kiện chạy thiếu: `.env.example` không có `EAIS_PG_*` và `EAIS_CHATBRIDGE_*`; README không nêu phông chữ mà test đòi. Cổng tên hãng bỏ qua `docs/` và `.md`; `CHO` còn tên model ở 4 dòng lịch sử | `.env.example` (Đ6); `README.md:307` ↔ `data/ingestion/ingest_test.go:39-40`; `ten_hang_test.go:105` [TH]; `CHO` dòng 25, 28, 73, 128 [A1] | Bổ sung tên biến (để trống giá trị). Thêm phông vào điều kiện chạy. Quét cả `docs/` | A3 P2-11, A4 §6 #13, A1 §8 |

**Loại khỏi danh sách lỗi:**

| Mục gốc | Xử lý | Lý do |
|---|---|---|
| A2 P1-1 (đường lai chưa nối) | Chuyển sang §8b #6 | Có thể là bắt buộc: bậc miễn phí dùng dữ liệu gửi lên. Số "7/14 vs 0/14" là của tài liệu ngày 23/10, trước các bản sửa 24–26/10. A2-pb tự hạ |
| A2 P1-8 (0a không có lối vào) | Ghi ở §2 | Là trạng thái, không phải lỗi |
| A3 §5 #7 (20/43 lượt 400) | Bỏ | Đã giải thích (Đ2) |
| A4 MỚI NGHI "trôi hợp đồng cầu ↔ EAIS" | Gộp vào P1-9 như rủi ro tương lai | Hôm nay khớp từng trường [A2-pb] |
| A2 P2-17 (vết lưu bản đã che, câu giao là bản thô) | Bỏ | Có chủ đích |

## 5. Lệch mindset / roadmap — đề xuất chỉnh mã hay chỉnh tài liệu

| # | Lệch | Bằng chứng | Chỉnh gì |
|---|---|---|---|
| 1 | Ưu tiên MVP bị thay trên thực tế bằng bot tài liệu + cầu chat, mà không có dòng quyết định nào | D-MVP-00 `CHO:32` [TH]; `docs/PROMPT-BUILD-EAIS.md:212-227` ("không mở mã RAG trước khi MVP ra"); 2/20 commit sau 25/10 chạm khối MVP; `execution/commands`, `execution/reports` sửa lần cuối 24/10 [A1] | **Tài liệu + chủ dự án:** thêm một dòng D-* (§8b #5), rồi sửa §5b và §11 |
| 2 | Cầu chat không có ADR, không được xếp lớp. Mặc định `MODE=llm` = chatbot model thuần, trái "EAIS không phải chatbot framework / model gateway" | `cmd/chatbridge/main.go:116` [TH]; `CLAUDE.md:345,349`; ADR-0015 §5 không có dòng cho nó [A1] | **Tài liệu:** ADR riêng (adapter kênh Phase 8, ai sở hữu trạng thái hội thoại, phạm vi chế độ llm). **Mã** (nếu chủ dự án muốn): đổi mặc định an toàn hơn, hoặc tách chế độ llm |
| 3 | Model chạy trong app trước khi CỔNG TRƯỚC AI đạt | D-AI-00 `CHO:31` [TH]; `CONG-TRUOC-AI.md:7` "CHƯA ĐẠT"; `app.go:137,152`; `BEN-THU-BA.md:9` vẫn ghi "app không gọi dịch vụ ngoài nào" [TH] | **Tài liệu:** D-RAG-06/08 mới hơn nên mã đúng quyết định. Ghi ngoại lệ ở brief §9.3 và ở `ROADMAP-DAY-DU.md` §5b.2; sửa `BEN-THU-BA.md:9` |
| 4 | Người dùng thật vào trước an ninh nền | `ROADMAP-RAG.md:531` ("điều kiện trước người dùng thật đầu tiên") ↔ `CHO:56` (L7 "Để đợt sau") [TH] | **Mã** (P1-1), hoặc dòng chấp nhận rủi ro có thời hạn ở `CHO` |
| 5 | P4 ("fact từ nguồn có thẩm quyền") bị cầu đi vòng; P8 ("mọi kết quả quan trọng truy vết được") hở | P1-3, P1-4, P0-1 | **Mã + vận hành** |
| 6 | Thang RAG mở nấc sau khi nấc trước chưa đạt. Lớp viết lại câu hỏi (RAG-6) vào app khi trong repo chưa có số trước / sau | `ROADMAP-RAG.md:438`; Đ11 | **Tài liệu** (ghi ngoại lệ ở `CHO`) + **đo** |
| 7 | Vượt luật "≥ 2 miền mới được vào lõi" (ADR-0015 §2): `answer_model`, `exclusive_subjects`, `validation.Subjects` đã vào mã dùng chung trong khi 0 pack trong repo dùng | `core/tenant/meta/meta.go:30`, `core/tenant/pack.go:72` [A1-pb]; grep yaml = 0 [TH] | **Mã:** pack ví dụ trung tính có test (trùng K10), hoặc ADR ngoại lệ "cơ chế chung, tham số theo pack" |
| 8 | Ranh giới chưa có máy ép: không có cổng hướng import theo lớp; `core/pipeline` (module) import `intelligence/models` (adapter); `cmd/chatbridge` chưa được xếp lớp | `architecture_test.go` chỉ quét literal; ADR-0015:36 [A1] | **Mã:** cổng `go list -deps` theo bảng lớp ADR-0015 §5 |
| 9 | Mỗi tiến trình một tenant, kênh gắn cứng với tenant. Trạng thái hội thoại có hai chủ, cả hai chỉ trong RAM | `cmd/eais/app.go:227, 577-580`; `cmd/chatbridge/answer.go:199-203` [A1-pb B3, B5] | **Tài liệu:** Phase 4a + ADR của cầu (chọn một chủ, lưu bền khi cần) |
| 10 | Quy trình: luật "commit nguyên văn báo cáo soát" (`CHO:49` [TH]) không được giữ trong 26–29/10. 5 commit mã không khai đột biến | Đ12 | **Quy trình:** commit báo cáo soát; danh mục đột biến cho cầu / S8 |
| 11 | D-RM-03 ghi "chưa có người nghiệp vụ thật" nhưng `52882fe` đo trên bộ câu kín của một tenant thật | `CHO:38` [TH] | **Tài liệu:** ghi vai trò người nghiệp vụ cho việc tra tài liệu (không ghi tên) |
| 12 | D-AI-05 vòng ngoại lệ hẹp S4 (26/10) chưa làm | `CHO:58`; 0 commit sau 24/10 chạm luật ý định [A1] | **Mã** nếu MVP còn là ưu tiên; không thì ghi "hoãn" ở `CHO` |
| 13 | ADR-0013 đã hạ Fuel xuống case study, nhưng MVP vẫn là lát Fuel | ADR-0013 §1 ↔ `ROADMAP-DAY-DU.md` §5b [A1] | **Tài liệu:** định nghĩa lại MVP cho "kiến trúc tham chiếu" |
| 14 | Tài liệu trạng thái cũ hơn mã (ở mọi dòng dưới đây, mã đúng hơn) | Xem danh sách ngay dưới bảng | **Tài liệu.** `CLAUDE.md` là tệp của chủ dự án: chỉ đề xuất, không sửa |

Chi tiết dòng 14:
- `docs/STATUS.md`, `CHANGELOG.md` dừng ở 25/10 [TH `c4f6f6e`].
- `cmd/chatbridge` được nhắc 0 lần trong README / STATUS / ROADMAP-DAY-DU / ROADMAP-RAG / CHANGELOG [TH].
- `README.md`:
  - `:26`, `:378`: R-01 còn mở (thực tế đã đóng);
  - `:33`, `:36`, `:237-238`, `:249`: "app không có model thật";
  - `:366`: migration kế tiếp 0010;
  - `:307`: thiếu phông chữ trong điều kiện chạy.
- `ROADMAP-DAY-DU.md:36, 207, 218, 252, 288, 290, 431` [A4].
- `CLAUDE.md:1032-1038`: gọi `cmd/eais/`, `execution/` là "đích, chưa có thư mục".
- `docs/ops/README.md`:
  - `:43`: đòi "455 PASS / 0 FAIL / 0 SKIP" [TH], trong khi thực tế là 2.835 test;
  - `:37`: ghi vai tạm là NOLOGIN;
  - `:61`: danh mục đột biến "35 tệp" (thực tế 44).
- `ROADMAP-RAG.md` §10.1, dòng RAG-4: "app vẫn gắn model giả".

## 6. Việc đã đúng hướng (giữ lại)

- **Vỏ tất định:**
  - Route số liệu không gọi model lần nào; HYBRID không gọi model.
  - Cầu không bao giờ dự phòng route số liệu (`answer.go:303` [TH]), và không dự phòng khi S9 không thông qua.
- **Cổng bí mật trước model** ở S8, ở lớp viết lại, ở dự phòng / ảnh / lịch sử của cầu (`952041e`, `f0dc22b`, `8f86f8b`) — trừ phòng LLM (P1-2).
- **Tenant:**
  - Tenant chỉ lấy từ token; thân yêu cầu cấm mọi trường định danh (`server.go:72-77, 348-382`).
  - RLS FORCE, từ chối vai vượt RLS (`pgstore.go:43-61`).
  - Test trên PG PASS ở HEAD: pgstore 59/59, commands 146/146, reports 85/85 [A4].
  - Mã đúng — chỉ bản sống vượt được RLS qua `trust` (P0-1).
- **Truy hồi:** lọc ACL + phạm vi (cùng một vai) + phiên bản TRƯỚC khi chấm điểm. Đột biến `allowed → true` làm `TestHaiVaiTachQuyenDocVaACL` đỏ [A3].
- **Đóng mặc định:**
  - Không lưu được vết thì không giao câu (`server.go:251-261`).
  - Panic thành một lượt lỗi có vết.
  - Cấu hình sai thì không khởi động.
- **Lớp HTTP:**
  - 401 giống nhau cho mọi lý do; kiểm loopback hai lần; chặn Host lạ.
  - Đột biến "khoá vào cầu luôn đúng" ⇒ test đỏ [A3].
- **Cầu:**
  - Chống SSRF 3 tầng, kiểm IP SAU khi phân giải; không theo chuyển hướng.
  - Log không có nội dung; chống trùng; hàng đợi có trần; tắt có thứ tự [A2, A3].
- **Cổng không tự chấm:**
  - So theo TÊN; cấm SKIP ngoài danh sách; bắt cả mục cho phép bị THỪA. Phá thử 3/3 đều bị chặn [A4].
  - Cổng WIN chấm ca đỏ theo tên trong CI.
- **Tái lập:**
  - Clone sạch → `scripts/chay-thu.sh`: 8,2 s, smoke 21/21.
  - Cổng ở HEAD: 2.835 test / 0 fail / 4 skip cho phép.
  - `go vet`, `gofmt` sạch [A4].
- **Kỷ luật bộ giữ lại:** băm trước khi viết mã (H6, 0a, P1); chạy đúng một lần (H1, H3, H4, P1) [A1].
- **Bên thứ ba:**
  - Có sổ `BEN-THU-BA.md` với cột "dữ liệu ra ngoài".
  - Nhà cung cấp chỉ cấu hình qua biến môi trường.
  - Cổng AST `TestKhongCoDuongGoiModelThat*` chỉ nới đúng những vai đã có quyết định [A1, A3].
- **Bí mật:** quét lịch sử git (984 commit, 54 nhánh) + cây làm việc: 0 bí mật thật; `.env` chưa từng được commit [A3].
- **Nợ kỹ thuật có sổ:** 26 dòng `shortcut:` đều nêu giới hạn và khi nào nâng; 0 TODO / FIXME [A2].
- **Nạp dữ liệu:**
  - Dữ liệu đổi giữa chừng = lỗi; tệp đã khai mà thiếu = lỗi; cách ly kèm lý do.
  - Dữ liệu + phiên bản ghi trong cùng một giao dịch.
  - Migration nhúng vào binary, có checksum + khoá tư vấn (ADR-0017) [A2, A4].
- **Script vận hành (ngoài repo):** chỉ chuyển đúng danh sách biến cho phép; khoá không lên argv [A3]. Đúng hướng, nhưng thiếu version control (P2-6).

## 7. Kế hoạch hành động 2–4 tuần (theo thứ tự ưu tiên)

| Tuần | # | Việc (mục) | Definition of Done — đo được |
|---|---|---|---|
| 1 | K1 | Tách PG sống + sao lưu + giám sát tiến trình (P0-1; cần quyết §8b #1, #2) | Container sống: `docker inspect` không có `Tmpfs`, có volume, `RestartPolicy` ≠ `no`. Kết nối `postgres` không mật khẩu bị từ chối. `\l` chỉ còn DB sống. Một timer sao lưu ngày đang bật. Một lần khôi phục thử ra DB tạm, `count(*)` của `decision_records` khớp nguồn. Hai dịch vụ chạy dưới unit giám sát; giết tiến trình → tự lên lại, `healthz` 200 |
| 1 | K2 | Gỡ định danh khách khỏi 20 commit + thêm cổng tên khách (P1-8; cần quyết §8b #4) | Lệnh quét mẫu (mẫu giữ ngoài repo) trên `git log -p origin/main..HEAD` và `git branch`: 0 kết quả. Cổng băm mới ĐỎ khi phá thử bằng cách thêm một dòng mang mẫu, XANH khi gỡ dòng đó. `cmd/chatbridge/main.go:52-55` trung tính |
| 1 | K3 | Push nhánh riêng: CI chạy lần đầu trên mã 26–29/10 (P1-9) | Một lượt CI xanh trên đỉnh nhánh: vet, gofmt, test có PG, SKIP, WIN, smoke — kèm link lượt chạy. Tập tên test so với lượt cục bộ của A4 (2.835): không mất tên nào |
| 1 | K4 | Cầu: cổng bí mật cho phòng LLM; dự phòng chỉ khi "đã tra kho" (P1-2, P1-3). Hoặc tắt dự phòng tới khi xong | Repro "phòng LLM gửi bí mật" thành test trong repo: đỏ trước khi sửa, xanh sau; 0 lời gọi model mang chuỗi giống bí mật. Test bảng chân trị (route × outcome × lý do): REJECT vì không khớp ý định, và INSUFFICIENT_EVIDENCE do P4, đều KHÔNG gọi model |
| 1 | K5 | Đếm tài liệu không vai nào đọc được (P2-1) | Báo cáo nạp có trường đếm. Lỗi đọc `acl.json` khác `ErrNotExist` là lỗi nạp. Test: một tài liệu thiếu dòng ACL ⇒ đếm = 1 + một dòng WARN |
| 2 | K6 | Vết cho lượt model của cầu + nối vết với tin chat (P1-4) | Migration 0012 thêm `conversation_id`, `message_id`, người gửi. Một lượt dự phòng tạo đúng 1 bản ghi bền (câu đã giao, token, `trace_id` gốc). Truy theo `message_id` trả đúng 1 dòng (test trên PG) |
| 2 | K7 | Xác thực thật tối thiểu + tách quyền quản trị (P1-1; cần quyết §8b #3) | Có chế độ không-dev với token bí mật lấy từ biến môi trường. Test âm: token dev → 401 ở chế độ đó; vai của bot gọi `POST /v1/ingest` → 403; đọc vết người khác → bị từ chối. `fullAccess` không còn suy từ capability đọc (test với pack chỉ tài liệu) |
| 2 | K8 | Hãm chi phí ở cầu (P1-5) | Mỗi lượt model ghi số token (đọc `usage`). Có trần theo phòng / ngày và công tắc tắt model. Test: vượt trần → câu cố định, 0 lời gọi model. Báo cáo token theo ngày chạy được |
| 2 | K9 | Giám sát dịch vụ sống (P1-7) | Test: tắt EAIS ⇒ `healthz` của cầu trả 503. Lỗi 4xx từ EAIS cho câu khác với câu "bận". Bộ đếm `trace_save_failed` đọc được khi đang chạy |
| 3 | K10 | Cổng hồi quy cho bot (P1-9, §5 #7) | Repo có một pack trung tính bật `answer_model` + `exclusive_subjects`, có bộ ca, chạy trong CI. Test của cầu mã hoá `contracts.AskResponse`; đột biến đổi tên một trường ⇒ test của cầu ĐỎ |
| 3 | K11 | Đồng bộ tài liệu + ghi quyết định (§5) | `git grep -c chatbridge` ≥ 1 ở README, STATUS, ROADMAP-DAY-DU, CHANGELOG. `README.md:366` ghi 0012. Số mốc trong `docs/ops/README.md` = số của cổng hiện hành. `BEN-THU-BA.md:9` đúng hiện trạng. Có ADR cho cầu chat. `CHO` có dòng (ngày + lời nguyên văn) cho: ưu tiên MVP vs bot, đường 2 của D-RAG-08, bốn quyết định công nghệ |
| 3 | K12 | Vệ sinh test trên PG (P2-10) | Số vai `kb_thu_%` và số bảng `kb_thu_*` trước / sau một lượt cổng: không tăng. Cổng chạy trên PG tạm, không chạm container sống |
| 4 | K13 | Độ đúng nghĩa của đường RAG + model (P1-6) | Có cổng phủ chủ đề trên đường RAG chính. Model sai khuôn không còn trích đoạn chưa qua cổng. Có test đơn vị cho ca "Bước 5 / 5 ngày" của `Fidelity`. Đo MỘT lần trên bộ giữ lại MỚI (băm trước khi đo), báo tỉ lệ "đoạn lạc đề được giao" trước / sau |
| 4 | K14 | Quay lại đường găng MVP theo quyết định §8b #5 | Nếu tiếp tục MVP: H6 + bộ 0a có trên máy và chạy một lần; Q-P1-15, D-AI-04 có câu trả lời; 0a nối vào `/v1/ingest` có test đầu–cuối trên PG; `CONG-TRUOC-AI.md` cập nhật số mới. Nếu tạm dừng: một dòng D-* ghi điều kiện mở lại |

## 8. Phần chưa xác minh + việc cần chủ dự án quyết

### 8a. CHƯA XÁC MINH

| Điều | Ảnh hưởng tới | Cách kiểm |
|---|---|---|
| Bản EAIS sống có `f0dc22b` không. Binary không mang `vcs.*`; chỉ chứng minh được là có `952041e` [A3] | P1-2, P2-6 | Build có `-ldflags`, hoặc so băm với bản dựng từ commit |
| Điểm cuối model của cầu có phải loopback không | P2-5 | Chủ dự án xem biến `EAIS_CHATBRIDGE_LLM_BASE_URL` |
| Có đường hầm / proxy nào trỏ vào cổng sống không | P1-1 (lộ ra ngoài máy) | Liệt kê ingress của đường hầm |
| Lời dặn dự phòng ở bản sống có bị ghi đè không. Nhãn thì đã bị ghi đè [ĐP] | P1-3 | Kiểm có đặt biến `…FALLBACK_SYSTEM_PROMPT` không (chỉ xem tên biến) |
| Mọi tài liệu sống có dòng ACL không | P2-1 | Đếm tài liệu không vai nào đọc được (K5) |
| Tần suất: model sai khuôn → trích; từ chối mềm → RESOLVED; dự phòng ở cầu | P1-6, P2-14, P1-3 | Truy vấn ĐẾM trên `decision_records` theo lý do ở S8; đếm dòng log "dự phòng" |
| Bên chat chỉ gửi ảnh `recent` của cùng người hỏi? | P2-4 (khi bật lại đường ảnh) | Đọc mã dựng `attachments` ở phía bên chat |
| CI có xanh trên `7339ff4` / `c4f6f6e` không | M1 | Xem trang lượt chạy CI |
| Danh mục đột biến chưa chạy lại; "120/120" của `ed3f14a` mới là lời khai | Độ mạnh test của 26–29/10 | Chạy danh mục trên PG tạm; thêm danh mục cho cầu / S8 |
| `observability/traces` dưới `-race` (hết giờ sau 10 phút) | Race ở bộ che bí mật | `-race -timeout 30m` trên PG tạm |
| `so-than` chưa chạy (cần `CONG_MOC`) | Test đổi kỳ vọng mà vẫn giữ tên | `CONG_MOC=<cây c4f6f6e> scripts/cong/cong.sh …` |
| Mức phình của `eais_c` sau mỗi lượt cổng (≈ 22 MB là ước lượng [A4]) | Thời điểm container chạm trần | `pg_database_size` trước / sau một lượt |
| Bộ diệt tiến trình khi thiếu RAM có thể giết dịch vụ sống (swap máy đang dùng 84–91% [A4-pb]) — MỚI NGHI | P0-1 | Theo dõi journal của nó; đo trần RAM khi có build chạy song song |
| Clone từ số không, có mạng (`go mod download`, kéo ảnh PG) | Người mới | Chạy trên máy sạch |
| Số đo truy hồi trong `ROADMAP-RAG.md` §10 (7/14, 0/14, 87/92…): chưa ai chạy lại | P1-6, §8b #6 | Chạy `evals/rag` trên bộ mới |
| Bộ ca nhiều lượt + số trước / sau cho lớp viết lại; hồ sơ cổng theo việc nghiệp vụ của bot (có thể đang giữ ngoài repo) | §5 #6 | Hỏi chủ dự án |
| Khách đã trả lời "im hay gợi ý" (đường 2 của D-RAG-08) chưa | P1-3: lệch thật, hay chỉ là `CHO` cũ | Hỏi chủ dự án |

### 8b. Việc cần chủ dự án quyết

| # | Quyết định | Vì sao cần | Phương án / hệ quả |
|---|---|---|---|
| 1 | Xoá DB test (`eais`, `eais_b`, `eais_c` ≈ 1,2 GB, `eais_d`) khỏi container đang giữ dữ liệu thật — hay chuyển dữ liệu thật ra PG riêng | Xoá là không hoàn tác. Cổng test hiện ghi vào `eais_c` trong chính container sống | (a) Chuyển dữ liệu thật ra PG riêng, để container cũ cho test — an toàn hơn. (b) Xoá DB test tại chỗ — nhanh hơn, nhưng vẫn còn tmpfs / `trust` |
| 2 | PG bền + lịch sao lưu + systemd cho hai dịch vụ sống | Đổi hạ tầng đang phục vụ khách, sẽ có một quãng gián đoạn ngắn | Chọn giờ làm; chọn thời hạn giữ bản sao lưu; chọn người nhận cảnh báo |
| 3 | Xác thực thật trước người dùng tiếp theo | `CHO:56` ("Để đợt sau") ↔ `ROADMAP-RAG.md:531` ("trước người dùng thật đầu tiên"). Cầu dùng một token cho mọi phòng | Làm K7 trước khi thêm người / phòng; hoặc ghi chấp nhận rủi ro có thời hạn vào `CHO` |
| 4 | Đổi mã việc trước khi push | Đổi thông điệp commit nghĩa là viết lại lịch sử của 20 commit chưa push. Luật push 2 giờ (`CHO:44`) đang bị trễ vì chính chuyện này | Duyệt danh sách đổi (48 dòng / 17 tệp / 1 thông điệp commit / 12 nhánh) rồi mới push |
| 5 | Ưu tiên MVP hay bot tài liệu | D-MVP-00 chưa bị dòng nào thay thế; thực tế chỉ 2/20 commit chạm MVP | Ghi D-*: MVP Fuel tạm dừng (chờ H6 / 0a / Q-P1-15 / D-AI-04), hay bot là ưu tiên mới; sau đó sửa §5b, §11. Kèm D-RM-03: vai người nghiệp vụ cho bot |
| 6 | Embedding / bên thứ ba | Đường lai có mã + số đo nhưng chưa nối. Bậc miễn phí dùng dữ liệu gửi lên (`BEN-THU-BA.md:34-35` [TH]) ⇒ chỉ được dùng dữ liệu giả lập / công khai. Bốn ý chưa thành dòng D-* [A1 §6]: ưu tiên Go; model cho bot; bậc miễn phí cho dev; "dựng pipeline trước, so model sau". Dữ liệu chat (PII) đang ra model S8 + model của cầu | Chọn bậc trả phí hoặc tự host trước khi nối cho bot thật — hoặc giữ truy hồi từ khoá. Ghi D-* cho bốn ý trên. Ghi chính sách đồng ý + thời hạn lưu (P2-3) |
