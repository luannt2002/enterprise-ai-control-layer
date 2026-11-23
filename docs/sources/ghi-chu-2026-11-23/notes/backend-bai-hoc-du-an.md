# Backend và bài học từ các dự án (kể cả dự án đã rời máy)

> Chắt lọc 18/11/2026 từ notes chat-crm, framework-be, worklogapp, planport và memory của các dự án không còn trên máy. Code gốc của nhiều dự án đã mất; các bẫy dưới đây không tái tạo được nếu không dính lại lỗi. Nguồn: `00-MUC-LUC.md`.

## 1. Quyết định kiến trúc chat-crm (Go, Postgres)

| Quyết định | Lý do |
|---|---|
| Giữ Postgres, không chuyển Mongo | 36 bảng, khoảng 67 FK ghép theo tenant, seq khoá theo dòng, 6 hàng đợi `SKIP LOCKED`, dùng LISTEN/NOTIFY |
| Giữ chi, không chuyển Fiber | chỉ xét lại khi pprof thấy router tốn CPU |
| Không dùng ELK | RAM trống 4,5 GB, swap đầy 8/8 GB; ES cần 1–2 GB heap |
| Chưa cần Vault | một máy, một người. Vault theo giấy phép BSL từ 08/2023; bản fork MPL là OpenBao |
| Không tăng partition Kafka khi chưa đo | — |
| Không dùng CDC/Debezium | JVM khoảng 1 GB; connector chết thì WAL đầy đĩa |
| Scale bằng biến môi trường chọn vai trên cùng một binary | làm sau khi có lease listener |

- **Hiện trạng:** layered monolith có kỷ luật port, chưa phải modular monolith.
- **Điểm nghẽn sàn:** ghi Postgres (`LockRoom FOR UPDATE`, `pg_notify`, mỗi schema một relay).
- **Hỏng âm thầm:**
  - không có metrics;
  - chạy nhiều replica thì session Zalo nằm trong RAM của từng process.
- **Theo thước mindset:** phần giao dịch tin nhắn (idempotent, fence, outbox, timeout ≠ thất bại) đã thấm sâu. Trượt ở hai chỗ:
  - AI trả lời mới ở mức demo;
  - review và test: 0 CI; 13 ngày, 122 tệp đổi mà chưa commit, chưa review.
- **Định hướng sản phẩm Zalo chat-first:**
  - 80 % chat, 20 % CRM; không lag là tiêu chí số 1;
  - CRM chỉ là consumer trên event bus;
  - giữ Postgres; ScyllaDB chỉ khi vượt 1 tỷ tin.

## 2. Năm nguyên tắc cấu trúc thư mục backend

1. Tách hạ tầng khỏi nghiệp vụ; phụ thuộc đi một chiều.
2. Hạ tầng xếp theo năng lực, rồi mới theo nhà cung cấp.
3. Module là lát dọc.
4. Tên tệp nói lên use case và tầng.
5. Mỗi loại code một chỗ.

**Thiết kế chuẩn rút ra**
- `cmd/api` và `cmd/worker` là hai process riêng; có `internal/platform`.
- Handler không chạm DB; DTO khác model lưu DB.
- Kafka consumer có retry topic và DLQ. Bản gốc: chỉ một message không phải JSON là chết cả consumer.
- Log không ghi đồng bộ sang Kafka.
- Kiểu `Secret` không bao giờ serialize.
- Recover panic không được phụ thuộc vào việc có bật APM hay không.

**Loại lỗi bảo mật hay gặp trong repo bên thứ ba**
- route ghi nằm trong khối public;
- khoá so với chuỗi rỗng;
- endpoint public trả token OAuth của người dùng;
- private key nằm trong repo;
- cấu hình TLS bị đảo;
- bỏ kiểm chứng chỉ.

## 3. Đa tenant (SILO / BYODB)

- **Mặc định DB-per-tenant**, vì điểm bán là ALTER TABLE được lúc chạy và khách B2B ít tenant.
- **Thông tin kết nối** nằm ở đúng một bảng, mã hoá KMS AES-256-GCM; mỗi tenant một pool; cache 60 s.
- **Năm lớp chống rò dữ liệu:**
  1. SILO;
  2. `@Filter` theo tenant_id;
  3. statement inspector;
  4. helper prefix cho khoá Redis;
  5. cổng ArchUnit.
- **Audit tìm ra 23 lỗ thật:** 15 khoá Redis thiếu prefix · 5 native query thiếu bind tenant · 3 endpoint nhận tenantId từ tham số.
- **Khi DB chết:**
  - DB của khách chết: circuit breaker trả 503, tenant khác không ảnh hưởng;
  - DB của mình chết: readiness báo degraded;
  - master chết: fail-closed, nhưng liveness vẫn UP.
- **Query 3 tầng:**

  | Trường hợp | Dùng |
  |---|---|
  | lookup 1 điều kiện | derived query |
  | lọc ≥ 2 điều kiện trên 1 entity | PredicateBuilder kế thừa base đã gắn sẵn tenant và soft-delete |
  | join hay aggregate | QueryService base luôn gắn tenant |
  | CTE, bulk, keyset (dưới 1 %) | native query, bắt buộc bind tenant, cấm `String.format` |

## 4. Bẫy Java/Spring đã trả giá (dự án đã rời máy)

**Spring Security 6.5: `@PreAuthorize("hasPermission")` trả 403 cho mọi user, kể cả admin** (645 chỗ trong 144 tệp)
- **Gốc:** interceptor được tạo sớm (ROLE_INFRASTRUCTURE). Một BeanPostProcessor metrics ép tạo bean sớm, nên interceptor không thấy expression handler custom và rơi về `DenyAllPermissionEvaluator`. Manager còn bị bọc trong observation-wrapper của Micrometer.
- 10 lần rebuild mù đều trượt. **Gắn debugger, đừng rebuild mù.**
- **Lối ra tất định:** dùng sed đổi 616/645 chỗ sang `@perm.check`, sửa tay 29 chỗ.
- **Chứng minh:** cùng một JWT admin, `@perm.check` trả 200, `hasPermission` trả 403.

**Hibernate 6.6 không đọc `@SQLRestriction` qua meta-annotation**, vì annotation này không `@Inherited`.
- **Hậu quả:** 34 entity soft-delete trả cả hàng đã xoá qua `findById`, derived query, `findAll`.
- **Sửa:** đặt annotation trực tiếp trên 15 entity. Integration test 2/2 từ FAIL sang PASS; reactor 4.106 test, 0 fail.

**Routing datasource:** thêm một bean `JdbcOperations` là auto-config `JdbcTemplate` lùi lại.
- Phải khai báo `@Primary jdbcTemplate` trên routing datasource. Không có thì cả 26 repo ghi vào master; lượt đầu đỏ 98 test.

**Rotate refresh token:** dùng `UPDATE … WHERE used=false` ở chế độ autocommit.

**Testcontainers trong image maven:** docker-java mặc định gọi API 1.32, thấp hơn mức tối thiểu 1.40 của Docker mới, nên báo "Could not find a valid Docker environment". Sửa bằng `JAVA_TOOL_OPTIONS="-Dapi.version=1.43"`; đặt `DOCKER_API_VERSION` không ăn.

## 5. Cách làm đúng, rút từ các dự án

- **Hiểu trước khi code.** Engine report viết khi chưa hiểu hết luồng đã tái hiện đúng 2 P0 của đời cũ (alias injection, report chạy không WHERE), cộng 10 lớp không có call site nào.
  - Nhãn bằng chứng: ✅ có `file:dòng` · ⚠️ lấy từ hồ sơ · 🔵 suy luận, không dùng làm bằng chứng.
- **Ranh giới mock:** "động cơ thì thật, đầu vào của động cơ thì mock".
  - Tiêu chí là "đủ 15 hình dạng dữ liệu chưa", không phải "đủ 59 bảng chưa".
  - Fixture không được bịa, phải truy về schema thật. Bảng Account có 25 cột nhưng 4 luồng chỉ chạm khoảng 8.
- **Không dùng feature flag.** Đã chứng minh đúng thì đưa vào live cho mọi request; chưa chứng minh được thì xoá. Nhánh nằm sau `DEFAULT=False` là code chết, và là lý do audit nói một đằng còn runtime chạy một nẻo.
- **Ghi model tác giả.**
  - Dòng cuối mỗi tệp `.md`: soạn bởi, rà chéo bởi, ngày, trạng thái.
  - `VERIFY-QUEUE.md` có 4 trạng thái.
  - `HANDOFF-CONTEXT.md` để model mới nạp lại mà không cần lịch sử chat.
- **Cổng 4 bước:** `typecheck`, `lint`, `test`, `guard`. Hay quên `guard`, mà guard mới là cổng bắt lỗi dữ liệu và quyền. Guard cấu trúc bắt được thứ mà 65 agent audit bỏ sót.
- **P0 nhỏ mà chết người:**
  - trừ tim mà không đặt `next_refill_at`, nên người dùng kẹt ở 0 tim vĩnh viễn;
  - "tự phong verified": cửa có khoá thì không dẫn đi đâu, còn cửa dẫn tới đích lại không có khoá.
- **e2e:** 7 test đỏ = 6 flaky (sửa bằng warmup, không bằng retries) + 1 đua trạng thái + 0 bug sản phẩm. Lần theo đúng chỗ đỏ đó mới ra P0.
- **Bẫy vặt:**
  - `ENOSPC file watchers` làm `next dev` im lặng không nạp lại code;
  - kiểm `'use server'` bằng `head -3` là sai, vì nó nằm sau docblock;
  - test hành vi không bắt được lỗi "quên gọi", phải kiểm cả cấu trúc.
- **worklogapp:**
  - Gốc chung của phần lớn P0: route thiếu kiểm đăng nhập hay quyền admin, và DAO để `options.where` ghi đè `where`.
  - Giờ và ngày đọc theo TZ của máy chủ thay vì ghim giờ VN.
  - Frontend gọi thẳng bên thứ ba với token dịch vụ nằm trong trình duyệt.
  - **Prod chạy code không có trong git** (bundle sửa 06/10, commit cuối 29/07). Kéo code đang chạy về trước khi deploy bản git đè lên.
  - Bí mật đã vào git thì xoá tệp là chưa đủ, phải thu hồi.

## 6. Đọc tệp CAD `.dwg`

Build LibreDWG 0.14 từ nguồn; khoảng 6–8 phút cho tệp 20 MB. Năm bẫy:
1. Hình học nằm trong block lồng: lớp ngoài 7.551 đối tượng, bung đệ quy ra 3,2 triệu.
2. Không đo trần RAM trước thì OOM giữa chừng.
3. VIEWPORT không đáng tin để chia tầng; phải phân cụm không gian.
4. Chữ trộn Unicode, TCVN3, VNI: `Ê` (U+00CA) trùng mã TCVN3 của "ấ". Chỉ map 45 mã có bằng chứng, và chặn chuỗi đã là Unicode.
5. CSS `font:` shorthand trong SVG reset `font-size`, làm nhãn biến mất.

## 7. planport (proxy LLM cục bộ): số đo tối ưu 12/11

| Ca đo | Trước | Sau |
|---|---|---|
| 1 request 60 MB: RSS sau 2 s | 294 MB | 69–70 MB |
| 4 request 60 MB cùng lúc: đỉnh | 834–1.043 MB, không trần | 430–489 MB |
| SIGTERM khi client gửi chậm | không bao giờ thoát | thoát sau 300 s (trả 408) |
| 60 MB qua Gemini: CPU | khoảng 3,0 s | khoảng 1,5 s |
| ca 413 trên bộ live: RAM đỉnh | 268 MB | 15 MB |

- **Năm sửa:**
  1. Đọc body cấp sẵn theo Content-Length, nhưng chỉ khi đã giữ chỗ cho body lớn.
  2. Tối đa 2 body > 8 MiB cùng lúc.
  3. `debug.FreeOSMemory()` sau khi nhả chỗ.
  4. Hạn đọc body 5 phút.
  5. Refresh token lỗi tạm thì 30 s sau mới thử lại.
- **413 phải đọc bỏ body trước** (tối đa 2× trần) rồi mới trả lỗi; trả 413 ngay thì client urllib bị Connection reset. Có `Expect: 100-continue` thì trả ngay được.
- **Lỗi do chính bản sửa gây ra:** cấp sẵn bộ đệm theo Content-Length khai báo, nên 30 client khai 8 MiB làm RSS từ 7 lên 250 MB. Sau khi sửa còn 9 MB.
- **Không sửa, kèm lý do:**
  - upstream thật là HTTP/2;
  - `json.Decoder` tệ hơn ở body 10 MB;
  - `sc.Bytes()` chỉ tốn khoảng 27 µs mỗi sự kiện;
  - semaphore theo provider là quá tay khi chỉ có 3 client.
- **Vận hành:**
  - cổng 18080; bắt buộc trường `provider`; gọi từ trình duyệt (có `Origin`) trả 403;
  - `tools`, `response_format`, `max_tokens`, `temperature`, `top_p` bị BỎ QUA mà vẫn trả 200;
  - **máy khởi động lại thì planport KHÔNG tự bật**; lệnh bật tay và mẫu crontab `@reboot` nằm trong README của repo planport;
  - tệp token Codex dùng chung với app, nên hai bên refresh đua nhau có thể làm văng đăng nhập.

## 8. Công cụ và sự cố

**Đổi tài khoản Claude, 4 bẫy**
1. Đừng symlink tệp credential: đo 08/09, mỗi lần refresh tạo inode mới nên symlink bị phá. Dùng `cp`, hoặc symlink cả thư mục.
2. `save` tài khoản đang dùng trước khi `use` tài khoản khác, vì refresh token xoay vòng.
3. Bản backup để lâu sẽ chết; phải xoay thử định kỳ.
4. `~/.claude.json` giữ `oauthAccount` (chưa kiểm).

Thư mục quyền 700, tệp 600; không commit, không rsync đi.

**Sự cố lộ bí mật lên nhà cung cấp (ZCode, 09/11)**
- Agent chạy `cat` hay Write vào tệp bí mật thì bí mật nằm trong context gửi lên nhà cung cấp. Đếm trong DB: 93 lần, 19 token OAuth khác nhau.
- Xoá tệp trên máy không thu hồi được khoá đã gửi lên.
- Thứ tự gỡ: chuyển luật ra → tắt app → sửa `mimeapps.list` → xoá dữ liệu → gỡ gói. Core dump sinh ra lúc tắt app có thể chứa token.

## 9. Học kỹ thuật

- **4 ô Known/Unknown là cơ chế học, không phải bảng chấm.** Ô "tưởng biết mà sai" là ô đắt nhất; bước PHÁ làm lộ nó. Hỏi: "vỡ rồi thì ai báo lỗi đầu tiên?" Trả lời "không ai" là vừa tìm ra một ô như vậy.
- **Nhịp 6 ngày:** VA CHẠM → ĐỌC CÓ ĐÍCH → LAB → PHÁ → DỰNG LẠI → KỂ. Đọc 15 %, làm 85 %.
- **Khuôn cho mỗi khái niệm:** nói cho dễ (vấn đề trước, thuật ngữ sau) → chỗ đắt → trong dự án (`file:dòng`) → chạy → thấy gì (số) → chốt một câu. Khoảng 10 khái niệm mỗi ngày.
- **Độ sâu phân tầng:** kiến thức nền dừng ở Mid · lõi nghề Mid+/Senior · hạ tầng Senior · mượn cách nghĩ của Senior.
- **Lộ trình học Go** (đo trên 1.313 tệp, 244.947 dòng Go thật):
  - construct dùng nhiều nhất: json tag 6.140 · `context.Context` 5.910 · pointer receiver 4.975 (value receiver chỉ 246, tỉ lệ 20:1);
  - tài liệu hiện có: dạy đủ 35 %, dạy sơ 34,1 %, bỏ trắng 31 %;
  - còn thiếu: `switch`, iota, rune/byte, strconv, JSON Unmarshal, method set value-vs-pointer, `errors.As`, generics, panic/recover, go.mod, toàn bộ concurrency.
