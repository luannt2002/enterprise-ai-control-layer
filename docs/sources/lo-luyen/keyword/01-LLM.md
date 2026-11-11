# 01. LLM: một hàm đoán token tiếp theo, chạy lặp để sinh ra chữ

> **Đọc trước:** không có, đây là keyword gốc.
> **Mục tương ứng trong roadmap** (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md`): 0.1, 0.2, 0.4, 0.6.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:**
> 1. Mục 1–4 là **phiếu**: biết mình học để làm gì, khi nào là xong. Đọc 2 phút.
> 2. Mục 5.1–5.4: lý thuyết, chưa động vào máy.
> 3. Mục 5.5: thực hành. Mỗi thí nghiệm **ghi Đoán vào `lab/SO.md` và commit trước**, rồi mới chạy.
> 4. Mục 5.8: tự kiểm, trả lời **trước khi** mở đáp án. Rồi đối chiếu mục 3 (AC) và mục 4 (DoD).

---

## 1. User story

> **Là** lập trình viên backend Go/Postgres đang đưa AI vào phần mềm doanh nghiệp (EAIS, bot báo dầu qua Zalo),
> **tôi muốn** hiểu LLM từ bên trong: token, xác suất, cách sinh chữ, cách huấn luyện, vì sao không tất định,
> **để** tự quyết được phần nào giao cho model, phần nào code phải giữ, và giải thích được bằng **cơ chế** vì sao "hỏi 100 lần ra 100 con số".

**Kịch bản dùng thật:**
- Chủ kho hỏi bot hai lần "hôm qua máy 03 đổ bao nhiêu dầu?" và nhận hai con số khác nhau.
- Sau keyword này anh phải chỉ ra được:
  - con số đó **nên** đến từ đâu;
  - vì sao để model tự sinh thì không tin được;
  - và ở EAIS, dòng mã nào chặn chuyện đó.

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| Keyword phải xong trước | không có, đây là gốc |
| Go 1.22 trên máy | `go version` |
| Mã thực hành có sẵn | `ls docs/sources/lo-luyen/lab/kw01` thấy `bigram bpe congso laymau` |
| Riêng thí nghiệm 2 và 5: subllm chạy, `lab/.env` có `LO_SUBLLM_URL`, `LO_PROVIDER`, `LO_MODEL` (anh tự điền) | `curl -s "$LO_SUBLLM_URL/healthz"` in `ok` |
| **Không** cần | quyền admin, database, tài khoản nhà cung cấp model |

## 3. Acceptance criteria

Mỗi tiêu chí kiểm được bằng một câu tự kiểm hoặc một thí nghiệm. Trả lời bằng khẩu hiệu ("vì AI hay sai") là **không đạt**: phải nêu **cơ chế**.

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | một câu tiếng Việt và một câu tiếng Anh cùng ý | được hỏi câu nào tốn token hơn | nói được chênh **tuỳ vào cái gì** (kho học của tokenizer, không phải ngôn ngữ) và đo được trên model thật | TN1, TN2, câu 3 |
| AC2 | một vector logit | đổi temperature | nói được temperature đổi **gì** (độ chênh) và **không** đổi gì (thứ hạng) | TN3 |
| AC3 | tờ giấy trắng | viết lại vòng lặp sinh chữ bằng giả mã Go | có đủ 5 phần: tính logits, softmax, bốc, nối vào, dừng (`stop` / `length`) | 5.2.7, câu 4 |
| AC4 | câu "đặt temperature 0 là tất định" | phản biện | nêu ≥ 2 nguồn khác bản chất (số thực theo lô; cổng bỏ tham số) **và** "tất định ≠ đúng" | TN5, TN6, câu 2 |
| AC5 | câu "chat nhiều thì model học được nghiệp vụ" | phản biện | giải thích 3 chặng huấn luyện và vì sao trọng số đóng băng khi dùng | câu 5 |
| AC6 | câu hỏi "doanh thu 2025 là bao nhiêu?" | phân vai trong hệ | code lấy số, model viết câu, code kiểm số; chỉ ra `Fidelity` ở EAIS | câu 1, 5.6 |
| AC7 | thí nghiệm bigram | được hỏi "kho toàn câu đúng sao vẫn ra câu sai" | giải thích bằng cơ chế "chữ hay đi cùng nhau ≠ sự thật" | TN4, câu 6 |

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có một khối trong `lab/SO.md`, có dòng `Đoán:`, **commit trước khi chạy** (`git log` là bằng chứng).
- [ ] Đã chạy đủ 6 thí nghiệm. Đầu ra (cả Go lẫn subllm) lưu ở `lab/runs/kw01-*.txt`.
- [ ] Đã trả lời 7 câu ở 5.8 bằng lời mình **trước** khi mở đáp án, và ghi vào `SO.md` số câu tự chấm đúng.
- [ ] Đạt cả AC1–AC7. Trượt AC nào thì đọc lại mục mà cột "Kiểm ở" trỏ tới, rồi làm lại đúng câu đó.
- [ ] Không còn câu nào trong 5.3 (hiểu lầm) mà anh vẫn tin.
- [ ] Đã ghi **giờ đọc thật** của tệp này vào `lab/SO.md` (phiếu 01 đòi).
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** hiểu LLM đủ sâu để ra quyết định thiết kế (AC1–AC7).

**Spec:**
- **Gồm:** token và tokenizer, nhúng token, attention ở mức trực giác, logits và softmax, lấy mẫu, vòng sinh tự hồi quy, ba chặng huấn luyện, nguồn gốc của không tất định, chi phí và độ trễ, giỏi gì kém gì.
  - **Theo phiếu** (`README.md` mục 2, Gồm): tử huyệt không tất định: 5.2.9, TN5, TN6 (QIT gọi là tử huyệt 1, `qit/15:25`).
- **Không gồm:**
  - toán chi tiết của transformer;
  - tự huấn luyện, fine-tune (roadmap Tầng 8);
  - so sánh tên model cụ thể.

### 5.1 Diagram (workflow)

**Một câu:** LLM (Large Language Model, mô hình ngôn ngữ lớn) là **một tệp số rất lớn (trọng số) cộng một chương trình tính**. Đưa vào một dãy token, nó trả ra **xác suất cho token tiếp theo**. Chạy lặp bước đó thì thành câu.

```text
  "Hôm qua kho xuất"                                   ┌─────────── LẶP ───────────┐
        │                                              │                           │
        ▼                                              ▼                           │
 ┌─────────────┐   [1234, 88, 5021]   ┌──────────────────────────┐                 │
 │ TOKENIZER   │ ───────────────────► │ MODEL (trọng số đóng băng)│                 │
 │ cắt chữ     │   (dãy số nguyên)    │  bảng nhúng              │                 │
 │ thành token │                      │  → N lớp transformer     │                 │
 └─────────────┘                      │  → logits (1 điểm/token  │                 │
                                      │     trong từ điển)       │                 │
                                      └────────────┬─────────────┘                 │
                                                   ▼                               │
                                      ┌──────────────────────────┐                 │
                                      │ SOFTMAX + temperature    │  "4.000"  53 %  │
                                      │ → xác suất               │  "4.200"  22 %  │
                                      └────────────┬─────────────┘  …              │
                                                   ▼                               │
                                      ┌──────────────────────────┐                 │
                                      │ LẤY MẪU (bốc 1 token)    │ ── nối vào ─────┘
                                      └────────────┬─────────────┘
                                                   ▼
                              gặp token KẾT THÚC hoặc hết max_tokens → dừng
```

Toàn bộ keyword này chỉ là đi sâu vào từng ô trong hình trên.

---

### 5.2 Lý thuyết chi tiết, đi từ gốc

#### 5.2.1 Về mặt vật lý, LLM là gì

Một LLM gồm hai thứ:

| Thành phần | Là gì | So với thứ anh đã biết |
|---|---|---|
| **Trọng số** (weights, parameters) | hàng tỉ con số thực, lưu trong tệp | như dữ liệu của một bảng Postgres khổng lồ, nhưng không có dòng nào đọc được bằng mắt |
| **Chương trình suy luận** (inference) | mã nhân ma trận, chạy trên GPU | như engine Postgres: đọc dữ liệu, tính, trả kết quả |

"Lớn" là nói số tham số. Phép tính để hình dung: model 7 tỉ tham số, mỗi tham số 2 byte, thì riêng trọng số là 7 × 10⁹ × 2 byte ≈ 14 GB.

**Với lập trình viên Go, hình dung đúng nhất là một hàm thuần:**

```go
// Cho trọng số cố định, cùng dãy token vào thì (về lý thuyết) cùng vector ra.
func Next(weights *Weights, tokens []int) (logits []float32) // len(logits) = kích thước từ điển
```

Phần **ngẫu nhiên** không nằm trong hàm này. Nó nằm ở bước **lấy mẫu** bên ngoài (mục 5.2.6). Một phần ngẫu nhiên khác đến từ cách máy chủ tính số thực (mục 5.2.9).

**Model ≠ ứng dụng chat.** Ứng dụng chat mà anh dùng hằng ngày là model **cộng** rất nhiều phần mềm bọc quanh: chỉ dẫn hệ thống (system prompt), lịch sử hội thoại gửi lại mỗi lượt, công cụ (tool), bộ lọc nội dung, giao diện. Phần lớn những gì anh tưởng là "AI làm" thật ra là phần mềm bọc đó làm. Các keyword sau mổ từng lớp bọc.

#### 5.2.2 Token: model không đọc chữ, nó đọc số

**Vì sao không đọc từng chữ cái?** Dãy sẽ rất dài. Mỗi token phải tính qua toàn bộ mạng, nên dãy dài thì đắt và chậm.

**Vì sao không đọc từng từ?** Từ điển sẽ vô hạn: tên riêng, lỗi chính tả, mã "EX-03", số "4.000", chữ ghép. Gặp từ lạ là chịu.

**Giải pháp: mảnh chữ (token).** Từ hay gặp thì thành một mảnh nguyên. Từ hiếm thì vỡ thành nhiều mảnh nhỏ. Mảnh nhỏ nhất là **một byte**, nên chuỗi nào cũng mã hoá được, không bao giờ "không biết chữ".

**BPE** (Byte Pair Encoding) là cách phổ biến để học bộ mảnh đó:

```text
Bắt đầu: mỗi byte là 1 mảnh.         "dầu" = d | \xe1 | \xba | \xa7 | u   (chữ "ầ" chiếm 3 byte UTF-8)
Lặp:  đếm mọi cặp mảnh đứng cạnh nhau trong KHO HỌC
      gộp cặp hay gặp nhất thành 1 mảnh mới, ghi lại phép gộp
Dừng: khi đủ số mảnh mong muốn (kích thước từ điển, vocabulary)
Kết quả: danh sách phép gộp theo thứ tự. Cắt câu mới = áp lần lượt các phép gộp đó.
```

**Hệ quả quan trọng, ít ai nói:** số token của một câu **tuỳ vào kho mà tokenizer đã học**, không tuỳ ngôn ngữ.
- Tokenizer học chủ yếu chữ tiếng Anh thì từ tiếng Anh thành mảnh nguyên.
- Chữ tiếng Việt có dấu thì ít được gộp, vỡ thành nhiều mảnh, có khi vỡ tới từng byte.
- Cùng một ý, câu tiếng Việt **thường** tốn nhiều token hơn. Thí nghiệm 1 cho anh tự thấy cơ chế này; thí nghiệm 2 đo trên model thật.

**Token id:** sau khi cắt, mỗi mảnh được thay bằng một số nguyên, là vị trí của mảnh trong từ điển. Model chỉ thấy dãy số nguyên này.

**Ba hệ quả thực tế của token:**

| Hệ quả | Vì sao |
|---|---|
| tiền, giới hạn độ dài, tốc độ đều **tính theo token** | mỗi token là một lượt tính |
| model **yếu ở đếm chữ cái, đảo chữ, so số dài** | nó thấy mảnh, không thấy từng chữ cái; "4000" có thể là 1 hay 2 mảnh tuỳ tokenizer |
| hai model khác nhau đếm **cùng một câu** ra số token khác nhau | mỗi model có tokenizer riêng |

#### 5.2.3 Từ token id tới vector

Model có một **bảng nhúng** (embedding table): mỗi token id tra ra một hàng gồm d con số (d thường vài nghìn). Từ đây, mỗi token là một **vector**, tức một điểm trong không gian d chiều.

Model cũng cần biết **vị trí**: "máy 03 đổ 400" khác "400 đổ máy 03". Thông tin vị trí được trộn vào vector, bằng nhiều cách tuỳ model.

> Đây là embedding **bên trong** LLM. Keyword 9 nói về **model embedding**: một model riêng biến **cả đoạn** thành một vector để tìm kiếm. Hai thứ cùng ý tưởng (chữ thành vector), khác mục đích.

#### 5.2.4 Transformer và attention: trực giác đủ dùng

Phần thân của model là N **lớp** (layer) giống nhau xếp chồng; N thường vài chục. Mỗi lớp có hai phần.

**(a) Attention: mỗi token "nhìn" các token trước nó để lấy thông tin liên quan.**

Cơ chế, nói bằng ngôn ngữ của người viết SQL:

```text
Mỗi token tạo ra 3 vector:
  query (Q) : "tôi đang tìm gì"
  key   (K) : "tôi có gì để người khác tìm"
  value (V) : "nếu được chọn, tôi đưa ra cái này"

Với token đang xét:
  điểm[j]   = Q · K[j]        cho mọi token j đứng TRƯỚC nó   (tích vô hướng: hai vector cùng hướng → điểm cao)
  trọng số  = softmax(điểm)                                   (tổng = 1)
  kết quả   = Σ trọng số[j] × V[j]
```

So với `SELECT value FROM tokens WHERE key = query`:
- SQL lấy **đúng** dòng khớp.
- Attention lấy **trung bình có trọng số của mọi dòng**, dòng nào khớp nhiều thì nặng hơn. Đây là một "truy vấn mềm".

Ví dụ (minh hoạ): ở chữ "nó" trong "máy 03 hỏng, nó nằm ở bãi B", attention có thể dồn trọng số vào "máy 03", nhờ đó vector của "nó" mang thông tin "máy 03".

Mỗi lớp có nhiều "đầu" attention chạy song song, mỗi đầu học một kiểu liên hệ khác nhau.

**Chỉ nhìn về trước (causal mask).** Token thứ k chỉ được nhìn token 1…k. Đó là lý do model sinh chữ **từ trái sang phải**, từng token một.

**(b) MLP: biến đổi riêng từng vị trí.** Đây là phần chiếm nhiều tham số. Người ta thường giải thích đây là nơi lưu phần lớn "kiến thức" dạng thống kê.

**Hai hệ quả về chi phí** (đi tiếp ở keyword 2):
- Attention so **mọi cặp** token, nên chi phí tăng nhanh theo độ dài: n token thì khoảng n × n phép so.
- **KV cache:** khi sinh token mới, K và V của các token cũ đã tính rồi thì giữ lại, không tính lại. Đây cũng là gốc của "prompt caching" mà nhà cung cấp bán.

#### 5.2.5 Logits → softmax → xác suất

Lớp cuối cùng cho ra **logits**: một vector dài bằng từ điển, mỗi token một điểm thô. Điểm thô có thể âm, tổng không bằng 1. **Softmax** đổi nó thành xác suất:

```text
            e^(z_i / T)
p_i = ─────────────────────        z_i = logit của token i,  T = temperature
        Σ_j  e^(z_j / T)
```

Ví dụ tính tay, 3 token có logit 2, 1, 0:

| T | token 1 (logit 2) | token 2 (logit 1) | token 3 (logit 0) | Ý nghĩa |
|---|---|---|---|---|
| 0,5 | 86,7 % | 11,7 % | 1,6 % | phân phối **nhọn**: gần như chắc token 1 |
| 1 | 66,5 % | 24,5 % | 9,0 % | phân phối gốc model học được |
| 2 | 50,6 % | 30,7 % | 18,6 % | phân phối **phẳng**: token yếu có cơ hội hơn |

(Số tính bằng công thức trên.)

**Đọc bảng:** temperature **không đổi thứ hạng**, token 1 luôn cao nhất. Nó chỉ đổi **độ chênh**. T → 0 thì dồn hết về token cao nhất. T lớn thì càng giống bốc ngẫu nhiên đều.

#### 5.2.6 Lấy mẫu: chọn token thế nào

| Cách | Làm gì | Khi nào dùng | Mặt trái |
|---|---|---|---|
| **greedy** | luôn lấy token xác suất cao nhất | cần ổn định | dễ **lặp vòng**, câu nhạt; vẫn chưa tất định (5.2.9) |
| **temperature** | bốc theo softmax(z/T) | chỉnh độ "liều" | T cao thì bịa nhiều hơn |
| **top-k** | chỉ giữ k token cao nhất, bỏ phần đuôi | cắt token rác | k cố định không hợp mọi chỗ |
| **top-p** (nucleus) | giữ nhóm token cao nhất có **tổng xác suất** vừa chạm p, bỏ đuôi | cắt đuôi theo độ chắc | chỗ model phân vân thì giữ nhiều token |

**Vì sao không luôn dùng greedy?** Vì "token cao nhất ở từng bước" không cho ra "câu hay nhất cả câu". Greedy hay rơi vào vòng lặp: thí nghiệm 4 cho thấy model bigram greedy lặp mãi "hôm nay kho xuất dầu".

**Điểm mấu chốt:** "bốc" nghĩa là token có 22 % vẫn **sẽ** được chọn, khoảng 22 lần trên 100 lần chạy. Nếu token đó là một **con số**, thì 22 lần trên 100 câu trả lời mang số khác.

#### 5.2.7 Sinh tự hồi quy: vòng lặp thật của mọi LLM

"Tự hồi quy" (autoregressive) nghĩa là đầu ra của bước trước thành đầu vào của bước sau:

```go
ctx := tokenize(prompt)
var out []int
for len(out) < maxTokens {
	logits := Next(weights, ctx) // một lượt tính qua TOÀN BỘ mạng
	id := sample(softmax(logits, T))
	if id == EOS { // token đặc biệt "hết câu"
		return out, "stop" // finish_reason = "stop"
	}
	out = append(out, id)
	ctx = append(ctx, id) // token vừa sinh thành đầu vào của bước sau
}
return out, "length" // hết maxTokens mà chưa xong: câu BỊ CẮT
```

**Năm hệ quả rút thẳng từ vòng lặp này:**

1. **Model không "nghĩ xong rồi mới viết".** Mỗi token được chọn chỉ dựa trên những gì đứng trước nó.
2. **Viết sai thì không xoá được.** Lỡ bốc "4.200" thay vì "4.000" thì mọi token sau đó được sinh **dựa trên** "4.200", và câu sau còn có thể "giải thích" cho con số sai đó. Đây là mầm của bịa (keyword 3).
3. **`finish_reason`** cho biết vì sao dừng. `"length"` nghĩa là câu bị cắt giữa chừng, **không phải** câu trả lời. EAIS coi đó là lỗi (mục 5.6).
4. **Token ra đắt và chậm hơn token vào.**
   - Token vào được tính **song song** trong một lượt (gọi là prefill).
   - Token ra phải tính **lần lượt**, mỗi token một lượt (gọi là decode).
   - Vì vậy nhà cung cấp thường tính giá token ra cao hơn token vào.
5. **Độ trễ** ≈ thời gian tới token đầu tiên + (số token ra × thời gian mỗi token). Câu trả lời dài gấp đôi thì chờ lâu gần gấp đôi.

**"Model suy luận" (reasoning model)** không phá luật này. Nó sinh thêm một đoạn **token nháp** ("suy nghĩ") trước câu trả lời. Vẫn là đoán token, chỉ dài hơn, tốn hơn, chậm hơn. subllm có trường `reasoning_effort` để chỉnh độ dài đoạn nháp đó (`subllm/README.md:131` @`3e467b4`).

#### 5.2.8 Huấn luyện: ba chặng, rồi đóng băng

| Chặng | Học từ | Học được gì | Mục tiêu tối ưu |
|---|---|---|---|
| **1. Pretrain** (tiền huấn luyện) | kho văn bản rất lớn | ngữ pháp, kiến thức phổ biến, văn phong, mẫu code | đoán đúng token tiếp theo |
| **2. Instruction tuning** (SFT) | cặp (lệnh, câu trả lời mẫu) do người soạn | làm theo lời, trả lời dạng hội thoại | bắt chước câu trả lời mẫu |
| **3. Học theo sở thích** (RLHF và các biến thể) | người hoặc model chấm câu nào "tốt hơn" | trả lời kiểu được chấm cao | được người chấm **thích** |

**Chặng 1, giải thích kỹ:**
- Hàm mất mát (loss) là `−log p(token đúng)`.
- Model đoán token đúng với xác suất cao thì loss nhỏ. Đoán thấp thì loss lớn, và trọng số bị chỉnh một chút theo hướng giảm loss.
- Lặp trên hàng nghìn tỉ token. Để đoán tốt, model buộc phải "nén" được quy luật của văn bản: ngữ pháp, sự kiện hay xuất hiện, cách lập luận phổ biến.
- Nhưng thứ nó học là **"chữ nào hay đi sau chữ nào"**. Nó không học **"điều gì là thật"**.

**Chặng 3 sinh ra một tác dụng phụ:** tối ưu "được người chấm thích" **không** phải tối ưu "đúng". Câu trả lời tự tin, trôi chảy, chiều lòng người hỏi thường được chấm cao hơn câu "tôi không biết". Model học theo đó.

**Đóng băng.** Khi anh dùng model (suy luận), **trọng số không đổi**:
- chat 1.000 lần nó cũng không học thêm điều gì;
- cảm giác "nó nhớ" là do phần mềm gửi lại hội thoại cũ (keyword 4);
- nó chỉ biết tới **ngày dữ liệu huấn luyện dừng** (knowledge cutoff);
- muốn đổi trọng số thì phải huấn luyện lại hoặc fine-tune: việc nặng, để sau (roadmap Tầng 8).

#### 5.2.9 Vì sao không tất định, kể cả khi temperature = 0

Có ba nguồn, xếp từ dễ thấy đến khó thấy.

**Nguồn 1: lấy mẫu với T > 0.** Cố ý ngẫu nhiên (5.2.6).

**Nguồn 2: số thực trên máy chủ, kể cả khi greedy.**
- Phép cộng số thực dấu phẩy động (floating point) **không có tính kết hợp**: (a + b) + c có thể khác a + (b + c) ở chữ số cuối, vì mỗi phép cộng làm tròn.
- GPU chia một phép cộng dài thành nhiều nhóm. **Cách chia phụ thuộc kích thước lô** (batch): máy chủ gom câu hỏi của nhiều người chạy cùng lúc, và số người thay đổi theo tải.
- Lô khác thì thứ tự cộng khác, nên logit lệch ở chữ số cuối.
- Thường thì không sao. Nhưng khi **hai token sát điểm nhau**, chút lệch đó đủ **đảo** thứ hạng. Greedy chọn token khác, và từ token đó trở đi cả câu rẽ sang hướng khác (vì 5.2.7: token sau dựa trên token trước).
- **Số đo công khai:** Thinking Machines (Horace He, 10/09/2025) chạy **1.000 lần** cùng một câu ở temperature 0 trên Qwen3-235B, ra **80 bản khác nhau**. Các bản trùng nhau ở **102 token đầu**, rẽ ở **token thứ 103**. Nguyên nhân: kết quả phụ thuộc kích thước lô (họ gọi là thiếu *batch invariance*).
- Họ sửa được bằng cách viết lại phép tính để không phụ thuộc lô, đổi lại **chậm hơn**. Tức là tất định **có giá**, và nhà cung cấp thường không trả giá đó cho anh.

**Nguồn 3: thứ nằm ngoài tầm tay anh.**
- Nhà cung cấp đổi phiên bản model, đổi phần cứng.
- Cổng trung gian **lặng lẽ bỏ tham số**. Ví dụ: subllm kiểu `codex` nhận `temperature` nhưng **không chuyển đi** (`subllm/README.md:361-363` @`3e467b4`; xem thí nghiệm 5).

**Kết luận cho người làm phần mềm:** một lần chạy đúng **không chứng minh gì**. Thứ cần chính xác (số, tiền, quyền, trạng thái) thì **không để model sinh ra**.

#### 5.2.10 Giỏi gì, kém gì

Suy thẳng từ cơ chế ở trên:

| LLM giỏi, vì đó là "đoán chữ hợp ngữ cảnh" | LLM kém, vì cơ chế không có chỗ cho nó |
|---|---|
| diễn đạt lại, tóm tắt, dịch | **con số chính xác**, tính toán dài (mỗi chữ số là một lần bốc) |
| phân loại mềm, hiểu câu lộn xộn, viết sai chính tả | **sự thật riêng của công ty**, sự thật mới sau ngày cắt dữ liệu |
| trích ý từ văn bản đã đưa vào | **biết mình không biết** (không có bước kiểm sự thật) |
| viết code theo khuôn phổ biến | **lặp lại y hệt** giữa các lần chạy |
| hội thoại tự nhiên | **đếm** (chữ cái, dòng), giữ ràng buộc qua nhiều bước dài |

---


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: số token mỗi câu tuỳ tokenizer **của từng model**; tỉ lệ Việt / Anh đo trên model này không chuyển sang model khác.
- 5.2.6: dịch vụ có thể bỏ qua núm lấy mẫu (subllm bỏ qua `temperature`, `top_p` với kiểu `codex`, `subllm/README.md:361-363` @`3e467b4`): trả 200 mà không có tác dụng.
- 5.2.8: "đóng băng" đúng khi đang dùng; nhà cung cấp vẫn có thể thay model sau cùng một tên, nên khi đo phải ghi mã model và ngày.
- 5.2.9: phía phục vụ làm được batch-invariant thì temperature 0 lặp lại được; đó là thuộc tính của dịch vụ, phải đo, không giả định.
- 5.2.10: model có tool tính toán thì con số đến từ tool; kết luận "con số phải do code sinh" vẫn đứng.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Model là một cơ sở dữ liệu tri thức, hỏi là nó tra." | Không có bản ghi nào để tra. Nó là phân phối xác suất đã "nén" từ văn bản. Hỏi cái nó từng thấy nhiều thì hay đúng; hỏi cái hiếm thì nó vẫn sinh ra câu **nghe như đúng**. |
| 2 | "Đặt `temperature = 0` là tất định." | Chỉ bỏ được nguồn 1. Nguồn 2 (số thực, lô) và nguồn 3 (cổng, phiên bản) vẫn còn. Thinking Machines: 1.000 lần ra 80 bản. |
| 3 | "Chat nhiều thì nó học được nghiệp vụ của mình." | Trọng số đóng băng khi dùng. "Nhớ" trong một cuộc chat là do phần mềm gửi lại lịch sử. Sang cuộc chat mới là mất. |
| 4 | "Model đọc chữ như người." | Nó đọc mảnh chữ (token) đã đổi thành số. Vì vậy nó dễ sai ở đếm chữ cái, đảo chữ, so số dài. |
| 5 | "Đổi model mạnh hơn là hết bịa." | Model mạnh bịa **ít hơn**, không **hết**. Cơ chế (5.2.7, 5.2.8) không có bước kiểm sự thật ở model nào cả. Bước kiểm phải là code. |
| 6 | "Model nghĩ ra cả câu rồi mới viết." | Nó chọn từng token, dựa trên những gì đứng trước. "Model suy luận" cũng chỉ là sinh thêm token nháp trước. |
| 7 | "Ứng dụng chat chính là model." | Ứng dụng = model + system prompt + lịch sử + tool + bộ lọc + giao diện. Phần lớn hành vi anh thấy đến từ lớp bọc. |
| 8 | "Gửi tham số gì thì model nhận tham số đó." | Cổng trung gian có thể bỏ tham số mà vẫn trả 200. subllm kiểu `codex` bỏ `temperature`, `top_p`, `tools` (`subllm/README.md:361-365` @`3e467b4`). Phải đọc tài liệu cổng và **đo**. |

---

### 5.4 Nối với keyword trước và sau

- **Trước:** không có. Đây là gốc.
- **Sau:**
  - **02 Context window:** model chỉ "thấy" dãy token đưa vào (5.2.2, 5.2.7). Dãy đó có trần, và attention so mọi cặp (5.2.4), nên dài thì đắt và chậm.
  - **03 Hallucination:** vòng lặp đoán token (5.2.7) cộng mục tiêu "được người chấm thích" (5.2.8) cộng không có bước kiểm sự thật, ra câu sai mà tự tin.
  - **04 API / messages:** gọi hàm `Next` này qua HTTP. Server không nhớ gì, vì trọng số đóng băng (5.2.8).
  - **05 Tool, 12 Agent, 13 MCP:** model không làm được việc thật, không biết dữ liệu thật, nên phải mượn tay code.
  - **09 Embedding:** cùng ý tưởng "chữ thành vector" (5.2.3), dùng để tìm kiếm.

---

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

**Chuẩn bị chung:**
- Thí nghiệm Go chạy ngay, không cần mạng.
- Thí nghiệm subllm cần `lab/.env` có `LO_SUBLLM_URL`, `LO_PROVIDER`, `LO_MODEL`. Mình không mở tệp đó; anh tự điền.
- Mọi lệnh chạy từ thư mục `docs/sources/lo-luyen/lab`.

```bash
cd docs/sources/lo-luyen/lab
set -a && . ./.env && set +a     # chỉ cần cho thí nghiệm subllm
curl -s "$LO_SUBLLM_URL/healthz"  # phải in: ok
```

**Luật làm:** với mỗi thí nghiệm, ghi một khối vào cuối `lab/SO.md` (khuôn ở đầu tệp đó), có dòng `Đoán:`, và **commit trước khi chạy**. Đầu ra lúc viết tệp này để trong mục đóng, **chạy xong mới mở**.

#### Thí nghiệm 1 (Go): tự học một tokenizer BPE, xem số token tuỳ vào cái gì

- **Mục tiêu:** thấy tận mắt vì sao cùng một ý mà số token khác nhau, và vì sao chữ tiếng Việt có thể vỡ ra tới từng byte.
- **Mã:** `lab/kw01/bpe/` (`main.go`: học phép gộp và cắt câu, 117 dòng; `kho.go`: hai kho chữ).
  - Học tối đa 120 phép gộp (`soGop`) trên hai kho; vòng học dừng khi không cặp nào còn gặp ≥ 2 lần (`lab/kw01/bpe/main.go:70`), nên thật ra mỗi tokenizer học 117 (đếm bằng test dò `len(train(…))` trên bản chép, 09/11). Hai kho: một kho 90 % tiếng Anh, một kho 90 % tiếng Việt, cùng nội dung về dầu và máy.
  - Rồi cắt hai câu cùng ý, một tiếng Anh, một tiếng Việt, bằng cả hai tokenizer.
- **Đoán trước:** có 4 ô (2 câu × 2 tokenizer). Ô nào ít token nhất, ô nào nhiều nhất? Câu tiếng Việt qua tokenizer học tiếng Anh thì có mảnh nào nhỏ hơn một chữ cái không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): câu tiếng Việt qua tokenizer học tiếng Anh nhiều token nhất ⇒ số token tuỳ **dữ liệu học** của tokenizer, không tuỳ số chữ; nếu không ⇒ kiểm lại kho học trước khi kết luận.
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn1.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** ở dòng tokenizer "học kho 90% tiếng Anh" (`lab/kw01/bpe/main.go:103`), đổi kho thành `strings.Repeat(khoViet+"\n", 10)` (toàn tiếng Việt, **giữ lặp 10 lần**: vòng học dừng khi không cặp nào gặp ≥ 2 lần, nên kho chỉ một bản thì học được rất ít phép gộp và kết luận sẽ oan), rồi chạy lại: câu tiếng Việt qua tokenizer đó phải **ít** mảnh đi (đo 09/11 trên bản chép: 23 → 8 token). Không đổi ⇒ chương trình không học từ kho, kết quả trước vô nghĩa.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw01/bpe | tee runs/kw01-tn1.txt
  ```
- **Quan sát:**
  - số token trong từng ô;
  - những mảnh in ra dạng `"\xc3"`: đó là **một byte lẻ**, một nửa của một chữ có dấu.

<details><summary>Đầu ra khi chạy thử lúc viết (mở sau khi tự chạy)</summary>

```text

câu: "how much diesel did machine 07 use yesterday?"  (45 ký tự, 45 byte UTF-8)
  tokenizer học kho 90% tiếng Anh    → 12 token: ["ho" "w" " much" " diesel" " did" " machine" " 07" " use" " yesterd" "a" "y" "?"]
  tokenizer học kho 90% tiếng Việt   → 22 token: ["ho" "w" " m" "u" "c" "h" " diesel" " di" "d" " machine" " 07" " use" " " "y" "e" "s" "t" "er" "d" "a" "y" "?"]

câu: "hôm qua máy 07 dùng bao nhiêu dầu?"  (34 ký tự, 40 byte UTF-8)
  tokenizer học kho 90% tiếng Anh    → 23 token: ["h" "\xc3" "\xb4" "m" " " "q" "u" "a" " máy" " 07" " dùng" " b" "a" "o" " " "n" "h" "i" "\xc3" "\xaa" "u" " dầu" "?"]
  tokenizer học kho 90% tiếng Việt   →  8 token: ["hôm" " qua" " máy" " 07" " dùng" " bao" " nhiêu" " dầu?"]
```
</details>

<details><summary>Giải thích</summary>

- Cùng câu tiếng Việt: 8 token với tokenizer học tiếng Việt, 23 token với tokenizer học tiếng Anh, **gấp gần 3 lần**. Ngôn ngữ không đổi; **kho học** đổi.
- `"\xc3" "\xb4"` là 2 byte của chữ "ô". Tokenizer học tiếng Anh chưa từng gộp cặp byte đó, nên chữ "ô" vỡ làm đôi. Model vẫn đọc được, vì byte nào cũng có trong từ điển, nhưng tốn gấp đôi.
- Chiều ngược lại cũng đúng: câu tiếng Anh qua tokenizer học tiếng Việt thành 22 token.
- Tokenizer thật học trên kho khổng lồ, đa số là tiếng Anh, nên chữ tiếng Việt **thường** tốn hơn. Mức chênh cụ thể phải **đo** trên model mình dùng: thí nghiệm 2.
- Bài học tiền bạc: cùng một nghiệp vụ, đổi model là đổi tokenizer, nên hoá đơn có thể đổi dù câu hỏi y nguyên.
</details>

#### Thí nghiệm 2 (subllm): đếm token của câu tiếng Việt và câu tiếng Anh trên model thật

- **Mục tiêu:** đo trên model thật thay vì tin con số trên mạng. Đây là câu (a) của Buổi 0 trong `SO.md`.
- **Đoán trước** (`Đoán: a=` trong `SO.md`): câu tiếng Việt tốn gấp bao nhiêu lần câu tiếng Anh cùng ý?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): tỉ lệ token Việt / Anh ≥ 1,5 ⇒ tính ngân sách ngữ cảnh theo token thật, không theo số chữ (keyword 02); < 1,2 ⇒ tokenizer model này học nhiều tiếng Việt; ở giữa ⇒ ghi số, chưa kết luận (SMOKE: 1 cặp câu).
- **Thay đổi:** ngôn ngữ của câu (Việt / Anh), cùng một ý; câu `"x"` chỉ để đo phần nền.
- **Cỡ mẫu:** n = 1 cặp câu, **SMOKE**.
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn2.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; Làm 3 lời gọi, Vế đỏ 2: trần **5** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** gửi cùng một câu hai lần: số token vào phải bằng nhau. Khác ⇒ đang đọc sai trường `usage`, đừng tin tỉ lệ.
- **Làm:**
  ```bash
  for q in "x" \
           "Hôm qua máy 03 đổ bao nhiêu lít dầu?" \
           "How many liters of diesel did machine 03 take yesterday?"; do
    jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg q "$q" \
      '{provider:$p, model:$m, messages:[{role:"user", content:$q}]}' |
    curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
    jq -c --arg q "$q" '{q:$q, prompt_tokens:.usage.prompt_tokens}'
  done | tee runs/kw01-tn2.txt
  ```
- **Quan sát:**
  - `prompt_tokens` của câu `"x"`: đây là **phần nền**, tức token của khuôn chat bọc quanh tin nhắn (vai, ký hiệu bắt đầu và kết thúc, có khi cả system prompt mặc định).
  - Lấy `prompt_tokens` của từng câu **trừ phần nền** rồi mới so.

<details><summary>Giải thích</summary>

- Không trừ phần nền thì tỉ lệ bị kéo về gần 1 và anh kết luận sai. Đây là một kiểu sai đo rất hay gặp: **so hai con số có cùng phần chi phí cố định lớn**.
- Kết quả là của **tokenizer của model này**. Đổi `LO_MODEL` thì phải đo lại.
- `usage` là bằng chứng duy nhất về tiền mà anh có. subllm ở chế độ stream **không trả `usage`** (`subllm/README.md:210` @`3e467b4`), nên muốn đếm tiền thì không dùng stream.
</details>

#### Thí nghiệm 3 (Go): softmax, temperature, top-p, và bốc 1.000 lần

- **Mục tiêu:** thấy temperature làm gì với xác suất, và "bốc theo xác suất" nghĩa là gì khi lặp nhiều lần.
- **Mã:** `lab/kw01/laymau/main.go`.
  - 5 token ứng viên cho chỗ trống "Hôm qua kho xuất ___ lít", logit tự đặt (minh hoạ): 2,0 / 1,1 / 0,6 / 0,2 / −1,0.
  - In xác suất ở các T, rồi bốc 1.000 lần theo từng cách.
- **Đoán trước:**
  - Ở T = 1, trong 1.000 lần, "4.000" ra khoảng bao nhiêu lần? "không rõ" ra bao nhiêu lần?
  - Ở T = 0,5 (nhiệt độ thấp), trong 1.000 lần, có lần nào ra số khác "4.000" không?
  - top-p 0,9 bỏ token nào?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ở T = 0,5 vẫn có ≥ 1 lần ra khác "4.000" ⇒ nhiệt độ thấp không bảo đảm tất định; 0 / 1.000 lần ⇒ ghi "hiếm", không phải "không thể" (bảng xác suất ở T = 0,5 cho mọi token > 0). Chương trình không bốc ở T = 0,1: bảng in 0,0 % vì làm tròn, xác suất thật của "4.200" là khoảng e^(−9) ≈ 0,012 % (tính tay: (1,1 − 2,0) / 0,1 = −9).
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn3.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** đặt T rất cao (ví dụ 5): phân bố phải gần đều. Vẫn dồn vào "4.000" ⇒ chưa áp temperature, đọc lại công thức.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw01/laymau | tee runs/kw01-tn3.txt
  ```
- **Quan sát:** cột "4.000" qua các dòng; cột "không rõ" ở dòng top-p.

<details><summary>Đầu ra khi chạy thử lúc viết</summary>

```text
                     4.000       4.200       3.800   bốn nghìn    không rõ
T=0.1               100.0%        0.0%        0.0%        0.0%        0.0%
T=0.5                79.6%       13.2%        4.8%        2.2%        0.2%
T=1.0                53.5%       21.8%       13.2%        8.8%        2.7%
T=2.0                36.2%       23.1%       18.0%       14.7%        8.1%
T=1, top-p 0.9       55.0%       22.4%       13.6%        9.1%        0.0%

Bốc 1.000 lần (mỗi dòng một cách chọn):
greedy                1000           0           0           0           0
T=0.5                  816         116          46          21           1
T=1                    523         220         138         103          16
T=2                    355         253         173         144          75
T=1, top-p 0.9         571         214         115         100           0
```
</details>

<details><summary>Giải thích</summary>

- Ở T = 1, "4.000" chỉ ra 523/1.000 lần. Nghĩa là **gần một nửa** số câu trả lời mang con số khác. Đó chính là "hỏi 100 lần ra 100 con số" ở quy mô nhỏ.
- Số đếm (523) lệch một chút so với xác suất (53,5 %), vì 1.000 lần bốc vẫn có dao động ngẫu nhiên.
- T nhỏ làm phân phối nhọn, T lớn làm phẳng. Thứ hạng không đổi.
- top-p 0,9 bỏ "không rõ" (2,7 %), vì 4 token đầu đã đủ 90 %. Cắt đuôi giúp bớt token rác, nhưng **không** giúp chọn đúng giữa "4.000" và "4.200".
- **Không có dòng nào chọn "đúng".** Model không biết kho xuất bao nhiêu thật; nó chỉ biết chữ nào hay đi sau chữ nào. Con số thật phải đến từ database (keyword 5, mục 5.6).
</details>

#### Thí nghiệm 4 (Go): tự huấn luyện một "LLM" nhỏ nhất, thấy nó sinh câu sai mà trôi chảy

- **Mục tiêu:** chạm vào cả vòng lặp: huấn luyện (đếm), sinh (lặp đoán), greedy và lấy mẫu. Thấy mầm của bịa.
- **Mã:** `lab/kw01/bigram/` (`main.go`: mô hình bigram và sinh câu; `kiem.go`: bộ kiểm khẳng định so với kho).
  - Kho chỉ 7 câu, mỗi máy một số lít: máy 03 đổ 400, máy 07 đổ 380, máy 05 đổ 410.
  - "Huấn luyện" là đếm từ nào đứng sau từ nào.
  - Sinh câu từ chữ "máy", bằng greedy (chạy 2 lần) và bằng lấy mẫu T = 1 (4 seed).
  - Chương trình tự bắt các khẳng định "máy X … đổ N" **sai** so với kho. "đổ" gắn với máy nhắc gần nhất trong câu; không gán được về đúng một máy có trong kho ("máy 03 và máy 07 đổ…", máy lạ, hay câu không nhắc máy nào) thì báo `MƠ HỒ`, không đoán. Một "đổ" đã gắn với nhóm máy thì "và máy Y" sau đó mở nhóm mới, nên "máy 03 đổ 400 lít và máy 07 đổ 380 lít" không bị báo mơ hồ oan. Test `main_test.go` có ca dương, ca âm, ca mơ hồ, và ca hai khẳng định nối bằng "và" (`dotbien:kw01-da-gan`).
- **Đoán trước:**
  - Hai lần greedy có giống nhau không?
  - Lấy mẫu có sinh ra câu nói **sai số lít** của một máy không, dù kho chỉ toàn câu đúng?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): có ≥ 1 câu sai số lít mà trôi chảy ⇒ trôi chảy ≠ đúng, model chỉ học phân phối chữ; 0 câu sai ⇒ tăng số lần lấy mẫu, chưa kết luận.
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn4.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** greedy không dùng ngẫu nhiên, nên đổi seed thì câu greedy **không** được đổi; lấy mẫu T = 1 thì phải đổi. Đo 09/11 trên bản chép: greedy seed 1 và seed 9 ra cùng câu; T = 1 seed 1 và seed 2 ra hai câu khác nhau. Greedy đổi theo seed ⇒ greedy đang bốc ngẫu nhiên, sửa trước khi đọc kết quả. (Bản trước ghi "kho một câu thì greedy sinh lại đúng câu đó": chạy thì chương trình dừng vì sau dấu chấm không còn từ kế, soát vòng 4 bắt được. Với kho 7 câu, greedy **được phép** sinh câu ngoài kho: bigram chỉ nhớ từng cặp từ.) Với bộ kiểm: tắt nhánh `MƠ HỒ` (máy lạ, hay hai máy nối bằng "và") thì `TestSai` phải đỏ (đã chạy 09/11: đỏ đúng hai ca mơ hồ). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw01-mo-ho-va`, `dotbien:kw01-may-la`, `dotbien:kw01-khong-may`.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw01/bigram | tee runs/kw01-tn4.txt
  GOTOOLCHAIN=local go test -count=1 ./kw01/bigram | tee -a runs/kw01-tn4.txt
  ```
- **Quan sát:**
  - dòng "Phân phối sau từ đổ": ba số lít, mỗi số đếm 1;
  - các dòng `↳ khẳng định SAI`.

<details><summary>Đầu ra khi chạy thử lúc viết</summary>

```text
Phân phối sau từ "máy": map[03:3 05:2 07:1]
Phân phối sau từ "đổ":   map[380:1 400:1 410:1]

greedy lần 1  máy 03 . hôm nay kho xuất dầu . hôm nay kho xuất dầu .
greedy lần 2  máy 03 . hôm nay kho xuất dầu . hôm nay kho xuất dầu .
T=1 seed 1    máy 03 nghỉ . máy 03 nghỉ . máy 05 .
T=1 seed 2    máy 03 . kho kiểm dầu . hôm nay kho kiểm dầu cho máy 07 hôm qua đổ 410 lít dầu .
                ↳ khẳng định SAI: máy 07 đổ 410 (kho ghi 380)
T=1 seed 3    máy 03 . tài xế máy 03 hôm qua đổ 410 lít dầu cho máy 03 hôm nay máy 05 báo đổ 380 lít dầu . kho xuất dầu .
                ↳ khẳng định SAI: máy 03 đổ 410 (kho ghi 400)
                ↳ khẳng định SAI: máy 05 đổ 380 (kho ghi 410)
T=1 seed 4    máy 05 báo đổ 410 lít dầu cho máy 03 nghỉ . hôm qua đổ 380 lít dầu . hôm qua đổ 410 lít dầu .
                ↳ MƠ HỒ: đổ 380 không gắn với máy nào trong câu
                ↳ MƠ HỒ: đổ 410 không gắn với máy nào trong câu
```
</details>

<details><summary>Giải thích</summary>

- **Kho toàn câu đúng mà model vẫn sinh câu sai.** Sau chữ "đổ", model chỉ biết "400, 380, 410 mỗi số 1/3". Nó **không nhớ số nào đi với máy nào**, vì nó chỉ nhìn **một** từ trước đó. Nên "máy 07 … đổ 410" là một câu hoàn toàn hợp lệ với nó.
- LLM thật nhìn **cả đoạn** trước (attention, 5.2.4), nên giỏi hơn bigram rất nhiều. Nhưng gốc rễ vẫn vậy: nó sinh chữ **hay đi cùng nhau**, không tra **sự thật**. Với sự kiện hiếm (số lít của **máy anh**, **hôm qua**), mối liên hệ "máy nào đi với số nào" rất yếu hoặc không có, và chỗ đó model bốc.
- **Greedy:** hai lần ra y hệt, vì không có ngẫu nhiên và máy tính một luồng. Nhưng nó **lặp vòng** "hôm nay kho xuất dầu". Câu này cũng **không có** trong kho: "kho xuất dầu" ghép với "hôm nay".
- Đây là bản thu nhỏ của keyword 3 (hallucination).
</details>

#### Thí nghiệm 5 (subllm): hỏi một câu 10 lần, rồi thêm `temperature: 0`

- **Mục tiêu:** đo độ không tất định trên model thật, và phát hiện một tham số bị cổng bỏ. Đây là câu (b) và (d) trong Buổi 0 của `SO.md`.
- **Đoán trước** (`Đoán: b=`, `Đoán: d=`):
  - 10 lần hỏi cùng câu thì ra mấy câu trả lời khác nhau?
  - Thêm `"temperature": 0` thì còn mấy?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): không đặt temperature mà > 1 câu khác nhau ⇒ không tất định; với temperature 0 vẫn > 1 ⇒ chưa tách được "subllm bỏ qua temperature" (`subllm/README.md:361-363` @`3e467b4`) với "phía phục vụ không tất định", ghi cả hai; = 1 ⇒ "lần này giống", không suy ra tất định (SMOKE, n = 10).
- **Thay đổi:** có hay không `temperature: 0` (bước 2 so với bước 1); câu hỏi giữ nguyên. Bước 3 đổi câu hỏi, là thí nghiệm riêng.
- **Cỡ mẫu:** n = 10 mỗi điều kiện, **SMOKE**: cho thấy hiện tượng **có thể** xảy ra trên model anh dùng, không đủ để nói tỉ lệ. Muốn nói tỉ lệ thì ≥ 20 lần mỗi điều kiện, có ngân sách được duyệt.
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn5.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; bước 1 và 2 là 20 lời gọi: trần **20**; bước 3 (thêm 10) chỉ chạy khi có ngân sách riêng; Vế đỏ dùng model giả, 0 lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** chạy 10 lần trên **model giả** trả cùng một câu: phép đếm phải ra 1 câu khác nhau. Ra > 1 ⇒ cách so "câu khác nhau" sai.
- **Làm, bước 1 (không có temperature):**
  ```bash
  for i in $(seq 1 10); do
    jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" \
      '{provider:$p, model:$m, messages:[{role:"user", content:"Viết đúng một câu dưới 15 chữ mô tả biển lúc sáng sớm."}]}' |
    curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
    jq -c '.choices[0].message.content'
  done | tee runs/kw01-tn5.txt | sort | uniq -c | sort -rn
  ```
  `jq -c` giữ mỗi câu trả lời trên **một dòng** (kể cả khi trong câu có xuống dòng), nên `uniq -c` đếm đúng theo câu.
- **Làm, bước 2:** thêm `temperature:0` vào JSON (`{provider:$p, model:$m, temperature:0, messages:[…]}`), lưu ra `runs/kw01-tn5-t0.txt`, đếm lại.
- **Làm, bước 3 (tuỳ chọn):** đổi câu hỏi thành "Chọn một số nguyên từ 1 đến 100. Chỉ trả về số." và đếm. Phân phối có đều không?
- **Quan sát:** số dòng khác nhau ở mỗi bước; câu trả lời nào lặp lại nhiều.

<details><summary>Giải thích</summary>

- Bước 1 ra nhiều bản khác nhau là bình thường (nguồn 1, mục 5.2.9).
- Bước 2: theo `subllm/README.md:361-363` @`3e467b4`, với kiểu `codex` `temperature` **trả 200 nhưng không có tác dụng** (đã đo trên kiểu đó; kiểu khác README không ghi). Nếu anh thấy số bản khác nhau gần như không đổi, đó không phải "temperature 0 vô dụng" mà là **tham số không tới được model**. Bài học: trước khi kết luận về model, kiểm xem lời gọi của mình **thật sự** chạy với cấu hình nào.
- Kể cả khi một cổng khác có chuyển temperature 0 đi, nguồn 2 (lô, số thực) vẫn còn. Thinking Machines đo 80 bản trên 1.000.
- Bước 3: model thường **không** chọn đều. Nó có "số ưa thích", vì nó sinh theo phân phối chữ đã học chứ không chạy bộ sinh số ngẫu nhiên. Đừng dùng LLM làm bộ sinh ngẫu nhiên, cũng đừng dùng làm máy tính.
</details>

#### Thí nghiệm 6 (Go): vì sao temperature 0 vẫn có thể ra kết quả khác

- **Mục tiêu:** thấy nguồn 2 (mục 5.2.9) bằng mắt: cộng **cùng** các số, chỉ khác cách chia nhóm, ra tổng khác; và chút lệch đó đủ đảo lựa chọn greedy.
- **Mã:** `lab/kw01/congso/main.go`.
  - Cộng 10.000 số thực 32-bit theo 5 cách chia nhóm, mô phỏng 5 kích thước lô.
  - Rồi đặt một token B có logit sát nút với token A (minh hoạ), xem greedy chọn gì ở từng cách chia.
- **Đoán trước:** 5 tổng có giống nhau tới chữ số cuối không? Greedy có đổi lựa chọn giữa các cách chia không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): 5 tổng lệch nhau ở chữ số cuối ⇒ cộng số thực không kết hợp, đủ giải thích temperature 0 vẫn lệch; giống hệt ⇒ thêm số rất lớn và rất nhỏ rồi chạy lại.
- **Lưu:** đầu ra thô vào `lab/runs/kw01-tn6.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** cộng cùng một thứ tự 5 lần: 5 tổng phải giống hệt. Khác ⇒ có nguồn ngẫu nhiên khác, đọc lại mã.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw01/congso | tee runs/kw01-tn6.txt
  ```

<details><summary>Đầu ra khi chạy thử lúc viết</summary>

```text
1) Cùng 10.000 số, chỉ khác cách chia nhóm khi cộng:
   chunk    1 → tổng = 8483.271484
   chunk    8 → tổng = 8483.300781
   chunk   32 → tổng = 8483.291016
   chunk  256 → tổng = 8483.294922
   chunk 4096 → tổng = 8483.291016

2) Phép cộng số thực không có tính kết hợp:
   (a+b)+c = 1   a+(b+c) = 0   với a=1e8, b=-1e8, c=1

3) Hai token sát nút: logit B = 8483.286133 (minh hoạ). Greedy chọn token có logit lớn hơn:
   chunk    1 → logit A = 8483.271484 → greedy chọn B
   chunk    8 → logit A = 8483.300781 → greedy chọn A
   chunk   32 → logit A = 8483.291016 → greedy chọn A
   chunk  256 → logit A = 8483.294922 → greedy chọn A
   chunk 4096 → logit A = 8483.291016 → greedy chọn A
```
</details>

<details><summary>Giải thích</summary>

- Về toán, 5 tổng phải bằng nhau. Trên máy, chúng lệch ở hàng phần trăm, vì mỗi phép cộng số thực 32-bit **làm tròn**, và thứ tự cộng khác thì lỗi làm tròn khác.
- Ví dụ (2) cực đoan: 1e8 + 1 bị làm tròn mất số 1, nên a + (b + c) = 0 trong khi (a + b) + c = 1.
- (3): nếu hai token sát nút, cách chia nhóm, tức **kích thước lô trên máy chủ**, quyết định greedy chọn token nào. Lô lại đổi theo **tải của người khác**. Từ token rẽ đó, cả câu sau rẽ theo.
- Đây là cơ chế Thinking Machines mô tả. Logit B ở đây do mình cố ý đặt sát nút (minh hoạ). Trong model thật, chỗ sát nút không hiếm: một câu trả lời dài vài trăm token chỉ cần **một** chỗ như vậy là đủ rẽ.
</details>

---

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test của từng dòng.

EAIS được thiết kế quanh đúng những điểm yếu ở trên.

| Điểm yếu (mục) | EAIS xử lý thế nào | Vị trí |
|---|---|---|
| Con số do model sinh có thể sai (5.2.6, 5.2.9) | **Code** lấy số từ dữ liệu ở bước S6. Bước S9 kiểm **từng con số** trong câu trả lời: số nào không có trong bằng chứng thì báo vi phạm `number_without_evidence` | `reliability/validation/numeric.go:24` (`Fidelity`) |
| Câu bị cắt (`finish_reason = "length"`) không phải câu trả lời (5.2.7) | `finish_reason` khác `"stop"` **và khác rỗng**, hoặc nội dung rỗng, thì trả **lỗi**, không dùng câu đó; `finish_reason` rỗng mà có nội dung thì EAIS **nhận** (keyword 04, TN4) | `intelligence/models/chat.go:127-128` |
| Model không nhớ (5.2.8) | mỗi lần gọi chỉ gửi **2 tin**: `system` và `user`; lời gọi viết câu S8 không mang lịch sử. Lớp viết lại câu hỏi S4 thì **có**: code tự nhét tới 3 lượt trước vào tin `user` ("nhớ" là do code gửi lại, không phải model nhớ) | `intelligence/models/chat.go:110`; `intelligence/models/rewrite.go:52-53`, `:81`; `core/pipeline/hoi_thoai.go:81` |
| Model là thành phần **xác suất**, không phải hệ thống | mặc định **0 lời gọi model** (chế độ trích nguyên văn). Chỉ 4 vai được dựng: viết lại câu hỏi, viết câu trả lời, nhúng, xếp lại. Vai **quyết định** bị cấm bằng test | `cmd/eais/unit_test.go:214-217` |
| Model chậm, có thể treo (5.2.7) | lời gọi sinh câu có trần **10 s kể cả thử lại**; pipeline của lượt hỏi bị cắt ở **30 s**, trần cứng ghi phản hồi là **60 s** (keyword 04, 5.2.7) | `cmd/eais/app.go:579`, `cmd/eais/server.go:62`, `:218-219` |

**Luồng EAIS liên quan** (bảng L0–L10 ở `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:419-433`, mục 6.5 của roadmap):

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a) Hỏi số liệu** | S8 dựng câu bằng **mẫu**, không gọi model (`core/pipeline/ask.go:646`): model chỉ đoán chữ kế tiếp nên không được nói số |
| **(b) Hỏi tri thức** | S8 model viết câu = **đề xuất** (`ask.go:786`), rồi S9 kiểm trước khi giao (`ask.go:832-850`) |
| **L2 HỎI** (S0–S10) | LLM chỉ có thể xuất hiện ở S4 (viết lại câu hỏi; dò dự phòng nhúng câu hỏi khi pack khai `knowledge_fallback` và bật truy hồi lai, `cmd/eais/app.go:301-302`), S6 (nhúng, xếp lại), S8 (viết câu), và **chỉ khi** cấu hình tenant cùng biến môi trường bật. Mặc định 0 lời gọi model. S6 lấy số bằng code, S9 kiểm số |
| **L8 CHỨNG MINH** | vì không tất định (5.2.9), một lần chạy đúng không chứng minh gì; phải đo k lần trên bộ câu |
| **L3 LÀM** (C0–C7) | không có LLM nào trong chuỗi lệnh ghi; con số và quyền là việc của code |

**Vì sao EAIS làm vậy:** nguyên lý P1 "Model ≠ System" và P4 "Facts come from authoritative sources" trong `CLAUDE.md` §10. Đọc lại hai nguyên lý đó sau keyword này; giờ anh hiểu được **vì sao** chúng phải tồn tại, chứ không chỉ thuộc lòng.

Một chi tiết đáng để ý: `chat.go:108` có trường `Temperature` với `omitempty`. EAIS **có thể** gửi temperature. Nhưng thân yêu cầu của EAIS không có trường `provider` (`intelligence/models/chat.go:105-110`), mà subllm đòi `provider`, thiếu là 400 (`subllm/README.md:269` @`3e467b4`): EAIS gọi thẳng subllm thì hỏng ngay ở bước đó, chưa tới chuyện temperature (`DOC_CLAIM` phía subllm, chưa chạy). Lab gọi subllm có gửi `provider`; với kiểu `codex` thì temperature bị bỏ qua mà vẫn trả 200 (`subllm/README.md:361-363`, thí nghiệm 5). Hai thành phần cùng hệ, hiểu một tham số khác nhau. Đó là lý do phải **đo**, không đọc tên trường rồi tin.

---

### 5.7 Mindset

- 🎙 QIT: "nó cũng chỉ là một cái statistical model thôi" (`qit/01:9`). Mục 5.2.8 là nội dung của câu này: học **chữ hay đi cùng nhau**, không học **sự thật**.
- 🎙 QIT: "AI nó là noneterministic" (`qit/02:27`), và 🎙 "anh em hỏi 100 lần nó ra 100 con số khác nhau là chết mẹ rồi" (`qit/04:40`). Thí nghiệm 3, 5, 6 là ba nguồn của câu này.
- 🎙 QIT: "cái AI model nó chỉ nằm ở giữa thôi" (`qit/03:5`). Hình ở mục 5.1: model là **một ô**; tokenizer, lấy mẫu, kiểm `finish_reason`, kiểm số đều là phần mềm.
- 🎙 LT: *"since LLMs predict the next token, when you give it some high-quality tokens to begin with, it can pattern-match on a higher space that's smarter"* (`lt/04:13`). Hệ quả trực tiếp của 5.2.7: token đưa vào quyết định phân phối của token sinh ra. Đây là cầu nối sang keyword 2.
- 🎙 QIT: "garbage in garbage out" (`qit/02:10`). Với LLM, câu này có nghĩa đen: token vào quyết định phân phối của token ra (5.2.7).
- **EAIS** (`CLAUDE.md` §10):
  - **P1** Model ≠ System;
  - **P3** đầu ra của model là **đề xuất**, không phải sự thật;
  - **P4** con số chính xác đến từ nguồn có thẩm quyền.

  Cả ba suy thẳng ra từ 5.2.6–5.2.9.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q2**: hiểu lõi model chỉ đoán chữ thì mới biết phần nào phải tất định (số, quyền), phần nào để model ở rìa |
| 4 mindset | **Problem-first**: biết LLM giỏi gì, kém gì (5.2.10) thì mới hỏi đúng "việc này có cần AI không" |
| 8 bước goal-first | **First Principles**: đây là nguyên lý gốc mà mọi bước sau dựa vào |
| 5 năng lực | **Engineering Mindset** |
| Known / Unknown | đưa "temperature 0 vẫn không tất định" từ ô *unknown unknowns* sang ô *known knowns* |

- 💡 Người viết: hỏi "model này **có biết** X không" là hỏi sai. Hỏi đúng là "**xác suất** model sinh ra X đúng là bao nhiêu, đo trên k lần, và nếu sai thì **cái gì** bắt được".

---

### 5.8 Tự kiểm

Trả lời bằng lời của anh trước, rồi mới mở.

**Câu 1.** Khách hỏi "doanh thu năm 2025 là bao nhiêu?". Con số đó nên do model sinh ra hay do code lấy? Giải thích bằng **cơ chế** (mục nào), không bằng khẩu hiệu.

<details><summary>Đáp án</summary>

Code lấy từ nguồn có thẩm quyền (database, API). Model chỉ được viết câu quanh con số đó, rồi code kiểm lại con số trong câu.

Cơ chế:
- mỗi chữ số là một lần **bốc** theo xác suất (5.2.6, 5.2.7);
- model không có bản ghi doanh thu của công ty, vì nó không có trong dữ liệu huấn luyện và trọng số đã đóng băng (5.2.8);
- kể cả greedy cũng không tất định (5.2.9).
</details>

**Câu 2.** Vì sao `temperature = 0` chưa đủ để tin con số? Kể ít nhất 2 lý do khác nhau về **bản chất**.

<details><summary>Đáp án</summary>

1. **Số thực và lô:** thứ tự cộng phụ thuộc kích thước lô, mà lô đổi theo tải. Logit lệch, nên token sát nút bị đảo (thí nghiệm 6; Thinking Machines: 80 bản trên 1.000 lần).
2. **Cổng có thể bỏ tham số:** subllm kiểu `codex` bỏ `temperature` mà vẫn trả 200 (thí nghiệm 5).
3. Quan trọng nhất: **tất định không có nghĩa là đúng**. Greedy luôn ra cùng một số sai thì vẫn là sai. Model không có bước kiểm sự thật.
</details>

**Câu 3.** Cùng một bộ câu hỏi, đổi từ model A sang model B thì hoá đơn đổi kể cả khi số câu và độ dài chữ y hệt. Vì sao?

<details><summary>Đáp án</summary>

Mỗi model có tokenizer riêng, học trên kho riêng. Cùng câu chữ ra số token khác (thí nghiệm 1). Đơn giá mỗi token cũng khác nhau.
</details>

**Câu 4.** API trả về câu trả lời có `finish_reason = "length"`. Anh làm gì với câu đó?

<details><summary>Đáp án</summary>

Không dùng như câu trả lời. Câu đã bị cắt giữa chừng vì chạm `max_tokens` (vòng lặp 5.2.7 dừng vì hết lượt, không phải vì gặp token kết thúc). EAIS trả lỗi trong trường hợp này (`chat.go:127-128`). Có thể tăng `max_tokens` hoặc rút ngắn yêu cầu, rồi gọi lại.
</details>

**Câu 5.** Một đồng nghiệp nói: "Tôi đã chat với model 3 tháng, dạy nó hết quy trình công ty, giờ nó biết rồi." Đúng hay sai? Thật ra chuyện gì đang xảy ra?

<details><summary>Đáp án</summary>

Sai. Trọng số đóng băng khi dùng (5.2.8). Model "biết" quy trình chỉ trong phạm vi ứng dụng chat **gửi lại** nội dung đó trong ngữ cảnh: lịch sử hội thoại, bộ nhớ của ứng dụng, tệp đính kèm. Đó là phần mềm bọc quanh (keyword 4), không phải model học.
</details>

**Câu 6.** Trong thí nghiệm 4, kho chỉ toàn câu đúng mà model vẫn sinh "máy 07 đổ 410". Rút ra điều gì cho LLM thật, vốn nhìn được cả đoạn trước?

<details><summary>Đáp án</summary>

Dữ liệu huấn luyện đúng **không** đảm bảo câu sinh ra đúng. Model học mối liên hệ thống kê giữa các chữ. Với sự kiện hiếm hoặc riêng tư, mối liên hệ "máy nào đi với số nào" yếu hoặc không có, và ở chỗ đó model bốc một con số **nghe hợp lý**. LLM thật bịa ít hơn bigram nhưng cùng gốc rễ. Nên phải có bước kiểm bằng code (EAIS: `Fidelity`).
</details>

**Câu 7.** Vì sao câu trả lời dài gấp đôi thì người dùng chờ lâu gần gấp đôi, còn câu hỏi dài gấp đôi thì thời gian chờ tăng ít hơn nhiều?

<details><summary>Đáp án</summary>

- Token vào được tính **song song** trong một lượt (prefill).
- Token ra phải sinh **lần lượt**, mỗi token một lượt qua toàn bộ mạng (decode, vòng lặp 5.2.7).
- Độ trễ ≈ thời gian tới token đầu + số token ra × thời gian mỗi token.
</details>

---

### 5.9 Đọc thêm

- Thinking Machines, Horace He, "Defeating Nondeterminism in LLM Inference", 10/09/2025: https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/ . Các số trong tệp này (1.000 lần, 80 bản, token 103) đã được kiểm ở lò.
- Vaswani và cộng sự, "Attention Is All You Need", 2017: bài gốc của transformer (chưa mở khi viết).
- Sennrich, Haddow, Birch, "Neural Machine Translation of Rare Words with Subword Units", 2016: bài đưa BPE vào xử lý ngôn ngữ (chưa mở khi viết).
- Andrej Karpathy, video "Let's build GPT: from scratch, in code, spelled out" và "Let's build the GPT Tokenizer": dựng lại đúng các ô trong hình mục 5.1 bằng code (chưa mở khi viết).
- Trong lò:
  - `nguon/00-DANH-MUC-HIEU-TU-GOC.md` mục 0.1–0.6;
  - `nguon/03-BAN-CHAT-TU-LOI-RA-NGOAI.md`;
  - `subllm/README.md` @`3e467b4` §Dùng API, §Giới hạn (`subllm/README.md:150-210`, `:359-375`): tham số nào subllm nhận, tham số nào bỏ (`docs/tich-hop-ung-dung.md` cũ đã bị xoá).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| hỏi 10 lần ra mấy đáp án trên model anh dùng | `UNKNOWN` (thí nghiệm 5 là SMOKE, chưa chạy) | chạy thí nghiệm 5; muốn nói tỉ lệ thì ≥ 20 lần |
| subllm bỏ qua `temperature` | `DOC_CLAIM` (`subllm/README.md:361-363` @`3e467b4`, đo trên kiểu `codex`) | thí nghiệm 5 phần `temperature: 0` và bài L0.1 phá 3 |
| số token tiếng Việt / tiếng Anh trên model thật | `UNKNOWN` (thí nghiệm 2 chưa chạy) | chạy thí nghiệm 2, đọc `usage.prompt_tokens` |
| 1.000 lần ở temperature 0 ra 80 bản | `THEORY`: bài Thinking Machines 10/09/2025, trang gốc đã mở 05/11/2026 | — |
| tokenizer, softmax, bigram, cộng số thực (thí nghiệm 1, 3, 4, 6) | đã chạy bằng `go run`, đầu ra in trong bài | — |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- trần chi phí TN2, TN5: dòng Chi phí nay chạy khô trước (README 6.1), không còn lời gọi thử ngoài trần.
- 5.6 dẫn mã luật `cmd/eais/unit_test.go:214-217`, không dẫn chú thích.
- bảng L0–L10 dẫn đúng chỗ: `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:419-433`.
- `kw01/bigram`: "và máy Y" sau một "đổ" đã gắn thì mở nhóm mới; `TestSai` có ca hai khẳng định nối bằng "và" (`dotbien:kw01-da-gan`).

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw01/bigram`: chữ sau "đổ" không phải lượng là MƠ HỒ (`dotbien:kw01-khong-phai-so`).
- `kw01/bigram`, `kw01/bpe` tách hai tệp mỗi gói, mỗi tệp dưới 120 dòng; đầu ra không đổi.
- dòng L2 ở 5.6 kê dò dự phòng S4 nhúng câu hỏi (`cmd/eais/app.go:301-302`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- 5.6 nói rõ lời gọi S8 không mang lịch sử, còn lớp viết lại S4 có gửi kèm 3 lượt trước (`intelligence/models/rewrite.go:52-53`, `:81`).
- còn lại (nhỏ, giữ): `kw01/bigram` gắn "đổ" với máy nhắc gần nhất là luật đã khai; danh sách `ls` theo thứ tự chữ.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: ĐẠT):
- nhỏ: danh sách `ls` theo đúng thứ tự in; README ghi mục 0.4 chia đôi giữa 01 và 03.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: ĐẠT):
- nhỏ: số phép gộp BPE ghi đúng 117 (trần `soGop` là 120; vòng học dừng khi không cặp nào còn gặp ≥ 2 lần), đếm bằng test dò `len(train(…))`.
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): câu cụt ngay sau "đổ" bị bỏ qua im lặng → mã thêm dấu chấm canh cuối câu (`dotbien:kw01-cau-cut`); "máy 03 và 07 đổ…" (số trần sau "và") bị gán im cho máy 03 → mã nhận số trần là máy thứ hai, ra MƠ HỒ (`dotbien:kw01-va-so-tran`); lượt quét sau đó bắt thêm "máy 03 đổ 400 lít và 07 đổ 380 lít" bị báo sai "máy 03 đổ 380" → số trần sau một "đổ" đã gắn mở nhóm mới, như "và máy Y" (`dotbien:kw01-va-so-nhom-moi`; mã cũ làm ca này đỏ, mã mới xanh); luật "đổ gắn với máy nhắc gần nhất" (lỗi nhỏ giữ từ vòng 6) nay có ca test và dòng bảng (`dotbien:kw01-may-gan-nhat`). Đầu ra `main` không đổi.

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: vế đỏ TN1 không nói đổi dòng nào, lặp kho mấy lần (kho một bản chỉ học được ít phép gộp, kết luận oan) → ghi rõ dòng `lab/kw01/bpe/main.go:103` và `strings.Repeat(khoViet+"\n", 10)`; đo 23 → 8 token.
- nên sửa: "máy 07" mở nhóm mới phải đặt lại cờ đã-gắn ("… đổ 400 lít , máy 07 và máy 05 đổ 410" là MƠ HỒ) → ca test (`dotbien:kw01-dat-lai-da-gan`).
- nhỏ: chú thích "câu cụt" đặt sai ca test → dời về đúng ca.

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- mô hình bigram nay có test: đếm cặp, greedy lấy đếm nhiều nhất (hoà lấy từ đứng trước), bốc theo tỉ lệ đếm^(1/t) (6.000 lần, sai số ≤ 0,03), dừng sau 3 câu hoặc 40 từ (`dotbien:kw01-train`, `dotbien:kw01-greedy-hoa`, `dotbien:kw01-boc-ti-le`, `dotbien:kw01-sinh-ba-cau`); chữ số 9 trong ca test (`dotbien:kw01-chu-so-chin`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: ĐẠT):
- nhỏ: chú thích ca "và tài xế" lại dính sai ca test → đặt lại đúng ca.

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa: luật cốt lõi "đổ N khác số kho ghi là khẳng định sai" chưa có dòng bảng, và không ca nào lệch độ dài (4000 so với 400, đúng lớp "4k → 4") → `TestSoKhacDoDai` (`dotbien:kw01-so-lech-do-dai`).
- nhỏ: DoD nói rõ đầu ra Go lẫn subllm lưu ở `lab/runs/kw01-*.txt`; khối đầu ra TN1 thêm dòng trống đầu (nay khớp từng byte).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | đổi số tham chiếu theo thứ tự đập EAIS (Embedding là 09) | theo `README.md` mới |
| 06/11/2026 | thêm dòng soát độc lập, mức bằng chứng cho 5.6, nhãn SMOKE, mục 5.10 và 5.11 | theo skill `hoc-sau-keyword` sau lượt soát ngoài của tệp 02, 03 |
| 06/11/2026 | soát độc lập vòng 1: sự thật về subllm đã cũ sau commit subllm `3e467b4` (bỏ kiểu `claude`, `gemini` → `openai_compat`, thêm `claude_cli`, xoá `docs/tich-hop-ung-dung.md`) → sửa theo README subllm @`3e467b4`, ghi commit kèm mỗi sự thật | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra, bước chi phí cho từng thí nghiệm; thêm luồng a–d kèm `tệp:dòng` và dòng Q1–Q5 | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: TN3 cổng đổi sang T = 0,5 (chương trình không bốc ở 0,1); trần TN2 2 → 5; TN5 bước 3 cần ngân sách riêng; nguồn subllm trỏ `subllm/README.md` @`3e467b4` thay tài liệu đã xoá, ghi rõ kiểu `codex`; `finish_reason` rỗng mà có nội dung thì EAIS nhận; bộ kiểm `sai` của `kw01/bigram` có test ca dương / âm / mơ hồ. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: cổng TN4 và vế đỏ greedy sửa (greedy được phép sinh câu ngoài kho 7 câu); bộ kiểm `sai` báo MƠ HỒ cả khi "đổ N" không gắn máy nào; trần 60 s ở 5.6. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: **ĐẠT** (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | quét đột biến tự sinh trước soát vòng 10: thêm ca biên và dòng bảng (cuối 5.10) | người viết (công cụ `log/cong-cu/tusinh.py`) |
| 10/11/2026 | soát độc lập vòng 10: ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
