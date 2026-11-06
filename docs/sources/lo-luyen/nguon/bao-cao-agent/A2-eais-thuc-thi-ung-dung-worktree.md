# A2 — EAIS thực thi, ứng dụng, chứng minh, worktree (báo cáo agent Sonnet, chỉ đọc, `f24c0e9` + `eais-wt`, 05/11/2026)

> **Điều phối đã kiểm lại 4 khẳng định — đúng cả 4:**
> 1. 0 tệp ngoài gói import `execution/reports` ⇒ 2.703 dòng + migration 0009 **không nối vào binary**.
> 2. `ci.yml` có **0** dòng nhắc `mutate` / `dot-bien` ⇒ đột biến không chạy trong CI.
> 3. `eais-wt/wp-fix-s9` và `wp-fix-vet` **không có `.git`**.
> 4. `w-prov/cmd/chatbridge/kiem_so.go:3-5`: "Không chặn, không sửa câu".
>
> ⚠️ **§5 của báo cáo gốc** gán "kiểu Quân IT = vận hành / an ninh", "kiểu TD = ratchet" — A2 **không được đọc tài liệu mindset**, tự ghi là SUY RA. Phần gán theo tên người đó **không dùng**. Nội dung các ví dụ thì vẫn đúng.

## 0. Độ phủ (tổng Go không-test trong phạm vi: 17.700)
| Thư mục | Dòng | Đã đọc | % |
|---|---|---|---|
| execution/ (commands 2.044 + reports 2.703) | 4.747 | 1.622 | 34 |
| platform/pgstore | 1.495 | 803 | 54 |
| cmd/eais | 2.126 | 1.664 | 78 |
| cmd/chatbridge | 2.037 | 756 | 37 |
| evals/ | 1.634 | 1.038 | 64 |
| tenants/ (win, g7run, gen…) | 5.233 | 0 | 0 |
| scripts/ (Go) | 265 | 0 | 0 |
| simulations/ | 154 | 25 | 16 |
| **Tổng** | **17.700** | **5.908** | **33,4** |

- `ci.yml` đọc 105/105 dòng.
- w-prov: 27 tệp Go sửa (+1.715 / −200) + 12 tệp Go mới (2.495 dòng) chưa commit; đã đọc diff của khoảng 14 tệp và trọn 5 tệp mới.

## 1. Điểm đáng học (rút gọn)
- **cmd/eais:**
  - 6 lệnh: `migrate · ingest · serve · trace · quarantine · gaps`.
  - `serve` **chỉ chạy `-dev`, chỉ loopback** (kiểm hai lần); Host phải là loopback để chống DNS rebinding.
  - Tenant / vai chỉ lấy từ token; thân có trường lạ ⇒ 400.
  - **Lượt hỏi không lưu được vết thì KHÔNG giao câu**; lượt lệnh thì giữ kết quả, chỉ bỏ trace_id.
  - Phiên bản dữ liệu = sha256 của (đường dẫn, băm nội dung), không dùng mtime.
  - `loadID` = băm (dữ liệu, pack, mã) ⇒ nạp lại không nhân đôi.
  - Thế `Ask` bằng con trỏ nguyên tử.
  - **Gate AST `TestKhongCoDuongGoiModelThat`** chỉ cho đúng 4 hàm dựng model, mỗi hàm một vai: REWRITE / ANSWER / EMBED / RERANK. **Vai DECIDE bị cấm.**
- **execution/commands (C0–C7):**
  - DONE / UNKNOWN / FAILED — **"không biết thì UNKNOWN, không làm tròn"**.
  - Bảng 12 mã lý do là nguồn duy nhất của status / fault / retry.
  - PERMISSION_DENIED chỉ có một câu cho mọi nguyên nhân; lý do thật nằm ở cột audit mà vai ứng dụng **không đọc được**.
  - Phân loại lỗi COMMIT dựa trên **thí nghiệm đo** trên PG17 + pgx 5.11: "conn closed" luôn tính là không biết (`pgticket.go:16-23`).
  - **Đọc lại bằng giao dịch mới**, so từng trường với bản chụp ý định.
  - Móc lỗi chỉ có trong `_test.go`.
- **execution/reports (0a):**
  - TR1 / TR2 / TR3; `settle` chạy cuối mọi thao tác, chỉ siết nên chắc chắn dừng, trần 64 vòng; khoá tư vấn lấy theo thứ tự tăng dần.
  - **Không nối vào binary** ✔.
- **pgstore:**
  - RLS qua `set_config('eais.tenant_id', $1, true)` trong mỗi giao dịch.
  - `Migrate`: khoá tư vấn, danh tính = tên + sha256, dừng nếu migration đã áp bị đổi.
  - `Ready` kiểm 11 bảng: RLS + FORCE + chính sách + quyền theo cột.
  - **Vết không bao giờ ghi đè** (cùng khoá, khác nội dung ⇒ lỗi).
  - `Load`: khoá + giữ bản đang công bố + xoá / chèn + sổ nạp trong cùng giao dịch.
  - Nhúng vector **ngoài** giao dịch, ghi từng phần 200 đoạn.
- **migration 0004:** hai tầng chống trùng (khoá chính của sổ lệnh + chỉ mục duy nhất từng phần `WHERE status='OPEN'`); tính chỉ-thêm do **quyền** bảo đảm, không do thói quen.
- **evals:**
  - runner chấm theo kỳ vọng **nhị phân**, không dùng model làm giám khảo.
  - baseline G7 = RAG trần top-10, cố ý không để thành "hình nộm".
  - McNemar chính xác.
  - WIN đòi ≥ 100 ca, mỗi lớp ≥ 5 ca.

## 2. Luồng (tệp:dòng chính)
- **C0–C7:** `pipeline.go`
  - C0 `426-443`; C1 `492-508`; C3 `515-536`;
  - C4 `553-599` (3 lớp: capability lệnh + `metrics.read` cùng vai + phạm vi);
  - **C4b `607-641`**: fingerprint = sha256 của (khoá, chỉ số, ngày), không gồm id lệnh;
  - C5 `656-772`: thứ tự loại thực thể → Derive → xung đột → thiếu vế → R4 ngưỡng → R5 trùng, tra sổ lần nữa;
  - C6 `821-854`: một giao dịch phiếu + sổ + audit;
  - **C7 `910-964`**: đọc lại; lệch ⇒ VERIFY_MISMATCH = UNKNOWN.
- **Nạp:** `app.go:452-527`
  - băm trước → nạp → băm sau, khác thì lỗi "dữ liệu đổi trong lúc nạp";
  - lưu cách ly TRƯỚC khi thay dữ liệu;
  - `TryLock` chỉ cho một lần nạp tại một thời điểm.
- **HTTP:** `server.go`
  - `/healthz`;
  - `/v1/ask` (`217-264`, persist có retry 3 lần dùng `WithoutCancel`);
  - `/v1/commands/<tool>`;
  - `/v1/ingest` (chỉ vai toàn quyền);
  - `/v1/trace/{id}` (chỉ vết của chính mình).
- **Nối vai model (`app.go`):** model **chỉ bật khi CẢ pack lẫn env cùng bật**.
  - ANSWER `146-160` + `answerFallback 595-642`;
  - REWRITE `136-145`;
  - EMBED / RERANK `163-171` + `enableHybrid 195-226`: **thiếu vector thì lượt hỏi lỗi, không hạ về từ khoá**;
  - DECIDE không nối.
  - Đếm usage không đếm đôi.

## 3. Hệ chứng minh
**Máy ép trong CI** (`ci.yml:67-105`):
- vet, gofmt;
- `go test -json` với `pipefail`, PG ghim theo digest;
- **cổng SKIP** (`kiem-skip-test.py`: "SKIP là thứ chưa kiểm mà báo cáo vẫn xanh"; danh sách cho phép có 4 mục; mục thừa cũng đỏ);
- **cổng WIN theo TÊN** (117 + H1 / H3 / H4; mốc chỉ được bớt; "rỗng không phải xanh");
- cổng danh tính / kiến trúc;
- **cổng tên hãng** (25 sha256, chính cổng không chứa tên hãng);
- smoke E2E.

**Chỉ là lời / không có trong CI:**
- **đột biến** ✔ (`mutate.sh` có mã thoát chuẩn, nhưng phần lớn danh mục thoát 0 kể cả khi có đột biến sống);
- so thân test (`so-than`);
- case study (SKIP có chủ ý);
- **G7 thật** (cần khoá model);
- McNemar tính PASS khi < 10 cặp lệch;
- bộ giữ lại có **30 ca đỏ đã biết** (H1 8 · H3 12 · H4 10), CI chỉ ngăn tăng;
- G6 "≥ 40 % ca độc lập" đúng một cách tầm thường (117/117 là WIN-I);
- action ghim theo tag, chưa theo SHA.

## 4. Cầu chat + w-prov (chưa commit)
**Trên main:**
- Cầu là **"bộ não thứ hai" ngoài lõi**: chế độ `llm` là chatbot độc lập, lịch sử trong RAM, không đi qua S0–S10.
- Cầu lai hiện thực "đường 2 của D-RAG-08", đường mà `app.go:620` ghi "CHƯA có" ở lõi; gắn nhãn "Kiến thức chung… cần kiểm chứng".
- Đường ảnh đứng trước mọi luật; chặn SSRF 3 tầng (`fetch.go:30-110`).
- **Phòng EAIS lỗi thì gửi câu bận, KHÔNG rơi về model.**

**w-prov thêm:**
- **Cầu:**
  - đường tệp (docx / xlsx / pdf, có ảnh dán);
  - đường hội thoại (**pool chỉ-đọc vào DB của ứng dụng chat**);
  - đề nhiều câu;
  - kho EAIS qua `/v1/evidence`;
  - đọc mã vật tư từ ảnh;
  - **kiểm số sau sinh nhưng KHÔNG chặn** ✔;
  - nhật ký lượt `TURN_LOG_DIR`, **ghi rõ câu hỏi và câu trả lời ra đĩa**, quyền 600 (README lại nói log không ghi);
  - timeout model 600 s, gọi EAIS 690 s.
- **Lõi:**
  - `POST /v1/evidence` (S2 + S6, **không lưu vết**, có ghi shortcut);
  - **`answer_mode: bang_chung_va_kien_thuc_nghe`**: ý có kiểu `bang_chung` (có id, số phải có trong bằng chứng) / `kien_thuc_nghe` (không mang số / mã / liều); `validation.TypedClaims` sai thì chặn **cả câu**;
  - nhiều khoá pack mới (`knowledge_k`, `rerank_thresholds` gắn với đúng model, `number_kinds`, `answer_prompt`…);
  - askTimeout 660 s;
  - `keyRing` nhiều khoá; 402 / 403 ⇒ nhãn bên thứ ba, không thử lại.

**Các worktree:**
| Worktree | Trạng thái |
|---|---|
| w-ko | sạch |
| w-prov | 84 mục |
| wp-a | 38 |
| wp-b | 46 |
| wp-s1 | 40 |
| w-s2 | nhánh `ko/s2-so-va-tach-y`, 7 mục |
| w-i | tụt 24 commit |
| wp-fix-s9, wp-fix-vet | **không phải git** ✔ — bản sao có binary 22 MB |

## 5. Nợ / rủi ro
1. `execution/reports` không nối vào binary; `ingestion` chép lại định nghĩa vân tay ⇒ có nguy cơ lệch.
2. `Ready` không liệt kê `document_vectors` và các bảng 0009.
3. Đầu `cmd/eais/main.go` vẫn ghi "không gọi model", trong khi app đã nối 4 vai.
4. **Không có xác thực thật**; cầu dùng một token chung cho cả tenant.
5. Lịch sử hội thoại nằm trong RAM của một tiến trình.
6. CI không chạy đột biến / so-than / case study / G7 thật.
7. 30 ca đỏ đã biết trong bộ giữ lại.
8. **[SUY RA] Bản đang chạy cho khách không tái lập được từ git:** ~4,2 nghìn dòng Go chưa commit, 2 bản sao không có git, 5 biến thể song song.
9. **Trong mã dùng chung `cmd/chatbridge` (w-prov) có dấu vết miền nghề của khách** (đơn vị đo, thuật ngữ, ví dụ mã vật tư trong chú thích). Cổng `TestSharedCodeHasNoDomainLiterals` chỉ biết từ vựng của tenant tham chiếu nên **không bắt được** ⇒ phải tách tri thức ngành khỏi cầu *(không trích chi tiết ở đây)*.
10. Nhật ký lượt ghi câu hỏi + câu trả lời ra đĩa, chưa có chính sách lưu giữ.
11. `/v1/evidence` không có vết; đường tệp / hội thoại không qua S9 ⇒ lời hứa "mọi câu có vết, mọi số có căn cứ" **không đúng cho kênh này**.
12. Trần thời gian rất cao trong khi `MAX_INFLIGHT` mặc định 8 — tác động chưa đo.
13. Cầu đọc thẳng bảng `messages` của ứng dụng chat ⇒ ghép chặt với lược đồ DB của bên khác.

## 6. 7 bài lab
1. **Lệnh idempotent có đọc lại.** Phá: bỏ C7; COMMIT mất kết nối; gửi song song; cùng id khác nội dung; trùng khoá nghiệp vụ. Đáp án: `pipeline.go:607-641, 821-1020`, `pgticket.go:16-23`.
2. **"Không có vết thì không giao".** Phá: giết kho vết; panic; thân có trường tenant. Đáp án: `server.go:214-389`.
3. **Nạp thay-toàn-bộ có phiên bản.** Phá: đổi dữ liệu giữa chừng; xoá tệp; nạp song song. Đáp án: `app.go:455-493`, `load.go:126-163`.
4. **Bộ đo do máy ép.** Phá: hệ trả toàn chuỗi rỗng; bộ ca rỗng; xoá dòng khỏi mốc; thêm SKIP. Đáp án: `runner.go`, `g7.go:213-233,322-326`, `cong/main.go`, `kiem-skip-test.py`, `n26-rong-la-tu-choi.sh`.
5. **Nối vai model bằng hai khoá (pack + env).** Phá: chỉ bật một vế; câu giống bí mật; JSON hỏng; 403. Đáp án: `app.go:146-160,595-642`; gate AST.
6. **Cầu webhook không mất việc.** Phá: trùng request_id; hàng đợi đầy; callback 429 / 5xx; quá hạn; SSRF; redirect; IDN. Đáp án: `bridge.go`, `fetch.go`.
7. **Đột biến đáng tin.** Phá: nền đỏ; chuỗi gốc xuất hiện hai lần; không biên dịch. Đáp án: `mutate.sh:1-12`.

## 7. Chưa đọc
- Toàn bộ thân test.
- `execution/reports` (engine, pg).
- `tenants/` (5.233 dòng mã).
- `so-than`.
- `g7.go` (một phần).
- Phần lõi của w-prov (rag / semantic / normalization / why / validation kinds).
- wp-a / wp-b / wp-s1 khác nhau ở đâu.
