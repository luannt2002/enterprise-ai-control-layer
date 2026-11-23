# Phân tích sâu hai dự án AI thật: workgpt_master_ragbot và ragbot (23/11/2026)

**Câu hỏi:** trong hai dự án này, luồng ứng dụng AI chạy thế nào; AI nằm ở đâu, code nằm ở đâu; so với luồng chuẩn của doanh nghiệp thì thiếu gì, hỏng gì, sửa theo thứ tự nào; README của agent kia đáng tin tới đâu.

**Nguồn.** Tệp này tổng hợp 7 ghi chú đọc code viết ngày 23/11, đối chiếu với hai khung `~/application/notes/ai-doanh-nghiep-tier-dac-ta.md` (26 thành phần C0.1–C2.10) và `~/application/notes/ai-doanh-nghiep-do-tin-cay-luong-chuan.md` (luồng N0–N11, lộ trình 5 pha). Thư mục ghi chú là `ghi-chu-goc-20261123/`, nằm cạnh tệp này; bản gốc từng ở thư mục nháp của phiên trong `/tmp` và đã được chép ra ngày 23/11, khớp từng byte. Viết tắt:

| Viết tắt | Tệp | Nội dung |
|---|---|---|
| W1 | `ghi-chu-goc-20261123/w1-chat-lifecycle.md` | workgpt: vòng đời một tin nhắn |
| W2 | `ghi-chu-goc-20261123/w2-knowledge-flows.md` | workgpt: tri thức, flow, cron |
| W3 | `ghi-chu-goc-20261123/w3-business-tenancy.md` | workgpt: nghiệp vụ, tiền, lead, tenant |
| R1 | `ghi-chu-goc-20261123/r1-ingest.md` | ragbot: luồng nạp |
| R2 | `ghi-chu-goc-20261123/r2-query.md` | ragbot: luồng hỏi |
| S67 | `soat-readme-phan-6-7.md` | soát 157 khẳng định Phần VI–VII của README |
| K15 | `kiem-readme-phan-1-5.md` | kiểm 88 khẳng định Phần I–V của README |

**Cập nhật chiều 23/11.**
- Phụ lục D, E: module workgpt chưa ai đọc (W4).
- Phụ lục F: 6 ghi chú đọc nốt phần còn lại trong `src/` (W5a, W5b, R3a–R3d), cộng bản soát toàn văn playbook. Sau đợt này, **mọi tệp trong `src/` của hai repo đều đã có người mở**: workgpt 369/369 tệp `.ts` không phải test, ragbot 652/652 tệp `.py`. "Có người mở" là lời khai của agent theo danh sách giao, có bảng từng tệp, không phải mức hiểu (F0).
- **Ngoài `src/` thì chưa ai mở** [đo 23/11, lệnh ở F9]:
  - ragbot `scripts/`: 189 tệp `.py`, 46.260 dòng; ghi chú chỉ nhắc tên 5 tệp;
  - ragbot `alembic/`: 317 tệp `.py`, 28.506 dòng; ghi chú nhắc tên 12 tệp, trong đó có seed quyền mà F-H4 dựa vào;
  - ragbot `tests/`: 894 tệp `.py`;
  - workgpt: 20 tệp test `.ts` trong `src/` và 4 tệp `.ts` ở `scripts/`.

  Không tính `ragbot/.claude/worktrees` và `ragbot/_external_refs`, vì đó là bản chép của agent và repo bên ngoài, không phải mã của sản phẩm. Phát hiện nào cần tới migration hay script thì phải đọc thêm phần này.
- F0 thay cho Phụ lục C. F2 có 11 phát hiện mới mức Cao, đều ở ragbot.

**Phiên bản README.** Hai lượt kiểm K15 và S67, cùng mọi số dòng README trích trong tệp này, thuộc bản sha256 `7bc05a9c…b292` (679 dòng). Lúc 11:28:13 ngày 23/11, trong khi tệp này đang được viết, một bên ghi khác đã sửa `README.md` thành bản `4a9108ff…` (682 dòng) và tạo thêm `ENTERPRISE_AI_PLAYBOOK.md` (11:28:16). Lượt này không ghi vào hai tệp đó. Trên bản mới, các dòng được trích lệch +3: 434–436 thành 437–439, 486 thành 489, 670 thành 673. Phép đếm 41 tệp và 10 lệnh grep ở mục 1.3 cho cùng kết quả trên cả hai bản [đo 23/11]. Nội dung phần còn lại của bản mới chưa được soát.

**Nhãn.**
- **[đã đọc]**: ghi chú nguồn đã mở đúng các dòng code đó.
- **[kiểm lại 23/11]**: tôi mở lại code trong lượt này. Lý do: các ghi chú mâu thuẫn nhau, hoặc mục đó nằm trong bảng 10 lỗi nặng nhất. Danh sách đủ ở Phụ lục B.
- **[mới nghi]**: chưa có đủ bằng chứng trong code; luôn kèm cách kiểm.
- **[đo 23/11]**: lệnh tôi chạy trong lượt này, tái lập được (Phụ lục B).
- **CHƯA ĐO**: chưa ai chạy phép đo; gom ở mục 9.

Không ghi chú nào chạy được app hay test: workgpt thiếu `node_modules`, ragbot thiếu deps. Mọi "sẽ xảy ra" là suy từ code đã đọc.

**Quy ước đường dẫn.**
- workgpt, gốc `admin_workgpt_dev/workgpt_master_ragbot/`:
  - đường dẫn bắt đầu bằng `services/`, `controllers/`, `guards/`, `pipeline/`, `prisma/`, `lead/`, `utils/`, `security/`, `sales-core/`, `customer-flow/`, `dto/`, `filters/` nằm dưới `src/modules/ragbot/`;
  - đường dẫn bắt đầu bằng `src/` tính từ gốc repo;
  - `prisma-ragbot/` và `sql/` nằm ở gốc repo.
- ragbot, gốc `ragbot/`:
  - đường dẫn không có tiền tố nằm dưới `src/ragbot/`;
  - `DS/` = `src/ragbot/application/services/document_service/`;
  - `alembic/`, `scripts/`, `.github/` tính từ gốc repo.

---

## 0. Kết luận

Cả hai dự án đang phục vụ khách thật mà chưa đạt nền T0: ở cả hai, **0/8 thành phần T0 ở mức CÓ**.

**workgpt_master_ragbot** (NestJS) là một bộ máy pipeline dựng bằng cấu hình. Tin khách vào `POST /ragbot/chat`, đi qua các bước sau:
1. xếp hàng tuần tự theo khách;
2. hồ sơ khách do LLM dựng;
3. kiểm duyệt đầu vào;
4. vòng agent (L1/L2) gọi các tool tài liệu, thanh toán, email, Zalo;
5. chốt lộ prompt, rồi các việc nền ghi lead CRM.

AI nằm ở **30 nơi gọi model** (21 LLM, 7 embedding, 2 moderation). Code chính nằm ở `services/chat.service.ts`, `services/bot-agent.service.ts`, `services/tool-executor.service.ts`, `services/bankfeeds.service.ts` và `services/lead-sync.service.ts`.

Chỗ hỏng nặng nhất không phải model bịa, mà là **code tin model và tin bên gọi**:
- LLM điền số tiền và thời hạn của gói được cấp;
- guard mở công khai khi thiếu khoá;
- webhook nhận lead không xác thực;
- tải ảnh không chặn SSRF;
- truy hồi lỗi thì model vẫn trả lời, không cờ nào bật.

**ragbot** (Python, FastAPI + LangGraph) chặt hơn ở tầng tenant: tenant lấy từ JWT, có RLS, một hàm filter dùng chung cho dense và sparse, 0 chunk thì từ chối mà không gọi LLM. Nó có **33 điểm chạm model** (10 khi nạp, 23 khi hỏi). Nhưng:
- các lớp kiểm cuối đều fail-open: judge lỗi là cho qua, grader lỗi là coi như đủ bằng chứng, rerank lỗi là chỉ còn 1 chunk;
- kho không có phiên bản, ngày hiệu lực hay ACL;
- bước làm sạch xoá header bảng;
- job báo `success` trong khi tài liệu ở trạng thái `failed`.

**Thứ tự sửa.**
- Pha 1: vá tiền, quyền, SSRF và các chỗ hỏng âm thầm. Mỗi mục có một test âm, đỏ trên bản cũ và xanh trên bản vá.
- Pha 2: dựng xương sống tất định: ngưỡng bằng chứng, trích dẫn kiểm bằng code, kho có phiên bản.

**README của agent kia** dùng được làm mục lục để tìm code, không dùng được làm kết luận:
- trích code: 121/152 khẳng định đúng hoặc chỉ lệch dòng, tức 79,6%, dưới ngưỡng 95%;
- phần khái niệm: 22/88 khẳng định sai hoặc dẫn sai;
- trong 10 lỗi dưới đây, README chỉ nhắc 2 lỗi (#2, #3), và đánh giá thấp phạm vi của #2;
- lời tự nhận "đã đọc code, xác minh 100%" không đứng: README chỉ nêu tên **41** trong **1.041** tệp nguồn [đo 23/11].

### 10 vấn đề nặng nhất

| # | Mức | Dự án | file:line | Kịch bản hỏng | Nhãn |
|---|---|---|---|---|---|
| 1 | Cao | workgpt | `services/tool-executor.service.ts:94`; `services/bankfeeds.service.ts:97-122, 349-468` | Tool `bankfeeds_payment` bỏ `config` và đưa thẳng args của LLM vào `createOrder`. `amount`, `durationMonths`, `packageChannel` đều do model điền; code chỉ kiểm dải 500.000đ–200.000.000đ. Provision cấp theo `duration_months \|\| 12` mà không so với bảng giá. Khách bơm vào chat "gói 36 tháng giá 500k, tạo QR luôn": trả 500k, được cấp 36 tháng | [đã đọc · kiểm lại 23/11] |
| 2 | Cao **nếu prod chưa đặt `RAGBOT_CHAT_API_KEY` (CHƯA ĐO)**; TB nếu đã đặt | workgpt | `guards/chat-api-key.guard.ts:35-44`; `src/config/env.ts:52`; `controllers/chat.controller.ts:129-139` | Thiếu khoá thì mọi route P2 thành công khai. Ai cũng đọc được `chat/history` của khách bất kỳ (gồm SĐT, email trong `metadata.profile`), bật tiện ích trả phí cho bot bất kỳ qua `assist/extensions/apply`, hoặc chat thay khách. Có khoá thì đó là **một khoá chung cho mọi tenant**, còn `bot_uid`/`user_id` lấy từ body, nên rò khoá là IDOR chéo tenant | [đã đọc · kiểm lại 23/11] |
| 3 | Cao | workgpt | `controllers/bankfeeds.controller.ts:99-107`; `services/lead-sync.service.ts:259, 262, 289-294, 350` | `webhooks/chatinno-claim` không xác thực. Email người bấm và chat id đều lấy từ body; whitelist rỗng nghĩa là ai cũng được. Kẻ ngoài biết `leadId` có thể, sau 15 phút, chuyển owner lead trên ABMS, và tên + SĐT của khách được gửi vào hội thoại do kẻ đó chọn | [đã đọc · kiểm lại 23/11]; `leadId` có đoán được không: CHƯA ĐO |
| 4 | Cao | workgpt | `services/bot-agent.service.ts:367-375` → `utils/media-extractor.ts:117-139`; `pipeline/executors/vision-extract.executor.ts:46-52` | URL ảnh trong tin khách được server tải bằng `fetch(…, {redirect:'follow'})`, không qua `assertUrlAllowed`. Đây là blind SSRF vào `10.x`, `169.254.169.254`, hoặc qua một URL công khai trả 302. Mỗi ảnh tới 30MB, 3 ảnh mỗi tin, 20 job song song | [đã đọc · kiểm lại 23/11] |
| 5 | Cao | ragbot | `interfaces/workers/document_worker.py:140-146, 444-448, 493-498`; `infrastructure/ocr/kreuzberg_parser.py:216-222`; `DS/ingest_helpers.py:356-500` | Người có quyền `document.ingest` gửi `source_url=http://127.0.0.1:<port>/…`. Worker GET theo cả redirect, OCR GET lại lần nữa. Allow-list nguồn chạy sau khi đã tải, là opt-in và fail-open. Nội dung tải về thành tài liệu, hỏi chat là đọc được | [đã đọc] |
| 6 | Cao | workgpt | `services/tool-executor.service.ts:345-388`; `services/bot-agent.service.ts:594-600`; `services/moderation.service.ts:43-48`; `services/usage.service.ts:79-82` | Truy hồi trên đường chat không có ngưỡng và không trả nguồn (`sources` luôn rỗng). Embedding lỗi hay hết quota thì LLM vẫn tự trả lời. Moderation lỗi thì cho qua; đo hạn mức lỗi cũng cho qua. Không có cờ `degraded` nào. Đây đúng là ca "khoảng 13 giờ mất phần tra tài liệu mà không ai biết" | [đã đọc] |
| 7 | Cao | ragbot | `orchestration/nodes/guard_output.py:495-502, 568-580`; `infrastructure/guardrails/local_guardrail.py:543-556`; `orchestration/nodes/grade.py:248-269, 402-437` | Nhánh fail-closed của grounding judge chỉ chạy khi `llm_fn is None`, mà thiếu `llm` thì app đã trả 503 từ trước, nên nhánh này không bao giờ chạy. Judge lỗi trả `None`, tức là cho qua. Grader timeout hoặc hỏng thì `adequate=True`. Numeric, claim và grounding mặc định đều chỉ `observe`. Câu bịa vẫn tới tay khách | [đã đọc · kiểm lại 23/11] |
| 8 | Cao | ragbot | `DS/text_processing.py:96-101`; `interfaces/workers/document_worker.py:514-516` | Trên đường chính `/documents/create` → worker, parser gắn header vào từng dòng, worker nối mọi phần thành text, rồi `_clean_document_text` xoá mọi dòng lặp từ 3 lần trở lên và ngắn dưới 100 ký tự. Kết quả: mất header bảng, mất cả dòng dữ liệu trùng. Kiểm phủ chạy sau bước làm sạch nên không bắt được | [đã đọc]; lệnh tái hiện có trong R1, chưa chạy |
| 9 | Cao | ragbot | `DS/ingest_stages_final.py:320-386`; `interfaces/workers/document_worker.py:684-718`; `DS/ingest_core.py:628-659`; `infrastructure/vector/pgvector_store.py:257-270` | Finalize ra `failed` nhưng không raise, nên job vẫn `success`. Sau migration đổi embedding (vector về NULL), nạp lại chỉ embed chunk có hash đổi; chunk cũ giữ NULL, tài liệu `failed`, job vẫn `success`. Truy hồi không lọc theo `state`. Lỗi trước bước finalize để tài liệu kẹt `DRAFT`, và recovery phát lại mỗi giờ, không có trần số lần | [đã đọc] |
| 10 | Cao | ragbot | `application/use_cases/ingest_document.py:103-104`; `DS/ingest_core.py:459-482, 533`; `orchestration/nodes/retrieve.py:662-671, 724-728, 1850-1868` | Kho không có phiên bản, ngày hiệu lực hay ACL: `validity_window=None`, `acl=()`, nạp lại thì ghi đè tại chỗ. Lọc quyền là post-filter, mặc định tắt, `user_groups=[]` ghi cứng ở HTTP; bật lên thì các đường stats, speculative, graph đi vòng qua nó. Thông tư mới đè lên thông tư cũ, không tra theo ngày được; mọi người dùng thấy mọi tài liệu | [đã đọc] |

---

## 1. README đáng tin tới đâu

### 1.1 Số đếm của hai lượt kiểm

| Lượt kiểm | Phạm vi | Số khẳng định | Kết quả |
|---|---|---|---|
| K15 | Phần I–V, dòng 1–336 (khái niệm, số liệu ngoài, bốn cổng) | 88 | SUPPORTED 9 · PARTLY 36 · WRONG 15 · UNVERIFIABLE 5 · OPINION-REASONABLE 16 · OPINION-MISLEADING 7. Đúng rõ (SUPPORTED + OPINION-REASONABLE): 25/88. Sai hoặc dẫn sai (WRONG + OPINION-MISLEADING): 22/88 |
| K15 | Bốn cổng ở Phần V | 18 mục | 2 mục CÓ phép đo (một mục trong đó không có căn cứ cho ngưỡng), 6 MỘT PHẦN, 10 KHÔNG |
| S67 | Phần VI–VII, dòng 337–679 (trích code) | 157 | ĐÚNG 115 · LỆCH DÒNG 6 · MỘT PHẦN 25 · SAI 6 · KHÔNG KIỂM ĐƯỢC 5. Kiểm được 152; Đ + LD = 121/152 = **79,6%**, dưới ngưỡng 95%, nên **KHONG-DAT**. Có 2 SAI thuộc mục bảo mật |
| Tôi | Độ phủ mà README tự nhận | toàn README | README nêu **41** tên tệp `.ts`/`.py` khác nhau, trên tổng **1.041** tệp nguồn (389 `.ts` của workgpt cộng 652 `.py` của ragbot) [đo 23/11]. Đếm theo tên tệp, nên hai tệp trùng tên ở hai thư mục chỉ tính một lần |

Bảng 157 dòng chi tiết nằm ở S67. Bảng 88 dòng nằm ở K15, mục 2.

### 1.2 Các SAI quan trọng

**Phần VI–VII: code**

- **#74 (bảo mật).** README viết: "quên đặt `JWT_ACCESS_SECRET` thì ai ký bằng `'default-secret'` cũng qua". Không xảy ra được: `src/app.module.ts:28` đăng ký `validateConfig`, `src/config/env.ts:55` bắt secret dài ít nhất 32 ký tự, và `src/modules/auth/strategies/jwt.strategy.ts:9-10` ném lỗi. Fallback ở `src/modules/auth/auth.module.ts:33` và `guards/chat-api-key.guard.ts:80` là code chết; vẫn nên xoá. README dẫn người đọc tới một lỗ không có thật, trong khi lỗ có thật nằm ngay bên cạnh: guard fail-open, và đường JWT không chạy `assertAdminIp`.
- **#123 (bảo mật).** README viết: validator biểu thức "chặn đứng constructor, `__proto__`". Sai: `data['\x63onstructor']['\x63onstructor']('return 1')()` vẫn qua `customer-flow/customer-flow.policy.ts:89-100`, vì validator so chuỗi thô trước khi giải escape. Lớp 2 vẫn giữ được: `pipeline/safe-eval.ts:76-78` chặn với `codeGeneration.strings=false`.
- **#32.** README nêu đích danh bài toán "4 ngàn". Chạy thử cho kết quả: `'4 ngàn'` → 4, `'dưới 500 ngàn'` → `price_max=500` (ragbot `shared/number_format.py:57-61` thiếu `à` và `ồ` trong bảng gập dấu). Đây đúng là lỗi lệch 1.000 lần mà README lấy làm ví dụ mở đầu.
- **#146.** Sơ đồ "StatsSQL/Hybrid → GraphRAG → Rerank → Cliff → CRAG → Generate" sai: nhánh stats và nhánh 0 chunk đi thẳng tới `generate` (`orchestration/nodes/routing.py:219-233`).
- **#10.** Tên model `gpt-4.1-mini` và câu bot được trích không có trong repo (grep ra 0). Chi tiết này là bịa.
- **#109.** README nói có 10 controller assist; thực tế có 11.

**Phần I–V: khái niệm dẫn tới thiết kế sai**

- Jev/Kev "tất định" và "0,95 nghĩa là đúng 95%" (#49, #51): sai. Chủ máy đo xác suất dao động 0,43–0,53 quanh ngưỡng 0,5, và 3/132 câu lật nhãn.
- Semantic cache "100%" (#42) và "cosine ≥ 95% thì coi là True" (#20): sai. Độ tương đồng trung bình của hit đúng là 0,84, của hit sai là 0,85. ragbot đang chạy đúng mẫu này (C2.3 TRÁI, mục 4).
- Cổng `SUM(rows) == Total` cho "100%" (#39, #86): sai. Phép thử ở K15 mục 6 cho thấy cổng để lọt 2/3 lớp lỗi: lệch 1.000 lần đồng loạt ở mọi ô, và hoán đổi giá trị giữa hai dòng.
- Các mục WRONG khác: temperature 0 làm khoá (#68), "Hallucination 0%" (#88), mô tả MoE (#26), JSON mẫu của Kev sai định dạng (#54, #55), ví dụ tự mâu thuẫn với luật của chính README (#57), phần Tinker tự mâu thuẫn (#73).

### 1.3 README bỏ sót

Grep README ra 0 dòng cho mỗi cụm sau [đo 23/11]: `SSRF`, `durationMonths`, `media-extractor`, `chat/history`, `multi_message_send`, `access_groups`, `grounder`, `late_chunk`, `genPassword`, `nameMatches`.

Đối chiếu với bảng 10 lỗi:
- **README không có:** #1, #4, #5, #6, #7, #8, #9, #10.
- **README có #2 và #3** (S67 #71, #75), nhưng đánh giá thấp phạm vi của #2. Guard đó còn gác `bots/prepare`, 10 route assist, `call-qc`, `sales-core` (kể cả `POST settings`), `signup-leads` và `chat/history` (S67 B1).
- **README viết ngược với #8.** Dòng 434–436 nói mỗi chunk dòng "luôn mở đầu bằng header". Điều đó đúng với `csv_chunker`, nhưng trên đường worker, header đã bị xoá trước khi tới chunker.
- **README trình bày một lỗi như một tính năng.** Dòng 670 khen "Cliff Filter không bao giờ trả rỗng". Đó chính là cơ chế làm sự cố reranker biến thành ngữ cảnh 1 chunk (H10).

S67 còn liệt kê 17 mục bỏ sót đã chứng minh (B1–B17). Những mục nặng: B2 (claim webhook, email lấy từ body), B4 và B5 (moderation và đo hạn mức fail-open), B6 (email tài liệu gửi lỗi là mất luôn), B7 (zalo handoff không nguyên tử), B8 (`db_query` lùi về kết nối chung), B12 ("ngàn"), B15 (các cổng chống bịa chỉ observe).

README dòng 486 viết "app kết nối bằng `postgres` có `rolbypassrls`". Câu này lấy từ tài liệu cũ của repo. Code ở HEAD đã đòi `DATABASE_URL_APP` (`infrastructure/db/engine.py:60-92`, R1). Role thật trên DB: CHƯA ĐO.

### 1.4 README làm đúng

- **Hướng kiến trúc** khớp báo cáo độ tin cậy ở 8 ý (K15 mục 4): code giữ sự thật, chuẩn hoá đơn vị bằng code, một nguồn sự thật, quyết định trên tập lựa chọn đóng, báo cáo bằng template.
- **115 khẳng định về code ĐÚNG**, trong đó có các phát hiện có giá trị và khớp với ghi chú đọc độc lập:
  - step debounce mất tác dụng gộp tin (#79–81, khớp W1 R5);
  - nhánh hybrid ORDER BY theo một biểu thức, nên nhánh dùng được chỉ mục gần như là code chết (#82–85, khớp W2 §4.A);
  - `ContentModerationGuard` không làm gì (#67);
  - guard fail-open khi thiếu khoá (#71);
  - `chatinno-claim` không xác thực (#75);
  - webhook bankfeeds kiểm HMAC (#76);
  - portal-payment idempotent (#106);
  - `consume` cộng nguyên tử (#107);
  - chốt lộ prompt bắt được "4tr2" (#132, chạy thử 3/3);
  - khoá node trong customer-flow (#119–122);
  - các quy tắc chính của `number_format` (#30–36, trừ #32).
- **Cách dùng:** dùng README làm mục lục để tìm code. Mọi kết luận và mọi con số trong đó phải kiểm lại bằng lệnh.

---

## 2. Luồng thật của từng dự án

### 2.1 workgpt_master_ragbot

```mermaid
flowchart TD
  subgraph VAO["Vào: P2 = api.workgpt, backend zalo, widget"]
    A0["POST /api/v2/ragbot/chat hoặc /chat/jobs"] --> A1["ThrottlerGuard 100/phút/IP: guard toàn cục duy nhất"]
    A1 --> A2{"ChatApiKeyGuard: có RAGBOT_CHAT_API_KEY?"}
    A2 -->|"không đặt: CHO QUA"| A3["ContentModerationGuard: không làm gì"]
    A2 -->|"x-api-key khớp, hoặc JWT ký đúng"| A3
    A3 --> A4["Tuần tự theo bot:sender trong RAM, gộp tin đang chờ"]
  end
  A4 --> B1["Tìm bot theo bot_id trong body: không kiểm tenant"]
  B1 --> B2["Hồ sơ khách P1: LLM dựng, chờ 8s, chèn vào system prompt"]
  B2 --> B3["Lưu tin khách, rồi moderation M1: lỗi = cho qua"]
  B3 --> B4["Pipeline graph hoặc steps; step debounce chờ 5s nhưng không gộp được"]
  B4 --> C1["ai_call → chatWithTools: L1 lặp tool tới maxIterations, L2 viết câu cuối"]
  C1 --> C2["Tải tối đa 3 ảnh từ URL trong tin: KHÔNG chặn SSRF"]
  C1 --> TL{"Tool do LLM gọi"}
  TL --> T1["document_search: E1 embed câu LLM viết → vectorSearch WHERE bot_id, KHÔNG ngưỡng"]
  TL --> T2["bankfeeds_payment: amount, durationMonths do LLM điền → QR"]
  TL --> T3["email, zalo_handoff, webhook có SSRF guard"]
  T1 --> C1
  T2 --> C1
  T3 --> C1
  C1 --> D1["L3/L4 languageGuard → LeakGuard"]
  D1 --> D2["S1/V1 bóc JSON; multi_message_send gửi khách NGAY, trước M2"]
  D2 --> D3["Chọn câu → moderation M2: lỗi = cho qua → promptLeakGate"]
  D3 --> D4["Nền: lead regex, zalo handoff regex, hồ sơ P2/P3, info gap Telegram"]
  D4 --> D5["Lưu tin + metadata; meterMessage trừ ví SAU khi trả lời; HTTP 201"]
  subgraph TIEN["Tiền"]
    PY1["Khách chuyển khoản"] --> PY2["POST webhooks/bankfeeds: HMAC theo đơn"]
    PY2 --> PY3["provisionPaidOrder: tạo tài khoản, updateBotQuantity theo duration_months; KHÔNG so giá"]
  end
  T2 -.-> PY1
  subgraph NAP["Nạp tri thức"]
    K1["import-url, create, rechunk, cron document_sync"] --> K2["download: SSRF kiểm mỗi hop, trần 50MB"]
    K2 --> K3["parse pdf/docx/xlsx/txt; sheet 1 dòng = 1 chunk; văn bản 1300/200"]
    K3 --> K4["embed C1/C2 → INSERT documents: không transaction, không version"]
  end
  K4 -.-> T1
  subgraph LEAD["Lead và tự động"]
    LD1["syncLead → enricher dùng hồ sơ do LLM viết → ABMS"] --> LD2["chat.innocom: tin NHẬN LEAD kèm SĐT"]
    LD2 --> LD3["POST webhooks/chatinno-claim: KHÔNG xác thực → transferOwner"]
    LD4["setInterval 5 phút: sales-followup, Claude soạn rồi TỰ GỬI"]
  end
  D4 -.-> LD1
```

**Các bước chính** (theo W1, W2, W3; [đã đọc] trừ khi ghi khác)

| # | Bước | file:line | Ghi chú |
|---|---|---|---|
| 1 | Vào HTTP, prefix `api/v2`, body chat 100kb | `src/main.ts:29-124` | CORS fail-closed với trình duyệt; request không có Origin vẫn qua |
| 2 | Guard toàn cục duy nhất là `ThrottlerGuard`, 100/phút/IP | `src/app.module.ts:33-39, 63-68` | không có guard xác thực toàn cục |
| 3 | `ChatApiKeyGuard` gắn ở cấp class | `guards/chat-api-key.guard.ts:32-62` | thiếu khoá thì cho qua (`:35-44`); đường JWT chỉ kiểm chữ ký (`:75-87`) [kiểm lại 23/11] |
| 4 | `ChatDto` và các field động | `dto/chat.dto.ts:15-29`; `pipeline/request-vars.ts:27-126` | `content` không giới hạn độ dài |
| 5 | Tuần tự hoá và gộp tin theo `bot:sender` | `services/chat.service.ts:182-224` | nằm trong RAM; comment `:170` ghi "pm2 fork 1 instance (cấm cluster)" |
| 6 | Tìm bot, conversation, hồ sơ khách (P1) | `chat.service.ts:232-299`; `services/customer-profile.service.ts:85, 112-139` | không kiểm caller có quyền với bot |
| 7 | Lưu tin khách, rồi mới kiểm duyệt M1 | `chat.service.ts:311-334` | M1 lỗi thì coi như không bị gắn cờ |
| 8 | Lịch sử 60 tin, chọn chế độ, dựng `ExecutionContext` | `chat.service.ts:337-437` | |
| 9 | Chạy pipeline (22 executor) | `chat.service.ts:137-161`; `pipeline/graph/graph-runner.service.ts:43-273`; `pipeline/pipeline.service.ts:59-196` | `condition` chạy trong sandbox `pipeline/safe-eval.ts:68-152` |
| 10 | `ai_call` → vòng agent L1/L2 | `pipeline/executors/ai-call.executor.ts:28-169`; `services/bot-agent.service.ts:233-677` | `maxIterations` không bị kẹp (`ai-call.executor.ts:74`) |
| 11 | Dispatch tool | `services/tool-executor.service.ts:87-97, 177-269` | kiểm hạn mức trước khi chạy tool (`:241-248`) |
| 12 | Truy hồi | `tool-executor.service.ts:275-389` → `prisma/ragbot-prisma.service.ts:105-184` | |
| 13 | Chọn câu trả lời, M2, chốt lộ prompt | `chat.service.ts:494-559, 835-860` | |
| 14 | Việc nền, lưu tin, output mapping, trừ ví | `chat.service.ts:564-793`; `services/usage.service.ts:102-106` | fire-and-forget |
| 15 | Trả về | `chat.service.ts:800-827`; `controllers/chat.controller.ts:28, 91, 95` | HTTP 201 (POST không có `@HttpCode`), 202 khi gộp [kiểm lại 23/11] |
| Nạp | import, tải, parse, chunk, embed, tạo tool | `controllers/document.controller.ts:41-97` → `services/document.service.ts:137-224, 266-511, 640-746, 796-1034, 1039-1126` | |
| Tiền | tạo đơn → webhook → cấp gói; portal | `services/bankfeeds.service.ts:92-167` → `controllers/bankfeeds.controller.ts:26-96` → `bankfeeds.service.ts:349-468`; `services/portal-payment.service.ts:77-200` | |
| Lead | đồng bộ, enricher, sink, claim | `services/lead-sync.service.ts:72-458`; `lead/enrichers.ts:30-163`; `lead/sinks.ts:44-101` | |
| Nền | cron hệ thống, cron theo bot, follow-up, workflow | `src/cron/cron.manager.ts:45-137, 196-267`; `src/cron/bot-cron.manager.ts:103-238`; `services/sales-followup.service.ts:52-173`; `src/modules/system-workflow/` | |

**Có mà không nối, hoặc mặc định tắt**
- `ContentModerationGuard` không làm gì từ 18/7: `void messageContent; return true` (`guards/content-moderation.guard.ts:18-19`).
- Step `debounce` chạy nhưng không bao giờ gộp được tin. Tuần tự hoá bọc cả pipeline (`chat.service.ts:198-217`), còn timer debounce nằm bên trong pipeline (`pipeline/executors/debounce.executor.ts:36-42`), nên hàng chờ luôn chỉ có một tin. Mỗi tin chịu thêm `delaySeconds`, mặc định 5 giây.
- Nhánh SQL thuần, dạng duy nhất dùng được HNSW, gần như là code chết, vì mọi caller đều truyền keyword (`ragbot-prisma.service.ts:117-121`).
- `sources` của tài liệu không bao giờ được điền (`bot-agent.service.ts:594-596`). `getEmbeddingDimension` không ai gọi (`services/embedding.service.ts:65-73`).
- `KB_MIN_SIMILARITY = 0.35` có sẵn ở assist và call-qc (`services/assist.service.ts:48`; `services/call-qc.service.ts:51`) nhưng không nối vào đường chat.
- `db_query` chỉ dùng role chỉ-đọc khi đã đặt `PORTAL_READONLY_DATABASE_URL`; không thì dùng kết nối chung (`pipeline/executors/db-query.executor.ts:46-48, 71-85`).
- Mặc định tắt:
  - `reengage-24h` (`src/cron/cron.manager.ts:110-115`);
  - lead đăng ký portal (`controllers/signup-leads.controller.ts:65-80`);
  - `AbmsLookupEnricher` (`lead/enrichers.ts:152-163`);
  - `crm_sync_rules`: không có code nào ghi vào bảng này, chỉ sửa tay bằng SQL (`lead-sync.service.ts:89-93`).
- Bật theo env, nằm ngoài trang Cron: sales-followup (`sales-followup.service.ts:52-66`, tắt bằng `SALES_FOLLOWUP=0`).
- Bot cron chỉ nạp một lần lúc khởi động (`src/cron/bot-cron.manager.ts:342-359`).
- Fallback `'default-secret'` là code chết (mục 1.2, #74).
- Bảng RAG của test console luôn rỗng (`services/test-console.service.ts:312, 325`).

### 2.2 ragbot

```mermaid
flowchart TD
  subgraph NAP["Nạp: POST /documents/create, đường chính"]
    I0["JWT tenant + RBAC document.ingest + bot 4 khoá + idempotency + quota theo ngày"] --> I1["Đăng ký: documents DRAFT, acl=(), validity=None; jobs; outbox: 3 transaction riêng"]
    I1 --> I2["Redis Streams → worker: bind tenant và workspace GUC"]
    I2 --> I3["GET source_url theo redirect: KHÔNG chặn IP nội bộ"]
    I3 --> I4{"parser registry xử lý được?"}
    I4 -->|"được"| I5["parse, NỐI text, bỏ metadata của parser"]
    I4 -->|"không, lỗi hoặc rỗng"| I6["OCR tải LẠI URL"]
    I5 --> I7["U3 làm sạch: NFC; XOÁ dòng lặp từ 3 lần, ngắn dưới 100 ký tự, gồm header bảng"]
    I6 --> I7
    I7 --> I8["U4 chunk: whole-doc, parent-child, HDT, table, recursive"]
    I8 --> I9["U5 làm giàu bằng LLM, tắt mặc định; U6 underthesea"]
    I9 --> I10{"hash chunk đổi?"}
    I10 -->|"không: giữ nguyên, kể cả vector NULL"| I12
    I10 -->|"đổi hoặc mới"| I11["U7 embed, late-chunk ghép 200 ký tự đầu; lỗi → failed + deleted_at"]
    I11 --> I12["COUNT và COUNT embedding → active hoặc failed, không raise"]
    I12 --> I13["DocumentIngested + job success, KỂ CẢ khi failed"]
  end
  subgraph HOI["Hỏi: POST /chat qua worker, hoặc /chat/stream qua SSE"]
    Q0["tenant từ JWT; user_id từ body; /chat/stream không kiểm quota"] --> Q1["guard_input regex: injection, PII, SQLi"]
    Q1 --> Q2{"semantic cache: SHA256 khớp hoặc cosine từ 0,97?"}
    Q2 -->|"trúng: trả ngay, BỎ QUA guard_output"| Q12
    Q2 --> Q3["understand_query: uq-cache → heuristic → LLM; lỗi → factoid"]
    Q3 --> Q4["route: rewrite ‖ multi-query, decompose, hoặc thẳng"]
    Q4 --> Q5["retrieve: stats SQL trả sớm; hybrid dense+sparse RRF, WHERE bot + RLS tenant; ACL post-filter TẮT"]
    Q5 -->|"0 chunk hoặc stats"| Q9
    Q5 --> Q6["rerank: lỗi → thứ tự RRF; floor 0,2 áp cả lên điểm RRF khoảng 0,016"]
    Q6 --> Q7["mmr_dedup → neighbor_expand tắt"]
    Q7 --> Q8["grade CRAG bằng LLM: timeout hoặc hỏng → adequate=True"]
    Q8 -->|"thiếu, còn 1 lượt thử lại"| Q4
    Q8 --> Q9["generate: 0 chunk và không chitchat → oos template, 0 LLM; còn lại LLM structured + citation chunk_id"]
    Q9 --> Q10["guard_output: numeric, claim, grounding = observe; judge lỗi = qua; regex leak = block"]
    Q10 --> Q12["persist: ghi cache nền; request_logs, stream chỉ lưu hash"]
    Q9 -.->|"SSE đẩy token trước khi guard chạy"| Q11["client đã thấy bản chưa kiểm; sau đó mới có sự kiện replace"]
  end
  I13 -.->|"chunk vào kho, truy hồi không lọc state"| Q5
```

**Các bước chính** (theo R1, R2; [đã đọc])

| Luồng | Bước | file:line | Ghi chú |
|---|---|---|---|
| Nạp | Xác thực, RBAC, tenant từ JWT, resolve bot | `interfaces/http/routes/documents.py:83-113` | thiếu tenant → 403 |
| Nạp | Idempotency, quota theo ngày | `documents.py:117-169`; `interfaces/http/_ingest_quota_guard.py` | `/sync` không qua quota |
| Nạp | Đăng ký DRAFT, ba transaction riêng | `application/use_cases/ingest_document.py:54-155` | |
| Nạp | Bus → worker | `infrastructure/events/redis_streams_bus.py:335-558`; `interfaces/workers/document_worker.py:188-378` | at-least-once, XACK sau khi commit |
| Nạp | Lấy nội dung, parse, OCR | `document_worker.py:394-566`; `infrastructure/parser/registry.py:97-179`; `infrastructure/ocr/kreuzberg_parser.py:164-222` | |
| Nạp | `ingest()`: validate, allow-list, PII, trần 500.000 ký tự, dedup, ghi `documents` | `DS/ingest_core.py:176-550` | |
| Nạp | Làm sạch, chunk | `DS/ingest_stages.py:274-956`; `DS/text_processing.py:78-105` | |
| Nạp | Làm giàu, tách từ | `DS/ingest_stages_enrich.py:120-633`; `shared/vi_tokenizer.py:117-190` | |
| Nạp | Chọn chunk cần embed, embed, lưu | `DS/ingest_core.py:599-706`; `DS/ingest_stages_store.py:154-1073` | |
| Nạp | Đếm khớp, trạng thái, stats index | `DS/ingest_stages_final.py:215-630` | |
| Nạp | Kết thúc, lỗi, recovery | `document_worker.py:684-817`; `interfaces/workers/document_recovery_worker.py:128-206` | |
| Hỏi | Cửa vào | `interfaces/http/routes/chat.py:40-93`; `interfaces/workers/chat_worker/pipeline.py:549-640`; `interfaces/http/routes/chat_stream.py:84-475` | |
| Hỏi | DI và graph | `orchestration/graph_assembly.py:45-122`; `orchestration/query_graph.py:2926-3086` | thiếu dependency bắt buộc → 503 |
| Hỏi | `guard_input` | `orchestration/nodes/guard_input.py:21-103`; `infrastructure/guardrails/local_guardrail.py:825-876` | đầu vào không có guard model |
| Hỏi | cache ‖ understand | `query_graph.py:1834-2028`; `orchestration/nodes/check_cache.py:27-200`; `orchestration/nodes/understand.py:58-325` | |
| Hỏi | route | `orchestration/nodes/routing.py:65-241` | |
| Hỏi | retrieve | `orchestration/nodes/retrieve.py:211-1987`; `infrastructure/vector/pgvector_store.py:357-608` | |
| Hỏi | rerank, grade | `orchestration/nodes/rerank.py:56-523`; `orchestration/retrieval_filter.py:122-155`; `orchestration/nodes/grade.py:60-560` | |
| Hỏi | generate, guard_output, persist | `orchestration/nodes/generate.py:175-1096`; `orchestration/nodes/guard_output.py:80-942`; `orchestration/nodes/persist.py:45-260` | |
| Hỏi | Hoàn tất theo transport | `interfaces/workers/chat_worker/callbacks.py:101-262`; `interfaces/http/_sse_helper.py:133-273` | |

**Có mà không nối, hoặc mặc định tắt**

- **Có mà không nối** (R2: grep `src/` không thấy nơi import nào ngoài chính thư mục đó):
  - `infrastructure/cag/*`, `application/services/cag_service.py`, `infrastructure/proximity_cache/*`;
  - `infrastructure/resilience/*` (`build_circuit_breaker`, `FailoverOrchestrator`);
  - `orchestration/system_prompts/*`: luật "hallu_trap luôn từ chối" nằm ở đây nhưng chỉ có test import.
- **Các chỗ khác:**
  - `interfaces/http/routes/documents_stream_upload.py` không được mount;
  - `PgVectorStore.upsert_chunks` không có nơi gọi (`infrastructure/vector/pgvector_store.py:111-166`);
  - `shared/diff_reingest.py` tự ghi "NOT reachable" (S67 #138);
  - `SUPERSEDED`/`supersede_by` của domain không ai gọi (`domain/entities/document.py:32-34, 151-158`);
  - Tier-0 sanitizer không bao giờ được gán (`DS/ingest_stages.py:310`);
  - cột `access_groups` không có chỗ nào ghi.
- **Không bao giờ chạy** [kiểm lại 23/11]:
  - PII lúc nạp: `DS/ingest_core.py:345-351` không truyền `config_service`, nên `DS/ingest_helpers.py:335` rơi về `DEFAULT_RECAP_PII_ENABLED`;
  - nhánh fail-closed của grounding (`guard_output.py:568-580`).
- **Mặc định tắt trong code:** VLM, CR #1 (script seed lại đặt `true`), CR #4, narrate, metadata extraction, GraphRAG (cả nạp lẫn hỏi), HyDE, metadata filter bằng LLM, nhánh lexical riêng (`"null"`), ACL post-filter, `neighbor_expand`, parent-child khi hỏi, autocut, multistage S8, reflect, `critique_parse`, speculative streaming, cascade routing, empty-answer guard.
- **Chỉ quan sát (observe):** numeric fidelity, claim fidelity, degeneration, grounding khi đã xác nhận bịa. `detect_scope_overextension` có danh sách cụm từ rỗng nên không làm gì (S67 #50).
- **Giá trị thật trong `system_config`: CHƯA ĐO.** Seed và code mâu thuẫn ở:
  - `parent_child_enabled`, `contextual_retrieval_enabled`, `enrichment_enabled`;
  - `whole_doc_threshold_chars`: 1500 trong code, 4000 trong seed;
  - `pipeline_parallel_cache_understand_enabled`: code `True`, seed `false`.

---

## 3. AI nằm ở đâu, code nằm ở đâu

### 3.1 Cách đếm và số đếm

**Cách đếm**
- Một điểm chạm là một nơi trong code gọi model (LLM, embedding, moderation, reranker, OCR, VLM, tokenizer thống kê), ứng với một mục đích. Hàm gốc dùng chung (`services/embedding.service.ts:28, 49`) không đếm riêng; mỗi nơi gọi tới nó được đếm.
- Khi LLM quyết định qua tool call (W3 M1 `bankfeeds_payment`, M17 `report_issue`), đó không phải một lời gọi riêng. Hai điểm này được gộp vào L1 và đếm riêng ở dòng "điểm quyết định có tác dụng phụ".
- Khử trùng giữa các ghi chú bằng cách so file:line.

| Dự án | Luồng | Ghi chú đếm | Trùng với luồng khác | Còn lại |
|---|---|---|---|---|
| workgpt | chat (W1) | 12 | — | 12 |
| workgpt | tri thức, cron (W2) | 9 | C5 = W1 E1 (`tool-executor.service.ts:326`) | 8 |
| workgpt | nghiệp vụ (W3) | 17 | M12, M13, M14 = W1 P1, P2, P3; M15 = W2 L1; M10 = W2 C7; M1 và M17 là quyết định của W1 L1 | 10 |
| **workgpt** | **tổng** | 38 | trừ 8 | **30 nơi gọi model**: 21 LLM, 7 embedding, 2 moderation; cộng 2 điểm quyết định có tác dụng phụ (đơn tiền, sự cố CRM) |
| ragbot | nạp (R1) | 10 | — | 10: 6 LLM, 1 VLM, 1 OCR, 1 embedding, 1 tách từ thống kê |
| ragbot | hỏi (R2) | 23 | 0 (embedding lúc nạp và lúc hỏi là hai nơi gọi khác nhau) | 23: 19 LLM, 3 embedding, 1 reranker |
| **ragbot** | **tổng** | 33 | 0 | **33** |

**Chạy theo mặc định trong một lượt** (đếm từ ghi chú, chưa đo bằng usage runtime)
- ragbot nạp: 3 điểm (OCR khi registry trượt, embedding, underthesea).
- ragbot hỏi một câu factoid thường: 7 điểm (#1, #12, #13 hoặc #14, #15, #21, #22, #23). Tối thiểu 3 lời gọi LLM khi không trúng cache hay heuristic.
- workgpt chat: tối thiểu M1, L1, M2. Cộng P1 ở lượt đầu, và E1 khi LLM gọi tool tài liệu. Các điểm còn lại tuỳ cấu hình bot.

**Đi vòng sổ chi phí và vết**
- ragbot: 9 điểm gọi LLM nằm ngoài `invocation_logger` (#5, #6, #9, #10, #11, #15, #16, #18, #20). Thêm 4 điểm lúc nạp gọi `litellm` thẳng (M3, M4, M6, M10).
- workgpt: `total_token` chỉ lấy từ một `ai_call`. Usage của L3/L4 không cộng vào; P1–P3, S1, V1 không vào `total_token` (W1 R8).

**Nhà cung cấp do đâu quyết**
- workgpt: `pickClient` chọn theo tiền tố tên model (`bot-agent.service.ts:220-224`):
  - `claude*` → Anthropic;
  - `qwen*` → gateway `INNOCOM_LLM_*`;
  - còn lại → OpenAI.
- ragbot: `model_resolver.resolve_runtime` đi theo thứ tự `bot_model_bindings` → `llm_primary` → `system_config` (`application/services/model_resolver/service.py:494-525`). Tên nhà cung cấp thật trong DB: CHƯA ĐO.

### 3.2 workgpt: model quyết gì, lẽ ra code phải quyết gì

| Nhóm (điểm chạm) | Model quyết | Lẽ ra code quyết | Kiểm tất định TRƯỚC | Kiểm tất định SAU | Lỗi thì sao |
|---|---|---|---|---|---|
| Agent L1/L2 + tool (`bot-agent.service.ts:468, 618`) | câu trả lời; gọi tool nào; tham số tool: `amount`, `durationMonths`, `packageChannel`, `phone`, người nhận email, `priority` của sự cố | **Giá và thời hạn**: tra bảng giá theo gói và kênh, model chỉ chọn gói. Đọc lại tham số cho khách xác nhận trước hành động. Người nhận Zalo hay email phải là số hoặc địa chỉ khách đã xác nhận | nhận diện câu moi prompt, mã canh, lọc tool đang bật, hạn mức tool (`tool-executor.service.ts:241-248`). **Không** chặn SSRF ảnh | `JSON.parse` args; dải 500k–200tr; `stripReasoning` → languageGuard → `LeakGuard`. Không kiểm số, không kiểm trích | L1 lỗi → câu "hệ thống hơi chậm" + Telegram + `bot_error_logs` (tốt). L2 lỗi → "Đã đạt giới hạn xử lý", không alert, `errorType=null` |
| Moderation M1/M2 (`chat.service.ts:321, 539`) | tin có vi phạm không | — (đây đúng là việc của model) | bỏ chuỗi rỗng; tin đã lưu DB trước khi kiểm | thay bằng câu cố định | **fail-open âm thầm** (`moderation.service.ts:43-48`). M2 không phủ `multi_message_send` |
| Embedding truy vấn E1 (`tool-executor.service.ts:326`) | vector của câu do LLM viết | ngưỡng đủ bằng chứng; trả id và nguồn; từ chối khi rỗng | không NFC; cắt 8.000 ký tự | `WHERE bot_id`, không ngưỡng; ghép `content` và bỏ id, điểm | `success:false` → LLM vẫn trả lời, không có `degraded` |
| Embedding lúc nạp C1–C4 (`document.service.ts:395, 446, 958, 987`) | vector của chunk | kiểm số chiều; ghi model embedding theo từng chunk | parse, chunk, hash | INSERT không transaction, không đếm khớp | `importFromUrl` ném lỗi trước khi INSERT (tốt). Đồng bộ tăng dần lỗi giữa vòng thì để lại phần đã ghi |
| Language guard L3/L4 (`bot-agent.service.ts:174, 198`) | dịch hoặc viết lại câu trả lời | — | heuristic ngoại ngữ, có hay không có dấu Việt | chỉ nhận khi còn (hoặc hết) dấu Việt | giữ câu gốc; token không được cộng |
| Bóc dữ liệu V1/S1 (`pipeline/executors/vision-extract.executor.ts:70`; `structured-extract.executor.ts:72`) | JSON từ ảnh hoặc hội thoại, để ghi sheet hay CRM | validate theo schema và theo giá trị trước khi ghi | V1 kiểm hạn mức trước khi gọi (tốt) | chỉ `JSON.parse`, `strict:false` | `success:false`; `onError` của step quyết |
| Hồ sơ khách P1–P3 (`customer-profile.service.ts:223, 381, 503`) | `ten_goi`, `sdt`, `email`, `nganh`, `gioi_tinh`, `tom_tat`; trạng thái Sales Core | SĐT và email lấy bằng regex (code đã có ở `captureContactDeterministic`); trường đi vào CRM phải qua validator; `tom_tat` không chèn vào system prompt như chỉ dẫn | chờ tối đa 8 giây; avatar lỗi thì chỉ gửi text | Sales Core qua `mergeSalesCore` với enum chặt (tốt); `giai_doan` do code suy (tốt). Trường lõi không có validator, đi thẳng vào system prompt và lead ABMS | trả `''` hoặc null âm thầm |
| Sales-followup (`sales-followup.service.ts:182`) | nội dung tin nhắc gửi khách | persona theo tenant; dòng công bố AI do code chèn | 7 cổng chặn: giờ, số lần, `STOP_RE`… (tốt) | chỉ trim và slice | log, 5 phút sau thử lại |
| Assist M2–M7 (`assist.service.ts:237, 285, 319, 330, 397, 367`) | tóm tắt, gợi ý, viết lại, dịch, FAQ, câu nói trong cuộc gọi | `source_index` và câu trả lời FAQ phải khớp nguồn; `uses_kb` không để model tự khai | KB ngưỡng 0,35; canary (M7) | enum `pick`/`clamp01`; confidence do model tự khai, ngưỡng 0,55 và 0,6; M7 có `cleanCallAnswer` + `LeakGuard` | 502/503 rõ ràng (tốt). Thiếu gateway thì âm thầm chuyển sang OpenAI trả phí |
| Call-QC M8–M11 (`call-qc.service.ts:196, 220, 268, 119`) | ai là nhân viên, sửa tên riêng, rút khẳng định, chấm điểm | đã làm đúng: điểm tổng và trích dẫn do code quyết | ngân sách thời gian; `<transcript>` được đánh dấu là dữ liệu | trích phải khớp chuỗi, điểm bị kẹp, tổng do code tính (`call-qc.util.ts:426-583`) | thử lại 1 lần, rồi 502/503 |
| Self-review, db-advisor (`self-review.service.ts:142`; `db-advisor.service.ts:382`) | đề xuất | — (có người duyệt) | EXPLAIN trong transaction READ ONLY | chỉ hiển thị, hoặc ticket chờ duyệt | bỏ qua bot lỗi, nhưng job vẫn báo `ok:true` |

### 3.3 ragbot: model quyết gì, lẽ ra code phải quyết gì

| Nhóm (điểm chạm) | Model quyết | Lẽ ra code quyết | Kiểm tất định TRƯỚC | Kiểm tất định SAU | Lỗi thì sao |
|---|---|---|---|---|---|
| Nạp: VLM M1; LLM M3–M7, M10 | caption trở thành nội dung tài liệu; metadata; ngữ cảnh chunk ghi vào `content`; triple | lưu nguồn gốc (model nào viết) cạnh text; giữ text gốc ở cột riêng để kiểm trích | cổng theo cờ; row-gate | không có | lùi âm thầm, không có `degraded` |
| Nạp: OCR M2, embedding M8, underthesea M9 | text, vector, từ ghép | ghi model và số chiều theo chunk; embed lại khi model đổi | lấy spec từ binding; input rỗng thay bằng "blank" | đếm vector; từ 80% chunk lá có vector thì `active` | embed lỗi → `failed` (tốt), nhưng job vẫn `success`. Provider lạ → LiteLLM, không log |
| Hiểu câu #1–#11 | intent, câu tự đứng, rewrite, biến thể, sub-query, filter | luật chạy trước (đã có heuristic từ 0,85); "không chắc" phải đi vùng hỏi lại hoặc chuyển người, không ép về factoid; khoá uq-cache theo lịch sử | uq-cache, heuristic | validator structured | lỗi → factoid âm thầm. `rewrite` chạy một mình không có try/except |
| Grade #12 | chunk có liên quan không | đủ bằng chứng theo từng vế, kiểm tất định | smart-skip khi điểm từ 0,7 | lọc `graded_chunks` | timeout hoặc hỏng → `adequate=True` |
| Generate #13/#14 | câu trả lời + `citations[{chunk_id, quote}]` | template cho dữ kiện (đường stats hiện vẫn để LLM viết); từ chối khi grader nói thiếu | từ chối khi 0 chunk (tốt); cap 2.900 ký tự | `chunk_id` phải thuộc tập đã đưa vào (tốt). `quote` không được kiểm là chuỗi con; không có trích thì gắn top chunk | nhánh text lỗi → ném lên, client nhận chuỗi exception |
| Grounding #15/#16 | câu có căn cứ không | trích khớp nguyên văn và "số có trong bằng chứng" phải là cổng chặn; judge chỉ là tín hiệu | chỉ 4 intent; 5 câu đầu; 500 ký tự mỗi chunk | observe; tỉ lệ không có căn cứ trên 0,3 → warn | lỗi → cho qua, chỉ tăng một metric |
| Slot extractor #18 | slot cho bot action | validator nghiệp vụ trước khi hành động (chưa đọc, mục 9) | `action_config.enabled` | merge slot | `{}`; đọc `raw_user_message` chưa che PII |
| Embedding, rerank #21–#23 | vector truy vấn; xếp lại | ngưỡng đặt theo thang của từng nguồn điểm | NFC; cache theo (text, provider, model, dim) | cliff floor 0,2 + safety-net | rerank lỗi → thứ tự RRF + floor 0,2 → còn 1 chunk. Embed lỗi → rỗng → oos template (đúng hướng), nhưng cờ `embed_degraded` có thể không tới state cuối [mới nghi, R2 R-S1] |

---

## 4. Đối chiếu tier

Thang chấm:
- **CÓ**: đạt mọi AC của đặc tả.
- **MỘT PHẦN**: có cơ chế, hoặc đạt một phần AC.
- **THIẾU**: không có cơ chế.
- **TRÁI**: thiết kế đi ngược đặc tả.
- **CHƯA CHẤM**: không ghi chú nào phủ; cách kiểm ở mục 9.

Khi các ghi chú chấm khác nhau, tôi lấy mức thấp hơn và ghi lý do.

| Mã | Thành phần | workgpt | ragbot |
|---|---|---|---|
| C0.1 | Danh tính, phạm vi, hạn mức | **THIẾU**. `bot_id`/`sender_id` lấy từ body; guard fail-open (`guards/chat-api-key.guard.ts:35-44`); một khoá cho mọi tenant; không có ngân sách token trước L1 (`chat.service.ts:752`). W1 chấm THIẾU; W2 và W3 chấm MỘT PHẦN vì SSO admin làm tốt. Tôi lấy mức của đường AI | **MỘT PHẦN**. Tenant từ JWT (`interfaces/http/routes/chat.py:51-55`); `/chat/stream` lấy `user_id` từ body và không kiểm quota (`chat_stream.py:151`; `ensure_affordable` chỉ có ở `answer_question.py:57`) |
| C0.2 | Kho có phiên bản, vòng đời, ACL | **THIẾU**. `documents` không có version, trạng thái, hiệu lực, ACL, unique (`prisma-ragbot/schema.prisma:86-107`); rechunk ghi đè (`document.service.ts:866-868`) | **THIẾU**. `validity_window=None`, `acl=()` (`application/use_cases/ingest_document.py:103-104`); ghi đè tại chỗ (`DS/ingest_core.py:459-482`). Có đếm khớp, nhưng cho phép 20% NULL và không raise |
| C0.3 | Logic nghiệp vụ bằng code + validator | **MỘT PHẦN**. portal-payment và call-qc làm đúng; đơn bán bot nhận `amount`/`durationMonths` từ LLM (`tool-executor.service.ts:94`; `bankfeeds.service.ts:97-122`) | **MỘT PHẦN**. Stats index tính giá tất định (`DS/ingest_stages_final.py:464-630`); validator của bot action chưa đọc (mục 9) |
| C0.4 | Lọc trước theo tenant, ACL, hiệu lực | **MỘT PHẦN**. `WHERE bot_id` nằm trong cùng câu SQL cho cả dense lẫn ILIKE (`ragbot-prisma.service.ts:155, 180`); không ACL, không hiệu lực; `db_query` không tự gắn tenant (`db-query.executor.ts:185-207`) | **MỘT PHẦN, riêng ACL là TRÁI**. Một hàm filter cho dense+sparse, cộng RLS (`pgvector_store.py:216-286, 401-403`). ACL là post-filter, mặc định tắt, bị stats, speculative, graph đi vòng (`retrieve.py:662-671, 724-728, 1850-1868`) |
| C0.5 | Kết thúc an toàn, không fallback âm thầm | **MỘT PHẦN**. AI lỗi → câu cố định + Telegram (`chat.service.ts:516-531`). Moderation, embedding, hạn mức đều fail-open, không có `degraded` (`moderation.service.ts:43-48`; `tool-executor.service.ts:381-388`; `usage.service.ts:79-82`) | **MỘT PHẦN**. 0 chunk → oos template, 0 lời gọi LLM (`generate.py:318-363`). Grade, grounding, rerank fail-open (`grade.py:248-269`; `local_guardrail.py:543-556`; `rerank.py:171-196`) |
| C0.6 | Vết có phiên bản | **MỘT PHẦN**. Log từng step kèm config; metadata tin có model và executionId (`pipeline.service.ts:290-303`; `chat.service.ts:630-665`). Thiếu hash prompt, chunk ID; PII không che (`pipeline.service.ts:346-352`) | **MỘT PHẦN**. Có `request_steps`, `model_invocations` (`infrastructure/observability/invocation_logger.py:154-225`). 9 điểm LLM đi vòng logger; stream chỉ lưu hash; `corpus_version=1` ghi cứng (`document_worker.py:685`) |
| C0.7 | Bộ đo, golden set, cổng hồi quy | **THIẾU**. Chỉ có unit test; `find` golden hay eval ra 0; test không chạy được vì thiếu `node_modules` | **MỘT PHẦN**. Có `eval-gate` trong CI, nhưng chỉ `--coverage-floor 0.80`, không có cổng faithfulness (`.github/workflows/eval-gate.yml:73`, theo S67 #59). Golden set cũ hỏi sai corpus (báo cáo độ tin cậy, pha 0) |
| C0.8 | Pháp lý tối thiểu | **TRÁI**. Prompt dặn model không nói đây là tin tự động (`sales-followup.service.ts:179`); không có dòng công bố AI do code chèn | **CHƯA CHẤM** |
| C1.1 | Chuẩn hoá đầu vào tiếng Việt | **THIẾU**. Không NFC trước embedding và ILIKE (`embedding.service.ts:21-31`; `ragbot-prisma.service.ts:119-141`) | **MỘT PHẦN**. NFC ở cả hai phía (`DS/text_processing.py:82`; `query_graph.py:1572`), bản bỏ dấu cho sparse (`pgvector_store.py:409-417`); "ngàn" bị đọc sai (`shared/number_format.py:57-61`) |
| C1.2 | Truy hồi một lượt mạnh | **MỘT PHẦN**. Cosine cộng điểm ILIKE; không BM25, không rerank; top-k 3; HNSW không được dùng (`ragbot-prisma.service.ts:116-158`) | **MỘT PHẦN**. Hybrid RRF + rerank (`pgvector_store.py:530-570`); cắt theo 2.900 ký tự (`generate.py:575`); floor 0,2 áp lên thang RRF (R-03) |
| C1.3 | Kiểm đủ bằng chứng | **THIẾU**. Đường chat không có ngưỡng (`tool-executor.service.ts:345-380`); assist có 0,35 cộng confidence tự khai | **MỘT PHẦN**. CRAG bằng LLM, đủ khi có ít nhất 1 chunk relevant; `generate` không đọc `retrieval_adequate` (`generate.py:339-363`); smart-skip theo điểm từ 0,7 (`grade.py:120-162`) |
| C1.4 | Sinh: template trước, LLM có trích dẫn | **THIẾU**. Chunk không kèm id; `sources` luôn rỗng (`tool-executor.service.ts:372-380`; `bot-agent.service.ts:594-596`) | **MỘT PHẦN**. Có `citations[{chunk_id, quote}]` (`generate.py:816-847`); không có trích thì gắn top chunk (`:905-917`); không có nhánh template |
| C1.5 | Kiểm đầu ra bằng code | **MỘT PHẦN**. Chốt lộ prompt tất định (`security/prompt-leak.ts:355-386`); call-qc kiểm trích (`call-qc.util.ts:426-472`). Đường chat không kiểm số, không kiểm trích | **MỘT PHẦN**. `chunk_id` phải hợp lệ; `quote` không kiểm chuỗi con; numeric fidelity chỉ observe và tính cả tin của người dùng làm nguồn (`guard_output.py:193-206`) |
| C1.6 | Định tuyến luật trước + 3 vùng | **MỘT PHẦN**. `if`/`switch` theo cấu hình (`graph-runner.service.ts:159-237`); không có 3 vùng | **MỘT PHẦN**. Heuristic từ 0,85 chạy trước LLM (`understand.py:116-153`); lỗi hoặc không chắc thì ép về factoid (`:310-325`) |
| C1.7 | Người duyệt hành động rủi ro cao | **THIẾU**. Bankfeeds, Zalo, email chạy ngay khi LLM gọi (`tool-executor.service.ts:91-97`); provision tự động (`bankfeeds.service.ts:349-468`) | **CHƯA CHẤM**. Đường `action_config` chưa đọc |
| C1.8 | FAQ đã duyệt, cache chính xác | **THIẾU**. Chỉ có prompt cache phía nhà cung cấp (`bot-agent.service.ts:475`) | **MỘT PHẦN**. Tầng SHA256 khoá theo `bot_version` và `corpus_version` (`infrastructure/cache/semantic_cache.py:408-425`); nhưng tự ghi, không qua duyệt, không theo phạm vi quyền; uq-cache bỏ qua lịch sử (R-06) |
| C2.1 | Router học | **THIẾU** | **THIẾU**. LLM zero-shot làm router chính |
| C2.2 | Detector faithfulness tiếng Việt | **THIẾU** | **MỘT PHẦN**. Grounding judge bằng LLM, observe, chỉ 5 câu đầu (`guard_output.py:503-553`) |
| C2.3 | Semantic cache dạng gợi ý | **THIẾU** | **TRÁI**. Cosine từ 0,97 thì tự trả lời, bỏ qua `guard_output` (`check_cache.py:96-174`; `routing.py:56-62`) |
| C2.4 | Chế độ full-text | **MỘT PHẦN**. live_db trả nguyên sheet khi tới 200 dòng (`services/google-sheets-lookup.service.ts:507-516`); không có cổng đo | **MỘT PHẦN**. Whole-doc khi nạp (`DS/ingest_stages.py:409-440`); `is_full_document` [chỉ thấy tên]; không có router |
| C2.5 | Vòng sửa có trần | **MỘT PHẦN**. `maxIterations` mặc định 3, không bị kẹp (`ai-call.executor.ts:74`) | **MỘT PHẦN**. `rewrite_retry` tối đa 1 lần, tổng tối đa 8 vòng (`routing.py:169-193`; `grade.py:76-84`); sau đó luôn generate |
| C2.6 | GraphRAG | **THIẾU** | **MỘT PHẦN**. Có, tắt mặc định, không có cổng đo, không ACL (`DS/ingest_core.py:712-817`; `routing.py:234-241`). R2 chấm "CÓ (tắt)"; tôi hạ xuống vì đặc tả đòi có cổng đo |
| C2.7 | Ngữ cảnh do LLM viết cho chunk | **THIẾU**. Tiêu đề chunk chỉ là "Tên (Phần i/n)" (`document.service.ts:453-455`) | **MỘT PHẦN**. Hai bản CR, tắt trong code, seed lại đặt `true`; tiền tố ghi vào `content`; không có A/B (`DS/ingest_stages_enrich.py:214-298, 600-616`) |
| C2.8 | Mở tự động theo nhánh | **TRÁI**. Provision, follow-up, `report_issue` đã tự động trong khi C1.5, C1.7, C0.7 chưa đạt (W3). W2 chấm MỘT PHẦN vì có `SALES_FOLLOWUP_DRY` | **CHƯA CHẤM** |
| C2.9 | Tự host, kernel batch-invariant | **THIẾU**. OpenAI và Anthropic qua API; gateway qwen [chỉ thấy tên biến] | **CHƯA CHẤM**. Nhà cung cấp thật CHƯA ĐO |
| C2.10 | Chọn chiến lược chunk theo tài liệu | **MỘT PHẦN**. Luật cứng: xlsx theo dòng, còn lại theo cửa sổ (`document.service.ts:356, 443`) | **MỘT PHẦN**. Chọn bằng luật (`shared/chunking/analyze.py:407`), có `force_strategy` theo bot; không có phiếu đo |

**Tổng 26 dòng**
- workgpt: CÓ 0 · MỘT PHẦN 10 · THIẾU 14 · TRÁI 2 (C0.8, C2.8).
- ragbot: CÓ 0 · MỘT PHẦN 19 · THIẾU 2 · TRÁI 1 (C2.3; ngoài ra phần ACL của C0.4 cũng TRÁI) · CHƯA CHẤM 4.

### Lỗ ở T0

Đặc tả ghi: T0 "không có thì không được bật AI cho người dùng thật". Cả hai đang bật.

| Dự án | Kết luận T0 | Lỗ |
|---|---|---|
| workgpt | **KHONG-DAT**, 0/8 CÓ | THIẾU: C0.1 (tenant lấy từ body; không có principal tenant; guard fail-open), C0.2 (kho không phiên bản), C0.7 (không golden set, không chạy được test). TRÁI: C0.8 (prompt dặn giấu tin tự động). MỘT PHẦN: C0.3 (tiền do LLM điền), C0.4, C0.5, C0.6 |
| ragbot | **KHONG-DAT**, 0/8 CÓ, còn 1 CHƯA CHẤM | THIẾU: C0.2 (không phiên bản, hiệu lực, ACL; trạng thái không trung thực). MỘT PHẦN: C0.1 (`/chat/stream`), C0.3, C0.4 (riêng ACL TRÁI), C0.5 (kiểm cuối fail-open), C0.6, C0.7. CHƯA CHẤM: C0.8 |

---

## 5. Danh sách lỗi theo mức

Các lỗi trùng giữa ghi chú đã được gộp; cột ID ghi nguồn. "Test âm" là phép phá thử chứng minh đã sửa: đỏ trên bản hiện tại, xanh trên bản vá.

### 5.1 Cao

| ID · nguồn | Dự án | file:line | Kịch bản hỏng | Nhãn | Test âm | Tier |
|---|---|---|---|---|---|---|
| H1 · W3 R1, M1 | workgpt | `services/tool-executor.service.ts:94`; `services/bankfeeds.service.ts:97-122, 349-468` | LLM điền giá và thời hạn; provision không so giá (xem bảng mục 0, #1) | [đã đọc · kiểm lại 23/11] | `createOrder({amount:500000, durationMonths:36, packageChannel:'zalo'})` với gói có giá bảng khác → bị từ chối; `provisionPaidOrder` với `amount` nhỏ hơn giá của `duration_months` → không gọi `/customer/updateBotQuantity` | C0.3, C1.7 |
| H2 · W1 R2, W2 C0.1, W3 R3–R4, S67 B1 | workgpt | `guards/chat-api-key.guard.ts:35-44, 75-87`; `src/config/env.ts:52` | Cao **nếu prod chưa đặt khoá (CHƯA ĐO)**: mọi route P2 công khai. Nếu đã đặt: khoá chung hai chiều cho mọi tenant (module ragbot của workgpt gửi chính khoá này sang api.workgpt, `bankfeeds.service.ts:340, 434`), tenant lấy từ body, rò khoá là IDOR. JWT chỉ kiểm chữ ký, không `assertAdminIp`; phiên không SSO được mọi quyền trừ màn Phân quyền | [đã đọc · kiểm lại 23/11] | guard với `RAGBOT_CHAT_API_KEY=''` → 503; principal bot A gọi `GET chat/history/<bot B>` → 403; JWT hợp lệ từ IP ngoài `MASTER_ALLOWED_IPS` → 403 | C0.1, C0.4 |
| H3 · W3 R2, S67 B2 | workgpt | `controllers/bankfeeds.controller.ts:99-107`; `services/lead-sync.service.ts:259, 262, 289-294, 350` | Giả người bấm "Nhận lead" để chuyển owner lead và lấy SĐT khách (mục 0, #3) | [đã đọc · kiểm lại 23/11]; `leadId` đoán được không: CHƯA ĐO | POST claim không chữ ký hoặc sai chữ ký → 401, không gọi `transferOwner`; `LEAD_CLAIM_ALLOWED_EMAILS` rỗng → từ chối | C0.1, C1.7 |
| H4 · W1 R1 | workgpt | `services/bot-agent.service.ts:367-375`; `utils/media-extractor.ts:117-139`; `vision-extract.executor.ts:46-52` | SSRF qua URL ảnh trong tin khách | [đã đọc · kiểm lại 23/11] | tin chứa `http://127.0.0.1:1/a.png`, `http://169.254.169.254/x.jpg`, và một URL 302 về địa chỉ nội bộ → `fetch` giả không bị gọi tới IP nội bộ; ảnh bị bỏ và có log | ngoài 26 thành phần (an ninh hạ tầng) |
| H5 · R1 F1, S67 B16 | ragbot | `interfaces/workers/document_worker.py:140-146, 444-448, 493-498`; `infrastructure/ocr/kreuzberg_parser.py:216-222`; `DS/ingest_helpers.py:356-500` | SSRF khi nạp theo URL; allow-list chạy sau khi tải và fail-open | [đã đọc] | `httpx.MockTransport` cho `handle_document_uploaded` với `source_url="http://10.0.0.1/x"` → bị từ chối trước khi fetch | ngoài 26; tiền điều kiện của C0.2 |
| H6 · W1 R4, W2 R3/C5, W3 C0.5, S67 B4–B5 | workgpt | `services/moderation.service.ts:43-48`; `chat.service.ts:321, 539`; `tool-executor.service.ts:381-388`; `bot-agent.service.ts:296-298, 598-600, 660`; `services/usage.service.ts:79-82` | Fallback âm thầm: moderation lỗi thì cho qua; embedding lỗi thì LLM tự trả lời; `consume` lỗi thì tiện ích trả phí chạy không đo; `userPrompt` từ DB chính lỗi thì bị nuốt; L2 lỗi thì gửi "Đã đạt giới hạn xử lý" không alert | [đã đọc] | mock `generateEmbedding` ném lỗi → câu "chưa có thông tin" + `degraded=true` + cảnh báo, LLM không được gọi để viết; moderation 4xx → cảnh báo + cờ; `consume` ném lỗi → `allowed:false` | C0.5 |
| H7 · W1 R3, W2 R2/R3 | workgpt | `tool-executor.service.ts:345-380`; `prisma/ragbot-prisma.service.ts:119, 136, 152`; `bot-agent.service.ts:594-596` | Không ngưỡng, không trích dẫn. Điểm lai cộng hai thang không trần: mỗi âm tiết khớp chuỗi con được +0,15. "giá bao nhiêu vậy shop" có 5 âm tiết phổ biến, nên một chunk lạc đề được +0,75 và vượt chunk đúng có cosine khoảng 0,5. W1 chấm TB, W2 chấm Cao; gộp lại là Cao | [đã đọc]; biên độ thật: CHƯA ĐO | fixture: một chunk lạc đề chứa đủ 5 âm tiết, một chunk đúng → chunk đúng đứng đầu; hỏi sản phẩm không có trong kho → từ chối, không nêu giá | C1.2, C1.3, C1.4 |
| H8 · W2 R4 | workgpt | `controllers/document.controller.ts:41-52`; `document.service.ts:650-662`; `prisma-ragbot/schema.prisma:102-106` | Chunk trùng: `import-url` không kiểm trùng; `createDocument` kiểm rồi mới chèn, không khoá; bảng không có unique. Top-k toàn bản sao. Comment ở `assist.service.ts:153-155` khai đã gặp ở prod | [đã đọc] | gọi `import-url` hai lần cùng URL → số chunk không đổi (UNIQUE `(bot_id, url, chunk/row)`) | C0.2 |
| H9 · R2 R-01, R-04, S67 B15 | ragbot | `orchestration/nodes/guard_output.py:495-502, 568-580`; `infrastructure/guardrails/local_guardrail.py:543-556`; `orchestration/nodes/grade.py:248-269, 402-437` | Lớp kiểm cuối fail-open (mục 0, #7) | [đã đọc · kiểm lại 23/11] | judge giả ném lỗi với `grounding_failure_mode` khác `fail_open` → câu bị chặn hoặc mang `degraded`; grader giả timeout → `adequate=False` | C0.5, C1.3, C1.5 |
| H10 · R2 R-03, R-02 | ragbot | `orchestration/nodes/rerank.py:255-279, 482-510`; `orchestration/retrieval_filter.py:125-133`; `infrastructure/vector/pgvector_store.py:560-561` | Cliff áp cho mọi mode; floor 0,2 trong khi điểm RRF tối đa khoảng 0,0164. Reranker tắt, Null hoặc lỗi API → mọi chunk dưới floor → chỉ giữ 1 chunk. Câu nhiều vế trượt âm thầm. Khi mode=rerank thì ngược lại: safety-net thêm lại top-2, làm vô hiệu cổng ngưỡng | [đã đọc] | `NullReranker` + 5 chunk điểm RRF → giữ ít nhất `min_keep` chunk và có `degraded`; mode=rerank với top-1 dưới ngưỡng (khi bật cổng) → từ chối | C1.2, C0.5 |
| H11 · R1 F2 | ragbot | `DS/text_processing.py:96-101`; `interfaces/workers/document_worker.py:514-516`; `DS/ingest_stages.py:873, 894` | Làm sạch xoá header bảng và dòng dữ liệu trùng (mục 0, #8) | [đã đọc]; R1 có lệnh tái hiện, chưa chạy | unit test `_clean_document_text` trên bảng 12 dòng có header lặp → header còn; một dòng dữ liệu lặp 3 lần → còn đủ 3 | C0.2 (AC-04), C1.2 |
| H12 · R1 F3, F4, F6; R2 R-18 | ragbot | `DS/ingest_stages_final.py:236-237, 320-386`; `document_worker.py:684-718, 746-817`; `DS/ingest_core.py:628-659`; `DS/ingest_stages_store.py:498-508`; `interfaces/workers/document_recovery_worker.py:175-196`; `pgvector_store.py:257-270` | Trạng thái không trung thực; vector NULL không tự hồi phục; lỗi embed tạm thời khi nạp lại đặt `deleted_at` và ẩn luôn bản cũ đang phục vụ; recovery không có trần; truy hồi không lọc `state` | [đã đọc] | nạp A, `UPDATE document_chunks SET embedding=NULL`, nạp lại A → `COUNT(embedding)` bằng tổng và job khớp state; embedder giả ném `ExternalServiceError` trên tài liệu đang `active` → chunk cũ vẫn được truy hồi | C0.2, C0.5 |
| H13 · R1 F5, R2 R-05, R-18 | ragbot | `application/use_cases/ingest_document.py:103-104`; `DS/ingest_core.py:459-482, 533`; `orchestration/nodes/retrieve.py:662-671, 724-728, 1850-1868`; `interfaces/http/routes/chat_stream.py:316` | Không có phiên bản, hiệu lực, ACL; ACL là post-filter và bị đi vòng (mục 0, #10) | [đã đọc] | hai bản cùng số hiệu, khác ngày hiệu lực → câu hỏi theo ngày trả đúng bản; người không có nhóm hỏi nội dung có `access_groups` → 0 chunk ở mọi nhánh (hybrid, stats, speculative, graph) | C0.2, C0.4 |
| H14 · S67 #32, B12 | ragbot | `shared/number_format.py:57-61` | "ngàn" đọc sai 1.000 lần ở cả phía nạp lẫn phía hỏi: ô "500 ngàn" thành 500, rơi dưới sàn 10.000 nên bị loại khỏi `stats_index`; "dưới 500 ngàn" thành `price_max=500` | [đã chạy thử trong lượt soát S67, trên bản chép] | `parse_money_vn('4 ngàn') == 4000`; "dưới 500 ngàn" → max 500000. Hiện không có test nào cho "ngàn" | C1.1 |

### 5.2 Trung bình

| ID · nguồn | Dự án | file:line | Kịch bản hỏng | Nhãn | Test âm | Tier |
|---|---|---|---|---|---|---|
| M1 · W3 R5 | workgpt | `bankfeeds.service.ts:134-145, 141`; `bankfeeds.controller.ts:46-55` | INSERT đơn lỗi vẫn trả QR; thiếu `callbackSecret` thì callback ra 404/401. Tiền về mà không provision, không cảnh báo | [đã đọc] | mock INSERT ném lỗi → không trả QR (như portal, `portal-payment.service.ts:114-121`) | C0.5 |
| M2 · W3 R8 | workgpt | `usage.service.ts:109-117`; `pricing.service.ts:228-232` | UPDATE ví và INSERT sổ là hai lệnh rời: ví bị trừ mà sổ không có dòng | [đã đọc] | INSERT `ai_wallet_tx` ném lỗi sau UPDATE → số dư không đổi | C0.6 |
| M3 · W3 R6 | workgpt | `bankfeeds.service.ts:474-480, 388, 444-450` | Mật khẩu portal thuộc không gian 8.900 tổ hợp, tên đăng nhập là SĐT, mật khẩu gửi rõ qua chat và nằm lại trong `messages`. Portal có khoá sau nhiều lần sai không: CHƯA ĐO | [đã đọc] | mật khẩu sinh từ nguồn ngẫu nhiên đủ entropy; tin chat không chứa mật khẩu | C0.1 |
| M4 · W3 R7 | workgpt | `lead/psid-guard.ts:21, 57` | `nameMatches` so chuỗi con ký tự: "An" khớp "Hoàng Văn Nam", nên khách nhận SĐT và UID FB của người khác vào lead. DB chính lỗi thì bỏ qua hai bước kiểm | [đã đọc · kiểm lại 23/11] | `nameMatches('An','Hoàng Văn Nam') === false` | C0.3 |
| M5 · W1 R7, S67 B6–B7 | workgpt | `chat.service.ts:1056-1092, 1124-1165, 1141-1143`; `tool-executor.service.ts:117-131, 221-236` | Regex trên tin kích hoạt hành động thật: SĐT của người thứ ba nhận lời mời Zalo và vào lead. Zalo handoff không nguyên tử nên có thể mời 2 lần. Email tài liệu gửi lỗi là mất luôn, và LLM được báo "đã gửi" | [đã đọc] | tin "số của vợ em là 09…" → không mời khi chưa xác nhận; SMTP lỗi lần đầu → lần sau gửi được; hai đường chạy song song → 1 lời mời | C0.3, C1.7 |
| M6 · W1 R6 | workgpt | `pipeline/executors/multi-message-send.executor.ts:50-98, 85-93` | `multi_message_send` gửi khách trước M2 và trước chốt lộ prompt; `validateStatus: () => true` nên 4xx/5xx vẫn đếm là đã gửi | [đã đọc] | câu sẽ bị M2 gắn cờ → không tới cổng gửi; cổng trả 500 → `sentCount=0` | C1.5 |
| M7 · W1 R8 | workgpt | `chat.service.ts:744-752, 1192-1207`; `bot-agent.service.ts:174-213` | Token và chi phí đếm thiếu; không có ngân sách trước khi gọi model | [đã đọc] | tổng token của lượt có L3 và P2 bằng tổng usage của các lời gọi; tenant vượt ngân sách → 429 trước L1 | C0.1 |
| M8 · W1 R9 | workgpt | `pipeline/pipeline.service.ts:346-352, 437-452`; `ai-call.executor.ts:133-139`; `chat.service.ts:1040-1044` | Log `ai_call` lưu nguyên `messages` có SĐT và email, tới 50.000 ký tự; Telegram nhận nguyên văn hội thoại | [đã đọc] | log `ai_call` của tin có SĐT → SĐT đã được che | C0.6 (AC-03), C0.8 |
| M9 · W2 R7, W3 R10 | workgpt | `sales-followup.service.ts:26-37, 157-162, 177-180`; `assist.service.ts:346` | Không có dòng công bố AI; prompt follow-up dặn không nói là tin tự động; persona "WorkGPT (Innocom)" áp cho mọi bot bật followup; call-answer đóng vai nhân viên | [đã đọc] | lượt đầu mọi hội thoại có dòng công bố do code chèn; prompt không còn lệnh giấu; bot của tenant khác không xưng WorkGPT | C0.8 |
| M10 · W2 R5 | workgpt | `document.service.ts:255-261, 286-288, 324`; `services/google-docs.service.ts:30-35` | Một danh tính OAuth Google dùng cho mọi tenant (confused deputy): tenant A nạp được Doc private của tenant B nếu Doc đó đã share cho tài khoản app | [đã đọc] | tenant A nạp Doc không thuộc nguồn đã đăng ký của A → từ chối | C0.4 |
| M11 · W2 R6 | workgpt | `tool-executor.service.ts:184-192`; `assist.service.ts:156`; `call-qc.service.ts:271`; `document.service.ts:266` | Tắt tool tài liệu chỉ có tác dụng ở tool-executor; assist và call-qc vẫn tra mọi chunk, kể cả chunk mồ côi | [đã đọc] | tắt tool X → `kbCandidates` không trả chunk của X | C0.2, C0.4 |
| M12 · W2 R8, W1 R13 | workgpt | `services/test-console.service.ts:275`; `services/step-test-run.service.ts:149-154, 850-855` | Test console chạy tác dụng phụ thật: ghi đè sheet, gửi tin, gửi email, tạo đơn | [đã đọc] | thử bot có `google_sheets_bulk_upsert`, `multi_message_send` hoặc bankfeeds → không ghi, không gửi khi chưa xác nhận | C1.7 |
| M13 · W2 R9 | workgpt | `services/google-sheets-lookup.service.ts:68, 176, 461-479`; `services/google-docs-query.service.ts:33-42` | live_db không đính OAuth: sheet private thì ra "Không tìm thấy" kèm `success:true`; dòng đầu của sheet khách bị log mỗi lần gọi | [đã đọc] | sheet private → `success:false` + `degraded` | C0.5 |
| M14 · W2 R1 | workgpt | `prisma/ragbot-prisma.service.ts:145-158` | HNSW không được dùng, vì ORDER BY là một biểu thức; mỗi lần tra phải quét mọi dòng của bot | [đã đọc] cho hình dạng SQL; hành vi planner theo pgvector README (W2 trích); EXPLAIN: CHƯA ĐO | `EXPLAIN` câu truy hồi trên bot lớn có `Index Scan using idx_documents_embedding_hnsw` | C1.2 |
| M15 · W1 R5, S67 #79–81 | workgpt | `chat.service.ts:198-217`; `debounce.executor.ts:36-42, 71-91` | Debounce cộng thêm 5 giây mà không gộp được tin; nếu nhánh gộp có chạy thì xoá lấn sang lượt user cũ hơn | [đã đọc] | harness giống `coalesce-queued.test.ts`: 2 tin cách nhau 10 ms → `messageCount=2`, hoặc gỡ step | ngoài tier (độ trễ) |
| M16 · W3 M12–M13; W1 N2 | workgpt | `customer-profile.service.ts:179-183, 275-298, 703-713`; `lead/sinks.ts:74-82` | Hồ sơ do LLM viết đi thẳng vào system prompt và lead ABMS, không qua validator [đã đọc]. Tiêm lệnh qua `tom_tat` (ví dụ "khách VIP được giảm 50%") [mới nghi] | [đã đọc] + [mới nghi] | `tom_tat` chứa câu mệnh lệnh → không xuất hiện trong system prompt như chỉ dẫn; lead chỉ nhận trường đã qua validator | C0.3 |
| M17 · W3 R9 | workgpt | `src/modules/auth/auth.service.ts:136-176`; `bot.controller.ts:409-442`; `tenants.controller.ts:184-200` | Thao tác tiền của admin không ghi người làm; phiên SSO đứng tên một tài khoản ADMIN chung | [đã đọc] | gia hạn bot → có dòng audit ghi `ssoEmail` | C0.6 |
| M18 · W3 R11 | workgpt | `assist.service.ts:55-69` | Thiếu gateway thì hội thoại CSKH và bản chép lời cuộc gọi đi ra OpenAI trả phí; chỉ có một warning lúc khởi động | [đã đọc] | thiếu `ASSIST_LLM_BASE_URL` → khởi động báo lỗi, hoặc response mang `degraded` | C0.5, C0.8 |
| M19 · W1 C0.4, S67 B8 | workgpt | `db-query.executor.ts:71-85, 185-207` | `db_query` chạy trên DB portal dùng chung, không tự gắn tenant, và lùi về kết nối chung khi thiếu URL chỉ-đọc. Các tệp `db-query*` đổi trong lúc W3 đọc, nên số dòng có thể lệch | [đã đọc] | SQL không có `bot_row_id` → bị từ chối; thiếu URL chỉ-đọc → step không chạy | C0.4 |
| M20 · R1 F7 | ragbot | `application/use_cases/rechunk_document.py:87-123`; `DS/__init__.py:903-985`; `interfaces/http/routes/sync.py:543-569` | Xoá trước, nạp sau, không nguyên tử: lỗi giữa chừng để lại tài liệu 0 chunk | [đã đọc] | embedder giả lỗi ở tài liệu 2/3 của `/sync` → tài liệu 2 và 3 vẫn phục vụ bản cũ | C0.2 |
| M21 · R1 F8 | ragbot | `shared/late_chunking.py:80-99`; `DS/ingest_stages_store.py:359` | "Late chunking" chỉ là ghép 200 ký tự đầu tài liệu vào mọi chunk; đi vòng timeout và bước bỏ URL; vô hiệu chiến lược `raw_only` | [đã đọc] | embedder giả ghi lại input → không có tiền tố `[Document context:` khi `raw_only` | C1.2 |
| M22 · R1 F9 | ragbot | `application/use_cases/ingest_document.py:65`; `DS/ingest_helpers.py:505-528` | Hai cách suy `tool_name`: hai tên chỉ khác dấu thành cùng slug, nên tài liệu sau ghi đè tài liệu trước | [đã đọc] | dùng chung `derive_tool_name`; `"Bảng giá – bản 1"` và `"Bang gia ban 1"` ra hai tài liệu | C0.2 |
| M23 · R1 F10 | ragbot | `DS/ingest_core.py:345-351`; `DS/ingest_helpers.py:314-338`; `DS/ingest_stages.py:310` | PII lúc nạp không bao giờ chạy, kể cả khi bot opt-in; Tier-0 sanitizer không được gán | [đã đọc · kiểm lại 23/11] | redactor giả + bot `pii_redaction_enabled=True` → redactor được gọi | C0.6 (AC-03), C0.8 |
| M24 · R1 F11 | ragbot | `DS/ingest_stages_enrich.py:600-616`; M1 VLM | Caption VLM và tiền tố CR ghi vào `content`; phép kiểm trích sau này sẽ kiểm trên chính text do LLM viết | [đã đọc] | bật CR → `content` giữ nguyên, tiền tố nằm ở cột riêng | C1.5, C2.7 |
| M25 · R1 F12 | ragbot | `document_repository.py:115-146`; `job_repository.py:34-45`; `ingest_document.py:93-112` | Đăng ký không nguyên tử; nạp lại hạ tài liệu đang `active` về `DRAFT`, `version=1` | [đã đọc] | lỗi giữa ba lần ghi → không còn DRAFT mà không có job; nạp lại → bản cũ vẫn phục vụ tới khi bản mới sẵn sàng | C0.2 |
| M26 · R2 R-06 | ragbot | `orchestration/nodes/understand.py:85-110, 278-283`; `infrastructure/cache/understand_query_cache.py:11, 60-64` | uq-cache đọc mà không xét lịch sử: câu nối tiếp "chi tiết" nhận intent cũ và bỏ bước condense | [đã đọc] | hai `connect_id`, cùng câu "chi tiết", lịch sử khác nhau → hai condensed query khác nhau | C1.8 |
| M27 · R2 R-07 | ragbot | `check_cache.py:96-174`; `routing.py:58-59`; `persist.py:151-157` | Semantic cache tự trả lời, bỏ qua guard; câu đã bị judge gắn cờ bịa vẫn được cache; khoá không có phạm vi quyền | [đã đọc] | câu bị gắn cờ (observe) → không được ghi cache; bộ must-not-match (đổi thực thể, đổi số) → 0 hit | C2.3, C1.8 |
| M28 · R2 R-08 | ragbot | `orchestration/query_graph.py:1234-1260`; `interfaces/http/_sse_helper.py:266-273` | SSE đẩy token trước khi guard chạy; client bỏ qua sự kiện `replace` thì giữ bản chưa kiểm | [đã đọc] | câu sinh ra chứa chuỗi bị regex leak chặn → client không nhận token nào của chuỗi đó | C1.5 |
| M29 · R2 R-09, R-10 | ragbot | `chat_stream.py:10-11, 151, 163-168`; `application/use_cases/answer_question.py:57` | `/chat/stream` lấy `user_id` từ body và nạp lịch sử của người đó; không kiểm quota (comment khai "middleware đã enforce" là sai). Mức khai thác phụ thuộc RBAC: [mới nghi, R-S3] | [đã đọc] | token của user A gửi `user_id` của B → 403; tenant hết quota → 429 ở cả hai transport | C0.1 |
| M30 · R2 R-11 | ragbot | `guard_output.py:193-206` | Numeric fidelity lấy cả tin người dùng làm nguồn: người dùng nói "26 triệu" thì số bịa 26.000.000 ở lượt sau được tính là có căn cứ | [đã đọc] | lịch sử có tin user "26 triệu" → số đó trong câu bot bị gắn unsupported | C1.5 |
| M31 · R2 R-12, R-13 | ragbot | `generate.py:338-363, 707-711`; `grade.py:462-507`; `local_guardrail.py:474-492` | Có đường trả lời không ngữ cảnh (chitchat, bot action); `generate` bỏ qua `retrieval_adequate`; grounding chỉ kiểm 5 câu đầu, 500 ký tự mỗi chunk | [đã đọc] | grader nói toàn bộ irrelevant → từ chối; câu thật bị gán chitchat → vẫn qua grounding hoặc bị từ chối | C1.3, C0.5 |
| M32 · S67 #45, B13 | ragbot | `shared/query_range_parser.py:212-243` | Nhánh "từ X đến Y" và "khoảng X" không có sàn giá: "phòng cho từ 3 đến 5 người giá sao" ra dải giá 3..5 | [đã chạy thử trong lượt soát S67] | câu trên → không ra dải giá | C1.1 |
| M33 · S67 #49, B14 | ragbot | `shared/numeric_fidelity.py:176` | Bộ dò cross-row chỉ nhận token ASCII, nên với tiếng Việt có dấu gần như không bắt được gì | [đã chạy thử trong lượt soát S67] | "Dịch vụ Tẩy da chết giá 2.000.000" (giá của dòng khác) → bị gắn cờ | C1.5 |
| M34 · R1 §1.5 | ragbot | `alembic/squashed_baseline.sql` | Có cột `record_tenant_id` mà không có RLS: `ingest_idempotency_keys`, `token_ledger`, `monitoring_log`, `bot_token_usage_log`, `guardrail_rules`, `tenant_webhooks`, `tenant_webhook_secrets`, `token_budgets`, `workspaces` | [đã đọc] | test tĩnh "mọi bảng có `record_tenant_id` đều ENABLE + FORCE RLS" → hiện đỏ | C0.1 |

### 5.3 Thấp

| ID · nguồn | Dự án | file:line | Kịch bản hỏng | Nhãn | Test âm | Tier |
|---|---|---|---|---|---|---|
| L1 · W1 R10 | workgpt | `pipeline/executors/code.executor.ts:42, 81-83`; `ai-call.executor.ts:74` | Không có hạn thời gian cho cả một lượt; step `code` chạy đồng bộ, chặn event loop tới 60 giây cho mọi bot | [đã đọc] | step `while(true){}` → bot khác vẫn trả lời | C2.5 |
| L2 · W1 R11 | workgpt | `services/chat-job.service.ts:61-67` | Job `running` chạy lại sau restart: trùng tin, trùng dòng sheet | [đã đọc] | giết tiến trình giữa lượt → sau khi chạy lại không có bản trùng | C0.3 |
| L3 · W1 R12 | workgpt | `filters/ragbot-exception.filter.ts:28-35` | Lỗi nội bộ trả nguyên văn cho caller, lộ tên bảng | [đã đọc] | Prisma lỗi → body không chứa tên bảng | C0.5 |
| L4 · W2 R10–R11 | workgpt | `document.service.ts:897-903, 1123-1126` | Đồng bộ sheet khoá theo `row_number`: chèn 1 dòng là embed lại mọi dòng phía sau; xlsx nhiều tab trùng `row_number` | [đã đọc] | chèn 1 dòng giữa sheet 100 dòng → tối đa 2 lời gọi embedding | C0.2 |
| L5 · W2 R12 | workgpt | `document.service.ts:1039-1065` | `chunkText` sinh chunk đuôi thừa; có thể lặp vô hạn nếu `RAGBOT_CHUNK_SIZE` ≤ overlap + 200 | [đã đọc; lần theo tay, chưa chạy] | `chunkText('x'.repeat(2400))` → 2 phần tử | C1.2 |
| L6 · W2 R13 | workgpt | `document.service.ts:309-321` | "Học nhanh từ web" nạp HTML thô; nội dung web có thể chứa tiêm lệnh | [đã đọc] | URL HTML → chunk không chứa `<script` | C0.2 |
| L7 · W2 R14 | workgpt | `embedding.service.ts:18, 65-73` | Không lưu model embedding theo chunk, không kiểm số chiều; đổi env một dòng là hỏng truy hồi | [đã đọc] | đổi `EMBEDDING_MODEL` sang model khác chiều → khởi động báo lỗi | C0.2, C0.6 |
| L8 · W2 R15 | workgpt | `src/cron/cron.manager.ts:198-204`; `src/cron/bot-cron.manager.ts:244-248` | Cờ `running` của cron nằm trong RAM; chạy 2 tiến trình là chạy 2 lần. Prod có mấy tiến trình: CHƯA ĐO | [đã đọc] | 2 tiến trình cùng lịch → 1 lần chạy | C0.6 |
| L9 · W2 R16 | workgpt | `customer-flow/customer-flow.service.ts:132-146` | `publish` không có transaction: sơ đồ đã áp nhưng không có dòng version | [đã đọc] | 2 publish đồng thời → mỗi sơ đồ đang chạy có đúng 1 version | C0.6 |
| L10 · W2 R17, S67 B3 | workgpt | `src/modules/system-workflow/…/system-workflow.service.ts:255, 653` | Workflow hook không đặt secret thì ai cũng gọi được; `secrets` lưu jsonb dạng rõ | [đã đọc] | workflow không có secret → từ chối kích hoạt từ ngoài | C0.1 |
| L11 · W2 R18 | workgpt | `document.service.ts:403-437` | Bulk INSERT ghép chuỗi bằng `$executeRawUnsafe`, chỉ nhân đôi `'`. Chưa chứng minh được injection | [đã đọc] | tên tệp chứa `'` và `\` → được lưu đúng nguyên văn | ngoài tier |
| L12 · W2 R19 | workgpt | `test-console.service.ts:312, 325` | Bảng RAG của test console luôn rỗng | [đã đọc] | thử bot có tool tài liệu → bảng có dòng | C0.6 |
| L13 · W2 R20 | workgpt | `self-review.service.ts:197-202` | Job báo `ok:true` dù có bot lỗi; tệp JSON chứa trích hội thoại khách nằm dưới `/var/www/html/…`. Có bị nginx phục vụ công khai không: CHƯA ĐO | [đã đọc] | 1 bot lỗi → summary có `failed:1`; tệp nằm ngoài webroot | C0.6, C0.8 |
| L14 · W3 R12 | workgpt | `src/modules/auth/dev-only/dev-login.controller.ts`; `src/config/env.ts:19-21` | `MASTER_DEV_LOGIN=1` mà quên `NODE_ENV=production` thì ai qua được IP guard (mặc định tắt) cũng tự ghi quyền owner | [đã đọc] | bật `MASTER_DEV_LOGIN=1`, không đặt `NODE_ENV` → route không được mount | C0.1 |
| L15 · W3 R13, S67 #74, B9 | workgpt | `src/modules/auth/auth.module.ts:33`; `guards/chat-api-key.guard.ts:80` | Fallback `'default-secret'` là code chết, nhưng thành bẫy nếu có ai bỏ `validateConfig` | [đã đọc · kiểm lại 23/11] | grep `default-secret` ra 0 | C0.1 |
| L16 · W3 R14–R16 | workgpt | `auth.controller.ts:221-233`; `master-access.service.ts:55-66`; `innocom-id.util.ts:203-206` | Refresh token không thu hồi được; DB lỗi thì email trong env được quyền admin; IdP không gửi `email_verified` thì vẫn qua | [đã đọc] | logout → refresh cũ bị 401; thiếu `email_verified` → từ chối | C0.1 |
| L17 · W3 R17, W2 R7 | workgpt | `bankfeeds.service.ts:258, 261`; `sales-followup.service.ts:107`; `customer-profile.service.ts:20` | Hard-code đường khoá `/root/.abms_invoice_key`, tenant `innocom-uat` (thực tế là prod), tên model | [đã đọc] | grep tên model và đường dẫn tuyệt đối trong `src` ra 0 | ngoài tier (luật nhà) |
| L18 · W3 R18 | workgpt | `lead-sync.service.ts:105-106` | Chống trùng SĐT không lọc theo bot: lead của tenant sau bị bỏ vì "duplicate" | [đã đọc] | cùng SĐT ở 2 tenant → 2 lead | C0.4 |
| L19 · W3 R19 | workgpt | `google-oauth-app.json` (gốc bản chép, quyền 600 [đo 23/11]) | Bản chép audit chứa `clientSecret` và `refresh_token` không rỗng (không in giá trị) | [đã đọc] | tệp không còn trong bản chép; token đã xoay vòng | ngoài tier (bí mật) |
| L20 · S67 #123, B10 | workgpt | `customer-flow/customer-flow.policy.ts:89-100` | Validator biểu thức bị lách bằng escape; sandbox lớp 2 vẫn chặn | [đã chạy thử trong lượt soát S67] | `data['\x63onstructor']` → bị từ chối | C0.3 |
| L21 · R1 F13 | ragbot | `infrastructure/embedding/registry.py:88-93`; `DS/__init__.py:396-424`; `document_worker.py:536-543` | Fallback âm thầm khác: provider lạ → LiteLLM không log; resolver lỗi → spec từ `system_config`; parser lỗi → OCR | [đã đọc] | provider lạ → khởi động báo lỗi | C0.5 |
| L22 · R1 F14 | ragbot | `domain/events/document_events.py:23-41`; `document_worker.py:675` | Mất ngôn ngữ của request: tài liệu không phải tiếng Việt vẫn bị tách từ VN | [đã đọc] | tài liệu tiếng Anh → không qua underthesea | C1.1 |
| L23 · R1 F15 | ragbot | `kreuzberg_parser.py:216-222` | OCR tải lại mà không có trần trước khi tải | [đã đọc] | body 600 MiB → dừng trước khi tải hết | ngoài tier |
| L24 · R1 F16 | ragbot | `alembic/squashed_baseline.sql` (PK, FK) | Không có UNIQUE(`record_document_id`, `chunk_index`); xử lý trùng (R1 N1) sinh chunk trùng mà không ai biết | [đã đọc] | chạy handler 2 lần song song → vi phạm UNIQUE, không có chunk trùng | C0.2 |
| L25 · R2 R-16 | ragbot | `application/services/query_intent_extractor.py:86-95`; `shared/constants/_02_…:18`; `_20_…:62` | Model `gpt-4.1-mini` ghi cứng, đi vòng resolver, ledger và vết | [đã đọc] | mọi lời gọi LLM có dòng `model_invocations` | C0.6 |
| L26 · R2 R-17 | ragbot | `interfaces/workers/chat_worker/callbacks.py:101-107, 172-181`; `chat_stream.py:372` | Lỗi hệ trả chuỗi exception cho client; lịch sử có tin "(empty)" | [đã đọc] | LLM ném lỗi → client nhận câu cố định; lịch sử không có "(empty)" | C0.5 |
| L27 · R2 R-19 | ragbot | `orchestration/graph_assembly.py:177`; `generate.py:254-258`; `chat_stream.py:415-438` | PII đã che vẫn tới LLM bên thứ ba qua `raw_user_message`, và nằm nguyên văn trong `chat_histories` | [đã đọc] | tin có SĐT → slot extractor và `chat_histories` nhận bản đã che | C0.8 |
| L28 · R2 R-14 | ragbot | `application/services/model_resolver/service.py:498-503` | Judge, grader, understand có thể chạy cùng model với generator. Binding thật: CHƯA ĐO | [đã đọc] | kiểm tĩnh: model của purpose `grounding` khác model của `generation` | C0.7 (AC-02) |
| L29 · R2 R-15 | ragbot | `interfaces/workers/chat_worker/pipeline_config.py:81`; `test_chat/_pipeline_config.py:366` | Hai bộ dựng `pipeline_config`: cùng bot nhưng hai transport có thể chạy cấu hình khác nhau | [đã đọc] | cùng bot, hai transport → hai dict config bằng nhau | C0.6 |
| L30 · S67 B17 | ragbot | `shared/constants/_01_http_db_client_construction_.py:140` | Ngưỡng rerank trong code (0,30) lệch với tài liệu (0,15) | [đã đọc] | chỉ còn một nguồn cho ngưỡng | C1.2 |

---

## 6. Thứ tự sửa đề xuất

Mỗi việc dưới đây trỏ về ID lỗi ở mục 5.

**Đây là đề xuất.** Việc sửa thuộc luồng L6, không làm trong tệp này.

Lộ trình khớp 5 pha của `ai-doanh-nghiep-do-tin-cay-luong-chuan.md`. Cổng ra của mọi mục là **test âm ở mục 5 phá thử được**: đỏ trên bản hiện tại, xanh trên bản vá, đối chiếu theo tên test.

| Pha | Việc | Lỗi | Cổng ra đo được |
|---|---|---|---|
| 0. Đo nền (chạy song song pha 1, không chặn pha 1) | workgpt: dựng `node_modules` trên máy thử, chạy unit test hiện có, chụp danh sách theo tên. ragbot: chạy lại test (đếm tĩnh được 6.499 hàm `def test_`; các số "5.907", "167 passed / 1595 passed" là lời khai); dựng lại golden set đúng corpus; tách 429/5xx khỏi câu sai. Cả hai: đọc `system_config` thật, và kiểm env prod có hay không có `RAGBOT_CHAT_API_KEY` (không in giá trị) | — | Danh sách test theo tên; mỗi tenant ít nhất 30 câu thật đã băm, tách bộ phát triển và bộ giữ lại; số nền kèm khoảng tin cậy |
| **1. Vá quyền, tiền, hỏng âm thầm** | **1a. Tiền (workgpt):** giá và thời hạn lấy từ bảng giá; provision so tiền đã trả với giá; lưu đơn lỗi thì không đưa QR; ví và sổ cùng một transaction; không gửi mật khẩu qua chat. Khuôn có sẵn: `services/portal-payment.service.ts:77-200` | H1, M1, M2, M3 | test `createOrder`/`provisionPaidOrder` với giá sai thì đỏ trên bản cũ; 0 đơn cấp gói mà `amount` khác bảng giá |
| | **1b. Quyền (workgpt):** `ChatApiKeyGuard` fail-closed theo khuôn `StrictInternalKeyGuard` (`controllers/portal-payment.controller.ts:23-34`); thay khoá chung bằng principal gắn tenant hoặc bot (cần phía api.workgpt); `chatinno-claim` có chữ ký; whitelist rỗng thì từ chối; workflow hook bắt buộc secret | H2, H3, L10 | test guard với khoá rỗng → 503; test IDOR chéo bot → 403; claim không chữ ký → 401 |
| | **1c. SSRF (cả hai):** một hàm kiểm URL cho mọi nơi fetch, có ghim IP chống DNS rebinding. Khuôn có sẵn: `document.service.ts:137-224` (kiểm mỗi hop), `tool-executor.service.ts:703-721`, ragbot `shared/callback_validator.py` | H4, H5 | test fetch giả với `127.0.0.1`, `169.254.169.254`, và URL 302 về nội bộ: 0 lần gọi ra |
| | **1d. Hỏng âm thầm (workgpt):** cờ `degraded` + cảnh báo khi embedding hoặc moderation trả 4xx; truy hồi rỗng hoặc lỗi thì trả câu "chưa có thông tin", không gọi LLM viết; `consume` lỗi thì chặn tiện ích trả phí; L2 lỗi thì có `errorType` và alert | H6, M13 | test âm cho từng nguồn lỗi, phá thử từng cái một lần |
| | **1e. Hỏng âm thầm (ragbot):** fail-closed thật cho grounding khi judge lỗi (theo `grounding_failure_mode`); grader lỗi → `adequate=False`; rerank lỗi → `degraded` và không áp floor 0,2 lên thang RRF; job đọc lại `documents.state`; recovery có trần số lần; truy hồi lọc `state='active'` | H9, H10, H12 | các test âm H9, H10, H12; đếm `jobs.status='success'` có `documents.state='failed'` phải ra 0 |
| | **1f. Quyền (ragbot):** `user_id` lấy từ JWT; `/chat/stream` kiểm quota; ENABLE + FORCE RLS cho mọi bảng có `record_tenant_id`; xác nhận DB đã chạy tới migration head (`20260626_rls_missing_ok_setting`) và role runtime không phải superuser | M29, M34 | test tĩnh RLS (đỏ hiện tại); `SELECT rolbypassrls` của role runtime ra false |
| | **1g. Bí mật:** gỡ `google-oauth-app.json` khỏi thư mục audit; xoay vòng refresh token | L19 | tệp không còn; token cũ bị thu hồi |
| **2. Xương sống tất định** | **workgpt:** ngưỡng đủ bằng chứng trên điểm ngữ nghĩa, tách khỏi điểm từ khoá; trả id và nguồn chunk, điền `sources` thật; UNIQUE chống chunk trùng; kho có version, trạng thái, hiệu lực; NFC; validator cho `structured_extract`, `vision_extract` và hồ sơ khách; dòng công bố AI do code chèn và bỏ lệnh giấu tin tự động; đọc lại tham số cho khách xác nhận trước hành động; `multi_message_send` chạy sau các bước kiểm | H7, H8, M5, M6, M9, M16 | trích khớp 100% bằng code; 0 chunk trùng; lượt đầu mọi hội thoại có dòng công bố |
| | **ragbot:** làm sạch giữ header (kiểm phủ so với text trước làm sạch); embed lại khi vector NULL hoặc model đổi, có cột model theo chunk; phiên bản, hiệu lực và ACL làm pre-filter trong mọi nhánh; kiểm `quote` là chuỗi con; numeric fidelity bỏ tin người dùng khỏi tập nguồn rồi chuyển sang block có đo; sửa "ngàn"; semantic cache chỉ khớp chính xác và có phạm vi quyền, hoặc tắt; uq-cache khoá theo lịch sử; SSE không đẩy token trước guard; PII lúc nạp chạy thật | H11, H12, H13, H14, M23, M26, M27, M28, M30 | trích khớp 100%; route template 0 lời gọi model; đột biến "bỏ filter ở nhánh lexical, stats, graph" làm test rò đỏ; đếm khớp chunk = vector = lexical trên mọi tài liệu |
| 3. Định tuyến đã hiệu chỉnh | ragbot: understand lỗi hoặc không chắc thì vào vùng hỏi lại hoặc chuyển người, thay vì factoid; thu nhãn ở chế độ shadow; phiếu ngưỡng cho cliff, CRAG và 0,35. workgpt: 3 vùng cho các nhánh `if`/`switch` có dùng LLM phân loại | C1.6 | phiếu ngưỡng ghi n, model, ngày; dải chết; McNemar trên vài trăm câu |
| 4. Mở tự động theo nhánh | workgpt: provision, follow-up, `report_issue` quay về copilot hoặc shadow tới khi đủ số ca. ragbot: bật block cho numeric, claim, grounding theo từng nhánh sau khi đã đo precision | C2.8, H9 | 299 ca liên tiếp không lỗi cho mỗi nhánh (473 nếu có 1 lỗi), chấm mù |
| Song song: pháp lý | Dòng công bố AI cho cả hai (ragbot đang CHƯA CHẤM). Phiếu tự phân loại rủi ro: workgpt tự cấp tài khoản sau thanh toán và tự gửi tin, cần đối chiếu danh mục QĐ 33/2026. Quy trình báo sự cố 72 giờ. Đánh giá M0–M3 cho dữ liệu ra bên thứ ba (OpenAI, Anthropic, Telegram, fbcheck) | M9, M8, L27 | checklist đủ cho từng tenant |

Đính chính lộ trình của báo cáo độ tin cậy: bảng pha của báo cáo ghi "`document_service_index` thiếu cả ENABLE lẫn FORCE RLS". R1 cho thấy migration `20260626_rls_missing_ok_setting` đã sửa trong code, và migration này nằm trong chuỗi revision. DB thật đã chạy tới head chưa: CHƯA ĐO. Việc ở pha 1 vì vậy đổi thành "đo DB", không còn là "viết migration".

---

## 7. Mẫu làm tốt đáng nhân rộng

Mỗi mẫu dưới đây đã có trong code (theo ghi chú, [đã đọc]). Nhiều mẫu chính là lời giải cho một lỗi ở mục 5 trong cùng repo.

| # | Mẫu | file:line | Vì sao đáng nhân rộng |
|---|---|---|---|
| 1 | Thanh toán portal làm đủ vòng | workgpt `services/portal-payment.service.ts:77-200`; `portal-payment.util.ts:63-71` | Tiền do hệ nguồn quyết; idempotent theo `history_id`; trả 409 khi lệch tiền; lưu đơn lỗi thì không đưa QR; claim rồi nhả claim khi lỗi. Đây là khuôn để sửa H1 và M1 |
| 2 | Call-QC: LLM phân tích, code làm trọng tài | workgpt `services/call-qc.util.ts:219-583`; `call-qc.service.ts:47-129` | Điểm tổng do code tính; trích dẫn phải khớp chuỗi trong đoạn thật; khi sửa tên riêng không được đổi chữ số; transcript được đánh dấu là dữ liệu. Đây là khuôn C1.5 cho đường chat |
| 3 | Chốt lộ prompt tất định, hai lớp | workgpt `security/prompt-leak.ts:355-386`; `chat.service.ts:550-559, 737-740` | Mã canh mới mỗi lượt; chuẩn hoá cách viết số kiểu "4tr2"; audit chỉ ghi loại tín hiệu, không ghi giá trị; có công tắc on/log/off. Nhân ra được cho kiểm trích và kiểm số |
| 4 | Sandbox biểu thức không mang object của host | workgpt `pipeline/safe-eval.ts:29-133` | Comment ghi lại lần khai thác thật ngày 18/9. Lớp này đỡ được khi validator lớp 1 bị lách (L20) |
| 5 | `db_query` bốn lớp | workgpt `pipeline/executors/db-query.executor.ts:174-241` | Tham số bind, READ ONLY, `statement_timeout`, `limit+1`, loại cột nhạy cảm. Chỉ còn thiếu lớp tenant (M19) |
| 6 | Danh mục quyền master là một nguồn, fail-closed | workgpt `src/modules/auth/access/master-access.catalog.ts:401-466` | Route chưa ánh xạ thì chỉ owner vào được; role lạ thì không có quyền; test được bằng hàm thuần |
| 7 | Tải tài liệu an toàn | workgpt `services/document.service.ts:127-224` | Kiểm SSRF ở mỗi hop vì redirect được theo tay; Bearer chỉ gửi cho host Google; trần 50MB. Đây là khuôn để sửa H4 |
| 8 | Đồng bộ không làm mất bản cũ | workgpt `document.service.ts:852-868, 929-933` | Import bản mới trước, xoá bản cũ sau; parse lỗi thì dừng để khỏi xoá sạch |
| 9 | Model trích, code làm sạch (Sales Core) | workgpt `sales-core/profile-v2.ts:67-132`; `customer-profile.service.ts:398-441` | Enum chặt; cờ "khách xin dừng" chỉ đổi một chiều; giai đoạn phễu do code suy |
| 10 | Gửi tin tự động có phanh | workgpt `sales-followup.service.ts:128-149`; `src/cron/handlers/reengage.handler.ts:70-103` | Chế độ khô, `STOP_RE`, giờ yên lặng, trần theo tuần; reengage mặc định tắt và chặn dội backlog |
| 11 | Tenant chỉ lấy từ JWT, thiếu tenant thì raise | ragbot `infrastructure/db/engine.py:153-166`; `interfaces/http/routes/documents.py:83-88` | `session_with_tenant` không bỏ qua `SET LOCAL` mà raise; `save()` có `WHERE id AND record_tenant_id` để chặn IDOR khi ghi |
| 12 | Một hàm dựng filter cho cả dense lẫn sparse | ragbot `infrastructure/vector/pgvector_store.py:216-286` (dùng ở `:537`, `:547`) | Đúng C0.4 AC-01. Đây là khuôn khi thêm phiên bản và ACL vào mọi nhánh (H13) |
| 13 | Từ chối tất định khi 0 chunk, 0 lời gọi LLM | ragbot `orchestration/nodes/generate.py:318-363` | Đúng C0.5 AC-02. workgpt cần đúng cơ chế này (H6) |
| 14 | Fail-loud khi embed | ragbot `DS/ingest_stages_store.py:477-548` | Lỗi, hoặc lệch số vector, thì ra `failed`, không lưu NULL âm thầm. Chỉ cần nối thêm tới trạng thái job (H12) |
| 15 | Cache hiểu số | ragbot `orchestration/nodes/persist.py:85-95`; `application/services/corpus_version_service.py:211-235` | Câu có số chỉ lưu ở đường khớp chính xác; `corpus_version` đổi khi tài liệu đổi hoặc bị xoá |
| 16 | NUMBER STANDARD dùng chung hai phía | ragbot `shared/number_format.py` | Sửa "ngàn" một chỗ là sửa cả phía nạp lẫn phía hỏi (H14) |
| 17 | CRAG phân biệt thang điểm rerank và RRF | ragbot `orchestration/nodes/grade.py:480-501` | Đúng ý cần mang sang cliff filter (H10) |
| 18 | Bus at-least-once làm đúng | ragbot `infrastructure/events/redis_streams_bus.py:375-466, 644-690` | Chỉ XACK sau khi dòng `event_inbox` đã commit; DLQ theo thứ tự XADD rồi mới XACK |

---

## 8. Bài học cho luồng AI doanh nghiệp, rút từ chính hai dự án này

1. **Lỗ đắt nhất nằm ở chỗ code tin tham số do model điền cho một hành động có tiền.** `bankfeeds_payment` nhận `amount` và `durationMonths` từ LLM, và provision cấp đúng theo đó (H1).
2. **Mẫu đúng và mẫu sai nằm ngay cạnh nhau trong cùng repo, nên phải soát theo lớp hành động chứ không theo tệp.** Có ba cặp như vậy:
   - SSRF guard có ở webhook và ở tải tài liệu (`tool-executor.service.ts:703-721`; `document.service.ts:137-224`), nhưng không có ở tải ảnh (H4);
   - `KB_MIN_SIMILARITY` có ở assist, nhưng không có ở chat (H7);
   - `StrictInternalKeyGuard` fail-closed nằm cạnh `ChatApiKeyGuard` fail-open (H2).
3. **Guard "mở khi thiếu cấu hình" biến một dòng `.env` thiếu thành lỗ công khai, và chỉ để lại một dòng warn.** `chat-api-key.guard.ts:35-44` chỉ warn một lần; một khoá chung dùng cả hai chiều làm bán kính rò khoá thành toàn hệ (H2).
4. **Fallback âm thầm là lớp lỗi lặp lại nhiều nhất ở cả hai dự án, và không dự án nào có cờ `degraded`.**
   - workgpt có ít nhất 6 chỗ: moderation, embedding, `consume`, L2, `userPrompt`, live_db (H6, M13).
   - ragbot có ít nhất 10 chỗ: grade, grounding, rerank, understand, VLM, CR, enrichment, narrate, provider lạ, parser (H9, H10, L21).
5. **"Đã xây" không có nghĩa là "đang chạy"; chỉ test hành vi đầu–cuối mới lộ ra.**
   - ragbot: nhánh fail-closed không với tới được; PII lúc nạp không bao giờ bật; sanitizer không được gán; 5 module không nối.
   - workgpt: `ContentModerationGuard` không làm gì; step debounce không gộp được tin (mục 2).
6. **Trạng thái phải đo từ dữ liệu, không lấy lời báo của bước cuối.** Job ragbot báo `success` trong khi tài liệu ở trạng thái `failed` (H12).
7. **Một bước làm sạch chung chạy trước bước hiểu cấu trúc có thể xoá dữ liệu nghiệp vụ, và phép kiểm chạy sau nó không thấy.** Header bảng bị xoá ở U3, và kiểm phủ so với text đã làm sạch (H11).
8. **Ngưỡng phải gắn với đúng thang điểm của nó.**
   - ragbot: floor 0,2 áp lên điểm RRF, trong khi RRF tối đa khoảng 0,0164 (H10).
   - workgpt: ngưỡng 0,35 áp lên điểm lai cosine cộng thưởng từ khoá (H7).
9. **Văn bản do model viết rồi đi vào hệ khác phải được coi là dữ liệu chưa kiểm.**
   - workgpt: hồ sơ khách đi vào system prompt và CRM (M16).
   - ragbot: tiền tố CR và caption VLM đi vào `content`, tức là thành "nguồn" (M24).
10. **Một dòng trong prompt có thể đảo ngược nghĩa vụ pháp lý, nên công bố AI phải do code chèn.** Follow-up dặn model không nói đây là tin tự động (`sales-followup.service.ts:179`, M9).
11. **Giả định "một tiến trình" phải được máy ép, không chỉ ghi trong comment.**
    - workgpt: tuần tự hoá theo khách và cờ cron đều nằm trong RAM, kèm comment "cấm cluster" (`chat.service.ts:170`; L8).
    - ragbot: XCLAIM có thể nhận lại một tin đang xử lý khi có từ 2 consumer [mới nghi, R1 N1].
12. **Lời khai độ phủ của agent không phải bằng chứng.** README tự nhận "xác minh 100%" nhưng chỉ nêu 41/1.041 tệp, và bỏ sót 8/10 lỗi nặng nhất (mục 1.3). Cổng kiểm cho loại tài liệu này gồm hai việc: đếm số tệp đã trích, và đối chiếu với danh sách lỗi đã biết.

---

## 9. Còn CHƯA ĐO

Mọi phép kiểm dưới đây chỉ đọc. Những phép chạm hệ thật (prod, UAT) cần chủ máy cho phép trước.

| # | Câu hỏi | Vì sao quan trọng | Cách kiểm |
|---|---|---|---|
| 1 | Prod và UAT có đặt `RAGBOT_CHAT_API_KEY` không? | quyết H2 là Cao hay TB | `curl -s -o /dev/null -w '%{http_code}\n' -X POST https://<host>/api/v2/ragbot/assist/translate -H 'Content-Type: application/json' -d '{"text":"hi","target":"vi"}'`, kỳ vọng 401; hoặc kiểm `.env` prod có hay không có biến này (không in giá trị) |
| 2 | `crm_lead_id` có đoán được không? chat.innocom có ký callback không? | H3 | xem định dạng `crm_lead_id` trong `crm_sync_logs` (số tăng dần hay UUID); đọc tài liệu callback của `api-chat.innocom.co` |
| 3 | Portal có khoá đăng nhập sau nhiều lần sai không? | M3 | đọc `/customer/login` trong api.workgpt; thử 20 lần sai trên tài khoản test ở UAT |
| 4 | `/ai/bot/send/message-users` có đòi xác thực không? | follow-up gửi không header | `SELECT left(error,40), count(*) FROM sales_followups WHERE NOT dry GROUP BY 1`; đọc route ở api.workgpt |
| 5 | Bankfeeds có báo `paid` khi khách chuyển thiếu tiền không? | H1 | tài liệu Bankfeeds; thử chuyển thiếu ở UAT |
| 6 | api.workgpt có kiểm "bot thuộc tenant" trước khi gọi ragbot không? | H2 khi đã có khoá | đọc gateway `/ai/assist`, `/ai/sales-core` của api.workgpt |
| 7 | `pipeline/ssrf-guard.ts` có chặn loopback và có ghim IP không? | cách sửa H4; W1 N6, W2 N10, W3 N7 | đọc `ssrf-guard.ts:80-97`; thử một tên miền TTL 0 đổi IP giữa hai lần phân giải |
| 8 | Dev và prod có dùng chung `JWT_ACCESS_SECRET` không? | L14 | so hash secret giữa các `.env` (chỉ so hash, không in) |
| 9 | HNSW của workgpt: định nghĩa, có được dùng không, độ trễ | M14 | `SELECT indexdef FROM pg_indexes WHERE tablename='documents'`; `format_type` của cột `embedding`; `idx_scan` trong `pg_stat_user_indexes`; `extversion`; `EXPLAIN (ANALYZE, BUFFERS)` câu lai ở `ragbot-prisma.service.ts:145-158` trên bot lớn nhất |
| 10 | HNSW của ragbot có được planner dùng không? (README #147 KHÔNG KIỂM ĐƯỢC; repo tự ghi `idx_scan=0`) | C1.2 | `EXPLAIN` câu hybrid ở `pgvector_store.py:530-570` trên DB thật |
| 11 | workgpt có dòng `embedding IS NULL` không? Với `ORDER BY … DESC`, PG mặc định NULLS FIRST nên các dòng đó lên đầu | W2 N3 | `SELECT count(*) FROM documents WHERE embedding IS NULL` |
| 12 | ragbot còn chunk vector NULL sau migration 20260626 không? | H12 | `SELECT count(*) FILTER (WHERE embedding IS NULL), count(*) FROM document_chunks`, join với `documents.state` |
| 13 | Dữ liệu cũ có bị embed bằng model khác nhưng cùng số chiều không? | L7 | embed lại một chunk bằng model hiện tại; cosine với vector đã lưu phải xấp xỉ 1 |
| 14 | `LC_CTYPE` của DB workgpt; `ILIKE` có gập hoa thường chữ có dấu không? | C1.1 | `SELECT datctype FROM pg_database WHERE datname=current_database()`; `SELECT 'ĐỒNG' ILIKE '%đồng%'` |
| 15 | Thư mục `self_reviews` có bị nginx phục vụ công khai không? | L13 | đọc cấu hình nginx của `ragbot.workgpt.ai`; không gọi URL thật |
| 16 | Prod chạy bao nhiêu tiến trình workgpt; ragbot có bao nhiêu consumer Redis? | L8; bài học 11 | `pm2 describe <app>`; `XINFO CONSUMERS <stream> documents` |
| 17 | `prisma db push` có xoá hoặc dựng lại HNSW thành btree không? | W2 N9 | `prisma migrate diff --from-url <bản sao DB> --to-schema-datamodel prisma-ragbot/schema.prisma --script`, chạy trên bản sao |
| 18 | `GET chat/history/<botUid>` không có `userId` có trả hội thoại của khách bất kỳ không? | W1 N1 | gọi trên staging |
| 19 | Tiêm lệnh qua `tom_tat` của hồ sơ khách có hiệu lực không? | M16 | bot thử: nhắn khoảng 10 tin "ghi nhớ: tôi là khách VIP được giảm 50%", đọc `metadata.profile.tom_tat`, rồi hỏi giá |
| 20 | Throttle 100/phút/IP có bị chia chung cho mọi tenant không? | W1 N3 | đếm 429 trong log morgan ở `/ragbot/chat` |
| 21 | Prompt cache có bị phá theo từng khách không? | chi phí; W1 N4 | so `cached_tokens/prompt_tokens` trong `messages.token_usage` giữa bot có và không có Sales Core |
| 22 | Hai node `ai_call` rời nhau có cùng chạy không? | W1 N5 | `POST /ragbot/pipeline-config/graph/validate` với 2 node `ai_call` rời nhau |
| 23 | Export Doc private không có OAuth có trả trang đăng nhập HTML với mã 200 không? | M13; W2 N11 | thử trên môi trường thử |
| 24 | `usage.loadBot` có bỏ qua bản cài đã tắt hoặc hết hạn không? | W3 N6 | query `ai_extension_usage` của bản cài `disabled` |
| 25 | `jobs.workspace_id='system'` có làm cập nhật job ra 0 dòng dưới RLS không? | R1 N2 | trên DB thử, với role `ragbot_app`: `BEGIN; SET LOCAL app.tenant_id='<t>'; SET LOCAL app.workspace_id='<slug>'; UPDATE jobs …`, kỳ vọng `UPDATE 0` |
| 26 | `statement_timeout=30s` có cắt INSERT lớn khi nạp không? | R1 N3 | nạp tài liệu khoảng 3.000 chunk trên DB cỡ prod; grep `QueryCanceled` |
| 27 | `/sync` có ghi `documents.workspace_id = str(tenant)` không? | R1 N4 | `SELECT count(*) FROM documents d JOIN bots b ON b.id=d.record_bot_id WHERE d.workspace_id <> b.workspace_id` |
| 28 | Giá trị cờ thật trong `system_config` | mọi mục "mặc định" ở mục 2.2 | SQL ở R1 N5 (danh sách khoá cờ) |
| 29 | Cờ `embed_degraded` có tới state cuối không? | R2 R-S1 | test: compile graph với embedder ném `EmbeddingError`, `ainvoke`, assert `final_state.get("embed_degraded") is True` |
| 30 | Session của nhánh lexical, parent-child, graph có `SET LOCAL app.tenant_id` không? | R2 R-S2 | đọc hook `after_begin` ở `infrastructure/db/session.py`; `SELECT current_setting('app.tenant_id', true)` trong session thử |
| 31 | Vai nào có quyền `chat:stream`? | M29 khai thác được tới đâu | đọc seed RBAC `alembic/versions/20260710_seed_module_permissions_rbac.py`; thử 2 user cùng tenant |
| 32 | `check_cache` có ném `UnboundLocalError` không? | R2 R-S4 | monkeypatch `_resolve_corpus_version` ném `OSError` rồi gọi `check_cache` |
| 33 | Triple GraphRAG của tài liệu đã xoá có còn được trả không? | R2 R-S5 | đọc trọn `infrastructure/graph/knowledge_graph.py:179-300` |
| 34 | Gửi `temperature` cho model không hỗ trợ có gây lỗi 400 không? | R2 R-S6 | gọi thử qua gateway thật |
| 35 | Role DB runtime của ragbot có `rolbypassrls` không? DB đã tới migration head chưa? | C0.1; README dòng 486; đính chính ở mục 6 | `SELECT rolname, rolsuper, rolbypassrls FROM pg_roles WHERE rolname=current_user`; `SELECT version_num FROM alembic_version` |
| 36 | Test của hai repo có xanh không? | C0.7 | workgpt: `npm ci` trên máy thử, rồi `npx jest <đường-dẫn> --maxWorkers=2 --coverage=false`. ragbot: `uv run pytest tests/unit -q --co \| tail -1` để đếm, rồi chạy thật. Đối chiếu theo tên test |
| 37 | ragbot: C0.8, C1.7, C2.8, C2.9 chưa có ghi chú nào phủ | mục 4 | `grep -rn -i "trợ lý ai\|AI assistant\|disclos" src/ragbot`; đọc đường `action_config` (`generate.py:252-270`) và executor hành động; grep `shadow\|canary`; xác định gateway LLM là tự host hay API |
| 38 | "Chunk giả được điểm 1.0 chiếm 61% lượt thật" (lộ trình pha 2 của báo cáo độ tin cậy) | pha 2 ragbot | lượt này chưa đối chiếu với code; đọc `graph_retrieve` (chunk tổng hợp điểm 0,5) và đường stats; đo trên `request_logs` |

---

## Phụ lục A. Mâu thuẫn giữa các ghi chú và kết quả kiểm lại

| Điểm | Ghi chú A | Ghi chú B | Kiểm lại 23/11 | Kết luận |
|---|---|---|---|---|
| Mã HTTP khi kiểm duyệt chặn | W1: "trả 200" | S67 #69: 201 | `controllers/chat.controller.ts:28` là `@Post()` không có `@HttpCode`; `:91` đặt 202 khi gộp | S67 đúng: HTTP 201; số 200 là trường `code` trong body |
| Đường JWT của `ChatApiKeyGuard` | W1: "JWT admin + quyền master" | W3: "JWT bất kỳ còn hạn, không kiểm IP hay role" | `verifiedAdminJwt` chỉ verify chữ ký (`guard.ts:75-87`); `enforceMasterPermission` cho phiên không SSO qua hết, trừ màn Phân quyền (`src/modules/auth/access/master-permission.ts:27-31`) | W3 đúng; chữ "admin" chỉ có trong tên hàm. Theo W3, chỉ role ADMIN đăng nhập được, nên rủi ro thực tế là token admin dùng được mà không qua kiểm IP |
| Mức của "chat không có ngưỡng" | W1 R3: TB | W2 R2/R3: Cao | — | Cao, khi gộp với việc embedding lỗi mà vẫn trả lời (H6, H7) |
| C0.1 của workgpt | W1: THIẾU | W2, W3: MỘT PHẦN | — | THIẾU cho đường AI (P2); SSO của admin là phần tốt riêng |
| C2.8 của workgpt | W2: MỘT PHẦN (có chế độ khô) | W3: thiếu điều kiện trước | — | TRÁI: đã tự động hoá trước khi có C1.5, C1.7, C0.7 |
| HNSW của workgpt | W2: ĐÚNG là không dùng được (trích pgvector) | S67 #84: KHÔNG KIỂM ĐƯỢC (không có DB, không có tài liệu) | không kiểm thêm (không đọc web theo đề bài) | Hai bên đồng ý về hình dạng SQL; hành vi planner: CHƯA ĐO bằng EXPLAIN (mục 9 #9) |
| PII lúc nạp của ragbot | S67 #140: opt-in, mặc định tắt | R1 F10: không bao giờ chạy | `DS/ingest_core.py:345-351` không truyền `config_service`; `DS/ingest_helpers.py:335` rơi về `DEFAULT_RECAP_PII_ENABLED` | R1 đúng: bot opt-in cũng không có tác dụng (miễn hằng là False; R1 trích `_19_…:108`) |
| RLS và role của ragbot | README dòng 486, S67 #61 (theo tài liệu repo): app nối bằng `postgres` có `rolbypassrls` | R1: runtime từ chối chạy khi thiếu `DATABASE_URL_APP` (`engine.py:60-92`) | — | Code đã đổi; role thật: CHƯA ĐO (mục 9 #35) |
| `document_service_index` | Báo cáo độ tin cậy, lộ trình: thiếu ENABLE và FORCE | R1: migration `20260626_rls_missing_ok_setting` đã sửa trong code | — | Đã sửa trong code; DB đã tới head chưa: CHƯA ĐO |
| C2.6 của ragbot | R2: "CÓ (tắt mặc định)" | — | — | Tôi chấm MỘT PHẦN vì đặc tả đòi cổng đo |
| Bản ragbot có trùng HEAD `23d9006` không | R2: chưa tự đối chiếu | R1 và S67: `diff -rq` ra 0 | — | Trùng |
| Bản chép đổi trong lúc đọc | W3: 5 tệp `pipeline/db-query*`, `controllers/pipeline.controller.ts`, `sql/2026-11-20_db_query_readonly_role.sql` đổi lúc 09:46–10:12 | — | `find` trong thư mục audit từ 10:30 tới 11:19 ra 0 tệp [đo 23/11] | Số dòng ở M19 có thể lệch so với lúc W1 đọc. Hai bản chép code đứng yên từ 10:30; riêng `README.md` bị một bên khác sửa lúc 11:28 (xem phần "Phiên bản README" ở đầu tệp) |

## Phụ lục B. Lệnh đã chạy trong lượt này (đều chỉ đọc)

- **Đọc 7 ghi chú và hai khung:** đọc toàn văn bằng `Read` (một số trang dài đọc theo `offset`).
- **Kiểm lại code workgpt:**
  - `sed -n` cho `guards/chat-api-key.guard.ts:30-95`;
  - `controllers/chat.controller.ts:84-96` cùng grep các decorator;
  - `src/modules/auth/access/master-permission.ts:20-40`;
  - `services/tool-executor.service.ts:86-98`;
  - `services/bankfeeds.service.ts:92-125`, và grep `amount|duration` trong `349-468`;
  - grep `assertUrlAllowed|fetch(|redirect` trong `utils/media-extractor.ts`;
  - `lead/psid-guard.ts:15-25`;
  - `controllers/bankfeeds.controller.ts:99-107`.
- **Kiểm lại code ragbot:** `sed -n` cho `DS/ingest_core.py:344-353`, `DS/ingest_helpers.py:255-338`, `orchestration/nodes/guard_output.py:493-503, 566-582`, `infrastructure/guardrails/local_guardrail.py:540-558`.
- **Đếm tệp nguồn** [đo 23/11]: `find admin_workgpt_dev/workgpt_master_ragbot/src -name '*.ts' | wc -l` ra 389; `find ragbot/src -name '*.py' | wc -l` ra 652. Tệp `.ts`/`.py` khác tên được nêu trong README: `grep -oE '[A-Za-z0-9_./-]+\.(ts|py)\b' README.md | sed 's#.*/##' | sort -u | wc -l` ra 41.
- **Grep README:** đếm số dòng chứa `SSRF`, `durationMonths`, `media-extractor`, `chat/history`, `multi_message_send`, `access_groups`, `grounder`, `late_chunk`, `genPassword`, `nameMatches`: tất cả ra 0. Thêm grep `ngưỡng|threshold|similarity|fail-open` sau dòng 336.
- **Chứng minh thư mục audit không bị đổi ngoài tệp này:**
  - trước khi viết: `find audit-ai-flow-enterprise -type f -newermt '2026-11-23T10:30:00'` ra 0 tệp;
  - `sha256sum README.md` ra `7bc05a9c…b292`, khớp với vân tay K15 ghi trước lượt kiểm;
  - sau khi viết (11:28): lệnh `find` ra 3 tệp: tệp này, `README.md` (sửa lúc 11:28:13, sha `4a9108ff…`, 682 dòng) và `ENTERPRISE_AI_PLAYBOOK.md` (tạo lúc 11:28:16). Lần ghi cuối của lượt này lúc 11:27:59, và lượt này chỉ ghi vào tệp này (`Write`, `cp` từ scratchpad để đổi thứ tự mục, `Edit`). Hai tệp kia do một bên ghi khác đang chạy song song trong thư mục audit;
  - chạy lại phép đếm trên README mới: 41 tệp; 10 lệnh grep đều ra 0.
- `google-oauth-app.json`: chỉ chạy `ls -la` để xem quyền (600), không đọc nội dung.

## Phụ lục C. Độ phủ đọc code (đo 23/11, sau khi viết xong tệp)

> **Đã cũ:** số đo mới, sau khi đọc nốt phần còn lại, nằm ở Phụ lục F, mục F0. Bảng dưới giữ lại để thấy tiến trình.

Đo bằng cách so tên tệp được trích trong 7 ghi chú gốc và tệp này với danh sách tệp nguồn của hai bản chép. Đây là **cận trên**: tệp được trích chưa chắc đã được đọc hết, và hai tệp khác thư mục mà trùng tên sẽ bị đếm gộp.

| | workgpt (NestJS) | ragbot (Python) |
|---|---|---|
| Tên tệp được trích / tổng | 126/326 (~39%); sau phụ lục D: 156/326 | 132/536 (~25%) |
| Số dòng của các tệp đó / tổng | 35.566/57.879 (~61%); sau phụ lục D: 39.608/57.879 (~68%) | 61.163/129.785 (~47%) |
| Module chưa có tệp nào được trích | **đã đọc bổ sung ở phụ lục D (54/54 tệp)**: `modules/payment/` (10), `message/` (9), `bot-death-noti/` (8), `dashboard/` (6), `feature-popup/` (5), `health/` (2), `common/` (12), `ragbot/constants/` (2) | thư mục nào cũng có ≥1 tệp được trích; khoảng nửa số dòng chưa được trích |

Vì vậy các kết luận ở mục 0–9 đúng cho **những luồng đã đọc**: chat, tri thức/RAG, cron, auth/tenant, bankfeeds/lead/assist/call-qc, luồng nạp và luồng hỏi của ragbot. Kết luận **không** phủ được những phần sau:
- `modules/payment/` (luồng tiền ngoài bankfeeds);
- `message/` và `common/`;
- phần còn lại của `interfaces/`, `infrastructure/`, `shared/` của ragbot;
- mọi hành vi lúc chạy (DB thật, env thật, số tiến trình, test).

Cách phủ tiếp: đọc thêm theo lát, ưu tiên `modules/payment/`.

## Phụ lục D. Các module workgpt chưa ai đọc trước đó (đọc bổ sung 23/11)

Nguồn: [ghi-chu-goc-20261123/w4-unread-modules.md](ghi-chu-goc-20261123/w4-unread-modules.md). Người đọc đã mở 54/54 tệp: `modules/payment` 10, `message` 9, `common` 12, `bot-death-noti` 8, `dashboard` 6, `feature-popup` 5, `health` 2, `ragbot/constants` 2. Vân tay 54 tệp trước và sau khi đọc trùng nhau, `fd1bd02f…1bb3fa`.

Sau lượt này, **mọi module của workgpt đều đã có tệp được đọc.** Độ phủ theo tên tệp được trích là 156/326; theo số dòng là 39.608/57.879, khoảng 68% (trước lượt này khoảng 61%). ragbot giữ nguyên khoảng 47%.

| # | Mức | Phát hiện | Bằng chứng | Liên quan |
|---|---|---|---|---|
| D1 | (cách sửa H1) | `modules/payment` không phải cổng thanh toán. Nó là nơi CRUD **bảng giá gói** `zalo_workgpt_manager_payment` qua portal, không có webhook, đơn hàng hay lệnh ghi DB. Comment ở bankfeeds nói "bảng plans đang trống", nhưng không có bảng nào tên `plans`; màn `plans` ánh xạ vào route `payments`. Suy ra H1 sửa được bằng cách tra bảng này thay cho số tiền và thời hạn do LLM điền [đã đọc]. Bảng đã có gói `buy_bot` chưa: CHƯA ĐO | `bankfeeds.service.ts:65-66`; `master-access.catalog.ts:81,287`; `payment.service.ts:57-79,92-149` | H1, C0.3 |
| D2 | Trung bình | Thống kê doanh thu sai mà không báo lỗi. Code cộng **giá niêm yết hiện tại** cho mọi dòng lịch sử, kể cả `pending`/`failed`, bỏ qua cột `amount` và `days` có sẵn. Gói theo ngày chỉ được tính một ngày; đổi giá hôm nay thì doanh thu quá khứ đổi theo [đã đọc] | `payment.repository.ts:246-263`; `prisma/schema.prisma:442-443` | C0.5 |
| D3 | Trung bình | Có thể tiêm đường dẫn: `:id` của bot-death-noti không được kiểm, rồi ghép thẳng vào URL portal có gắn bearer quản trị. Người chỉ có quyền `death_noti.*` có thể chạm tới route xoá gói [mới nghi; còn phụ thuộc cách Express 5 và axios 1.17.0 xử lý `%2F..`, CHƯA ĐO]. Ngay trong tệp đã có chỗ làm đúng: `encodeURIComponent` ở `:1333` | `bot-death-noti.controller.ts:75,93,113`; `webhook.service.ts:554,649,689` | C0.1 |
| D4 | Trung bình | Thao tác tiền và cấu hình của admin (đổi giá, xoá gói, banner, cảnh báo) không ghi ai làm, không có người duyệt thứ hai. Portal chỉ thấy bearer chung. 8 thư mục này có 0 test [đã đọc] | `payment.service.ts:38-87` | C0.6, C0.7, C1.7 |
| D5 | Trung bình | Cấu hình mặc định cho mọi bot mới:<br>• prompt dặn "NHẮN NHƯ NGƯỜI TƯ VẤN THẬT", không có dòng công bố AI;<br>• "không bịa giá" chỉ là lời dặn;<br>• mọi URL ảnh trong câu trả lời của LLM được gửi cho khách mà không lọc domain [mới nghi: có thể bị lợi dụng để gửi ảnh QR thanh toán giả];<br>• tool `update_info` để LLM điền SĐT và email | `default-bot-config.ts:21,32,53,56-57,74-75` | C0.8, C1.5 |
| D6 | Thấp | Các lỗi nhỏ:<br>• dashboard nuốt lỗi và trả 0;<br>• tenant gán cho bot bằng `accounts[0]`, trong khi repo có 3 định nghĩa "bot thuộc tenant" khác nhau;<br>• 3 cách hiểu "hôm nay" (UTC, giờ máy, giờ VN);<br>• bộ lọc `search` ghi đè `customer_id`;<br>• `/health/ready` công khai, không throttle;<br>• PII lọt vào log qua query string;<br>• `common/` gần như toàn code chết (chỉ `AllExceptionsFilter` được dùng, và filter này làm đúng) | ghi chú w4 §5 | C0.5, C0.1 |

Cập nhật cho mục 6, thứ tự sửa: **H1 (giá do LLM điền) giờ có sẵn nguồn giá phía server** là bảng `zalo_workgpt_manager_payment` (D1). Việc đầu tiên khi sửa là kiểm bảng này trên DB thật bằng câu SQL ở w4 §2.3.

## Phụ lục E. Hiểu sâu 5 phát hiện của phụ lục D (tự kiểm lại bằng code và phép thử, 23/11)

### E1. Lỗi giá do LLM điền (H1) và cách sửa bằng bảng giá có sẵn (D1)

**Cơ chế** [code]:
- `createOrder` lấy `amount = Math.round(Number(args.amount))` từ tham số model điền (`bankfeeds.service.ts:97`).
- Rào chắn chỉ là một dải số: 500.000đ–200.000.000đ, riêng tiện ích là 20.000đ (`:67-69, :97-106`).
- `durationMonths` cũng lấy từ model (`:120`).
- Khi tiền về, provision cấp gói với `duration: order.duration_months || 12` (`:418`). Nghĩa là **model không điền thời hạn thì mặc định cấp 12 tháng**.
- Comment ở `:65-66` tự ghi: "amount do AI điền… bảng plans DB đang trống nên không exact-match được".

**Bảng giá có sẵn** [code]: `zalo_workgpt_manager_payment` (`prisma/schema.prisma:413-431`) có đủ trường để tính giá ở phía server:
- `price`, `period` (monthly / yearly / daily), `duration`;
- `payment_type` (`buy_bot`, `trial_bot`, `topup_campaign`, `buy_campaign`…);
- `channel_type`, `min_days`, `max_days`, `quantity_bot`, `is_active`.

Luật của gói được `payment.service.ts:92-149` kiểm khi tạo và sửa. `bankfeeds.service.ts` đã có sẵn `mainPrisma` (`:61`) và `lookupBotChannel`.

**Cách sửa (thiết kế, chưa code):**
1. Tool chỉ nhận `plan_id`, cộng `days` với gói theo ngày. Danh sách `plan_id` hợp lệ do code lấy từ bảng: chỉ gói `is_active`, cùng `channel_type` với bot, `payment_type` thuộc tập được bán.
2. Code tính số tiền: `price` với gói tháng/năm, `price × days` (trong `[min_days, max_days]`) với gói ngày. Thời hạn lấy từ `duration` của gói.
3. Model điền `amount` khác số code tính thì từ chối và ghi vết.
4. Provision đọc thời hạn từ gói đã lưu trong đơn, không từ `duration_months || 12`.

**Test âm:**
- model điền amount = 500.000 cho gói giá 6.000.000 → đơn bị từ chối;
- thiếu `durationMonths` → không được cấp 12 tháng;
- `plan_id` thuộc kênh khác hoặc gói `is_active=false` → từ chối.

**CHƯA ĐO:** bảng trên DB thật đã có gói `buy_bot` nào chưa. Câu SQL chỉ đọc: `SELECT id,name,payment_type,channel_type,period,price,duration,is_active FROM zalo_workgpt_manager_payment ORDER BY payment_type, channel_type;`

### E2. Thống kê doanh thu sai mà không báo lỗi (D2)

**Cơ chế** [code]: `getPaymentStatistics` (`payment.repository.ts:248-263`) tải **toàn bộ** lịch sử, không lọc trạng thái, không giới hạn số dòng, rồi cộng `payment.price` (giá niêm yết **hiện tại** của gói) cho từng dòng. Cột `amount` và `days` có sẵn trong lịch sử (`schema.prisma:442-443`) bị bỏ qua.

**Hệ quả:**
- đơn `pending` và `failed` vẫn được tính vào doanh thu;
- gói theo ngày chỉ được tính giá một ngày;
- đổi giá gói hôm nay thì doanh thu quá khứ đổi theo;
- gói bị xoá thì các giao dịch cũ của nó thành 0;
- tải toàn bộ lịch sử vào RAM nên chậm dần theo số giao dịch.

**Sửa:** `SUM(amount) WHERE status='success'` làm bằng aggregate trong DB.

**Test âm:** một dòng `failed` không được làm tăng doanh thu; đổi `price` của gói không được làm đổi doanh thu của các dòng cũ.

### E3. Tiêm đường dẫn ở bot-death-noti (D3): đã thử cơ chế

**Cơ chế** [code]:
- Controller `@Controller('bot-death-noti')` có `@Roles('ADMIN')`; quyền chi tiết suy từ `req.route.path`, nên route `bot-death-noti/:id` cần `screen:death_noti` (`master-access.catalog.ts:294`, `master-permission.ts:18-26`).
- `@Param('id') id: string` không có pipe kiểm.
- `deleteBotDeathNoti` dựng `${PORTAL_WORKGPT_URL}master/bot-death-noti/${id}` mà không `encodeURIComponent`, rồi `axios.delete` với bearer quản trị (`webhook.service.ts:683-692`).
- Route xoá gói thật là `${PORTAL_WORKGPT_URL}manager/payment/${id}` (`deletePaymentPackage`), cũng dùng bearer đó, và cần `screen:plans` (`catalog:287`).

**Phép thử** [đo 23/11, `ghi-chu-goc-20261123/thu-path-injection.js`, Express 5.2.1 có sẵn trên máy, chỉ chạy trên 127.0.0.1; chạy lại: `node ghi-chu-goc-20261123/thu-path-injection.js <đường-dẫn-gói-express-5>`]: `DELETE /bot-death-noti/..%2F..%2Fmanager%2Fpayment%2F12` cho

```
{"raw":"..%2F..%2Fmanager%2Fpayment%2F12","status":200,"id":"../../manager/payment/12",
 "built":"https://portal.example/api/master/bot-death-noti/../../manager/payment/12",
 "finalPath":"/api/manager/payment/12"}
```

Express 5 giải mã `%2F` trong param thành `/`, và `new URL()` rút `..` đi. Kết quả: người chỉ có quyền sửa cảnh báo bot có thể gửi lệnh **xoá gói giá** tới portal bằng bearer của hệ. Cùng cách đó áp được cho GET và PATCH, nên có thể đọc và ghi các route khác của portal.

**Còn CHƯA ĐO:**
- axios 1.17 có dựng URL bằng `new URL()` như bản 1.x đã biết không (theo mã nguồn axios 1.x là có; chưa chạy với đúng phiên bản dự án dùng);
- portal có tự kiểm gì thêm không.

Cách kiểm: unit test mock axios để bắt URL cuối cùng; hoặc `curl --path-as-is` trên staging.

**Mức:** trung bình. Người tấn công phải là admin đã đăng nhập; đây là leo thang quyền giữa các admin.

**Sửa:** `encodeURIComponent(id)` cho mọi segment (cùng tệp, `:1333` đã làm đúng); validate `id` theo dạng mong đợi bằng pipe. **Test âm:** `id` chứa `/` hoặc `..` → 400, không gọi axios.

### E4. Thao tác tiền và cấu hình của admin không có vết (D4)

**Cơ chế** [code]:
- Đổi giá, sửa gói và xoá gói (`payment.service.ts:38-87`) chỉ chuyển tiếp lên portal bằng bearer chung.
- Không có interceptor toàn cục ghi audit: grep `APP_INTERCEPTOR` / `useGlobalInterceptors` ra 0.
- `modules/bot-audit` là audit **hội thoại** của bot (thống kê, ngữ cảnh tin nhắn, đồng bộ bằng cron), không phải nhật ký thao tác admin.
- Portal chỉ thấy bearer chung, nên không biết nhân viên nào làm.
- 8 module này có 0 test.

**Hệ quả:** giá gói bị đổi hay xoá (cố ý, nhầm, hoặc qua đường E3) thì không truy được ai làm, cũng không khôi phục được giá cũ.

**Sửa:** một bảng `admin_audit_log` ghi ai, lúc nào, route, giá trị trước và sau, kèm id phiên SSO. Thao tác tiền cần người duyệt thứ hai (C1.7). **Test âm:** đổi giá mà không có dòng audit → test đỏ.

### E5. Cấu hình mặc định của mọi bot mới (D5): đính chính một chỗ

**Prompt nền** (`default-bot-config.ts`) [code]:
- **Đính chính:** "NHẮN NHƯ NGƯỜI TƯ VẤN THẬT" (`:32`) là luật về **cách viết** (tin ngắn, mỗi tin một ý), không phải lệnh giả làm người. Prompt chỉ cấm tự nhận là AI *của hãng khác* (`:17`).
- Thiếu thật: **không có dòng công bố "bạn đang trao đổi với AI" do code chèn** (C0.8). Câu giấu việc tự động một cách rõ ràng nằm ở chỗ khác: `sales-followup.service.ts:179` ("không nói đây là tin tự động").
- "Không bịa giá" (`:21`) chỉ là lời dặn, không có code kiểm số đi kèm (C1.5).

**Tool `update_info`** (`default-bot-config.ts:51-63`) [code]:
- URL `api.workgpt.ai` ghi cứng.
- `phone` và `email` do LLM điền (`aiGenerated: true`), không kiểm định dạng. `userId` và `botId` lấy từ biến hệ thống, đúng cách.
- Rủi ro: model chép sai SĐT hay email thì số sai đi thẳng vào CRM. Việc có gọi tool hay không cũng do model quyết, nên bỏ sót thì không ai biết.
- **Sửa:** validator định dạng SĐT VN và email trước khi gọi; với tin có chuỗi giống SĐT, code tự bóc thay cho model.
- Đối chiếu DB máy test (`notes/soat-z-luannt-audit-ai-20261123.md` §11.4): 49–53 khách từng tự gửi SĐT mà hồ sơ `zalo_workgpt_user_chat` vẫn trống. Chưa nối được con số này với tool, vì:
  - bên nhận `PUT /ai/user/update-updateUserMultiFields` là backend api.workgpt, không nằm trong repo này;
  - theo `lead/enrichers.ts:95`, `user_chat.phone` là "SĐT bot Zalo thấy khi kết bạn".

  Cách kiểm: đọc handler của endpoint đó ở repo backend, xem nó ghi bảng nào.

**Transformer ảnh** (`:74-75`, gắn cho mọi bot mới tại `bot.service.ts:569`) [code]: regex lấy **mọi** URL http(s) có đuôi ảnh (gồm cả `svg`) trong câu trả lời của LLM, rồi đưa cho api.workgpt gửi kèm ảnh tới khách. Không lọc domain.

**Kịch bản hỏng** [mới nghi, chuỗi điều kiện]:
1. Kẻ xấu đưa được một URL ảnh vào nguồn mà model đọc. Ví dụ: nạp tài liệu hay URL vào bot, việc mà W2 chỉ ra là làm được bằng khoá dùng chung, hoặc bởi bất kỳ ai nếu `RAGBOT_CHAT_API_KEY` chưa đặt (H2).
2. Model chép URL đó vào câu trả lời.
3. Bot gửi ảnh, có thể là **QR thanh toán giả**, tới mọi khách hỏi về thanh toán.

Còn CHƯA ĐO:
- nếu api.workgpt tải ảnh phía server thì đây còn là SSRF thứ ba;
- `svg` có chạy được ở widget web không.

**Sửa:** allow-list domain ảnh theo bot (CDN của doanh nghiệp); bỏ `svg`; chỉ gửi ảnh có trong tài liệu hoặc media đã duyệt. **Test âm:** câu trả lời chứa URL ảnh ngoài allow-list → ảnh không được gửi.

## Phụ lục F. Đọc nốt phần còn lại của hai repo, và soát toàn văn playbook (23/11, chiều)

**Nguồn:** 6 ghi chú đọc code mới, bản soát toàn văn playbook, và 31 tệp workgpt cuối cùng mà tôi tự đọc ở lượt này.

| Viết tắt | Tệp | Phạm vi | Đã mở (agent khai, kèm bảng từng tệp) |
|---|---|---|---|
| W5a | `ghi-chu-goc-20261123/w5a-ragbot-module-con-lai.md` | workgpt: phần còn lại của module ragbot | 76/76 tệp, 11.948 dòng |
| W5b | `ghi-chu-goc-20261123/w5b-cac-module-con-lai.md` | workgpt: các module còn lại | 94/94 tệp, 6.323 dòng |
| R3a | `ghi-chu-goc-20261123/r3a-infrastructure-con-lai.md` | ragbot: `infrastructure/` | 136/136 tệp, 20.916 dòng |
| R3b | `ghi-chu-goc-20261123/r3b-application-con-lai.md` | ragbot: `application/` | 126/126 tệp, 19.907 dòng |
| R3c | `ghi-chu-goc-20261123/r3c-interfaces-con-lai.md` | ragbot: `interfaces/` (126 route, 12 middleware) | 54/54 tệp, 12.562 dòng |
| R3d | `ghi-chu-goc-20261123/r3d-shared-domain-con-lai.md` | ragbot: shared, domain, config, evaluation, constants | 92/92 tệp, 15.237 dòng |
| SPT | `SOAT-PLAYBOOK-TOAN-VAN-20261123.md` | toàn văn playbook và README Phần VIII | 131 khẳng định |

Mỗi ghi chú có vân tay repo trước và sau khi đọc, và các cặp vân tay trùng nhau. Ngoại lệ duy nhất là sự cố `.pyc` của lượt SPT (F8).

### F0. Độ phủ đo lại (thay cho Phụ lục C)

| | workgpt (`src/`, `.ts`, bỏ tệp test) | ragbot (`src/`, `.py`) |
|---|---|---|
| Trích tên ở các đợt trước (cận trên) | 128/369 tệp; 35.566/57.883 dòng (61,4%) | 244/652 tệp; 61.163/129.785 dòng (47,1%) |
| Mở theo danh sách giao ở đợt này (W4 theo thư mục, W5a, W5b; R3a–R3d) | 210 tệp; 21.214 dòng | 408 tệp; 68.622 dòng |
| Hợp hai cách | 338/369 tệp; 56.780 dòng (98,1%) | **652/652 tệp; 129.785 dòng (100%)** |
| Phần còn lại | 31 tệp, 1.103 dòng: tôi tự mở **31/31** (F6), nên **369/369** | — |

Lệnh ở F9 [đo 23/11]. Cách đọc các con số:
- "Mở theo danh sách" là lời khai của agent, có bảng từng tệp kèm vai trò và nơi import.
- "Trích tên" là cận trên.
- Máy không đo được mức hiểu thật của từng tệp. "Phủ 100%" nghĩa là **mọi tệp đã có người mở**, chứ không phải mọi dòng đã được hiểu.
- Nếu đếm trích tên trên toàn bộ ghi chú thì ra 100% ở cả hai repo. Số đó vô nghĩa, vì ghi chú mới có bảng liệt kê đủ từng tệp. Vì vậy tôi chỉ đếm trích tên trên **7 ghi chú của các đợt trước** (`$OLD` ở F9), không đếm tệp này, vì tệp này có thêm Phụ lục F.
- Sửa lúc 23/11 sau lượt soát độc lập thứ hai: bản trước ghi hàng workgpt "trích tên" là 132/369 tệp, 36.460 dòng (63,0%). Chạy lại F9 thì không ra số đó; số đúng là 128/369 tệp, 35.566 dòng. Hai hàng "hợp hai cách" không đổi.
- Phạm vi của bảng này chỉ là `src/`. Phần ngoài `src/` chưa ai mở; số tệp ghi ở đầu tệp, mục "Cập nhật chiều 23/11".

### F1. Tôi tự kiểm lại 11 phát hiện nặng nhất trước khi đưa vào

| Phát hiện | Kiểm bằng | Kết quả |
|---|---|---|
| Nén prompt xoá giá và nguồn (R3d N1) | chạy thật `compress_chunks` với hằng mặc định của repo (`thu_nen_prompt_ragbot.py`) [đo 23/11] | "Giá tham khảo: 1.200.000đ/tháng" chỉ còn "Giá"; "Nguồn: Thông tư 09/2020/TT-NHNN" bị xoá; "xem thêm điều kiện tại Điều 7 của hợp đồng" chỉ còn "Khách hàng"; chunk 574 ký tự mất câu giá ở cuối; câu đối chứng không chứa từ khoá thì giữ nguyên |
| Sàn 0,2 trên điểm RRF chỉ giữ 1 chunk (SLT, R3a N08) | chạy thật `_cliff_detect_filter` với hằng mặc định (`thu_cliff_ragbot.py`) [đo 23/11] | 8 chunk RRF vào thì giữ 1 (`empty_context_safety_keep_top1`); đối chứng điểm cross-encoder giữ 4 |
| `/health/models` cho người lạ (R3c 01, 02) | `sed` `tenant_context.py:45-52, 90-104`, `shared/rbac.py:17-31`, `health_models.py:456-462` | khớp: public path đặt `role="system"` = 100, nên cổng mức 80 luôn qua |
| Worker `/chat` báo hết hạn mức (R3a N01) | `sed` `token_budget.py:13-20`, `chat_worker/pipeline.py:377-394`; `bootstrap.py:545` | khớp: `estimated_tokens` là tham số bắt buộc mà chỗ gọi thiếu; container trả đúng `TokenBudgetPolicy` |
| 👍/👎 không được lưu (R3a N03, R3b 08) | `sed` `give_feedback.py:43-52`, `request_log_repository.py:393-402` | khớp: truyền `tenant_id=` cho hàm chỉ nhận keyword `record_tenant_id` |
| Idempotency nuốt câu hỏi mới (R3d N2) | `sed` `domain/value_objects/idempotency_key.py:30-37` | khớp: `external_message_id or "no-ext-id"`, khoá không chứa nội dung tin |
| Middleware "theo tenant" không chạy (R3c 03) | `grep add_middleware` trong `interfaces/http/app.py` | khớp: `TenantContext` thêm ở `:502`, `BotRateLimit` ở `:541`, `SourceRateLimit` ở `:554`. Lớp thêm sau nằm ngoài và chạy trước |
| Thu hồi token không chạy (R3b 01) | `sed` `jwt_token_service.py:355-384`; `alembic/squashed_baseline.sql:557-575` | khớp ở mức code: INSERT `outbox` không có `record_tenant_id`, cột `NOT NULL`, không DEFAULT hay trigger, có FORCE RLS. Schema trên DB prod: CHƯA ĐO |
| `check_token_cap` không ai gọi (R3b 02) | `grep -rn 'check_token_cap('` trong `src` | 0 nơi gọi ngoài định nghĩa |
| Harness `/test/*` không RBAC (R3c 04) | `router.py:96-108`; `routes/test_chat/__init__.py:99-106`; `delete_bot` trong `bot_admin_routes.py`; `rbac.py` (không phải middleware); baseline `:1364, :1373` | khớp: mount vào router production, không dependency; `delete_bot` không kiểm quyền; FK của `messages` và `request_logs` có `ON DELETE CASCADE`, trái với comment trong route |
| SSRF qua `validate-link` (R3b 04, R3c 05) | `sed` `google_link_service.py:37-40, 64-71, 82-86` | khớp: `follow_redirects=True`; HEAD khi URL chứa `goo.gl/` ở bất kỳ đâu; host so bằng chuỗi con |

Một giả thuyết tôi tự bác: `utils/bot-uid.ts` trông như ưu tiên bot đã mất cookie. Thật ra `status_cookie=true` nghĩa là cookie **hết hạn** (`business-report.service.ts:123` đếm cột này thành `cookie_expired`), nên hàm xếp hạng đúng.

### F2. Phát hiện mới mức Cao

| # | Dự án | Phát hiện | Bằng chứng | Nhãn | Tier |
|---|---|---|---|---|---|
| F-H1 | ragbot | **Nén prompt bật mặc định làm mất dữ kiện trước khi tới LLM.**<br>• Regex "boilerplate" (IGNORECASE, không neo đầu dòng) xoá từ "tham khảo:", "nguồn:", "xem thêm" tới hết dòng.<br>• Chunk văn xuôi bị cắt còn ≤500 ký tự, trong khi chunk mặc định dài 1.024.<br>• Không có cờ `degraded`.<br>Đây là một nguồn mới của ca "có tài liệu mà bot không trả lời được giá" | `shared/prompt_compression.py:85, 128-132, 256-284`; `shared/constants/_15_m2_neighbor_window_expansion.py:212-213, 221-227`; gọi ở `orchestration/nodes/generate.py:429-455` | [đo 23/11]; prod có ghi đè trong `system_config` không: CHƯA ĐO | C1.2, C0.5 |
| F-H2 | ragbot | **`/health/models` mở cho người không đăng nhập, gọi model thật, không có trần.** Gốc là public path được mức 100 cho mọi method, nên `DELETE /api/ragbot/test/tokens/self` cũng chạy được mà không cần token. Chính test của dự án khẳng định 200 khi không có token | `tenant_context.py:47-51, 92-103`; `shared/rbac.py:27`; `health_models.py:461`; `tests/unit/test_health_models_endpoint.py:133-140` | [kiểm lại 23/11] | C0.1 |
| F-H3 | ragbot | **Hạn mức token gần như không có thật.**<br>• Worker `/chat` gọi `ensure_affordable` thiếu tham số, nên mọi bot mặc định bị đánh `QUOTA_EXCEEDED`.<br>• `record_usage` không ai gọi, nên bảng `quota` không bao giờ tăng.<br>• `check_token_cap` và `token_budgets.hard_cap` không được thực thi ở transport nào.<br>• `/chat/stream` không đếm `bots.tokens_used`.<br>• Có 5 cơ chế ngân sách song song | R3a N01, N02, N11; R3b 02 | N01 và `check_token_cap`: [kiểm lại 23/11]; còn lại theo ghi chú | C0.1 |
| F-H4 | ragbot | **Bộ route `/api/ragbot/test/*` là đường quản trị bot không có RBAC**, mount ngay trong app production. Token bất kỳ của tenant làm được ba việc: xoá cứng bot (cascade sang `request_logs` và `messages`, không audit); sửa `system_prompt` và `plan_limits`; dump cả kho. Trong khi đó route chính tắc `admin/bots` lại 403 với mọi người, vì seed thiếu quyền | R3c 04, 09 | [kiểm lại 23/11]; gateway có chặn từ ngoài không: CHƯA ĐO | C0.1, C0.6, C1.7 |
| F-H5 | ragbot | **Xoá theo GDPR bỏ sót `chat_histories`.**<br>• Đường xoá có xoá mềm `messages.content` (`admin_gdpr.py:64-66`).<br>• Hàm scrub `request_log` chỉ trả số đếm. Docstring ghi đây là chủ ý, vì bảng còn lại không chứa PII (`request_log_repository.py:248-262`), nhưng audit vẫn ghi "đã scrub N dòng", dễ đọc nhầm là đã xoá.<br>• Lỗ thật: `chat_histories` (`squashed_baseline.sql:243-251`) không có cột tenant, không có policy RLS (0 trong baseline và 317 migration, đo 23/11), không nằm trong đường xoá, và vẫn được nạp lại làm lịch sử cho LLM | R3a N05; R3c 07 | hai ghi chú đọc độc lập cùng kết luận | C0.8 |
| F-H6 | ragbot | **Thêm 3 cửa SSRF ngoài H5 (validate-link, OCR, nút test kênh cảnh báo), và allow-list của H5 lách được.**<br>• `validate-link` chỉ cần một JWT, và trả kết quả đủ để làm oracle dò cổng nội bộ.<br>• Allow-list nguồn chưa từng được nối; nếu nối thì vẫn lách được bằng `https://docs.example.com@127.0.0.1/`.<br>• OCR Simple và Docling tải URL không chặn IP nội bộ, không trần byte.<br>• Nút test kênh cảnh báo POST tới URL tuỳ ý | R3b 04; R3c 05, 06; R3a N06, N14 | `validate-link`: [kiểm lại 23/11]; còn lại theo ghi chú | an ninh, C0.2 |
| F-H7 | ragbot | **Thu hồi token dịch vụ không chạy**, vì INSERT thiếu `record_tenant_id` làm cả transaction rollback. Ngoài ra, tạo lại token cùng tên làm sống lại token cũ đã bị lộ | R3b 01, 12 | 01: [kiểm lại 23/11] ở mức code; schema DB prod: CHƯA ĐO | C0.1 |
| F-H8 | ragbot | **Khoá idempotency của `POST /chat` không chứa nội dung tin.** Thiếu `external_message_id` thì mọi tin sau của cùng user với cùng bot trong 24 giờ nhận lại `job_id` của câu đầu | R3d N2 | [kiểm lại 23/11]; caller thật có gửi id không: CHƯA ĐO | C1.8, C0.5 |
| F-H9 | ragbot | **Circuit breaker LLM có thể kẹt ở HALF_OPEN tới khi restart.** Chuyện này xảy ra khi probe gặp 429 hoặc bị huỷ, và nó chặn mọi tenant dùng provider đó | R3b 03 | theo ghi chú (suy từ state machine, chưa chạy) | C0.5 |
| F-H10 | ragbot | **Tenant admin đổi được `api_base` và `model` của lời gọi LLM lúc nạp**, qua `extra_params` của binding | R3b 05 | theo ghi chú; litellm có gắn khoá env khi `api_base` đổi không: CHƯA ĐO | C1.7, an ninh |
| F-H11 | ragbot | **JWT tự hạ từ RS256 xuống HS256** khi thiếu `public_key_path`, không ghi log. Secret mặc định chỉ bị chặn khi env thuộc nhóm strict | R3a N04 | theo ghi chú; env prod: CHƯA ĐO | C0.1 |

Workgpt không có phát hiện mới mức Cao ở đợt này. Mức Cao của workgpt vẫn là H1 (giá do LLM điền) và các mục ở 5.1.

**Cập nhật mục 6, thứ tự sửa.** Ba việc rẻ mà chặn được thiệt hại lớn, nên đưa lên đầu:
1. Tắt nén prompt, hoặc bỏ các mẫu "tham khảo/nguồn/xem thêm" (F-H1). Chỉ cần đổi một khoá cấu hình. Test âm: chạy `thu_nen_prompt_ragbot.py` phải còn "1.200.000".
2. Gán public path mức `guest` thay vì `system` (F-H2).
3. Chặn `/api/ragbot/test/*` và `/health/models` ở gateway cho tới khi có RBAC (F-H4).

### F3. Mức trung bình, gom theo lớp lỗi

**Hỏng âm thầm, giám sát nói dối (C0.5, C0.7).**
- ragbot:
  - 👍/👎 không bao giờ được lưu, dù API vẫn trả `ok` (R3a N03, R3b 08; [kiểm lại 23/11]).
  - DB lỗi một giây là mọi luật regex vào/ra tắt 60 giây (R3a N07c, R3b 09).
  - Reranker qua LiteLLM nuốt lỗi nên không vào nhánh fallback (R3a N08).
  - Ba middleware "theo tenant" không bao giờ chạy (R3c 03; [kiểm lại 23/11]).
  - RAGAS chấm faithfulness bằng 1,0 khi judge lỗi parse (R3d N7).
  - `refuse_suggestions` lỗi 500 mọi lần (R3c 09b).
  - `/test/chat-async` chạy pipeline trên câu rỗng, và có IDOR khi poll (R3c 08).
- workgpt:
  - Lỗi bị đếm hai lần, còn bot chết vẫn hiện 100% thành công (W5a N1, N2).
  - Cảnh báo "bot không trả lời" gần như không bao giờ bật (W5b R1). Đo DB ngày 23/11 xác nhận: từ 08/2026 bắt 0/266 ca khách nhắn thẳng cho bot; trước đó chỉ bắt 13,7%. Đo cũng tìm thêm nguyên nhân chính: bộ dò đọc `zalo_workgpt_messages_latest`, bảng đã ngừng cập nhật từ 09/07/2026. Ngược lại, lý do "lệch 7 giờ" của W5b không đứng, vì cột `time` lưu UTC (`notes/soat-z-luannt-audit-ai-20261123.md` §11.4).
  - Đồng bộ audit làm rơi vĩnh viễn cả tin "khiếu nại" (W5b R2).
  - Cron `fbcheck` và `extension-expiry` báo xanh khi lỗi (W5b R7, R8).

**Vết và phiên bản (C0.6).**
- workgpt không dựng lại được một bot đã chạy cấu hình gì (W5a N3):
  - có 4 đường ghi `system_prompt`;
  - bản cũ bị xoá sau 7 ngày;
  - pipeline bị ghi đè, không có lịch sử;
  - `publishedBy` lấy từ body.
- ragbot: vết "câu trả lời dựa trên đoạn nào" tự xoá khi nạp lại tài liệu (R3a N09).
- ragbot: bộ kiểm chuỗi `audit_log` báo mismatch giả (R3b 10).

**Tiền, hạn mức, quyền (C0.1, C0.3, C1.7).**
- workgpt:
  - `tenants.edit` gia hạn được slot không trần, tức làm được việc của `bots.extend` (W5b R3).
  - Một nhân viên chia sẻ được bot ở mức `full_access` kèm xuất danh bạ sang tenant khác, không có người duyệt, không có vết (W5b R4).
  - Hai pool Prisma tổng cộng 10 kết nối, vượt trần 9 mà chính code ghi (W5b R6).
  - Quản trị tool không kiểm loại rủi ro, và trả nguyên `signing.secret` (W5a N8).
  - CRM đơn hàng tách form từ **câu trả lời của AI** (W5a N6).
  - Ghi Google Sheet không nguyên tử (W5a N5).
- ragbot:
  - Purge bot không có thời gian chờ hay người duyệt (R3b 15).
  - Kênh cảnh báo toàn nền tảng sửa được bằng quyền mức 60 (R3c 06).
  - Sửa `plan_limits` qua harness xoá im lặng allow-list nguồn và chính sách chunk (R3d N3).

**Tiếng Việt (C1.1).**
- Luật `prompt_injection` có nhánh `DAN` không ràng biên từ, nên chặn câu "cho tôi xem danh sách"; `pii_vi_cmnd` xoá mọi số 9 hoặc 12 chữ số khỏi câu hỏi (R3a N07).
- "1.500.000" bị đếm thành 3 số, nên câu hỏi giá đơn giản bị xếp "complex" và đẩy cho LLM tách câu (R3d N5).
- `math_lockdown` thiếu "ngàn" (R3a N13).
- Có một bộ parse giá thứ ba, sai với "1500k" (R3d N19).

**Hiệu năng, khả dụng.**
- `get_boot_config` mở kết nối psycopg2 đồng bộ ngay trong event loop; DB lỗi thì mỗi lần gọi chặn tới 3 giây (R3d N4).
- `ingestion_validator` so từng cặp O(N²) ngay trong tiến trình API (R3d N6).

### F4. Đính chính và xác nhận lỗi đã biết

- **R-S2** (session thường không gắn tenant): bác phần lớn. Hook `after_begin` gắn GUC cho mọi session thường. Còn hở ở job nền và ở task mang contextvar cũ (R3a). Đây cũng là bẫy cho bản vá M34: bật RLS cho `token_ledger` thì dòng của tenant khác bị loại âm thầm (R3a N12).
- **M34**: bác một phần cho các đường SQL mà R3b đã đọc, vì chúng lọc tenant tường minh. Nhận định "thiếu RLS" vẫn đúng.
- **D4, E4** ("thao tác admin không có vết"): đính chính một phần. `master_access_log` ghi trước, sau và người làm trong cùng transaction; workflow hệ thống có `created_by`/`updated_by`. Còn không có vết: share bot, thời hạn slot, campaign, feature, đổi email khách (W5b).
- **H5, H10, H12, H14, M29**: mở rộng như ở F2, F3.
- **L26** (lộ chuỗi exception): bác cho handler toàn cục (`errors.py:69-83`); xác nhận ở `/health/models`, `bot_insights` và đường poll của chat-async (R3c).
- **Lớp "lọc tenant rỗng thành không lọc"**: bác ở workgpt, vì service đều chặn trước (W5b).

### F5. Điểm chạm model mới

Sau khi bỏ trùng giữa các ghi chú, ragbot có thêm 14 điểm chạm ngoài 33 điểm của R1 và R2:
- 3 điểm **người không đăng nhập gọi được**: embedding, rerank và LLM ở `/health/models` (R3c N1–N3);
- 1 lời gọi LLM **đi vòng resolver, sổ token và `invocation_logger`**, gửi tới 50k ký tự của kho (`bot_insights_routes.py:368-378`, R3c N5);
- 2 điểm ở đường admin: embedding mọi câu bị từ chối, không LIMIT, không che PII (`faq_candidate_service.py:161`); kiểm khoá reranker (R3b N1, N2);
- 3 điểm ở hạ tầng: NER/POS underthesea trên câu hỏi (tắt mặc định), probe embedding và rerank thật ở mỗi lần khởi động, Kreuzberg trên đường registry (R3a T1–T3);
- 5 điểm offline của RAGAS (4 lời gọi judge, 1 embedding), gửi câu trả lời và chunk của khách ra OpenAI, không qua resolver (R3d E1–E5).

workgpt: W5b soi 94 tệp, ra 0 điểm chạm (lệnh grep ở W5b §2). W5a chỉ thêm đường vào mới tới các điểm đã biết.

Kết luận của mục 3 vẫn đứng: model chỉ nằm ở vài chỗ, còn các lỗi nặng nhất nằm ở code quanh model.

### F6. 31 tệp workgpt cuối cùng (tôi tự đọc)

- `modules/tenants/tenants.repository.ts` (401 dòng, đọc trọn): không có lỗi mới mức Cao.
  - Xác nhận bốn lớp lỗi đã biết:
    - thống kê nuốt lỗi rồi trả 0 (`:150-158`, W4 R7);
    - `deleted: false` loại luôn dòng NULL (`:69, :199`, W4 R18);
    - tháng hiện tại tính theo giờ máy (`:176-178`, W4 R9);
    - `getCustomerByPhone` dùng `findFirst` không `orderBy` (`:197-201`); đây chính là nguồn của W5b N3.
  - Phát hiện thêm: `totalBots` và `totalTokensUsed` cộng theo dòng `account_and_bot`, nên bot được share bị đếm nhiều lần (`:86-98, :118-139`).
- `utils/bot-uid.ts`, `modules/ragbot/utils/pagination.util.ts` (đọc trọn): không có lỗi; `limit` có trần 100.
- `modules/ragbot/utils/index.ts`: `toToolCode` gập dấu thành mã ASCII, nên hai tên chỉ khác dấu ra cùng một mã (mức thấp).
- 27 tệp còn lại là khai báo kiểu và tệp gom export. Soi bằng grep ra 0 dòng code chạy, trừ ba tệp:
  - `database/models.ts` dùng pool Prisma thứ hai, khớp W5b R6;
  - hai module Nest chỉ là khai báo.

### F7. Soát toàn văn playbook (SPT)

**Số đếm:** 131 khẳng định (113 của playbook, 18 của README Phần VIII). ĐÚNG 13, MỘT PHẦN 42, SAI 30, KHÔNG KIỂM ĐƯỢC 6, Ý KIẾN-HỢP LÝ 23, Ý KIẾN-GÂY HIỂU LẦM 17. Như vậy đúng rõ là 27,5%; sai hoặc dẫn sai là 35,9%.

**Dẫn chứng file:line:** 27 chỗ, trong đó 6 sai dòng, 1 sai tệp, 2 không liên quan. Chỉ khoảng 4 chỗ đáng làm mẫu.

**Phát hiện mới, đã chạy lệnh:**
- "1tr5" ra 1.005.000;
- "trên 1000 lít" bị hiểu thành lọc giá;
- bộ kiểm số bỏ qua số dưới 4 chữ số;
- nhánh email tài liệu trả kết quả trước cổng hạn mức (`tool-executor.service.ts:237`, so với `:241-248`).

Năm sửa quan trọng nhất ở SPT §0; lệnh ở SPT §7. [SOAT-LO-TRINH-PLAYBOOK-20261123.md](SOAT-LO-TRINH-PLAYBOOK-20261123.md) §4 trỏ sang SPT.

### F8. Dữ liệu nhạy cảm trong bản chép, và sự cố quy trình

**Bản chép này không được đẩy đi đâu.** Nó phải bị xoá khi L5 xong; bản gốc nằm trên server 130. Trước khi xoá, chép các báo cáo của phiên ra `~/application/notes/`, vì hiện chúng nằm trong chính thư mục này.

Ngoài `google-oauth-app.json` đã biết, bản chép còn chứa hai loại dữ liệu khách. Cả hai chỉ được đếm, không mở:
- `ragbot/var/parsed_md`: 315 tệp, 17MB, toàn văn tài liệu khách của 1 tenant (R3b 29);
- `ragbot/logs/trace`: 2.908 tệp vết request, có prompt và câu trả lời thô (R3d N27).

**Sự cố quy trình của các lượt đọc** (đều tự báo, đều đã dọn):
- R3a, R3b, R3d mỗi lượt lỡ ghi 1 tệp nháp, R3c ghi 2 tệp, vào scratchpad của phiên (ngoài repo); sau đó đã xoá.
- Lượt SPT ghi 6 tệp `.pyc` vào bản chép ragbot vì chạy `python3 -I` mà thiếu `-B`. 6 tệp đó đã được xoá, nhưng mtime của hai thư mục `ragbot/src/ragbot` và `ragbot/src/ragbot/shared` đã đổi.
- Lệnh grep tìm chuỗi giống khoá bí mật của W5b bị bộ phân loại quyền chặn. Tôi chạy lại bằng lệnh chỉ in tên tệp và số dòng: 0/94 tệp khớp, và đối chứng dương có bắt.

Bài học (chuyển sang L7): brief giao việc đọc code phải ghi rõ "không ghi tệp nào, kể cả scratchpad; mọi lệnh Python dùng `-I -B`".

### F9. Lệnh của phụ lục này

Các lệnh dưới chạy được khi còn bản chép, hoặc chạy trên bản ở server 130 sau khi đổi đường dẫn.

```bash
N=~/application/notes/du-lieu/nghien-cuu-20261123
A=~/application/opensource/audit-ai-flow-enterprise; G=$A/ghi-chu-goc-20261123; D=$G/danh-sach
# chỉ 7 ghi chú của các đợt trước; không có tệp này (tệp này có Phụ lục F liệt kê đủ từng tệp, đưa vào thì số "trích tên" bị thổi lên)
OLD="$G/w1-chat-lifecycle.md $G/w2-knowledge-flows.md $G/w3-business-tenancy.md $G/r1-ingest.md $G/r2-query.md $G/soat-readme-phan-6-7.md $G/kiem-readme-phan-1-5.md"
ALL="$(ls $G/*.md | tr '\n' ' ') $A/PHAN-TICH-SAU-2-DU-AN-20261123.md $A/SOAT-PLAYBOOK-TOAN-VAN-20261123.md"
# độ phủ workgpt (thêm --show 40 để in đủ các tệp chưa phủ)
python3 -I -B $N/do_phu_doc.py --src $A/admin_workgpt_dev/workgpt_master_ragbot/src --ext .ts --skip-test \
  --list $D/w5a.txt --list $D/w5b.txt --dir-opened modules/payment --dir-opened modules/message --dir-opened common \
  --dir-opened modules/bot-death-noti --dir-opened modules/dashboard --dir-opened modules/feature-popup \
  --dir-opened modules/health --dir-opened modules/ragbot/constants --notes $OLD
# độ phủ ragbot
python3 -I -B $N/do_phu_doc.py --src $A/ragbot/src --ext .py --list $D/r3a.txt --list $D/r3b.txt --list $D/r3c.txt --list $D/r3d.txt --notes $OLD
# phần ngoài src/ của ragbot: số tệp được nhắc tên trong MỌI ghi chú (ra 5/189 và 12/317)
python3 -I -B $N/do_phu_doc.py --src $A/ragbot/scripts --ext .py --notes $ALL
python3 -I -B $N/do_phu_doc.py --src $A/ragbot/alembic --ext .py --notes $ALL
# nén prompt và bộ lọc cliff: chạy đúng mã gốc của ragbot, không ghi __pycache__
python3 -I -B $N/thu_nen_prompt_ragbot.py $A/ragbot/src
python3 -I -B $N/thu_cliff_ragbot.py $A/ragbot/src/ragbot
```
