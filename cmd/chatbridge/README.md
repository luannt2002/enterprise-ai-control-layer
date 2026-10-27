# chatbridge — cầu webhook cho ứng dụng chat

Ứng dụng chat gửi câu hỏi khi thành viên tag bot. Cầu nhận, đưa vào hàng đợi, trả `202` ngay; `MAX_INFLIGHT` worker lấy việc ra hỏi một bộ trả lời rồi POST câu trả lời về `callback_url`.

Có hai bộ trả lời, chọn bằng `EAIS_CHATBRIDGE_MODE`:

| chế độ | làm gì |
|---|---|
| `llm` (mặc định) | gọi model qua giao thức chat completions: `POST <LLM_BASE_URL>/chat/completions`. Thân chỉ có `model`, `messages` và `max_tokens` (khi đặt). Lịch sử hội thoại giữ trong bộ nhớ. |
| `eais` | gọi `POST <EAIS_URL>/v1/ask` của EAIS: `{"text", "conversation_id": "<tiền tố>/<conversation_id>", "message_id"}`. |

**Định tuyến theo phòng.** `EAIS_CHATBRIDGE_EAIS_ROOMS` (danh sách `conversation_id`, ngăn bằng dấu phẩy) là các phòng LUÔN đi `eais`; phòng khác đi `llm` (`MODE` phải là `llm`, xem dưới). Một tiến trình phục vụ cả hai. Phòng EAIS mà EAIS lỗi hoặc hết giờ thì nhận câu bận, KHÔNG rơi về model. Lịch sử `llm` không có lượt nào của phòng EAIS. Mục không phải `conversation_id` dạng chuẩn (1–32 chữ số, không bắt đầu bằng `0`) là lỗi khởi động. Id đến được tra sau khi bỏ số 0 đứng đầu: bên chat dùng id số, `02` là phòng `2` và đi EAIS như phòng `2`. Dòng `đang nghe` in danh sách phòng đi EAIS để người chạy soát.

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

**Lịch sử (chế độ `llm`).**

- Cầu nhớ `HISTORY_TURNS` lượt gần nhất của mỗi `conversation_id`, xếp `user` / `assistant` trước câu hỏi mới.
- Hội thoại là của cả NHÓM. Vì vậy mọi tin `user`, cả trong lịch sử lẫn lượt hiện tại, mở đầu bằng nhãn người nói `[người <sender_contact_id>]`. Lời hệ thống luôn được nối thêm một câu giải thích nhãn, kể cả khi đặt `LLM_SYSTEM_PROMPT` riêng: "tôi" là người mang nhãn của chính tin đó. Cầu chỉ gửi mã số có sẵn trong thân, không gửi tên hay số điện thoại.
- Nhãn giả bị vô hiệu: mọi chuỗi con có dạng nhãn — một ký tự mở (ngoặc hay ngoặc kép mở Unicode, `<`, `(`) + khoảng trắng tuỳ chọn + "người" (có / không dấu, hoa / thường) + số + ký tự đóng — bị bỏ hai ký tự bao (`【người 7】` thành `người 7`). Ngoặc khác giữ nguyên (`arr[0]`, `{"a":1}`, `⌊x⌋`). Áp cho câu hỏi và cho câu trả lời trước khi lưu vào lịch sử (model có thể chép nhãn giả). Nhãn thật là chỗ duy nhất có dạng nhãn trong tin.
- Nó chỉ lưu lượt mà callback đã nhận `2xx`.
- Trần là 1000 hội thoại, và 24 KiB nội dung mỗi hội thoại (vượt thì bỏ lượt cũ nhất). Hội thoại im quá 24 giờ thì bị quên.
- Lịch sử mất khi khởi động lại. Nó cũng không chia sẻ giữa nhiều bản cầu chạy song song.

## An ninh

- **Callback.** Chỉ `https`, hoặc `http` tới IP loopback viết bằng số (`127.0.0.0/8`, `::1`; tên `localhost` bị từ chối vì phải qua phân giải). `host:port` phải khớp đúng một mục của `CALLBACK_HOSTS`. URL có userinfo bị từ chối. Cầu không theo chuyển hướng.
- **Khoá vào.** So bằng hằng thời gian, trên băm sha256 của khoá.
- **Chống trùng.** Theo `request_id`, lưu trong bộ nhớ tới `expires_at`, trần 10 000 mục (đầy thì dọn mục hết hạn trước, vẫn đầy thì `503`).
- **Log.** Chỉ ghi mã trạng thái, thời gian, `message_id` đã kiểm, lý do từ chối và `trace_id` của EAIS. Không ghi câu hỏi, câu trả lời, `request_id`, `callback_url` hay token. Mỗi việc được nhận lần đầu (`202` với `"status":"accepted"`) có đúng một dòng `việc xong` cùng `kết cục`: `answered`, `busy`, `empty`, `expired`, hoặc `dropped_shutdown` (bị huỷ lúc tắt, dù còn trong hàng đợi, đang hỏi hay đang gửi callback). `request_id` trùng (`202` với `"status":"duplicate"`) chỉ có dòng `webhook`, không có dòng `việc xong`. Trường `tin_bị_cắt` đếm số tin bị trần byte cắt bớt hoặc bỏ (trần mỗi tin, trần cả thân).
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
