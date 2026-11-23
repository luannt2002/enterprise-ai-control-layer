# Hỏi đáp về RAG và luồng AI doanh nghiệp (phiên 23/11/2026)

> Gom các câu chủ máy hỏi trong phiên ngày 23/11, kèm câu trả lời. Trước đây các câu trả lời này chỉ có trong chat. Mỗi câu trả lời là bản ngắn; chi tiết và nguồn nằm ở tệp được trỏ tới. Số trong tệp chép từ các báo cáo đó (đã gắn loại bằng chứng ở báo cáo gốc).
>
> **Một cửa vào cho cả cụm tài liệu của phiên:**
> - [ai-doanh-nghiep-mindset-tong-hop.md](ai-doanh-nghiep-mindset-tong-hop.md): **đọc trước tiên.** 14 nguyên tắc, 15 câu tự soát, thứ tự sửa hai dự án thật.
> - [c1-adapchunk-rut-gia-tri.md](c1-adapchunk-rut-gia-tri.md): repo C-1 (AdapChunk), code đã xoá.
> - [rag-luong-chunking-agentic.md](rag-luong-chunking-agentic.md): chunking, truy hồi, agentic RAG, lộ trình R0–R8.
> - [ai-doanh-nghiep-do-tin-cay-luong-chuan.md](ai-doanh-nghiep-do-tin-cay-luong-chuan.md): độ tin cậy, chấm 31 yếu tố của khung "3 tầng + SLM Kev", luồng N0–N11.
> - [ai-doanh-nghiep-tier-dac-ta.md](ai-doanh-nghiep-tier-dac-ta.md): 26 thành phần T0/T1/T2 theo khuôn 5 mục.
> - `~/application/opensource/audit-ai-flow-enterprise/PHAN-TICH-SAU-2-DU-AN-20261123.md`: audit hai dự án thật (workgpt, ragbot), bản chép từ server 130. Phụ lục F phủ nốt mọi tệp còn lại trong `src/`; `scripts/` và `alembic/` của ragbot chưa ai mở.
> - Cùng thư mục: `SOAT-LO-TRINH-PLAYBOOK-20261123.md` (roadmap của playbook đúng tới đâu) và `SOAT-PLAYBOOK-TOAN-VAN-20261123.md` (soát 131 khẳng định của playbook).
> - Ghi chú gốc của các đợt nghiên cứu: `du-lieu/nghien-cuu-20261123/`. Gồm 13 ghi chú nghiên cứu, 2 bản soát độc lập, và các script chạy lại được:
>   - 6 script đo: regex và thưởng của C-1; nén prompt, bộ lọc cliff và parse tiền của ragbot; độ phủ đọc code;
>   - 3 cổng tài liệu: `kiem_fanin.py`, `kiem_so_do.py`, `kiem_duong_dan_tai_lieu.py`;
>   - bộ đo DB máy test: `chay_do_db_160.sh` và 13 tệp `do_db_160_*.sql`, chỉ đọc, chỉ in số đếm (tệp nào chạy trên DB nào: `soat-z-luannt-audit-ai-20261123.md` §11.4).
> - Ghi chú gốc của audit: `~/application/opensource/audit-ai-flow-enterprise/ghi-chu-goc-20261123/` (14 ghi chú).

## 1. Repo C-1 làm gì, có gì hay?

**Làm gì:** AdapChunk, luận văn của Thanh Huy. Ý tưởng là mỗi loại tài liệu nên được cắt chunk theo một cách khác nhau:
- HDT: theo cây đề mục;
- SEMANTIC: theo chỗ đổi ý;
- PROPOSITION: tách thành mệnh đề;
- HYBRID: trộn các cách trên.

LLM chọn cách cắt, một bộ 10 luật kiểm lại quyết định đó, rồi mới truy hồi và trả lời có trích dẫn.

**Cái hay (có bằng chứng):**
- giữ bảng, công thức và ảnh nguyên khối, kèm 2 câu ngữ cảnh;
- ghép đường dẫn mục vào chữ đem embed;
- metadata 28 trường cho mỗi chunk;
- hybrid vector + BM25, có điểm thưởng khi khớp mã định danh;
- prompt trả lời tiếng Việt chặt (trích `[Nguồn N]`, luật Điều/Khoản);
- khung đánh giá tách tầng, với 8 mã lỗi.

**Cái không hay:**
- Trên chính dữ liệu của C-1, **cắt cố định 512 từ thắng mọi cách cắt thông minh**: RAGAS 0,829 so với 0,756. Phần lớn lợi thế đó là do được đọc nhiều chữ hơn: đo 23/11, cắt cố định đưa 1.956 từ ngữ cảnh mỗi câu, so với 572 từ của HDT.
- Bộ chọn chiến lược báo "86%" (29 tài liệu tiếng Việt) là con số tính lại sau khi đã sửa nhãn. Trên một bộ khác, 40 tài liệu giữ nhãn gốc, nó chỉ đúng 50%. Hai bộ khác nhau, nên đây không phải "trước và sau khi sửa nhãn"; điều chắc chắn là con số 86% không đáng tin.
- Ý chỉ embed bản tóm tắt bị Anthropic báo là kém.

Chi tiết: [c1-adapchunk-rut-gia-tri.md](c1-adapchunk-rut-gia-tri.md) §0–§9; [rag-luong-chunking-agentic.md](rag-luong-chunking-agentic.md), mục "Bảy ý của C-1".

## 2. RAG cơ bản, RAG + adaptive chunking và agentic RAG khác nhau thế nào?

Ba thứ này không phải ba lựa chọn loại trừ nhau. Chúng sửa **ba chỗ khác nhau** của cùng một hệ:

| | RAG cơ bản | RAG + adaptive chunking | Agentic RAG |
|---|---|---|---|
| Sửa ở đâu | — | lúc **nạp** tài liệu (chạy một lần, trước khi có ai hỏi) | lúc **trả lời** |
| Cách làm | cắt cố định → embed → top-k → LLM trả lời một lượt | chọn cách cắt theo loại tài liệu; lúc hỏi vẫn một lượt | LLM tự quyết có tra không, tra ở đâu, viết lại câu hỏi, tra nhiều lượt, tự chấm ngữ cảnh |
| Giải quyết | — | dữ liệu được **lưu** ra sao | **đi tìm** ra sao: câu nhiều bước, câu mơ hồ |
| Chi phí | rẻ nhất | tốn LLM lúc nạp | mỗi câu tốn nhiều lượt; chậm 1,4–9 lần |
| Bằng chứng | là mốc so sánh | **chưa** thắng được baseline đã tinh chỉnh | thắng ở câu nhiều bước (IRCoT +6,2 đến +11,4), thua ở câu tra cứu đơn (−1,8 đến −2,0) |

**Thứ tự nên làm:**
1. Làm RAG cơ bản cho thật tốt: parse giữ bảng, chunk theo cấu trúc, ghép đường dẫn mục + **toàn văn**, hybrid, rerank, cắt theo ngân sách token, kiểm trích dẫn.
2. Đo bằng nhãn span, ở cùng ngân sách token.
3. Có router theo luật trước.
4. Chỉ mở vòng agentic cho đúng lớp câu mà số đo chỉ ra là đang hỏng.

Chỉ đổi sang retriever tốt hơn đã được +14,2 điểm, với ít lượt tìm hơn. C-1 thì **không** phải agentic RAG.

Chi tiết: [rag-luong-chunking-agentic.md](rag-luong-chunking-agentic.md), lộ trình R0–R8.

## 3. Trong doanh nghiệp, cùng một câu hỏi 100 lần thì nên trả lời thế nào? Luồng chuẩn là gì?

**Không cam kết giống từng chữ cho phần do LLM viết.**
- `temperature=0` vẫn cho 80 bản khác nhau trên 1.000 lần gọi.
- Anthropic đã gỡ tham số temperature từ API `2026-10-21`.
- Muốn giống tuyệt đối thì phải tự host với kernel batch-invariant, và chậm thêm 34–61%.

**Nên cam kết ba thứ đo được:**
1. **Đường template hoặc kho đáp án:** câu chữ giống nhau tuyệt đối, vì câu trả lời được dựng tất định. Cách rẻ nhất là trả lời một lần, lưu lại, phục vụ lại, khoá theo version tài liệu.
2. **Đường do LLM viết:** cùng quyết định (trả lời / từ chối / chuyển người) và cùng dữ kiện, cùng trích dẫn. Đo bằng tỉ lệ quyết định bị lật khi hỏi lặp.
3. **Độ đúng, đo song song với độ nhất quán:** nhất quán mà sai thì còn tệ hơn.

**Luồng chuẩn: code giữ sự thật và quyết định, model chỉ hiểu đầu vào phi cấu trúc và diễn đạt câu trả lời.**
- **Giai đoạn 0, làm trước mọi dòng code AI:** kho tài liệu có phiên bản, ngày hiệu lực và ACL (lọc theo hiệu lực đưa độ đúng từ 2,7% lên 98,3%); SOP; golden set khoá trước khi chạy.
- **Trong luồng:** xác thực → chuẩn hoá (dấu, số hiệu văn bản) → cache chính xác khoá theo quyền và version → router luật trước, rồi encoder fine-tune, ba vùng, ngưỡng suy từ tỉ lệ chi phí → nhánh nghiệp vụ (LLM bóc tham số, code kiểm rồi chạy) hoặc nhánh tài liệu (RAG có lọc quyền trong từng nhánh) → kiểm đủ bằng chứng (tất định trước, tách vế) → template hoặc LLM có trích dẫn → **code** kiểm câu trích khớp chuỗi và số có nguồn → người duyệt hành động rủi ro cao → vết có version, lưu output nguyên văn.
- **Sửa khung "3 tầng + SLM Kev":**
  - semantic cache không được tự trả lời;
  - SLM không cho "xác suất thật" (Jev dao động 0,43–0,53, lật 3/132; luật 23/30 so với Jev 24/30);
  - ngưỡng 0,90 phải suy từ tỉ lệ chi phí và có dải chết;
  - ">99%" nghĩa là ≥299 ca liên tiếp chấm mù không lỗi.
- **Luật Việt Nam:** Luật AI 134/2025/QH15 có hiệu lực từ 01/03/2026. Câu công bố "bạn đang trao đổi với AI" phải do code chèn.

Chi tiết: [ai-doanh-nghiep-do-tin-cay-luong-chuan.md](ai-doanh-nghiep-do-tin-cay-luong-chuan.md); thành phần và thứ tự xây: [ai-doanh-nghiep-tier-dac-ta.md](ai-doanh-nghiep-tier-dac-ta.md).

## 4. Cái gì bắt buộc, cái gì quan trọng, cái gì ít phụ thuộc? Lõi nằm ở đâu?

- **T0, nền bắt buộc (8 thành phần, không dùng model nào):** danh tính và quyền, kho có phiên bản, code nghiệp vụ + validator, lọc trước theo tenant/ACL/hiệu lực, kết thúc an toàn (không fallback âm thầm), vết, bộ đo, pháp lý tối thiểu. Đây là phần nhiều thứ khác dựa vào nhất, nên làm trước và giữ ổn định nhất.
- **T1, lõi chất lượng (8 thành phần):** chuẩn hoá tiếng Việt, truy hồi một lượt mạnh, kiểm đủ bằng chứng, sinh có trích dẫn, kiểm đầu ra bằng code, router luật, người duyệt, cache chính xác.
- **T2, mở rộng (10 thành phần, ở lá, tháo ra không vỡ hệ):** router học (encoder, Kev), detector bịa, semantic cache dạng gợi ý, full-text, vòng đa bước, GraphRAG, ngữ cảnh do LLM viết, mở tự động, tự host tất định, chọn cách cắt theo tài liệu.

Các tính năng "thông minh" là nhóm ít phụ thuộc nhất và có bằng chứng yếu nhất, nên để cuối.

Chi tiết: [ai-doanh-nghiep-tier-dac-ta.md](ai-doanh-nghiep-tier-dac-ta.md).

## 5. Có phải 99% luồng AI nằm ở tools và router trong code, trước khi đưa vào LLM?

**Gần đúng về tỉ trọng, nhưng sai ở chữ "trước".** Code bọc **trước, giữa và sau** model, cộng phần dữ liệu làm từ trước khi có câu hỏi nào. Con số 99% chưa ai đo. Đếm theo đặc tả tier:
- T0 (8 thành phần) không dùng model;
- T1 chỉ **bắt buộc** model ở đúng một chỗ, là LLM viết câu trả lời;
- model tập trung ở T2.

| Vị trí | Code làm gì |
|---|---|
| Trước khi có câu hỏi | nạp tài liệu có phiên bản và ACL; đếm khớp chunk, vector và chỉ mục lexical |
| Trước LLM | xác thực, chuẩn hoá, cache, router luật, lọc quyền, truy hồi, kiểm đủ bằng chứng |
| Giữa (tools) | LLM chỉ bóc tham số; validator và code quyết rồi thực thi |
| Sau LLM | kiểm trích dẫn khớp chuỗi, kiểm số có nguồn, người duyệt, vết, hồi quy |

Hai chỉnh sửa:
- Router là "luật trước", không chỉ có luật: chỗ luật yếu thì dùng encoder fine-tune (PhoBERT hơn LLM zero-shot 5–25 điểm, chạy cỡ mili giây), sau cùng mới tới LLM.
- Code chọn tool, không để LLM tự chọn (workflow chứ không phải agent), trừ nhánh đa bước có trần vòng.

**Tiền và độ trễ thì nằm ở LLM:** token đọc vào gấp 53 lần token sinh ra. Số này là telemetry của **routine dew** chạy trên máy chủ máy: 452,5 triệu token vào, 8,5 triệu token ra ([dew-routine-qwen-testweb-ai.md:165](dew-routine-qwen-testweb-ai.md)). Nó là số của một agent chạy routine, không phải của chatbot doanh nghiệp, nên chỉ dùng để chỉ hướng. Dù vậy chiều kết luận vẫn đứng: code phía trước còn có việc cắt ngữ cảnh theo ngân sách token.

**Số đo thật trên hai dự án** (audit 23/11, bản từ server 130):
- workgpt có 30 nơi gọi model, cộng 2 chỗ LLM quyết hành động có tác dụng phụ;
- ragbot có 33 điểm chạm model ở luồng nạp và luồng hỏi. Đọc nốt phần còn lại thì thấy thêm 14 điểm, trong đó 3 điểm gọi được mà không cần đăng nhập (Phụ lục F, mục F5);
- cả hai đạt 0/8 thành phần T0 ở mức CÓ, kể cả sau khi đã phủ mọi tệp trong `src/`.

Lỗ đắt nhất đúng là chỗ code tin tham số do model điền cho một hành động có tiền: `bankfeeds_payment` lấy số tiền và thời hạn gói do LLM điền.

## 6. Phiên này để lại kiến thức và kinh nghiệm gì?

**Tài liệu:**
- 5 tệp notes (mindset tổng hợp, C-1, RAG, độ tin cậy, đặc tả tier) và tệp này;
- bản phân tích hai dự án và hai bản soát playbook;
- 29 ghi chú gốc: 13 nghiên cứu, 2 soát độc lập, 14 audit;
- 6 script đo, 3 cổng tài liệu và bộ đo DB máy test (chi tiết ở đầu tệp).

Tất cả đều đã nằm ngoài `/tmp`.

**Công cụ** (ở `~/backup-doi-may-20261118/`):
- `xoa_duoc.py`: chấm một repo xoá được chưa, có tính bundle đã cất;
- `phu.py`: đo theo nội dung tệp xem thư mục không có git đã có bản ở nơi khác chưa;
- quy trình xoá an toàn 5 bước;
- manifest "đường dẫn → mã nội dung" cho thư mục không có git.

**Kinh nghiệm về cách làm** (ứng viên cho bước rút luật, luồng L7):
- **"Không có trên server" thì phải `git fetch` lại trước khi kết luận.** Hai lần báo động nhầm trong phiên (testweb-ai, zca-js) đều do máy chưa tải mã commit mới nhất.
- **Lời khai độ phủ của agent phải đếm lại.**
  - "Đọc 100% mã nguồn" thực ra là 41/1.041 tệp.
  - Bản phân tích của phiên này lúc đầu cũng chỉ phủ khoảng 61% số dòng của workgpt và 47% của ragbot, tính trong `src/`. Chiều 23/11 đọc nốt thì mọi tệp **trong `src/`** đã có người mở: workgpt 369/369 tệp `.ts` không phải test, ragbot 652/652 tệp `.py` (Phụ lục F, mục F0).
  - Câu này lúc đầu ghi là "mọi tệp", và chính nó lại rơi vào đúng lỗi đang cảnh báo. Lượt soát độc lập thứ hai đếm ra phần ngoài `src/` chưa ai mở: ragbot `scripts/` 189 tệp và `alembic/` 317 tệp `.py`, ghi chú chỉ nhắc tên 5 và 12 tệp. Ngoài ra lệnh F9 không ra lại số 132/369 đã ghi; số đúng là 128/369.
  - "86%" thực ra là nhãn được sửa sau khi đã có dự đoán.
- **Ngày sửa của thư mục có thể đánh lừa.** Bản chép trông như từ 13/03, nhưng thực ra là bản mới nhất từ server.
- **Kiểm lại phát hiện nặng bằng code trước khi báo.** Lỗ `'default-secret'` lúc đầu tưởng khai thác được, hoá ra là code chết (env bắt ≥32 ký tự); đã đính chính.
- **Người đọc phụ dễ lỡ ghi tệp nháp ngoài phạm vi.** Chuyện này lặp lại 7 lần trong phiên, kể cả 6 tệp `.pyc` ghi vào bản chép vì chạy `python3 -I` mà thiếu `-B`. Tất cả đều đã được dọn. Brief cần nói rõ "không ghi tệp nào, kể cả scratchpad; Python luôn dùng `-I -B`".
- **Đo bằng đúng công cụ của ngôn ngữ đích.** `grep -P` ở locale C hiểu `\b` theo byte, nên cho kết quả khác `re` của Python với chữ có dấu. Kết luận "regex của C-1 bật tuỳ chữ cái cuối" đã sai vì lý do này.

## 7. "7 agent chạy xong thì có kết quả về cái gì?"

Câu trả lời lúc đó (03:47Z): 7 tệp ghi chú làm nguyên liệu, gồm hai lượt soát README và năm lượt đọc luồng của workgpt và ragbot, cộng **một bản phân tích tổng hợp** là tệp duy nhất để đọc. Không chạy code, không sửa lỗi; chỗ nào cần chạy mới chắc thì ghi "chưa đo".

Kết quả thật: bản tổng hợp là `PHAN-TICH-SAU-2-DU-AN-20261123.md`. Sau đó có thêm 7 lượt đọc (W4, W5a, W5b, R3a–R3d) để phủ nốt mọi tệp trong `src/`, gom ở Phụ lục D, E, F.

## 8. Roadmap của playbook đúng không?

Chuỗi đó là "Data Digestion → Jev/Kev → Vector + Hybrid → Context Builder → MCP Tools → LLM + Guards".
- **Thứ tự ưu tiên kinh doanh thì đúng**: nhập liệu, rồi router tới tool, rồi copilot, rồi mở cho khách.
- **Chuỗi kỹ thuật thì sai khuôn**: nó là một đường thẳng, trong khi luồng thật phải rẽ nhánh (nghiệp vụ, tài liệu, chuyển người), và nó **thiếu hẳn T0**.
- Jev/Kev phải xuống T2 và đi qua cổng đo.
- Cổng `SUM == Total` để lọt lỗi lệch 1.000 lần.
- Soát toàn văn: 131 khẳng định, chỉ 27,5% đúng rõ.

Chi tiết: `SOAT-LO-TRINH-PLAYBOOK-20261123.md` và `SOAT-PLAYBOOK-TOAN-VAN-20261123.md`.

## 9. Năm phát hiện mới đáng hiểu sâu

Năm phát hiện từ các module workgpt chưa ai đọc, mỗi cái đã kiểm lại bằng code và phép thử (Phụ lục E của bản phân tích):
- **giá do LLM điền** (H1): sửa được bằng bảng giá `zalo_workgpt_manager_payment` có sẵn;
- **thống kê doanh thu sai mà không báo lỗi**;
- **tiêm đường dẫn ở bot-death-noti**: đã thử bằng Express 5, và lệnh xoá đi tới đúng route xoá gói;
- **thao tác tiền của admin không có vết**: đính chính một phần, vì `master_access_log` có ghi cho một số thao tác;
- **cấu hình mặc định của bot mới**: không có câu công bố AI, ảnh không lọc domain.

Danh sách việc còn mở, tách theo luồng L1–L11: `~/backup-doi-may-20261118/VIEC-DANG-MO-20261123.md`.

## 10. "Phân tích sâu hơn tất cả cái này, hiểu hết vấn đề" (03:36Z, dán bản phân tích README của agent khác)

Bản README mà agent khác viết cho thư mục audit nói nhiều hơn những gì nó đã kiểm.
- **"Đã đọc 100% mã nguồn" là sai.** README nêu tên 41 tệp trên tổng 1.041 tệp nguồn, khoảng 4%.
- **Phần I–V, lý thuyết** (lượt kiểm K15): có 88 khẳng định. Đúng rõ 25/88; sai hoặc dẫn sai 22/88. Bốn cổng ở Phần V gồm 18 mục, chỉ 2 mục có phép đo.
- **Phần VI–VII, trích code** (lượt soát S67): có 157 chỗ trích. Đúng hoặc chỉ lệch số dòng: 121/152 = 79,6%, dưới ngưỡng 95%, nên `KHONG-DAT`. Có 2 chỗ SAI thuộc mục bảo mật.
- **Bốn phát hiện nặng tôi tự mở code kiểm:** lúc 03:39Z cả bốn đều đứng. Về sau phải đính chính một ý: fallback `'default-secret'` không với tới được, vì env bắt secret dài ≥32 ký tự.
- **Playbook đi kèm** (soát toàn văn SPT): 131 khẳng định, chỉ 27,5% đúng rõ.

Chi tiết: bản phân tích hai dự án, mục 1.3 (bảng K15, S67); ghi chú `kiem-readme-phan-1-5.md` và `soat-readme-phan-6-7.md`; `SOAT-PLAYBOOK-TOAN-VAN-20261123.md`.

## 11. Các câu hỏi trạng thái (04:32Z–05:05Z): "xong chưa", "đã hiểu hết chưa", "đã viết report hết chưa"

| Giờ | Câu hỏi | Trả lời lúc đó | Đúng không |
|---|---|---|---|
| 04:32Z | "đã chạy xong chưa" | "Xong rồi, không còn việc chạy nền" | Đúng về việc nền; nhưng ngay câu sau thì lộ ra là chưa đọc hết |
| 04:32Z | "hiểu hết 2 dự án + luồng audit trước đó chưa" | Đo lại thì **chưa hết**: tên tệp được trích phủ khoảng 39% tệp workgpt và 25% tệp ragbot, tức khoảng 61% và 47% số dòng | Đúng. Câu "xong rồi" 1 phút trước đó là trả lời khi chưa đo |
| 04:35Z | "đã viết report ra hết chưa" | Ghi chú gốc còn nằm ở `/tmp`; đã chép 20 tệp ra chỗ bền, khớp từng byte, và thêm phụ lục độ phủ | Đúng |
| 04:37Z | "viết hết report ra trước đi" | Gom 6 câu trả lời chỉ có trong chat vào tệp này; giao đọc các module workgpt còn thiếu (Phụ lục D, E) | Đúng |
| 05:02Z | "làm hết việc tôi yêu cầu và done chưa" | **Chưa xong hết.** Còn mục chưa đo nên kết luận chung là `KHONG-DAT`; liệt kê việc chờ quyết (L1, L2, L6…) | Đúng |
| 05:05Z | "hiểu hết tất cả mindset 100%" | Chạy 8 việc song song: đọc nốt code, soát toàn văn playbook, soát độc lập… | Kết quả: Phụ lục F (mọi tệp trong `src/`), SPT, tệp mindset, 2 lượt soát độc lập, harvest |

Bài học: câu "xong chưa" phải trả lời bằng số vừa đo, không bằng trạng thái của việc chạy nền. Lúc 04:32Z, hai câu trả lời cách nhau 1 phút đã nói hai điều ngược nhau.

## 12. Tài liệu `z-luannt-audit-ai.md` nói gì, đúng tới đâu? (06:21Z, 06:35Z; "160 là máy test"; "có user, pass mà")

Bản đầy đủ: [soat-z-luannt-audit-ai-20261123.md](soat-z-luannt-audit-ai-20261123.md).
- Trong 5 tệp agent kia sinh ra:
  - tệp "giải phẫu" bám code: 31/31 đường dẫn có thật;
  - tệp "các Trạm" thì bịa: 8/14 đường dẫn không tồn tại.
- Kế hoạch đọc thẳng DB WorkGPT rồi ghi ngược vào bảng CRM **trái chế độ A** trong hợp đồng vận hành của chính EAIS.
- Đo DB máy test (chỉ đọc, sau khi chủ máy xác nhận 160 là máy test và cho dùng tài khoản):
  - 92.356 tin, dữ liệu còn sống tới 20/11;
  - SĐT phủ 10,71%; bóc từ tin nhắn thì trần chỉ 12,9%, nên mục tiêu ">80%" không đạt được theo cách này;
  - chỉ 42 tin giống chốt đơn;
  - bot lớn nhất có 24.593 tin nhưng chỉ 25 người gửi.
- **Bộ dò "bot không trả lời" của workgpt hỏng âm thầm.**
  - Nó đọc `zalo_workgpt_messages_latest`, bảng đã ngừng cập nhật từ 09/07/2026.
  - Cộng thêm thiết kế watermark, kết quả là từ 08/2026 nó bắt 0/266 ca khách nhắn thẳng cho bot rồi chờ quá 5 phút. Trước đó, nó cũng chỉ bắt được 13,7%.
  - Cron vẫn chạy đều (11.950 lượt, 0 lỗi).
- Máy 160 là máy test: đã ghi vào luật máy (`~/.agents/rules/box.md`). Không in mật khẩu, không đưa lên repo công khai. EAIS từ chối vai superuser, nên muốn cắm DB này vào EAIS phải dùng vai thường.

## 13. "Đã hiểu bản chất chưa? Bắt đầu lại từ bước đầu thì là gì?" (06:45Z)

Trả lời lúc 06:47Z, giữ nguyên ý:
- **Đã hiểu tới đâu:**
  - tệp kế hoạch: đọc hết 1.282 dòng;
  - EAIS: hiểu luồng chính từ code (S0–S10, nhánh số liệu, kiểm số S9, lệnh C0–C7), nhưng chưa đọc hết 183 tệp;
  - DB chính đã đo.
- **Bản chất, bốn ý:**
  1. Tư duy của tài liệu đúng, phần chi tiết bị thổi phồng.
  2. "Mỏ vàng" nhỏ hơn tài liệu nói nhiều lần: 53 khách điền được SĐT; 42 tin chốt đơn; bot lớn nhất chỉ 25 người gửi.
  3. Lỗi đắt nhất đo được là hỏng âm thầm, không phải thiếu AI.
  4. EAIS đã có nền đúng. Thứ còn thiếu là **một việc nghiệp vụ thật có người chịu trách nhiệm**, cộng hai quyết định đang treo.
- **Bước đầu là chọn MỘT việc nghiệp vụ, không phải chọn công nghệ:**
  - Bước 0: chốt khuôn EAIS và chế độ A/B;
  - Bước 1: chọn việc qua cổng 9 câu QuânIT;
  - Bước 2: lấy 30–100 ca thật, gán nhãn tay, khoá trong git;
  - Bước 3: chạy EAIS hiện tại trên bộ ca, tìm lớp hỏng đầu tiên;
  - Bước 4: sửa tối thiểu đúng lớp đó, rồi đo lại.
- **Ba ứng viên cho việc đầu tiên:**
  - (a) trả lời giá và sản phẩm đúng: 2.066 tin có số tiền;
  - (b) bắt khách bị bỏ rơi;
  - (c) nhập đơn từ chat: chỉ 42 tin, quá ít.

**Cập nhật sau khi đo thêm (tối 23/11):**
- (b) giờ đã có nguyên nhân gốc chứng minh bằng code và DB (mục 12), cách sửa nhỏ và bộ đo trước–sau có sẵn (`do_db_160_bot_no_reply.sql`). Đây là việc rẻ nhất, có số đo rõ nhất, và làm được song song với (a).
- Câu "hai nhãn ngừng bắn khớp với lỗi W5b" lúc 06:47Z chỉ đúng một phần:
  - `bot_no_reply` khớp W5b-R1, nhưng nguyên nhân chính là bảng `messages_latest` bị bỏ, và lý do "lệch 7 giờ" của W5b không đứng;
  - `complaint` ngừng từ 03/03 thì chưa kết luận được.
