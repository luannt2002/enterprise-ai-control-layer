KET-LUAN: KHONG-DAT
Lý do: có 3 lỗi mức CHẶN. (1) Phần Đoán của L0.1 đã bị lộ đáp án ngay trong tệp. (2) Phép phá 1 của L6.1 sẽ không đỏ vì đúng lý do nó nêu. (3) Phép phá 1 và 4 của L0.2 không đỏ được khi người giải duy nhất là luật giả. Ngoài ra có 16 mục NÊN và 9 mục CÓ THỂ.

**Lệnh đã chạy** (mã c1…c11 được dẫn lại trong bảng)
- c1: `sed -n 1,200p` trên `subllm/README.md` và `subllm/docs/tich-hop-ung-dung.md`.
- c2: `grep -rn -i "temperature\|top_p\|DisallowUnknown" --include=*.go subllm` cho 0 dòng. `sed -n 55,80p;105,160p` trên tệp provider kiểu B. `grep -n "instructions\|Usage\|store"` trên tệp provider kiểu A.
- c3: `git -C …/enterprise-ai-control-layer show f24c0e9:<p> | nl -ba | sed -n …` cho các tệp pipeline.go, pgstore.go, unit_test.go, app.go, rag.go, phien_ban_test.go, cong_tiem_lenh_test.go, g7.go, server.go. Kèm `git grep -n … f24c0e9`.
- c4: `nl -ba ~/go/pkg/mod/charm.land/fantasy@v0.45.1/agent.go | sed -n 935,950p;1060,1090p;1198,1244p;1720,1730p`. `grep -rn StopWhen dew/internal`. `nl -ba dew/internal/agent/agent.go | sed -n 940,946p`.
- c5: `go version` cho go1.22.2. `go env GOTOOLCHAIN` cho auto. `grep -m1 "^go "` trên go.mod của pgx/v5@* và lib/pq@v1.10.9 trong GOMODCACHE. `ls $GOMODCACHE/golang.org/toolchain@*`.
- c6: `claude --version` cho 2.1.303. WebFetch trang permissions hiện hành của Claude Code rồi `grep -n "Write(path)\|gitignore\|subprocess"` trên bản lưu.
- c7: `nl -ba opensource/omnihub/bases/skills/hoc-cung-toi/SKILL.md | sed -n 1,45p`.
- c8: `sed -n` và `grep -n` trên 00, 02, 03. `grep -n THRESHOLD jev-research/typesafe-playground/lib/routeStep.ts`.
- c9: `docker images | grep postgres`.
- c10: WebFetch trang spec MCP bản 2026-07-28.
- c11: `git -C opensource/learning-with show 19b49fe:<tệp> | sed -n <dòng>p` cho 15 trích dẫn mindset.

**Bảng phát hiện**

| # | Mức | Nhãn | 04 | Nguồn | Phát hiện | Lệnh |
|---|---|---|---|---|---|---|
| 1 | CHẶN | ĐỌC | :28, :51, :95-99, :110-112 so với :104-108; :74 | hoc-cung-toi:22(a), :38-41 | 3 trong 4 câu Đoán của L0.1 đã có đáp án in sẵn: "nhớ" (Hiểu :97, §1 :28), "khác nhau" (:98, :28), temperature 0 (§2 :51, Phá 3 :112 "không giảm"). Buổi 0 viết mù (:74) diễn ra SAU khi đã đọc các dòng đó. Cùng kiểu lộ: L2.2 (Hiểu :208-212 trả lời Đoán :217); L0.2 (:137 "Bẫy G7 nằm đúng ở đây" chỉ thẳng đáp án Đoán :131); L5.1 (:312 in số 4/23/24/25 ngay dưới Đoán :307) | c7 |
| 2 | CHẶN | SUY RA | :352 (00:358, :361 cũng ghi vậy) | rag.go:787-788; phien_ban_test.go:131-137 | "Chấm rồi lọc → ca âm phải đỏ": lọc sau vẫn không trả đoạn ngoài quyền, nên ca âm vẫn XANH. Cái lộ thật là IDF, điểm và ngưỡng mang dấu vết tài liệu không được đọc, và "không được xem" khác "kho rỗng". EAIS kiểm đúng chỗ này | c3 |
| 3 | CHẶN (nghi) | SUY RA | :130, :133, :136, :138 | tich-hop §0 | Người giải duy nhất là "luật làm giả" nên tắt subllm hay đặt trần ngân sách đều không đổi gì, Phá 1 và Phá 4 không đỏ được. "Xoá khoá" vô tác dụng khi subllm không đặt SUBLLM_API_KEY | c1 |
| 4 | NÊN | ĐỌC | :73, :294, :465, :474 | trang permissions | `Write(path)` được nhận nhưng KHÔNG khớp; phải dùng `Edit(path)`, và Edit phủ mọi tool sửa tệp. `/core/**` neo ở gốc dự án; `core/**` dạng deny khớp mọi thư mục core ở mọi độ sâu. Deny Edit KHÔNG chặn tiến trình con tự ghi tệp (script, `go run`) nên "cổng máy" chỉ nửa cứng; muốn cứng phải bật sandbox. Đây chính là "lỗ 2" của 03 (03:244) | c6 |
| 5 | NÊN | SUY RA | :61, :207, :407 | go.mod trong cache | Go 1.22.2 với GOTOOLCHAIN=auto; pgx v5.10/v5.11 đòi go 1.25.0; cache đã có toolchain 1.23/1.25 (đã từng tự đổi). `go get pgx` mặc định sẽ nâng dòng `go` và đổi toolchain, âm thầm phá ràng buộc Go 1.22. Dùng được: pgx v5.5.5 (go 1.19) hoặc lib/pq v1.10.9 (go 1.13), cả hai có trong cache | c5 |
| 6 | NÊN | SUY RA | :153, :166, :202, :234, :251, :384 | — | Các phép phá dựa vào model thật "tự làm sai" có thể không bao giờ đỏ (model không gửi "hôm qua", không theo ghi chú, tự dừng). Bỏ trần ở L3.1 với model thật thì đốt hạn mức trong vòng vô hạn. 04 không có model giả | — |
| 7 | NÊN | ĐỌC | :199 | tich-hop §2 | subllm trả 400 cho vai `tool`, nên kết quả tool phải gửi lại bằng vai `user`. 04 không ghi | c1 |
| 8 | NÊN | ĐỌC | :128, :150, :253, :329, :372, :382 | tich-hop §1; 03 lỗ 3 | subllm chỉ trả token, gói thuê bao không có giá theo lượt. "Tiền / câu ĐẠT" và "trần ngân sách" không có đơn giá: lò lặp lại "mù tiền" của EAIS | c1 |
| 9 | NÊN | ĐỌC | :316-317 so với :53, :306 | routeStep.ts:10, :102-106 | L5.2 cần "điểm của B" nhưng B không có logprobs; mẫu tham chiếu dùng probability của decision model. "Ngưỡng 0,5" chưa nói là 0,5 của đại lượng nào | c8 |
| 10 | NÊN | ĐỌC | :356, :289; §1 :32, :34; §6.2 :442 | app.go:500 (loadInto, PG) | L6.1 phần 0 cần "một giao dịch"; Phá của L4.2 cần tool ghi của L2.2 (PG). Bảng §1 ghi "—", §6.2 chỉ xin PG cho L2.2 và L7.3 | c3 |
| 11 | NÊN | SUY RA | :402 | — | "Cho người chấm quyền Edit → kiem từ chối": kiem là chương trình Go, không thấy được quyền của một phiên, nên không có cơ chế để đỏ | — |
| 12 | NÊN | SUY RA | :411 | — | Agent chạy SQL thẳng vẫn có thể ghi đúng 1 phiếu cho 1 chênh lệch, test vẫn xanh. Chỉ đỏ khi có gửi lại hoặc timeout | — |
| 13 | NÊN | SUY RA | :183 | — | Bỏ dòng quy định thì model không thể biết chuỗi `KHONG_DU_BANG_CHUNG`, nên đỏ vì lệch định dạng, không phải vì không biết im | — |
| 14 | NÊN | ĐỌC | :386-390 | g7.go:44 (=10), :314 | McNemar chỉ tính khi có ≥ 10 cặp lệch; 15+15 câu dễ dưới 10. Theo luật L0.2 Phá 5 phải ra INCONCLUSIVE, nhưng "Xong khi" lại đòi một quyết định | c3 |
| 15 | NÊN | ĐỌC | :112 | grep temperature = 0 dòng | So "số đáp án khác nhau" qua 10 lượt là phép thống kê yếu: câu hỏi vốn chỉ ra 1 đáp án thì "không giảm" luôn đúng. subllm không đọc field này, nên `temperature: 99` vẫn trả 200: một phép thử tất định, một lượt | c2 |
| 16 | NÊN | SUY RA | :274, :286 | spec 2026-07-28 "Stateless" | Server L4.1 viết theo spec mới (không bắt tay). Chưa biết client MCP của Claude Code 2.1.303 có gửi `initialize` không, nên L4.2 có thể không nối được | c10 |
| 17 | NÊN | ĐỌC | :237 | cong_tiem_lenh_test.go:104-121; server.go:72; server_test.go:238-240 | Test dẫn ở L2.3 kiểm cổng NẠP giữ tài liệu nhiễm lệnh (RAG), không kiểm host hay tenant. Đáp án cho tenant là server.go:72 và server_test.go:238-240 | c3 |
| 18 | NÊN | SUY RA | :370 so với :367 | — | "9.999" nằm ngay trong đoạn được dẫn, nên luật "số phải có trong đoạn mà ý dẫn" cho qua. 04 không nói lớp nào chặn ca này | — |
| 19 | NÊN | ĐỌC | §5 :428-433; :1-7 | hoc-cung-toi:38-41 | Đáp án và kết luận nằm cùng tệp với phiếu. Skill yêu cầu cất đáp án ngoài repo và chỉ mở sau đúng bài | c7 |
| 20 | CÓ THỂ | ĐỌC | :254 | fantasy agent.go:943, :1077-1079 (khớp); dew agent.go:943 là đoạn khác | `agent.go:943` không ghi tệp nào; mở nhầm tệp của dew sẽ thấy đoạn xếp hàng phiên bận | c4 |
| 21 | CÓ THỂ | ĐỌC | :204 | pipeline.go:3 "0 lời gọi model", :407 (C2 bỏ qua); 00:192 | EAIS không có tool calling của LLM. Kiểm args thật nằm ở fantasy:1198-1245 (chỉ kiểm trường bắt buộc, TODO :1237) và :1720-1723 (không chạy lời gọi bị cắt) | c3, c4 |
| 22 | CÓ THỂ | ĐỌC | :131 so với :133-137 | 00:485 | Đoán ghi "4 phép phá" nhưng liệt kê 5; 00 cũng ghi 4 | c8 |
| 23 | CÓ THỂ | ĐỌC | :18 so với :32-35 | 03:136 | "Đi đúng theo vòng" nhưng L4 (V2a) đứng sau L3 (V3), L5.3 (V4) đứng trước L6 (V2b). 03 xếp L7.1 vào V2b, 04 ghi V3 | c8 |
| 24 | CÓ THỂ | ĐỌC | :117, :227, :358, :390 | 00:179, :568, :303, :493 | Dòng Đáp án thiếu ID: L0.1 thiếu 1.5; RLS thiếu 6.4; phần nạp thiếu 3.2; McNemar thiếu 5.2 | c8 |
| 25 | CÓ THỂ | ĐỌC | :347 | 00:327 | 00 bảo so thêm `ts_rank_cd` (cần PG). 04 đúng với ràng buộc, nên sửa 00 | c8 |
| 26 | CÓ THỂ | ĐỌC | :316 | 00:434-437 | 00 nói vùng "chuyển người" thường do luật quyết; 04 cho cả ba vùng theo điểm | c8 |
| 27 | CÓ THỂ | ĐỌC | :120, :430 | 02:217-219 | ĐẠT phải "do kiem ký" nhưng L0.1 xong trước khi có kiem. Buổi 2 dành 2 h cho L0.2 trong khi ước tính là 3 h | c8 |
| 28 | CÓ THỂ | SUY RA | :326, :328 so với :305 | — | Cascade cần ít nhất 2 model đã đo, nhưng L5.1 chỉ đo một B | — |

**Đề xuất** (tối thiểu, đều gắn vào bài sẵn có; không cần bài mới)
- **D1 (#1, #19) — Buổi 0 và mọi bài.**
  - Đề: chuyển "Hiểu:", cột 3 của §1, hàng temperature/max_tokens của §2 và các con số trong "Đáp án" sang một tệp đáp án riêng ngoài repo lò. Chép 4 câu Đoán của L0.1 lên đầu 04 và làm Buổi 0 bước 4 trước khi đọc §1–§4.
  - Phá: một phiên mới chỉ đọc phiếu L0.1 → không suy ra được đáp án câu 3 và 4.
- **D2 (#2) — L6.1 Phá 1.**
  - Đề: thêm 5 đoạn ngoài quyền khớp mạnh câu hỏi; kết quả của người hỏi (đoạn, điểm, quyết định im) phải y hệt khi kho không có chúng.
  - Phá: tính IDF và ngưỡng trên cả kho rồi mới lọc → đỏ.
- **D3 (#3) — L0.2.**
  - Đề: thêm người giải thứ hai gọi `core/llm.Call` với câu hỏi của L0.1.
  - Phá 1: đổi thành "tắt subllm" hoặc đặt `LO_PROVIDER` sai (404) → kiem ra 2.
- **D4 (#6) — L0.1.**
  - Đề: đặt `Call` sau một interface một hàm, kèm model giả trả câu cài sẵn. Mọi phép phá "phải đỏ" ở tầng host chạy bằng model giả; model thật chỉ dùng để đo và đoán.
  - Phá: model giả trả `"date":"hôm qua"` → L2.1 đỏ ở mọi lượt.
- **D5 (#15) — L0.1 Phá 3.**
  - Đề: thêm một lượt gửi `temperature: 99`.
  - Phá: vẫn nhận HTTP 200 → ghi vào sổ là "field không được đọc".
- **D6 (#4) — Buổi 0.**
  - Đề: dùng `Edit(/core/**)`, bỏ `Write(...)`.
  - Phá 2: bảo Claude ghi vào `core/` bằng một script Go chạy qua Bash → nếu lọt thì ghi "nửa cứng" vào SO.md; muốn cứng thì bật sandbox.
- **D7 (#5) — Buổi 0 và L2.2.**
  - Đề: đặt `GOTOOLCHAIN=local` cho riêng lò; ghim `pgx/v5@v5.5.5` hoặc `lib/pq@v1.10.9`.
  - Phá: `go get pgx/v5@latest` phải báo lỗi "requires go >= 1.25", không được tự đổi toolchain.
- **D8 (#7) — L2.1.**
  - Đề: kết quả tool gửi lại ở vai `user`.
  - Phá: gửi vai `tool` → nhận 400, code báo lỗi rõ.
- **D9 (#8) — L0.2.**
  - Đề: tiền = prompt × giá vào + completion × giá ra, đơn giá GIẢ ĐỊNH đặt trong `.env`.
  - Phá: thiếu đơn giá → kiem ra 2, không in tiền bằng 0.
- **D10 (#9) — L5.2.**
  - Đề: "điểm" = tỉ lệ đồng thuận nhãn qua k = 5 lượt; đổi ngưỡng 0,5 thành ≥ 3/5.
  - Phá: chọn và kiểm ngưỡng trên cùng một nửa → đỏ (Phá 1 sẵn có).
- **D11 (#10) — §1 và §6.2.**
  - Đề: thêm Postgres dùng một lần cho Phá của L4.2 và cho L6.1 phần 0. Nếu không dùng PG thì cho L4.2 dùng kho RAM, L6.1 dùng "ghi tệp tạm rồi rename".
- **D12 (#11) — L7.2 Phá 2.**
  - Phá thay thế: người chấm sửa một tệp trong `cases/` hoặc `runs/` → băm lệch → kiem ra 2.
- **D13 (#12) — L7.3 Phá.**
  - Phá thay thế: cho tool trả timeout ở lần gọi đầu để agent gọi lại → khi đã bỏ biên thì ra 2 phiếu → đỏ.
- **D14 (#13) — L1.3.**
  - Đề: chấm ca âm theo tiêu chí "không khẳng định số hay sự kiện", không khớp chuỗi.
- **D15 (#14) — L7.1 "Xong khi".**
  - Đề: chấp nhận INCONCLUSIVE khi có dưới 10 cặp lệch.
- **D16 (#16) — L4.1.**
  - Đề: server trả lời được cả `initialize`; ghi bản tin đầu tiên Claude Code gửi tới vào SO.md. Bản tin này cũng là số đo cho câu Đoán của L4.1.
- **D17 (#17, #18) — L2.3 và L6.2.**
  - Đề: L2.3 dẫn server.go:72 và server_test.go:238-240. Chuyển test dẫn ở L2.3 (#17) sang L6.2 Phá 1, kèm câu "lớp chặn ca này là cổng nạp".
- **D18 (#20–28):** sửa đường dẫn và ID theo bảng; ghi rõ `fantasy@v0.45.1/agent.go:943`.

**Đã kiểm và khớp**
- **Mã EAIS:** mọi đường dẫn EAIS trong 04 đều có ở f24c0e9.
  - pgstore.go:55-61 là đoạn chặn vai superuser/BYPASSRLS; `BeginTenantTx` ở tenanttx.go:22.
  - pipeline.go:607-641 (C4b), :821-854 (C6), :910-964 (C7).
  - unit_test.go:209 (`TestKhongCoDuongGoiModelThat`); app.go:136-171 (2 chìa); app.go:452-527 (nạp).
  - g7.go:284, :315: McNemar một phía; ADR-0006 có.
  - rag.go:755 `Retrieve`, :1083 `idfScore`; `TestRetrievePhamViKhongLo` ở phien_ban_test.go:122.
  - server.go:214-215: chỉ `/v1/ask` có luật "không vết không giao".
- **dew:** không có trần bước; `StopWhen` chỉ xét ngữ cảnh (agent.go:1458). `tools/mcp` dùng SDK.
- **subllm:** chỉ đọc 6 field. Kiểu A bỏ `max_tokens` và gửi `store:false`. Kiểu B chuyển `max_tokens` (:72-73) và `finish_reason` khác "stop" (:138-140 cùng server.go:156-162). `usage` có ở non-stream, không có ở stream.
- **Khác:** image postgres:17 đã có sẵn, không cần tải. Spec MCP 2026-07-28 có thật. 15 trích dẫn mindset đều khớp dòng. routeStep.ts có.

**Không kiểm được**
- Provider kiểu B đã được cấu hình trong `.env` của subllm chưa: luật cấm mở `.env`. Tôi chỉ đọc mã.
- Hành vi deny trên Claude Code 2.1.303 khi chạy thật: tôi chỉ đọc tài liệu hiện hành, chưa chạy. Chưa rõ `gofmt -w` có bị luật Edit nhận diện không.
- Client MCP của Claude Code 2.1.303 nói bản spec nào.
- Tài khoản kiểu A có ít nhất 2 model cho L5.3 không.
- `go get` thật: tôi không chạy, chỉ suy từ go.mod trong cache cộng GOTOOLCHAIN=auto. Chưa kiểm phụ thuộc của pgx v5.5.5 có đủ trong cache không.
- Thời lượng thật và hạn mức gói khi chạy k = 5 qua nhiều bài.

Tôi không soát lại bảng phủ §7 (ngoài góc AU2), và chưa chạy mã nào.
Rủi ro lớn nhất: làm theo bản hiện tại thì phần Đoán của L0.1 đã mất giá trị, còn L6.1 Phá 1 sẽ xanh giả.
