# chatbridge — cầu webhook cho ứng dụng chat

Ứng dụng chat gửi câu hỏi khi thành viên tag bot. Cầu nhận, đưa vào hàng đợi, trả `202` ngay; `MAX_INFLIGHT` worker lấy việc ra hỏi một bộ trả lời rồi POST câu trả lời về `callback_url`.

Có hai bộ trả lời, chọn bằng `EAIS_CHATBRIDGE_MODE`:

| chế độ | làm gì |
|---|---|
| `llm` (mặc định) | gọi model qua giao thức chat completions: `POST <LLM_BASE_URL>/chat/completions`. Thân chỉ có `model`, `messages` và `max_tokens` (khi đặt). Lịch sử hội thoại giữ trong bộ nhớ. |
| `eais` | gọi `POST <EAIS_URL>/v1/ask` của EAIS: `{"text", "conversation_id": "<tiền tố>/<conversation_id>", "message_id"}`. |

**Định tuyến theo phòng.** `EAIS_CHATBRIDGE_EAIS_ROOMS` (danh sách `conversation_id`, ngăn bằng dấu phẩy) là các phòng LUÔN đi `eais`; phòng khác đi `llm` (`MODE` phải là `llm`, xem dưới). Một tiến trình phục vụ cả hai. Phòng EAIS mà EAIS lỗi, hết giờ, trả không phải JSON hay trả câu rỗng thì nhận câu bận (rỗng: không gửi gì), KHÔNG BAO GIỜ rơi về model. Phòng EAIS chỉ rơi về model khi EAIS trả lời được mà nói "không có tài liệu / ngoài phạm vi" VÀ cờ `EAIS_FALLBACK_LLM=1` bật (cầu lai, mục dưới). Khi cờ đó bật, lịch sử `llm` có cả lượt của phòng EAIS (mục lịch sử dưới). Mục không phải `conversation_id` dạng chuẩn (1–32 chữ số, không bắt đầu bằng `0`) là lỗi khởi động. Id đến được tra sau khi bỏ số 0 đứng đầu: bên chat dùng id số, `02` là phòng `2` và đi EAIS như phòng `2`. Dòng `đang nghe` in danh sách phòng đi EAIS để người chạy soát.

**Cầu lai (`EAIS_FALLBACK_LLM=1`, mặc định tắt).** Chỉ cho phòng trong `EAIS_ROOMS` (cờ bật mà không có phòng EAIS là lỗi khởi động), dùng cấu hình model sẵn có của cầu (`MODE=llm`). Cầu đọc thêm `outcome`, `route`, `verdict.pass` của phản hồi `/v1/ask`:

| phản hồi EAIS | cầu gửi |
|---|---|
| lỗi HTTP, hết giờ, không phải JSON | câu bận; model 0 lời gọi |
| câu rỗng (mọi kết cục) | không gửi gì; model 0 lời gọi |
| `RESOLVED`, `CLARIFICATION_REQUIRED`, `PERMISSION_DENIED`, `SOURCE_CONFLICT`, `HUMAN_REVIEW_REQUIRED`, kết cục lạ / vắng | đúng câu EAIS |
| `SYSTEM_FAILURE` | đúng câu EAIS: thường là S9 đã chặn một bản nháp có số không căn cứ, hỏi model là đưa rủi ro đó quay lại |
| `OUT_OF_SCOPE` / `INSUFFICIENT_EVIDENCE` mà `verdict.pass` = false (vd. `SUBJECT_MISMATCH`: tài liệu có số của đối tượng khác cùng nhóm) | đúng câu EAIS: model sẽ trả số bịa cho đúng đối tượng được hỏi |
| `OUT_OF_SCOPE` / `INSUFFICIENT_EVIDENCE` ở route khác `RAG` / `REJECT` (route số liệu `SQL_QUERY`, `CALCULATION`, `HYBRID_RETRIEVAL`, route lạ) | đúng câu EAIS (D-RAG-08: câu số liệu nghiệp vụ không bao giờ đi model) |
| câu hỏi mang chuỗi giống bí mật (`traces.Sanitize`, bộ che S8 của EAIS dùng, nhận ra ở câu nguyên văn HOẶC ở chữ cầu sẽ gửi model, tức câu đã gắn nhãn người nói và vô hiệu nhãn giả — mỗi dạng xét bản gốc, bản gấp CHUNG với S8 (`normalization.Raw`, đúng phép gấp tạo `in.Raw` mà S8 xét; cầu không tự liệt kê ký tự) và thêm bản NFKC (rộng hơn, thiên an toàn), vì khoá viết toàn chiều rộng như `ｓｋ－…`, `api_key＝…`, đứng sau khoảng trắng lạ U+2028 / U+3000 hay có ký tự vô hình chen giữa chữ số chỉ lộ sau khi gấp), kết cục nào cũng vậy | đúng câu EAIS; model 0 lời gọi (D-RAG-06 / KO-5T: EAIS không gửi câu đó ra model, cầu cũng không) |
| `OUT_OF_SCOPE` (route `REJECT`) / `INSUFFICIENT_EVIDENCE` (route `RAG`), `verdict.pass` = true, câu không mang chuỗi giống bí mật, cờ bật | hỏi model; gửi `FALLBACK_LABEL` + xuống dòng + câu model. Model lỗi / rỗng (kể cả chỉ gồm ký tự markdown mà bước chia tin bỏ hết — gửi đi sẽ chỉ còn nhãn): đúng câu "không có" của EAIS, không phải câu bận |

- Lời dặn hệ thống của lượt dự phòng: `LLM_SYSTEM_PROMPT` (giữ vai), rồi `FALLBACK_SYSTEM_PROMPT` (mặc định viết chung, không tên khách hay ngành: trả lời đúng chuyên môn, nêu cơ chế và cách tự kiểm chứng, không bịa số liệu hay dữ kiện riêng của người hỏi, câu thiếu ngữ cảnh thì hỏi lại), rồi câu giải thích nhãn người nói và định dạng như chế độ `llm`.
- Nhãn ở dòng đầu của tin đầu. Cầu chia / gộp / cắt tin từ CUỐI nên nhãn không mất. Nhãn không nên có ký tự markdown (`**`, `` ` ``, `#` đầu dòng): cầu bỏ chúng như với mọi câu trả lời.
- Lượt dự phòng dùng lịch sử `llm` của chính phòng đó. Lịch sử ghi mọi lượt ĐÃ GIAO của phòng — lượt dự phòng (bỏ nhãn) và lượt giữ câu EAIS — đúng chữ đã giao (sau chia / cắt tin, như chế độ `llm`), câu hỏi đã bỏ `@bot`. Nhờ vậy câu nối tiếp ("tiếp", "còn loại kia thì sao") sau một lượt trả từ tài liệu mà rơi xuống model vẫn thấy lượt trước. Không vào lịch sử: lượt EAIS ở route ngoài `RAG` / `REJECT` / `CLARIFICATION` (route số liệu `SQL_QUERY`, `CALCULATION`, `HYBRID_RETRIEVAL`, `HUMAN_ESCALATION`, route lạ / vắng — số liệu nghiệp vụ không ra model, D-RAG-08); lượt mà câu hỏi hoặc câu giao mang chuỗi giống bí mật (cùng bộ nhận diện với dòng bí mật ở bảng trên, xét cả dạng nguyên văn lẫn dạng lưu); câu bận; câu cố định của cầu (lời gọi, trỏ tới ảnh, câu "quá dài"). Dữ liệu ra model ở lượt dự phòng: câu hỏi của lượt đó và các lượt đã giao trước đó của phòng, gồm chữ trích từ tài liệu mà người trong phòng đã được giao.
- Giới hạn đã biết của lịch sử phòng EAIS: (1) lượt `CLARIFICATION` vào lịch sử, mà câu hỏi lại của một câu xác nhận số liệu có thể nhắc lại con số người hỏi đã gõ hoặc kể tên thực thể ứng viên — chấp nhận vì pack hiện không có khe số liệu; pack có khe số liệu thì xét lại `historyRoutes`. (2) Chữ trích từ tài liệu vào lịch sử ở vai `assistant`, không được bọc là dữ liệu không tin cậy như gói bằng chứng của S8: tài liệu có câu dạng lệnh thì model dự phòng có thể làm theo như lời chính nó đã nói.
- Mỗi lần xét dự phòng (kết cục `OUT_OF_SCOPE` / `INSUFFICIENT_EVIDENCE`, cờ bật, câu EAIS không rỗng) có một dòng log `dự phòng` với `eais_outcome`, `route`, `"kết quả"` (`dùng model`, `model lỗi, giữ EAIS`, `model rỗng, giữ EAIS`, `dự phòng bỏ qua: câu có chuỗi giống bí mật`, `giữ EAIS: S9 không thông qua`, `giữ EAIS: route không được dự phòng`), `lỗi` và `trace_id`; không câu hỏi, không câu trả lời. Đếm: `grep -c 'msg="dự phòng"'`.

**Mọi phòng EAIS dùng chung MỘT token, tức một principal của MỘT tenant EAIS**: các phòng trong danh sách cùng đọc kho của tenant đó. Vì vậy `EAIS_ROOMS` chỉ đi với `MODE=llm`; `MODE=eais` kèm `EAIS_ROOMS` là lỗi khởi động, vì mọi phòng ngoài danh sách cũng sẽ hỏi kho của tenant đó.

## Hợp đồng

Mọi tên trường và giới hạn nằm ở MỘT chỗ: `contract.go`. Hợp đồng đổi thì sửa tệp đó.

**Vào.** `POST /v1/hooks/chat-question`, với `Authorization: Bearer <EAIS_CHATBRIDGE_KEY>` và `Content-Type: application/json`.

```json
{"request_id": "<token có chữ ký>", "callback_url": "<URL>", "question": "<chữ>",
 "conversation_id": "<chữ số>", "message_id": "<chữ số>", "sender_contact_id": "<chữ số>",
 "sent_at": "<RFC3339, có thể vắng>", "expires_at": "<RFC3339>"}
```

| mã | khi nào |
|---|---|
| `202` | đã nhận (vào hàng đợi). Gửi lại cùng `request_id` cũng nhận `202`, nhưng việc chỉ chạy một lần. |
| `400` | Một trong các lỗi sau: thân sai (trường lạ, khoá trùng, giá trị không phải chuỗi, thừa sau đối tượng); id không phải 1–32 chữ số; `question` rỗng hoặc dài quá 16 384 byte UTF-8 (trần một tin chat); `request_id` hoặc `callback_url` rỗng hoặc dài quá 2048 byte; `expires_at` thiếu, đã qua hoặc xa quá 24 giờ; `callback_url` không được phép. |
| `401` | thiếu khoá Bearer, hoặc khoá sai. |
| `413` | thân quá 128 KiB (đủ cho ca xấu nhất hợp lệ: mọi trường đúng trần và JSON thoát mỗi byte thành 6). |
| `415` | Content-Type không phải `application/json`. |
| `503` | hàng đợi đầy (`QUEUE_SIZE`), bộ nhớ chống trùng đầy (10 000 `request_id` còn hạn), hoặc cầu đang tắt. `request_id` không bị ghi nhớ, nên gửi lại sau vẫn được xử lý. |

**Dấu gọi `@bot` trong `question`.** Ứng dụng chat thay mỗi chỗ thành viên tag bot bằng đúng chữ `@bot` (`@bot tại sao…`, `Cho hỏi @bot giá bao nhiêu`, ảnh hay tin chỉ có tag thì `question` là `@bot`). `@bot` là dấu GỌI, không phải nội dung: cầu bỏ nó trước MỌI nơi dùng câu hỏi — EAIS, model (mọi phòng, mọi chế độ), lượt dự phòng của cầu lai, lịch sử — nên câu trả lời không lặp lại nó.

- Chỉ bỏ `@bot` đứng thành token riêng (trước và sau không dính chữ, số hay `_`; `@bot@bot` bỏ cả hai): `@bota`, `@botanic`, `a@bot.vn` và tag người khác (`@An`) giữ nguyên. Bỏ kèm khoảng trắng ngay sau nó, gộp khoảng trắng thừa trong từng dòng, rồi cắt khoảng trắng, dấu ngắt câu và cặp ngoặc rỗng còn lại ở đầu câu (`@bot, cho hỏi…` thành `cho hỏi…`, `(@bot) hỏi` thành `hỏi`; không cắt `-` hay ngoặc có nội dung). Câu không có `@bot` giữ nguyên văn.
- **Câu chỉ là lời gọi**: sau khi bỏ `@bot`, câu rỗng khi bỏ dấu câu / emoji, hoặc chỉ còn một thán từ gọi (`ơi`, `ơi ơi`, `alo` kể cả kéo dài `aloo`, `alooo`…, `a lô`, `ê`, `nè` — danh sách ngắn, cố ý). Cầu KHÔNG hỏi EAIS, KHÔNG hỏi model (kể cả khi cầu lai bật), trả câu `CALL_ONLY_REPLY` và không ghi lịch sử. Câu đó có thể đến từ một ảnh mà payload chưa mang ảnh, nên câu mặc định nói rõ là chưa xem được tệp kèm. Lời chào có nội dung (`@bot chào bạn`, `@bot hello`) vẫn là câu hỏi thường.
- Áp cho mọi `question`, kể cả khi không có `@bot` (câu chỉ gồm dấu câu hay chỉ `ơi` cũng nhận câu hỏi lại).
- **Câu trỏ tới ảnh kèm theo**: phần chữ (đã bỏ `@bot`; chữ thường, NFC) có "hình" / "ảnh" CÓ DẤU mà ĐỦ HAI phía: từ ngay trước thuộc {như, trong, xem, ở, theo, cái, tấm, bức} hoặc nó đứng đầu câu (sau dấu câu / xuống dòng cũng tính), VÀ từ ngay sau thuộc {trên, này, dưới, đó, kèm, bên, vừa, có, thì, em, anh, chị, mình, nha, nhé, ạ, gửi, giúp} hoặc hết câu / dấu câu. Tiếng Việt ghép theo âm tiết, nên quy tắc hai phía loại được từ ghép (`tình hình này`, `mô hình này`, `ảnh hưởng`, `trong hình thành`, `hình như` = có vẻ) mà không cần danh sách đen; từ sau là số (`trong ảnh 05` — tên tài liệu trong kho) cũng không tính; `anh` không dấu (đại từ) không bao giờ khớp. Payload chưa mang ảnh, nên hỏi kho hay model thì câu trả lời đoán nội dung ảnh. Cầu KHÔNG hỏi EAIS, KHÔNG hỏi model, trả câu `IMAGE_REF_REPLY` và không ghi lịch sử. Câu mặc định chỉ xin mô tả hiện tượng và lúc xuất hiện, không xin công thức / tỉ lệ / số liệu nội bộ. Giới hạn đã biết: nhận diện bằng tách từ và hai tập từ ngắn, nên lọt cách viết khác (`em gửi ảnh`). Nâng lên khi payload có `attachments[]`.

Chế độ `eais`: EAIS nhận câu hỏi tối đa 2000 ký tự. Câu dài hơn vẫn được `202`, cầu không gọi EAIS mà gửi qua callback câu cố định báo câu hỏi dài quá — trả `400` thì người hỏi không biết gì.

`message_id` chỉ vào log SAU khi thân qua bước kiểm (giá trị chưa kiểm có thể là chữ tuỳ ý, kể cả xuống dòng giả dòng log).

**Ra.** `POST callback_url` với thân `{"request_id": "<nguyên văn>", "answers": ["<tin 1>", …]}`, gửi trước `expires_at`.

- `answers` có 1–10 tin. Cầu chia câu trả lời theo đoạn (dòng trống), bỏ ký tự markdown mà ứng dụng chat hiện nguyên (`**`, `` ` ``, tiêu đề `#`; gạch đầu dòng `*` thành `-`), bỏ ký tự NUL, cho tiêu đề / câu dẫn ngắn đi cùng đoạn ngay sau, và quá 10 đoạn thì gộp dần cặp kề nhau ngắn nhất.
- Mỗi tin tối đa 16 384 byte UTF-8, đếm sau khi cắt khoảng trắng hai đầu (bên chat đếm bằng `len()`; chữ Việt có dấu tốn 2–3 byte). Dài hơn thì cầu tự cắt, ở ranh giới ký tự, và thêm `…` (3 byte) ở cuối. Một tin sai là cả lô bị từ chối, mà `4xx` thì không gửi lại, nên câu trả lời sẽ mất.
- Cả thân callback tối đa 60 KiB, đo trên đúng các byte JSON gửi đi (bên chat đọc tối đa 64 KiB). Dài hơn thì cầu cắt TỪ CUỐI: bỏ tin cuối nếu không còn gì đáng giữ, không thì cắt nó ở ranh giới ký tự; tin cuối còn lại kết thúc bằng `…`.
- JSON giữ nguyên `<`, `>`, `&` (không thoát thành `\u003c`…), ở cả thân callback lẫn thân gửi model / EAIS.
- `429`: chờ `max(Retry-After, nhịp lùi 1 giây nhân đôi)`, trần 60 giây, rồi gửi lại ĐÚNG thân đó. Bên chat kiểm trần gửi trước khi nhận ra tin trùng, nên mỗi lần gửi lại cả lô đốt lượt cho cả tin đã nhận; chỉ chờ đúng `Retry-After` thì lô nhiều tin có thể không bao giờ qua.
- `5xx` hoặc lỗi mạng: gửi lại ĐÚNG thân đó, nghỉ 1 giây rồi nhân đôi (tối đa 60 giây), cho tới `expires_at`.
- Nhịp nghỉ (`429` hoặc `5xx`) dài hơn thời gian còn tới `expires_at` thì rút ngắn, để còn MỘT lần thử cuối bắt đầu trước hạn 1 giây.
- `3xx` hoặc `4xx` khác: không gửi lại. Cầu không theo chuyển hướng.
- Đã qua `expires_at`: không gửi gì.

**Hàng đợi và worker.** Việc đã nhận nằm trong hàng đợi có trần (`QUEUE_SIZE`). `MAX_INFLIGHT` worker lấy việc ra; việc đã quá `expires_at` lúc tới lượt thì bị bỏ (không hỏi, không gửi, kết cục `expired`). Worker chỉ bị giữ trong lúc hỏi model hoặc EAIS: có câu trả lời là việc gửi callback chạy riêng, nên khi bên chat sập một lúc, vòng gửi lại không làm kẹt hàng đợi. Số câu trả lời đang gửi cùng lúc có trần 256; đầy (bên chat sập lâu) thì worker chờ chỗ, hàng đợi dồn lại rồi `503`.

**Khi bộ trả lời lỗi.** Model gặp `429`, `5xx`, lỗi mạng hoặc hết giờ thì cầu thử lại tối đa 3 lần (theo `Retry-After` nếu có), và chỉ trong hạn. `Retry-After` dài hơn 20 giây thì báo bận ngay, không giữ worker. Cầu chừa 5 giây trước `expires_at` để còn gửi callback. EAIS lỗi thì không thử lại.

Hết lượt thử mà vẫn lỗi, cầu gửi câu cố định `Hệ thống AI đang bận, vui lòng thử lại sau.` Câu này không bịa nội dung, và người hỏi không phải chờ trong im lặng. Câu trả lời rỗng thì cầu không gửi callback.

**Lịch sử (chế độ `llm` và phòng EAIS khi cầu lai bật).**

- Cầu nhớ `HISTORY_TURNS` lượt gần nhất của mỗi `conversation_id`, xếp `user` / `assistant` trước câu hỏi mới.
- Hội thoại là của cả NHÓM. Vì vậy mọi tin `user`, cả trong lịch sử lẫn lượt hiện tại, mở đầu bằng nhãn người nói `[người <sender_contact_id>]`. Lời hệ thống luôn được nối thêm một câu giải thích nhãn, kể cả khi đặt `LLM_SYSTEM_PROMPT` riêng: "tôi" là người mang nhãn của chính tin đó. Cầu chỉ gửi mã số có sẵn trong thân, không gửi tên hay số điện thoại.
- Nhãn giả bị vô hiệu: mọi chuỗi con có dạng nhãn — một ký tự mở (ngoặc hay ngoặc kép mở Unicode, `<`, `(`) + khoảng trắng tuỳ chọn + "người" (có / không dấu, hoa / thường) + số + ký tự đóng — bị bỏ hai ký tự bao (`【người 7】` thành `người 7`). Ngoặc khác giữ nguyên (`arr[0]`, `{"a":1}`, `⌊x⌋`). Áp cho câu hỏi và cho câu trả lời trước khi lưu vào lịch sử (model có thể chép nhãn giả). Nhãn thật là chỗ duy nhất có dạng nhãn trong tin.
- Nó chỉ lưu lượt mà callback đã nhận `2xx`.
- Trần là 1000 hội thoại, và 24 KiB nội dung mỗi hội thoại (vượt thì bỏ lượt cũ nhất). Một lượt (câu hỏi + câu trả lời) tự nó dài quá 24 KiB thì không vào lịch sử, lịch sử cũ giữ nguyên. Hội thoại im quá 24 giờ thì bị quên.
- Lịch sử mất khi khởi động lại. Nó cũng không chia sẻ giữa nhiều bản cầu chạy song song.
- Phòng EAIS: cờ cầu lai bật thì lịch sử có các lượt đã giao của phòng, trừ các lượt loại ở mục cầu lai (xem trên); cờ tắt thì không có lượt nào.

## An ninh

- **Callback.** Chỉ `https`, hoặc `http` tới IP loopback viết bằng số (`127.0.0.0/8`, `::1`; tên `localhost` bị từ chối vì phải qua phân giải). `host:port` phải khớp đúng một mục của `CALLBACK_HOSTS`. URL có userinfo bị từ chối. Cầu không theo chuyển hướng.
- **Khoá vào.** So bằng hằng thời gian, trên băm sha256 của khoá.
- **Chống trùng.** Theo `request_id`, lưu trong bộ nhớ tới `expires_at`, trần 10 000 mục (đầy thì dọn mục hết hạn trước, vẫn đầy thì `503`).
- **Log.** Chỉ ghi mã trạng thái, thời gian, `message_id` đã kiểm, lý do từ chối và `trace_id` của EAIS. Không ghi câu hỏi, câu trả lời, `request_id`, `callback_url` hay token. Mỗi việc được nhận lần đầu (`202` với `"status":"accepted"`) có đúng một dòng `việc xong` cùng `kết cục`: `answered`, `busy`, `empty`, `expired`, hoặc `dropped_shutdown` (bị huỷ lúc tắt, dù còn trong hàng đợi, đang hỏi hay đang gửi callback). `request_id` trùng (`202` với `"status":"duplicate"`) chỉ có dòng `webhook`, không có dòng `việc xong`. Trường `tin_bị_cắt` đếm số tin bị trần byte cắt bớt hoặc bỏ (trần mỗi tin, trần cả thân). Cầu lai thêm dòng `dự phòng` (mục Cầu lai). Trường `câu_cố_định` của dòng `việc xong` là `call_only` / `image_ref` khi cầu tự trả câu cố định (kết cục vẫn `answered`), rỗng với câu trả lời thường.
- **Tắt cầu** (`SIGINT` / `SIGTERM`). Theo thứ tự: (1) ngừng nhận và chờ các yêu cầu HTTP đang xử lý xong, tối đa 10 giây; (2) đóng cửa nhận việc (`503`) rồi cho việc đã nhận chạy nốt, tối đa 10 giây; (3) hết hạn thì huỷ lời gọi model / EAIS, vòng gửi lại callback và việc còn trong hàng đợi (mỗi việc bị huỷ một dòng `dropped_shutdown`), rồi ghi `"câu trả lời bị bỏ lúc tắt"=<số>` vào log. Tổng thời gian dừng tối đa khoảng 20 giây. Chống trùng, hàng đợi và lịch sử nằm trong bộ nhớ, nên mất khi khởi động lại.
- **Giới hạn đã biết: trần gửi của bên chat.** Bên chat kiểm trần gửi tin của tài khoản TRƯỚC khi nhận ra tin trùng, nên mỗi lần cầu gửi lại cả lô sau `429` vẫn tốn lượt cho các tin đã nhận; nhiều câu trả lời của cùng tài khoản cũng tranh nhau cùng xô lượt. Cầu chỉ giảm được bằng nhịp lùi; câu trả lời nhiều tin lúc tài khoản bận vẫn có thể tới muộn hoặc không tới trước `expires_at`. Sửa gốc nằm ở bên chat: kiểm trùng trước trần, hoặc chỉ tính lượt cho tin mới.
- **Quyền.** Mọi thành viên chat dùng chung MỘT danh tính phía sau (token EAIS hoặc khoá model). Cầu không chuyển `sender_contact_id` thành quyền riêng.

## Biến môi trường

Mọi biến có tiền tố `EAIS_CHATBRIDGE_`.

| biến | bắt buộc | mặc định | ý nghĩa |
|---|---|---|---|
| `ADDR` | | `127.0.0.1:18190` | địa chỉ nghe |
| `KEY` | có | | khoá Bearer mà ứng dụng chat phải gửi |
| `CALLBACK_HOSTS` | có | | danh sách `host:port` được làm đích callback, ngăn bằng dấu phẩy |
| `MAX_INFLIGHT` | | `8` | số worker hỏi bộ trả lời cùng lúc |
| `QUEUE_SIZE` | | `256` | trần hàng đợi việc đã nhận chưa có worker; đầy thì `503` |
| `MODE` | | `llm` | `llm` hoặc `eais` |
| `LLM_BASE_URL` | khi `llm` | | URL gốc của API chat completions; cầu tự nối `/chat/completions` |
| `LLM_MODEL` | khi `llm` | | tên model |
| `LLM_API_KEY` | | | gửi dưới dạng `Authorization: Bearer` khi có |
| `LLM_SYSTEM_PROMPT` | | câu ngắn tiếng Việt | lời dặn hệ thống |
| `LLM_MAX_TOKENS` | | `0` (không gửi) | `max_tokens` |
| `HISTORY_TURNS` | | `6` | số lượt hỏi–đáp nhớ cho mỗi hội thoại; `0` là tắt |
| `EAIS_ROOMS` | | (rỗng) | các `conversation_id` luôn đi `eais`, ngăn bằng dấu phẩy; chỉ với `MODE=llm` |
| `EAIS_FALLBACK_LLM` | | `0` | `1`: cầu lai — phòng EAIS hỏi tiếp model khi EAIS trả lời "không có tài liệu / ngoài phạm vi"; cần `EAIS_ROOMS`. Giá trị khác `0` / `1` là lỗi khởi động |
| `FALLBACK_SYSTEM_PROMPT` | | câu viết chung | lời dặn nối sau `LLM_SYSTEM_PROMPT` ở lượt dự phòng |
| `FALLBACK_LABEL` | | `Kiến thức chung (không có trong tài liệu đã nạp) — cần kiểm chứng:` | nhãn đứng đầu câu dự phòng |
| `CALL_ONLY_REPLY` | | câu hỏi lại ngắn, nói chưa xem được ảnh / tệp kèm | câu cầu tự trả khi `question` chỉ là lời gọi bot (không hỏi EAIS hay model) |
| `IMAGE_REF_REPLY` | | câu hỏi lại ngắn, nói chưa xem được ảnh và nhờ mô tả hiện tượng nhìn thấy, lúc xuất hiện | câu cầu tự trả khi `question` trỏ tới ảnh kèm theo (không hỏi EAIS hay model) |
| `EAIS_URL` | khi `eais` hoặc có `EAIS_ROOMS` | | URL gốc của EAIS; cầu tự nối `/v1/ask` |
| `EAIS_TOKEN` | khi `eais` hoặc có `EAIS_ROOMS` | | token Bearer gọi EAIS |
| `CONVERSATION_PREFIX` | | `chat` | tiền tố của `conversation_id` khi gửi sang EAIS |

## Cấu hình phía ứng dụng chat

Ứng dụng chat cần cấu hình ba thứ:

- **URL hook:** `POST /v1/hooks/chat-question` trên địa chỉ cầu nghe (`EAIS_CHATBRIDGE_ADDR`).
- **Khoá Bearer:** đúng giá trị `EAIS_CHATBRIDGE_KEY`. Phía cầu khoá là BẮT BUỘC: thiếu thì cầu không khởi động, còn yêu cầu không có Bearer thì bị `401`.
- **URL callback:** nơi cầu POST câu trả lời. `host:port` của nó phải có trong `EAIS_CHATBRIDGE_CALLBACK_HOSTS`.

## Chạy thử

```sh
go build -o /tmp/chatbridge ./cmd/chatbridge

# máy chủ callback giả: in mọi POST nhận được
python3 -c 'import http.server as h
class H(h.BaseHTTPRequestHandler):
    def do_POST(s):
        print(s.rfile.read(int(s.headers["Content-Length"])).decode(), flush=True); s.send_response(200); s.end_headers()
h.HTTPServer(("127.0.0.1", 18199), H).serve_forever()' &

EAIS_CHATBRIDGE_KEY=khoa-thu EAIS_CHATBRIDGE_CALLBACK_HOSTS=127.0.0.1:18199 \
EAIS_CHATBRIDGE_LLM_BASE_URL=<URL gốc> EAIS_CHATBRIDGE_LLM_MODEL=<model> /tmp/chatbridge &

curl -sS -X POST http://127.0.0.1:18190/v1/hooks/chat-question -H 'Authorization: Bearer khoa-thu' -H 'Content-Type: application/json' -d "{
  \"request_id\":\"r1\",\"callback_url\":\"http://127.0.0.1:18199/cb\",\"question\":\"Xin chào\",
  \"conversation_id\":\"1\",\"message_id\":\"1\",\"sender_contact_id\":\"1\",
  \"expires_at\":\"$(date -u -d '+2 min' +%Y-%m-%dT%H:%M:%SZ)\"}"
```

Chế độ `eais` cần thêm `EAIS_CHATBRIDGE_MODE=eais`, `EAIS_CHATBRIDGE_EAIS_URL` (ví dụ server của `eais serve -dev`, xem `scripts/chay-thu.sh`) và `EAIS_CHATBRIDGE_EAIS_TOKEN`.

Test: `go test ./cmd/chatbridge`. Test dùng model, EAIS và ứng dụng chat giả bằng `httptest`.
