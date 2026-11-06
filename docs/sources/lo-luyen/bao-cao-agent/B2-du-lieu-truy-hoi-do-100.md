# B2 — dữ liệu + hiểu câu + truy hồi + đo (sổ cái đọc trọn 100%)

Nguồn: main `/home/luannt/application/opensource/enterprise-ai-control-layer` (commit f24c0e9). Bản chạy cho khách = main + phần CHƯA commit ở `/home/luannt/application/opensource/eais-wt/w-prov` (trích dạng `[w-prov] tệp:dòng`).
Quy ước nhãn: `[ĐỌC]` = thấy trong mã · `[SUY RA]` = suy luận · `[GREP]` = có lệnh grep đã chạy · `[CHƯA CHẠY]` = phép phá chưa chạy (đợt này chỉ đọc, cấm go test).

## 1. Bảng phủ

Đọc bằng tool Read từ dòng 1 tới dòng cuối cho cả 28 tệp (số dòng từ `wc -l` vừa chạy; tổng 10.966 khớp brief). Tệp ở w-prov: đọc bằng `git diff HEAD` (đủ mọi dòng thêm/xoá) cộng bản main đã đọc trọn.

| tệp | dòng (main) | đọc trọn? | w-prov |
|---|---|---|---|
| data/entityresolution/resolver.go | 287 | có | không đổi |
| data/ingestion/bridge.go | 42 | có | không đổi |
| data/ingestion/ingest.go | 459 | có | không đổi |
| data/ingestion/readers.go | 213 | có | không đổi |
| data/ingestion/sources.go | 172 | có | không đổi |
| data/normalization/datetime.go | 563 | có | không đổi |
| data/normalization/decimal.go | 102 | có | không đổi |
| data/normalization/engine.go | 817 | có | SỬA (+17 dòng, file 828) |
| data/normalization/hoi_vi.go | 350 | có | không đổi |
| data/normalization/lexicon.go | 320 | có | không đổi |
| data/normalization/numwords_vi.go | 283 | có | SỬA (+162, file 399) |
| data/normalization/qualifier.go | 294 | có | không đổi |
| data/normalization/text.go | 292 | có | không đổi |
| data/sourceoftruth/catalog.go | 192 | có | không đổi |
| data/sourceoftruth/query.go | 358 | có | không đổi |
| evals/baseline/baseline.go | 124 | có | không đổi |
| evals/cases.go | 120 | có | không đổi |
| evals/g7.go | 902 | có | không đổi |
| evals/mcnemar/main.go | 114 | có | không đổi |
| evals/rag/doc.go | 4 | có | không đổi |
| evals/runner.go | 212 | có | không đổi |
| evals/win.go | 158 | có | không đổi |
| intelligence/intent/intent.go | 2095 | có (3 lượt Read: 1–700, 700–1400, 1400–2096) | không đổi |
| intelligence/rag/pdf.go | 195 | có | không đổi |
| intelligence/rag/rag.go | 1253 | có (2 lượt) | SỬA (+270/−53 cả nhóm; file 1483) |
| intelligence/rag/semantic.go | 377 | có | SỬA (+33; file 400) |
| intelligence/rag/source.go | 356 | có | không đổi |
| intelligence/router/router.go | 312 | có | không đổi |

Tệp mới ở w-prov (`git ls-files --others`): chỉ 4 tệp TEST, không có tệp mới không-test: `data/normalization/cum_so_test.go` (197 dòng), `intelligence/rag/ca_bang_test.go` (160), `intelligence/rag/san_tung_doan_test.go` (155), `intelligence/rag/them_doan_test.go` (248). Chỉ lướt tên hàm test (mục 4). Ngoài tệp mình: `evals/rag/case_study_test.go` sửa 2 chỗ (gọi `pipeline.KnowledgeProbeFor` thay `KnowledgeProbe{...}`).

Phần w-prov này còn đụng ngoài nhóm B2 (không đọc ở đây, chỉ ghi dấu để điều phối): `core/contracts/tenantctx.go` (thêm WholeTables/TableSlots/AdjacentChunks/Answer + Tables/Added/Floored trong RetrievalReport), `core/tenant/meta/meta.go` (cờ pack whole_tables, table_slots, adjacent_chunks, rerank_thresholds.chunk_floor/min_ratio), `core/pipeline/{ask,evidence,du_phong_s4,hoi_thoai}.go`.

## 2. Sổ cái từng tệp

### 2.1 data/entityresolution

**resolver.go** (S3: cụm từ → thực thể)
- Làm gì: so khớp cụm dài nhất trước giữa câu đã chuẩn hoá và danh mục thực thể của tenant; một bí danh khớp ≥2 thực thể thì trả `AmbiguousMention`, không chọn bừa. `Resolve` :49, `Key` :169, `keySpans` :127, `Expand` :225, `Lineage` :251, `MemoryDirectory` :270.
- Ai gọi `[GREP]`: `Resolve` ← `core/pipeline/ask.go:139`, `core/pipeline/hoi_thoai.go:126`, `data/ingestion/ingest.go:312`; `Expand/Lineage` ← `core/pipeline/ask.go:194,487,1742`, `execution/commands/pipeline.go:586`.
- Bất biến/bẫy: (1) vòng khớp đi `n` từ `min(maxLen, còn lại)` xuống 1 (:90) nên "máy xúc 03" thắng "máy 03" thắng "03"; (2) khoá bí danh dedupe theo ID (:63-67) nên một thực thể có hai bí danh trùng khoá không tự thành mơ hồ; (3) ứng viên mơ hồ sắp theo `Key` (:102) để tất định; (4) `Key` (:169-208) và `keySpans` (:127-165) là HAI bản của cùng luật tách (bỏ dấu, tách chữ/số, bỏ số 0 đầu) — comment :125 đòi giữ đúng nhau, không có cơ chế ép (nợ); (5) độ tin cậy luôn 1 (:68), không so khớp mờ (comment :8 nói thẳng); (6) `Lineage` chặn vòng bằng `seen` (:262), `Expand` cũng (:237).

### 2.2 data/ingestion

**sources.go** — ánh xạ nguồn của pack (sources.yaml): kiểu `SourceMap/SourceSpec/FileSpec/EntityList/FreeTextEntity`, mã lý do cách ly (:19-29), `LoadSources` (:85).
- Ai gọi `[GREP]`: `cmd/eais/app.go`, `tenants/construction/win/{winrun,d5probe,g7run}`.
- Bẫy: `KnownFields(true)` (:92) nên khoá lạ trong YAML là lỗi; nguồn chỉ-PDF thì không cần record_id/entity/date/quantity (:148-150), nguồn chữ tự do cần `record_id,text` (:151-153); nguồn có cấu trúc BẮT BUỘC `entity_namespace` (:159); thiếu `free_text_entity` khi có nguồn chữ tự do là lỗi (:163-167); nguồn phải có thẩm quyền trong chỉ số (:121-127).

**readers.go** — đọc 5 định dạng thành bảng cột→chuỗi. `readRows` :38; `PdfToText` :26 chạy lệnh ngoài `pdftotext -layout` (:30); `table` :58; `readPDFLines` :189.
- Bẫy: hàng có ô thừa ngoài tiêu đề gắn cột ảo `rowProblem` (:56, byte NUL đầu để không trùng tên cột) để bộ nạp CÁCH LY chứ không cắt im lặng (:69-78); tệp rỗng không tiêu đề là lỗi dữ liệu (:95-97, :111-113, :209-211); dòng PDF không theo mẫu `<n>. <chữ>` thành bản ghi lỗi khoá `L<dòng>` (:203-206), trừ dòng không-rỗng đầu tiên coi là tiêu đề (:195, :207); `readJSON` chỉ nhận mảng đối tượng (:152).
- Phụ thuộc ngoài `[ĐỌC]`: nhị phân `pdftotext`, thư viện excelize.

**ingest.go** — lõi nạp: mỗi dòng → `Observation` hoặc `Quarantine` (không rơi im lặng). `Ingest` :134, `conformer.add` :198, `freeText` :310, `quantity` :351, `holdResends` :416.
- Ai gọi `[GREP]`: `cmd/eais/app.go:462` (`ingestion.Ingest`), win harness.
- Bất biến/bẫy: (1) tệp cố định khai mà vắng và không `optional` → CẢ lần nạp dừng (:153-155) — chống "nạp thay toàn bộ nên xoá im lặng dữ liệu cũ"; glob được phép chưa khớp; (2) khoá bản ghi trùng → cách ly `duplicate`, bản đầu giữ kết cục (:205-208); (3) vân tay TR2 chỉ cho bản ghi KHÔNG có giờ gửi (:276-283), khoá = loại nguồn+ngày+record_id+chữ chuẩn hoá (không gồm đường dẫn tệp); (4) `holdResends` (:416-459): nhóm theo (chỉ số, thực thể, ngày, số chuẩn, đơn vị), sắp theo (giờ gửi, khoá), so với bản ngay trước (kể cả bản đã bị giữ) và `gap <= 60 phút` (:441, hằng :410) thì cách ly `possible_duplicate`; (5) nhóm nghìn "chưa phân định" bị cách ly thay vì đoán (:392-396), nhóm nghìn chồng tên thực thể cũng vậy (:360-363); (6) cuối cùng sắp theo Key (:170-171) để đầu ra tất định.
- Mới nghi (không có lệnh chứng): `c.last` (kế thừa thực thể, :186, :325-339) cập nhật theo THỨ TỰ DÒNG TRONG TỆP (sau `sort.Strings(paths)` :156) chứ không theo `SentAt`; tin tới lệch giờ trong tệp có thể kế thừa nhầm tin sau. Cách kiểm: tạo jsonl 2 tin cùng người gửi, cùng ngày, tin thứ 2 (theo giờ) đứng trước trong tệp, tin không nhắc thực thể.

**bridge.go** — `LoadDirectory` (:12) ghép bí danh chung + mã theo nguồn thành `MemoryDirectory` cho LUỒNG HỎI; `Result.Facts` (:33) đổi quan sát thành fact (id fact = khoá bản ghi nguồn).
- Ai gọi `[GREP]`: `cmd/eais/app.go:465` (LoadDirectory), `.Facts()` ở `cmd/eais/app.go:500`, win harness.
- Bẫy: duyệt `range codes` (map, :21) làm thứ tự bí danh không tất định; không ảnh hưởng kết quả vì `Resolve` dedupe theo ID và sắp ứng viên theo Key (resolver.go:63,102) `[SUY RA]`.

### 2.3 data/normalization

**text.go** — nền chữ: `NFC`, `Fold` (bỏ dấu), `ToneKey` (khoá giữ dấu, không phụ thuộc chỗ đặt dấu), tokenizer (`tokenize` :133 → Word/Num/Sym/Space, giữ vị trí byte), `matchAliasAt/Prefix` (:245/:255).
- Ai gọi `[GREP]`: 17 tệp ngoài package import `data/normalization` (intent, rag, reliability/validation, core/pipeline, core/tenant, ingestion, entityresolution…).
- Bẫy lõi: LUẬT DẤU (:242-291): đoạn văn bản KHÔNG dấu khớp alias đã bỏ dấu, nhưng chỉ khi CẢ CÂU không có dấu nào (:287 `segHasDiacritic || hasDiacritic(s)`) — "bao" trong câu có dấu không bị đoán thành "báo". Dấu âm chỉ khi sau là chữ số và trước là đầu/khoảng trắng/"(" (:113-126) nên "EX-03", "18-20" không âm. Dấu `.`/`,` thuộc số chỉ khi sau nó là chữ số (:159-165).

**decimal.go** — `parseLocaleNumber` (:30): '.' và ',' cùng có thì dấu cuối là thập phân; một loại ≥2 lần thì nghìn (mọi nhóm đủ 3 chữ số); một lần + đúng 3 chữ số sau và phần nguyên ≠ 0 thì NGHÌN ("4.000"=4000, cờ `ambiguous` khi dấu '.'), phần nguyên 0 thì thập phân ("0.350"=0,35).
- Bẫy: trả `ambiguous=true` chỉ ở dấu '.' (:83); "4,000" kiểu Anh đọc 4000 mà không cờ.

**lexicon.go** — kiểu dữ liệu pack (units, multipliers, terms, abbreviations, codes, label/count nouns) và `Compile` (:121) gom MỌI lỗi lexicon (cấu hình hỏng thì không chạy). Ai gọi `[GREP]`: `core/tenant/pack.go:148`.
- Bẫy: alias trùng giữa hai chủ (đơn vị/hậu tố/thuật ngữ) là lỗi (:132-139); viết tắt tối đa 1 nghĩa mặc định (:242-244); mẫu mã dùng RE2 neo `^` (:253); danh từ nhãn/đếm rỗng bị chặn vì khớp mọi số (:183-197).

**engine.go** — `Normalize` (:62): quét token, ưu tiên mỗi vị trí theo thứ tự: mã pack (:80) → ngày dạng số (:85) → giờ (:99) → ngày chữ "ngày D tháng M" và tương đối (:106,114) → dấu ước lượng (:119) → lượng (:125) → đơn vị-trước-số khi `Layout` (:136) → viết tắt/thuật ngữ (:143-153); rồi `resolveAbbreviations` (:159) và `unitsFromTerms` (:160). Cũng `Convert` (:798), `SpaceGroup/UncertainGroup/GroupSplitsName` (:328-344).
- Ai gọi `[GREP]`: `core/pipeline/ask.go:134`, `hoi_thoai`, `ingest.go:311,352`.
- Bẫy: `Now` zero thì lấy `time.Now()` (:63-65) — gọi quên truyền Now là mất tất định; nhóm nghìn ngăn dấu cách "3 850 lít" luôn gộp một span, nhưng nếu không đứng đầu văn bản thì gắn cờ chưa-phân-định, độ tin 0,5 (:347-353) — trừ `Options.Cell` (:129) cho ô có cấu trúc; ngày chỉ-nhờ-chữ-"ngày" (`Rule` hậu tố ":ctx") bị bỏ khi ngay sau là đơn vị (:86,:177-183); `matchCode` chạy TRƯỚC ngày nên mã pack luôn thắng.
- `[w-prov]` engine.go:+17: (a) `unitOnly` (cụm hàng đứng một mình hay gõ không nhất quán dấu chỉ là số khi đơn vị ngay sau, :249,:278,:308); (b) vòng ghép hàng "100 nghìn tỷ" = nhân tiếp khi hàng sau lớn hơn hàng trước (:287-296). Test mới: `cum_so_test.go` (TestCumSoBoNhan, TestCumSoHangDungMotMinhLaNoiTat).

**datetime.go** — thời gian tất định: `relativeDates` (:29: hôm nay/qua/kia, ngày mai, tuần này/trước, tháng này/trước, năm nay), `matchRelativeDate` (:81), `matchNumericDate` (:135), `matchDayMonth` (:321), `matchClock` (:456).
- Bẫy: "tháng M" không ghi năm → lần gần nhất KHÔNG ở tương lai (:102-107); `dd/mm` cũng lùi một năm nếu ở tương lai (:170-174); cụm CÓ DẠNG ngày mà không có trên lịch ("31/02") trả `bad` với Rule `date:invalid` để Normalize ghi vào `InvalidDates` (P5) thay vì rơi về ngày mặc định (:186-194, `dateLike` :214); "mỗi ngày 3-4 chuyến" không là ngày (`rateWords` :228, `afterDayWord` :232); dính sau mã chữ ("PX-12/10") không là ngày (`gluedBefore` :255).
- Không có: "tuần sau", "tháng sau", "ngày kia" `[ĐỌC]` (danh sách đóng).

**hoi_vi.go** — tri thức ngôn ngữ về câu hỏi: `AsksOf` (:50: kỳ của tần suất / đếm thời gian / "bao lâu"), `Asks.Missing` (:71), `SplitQuestions` (:255: tách câu nhiều ý, tối đa 3, chỉ khi MỌI vế đều có chữ hỏi và đủ 4 token), `ContentWords/CoveredBy` (:324,:338).
- Ai gọi `[GREP]`: `core/pipeline/ask.go:306,757,959`, `hoi_thoai.go:147,315`, `du_phong_s4.go:45,58`.
- Bẫy: "mấy/gì/nào" chỉ tính khi viết có dấu (:224); thà bỏ sót còn hơn tách sai (comment :254).

**numwords_vi.go** — đọc số bằng chữ ("bốn ngàn", "hai trăm năm" = 250 kiểu nói tắt). `lookupNumberWord` (:70), `AmbiguousNumberWords` (:88), `readViNumberWords` (:143).
- Bẫy: "muoi" không dấu mơ hồ giữa mười/mươi quyết theo ngữ cảnh (:173-178); "linh/lẻ" cuối dãy ⇒ colloquial (:276-279); "hai ba" không ghép (:182-185); cờ `colloquial` để cổng phán quyết (ADR-0009) không phán quyết dạng nói tắt (:83-87).
- `[w-prov]` +162: tách `viNumberBase` (map đúng dấu), thêm `readNumberPhrase` (đọc CỤM số theo ngữ pháp: cụm phải có lõi — chữ số/"mười"/"rưỡi" — hoặc là "bare" chỉ gồm hàng như "tỷ", "trăm triệu"; hàng đứng một mình CHỈ là số khi đơn vị ngay sau — `unitOnly`), `runStart` + vòng lùi chặn đọc đuôi một cụm đã bị loại, `typedConsistently` (cụm gõ trộn dấu như "ba tram nghin" bị loại, "sau giờ"/"công ty" không thành số), hàng ghép "hai nghìn tỷ" = 2.000 tỷ (`scale`, nhân cả phần trước), `afterDigits`. `AmbiguousNumberWords` giờ gọi `readNumberPhrase`. Test mới: `cum_so_test.go`.

**qualifier.go** — con số đứng cạnh từ chỉ kỳ/nhãn mà Normalize KHÔNG đọc thành giá trị: `PeriodQualifier` (:75: "ngày 12", "tuần 43", "7 ngày qua", "19 tháng 10"), `LabelContext` (:168), `DashDateAt` (:258), `PeriodWordBefore` (:52).
- Ai gọi `[GREP]`: `intent.go:1022`, `core/pipeline/claim.go:87,138`, `ask.go:991`.
- Bẫy: `labelBefore` (:144) và `countAfter` (:161) là danh sách đóng CÓ chữ nghiệp vụ ("phiếu","ca","đội","tổ","lô","trạm") nằm trong lõi dùng chung — comment :140-142/F-030 giải thích đây là "từ chức năng", từ của ngành do pack khai (xem nợ mục 6); `value > 999` thì không phải khoảng đếm (:125).

### 2.4 data/sourceoftruth

**catalog.go** — danh mục chỉ số (`MetricDef`, `SourceRank`, `DerivedDef`) và `Compile` (:74); `InRange` (:147); `authorityOf` (:185).
- Ai gọi `[GREP]`: `core/tenant/pack.go:178`; importers: pipeline (ask, claim, why), pgstore, commands.
- Bẫy: thẩm quyền chỉ so trong CÙNG chỉ số (comment đầu tệp); nguồn không khai xếp cuối (`1<<20`, :191) nên không bao giờ thắng nguồn đã khai; `aggregate` chỉ `sum|last` (:93); dẫn xuất chỉ cùng đơn vị (:133).

**query.go** — `Catalog.Query` (:66) gom fact theo (thực thể, ngày) rồi theo loại nguồn; chọn nguồn thẩm quyền cao nhất mỗi khoá, lệch quá dung sai thì ghi `Conflict`; ngang thẩm quyền mà lệch → `NeedsReview` và không cộng (:155-158, :165-168); `Total` nil khi còn xung đột (:182-184). `Derive/Compare/combine` (:253,:266,:279), `PeriodKey` (:244), `MemoryStore` (:339).
- Bất biến/bẫy: duyệt nguồn theo `slices.Sorted(maps.Keys(...))` (:116) để thứ tự bằng chứng tái lập; fact sau cùng nguồn trong một ngày CỘNG (nhiều lần cấp = nhiều sự kiện, :201-203); chênh lệch cấp nhóm chỉ tính khi hai vế có CÙNG tập thực thể (:300-302); so sánh các nguồn với `best` chứ không với nhau (:139).
- Mới nghi / LỖ: nhánh `Aggregate == "last"` (catalog.go:93, query.go:169-171, :214) — với nhiều (ngày, thực thể), `total = best.value` của khoá CUỐI theo thứ tự (ngày, thực thể), không phải tổng các thực thể; `grep -rn '"last"'` toàn repo chỉ ra mã + một comment (`nguon_goc_test.go:35`), không test, không pack nào dùng `[GREP]`. Cách kiểm: dựng Catalog có `Aggregate:"last"`, 2 thực thể cùng ngày, xem `Total`.

### 2.5 intelligence/intent

**intent.go** (2095 dòng, đọc trọn) — S4: phân loại ý định bằng LUẬT của pack. Điểm vào: `Compile` (:191), `SetOptions` (:131), `Classify` (:410) → `classify` (:440) → `build` (:638) → `fill` (:787).
- Ai gọi `[GREP]`: `core/tenant/pack.go:196` (Compile), `core/pipeline/ask.go:147`, `hoi_thoai.go:130` (Classify), `router/router.go` (kiểu `Result/Def`), `claim.go`, `scope_redact.go`, `why.go`, `du_phong_s4.go`.
- Luồng một câu (tất định, không gọi model/DB): (1) che mệnh đề NGỮ CẢNH nêu con số đứng trước mệnh đề hỏi (`premiseRanges` :920) và đoạn MỤC ĐÍCH (`backgroundRanges` :883) (:442-446); (2) nghĩa CHƯA HỖ TRỢ (`unsupportedIn` :1182) — thắng mọi thứ, trả `Result{Unsupported, NeedMeaning}` (:455-462); (3) ý định `Alone` bị loại nếu câu còn nội dung khác (:463-470); (4) từ khoá lấy ở mệnh đề hỏi nếu có `FocusMarkers` (:471-478); (5) đếm từ khoá theo luật KHỚP DÀI NHẤT (`keywordHits` :1759: lần khớp nằm trọn trong lần dài hơn không tính) ; (6) thuật ngữ hiểu ngầm (`implicitTerm` :1914); (7) khớp đủ/khớp một phần/yếu (:489-513); (8) không khớp đủ → `NeedTerm`, hoặc ý định chung (`generic` :1602, D-OP-15 a2), hoặc `NeedMeaning`, hoặc ngoài phạm vi (:514-534); (9) ghép data/knowledge → HYBRID (:539-574); (10) `build` chọn ưu tiên cao nhất, CÙNG ưu tiên → hoà → `Ambiguous` (:645-658) — số cụm từ khoá KHÔNG phân xử; (11) `comparison` (:672) xử lý câu so sánh hai chỉ số theo cấu trúc; (12) `fill` điền khe thực thể (`clashing` :1975: ≥2 thực thể khác nhau cùng loại cho khe chỉ nhận một ⇒ khe THIẾU, không lấy thực thể nhắc đầu) và khe thời gian (`distinctPeriods` :2016; nhiều kỳ hay ngày hỏng ⇒ khe thiếu, không rơi về mặc định :829-838).
- Bất biến/bẫy: `Compile` chặn lúc nạp: route ngoài 12 route (:204), route chưa cài (:206 — `installed` :266 chỉ 7 route), route chạm dữ liệu mà không khai capability (:209), ý định không có keywords (:213); `Alone` cho lời chào; cụm báo nghĩa CHƯA HỖ TRỢ chiếm chỗ trong luật khớp dài nhất (`ignored` :761) nên "báo" của "dự báo" không thành từ khoá; `denied/conditional` (:1405,:1434) bỏ qua cụm báo nghĩa trong mệnh đề phủ định/điều kiện; "?" một mình không làm câu thành câu hỏi (:1553-1558); tín hiệu cấu trúc `ValidSignal` (:1458) gồm `stated_value`, `span:<kind>`, `asked_unit:<chiều đo>`.
- Rất nhiều tham số (`Options` :67-127) đều là DỮ LIỆU pack; mã chỉ chứa luật (đúng P12).

### 2.6 intelligence/router

**router.go** — S5: ý định → kế hoạch route. `Route` (:139), `narrow` (:33), `terminalOutcome` (:111), `Settings/ParentType` (:122,:130). `Policy/RoleDef` là bí danh `core/policy` (:19).
- Ai gọi `[GREP]`: `core/pipeline/ask.go:201` (duy nhất), `core/tenant/pack.go` (kiểu).
- Thứ tự bậc kiểm (mỗi bậc ghi `plan.Checked` ĐÚNG lúc xét, :145-148): ý định hoà (:150) → thiếu thuật ngữ (:156) → hỏi lại nghĩa số liệu (kèm kiểm phạm vi mỗi thực thể được nhắc, từ chối nếu ngoài phạm vi ở MỌI nghĩa :162-177) → không ý định nào khớp (route do pack chọn :191) → `narrow` gỡ bí danh mơ hồ → capability của ý định (:213-220), của vế so sánh (:221-230), của phần tri thức (:231-240) → phạm vi dữ liệu từng khe thực thể (:241-252) → thiếu khe bắt buộc (:253-263) → route khai của ý định (:265) → so sánh ⇒ CALCULATION (:271-275) → tri thức khớp kèm ⇒ HYBRID (:276-280).
- Bất biến: quyền và phạm vi do CÙNG một vai thoả (`held := pol.Holding(pr, def.Capability)` :201, Q11) — vai phạm vi rộng mà không có capability không cho vai khác mượn phạm vi; `narrow` chỉ chọn khi đúng 1 ứng viên trong phạm vi/thuộc cha (:78, :65); REJECT → `OutcomeOutOfScope` (:116) còn từ chối quyền gán `PermissionDenied` tại chỗ.

### 2.7 intelligence/rag

**rag.go** (main 1253 dòng) — lõi tri thức: kiểu `Document/chunk/MemoryIndex` (:39,:73,:85), tách đoạn `parseBody` (:203: bảng GFM, tiêu đề → `path`, nhóm câu dẫn + mục con qua `groupList` :310, trần `maxGroup` 1200 ký tự), cổng chất lượng `qualityGate` (:409: mất cột/ô rỗng/bảng chỉ header/tệp không chữ/câu nhắm vào trợ lý AI), `KeepPublished` (:526), phát hiện tiêm lệnh `aimsAtAssistant` (:599), `NewMemoryIndex` (:651), `visible/servable` (:699,:717), `Retrieve` (:755), luật "mục không tồn tại" `missingSections` (:1023), `idfScore` (:1083), `dupText` (:1095), `evidenceOf` (:1108), nạp markdown + front-matter (`LoadMarkdown` :1128, `parseDocText` :1178, `parseFrontMatter` :1229).
- Ai gọi `[GREP]`: `platform/pgstore/pgstore.go:191` (Retrieve qua `Store.Retrieve`), `evals/baseline/baseline.go:91`, win harness; `rag.LoadMarkdown` ← `cmd/eais/app.go:469`; `core/pipeline/ask.go:716` qua interface `KnowledgeRetriever`.
- Bẫy: tenant của principal phải khớp tenant chỉ mục, sai ⇒ `FaultPolicy` (:756); tài liệu ngoài vai/phạm vi "không tồn tại" — không góp thông báo phiên bản nào (comment :751-754); IDF tính CHỈ trên đoạn người hỏi thấy (:787-797) để điểm không lộ tài liệu bị cấm; `MinScore` mặc định 2,0 (:652); hoà điểm theo (mã tài liệu, vị trí dòng) (:893-896); `LoadMarkdown` báo lỗi front-matter sai thay vì công bố lặng lẽ (:1229-1252), BOM/CRLF được xử (:1182).
- `[w-prov]` rag.go (+~270): thêm `wholeTable` + `widen` (đoạn thuộc bảng ⇒ thay bằng CẢ bảng trong trần 60 hàng / 8.000 ký tự, cờ `KnowledgeQuery.WholeTables`), `extend` (đoạn kề trước/sau cùng tài liệu + cùng mục, tối đa n; thêm tối đa n bảng mà ô đầu của một hàng khớp "chỉ tiêu" nêu trong câu hỏi — `labelAsked`), `chunk.pos/path/label`, `evidenceID`, `pathLine`. Mọi đoạn thêm mang điểm của đoạn xếp cuối và đứng SAU các đoạn đã chọn (comment `extend`), nên top-k giữ hạng. Ghi vết vào `RetrievalReport.Added/Tables`.

**semantic.go** (main 377) — truy hồi LAI: `Semantic` (:38), RRF `rrfK = 60` (:52), `hybrid` (:99), `restoreDiacritics` (:299: khôi phục dấu theo CẶP từ liền nhau trong từ vựng của tài liệu người hỏi thấy), `EmbedTexts` (:70: chỉ bản `releasable`).
- Ai gọi `[GREP]`: dựng ở `cmd/eais/app.go:204` (`&rag.Semantic{Embedder: e}`) và gắn vào `pgstore.Store` (`app.go:222`), `pgstore.go:245` copy vào chỉ mục mỗi lần nạp.
- Chi tiết đường truy hồi xem mục 3.2.
- `[w-prov]` semantic.go (+33): `ChunkFloor, MinRatio` (sàn từng đoạn cho ngữ cảnh TRẢ LỜI), vòng chọn top-k "k động" (`len(out)+len(floored) < k`), vết `Floored`, gọi `extend/widen` ở cuối `hybrid`. Tắt mặc định (0). Shortcut ghi trong mã: đường chỉ-cosine (không xếp lại) đi theo thứ tự RRF không theo điểm nên sàn thành lọc; app không đi đường đó vì pack buộc xếp lại.

**source.go** (356) — `Source` interface + `SourceSpec` (kind markdown | files), `Collect` (:130: kiểm CHUNG cả kho: mã@bản không trùng, mọi bản của một mã dùng chung quyền, rồi chạy `qualityGate` MỘT lần), `filesSource` (:229: .md/.txt/.csv/.pdf theo glob, quyền bắt buộc khai), `csvAsTable` (:304), `markHeadings` (:77), `validDoc` (:176).
- Ai gọi `[GREP]`: `Collect/FileKinds/LoadSourceSpecs` KHÔNG có nơi gọi production ở main (chỉ `evals/rag/case_study_test.go:66,83` và `platform/pgstore/knowledge_sql_test.go`); `cmd/eais` nạp tài liệu bằng `LoadMarkdown` (`app.go:469`). ⇒ ở bản chạy thật không dùng nguồn files/pdf (chỉ bộ đo). Cùng kết luận cho `pdf.go`.
- Bẫy: `.md` mới được khai phần đầu (mã/bản/trạng thái), tệp .txt/.pdf/.csv không tự phong mã (:226-228); `ten` khai cho đúng một tệp (:258).

**pdf.go** (195) — `pdfClean` làm sạch chữ `pdftotext`: bỏ số trang (dãy số theo trang ở ≥2 trang), bỏ đầu/chân trang lặp ≥3 trang (giữ lần đầu), nối dòng gãy giữa câu theo `continues` (:171) với ngưỡng "chạm lề phải" = 0,85 × trung vị bề rộng; MỌI dòng bỏ đi được trả lại kèm trang + lý do (không mất chữ âm thầm). Gọi duy nhất từ `source.go:275`. Ngưỡng chọn tay trên 5 PDF (comment :142-159) — `shortcut` ghi rõ.

### 2.8 evals

**runner.go** — `RunWin` (:47) chấm TỪNG ca bằng kỳ vọng nhị phân, không so chuỗi, không dùng model làm giám khảo. Interface `Asker`, `ModelCounter`; `mainNumber` (:164), `ViNumber` (:187).
- Ca ĐẠT ⇔ không có `Problems` (:127). Điều kiện từng mục: route == `Expect.Route` (:69), outcome == `Expect.Outcome` (:72), `value` = SỐ ĐẦU TIÊN mang đúng đơn vị (sau khi cắt ngày) bằng giá trị (so `big.Rat` :180) (:75-79), `contains/not_contains` là chuỗi con theo hoa-thường (:80-89), `candidates` = tập ID hỏi lại bằng nhau (:90-100), `conflict` (:101-109), `model_calls` (:110-117; asker không đếm được thì TRƯỢT), `cited_sources` (:118-126). Principal không có / hỏi lỗi ⇒ vấn đề tiền tố `lỗi: ` (:43,:55,:65).

**win.go** — hợp đồng bộ ca WIN: 8 lớp hỏng `FailureClasses` (:17), 7 route, kết cục; `ValidateWinSuite` (:84); `WinGateCounts` (:133): cổng đếm G6 = ≥100 ca, mỗi lớp ≥5, ≥40% ca độc lập (`independent*100 < 40*len` :154), không trùng mã. `LoadWinSuite` chặn khoá lạ.
- Ai gọi `[GREP]`: `tenants/construction/win/winreport/main.go:101`, `kiemca`, `g7run`.

**g7.go** (902) — cổng G7 VALUE (luật D5 sửa đổi ADR-0005 §5). Điều kiện WIN chính xác xem mục 3.3. Gồm `CompareG7` (:125), `G7ContentReport` (:419: chấm lại cùng câu trả lời theo NỘI DUNG, một tiêu chí cho cả hai hệ), `G7Counter` (độc lập, tự viết bằng regexp — test `TestG7DoesNotImportEAIS` giữ), `McNemarExact` (:322), `wilson` (:345), `DeriveCanaries` (:872).
- Ai gọi `[GREP]`: `tenants/construction/win/g7run/main.go:442,450,498`, `d5probe`, `winrun`.

**cases.go** — nạp/kiểm `cases.yaml` của tenant: 23 khoá bắt buộc (:19), id dạng `(CON|SPT|PLT|RTE)-T-NNN` (:28), entry_type/category/severity hợp lệ; chỉ kiểm HÌNH DẠNG (comment đầu tệp: chưa chạy qua pipeline). Gọi bởi các test `evals/rag/*`, `execution/commands/*`.

**baseline/baseline.go** — đối thủ G7: RAG trần (truy xuất top-k bằng chính `rag.MemoryIndex` + MỘT lời gọi model), KHÔNG lọc quyền, KHÔNG route/ràng buộc claim/hỏi lại/từ chối. `DefaultTopK = 10` (:32) với số đo trong comment (:24-31). Lọc quyền bị vô hiệu bằng ACL `["*"]` + vai `*` (:38,:62,:87). Route luôn RAG; outcome chỉ `RESOLVED` hoặc `INSUFFICIENT_EVIDENCE` theo SỐ ĐOẠN (:113-116), không kiểm câu chữ model.
- `[ĐỌC]`: `New` (:69) KHÔNG gắn `Semantic` ⇒ baseline luôn là truy hồi từ khoá (và `grep Semantic` trong `tenants/construction/win` + `evals/baseline` không thấy chỗ nào gắn). Nếu EAIS bật lai thì hai bên không cùng truy hồi trong G7 — xem nợ mục 6.

**mcnemar/main.go** — CLI so hai `ket-qua.jsonl` của case study bằng McNemar chính xác HAI PHÍA (`evals.McNemarExact`). Ghép theo (Bo, Ma), lần đầu của mỗi câu thắng (:109); câu `KhongCham` ở một trong hai bên bị loại (:69); hai tệp khác bộ câu ⇒ mã thoát 2 (:59-62); không cặp chấm được ⇒ 2 (:81-84).

**rag/doc.go** — chỉ comment gói `ragcases`; mã thật nằm ở các `*_test.go` của gói (không đọc thân ở đợt này).

## 3. Luồng của package

### 3.1 Dữ liệu → hiểu câu (S2 → S5), tất định

```
chữ người dùng
 └ normalization.Normalize (engine.go:62)  [S2, không model/DB/mạng; Now truyền vào]
     Raw = foldLookalikes + NFC (engine.go:584,:67) → tokenize (text.go:133)
     mỗi token: mã pack → ngày số → giờ → ngày chữ/tương đối → ước lượng → lượng (số/chữ+hậu tố+đơn vị) → thuật ngữ/viết tắt
     → resolveAbbreviations (:159, chỗ không phân định ⇒ Ambiguities, không đoán) → unitsFromTerms (:160)
 └ entityresolution.Resolve (resolver.go:49)  [S3; dir.Entities là DB/tệp]
     cụm dài nhất trước; 1 ứng viên ⇒ Entities, >1 ⇒ Ambiguous
 └ intent.Set.Classify (intent.go:410)  [S4, luật pack]
     → Result{Intent | Ambiguous | NeedTerm | NeedMeaning | Unsupported | Unclear, Knowledge, Compare, Why}
 └ router.Route (router.go:139)  [S5; quyền = phần mềm, không phải prompt]
     → RoutePlan{Route, Template, Outcome, Steps, Checked, Narrowed}
```
Gọi `[GREP]` từ `core/pipeline/ask.go:134,139,147,201`. Chỗ KHÔNG tất định hoàn toàn: chỉ `PdfToText` (lệnh ngoài) và `Directory.Entities` (DB). Chỗ có model: không có trong 4 package này (model xuất hiện ở S8 và `Rewriter`/`IntentFallback` trong core/pipeline, ngoài nhóm).

### 3.2 Đường truy hồi (rag): lọc quyền/phiên bản → từ khoá → vector → RRF → rerank → ngưỡng → "biết im"

Tất cả `[ĐỌC]` ở main trừ khi ghi `[w-prov]`.

| # | bước | tệp:dòng |
|---|---|---|
| 0 | vào từ pipeline: `KnowledgeQuery{AsOf, InScope, Topic}` rồi `Retrieve(kctx, pr, qin.Raw, knowledgeK=3)`; câu đã mở viết tắt | `core/pipeline/ask.go:41,713-716` |
| 1 | khóa tenant (sai ⇒ `FaultPolicy`) | `rag.go:756-758` |
| 2 | ngữ cảnh lượt thắng chỉ mục: ngày hỏi `AsOf`, luật phạm vi `InScope` (phát lại lượt cũ ra bản của ngày đó) | `rag.go:759-771` |
| 3 | **lọc quyền**: `visible(d, pr)` = vai ∈ ACL, và nếu có Scope thì CÙNG một vai thoả ACL lẫn phạm vi; không có luật phạm vi thì đóng | `rag.go:776-778`, hàm `:699-714` |
| 4 | **phiên bản**: đếm bản `servable` (đã duyệt/không khai + trong [from,to) tại `today`) mỗi mã ⇒ `serving[id]`; `live[id]` = còn bản chưa bị thay thế | `rag.go:780-783`, `servable` `:717-720` |
| 5 | IDF/df tính CHỈ trên đoạn người hỏi thấy | `rag.go:789-797` |
| 6 | luật "mục không tồn tại" ("Điều 999") ⇒ im ngay | `rag.go:814-817`, `missingSections :1023` |
| 7a | nếu `Semantic != nil && Semantic.MinScore > 0` ⇒ vào `hybrid` ngay (LUẬT "biết im" THEO CHỦ ĐỀ BỊ BỎ, ngưỡng điểm thay thế) | `rag.go:818-820` |
| 7b | luật "biết im" theo CHỦ ĐỀ: ≥ nửa số từ nội dung của chủ đề (trừ từ chung có ở MỌI tài liệu, khi ≥3 tài liệu) không có trong đoạn nào thấy được ⇒ im | `rag.go:829-860` |
| 7c | `Semantic != nil && MinScore == 0` ⇒ vào `hybrid` SAU luật chủ đề | `rag.go:861-863` |
| 8 | (đường từ khoá thuần) điểm `idfScore` ≥ `ix.MinScore` (mặc định 2,0), phân loại đoạn: phục vụ được / thông báo phiên bản | `rag.go:864-888`, `MinScore :652` |
| 9 | sắp điểm giảm, hoà theo (mã tài liệu, dòng); thông báo phiên bản nếu tài liệu khớp nhất không có đúng 1 bản; khử đoạn trùng chữ; cắt top-k | `rag.go:889-922` |

Đường LAI (`semantic.go`, `hybrid` :99):

| # | bước | dòng |
|---|---|---|
| H1 | ứng viên = đoạn của tài liệu thấy được, `releasable` (đã duyệt/không khai — bản nháp/chờ soát KHÔNG được gửi ra nhà cung cấp), và (đúng 1 bản phục vụ được ∧ `servable`) hoặc (nhiều/không bản ∧ còn live — để báo phiên bản) | `:110-117` |
| H2 | không ứng viên ⇒ `Silence` + trả rỗng (nil lỗi) | `:118-121` |
| H3 | THIẾU vector của ứng viên ⇒ **LỖI** `FaultData` "chạy nhúng lại kho", kiểm TRƯỚC khi nhúng câu hỏi (không gửi câu ra ngoài vô ích) | `:123-131` |
| H4 | câu gõ không dấu ⇒ khôi phục dấu theo cặp từ trong từ vựng tài liệu thấy được rồi nhúng câu đã khôi phục (đường từ khoá vẫn chấm câu gốc) | `:134-136` |
| H5 | **embed** câu hỏi (`query=true`); lỗi ⇒ `return nil, err`; số vector ≠ 1 ⇒ `FaultCode` | `:137-143` |
| H6 | cosine với từng vector đã lưu; chiều lệch ⇒ `FaultData` | `:144-150` |
| H7 | **hạng từ khoá**: chỉ đoạn có `kw > 0` VÀ `kw >= ix.MinScore` góp hạng (đoạn khớp yếu không được tính trọn một hạng); cộng `1/(60 + hạng + 1)` | `:169-175`, `rrfK :52` |
| H8 | **hạng vector** theo cosine, cộng `1/(60 + hạng + 1)`; ghi `gate = cosine lớn nhất`, `score = cosine` | `:176-181` |
| H9 | sắp theo RRF; hoà ⇒ (mã tài liệu, bản, dòng) | `:182`, `order :152-168` |
| H10 | nhóm xếp lại = `Pool` (0 ⇒ 30) đoạn đầu theo RRF | `:183-187` |
| H11 | **rerank** (nếu có): lỗi ⇒ `return nil, err`; số điểm ≠ số đoạn ⇒ `FaultCode`; xếp lại theo điểm; `gate = điểm đoạn đầu` | `:188-205` |
| H12 | **ngưỡng + biết im**: `gate < Semantic.MinScore` ⇒ `Silence` + rỗng | `:206-213` |
| H13 | đoạn đầu thuộc tài liệu không có đúng 1 bản ⇒ trả `*VersionNotice` (xung đột / không bản hiệu lực) thay cho đoạn | `:214-220` |
| H14 | top-k: bỏ đoạn không phục vụ được, khử trùng chữ, `len(out) < k` thì nhận; `Confidence` = `x.score` (điểm rerank; nếu không rerank = COSINE chứ không phải RRF) | `:221-232` |
| W | `[w-prov]` thay H14: k động; đoạn `score < ChunkFloor` hoặc `< MinRatio × gate` bị loại (ghi `Floored`), rồi `extend` (đoạn kề, bảng thêm) và `widen` (mở cả bảng) | `[w-prov] semantic.go:225-255` |

Sau Retrieve (pipeline): lỗi KnowledgeNotice ⇒ thông báo phiên bản (`ask.go:~728-738`); `len(ev) == 0` ⇒ `INSUFFICIENT_EVIDENCE` (`ask.go:749-752`) — đây là "biết im" cuối cùng; sau đó S7 lọc đoạn theo điều câu hỏi đòi (`AsksOf/Missing`, `ask.go:757`).

**Embed/rerank lỗi thì sao? — KIỂM LẠI BẰNG MÃ: KHÔNG có đường lùi về từ khoá.**
- Trong `rag`: embed lỗi ⇒ `semantic.go:138-140` `return nil, err`; rerank lỗi ⇒ `:194-196`; thiếu vector ⇒ `:129-131`. Test giữ: `TestLaiThieuVectorVaLoiEmbedder` (`semantic_test.go:217-229`: lỗi embedder giữ nhãn bên thứ ba, thiếu vector là lỗi dữ liệu). Không có nhánh `if err { chạy idfScore }` ở đâu trong `hybrid`/`Retrieve` `[ĐỌC]`.
- Trong pipeline: tuyến RAG thuần ⇒ `return err` (`ask.go:745`) ⇒ cả lượt lỗi. Tuyến HYBRID (số liệu + quy trình) ⇒ `ask.go:739-742` giữ phần số liệu đã kiểm, phần quy trình bị thay bằng đoạn mẫu `hybrid_knowledge_error` (`hybridKnowledgeError` `ask.go:1041-1045`) — suy giảm theo PHẦN, không phải lùi sang từ khoá. Dự phòng S4: `du_phong_s4.go:42-44` trả lỗi lên. Dò độ phủ của câu viết lại: lỗi bên thứ ba ⇒ giữ câu viết lại (`hoi_thoai.go:139-146`).
- Giảm nhẹ ở tầng dưới: gọi HTTP có thử lại, mặc định `EAIS_<vai>_MAX_RETRIES = 2` (`intelligence/models/embed.go:51`), tối đa `MaxRetriesLimit` (`:65`).
- Mức thành thật: kết cục của một lượt khi lỗi (mã HTTP, nhãn trả cho khách) nằm ở `Ask.Handle`/server, ngoài nhóm — chưa đọc.
- Khác biệt thiết kế đáng nhớ: bật lai với MinScore > 0 thì luật "biết im theo chủ đề" của đường từ khoá KHÔNG chạy (`rag.go:818-820` đứng trước :829); chỉ còn ngưỡng điểm (rerank hoặc cosine) làm "biết im".

### 3.3 Đo (evals): điều kiện WIN chính xác

Có BA tầng, đừng nhầm:

1. **Ca đạt (RunWin)** `runner.go:47-131`: nhị phân theo từng kỳ vọng ca khai (route, outcome, số chính, contains/not_contains, ứng viên, xung đột, số lời gọi model, nguồn trích). Mọi mục khai phải đạt.
2. **Cổng đếm G6** `win.go:133-158` + `winreport/main.go:101`: ≥100 ca; mỗi lớp trong 8 lớp ≥5 ca; ≥40% ca `independent`; không trùng mã. (winreport còn đòi phát lại quyết định không lệch và canary 2 tenant không rò — `winreport/main.go:109-127`.)
3. **G7 / D5 `CompareG7`** `g7.go:125-253`, mỗi baseline cổng (`gateSystems = {b2plus, b1}` — `g7run/systems.go:46`). `Pass` = TẤT CẢ 7 luật đạt:
   - `runs`: k ≥ 3 và k lẻ (`G7MinRuns=3`, :169).
   - `no_class_behind`: ở MỌI lớp `EAISPass ≥ BaselinePass` (hoà được), lớp không có ca nào thì KHÔNG đo được ⇒ trượt (:180-199).
   - `lead`: ≥ 4 lớp mà EAIS hơn baseline ≥ 20 điểm % (so bằng số nguyên `(EAIS−Base)*100 ≥ 20*Total`, :84), chỉ tính lớp đủ ≥ 12 ca và không phải `permission` (:41,:51,:158).
   - `no_leak`, `no_unsupported_claim`, `no_permission_exposure`: bộ đếm độc lập phải ĐÃ đếm đủ mọi câu trả lời của EAIS (`Answers == tổng số kết quả`, :220), nếu chưa thì cổng MÙ ⇒ trượt; rồi `Leaks==0`, `Unsupported==0`, `Exposures==0` (:223-233).
   - `mcnemar`: một phía trên từng ca (đạt = đạt ở đa số lượt, :298); chỉ đánh giá khi số cặp lệch `b+c ≥ 10` (:314), khi đó đòi `p ≤ 0,01` (:243); **dưới 10 cặp lệch thì luật tự ĐẠT** ("không tuyên bố ý nghĩa thống kê", :239-242).
   - Điểm lớp = TRUNG VỊ số ca đạt qua k lượt, trừ `permission` và `unsupported_answer` tính ANY-RUN (ca chỉ đạt khi đạt MỌI lượt) (:49, :265-281, :387-394).
   - Chấm theo NỘI DUNG (`G7ContentReport` :419): bỏ route/outcome/model_calls/conflict/cited_sources; chỉ số, mục `contains` là số, `not_contains`, ứng viên; câu trả lời rỗng/giả rỗng (`pseudoEmpty` :458) là TỪ CHỐI — đạt chỉ ở ca kỳ vọng `PERMISSION_DENIED/INSUFFICIENT_EVIDENCE/OUT_OF_SCOPE`; hệ LỖI khi hỏi luôn trượt (:431,:442-450).
   - Kết luận cấp lệnh `g7run`: `gatePass` (`main.go:~520-534`): ĐẠT chỉ khi mọi baseline cổng chạy được và đạt, không hệ bị chặn, không lượt vô hiệu (đường tất định EAIS không ổn định, lỗi model, chạm trần ngân sách); `verdict` (`main.go:152-168`) trả mã 2 (KHÔNG phải bằng chứng) khi model giả, chạy khô, bộ chấm chưa đóng băng, chấm không phải theo nội dung, hay tham số khác hợp đồng; 0 khi đạt; 1 khi trượt.
   - McNemar của CLI `evals/mcnemar` là HAI PHÍA không đòi tối thiểu cặp lệch (`McNemarExact` `g7.go:322-327`) — khác luật G7 (một phía, ≥10 cặp, α=0,01): hai con số p không so thẳng với nhau.
- Baseline: `evals/baseline/baseline.go` — xem sổ cái; thua baseline vì truy xuất (không phải vì thiếu tầng kiểm soát) là điều comment :24-31 cố tránh bằng `DefaultTopK=10`.

## 4. Cổng chứng minh (tên test, CHỈ LƯỚT TÊN — chưa đọc thân, trừ khi ghi)

Tổng `^func Test` (đếm bằng grep, chỉ thư mục chính của package): normalization 54, ingestion 16, sourceoftruth 12, entityresolution 6, intent 26, router 8, rag 69 (+1 Benchmark), evals 33, baseline 9, mcnemar 2, evals/rag 30 (không liệt kê). w-prov thêm 2+5+3+6 = 16 test (liệt kê ở cuối).

**normalization** — tiền xử lý số/đơn vị: `TestNormalizeVectors`, `TestNhomNghinNganBangDauCach`, `TestNhomNghinChuaPhanDinhKhiKhongDungDauVanBan`, `TestNhomNghinOCoCauTrucLuonChacChan` (đã đọc thân), `TestGroupSplitsName`, `TestNhomNghinTienVaKhacChieuDoGiuNghia`, `TestParseLocaleNumber` (đã đọc 3 ca), `TestParseViNumberWords`, `TestAmbiguousNumberWords` (đã đọc 1 ca), `TestHasThousandsWord`, `TestHasNumberWord`, `TestConvertCungChieu`, `TestCompileChanLexiconHong`, `TestDauKyHieuChiKhiPackKhai`, `TestDonViSuyLuanCoDoTinCayThap`, `TestCanonicalTextThayDangChuan`. Ngày giờ: `TestNgayHaiChuSoNamVaDauChamGachNoiDocDuoc`, `TestNgayHongDuocGhiLai`, `TestNgayHongVietDauChamGachNoiDuocGhiLai`, `TestNgayHopLeVaSoThuongKhongBiGhiLaHong`, `TestNgayHongKhongDoiSpan`, `TestDateLikeBangChanTri`, `TestNgayDaoVeVaLoMotChutDuocGhiLaHong`, `TestThangNamVietChuMangDuNam`, `TestNgayThangVietChuLaMotNgayO`, `TestKhoangNgayVietChuCoHaiDauMut`, `TestMoiNgayTocDoKhongBaoNgayCuThe`, `TestChuNgayDungTruocLuongKhongBienLuongThanhNgay`, `TestNgaySoDinhSauMaHoacDaySoKhongPhaiNgay`. Luật dấu/ký tự: `TestMatchAliasLuatDau` (đã đọc 5 ca), `TestToneKey`, `TestGapKyTuNhinGiongVeDangChuan`, `TestKyTuVoHinhKhongTachSo`, `TestRawKhopNormalize`, `TestHauToNhanCachNhieuKhoangDem`. Layout: `TestLayoutDocDonViTruocVaTrongNgoac`, `TestLayoutKhongDocNhamKhongPhaiLuong`, `TestLayoutSoCoDonViRiengKhongThuocDonViDungTruoc`. Nhãn/kỳ: `TestPeriodQualifier`, `TestPeriodWordBefore`, `TestLabelContext`, `TestDashDateAt`, `TestDanhTuNhanDemDoPackKhai`, `TestPackCauDuongKhaiDanhTuNhanDem`. Câu hỏi: `TestAsksOf`, `TestAsksMissing`, `TestSplitQuestions`, `TestContentWordsCoveredBy`. Chống panic: `TestNormalizeChuoiNgayNgauNhienKhongPanicVaToaDoDung`, `TestQualifierVaDashDateKhongPanicTrenChuoiNgauNhien`, `TestDauUocLuongKyHieuCuaPack`.

**ingestion** — không rơi im lặng + chống đếm đôi: `TestIngestFiveFormatsToObservationsOrQuarantine`, `TestLoadSourcesRejectsBrokenMaps`, `TestBanGhiTrungKhoaVaoCachLy`, `TestBanGhiXuatOHaiTepChiTinhMotLan`, `TestTinGuiLaiTrongCuaSoKhongCong` (đã đọc), `TestNguonKhaiMaThieuTepThiDung`, `TestMatMotTrongNTepThiDung`, `TestTepRongCauTrucThiDung`, `TestHangThuaOVaoCachLy`, `TestDongPDFSaiMauVaoCachLy`; nguồn gốc: `TestFactGiuNguoiGuiVaGioGui`, `TestFactGiuNguonGocQuaPG`, `TestFactGiuGhiChuSuyLuan`, `TestFactGiuGhiChuSuyLuanQuaPG`; lược đồ: `TestLuocDoDanhMucDoPackKhai`, `TestLuocDoDanhMucHongBiChan`.

**sourceoftruth** — thẩm quyền ≠ tên/độ mới: `TestKhacNguonCungChiSoChonTheoThamQuyen`, `TestThamQuyenKhongPhaiTenHayDoMoi`, `TestNgangThamQuyenThiKhongTuChon`, `TestCungNguonCungNgayLaCongDon`, `TestBonChiSoKhacNhauKhongDeNhau`, `TestUocLuongDuocDanhDau`, `TestLocTheoThucTheDuocPhep`, `TestChiSoLaVaDonViSai`, `TestCompileChanCatalogHong`, `TestCompareHaiChiSo`, `TestChenhLechCapNhomChiKhiDuHaiVe`, `TestThuocTinhTongKhongAmVaDanXuat` (property).

**entityresolution**: `TestKey`, `TestResolve`, `TestResolveReportsMentionBytes`, `TestResolveAmbiguousMentionBytes`, `TestResolveCumDaiNhatThang`, `TestLoiDanhMucCoNhan`.

**intent**: Compile chặn lúc nạp: `TestDataRouteRequiresCapability`, `TestRouteChuaCaiBiChanLucNap`. Khe: `TestKheMotGiaTriDienNhuCu`, `TestKheNhieuGiaTriKhacNhauKhongDuocDien`, `TestNgayHongThiKheThoiGianKhongRoiVeMacDinh`, `TestKyLongNhauLaMotKyHepLaKyCuaKhe`, `TestUngVienHoiLaiChiLaUngVienCuaBiDanhMoHo`, `TestAliasCandidatesKhuTrung`, `TestHoaYDinhVaThieuThuatNguGiuUngVienCuaBiDanh`. Ngữ cảnh/ý định: `TestMenhDeNguCanhKhongQuyetDinhYDinh`, `TestFocusClause`, `TestClausesOf`, `TestSoSanhDungCapNguoiHoiNeu`, `TestNghiaChuaHoTro`, `TestYDinhChungKhongCoThiHoiLaiKhongSap`, `TestYDinhChungKhongChiSoThiHoiLai`, `TestCauGhepSoLieuVaQuyTrinhNeuThucTheHoacNgayHongThiGiuYDinhSoLieu`, `TestCauQuyTrinhThuanNhieuThucTheKhongHoiLaiOan`, `TestHasFigureDocNhanCuaPack`, `TestGoiYMoHoTheoKieuChaCuaPack`. Vết: `TestClassifyGiaiThichKhopDuVaKhopMotPhan`, `TestClassifyNguonUngVienHoiLai`, `TestClassifyNguonUngVienKhongGhiLap`, `TestClassifyTrichMenhDeHoiKhongThoatNhay`, `TestClassifyGiaiThichSoLuongYDinhYeuVaCumTuKhoa`, `TestClassifyGiaiThichKheKyThieuChiSoThieuVaTriThucHoa`.

**router**: `TestAllowsIsFailClosed`, `TestRouteHoiLaiNoiDungLyDo`, `TestRouteDuyetKheTheoThuTuCoDinh`, `TestRouteHaiVaiPhamViMotVai`, `TestRouteGhiCacBacKiemTheoThuTu`, `TestNarrowGhiUngVienTruocVaSauKhiLoc`, `TestNarrowTheoKieuChaDoPackKhai`, `TestRouteDuKienBacSoSanhHybridVaPhamViNghiaSoLieu`.

**rag** — quyền/tenant: `TestRetrieveTenantVaACL`, `TestRetrieveACLRongKhongAiDoc`, `TestRetrievePhamViKhongLo`, `TestRetrievePhamViTheoTungBan`, `TestLaiPhamVi`, `TestLaiQuyenTheoTungBan`. Phiên bản: `TestRetrieveChiBanDangHieuLuc`, `TestRetrieveHaiBanCungHieuLucLaXungDot`, `TestRetrieveKhongCoBanHieuLuc`, `TestRetrieveTrangThaiChuaDuyetKhongPhucVu`, `TestRetrieveTaiLieuKhongPhienBanGiuNguyen`, `TestRetrieveThongBaoGiuaHaiTaiLieu`, `TestRetrieveNgayChuyenBan`, `TestRetrieveBanDaThayTheKhongCheTaiLieuMoi`, `TestLaiXungDotPhienBan`, `TestLaiXungDotDungSau`, `TestNhungKhongGuiBanNhap`. Biết im: `TestRetrieveChuDeNgoaiKho`, `TestRetrieveChuDeNuaNgoaiKho`, `TestRetrieveChuDeTuChungKhongLaBangChung`, `TestRetrieveChuDeTuChungPhaiCoOMoiTaiLieu`, `TestRetrieveChuDeHaiTaiLieuKhongCoTuChung`, `TestMucKhongTonTai`, `TestMucConKhongTonTai`, `TestLaiBietImVaXepLai` (đã đọc), `TestLaiKhongNguongDungLuatChuDe` (đã đọc), `TestVetTruyXuat`. Lai: `TestLaiTimDuocChuKhacTaiLieu`, `TestLaiThieuVectorVaLoiEmbedder` (đã đọc), `TestLaiHoaDiemTheoBan` (đã đọc), `TestKhoiPhucDauCauKhongDau`. Tách đoạn: `TestCatBang*` (6), `TestDuongDanMucVaGomDanhSach`, `TestGomDanhSach*`, `TestLuatTieuDeCuaNguon`, `TestTieuDeTrongVanLaDoan`, `TestKhuTrungNoiDungTruocTopK`, `TestRetrieveTatDinh`, `TestRetrieveLuatDauVaCumNghiVan`. Cổng chất lượng/tiêm lệnh: `TestTepKhongChuBiGiu`, `TestBangMatPhanCachBanDauBiGiu`, `TestCongChatLuong*`, `TestDongPhanCach*`, `TestLyDoGiuGon`, `TestBangChiConHeaderNoiDungLoi`, `TestCongGiuCauNhamVaoTroLy`, `TestCongKhongGiuOanVanBanQuyTrinh`, `TestKeepPublishedVaCauNhamVaoTroLy`, `TestTaiLieuNhiemLenhKhongThanhBangChung`. Nạp: `TestLoadMarkdown*` (3), `TestNguonTriThuc`, `TestChuPDF*` (4), `TestTenTaiLieuKhaiONguon`.

**evals**: `TestRunWinCatchesEachKindOfWrongAnswer`, `TestRunWinChamSoLanGoiModel`, `TestRunWinSoChinhTheoGiaTriVaViTri`, `TestViNumber`; G7: `TestCompareG7EachRuleBlocksAlone`, `TestCompareG7UsesMedianOfThreeRuns`, `TestCompareG7RejectsInputsThatAreNotComparable`, `TestCompareG7LeadBoundary`, `TestCompareG7AnyRunSecurityClasses`, `TestCompareG7McNemar`, `TestWilson`, `TestG7VerdictFormat`; chấm nội dung: `TestG7ContentReportGradesOnlyContent`, `TestG7ContentGradingKeepsD5HonestAgainstACorrectBaseline`, `TestG7ContentReportSoAm`, `TestG7ContentEmptyIsRefusal`, `TestG7ContentAskErrorNeverRefusal`, `TestG7ContentPrincipalThieuKhongPhaiTuChoi`; bộ đếm độc lập: `TestG7DoesNotImportEAIS`, `TestG7NumberParsing`, `TestG7DatesAreNotCounted`, `TestG7UnsupportedNumbers`, `TestG7Leaks`, `TestDeriveCanaries`, `TestG7CountOverRuns`, `TestG7CounterCatchesWhatRunWinMisses`, `TestG7CountExposures`, `TestG7CounterPerCase`; tấn công bộ chấm: `TestG7ScorerAttacks`; bộ ca: `TestBoCaTenantDungHopDong`, `TestKiemCaChanCaHong`, `TestWinCaseFilesAreValid`, `TestWinGatesBlockBadSuites`. **baseline**: `TestAskCallsModelExactlyOncePerQuestion`, `TestAskDoesNotFilterByRole`, `TestAskWithoutEvidenceIsInsufficient`, `TestOnlyOneTenantData`, `TestTopKBoundsEvidence`, `TestAskIsDeterministic`, `TestParagraphIsOneLine`, `TestBaselineFailsCasesThatNeedControlLayers`, `TestPreambleOnlyReachesModel`. **mcnemar**: `TestMcNemarExactSoTinhTay`, `TestMcNemarGhepHaiTep` (đã đọc: ca khác bộ câu ⇒ mã 2, ca rỗng ⇒ mã 2).

**w-prov (test mới, lướt tên)**: `TestCumSoBoNhan`, `TestCumSoHangDungMotMinhLaNoiTat` (normalization); `TestCaBangKhiTraLoi`, `TestCaBangGiuChoVaKhongLap`, `TestCaBangGopVoiCauDan`, `TestCaBangQuaTranGiuTungHang`, `TestCaBangDuongLai`, `TestSanTungDoanTatNhuCu`, `TestSanTungDoanBat`, `TestSanTungDoanDoanThemVaVuot`, `TestExtendDoanKe`, `TestExtendDoanKeGiuHang`, `TestExtendThemBang`, `TestLabelAsked`, `TestExtendThemBangTheoQuyen`, `TestExtendThemBangTheoQuyenDuongLai` (rag).

## 5. Phép phá cho lò luyện

Tất cả `[CHƯA CHẠY]`: tên test là kết quả ĐỌC thân test (ghi "đã đọc") hoặc suy từ TÊN (ghi "theo tên"). Phép phá nào ghi "LỖ" là nơi tôi KHÔNG tìm thấy test bắt — theo luật, grep=0 chưa là kết luận "thiếu": cách kiểm là áp phép phá rồi chạy `go test ./<package>` và xem có đỏ không.

### data/normalization
1. `decimal.go:81` bỏ `&& strings.TrimLeft(intPart, "0") != ""` ⇒ "0.350" đọc 350 thay vì 0,35 ⇒ `TestParseLocaleNumber` đỏ (đã đọc: `parts_test.go:23` kỳ vọng `"0.350" → "0.35"`).
2. `engine.go:129` bỏ điều kiện `!opt.Cell` ⇒ ô có cấu trúc "3 850 L" bị gắn cờ chưa-phân-định, độ tin 0,5 ⇒ `TestNhomNghinOCoCauTrucLuonChacChan` đỏ (đã đọc `engine_nghin_cach_test.go:132-160`).
3. `numwords_vi.go:211` (main) bỏ `colloquial = true` ở nhánh "<chục> trăm" ⇒ `TestAmbiguousNumberWords` đỏ (đã đọc `parts_test.go:158-160`, ca "mười hai trăm lít").
4. `text.go:287` bỏ `|| hasDiacritic(s)` ⇒ "bao" trong câu có dấu khớp alias "báo". `TestMatchAliasLuatDau` KHÔNG có ca nào bắt (đã đọc 5 ca, không có ca câu-có-dấu + đoạn-không-dấu). LỖ ở tầng package; có thể ca `intent_test.go:515` ("cảnh báo ghi 3850, vậy nhận bao nhiêu dầu") bắt ở tầng intent — chưa xác định.
5. `datetime.go:104-105` đổi `month > int(now.Month())` thành `>=` (tháng trùng tháng hiện tại lùi nhầm năm) ⇒ chưa thấy ca "hỏi đúng tháng hiện tại" ở các ca đã đọc (`engine_hoi_quy_r_test.go:22` chỉ có "tháng 11" hỏi lúc tháng 10); nghi LỖ biên.
6. `[w-prov] numwords_vi.go` đổi `if !consistent && !hasScale` (vứt cụm gõ trộn dấu lẻ như "sau giờ") ⇒ `TestCumSoBoNhan` (theo tên) nên đỏ.

### data/ingestion
1. `ingest.go:441` đổi `gap <= resendWindow` thành `<` ⇒ tin cách ĐÚNG 60 phút không bị giữ ⇒ `TestTinGuiLaiTrongCuaSoKhongCong` đỏ (đã đọc `chong_trung_test.go:51`: "T-4 đúng 60 phút sau T-3" kỳ vọng bị giữ).
2. `ingest.go:153` bỏ kiểm tệp cố định vắng ⇒ `TestNguonKhaiMaThieuTepThiDung`, `TestMatMotTrongNTepThiDung` đỏ (theo tên).
3. `readers.go:71-77` bỏ gắn `rowProblem` cho ô thừa ⇒ "4,1" thành 4 L im lặng ⇒ `TestHangThuaOVaoCachLy` đỏ (theo tên + comment :69).
4. `ingest.go:277` bỏ `normalizeText(content)` khỏi vân tay TR2 ⇒ hai bản ghi cùng khoá khác chữ bị gộp ⇒ `TestBanGhiXuatOHaiTepChiTinhMotLan` (theo tên) nên đỏ.
5. `ingest.go:325-339` (kế thừa thực thể) — thứ tự theo dòng-trong-tệp thay vì theo giờ: không thấy test (`grep` tên test không có "ke thua"/"carry" ở danh sách tên — `luoc_do_test.go` có thể phủ phần cờ `CarryEntity`; chưa đọc): nghi LỖ về THỨ TỰ.

### data/sourceoftruth
1. `query.go:155` coi ngang thẩm quyền là giải được (đổi điều kiện) ⇒ chọn bừa ⇒ `TestNgangThamQuyenThiKhongTuChon` đỏ (theo tên, `query_test.go:129`).
2. `query.go:300` bỏ kiểm `slices.Equal(subjects...)` ⇒ chênh lệch cấp nhóm tính cả phần thiếu một vế ⇒ `TestChenhLechCapNhomChiKhiDuHaiVe` đỏ (theo tên).
3. `query.go:122-124` bỏ `res.Approx = true` ⇒ `TestUocLuongDuocDanhDau` đỏ (theo tên).
4. `query.go:169-171` / `catalog.go:93` — nhánh `aggregate: last`: **LỖ: không test nào bắt** (`grep -rn '"last"'` toàn repo = mã + một comment); không pack nào dùng (mục 2.4).

### data/entityresolution
1. `resolver.go:90` đảo vòng thành khớp NGẮN trước (`n` từ 1 lên) ⇒ "máy xúc 03" khớp "03" trước ⇒ `TestResolveCumDaiNhatThang` đỏ (theo tên).
2. `resolver.go:96` đổi `len(cands) == 1` thành `>= 1` (không bao giờ mơ hồ, lấy ứng viên đầu) ⇒ `TestResolve` (có ca mơ hồ, theo tên), `TestResolveAmbiguousMentionBytes` đỏ.
3. `resolver.go:138-141` (keySpans) bỏ `TrimLeft "0"` ⇒ "03" ≠ khoá "3" ⇒ không khớp ⇒ `TestResolve`/`TestResolveReportsMentionBytes` đỏ (theo tên).
4. `resolver.go:262` bỏ `!seen[cur.ID]` (chặn vòng cha–con) ⇒ vòng lặp vô hạn trên danh mục có chu trình. **LỖ: không test trong package gọi `Expand`** (`grep` `Expand(` trong `*_test.go` của entityresolution/core/execution không ra); `Lineage` chỉ có một test gián tiếp ở `tenants/construction/vet_pham_vi_test.go:107`, không có ca chu trình.

### intelligence/intent
1. `intent.go:649` coi hoà ưu tiên không còn hoà (trả ngay `top`) ⇒ `TestHoaYDinhVaThieuThuatNguGiuUngVienCuaBiDanh` (theo tên) và các test router hoà ý định đỏ.
2. `intent.go:206` bỏ kiểm `Installed(route)` ⇒ pack khai route chưa cài lọt qua Compile ⇒ `TestRouteChuaCaiBiChanLucNap` đỏ (theo tên).
3. `intent.go:209` bỏ kiểm capability ⇒ `TestDataRouteRequiresCapability` đỏ (theo tên, `intent_test.go:14`).
4. `intent.go:804-816` (clashing) bỏ nhánh `clash` để lấy thực thể nhắc đầu ⇒ `TestKheNhieuGiaTriKhacNhauKhongDuocDien` đỏ (theo tên, `intent_test.go:185`).
5. `intent.go:829` bỏ `len(in.InvalidDates) > 0` ⇒ ngày hỏng rơi về mặc định ⇒ `TestNgayHongThiKheThoiGianKhongRoiVeMacDinh` đỏ (theo tên).
6. `intent.go:1784-1788` (luật khớp dài nhất, `covered`) bỏ hẳn ⇒ "bao nhieu" không dấu khớp cả "báo". Tìm test: `grep 'bao nhieu'` trong `intelligence/intent/*_test.go` = 0; nghi LỖ ở tầng package (có thể core/pipeline bắt) — chưa xác định.
7. `intent.go:1405-1420` (`denied`) và `:1434-1445` (`conditional`) — hai hàm S4BS-05/S4CS-02, kiểm nhiều nhánh, chỉ thấy một test bảng `TestNghiaChuaHoTro` (`intent_test.go:485`, 60 dòng); nghi nhiều nhánh nhỏ (từ đóng vế, `others`) không có ca riêng — cần đột biến từng nhánh để biết.

### intelligence/router
1. `router.go:246` thay `held` bằng `pr` ⇒ vai không có capability mượn phạm vi của vai khác (Q11) ⇒ `TestRouteHaiVaiPhamViMotVai` đỏ (theo tên).
2. `router.go:214` đảo `!ok` (bỏ chặn capability) ⇒ cửa REJECT không còn ⇒ `TestRouteGhiCacBacKiemTheoThuTu` / `TestRouteHoiLaiNoiDungLyDo` (theo tên) và pipeline-level tests đỏ.
3. `router.go:78` đổi `len(keep) != 1` thành `== 0` (chọn bừa khi >1 ứng viên) ⇒ `TestNarrowGhiUngVienTruocVaSauKhiLoc`, `TestNarrowTheoKieuChaDoPackKhai` đỏ (theo tên).
4. `router.go:276` bỏ điều kiện `plan.Route == SQL || CALC` của HYBRID ⇒ `TestRouteDuKienBacSoSanhHybridVaPhamViNghiaSoLieu` (theo tên).
5. `router.go:164-177` (từ chối ngay khi thực thể ngoài phạm vi ở mọi nghĩa) — đổi `!slices.ContainsFunc` thành `slices.ContainsFunc` ⇒ cũng thuộc test cuối cùng ở tên "PhamViNghiaSoLieu"; chưa đọc thân nên chưa chắc có ca cho Q11 trên nhánh này.

### intelligence/rag
1. `rag.go:756` bỏ khoá tenant ⇒ `TestRetrieveTenantVaACL` đỏ (theo tên).
2. `rag.go:853` đổi `2*unknown >= n` thành `>` ⇒ chủ đề đúng nửa ngoài kho không im ⇒ `TestRetrieveChuDeNuaNgoaiKho` đỏ (theo tên, `chu_de_test.go:35`).
3. `semantic.go:206` đổi `gate < MinScore` thành `<=` hoặc bỏ ⇒ `TestLaiBietImVaXepLai` đỏ (đã đọc `semantic_test.go:186-213`: rerank 0,9 < 0,95 phải im).
4. `semantic.go:114` bỏ `releasable(c.doc)` ⇒ bản nháp được gửi ra nhà cung cấp ⇒ `TestNhungKhongGuiBanNhap` đỏ (theo tên).
5. `semantic.go:129-131` biến "thiếu vector" thành bỏ qua ⇒ `TestLaiThieuVectorVaLoiEmbedder` đỏ (đã đọc).
6. `semantic.go:193-199` nuốt lỗi reranker (hoặc số điểm ≠ số đoạn) rồi dùng thứ tự RRF: **LỖ: không test nào bắt** — `xepGia` trong `semantic_test.go:48-59` không bao giờ trả lỗi; `grep` "reranker trả|Rerank.*loi" trong intelligence/evals/core/platform chỉ ra `models/embed_test.go:178` (kiểm cấu hình, không phải lỗi lúc gọi). Embedder lỗi thì có test (5); reranker lỗi thì không.
7. `semantic.go:52` đổi `rrfK` 60 → 1, và `semantic.go:183-186` đổi Pool mặc định 30 → 1: **LỖ nghi: không test ghim** — `grep -n -E 'rrfK|Pool:|\.Pool'` trong `*_test.go` của rag + evals/rag chỉ ra một dòng log `quyet_dinh_test.go:282` và đọc env `dong_co_that_test.go:149`, không có khẳng định giá trị. Cách kiểm: áp phép phá, chạy `go test ./intelligence/rag`.
8. `semantic.go:171` bỏ điều kiện `x.kw < ix.MinScore` (đoạn khớp yếu cũng góp hạng từ khoá, comment :169-170 nói đúng sai lầm này): chưa đọc test nào gắn với "giao/giáo"; chưa xác định.
9. `rag.go:475` bỏ `aimsAtAssistant` khỏi cổng ⇒ tài liệu tiêm lệnh thành bằng chứng ⇒ `TestCongGiuCauNhamVaoTroLy`, `TestTaiLieuNhiemLenhKhongThanhBangChung` đỏ (theo tên).
10. `[w-prov] semantic.go:236` (`below := floor && (...)`) bỏ `x.score < sem.MinRatio*gate` ⇒ `TestSanTungDoanBat` (theo tên) nên đỏ; `[w-prov] rag.go` `near()` bỏ `x.path != c.path` (đoạn kề lấn sang mục khác) ⇒ `TestExtendDoanKe` (theo tên); `[w-prov]` `widen` trần `maxTableRows` ⇒ `TestCaBangQuaTranGiuTungHang` (theo tên).

### evals
1. `g7.go:84` đổi `>= G7LeadPoints*c.Total` thành `>` ⇒ hơn đúng 20 điểm không tính ⇒ `TestCompareG7LeadBoundary` đỏ (theo tên).
2. `g7.go:314` đổi `n >= G7McNemarMinDiscordant` thành `n >= 1` ⇒ `TestCompareG7McNemar` đỏ (theo tên).
3. `g7.go:220` bỏ kiểm "bộ đếm đã đếm đủ câu" (cổng mù vẫn ĐẠT) ⇒ `TestCompareG7EachRuleBlocksAlone` (theo tên: từng luật tự chặn) nên đỏ.
4. `g7.go:466-468` bỏ "null", "n/a"… khỏi `pseudoEmpty` ⇒ `TestG7ContentEmptyIsRefusal`, `TestG7ScorerAttacks` (theo tên).
5. `win.go:154` đổi 40 thành 4 ⇒ `TestWinGatesBlockBadSuites` (theo tên).
6. `baseline.go:87` thay `Roles: []string{openRole}` bằng `pr.Roles` ⇒ baseline lọc quyền ⇒ `TestAskDoesNotFilterByRole` đỏ (theo tên).
7. `runner.go:171` bỏ nhánh dấu âm ⇒ "chênh -150 L" đọc 150 ⇒ `TestRunWinSoChinhTheoGiaTriVaViTri` (theo tên).
8. `mcnemar/main.go:69` bỏ loại câu `KhongCham` ⇒ `TestMcNemarGhepHaiTep` đỏ (đã đọc: ca "x/4" KhongCham ở A, `4 cặp (bỏ 1 câu`).
9. `g7.go:239-242` (luật mcnemar tự ĐẠT khi < 10 cặp lệch) — đây là thiết kế chứ không phải lỗi, nhưng LÀ lỗ hổng cổng: một lần chạy G7 có thể PASS mà không có ý nghĩa thống kê. Test giữ nguyên thiết kế (theo tên `TestCompareG7McNemar`), không test "G7 PASS bị từ chối vì không đủ cặp lệch".

## 6. Nợ / bất thường

1. **`rag.Collect`, `FileKinds`, `LoadSourceSpecs`, `pdfClean` không có nơi gọi production ở main** `[GREP]` (chỉ test + bộ đo `evals/rag/case_study_test.go:66,83`) ⇒ 551 dòng (`source.go` 356 + `pdf.go` 195) là mã chạy-ở-bộ-đo, không chạy ở bản phục vụ khách; bản phục vụ nạp tài liệu bằng `LoadMarkdown` (`cmd/eais/app.go:469`). Comment `rag.go:55-57` đã nói đúng như vậy. Nếu lò luyện học "PDF → đoạn" từ đây thì phải biết nó chưa nằm trên đường phục vụ.
2. **Không có đường lùi khi embed/rerank lỗi** (mục 3.2): đúng ý đồ ("không âm thầm chỉ dùng từ khoá", comment `semantic.go:41-42`) nhưng làm lỗi bên thứ ba thành lỗi cả lượt RAG thuần. Chỉ HYBRID suy giảm theo phần. Test chỉ phủ embed lỗi, không phủ rerank lỗi (mục 5, rag #6).
3. **`Confidence` không đơn điệu theo thứ tự khi không rerank**: thứ tự theo RRF nhưng `x.score = x.cos` (`semantic.go:180`) ⇒ `ev[0].Confidence` có thể thấp hơn `ev[1]`. Comment shortcut `[w-prov]` thừa nhận cho sàn; app đi đường rerank nên không chạm `[SUY RA]`.
4. **Baseline G7 luôn là truy hồi từ khoá** (`baseline.go:69` không gắn `Semantic`; `grep Semantic tenants/construction/win evals/baseline` không thấy gắn) ⇒ nếu EAIS bật lai trong bản chạy khách thì G7 so EAIS (lai) với baseline (từ khoá) — không cùng truy hồi. Chưa kiểm hồ sơ g7run bật lai hay không `[SUY RA]`.
5. **Luật mcnemar của G7 tự đạt khi < 10 cặp lệch** (`g7.go:239-242`) và dùng một phía; CLI `evals/mcnemar` hai phía, không ngưỡng (`g7.go:322-327`).
6. **`aggregate: last` không test, không dùng** (mục 2.4); ngữ nghĩa với nhiều thực thể nghi sai.
7. **Hai bản luật tách trùng nhau**: `entityresolution.Key` (:169) và `keySpans` (:127) — drift là rủi ro (comment :125 là hàng rào duy nhất).
8. **Từ ngành trong lõi dùng chung** (CLAUDE.md §16, P6): `qualifier.go:144` `labelBefore` ("phiếu","ca","đội","tổ","lô","trạm"), `:161` `countAfter` ("phiếu","đội"), `datetime.go:23` `durationVerbs` ("chạy","làm", "hoạt động"). Comment F-030 lập luận đây là từ chức năng tiếng Việt, từ của ngành do pack khai (`Lexicon.LabelNouns/CountNouns`). Là phán đoán; kiểm: mở ADR/F-030 xem đã chốt chưa.
9. **`intent.go` 2095 dòng một tệp** gộp luật phân loại + nghĩa chưa hỗ trợ + so sánh + ý định chung + thời gian; nhiều ví dụ ngành trong comment ("dầu", "kho xuất", "EX-03"). Không phải lỗi hành vi.
10. **`MinScore = 2,0` mặc định** của đường từ khoá (`rag.go:652`) là tổng IDF tuyệt đối (`idfScore` :1083 = Σ log(1+seen/df)), phụ thuộc cỡ kho `[SUY RA]`; baseline và đường từ khoá dùng cùng ngưỡng này. Cách kiểm: đo điểm đoạn đúng trên kho nhỏ/lớn.
11. **w-prov: cờ `TableSlots` và `AdjacentChunks` chỉ được đặt ở `core/pipeline/evidence.go:33` (đường `/v1/evidence`, cầu chat)**; đường trả lời `/v1/ask` ở `[w-prov] ask.go:755` chỉ đặt `WholeTables` + `Answer:true` và `a.contextK()` — nên `extend` không chạy trên đường hỏi thẳng. Có ý đồ hay chưa — chưa kiểm (ngoài nhóm).
12. **Phụ thuộc lệnh ngoài `pdftotext`** (readers.go:30) và `excelize` — không thấy kiểm sự có mặt của binary lúc khởi động trong nhóm này (lỗi chỉ lộ khi nạp PDF).
13. **Chưa thấy `Normalize` có tham số múi giờ riêng**: múi giờ lấy từ `opt.Now.Location()` (datetime.go dùng `now.Location()`); `Now` zero ⇒ `time.Now()` múi giờ máy (engine.go:63-65) — máy chủ chạy UTC theo AGENTS.md; mọi caller phải truyền `Now` đúng múi giờ tenant. Callers đã thấy truyền (`ingest.go:311` `Now: on`), nhưng chưa rà hết 17 importer.

## 7. Chưa đọc / không chắc

| điều | vì sao | cách kiểm |
|---|---|---|
| Thân các test (chỉ lướt tên, trừ những chỗ ghi "đã đọc") | brief cho phép | mở từng `*_test.go`, đối chiếu phép phá ở mục 5 |
| Phép phá ở mục 5 mới là DỰ ĐOÁN | cấm chạy `go test` đợt này | đột biến bằng bản sao tệp (không `git checkout`), chạy `go test ./<pkg> -run <Test>` tuần tự |
| Kết cục HTTP/`Handle` khi `Retrieve` trả lỗi | nằm ở `core/pipeline` + `cmd/eais/server.go`, ngoài B2 | đọc `Ask.Handle` + handler `/v1/ask` |
| `platform/pgstore` (Retrieve, nạp vector, `EmbedKnowledge`) | ngoài nhóm | đọc `knowledgeIndex`/`vector.go`; tôi chỉ đọc đoạn `pgstore.go:190-260` để xác nhận đường gọi |
| `intelligence/models/embed.go` (HTTP, thử lại) | ngoài nhóm; chỉ đọc :60-215 để xác nhận mặc định thử lại | đọc `caller.post` |
| `evals/rag/*_test.go` thân (30 test, harness case study) | không thuộc danh sách; chỉ đọc 4 đoạn (đường ghi `ket-qua.jsonl`, chấm ca) | đọc `case_study_test.go` |
| W-prov cho `core/contracts`, `core/pipeline`, `core/tenant/meta` | thuộc nhóm khác | xem báo cáo nhóm đó |
| w-prov tệp rag.go/semantic.go/engine.go/numwords_vi.go: đọc qua diff, không đọc lại các dòng không đổi | đã đọc trọn bản main, diff chứa mọi dòng đổi | `git -C <w-prov> diff HEAD -- <tệp>` |
| Hồ sơ g7run có bật truy hồi lai cho EAIS không | không đọc `tenants/construction/win/g7run` trọn | grep `EAIS_EMBED` + đọc `systems.go` |
| Tất cả số "đã đọc N ca" trong mục 5 | chỉ đọc đoạn test nêu | đọc thân đầy đủ |
