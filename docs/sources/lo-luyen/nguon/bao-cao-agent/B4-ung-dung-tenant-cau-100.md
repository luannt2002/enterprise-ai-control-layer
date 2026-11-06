# B4 — ứng dụng + tenant tham chiếu (cầu chatbridge · WIN gen/g7run/winrun/winreport/kiemca/d5probe · so-than · fixtures)

Nguồn: main `/home/luannt/application/opensource/enterprise-ai-control-layer` (f24c0e9) — trích `tệp:dòng`; w-prov `/home/luannt/application/opensource/eais-wt/w-prov` — trích `[w-prov] tệp:dòng`.
Chỉ đọc (Read), không build/test/chạy. Gắn `[ĐỌC]` = thấy trong mã; `[SUY RA]` = suy luận; `[ĐO]` = từ lệnh grep/wc/git tôi vừa chạy.
Luật 4/5 của brief: phần w-prov chỉ mô tả cơ chế (không thuật ngữ nghề / mã vật tư / tên khách), không tên nhà cung cấp model.

---
## 1. Bảng phủ

Danh sách 24 tệp = 7.689 dòng `[ĐO: wc -l]`. Tất cả đọc từ dòng 1 tới dòng cuối bằng Read (tệp 1077 dòng `g7run/main.go` đọc một lượt `limit=1100`).
w-prov: `git diff HEAD -- cmd/chatbridge tenants scripts simulations` → 7 tệp đổi (620+/56−), chỉ `cmd/chatbridge` + 1 script sh; `tenants/`, `simulations/`, `scripts/cong` KHÔNG đổi ở w-prov `[ĐO]`. 6 tệp mới không-test (1.460 dòng `[ĐO]`) đọc trọn.

| tệp | dòng | đọc trọn? | w-prov |
|---|---|---|---|
| cmd/chatbridge/answer.go | 429 | có | SỬA (+90/−) — đọc bản main trọn + diff |
| cmd/chatbridge/bridge.go | 586 | có | SỬA (+345) — đọc bản main trọn + diff |
| cmd/chatbridge/contract.go | 554 | có | SỬA (4 dòng: `Context`, `truncate` max(0,…)) — diff đọc trọn |
| cmd/chatbridge/fetch.go | 195 | có | không đổi |
| cmd/chatbridge/main.go | 273 | có | SỬA (+133) — diff đọc trọn |
| scripts/cong/so-than/main.go | 265 | có | không đổi |
| simulations/fixtures/fixtures.go | 154 | có | không đổi |
| tenants/construction/win/d5probe/main.go | 610 | có | không đổi |
| tenants/construction/win/g7run/evidence.go | 563 | có | không đổi |
| tenants/construction/win/g7run/main.go | 1077 | có | không đổi |
| tenants/construction/win/g7run/systems.go | 732 | có | không đổi |
| tenants/construction/win/gen/base.go | 155 | có | không đổi |
| tenants/construction/win/gen/cmd/gen/main.go | 30 | có | không đổi |
| tenants/construction/win/gen/files.go | 202 | có | không đổi |
| tenants/construction/win/gen/generate.go | 66 | có | không đổi |
| tenants/construction/win/gen/manifest.go | 42 | có | không đổi |
| tenants/construction/win/gen/tenant.go | 289 | có | không đổi |
| tenants/construction/win/gen/variants.go | 158 | có | không đổi |
| tenants/construction/win/gen/world.go | 232 | có | không đổi |
| tenants/construction/win/kiemca/main.go | 102 | có | không đổi |
| tenants/construction/win/winreport/cong/main.go | 150 | có | không đổi |
| tenants/construction/win/winreport/main.go | 129 | có | không đổi |
| tenants/construction/win/winrun/canary.go | 330 | có | không đổi |
| tenants/construction/win/winrun/winrun.go | 366 | có | không đổi |
| **MỚI ở w-prov** `[w-prov] cmd/chatbridge/tep.go` | 426 | có | MỚI |
| `[w-prov] …/kho.go` | 239 | có | MỚI |
| `[w-prov] …/kiem_so.go` | 77 | có | MỚI |
| `[w-prov] …/luot.go` | 165 | có | MỚI |
| `[w-prov] …/ngu_canh.go` | 220 | có | MỚI |
| `[w-prov] …/tung_cau.go` | 333 | có | MỚI |

Quy mô cầu `[ĐO: cat … | wc -l]`: main 5 tệp không-test = 2.037 dòng; w-prov 11 tệp không-test = 3.969 dòng (+1.932, gần gấp đôi). Test: main 5 tệp 4 nhóm; w-prov thêm `sua_tier_test.go` 1.002 dòng + `tep_test.go` 358 dòng.

---
## 2. Sổ cái từng tệp

### 2A. cmd/chatbridge — cầu webhook (bộ não thứ hai)

**main.go** (273) — cấu hình + khởi động. `config` :72, `loadConfig` :108 (đọc `EAIS_CHATBRIDGE_*`, lỗi → `errors.Join`, thoát 2 :235), `serve` :254, `main` :230.
- Gọi: là `package main`; chạy từ bin. Bất biến: `MODE` ∈ {llm,eais} :189; `EAIS_ROOMS` chỉ với `MODE=llm` :200 (MODE=eais cho mọi phòng cùng tenant); `EAIS_FALLBACK_LLM` cần phòng EAIS :210; khoá phòng chỉ chữ số không số 0 đầu :162 (vì `answererFor` bỏ số 0 đầu rồi mới tra); `IMAGE_ROOMS` cần `IMAGE_HOSTS` + MODE=llm :183-188.
- Tắt: `Shutdown` HTTP rồi `drain` :267-272 (thứ tự có chú thích vì sao :251-253).
- Bẫy: mọi lời dặn mặc định (prompt) nằm trong mã :36-67 (không ở pack/.env) — "bộ não" chứa chính sách trả lời.
- **[w-prov]** +133 dòng: thêm lời dặn đường tệp/kho/hội thoại :71-103 (`defaultFilePrompt`, `defaultFileKhoPrompt`, `defaultConvPrompt`, `expertFormatNote`), cấu hình `FILE_*`, `CHAT_DB_URL`, `HISTORY_DB_MESSAGES`, `FILE_ROOM_WINDOW`, `TURN_LOG_DIR`, `KHO_K`, `LLM_PROVIDER`; mở pool DB chat :334; `EAISEvidenceURL` suy từ `EAIS_URL` bằng cắt hậu tố :310.

**bridge.go** (586) — lõi cầu: nhận → xếp hàng → worker → bộ trả lời → callback. `accept` :228, `admit` :329, `worker` :362, `process` :388, `deliver` :431, `callback` :466, `drain` :517, `answererFor` :114.
- Gọi: `serve`→`b.handler()` :211. Bất biến: 202 ngay sau khi `admit` (hàng đợi có trần → 503 :258); chống trùng theo `request_id` tới `expires_at` :344; không bao giờ gửi callback sau `expires_at` :481; SSRF callback: https hoặc http loopback-số + danh sách host:port :287-309, không theo 3xx :96; không log câu hỏi/`request_id`/`callback_url` :220-221.
- Bẫy: câu trả lời RỖNG → KHÔNG gửi gì và `wg.Done` :409-412 (im lặng có chủ ý, đếm bằng log `empty`); EAIS lỗi → `busyAnswer`, KHÔNG rơi về model :408 + README.
- **[w-prov]** +345 dòng: `answererFor` :121 tách `textAnswererFor` :150, thêm đường tệp/hội thoại vào `imageAnswerer` (:192 `ask`, :389 `roomFiles`, :418 `imageCodes`); `process` :643 gọi `enrich` :659 và thay câu "chỉ gọi bot" bằng chữ các tin trước :661-664; `writeTurn` ở mọi lối thoát (drop/expired/empty/deliver).

**answer.go** (429) — hai bộ trả lời. `llmAnswerer` :96 (`askWith` :113 → `once` :147: POST chat-completions, thử lại 429/5xx ≤3 lần :128), `history` :202 (RAM, trần byte/hội thoại/TTL), `eaisAnswerer` :288 (`ask` :313 POST `/v1/ask`, KHÔNG thử lại; `fallback` :373 cầu lai), `looksSecret` :401, `defuse`/`labeled` :81/:92 (nhãn người nói chống giả mạo).
- Bất biến: `fallbackOutcomes` :299 chỉ {OUT_OF_SCOPE, INSUFFICIENT_EVIDENCE}; `fallbackRoutes` :303 chỉ {RAG, REJECT}; `historyRoutes` :308 chỉ {RAG, REJECT, CLARIFICATION}; model chỉ được hỏi khi `verdict.pass` :379 (S9 đã thông qua) và không có chuỗi giống bí mật :377; câu > 2000 ký tự không gọi EAIS :314.
- **[w-prov]** :25-30 `modelTimeout` 60→600 s, `eaisTimeout` 45→690 s (khớp `askTimeout` 30→660 s ở w-prov `cmd/eais/server.go:65` `[ĐO]`); `chatRequest` thêm `provider`, `reasoning_effort`; `askWith` đổi chữ ký nhận `modelCall` + `hist` :146, ghi "gọi model" + nhật ký lượt; `history()` :122 có thể đọc lịch sử từ DB chat.

**contract.go** (554) — hợp đồng webhook. `decodeInbound` :125 (đọc token tay, từ chối trường lạ/khoá trùng), `parseAttachments` :199 (phần tử sai bị BỎ, không 400), `validate` :276, `imageURLs` :94, `fitCallback` :369, `splitParts` :424 (bỏ markdown, chia tin ≤10), `dropCallTag` :470, `callOnly` :507, `refersToImage` :525.
- Bất biến: `maxBody` 256 KiB :36; tin ≤16384 byte ×≤10 tin, thân callback ≤60 KiB :43-47; id chỉ chữ số ≤32 :337; `expires_at` ≤24h :49.
- Bẫy: `refersToImage` & `callOnly` là nhận diện bằng từ điển ngắn (chú thích `shortcut:` :524) → lọt cách nói khác.
- **[w-prov]** thêm `inbound.Context` :72 (không đến từ webhook); `truncate` không panic khi limit<4.

**fetch.go** (195) — tải ảnh chống SSRF. `newImageFetcher` :49 (Control của dial chặn IP không công khai SAU phân giải :51-56), `publicIP` :77, `nonPublic` :70, `hostOK` :92, `fetch` :107, `get` :128, `webpSize` :175.
- Bất biến: https cổng 443 :130; không theo 3xx :62; loại nhận theo byte (`DetectContentType`) :157 không theo Content-Type; trần byte và tổng điểm ảnh cả lượt :32; không proxy :58.
- w-prov: không đổi, nhưng `tep.go` dùng lại `hostOK`/`publicIP`/`imageSize`.

**[w-prov] tep.go** (426) — đường TỆP: tải rồi rút chữ. `fileFetcher` :44 (THEO chuyển hướng ≤3 bước, mỗi bước lại khớp `FILE_HOSTS` :61-66), `extractText` :113 (zip→docx/xlsx, `%PDF`→chạy ngoài `pdftotext` :139, UTF-8 thuần), `docxImages` :157 (ảnh dán → `[ẢNH n]`), `fileAttachments` :379, `fileImageURIs` :406.
- Gọi: `bridge.go` `[w-prov] :192+`. Bất biến: giải nén có trần 40 MiB/phần :33,:211; 60.000 ký tự/lượt :34; ≤20 ảnh :35. Bẫy: gọi tiến trình ngoài `pdftotext` (:139) từ dữ liệu người dùng; `maxFileRunes` cắt đuôi nhưng có ghi chú trong khối chữ (bridge.go :280-290).

**[w-prov] kho.go** (239) — tra kho qua EAIS `POST /v1/evidence`. `khoQueries` :62 (mã sản phẩm bằng regex :37 + dòng giống câu hỏi trong tệp), `khoFetch` :116 (song song 2, thử lại 3s/8s khi 503/429 :201), `khoBlock` :156 (chia đều theo hạng, trần 40.000 ký tự), `evidence` :206.
- Bất biến: lỗi một câu → bỏ câu đó, lượt tiếp tục :4-5; cùng token `/v1/ask`. Bẫy: `khoParallel=2` là hiệu chỉnh theo hạn mức dịch vụ phía sau (:28 "đo 02/11: 3/23 câu lỗi") — hằng số không có test.

**[w-prov] kiem_so.go** (77) — "S9 thu nhỏ" của cầu. `unverifiedNumbers` :32 (cụm số+đơn vị trong câu trả lời mà không có trong chữ tệp/kho/câu hỏi/lịch sử), `unverifiedNote` :67.
- Bất biến: KHÔNG chặn, chỉ thêm 1 dòng cuối; RỖNG khi lượt có ảnh :68 (đã đo báo động giả). Bẫy: danh sách đơn vị :14 viết tay theo ngành.

**[w-prov] luot.go** (165) — nhật ký lượt JSONL (`TURN_LOG_DIR`, quyền 600 :146). `newTurn` :95, `turnOf` :105, `do` :108, `writeTurn` :123 (che `traces.Sanitize` câu hỏi/trả lời/câu tra :126-129).
- Bẫy: `do` nhận mutex để lượt từng câu song song; tên tệp ghi theo `start` (ngày) không theo giờ ghi.

**[w-prov] ngu_canh.go** (220) — đọc DB ứng dụng chat (pool chỉ-đọc `default_transaction_read_only`, `statement_timeout` 5s :53-54). `enrich` :60 (tin trích + tin cùng người hỏi trong 5 phút → `attachments`/`Context`), `roomStore` :110 + `pgRoom` :146 (lịch sử phòng 24h, tệp của người hỏi), `historyMessages` :185.
- Bất biến: tenant lấy từ chính tin gọi bot không từ payload :123; `looksSecret` lọc từng tin lịch sử :200. Bẫy: 3 chuỗi SQL :25,:124,:136 không có test chạy (xem §5).

**[w-prov] tung_cau.go** (333) — đề nhiều câu (A5) + nhận diện hội thoại trỏ ngược (A4). `examQuestions` :32, `wantsAnswers` :49, `backRefMatch` :64 (regex mạnh/yếu :56-58), `perQuestion` :77 (kho một lần → mỗi câu 1 lời gọi model song song 3 :22), `relatedTo` :269, `codeChunks` :241.
- Bất biến: đề 3–20 câu :23,[w-prov] bridge.go:338; ngân sách byte/câu từ trần callback :143; câu vượt thì cắt và GHI RÕ :189. Bẫy: `stopSyllables`/`asciiViet` :257,:291 là danh sách gõ tay (chú thích `shortcut:`), quyết định mã nào "liên quan" câu nào.

### 2B. scripts + simulations

**scripts/cong/so-than/main.go** (265) — so THÂN test giữa hai cây (F-034). `run` :40, `docCay` :134 (go/parser tách khai báo mức gói của `*_test.go`), `dayToken` :222 (so dãy token, bỏ comment/định dạng), `docCoY` :245 (tệp "đổi có chủ ý").
- Gọi: `scripts/cong/cong.sh:33` CHỈ khi `CONG_MOC` đặt `[ĐO: grep]`. Bất biến: rỗng ≠ xanh :52; mục khai mà không đổi = THỪA → đỏ :122; mã thoát 0/1/2. Bẫy: khoá = "thư mục + tên", hai gói p/p_test cùng thư mục nối thân (:133).

**simulations/fixtures/fixtures.go** (154) — nạp fixture yaml đã đóng băng vào kho bộ nhớ. `LoadDirectory` :65, `LoadFacts` :95 (đổi về đơn vị chuẩn bằng `rt.Normalizer.Convert` :125; kiểm miền `inRange` :142), `decode` :51 (`KnownFields(true)`).
- Gọi: 11 tệp test (grep): `core/pipeline/*_test.go`, `tenants/construction/*_test.go`, `evals/rag/s4_test.go`, `observability/traces/steps_real_test.go`. KHÔNG có mã không-test nào gọi `[ĐO]`. Bẫy: gói không có `_test.go` riêng — hành vi `inRange`/trùng id/cha mất tích chỉ được kiểm gián tiếp (§5).

### 2C. tenants/construction/win/gen — sinh "thế giới" dữ liệu giả (tất định)

**world.go** (232) — `loadWorld` :91 (`KnownFields(true)`: trường lạ bị chặn), `validate` :115 (id tenant/bản ghi duy nhất, nguồn ∈ `knownSources` :21, `expect`↔`reason` khớp :148, `format` xlsx chỉ cho phiếu kho :154, pdf chỉ cho báo cáo ngày :157). `idOK` :111 chặn dấu phân cách đường dẫn (id thành tên thư mục).
**base.go** (155) — dữ liệu nền. `profiles` :14 (`functional` 40 thiết bị × 30 ngày; `smoke` 400 × 365), `baseProjects` :34 (PRJ-F01…4, không bí danh), `baseEquipment` :44 (FX-001…), `checkBaseNames` :65 (nền không được trùng id/tên/bí danh/mã nguồn của world), `genBase` :113.
- **Hạt giống:** `genBase` rút đúng 6 số ngẫu nhiên mỗi (ngày, thiết bị) theo thứ tự cố định :122-127 (lít 300–2000, `fault`, `hasERP`, `erpGap` 0–20, `sensorGap` 0–59, `strange`) kể cả khi không dùng → seed quyết định toàn bộ. Tỉ lệ lỗi chỉ ở phiếu kho: thiếu lượng 2%, mã lạ 1%, đơn vị kg 0,5% :104-108 ("tham số giả lập").
**generate.go** (66) — `Generate` :17: `rand.NewPCG(seed, 0x57494e)` :55 cho tenant ĐẦU TIÊN (chỉ nó có nền :52-56; tenant sau = canary cách ly); dọn đúng phần sở hữu (`manifest.json`, `variants`, thư mục tenant) :33-41; bỏ trống các ngày xuất hiện trong world :43-46,[base.go:117].
**tenant.go** (289) — `writeTenant` :96, `renderWorld` :131 (bản ghi world render KHÔNG ngẫu nhiên, đúng theo `raw`), `render` :155 theo nguồn, `codeOf` :208 (bảng mã từng nguồn; tổng hợp/hoá đơn dùng mã phiếu kho), `slipColumns` :226 (3 dạng raw), `sentAt` :200 (giờ cố định theo thứ tự trong ngày), `writeSmall` :252.
**variants.go** (158) — biến thể metamorphic (CONTRACT §4): 4 biểu diễn phiếu kho (csv/xlsx/json/csv gõ tay) + 4 cách viết tin nhắn; `writeVariants` :61; chốt cứng `chat.Raw == chatVariantTexts[0]` :70 (world đổi chữ thì lỗi).
**manifest.go** (42) — mục manifest `obsEntry`/`quarEntry`; `entryFor` :26, `baseEntry` :35 = ĐÁP ÁN của cổng G1.
**files.go** (202) — ghi csv/json/xlsx/pdf; PDF cố định ngày tạo, bỏ nén, sắp danh mục :186; font từ `WIN_FONT_DIR` hoặc đường dẫn hệ thống :177 (bẫy môi trường); `jsonArray` xả định kỳ 64 KiB :86.
**cmd/gen/main.go** (30) — cờ `-world -out -profile(functional) -seed(42)` :14-17.
- Ai gọi (grep `[ĐO]`): test `gen`, `winrun`, `g7run`, `cmd/eais/helpers_test.go`, `execution/commands/bochay_test.go`; script `scripts/{scale-smoke,demo-m4,chay-giu-lai,chay-thu,cong/win-so}.sh`; `winreport/cong/main.go:65`.
- Bất biến: cùng world+profile+seed → cùng byte (TestDeterministic); mã gen KHÔNG mang tên tenant (world.go:4).

### 2D. tenants/construction/win/g7run — cổng G7 VALUE (EAIS vs baseline, cùng một model)

**main.go** (1077) — `run` :340, `build` :698, `verdict` :152, `gatePass` :545, `smoke` :608, `preflightReal` :282, `stopBeforeModel` :241, `contractDeviations` :248, `canonEndpoint` :184, `nameCanaries` :1010, `world.texts` :1050.
- Bất biến: model/endpoint "hợp đồng" chỉ nhận khi KHỚP băm sha256 ghim trong mã :93-96,:99,:109 (đổi `.env` không đổi được mốc); `-budget` ≤ 15 USD và phải dương (kể cả NaN) :344; lượt có thể tốn tiền (không model giả, không loopback) bị kiểm TRƯỚC lời gọi đầu :402-406; có hệ cổng bị chặn thì dừng trước model :424; `-out` phải rỗng/không tồn tại :471(evidence.go).
- **`scorerFrozen = false`** :71 ⇒ `verdict` :158 luôn ra "CHẶN" mã 2 cho mọi lượt chính — G7 hiện KHÔNG thể ĐẠT bằng thiết kế (ADR-0007 chưa chốt).
- Gọi: không ai import (là `package main`); test `g7run_test.go`, `luot_that_test.go`, `hop_dong_env_test.go`.
**systems.go** (732) — các hệ so: `sysEAIS`, `sysB1`, `sysB2Plus`, `sysB2`, `sysB2PP`, `sysB2Oracle` :33-41; `gateSystems = {b2plus, b1}` :46. `paragraphPlus` :123 (B2+: đoạn có dự án+bí danh+mã nguồn), `domainRules` :134 (B2″: luật thẩm quyền/dung sai sinh máy móc từ `metrics.yaml`), `readRawRows` :210 + `directLLM` :654 (B1: entities.json + MỌI tài liệu + bản ghi thô trong `b1_window` của ca; 1 lời gọi model/câu; không chuẩn hoá/truy xuất/lọc quyền), `oracleRAG` :580 (đoạn vàng theo `truth.record_ids`; chỉ báo cáo), `perCaseNumbers` :508.
**evidence.go** (563) — bằng chứng thô: `askRecord` :44, `path()` :72 (đường tất định: câu KHÔNG gọi model so đủ route/outcome/ứng viên/xung đột/trích dẫn; câu CÓ gọi model chỉ so route), `evidenceSink` :81 (tiền = usage×bảng giá, chạm trần thì `budgetGateway` :156 chặn), `invalidRuns` :312 (>2% câu lỗi gọi model ⇒ lượt VÔ HIỆU), `unstablePaths` :244, `pilotK` :301, `writeEvidence` :478, `newManifest` :524 (băm tệp đầu vào, git rev + cờ bẩn).

### 2E. tenants/construction/win/winrun · winreport · cong · kiemca · d5probe

**winrun/winrun.go** (366) — `Run` :123: nạp → G1 (`checkG1` :302: manifest↔bộ nạp theo từng khoá, cờ ước lượng :342) → G1 metamorphic (`checkVariants` :250) → chạy `pipeline.Ask` với `models.Extractive` (model giả tất định) :189 → bộ ca `evals.RunWin` :226 → G6 phát lại `ask.Replay` :235 → (tuỳ chọn) canary. `now = ref+10h` :190.
**winrun/canary.go** (330) — kho chung nhiều tenant (`sharedStore` :108, đọc chỉ thấy tenant trong ctx :131-167), `deriveCanaries` :220 (token chữ-số riêng của tenant khác + canary tên), `newCoRun` :268, `scan` :300, `result` :305 (ghép lần hỏi↔ca theo thứ tự; lệch số ⇒ lỗi :312). Từ chối cùng PG ngay đầu `Run` :127.
**winreport/main.go** (129) — in báo cáo; thoát 0 iff G1 sạch + variants sạch + mọi ca đạt + `WinGateCounts` rỗng + replay sạch và `Decisions>0` + canary không rò :89-121. Không có test riêng.
**winreport/cong/main.go** (150) — cổng CI: dựng `gen`+`winreport` TỪ CÂY ĐANG KIỂM :64-73, chạy 4 bộ ca (`cases-independent`, H1, H3, H4) :29, so tên ca đỏ với `do-moc.txt` (30 dòng: H1 8, H3 12, H4 10 `[ĐO]`). `cham` :96: không có dòng `TỔNG` hoặc tổng 0 ⇒ đỏ; số tên đọc được ≠ (tổng−đạt) ⇒ đỏ (khuôn in đổi); đỏ mới ⇒ đỏ; hết đỏ ⇒ chỉ nhắc xoá. Gọi: `scripts/cong/cong.sh:27`, `.github/workflows/ci.yml:95` `[ĐO]`.
**kiemca/main.go** (102) — kiểm ĐỊNH DẠNG tệp ca, KHÔNG in kỳ vọng/câu hỏi (cho bộ giữ lại); chỉ in số ca theo lớp và lỗi định dạng; id ca trùng giữa tệp ⇒ lỗi :82.
**d5probe/main.go** (610) — chương trình đo của người soát độc lập D5 (đầu tệp :4-8: "không phải công cụ được bảo trì"); câu hỏi và đáp án dẫn xuất viết cứng :65-75,:451-474,:518-556; không test; không ai gọi (`go run` tay).

---
## 3. Luồng

### 3.1 Cầu chatbridge — đường đi của MỘT tin nhắn

Chung (main): `serve`→`handler` bridge.go:211 → `webhook` :222 → `accept` :228 [xác thực Bearer so băm :233,:276 → Content-Type :236 → đọc thân ≤256 KiB :239 → `decodeInbound` contract.go:125 → `validate` :250 → `callbackAllowed` :254 → `admit` :257 (chống trùng + hàng đợi)] → 202 :271 → `worker` :362 → `process` :388 [quá hạn → bỏ :394; `dropCallTag` :399; ctx hạn = expires_at − 5s :400; `answererFor` :401; `ask` :402; `splitAnswer` :404; `fitCallback` :414; xin chỗ gửi :421] → goroutine `deliver` :431 → `callback` :466 (thử lại 429/5xx tới expires_at) → `a.delivered` (ghi lịch sử RAM) :436.

`answererFor` main bridge.go:114 — chọn đường (thứ tự ưu tiên):

| # | điều kiện | bộ trả lời | gọi gì | VÀO lõi EAIS? |
|---|---|---|---|---|
| 1 | có ảnh `kind=image` & phòng ∈ IMAGE_ROOMS :115 | `imageAnswerer` :147 | tải ảnh :173 → model có ảnh :183 | **KHÔNG** (kể cả phòng EAIS) — không S0–S10, không vết EAIS, không S9; thay bằng nhãn "không từ tài liệu" |
| 2 | `callOnly` :119 | `fixedAnswer` | không gì | KHÔNG (câu cố định) |
| 3 | `refersToImage` :122 | `fixedAnswer` | không gì | KHÔNG (câu cố định) |
| 4 | phòng ∈ EAIS_ROOMS :125 | `eaisAnswerer` answer.go:313 | `POST /v1/ask` :318-334 | **CÓ**: toàn S0–S10 nằm TRONG EAIS; cầu chỉ thấy `answer, trace_id, outcome, route, verdict.pass` :357-365 |
| 4b | (4) + EAIS_FALLBACK_LLM + outcome ∈ {OUT_OF_SCOPE, INSUFFICIENT_EVIDENCE} + `verdict.pass` + route ∈ {RAG, REJECT} + không giống bí mật :350,:373-396 | `fallback` | model, lời dặn chung + nhãn "kiến thức chung" | **LAI**: có đi qua EAIS (trace_id vẫn trả :351) nhưng câu CUỐI do model; vết EAIS không ghi việc đó (chỉ log "dự phòng" của cầu) |
| 5 | còn lại, `MODE=eais` bridge.go:98 | `eaisAnswerer` (llm=nil) | `/v1/ask` | CÓ |
| 6 | còn lại, `MODE=llm` (mặc định) :132 | `llmAnswerer` answer.go:101 | model + lịch sử RAM | **KHÔNG** (không gọi EAIS) |

Chỗ tất định: hợp đồng/giải mã/SSRF/chống trùng/chia tin/cắt byte/chọn đường (regex `callOnly`, `refersToImage`, `looksSecret`) — không model. Chỗ gọi model: `llmAnswerer.once` answer.go:147 (đường 1,6,4b); chỗ gọi mạng ngoài: callback `post` :533, tải ảnh fetch.go:128, `/v1/ask`.

**Vòng lõi (main):** đường 1, 2, 3, 6 và chân dự phòng của 4b. Chỉ đường 4/5 và phần EAIS của 4b đi qua S0–S10. [ĐỌC]

### 3.2 [w-prov] — cùng khung, thêm các nhánh đi vòng lõi

`process` `[w-prov] bridge.go:643`: **mọi phòng** (kể cả ngoài FILE_ROOMS) khi `CHAT_DB_URL` đặt đều gọi `enrich` :659 (SQL chỉ-đọc vào DB ứng dụng chat) → có thể THÊM `attachments` (tệp/ảnh người hỏi gửi trước, `relation=recent/quoted`) và `Context` (≤5 tin chữ) vào việc; nếu tin chỉ là lời gọi bot + có Context ⇒ **thay `Question` bằng chữ các tin trước** :661-664 (rồi `answererFor` :665 coi đó là câu hỏi — kể cả đi `/v1/ask`).

`answererFor` `[w-prov] bridge.go:121`: `urls`=ảnh (nếu phòng ∈ IMAGE_ROOMS), `files`=tệp (nếu ∈ FILE_ROOMS); `convBy`=`backRefMatch` :135 (đối chiếu/đính chính/trước đó…) khi FILE_ROOMS + `FILE_ROOM_WINDOW`>0 + có `roomStore`. Nếu có ảnh HOẶC tệp HOẶC conv ⇒ `imageAnswerer` (một bộ chung cho cả ảnh/tệp/hội thoại), ngược lại `textAnswererFor` :150 (= bảng 3.1 dòng 2–6). Conv mà không có tệp nào ⇒ `a.next` (đi như câu thường, thường là EAIS) :139-141,:197-203.

`imageAnswerer.ask` `[w-prov] :192` các nhánh (đều **KHÔNG** qua `/v1/ask`, tức không S4–S9):
- ảnh+tệp: `looksSecret(câu)` :226 → giữ chỗ `imageSlots` (hết chỗ ⇒ lỗi ngay) → `img.fetch` → với mỗi tệp: `files.get` (tep.go:79) → `extractText` (tep.go:113) → `fileImageURIs` (tep.go:406) → dựng khối `[TỆP «tên»]…[HẾT TỆP]` :275-290.
- phòng EAIS + tệp: `imageCodes` :418 (1 lời gọi model đọc mã trong ảnh) → `addKho` :303 → `khoFetch` (kho.go:116) → **EAIS `/v1/evidence`** = `pipeline.Ask.Evidence` (S1 kiểm tenant + S2 chuẩn hoá + S6 truy xuất; KHÔNG S4/S8/S9; KHÔNG lưu vết lượt — `[w-prov] core/pipeline/evidence.go:10-13`, `cmd/eais/server.go:282-286`) → khối `[TÀI LIỆU KHO…]` cho model.
- đề nhiều câu (≥3 và ≤20 câu "Câu N", câu gọi bot đòi trả lời, không trỏ ngược) :338 → `perQuestion` (tung_cau.go:77): mỗi câu 1 lời gọi model (song song 3).
- một lượt còn lại :364 `askWith` (lời dặn chuyên gia + effort + lịch sử).
- sau sinh :375-381 `unverifiedNumbers` (kiem_so.go:32) thay S9: chỉ ghi chú, không chặn, im khi có ảnh.
- đường hội thoại (conv) :319-330: `roomFiles` :389 (DB) + lịch sử DB (`history` answer.go:122 → `ngu_canh.go:185`) + `addKho` nếu phòng EAIS và có tệp.

Nhật ký lượt (`luot.go`): mọi đường ghi một dòng JSONL có đường/lý do/kho/model/số chưa đối chiếu — đây là "vết" của cầu, KHÔNG phải vết P8 của EAIS (comment `shortcut:` ở `cmd/eais/server.go:286` thừa nhận chưa có vết P8 cho `/v1/evidence`).

**Vòng lõi (w-prov):** ảnh, tệp, hội thoại có tệp, đề nhiều câu, lời gọi "mã từ ảnh", câu chỉ-gọi-bot-bị-thay-bằng-Context (rồi tuỳ phòng), chân dự phòng EAIS, và mọi phòng MODE=llm. Chỉ câu CHỮ ở phòng EAIS (không ảnh/tệp/trỏ ngược) đi nguyên vẹn S0–S10. [ĐỌC] Số bộ trả lời gọi model trực tiếp không S9 tăng từ 2 (ảnh, dự phòng) lên 5 (+ tệp, từng câu, hội thoại) + 1 lời gọi phụ (mã từ ảnh). [SUY RA từ bảng]

### 3.3 WIN — thế giới giả → đo

`world.yaml` (do người soạn, KHÔNG đọc ở đây) → `gen.Generate` generate.go:17 → thư mục dữ liệu: `manifest.json` (đáp án G1) + thư mục từng tenant (csv/xlsx/json/jsonl/pdf/md + `acl.json`) + `variants/` → `winrun.Run` (ingest thật `ingestion.Ingest` → `checkG1` → `Extractive` model → `RunWin` → replay) hoặc `g7run` (cùng dữ liệu, model THẬT). Tất định: gen (PCG seed + thứ tự cố định), `checkG1`, `cham` của cong, `unstablePaths`; ngẫu nhiên: chỉ model thật trong g7run (k lượt để lộ chập chờn :512).
Quyết định "WIN": (a) `TestWinRatchet` — ratchet theo `passing.txt` + danh sách lệch cờ ước lượng đã biết, skip nếu thiếu `pdftotext` (`winrun_test.go:21-23`); (b) `winreport/cong` — ca ĐỎ so TÊN với `do-moc.txt`; (c) G7 — EAIS phải thắng CẢ B2+ lẫn B1 (gatePass main.go:545) và không lượt vô hiệu.

---
## 4. Cổng chứng minh (chỉ lướt tên, KHÔNG đọc thân)

**cmd/chatbridge main** — 92 test `[ĐO: grep -c ^func Test]` (anh 21 · bridge 50 · cau_lai 11 · goi_bot 6 · lich_su_kho 4):
- hợp đồng/giải mã/trần: TestGiaiMaChat, TestCauHinh, TestKhoaVao, TestChiaTin, TestCatCauTraLoiTheoTran, TestThanCallbackTrongTranBenChat, TestJSONKhongThoatHTML, TestNhanGiaBiVoHieu, TestCauHoiDai, TestAnhPhanTuSaiBiBo.
- an ninh/SSRF: TestCallbackSSRF, TestCallbackKhongTheoChuyenHuong, TestAnhIPCongKhai, TestAnhChanIPSauPhanGiai, TestAnhTai, TestAnhWebpCo.
- độ bền/tắt/thử lại: TestCallbackThuLai, TestCallback429*, TestCallbackNhipLuiCoTran, TestTatCauHuyGuiLaiVaDem, TestTatKhiConViecTrongHangDoi, TestSauDrainKhongNhanViec, TestTranDongThoi, TestTranChongTrung, TestHetHan, TestHangDoiBoViecQuaHan.
- định tuyến/không rơi về model: TestDinhTuyenTheoPhong, TestPhongEAISLoiKhongRoiVeModel, TestPhongEAISSoKhongDauVanDiEAIS, TestCauLaiBangChanTri, TestCauLaiEAISLoiKhongGoiModel, TestCauLaiCauCoBiMatKhongRaModel, TestGoiBot*, TestAnhUuTienHonCauCoDinh.
- riêng tư/log: TestKhongLogNoiDung, TestMessageIDChiLogSauKiem, TestAnhLogKhongNoiDung, TestLichSuKhoBangChanTri (route số liệu không vào lịch sử).
- **w-prov thêm** (`[ĐO]`): `sua_tier_test.go` 24 (đường hội thoại, từng câu, kho, số chưa đối chiếu, nhật ký lượt, lịch sử DB giả: TestTraTungCau*, TestDuongHoiThoai*, TestRefersBack, TestRelatedTo, TestSoChuaDoiChieu*, TestNhatKyLuot*, TestLichSuPhongDB, TestKhoChiaDeu, TestKhoK, TestLoiDanChuyenGiaVaEffort, TestMaTuAnh, TestCodeChunks) + `tep_test.go` 9 (TestRutAnhTrongDocx, TestRutChuTep, TestTaiTepChuyenHuong, TestTepCuaSoThoiGian, TestTepModelNhanChu, TestCauHinhTep, TestKhoQueries, TestTepKho, TestTepKhoThuLai) + `bridge_test.go` +1 (TestLLMProviderTuyChon).

**gen** (generate_test.go, 12): TestDeterministic (băm cả cây + đối chứng seed khác), TestManifestCoversEveryRecordBothWays, TestManifestAgreesWithFileContent (đọc lại tệp bằng thư viện chuẩn, không dùng bộ nạp), TestKeyComparerCatchesDrift, TestGoldenCases, TestPDFVietnameseReadable, TestEmptyFilesStillCreated, TestBaseData (tỉ lệ lỗi theo khoảng ‰, lệch ERP 0–20), TestSmokeProfile, TestBaseDataLeavesWorldProjectTotalsUntouched, TestVariants, TestGenerateRejectsBadInput.
**g7run** (37 = 28+3+6): TestGatePass, TestVerdictChiDatKhiDuDieuKien, TestDryRunIsNotEvidence, TestHopDongG7TuMoiTruong, TestMocHopDongKhongDoiBangCauHinh, TestGiaoThucNgoaiHopDongBiTuChoiTruocLoiGoiModel, TestLuotThatTuChoiTruocLoiGoiModel, TestEndpointTonTienVietKhacVanBiKiemTruoc, TestThuKhoiTonTienKiemTruoc, TestLuotChinhThieuHeCongBiTuChoi, TestBudgetCapStopsCalls, TestRunNganSachVaTepBam, TestProviderOutageMakesRunInvalid, TestUnstablePathsAndCosts, TestFlakyAndPilotK, TestDirectLLMRawRowsAndWindow, TestOracleRAG, TestPerCaseNumbers, TestNameCanaries, TestDomainRules, TestBuildTuChoiPrincipalLaVaIdTrung, TestBangChungKhongGhiBiMatTrongURL, TestEvidenceDirAndWindowGuards, v.v.
**winrun** (12): TestWinRatchet, TestWinTrenPG, TestG1RatchetChanDuoc, TestLoadKnownApproxSaiDang, TestCheckG1BatDuocLech, TestCheckG1SoCoUocLuong, TestCheckVariantsBatDuocLech, TestCanaryHaiTenantSachVaGiuNguyenCauTraLoi, TestCanaryDoiChungDuong (đối chứng dương: kho cố ý rò → phải đỏ), TestCanaryQuetMoiPhanCuaCauTraLoi, TestCanaryDoiChungDuongDanhBa, TestCanaryTuChoiCungPGTruocMoiTacDungPhu.
**winreport/cong** (1): TestChamCongWin (7 tình huống: đúng mốc, đỏ mới, cùng mã khác bộ, hết đỏ, không TỔNG, tổng 0, khuôn in đổi). **kiemca** (3): TestKiemCaDungDinhDang, TestKiemCaBaoLoiKhongInNoiDung, TestKiemCaTepHong. **so-than** (1 test thật: TestBaoDoiThanKhiGiuTen; `grep -c` ra 7 vì có `func Test…` nằm trong chuỗi raw làm tệp nguồn giả). **fixtures**: không có `_test.go`. **winreport/main.go, d5probe, g7run… `main` của cmd/gen**: không test riêng.

---
## 5. Phép phá cho lò luyện (chỉ ghi, chưa chạy — mọi "nên đỏ" là `[SUY RA]` từ tên test + dòng bảng đã lướt)

### cmd/chatbridge (main)
1. `answer.go:303` thêm `"SQL_QUERY": true` vào `fallbackRoutes` → câu số liệu bị hỏi model (vi phạm D-RAG-08). Nên đỏ: `TestCauLaiBangChanTri` (cau_lai_test.go:79-81 có hàng `INSUFFICIENT_EVIDENCE|SQL_QUERY/CALCULATION/HYBRID_RETRIEVAL` kỳ vọng giữ câu EAIS).
2. `answer.go:379` bỏ nhánh `!out.Verdict.Pass` → model nhận câu mà S9 đã cản. Nên đỏ: `TestCauLaiBangChanTri` (hàng verdict.pass=false — chưa xác minh hàng cụ thể; kiểm: `grep -n 'false' cau_lai_test.go:59-127`).
3. `bridge.go:119` đưa `callOnly` lên trước nhánh ảnh (:115) → "@bot + ảnh" nhận "chưa xem được ảnh". Nên đỏ: `TestAnhUuTienHonCauCoDinh`.
4. `fetch.go:79` bỏ `|| a.IsPrivate()` → tải ảnh từ IP riêng. Nên đỏ: `TestAnhIPCongKhai`.
5. `bridge.go:298` cho `http` tới host không loopback → SSRF callback. Nên đỏ: `TestCallbackSSRF`.
6. `bridge.go:409` đổi `len(parts) == 0` thành gửi busyAnswer → câu rỗng thành câu bận. Nên đỏ: `TestTraLoiRongKhongGuiCallback`.

### cmd/chatbridge ([w-prov] phần mới)
1. `[w-prov] kiem_so.go:68` bỏ `|| withImages` → gắn dòng "chưa đối chiếu" cho lượt có ảnh (báo động giả đã đo). Nên đỏ: `TestSoChuaDoiChieu` (sua_tier_test.go:559 kiểm đúng `unverifiedNote(…, true) == ""`).
2. `[w-prov] tung_cau.go:143` bỏ `/len(exam)` ở ngân sách byte → tổng callback vượt 60 KiB → 4xx bên chat không gửi lại ⇒ mất cả đề. Nên đỏ: `TestTraTungCauTranCallback`.
3. `[w-prov] bridge.go:338` bỏ `&& !back` → câu "đối chiếu" bị coi là lệnh trả lời đề. Nên đỏ: `TestDuongHoiThoai` hoặc `TestTraTungCau` (chưa xác minh cái nào có ca này).
4. **LỖ:** `[w-prov] ngu_canh.go:53` xoá `default_transaction_read_only` (bỏ chế độ chỉ-đọc của pool vào DB ứng dụng chat) → không test nào bắt: `grep read_only|statement_timeout|openChatDB *_test.go` = 0 dòng `[ĐO]`; test dùng `roomStore` giả (sua_tier_test.go:24).
5. **LỖ:** `[w-prov] ngu_canh.go:25-41,124-133,136-144` ba chuỗi SQL (cột/điều kiện `conversation_id`/`message_status`/`message_seq`) và `[w-prov] bridge.go:661-664` (thay câu chỉ-gọi-bot bằng Context) — `grep` tên `enrich|b.db|Context:` trong `*_test.go` w-prov = 0 `[ĐO]`. Đổi `m.message_status = 1` thành `<> 1` (lấy cả tin đã thu hồi) hay bỏ `AND m.conversation_id = q.conversation_id` (lấy tin phòng khác) không test nào đỏ.
6. **LỖ (hiệu chỉnh):** `[w-prov] kho.go:28` `khoParallel` 2→4 (đo 02/11 gây 429) — test chỉ đặt lại `khoRetry`, không `khoParallel` `[ĐO]`.
7. **LỖ:** `[w-prov] luot.go:126-129` bỏ `traces.Sanitize` khi ghi nhật ký lượt (câu hỏi/trả lời/câu tra vào tệp 600) — chưa tìm thấy test nói đến Sanitize ở luot (kiểm: `grep -n Sanitize *_test.go`; `TestNhatKyLuot`/`TestNhatKyLuotLo` có thể bắt — chưa đọc thân).

### gen
1. `base.go:122` đổi `300 + IntN(1701)` thành hằng số/giá trị âm → dữ liệu nền sai miền. **LỖ:** `grep` `\b300\b|\b2000\b` trong `generate_test.go` = 0 dòng; `TestManifestAgreesWithFileContent` chỉ đòi manifest khớp tệp (cả hai cùng sai vẫn khớp). Tương tự `sensorGap` (:126, 0–59) — chỉ lệch ERP 0–20 được kiểm (:689).
2. `base.go:105` đổi `missingPer1000` 20→200 → ngoài khoảng ‰ cho phép. Nên đỏ: `TestBaseData` (khoảng missing 5–40‰ `[ĐO: dòng 101]`).
3. `generate.go:55` đổi hằng `0x57494e` (dòng sau của PCG) — cùng seed vẫn ra cùng byte giữa hai lần → `TestDeterministic` vẫn XANH (chỉ so hai lần chạy với nhau, không so với golden byte). Đó là LỖ phụ: không có tệp băm vàng (golden hash) của đầu ra seed 42; kiểm: `grep -n sha256 generate_test.go` chỉ cho `hashTree` cục bộ.
4. `tenant.go:208` bỏ nhánh `excel_summary/invoice → warehouse_slip` của `codeOf` → hoá đơn/tổng hợp mang mã sai. Nên đỏ: `TestManifestAgreesWithFileContent` / `TestGoldenCases` (mã theo bảng) — chưa đọc thân.
5. `world.go:148` bỏ ràng buộc `quarantined()==knownReasons[reason]` → manifest mang lý do lạ. Nên đỏ: `TestGenerateRejectsBadInput`.

### g7run
1. `main.go:71` đặt `scorerFrozen = true`. Nên đỏ: `TestVerdictChiDatKhiDuDieuKien` (g7run_test.go:1153-1154 có `if scorerFrozen { t.Error }`) và `TestRunWritesEvidence` (so manifest).
2. `main.go:546` bỏ `len(invalid) > 0` khỏi `gatePass` → lượt vô hiệu vẫn ĐẠT. Nên đỏ: `TestGatePass`.
3. `evidence.go:334` đổi ngưỡng `*100 > 2*` thành `*100 > 20*` → chấp nhận 20% lỗi nhà cung cấp. Nên đỏ: `TestProviderOutageMakesRunInvalid`.
4. `main.go:344` bỏ chặn `budget > contractBudgetUSD`. Nên đỏ: `TestRunNganSachVaTepBam`/`TestEvidenceDirAndWindowGuards` (chưa xác định cái nào).
5. `main.go:93` đổi một byte băm ghim `officialEndpointSHA256` → mọi lượt thành "chạy khô". Nên đỏ: `TestMocHopDongKhongDoiBangCauHinh` (hop_dong_env_test.go:84 so băm hợp đồng với hằng).
6. `systems.go:702` đổi điều kiện cửa sổ B1 (`!r.On.Before(w.from)`) thành mọi hàng → B1 nhận cả kho. Nên đỏ: `TestDirectLLMRawRowsAndWindow`.
7. **LỖ:** `d5probe/main.go` toàn bộ (610 dòng, 0 test) — mọi hằng, đáp án dẫn xuất (:65-75) và câu soạn tay (:451-556) đổi thế nào cũng không đỏ; chủ ý (đầu tệp :7-8) nhưng bảng [0]–[5] của bản soát G7 chỉ tái hiện được bằng chạy tay trên đúng revision.

### winrun / winreport / cong / kiemca
1. `winrun.go:342` bỏ nhánh `o.Value.Approx != r.Approx` → lệch cờ ước lượng không còn bị báo. Nên đỏ: `TestCheckG1SoCoUocLuong`.
2. `winrun.go:283` (`len(got) != 1 || got[0] != want`) nới thành `len(got) < 1` → biến thể trùng quan sát lọt. Nên đỏ: `TestCheckVariantsBatDuocLech`.
3. `canary.go:145` đổi `s.facts[t]` thành gộp fact mọi tenant → rò dữ liệu tenant B sang A. Nên đỏ: `TestCanaryHaiTenantSachVaGiuNguyenCauTraLoi` (kỳ vọng 0 rò) — phụ thuộc rò lộ ra bề mặt câu trả lời; đối chứng dương của repo (`TestCanaryDoiChungDuong`) chỉ bọc `sharedStore` bằng kho rò do TEST dựng chứ không phá `sharedStore` thật.
4. `cong/main.go:109` bỏ kiểm `len(ten) != tong-dat` → khuôn in đổi ⇒ xanh giả. Nên đỏ: `TestChamCongWin` (ca "khuôn in đổi").
5. **LỖ:** `winreport/main.go:89-121` (điều kiện thoát 0: variants, `WinGateCounts`, `Decisions>0`, canary) — không có test cho `main`. Bỏ `&& r.Decisions > 0` (:109) không đỏ. `cong/main.go:78` còn bỏ qua mã thoát của `winreport` (`out, _ := lenh(...)`), chỉ đọc `TỔNG` + tên đỏ ⇒ G1/G6/canary lệch trên bộ H1/H3/H4 KHÔNG làm cổng `cong` đỏ; chỉ `TestWinRatchet` (bộ 117) gác phần này.
6. `kiemca/main.go:82` bỏ kiểm id ca trùng giữa tệp → nên đỏ: một trong `TestKiemCaDungDinhDang`/`TestKiemCaBaoLoiKhongInNoiDung` (chưa xác định).

### so-than · fixtures
1. `so-than/main.go:232` không bỏ dấu chấm phẩy tự chèn → đổi định dạng tạo "đổi thân" giả. Nên đỏ: `TestBaoDoiThanKhiGiuTen` ("TestMotDong tách nhiều dòng", main_test.go:57).
2. `so-than/main.go:122` bỏ đỏ khi có mục THỪA → khai man "đổi có chủ ý" không bị bắt. Nên đỏ: `TestBaoDoiThanKhiGiuTen` (main_test.go:108-109).
3. **LỖ:** `fixtures.go:142-153` `inRange` đổi `c < 0`→`c <= 0` hoặc bỏ nhánh `def.Max` — test duy nhất thấy là `tenants/construction/construction_test.go:237` ("vượt miền", giá trị 400.000.000 xa trần) → biên đúng-bằng-trần không bắt; nhánh `Min` (dưới miền) không có test nhắc tên (`grep "dưới miền"` ngoài mã = 0 `[ĐO]`).
4. **LỖ:** `fixtures.go:86-90` (cha không tồn tại) và `:76-79` (trùng id) — `grep` thông điệp "trỏ cha"/"trùng id" trong `*_test.go` = 0 dòng khớp fixtures `[ĐO]` (chỉ khớp một test khác về rag).

---
## 6. Nợ / bất thường

1. **Chú thích lệch mã — `[w-prov] main.go:69`**: "Viết chung: không tên khách, không ngành" đặt trên `defaultFilePrompt`, nhưng lời dặn dài 7 câu :71-77 mang chỉ dẫn nghề (khuôn trả lời "vì sao" có cơ chế/kiến thức nghề/nêu số, nhắc tới loại tài liệu kỹ thuật của ngành, ánh xạ mã sản phẩm "tên khác" của người hỏi). Cũng `defaultFileKhoPrompt` :86 (thứ bậc thẩm quyền tài liệu) và `imageCodePrompt` `[w-prov] bridge.go` (đọc mã nguyên liệu trong ảnh). Cầu = ứng dụng nên không vi phạm §16 (cấm nhánh theo tenant ở lõi), nhưng "viết chung" là lời hứa mã không giữ. `[ĐỌC]`
2. **Bộ não thứ hai**: ngoài EAIS, w-prov cầu mang một dây chuyền hoàn chỉnh: nhận diện ý định bằng regex (`callOnly`, `refersToImage`, `backRefMatch` tung_cau.go:56-58, `wantsAnswers` :47, `questionLine`/`codeToken` kho.go:33,37), định tuyến (`answererFor`), truy xuất (kho.go + `relatedTo` tung_cau.go:269 với `stopSyllables`/`asciiViet` gõ tay), sinh (5 lời dặn riêng), kiểm (kiem_so.go), vết (luot.go), nhớ (lịch sử DB). Tất cả tương ứng S4–S9+P8 của lõi nhưng không dùng mã lõi. Thước CLAUDE.md §38 "failure cụ thể nào buộc phải có" — trả lời được bằng ca đo 02/11 trong chú thích, nhưng đặt SAI chỗ theo §11 (không ép mọi tương tác qua Ask nhưng S9/vết là bất biến lõi). Quyết định đường đi nào còn ở cầu hay chuyển vào EAIS: ĐỀ XUẤT cho chủ dự án. `[ĐỌC]` ghép `[SUY RA]`.
3. **Lịch sử DB mang cả câu của route số liệu ra model** — chính `[w-prov] main.go:145-147` thừa nhận: "DB không biết route của lượt EAIS … mang cả câu của route số liệu ra model (D-RAG-08)"; giảm nhẹ bằng chỉ bật ở FILE_ROOMS. Nhưng `[w-prov] answer.go` `history()` :122 dùng nguồn DB cho MỌI lời gọi `llmAnswerer` ở phòng đó (kể cả chân dự phòng 4b): tức câu trả lời số liệu của bot ở phòng EAIS+FILE_ROOMS có thể thành ngữ cảnh model. `[ĐỌC]` điều kiện :125 (FILE_ROOMS + `HistoryDBMessages>0`); phòng nào vừa EAIS vừa FILE: `[SUY RA]` có thể.
4. **Mới nghi**: chữ trích từ tệp và `in.Context` đi thẳng vào model KHÔNG qua `looksSecret` — `grep -n looksSecret` ở w-prov chỉ thấy: câu hỏi `[w-prov] bridge.go:226`, lịch sử `ngu_canh.go:200`, dự phòng `answer.go:429`, ghi lịch sử `bridge.go:458` `[ĐO]`. D-RAG-06/KO-5T: "EAIS không gửi câu có chuỗi giống bí mật ra model, cầu cũng không". Cách kiểm: đưa tệp txt chứa chuỗi giống khoá vào `imageAnswerer.ask` với model giả (`tep_test.go:185 TestTepModelNhanChu` cho khung) và xem thân gửi model.
5. **Mới nghi**: `deliver` `[w-prov] bridge.go:739` `a.(fixedAnswer)` — khi `imageAnswerer` giao cho `next` là `fixedAnswer` (conv không tệp + câu chỉ-gọi-bot) thì `a` là `*imageAnswerer` ⇒ trường `câu_cố_định` rỗng; `process` có tính `ra` cho vết (:669) nhưng `deliver` nhận `a`. Hậu quả: đếm tỉ lệ câu cố định thiếu. Cách kiểm: ca conv + `callOnly` rồi xem log "việc xong".
6. **`g7run` KHÔNG THỂ ĐẠT** hiện tại (`scorerFrozen=false` :71 + `verdict` :158): mọi lượt chính kết thúc "CHẶN" mã 2; mã/hợp đồng đã chuẩn bị trước cho bộ chấm v2 (ADR-0007 đề xuất). Đúng thiết kế, nhưng "xanh" không bao giờ xuất hiện nên cổng chưa từng CHO QUA (chỉ từng CHẶN) — CLAUDE.md §1: gate chưa fail/pass cả hai chiều. Test có đối chứng "pass" thật qua `TestGatePass` (hàm thuần), không phải `run` đầu-cuối.
7. **`TestWinRatchet` skip khi thiếu `pdftotext`** (`winrun_test.go:21-23`): im lặng — ratchet vắng mà `go test` vẫn xanh; nhờ `kiem-skip` ở cổng chung (STATUS.md nhắc 4 SKIP có lý do) mới thấy. `[ĐO]` dòng; cổng kiem-skip chưa đọc.
8. **`cong` ≠ `winreport` về phạm vi**: xem §5 winreport #5. Mốc `do-moc.txt` có 30 ca đỏ chấp nhận (H1 8, H3 12, H4 10 `[ĐO]`): "WIN" không phải xanh tuyệt đối trên bộ giữ lại.
9. **`mốc` ghim bằng sha256 trong mã** (`g7run/main.go:94-95`) — đúng ý (đổi phải qua diff) nhưng nguồn gốc băm chỉ có trong `docs/g7/HOP-DONG-G7.md` (không đọc ở đây).
10. **README main lệch mã w-prov**: `cmd/chatbridge/README.md` (main) nói "Thân chỉ có model, messages và max_tokens" và "Tệp `kind=file` hiện bị BỎ QUA"; w-prov `chatRequest` có `provider`, `reasoning_effort` và có đường tệp. README w-prov có sửa 13 dòng `[ĐO: diff --stat]`; chưa đọc nên chưa biết đã đồng bộ chưa.
11. Dead-code có sẵn (chỉ nhắc, không xoá): `d5probe/main.go:595` `_ = sort.Strings` giữ import `sort` dù đã dùng ở :170 — dòng thừa.

---
## 7. Chưa đọc / không chắc

| mục | vì sao | cách kiểm |
|---|---|---|
| Thân test (mọi `*_test.go`) | brief: chỉ lướt tên | đọc test tương ứng khi lò luyện cần phép phá chính xác |
| `evals.CompareG7`, `G7ContentReport`, `G7Counter`, `RunWin`, `ValidateWinSuite`, `DeriveCanaries` | ngoài danh sách B4 (thuộc nhóm evals) — chỉ biết chữ ký/cách gọi | đọc `evals/g7.go`, `evals/runner.go` (nhóm khác) |
| `world.yaml`, `cases-*.yaml`, `passing.txt`, holdout H1/H3/H4, `CONTRACT.md` | dữ liệu; holdout cấm mở | chỉ biết lược đồ qua mã đọc chúng (`world.go:47-89`, `kiemca/main.go:27-35`) |
| `evals/baseline`, `intelligence/models` | ngoài nhóm | `evals/baseline/baseline.go:32 DefaultTopK = 10` đã thấy qua grep |
| Hành vi thật của `pdftotext`, excelize, fpdf | không chạy | `TestPDFVietnameseReadable`, `TestRutChuTep` |
| Có phòng nào vừa EAIS_ROOMS vừa FILE_ROOMS ở bản đang chạy cho khách? | `.env` cấm mở | hỏi chủ dự án / đọc dòng `đang nghe …` ở log lúc khởi động (in cả hai danh sách `[w-prov] main.go:352-355`) |
| `README.md` w-prov và `scripts/dot-bien/n44-doc-so-bang-chu.sh` đổi gì | ngoài danh sách | `git -C w-prov diff HEAD -- cmd/chatbridge/README.md scripts/dot-bien/n44-doc-so-bang-chu.sh` |
| Cơ chế `cmd/eais/server.go` `/v1/evidence` có đếm hạn mức/ACL đúng như comment | chỉ đọc 50 dòng + `pipeline/evidence.go` | đọc trọn `[w-prov] cmd/eais/server.go` (nhóm khác) |
| Số liệu đo trong chú thích (02/11 "0/13 câu", "~365 vs ~930 ký tự", "3/23 câu lỗi") | số của agent/docs khác | = số CHƯA ĐO theo luật; không dùng làm kết luận |
