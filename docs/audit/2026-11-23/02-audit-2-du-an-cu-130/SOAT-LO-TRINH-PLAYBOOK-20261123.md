# Soát lộ trình "Data Digestion → Jev/Kev → Vector → RAG → MCP → LLM + Guards" (23/11/2026)

> **Soát cái gì:** chuỗi 7 mảnh và 4 ưu tiên do một agent khác viết, trong `ENTERPRISE_AI_PLAYBOOK.md` và README Phần VIII. Bản soát dựa vào đoạn chủ máy dán vào phiên. Toàn văn hai tệp đó được soát riêng ở [SOAT-PLAYBOOK-TOAN-VAN-20261123.md](SOAT-PLAYBOOK-TOAN-VAN-20261123.md) (xem §4).
>
> **Đối chiếu với:**
> - [PHAN-TICH-SAU-2-DU-AN-20261123.md](PHAN-TICH-SAU-2-DU-AN-20261123.md) và ghi chú gốc ở `ghi-chu-goc-20261123/`: đọc code hai dự án;
> - `~/application/notes/ai-doanh-nghiep-tier-dac-ta.md` và `ai-doanh-nghiep-do-tin-cay-luong-chuan.md`: nghiên cứu có trích nguồn;
> - số đo của chủ máy trong `rag-va-llm-quyet-dinh-ky-thuat.md` §5.
>
> **Cách ghi:** [code] là đã mở dòng code; [đo] là số đo có lệnh; [báo cáo] là trích báo cáo nghiên cứu, loại bằng chứng ghi trong báo cáo đó.

## 0. Kết luận

**Thứ tự ưu tiên về mặt kinh doanh là đúng; chuỗi kỹ thuật thì sai hình dạng và thiếu cả tầng nền.**

Đúng:
- Bắt đầu từ cửa nạp dữ liệu.
- Nối router thẳng vào tool hoặc SQL có sẵn.
- Làm copilot cho nhân viên trước rồi mới ra khách.
- LLM chỉ là người diễn đạt ở cuối.

Hai lỗi lớn:
1. **Chuỗi viết theo đường thẳng, trong khi luồng thật là rẽ nhánh.** MCP không phải một bước "sau RAG". Tool hay SQL và truy hồi tài liệu là **hai nhánh song song** do router chọn. Hai chốt quyết định độ tin cậy, "đủ bằng chứng chưa" và "code kiểm đầu ra", bị gộp mờ vào "LLM + Guards".
2. **Chuỗi không có tầng nền T0:** danh tính và quyền, lọc tenant hay ACL trong từng nhánh truy hồi, kết thúc an toàn (không fallback âm thầm), vết có version, bộ đo, công bố AI. Đó lại đúng là chỗ hai dự án hỏng nặng nhất [code]:
   - workgpt: guard cho qua khi thiếu khoá; webhook nhận lead giả được; SSRF qua URL ảnh; ít nhất 6 fallback âm thầm;
   - ragbot: ít nhất 10 fallback âm thầm; job báo `success` khi tài liệu `failed`.

Vì vậy câu "có hệ AI chạy chuẩn 100% từ tuần đầu" không đứng được.

## 1. Chấm từng mảnh

| Mảnh | Kết luận | Vì sao |
|---|---|---|
| Data Digestion đặt đầu tiên | **GIỮ, nhưng sửa đặc tả** | Đúng hướng: kho có phiên bản và lọc theo ngày hiệu lực đưa độ đúng từ 2,7% lên 98,3% [báo cáo]; ở Uber, tầng parse là gốc của cải tiến: loader PDF thường làm vỡ bảng, còn html2text cộng markdown splitter đã thử và vẫn mất ngữ cảnh hàng, cột. Cách sửa là loader Google Docs tự viết, trong đó LLM chuyển bảng sang markdown và chunk bảng được giữ nguyên khối [báo cáo; `rag-luong-chunking-agentic.md:64`, ghi chú nghiên cứu `eval_and_production.md:127`]. Nhưng mảnh này phải gồm **phiên bản, ngày hiệu lực, ACL, trạng thái, đếm khớp chunk/vector/lexical** (C0.2), không chỉ "chuẩn hoá số". Ví dụ đem ra khoe cũng đang có lỗi: `parse_money_vn("4 ngàn")` ra **4**, vì bảng bỏ dấu `_DIACRITIC_FOLD` thiếu `à` (`number_format.py:59-63`; bảng hệ số `_SUFFIX_MULT` ở `:48-57`) [code, đã chạy thử] |
| Cổng `SUM(dòng con) == Total` cho "100%" | **SỬA** | Chạy thử thì cổng này để lọt lỗi lệch 1.000 lần ở mọi ô (đúng lớp lỗi "4k") và lỗi hai dòng đổi số cho nhau; đối chứng lệch 1 đơn vị thì bị chặn [đo; lệnh: `awk 'BEGIN{split("12 30 58",a," ");t=100;s=0;for(i=1;i<=3;i++)s+=a[i]*1000;print (s==t*1000)?"QUA":"CHAN"; s=a[2]+a[1]+a[3];print (s==t)?"QUA":"CHAN"; s=a[1]+a[2]+a[3]+1;print (s==t)?"QUA":"CHAN"}'` ra QUA, QUA, CHAN]. Playbook đã có thêm hai chốt: ngưỡng vật lý `0 < fuel <= 400L` và định mức `fuel/km ∈ [0,15; 0,50]` (`ENTERPRISE_AI_PLAYBOOK.md:125`), nên phần còn thiếu là kiểm đơn vị theo từng trường và lấy mẫu chấm tay định kỳ. Chính ví dụ của playbook lại trượt chốt định mức đó: xe chạy 320 km, câu hỏi lại "40 lít hay 400 lít?" (`:121, :131`) đưa ra hai phương án 0,125 và 1,25 lít/km, đều nằm ngoài [0,15; 0,50] [tính tay]. Muốn "tự ghi thẳng vào SQL" thì cần ≥299 ca liên tiếp chấm mù không lỗi cho mỗi loại báo cáo [báo cáo]. Tỉ lệ "95% khớp / 5% lệch" chưa ai đo |
| Jev/Kev SLM Router ở bước 2, `prob < 0.90` thì hỏi lại | **SỬA (hạ xuống T2, có cổng)** | Số đo của chủ máy: luật tất định B1 đạt 23/30 với 0 lời gọi model, Jev 24/30, hai khoảng tin cậy chồng nhau; xác suất Jev dao động 0,43–0,53, lật 3/132 [đo]. README của Kev tự ghi "Check a threshold on your own data". Tiếng Việt: encoder fine-tune (PhoBERT, ViSoBERT) hơn LLM zero-shot 5–25 điểm [báo cáo]. Thứ tự đúng: **luật → encoder fine-tune đã temperature-scale → Jev/Kev chỉ khi giảm ≥30% lỗi so với cả hai, chạy ≥3 lượt**. Ngưỡng suy từ tỉ lệ chi phí P(đúng) > 1 − C_người/C_sai, có dải chết; 0,90 không phải con số có sẵn. "Pointer Head" chỉ xác nhận được cho Kev (lớp `PointerHead`, `kev/model.py:205`); Jev là dịch vụ đóng. Số "~25ms" chưa đo |
| Vector + Hybrid, cấm dùng vector để làm toán | **GIỮ** | Đúng, và đã có bằng chứng: tiếng Việt cần tách số hiệu văn bản ra trước khi tách từ, nếu không underthesea cắt vụn "59/2020/QH14" [báo cáo]. Nhưng ở hai dự án thật: workgpt cộng ILIKE thẳng vào cosine, không có trần, nên mất HNSW [code]; ragbot áp sàn 0,2 lên điểm RRF (tối đa 1/61 ≈ 0,016 với `k=60` và trọng số 0,5/0,5), nên khi không có reranker chỉ còn 1 chunk [code + đo: chạy thật `_cliff_detect_filter` với hằng mặc định, 8 chunk RRF vào thì giữ 1, lý do `empty_context_safety_keep_top1`; đối chứng điểm cross-encoder thì giữ 4. Lệnh: `python3 -I -B ~/application/notes/du-lieu/nghien-cuu-20261123/thu_cliff_ragbot.py <ragbot/src/ragbot>`. Bộ lọc cliff chạy bất kể chế độ (`orchestration/nodes/rerank.py:256`), trong khi cổng ngưỡng tĩnh có bỏ qua chế độ bypass (`:362-363`)] |
| Context Builder (RAG) → MCP Tools (theo thứ tự) | **SỬA hình dạng** | MCP là giao thức gọi tool, không phải một tầng đứng sau RAG. Router chọn **nhánh A** (bóc tham số → validator → code, SQL hay tool) hoặc **nhánh B** (truy hồi có lọc quyền → rerank → cắt theo ngân sách token); câu hỗn hợp thì chạy cả hai. Context Builder ghép kết quả của các nhánh |
| (không có trong chuỗi) Kiểm đủ bằng chứng / "biết im" | **THÊM** | Đây là chốt quyết định có trả lời hay không (C1.3). Số của chủ máy: kiểm tất định `missingSections` chặn oan 0/94 và bắt đủ 18/18 đột biến; ngưỡng điểm thì không làm được việc này [đo]. ragbot hiện cho qua khi grade timeout (`grade.py:248-269`) [code] |
| LLM + Deterministic Sidecars & Fidelity Guards | **SỬA** | (a) Kiểm đầu ra phải là **code**: câu trích khớp chuỗi con, số phải có trong bằng chứng, schema hợp lệ (C1.5). Detector chỉ là tín hiệu, trần khoảng 75–85% [báo cáo]. (b) Ở ragbot các guard có mà **mặc định chỉ quan sát**: numeric, claim và grounding đều `observe`; judge lỗi thì tính là qua (`local_guardrail.py:543-556`) [code]. (c) `temperature = 0` không khoá được đầu ra: 1.000 lần gọi vẫn ra 80 bản khác nhau, và Anthropic đã gỡ tham số này từ API `2026-10-21` [báo cáo]. (d) "LLM chiếm 15% hệ thống" chưa ai đo |
| Fine-tune Tinker / Roboflow / YOLO (mảnh 7) | **GIỮ làm T2, kèm cảnh báo** | Ultralytics YOLO dùng AGPL-3.0: sản phẩm đóng phải mua giấy phép. Driver GeForce cấm triển khai trong datacenter. Tinker chạy model MoE, trái với lời khuyên "tránh MoE" ở chính README [báo cáo] |

## 2. Chấm 4 ưu tiên triển khai

| Ưu tiên | Kết luận | Ghi chú |
|---|---|---|
| 1. Nhập liệu từ chat hay file vào DB | **GIỮ** | Rủi ro thấp, ra giá trị sớm. Thêm: validator theo trường, người duyệt ô lệch, golden set cho từng loại báo cáo, và đo trước khi tự ghi |
| 2. Router gọi thẳng Report Builder / SQL | **GIỮ, đổi router** | Luật trước, encoder sau; Jev/Kev chỉ vào khi đạt cổng. Mỗi tham số do model bóc phải qua validator (thực thể có thật, thuộc quyền người hỏi) |
| 3. Copilot nội bộ (Assist) | **GIỮ** | Đúng là shadow → copilot. Nhưng `assist` của workgpt áp ngưỡng 0,35 lên **điểm lai** (cosine cộng thưởng từ khoá), sai thang [code]. `numeric_fidelity` của ragbot mặc định chỉ quan sát [code] |
| 4. Mở cho khách + Sidecar + Self-review hằng đêm | **SỬA ví dụ minh hoạ** | Hai chỗ được dẫn làm mẫu đều có lỗi: (a) `tool-executor.service.ts:212-239` dùng `ON CONFLICT DO NOTHING` để claim trước rồi mới gửi email; gửi lỗi thì chỉ đặt `status='failed'` mà dòng vẫn còn (`:233-236`), nên mọi lần sau bị coi là "đã gửi", khách không bao giờ nhận được [code]. (b) Cùng tệp đó, `bankfeeds_payment` lấy số tiền và thời hạn gói do LLM điền (`:94`); đây là lỗi nặng nhất của cả audit [code]. Self-review do LLM chấm chỉ dùng làm tín hiệu tìm chỗ thiếu nội dung, không dùng làm số đo chất lượng (giám khảo LLM có thiên vị) [báo cáo] |

## 3. Chuỗi nên dùng

Có **hai loại luồng**. Chuỗi trong playbook trộn hai loại này vào nhau.

**Luồng nạp / nhập liệu** (dữ liệu phi cấu trúc → dữ liệu có cấu trúc):

```mermaid
flowchart LR
  S[Zalo / email / PDF] --> P[parse giữ bảng] --> N[chuẩn hoá số, đơn vị, số hiệu] --> V[validator theo trường + đối soát + định mức]
  V -->|đạt cổng đã đo| DB[(SQL / kho có phiên bản, hiệu lực, ACL)]
  V -->|lệch| H[người duyệt đúng ô lệch]
  DB --> C[đếm khớp chunk, vector, lexical; trạng thái thật]
```

**Luồng hỏi / hành động** (mỗi chốt một chủ, một ngưỡng, một phép đo):

```mermaid
flowchart TD
  Q[câu hỏi] --> A0[xác thực: tenant, vai lấy từ token] --> N1[chuẩn hoá: NFC, khôi phục dấu, số hiệu]
  N1 --> CA{cache chính xác<br/>khoá = câu + tenant + scope + version}
  CA -->|trúng| OUT
  CA -->|trượt| R{router: luật → encoder → LLM<br/>3 vùng, ngưỡng từ tỉ lệ chi phí}
  R -->|hỏi lại| ASK[hỏi lại có cấu trúc]
  R -->|chuyển người| HUM[người]
  R -->|nhánh A: nghiệp vụ / số liệu| T1[LLM bóc tham số] --> T2[validator] --> T3[code / SQL / tool qua MCP]
  R -->|nhánh B: tài liệu| K1[lọc tenant/ACL/hiệu lực trong từng nhánh] --> K2[hybrid + rerank, cắt theo token]
  T3 --> CB[Context Builder]
  K2 --> CB
  CB --> SUF{đủ bằng chứng?<br/>tất định trước, tách vế}
  SUF -->|thiếu| R0[câu từ chối cố định]
  SUF -->|đủ| G[template nếu là dữ kiện; không thì LLM có trích dẫn]
  G --> CHK{CODE kiểm: trích khớp chuỗi, số có nguồn, schema<br/>detector chỉ làm tín hiệu}
  CHK -->|trượt| R0
  CHK -->|đạt| ACT{hành động rủi ro cao?}
  ACT -->|có| HUM
  ACT -->|không| OUT[trả lời + công bố AI do code chèn]
  OUT --> TR[vết: version, chunk ID, output nguyên văn → bộ đo theo tenant]
  R0 --> TR
  HUM --> TR
```

**Thứ tự xây** (khớp lộ trình 5 pha của báo cáo độ tin cậy và đặc tả tier):
- **Pha 0:** chọn việc; golden set khoá trước; đo nhánh nền.
- **Pha 1 (T0):** quyền, tenant, kho có phiên bản; không fallback âm thầm; vết; công bố AI.
- **Pha 2:** xương sống tất định: nhánh A có validator; nhánh B hybrid có lọc quyền; kiểm đủ bằng chứng; template; code kiểm đầu ra.
- **Pha 3:** router đã hiệu chỉnh (Jev/Kev chỉ khi đạt cổng).
- **Pha 4:** copilot → shadow → canary → tự động theo nhánh (299/473/628 ca); T2 chỉ bật khi số đo đòi.

Bốn ưu tiên kinh doanh của playbook (nhập liệu → router tới tool → copilot → mở cho khách) **xếp được vào pha 2–4**, nhưng pha 0–1 phải chạy trước.

## 4. Phần soát tiếp (cập nhật 23/11, chiều)

- Toàn văn `ENTERPRISE_AI_PLAYBOOK.md` (284 dòng) và README Phần VIII (dòng 687–723) đã được soát từng khẳng định ở [SOAT-PLAYBOOK-TOAN-VAN-20261123.md](SOAT-PLAYBOOK-TOAN-VAN-20261123.md), gồm cả chương 2, 4, 5 và 31 nhóm con số. Kết quả: 131 khẳng định; đúng rõ 36 (27,5%); sai hoặc dẫn sai 47 (35,9%). Số liệu không có nguồn đo vẫn ghi "chưa đo".
- Người soát độc lập (`notes/du-lieu/nghien-cuu-20261123/soat-doc-lap-6-tai-lieu.md`, G5) đã chỉ ra ba lỗi của bản này, và cả ba đã sửa ngày 23/11: số dòng `number_format`, nhãn [đo] không kèm lệnh, và đề xuất trùng với hai chốt playbook đã có. Số "max RRF ≈ 0,016" đã chạy lại và khớp.
