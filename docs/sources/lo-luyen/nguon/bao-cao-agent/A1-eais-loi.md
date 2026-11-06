# A1 — EAIS lõi (core, data, intelligence, reliability, observability) — báo cáo agent Sonnet, chỉ đọc, `f24c0e9`, 05/11/2026

> **Điều phối đã kiểm lại 3 khẳng định bằng `git show/grep f24c0e9` — đúng cả 3:**
> 1. `NewDecider` / `Choice` / `Propositions` không có chỗ dùng ngoài test ⇒ **Jev (`decide.go`) là mã chưa nối vào binary**.
> 2. `NeedsModel()` trả true đúng 4 route: DirectLLM, RAG, Hybrid, Agent (`contracts.go:234-243`).
> 3. `ForbidDimensions` bỏ qua mọi span khác `ValueQuantity` (`knowledge.go:333-340`) ⇒ tiền không bị lớp này chặn.
>
> **Đính chính tệp giải phẫu §4:** "LLM luôn có đường lùi" là SAI. Embed / rerank lỗi thì **hỏng cả lượt RAG thuần**, không lùi về từ khoá (`semantic.go:138-139,194-196` → `ask.go:745`). Riêng HYBRID thì bỏ phần tri thức, giữ phần số.

## 0. Độ phủ (lệnh đo: tổng dòng không-test của các package trong phạm vi = **18.244**)
| Package | Dòng không-test | A1 đọc | A1 + bản đồ 0511 | % |
|---|---|---|---|---|
| core/contracts | 784 | 784 | 784 | 100 |
| core/decimal | 101 | 101 | 101 | 100 |
| core/policy | 102 | 63 | 102 | 100 |
| core/tenant + meta | 553 | 438 | 553 | 100 |
| core/pipeline | 3.894 | 2.586 | 2.586 | 66,4 |
| data/entityresolution | 287 | 287 | 287 | 100 |
| data/ingestion | 886 | 0 | 474 | 53,5 |
| data/normalization | 3.021 | 1.312 | 1.312 | 43,4 |
| data/sourceoftruth | 550 | 463 | 550 | 100 |
| intelligence/intent | 2.095 | 303 | 672 | 32,0 |
| intelligence/router | 312 | 158 | 312 | 100 |
| intelligence/rag | 2.181 | 640 | 897 | 41,1 |
| intelligence/models | 1.342 | 628 | 687 | 51,1 |
| reliability/validation | 753 | 518 | 518 | 68,7 |
| observability/traces | 1.383 | 533 | 608 | 43,9 |
| **Tổng** | **18.244** | **8.814 (48,3 %)** | **10.443 (57,2 %)** | |

Thân test: 0 dòng (chỉ đọc tên). `why.go` 746 dòng: chỉ đọc chữ ký.

## 1. Từng package — điểm đáng học (rút gọn, đủ tệp:dòng)
- **contracts:**
  - Không import package EAIS nào.
  - `Value.Number` là **chuỗi thập phân** (không float) để "1602000" không lệch chữ số cuối (`:72-74`).
  - `RouteKind` có 12 giá trị (`:203-216`); `Claim` 6 chiều (`:470-480`); `Outcome` có 8 giá trị.
  - Lỗi có nhãn `input / policy / data / code / third_party:<nhà>:<loại> / infra:<x>` (`fault.go:13-40`); lỗi chưa gắn nhãn thành 500.
  - Mọi chữ người hỏi vào vết chỉ qua `Quote` (`why_text.go:24-40`).
- **decimal:** bọc `big.Rat`, vào / ra là chuỗi; chia 0 trả lỗi.
- **policy:**
  - `Allows`: capability rỗng thì từ chối (đóng mặc định).
  - `Holding`: quyền và phạm vi phải đến từ **cùng một vai**.
- **tenant:**
  - `Load` kiểm **toàn bộ** pack lúc khởi động và gom đủ lỗi; hỏng thì không chạy (`pack.go:138-167`).
  - Kiểm chéo mẫu câu / route đã cài / `answer_model` cần mẫu `_model`.
  - `PackVersion` = băm 16 hex mọi `.yaml`; `DecodeStrict`: khoá lạ là lỗi.
- **normalization (S2):**
  - Tất định, không đoán; mơ hồ thì ghi `Ambiguity`.
  - Bỏ ký tự vô hình chen giữa số (`engine.go:603-627`).
  - Đọc số kiểu Việt theo 4 luật: "4.000" = 4000 nhưng có cờ ambiguous; "0.350" là thập phân (`decimal.go:14-88`).
  - "bể 2 500 lít" mang độ tin 0,5.
  - **"4k dầu" → 4000 L**: thuật ngữ mang đơn vị mặc định, độ tin 0,8, Rule `+unit_from_term` (`engine.go:712-745`).
  - Viết tắt nhiều nghĩa đứng trước số trần ⇒ `Ambiguity`, không dùng mặc định (`:688-704`).
  - Luật dấu `Fold` / `ToneKey` ("bí" ≠ "bị").
- **entityresolution (S3):**
  - `Key` bỏ dấu, tách chữ / số, bỏ số 0 đầu ("MX-03" → "mx 3").
  - **Quét cụm dài nhất trước**; một bí danh khớp nhiều thực thể ⇒ `AmbiguousMention`, không chọn bừa.
  - **So khớp mờ cố ý chưa có vì chưa ca hỏng nào đòi** (P7).
- **sourceoftruth (S6):**
  - Thẩm quyền chỉ áp trong cùng một chỉ số.
  - **Authority ≠ recency ≠ similarity ≠ số lần lặp.**
  - Ngang hạng mà lệch ⇒ `NeedsReview`, **không đưa tổng**.
  - Cùng nguồn cùng ngày ⇒ cộng.
  - Bằng chứng `fact:*` + `calc:<metric>` có `Formula` (`query.go:66-199`).
- **intent (S4):**
  - Luật từ khoá của pack.
  - **Hoà ưu tiên ⇒ hỏi lại**, không đếm số từ khoá để phân xử.
  - Khe thực thể có ≥ 2 giá trị ⇒ thiếu; ngày hỏng ⇒ thiếu, không rơi về mặc định.
  - `Confidence` luôn bằng 1 vì luật là tất định (`intent.go:788`).
- **router (S5):** kiểm theo bậc, ghi `RouteCheck` từng bậc: hoà → thiếu thuật ngữ → … → capability → phạm vi → thiếu khe → route (`router.go:139-296`). Quyền xét mọi vai; phạm vi chỉ xét vai có capability.
- **rag:**
  - Điểm IDF **chỉ trên đoạn người hỏi thấy**.
  - Lọc tenant → vai / phạm vi → bản phục vụ được **TRƯỚC khi chấm** (`rag.go:756-784`).
  - **"Biết im"** khi mục không tồn tại hoặc ≥ nửa từ chủ đề không có trong kho (`:821-860`).
  - Đúng một bản hiệu lực ở ngày hỏi.
  - `parseBody` là luật duy nhất nhận bảng; `qualityGate` không công bố bảng hỏng.
  - Chặn lệnh nhắm vào trợ lý AI trong tài liệu (`aimsAtAssistant :599-633`).
  - **Lai:** kiểm vector trước khi gửi câu hỏi ra ngoài → nhúng → RRF k = 60 → rerank → ngưỡng (`semantic.go:99-233`).
  - **Chỉ bản `releasable` mới được gửi ra embedder / reranker** (`:64-67`).
- **models:**
  - Cửa duy nhất tới model.
  - `Extractive` tất định; `Chat` bọc bằng chứng trong thẻ `<bang_chung>`, thẻ giả trong nội dung bị vô hiệu bằng `escapeTags` (`chat.go:63-78`).
  - `caller.post` thử lại lỗi tạm theo `Retry-After`, trần chờ 75 s, **không theo chuyển hướng**, 4xx khác thì không thử lại.
  - **Phản hồi không trọn vẹn không thành "rỗng = từ chối"** (`chat.go:128-135`).
  - Model trả sai khuôn ⇒ không claim ⇒ S9 chặn.
- **validation (S9):**
  - *"Model — và cả mẫu câu — không bao giờ là nguồn của một con số"* (`numeric.go:3-5`).
  - `Fidelity`: mọi số phải khớp bằng chứng.
  - `CountNumbers` dùng **regex riêng, không qua bộ chuẩn hoá** ("lỗi của bộ chuẩn hoá không tự che được chính nó", `binding.go:14-15`).
  - `claimMismatch` kiểm 6 chiều.
  - Tri thức: `Bound`, `ForbidDimensions`, `ForbidUnitWords` (lớp độc lập thứ hai), `Subjects`.
- **traces:**
  - `Measure` bằng closure (vì quên End trông y hệt chặng 0 ms).
  - **`Unaccounted()` phơi thời gian không nằm trong chặng nào** (`trace.go:85-94`).
  - `Decision` + `Diff` để phát lại; `FirstDifferentStep` chỉ ra chặng lệch đầu tiên.
  - `Sanitize` che bí mật, kèm danh sách giới hạn đã biết.
- **pipeline:**
  - `Ask.Handle` (`ask.go:112-368`) với 3 luật cứng ở đầu tệp.
  - **`claim.go` cổng phán quyết "Đúng./Không."** (ADR-0009): chỉ phán khi mọi chiều đã giải bằng bằng chứng dương VÀ mọi chữ đều được giải thích; câu không dấu thì không phán.
  - `scope_redact.go` che thực thể ngoài phạm vi ở MỘT chỗ.
  - **`Replay` chạy lại lượt mà không gọi model** (`ask.go:464-479`).

## 2. Chỗ model được gọi và đường lùi
| Chỗ | Bật khi | Đường lùi |
|---|---|---|
| Viết lại câu (`hoi_thoai.go:106`, `rewrite.go:77`) | `Deps.Rewriter != nil` | lỗi bên thứ ba ⇒ giữ câu gốc; `checkRewrite`: ≤ 3 câu, ≤ 300 ký tự, **không số mới** |
| Dự phòng S4 | dò chỉ mục tất định trước (`du_phong_s4.go:19`) | lỗi ⇒ giữ kết quả luật |
| **Embed / rerank** (`semantic.go:137,193`) | pack `hybrid_retrieval` + env | **KHÔNG lùi**: hỏng lượt RAG thuần; HYBRID bỏ phần tri thức |
| Sinh câu S8 (`ask.go:792`) | mặc định `Extractive`; model chỉ khi `answer_model` + env | `answerFallback` (`app.go:595-624`) trích nguyên văn khi câu giống bí mật / hết hạn / lỗi / sai khuôn; HYBRID không bao giờ dùng model |

## 3. Mindset trong mã
- **Quân IT:**
  - chỉ 4/12 route cần model ✔;
  - S4 là luật; S8 mặc định trích nguyên văn;
  - dò chỉ mục trước, gọi model sau;
  - thoát sớm khi câu hỏi lượng chỉ có tài liệu để trả lời;
  - nạp và hỏi dùng chung bộ chuẩn hoá;
  - "4k dầu" là luật có độ tin.
- **Lauren Tan:**
  - S9 chạy cả trên câu dựng từ mẫu;
  - bộ đếm số độc lập với bộ chuẩn hoá;
  - rào cứng (`Bound`, `escapeTags`, `checkRewrite`, cờ `Secret`);
  - khởi động đỏ nếu pack hỏng;
  - `verdictGap` đóng khi lỗi;
  - `Unaccounted`, hook gieo lỗi, `FirstDifferentStep`.
- **TD (SUY RA):**
  - thiếu khe ⇒ hỏi lại; "biết im";
  - **một định nghĩa cho nhiều nơi**: `claimNumbers` dùng chung, `Key` dùng chung, `parseBody` duy nhất, `Quote` duy nhất, luật dấu chung.

## 4. 14 bài lab theo phụ thuộc
1. decimal + Value (phá: dùng float64)
2. Fault có nhãn
3. normalization nhỏ: 4 luật số + "4k dầu" (phá: "bể 2 500 lít", "DA 4.000L")
4. entityresolution (phá: hai máy cùng bí danh)
5. sourceoftruth (phá: ngang hạng mà lệch phải ra NeedsReview)
6. **validation viết TRƯỚC pipeline** (phá: số trôi, ZWSP)
7. intent + router (phá: hoà ưu tiên, thiếu capability, ngoài phạm vi)
8. pipeline S0–S10 tối thiểu cho route số liệu (phá: mẫu câu sinh số không có bằng chứng)
9. cổng phán quyết
10. traces + Replay
11. rag IDF + lọc trước + biết im (phá: tài liệu ngoài vai làm đổi IDF)
12. models: Extractive + Chat qua server giả (phá: `</bang_chung>`, "bỏ qua hướng dẫn", model trả `{}`)
13. tenant / policy (phá: sửa một chữ thì `PackVersion` phải đổi)
14. ingestion

## 5. Nợ / lỗi tiềm ẩn ([ĐỌC] trừ chỗ ghi)
1. `EntryType` QUERY / COMMAND / EVENT khai báo mà không có chỗ dùng.
2. **`Decide` không nối vào binary** ✔.
3. `RoutePlan.Steps` được dựng nhưng không điều khiển thực thi.
4. `aggregate: last` hợp lệ nhưng không ai dùng; [SUY RA] nếu dùng với nhiều thực thể thì sai.
5. Danh mục dẫn xuất không kiểm trùng id; dẫn xuất thắng im lặng.
6. `numberBacked`: số trần khớp bất kỳ số nào khi thiếu đơn vị — route tri thức chỉ có `Fidelity` + `Bound`.
7. **`Bound` chỉ kiểm claim có trỏ tới bằng chứng, không kiểm bằng chứng có ĐỠ được câu** [SUY RA: diễn giải sai ý vẫn qua S9; giảm nhẹ nhờ mặc định Extractive].
8. **Embed / rerank lỗi làm hỏng cả lượt RAG thuần** ✔ (đã nêu ở trên).
9. **`ForbidDimensions` bỏ qua tiền** ✔.
10. `Messages.Generate` không đặt `Refused` khi answer rỗng đúng khuôn (khác `Chat`).
11. Lượt lỗi chỉ ghi được bước `S?`.
12. Các ngưỡng "shortcut" chọn trên bộ phát triển (`howLongTie 0.75`, `ProbeMinCover 0.5`).
13. Giới hạn đã tự khai: che phạm vi vẫn lộ số lượng ứng viên; `Sanitize` không luỹ đẳng.
14. [SUY RA] `decimal.Parse` nhận "1/2", "1e3".
15. [SUY RA] `Resolve` dựng lại chỉ mục mỗi câu (hiệu năng).
16. [SUY RA] nhánh thuộc tính của `InScope`.

## 6. Chưa đọc
- `why.go` (thân), phần lớn `intent` (~70 %), `rag.parseBody` / `LoadMarkdown`, một nửa `normalization`, `BuildSteps`, `ingestion` (0 dòng tự đọc), toàn bộ thân test.
- **Tính cả A1 + bản đồ: 10.443 / 18.244 = 57,2 %** cho nửa lõi này.
