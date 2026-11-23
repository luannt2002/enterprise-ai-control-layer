# Đặc tả theo tier: trợ lý AI doanh nghiệp tin cậy (23/11/2026)

> **Dùng để làm gì:** bản đồ thành phần của luồng AI doanh nghiệp. Cho biết cái gì **bắt buộc**, cái gì **quan trọng**, cái gì **mở rộng**; cái gì nhiều thứ khác dựa vào (lõi), cái gì ở lá (thay hay tháo được mà không vỡ hệ). Mỗi thành phần viết theo khuôn 5 mục của `defining-tasks`.
>
> **Nguồn:** hai báo cáo nghiên cứu cùng ngày.
> - [ai-doanh-nghiep-do-tin-cay-luong-chuan.md](ai-doanh-nghiep-do-tin-cay-luong-chuan.md): luồng N0–N11, chấm 31 yếu tố, lộ trình 5 pha, số đo của chủ máy.
> - [rag-luong-chunking-agentic.md](rag-luong-chunking-agentic.md): chunking, truy hồi, agentic, lộ trình R0–R8.
>
> Số trong tệp này chép từ hai báo cáo đó, kèm loại bằng chứng ở dạng gọn, trừ chỗ ghi rõ nguồn khác. Chi tiết và link nguồn nằm trong báo cáo.
>
> Tệp đã qua hai lượt soát độc lập ngày 23/11 (`du-lieu/nghien-cuu-20261123/soat-doc-lap-6-tai-lieu.md`, `soat-doc-lap-lan-2.md`). Sau lượt 2, 26 sơ đồ 5.1 được vẽ lại cho đủ nhánh lỗi và nhánh thiếu tiền điều kiện. Hai cổng máy:
> - `kiem_fanin.py`: bảng "Dựa vào", cột fan-in và các cạnh mermaid phải khớp nhau;
> - `kiem_so_do.py`: mỗi sơ đồ có cạnh "thiếu điều kiện" và cạnh lỗi hoặc hết giờ.
>
> Hai cổng chỉ kiểm cấu trúc. Nhánh vẽ có khớp AC hay không vẫn phải có người đọc.

## Cách đọc tier

Phân tier theo hai trục:
- **Bắt buộc:** thiếu thì không được bật AI cho người dùng thật.
- **Phụ thuộc:** bao nhiêu thành phần khác dựa vào nó (fan-in), và nó dựa vào bao nhiêu thành phần (fan-out). Fan-in đếm hai cách, đều từ cột "Dựa vào": **trực tiếp** là số thành phần ghi tên nó; **gián tiếp** là số thành phần sụp theo khi nó hỏng (đi hết chuỗi phụ thuộc).

| Tier | Nghĩa | Đặc điểm | Hỏng thì sao |
|---|---|---|---|
| **T0 Nền bắt buộc (lõi)** | Không có thì không được chạy | Fan-in gián tiếp cao nhất (C0.1 hỏng thì 21 thành phần sụp theo), **không dựa vào model nào**; dựng và test được khi chưa có khoá LLM | Hỏng âm thầm hoặc thảm hoạ: rò dữ liệu tenant, trả lời theo văn bản hết hiệu lực, không truy được trách nhiệm |
| **T1 Lõi chất lượng (quan trọng)** | Quyết định câu trả lời đúng và đủ | Dựa vào T0; dùng model ở vài chỗ **thay được** (embedding, reranker, LLM viết) | Trả lời sai, từ chối oan, chậm; nhưng vẫn truy được và lui được |
| **T2 Mở rộng (phụ thuộc thấp)** | Chỉ bật khi số đo chỉ ra lớp câu đang hỏng | Ở lá: ít hoặc không thành phần nào dựa vào; phần lớn là model; cắm hay rút qua cờ | Tháo ra thì hệ lui về T1, không vỡ |

**Ba kết luận nhìn từ bản đồ:**
1. **Lõi nằm ở danh tính, dữ liệu có phiên bản, code nghiệp vụ, vết và bộ đo**, không nằm ở model. Trong số đo của chủ máy, lỗi đắt nhất đều ở lớp này:
   - 12/16 vai ACL không có trong `policy.yaml`;
   - 39/145 câu cần trả lời bị chặn;
   - khoảng 13 giờ mất phần tra tài liệu mà không ai biết.

   Trong khi đó, bịa chỉ là lỗi thứ yếu: EAIS có 0 câu bịa ở 3/4 bộ đo.
2. **Model là lá.** Embedding, reranker, LLM viết, router học, detector đều phải thay được qua giao diện cố định, kèm phiếu đo. Đổi model chỉ đòi chạy lại bộ hồi quy, không đòi sửa lõi.
3. **Ít phụ thuộc nhất là các tính năng "thông minh"**: agentic, GraphRAG, chọn chiến lược chunk theo tài liệu, semantic cache. Đó cũng là nhóm có bằng chứng yếu nhất (xem báo cáo RAG), nên để cuối.

## Bảng thành phần

| Mã | Thành phần | Tier | Dựa vào | Bị dựa vào bởi (fan-in trực tiếp: danh sách · gián tiếp: số thành phần sụp theo) | Dùng model? | Thay hay tháo được? |
|---|---|---|---|---|---|---|
| C0.1 | Danh tính, phạm vi, hạn mức | T0 | — | trực tiếp 5: C0.3, C0.4, C0.6, C1.7, C1.8 · gián tiếp 21 | không | không |
| C0.2 | Kho tri thức có phiên bản, vòng đời, ACL | T0 | — | trực tiếp 3: C0.4, C1.2, C1.8 · gián tiếp 14 | không | không |
| C0.3 | Logic nghiệp vụ bằng code + validator | T0 | C0.1 | trực tiếp 2: C1.4, C1.5 · gián tiếp 4 | không | không |
| C0.4 | Lọc trước theo tenant, ACL, hiệu lực | T0 | C0.1, C0.2 | trực tiếp 3: C1.2, C2.4, C2.6 · gián tiếp 11 | không | không |
| C0.5 | Kết thúc an toàn, không fallback âm thầm | T0 | — | trực tiếp 3: C1.3, C1.6, C2.5 · gián tiếp 8 | không | không |
| C0.6 | Vết có phiên bản | T0 | C0.1 | trực tiếp 6: C0.7, C0.8, C1.7, C2.1, C2.8, C2.9 · gián tiếp 7 | không | không |
| C0.7 | Bộ đo, golden set, cổng hồi quy | T0 | C0.6 | trực tiếp 3: C2.1, C2.8, C2.10 · gián tiếp 3 | không | không |
| C0.8 | Pháp lý tối thiểu | T0 | C0.6 | trực tiếp 0 · gián tiếp 0 | không | không |
| C1.1 | Chuẩn hoá đầu vào tiếng Việt | T1 | — | trực tiếp 3: C1.2, C1.6, C1.8 · gián tiếp 15 | khôi phục dấu (tuỳ chọn) | phần model thay được |
| C1.2 | Truy hồi một lượt mạnh | T1 | C0.2, C0.4, C1.1 | trực tiếp 6: C1.3, C2.4, C2.5, C2.6, C2.7, C2.10 · gián tiếp 10 | embedding, reranker | model thay được |
| C1.3 | Kiểm đủ bằng chứng | T1 | C1.2, C0.5 | trực tiếp 2: C1.4, C2.5 · gián tiếp 5 | classifier (tuỳ chọn) | phần model tháo được |
| C1.4 | Sinh câu trả lời: template trước, LLM có trích dẫn | T1 | C1.3, C0.3 | trực tiếp 1: C1.5 · gián tiếp 3 | LLM viết | LLM thay được |
| C1.5 | Kiểm đầu ra bằng code | T1 | C1.4, C0.3 | trực tiếp 2: C2.2, C2.8 · gián tiếp 2 | không | không |
| C1.6 | Định tuyến luật trước + 3 vùng | T1 | C1.1, C0.5 | trực tiếp 1: C2.1 · gián tiếp 1 | không | không |
| C1.7 | Người duyệt hành động rủi ro cao | T1 | C0.1, C0.6 | trực tiếp 1: C2.8 · gián tiếp 1 | không | không |
| C1.8 | FAQ đã duyệt, cache chính xác | T1 | C0.1, C0.2, C1.1 | trực tiếp 1: C2.3 · gián tiếp 1 | không | tháo được |
| C2.1 | Router học (encoder fine-tune / Kev) | T2 | C1.6, C0.6, C0.7 | trực tiếp 0 · gián tiếp 0 | có | tháo được, lui về C1.6 |
| C2.2 | Detector faithfulness tiếng Việt | T2 | C1.5 | trực tiếp 0 · gián tiếp 0 | có | tháo được |
| C2.3 | Semantic cache dạng gợi ý | T2 | C1.8 | trực tiếp 0 · gián tiếp 0 | embedding | tháo được |
| C2.4 | Chế độ full-text (ngữ cảnh dài) | T2 | C1.2, C0.4 | trực tiếp 0 · gián tiếp 0 | LLM | tháo được |
| C2.5 | Vòng sửa có trần, truy hồi đa bước | T2 | C1.2, C1.3, C0.5 | trực tiếp 0 · gián tiếp 0 | LLM | tháo được |
| C2.6 | GraphRAG | T2 | C1.2, C0.4 | trực tiếp 0 · gián tiếp 0 | LLM | tháo được |
| C2.7 | Ngữ cảnh do LLM viết cho chunk | T2 | C1.2 | trực tiếp 0 · gián tiếp 0 | LLM | tháo được |
| C2.8 | Mở tự động theo nhánh | T2 | C1.5, C1.7, C0.6, C0.7 | trực tiếp 0 · gián tiếp 0 | không | tắt về copilot |
| C2.9 | Tự host, kernel batch-invariant | T2 | C0.6 | trực tiếp 0 · gián tiếp 0 | hạ tầng | tháo được |
| C2.10 | Chọn chiến lược chunk theo tài liệu | T2 | C1.2, C0.7 | trực tiếp 0 · gián tiếp 0 | LLM | tháo được |

Đếm lại 23/11 bằng script từ cột "Dựa vào" (bản trước đếm sai, người soát độc lập đã chỉ ra). **Fan-in trực tiếp** cao nhất: C0.6 (6), C1.2 (6), C0.1 (5); kế đó C0.2, C0.4, C0.5, C0.7, C1.1 cùng 3. **Fan-in gián tiếp** (bao nhiêu thành phần sụp theo nếu nó hỏng): C0.1 (21), C1.1 (15), C0.2 (14), C0.4 (11), C1.2 (10), C0.5 (8), C0.6 (7). C0.7 (bộ đo) chỉ có fan-in 3 theo cột, nhưng nó là cổng nghiệm thu của mọi thành phần T1 và T2, nên phép đếm không nói hết vai của nó. Nhóm C0.1, C0.2, C0.4, C0.5, C0.6 cùng C0.7 là phần phải làm trước và giữ ổn định nhất. Riêng C1.1 (chuẩn hoá tiếng Việt) thuộc T1 nhưng đứng rất cao ở phép đếm gián tiếp, vì router, truy hồi và cache đều dựa vào nó, nên phải làm sớm trong pha 2.

## 1. User story

As a chủ sản phẩm và kỹ sư của ragbot/EAIS (RAG tiếng Việt đa tenant), I want một bản đồ thành phần có tier, thứ tự xây và cổng đo cho từng thành phần, để mỗi lần thêm "AI thông minh" không còn phá lõi hay tốn công vào lá trước gốc. Ca đã xảy ra:
- 9 ngày vá trong một khuôn sai (05/11, `eais-1`);
- 12/16 vai ACL lệch cấu hình;
- bộ chọn chiến lược của C-1 báo "86%" trên bộ có nhãn sửa sau khi đã có dự đoán; trên một bộ khác giữ nhãn gốc chỉ đúng 50%.

- Trigger: chủ máy hỏi ngày 23/11 cái gì bắt buộc, cái gì quan trọng, cái gì phụ thuộc thấp · Linked modules / dependencies: ragbot, EAIS; hai báo cáo nguồn ở trên.

## 2. Pre-condition
- Actor & permission: chủ máy (người duyệt thiết kế); đội phát triển ragbot/EAIS khi chuyển thành brief dự án [assumed]
- Environment: tài liệu thiết kế, không chạy code. Hai báo cáo nguồn tồn tại trong `~/application/notes/` [observed 23/11]
- Input data: luồng N0–N11 và lộ trình 5 pha (báo cáo độ tin cậy); R0–R8 (báo cáo RAG); số đo nội bộ trong `rag-va-llm-quyet-dinh-ky-thuat.md` §4–§6
- Dependencies: không có việc nào phải xong trước. Khi chuyển một thành phần thành việc thật, viết brief riêng trong repo dự án qua `check_task.py`
- Must read first: hai báo cáo nguồn, mục "Luồng chuẩn" và "Lộ trình"
- If unmet: thiếu báo cáo nguồn hoặc số đo nội bộ thì thành phần liên quan ghi `chưa đo`, không đặt ngưỡng

## 3. Acceptance criteria
| ID | Given / When | Then (observable) | Verify by | Status |
|---|---|---|---|---|
| AC-01 | Mọi thành phần T0 đã có test âm | Mỗi test âm đỏ trên bản cũ, xanh trên bản vá; chưa xanh hết thì không bật T1 hay T2 cho người dùng thật | checklist T0 trong brief dự án, chạy test theo tên | NOT_RUN |
| AC-02 (neg) | Bật một thành phần T2 khi cổng của nó chưa đạt (thiếu phiếu đo, thiếu nhánh nền) | Cấu hình bị từ chối khi khởi động; log ghi tên cổng thiếu | test khởi động với cờ T2 bật mà thiếu phiếu | NOT_RUN |
| AC-03 (neg) | Tenant A dùng token của mình mà gửi `tenant_id` của B trong body | 0 kết quả thuộc B ở mọi nhánh (cache, dense, lexical, graph); có cảnh báo | bộ test rò chéo tenant, tài liệu gieo dấu | NOT_RUN |
| AC-04 | Một nhánh tự trả lời xin mở tự động | Có ≥299 ca liên tiếp chấm mù không lỗi (hoặc 473 ca nếu có 1 lỗi), ghi trong vết | truy vấn vết theo nhánh | NOT_RUN |
| AC-05 (guard) | Đổi một model ở lá (LLM viết, reranker, embedding) | Không sửa dòng nào của T0; chỉ chạy lại bộ hồi quy ≥3 lượt và cập nhật phiếu | diff chỉ chạm cấu hình model + phiếu | NOT_RUN |

## 4. Definition of Done
- [ ] Entry point exists: mỗi thành phần được chọn làm có brief riêng trong repo dự án, trỏ về mã thành phần (C0.x, C1.x, C2.x) của tệp này
- [ ] Test red before, green after: test âm của T0 phá thử được trên bản cũ
- [ ] Mutation check: bỏ filter tenant ở một nhánh truy hồi → AC-03 đỏ; bỏ kiểm trích dẫn → AC của C1.5 đỏ
- [ ] Project gates clean: lint, test của từng repo; hồi quy ≥3 lượt cho thay đổi có dính model
- [ ] Evidence attached: lệnh + kết quả nguyên văn; test so theo tên
- Return: dòng đầu `KET-LUAN: DAT|KHONG-DAT` cho từng tier, rồi bảng thành phần với trạng thái và số đo

## 5. Description (Request & Spec)
- **Problem & evidence:** khung "3 tầng + SLM Kev + handler" đúng hướng, nhưng trộn lõi với lá. Ví dụ: semantic cache trả ngay được đặt ở bước 1; "SLM cho xác suất thật" được đặt ở mọi điểm rẽ. Báo cáo độ tin cậy chấm 31 yếu tố: giữ 14, sửa 14, bỏ 3.
- **As-is → To-be:** từ "luồng 5 bước có model ở nhiều chốt" sang "lõi tất định T0 → chất lượng T1 → lá T2 có cổng".
- **Interface / contract:** mỗi thành phần có
  - một giao diện (đầu vào, đầu ra, mã lỗi);
  - một phiếu đo (model hoặc phiên bản, ngày, n, số đo, khoảng tin cậy);
  - một cờ bật/tắt (riêng cho T1 có model và mọi T2);
  - một đường lui.
- **Impact & rollback:** tài liệu thiết kế, không đổi code. Mỗi thành phần T2 tắt được bằng cờ và lui về T1.
- **Allowed files:** tệp này (đặc tả); việc code đi qua brief riêng của từng repo
- **Out of scope:** chọn nhà cung cấp model cụ thể; giá; thiết kế UI. Phát hiện ngoài phạm vi ghi vào báo cáo, không đưa vào tệp này.

### 5.1 Diagram (Work flow)

Luồng xử lý một yêu cầu (màu theo tier):

```mermaid
flowchart TD
  IN[Câu hỏi / ticket / tài liệu] --> N0[C0.1 Danh tính, tenant, quyền, hạn mức]
  N0 -->|không xác thực / hết hạn mức| R0[C0.5 Từ chối cố định]
  N0 --> N1[C1.1 Chuẩn hoá: NFC, dấu, số hiệu]
  N1 --> N3{C1.8 FAQ đã duyệt / cache chính xác<br/>khoá = câu + tenant + scope + version}
  N3 -->|trúng| OUT
  N3 -->|trượt| N4{C1.6 Định tuyến: luật trước<br/>C2.1 encoder nếu đã đạt cổng}
  N4 -->|vùng chuyển người| HUM[C1.7 Người]
  N4 -->|vùng hỏi lại| ASK[Hỏi lại có cấu trúc]
  N4 -->|nghiệp vụ| A1[LLM bóc tham số JSON] --> A2[C0.3 Validator + code chạy] --> A3{rủi ro cao?}
  A3 -->|có| HUM
  A3 -->|không| OUT
  N4 -->|tri thức| B1[C0.4 Lọc tenant/ACL/hiệu lực trong từng nhánh] --> B2[C1.2 Hybrid + rerank, cắt theo token<br/>C2.4/C2.5/C2.6 nếu đạt cổng]
  B2 --> G{C1.3 Đủ bằng chứng?<br/>tất định trước, tách vế}
  G -->|thiếu| R0
  G -->|một phần| PART[Trả phần có nguồn + nói rõ phần thiếu]
  G -->|đủ| GEN[C1.4 Template nếu là dữ kiện<br/>không thì LLM có trích dẫn]
  GEN --> CHK{C1.5 Code kiểm: trích khớp chuỗi, số có nguồn, schema<br/>C2.2 detector làm tín hiệu}
  CHK -->|trượt| R0
  CHK -->|đạt| OUT[Trả lời + dòng công bố AI C0.8]
  OUT --> TR[C0.6 Vết: version, chunk ID, output nguyên văn]
  HUM --> TR
  R0 --> TR
  TR --> EV[C0.7 Đo theo tenant, hồi quy ≥3 lượt]
  classDef t0 fill:#ffd6d6,stroke:#a33;
  classDef t1 fill:#fff2c2,stroke:#a80;
  classDef t2 fill:#d8f0d8,stroke:#383;
  class N0,R0,A2,B1,TR,EV t0;
  class N1,N3,N4,A1,B2,G,GEN,CHK,HUM t1;
```

Đồ thị phụ thuộc (mũi tên chỉ "dựa vào"; nhóm T0 không dựa vào model nào):

```mermaid
graph BT
  subgraph T0[T0 Nền bắt buộc]
    C01[C0.1 Danh tính]; C02[C0.2 Kho có phiên bản]; C03[C0.3 Code nghiệp vụ]; C04[C0.4 Lọc trước]
    C05[C0.5 Kết thúc an toàn]; C06[C0.6 Vết]; C07[C0.7 Bộ đo]; C08[C0.8 Pháp lý]
  end
  subgraph T1[T1 Lõi chất lượng]
    C11[C1.1 Chuẩn hoá]; C12[C1.2 Truy hồi]; C13[C1.3 Đủ bằng chứng]; C14[C1.4 Sinh]
    C15[C1.5 Kiểm đầu ra]; C16[C1.6 Router luật]; C17[C1.7 Người duyệt]; C18[C1.8 Cache chính xác]
  end
  subgraph T2[T2 Mở rộng]
    C21[C2.1 Router học]; C22[C2.2 Detector]; C23[C2.3 Semantic gợi ý]; C24[C2.4 Full-text]
    C25[C2.5 Đa bước]; C26[C2.6 GraphRAG]; C27[C2.7 Ngữ cảnh LLM]; C28[C2.8 Tự động hoá]
    C29[C2.9 Tự host tất định]; C210[C2.10 Chọn chunk]
  end
  C03-->C01; C04-->C01; C04-->C02; C06-->C01; C07-->C06; C08-->C06; C12-->C02
  C12-->C04; C12-->C11; C13-->C12; C13-->C05; C14-->C13; C14-->C03; C15-->C14
  C15-->C03; C16-->C11; C16-->C05; C17-->C01; C17-->C06; C18-->C01; C18-->C02
  C18-->C11; C21-->C16; C21-->C06; C21-->C07; C22-->C15; C23-->C18; C24-->C12
  C24-->C04; C25-->C12; C25-->C13; C25-->C05; C26-->C12; C26-->C04; C27-->C12
  C28-->C15; C28-->C17; C28-->C06; C28-->C07; C29-->C06; C210-->C12; C210-->C07
```

## 6. Đặc tả từng thành phần

Mỗi thành phần ghi gọn theo 5 mục. Khi làm thật, chuyển thành một brief đầy đủ trong repo dự án. **Tier của tiêu đề** = mức bắt buộc; **fan-in trực tiếp / gián tiếp** = số thành phần ghi tên nó ở cột "Dựa vào" / số thành phần sụp theo khi nó hỏng.

### T0. Nền bắt buộc: không có thì không bật AI

**C0.1 Danh tính, phạm vi, hạn mức** · T0 · fan-in trực tiếp 5, gián tiếp 21 · không dựa vào gì
1. **User story:** As a quản trị hệ đa tenant, I want tenant, vai và mức dữ liệu được phép ra ngoài (M0–M3) lấy từ principal đã xác thực, để không câu trả lời nào lấy dữ liệu của tenant khác. Chuyện này đã xảy ra: EAIS từng có xác thực `-dev`; backend đa tenant có 23 lỗ thật.
2. **Pre-condition:** có nguồn xác thực thật (SSO/JWT); có danh mục vai khớp `policy.yaml`. *If unmet:* mọi yêu cầu trả 401/403, không có chế độ "dev" trên dữ liệu thật.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | token hợp lệ | tenant và vai lấy từ claim |
   | AC-02 (neg) | `tenant_id` trong body khác claim | bỏ qua body, ghi cảnh báo, 0 kết quả chéo |
   | AC-03 (neg) | vai có trong ACL kho nhưng không có trong `policy.yaml` | khởi động báo lỗi cấu hình (ca 12/16 vai) |
   | AC-04 | vượt hạn mức token hoặc chi phí của tenant | 429 kèm mã hạn mức |

4. **DoD:** test âm chéo tenant phá thử được; kiểm tĩnh "vai ACL ⊆ policy". Return: danh sách test theo tên + kết quả.
5. **Description:** N0. Tenant **không bao giờ** lấy từ thân request. Hạn mức gồm số request, token và tiền theo tenant. Out of scope: SSO của từng khách.
   - 5.1 Diagram (Work flow): khởi động kiểm cấu hình → request → xác thực → lấy claim, bỏ tenant trong body → kiểm quyền → hạn mức → đi tiếp, hoặc 401/403/429.

     ```mermaid
     flowchart LR
       BOOT[Khởi động] --> PC{Có nguồn xác thực thật, mọi vai của ACL kho nằm trong policy?}
       PC -- thiếu điều kiện --> X[Báo lỗi cấu hình, mọi request trả 401 hoặc 403, không có chế độ dev]
       PC -- đủ --> R[Request]
       R --> A{Token hợp lệ?}
       A -- không, hoặc lỗi xác thực --> E1[401]
       A -- có --> C[Tenant, vai, mức M0–M3 lấy từ claim]
       C --> B{tenant_id trong body khác claim?}
       B -- khác --> W[Bỏ qua body, ghi cảnh báo]
       B -- không --> P{Vai được làm thao tác này?}
       W --> P
       P -- không --> E2[403 và ghi vết]
       P -- có --> Q{Còn hạn mức?}
       Q -- hết --> E3[429 kèm mã hạn mức]
       Q -- còn --> OK[Đi tiếp, tenant gắn vào mọi truy vấn]
     ```

**C0.2 Kho tri thức có phiên bản, vòng đời, ACL** · T0 · fan-in trực tiếp 3, gián tiếp 14 · không dựa vào gì
1. **User story:** As a người phụ trách nội dung của tenant, I want mỗi tài liệu có chủ, phiên bản, ngày hiệu lực, trạng thái (nháp, hiệu lực, hết hiệu lực, bị thay thế) và ACL ngay từ lúc nạp, để bot không trả lời theo văn bản đã hết hiệu lực.
   - Bằng chứng: luật thuế Pháp, RAG chỉ có kho văn bản hiện hành đạt 2,7%, kho có phiên bản và lọc theo hiệu lực đạt 98,3% (KS).
   - Có tài liệu lỗi thời trong ngữ cảnh làm độ chính xác giảm ≥20% (KS).
2. **Pre-condition:** mỗi nguồn có một chủ; quy ước số hiệu văn bản. *If unmet:* tài liệu thiếu trường bắt buộc mang trạng thái `FAILED`, không vào chỉ mục; không có giá trị mặc định âm thầm.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | nạp bản mới của một văn bản | bản cũ chuyển `superseded`, vẫn tra được theo ngày |
   | AC-02 (neg) | hỏi tình huống ngày X | không trả chunk của bản chưa có hoặc đã hết hiệu lực ở ngày X |
   | AC-03 (neg) | tài liệu không có ACL | không vào chỉ mục |
   | AC-04 | sau mỗi lần nạp | số chunk = số vector = số mục lexical; lệch thì `FAILED` |

4. **DoD:** đếm khớp 3 bên trên mọi tài liệu; test hai phiên bản cùng số hiệu. Return: bảng tài liệu theo trạng thái.
5. **Description:** Giai đoạn 0 + bước nạp A–I của chủ máy. Bảng giữ nguyên khối; cấu trúc tới Điều > Khoản > Điểm. Out of scope: soạn lại nội dung của khách.
   - 5.1 Diagram (Work flow): đăng ký nguồn → parse → kiểm trường → chunk → embed + lexical **trong cùng transaction** → đếm khớp → `READY` hoặc `FAILED`.

     ```mermaid
     flowchart LR
       S[Đăng ký nguồn: chủ, số hiệu, phiên bản, hiệu lực, ACL] --> V{Đủ trường bắt buộc?}
       V -- thiếu điều kiện: thiếu chủ, số hiệu hoặc ACL --> F1[FAILED: thiếu trường, không vào chỉ mục, không điền mặc định]
       V -- đủ --> P[Parse, kiểm trường, chunk]
       P -- lỗi parse hoặc chunk --> F3[FAILED: lỗi parse, không vào chỉ mục]
       P --> T[Embed và lexical trong cùng transaction]
       T -- lỗi hoặc hết giờ --> F2[FAILED và rollback]
       T --> K{Đếm chunk = vector = lexical?}
       K -- lệch --> F2
       K -- khớp --> R[READY, bản cũ thành SUPERSEDED, vẫn tra được theo ngày]
     ```

**C0.3 Logic nghiệp vụ bằng code + validator** · T0 · fan-in trực tiếp 2, gián tiếp 4
1. **User story:** As a khách thực hiện giao dịch hoặc tra số liệu, I want mọi phép tính, điều kiện và hành động do code chạy, còn LLM chỉ bóc tham số, để không có con số hay hành động do model tự nghĩ ra.
   - Bằng chứng: agent tự lái thành công dưới 50%, và dưới 25% nếu yêu cầu đúng cả 8/8 lần chạy (tau-bench, KS).
2. **Pre-condition:** nghiệp vụ đã có SOP hay cây quyết định viết ra; API hoặc DB cho từng thao tác. *If unmet:* nhánh nghiệp vụ không mở, câu hỏi chuyển người.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | câu "hoàn tiền đơn 123" | JSON `{intent, order_id:123}` → validator thấy đơn có thật và thuộc user → code chạy |
   | AC-02 (neg) | `order_id` không thuộc user | từ chối, không gọi API |
   | AC-03 (neg) | JSON thiếu trường | hỏi lại đúng trường thiếu |
   | AC-04 | hành động có tác dụng phụ | đọc lại tham số cho user xác nhận trước khi chạy |

4. **DoD:** đo exact-match theo trường và pass^k trên bộ câu; 0 hành động đi mà không qua validator. Return: tỉ lệ theo trường.
5. **Description:** N5a. Schema đúng 100% không có nghĩa là giá trị đúng (OpenAI tự ghi), nên validator phải kiểm theo nghiệp vụ. Out of scope: nghiệp vụ chưa có SOP.
   - 5.1 Diagram (Work flow): có SOP? → LLM bóc JSON (strict) → validator nghiệp vụ → xác nhận nếu có tác dụng phụ → code chạy → kết quả đi template.

     ```mermaid
     flowchart LR
       Q[Câu hỏi] --> PC{Nghiệp vụ có SOP, có API hoặc DB cho thao tác này?}
       PC -- thiếu điều kiện --> HP[Không mở nhánh nghiệp vụ, chuyển người]
       PC -- có --> L[LLM bóc JSON theo schema strict]
       L -- lỗi parse hoặc thiếu trường --> A[Hỏi lại đúng trường thiếu]
       L --> V{Validator nghiệp vụ đạt?}
       V -- không, ví dụ đơn không thuộc user --> D[Từ chối, không gọi API]
       V -- đạt --> X{Có tác dụng phụ?}
       X -- có --> U{Người dùng xác nhận tham số được đọc lại?}
       U -- không xác nhận --> N[Huỷ, không chạy]
       U -- xác nhận --> C[Code tính và chạy]
       X -- không --> C
       C -- lỗi hoặc hết giờ --> E[Câu kết thúc của C0.5, ghi vết]
       C --> T[Kết quả đi template]
     ```

**C0.4 Lọc trước theo tenant, ACL, hiệu lực** · T0 · fan-in trực tiếp 3, gián tiếp 11
1. **User story:** As a tenant, I want filter quyền và hiệu lực đặt **bên trong từng nhánh truy hồi** (dense, lexical, graph, cache) trước khi xếp hạng, để chunk trái phép không bao giờ đi tới reranker, LLM hay log.
   - Các bẫy đã biết: quên filter ở một nhánh con; IDF dùng chung giữa các tenant (mặc định của Qdrant); coi namespace là ranh giới bảo mật.
2. **Pre-condition:** C0.1, C0.2. *If unmet:* không truy hồi.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | mỗi nhánh truy hồi | nhận cùng một filter từ một hàm dựng duy nhất |
   | AC-02 (neg) | gieo tài liệu đánh dấu ở tenant B, hỏi từ A | 0 kết quả, kể cả trong ứng viên trước rerank |
   | AC-03 (neg) | post-filter | cấm (kiểm tĩnh) |

4. **DoD:** đột biến "bỏ filter ở nhánh lexical" → AC-02 đỏ. Return: kết quả bộ dò rò.
5. **Description:** dùng pre-filter, không dùng post-filter. BM25/IDF tính theo tenant. Out of scope: thuật toán xếp hạng (C1.2).
   - 5.1 Diagram (Work flow): principal → filter → (dense ‖ lexical ‖ khác) → trộn.

     ```mermaid
     flowchart LR
       P[Principal từ C0.1] --> F[Dựng filter: tenant, ACL, trạng thái, hiệu lực]
       F --> B{Filter thiếu thành phần nào?}
       B -- thiếu điều kiện: thiếu principal hoặc thành phần filter --> E[Từ chối truy hồi, ghi vết]
       B -- không --> D[Dense có filter]
       B -- không --> L[Lexical có filter, IDF theo tenant]
       B -- không --> O[Stats, graph, cache có filter]
       D --> M[Trộn, không post-filter]
       L --> M
       O --> M
       M -- một nhánh lỗi hoặc hết giờ --> DG[Trộn các nhánh còn lại, cờ degraded]
       M --> OUT[Ứng viên đã lọc quyền]
       DG --> OUT
     ```

**C0.5 Kết thúc an toàn, không fallback âm thầm** · T0 · fan-in trực tiếp 3, gián tiếp 8
1. **User story:** As a người dùng, I want mọi nhánh lỗi kết thúc bằng một câu cố định ("chưa có thông tin…", "chuyển nhân viên…"), và mọi lần hệ chạy giảm năng lực đều mang cờ `degraded`, để không bao giờ nhận câu trả lời đoán trong im lặng.
   - Ca đã gặp: khoảng 13 giờ mất phần tra tài liệu mà không ai biết; embedder giả của C-1.
2. **Pre-condition:** danh mục câu kết thúc đã duyệt theo tenant. *If unmet:* dùng câu mặc định của hệ.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | thiếu thư viện, thiếu khoá, nhà cung cấp trả 4xx hoặc hết tiền | cảnh báo + `degraded=true` + câu kết thúc |
   | AC-02 (neg) | retriever trả rỗng | không gọi LLM viết; trả câu "chưa có thông tin" |
   | AC-03 | 9 nhánh kết thúc | đủ, đếm được theo nhánh |

   9 nhánh kết thúc: trả lời, trả lời một phần, hỏi lại, thiếu bằng chứng, ngoài phạm vi, không có quyền, lỗi hệ, chuyển người, hết hạn mức.
4. **DoD:** phá thử từng nguồn lỗi một lần. Return: bảng nhánh kết thúc + số đếm.
5. **Description:** nguyên tắc "không fallback âm thầm" của chủ máy. Out of scope: lời văn của từng câu kết thúc.
   - 5.1 Diagram (Work flow): lượt kết thúc ở chốt bất kỳ → phân loại vào 9 nhánh → câu kết thúc của tenant, hoặc câu mặc định → vết đếm theo nhánh.

     ```mermaid
     flowchart LR
       X[Lượt hỏi kết thúc ở một chốt] --> C{Phân loại vào 1 trong 9 nhánh}
       C -- trả lời hoặc trả lời một phần --> A[Giao, phần thiếu nói rõ]
       C -- hỏi lại --> Q[Câu hỏi lại]
       C -- thiếu bằng chứng hoặc ngoài phạm vi --> I[Câu chưa có thông tin hoặc ngoài phạm vi, không gọi LLM viết]
       C -- không có quyền hoặc hết hạn mức --> P[Câu từ chối kèm mã]
       C -- lỗi hệ --> B[Câu xin lỗi cố định và mã lỗi, cờ degraded]
       C -- chuyển người --> H[Chuyển người]
       Q --> S{Tenant có bộ câu kết thúc đã duyệt?}
       I --> S
       P --> S
       B --> S
       H --> S
       S -- thiếu điều kiện --> D[Dùng câu mặc định của hệ]
       S -- có --> T[Dùng câu của tenant]
       A --> V[Vết: nhánh kết thúc, cờ degraded, đếm theo nhánh]
       D --> V
       T --> V
     ```

**C0.6 Vết có phiên bản** · T0 · fan-in trực tiếp 6, gián tiếp 7
1. **User story:** As a người kiểm toán hoặc người xử lý khiếu nại, I want mỗi câu trả lời có vết gồm version bundle (model snapshot, API version, prompt, index, policy), chunk ID, quyết định ở từng chốt, **output nguyên văn** và người duyệt, để tái hiện được chuyện đã xảy ra.
   - Lý do: không chạy lại để ra đúng kết quả cũ được, vì ở `temperature=0` vẫn ra 80/1.000 bản khác nhau (KS).
2. **Pre-condition:** kho log có hạn lưu và quyền đọc. *If unmet:* **không giao câu trả lời** (N10).
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | một câu trả lời bất kỳ | tra ra đủ các trường của vết |
   | AC-02 (neg) | ghi vết lỗi | câu trả lời không được giao |
   | AC-03 | dữ liệu cá nhân trong vết | được che hoặc mã hoá theo PDPL |

4. **DoD:** test "tắt kho log thì không có câu trả lời". Return: mẫu vết.
5. **Description:** đầu vào cho C0.7, C2.1 (nhãn shadow), C2.8. Out of scope: dashboard.
   - 5.1 Diagram (Work flow): mỗi chốt ghi sự kiện → gom theo request ID → lưu → mới giao.

     ```mermaid
     flowchart LR
       S[Mỗi chốt ghi sự kiện] --> PC{Kho log sẵn sàng, có hạn lưu và quyền đọc?}
       PC -- thiếu điều kiện --> N[Không giao câu trả lời, báo lỗi]
       PC -- có --> G[Gom theo request ID, kèm phiên bản prompt, cấu hình, model, kho, chunk, output nguyên văn]
       G --> PD[Che hoặc mã hoá dữ liệu cá nhân theo PDPL]
       PD --> W{Ghi vết thành công?}
       W -- lỗi ghi hoặc hết giờ --> N
       W -- có --> D[Giao câu trả lời]
     ```

**C0.7 Bộ đo, golden set, cổng hồi quy** · T0 · fan-in trực tiếp 3, gián tiếp 3 · cổng nghiệm thu của mọi T1 và T2
1. **User story:** As a kỹ sư đổi model, prompt hay index, I want một golden set khoá trong git trước khi chạy, chấm bằng nhãn span hoặc trang, ở cùng ngân sách token, ≥3 lượt, so theo cặp, để mỗi thay đổi có số đo tin được.
   - Ca đã gặp:
     - C-1: nhãn sửa sau khi có dự đoán (86% trên bộ đã sửa nhãn; bộ khác giữ nhãn gốc chỉ 50%);
     - câu do agent soạn đạt 73% so với 14% của câu thật;
     - RAGAS của ragbot v1 bị kẹp NaN thành 1.0.
2. **Pre-condition:** mỗi tenant có ≥30 câu thật đã băm, tách bộ phát triển và bộ giữ lại; có lớp câu: bảng, Điều/Khoản, mã định danh, nhiều vế, không có đáp án, không dấu. *If unmet:* thay đổi chỉ được chạy bóng.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | một thay đổi | báo theo lớp câu, kèm khoảng tin cậy, token ngữ cảnh mỗi câu, và nhánh nền đơn giản nhất |
   | AC-02 (neg) | judge cùng họ với generator, hoặc chỉ 1 lượt | báo cáo bị đánh `KHONG-DAT` |
   | AC-03 | test rò chéo tenant | nằm trong bộ hồi quy |

4. **DoD:** biết rõ cỡ mẫu nào thấy được chênh bao nhiêu: 100–200 câu chỉ thấy chênh khoảng 10 điểm, so theo cặp. Return: bảng so có CI.
5. **Description:** giám khảo LLM được hiệu chỉnh như một bộ phân loại (precision và recall của lớp FAIL, kappa, ≥150 nhãn người). Out of scope: chọn công cụ eval cụ thể.
   - 5.1 Diagram (Work flow): thay đổi → chạy bộ hồi quy 3 lượt → so cặp → cổng → merge hoặc chặn.

     ```mermaid
     flowchart LR
       T[Thay đổi code, prompt, model hoặc kho] --> PC{Có golden set ≥30 câu thật mỗi tenant, đã khoá, đủ lớp câu?}
       PC -- thiếu điều kiện --> SH[Chỉ chạy bóng, không lên luồng thật]
       PC -- có --> R[Chạy bộ hồi quy khoá trước, 3 lượt]
       R -- lỗi, hết giờ hoặc 0 ca chạy --> B[Chặn merge]
       R --> J{Judge khác họ generator và đủ 3 lượt?}
       J -- không --> K[Báo cáo KHONG-DAT]
       K --> B
       J -- có --> S[So cặp với bản trước và nhánh nền, theo lớp câu, có CI]
       S --> G{Qua cổng?}
       G -- không --> B
       G -- có --> M[Merge]
     ```

**C0.8 Pháp lý tối thiểu** · T0 · lá của T0
1. **User story:** As a pháp chế, I want dòng công bố "bạn đang trao đổi với trợ lý AI" do code chèn, mỗi use case có phiếu tự phân loại rủi ro, và quy trình báo sự cố, để đáp ứng Luật AI 134/2025/QH15 (hiệu lực 01/03/2026).
   - Bằng chứng: tòa trong vụ Air Canada xử doanh nghiệp chịu trách nhiệm cho lời bot nói.
2. **Pre-condition:** có người chịu trách nhiệm pháp lý của tenant. *If unmet:* không triển khai cho tenant đó.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | lượt đầu của mọi hội thoại | có dòng công bố (code chèn, không do model) |
   | AC-02 (neg) | use case thuộc danh mục rủi ro cao (ví dụ cấp tín dụng tự động, QĐ 33/2026) | chặn tự động hoá, bắt buộc C1.7 |
   | AC-03 | sự cố | mốc 72 giờ / 5 ngày làm việc / 15 ngày theo NĐ 142/2026 (mới đọc bài giới thiệu, chưa đọc toàn văn) |

4. **DoD:** checklist theo tenant. Return: phiếu phân loại.
5. **Description:** hạn tuân thủ cho hệ chạy từ trước: 01/03/2027, hoặc 01/09/2027 với tài chính, y tế, giáo dục. Phải đọc toàn văn trước khi khoá quy trình. Out of scope: tư vấn luật.
   - 5.1 Diagram (Work flow): phân loại use case → dòng công bố → vết → quy trình sự cố.

     ```mermaid
     flowchart LR
       TN[Tenant] --> PC{Có người chịu trách nhiệm pháp lý?}
       PC -- thiếu điều kiện --> X[Không triển khai cho tenant này]
       PC -- có --> U{Phân loại use case theo rủi ro}
       U -- cấm hoặc chưa phân loại --> X2[Không bật use case]
       U -- rủi ro cao --> H[Không tự động hoá, bắt buộc C1.7]
       U -- còn lại --> D[Code chèn dòng công bố AI]
       H --> D
       D -- chèn lỗi --> S[Không giao lượt đầu, báo lỗi]
       D --> V[Vết đủ để giải trình]
       V --> I{Có sự cố?}
       I -- có --> P[Quy trình sự cố, báo trong hạn luật định]
       I -- không --> OK[Vận hành]
     ```

### T1. Lõi chất lượng: quyết định câu trả lời đúng và đủ

**C1.1 Chuẩn hoá đầu vào tiếng Việt** · T1 · fan-in trực tiếp 3, gián tiếp 15
1. **User story:** As a người dùng gõ không dấu hay viết tắt, I want câu hỏi được chuẩn hoá (NFC, khôi phục dấu đi kèm bản gốc, tách số hiệu "59/2020/QH14" ra trước khi tách từ), để không bị trả lời kém chỉ vì thiếu dấu.
   - Bằng chứng: bỏ dấu làm macro-F1 phân loại sụt 9,5–15,5 điểm (KS, preprint); underthesea cắt vụn số hiệu văn bản.
2. **Pre-condition:** từ điển số hiệu, đơn vị. *If unmet:* giữ nguyên câu gốc, không đoán.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | bộ biến thể không dấu, typo, teencode của cùng câu | ra cùng đáp án với bản gốc |
   | AC-02 (neg) | khôi phục dấu không chắc | dùng cả hai bản, không ghi đè bản gốc |

4. **DoD:** đo trên bộ biến thể. Return: tỉ lệ khớp.
5. **Description:** N1; thứ tự định danh: ID rõ ràng > mapping > xác suất > hỏi lại. Out of scope: sửa chính tả câu trả lời.
   - 5.1 Diagram (Work flow): câu → NFC → nhận số hiệu, đơn vị → khôi phục dấu (song song) → tách từ.

     ```mermaid
     flowchart LR
       Q[Câu] --> N[NFC]
       N --> PC{Có từ điển số hiệu và đơn vị?}
       PC -- thiếu điều kiện --> G[Giữ nguyên câu gốc, không đoán]
       PC -- có --> S[Nhận số hiệu văn bản, tiền, đơn vị, ngày]
       S -- không nhận được --> K[Giữ nguyên chuỗi, gắn cờ]
       S --> A[Khôi phục dấu, chạy song song bản gốc]
       A -- lỗi hoặc không chắc --> B[Dùng cả hai bản, không ghi đè bản gốc]
       G --> T[Tách từ]
       K --> T
       A --> T
       B --> T
       T --> O[Câu chuẩn và thực thể đã chuẩn]
     ```

**C1.2 Truy hồi một lượt mạnh** · T1 · fan-in trực tiếp 6, gián tiếp 10 (lõi của T1)
1. **User story:** As a người hỏi tra cứu tài liệu, I want hệ lấy đúng đoạn chứa đáp án ở top-k:
   - chunk theo cấu trúc (Điều/Khoản/Điểm đủ cấp, bảng nguyên khối), embed đường dẫn + **toàn văn**;
   - hybrid dense + BM25 đã tách từ;
   - rerank, rồi cắt theo ngân sách token;

   để câu trả lời có nguyên liệu đúng. Bằng chứng: chỉ đổi retriever đã cho +14,2 điểm (ĐL); embed bản tóm tắt bị bác (Anthropic).
2. **Pre-condition:** C0.2, C0.4, C1.1; golden set có nhãn span. *If unmet:* thiếu filter của C0.4 thì không truy hồi (luật của C0.4); thiếu chỉ mục lexical hoặc bộ tách từ thì chỉ chạy dense, ghi `degraded`; chưa có golden set thì trộn bằng RRF, chưa chỉnh trọng số.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | ở cùng ngân sách token | Recall@k ≥ nhánh nền (cửa sổ cố định + dense + BM25) |
   | AC-02 (neg) | câu tra mã định danh ("Thông tư 09/2020") | phải vào top-k; trượt thì BM25 hỏng |
   | AC-03 | có báo "fusion tax" | đếm số truy vấn bị tụt so với retriever đơn mạnh hơn |

4. **DoD:** chạy lưới 2 × 4 (chunk × truy hồi) của báo cáo RAG. Return: bảng theo lớp câu.
5. **Description:** chưa có tập eval thì trộn bằng RRF; có rồi thì chuyển sang convex đã chuẩn hoá. Rerank bge-reranker-v2-m3 trên vài chục đến khoảng 150 ứng viên. **Không** dùng ngưỡng 0,5 trên logit. Out of scope: agentic (C2.5).
   - 5.1 Diagram (Work flow): câu → filter (C0.4) → dense ‖ BM25 → trộn → rerank → cắt token.

     ```mermaid
     flowchart LR
       Q[Câu đã chuẩn] --> F{Có filter từ C0.4?}
       F -- thiếu điều kiện: không có filter --> X0[Không truy hồi, câu kết thúc của C0.5]
       F -- có --> L{Lexical và bộ tách từ sẵn sàng?}
       L -- thiếu điều kiện --> DO[Chỉ dense, cờ degraded]
       L -- có --> H[Dense và BM25 song song, trộn RRF]
       H -- BM25 lỗi hoặc hết giờ --> DO
       H --> R{Reranker sẵn sàng?}
       DO --> R
       R -- có --> RR[Rerank]
       R -- không, lỗi hoặc hết giờ --> DG[Cờ degraded, giữ thứ tự trộn]
       RR --> K[Cắt theo ngân sách token]
       DG --> K
       K --> E{0 chunk?}
       E -- có --> X[Sang C1.3 với kết luận thiếu]
       E -- không --> O[Ngữ cảnh]
     ```

**C1.3 Kiểm đủ bằng chứng** · T1 · fan-in trực tiếp 2, gián tiếp 5
1. **User story:** As a tenant, I want hệ kiểm câu hỏi đã có đủ bằng chứng chưa, tất định trước rồi mới tới model, tách câu nhiều vế, có lối trả một phần. Mục tiêu: bớt từ chối oan mà không lọt câu bịa.
   - Số của chủ máy: Jev chặn oan 6 câu hai ý; `missingSections` chặn oan 0/94 và bắt đủ 18/18 đột biến; một luật phủ quá rộng làm 39/145 câu bị chặn oan.
2. **Pre-condition:** C1.2, C0.5. *If unmet:* thiếu bằng chứng → câu kết thúc, không đoán.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | câu hai vế, nguồn đủ một vế | trả vế có nguồn + nói rõ vế thiếu |
   | AC-02 (neg) | hỏi một mục không tồn tại | `missingSections` chặn, không gọi LLM viết |
   | AC-03 | theo từng loại câu | đo đồng thời tỉ lệ từ chối oan và tỉ lệ lọt |

4. **DoD:** từ chối oan theo loại câu giảm so với số nền. Return: bảng theo loại câu.
5. **Description:** N6. Đây là phán đoán **nghĩa** (`evidence_sufficiency`), ngưỡng điểm không làm được: điểm câu bẫy 8,3–23,4 chồng lên điểm câu đúng 4,8–48,3. Tín hiệu model ("sufficient context", Google +2–10%) là tầng thứ hai. Out of scope: viết lại câu hỏi để truy hồi lại (C2.5).
   - 5.1 Diagram (Work flow): tách vế → kiểm tất định từng vế → tín hiệu nghĩa → đủ / một phần / thiếu.

     ```mermaid
     flowchart LR
       Q[Câu và ngữ cảnh] --> PC{Có ngữ cảnh từ C1.2 và bộ câu kết thúc của C0.5?}
       PC -- thiếu điều kiện --> R[Từ chối có lý do, không đoán]
       PC -- có --> S[Tách vế]
       S --> D[Kiểm tất định từng vế: thực thể, số, mục]
       D -- timeout hoặc lỗi --> R
       D -- mục không tồn tại --> R
       D --> M[Tín hiệu nghĩa nếu cần]
       M --> V{Kết luận}
       V -- đủ --> G[Sang C1.4]
       V -- một phần --> P[Trả phần có, nói rõ phần thiếu]
       V -- thiếu --> R
     ```

**C1.4 Sinh câu trả lời: template trước, LLM có trích dẫn** · T1 · fan-in trực tiếp 1, gián tiếp 3
1. **User story:** As a người dùng, I want đáp án là dữ kiện hay trường thì đi template (câu chữ giống nhau 100/100), còn lại thì LLM trích nguyên văn trước rồi viết, mỗi khẳng định có `[Nguồn N]`. Mục tiêu: nhất quán ở chỗ cần nhất quán, có nguồn ở chỗ phải diễn đạt.
2. **Pre-condition:** C1.3 cho "đủ"; template đã duyệt; model ghim snapshot và API version. *If unmet:* không có template thì đi LLM; model chưa ghim snapshot và API version thì không đi LLM; LLM lỗi, hết giờ hoặc trả rỗng thì câu kết thúc theo C0.5 (câu cố định, cờ `degraded`). Không ghép đoạn nguồn thay cho câu trả lời: câu trích nguyên văn cũng do LLM chọn, nên LLM lỗi thì không có câu trích nào đã qua bước này.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | câu đi template | 0 lời gọi LLM viết |
   | AC-02 (neg) | không tham số nào được đặt temperature trên model không hỗ trợ | không lỗi 400 (Anthropic gỡ tham số từ API `2026-10-21`) |
   | AC-03 | câu pháp lý | giữ cấu trúc Điều → Khoản → Điểm |

4. **DoD:** đo tỉ lệ quyết định bị lật khi hỏi lặp 20 lần. Không đo "giống từng chữ" cho phần LLM viết. Return: tỉ lệ lật.
5. **Description:** N7, prompt luật của C-1 (trích nguyên văn, câu từ chối cố định, nêu hai phía khi nguồn mâu thuẫn). Chế độ trả lời đặt theo tenant. Out of scope: giọng văn thương hiệu.
   - 5.1 Diagram (Work flow): có template? → điền : (trích nguyên văn → viết có trích dẫn).

     ```mermaid
     flowchart LR
       I[Ý định và bằng chứng, C1.3 cho đủ] --> T{Có template đã duyệt?}
       T -- có --> F[Code điền template]
       T -- không --> PC{Model đã ghim snapshot và API version?}
       PC -- thiếu điều kiện --> K[Câu kết thúc của C0.5, cờ degraded]
       PC -- có --> Q[LLM trích nguyên văn câu đỡ]
       Q -- lỗi, hết giờ hoặc rỗng --> K
       Q --> L[LLM viết có trích dẫn, giữ Điều, Khoản, Điểm]
       L -- lỗi, hết giờ hoặc rỗng --> K
       F --> O[Sang C1.5]
       L --> O
     ```

**C1.5 Kiểm đầu ra bằng code** · T1 · fan-in trực tiếp 2, gián tiếp 2
1. **User story:** As a tenant, I want code kiểm mỗi câu trích có đúng là **chuỗi con** của nguồn được dẫn, mỗi con số trong câu trả lời nằm trong tập số của bằng chứng hoặc tool (S9), và schema hợp lệ, để chặn bịa bằng phép kiểm tất định thay vì nhờ model tự giác.
2. **Pre-condition:** C1.4 trả về câu trích + ID nguồn. *If unmet:* không giao câu trả lời có trích dẫn.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | câu trích lệch 1 ký tự so với nguồn | bị chặn |
   | AC-02 (neg) | số "của khách" không có trong bằng chứng | bị chặn (đột biến đổi số → đỏ) |
   | AC-03 | câu trả lời hợp lệ | 100% câu trích khớp |

4. **DoD:** bộ đột biến (đổi số, đổi tên, bịa nguồn). Return: tỉ lệ bắt.
5. **Description:** N8, phần tất định. Detector (C2.2) chỉ là tín hiệu phụ. Out of scope: chấm văn phong.
   - 5.1 Diagram (Work flow): tách khẳng định → khớp trích → khớp số → schema → đạt hoặc chặn.

     ```mermaid
     flowchart LR
       A[Câu trả lời từ C1.4] --> TP{Câu đi template?}
       TP -- có --> N
       TP -- không --> PC{Có câu trích kèm ID nguồn?}
       PC -- thiếu điều kiện --> B[Chặn: không giao, câu kết thúc của C0.5, ghi vết]
       PC -- có --> C[Tách khẳng định]
       C -- lỗi hoặc hết giờ --> B
       C --> Q{Trích dẫn khớp chuỗi trong nguồn?}
       Q -- không --> B
       Q -- có --> N{Mọi số có nguồn?}
       N -- không --> B
       N -- có --> S{Đúng schema?}
       S -- không --> B
       S -- có --> OK[Giao]
     ```

**C1.6 Định tuyến luật trước + 3 vùng** · T1 · fan-in trực tiếp 1, gián tiếp 1
1. **User story:** As a chủ sản phẩm, I want định tuyến bằng luật tất định trước, chia 3 vùng (tự xử lý / hỏi lại / chuyển người), ngưỡng suy từ tỉ lệ chi phí, để không cần model ở chỗ luật đã đủ.
   - Số của chủ máy: luật B1 đạt 23/30 với 0 lời gọi model, Jev 24/30; hai khoảng tin cậy chồng nhau.
2. **Pre-condition:** danh mục intent + nhãn "khác"; C1.1. *If unmet:* mọi câu đi vùng "hỏi lại" hoặc "chuyển người".
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | ngưỡng | suy từ P(đúng) > 1 − C_người/C_sai; ví dụ câu sai đắt gấp 10 lần chuyển người thì ngưỡng 0,90; có dải chết |
   | AC-02 (neg) | câu ngoài mọi luật | không ép vào intent gần nhất; vào "khác" |
   | AC-03 | phiếu ngưỡng | ghi model, ngày, n |

4. **DoD:** đo trên ≥ vài trăm câu có nhãn trước khi so với C2.1. Return: ma trận nhầm lẫn.
5. **Description:** N4 phần luật. Out of scope: router học (C2.1).
   - 5.1 Diagram (Work flow): câu → luật → (khớp → nhánh) / (không khớp → nhãn "khác" → C2.1 nếu bật, không thì hỏi lại). Router học chia 3 vùng: chắc → nhánh, xám → hỏi lại, thấp → chuyển người.

     ```mermaid
     flowchart LR
       Q[Câu đã chuẩn] --> PC{Có danh mục intent và nhãn khác?}
       PC -- thiếu điều kiện --> HP[Mọi câu đi hỏi lại hoặc chuyển người]
       PC -- có --> L{Luật khớp?}
       L -- khớp --> N[Nhánh theo luật: nghiệp vụ, tài liệu hoặc người]
       L -- không khớp, vào nhãn khác --> E{C2.1 đang bật?}
       E -- có --> RL[Router học, ba vùng]
       E -- không --> H[Hỏi lại cho rõ]
       RL -- lỗi hoặc hết giờ --> H
       RL -- vùng chắc --> N
       RL -- vùng xám --> H
       RL -- vùng thấp --> P[Chuyển người]
     ```

**C1.7 Người duyệt hành động rủi ro cao** · T1 · fan-in trực tiếp 1, gián tiếp 1
1. **User story:** As a nhân viên vận hành, I want AI soạn nháp kèm link nguồn, còn người bấm duyệt, với mọi hành động rủi ro cao (hoàn tiền, chốt đơn, văn bản pháp lý), để sai sót của model không thành hành động thật.
2. **Pre-condition:** C0.1, C0.6; hàng chờ duyệt. *If unmet:* hành động rủi ro cao không có đường tự động.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | duyệt | gắn băm của nháp; sửa nháp thì phải duyệt lại |
   | AC-02 (neg) | người duyệt "bấm cho qua" quá nhanh | ghi cờ automation bias, lấy mẫu kiểm lại |

4. **DoD:** tỉ lệ sửa nháp theo nhánh. Return: số đo.
5. **Description:** N9. Out of scope: giao diện duyệt.
   - 5.1 Diagram (Work flow): nháp → hàng chờ → duyệt có băm → thực thi → vết.

     ```mermaid
     flowchart LR
       D[Nháp hành động kèm link nguồn] --> PC{Có hàng chờ duyệt, danh tính C0.1, vết C0.6?}
       PC -- thiếu điều kiện --> MN[Không có đường tự động, nhân viên làm tay]
       PC -- có --> Q[Hàng chờ]
       Q -- quá hạn --> R[Huỷ và ghi vết]
       Q --> A{Người duyệt}
       A -- từ chối --> R
       A -- sửa nháp --> D
       A -- duyệt quá nhanh --> AB[Ghi cờ automation bias, đưa vào mẫu kiểm lại]
       AB --> X
       A -- duyệt, kèm băm nội dung --> X{Băm còn khớp lúc chạy?}
       X -- không, nháp đã đổi --> Q
       X -- có --> E[Thực thi]
       E -- lỗi hoặc hết giờ --> F[Báo người duyệt, không tự thử lại]
       E --> V[Ghi vết]
       F --> V
     ```

**C1.8 FAQ đã duyệt, cache chính xác** · T1 · fan-in trực tiếp 1, gián tiếp 1
1. **User story:** As a tenant, I want câu hỏi lặp lại được trả từ kho đáp án đã duyệt, khoá bằng (câu đã chuẩn hoá, tenant, phạm vi quyền, version tài liệu/prompt/model) và tự hết hạn khi tài liệu đổi, để câu trả lời giống nhau mà không đem nhầm câu của người khác.
2. **Pre-condition:** C0.1, C0.2, C1.1. *If unmet:* không cache.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | cùng câu, cùng scope, cùng version | trả đúng câu trả lời đã lưu |
   | AC-02 (neg) | hai `connect_id`, cùng câu "chi tiết", lịch sử khác nhau | hai câu trả lời khác nhau (ca nghi ngờ ở ragbot) |
   | AC-03 (neg) | tài liệu nguồn đổi version | mục cache cũ hết hiệu lực |

4. **DoD:** lỗi trong vùng trả ngay ≤ mục tiêu, có cận 95%. Return: hit rate + lỗi.
5. **Description:** N3. Không cache nội dung cá nhân hoá hay có tác dụng phụ (theo khuyến nghị của Microsoft). Out of scope: semantic cache (C2.3).
   - 5.1 Diagram (Work flow): khoá → tra → trúng và còn hạn ? trả : đi tiếp.

     ```mermaid
     flowchart LR
       Q[Câu đã chuẩn] --> PC{Có principal C0.1 và phiên bản kho C0.2?}
       PC -- thiếu điều kiện --> N[Không cache, đi tiếp luồng chính]
       PC -- có --> P{Câu cá nhân hoá, phụ thuộc lịch sử hoặc có tác dụng phụ?}
       P -- có --> N
       P -- không --> K[Khoá: tenant, quyền, câu, phiên bản kho, prompt, model]
       K -- lỗi hoặc hết giờ đọc cache --> N
       K --> T{Trúng và còn hạn?}
       T -- có --> R[Trả đáp án đã duyệt]
       T -- phiên bản kho đã đổi --> I[Xoá mục cũ]
       I --> N[Đi tiếp luồng chính]
       T -- không --> N
     ```

### T2. Mở rộng: phụ thuộc thấp, chỉ bật khi số đo đòi

Mọi thành phần T2 có chung pre-condition: C0.6 và C0.7 đã chạy, có nhánh nền đo trên cùng đầu vào, có cờ tắt. *If unmet:* không bật. Chung DoD: phiếu đo gồm model, ngày, n, so cặp ≥3 lượt, McNemar hoặc bootstrap, và đường lui đã thử. Return: `KET-LUAN: DAT|KHONG-DAT` kèm phiếu.

**C2.1 Router học (encoder tiếng Việt fine-tune, Kev)**
1. **User story:** As a chủ sản phẩm, I want một encoder (PhoBERT, ViSoBERT) fine-tune và temperature-scale thay luật ở những intent mà luật yếu, để tăng độ đúng với độ trễ cỡ mili giây.
   - Bằng chứng: với tiếng Việt, encoder nhỏ fine-tune thường hơn LLM zero-shot hoặc few-shot 5–25 điểm F1/accuracy. Số này là tổng hợp của ghi chú nghiên cứu `du-lieu/nghien-cuu-20261123/do-tin-cay-ai-doanh-nghiep/vietnamese_specifics.md:104`, không có trong hai báo cáo. RoBERTa chạy 2,4 ms so với 981 ms của LLM (preprint).
2. **Pre-condition:** ≥ vài trăm nhãn từ chế độ shadow; C1.6 làm nền.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | so với C1.6 và với encoder | giảm ≥30% lỗi so với cả hai (cổng của chủ máy), ≥3 lượt |
   | AC-02 (neg) | câu không dấu | không sụt quá mức đã đặt (đo riêng) |

4. **DoD:** chung.
5. **Description:** Kev là model mở (`github.com/jaredpalmer/kev`). README của Kev có số đo do tác giả công bố: ở ngân sách lỗi 5%, Kev-4B/9B/27B tự động hoá được 0,52–0,69 quyết định so với 0,70 của Jev, và tự dặn kiểm ngưỡng trên dữ liệu của mình. Chưa có số trên dữ liệu tiếng Việt của chủ máy, nên cần brief và gold set riêng (đính chính 23/11). Gold set theo loại claim, không lấy nhãn Jev làm chân lý. Out of scope: LLM zero-shot làm router chính.
   - 5.1 Diagram (Work flow): luật trượt → encoder → 3 vùng.

     ```mermaid
     flowchart LR
       L[Luật trượt ở C1.6] --> PC{Đủ nhãn shadow, có phiếu DAT, cờ bật?}
       PC -- thiếu điều kiện --> F[Lui về C1.6]
       PC -- có --> E[Encoder đã temperature-scale]
       E -- lỗi hoặc hết giờ --> F
       E --> Z{Ba vùng, ngưỡng suy từ chi phí}
       Z -- chắc --> N[Nhánh]
       Z -- xám --> H[Hỏi lại]
       Z -- thấp --> P[Chuyển người]
     ```

**C2.2 Detector faithfulness tiếng Việt**
1. **User story:** As a tenant, I want thêm một tín hiệu "câu trả lời có ra ngoài nguồn không", để bắt lỗi mà kiểm tất định bỏ sót.
2. **Pre-condition:** C1.5 đã chạy.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | detector đã được đo precision/recall trên nhãn người | mới được dùng |
   | AC-02 (neg) | detector báo bịa nhưng câu đã qua kiểm trích | đi vùng duyệt, **không** tự chặn |

4. **DoD:** chung.
5. **Description:** trần hiện tại khoảng 75–80% balanced accuracy (tiếng Anh); ViHallu khoảng 85 F1, tức cứ khoảng 1/7 lần phán sai. Out of scope: dùng làm phán quyết cuối.
   - 5.1 Diagram (Work flow): câu đã qua C1.5 → detector, nếu đã đo và đang bật → điểm → giao, gắn cờ, hoặc vùng duyệt. Detector không bao giờ tự chặn.

     ```mermaid
     flowchart LR
       A[Câu trả lời đã qua C1.5 và nguồn] --> PC{Detector đã đo precision và recall trên nhãn người, cờ bật?}
       PC -- thiếu điều kiện --> C[Chỉ dùng kết quả C1.5]
       PC -- có --> D[Detector faithfulness tiếng Việt]
       D -- lỗi hoặc hết giờ --> CD[Dùng kết quả C1.5, cờ degraded]
       D --> S{Điểm theo vùng}
       S -- đạt --> OK[Giao]
       S -- xám --> H[Gắn cờ cho người xem]
       S -- báo bịa --> RV[Vùng duyệt: người xem trước khi giao, không tự chặn]
       C --> OK
       CD --> OK
     ```

**C2.3 Semantic cache dạng gợi ý**
1. **User story:** As a người dùng, I want được gợi ý "Có phải bạn hỏi…?" khi câu gần giống một FAQ, để trả nhanh mà không trả nhầm.
2. **Pre-condition:** C1.8.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | chỉ đổi thực thể hoặc con số | không gợi ý |
   | AC-02 (neg) | bất kỳ | không bao giờ tự trả lời |

4. **DoD:** chung.
5. **Description:** hit đúng và hit sai có độ tương đồng gần như bằng nhau (0,84 so với 0,85); tấn công tạo trùng khoá trúng khoảng 86%. Vì vậy bỏ "trúng thì trả ngay". Out of scope: trả lời tự động.
   - 5.1 Diagram (Work flow): trượt cache chính xác → tìm gần → gợi ý → người dùng chọn.

     ```mermaid
     flowchart LR
       M[Trượt cache chính xác C1.8] --> PC{C1.8 đang chạy, có phiếu DAT, cờ bật?}
       PC -- thiếu điều kiện --> N[Luồng chính]
       PC -- có --> S[Tìm câu gần, cùng tenant và quyền]
       S -- lỗi hoặc hết giờ --> N
       S --> G{Có ứng viên?}
       G -- không --> N
       G -- có --> EN{Khác câu hỏi ở thực thể hoặc con số?}
       EN -- khác --> N
       EN -- không --> U[Gợi ý: có phải bạn hỏi câu này]
       U -- người dùng chọn --> R[Trả đáp án đã duyệt]
       U -- không chọn --> N
     ```

**C2.4 Chế độ full-text (nhét nguyên tài liệu)**
1. **User story:** As a người hỏi về một tài liệu ngắn, I want hệ đưa nguyên tài liệu (đã lọc quyền) vào ngữ cảnh khi đo thấy tốt hơn RAG, để trả lời câu cần nhìn toàn cục.
2. **Pre-condition:** C1.2, C0.4; độ dài hiệu dụng đã đo trên chính tác vụ.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | độ dài ≤ ngưỡng đã đo | dùng full-text |
   | AC-02 (neg) | tài liệu có phần người hỏi không có quyền | không nhét |

4. **DoD:** chung; báo token và độ trễ mỗi câu.
5. **Description:** ở 32K token, 11/13 model tụt dưới một nửa mức của ngữ cảnh ngắn (NoLiMa); RAG chỉ tốn khoảng 17% số token. Out of scope: kho lớn.
   - 5.1 Diagram (Work flow): router thấy câu toàn cục + tài liệu ngắn → full-text.

     ```mermaid
     flowchart LR
       R[Router thấy câu toàn cục] --> PC{Đã đo độ dài hiệu dụng trên tác vụ, có phiếu DAT, cờ bật?}
       PC -- thiếu điều kiện --> C[Lui về C1.2]
       PC -- có --> D{Tài liệu ngắn hơn ngưỡng và người hỏi có quyền với mọi phần?}
       D -- có --> F[Nhét nguyên tài liệu, LLM ngữ cảnh dài]
       D -- không --> C
       F -- lỗi hoặc vượt ngân sách --> C
     ```

**C2.5 Vòng sửa có trần, truy hồi đa bước**
1. **User story:** As a người hỏi câu nhiều bước hoặc so sánh, I want hệ viết lại câu hỏi và truy hồi thêm, tối đa 3–5 vòng, có lập kế hoạch, luôn có đường từ chối, để trả lời được lớp câu mà một lượt không đủ.
2. **Pre-condition:** C1.2, C1.3 ổn định; số đo chỉ ra lớp câu đa bước đang hỏng.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | lớp đa bước | lợi đo được so với tầng một lượt và so với bản cân token |
   | AC-02 (neg) | câu tra cứu đơn | không đi vòng lặp |

4. **DoD:** chung; báo p95 và tỉ lệ tìm thừa.
5. **Description:** IRCoT +6,2 đến +11,4 ở câu đa bước nhưng −1,8 đến −2,0 ở câu tra cứu đơn; chậm 1,4–9 lần (ĐL). Out of scope: tìm trên web cho dữ liệu riêng của tenant.
   - 5.1 Diagram (Work flow): thiếu bằng chứng → câu tra cứu đơn thì từ chối, không lặp → lập kế hoạch → viết lại và truy hồi, tối đa 3–5 vòng → kiểm → từ chối nếu vẫn thiếu.

     ```mermaid
     flowchart LR
       T[C1.3 báo thiếu bằng chứng] --> PC{Lớp câu đa bước đã đo là hỏng, có phiếu DAT, cờ bật?}
       PC -- thiếu điều kiện --> X[Từ chối có lý do, theo C0.5]
       PC -- có --> C{Câu tra cứu đơn?}
       C -- có --> X
       C -- không --> P[Lập kế hoạch: tách câu con]
       P --> W[Viết lại câu hỏi]
       W --> R[Truy hồi lại]
       R -- lỗi hoặc hết giờ --> X
       R --> K{C1.3 đã đủ?}
       K -- đủ --> G[Sang C1.4]
       K -- vẫn thiếu, còn trong trần 3–5 vòng --> W
       K -- vẫn thiếu, đã chạm trần vòng hoặc thời gian --> X
     ```

**C2.6 GraphRAG**
1. **User story:** As a người hỏi câu tổng quát trên toàn bộ tài liệu hoặc câu về thời gian, I want một nhánh đồ thị, để trả lời lớp câu mà chunk rời không gom được.
2. **Pre-condition:** lưu lượng thật có lớp câu này; corpus ổn định.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | so với RAG ở cùng ngân sách token | thắng trên lớp câu mục tiêu |
   | AC-02 (neg) | câu tra cứu đơn | không đi đồ thị (community-global chỉ đúng 19,27% ở câu null) |

4. **DoD:** chung.
5. **Description:** khi cân token, phần lớn lợi thế biến mất (ĐL). Ưu tiên biến thể có index rẻ. Out of scope: làm mặc định.
   - 5.1 Diagram (Work flow): router → nhánh graph cho lớp câu toàn cục.

     ```mermaid
     flowchart LR
       R[Router] --> PC{Có phiếu DAT trên lớp câu này, corpus ổn định, cờ bật?}
       PC -- thiếu điều kiện --> C[C1.2]
       PC -- có --> Q{Câu toàn cục, nhiều thực thể?}
       Q -- không --> C
       Q -- có --> G[Nhánh graph có lọc quyền]
       G -- lỗi, hết giờ hoặc graph cũ hơn kho --> C
       G --> O[Ngữ cảnh]
     ```

**C2.7 Ngữ cảnh do LLM viết cho chunk (contextual retrieval)**
1. **User story:** As a kỹ sư truy hồi, I want thêm đoạn ngữ cảnh do LLM viết cho những chunk mà đường dẫn mục không đủ, để tăng recall khi nhánh lexical yếu.
2. **Pre-condition:** C1.2 đã có đường dẫn + toàn văn.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | so với tiền tố đường dẫn miễn phí | thắng ở cùng ngân sách token |
   | AC-02 (neg) | không thắng | không bật |

4. **DoD:** chung; báo chi phí nạp.
5. **Description:** Anthropic (vendor) báo lỗi top-20 giảm 35–67%. Một bản lặp độc lập cho thấy chỉ ghép đường dẫn mục đã ngang hoặc hơn, trong khi contextual retrieval tốn 5,8–8,7 lần token. Out of scope: chỉ embed bản tóm tắt (bị bác).
   - 5.1 Diagram (Work flow): chunk → LLM viết ngữ cảnh → ghép trước toàn văn → embed.

     ```mermaid
     flowchart LR
       C[Chunk] --> PC{Đã thắng tiền tố đường dẫn ở cùng ngân sách token, cờ bật?}
       PC -- thiếu điều kiện: chưa thắng hoặc chưa đo --> P[Dùng đường dẫn mục và toàn văn]
       PC -- có --> L[LLM viết 1–2 câu ngữ cảnh]
       L -- lỗi hoặc hết giờ --> PF[Dùng đường dẫn mục và toàn văn, gắn cờ]
       L --> J[Ghép trước toàn văn]
       J --> E[Embed]
       P --> E
       PF --> E
     ```

**C2.8 Mở tự động theo nhánh**
1. **User story:** As a chủ sản phẩm, I want một nhánh chuyển từ copilot sang tự động chỉ khi đủ bằng chứng thống kê, để mở rộng tự động hoá mà không đánh cược.
2. **Pre-condition:** C1.5, C1.7, C0.6, C0.7; nhánh không thuộc danh mục rủi ro cao (C0.8).
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | mở tự động | ≥299 ca liên tiếp chấm mù không lỗi (473 ca nếu có 1 lỗi, 628 ca nếu có 2), đi qua shadow → canary → tự động |
   | AC-02 (neg) | đổi model, prompt hay index | nhánh quay về canary |

4. **DoD:** chung; lấy mẫu kiểm định kỳ sau khi mở.
5. **Description:** một nhánh có lỗi thật 2% vẫn có 36% khả năng không lộ lỗi nào trong 50 ca. Model trôi theo thời gian (GPT-4 từng tụt từ 84% xuống 51%). Out of scope: hành động rủi ro cao.
   - 5.1 Diagram (Work flow): shadow → canary → tự động → giám sát → lùi nếu hồi quy; đổi model, prompt hay index thì về canary.

     ```mermaid
     flowchart LR
       B[Nhánh đang ở copilot] --> PC{Có C1.5, C1.7, C0.6, C0.7 và nhánh không thuộc rủi ro cao?}
       PC -- thiếu điều kiện --> K[Giữ hoặc lùi về copilot, người duyệt mọi câu]
       PC -- có --> S[Shadow: chạy song song, không giao]
       S --> M{Đạt 299 ca liên tiếp chấm mù?}
       M -- chưa --> S
       M -- đạt --> C[Canary một phần lưu lượng]
       C -- lỗi trên canary --> K
       C --> A[Tự động theo nhánh]
       A --> G[Giám sát, lấy mẫu kiểm định kỳ]
       G -- hồi quy --> K
       G -- đổi model, prompt hoặc index --> C
     ```

**C2.9 Tự host với kernel batch-invariant**
1. **User story:** As a tenant cần tái lập từng chữ (kiểm toán, pháp lý), I want suy luận tự host với kernel batch-invariant và ghim weights, engine, phần cứng, để cùng đầu vào ra cùng đầu ra.
2. **Pre-condition:** hạ tầng GPU riêng.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | 1.000 lần gọi cùng đầu vào | 1 bản duy nhất |
   | AC-02 (neg) | đổi phần cứng hoặc engine | không khẳng định tái lập |

4. **DoD:** chung; báo mức chậm thêm (34–61%).
5. **Description:** thường **không cần**: C0.6 (lưu nguyên văn) và C1.8 (kho đáp án) đã cho nhất quán rẻ hơn. Out of scope: API đóng.
   - 5.1 Diagram (Work flow): request → engine deterministic → output.

     ```mermaid
     flowchart LR
       R[Request cần tái lập từng chữ] --> PC{Có hạ tầng GPU riêng, đã ghim weights, engine, phần cứng?}
       PC -- thiếu điều kiện --> F[Lui về API thường, gắn cờ không tất định, nhất quán nhờ C0.6 và C1.8]
       PC -- có --> E[Engine kernel batch-invariant]
       E --> O[Output giống từng byte]
       E -- lỗi hoặc quá tải --> F
     ```

**C2.10 Chọn chiến lược chunk theo tài liệu**
1. **User story:** As a kỹ sư nạp, I want chọn cách cắt riêng cho từng tài liệu, chỉ khi nó thắng cấu hình đơn tốt nhất, để không tốn công vào thứ chưa chứng minh.
2. **Pre-condition:** C1.2, C0.7.
3. **AC:**

   | ID | Given / When | Then |
   |---|---|---|
   | AC-01 | so với cấu hình đơn tốt nhất | thắng ở cùng ngân sách token, nhãn khoá trước |
   | AC-02 (neg) | không thắng | không bật |

4. **DoD:** chung.
5. **Description:** chưa nghiên cứu nào chứng minh. Ekimetrics mới thắng cấu hình mặc định; C-1 thua cắt cố định ở 4/4 tài liệu. Out of scope: làm mặc định.
   - 5.1 Diagram (Work flow): profile tài liệu → chọn → chunk → đo.

     ```mermaid
     flowchart LR
       D[Tài liệu] --> PC{Có golden set C0.7, nhánh nền cấu hình đơn tốt nhất, cờ bật?}
       PC -- thiếu điều kiện --> B[Chunk theo cấu trúc mặc định]
       PC -- có --> P[Profile: cấu trúc, bảng, độ dài]
       P --> S[Chọn chiến lược]
       S -- LLM lỗi --> B
       S --> C[Chunk]
       C --> M{Cùng ngân sách token, hơn nhánh nền?}
       M -- không --> B
       M -- có --> K[Giữ chiến lược]
     ```

## 7. Thứ tự xây (khớp lộ trình 5 pha của báo cáo)

| Pha | Thành phần | Cổng ra |
|---|---|---|
| 0 Đo nền | C0.7 (golden set khoá trước), C0.6 bản tối thiểu (vết theo danh tính hệ đang có) | Số nền có CI theo lớp câu và theo tenant |
| 1 Vá lỗ quyền và hỏng âm thầm | C0.1, C0.4, C0.5, C0.2 (đếm khớp, trạng thái `FAILED`) | Mọi test âm phá thử được |
| 2 Xương sống tất định | C0.3, C1.1, C1.2, C1.3, C1.4, C1.5, C1.8, C0.8 | Trích khớp 100%; template 0 lời gọi model; 18/18 đột biến bị bắt |
| 3 Định tuyến đã hiệu chỉnh | C1.6, rồi C2.1 nếu đạt cổng | Phiếu ngưỡng có n; McNemar |
| 4 Mở rộng theo số đo | C1.7, C2.8; C2.2–C2.7 chỉ khi lớp câu cần | 299/473/628 ca; mỗi T2 có phiếu `DAT` |

C0.6 dựa vào C0.1, còn C0.1 (xác thực thật) nằm ở pha 1 của lộ trình trong báo cáo. Vì vậy pha 0 chỉ dựng vết tối thiểu để đo nền trên hệ hiện tại. Vết đủ trường, gắn tenant và vai đã xác thực, xong cùng C0.1 ở pha 1.

**Không làm trước khi xong pha 2:** C2.5, C2.6, C2.7, C2.10. Đây là các lá ít phụ thuộc nhất, có bằng chứng yếu nhất, và tháo ra không ảnh hưởng gì tới lõi.
