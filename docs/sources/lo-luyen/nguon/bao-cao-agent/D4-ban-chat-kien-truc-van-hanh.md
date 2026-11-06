# D4 — V4: kiến trúc, vận hành, chi phí, quản trị (vòng ngoài cùng)

> **Người đọc:** chủ dự án (Go/Postgres). Chỉ đọc: không chạy mã, test, SQL hay dịch vụ.
> **Mốc:** EAIS `f24c0e9`, đọc bằng `git -C $E show f24c0e9:<tệp>` (`E=…/opensource/enterprise-ai-control-layer`). Cây `eais-wt/w-prov` (CHƯA commit) chỉ grep 2 dòng. `answer` `b32d05d` (cây sạch). learning-with `19b49fe`. omnihub `9177c8d`.
> **Nhãn:** `[ĐỌC]` tự mở, kèm tệp:dòng · `[SUY RA]` · `[ĐO]` lệnh mình vừa chạy · `[số của repo, chưa chạy lại]`.
> **Viết tắt:** `CL` = `CLAUDE.md` của EAIS tại `f24c0e9` (1.307 dòng, tự đếm) · `CHO` = `docs/CHO-QUYET-DINH.md` · `DD` = `docs/ROADMAP-DAY-DU.md` · `F14` = `notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md` · `lw` = learning-with · `oh/<skill>` = `omnihub/bases/skills/<skill>/SKILL.md`.

---

## 1. Bản chất

1. V3 trả lời được câu "lượt này có đúng theo thước đo này không". Nó không trả lời được bốn câu nằm **ngoài** một lượt: thước đo ấy có phải thứ doanh nghiệp trả tiền không (ai ký), ai được thấy gì (tenant, quyền, chữ nào được rời máy), mỗi việc đạt tốn bao nhiêu tiền và chậm bao lâu ở đuôi, năng lực nào được phép tồn tại. V4 tồn tại vì bốn câu đó là câu về **ranh giới và ngân sách**, không phải về chất lượng `[SUY RA]`.
2. P2 có hai cỡ nhìn, nhưng là cùng một luật. Nhìn **một lượt**: vỏ tất định bọc lõi xác suất (CL:392-420). Nhìn **kiến trúc**: lõi kiểm soát tất định ở giữa, các vai model là module ở rìa, mở sau cổng (ADR-0013, theo 01 §0). Ý chung: thứ máy kiểm được (tenant, quyền, giao dịch, chống trùng, phép tính) phải ở phần tất định, vì chỉ ở đó mới dựng được cổng biết đỏ. Mỗi lần chạm phần xác suất phải trả bốn thứ: tiền, đuôi độ trễ, lỗi bên thứ ba, chữ rời máy `[SUY RA từ CL:394-420, CL:589]`.
3. Cổng năng lực mặc định đóng (CL:855) bắt V0–V3 "trả giá trước": năng lực chỉ được tồn tại khi có ca trượt có tên và trả lời đủ 6 câu (CL:499-506) `[ĐỌC]`.
4. V4 **không** làm câu trả lời nào đúng hơn. Nó cũng không tự sinh ra được người ký độ chính xác, chỉ đòi được (DD:401-408) `[ĐỌC]`.
5. Đây là vòng khép. Số đo của nó (tiền mỗi việc đạt, p99, rò tenant) quay lại quyết định sửa vòng nào bên trong (§5).

## 2. Luồng

### 2a. Một lượt hỏi đi qua V4 (mọi dòng `[ĐỌC]` tại `f24c0e9`)

```
token ─► authed: principal lấy từ tiêu đề, cấm khoá định danh trong thân   cmd/eais/server.go:147-163, :376-378
      ─► S1: tenant của principal == tenant của pack ?                     core/pipeline/ask.go:121-127
      ─► mỗi truy vấn: BEGIN; set_config('eais.tenant_id', $1, true)       platform/pgstore/pgstore.go:78-80
         └ RLS ENABLE + FORCE, đọc GUC                                     db/migrations/0001_win.sql:70-73
      ─► cổng năng lực = 2 chìa: cờ pack VÀ biến môi trường               cmd/eais/app.go:136-165
      ─► lọc chữ rời máy: số liệu · chuỗi giống bí mật · bản chưa duyệt    app.go:596, :605-607; intelligence/rag/semantic.go:64-67
      ─► trần giờ: lượt 30 s ▸ một lời gọi model 10 s, chừa 3 s           server.go:62, :219; app.go:578-581, :599-602
      ─► gọi mạng NGOÀI giao dịch                                         platform/pgstore/vector.go:49-50
      ─► model lỗi / hết giờ ⇒ trích nguyên văn, ghi lý do vào vết        app.go:620-623
      ─► lưu vết TRƯỚC khi giao; lưu hỏng ⇒ không giao                    server.go:251-261
      ─► lưu usage hỏng ⇒ chỉ cộng bộ đếm, VẪN giao                       server.go:319-324
```

- **Danh tính.** Thân yêu cầu mang khoá `tenant`, `principal`, `role`, `scope`, `user`, `token`, `auth` thì bị từ chối (server.go:376-378). Token sai thì trả 401 chung và đếm `Unauthenticated` (server.go:42) `[ĐỌC]`. Chỉ có token dev: thiếu `-dev` thì `serve` thoát với lời "chưa có cơ chế xác thực cho môi trường thật" (main.go:182-185) `[ĐỌC]`.
- **Tenant.** S1 so tenant của principal với tenant của pack (ask.go:123), nên **một tiến trình phục vụ đúng một tenant** `[ĐỌC]`. Đa tenant hôm nay nghĩa là nhiều tiến trình, mỗi tiến trình một pack `[SUY RA]`.
- **RLS theo giao dịch.** `local = true` làm GUC chết cùng giao dịch, nên kết nối trả về pool không mang tenant cũ. Mở pool bằng vai superuser hoặc BYPASSRLS thì bị từ chối (pgstore.go:55-61). GUC chưa đặt ⇒ 0 dòng (`0003_kho_vet_ben.sql:5-6`); tầng app chặn sớm hơn bằng `tenantOf` (pgstore.go:69-72). Lệnh xoá vẫn ghi `tenant_id` tường minh, "không chỉ dựa vào RLS" (vector.go:86-87) `[ĐỌC]`.
- **Hai chìa.** Thiếu cờ pack hoặc thiếu biến môi trường thì vai đó TẮT và có log (app.go:136-137, :150-152, :164-165). "`.env` có khoá không tự gửi tài liệu của pack chưa bật ra ngoài" (app.go:161-162) `[ĐỌC]`.
- **Chữ rời máy.** Câu HYBRID không ra model (app.go:596). Câu mang chuỗi giống bí mật không gửi đi (app.go:605-607). Chỉ bản đã duyệt mới được nhúng (semantic.go:64-67). Lịch sử cho lớp viết lại chỉ nhận lượt route tri thức, vì lượt số liệu mang số nghiệp vụ (ask.go:351-353) `[ĐỌC]`.
- **Thời gian.** Hết hạn hoặc model lỗi thì lượt vẫn giao, bằng câu trích nguyên văn, kèm chú "(dự phòng — lý do)" (app.go:620-623). Tức là "chậm" bị đổi thành "chết có kiểm soát, đếm được" `[SUY RA]`.
- **Chi phí.** `usage_records` giữ: lượt, model, số lời gọi, token vào, token ra, token cache (`0003:58-72`). Bảng **không có** cột tiền, repo không có bảng giá `[ĐỌC]`. `decision_records.total_ms` (`0003:31`) đủ để tính p50/p99 `[SUY RA]`. Route số liệu không gọi model: `[ĐO]` grep `Deps.Model|.Generate(|Rewriter` trong ask.go:483-681 ra 0 dòng; lời gọi model duy nhất của luồng hỏi nằm ở ask.go:792.

### 2b. Một năng lực đi qua V4: roadmap là chuỗi quyết định mở

| # | năng lực | mở | cổng thật đã dùng | cổng trên giấy | chỗ giấy lệch việc thật |
|---|---|---|---|---|---|
| 1 | QUERY S0–S10, route số liệu 0 model | 19/10 | ADR-0001 | W-G7 "thắng RAG đơn giản" | G7 **không thể** qua: `scorerFrozen = false` (`tenants/construction/win/g7run/main.go:69-71`) `[ĐỌC]` |
| 2 | COMMAND C0–C7, đúng 1 lệnh | 22/10, D-RM-04 = A (CHO:36) | "chạy H4 một lần" | cổng gốc "pha trước đạt" (DD:113) | đổi cổng có ghi lại; M4 chưa ra (153/157) `[số của repo]` |
| 3 | REWRITE (viết lại câu hỏi) | 26/10, D-RAG-06 (CHO:177) | 2 chìa + nới test cổng ở `71d0207` | CL:859-860 "rules fail measurable cases"; D-AI-00 (CHO:31) | lý do ghi lại: "học từ một hệ chat đang chạy", **không có ca trượt có số** `[ĐỌC]` |
| 4 | ANSWER S8 | 26/10 quyết (CHO:60), mã ở `9720b78` 27/10 | 2 chìa + nới test | `BEN-THU-BA.md:53` "khi CỔNG TRƯỚC AI đạt"; CHO:39 "Không gọi model trả tiền" | M5 chưa đạt mà vai đã mở; đường (2) làm ở cầu, ngoài EAIS (01 §5.1 A3) |
| 5 | EMBED + RERANK | 30/10, D-RAG-09 (CHO:178), `0684a2f` | 2 chìa + nới test; **có** ca trượt đo được (câu tiếng Việt không chạm tài liệu tiếng Anh) | thêm vế "chờ tenant đồng ý" (CHO:178) | F14:119-122, :134-135: chạy cho tenant thật từ 30/10, "chưa có đồng ý ghi lại của khách" `[ĐỌC]` |
| 6 | trần giờ của S8 | — | 10 s (app.go:579) | — | w-prov: 600 s, lượt 660 s, ghi "02/11 (chủ dự án)" (w-prov `app.go:611`, `server.go:65`); theo F14:16, :122 bot thật chạy bản dựng từ cây này |
| 7 | model quyết định ý định, TOOL / WORKFLOW / AGENT, MCP, cache | chưa | đóng: `FaultCode` (ask.go:318-321); `[ĐO]` grep "cache" ở cmd/eais, rag, pipeline = 0 | CL:859-875 | khớp, đúng chủ ý |
| 8 | xác thực thật, trần tiền | chưa | `serve` chỉ chạy `-dev` (main.go:182-185); trần tiền chỉ có ở `g7run/evidence.go:86-91` | Phase 5; DD:445 "trần 15 USD" cho W-G7 | đường **đã mở** (3–5) không có trần tiền; đường **có** trần tiền (G7) chưa từng mở |

`[ĐO]` Danh sách cho phép của `TestKhongCoDuongGoiModelThat` nới đúng ba lần, mỗi lần một vai: `71d0207` +`NewRewriter`, `9720b78` +`NewAnswerer`, `0684a2f` +`NewEmbedder`/`NewReranker` (`git show <c> -- cmd/eais/unit_test.go | grep '^+.*allowed :='`). Cổng thật là: quyết định của chủ dự án trong CHO, cộng 2 chìa cấu hình, cộng một dòng nới trong test. "Ca trượt có tên" chỉ có ở mục 5.

## 3. Đối chứng

| việc V4 | EAIS `f24c0e9` | `answer` `b32d05d` | OmniHub (skill thiết kế, chưa đối chiếu mã) |
|---|---|---|---|
| tenant | token → principal → S1; RLS theo giao dịch; chặn vai BYPASSRLS | **lấy từ payload, có chủ ý**: "private service… service TIN payload" (`internal/httpapi/api.go:117-119`); RLS theo giao dịch y hệt EAIS (`internal/store/store.go:36-43`) `[ĐỌC]` | `tenant_id = $1` ở mọi câu, lấy từ Actor đã khoá, không từ request (oh/postgres-sql-thuan:26-27) |
| tiền mỗi lượt | chỉ token; không giá; "nhúng / xếp lại của từng lượt chưa tính vào usage" (CHO:178) | tiền model và tiền nhúng **tách riêng**; `nil` = chưa khai giá, khác 0 (`internal/flow/flow.go:111-126`); cột cache riêng vì "rẻ hơn 6,7 lần, KHÔNG miễn phí" (`ingest/migrations/0003_model_pricing.sql:10-11`) `[ĐỌC]` | hạn mức chạm tiền: "một câu lệnh vừa cộng vừa kiểm trần" (oh/design-he-thong:84) |
| cache | 0, cổng đóng (CL:874-875) | khoá cache gồm phiên bản kho + phiên bản prompt (`internal/flow/cache.go:26-31`) `[ĐỌC]` | cache trượt và "không tồn tại" là HAI nhánh (oh/design-he-thong:75) |
| gọi mạng và giao dịch | nhúng ngoài giao dịch (vector.go:49-50) | chưa kiểm | BEGIN → ghi trạng thái chờ → COMMIT → gọi mạng → BEGIN → cập nhật (oh/postgres-sql-thuan:92-93) |

- **`answer` đúng** ở phần đo tiền: tách khoản, `nil ≠ 0`, điểm hoà vốn nhét-trọn/RAG ~23.090 token `[số của repo, chưa chạy lại]`. Đổi lại, nó bỏ cách ly tenant ở cửa vào để đổi lấy sự đơn giản: theo C1 (dòng 246, chưa tự đọc `WORKFLOW.md`), ai tới được cổng là hỏi được bot của mọi tenant. EAIS ngược lại: tenant chặt bốn lớp (token, S1, RLS, chặn vai), còn tiền thì mù một nửa. **Bài học:** đúng tenant và đúng tiền là hai việc V4 độc lập; làm tốt việc này không kéo theo việc kia `[SUY RA]`.
- **OmniHub** viết luật trước khi có mã: L = λ × W (oh/design-he-thong:37-41), trần = p99 × 2–3 (:87), luồng ra chạm tiền mà bộ giới hạn chết thì CHẶN (:85). Đánh đổi: chưa có mã nên luật chưa từng bị phá thử, theo đúng tiêu chuẩn của chính nó (oh/chaos-thu-hong-co-chu-dich:23).

## 4. Hỏng ở đâu, đo bằng gì

**Cái vỡ TRƯỚC (xếp theo thứ tự đoán, kèm cách bác bỏ):**
1. **Trần cứng của bên thứ ba** (số dư, hạn mức theo phút). Cái này **đã vỡ**, không còn là đoán: 4/5 khoá trả 403 "hết số dư" (`docs/viec/2-tra-quy-trinh/BEN-THU-BA.md:31`, 24/10); bên nhúng hết số dư ngày 02/11 và 04/11 (F14:120, :122); quá ~100 chữ/phút thì bị 429 (CHO:178) `[số của repo]`. Mã phân loại được 429 (`intelligence/models/caller.go:106-107`) nhưng phía mình không có trần tiền. Hệ quả: trần do bên kia đặt, và mình chỉ biết khi đã chạm `[SUY RA]`.
2. **W lớn.** Ở `f24c0e9`, W = 30 s mỗi lượt; ở w-prov, W = 660 s. Theo L = λ × W, cùng một tải thì số lượt treo gấp 22 lần. PG không bị giữ vì gọi mạng nằm ngoài giao dịch (vector.go:49-50); S8 nằm ngoài `inTenant` là `[SUY RA]`. Thứ bị giữ là goroutine, kết nối HTTP và RAM. `[ĐO]` grep `semaphore|inflight|LimitListener` trong cmd/eais, pgstore, models ra 0 ⇒ **Mới nghi:** EAIS không có trần lượt đồng thời. Cầu chat thì có `IMAGE_MAX_INFLIGHT`: hết chỗ là trả "bận" ngay, không xếp hàng (`cmd/chatbridge/README.md:40`).
   *Phép đo:* lab "AI chậm" (oh/chaos-thu-hong-co-chu-dich:128-131). Chèn 0 / 200 / 2.000 / 7.000 ms vào MỘT RoundTripper gọi model, rồi đo thông lượng, p99 và số goroutine. Hình dạng nguy nhất: thông lượng phẳng trong khi goroutine tăng không dừng.

**Hỏng âm thầm** ("làm CHẬM nguy hơn làm CHẾT", oh/chaos:36):
- **Tiền mù.** `Embed` và `Rerank` không trả usage (`intelligence/models/embed.go:95`, `:115`) `[ĐỌC]`. Lớp viết lại cộng vào cùng bộ đếm với S8 (app.go:649-660), rồi cả lượt ghi dưới **một** tên model (server.go:319). Kết quả: hai vai, hai mức giá, chung một dòng `[ĐỌC + SUY RA]`.
- **Mất usage.** Lưu usage lỗi thì chỉ tăng `UsageSaveFailed`. Đây là bộ đếm trong RAM, chỉ in ra log lúc TẮT server (server.go:38-44, :319-324). Bị SIGKILL thì mất luôn cả số đếm `[SUY RA]`.
- **Trạng thái trong RAM.** Lịch sử hội thoại "mất khi khởi động lại, không chia sẻ giữa các bản chạy" (app.go:644-645) `[ĐỌC]`. Điều này phạm "bậc 0" (oh/design-he-thong:54-55): chạy 2 bản là có 2 lịch sử.
- **Đồng ý của tenant không có chỗ cho máy kiểm.** `[ĐO]` `git grep -niE 'consent|đồng ý'` trên `*.go *.yaml *.sql` (bỏ test) chỉ ra 2 câu trong ca thể thao ⇒ **Mới nghi:** đồng ý chỉ là chữ trong CHO.
- **Vết không truy về commit.** Bot thật chạy binary dựng từ cây chưa commit (F14:16), nên cột `code_version` (`0003:29`) không trỏ được về mã `[SUY RA]`.

**Lệnh bắt được** (CHƯA chạy, nên là Mới nghi cho tới khi chạy):
- p50/p99 theo route (chạy trong giao dịch đã đặt GUC tenant):
  ```sql
  SELECT route, percentile_cont(ARRAY[0.5,0.99]) WITHIN GROUP (ORDER BY total_ms) FROM decision_records GROUP BY route;
  ```
- **Tiền mỗi việc ĐẠT** = nối `usage_records` với `decision_records`. Tử số có (token). Mẫu số **không có**: `verdict` là của S9 (`0003:24`), không có cột "doanh nghiệp chấp nhận". Vậy là chưa tính được, vì D-RM-03 còn trống.
- **Cổng §19, đủ bốn nhịp** (oh/chaos:27-29): thêm vào cmd/eais một `models.NewAnswerer(x)` với `x` không phải `ServiceFromEnv("ANSWER")` ⇒ `TestKhongCoDuongGoiModelThat` PHẢI đỏ đúng tên; gỡ ra thì xanh lại. Giới hạn đã tự ghi trong mã: "Cổng KHÔNG soát: kết quả hàm dựng được đem đi đâu" (`cmd/eais/unit_test.go:207-208`); cổng của cầu không chặn chuỗi ghép từng mảnh (`unit_test.go:307-308`) `[ĐỌC]`.
- **RLS:** chạy test cách ly dưới vai sở hữu bảng ⇒ PHẢI đỏ (oh/chaos:92-93). `Open` phải từ chối vai BYPASSRLS (pgstore.go:55-61).

## 5. Vòng ngoài cùng nối ngược vào lõi thế nào

V4 không đứng bên ngoài. Mỗi quyết định ở đây là một ràng buộc chạy xuống tận mã của vòng trong:

| quyết định V4 | ép xuống vòng nào, thành cái gì | bằng chứng `[ĐỌC]` |
|---|---|---|
| **Ai ký độ chính xác** (D-RM-03 "Chưa có", CHO:38) | **V3:** chữ "ĐẠT" mất neo; mọi số phải ghi "trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt". Cam kết cả luồng phải tách theo bước vì 0,99⁵ ≈ 95,1 % (lw `quan-it/docs/04-use-case.md:106`, 💡). ⇒ **V1** (S9) và **V2b** (router, truy hồi) mỗi chặng cần chỉ số riêng | DD:408; CL:975-991 |
| **Tenant + quyền từ token** | **V2b:** lọc quyền TRƯỚC khi chấm; IDF chỉ tính trên đoạn người hỏi thấy. **V1:** lịch sử chỉ nhận lượt tri thức. **V2a:** lệnh có bước quyền + ca âm | `intelligence/rag/rag.go:777`, `:787`; ask.go:351-353; CL:701-703 |
| **Chữ nào được rời máy** (bên thứ ba, đồng ý) | **V0:** chọn nhà cung cấp hay model chạy tại máy là quyết định quản trị dữ liệu **trước** khi là quyết định chất lượng. **V1:** lọc bí mật; HYBRID không ra model. **V2b:** chỉ bản đã duyệt được nhúng | CL:832-834 (local embeddings, local inference); app.go:596, :605; semantic.go:64-67 |
| **Trần thời gian (W)** | **V1:** đường lùi thành bắt buộc, không còn là tuỳ chọn: hết hạn ⇒ trích nguyên văn. **V3:** vết phải ghi lý do dự phòng để còn đếm được | app.go:599-623, :622 |
| **Trần tiền, tiền mỗi việc đạt** | **V3:** vòng agent nhân số lời gọi ⇒ đóng. **V2b:** truy hồi lai tốn một lời gọi nhúng mỗi lượt ⇒ chỉ bật theo pack. **V0:** chọn model theo vai qua cấu hình, không lấy "model mạnh hơn" che lỗi | ask.go:318-321; app.go:161-165; CL:1158-1168 |
| **Cổng năng lực (§19)** | Mọi vai model của V0–V3 trong app chỉ tồn tại khi test AST cho phép: một quyết định quản trị hiện ra thành **một dòng đỏ trong CI** | `cmd/eais/unit_test.go:200-218` |
| **P8 truy vết** | Bằng chứng của V3 chỉ có giá trị khi binary truy về được commit. Vận hành (F14:16) có thể phá thứ V3 đã dựng | CL:510-525; `0003:29` |

**Khép vòng.** Số của V4 (p99, tiền, rò) dẫn sang P10: chọn tầng lỗi trước khi đổi model (CL:546-567), rồi sửa ở vòng trong **thấp nhất** đang trượt. Đổi sang model mạnh hơn là cách sửa đắt nhất, vì nó tăng tiền và đuôi độ trễ cho **mọi** lượt, kể cả những lượt vốn đã đúng `[SUY RA]`. Vì vậy bản đồ là một vòng tròn, không phải chồng tầng: vòng ngoài cùng định ra luật chơi cho vòng trong cùng.

## 6. Mindset gắn với vòng

- 🎙 **QIT** (lw `quan-it/docs/04-use-case.md:20`): "nó phải chính xác 100% tại vì cái đó là critical"; (`:22`) "ai là người chịu trách nhiệm". Ứng với D-RM-03 và câu 8 của cổng QuânIT (DD:108).
- 💡 (lw `quan-it/docs/05-rui-ro-dau-tu-ai.md:31-34`, ý người ghi, **không phải** lời QIT): "Chi phí trên mỗi việc được chấp nhận" = tổng mọi lần chạy (kể cả thử lại, người soát, vận hành) chia cho số việc được chấp nhận. 📝 (`:82`): « API compatible không đồng nghĩa behavior compatible. » 💡 (`:125`): model nhỏ cho phân loại / trích / dữ liệu nhạy cảm, model lớn cho suy luận khó.
- 🎬 (lw `quan-it/docs/14-tuong-lai-engineer-thoi-ai.md:130-131`, ý video qua bản ghi, không phải nguyên văn): giải pháp tốn thêm vài nghìn đô hạ tầng mỗi tháng thì còn "tốt" không ⇒ tìm "phù hợp nhất", không tìm "tốt nhất".
- 🎙 **LT** (lw `lauren-tan/docs/01-duong-cong-tin-cay-va-vai-tro-moi.md:75`): "waste a lot of tokens and it's going to be extremely expensive" (khi nhảy cóc lên nhiều agent trước khi có kiểm chứng). 🎙 (`lauren-tan/docs/03-kien-truc-cho-agent-dune-va-5-lop-chan.md:83`): "The first two actually make CI red". Cổng §19 của EAIS thuộc lớp cứng này (test AST); dòng "chờ tenant đồng ý" thì thuộc lớp mềm.
- 💬 **TD** (lw `lauren-tan/docs/07-ket-noi-3-mindset-vao-luong-8-buoc.md:34`, diễn đạt lại): "Câu đã trả lời thì khép lại." Ứng với chuyện hướng đi đổi 8 lần từ 19/10 tới 05/11 (01 §1): D-AI-00 đã trả lời nhưng bị vượt trên thực tế (§2b dòng 3–5), mà không được mở lại thành một câu hỏi mới có ghi `[SUY RA]`.
- **EAIS** (CL:855): "Capability mặc định ĐÓNG nếu chưa có evidence." (CL:880): cổng chưa từng từ chối lần nào thì phải có test âm.

## 7. Năm câu suy luận ngược

1. **Nếu model hoàn hảo và miễn phí, V4 còn cần không?** Còn. Tenant, quyền, sự đồng ý gửi dữ liệu, người ký, truy vết binary đều không phải tính chất của model: "Model không phải: … permission engine … audit log" (CL:379-388). Chỉ phần tiền và độ trễ của V4 nhẹ đi.
2. **Bỏ RLS, chỉ lọc ở app thì vỡ gì?** Một câu SQL quên `tenant_id` là rò chéo tenant mà không lỗi nào ném ra (oh/postgres-sql-thuan:26-30). EAIS làm cả hai lớp (vector.go:86-87), và còn chặn vai BYPASSRLS (pgstore.go:55-61), vì chính RLS cũng hỏng âm thầm khi vai đi xuyên được nó.
3. **Bỏ trần thời gian (W → ∞) thì sao?** L = λ × W vượt mọi bể tài nguyên (oh/design-he-thong:37-41). Không lượt nào "chết" để mà đếm; mọi thứ "vẫn chạy" (oh/chaos:36-37). w-prov đã đi một đoạn trên đường đó: từ 10 s lên 600 s (§2b dòng 6).
4. **Mở năng lực khi chưa có ca trượt có tên thì mất gì?** Mất cách biết năng lực đó có giúp hay không, vì không có nhánh nền chạy trên cùng bộ câu. Ví dụ: D-RAG-06 mở vì "học từ một hệ chat đang chạy" (CHO:177); A/B ở bước 10 cho kết quả tụt từ 20/72 xuống 10/72 (F14:123) `[số của ghi chú]`. CL:499-506 đòi trả lời 6 câu trước khi mở.
5. **Không ai ký SLA thì "ĐẠT" của V3 nghĩa là gì?** Nghĩa là "trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt" (DD:408). Tiền mỗi việc ĐẠT không có mẫu số (`0003:24` chỉ có verdict của S9). Tối ưu chi phí trước khi có người ký là tối ưu một tỉ số chưa xác định `[SUY RA]`.

## 8. Chưa kiểm / không chắc

- Không chạy test, đột biến hay SQL. Mọi chỗ "PHẢI đỏ" ở §4 là đề xuất, chưa phải bằng chứng.
- "S8 nằm ngoài giao dịch" là suy ra từ thứ tự gọi (`answerFallback` không nằm trong `inTenant`); chưa lần hết đường gọi trong ask.go.
- Mấy kết quả grep = 0 (trần lượt đồng thời, cờ đồng ý, cache) chỉ là **Mới nghi**, chưa mở từng tệp. Riêng cầu chat: `[ĐO]` `git grep -nciE 'usage|token_count|input_tokens'` trong `cmd/chatbridge` ra 0 tệp ⇒ nghi chi phí model của cầu không vào `usage_records`. Chưa đọc đường gọi model của cầu.
- w-prov: chỉ grep 2 hằng số. Không đọc diff, không biết dịch vụ nào đang chạy hôm nay.
- Chỗ phân xử "hai nghĩa của chữ lõi" (P2 với ADR-0013) là của mình. ADR-0013:32-37 lấy theo 01 (đã qua soát O4), mình chưa tự mở lại.
- `answer`: giá phải trả khi lấy tenant từ payload là lấy theo C1 dòng 246 (`WORKFLOW.md`), chưa tự đọc. OmniHub: chỉ đọc 3 skill, không mở tệp đáp án.
- Các số 153/157, 20/72 → 10/72, ~100 chữ/phút, 4/5 khoá, ~23.090 token là số của repo hoặc ghi chú, chưa chạy lại.
