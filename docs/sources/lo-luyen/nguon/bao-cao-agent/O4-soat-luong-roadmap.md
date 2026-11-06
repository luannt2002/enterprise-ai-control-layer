KET-LUAN: KHONG-DAT

Phần lớn khung của tệp khớp nguồn ở `f24c0e9`: các ngày đổi hướng, bản đồ pha, trạng thái MVP, 4 trong 5 phân xử và 23 trong 25 lệnh K đã chạy lại. Tệp không đạt vì có 3 lỗi chặn. Hai lỗi mang nhãn `[ĐÃ KIỂM]` nhưng sai so với repo. Lỗi thứ ba trình bày sai trạng thái một quyết định về dữ liệu của khách gửi ra bên thứ ba.

Viết tắt trong lệnh: `E=/home/luannt/application/opensource/enterprise-ai-control-layer`, `R=f24c0e9`, `N=/home/luannt/application/notes/eais`, `T=/home/luannt/application/notes/lo-luyen/01-LUONG-ROADMAP-EAIS.md`. Mọi lệnh chỉ đọc.

## 1. Bảng lấy mẫu (48 khẳng định, trải đủ §0–§8 và mục lệnh K)

| # | khẳng định | dòng | lệnh | kết quả |
|---|---|---|---|---|
| 1 | `f24c0e9` là main, 30/10 12:07, 846 commit | 3, 235 | `git -C $E log -1 --format='%h %ci' $R; git -C $E rev-list --count $R` | ĐÚNG |
| 2 | Đích theo ADR-0013:32-37: lõi + module tuỳ chọn (QUERY, RAG, COMMAND) + case study | 16 | `git -C $E show $R:docs/adr/0013-*.md \| awk 'NR>=30&&NR<=47'` | ĐÚNG, có lệch nhỏ: ADR ghi "COMMAND (C0–C7) đi cùng lõi" (:35), không xếp vào module tuỳ chọn |
| 3 | Thứ tự MVP rồi giai đoạn I→VI (DD:305-362) | 17 | `git -C $E show $R:docs/ROADMAP-DAY-DU.md \| awk 'NR>=305&&NR<=362'` | ĐÚNG |
| 4 | 0 mã workflow, event, agent, CRM, MCP | 18 | `git ls-tree -r --name-only $R \| grep -iE 'workflow\|trigger\|agents'`; `git grep -il mcp\|crm $R -- '*.go'` | ĐÚNG (chữ "mcp" chỉ trúng `NumCPU`) |
| 5 | Xác thực chỉ có chế độ dev | 18, 92 | `git show $R:cmd/eais/main.go \| sed -n 182,185p` | ĐÚNG |
| 6 | MVP 0/5 (STATUS:37) | 19 | `git show $R:docs/STATUS.md \| sed -n 37,69p` | ĐÚNG. STATUS ghi từng khối "CHƯA RA"; con số 0/5 là suy ra từ đó |
| 7 | W-G7 không thể cho qua vì `scorerFrozen = false` (:71) | 19, 112 | `git show $R:tenants/construction/win/g7run/main.go \| grep -n scorerFrozen`; `git log -S'const scorerFrozen' $R` | ĐÚNG. Hằng này là `false` ngay từ commit tạo ra nó (`d4b80be`) |
| 8 | STATUS và CHANGELOG dừng ở `c4f6f6e` (25/10); DD sửa lần cuối ở `def8b9b` (24/10); 24 commit chưa push | 21 | `git log -1 $R -- <từng tệp>`; `git rev-parse origin/main`; `git rev-list --count origin/main..$R` | ĐÚNG |
| 9 | Bot thật chạy binary dựng từ cây w-prov chưa commit | 21 | `awk 'NR==16' $N/z-luannt-eais-lich-su-phat-trien-0511.md` | ĐÚNG theo ghi chú F14; trạng thái lúc chạy thì không kiểm được |
| 10 | Repo không có chữ "base core" | 45 | `git grep -il 'base core' $R \| wc -l` → 0 | ĐÚNG |
| 11 | WIN chốt lúc 19/10 21:01 | 49 | `git show $R:CHANGELOG.md \| grep -n 21:01` → :378 | ĐÚNG |
| 12 | EACL V3 từ 20/10 18:58; 0 mã customerops; module Go còn tên EACL | 50 | `git show $R:docs/history/NAME-EVOLUTION.md`; `git ls-tree -r $R \| grep -ic customerops` → 0; `go.mod` | ĐÚNG |
| 13 | D-RM-01 và D-RM-02 tối 21/10 (CHO:29-30) | 51 | `git show $R:docs/CHO-QUYET-DINH.md \| grep -n D-RM-0` | ĐÚNG |
| 14 | D-RM-04 = A ngày 22/10; luật cũ ở `05-master-roadmap.md:25` | 52 | CHO:36; `git show $R:docs/05-master-roadmap.md \| sed -n 25p` | ĐÚNG |
| 15 | D-AI-00 và D-MVP-00 ngày 22/10 (CHO:31-32) | 53 | như #13 | ĐÚNG |
| 16 | ADR-0013 ngày 24/10; `modules/`, `adapters/`, `case-studies/` có 0 tệp | 54 | `git ls-tree -r $R \| grep -cE '^(modules\|adapters\|case-studies)/'` → 0 | ĐÚNG |
| 17 | D-RAG-06 có nguồn ở "CHO:58-60" | 55 | `git show $R:docs/CHO-QUYET-DINH.md \| grep -n D-RAG-06` → :177 | SAI (chỉ sai số dòng) |
| 18 | Cầu chat vào repo 27/10; cầu lai 28/10 (`8f86f8b`); D-RAG-09 ngày 30/10 (`0684a2f`) | 56 | `git log --format='%h %ad %s' c4f6f6e..$R` | ĐÚNG |
| 19 | Ngày 05/11 chỉ có ĐỀ XUẤT, chờ chọn A/B/C (F15:160-175) | 57, 181 | `awk 'NR>=160&&NR<=175' $N/z-luannt-eais-audit-roadmap-tich-hop-0511.md` | ĐÚNG |
| 20 | Bảng quy đổi V3 → pha (DD:361) | 70 | DD:361 | ĐÚNG |
| 21 | "Gốc phạm vi" nằm ở DD:452 | 69 | `awk 'NR>=450&&NR<=456'` trên DD | SAI (chỉ sai số dòng): thật ở DD:454 |
| 22 | Lát L0–L6 "đã làm 24–25/10" | 72 | STATUS:18-21; RN1 §3.C | ĐÚNG MỘT PHẦN, nói quá. Các lát đã gộp, nhưng cổng ra chưa đạt: L2 (H6 chưa chạy), L3 (tài liệu còn lệch, chính §5.2 của tệp liệt kê), L5 (cổng "0 tệp lõi" chưa đo) |
| 23 | Đọc vết M1 đạt 30/38 = 78,9 % | 85 | STATUS:42 | ĐÚNG; là số của tài liệu và tệp đã gắn nhãn đúng như vậy |
| 24 | Lưu vết hỏng thì không giao câu trả lời (`server.go:251-261`) | 85 | `git show $R:cmd/eais/server.go \| sed -n 251,261p` | ĐÚNG |
| 25 | H4 có `chay.txt`; H6 và 0a chỉ có manifest | 86–87 | K9 (chỉ liệt kê tên tệp) | ĐÚNG |
| 26 | S4 sai ở 10/119 = 8,4 % (ADR-0010:242) | 86 | `sed -n 242p` trên ADR-0010 | ĐÚNG |
| 27 | `execution/reports`: 0 importer, migration 0009 có 4 bảng, `/v1/ingest` vẫn thay trọn dữ liệu | 87 | K6; K19; `git grep -n 'DELETE FROM' $R -- platform/pgstore/load.go` → :140 | ĐÚNG. Riêng ý "thay trọn" không có lệnh K nào kiểm |
| 28 | Phase 1: 9 bước C0–C7 kèm C4b; 1 lệnh `open_discrepancy_ticket`; bộ P1 153/157, X1 và X5 đỏ | 88 | K12; `git show $R:tenants/construction/pack/tools.yaml`; STATUS:58-61 | ĐÚNG |
| 29 | Route WORKFLOW và AGENT trả `FaultCode` (ask.go:318-321) | 89, 95 | K11 | ĐÚNG |
| 30 | Có 3 `pack.yaml`, "1 thật + 2 ví dụ" | 91 | K5 | ĐÚNG về số lượng. Chữ "thật" dễ đọc thành "tenant thật"; pack construction là case Fuel chạy trên dữ liệu giả lập |
| 31 | 16 bảng; CI có PG; migration theo checksum | 92 | K19; `git show $R:.github/workflows/ci.yml \| grep -n postgres`; `migrate.go:24` | ĐÚNG |
| 32 | `grep chatbridge` ở README, STATUS, CHANGELOG, CLAUDE, DD đều ra 0 | 93 | K20 | ĐÚNG |
| 33 | "0 pack trong repo bật" vai model [ĐÃ KIỂM: K15] | 94, 223 | `git grep -n knowledge_fallback $R -- '*.yaml'` → `examples/01-knowledge-base/pack/intents.yaml:5`; `app.go:134-139` | **SAI** (xem lỗi chặn 2) |
| 34 | `models.Decide` không có nơi gọi | 94 | K7 | ĐÚNG. Chỉ có lời gọi trong test `evals/rag/quyet_dinh_test.go:229` |
| 35 | M5: "Đạt 2, không đạt 3, chưa đo 2, chưa có bộ 3", cập nhật 23/10 | 97 | `git show $R:docs/bao-cao/CONG-TRUOC-AI.md \| sed -n '7p;13,22p;47p'` | **SAI một phần** (xem lỗi nhỏ 1) |
| 36 | Phân xử Phase 1 là DỞ | 99 | STATUS:59-61 | ĐÚNG |
| 37 | Ba bản CONG-QUANIT cùng kết quả ✓5 ◐2 ✗2 | 109 | `grep -n '✓ 5'` trên 3 tệp `docs/viec/*/CONG-QUANIT.md` | ĐÚNG |
| 38 | Luật dừng còn ghi "[ĐỀ XUẤT: chờ D-RM-04]" | 111, 168 | DD:120 | ĐÚNG |
| 39 | Test `TestKhongCoDuongGoiModelThat` được nới mỗi lần mở một vai | 116 | `git log --format='%h %s' $R -- cmd/eais/unit_test.go` → `71d0207`, `9720b78`, `0684a2f` | ĐÚNG, nhưng K26 chỉ chứng minh test tồn tại, không chứng minh việc nới |
| 40 | README:93 sai, README:216 đúng (`app.go:596`) | 128, 158 | `git grep -n Hybrid $R -- core/pipeline cmd/eais`; `ask.go:792`; g7run | ĐÚNG MỘT PHẦN (xem lỗi nhỏ 3) |
| 41 | C5 = rules trong mã, khác "workflow engine" ở `01-architecture.md:356`; tệp kiến trúc tự gắn nhãn STALE | 129 | K12 | ĐÚNG |
| 42 | Có `quarantine_records` (migration 0003), ngược với 01-arch:283 | 130 | K19; `sed -n 283p` trên 01-architecture | ĐÚNG. Chữ gốc là "chỉ trong RAM"; tệp trích thành "không lưu bền" |
| 43 | Cầu chat "Không tài liệu nào mô tả (grep = 0)" [ĐÃ KIỂM: K20] | 132 | `git ls-tree --name-only $R cmd/chatbridge/`; `git show $R:cmd/chatbridge/README.md \| wc -l` → 212 | **SAI** (xem lỗi chặn 1) |
| 44 | Cầu có 6 đường; `MODE` mặc định là `llm` | 132 | K14; `git show $R:cmd/chatbridge/main.go \| sed -n 116p` | ĐÚNG |
| 45 | "Không cần model trả tiền" nằm ở DD:309 | 144 | `grep -n 'trả tiền'` trên DD → :307 | SAI (chỉ sai số dòng) |
| 46 | D-RAG-09 có 2 nghĩa; `0684a2f`; ghi chú v6:232 | 165 | K18; `git log --all --format=%s \| grep D-RAG-09` | ĐÚNG |
| 47 | Thứ bậc nguồn ở README:16-17 | 167 | `git show $R:README.md \| sed -n 16,18p` | SAI (chỉ sai số dòng): thật ở :17-18. Kết luận "ADR-0013 thắng" vẫn ĐÚNG |
| 48 | §6 #11: D-RAG-09 cho tenant thật còn treo, chờ tenant đồng ý (CHO:178) | 191 | CHO:178 tại `$R`; `awk 'NR>=119&&NR<=122 \|\| NR>=134&&NR<=135' $N/z-luannt-eais-lich-su-phat-trien-0511.md` | **SAI về trạng thái hôm nay** (xem lỗi chặn 3) |

Các mục khác cũng đã kiểm và ĐÚNG: D-RM-03 "Chưa có" (CHO:38); D-RAG-02 ở :175 và D-RAG-03 ở :176; D-RAG-10 không có ở CHO tại `$R` (grep ra 0); `app.go:595-624`; `ROADMAP-RAG.md:648-656`; `execution/reports` có 2.703 dòng không tính test (tự đếm lại); `semantic.go:206-213`; RAG:327 và RAG:554.

## 2. Chạy lại các lệnh K (25 trên 26 lệnh)

- **Khớp với điều tệp ghi:** K1, K3, K4 (CHO 226 dòng so với 227; +1 dòng D-MVP-01), K6, K7, K8, K9, K10, K11, K12, K14, K16, K17, K18, K19, K21, K23, K24, K25, K26 (có thêm `TestKhongCoDuongGoiModelThatCauChat` ở :309).
- **K22 khớp:** w-prov có HEAD `f24c0e9`; 84 mục chưa commit; chuỗi `answer_mode` có ở `intelligence/models/che_do.go`; D-RAG-10 nằm ở CHO của w-prov dòng 151; `/v1/evidence` ở `server.go:98`.
- **K20:** kết quả 0 ở cả 5 tệp là đúng, nhưng có `cmd/chatbridge/README.md` nằm ngoài 5 tệp đó (xem lỗi chặn 1).
- **K2:** các giá trị đúng. Tuy vậy, lệnh `log -1` chạy chung 3 đường dẫn chỉ trả `c4f6f6e`; muốn ra `def8b9b` phải chạy riêng cho DD.
- **K5:** thư mục và 3 pack đúng. Riêng phần grep `workflows?\.ya?ml…` thực tế ra **rỗng**, không ra `.github/workflows/ci.yml` như tệp ghi. Kết luận vẫn đúng, nhưng kết quả ghi không khớp lệnh.
- **K13:** README:93 và :216 đúng. Riêng `git grep -n HYBRID … app.go` ra **:584**, không ra :596 như tệp ghi. Dòng :596 là `req.Hybrid`, mà grep phân biệt hoa thường nên không bắt được.
- **K15:** ra 0 là đúng với lệnh đã viết, nhưng mẫu `*pack.yaml` bỏ sót `intents.yaml`, nơi đặt `knowledge_fallback`. Vì vậy kết luận rút ra từ K15 sai.

## 3. Năm chỗ tác giả tự phân xử

1. **D-RAG-09 có hai nghĩa: ĐÚNG.** CHO:178 tại `$R` mang nghĩa embedding/rerank, có commit `0684a2f`. Nghĩa cũ chỉ có ở ghi chú v6:232 và không có commit nào mang tên đó.
2. **CHO:178 hay :179: ĐÚNG.** Ở `$R`, tệp có 226 dòng và D-RAG-09 nằm ở :178. Ở cây làm việc, tệp có 227 dòng: D-MVP-01 chèn vào :178 nên D-RAG-09 xuống :179.
3. **Phase 1 xong hay dở: ĐÚNG là DỞ.** STATUS:59-61 ghi X1 và X5 đỏ, "M4 CHƯA RA", và bộ P1 chưa chạy lại. Chi tiết nhỏ: RN1 viết "CHƯA" cho M4 và "mã có, 1 tool" cho Phase 1, không dùng đúng chữ "DỞ".
4. **Hệ đánh số chuẩn: ĐÚNG.** CHO:29 (D-RM-01) và ADR-0013:8-9 cùng ghi "Phase 0–10 … giữ làm bản đồ".
5. **README:93 hay :216: ĐÚNG MỘT PHẦN.** Với đường của app thì :216 đúng. Nhưng pipeline vẫn gọi `Model.Generate` kèm `Hybrid: true` (`ask.go:792`). Chỉ có `cmd/eais/app.go` từ chối gọi model, và `g7run` thì không chặn. Vì vậy :93 sai đối với app, không phải sai tuyệt đối.

## Lỗi chặn

1. **Dòng 132: "Cầu chat: Không tài liệu nào mô tả (grep = 0) [ĐÃ KIỂM: K20]".**
   - Bằng chứng: tại `$R` có `cmd/chatbridge/README.md` dài 212 dòng. Tệp này mô tả `MODE` (mặc định `llm`), phòng EAIS, cầu lai và đường ảnh. Ngoài ra CHO:60, CHO:63 và `docs/viec/2-tra-quy-trinh/BEN-THU-BA.md` cũng nhắc đến cầu. Lệnh: `git -C $E grep -l chatbridge $R -- '*.md'`.
   - Cách sửa: đổi thành "Không có trong bảng pha và trong README gốc, STATUS, CHANGELOG, CLAUDE, DD (K20). Mô tả chỉ có ở `cmd/chatbridge/README.md`, CHO:60/63 và BEN-THU-BA".

2. **Dòng 94 và 223 (kéo theo kết luận của K15 ở dòng 249): "0 pack trong repo bật" vai model.**
   - Bằng chứng: `examples/01-knowledge-base/pack/intents.yaml:5` có `knowledge_fallback: hoi_so_tay`. Đây chính là cổng phía pack của vai REWRITE (`app.go:134-139`) và của dự phòng S4. CHO:176 ghi rõ "pack ví dụ … BẬT".
   - Cách sửa: thêm `'*intents.yaml'` vào K15. Ghi lại thành "0 pack bật `answer_model` / `hybrid_retrieval`; pack ví dụ 01 bật `knowledge_fallback` (cổng phía pack của REWRITE và dự phòng S4)".

3. **Dòng 191 (§6 #11), và §5.1 thiếu một dòng.** Tệp trình bày việc bật D-RAG-09 cho tenant thật như một quyết định còn treo, chờ tenant đồng ý.
   - Bằng chứng: ghi chú F14, mà tệp vẫn dẫn ở chỗ khác, ghi bot thật đã chạy "truy hồi lai qua bên nhúng thứ ba" từ 30/10 (:119), "khôi phục nhúng" (:121), đổi nhà cung cấp nhúng (:122). F14:134-135 ghi thẳng: "dữ liệu ra bên thứ ba chưa có đồng ý ghi lại của khách". Điều này không có trong cả 4 báo cáo, nhưng lại đúng loại "giấy ⇄ việc thật" mà tệp xếp là hại nhất.
   - Cách sửa: thêm A6 vào §5.1 (giấy là CHO:178 "chưa bật … chờ tenant đồng ý"; việc thật là F14:119-122, 134-135). Đổi #11 thành "ghi nhận và hợp thức hoá sự đồng ý của tenant cho dữ liệu đã gửi ra bên thứ ba".

## Lỗi nhỏ

1. **Dòng 97:** con số ":47" là bảng của 22/10 17:2x. Phần tóm tắt cập nhật 23/10 (:13-22) xếp S5 là "CHƯA ĐẠT" và L1 là "KHÔNG ĐẠT". Con số trong dòng này cũng mâu thuẫn với sơ đồ ở dòng 28. Sửa: dùng phần tóm tắt :13-22.
2. **Dòng 72:** "L0–L6 đã làm" nên ghi thành "đã gộp (STATUS:18-21); cổng ra của L2, L3, L5 chưa đạt".
3. **Dòng 128 và 158:** nên ghi "README:93 lệch với app (`app.go:596`); pipeline vẫn gửi phần HYBRID cho gateway (`ask.go:792`), `g7run` không chặn".
4. **Số dòng trích sai:**
   - DD:309 → DD:307 (dòng 144);
   - DD:452 → DD:454 (dòng 69);
   - README:16-17 → README:17-18 (dòng 167);
   - ADR-0013:51-52 → ADR-0013:52-53 (dòng 155, 194);
   - D-RAG-06 ở CHO:177, không ở CHO:58-60 (dòng 55);
   - Q-P1-15 ở CHO:201, không ở CHO:64 (dòng 186).
5. **Kết quả ghi không khớp lệnh ở K2, K5, K13** (xem mục 2). Nhãn ở dòng 87 ("/v1/ingest thay trọn" gắn K6, K9, K19), dòng 93 ("đang chạy thật" gắn K5, K20) và dòng 116 (K26) không chứng minh được điều được nói. Sửa: thêm lệnh đúng (`load.go:140`; `git log -- cmd/eais/unit_test.go`), hoặc đổi nhãn thành `[theo …]`.
6. **Dòng 16:** ADR-0013 ghi "COMMAND đi cùng lõi", không xếp COMMAND vào module tuỳ chọn.
7. **Dòng 91:** "1 thật" nên viết là "1 case study Fuel (dữ liệu giả lập)".
8. **Nhãn số đo và chữ "khớp":**
   - Sơ đồ (dòng 28) dùng số của tài liệu mà không gắn nhãn.
   - Dòng 124 ghi "Lõi khớp tài liệu" mà không kèm "(đọc mã)". Lời rào chỉ nằm ở §8, cách quá xa.
9. **Dòng 130:** trích nguyên văn phải là "chỉ trong RAM", không phải "không lưu bền".
10. **Dòng 177:** "Đã gộp và khử trùng" nói quá, vì bảng bỏ sót nhiều câu treo (xem mục dưới). Nên ghi "chọn 14 câu chặn nhiều nhất".

## Bỏ sót (có trong 4 báo cáo, không có trong tệp)

- **Quyết định treo quan trọng:**
  - F-021, công bố tài liệu và vector cùng lúc (RM1; CHANGELOG:27; CHO:178 có nhắc);
  - Postgres dùng một lần cho 221 test cần PG (RN1 #10; F15:134, việc 0.2 của Giai đoạn 0);
  - bot chuyển sang `MODE=eais`, 0a có nằm trong base core không, nhiều tenant trong một tiến trình (RN1 #6–8; F12:163-165);
  - "đủ bằng chứng" theo PA-C hay PA-D (RN1 #11);
  - S6 với dữ liệu có cấu trúc (RN1 #13);
  - điều kiện mở RAG-8 (RN1 #19).
- **Quyết định treo nhỏ hơn:**
  - D-H1-1…3 (CHO:117-119);
  - Q-M1-01 (CHO:200);
  - D-OP-17;
  - F-006/Q7 (ADR-0016:48);
  - Q2/Q3/Q5 của vNext chưa được trả lời riêng (CHO:56);
  - Q-P1-6;
  - K2S-05;
  - D-V3-04.
- **Lần đổi hướng bị bỏ:**
  - 19/10: strangler và "một lát dọc sâu D0–D4" (RM2 #1-2);
  - 23/10: D-AI-03 = a đưa RAG ra ngoài MVP, kèm thứ tự M3 → M2 → M4 → M1 và luật "giấy tối đa 3 vòng" (RM1);
  - 29/10: "giữ EAIS gác trước" (RN1);
  - đề xuất agentic RAG nấc 0–3 (RN1 §3.E).
- **Mâu thuẫn bị bỏ:**
  - ADR-0016 mục 2–3: RAG vẫn tự đọc vai;
  - ADR-0012:321 ghi R-01 còn mở, trong khi mã đã vá;
  - số migration kế tiếp lệch nhau giữa README:366 và STATUS:26;
  - CLI `ask`/`eval` mà `04-core-mvp` mô tả không tồn tại;
  - `Ready` không kiểm bảng `document_vectors`.

## Không kiểm được

- Mọi số đo của tài liệu (H1/H3/H4, 153/157, 78,9 %, S7 87/92, B0–B4): không chạy mã.
- Trạng thái lúc chạy của bot và cầu (binary w-prov, "đang chạy thật"); việc dữ liệu thật sự đã ra bên thứ ba chỉ dựa trên lời ghi của F14.
- "24 commit chưa push" dựa trên ref `origin/main` ở máy; mình không chạy fetch.
- `so-than` có chạy trong CI không. Mình chỉ thấy CI chạy test kiến trúc và bước kiểm SKIP.
- Nội dung diff của w-prov; ánh xạ L0–L8 sang pha (tệp tự gắn [SUY RA]).
- K3 chỉ kiểm theo từng đoạn dòng.

**An toàn: ĐẠT.** Tệp không có tên khách, tên hãng, tên model, endpoint hay khoá. "QuânIT" là nguồn video công khai mà tài liệu repo dùng. Kết quả grep chữ "oanh" chỉ trúng "doanh nghiệp".

### Critical Files for Implementation
- /home/luannt/application/notes/lo-luyen/01-LUONG-ROADMAP-EAIS.md
- `git show f24c0e9:cmd/chatbridge/README.md` (repo EAIS)
- `git show f24c0e9:examples/01-knowledge-base/pack/intents.yaml` và `cmd/eais/app.go:134-139`
- /home/luannt/application/notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md (:119-122, :134-135)
- `git show f24c0e9:docs/bao-cao/CONG-TRUOC-AI.md` (:13-22 so với :47)

Phần chưa làm: không đọc phụ lục của RN1 sau dòng 295, không mở holdout, `.env` hay dữ liệu khách. Rủi ro: lỗi chặn 3 liên quan tới dữ liệu khách đã gửi ra bên thứ ba khi chưa có đồng ý được ghi lại; chủ dự án nên xem trực tiếp.

---
## Vòng 2 (soát lại sau khi sửa) — KET-LUAN: DAT
- Ba lỗi chặn đã sửa đúng nguồn.
- 7/10 lỗi nhỏ đã sửa xong.
- **Còn 3 lỗi sửa dở**, điều phối đã sửa sau vòng 2 bằng cách chạy lại lệnh thật:
  - B5 thêm "đối với app";
  - K2: chạy riêng từng tệp;
  - K5: kết quả rỗng;
  - K13: `req.Hybrid` ở `:596`;
  - sơ đồ có nhãn "số của tài liệu";
  - dự phòng S4 ở `app.go:301`;
  - Q2/Q3/Q5 "đã nhận theo GO chung".
- **Các sửa sau vòng 2 CHƯA có vòng soát thứ 3.**
