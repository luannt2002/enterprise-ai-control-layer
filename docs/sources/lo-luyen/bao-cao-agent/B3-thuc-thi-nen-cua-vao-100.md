# B3 — Thực thi + nền + cửa vào (đọc trọn 100%)

Phạm vi: `execution/commands` C0–C7 · `execution/reports` · `platform/pgstore` · `db/migrations` 0001–0011 + `db/migrations.go` · `cmd/eais`; thêm 3 cổng gốc repo (`architecture_test.go`, `danh_tinh_test.go`, `ten_hang_test.go`).
Nguồn: main `/home/luannt/application/opensource/enterprise-ai-control-layer` (f24c0e9). Bản chạy = main + phần chưa commit ở `/home/luannt/application/opensource/eais-wt/w-prov` (cùng gốc f24c0e9, `git log --oneline -1` ở cả hai cây đều ra f24c0e9). Trích `tệp:dòng` là của main; `[w-prov]` là của cây chưa commit.
Ghi chú: chỉ đọc bằng tool Read; không build/test/chạy binary. Mọi "test nào bắt" dưới đây dựa trên TÊN test và grep, KHÔNG phải kết quả chạy — nhãn rõ ở từng chỗ. Không nêu tên hãng/model/endpoint; không đụng `.env*`, `holdout/`, dữ liệu khách.

## 0. Kết quả đo trước khi đọc (lệnh đã chạy)

| đo | kết quả |
|---|---|
| Tổng dòng 44 tệp trong danh sách (wc -l, cộng tay từng nhóm) | cmd/eais 2.126 · migrations+migrations.go 622 · commands 2.044 · reports 2.703 · pgstore 1.495 = **8.990** (khớp con số điều phối) |
| `git diff HEAD` ở w-prov cho `execution platform/pgstore db` | **rỗng** (0 tệp đổi) |
| `git diff HEAD --stat -- cmd/eais` ở w-prov | `--numstat`: `app.go` 49 thêm/14 xoá, `server.go` 95 thêm/11 xoá (tổng 144 thêm, 25 xoá, 2 tệp) |
| tệp MỚI chưa theo dõi ở w-prov trong `cmd/eais` | 4 tệp **đều là test** (`bang_chung_log_test.go` 70, `bang_chung_test.go` 104, `che_do_test.go` 40, `nguong_pack_test.go` 123). Không có tệp mã mới. |
| số `func Test*` | cmd/eais 123 (23 tệp test) · commands 148 (24) · reports 85 (10) · pgstore 61 (20) · db 0 |
| số bảng `CREATE TABLE` trong 11 migration | **16** (grep `CREATE TABLE` đếm) |
| importer của `execution/reports` ngoài chính nó | grep `enterprise-ai-control-layer/execution/reports` → **0 kết quả** (rc=1) |

## 1. Bảng phủ

| tệp | dòng (wc -l) | đọc trọn? | mới/sửa ở w-prov? |
|---|---|---|---|
| cmd/eais/app.go | 668 | có | **sửa** (w-prov 703 dòng; đọc diff) |
| cmd/eais/auth.go | 156 | có | không |
| cmd/eais/cli_gaps.go | 165 | có | không |
| cmd/eais/cli_trace.go | 174 | có | không |
| cmd/eais/main.go | 276 | có | không |
| cmd/eais/server.go | 597 | có | **sửa** (w-prov 681 dòng; đọc diff) |
| cmd/eais/version.go | 90 | có | không |
| db/migrations/0001_win.sql | 77 | có | không |
| db/migrations/0002_dinh_danh_eais.sql | 29 | có | không |
| db/migrations/0003_kho_vet_ben.sql | 89 | có | không |
| db/migrations/0004_phieu_chenh_lech.sql | 115 | có | không |
| db/migrations/0005_audit_va_tenant.sql | 33 | có | không |
| db/migrations/0006_so_nap_du_lieu.sql | 39 | có | không |
| db/migrations/0007_tai_lieu_phien_ban.sql | 18 | có | không |
| db/migrations/0008_vector_tai_lieu.sql | 21 | có | không |
| db/migrations/0009_kho_bao_cao_ngay.sql | 159 | có | không |
| db/migrations/0010_tenant_khong_rong.sql | 26 | có | không |
| db/migrations/0011_ghi_chu_suy_luan.sql | 7 | có | không |
| db/migrations.go | 9 | có | không |
| execution/commands/command.go | 209 | có | không |
| execution/commands/pgticket.go | 369 | có | không |
| execution/commands/pipeline.go | 1205 | có (2 lần Read: 1–620, 620–1205) | không |
| execution/commands/tools.go | 182 | có | không |
| execution/commands/trace.go | 79 | có | không |
| execution/reports/decide.go | 400 | có | không |
| execution/reports/doc.go | 48 | có | không |
| execution/reports/engine.go | 612 | có | không |
| execution/reports/memory.go | 246 | có | không |
| execution/reports/normalize.go | 61 | có | không |
| execution/reports/pg.go | 475 | có | không |
| execution/reports/store.go | 169 | có | không |
| execution/reports/tr12.go | 83 | có | không |
| execution/reports/tr3.go | 214 | có | không |
| execution/reports/types.go | 395 | có | không |
| platform/pgstore/env.go | 20 | có | không |
| platform/pgstore/knowledge_sql.go | 180 | có | không |
| platform/pgstore/load.go | 216 | có | không |
| platform/pgstore/migrate.go | 126 | có | không |
| platform/pgstore/pgerr.go | 61 | có | không |
| platform/pgstore/pgstore.go | 278 | có | không |
| platform/pgstore/ready.go | 134 | có | không |
| platform/pgstore/tenanttx.go | 36 | có | không |
| platform/pgstore/vector.go | 136 | có | không |
| platform/pgstore/vet.go | 308 | có | không |
| (thêm) architecture_test.go | 242 | có | không (không đổi ở w-prov — chưa so, xem §7) |
| (thêm) danh_tinh_test.go | 285 | có | — |
| (thêm) ten_hang_test.go | 153 | có | — |

**44/44 tệp danh sách, 8.990 dòng + 3 cổng (680 dòng), đọc từ dòng đầu đến dòng cuối.** Riêng 2 tệp có phần w-prov (app.go, server.go) tôi đọc trọn bản main rồi đọc trọn `git diff HEAD` — không đọc lại toàn tệp w-prov (diff là toàn bộ khác biệt, 2 tệp, các hunk đều đã thấy).

---

## 2. Sổ cái từng tệp

### 2.1 cmd/eais (cửa vào)

- **main.go** — Điều phối lệnh con: `migrate · ingest · serve · trace · trace diff · quarantine · gaps · help`. `run`→`runCtx` (main.go:50-82). `openStore` (main.go:91-108) = `pgstore.Open` + `Ready`, thiếu DSN/Ready đỏ thì không chạy. `cmdServe` (main.go:170): **chỉ `-dev`** (main.go:182-185), địa chỉ nghe phải loopback kiểm 2 lần: chuỗi (`checkListenAddr`) rồi địa chỉ thực gắn (`listenLoopback` main.go:266-276). `serveDev` (main.go:208-262): Ready → `cfg.Answer=true` → `newApp` → `newServer(...hostGuard=true)` → listen → **`a.embed` trước khi báo địa chỉ** (main.go:229-236) → in dòng "đang nghe http://…" (giao diện với script `chay-thu.sh`, main.go:240-242) → Serve; `http.Server` có ReadHeaderTimeout 5s, ReadTimeout 30s, IdleTimeout 60s, **không WriteTimeout** (main.go:243-244) → tắt gọn 15s → log tổng kết 5 bộ đếm. Ai gọi: `os.Exit(run(...))` main.go:48 [ĐỌC]. Mã thoát: 0/1/2 (main.go:13).
- **server.go** — Lớp HTTP. `handler()` (server.go:79-93) dựng mux; `logged(guardHost(mux))`. `authed` (server.go:150-165): token Bearer → map `principals` (tra bằng map thường, không so hằng-thời-gian — token dev công khai nên không đáng, xem §6); thiếu/sai/lạ cùng 401 + `WWW-Authenticate`; tăng `cnt.Unauthenticated`. `ask` (server.go:217-264): `loadedVersion` (1 truy vấn PG đầu lượt) → `decodeAsk` nghiêm (Content-Type, 64KiB, DisallowUnknownFields, không dữ liệu thừa) → `handle` (bắt panic) → `NewRecord` → `persist` (SaveDecision rồi SaveUsage, thử lại tối đa 3 lần cho lỗi hạ tầng tạm thời server.go:329-342) → **đóng mặc định: lưu vết hỏng thì KHÔNG giao câu trả lời** (server.go:251-261). `failTurn` (server.go:279-301) mọi lượt lỗi cũng có vết. `command` (server.go:390-426) — KHÁC ask: mất vết thì kết quả lệnh KHÔNG đổi, chỉ bỏ `trace_id` (server.go:419-423). `ingest` (server.go:494-531): `fullAccess` + thân rỗng/`{}` + `TryLock` → `app.ingest` với ctx không huỷ theo client. `traceGet` (server.go:551-584). Bẫy: `publicMessage/publicFault` (server.go:185-200) chỉ để lộ lớp lỗi, không thành phần nội bộ.
- **app.go** — `newApp` (app.go:114-191) lắp: `tenant.Load` → `validTenantID` → `LoadSources` (thiếu `sources.yaml` + pack có chỉ số ⇒ lỗi; thiếu mà không có chỉ số ⇒ `docsOnly`) → lớp viết lại (cần `EAIS_REWRITE_PROVIDER` **và** pack có `knowledge_fallback`) → model sinh câu S8 (cần pack `answer_model` **và** `EAIS_ANSWER_PROVIDER`, lệch một vế ⇒ chỉ cảnh báo) → truy hồi lai (cần pack `hybrid_retrieval` **và** `EAIS_EMBED_PROVIDER`) → `parseClock` → `loadCommands` → `dataVersion(thư mục)` kiểm thư mục dữ liệu → nếu kho có sổ nạp thì phiên bản nền lấy từ PG, **không** từ thư mục (app.go:182-188) → `setAsk`. `ingest` (app.go:452-527) chu trình: băm thư mục trước → ingestion → LoadDirectory → LoadMarkdown → `afterRead` (hook test) → băm sau, khác ⇒ lỗi (app.go:479-485) → `SaveQuarantine` TRƯỚC → `loadInto` (Load + sổ nạp cùng giao dịch) → báo bản bị giữ → `embed` → `setAsk(before)`. `loadedVersion` (app.go:315-328): đọc PG mỗi lượt. `answerFallback` (app.go:589-642): **mọi lỗi/hạn/bí mật/nháp sai khuôn ⇒ trích nguyên văn** chứ không hỏng lượt. `meteredModel/usageAcc` đếm lời gọi theo lượt trong ctx. Ai gọi: `newApp` ← `cmdIngest` main.go:144, `serveDev` main.go:215; `loadedVersion` ← server.go:227, :397, app.go:185 (grep).
- **auth.go** — `loadWorld/devPrincipals`: token = `dev-<tenant>-<principal>` suy từ world.yaml (auth.go:59); trùng token ⇒ lỗi (auth.go:60-62). `bearerToken` (auth.go:74-84). `fullAccess` (auth.go:104-125): vai có `Scope=="all"` **và** nắm đủ MỌI capability của hợp mọi vai trong policy (so bằng `len(have)==len(all)`, auth.go:120). `checkListenAddr`, `loopbackHost` (chống DNS rebinding).
- **cli_trace.go** — `traceOpen` (cli_trace.go:19-37): CLI không có principal, tenant do người vận hành đưa bằng `-tenant`, RLS vẫn bó. `cmdTrace`, `cmdTraceDiff` (từ chối so lượt lệnh: `isCommandRecord` = có bước `C…` cli_trace.go:103-105), `cmdQuarantine`, `quarantineReport`.
- **cli_gaps.go** — `eais gaps`: 1 giao dịch đọc trực tiếp `decision_records` bằng SQL thô (cli_gaps.go:64-80); "bản bị giữ" nhận ra bằng khớp chuỗi `" giữ lại: "` trong `steps` stage S7 (cli_gaps.go:21) — ghép với chuỗi do `core/pipeline` viết (có nhãn `shortcut` ở dòng 19-20). Quét toàn bộ lượt của tenant, không lọc ngày (shortcut dòng 55).
- **version.go** — `pickCodeVersion` ưu tiên: ldflags → vcs.revision(+dirty) → module version → băm sha256 của chính binary (`bin-sha256:`); không bao giờ trả `(devel)`/rỗng (version.go:31-59). `sync.OnceValue` tính 1 lần. **Ý nghĩa vận hành:** mã lần nạp (`loadIDOf`) chứa `buildRevision()` ⇒ đổi binary = mã lần nạp mới (app.go:424-427).

### 2.2 execution/commands (C0–C7, tất định, 0 model)

- **command.go** — Kiểu: `Request` đúng 4 trường (`command_id, subject_key, metric, day`, command.go:73-78), `Result`, `Status{DONE,UNKNOWN,FAILED}`, bảng `reasons` (command.go:165-191) = nguồn sự thật duy nhất cho status/fault/retry/detail. `Result.MarshalJSON` chỉ in **lớp** fault (command.go:138-143). `HTTPStatus` suy từ nhãn fault (command.go:122-127). Một lệnh duy nhất: `open_discrepancy_ticket` (command.go:23).
- **tools.go** — `LoadTools` nạp `tools.yaml` **chặt** (KnownFields, tools.go:173-174), 3 luật nạp (capability bắt buộc; vai có capability tool mà thiếu `metrics.read` ⇒ lỗi; chỉ số phải là chỉ số dẫn xuất) + tên phải ∈ `installedCommands` (tools.go:43). Thiếu `tools.yaml` ⇒ tập rỗng, không lỗi (tools.go:88-90) → app chỉ cảnh báo (app.go:252-254).
- **pipeline.go** — 9 bước cố định `C0 accept, C1 tenant, C2 understand(skipped), C3 params, C4 permission, C4b ledger, C5 rules, C6 write, C7 verify` (pipeline.go:56-59). `Run` (pipeline.go:283) bọc `recover` → `INTERNAL_ERROR` (FAILED nếu chưa gọi đơn vị ghi, UNKNOWN nếu đã gọi/đang phát lại, pipeline.go:316-333). C4 (pipeline.go:553-599) 3 lớp đóng mặc định: `Policy.Allows`, `Holding(Holding(pr,cap),metrics.read)` (cùng MỘT vai thoả cả hai), `InScope(lineage)`; "không tồn tại / ngoài phạm vi / khoá lạ" cùng một thông báo, lý do thật chỉ ở `audit.reason_detail`. C4b tra sổ lệnh theo `(caller, command_id)`: cùng vân tay ⇒ phát lại; khác ⇒ `IDEMPOTENCY_KEY_REUSED`. C5 (pipeline.go:656-772): kiểm loại thực thể SAU quyền → `Catalog.Derive` → R3 (xung đột ngang quyền thắng thiếu vế) → R4 (`cmp<=0` ⇒ NO_DISCREPANCY) → R5 (phiếu OPEN cùng khoá ⇒ tra lại sổ lệnh trước khi kết luận trùng). C6 gọi `Store.WriteTicket` **đúng một lần**, phân loại lỗi 3 loại; va chạm khoá duy nhất ⇒ `reclassify` đọc lại (pipeline.go:859-902). C7 `conclude` luôn chạy: đọc lại bằng giao dịch MỚI và so **từng trường** với bản chụp ý định (`verifyFresh/diffTicket`), lệch ⇒ `VERIFY_MISMATCH` + audit `VERIFY_FAILED`. Bẫy: `writeAudit` dùng `WithoutCancel` + hạn 5s (pipeline.go:1142-1145) để client ngắt không xoá dấu kiểm toán.
- **pgticket.go** — Kho PG của phiếu: `WriteTicket` = 1 giao dịch `BeginTenantTx` → INSERT phiếu → INSERT sổ lệnh → INSERT audit EXECUTED → COMMIT (pgticket.go:162-181). Phân loại lỗi `ErrBeforeCommit / ErrUniqueViolation / ErrCommitUnknown` theo bảng đo U1; `notSentYet = SafeToRetry && !ErrConnClosed` (pgticket.go:367-369) — "conn closed" luôn là *không biết*. `WriteAudit` từ chối EXECUTED riêng (pgticket.go:288-290). `sqlReadExecuted` không đọc `reason_detail` (vai app không có quyền đọc cột đó, pgticket.go:84-87). Ai dùng: `commandStoreOf` (app.go:279-287) bọc `*pgstore.Store` (thoả `TxBeginner`) bằng `NewPGStore`.
- **trace.go** — `NewRecord` dựng `traces.Record` 9 bước từ `Outcome` thô; gói commands **không import traces trừ tệp này**. Gọi duy nhất: server.go:417.

### 2.3 execution/reports (2.703 dòng, **không nối vào binary**)

Gói kho "bản ghi báo cáo ngày" (Phase 0a/M2): khử trùng 3 mức TR1/TR2/TR3, quyết định của người, thu hồi/sửa. **Không có importer nào ngoài chính nó** (grep §0). `doc.go:39-40` tự khai "Nối POST /v1/ingest, phép chiếu sang bảng facts, bước vết L1.* … chưa làm". Ready không kiểm 4 bảng của nó (§5). Chỉ có test và migration 0009 giữ nó sống.

- **doc.go** — Tài liệu gói + 3 bất biến theo SỰ KIỆN của `settle` (tr3.go). Hai kho (Memory, PG) một engine. Khai những gì CỐ Ý không làm (doc.go:42-47): đọc chữ, quyền người gửi/người quyết, DISMISS/REPROCESS, phục hồi đầy đủ, báo cáo xuất.
- **types.go** — Danh sách ĐÓNG mã lý do `reasonOutcome` (types.go:73-94; 20 mã → 4 kết cục), `Disposition` 6 trạng thái, `Decision` 7, `Item` (**không có trường tenant**: tenant chỉ từ ctx), `Record`, `DeliveryEntry`, `HistoryEntry`. `Item.validate` (types.go:348-390): ACCEPTED phải đủ thực thể/ngày/lượng/đơn vị (BB6); kết cục đề xuất chỉ {ACCEPTED,HELD,QUARANTINED}; `possible_duplicate` do TR3 sở hữu, luật đọc không được đề xuất.
- **normalize.go** — `NormalizeText` (NFC + gộp khoảng trắng, KHÔNG bỏ dấu/hoa thường). `fingerprintOf` TR2 hai miền "tr2a"/"tr2b", **không** chứa unit_key (normalize.go:45-51). `hexSum` mã hoá độ dài đứng trước (chống nhập nhằng `("ab","c")` vs `("a","bc")`).
- **store.go** — Giao diện `Store` công khai (Deliver, DeliverBatch, Decide, Retract, Amend, Record(s), Ledger, History, Receipt, Totals), `Options{Window=60'}`, `Command`, `Receipt.Conserved` (kiểm BB1: số vào = số dòng sổ = tổng kết cục). Lỗi có tên + `StaleDecisionError`.
- **engine.go** — Lõi: `txn` (giao diện kho tối thiểu), `opctx` gom thay đổi, `flush` ghi một lượt cuối. Khoá tuần tự hoá bằng **khoá tư vấn theo (tenant, thực thể, ngày)** và theo (tenant, unit_key), luôn lấy theo thứ tự khoá TĂNG DẦN; vi phạm thứ tự ⇒ `relockError` ⇒ bỏ giao dịch chạy lại với khoá lấy sẵn (engine.go:171-201, 598-612; `maxAttempts=8`). `deliver` (engine.go:409-445): sanitize → validate → khoá ô → TR1/TR2 → bản ghi mới → `settle` → dòng sổ.
- **tr12.go** — TR1 (cùng khoá cùng nội dung ⇒ DUPLICATE), TR2 (cùng vân tay ⇒ DUPLICATE), cùng khoá khác nội dung ⇒ `id_conflict` + khoá có hậu tố băm `~<8 hex>` kéo dài 8/16/32/64 (tr12.go:56-83).
- **tr3.go** — `settle` chạy tới điểm bất động trên các ô đã chạm, 3 điều (hai bản liền kề cách ≤W chưa xét cặp ⇒ bản sau không ACCEPTED; HELD possible_duplicate luôn trỏ bản đứng ngay trước; bản REJECTED bởi MARK_DUPLICATE mà bản được giữ thôi được tính ⇒ quay lại HELD). Chỉ SIẾT, tối đa 64 vòng (tr3.go:25-55).
- **decide.go** — `Decide/Retract/Amend`. Bảng `decisionAllowed` theo §6.2 (decide.go:61-80). Lệnh bị từ chối vẫn ghi 1 dòng audit `DECISION_REFUSED`, bản ghi không đổi (decide.go:46-57). `KEEP_BOTH/MARK_DUPLICATE` bắt buộc mang `SeenDuplicateOf` khớp hiện tại (màn hình cũ ⇒ `StaleDecisionError`). **Không kiểm capability/phạm vi người quyết** (doc.go:36 tự khai là việc "bước 6").
- **memory.go** — Kho bộ nhớ cho test: khoá toàn kho `sync.Mutex`; `memTx` cài `txn`. Chỉ test import.
- **pg.go** — Kho PG: cài `txn` trên `pgx.Tx` do `BeginTenantTx` (khai lại `TxBeginner` tại chỗ). Mỗi thao tác 1 giao dịch (`run`), lỗi PG phân loại như pgstore (`classifyPG` pg.go:77-104 — bản **sao** của `classifyPGError`, không dùng chung). `sqlUpdateRecord ... WHERE unit_key = $1` (pg.go:58-62) khớp quyền UPDATE theo cột của 0009 (không đụng tenant_id/unit_key). `sqlInsertHistory` tính `seq` trong câu lệnh (pg.go:68-69), an toàn nhờ khoá tư vấn.

### 2.4 platform/pgstore

- **pgstore.go** — `Store{pool, know(cache chỉ mục tri thức), Semantic}`. `Open` (pgstore.go:44-64): ping + **từ chối vai superuser/BYPASSRLS** (kiểm 1 lần lúc mở). `inTenant`: `pgx.BeginFunc` + `set_config('eais.tenant_id', $1, true)` rồi `classifyPGError`. `Facts/Entities`: SELECT **không lọc tenant tường minh** — chỉ dựa RLS (khác `Load` có lọc kép). `knowledgeIndex` (pgstore.go:200-254): chỉ mục tri thức dựng 1 lần/nạp, dấu = tập `xmin` của `documents` (+ vector) + số dòng; mỗi lượt đọc dấu (1 truy vấn). Cache theo tenant, không giới hạn (shortcut dòng 198-199).
- **ready.go** — `Ready` (ready.go:61-134) xem §5. `Ping` rẻ cho `/healthz`.
- **migrate.go** — `Migrate`: khoá tư vấn mức phiên `0x454149534d494752` ("EAISMIGR"); `schema_migrations(version, applied_at, checksum)`; **dừng cả đợt, không áp gì** khi: tệp đã áp mà nội dung đổi, hoặc tệp chưa áp theo tên nhưng DB đã áp dưới tên khác (cùng checksum hoặc cùng phần slug sau số) (migrate.go:85-100). Mỗi tệp một giao dịch (migrate.go:106-117). Checksum bỏ `\r\n`→`\n` (migrate.go:123-126).
- **load.go** — `Load/LoadWithVersion/LoadDocuments` → `load` (load.go:116-165): `pg_advisory_xact_lock(FNV64a("eais.load:"+tenant))` → (nếu có bản bị giữ) đọc `documents` cũ & `rag.KeepPublished` → `DELETE ... WHERE tenant_id=$1` các bảng (lọc kép ngoài RLS) → nạp lại theo lô 5.000 `unnest` → `INSERT load_records` **câu cuối cùng** của giao dịch. `LatestLoad` đọc dòng mới nhất; chưa có ⇒ lỗi bọc `ErrNotFound`.
- **vet.go** — Kho vết: `SaveDecision/SaveQuarantine/SaveUsage` ghi-lại-y-nguyên không nhân đôi (`ON CONFLICT DO NOTHING` + so `content_sha256`), khác nội dung ⇒ `FaultData` không ghi đè. `stable()`: mã tra cứu bị `Sanitize` đổi thì từ chối. Không có hàm sửa/xoá (vai app không có quyền).
- **vector.go** — `EmbedKnowledge`: nhúng NGOÀI giao dịch (lời gọi mạng), ghi từng phần 200 chữ, rồi xoá vector thừa dưới khoá nạp của tenant (vector.go:72-90). `PruneVectorSpaces` (xoá không-gian-cũ) — **không ai gọi ngoài test** (grep §6).
- **tenanttx.go** — `BeginTenantTx`: trả `pgx.Tx` thô để kho phiếu/báo cáo tự phân loại lỗi COMMIT (pgstore **không** gắn nhãn lỗi COMMIT ở đây). Gọi bởi: pgticket.go:116/:166/:291, reports/pg.go:113/:140, cli_gaps.go:57.
- **pgerr.go** — `classifyPGError`: lớp SQLSTATE 08/40/53/57/58 + `transientCodes` ⇒ hạ tầng (thử lại); 22/23 ⇒ `FaultData` (409); còn lại (kể cả 42501) ⇒ `FaultCode` (500). `SQLState` để lớp HTTP chỉ công bố MÃ.
- **env.go** — DSN: `EAIS_PG_ADMIN_DSN`, `EAIS_PG_DSN`; biến `EAIS_` đã đặt (kể cả rỗng) thắng biến tiền tố cũ `EACL_PG_`.
- **knowledge_sql.go** — Nguồn tri thức "postgres" (đọc DB có sẵn, READ ONLY, giao thức mở rộng 1 lệnh, từ chối superuser, statement_timeout 60s). **Không nối vào binary** (§6).

### 2.5 db

- **migrations.go** — `//go:embed migrations/*.sql`. Dùng bởi `pgstore.Migrate` (migrate.go:57) và test.
- **0001–0011** — xem §4 (bảng riêng).

---

## 3. Luồng của package

### 3.1 Khởi động `eais serve -dev` (cmd/eais/main.go)
`cmdServe` (main.go:170) → cờ `-dev` bắt buộc (:182) → `checkListenAddr` (:186) → `loadWorld`+`devPrincipals` (:197-200) → `serveDev` (:208): `openStore`(`pgstore.Open`+`Ready`) → `newApp` (§2.1) → `listenLoopback` → **`a.embed`** (mạng: gọi dịch vụ nhúng, **trước khi nghe**) → log `CHẾ ĐỘ DEV` → `Serve`.
Chỗ gọi mạng/model: (a) `models.NewRewriter/NewAnswerer/NewEmbedder/NewReranker` dựng lúc `newApp`/`enableHybrid` — chỉ dựng, không gửi; (b) `embed` gửi chữ đoạn tài liệu ra dịch vụ nhúng; (c) mỗi lượt: viết lại câu hỏi (nếu bật), S8 sinh câu (nếu bật), nhúng câu hỏi + xếp lại (nếu hybrid bật) — nằm trong `core/pipeline`/`intelligence/*`, ngoài phạm vi B3.

### 3.2 Một lượt hỏi `POST /v1/ask`
`logged→guardHost(loopbackHost)→authed(token→principal)→ask`:
1. `deadline(w, 2*askTimeout)` server.go:218; ctx hạn `askTimeout` server.go:219.
2. `app.loadedVersion` → `LatestLoad` (PG) server.go:227 / app.go:315.
3. `decodeAsk` (server.go:348): thân sai ⇒ `failTurn(... atAccept=true)` có vết S0.
4. `s.handle` → `askFor(dv).Handle(ctx, pr, req)` (server.go:274) — **toàn bộ logic S0–S10 nằm ngoài B3** (`core/pipeline`).
5. `out.Decision.CodeVersion = buildRevision()` (server.go:248) → `traces.NewRecord` → `persist`: `SaveDecision` rồi `SaveUsage`, retry 3 lần (50/100ms) chỉ cho lỗi hạ tầng tạm thời.
6. Lưu vết hỏng ⇒ trả lỗi, **không giao câu trả lời** (server.go:251-261). Xong: header `X-Trace-Id`.
Tất định: mọi thứ ở lớp HTTP và `persist`. Model/mạng: chỉ bên trong `Handle` (meteredModel/rewriter).

### 3.3 Một lượt lệnh `POST /v1/commands/<tool>`
`authed → command(p)` (server.go:390): `loadedVersion` (lỗi ⇒ vẫn chạy, vết khai "không biết") → `decodeCommand` (trần 8KiB) → lỗi ⇒ `p.Malformed(bad…)` (dừng ở C0, có vết) / ok ⇒ `p.Run(ctx, pr, req)` → C0…C7 (§2.2) → `commands.NewRecord` → `persistTrace` → trả `Result` (JSON). **Hoàn toàn tất định, 0 model.** Chỉ có route khi kho là PG (`commandStoreOf` ≠ nil) VÀ pack có `tools.yaml`.

### 3.4 Nạp dữ liệu `eais ingest` / `POST /v1/ingest`
`app.ingest` (app.go:452): băm thư mục → `ingestion.Ingest` (đọc nguồn, cách ly) → `LoadDirectory` → `rag.LoadMarkdown` → băm lại (đổi ⇒ lỗi) → `SaveQuarantine` (idempotent theo mã lần nạp) → `Store.LoadWithVersion` (một giao dịch: xoá tenant + nạp lại + 1 dòng `load_records`) → `embed` (mạng) → `setAsk`. Tất định trừ bước `embed`.

### 3.5 Migration & Ready
`eais migrate` (admin DSN) → `Migrate` (khoá tư vấn, đối chiếu checksum, áp từng tệp 1 giao dịch). Mọi lệnh khác → `openStore` → `Ready` (§5).

### 3.6 Đường HTTP — mọi route, ai được gọi (tra từ `server.handler()` server.go:79-93 + [w-prov])

| route | xác thực | ai được gọi | ghi chú |
|---|---|---|---|
| `GET /healthz` | **không** | bất kỳ ai tới được cổng với Host loopback | `Ping` PG, 200/503; thành công không log |
| `POST /v1/ask` | Bearer token | mọi principal có token; quyền dữ liệu do pipeline quyết | luôn có vết; 64KiB |
| `POST /v1/evidence` **[w-prov]** | Bearer token | mọi principal có token; ACL tài liệu do `Ask.Evidence` quyết (vai không có capability ⇒ 0 đoạn, tenant khác ⇒ 403) | **không lưu vết**, không `X-Trace-Id`, log 1 dòng (`evidenceLog`); 404 nếu pack không khai `knowledge_fallback`; dùng `dataVersionNow()` (bộ nhớ) chứ không `loadedVersion` |
| `POST /v1/ingest` | Bearer token | principal **cùng tenant với tiến trình VÀ `fullAccess`** (server.go:488-490); còn lại 403 + đếm `IngestDenied` | thân rỗng/`{}`; `TryLock` ⇒ 409 nếu đang nạp |
| `GET /v1/trace/{id}` | Bearer token | chính người đã hỏi lượt đó, hoặc `fullAccess`; người khác/tenant khác ⇒ 404 | `?format=table` |
| `POST /v1/commands/<tool>` | Bearer token | mọi principal có token; quyền ở C4 (capability + metrics.read cùng vai + phạm vi thực thể) | chỉ đăng ký khi có kho phiếu; tên lạ ⇒ 404, sai method ⇒ 405 (trước auth, không vết) |

Trước tất cả: `guardHost` (Host phải loopback, `HostRejected`, server.go:132-145). Không có CORS, không có WriteTimeout chung.
**Không có cơ chế xác thực cho môi trường thật** — `serve` từ chối chạy nếu thiếu `-dev` (main.go:182-185). Token dev = chuỗi suy từ world.yaml, "công khai" (auth.go:41-43).
CLI (không qua HTTP, không principal): `migrate` (admin DSN), `ingest`, `trace`, `trace diff`, `quarantine`, `gaps` (app DSN + `-tenant` do người chạy chọn; RLS bó theo tenant).

---

## 4. Migration 0001–0011 — bảng nào, RLS, quyền (trạng thái cuối cùng sau cả 11 tệp)

Hằng chung: chính sách `tenant_isolation` `USING` và `WITH CHECK` đều `tenant_id = current_setting('eais.tenant_id', true)` (GUC chưa đặt ⇒ NULL ⇒ 0 dòng); `ENABLE` + `FORCE ROW LEVEL SECURITY`. Vai ứng dụng `eais_app` (tạo `NOSUPERUSER NOBYPASSRLS` ở 0002 nếu chưa có).

| tệp | tạo/đổi gì | RLS | quyền `eais_app` cuối cùng | ghi chú |
|---|---|---|---|---|
| 0001 | `entities, entity_aliases, facts, documents` (tạo vai cũ `eacl_app`) | bật+FORCE, GUC `eacl.tenant_id` (tên cũ) | S/I/D cho `eacl_app` | không `IF NOT EXISTS`; `documents` PK (tenant,id) |
| 0002 | đổi chính sách sang GUC `eais.tenant_id`; tạo `eais_app`; `REVOKE ALL` khỏi `eacl_app` | `ALTER POLICY` | **S/I/D** trên 4 bảng của 0001 | vai cũ mất quyền; GUC cũ không mở dòng nào |
| 0003 | `decision_records`, `quarantine_records`, `usage_records` | bật+FORCE; `DROP POLICY IF EXISTS` rồi tạo | **S/I** (REVOKE PUBLIC, REVOKE eais_app, rồi GRANT) — **chỉ-thêm bằng quyền** | CHECK: trace_id/load_id/reason không rỗng, JSON đúng kiểu, `content_sha256 ~ ^[0-9a-f]{64}$`, số token ≥0; `usage_records` FK → `decision_records` |
| 0004 | `discrepancy_tickets`, `commands`, `audit_log` | như 0003 | **S/I** — chỉ-thêm bằng quyền (không UPDATE/DELETE/TRUNCATE) | **chỉ mục duy nhất TỪNG PHẦN** `(tenant,subject_key,metric,day) WHERE status='OPEN'` (tầng nghiệp vụ); PK `(tenant,caller_id,command_id)` của `commands` (tầng lệnh); CHECK `status='OPEN'`, `outcome IN (4 giá trị)`, `EXECUTED ⇒ ticket_id<>''`; sổ lệnh FK thường → phiếu; **không FK** tới entities/facts/documents (vì Load xoá-nạp lại) |
| 0005 | thu `SELECT` mức bảng của `audit_log` rồi cấp **SELECT theo 18 cột trừ `reason_detail`**; CHECK `tenant_id<>''` cho 3 bảng của 0004 | — | `audit_log`: **INSERT bảng + SELECT theo cột, KHÔNG đọc `reason_detail`** | quyền-theo-cột duy nhất kiểu "chỉ ghi"; cột thêm sau KHÔNG tự đọc được. Cảnh báo ở 0004:21-23: chạy lại RIÊNG 0004 mở lại quyền đọc cột đó |
| 0006 | `load_records` (sổ nạp, `id bigint GENERATED ALWAYS AS IDENTITY`) | như 0003 | **S/I** chỉ-thêm | CHECK `(data_version='')=(load_id='')` và dạng 64 hex; tenant rỗng bị chặn |
| 0007 | `documents` thêm cột `version,status,effective_from/to,scope,hold`; PK đổi thành `(tenant,id,version)` | giữ nguyên | giữ nguyên (S/I/D) | CHECK ngày `YYYY-MM-DD`; mặc định = tài liệu không phiên bản |
| 0008 | `document_vectors` (`vec real[]`, PK `(tenant,space,text_hash)`) | bật+FORCE | **S/I/D** — chỉ có `GRANT`, **không** `REVOKE ... PUBLIC/eais_app` trước (khác mẫu 0003/0004/0006/0009) | CHECK `space<>''`, hash 64 hex, `cardinality(vec)>0`; không cần extension |
| 0009 | `report_records, report_versions, report_history, delivery_ledger` | bật+FORCE | `report_versions/history/delivery_ledger`: **S/I chỉ-thêm**; `report_records`: S/I **+ UPDATE theo 30 cột** (trừ `tenant_id, unit_key`) — **không phải chỉ-thêm** | CHECK nhiều tầng (mã lý do thuộc danh sách đóng đúng kết cục, HELD/QUARANTINED có detail+recipient, ACCEPTED đủ trường, DUPLICATE chỉ ở sổ lần giao…); FK `versions/history/ledger → report_records`. **Gói `reports` không được import ⇒ 4 bảng này hiện không ai dùng** |
| 0010 | CHECK `tenant_id<>''` bù cho 8 bảng còn nợ (`entities, entity_aliases, facts, documents, decision_records, quarantine_records, usage_records, document_vectors`) | — | — | `ADD CONSTRAINT` trong 1 giao dịch với khoá ACCESS EXCLUSIVE; dữ liệu bẩn ⇒ cả tệp hoàn tác. Ready KHÔNG đòi 0010 (chính tệp tự ghi, 0010:9-10) |
| 0011 | `facts.note text NULL` | phủ bởi chính sách/quyền mức bảng có sẵn | — | NULL = số đọc thẳng từ nguồn; Ready kiểm cột này |

**Cái gì "chỉ-thêm bằng quyền" (S/I, không UPDATE/DELETE):** `decision_records, quarantine_records, usage_records, discrepancy_tickets, commands, audit_log, load_records, report_versions, report_history, delivery_ledger` (10 bảng). **Có DELETE** (vì Load / dọn vector): `entities, entity_aliases, facts, documents, document_vectors`. **Có UPDATE theo cột:** `report_records`. Tính "ghi một lần" của các bảng vết là do quyền, không do thói quen — nhưng quyền đó chỉ đúng khi `eais_app` còn là vai ứng dụng; vai quản trị dọn theo thời hạn lưu (chưa có chính sách lưu giữ — vet.go:23 tự nhận).

Số cuối: **16 bảng nghiệp vụ** (đếm `CREATE TABLE`), + `schema_migrations` do `Migrate` tạo bằng Go (migrate.go:40).

---

## 5. `pgstore.Ready` kiểm gì — đối chiếu từng tên với 16 bảng của migration

`readyNeeds` (ready.go:19-38) có **11 bảng**: `entities, entity_aliases, facts, documents` (S/I/D) · `decision_records, quarantine_records, usage_records` (S/I) · `discrepancy_tickets, commands` (S/I) · `audit_log` (INSERT; SELECT 18 cột; **cấm** đọc `reason_detail`) · `load_records` (S/I).
Với mỗi bảng: tồn tại (`to_regclass`), từng quyền (`has_table_privilege`), RLS bật + FORCE, ≥1 chính sách `PERMISSIVE/ALL` có chuỗi `eais.tenant_id` trong `qual`, không có chính sách PERMISSIVE nào thiếu chuỗi đó ở `qual` hoặc `with_check` (ready.go:84-106), quyền cột. Thêm `readyColumns`: `documents.version` (0007), `facts.note` (0011).

| bảng (từ migration) | trong `readyNeeds`? |
|---|---|
| entities, entity_aliases, facts, documents (0001) | có |
| decision_records, quarantine_records, usage_records (0003) | có |
| discrepancy_tickets, commands, audit_log (0004) | có |
| load_records (0006) | có |
| **document_vectors (0008)** | **THIẾU** |
| **report_records, report_versions, report_history, delivery_ledger (0009)** | **THIẾU (4 bảng)** |

Hệ quả [SUY RA từ ready.go + app.go:161-171]: nếu `eais_app` mất quyền / bảng `document_vectors` thiếu RLS, Ready vẫn xanh; lỗi chỉ lộ ở `EmbedKnowledge`/lượt hỏi hybrid. Với 4 bảng reports: hiện vô hại vì không ai dùng, nhưng sẽ thành bẫy ngay khi nối gói.
Cũng không kiểm: migration 0010 (chính tệp tự khai), vai không phải superuser/BYPASSRLS sau lúc `Open` (chỉ `Open` kiểm, ready.go không kiểm lại), và `strpos(qual,'eais.tenant_id')` là khớp **chuỗi** chứ không phân tích biểu thức (ready.go:88-91) — chính sách kiểu `USING (true OR current_setting('eais.tenant_id',true)=tenant_id)` sẽ qua [SUY RA, chưa thử].

---

## 6. Cổng chứng minh — tên test theo bất biến (CHỈ LƯỚT tên + comment, không đọc trọn thân test)

### cmd/eais (123 test, 23 tệp; +9 test mới ở w-prov)
- **Xác thực / ranh giới tenant / quyền đọc vết:** `TestServer` (subtest `khong-xac-thuc`, `co-lap-tenant`, `quyen-doc-vet`, `host-la`), `TestChanXacThucKhongChamKho`, `TestLenhHTTPChuaXacThuc`, `TestLenhHTTPTenantKhac`, `TestBearerToken`, `TestFullAccessTheoPolicy`, `TestDevPrincipalsTuWorld`, `TestCheckListenAddr`, `TestLoopbackHost`, `TestListenLoopback`.
- **Đóng mặc định / vết:** `TestLuuVetThatBaiDongMacDinh`, `TestLuotLoiKhongLuuDuocVet`, `TestLuuVetThuLaiThanhCong`, `TestLuuVetLoiKhongThuLai`, `TestPanicVanCoVet`, `TestVetKhongMatKhiClientNgat`, `TestLoiHaTangGiuaLuotCoVet`, `TestLenhHTTPMatVetKhongDoiKetQua`, `TestLenhPersistTraceKhiClientHuy`, `TestVetBenQuaKhoiDongLai`.
- **Không lộ nội bộ / bí mật:** `TestLoiDuLieuPGKhongDoChoClient`, `TestLoiPGQuaHTTPThuLaiDungLoai`, `TestLogThanSaiKhongGhiChuCuaBenGoi`, `TestServerVetKhongLoBiMat*` (3), `TestLenhHTTPKetCucHaTang`.
- **Phiên bản dữ liệu (R2-01):** `TestDataVersion*` (11), `TestLoadIDOf`, `TestDataVersion`, `TestPickCodeVersion`, `TestBuildRevisionThat`, `TestBuildVersionLaBienLienKet`, `TestSelfSHA256`, `TestPhienBanMaKhongBiLamSachChe`.
- **Nạp / cách ly / bản bị giữ:** `TestIngestBaoBanBiGiu`, `TestNapLaiKhongHaBanDaCongBo`, `TestNapThieuTepNguonKhongXoaDuLieuCu`, `TestNapLaiQuaHTTPLogSoBanBiGiu`, `TestCLIIngestInSoBanBiGiu`, `TestPackChiTaiLieu*` (4), `TestCLITrenPG`, `TestLoHongKho`, `TestTraceDiffLuotLenhTuChoiRoRang`.
- **Cổng "không có đường gọi model trả tiền" (cổng kiến trúc ở cmd):** `TestKhongCoDuongGoiModelThat` (unit_test.go:209, AST: 4 hàm dựng chỉ được gọi dạng `models.New<Vai>(models.ServiceFromEnv("<VAI>"))`), `TestKhongCoDuongGoiModelThatCauChat`.
- **Model theo pack / hybrid / viết lại:** `TestSinhCauModel*` (9), `TestTruyHoiLai*` (6), `TestVietLai*` (2), `TestDuPhongS4TheoPack`, `TestRAGTronUngDung`.
- **Lệnh (HTTP):** `TestLenhHTTP*` (13), `TestLenhPGDauCuoi`, `TestLenhHandlerChayDuoiNguCanhBenGoiCoHan`, `TestPackThatCoToolLenh`, `TestToolsYamlGhiNguongChiLaDemo`, `TestNewAppCauHinhLenhHongKhongKhoiDong`, `TestServeDevCauHinhLenhHongKhongChay`.
- **Chạy thật / script / CI:** `TestServeDevChayThat`, `TestKhoChuaMigrateTuChoiKhoiDong`, `TestChayThu*` (19), `TestWorkflowCI`, `TestCI*`, `TestKiemSkipScript`.
- **[w-prov, 9 test mới]:** `TestBangChungHTTP` (route evidence: quyền/tenant khác 403/k ngoài biên/thân chặt/404 khi pack không bật), `TestBangChungLog`, `TestEvidenceLogCoSan`, `TestNguongPackLechModelKhongKhoiDong`, `TestNguongPackGiaTri`, `TestNguongPackNoiVaoChiMuc`, `TestAnswerFallbackGiuBanNhapCoKieu`.

### execution/commands (148 test, 24 tệp)
- **Bảng mã lý do / JSON / không lộ chi tiết:** `TestBangMaLyDo`, `TestDoneVaLopLoi`, `TestDetailKhongLoChiTietNoiBo`, `TestRequestChiCoBonTruong`, `TestResultJSON*`, `TestGhimChuCuaBangMaLyDoMuc24`.
- **Idempotency / sổ lệnh / R5:** `TestA01…A06`, `TestPGA01…A06`, `TestR5*`, `TestKhoaLenhVietHoaVaThuongLaCungMotKhoa`, `TestGuiLaiDongThoiKhongRaoMoiLuotDeuDone`, `TestViPhamKhoaNhungKhongThayGi`.
- **Quyền 3 lớp (C4):** `TestA07ThieuTicketsCreate`, `TestA08KhongTonTaiNgoaiPhamViKyTuLa`, `TestA09ThieuMetricsRead`, `TestA10TenantKhacVoiRuntime`, `TestQ11QuyenVaPhamViCungMotVai`, `TestA29CVetPermissionDenied…`, `TestPGA07…A10`.
- **Quy tắc nghiệp vụ C5:** `TestA13YeuCauSai`, `TestA14KhongCoChenhLech`, `TestA15ThieuMotVe`, `TestA16HaiNguonNgangThamQuyenLech`, `TestA17SoUocLuongGiuCoApprox`, `TestR4DungTruocR5KhiCaHaiCungDung`, `TestC0*`, `TestC3*`.
- **Đơn vị ghi / phân loại lỗi / chèn lỗi F1–F8:** `TestA19…A23`, `TestChenLoi*` (14), `TestU1RanhGioiCommit`, `TestPGTicketPhanLoaiLoi`, `TestLoiMangDauCommitUnknownLuonLaUnknown`, `TestRunBatPanicVaPhanLoaiTheoDiemGhi`, `TestPanic*`.
- **Đọc lại C7:** `TestA23DocLaiHong`, `TestDocLaiPhieuMoiLechDungMotChoThiVerifyMismatch`, `TestDocLaiKhiPhatLaiLechDungMotChoThiVerifyMismatch`, `TestPGTicketDocLai*`.
- **Lược đồ + quyền PG:** `TestPGTicketLuocDoKieuVaRangBuoc`, `TestPGTicketQuyenChiThemVaDoc`, `TestPGAuditLyDoThatChiGhi`, `TestPGBaBangKhongNhanTenantRong`, `TestPGTicketRLSCanaryB`, `TestPGTicketMigration0004ChayLai`, `TestPGTicketPhieuOpenThuHaiBiChan`.
- **Ranh giới import (cổng):** `TestRanhGioiImport` (đồ thị import bằng go/parser: lệnh ghi không phụ thuộc `intelligence/`), `TestA24VaRangBuocImport`, `TestA25CauLenhVaoLuongHoiKhongNoiDaTaoPhieu`.
- **Bộ chạy ca:** `TestBoChay*` (12), `TestCaPhatTrien*`.

### execution/reports (85 test, 10 tệp)
- **Danh sách đóng / bảo toàn lô (BB1):** `TestMaLyDo_DanhSachDongKhopBang34`, `TestLC01_*`, `TestBB1_Conserved_BatDuocThieuDongVaSaiThuTu`, `TestBB3_ChiAcceptedOccurredVaoTong`.
- **Tenant:** `TestLC07_DauVaoKhongCoTruongTenant`, `TestBB8_*` (2), `TestLC28_HaiTenantCungTin_KhongDuplicateXuyenTenant`, `TestPGRLS_HaiTenantKhongRoVaQuyenChiThem`.
- **TR1/TR2:** `TestLC21…LC23`, `TestLC66`, `TestLC70`, `TestLC79`, `TestLC80`, `TestKhongKhuTrungTheoGiaTri`, `TestVanTay_TR2_TruongThamGia`.
- **TR3 và quyết định:** `TestLC24…LC27`, `TestLC63`, `TestLC75_*`, `TestLC77_*`, `TestLC78`, `TestLC81_*`, `TestLC83_*`, `TestLC84_*`, `TestR601_*`, `TestR602_*`, `TestSettle_LaDiemBatDong`, `TestR601_DuyetHetKhongGianBaBan` (duyệt vét cạn), `TestR601_PhepKiemTinhChat_SauMoiSuKien_BoSinhNgauNhien` (property).
- **Khoá/đồng thời:** `TestKhoaTuanTu_*`, `TestLC74_*`, `TestDB26_*`, `TestPG_R01_ThaoTacHonHopDongThoi_KhongChetKhoa`.
- **PG:** `TestPGLuocDo_RLSVaQuyenChiThem`, `TestPGRangBuoc_LuocDoChanBanGhiSai`, `TestPGMigration_ChayLaiHoiTuVeTrangThaiDich`, `TestPG_LC67_LC64_*`, `TestPGSoKhop_BoNhoVaPG_ChuoiNgauNhien` (so khớp 2 kho).
- **Bản đồ phủ:** `TestLCMap_MoiLopCaCuaDonViCoItNhatMotTest`.
- **Cảnh báo giá trị:** các test này chứng minh *gói tự đúng*, KHÔNG chứng minh gói đang phục vụ khách — vì gói không được import (§0).

### platform/pgstore (61 test, 20 tệp)
- **RLS/tenant/vai:** `TestGUCLayTuNguCanh`, `TestOpenTuChoiVaiVuotRLS`, `TestRLSCanaryB`, `TestMigration0002DinhDanhEAIS`, `TestVetTuChoiTenantKhac`, `TestVetDoiChungVaiVuotRLSThayDuLieuChe`, `TestVetCungKhoaHaiTenantLaHaiBanGhi`, `TestXoaChiDongCuaTenantKhiVuotRLS`, `TestNhungChiXoaVectorCuaTenantKhiVuotRLS`, `TestDonVectorVaiVuotRLSChiTenantMinh`, `TestLoadRecordsTenantChoPhepVaTuChoi`.
- **Load/nạp đồng thời/sổ nạp:** `TestLoadDongThoiCungTenant`, `TestLoadThayDuLieuMotTenant`, `TestLoadLockKey`, `TestLoadRecords*` (7), `TestReadySoNap`, `TestNapTaiLieuGiuFact`, `TestChiMucGiuSanKhongCu`, `TestTaiLieuPhienBanNapPG`.
- **Vết (ghi-lại-không-nhân-đôi):** `TestVet*` (13).
- **Migrate:** `TestMigrateDongThoiTrenDBTrong`, `TestMigrateDanhTinhBangChecksum`, `TestChecksumMigrationBoQuaCRLF`, `TestMigration0010TenantKhongRong`, `TestMigration0007NangCapVaReady`, `TestMigration0011ReadyNeuCotThieu`, `TestVetMigration0003*` (2), `TestLoadRecordsMigration0006`.
- **Ready:** `TestReadyKhoSanSang`, `TestReadyDongKhiRLSTat`, `TestReadyPoolDong`, `TestReadyBaBangPhieu`.
- **Phân loại lỗi:** `TestPhanLoaiLoiPG`, `TestLoiPGThatQuaInTenant`, `TestBeginTenantTx*` (4).
- **Vector/tri thức:** `TestVectorTriThucPG`, `TestDonVectorKhongGianCu`, `TestNhungKhongGuiBanNhapPG`, `TestNhungGhiTungPhanPG`, `TestNguonTriThucPostgres`.
- **Env:** `TestEnvDSNTienToTuongThich`.

### db
Không có test riêng (không có `*_test.go` trong `db/`). Chứng minh nằm ở pgstore (migrate_test.go pin đúng 11 tên tệp ở dòng 55) và `execution/*`.

---

## 7. Ba cổng gốc repo — chặn gì, cơ chế, lỗ

### 7.1 `architecture_test.go` (242 dòng) — 3 test
Mã DÙNG CHUNG = toàn bộ `.go` không-test trừ `tenants/ examples/ case-studies/`, mọi `testdata/`, mọi thư mục ẩn (architecture_test.go:24-53). Có chốt "không thấy tệp ⇒ đỏ" (dòng 49-51).
1. **`TestSharedCodeHasNoTenantLiterals`** — cơ chế **AST**: duyệt `*ast.BasicLit` kiểu STRING (không tính comment), `strings.ToLower` chứa một trong 4 mốc `abc-infra, xyz-sports, construction, sports` (dòng 56, 77-92).
   *Lỗ [ĐỌC]:* (i) chỉ literal chuỗi — **định danh** (tên hàm/biến/trường), **comment**, và tệp **không phải .go** (YAML/SQL/MD) không bị quét; (ii) `sports` là chuỗi con ⇒ báo oan với từ như `transports`; (iii) danh sách mốc phải thêm tay khi có tenant mới (dòng 55 "Thêm tenant mới thì thêm vào đây") — tenant mới của khách không tự vào; (iv) literal ghép từng mảnh (`"cons"+"truction"`) lọt. Cổng này chưa chứng minh có tenant thật ngoài 2 tenant tham chiếu (tenant của khách không nằm trong mốc).
2. **`TestSharedCodeHasNoDomainLiterals`** — **AST + regex Unicode theo TỪ** (`domainWord`, dòng 99) + khớp **chính xác (tệp, literal) và đếm từng lần** với `testdata/tu-mien-cho-phep.tsv`; mục thừa trong tsv ⇒ đỏ (dòng 111-132). `domainWholeLiteral` = `"máy"` chỉ tính khi là CẢ literal.
   Đo: tsv hiện có **4 mục nợ** (evals/g7.go ×2, reliability/validation/knowledge.go ×1, intelligence/models/messages.go ×1; `wc -l`=8 gồm dòng chú thích) — **0 mục nợ trong 5 package của B3** [ĐỌC grep].
   *Lỗ:* khớp NFC dựng sẵn (tự ghi shortcut dòng 98: literal NFD lọt); chỉ literal trong mã không-test; danh sách từ ngành là danh sách *đóng* viết tay (không bắt ngành khác).
3. **`TestRequestTypesHaveNoTenantField`** — **AST**: mọi `type …Request struct` (hậu tố tên) không được có trường mà tên/thẻ JSON chứa `tenant`, hoặc kiểu chứa `Principal` (dòng 203-241).
   *Lỗ [SUY RA, chưa thử]:* điều kiện kiểu dùng `fmt.Sprint(field.Type)` (dòng 225). Với trường nhúng/khai kiểu `contracts.Principal` (`*ast.SelectorExpr`) `fmt.Sprint` in địa chỉ con trỏ (`&{0xc… 0xc…}`) chứ không in chữ `Principal`, nên nhánh `strings.Contains(typ,"Principal")` chỉ chắc chắn bắt được kiểu `Principal` trần (`*ast.Ident`). Nhúng `contracts.Principal` hay tên trường `Caller contracts.Principal` có thể lọt (tên không chứa "tenant"). *Cách kiểm:* thêm vào bản sao một `type XRequest struct{ contracts.Principal }` ở thư mục dùng chung rồi chạy `go test -run TestRequestTypesHaveNoTenantField .` — nếu xanh ⇒ LỖ thật. Ngoài ra, cổng chỉ phủ tên kết thúc `Request`; `Request` của bên thứ ba/kiểu có tên khác (`AskInput`, `evidenceRequest` thì có đuôi nên được phủ) không.

### 7.2 `danh_tinh_test.go` (285 dòng) — 2 test
Chặn: **tên sản phẩm cũ** (`eacl` mọi hoa-thường, và tên dài "enterprise AI control layer" ở bất kỳ cách nối từ nào) quay lại ngoài các tệp có lý do.
- **Cơ chế = đếm văn bản (grep thuần, không AST):** `legacyCount` (dòng 36-46): thay link git `enterprise-ai-control-layer` bằng byte NUL (thay chứ không xoá để không dính chữ), đếm regex `(?i)eacl` (trừ "eACL" ngay sau chữ cái = chữ ACL cuối từ), cộng `strings.Count(lettersOnly(b), "enterpriseaicontrollayer")` (chỉ giữ chữ/số, viết thường ⇒ bắt dấu cách, gạch, xuống dòng, ký tự vô hình…). Quét **mọi tệp nhìn thấy trên đĩa** (WalkDir, không phải `git ls-files`), nội dung **và cả đường dẫn** (dòng 176). Bỏ: `.git`, `docs/sources`, `.claude/worktrees`, `*.local.md`, nhị phân (có byte 0).
- **Bảng cho phép `legacyAllowed` (dòng 71-128): 54 mục (đếm bằng grep), hạn mức đúng-bằng** (nhiều hơn = tên cũ lan; ít hơn = hạn mức thừa) — chốt "ratchet" cả hai chiều. Chỉ tệp cổng tự nó không giới hạn (max 0, dòng 73).
- `TestDanhTinhBatDuocTenCu` (dòng 215-285) là **ca âm**: dựng cây giả có 30+ cách viết tên cũ + ca báo oan, khẳng định cổng bắt/không bắt đúng. Đây là bằng chứng "cổng đã từng chặn" (đúng luật CLAUDE.md "cổng chưa chặn lần nào chưa phải cổng").
- *Lỗ [ĐỌC]:* (i) hạn mức theo *số lần* trong tệp — đổi một lần xuất hiện thành lần khác trong cùng tệp (tổng giữ nguyên) không bị bắt; (ii) tệp nhị phân (có byte 0) hoàn toàn miễn; (iii) `docs/sources` và `.claude/worktrees` miễn nguyên cây; (iv) viết tên dài bằng **đồng nghĩa/dịch** hoặc homoglyph (chữ Cyrillic giống Latin: `unicode.IsLetter` đúng nhưng ký tự khác nên không khớp) lọt [SUY RA]; (v) dùng `ReadFile` cả cây ⇒ chậm khi repo lớn, có thể bị `skipped` lộn nếu thêm thư mục build lớn (không đo).

### 7.3 `ten_hang_test.go` (153 dòng) — 2 test
Chặn: **tên hãng/endpoint/model** trong mã (CLAUDE.md §30). Danh sách hãng KHÔNG nằm trong tệp — chỉ có **25 giá trị `sha256`** (đếm trong `tenHangSHA256`, dòng 22-48), nên không trích ở đây theo yêu cầu.
- **Cơ chế = băm + tách từ:** `git ls-files -z` (dòng 99) → giữ tệp đuôi `.go .sh .py .yaml .yml .json`, **bỏ `docs/`, `testdata/`** (dòng 53, 105) → với mỗi tệp: `tuCuaChu(đường-dẫn + "\n" + nội dung)` = tập từ chữ-thường (dãy chữ/số) **cộng** mảnh tách ở chữ thường→HOA và chữ↔số (dòng 56-70) → `sha256(từ)` ∈ danh sách cấm ⇒ đỏ. Tên nằm *giữa* một từ dài hơn không bị bắt (ca âm ở `TestTenHangCachTachTu` dòng 136-153 khẳng định cả hai chiều). `tenHangChoPhep` rỗng (dòng 51), mục thừa ⇒ đỏ. Quét < 100 tệp ⇒ `Fatalf` ("rỗng không phải xanh").
- Đo: số tệp thuộc đuôi quét (không docs/testdata) = **500** trên **865** tệp theo dõi (`git ls-files | grep -E … | wc -l`). Phần **không** quét (đếm theo đuôi): `.md` 60 · `.sql` 11 · `.txt` 10 · `.csv` 2 · `.example` 1 (`.env.example`) · còn lại go.mod/sum/LICENSE/.gitignore.
- *Lỗ [ĐỌC + đo]:* (i) **`.sql` (11 tệp, gồm 11 migration của B3), `.env.example`, `.md`, `.txt`, `.csv` không được quét** — tên hãng vào migration hoặc `.env.example` không bị cổng bắt; riêng `.env.example` là nơi hay chứa tên điểm cuối (không mở); (ii) chỉ tệp **đã `git add`**: tệp mới chưa theo dõi (kể cả 4 test mới ở w-prov) không được quét cho tới khi vào index; (iii) so **từ nguyên** — viết nối bằng gạch ngang hay dấu chấm trong *một* từ bị tách thành mảnh nên vẫn bắt, nhưng **tên hãng ghép bằng chuỗi (`"ab"+"cd"`)** hoặc mã hoá (base64/hex) lọt; (iv) tên có chữ hoa ở giữa dính trong định danh dài bị tách thành hai mảnh (tự thừa nhận dòng 135); (v) tên hãng *đa từ* (hai từ có dấu cách) chỉ bắt khi từng từ riêng nằm trong danh sách băm; (vi) tên lách bằng đồng âm khác chính tả. *Tôi đã đọc 11 migration: không thấy tên hãng/endpoint nào trong chúng* (nên lỗ (i) chưa thành sự cố ở B3).
- Hệ quả vận hành [ĐỌC code, không chạy]: mã phải đọc tên model từ env; `hybridThresholds` ở w-prov đọc `os.Getenv("EAIS_RERANK_MODEL")` ngoài `ServiceFromEnv` (comment app.go w-prov: "cổng TestKhongCoDuongGoiModelThat chỉ cho ServiceFromEnv trong New<Vai>(…)") — là một lần *lách có chủ ý* của cổng cmd, đáng ghi nhận.

---

## 8. Phép phá cho lò luyện (đột biến) — sửa dòng nào → hành vi đổi → test (theo TÊN, chưa chạy) nên đỏ

> "Test nên đỏ" = suy từ tên + comment + grep; **chưa có kết quả chạy**. Phép nào ghi "LỖ" là chỗ tôi không tìm ra test.

### 8.1 cmd/eais
| # | sửa | hành vi đổi | test nên đỏ |
|---|---|---|---|
| E1 | server.go:154-155: cho `h(w,r,…)` chạy khi token lạ | mọi token đều qua | `TestServer`/`khong-xac-thuc`, `TestChanXacThucKhongChamKho`, `TestLenhHTTPChuaXacThuc` |
| E2 | server.go:556: bỏ `&& !s.fullAccess(pr)` hoặc bỏ so `Principal != pr.ID` | người khác đọc vết của nhau | `TestServer`/`quyen-doc-vet` (ma trận 404/200 liệt kê tường minh, server_test.go:312-332) |
| E3 | server.go:507: `TryLock`→`Lock` | nạp chồng chờ thay vì 409 | `TestServer`/`nap-chong-nhau` (server_test.go:443 đòi 409 "đang có một lần nạp khác") |
| E4 | server.go:251-261: lưu vết hỏng vẫn trả câu trả lời | mất tính "câu trả lời không truy được thì không giao" | `TestLuuVetThatBaiDongMacDinh`, `TestLuotLoiKhongLuuDuocVet` |
| E5 | auth.go:120: `len(have)==len(all)` → `len(have)>0` | mọi vai `scope=all` được nạp lại/đọc vết người khác | `TestFullAccessTheoPolicy` (unit_test.go:100-133), `TestServer`/`ingest` (403 theo vai) |
| E6 | main.go:271 / auth.go:137: bỏ kiểm loopback | cổng dev mở ra ngoài | `TestListenLoopback`, `TestCheckListenAddr` |
| E7 | app.go:483: bỏ so `after != before` | nạp dữ liệu đổi giữa chừng nhưng ghi phiên bản cũ | `TestDataVersionDirChangedAfterIngest`, `TestServer`/`ingest` (server_test.go:393 "đổi trong lúc nạp") |
| E8 | app.go:150: `answer != rt.Meta.AnswerModel` → `!answer` | env bật là gửi ra ngoài dù pack chưa bật | `TestSinhCauModelBatTheoPack` |
| E9 | version.go:32: bỏ nhánh `linked` | ldflags không còn thắng | `TestPickCodeVersion`, `TestBuildVersionLaBienLienKet` |
| E10 [w-prov] | server.go (hàm evidence): `req.K > maxEvidenceK` → bỏ | k=99 chạy | `TestBangChungHTTP` (ca "k quá trần" 400) |
| E11 [w-prov] | app.go `hybridThresholds`: bỏ nhánh `model != t.Model` | khởi động với ngưỡng chọn cho model khác | `TestNguongPackLechModelKhongKhoiDong` |
| **E12 [w-prov] LỖ khả nghi** | server.go `newServer`: `askTimeout: 660*time.Second` → `30*time.Second`; app.go `answerBudget = 600*time.Second` → `10*time.Second` | chờ cổng LLM 10 phút (quyết định chủ dự án 02/11) trở lại 10 giây ⇒ câu cần suy luận sâu rơi về trích nguyên văn | **LỖ: không test nào bắt.** `grep -n '660\|answerBudget\|askTimeout' cmd/eais/*_test.go` (w-prov): test chỉ tham chiếu `e.srv.askTimeout` và `answerBudget` *bằng tên biến*, không pin giá trị. `TestLenhHandlerChayDuoiNguCanhBenGoiCoHan` so với chính `e.srv.askTimeout`; `TestSinhCauModelTheoHanLuot` dùng `answerBudget` làm trần chỉ khi hạn lượt < `answerReserve`. (grep=0 ⇒ cần chạy đột biến để chắc.) |
| E13 (khả nghi) | app.go:524 `a.setAsk(before)` sau nạp: bỏ | với kho KHÔNG sổ nạp (bộ nhớ), `DataVersion` nền không cập nhật | chưa tìm được test theo tên; cần đột biến |

### 8.2 execution/commands
| # | sửa | hành vi đổi | test nên đỏ |
|---|---|---|---|
| C1 | pipeline.go:566: bỏ `Policy.Allows` | tạo phiếu không cần capability | `TestA07ThieuTicketsCreate`, `TestPGA07ThieuTicketsCreate` |
| C2 | pipeline.go:570: bỏ `Holding(…, CapMetricsRead)` (quyền & phạm vi không cùng vai) | vòng quyền đọc | `TestA09ThieuMetricsRead`, `TestQ11QuyenVaPhamViCungMotVai` |
| C3 | pipeline.go:626: `led.Fingerprint != r.fp` → luôn false | cùng command_id khác nội dung vẫn "phát lại" | `TestA03CungKhoaKhacNoiDung`, `TestPGA03CungKhoaKhacNoiDung` |
| C4 | pipeline.go:718: `cmp <= 0` → `cmp < 0` | chênh lệch đúng bằng ngưỡng vẫn tạo phiếu | `TestA14KhongCoChenhLech`, `TestR4DungTruocR5KhiCaHaiCungDung` |
| C5 | pipeline.go:544: bỏ `t.Year() >= 1` | ngày năm 0000 làm STORE_UNAVAILABLE lặp mãi | `TestC3TuChoiNgayNamKhong` |
| C6 | pgticket.go:368: bỏ `&& !errors.Is(err, pgconn.ErrConnClosed)` | "conn closed" bị coi chắc chắn chưa ghi ⇒ FAILED sai | `TestU1RanhGioiCommit` (comment: tái lập ca c4 bảng đo) |
| C7 | pgticket.go:288: bỏ chặn `AuditExecuted` ở `WriteAudit` | audit EXECUTED ghi riêng, ngoài đơn vị ghi | `TestPGTicketWriteAuditGiaoDichRieng` (theo tên) |
| C8 | tools.go:130: bỏ luật 2 (`metrics.read`) | tool nạp được với vai thiếu quyền đọc | `TestLoadToolsLuatNap` |
| C9 | migration 0004:55 bỏ `WHERE status='OPEN'`/đổi sang không-unique | hai phiếu OPEN cùng khoá | `TestPGTicketPhieuOpenThuHaiBiChan`, `TestPGBaoDuaGiuBatBien` |
| C10 | pipeline.go:1143: `WithoutCancel` → ctx bên gọi | client ngắt xoá audit REFUSED | `TestAuditRiengKhongHuyTheoBenGoiVaCoHanRieng`, `TestPGAuditTuChoiKhongMatKhiBenGoiHuy` |

### 8.3 execution/reports (đột biến có ý nghĩa với lò luyện về *thiết kế*, dù gói chưa nối)
| # | sửa | test nên đỏ |
|---|---|---|
| R1 | tr3.go:98: `<= w` → `< w` (biên cửa sổ) | `TestLC25_NguoiKhacBaoCungTrongW_BanGuiSauHeld_BienW` |
| R2 | tr3.go:98: bỏ `!r.reviewedWith(p.Key)` | `TestLC75_CapDaKeepBoth_KhongBiGiuLai_CapMoiThiGiu` |
| R3 | engine.go:176: bỏ `k < c.maxLock` (lấy khoá không theo thứ tự) | `TestKhoaTuanTu_MoiLanDocNhomCoKhoaTruoc_KhoaTangDan`, `TestPG_R01_ThaoTacHonHopDongThoi_KhongChetKhoa` |
| R4 | types.go:73-94: đổi kết cục của một mã (vd `date_conflict`→QUARANTINED) | `TestMaLyDo_DanhSachDongKhopBang34` |
| R5 | tr12.go:60-80: bỏ vòng kéo dài hậu tố băm | `TestLC66_TR1_CungKhoaKhacNoiDung_IdConflictKhoaHauTo` |
| R6 | tr3.go:62-72: bỏ nhánh (3) quay-lại-HELD | `TestLC84_*`, `TestR602_MoiDuongRoiNhom_KhongBanNaoRoiKhoiTong` |
| R7 | migration 0009:68 bỏ CHECK ACCEPTED (BB6) | `TestPGRangBuoc_LuocDoChanBanGhiSai` |
| R8 | decide.go:140: bỏ `ErrNoCounterpart` | `TestLC83_*` / `TestQuyetDinh_BangSuThat_SaiQuyetDinhBiTuChoiBanGhiKhongDoi` (theo tên, chưa chắc) |
| **R9 LỖ cấp gói** | xoá cả `execution/reports` khỏi cây | **không test nào ở ngoài gói đỏ** (grep §0: 0 importer); chỉ test của chính gói đỏ. Binary EAIS không đổi hành vi. |

### 8.4 platform/pgstore
| # | sửa | hành vi đổi | test nên đỏ |
|---|---|---|---|
| P1 | load.go:140: bỏ `WHERE tenant_id = $1` | vai vượt RLS xoá dữ liệu mọi tenant | `TestXoaChiDongCuaTenantKhiVuotRLS` |
| P2 | load.go:126: bỏ `pg_advisory_xact_lock` | hai nạp cùng tenant đụng khoá chính | `TestLoadDongThoiCungTenant`, `TestLoadRecordsNapChongNhauKhopDuLieu` |
| P3 | load.go:161: đưa INSERT `load_records` lên trước | id sổ nạp không theo thứ tự commit | `TestLoadRecordsMoiNhatTheoThuTuCommit` |
| P4 | pgstore.go:59: bỏ `super \|\| bypass` | `Open` nhận vai vượt RLS | `TestOpenTuChoiVaiVuotRLS` |
| P5 | ready.go:98: bỏ kiểm `force` | Ready xanh khi RLS không FORCE | `TestReadyDongKhiRLSTat` |
| P6 | ready.go:116: bỏ nhánh "đọc được cột chỉ-ghi" | Ready xanh khi `reason_detail` đọc được | `TestReadyBaBangPhieu` |
| P7 | vet.go:103: `stored != digest` → luôn false | cùng trace_id khác nội dung bị nuốt | `TestVetGhiDoi` |
| P8 | migrate.go:88: bỏ nhánh `done && recorded != m.sum` | migration đã đẩy bị sửa mà vẫn chạy | `TestMigrateDanhTinhBangChecksum` |
| P9 | pgerr.go:46: đưa 22/23 sang `FaultCode` | 409 thành 500 | `TestPhanLoaiLoiPG`, `TestLoiPGQuaHTTPThuLaiDungLoai` |
| **P10 LỖ khả nghi** | ready.go:19-38: **thêm** `document_vectors` (hoặc 4 bảng reports) vào `readyNeeds`, hoặc cố tình **thiếu** quyền DELETE của `eais_app` trên `document_vectors` | Ready không đòi bảng này; hybrid hỏng chỉ lộ ở lượt hỏi/embed | không test nào đòi Ready phủ `document_vectors` (grep `document_vectors` trong `ready*_test.go` = 0; `ready_test.go:104-106` tự liệt kê 11 tên bảng — chép tay, không rút từ catalog). *Có test cho ReadyBaBangPhieu rút cột từ CATALOG (ready_phieu_test.go:56) nhưng KHÔNG có test rút danh sách bảng từ catalog.* |
| P11 (khả nghi) | migration 0008:16: bỏ `FORCE ROW LEVEL SECURITY` | vai chủ bảng (admin) bỏ qua RLS trên vector | tìm không ra test kiểm `relforcerowsecurity` riêng cho `document_vectors` (migrate_test.go:214-253 chỉ kiểm CHECK tenant rỗng); test vector chạy bằng `eais_app` (không phải chủ bảng) nên FORCE không ảnh hưởng ⇒ chưa thấy test bắt. Cần đột biến để chắc. |

### 8.5 db/migrations
| # | sửa | test nên đỏ |
|---|---|---|
| M1 | 0005:12: thêm `reason_detail` vào danh sách GRANT SELECT | `TestReadyBaBangPhieu`, `TestPGAuditLyDoThatChiGhi`, `TestPGTicketQuyenChiThemVaDoc` |
| M2 | 0003:86: `GRANT SELECT, INSERT` → thêm `DELETE` | `TestVetQuyenVaRLS`, `TestPGTicketQuyenChiThemVaDoc` (bảng phiếu) |
| M3 | 0002:21: đổi GUC trong `ALTER POLICY` về `eacl.tenant_id` | `TestMigration0002DinhDanhEAIS`, `TestGUCLayTuNguCanh` |
| M4 | 0010: xoá một bảng khỏi mảng | `TestMigration0010TenantKhongRong` (danh sách bảng lấy từ CATALOG ⇒ bảng mới quên CHECK cũng đỏ, migrate_test.go:174) |
| M5 | 0009:157: thêm `tenant_id` vào `GRANT UPDATE (...)` | `TestPGLuocDo_RLSVaQuyenChiThem` (theo tên) |
| M6 | đổi tên/ thêm tệp migration 0012 | `TestMigrateDongThoiTrenDBTrong` (migrate_test.go:55 pin chuỗi 11 tên tệp — thêm migration mới bắt buộc sửa test này: đúng thiết kế, nhưng cũng là *bẫy bảo trì*) |
| M7 | 0006:28 bỏ CHECK `(data_version='')=(load_id='')` | `TestLoadRecordsRangBuocDB` |

---

## 9. Nợ / bất thường

1. **`execution/reports` (2.703 dòng) + migration 0009 (159 dòng, 4 bảng, quyền UPDATE theo cột) = mã/lược đồ mồ côi khỏi binary.** [ĐỌC] `grep` 0 importer; doc.go:39-40 "chưa nối". `eais migrate` vẫn áp 0009 lên DB thật (bảng + quyền tồn tại, không dùng). Ready bỏ qua 4 bảng (§5). Chi phí: 85 test + 2 kho (Memory/PG) bảo trì cho tính năng chưa có đường vào.
2. **`pgstore.KnowledgeSQL` (180 dòng), `LoadDocuments`, `PruneVectorSpaces`, `Setting`**: grep không có caller không-test trong binary (chỉ `evals/rag/case_study_test.go:67`, `knowledge_sql_test.go:51` và test pgstore). `PruneVectorSpaces` (F-022) không bao giờ chạy trong ứng dụng ⇒ đổi model nhúng để lại vector cũ vĩnh viễn (doc comment vector.go:100-102 thừa nhận). *Cách kiểm:* `grep -rn 'PruneVectorSpaces' --include=*.go . | grep -v _test`.
3. **Docs ↔ mã lệch:** `CLAUDE.md` §25 đánh dấu `cmd/eais/` và `execution/` là "đích — chưa có thư mục"; cả hai đã có (cmd/eais 7 tệp, execution/ 2 gói). `main.go:2-4` còn nói "Mặc định KHÔNG gọi model … không có cờ hay đường nào tới model trả tiền" — đúng với *mặc định* nhưng `serve` nay có 4 đường model qua env/pack (app.go:136-171); ngoại lệ chỉ nằm ở comment `setAsk` (app.go:294-297).
4. **Cổng `ten_hang_test` không quét `.sql`, `.env.example`, `.md`, `.txt`, `.csv`** (§7.3) trong khi quy tắc dự án "mã chỉ biết giao thức".
5. **`Ready` copy tay danh sách bảng** (ready.go:19-38) — mỗi migration thêm bảng là một lần quên (đã quên 5 bảng: 0008, 0009).
6. **Hai bản `classifyPG`**: `reports/pg.go:77-104` là bản sao của `pgstore/pgerr.go:30-51` (cố ý vì reports không import pgstore). Hai danh sách mã tạm thời phải sửa đồng bộ tay.
7. **Dùng tên cũ trong tệp B3:** `platform/pgstore/env.go` đọc `EACL_PG_*` khi `EAIS_PG_*` không đặt (hợp lệ, có trong `legacyAllowed`); 0001/0002 chứa `eacl` (HISTORICAL/COMPAT).
8. **Vai ứng dụng có `DELETE` trên 5 bảng** (`entities, entity_aliases, facts, documents, document_vectors`) — cần cho `Load`; an toàn *chỉ khi* RLS FORCE + chính sách còn nguyên (hai điều Ready đang kiểm cho 4 bảng đầu, **không** cho `document_vectors`).
9. **Xác thực**: không có cơ chế cho môi trường thật; bot thật (cổng 18580 theo AGENTS.md) chạy `serve -dev` với token dev công khai, chỉ chống ở mức loopback + Host. Mọi tiến trình cùng máy biết `dev-<tenant>-<principal>` đều là principal đó. [ĐỌC main.go:182-185, auth.go:41-43, AGENTS.md; SUY RA về chuỗi 18580 ↔ chatbridge không kiểm trong B3.]
10. **[w-prov] `/v1/evidence`** (server.go w-prov): không lưu vết P8 (tự khai `shortcut` ở comment hàm); dùng `dataVersionNow()` (bộ nhớ) chứ không `loadedVersion` ⇒ có thể lệch phiên bản dữ liệu thực nếu `eais ingest` chạy ở tiến trình khác; thiếu `deadline(w, …)` (các handler khác đều đặt) — vô hại vì không có WriteTimeout chung, nhưng khác mẫu.
11. **[w-prov] 660 s / 600 s**: `askTimeout=660s`, `answerBudget=600s`, `deadline(w,2*askTimeout)`=22 phút; `http.Server` không WriteTimeout nên không cắt, nhưng **bên gọi phải chờ ≥ 11 phút** — kiểm timeout của cầu chat nằm ngoài B3 (chưa đo). Và không test pin giá trị (E12).
12. **Quét `gaps`** khớp chuỗi `" giữ lại: "` — hợp đồng ngầm với `core/pipeline` (có nhãn shortcut); đổi câu chữ ở pipeline làm lặng lẽ mất cột "giữ lại" — `TestLoHongKho` có thể bắt (theo tên, chưa đọc thân).
13. **`knowledgeIndex` cache theo tenant không giới hạn** (tự nhận shortcut pgstore.go:198-199) — an toàn khi 1 tenant/tiến trình; `serve` ép MỘT tenant mỗi tiến trình (app.go:289).
14. **Retry**: `retry` 3 lần chỉ trong `persist/persistTrace`, KHÔNG có retry cho `loadedVersion`/`Handle` — một lần PG chớp mạng ở `loadedVersion` làm lượt hỏi lỗi (đóng mặc định, server.go:233-237) thay vì thử lại [SUY RA từ mã; chưa đo tần suất].

---

## 10. Chưa đọc / không chắc

| điều | trạng thái | cách kiểm |
|---|---|---|
| Thân các test (chỉ lướt tên, comment; đọc trọn 2 test w-prov `bang_chung_test.go`, `nguong_pack_test.go` + vài trích đoạn server_test/vet_test/pgstore_test/sinh_cau_model_test) | **chưa đọc** | mở từng tệp `_test.go` |
| Mọi "test nên đỏ" ở §8 | **chưa chạy đột biến** (cấm go test); căn cứ tên + comment + grep | sao chép repo, áp từng sửa, `go test -run <Tên>` (đọc DÒNG kết quả, không chỉ rc) |
| LỖ E12, E13, P10, P11, 7.1(3) | **mới nghi** (grep=0 hoặc suy luận) | đột biến như trên; riêng 7.1(3): thêm `type XRequest struct{ contracts.Principal }` vào bản sao rồi chạy `TestRequestTypesHaveNoTenantField` |
| `core/pipeline` (`Ask.Handle`, `Ask.Evidence`), `core/tenant`, `intelligence/*`, `data/ingestion` | ngoài B3, không đọc | thuộc nhóm khác |
| `scripts/chay-thu.sh`, `deploy/docker-compose.yml`, `testdata/tu-mien-cho-phep.tsv` (đọc bằng grep/wc chứ không Read) | không đọc trọn | mở tệp |
| w-prov: đã đọc **diff** của app.go/server.go, không đọc lại toàn tệp w-prov | đủ để biết toàn bộ khác biệt | `git -C …/w-prov diff HEAD -- cmd/eais` |
| `architecture_test.go`/`danh_tinh_test.go`/`ten_hang_test.go` ở w-prov có khác main không | **chưa so** (không phải trọng tâm) | `git -C …/w-prov diff HEAD -- architecture_test.go danh_tinh_test.go ten_hang_test.go` |
| `git status` ở main có `docs/CHO-QUYET-DINH.md` sửa + `docs/DEBUG-LO-TRINH.md`, `docs/audit/` chưa theo dõi | thấy khi chạy `git status --short`; chỉ docs, không phải mã | — |
| Tần suất `loadedVersion` lỗi, thời gian chờ của cầu chat so với 660s | **chưa đo** | log `không đọc được phiên bản dữ liệu của lượt`, cấu hình timeout cầu |
| `strpos` của Ready có bị qua mặt bởi chính sách "ngụy trang" | chưa thử | tạo chính sách `USING (true OR current_setting('eais.tenant_id',true)=tenant_id)` trên DB thử, gọi `Ready` |

---

## 11. Bản đồ nhanh cho lò luyện (tóm tắt 1 màn)

- **Bất biến sắt (có test + cổng):** tenant chỉ từ token/ctx (decodeAsk/decodeCommand từ chối trường tenant; `TestRequestTypesHaveNoTenantField`); vết là bằng chứng chỉ-thêm bằng quyền (10 bảng); lượt hỏi không có vết ⇒ không giao câu trả lời; lệnh C0–C7 tất định, một đơn vị ghi một giao dịch, đọc lại trước khi báo DONE; migration đổi nội dung sau khi áp ⇒ `Migrate` dừng.
- **Chỗ rỗng đã đo:** `execution/reports` + 0009 (mồ côi), Ready thiếu 5 bảng, giá trị timeout w-prov không có test pin, cổng tên hãng không quét `.sql/.env.example`.
- **Điểm vào dễ đục lại nhất:** `commands` (độc lập: không import tenant/pipeline/traces ngoài trace.go; 148 test; đột biến C1–C10 rõ ràng).
