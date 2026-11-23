# Bằng chứng tự đo của chủ máy về độ tin cậy của AI trả lời trong doanh nghiệp (notes cục bộ)

> Phạm vi: chỉ đọc `~/application/notes/` (đọc ngày 23/11/2026), không tra web. Mỗi mục trích tên tệp + mục + dòng. Số chép nguyên văn từ notes, không làm tròn.
> Quy ước: "số do chủ máy đo" là số trong các thí nghiệm, audit và lượt chạy của chính dự án (EAIS, ragbot, testweb-ai, dew, C-1 đo lại). Số notes ghi là "nghiên cứu ngoài" thì ghi rõ là **trích nghiên cứu ngoài, chủ máy chưa tự đo**. Đa số notes là bản chắt lọc ngày 18–23/11, tự ghi "số là số ghi trong tài liệu gốc". Nghĩa là chính người chắt lọc cũng chưa đo lại các số này, trừ chỗ có ghi "[đo 19/11]" hoặc "đo 23/11".
> Không gặp giá trị bí mật nào trong các đoạn đã đọc. Các mục bí mật trong notes chỉ ghi tên, không ghi giá trị.

## Câu hỏi 1: Chủ máy đã đo gì cho từng cơ chế độ tin cậy (cỡ bộ dữ liệu, cách đo, số, phán quyết)?

### Takeaway
Ở mọi chỗ có số đo, phần quyết định độ tin cậy nằm ở **code tất định bọc quanh model, ở dữ liệu và ở cấu hình**, không nằm ở model:
- luật tất định đạt gần bằng model quyết định mà không tốn lời gọi model nào (23/30 so với 24/30);
- rerank thắng Jev (31/36 so với 27/36);
- một kiểm tra tất định (`missingSections`) chặn oan 0/94 trong khi ngưỡng điểm thì dao động;
- lỗi đắt nhất lại nằm ở cấu hình: 12/16 vai ACL không có trong `policy.yaml`.

Thêm vào đó, nhiều con số "tốt" về sau hoá ra do bộ đo hỏng: bộ câu tự sinh, đáp án lọt vào lời dặn, nhãn sửa sau khi đã xem dự đoán, so sánh lệch ngân sách ngữ cảnh.

### Cited Findings

**A. Tính tất định và độ nhất quán của đầu ra model**
- Jev (model quyết định zero-shot, chọn trong một tập đáp án đóng, kèm xác suất). Ý "đóng" thì đúng; ý "tất định" thì sai: cùng một câu, xác suất dao động 0,43–0,53, cắt qua ngưỡng 0,5, có 3 lần lật trên 132 câu. "100 %" chỉ đạt trên 30 task tổng hợp chạy một lần; task thật đạt 54–100 %. — [rag-va-llm-quyet-dinh-ky-thuat.md §5 "Model quyết định có 'tất định' không (thí nghiệm Jev, 24/10)", dòng 103–108](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Hai model cho độ tự tin khác nhau trên cùng một ý: "một model nói 0,90 trong khi model khác hỏi cùng ý chỉ 0,63". — [rag-va-llm-quyet-dinh-ky-thuat.md §5, mục "Bài học", dòng 122](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Ngưỡng xếp lại không ổn định giữa hai lượt: ngưỡng 0,19 chặn được 7/12 câu ngoài chủ đề, nhưng câu hỏi về một mục không tồn tại thì dao động quanh ngưỡng giữa hai lần chạy (0,212 ↔ 0,179). — [rag-va-llm-quyet-dinh-ky-thuat.md §4 "'Biết im': khi nào không trả lời", dòng 96](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Cả pipeline cũng không ổn định giữa các lượt: "Cùng một bản, 9–10/52 ý đổi tầng giữa hai lần chạy, nên mỗi bản phải chạy ≥ 3 lượt." — [eais-1-bai-hoc-tenant-dau-tien.md §4 "Bài học đo được", dòng 59](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md); nhắc lại ở [ai-doanh-nghiep-mindset-va-do.md §7 "Cách đo cho tin được", dòng 113](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Model local (qwen3.8) viết audit: "hai lượt cùng một mục ra mức nặng và số liệu khác nhau (TIER-3.5)". — [testweb-ai-19-bao-cao-audit-qwen.md "Model local viết audit: mạnh và yếu", dòng 184–193](file:///home/luannt/application/notes/testweb-ai-19-bao-cao-audit-qwen.md)
- Trích nghiên cứu ngoài (chủ máy chưa tự đo): "ở nhiệt độ 0 vẫn có 80/1.000 bản khác nhau". — [rag-va-llm-quyet-dinh-ky-thuat.md §6 "Agentic RAG (05/11)", dòng 132](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Thước chấm tính năng AI có câu riêng về tính lặp lại: nhóm C (câu 9–12) hỏi "route không dùng model có đúng 0 lời gọi không · số có do model sinh không · cổng nào mở model · hỏi lặp N lần có ra cùng kết quả không". — [ai-doanh-nghiep-mindset-va-do.md §6 "Thước 24 câu", dòng 101](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Ca "Hỏi doanh thu 100 lần": số phải đến từ tool; model chỉ diễn đạt. Vấn đề lõi số 2 "Không tất định" được giải bằng classifier hay router gọi tool tất định (report builder, SQL). — [ai-doanh-nghiep-mindset-va-do.md §2–§3, dòng 18, 32](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)

**B. Model quyết định và router (Jev; Kev dự định tự huấn luyện)**
- Thiết kế đo Jev trong EAIS: 64 câu, soạn mù, khoá băm trước, mỗi phương án chạy một lần. — [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 110](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Kết quả (nguyên bảng):
  - Router S4: luật tất định B1 đạt 23/30 với 0 lời gọi model; Jev 24/30; B1 rồi Jev 25/30. Phán quyết "STOP: không đạt cổng giảm ≥ 30 % lỗi".
  - Jev thay rerank: rerank 31/36, Jev 27/36. Phán quyết REJECT.
  - Jev bổ sung cho rerank: chặn 8/8 câu lọt, nhưng loại oan 6 câu, cả 6 là câu hai ý. Phán quyết "chỉ chạy bóng".
  - Nguồn: [rag-va-llm-quyet-dinh-ky-thuat.md §5, bảng dòng 112–116](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Jev làm người soát phụ trên kết quả quét bảo mật (testweb-ai `72bf1d7`, job `b985d3eb`, 13/11; số theo tài liệu gốc):
  - Luồng: Qwen và Jev chạy song song, "chỉ tham khảo, không ghi đè severity/status".
  - 45 issue. Jev chọn 31 (14 không review): 18 supported, 12 insufficient, 1 contradicted; 18.461 token vào, 1.756 ra.
  - Qwen nhận 15 issue, ra 0 verdict: `budget_exceeded` sau 180.044 ms, nên bị đánh `not_comparable`.
  - Hai bên trả lời hai câu hỏi khác nghĩa: Jev trả supported/insufficient/contradicted, Qwen trả likely_real/needs_review/likely_fp. Vì vậy "Không so tỷ lệ trực tiếp được".
  - Nguồn: [ghi-chu-con-lai-may-cu.md §7 "Audit luồng review AI Jev/Qwen trên kết quả quét nicetrips (13/11)", dòng 105–113](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Kev: chỉ có **một** dòng trong toàn bộ notes nhắc tới: "Bước tiếp: gold set nhỏ có người duyệt theo loại claim; không coi nhãn Jev là ground truth; train Kev không bắt buộc trả phí Jev." — [ghi-chu-con-lai-may-cu.md §7, dòng 112](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md) (grep `Kev` trên notes và `~/.agents/knowledge` không ra dòng nào khác nói về model này; các chỗ "KEV" còn lại là danh mục lỗ hổng CISA trong sigforge, không liên quan.)
- LLM chọn chiến lược chunking (C-1, AdapChunk, không phải dự án của chủ máy; chủ máy đọc lại ngày 23/11):
  - bộ 40 tài liệu đạt 50,0 %, độ trễ trung bình 1,4 s;
  - bộ tiếng Việt 29/30 đạt 86,2 %, 23,1 s, confidence 0,90;
  - nhưng con số 86,2 % là "tính lại sau khi sửa nhãn", JSON có cờ `recomputed_from_existing_predictions: true`;
  - ma trận nhầm lẫn của bộ 40: SEMANTIC bị xếp nhầm 7/10 lần, HYBRID 8/10 lần.
  - Nguồn: [c1-adapchunk-rut-gia-tri.md §7.1 "Chọn chiến lược (RQ1)", dòng 290–303](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)

**C. Chốt chặn và từ chối trả lời ("biết im", `evidence_sufficiency`, ngưỡng, ba vùng)**
- "Biết im" là phán đoán NGHĨA, ngưỡng điểm không làm được: điểm từ khoá của câu bẫy (8,3–23,4) chồng lên điểm của câu đúng (4,8–48,3). "Cái thiếu là `evidence_sufficiency`." — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 95](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Cách chữa bằng kiểm tra tất định: thêm `missingSections` tất định. Kết quả: 0/94 chặn oan, 18 đột biến đều bị bắt. — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 97](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Router không biết rằng "tham chiếu tới một mục có thật" là tín hiệu tri thức. "Thiếu ≠ rỗng: nạp thiếu tệp thì bị xoá im lặng." — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 98–99](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Ở tenant đầu tiên (đếm trên 155 vết), quyết định "im hay trả lời" bị chia ở hai chỗ, đều là tham số mượn từ đường tra cũ:
  - luật phủ chữ 50 % ở S4 nổ 35 lần, đúng 1 lần, chặn oan 34 câu cần trả lời;
  - ngưỡng xếp lại 0,175 ở S6;
  - tổng cộng 39/145 câu cần trả lời bị từ chối;
  - 7/8 ca bot im là do S9 không có khái niệm "loại số".
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §2 "Sáu gốc kỹ thuật (đếm trên 155 vết)", dòng 25–33](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Chặn phải theo LOẠI câu:
  - câu bị S4 chặn là câu cần tài liệu: model không có tài liệu chỉ ĐẠT 3/39;
  - câu bị S6 làm im là câu kiến thức chung: cùng model ĐẠT 5/9.
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §4, dòng 53–55](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Ba vùng do app giữ: "Phần tất định nằm ở code bọc quanh model: ngưỡng do app giữ; 3 vùng (chặn / cho qua / chuyển người); lỗi thì lùi về đường tất định." — [rag-va-llm-quyet-dinh-ky-thuat.md §5 "Bài học", dòng 121](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Bốn trường quyết định, chỉ hai trường giữa được dùng để quyết: `model_confidence` (không), `evidence_sufficiency` (**có**), `validation_result` (**có**), `decision_status` (không). — [ai-doanh-nghiep-mindset-va-do.md §5 "Bảy bất biến", dòng 78–85](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Thiết kế có 9 nhánh kết thúc: ANSWERED, PARTIAL, CLARIFICATION_REQUIRED, INSUFFICIENT_EVIDENCE, SOURCE_CONFLICT, HUMAN_REVIEW_REQUIRED, REJECTED, FAILED, OUTCOME_UNKNOWN. Lưu ý trong notes: "Không thấy khiếu nại trong nguồn đã đọc" ≠ "không có khiếu nại". — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.9 "Evidence, context, validation", dòng 153–154](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Câu hỏi treo ngày 05/11: có cho câu kiến thức nghề nêu số liệu nghề chung lấy từ model, có nhãn, không cần nguồn không? Khuyên: có. Lý do: giữ luật tuyệt đối "mọi số phải có nguồn" thì không đóng được (6 vòng soát đều tìm ra đường lách) và câu trả lời còn tệ hơn: 10/72 so với 20/72. S9 vẫn chặn cứng mọi số hay mã gắn với sản phẩm, công thức, TDS của khách khi chúng không có trong tài liệu. — [eais-1-bai-hoc-tenant-dau-tien.md §7 "Câu quyết còn treo (05/11)", dòng 83–91](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- ragbot v1: đường tắt "chunk giả" được điểm 1.0, không có nguồn, chiếm 1.224/2.012 lượt thật (61 %). — [rag-va-llm-quyet-dinh-ky-thuat.md §1, mục "Lỗi P0", dòng 25](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- ragbot (playbook 10 điểm đau, P5): "lỗi thật thường là **từ chối sai im lặng** (coverage), không phải bịa". — [ragbot-worktree-thang-6-viec-chua-merge.md §4 "Playbook '10 điểm đau RAG'", dòng 90](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- workgpt ragbot (audit 14/09, kiểm lại [đo 19/11] ở `001fdc7`): đường chat không có ngưỡng similarity, chỉ lọc trùng theo `retrievedDocIds`. Hai đường khác thì lọc `is_exact_match || similarity >= KB_MIN_SIMILARITY`. Cách sửa: không qua ngưỡng thì trả rõ "không có dữ liệu". — [ghi-chu-con-lai-may-cu.md §2 "RAGBOT-FLOW-AUDIT: phát hiện còn đúng", dòng 33](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Luật bot của khách Đũa Buông: "câu không có tài liệu → không bịa, chuyển chuyên viên". — [ghi-chu-con-lai-may-cu.md §8, dòng 121](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Bộ câu thật `cm30.json` có 30 câu CM001–CM030, gồm câu phải im, câu ngoài phạm vi và câu nối tiếp. — [00-MUC-LUC.md bảng `du-lieu/`, dòng 31](file:///home/luannt/application/notes/00-MUC-LUC.md)

**D. Kiểm tra tất định thắng model**
- Luật tất định B1 đạt 23/30 với 0 lời gọi model, Jev 24/30 (S4). Rerank 31/36 so với Jev 27/36. — [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 114–115](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- `missingSections` tất định: 0/94 chặn oan, "18 đột biến đều bị bắt". Ngưỡng xếp lại thì dao động 0,212 ↔ 0,179. — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 96–97](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- `tds-facts.yaml` (17 sản phẩm có cấu trúc): "cổng kiểm phá thử 8/8 bị bắt". — [00-MUC-LUC.md, dòng 32](file:///home/luannt/application/notes/00-MUC-LUC.md)
- Thứ đáng mang sang từ ragbot v2: "chặn lộ prompt bằng cách tất định"; "câu báo tác dụng phụ do server viết, không do model"; "giám khảo LLM có mã hậu kiểm". — [rag-va-llm-quyet-dinh-ky-thuat.md §2, dòng 64–69](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Kiến trúc đích của EAIS: "kế hoạch câu: model đề xuất JSON, bộ kiểm tất định duyệt"; S9 kiểm theo kiểu số; "Thiếu vector thì báo lỗi rõ, không âm thầm hạ về tìm từ khoá"; gần như không bịa: "0 câu bịa ở 3/4 bộ đo". — [eais-2-dinh-nghia-kien-truc-lich-su.md §3 "Kiến trúc đích", dòng 60–94](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Thác chọn năng lực: Rule → Calculation → SQL/API → Search → chỉ khi cần tổng hợp mới tới RAG/Model. Dấu hiệu sai: "code không biết → LLM". — [eais-3-thang-v0-v9-va-blueprint-v3.md Phần 1, V6, dòng 48–49](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Thứ tự định danh: "Explicit ID > deterministic mapping > probabilistic resolution > clarification". — [eais-3-thang-v0-v9-va-blueprint-v3.md Phần 1, V3, dòng 36](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Model local viết audit: kiểm 152 khẳng định thì 144 đúng tại thời điểm viết (95 %). Mọi trích `tệp:dòng` đều khớp. 8 chỗ sai đều nằm ở diễn giải, con số hoặc hành vi thư viện. Nghĩa là phần định vị (gần tất định) tin được, phần diễn giải thì không. — [testweb-ai-19-bao-cao-audit-qwen.md "Ba điều đáng nhớ nhất", dòng 15](file:///home/luannt/application/notes/testweb-ai-19-bao-cao-audit-qwen.md)
- Cổng tự viết đã phá thử:
  - hook "đòi bằng chứng" đúng mong đợi 6/6 ca;
  - cổng "đi lạc việc" đúng 5/5 ca, nhưng chặn oan 1 lần;
  - soát độc lập tìm ra 7 đường vòng qua Stop hook;
  - cổng bằng chứng "nhận transcript bịa 100 %", vá bằng cách để cổng TỰ CHẠY lệnh test.
  - Nguồn: [lam-viec-voi-agent-cong-va-do.md §1–§2, dòng 21, 26–49](file:///home/luannt/application/notes/lam-viec-voi-agent-cong-va-do.md)

**E. Template và cache**
- Đường không dùng model: "tra số task mở = N0–N4 → API count → kiểm → template → N12; đếm model call bằng usage runtime, không suy từ tên route". — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.7 "Luồng B: request N0–N12", dòng 142](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Luật cache trong blueprint:
  - khoá cache phải xét job semantics, tenant, scope/policy version, entity/time, source version, model/prompt version;
  - "chưa chứng minh đúng thì bỏ cache trong MVP; không cache AuthorizedAction";
  - ca lỗi F28 "cache hit từ scope rộng hơn".
  - Nguồn: [eais-3-thang-v0-v9-va-blueprint-v3.md §2.11, dòng 168; §2.16, dòng 218](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- workgpt ragbot, các phát hiện cache [đo 19/11 ở `001fdc7`]:
  - bot Claude không có prompt cache: `src` có 0 tệp chứa `cache_control`;
  - `substituteContextVariables` chạy trên toàn system prompt, nên `${sender_id}` làm phần tĩnh khác theo từng khách;
  - RAG hay full-context có 4 rào: bot 20–30 phút mới có 1 tin thì cache luôn nguội; token cache vẫn tính tiền; chunk chồng 200 ký tự nên không ghép lại được full text; bot `live_db` đọc Sheets realtime.
  - Nguồn: [ghi-chu-con-lai-may-cu.md §2, dòng 34–46](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- ragbot, câu nối tiếp "chi tiết" nhảy sang dịch vụ khác:
  - nghi khoá L2 semantic cache có thể thiếu conversation/connect_id;
  - khoá cache có scope theo conversation hay không: **CHUA-DO**;
  - bộ test đề xuất số 4: hai `connect_id`, cùng câu "chi tiết" nhưng lịch sử khác, thì phải ra hai câu trả lời khác nhau.
  - Nguồn: [ragbot-worktree-thang-6-viec-chua-merge.md §5, dòng 117–126](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- C-1: chỉ mục BM25 cache theo collection, "không bao giờ làm mới", nên upsert thêm sẽ không thấy (rủi ro, CHƯA ĐO). — [c1-adapchunk-rut-gia-tri.md §4, dòng 207](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)

**F. Người trong vòng lặp**
- Vai trò của từng bên: "AI xử lý chỗ mơ hồ · phần mềm giữ bất biến · policy giữ quyền · bằng chứng quyết độ tin · người duyệt ngoại lệ". Phê duyệt phải gắn với băm nội dung hành động. Lỗi kinh điển: duyệt 10 triệu, lệnh bị đổi thành 100 triệu, phê duyệt vẫn còn hiệu lực. — [ai-doanh-nghiep-mindset-va-do.md §5, dòng 65–72](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Hành động có điều khiển: model sửa proposal sau khi duyệt thì duyệt mất hiệu lực. Không có nút "OK" duyệt mọi việc tương lai. — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.10, dòng 160–161](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Phễu kiểm định 6 tầng (KHỚP / MODEL / ĐƯA-TÀI-LIỆU / TRA-TỪ / TRA / KHO) đo được ý có hay không; "độ sâu vẫn cần người chấm". Phễu dò bằng chữ KHÔNG thấy tác hại của chỗ rò đáp án (số ý khớp có rò là 8/6, sạch là 7/9). Chấm theo nghĩa mới thấy số câu đúng giảm từ 6–7 xuống 3. — [ai-doanh-nghiep-mindset-va-do.md §7, dòng 115](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md); [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 19](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Người soát độc lập bác hai bản vá cuối (S9 kiểm số, vết `/v1/evidence`) sau 2 vòng: "vá một từ thì lòi ra từ khác". — [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 13](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Đầu ra model local qua người soát (dew × qwen3.8):
  - người soát nhận 12/12 `feat-t` và 60/75 `fix-t` (80 %), so với 13/21 `audit-ax` và 30/41 `audit-t`;
  - 102/143 dòng được nhận mang nhãn "có sửa nhẹ";
  - 18 audit GREEN bị ghi KHÔNG-ĐẠT.
  - Nguồn: [dew-routine-qwen-testweb-ai.md §5 "Bài học", dòng 180–182](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- Giá trị chỉ xuất hiện khi có người cầm phát hiện đi kiểm hoặc đi sửa: 3 trong 19 báo cáo dẫn tới commit; "16 báo cáo còn lại chưa từng được dùng". — [testweb-ai-19-bao-cao-audit-qwen.md "Ba điều đáng nhớ nhất", dòng 16–20](file:///home/luannt/application/notes/testweb-ai-19-bao-cao-audit-qwen.md)
- Bẫy Goodhart: tỉ lệ gộp khoảng 46 % (hơn nửa bị từ chối) là LÀNH MẠNH; thấy số đó rồi nới cổng là cách nhanh nhất giết cả hệ thống. — [lam-viec-voi-agent-cong-va-do.md §3, dòng 65](file:///home/luannt/application/notes/lam-viec-voi-agent-cong-va-do.md)

**G. Dữ liệu và cấu hình**
- "Phát hiện đắt hơn cả Jev: 12/16 vai trong ACL của kho không có trong `policy.yaml`. Lỗi ở cấu hình, không ở model." — [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 118](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Model KHÔNG phải nút thắt (A/B 05/11, bộ ko25, 3 lượt, 12/12 lượt hợp lệ):
  - cầu dự phòng (model + vai chuyên gia) đạt **16/18**; EAIS chỉ dùng tài liệu đạt **4/53**;
  - nhưng ở câu tra cứu (mã, TDS), model tự do đạt 0/48;
  - bot thật lần đầu (28/10), cùng 10 câu: EAIS 0/10, model + lời dặn nghề 6/10.
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 14–16](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Kho phẳng và mất gốc:
  - đồ án của nhóm khác chiếm 49 % chỗ khi tra, tài liệu của chính khách chỉ 5 %;
  - nhãn "approved" bị gán hàng loạt; chữ gốc mất khi chuyển tệp;
  - 0/155 vết nhận ra thực thể.
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §2, dòng 28–32](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Nhà cung cấp hết số dư 2 lần (02/11, 04/11); bot mất phần tra tài liệu khoảng 13 giờ mà không ai biết. — [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 17](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- ragbot v1, các lỗi P0 ở dữ liệu và cấu hình:
  - lọc quyền `access_groups` không có tác dụng;
  - app kết nối DB bằng superuser, nên RLS vô tác dụng;
  - đổi embedding thì vector bị đặt về NULL;
  - bước làm sạch xoá mọi dòng lặp ≥ 3 lần và ngắn < 100 ký tự, nên mất header bảng;
  - nén prompt 500 ký tự trên chunk 1.024 ký tự, nên mất đuôi;
  - golden set hỏi Thông tư 09/2020 của Bộ GTVT trong khi corpus là Thông tư 09/2020 của NHNN.
  - Nguồn: [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 22–30](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Ca "4k lít dầu": "4000", "4k", "bốn ngàn" bị nhập thành 4 L, lệch 1.000 lần. — [ai-doanh-nghiep-mindset-va-do.md §3, dòng 31](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- ragbot, dữ liệu bảng:
  - hỏi theo một kiểu ghi quy cách thì ra đúng (1 chunk stats, score 1,000); hỏi theo kiểu ghi khác thì lấy sai chunk (score 0,049), vì cột biến thể không phải vai cột được nhận;
  - `entity_category` lúc đó trống 152/163;
  - migration `entity_synonyms` đã ship nhưng repo không ghi và không đọc cột này: "schema đã ship, code và test thì chưa".
  - Nguồn: [ragbot-worktree-thang-6-viec-chua-merge.md §5, dòng 129–133; §4 P10, dòng 95; §2 việc 2, dòng 42](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- Proxy LLM planport: `tools`, `response_format`, `max_tokens`, `temperature`, `top_p` bị BỎ QUA mà vẫn trả 200. — [backend-bai-hoc-du-an.md §7 "planport", dòng 158](file:///home/luannt/application/notes/backend-bai-hoc-du-an.md)
- "Nợ ngữ nghĩa": field `abc2` kiểu text mà cả công ty nhập "ngon", "khá", "đỏ", "VIP2", không định nghĩa, gọi là BUSINESS SEMANTIC DEBT, "chưa chắc là bài toán AI; EACL không cứu được". — [eais-3-thang-v0-v9-va-blueprint-v3.md Phần 1, "Dynamic field và nợ ngữ nghĩa", dòng 61](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)

**H. Chất lượng bộ đánh giá**
- Bộ phát triển tự sinh có ≥ 14/80 nhãn sai (notes ghi kèm "75 % ở bộ phát triển, 53 % ở bộ độc lập"). Wiring của bộ đo dựng tay cũng khác wiring của app. — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 100](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Câu do agent soạn từ kho làm điểm cao giả: bộ cs100 ĐẠT 73 %, câu thật chỉ 14 %. — [eais-1-bai-hoc-tenant-dau-tien.md §4, dòng 57](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Ảo giác tiến bộ trên đề 13 câu:
  - điểm báo tăng 1 → 8, thực chất chỉ 1 → 3;
  - nguyên nhân: đáp án lọt vào lời dặn (bản v4.1 sửa lúc 17:16 ngày 02/11, sau khi có tệp đáp án lúc 16:50), rồi hệ được chỉnh và chấm trên chính 13 câu đó;
  - sau khi gỡ phần rò: 3 ĐÚNG / 9 MỘT PHẦN / 1 SAI / 0 BỊA; bot thật lúc đó: 1 / 8 / 4 / 0.
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 11–12](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Thước đo của ragbot v1 hỏng ở 4 chỗ:
  - RAGAS chấm trên ngữ cảnh VÀNG, không chấm thứ bot thật lấy về;
  - NaN bị kẹp thành 1.0;
  - HTTP 429/5xx bị tính là câu sai: 26 % câu golden; điểm nhảy 0 % → 86 % trong 2 giờ;
  - tài liệu ghi "HALLU=0" trong khi tệp verdict của chính repo ghi 12/200.
  - Nguồn: [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 16–20](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Nền đo bị mù: 5 lượt ra 135/135 câu "bận" mà vẫn được đóng dấu HỢP-LỆ, vì cổng chỉ liệt kê các dạng lỗi. — [eais-1-bai-hoc-tenant-dau-tien.md §2, dòng 35](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md); [ai-doanh-nghiep-mindset-va-do.md §7, dòng 123](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- ragbot v1 có 2.012 trace có model thật, nhưng chỉ từ 3 bot test; 425 câu khác nhau, có câu lặp 118 lần. Lưu lượng thật duy nhất là 1.869 request trên DB dev (01–14/07). — [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 10–11](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- C-1 (chủ máy đo lại 23/11, có lệnh ở §11):
  - cùng top-4, cắt cố định đưa trung bình 1.956 từ ngữ cảnh mỗi câu, so với 572 (HDT), 547 (HYBRID), 886 (semantic), 1.139 (proposition);
  - "Phần lớn lợi thế của baseline là do được đọc nhiều chữ hơn";
  - các biến thể được ghép từ các lần chạy khác nhau; một phần metric giữ từ báo cáo cũ;
  - thước ranh giới "cắt bảng = 63" ở cả bốn chiến lược, tức thước không phân biệt được chiến lược;
  - relevance đoán bằng chuỗi con ≥50 ký tự, nên Hit@4 chỉ còn 0,1–0,3.
  - Nguồn: [c1-adapchunk-rut-gia-tri.md §7.3, §7.7, §9, dòng 321–371, 388–398](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- Thống kê cho thí nghiệm memory (theo findings, chưa chạy):
  - n/n đạt thì cận trên 95 % của tỉ lệ trượt là 63 % (n=3), 39 % (n=6), 26 % (n=10);
  - sign test 6/6 cặp: p = 0,031;
  - chấm bằng `score.py` cộng verify, "không dùng judge LLM".
  - Nguồn: [lich-su-phien-agent-con-lai.md §4 "Nghiên cứu memory cho dew (17/11)", dòng 108–109](file:///home/luannt/application/notes/lich-su-phien-agent-con-lai.md)
- Một lượt chạy là nhiễu: 9–10/52 ý đổi tầng giữa hai lần chạy cùng bản. — [eais-1-bai-hoc-tenant-dau-tien.md §4, dòng 59](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)

**I. Đa tenant**
- Lõi EAIS: lõi không có `if tenant`; tenant lấy từ principal, không từ thân yêu cầu; lọc TRƯỚC theo tenant / ACL / hiệu lực / kind rồi mới xếp lại; mọi ngưỡng gắn với tên model; mức dữ liệu ra ngoài M0–M3 là luật cứng ("vượt mức thì không khởi động"). — [eais-2-dinh-nghia-kien-truc-lich-su.md §2–§3, dòng 25–55, 64, 90](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- "Ngưỡng mượn từ chỗ khác phải hiệu chỉnh lại, đặt trong pack và gắn tên model." — [eais-1-bai-hoc-tenant-dau-tien.md §4, dòng 56](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Gốc chung của thất bại tenant đầu tiên: lõi đúc cho tenant hỏi SỐ LIỆU được bật cho tenant hỏi KIẾN THỨC "chỉ bằng một chuỗi cờ", không có cổng "tenant sẵn sàng". Ca KO: 24/24 câu là kiến thức nghề, 0 câu tra số. — [eais-1-bai-hoc-tenant-dau-tien.md §2, dòng 23](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md); [eais-2-dinh-nghia-kien-truc-lich-su.md §1, dòng 18](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Audit EAIS 30/10 (A3 bảo mật):
  - lõi tốt: tenant lấy từ token, RLS FORCE, lọc ACL trước khi chấm;
  - P0: kho vết tenant thật nằm trên PG dev chạy tmpfs, `pg_hba trust`;
  - P1: `serve` chỉ chạy `-dev` (token công khai, một token cho mọi phòng); không có hãm chi phí;
  - A4: PG dev chứa cả DB test lẫn DB tenant thật, ở khoảng 93 % trần RAM+swap.
  - Nguồn: [lich-su-phien-agent-con-lai.md §3, dòng 84–92](file:///home/luannt/application/notes/lich-su-phien-agent-con-lai.md)
- Dự án backend đa tenant: audit tìm ra 23 lỗ thật (15 khoá Redis thiếu prefix, 5 native query thiếu bind tenant, 3 endpoint nhận tenantId từ tham số). — [backend-bai-hoc-du-an.md §3 "Đa tenant (SILO / BYODB)", dòng 65](file:///home/luannt/application/notes/backend-bai-hoc-du-an.md)
- ragbot: test RLS cần DB nên bảng ENABLE mà không FORCE RLS có thể lọt CI; ý là viết unit test tĩnh không cần DB. Ca thật: `document_service_index` thiếu cả hai. Hàng xóm ồn (P4): tệp 50MB của bot A làm tệp 5KB của bot B chờ hàng giờ. — [ragbot-worktree-thang-6-viec-chua-merge.md §6, dòng 135–142; §4 P4, dòng 89](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- Memory cho bot của khách: "phòng chat của khách có người ngoài, nên hồ sơ chỉ được chứa những gì nói được trước cả nhóm". KHÔNG mang sang: tự tóm tắt bằng LLM, recall bằng vector, lưu bền nguyên văn tin nhắn. — [rag-va-llm-quyet-dinh-ky-thuat.md §7, dòng 155–156](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)

**J. Chi phí và độ trễ**
- ragbot v1 không đo trần cứng trước: gateway p50 7,9 s; khi lỗi 5xx thì p95 110 s; pipeline cắt ở 60 s. — [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 37](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Vector trong Postgres, cosine tính trong Go: đo 22–115 ms ở 1k–5k tài liệu. — [rag-va-llm-quyet-dinh-ky-thuat.md §3, dòng 82](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Telemetry 6.988 lần gọi model local qwen3.8 (dew):
  - token đầu vào mỗi lần gọi: p50 64.966, p90 94.389, lớn nhất 150.045;
  - token sinh ra: p50 417, p90 2.855, lớn nhất 28.828;
  - thời gian tới token đầu: 1,9 s / 25 s / 116 s; thời gian một lần gọi: 11,6 s / 80 s / 530 s;
  - tốc độ sinh 69 / 86 token/s;
  - tổng 452,5 triệu token vào, 8,5 triệu token ra, tỉ lệ 53 : 1: "Chi phí và thời gian nằm ở chỗ đọc lại ngữ cảnh, không ở chỗ sinh";
  - gateway bão hoà khoảng 210 token/s; trần an toàn đo được là 3 routine song song.
  - Nguồn: [dew-routine-qwen-testweb-ai.md §3 "Model local tốn gì (6.988 lần gọi model)", dòng 146–167](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- model-bench 12/10: mở 8 phiên song song thì upstream quá tải, mọi request trả 524. Việc dài chỉ biến thể nothink làm xong (137 lượt gọi, 29,5 phút); hai biến thể có suy luận chết giữa chừng (524 hoặc tràn context). `total_cost_usd` (vd 91,5 USD) do Claude Code tự tính theo bảng giá của nó, "không dùng làm chi phí được". — [app-va-thu-muc-le-con-lai.md §2.1 "model-bench 12/10", dòng 21–32](file:///home/luannt/application/notes/app-va-thu-muc-le-con-lai.md)
- Kinh tế: tính chi phí trên mỗi việc ĐƯỢC CHẤP NHẬN. Ví dụ: 1.000 báo cáo, mỗi báo cáo từ 12 phút xuống 4 phút, tiết kiệm 133,3 giờ, khoảng 13,33 triệu/tháng ở 100.000 đ/giờ, trước khi trừ chi phí. "Giờ công quy ra tiền khác tiền mặt thật." — [ai-doanh-nghiep-mindset-va-do.md §5, dòng 87–89](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Ngưỡng bỏ (ví dụ trong thang V9): cách đơn giản 98 % / $0.01 / 200 ms, EACL 98.1 % / $0.10 / 2 s / 10x maintenance, thì độ phức tạp của EACL không đáng. Chi phí mỗi job thành công = (model + hạ tầng + retry + công kiểm/sửa + vận hành) / số job hoàn thành được xác minh. — [eais-3-thang-v0-v9-va-blueprint-v3.md Phần 1 V9, dòng 59; §2.12, dòng 175](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- "99 %": 5 bước, mỗi bước 99 %, thì cả luồng còn 0,99⁵ ≈ 95,1 %. — [ai-doanh-nghiep-mindset-va-do.md §3, dòng 37](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)

**K. Quyết định về agentic RAG**
- Định nghĩa: workflow = code quyết bước; agent = LLM quyết bước. — [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 126](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Trích nghiên cứu ngoài, 59 nguồn (chủ máy chưa tự đo):
  - agentic thắng ở câu đa bước: FRAMES 0,408 → 0,66; BrowseComp 1,9 % → 51,5 %;
  - cái giá: 2,7–3,9× token, trễ khoảng 1,5×;
  - agent chỉ bằng prompt trên model 7B có thể THUA RAG thường: 0,206–0,239 so với 0,304.
  - Nguồn: [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 128–131](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Quyết định cho EAIS:
  - agentic đứng TRÊN RAG thuần; dùng lại `KnowledgeRetriever` làm tool;
  - đi theo nấc: 0 đồ có sẵn + sửa S4/S5 · 1 router · 2 vòng sửa có trần (chấm đoạn TẤT ĐỊNH) · 3 RAG-8;
  - khoá bằng pack `retrieval_mode`; hôm đó CHƯA đủ điều kiện mở RAG-8;
  - "Nhu cầu của ca KO là chế độ trả lời, không phải agentic."
  - Nguồn: [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 135–144](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Blueprint: chỉ dùng agent "khi workflow cố định không mô tả được bước tiếp và có job đo được"; phải có allowed tools, max steps, deadline, cost, stop conditions; so với workflow trên cùng job. Multi-agent không mặc định. Agent, memory, fine-tune nằm trong nhóm hoãn. — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.11, dòng 167; §2.17, dòng 222](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)

**L. Quyết định về chunking**
- "Chưa nơi nào chứng minh cắt thích ứng thắng cắt cố định." KHÔNG tích hợp mã AdapChunk-App (không có LICENSE, kéo theo PyMuPDF AGPL, không có số đo nào). Port thuật toán split-then-merge của Ekimetrics (MIT) sang Go; ghi chú rằng Ekimetrics tự chọn metric rồi tự chấm trên chính metric đó, và chỉ hơn +0,39 pp. — [rag-va-llm-quyet-dinh-ky-thuat.md §3, dòng 79–81](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Dữ liệu C-1 (báo cáo ghi):
  - RAGAS composite: cắt cố định 512 từ 0,829 so với 0,756 (semantic), thắng 8/12 tài liệu;
  - DeepEval: 0,844 so với 0,832;
  - Hit@4: 0,250 so với 0,217;
  - Context Recall trên bộ 4 tài liệu: `adapchunk_full` thua cắt cố định ở cả 4 (ví dụ 0,858 so với 0,508);
  - "Cấu hình chính `adapchunk_full` chưa từng có mặt trong bảng điểm 12 tài liệu."
  - Nguồn: [c1-adapchunk-rut-gia-tri.md §0, §7.3–§7.6, dòng 21–25, 321–360](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- Hướng đáng thử nhưng chưa ai đo: lấy cửa sổ cố định rồi chỉ thêm 3 ý (bảng/công thức nguyên khối kèm 2 câu ngữ cảnh; tiền tố `structural_path` vào chữ đem đi embed; hybrid BM25 cho mã định danh). Đo bằng nhãn chunk thật, cùng ngân sách token. — [c1-adapchunk-rut-gia-tri.md §9 ý 9, dòng 398](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- ragbot: "tầng chunking không phải chỗ hỏng. Hỏng là bắt nó làm việc của tầng tiền xử lý". P1: sheet 224KB → 2643 chunk con → 27 batch embed → OOM khi tải đồng thời. — [ragbot-worktree-thang-6-viec-chua-merge.md §4, dòng 82, 86](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- Blueprint: Adaptive Chunking "là ứng viên ở D8, không phải định nghĩa EACL"; mức B (chunk đơn giản có metadata) là baseline mặc định. Thí nghiệm chunking phải so dưới cùng ngân sách token ("cùng top-k chưa công bằng"). — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.6, dòng 120–123](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)

**M. Tiêm lệnh (prompt injection)**
- Trích nghiên cứu ngoài (chủ máy chưa tự đo): 5 đoạn độc cho tỉ lệ thành công khoảng 90 %. Sáu khuôn chống: Action-Selector, Plan-Then-Execute, Map-Reduce, Dual LLM, Code-Then-Execute, Context-Minimization. — [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 132–133](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- EAIS giữ nguyên "Bằng chứng được bọc thẻ để chống chèn lệnh". — [eais-2-dinh-nghia-kien-truc-lich-su.md §3, dòng 95](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Audit 30/10 (P2) ghi nhận "tiêm lệnh qua lịch sử cầu"; phòng LLM của cầu không có cổng bí mật; lượt "cầu lai" không qua S9, không có vết. — [lich-su-phien-agent-con-lai.md §3, dòng 83–87](file:///home/luannt/application/notes/lich-su-phien-agent-con-lai.md)
- Blueprint: "Chống prompt injection bằng giới hạn capability, quyền ngoài model, tách nguồn/dữ liệu, validate tool args, egress control, negative test; regex hay prompt 'chỉ dùng context' không là chứng minh"; "output tool có lời chỉ đạo vẫn là data"; ca lỗi F17 "injection trong tài liệu", F34 "skill/tool output đòi mở quyền". — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.11, dòng 167–168; §2.16, dòng 217–219](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- ragbot v2: "chặn lộ prompt bằng cách tất định" (đáng mang sang). — [rag-va-llm-quyet-dinh-ky-thuat.md §2, dòng 68](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)

### Inferences
- Ở cả ba chỗ thử Jev, model quyết định không vượt được cổng "giảm ≥ 30 % lỗi". Cách duy nhất Jev có ích là làm lớp chặn bổ sung chạy bóng, và cách đó cũng có giá: 6 câu loại oan, toàn câu hai ý. Kết hợp với độ dao động 0,43–0,53 quanh ngưỡng 0,5, có thể suy ra: nếu dùng model quyết định thì nó chỉ nên là một tín hiệu, còn ngưỡng và hành vi khi lỗi phải do code app nắm (đúng như bài học dòng 121).
- Hai con số 16/18 và 4/53 ở A/B 05/11 có mẫu số khác nhau, nên không phải phép so cùng tập câu theo nghĩa hẹp. Notes chỉ ghi "3 lượt, 12/12 lượt hợp lệ", không giải thích mẫu số. Kết luận "model không phải nút thắt" vẫn đứng được vì có thêm số 0/10 so với 6/10 trên cùng 10 câu. Nhưng nên trích cả hai.
- Ngưỡng xếp lại xuất hiện với hai giá trị khác nhau: 0,19 ở `rag-va-llm…` §4 và 0,175 ở S6 trong `eais-1…` §2. Notes không nói đó là cùng một ngưỡng ở hai thời điểm hay hai ngưỡng khác nhau. Không nên gộp làm một.
- Nhiều phép đo Jev "mỗi phương án chạy một lần", trong khi chính chủ máy về sau lại đặt luật "≥ 3 lượt mỗi bản" (9–10/52 ý đổi tầng giữa hai lượt). Vậy chênh lệch 23/30 so với 24/30 nằm trong vùng nhiễu mà chính notes đã đo. Đây là suy luận của người đọc, notes không tự nói ra.
- Lớp lỗi lặp lại nhiều nhất không phải "model bịa" (0 câu bịa ở 3/4 bộ đo của EAIS; ragbot P5: "từ chối sai im lặng") mà là **từ chối oan và hỏng âm thầm**: 39/145 câu bị từ chối, 34 lần chặn oan, 13 giờ mất tra cứu không ai biết, NULL vector, `access_groups` vô tác dụng, planport bỏ qua tham số mà vẫn trả 200.

### Gaps
- Kev: notes chỉ có một dòng ("train Kev không bắt buộc trả phí Jev"). Không có kiến trúc, dữ liệu huấn luyện, cỡ gold set hay tiêu chí nghiệm thu. Không tìm thấy kế hoạch chi tiết nào trong notes hay `~/.agents/knowledge`.
- Ý nghĩa của cụm "(75 % ở bộ phát triển, 53 % ở bộ độc lập)" đi kèm "≥ 14/80 nhãn sai" không được giải thích trong notes (75 % và 53 % là tỉ lệ gì?). Tài liệu gốc (`…jev-audit-2410`) không còn trong notes nên không đối chiếu được.
- Kết quả chạy bóng của "Jev bổ sung cho rerank" sau 24/10: không có số nào được ghi.
- Tiêm lệnh: chủ máy chưa có số đo tự chạy (tỉ lệ thành công, negative test) trên hệ của mình. Chỉ có số trích nghiên cứu ngoài, các phòng thủ theo kiến trúc và một phát hiện audit (P2).
- Chi phí trên mỗi việc được chấp nhận: chưa có số thật nào, chỉ có ví dụ minh hoạ (1.000 báo cáo) và công thức. Audit 30/10 ghi "không có hãm chi phí".

## Câu hỏi 2: Phép đo đã lật đổ những niềm tin nào?

### Takeaway
Ít nhất mười niềm tin phổ biến bị chính số đo của chủ máy bác. Đáng nhớ nhất là sáu:
- "model quyết định là tất định";
- "confidence bằng độ đúng";
- "ngưỡng điểm quyết được khi nào im";
- "model là nút thắt";
- "chunking thông minh thắng cắt cố định";
- "bộ câu tự sinh và điểm tăng là tiến bộ thật".

### Cited Findings
- **"Model quyết định là tất định"** bị bác: xác suất dao động 0,43–0,53 cắt qua ngưỡng 0,5; 3 lần lật/132 câu; "100 %" chỉ có trên 30 task tổng hợp chạy một lần, task thật đạt 54–100 %. — [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 106–108](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Confidence = correctness"** bị bác: 0,90 so với 0,63 cho cùng một ý; `model_confidence` bị loại khỏi trường quyết định; "Độ giống nhau KHÔNG phải xác suất đúng". — [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 122](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md); [ai-doanh-nghiep-mindset-va-do.md §2, dòng 25; §5, dòng 78–85](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md). C-1 cũng báo confidence 0,90 trên đúng lượt chọn chiến lược mà accuracy thật chưa kiểm được. — [c1-adapchunk-rut-gia-tri.md §7.1, dòng 295–301](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- **"Ngưỡng điểm quyết được khi nào im"** bị bác: điểm câu bẫy 8,3–23,4 chồng lên điểm câu đúng 4,8–48,3. "Đây là phán đoán NGHĨA". — [rag-va-llm-quyet-dinh-ky-thuat.md §4, dòng 95](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Model là nút thắt / đổi model sẽ chữa"** bị bác: cầu "model + vai chuyên gia" 16/18 so với EAIS chỉ dùng tài liệu 4/53; lỗi đắt nhất là cấu hình (12/16 vai ACL thiếu trong `policy.yaml`). Ngược lại, "model tự do thay được tài liệu" cũng bị bác: 0/48 ở câu tra cứu. — [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 14–15](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md); [rag-va-llm-quyet-dinh-ky-thuat.md §5, dòng 118](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Hệ RAG thất bại vì thiếu kỹ thuật"** bị bác: ragbot v1 có 129.785 dòng `src/` và 6.495 unit test, nhưng gốc là "chưa bao giờ đo được đúng sai trên một việc có người dùng thật"; 42/55 kế hoạch được viết trước ảnh chụp DB dev. — [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 7–14](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Chunking thích ứng bằng LLM thắng cắt cố định"** bị bác trên dữ liệu C-1 (0,829 so với 0,756). Nhưng chính phép so sánh cũng lệch, vì baseline được đọc 1.956 từ so với 572/547. Tức là cả niềm tin lẫn bằng chứng phản bác đều cần đo lại cùng ngân sách token. — [c1-adapchunk-rut-gia-tri.md §0, dòng 21–26](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- **"Selector chọn đúng 86 %"** bị bác: con số tính lại sau khi sửa nhãn; trên bộ 40 tài liệu chưa sửa nhãn chỉ có 50 %. — [c1-adapchunk-rut-gia-tri.md §0, dòng 25; §7.1, dòng 297–301](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- **"Điểm tăng là tiến bộ thật"** bị bác: 1 → 8 thực chất 1 → 3 do rò đáp án; cs100 73 % so với câu thật 14 %; ragbot v1 0 % → 86 % trong 2 giờ chỉ vì 429/5xx được tính là sai. — [eais-1-bai-hoc-tenant-dau-tien.md §1, dòng 11; §4, dòng 57](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md); [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 19](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"HALLU=0"** bị bác: tệp verdict của chính repo ghi 12/200. — [rag-va-llm-quyet-dinh-ky-thuat.md §1, dòng 20](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Luật tuyệt đối 'mọi số phải có nguồn' là an toàn hơn"** bị bác: 6 vòng soát đều tìm ra đường lách; câu trả lời tệ hơn, 10/72 so với 20/72. — [eais-1-bai-hoc-tenant-dau-tien.md §7, dòng 87–89](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- **"Cổng hợp lệ liệt kê dạng lỗi là đủ"** bị bác: 135/135 câu "bận" vẫn được dấu HỢP-LỆ. — [eais-1-bai-hoc-tenant-dau-tien.md §2, dòng 35](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- **"GREEN = được nhận" và "báo cáo bị bác = sai hết"** đều bị bác: 18 audit GREEN bị ghi KHÔNG-ĐẠT; báo cáo bị bác vẫn đúng 95 % phần phát hiện (144/152). — [dew-routine-qwen-testweb-ai.md §4–§5, dòng 171–181](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- **"Stop hook là cổng mạnh nhất"** bị bác: 7 đường vòng; "mọi cổng chạy trên máy của bên bị kiểm chỉ là lời khuyên". **"Vai soát không có quyền sửa thì an toàn"** cũng sai, vì vai đó vẫn có Bash. — [lam-viec-voi-agent-cong-va-do.md §1–§2, dòng 21–22, 49](file:///home/luannt/application/notes/lam-viec-voi-agent-cong-va-do.md)
- **"Ca KO cần agentic"** bị bác: nhu cầu là chế độ trả lời. — [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 144](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- **"Tương thích API là tương thích hành vi"** bị bác (ghi như nguyên tắc, không kèm số): tương thích có 3 mức API, năng lực, hành vi. — [ai-doanh-nghiep-mindset-va-do.md §5, dòng 74–76](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Ghi chú về nguồn: chủ máy tự đánh dấu "deterministic shell quanh probabilistic core", "AI proposes → software validates", "normalized ≠ verified" là **không phải câu của QuânIT** (đừng trích nhầm). Các con số 5 %, 90 %, 95 %, 100 % trong video là nói miệng, không dùng làm ngưỡng. — [ai-doanh-nghiep-mindset-va-do.md §1, dòng 13](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)

### Inferences
- Mẫu chung của các niềm tin bị lật: một con số tổng (accuracy, composite, GREEN, HỢP-LỆ, confidence) được tin mà không ai kiểm **mẫu số và cách sinh ra nó**: nhãn sửa sau, câu tự sinh, lỗi hạ tầng tính là sai, cổng chỉ liệt kê lỗi, lượng ngữ cảnh khác nhau.
- Nhiều niềm tin bị lật là của chính chủ máy hay đội của anh lúc đầu, chứ không phải của bên ngoài: 9 ngày vá trong khuôn sai; luật "2 vòng KHÔNG ĐẠT ⇒ đổi thiết kế" áp 5 lần rồi vẫn bị vượt. Vì vậy đây là bằng chứng mạnh để khuyên **cổng máy** thay cho **lời dặn**.

### Gaps
- Không có phép đo lặp lại (≥ 3 lượt) cho bảng Jev, nên không biết chênh lệch 23/30 so với 24/30 hay 31/36 so với 27/36 có ổn định không.
- Chưa có phép đo cùng ngân sách token cho chunking: chưa biết khi cân bằng số từ ngữ cảnh thì chiến lược nào thắng.

## Câu hỏi 3: Chủ máy đã rút ra và áp dụng những bài học, luật nào?

### Takeaway
Các luật đã chốt xoay quanh bốn trục:
1. Tất định nằm ở code quanh model: app giữ ngưỡng, có 3 vùng chặn / cho qua / chuyển người, lỗi thì lùi về đường tất định, model chỉ đề xuất còn bộ kiểm duyệt.
2. Quyết theo bằng chứng và theo LOẠI câu, không theo confidence hay hình thức chữ.
3. Đo cho tin được: băm bộ câu trước, câu thật, nhánh nền, ≥ 3 lượt, người chấm độc lập, cổng kiểm điều kiện dương.
4. Cổng máy thay cho lời dặn.

### Cited Findings
- "Phần tất định nằm ở code bọc quanh model: ngưỡng do app giữ; 3 vùng (chặn / cho qua / chuyển người); lỗi thì lùi về đường tất định." — [rag-va-llm-quyet-dinh-ky-thuat.md §5 "Bài học", dòng 121](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Phân vai: "LLM làm ngôn ngữ · model nhỏ làm vector và xếp hạng · phần mềm giữ sự thật, quyền, số, trạng thái. Lọc tenant, quyền, phiên bản luôn là việc của phần mềm." — [rag-va-llm-quyet-dinh-ky-thuat.md §2, dòng 59](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Bảy nguyên lý RAG: Đúng trước, thông minh sau · Ranh giới mạnh nhất nằm gần cỡ đích · Metric nội tại là CỔNG, không phải MỤC TIÊU · Quyết định tất định; lý do đi theo dữ liệu · Bằng chứng ≠ ứng viên · Không fallback âm thầm · Mỗi thành phần thêm vào phải có giả thuyết, có số, có đường lui. — [rag-va-llm-quyet-dinh-ky-thuat.md §3, dòng 84–91](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Bảy bất biến dùng làm bảng kiểm khi review code có model: LLM không phải nguồn sự thật · Policy độc lập với model · Thiếu dữ liệu ≠ false · Timeout ≠ giao dịch thất bại · Đúng schema ≠ đúng · Đổi model là phải đo lại · Audit phản ánh sự kiện thật. Không bao giờ coi `UNKNOWN` là `FAILED`. Không hardcode fallback sang model chưa kiểm. — [ai-doanh-nghiep-mindset-va-do.md §5, dòng 57–76](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Cổng 9 câu trước khi làm việc có AI. Câu 5: "Phần nào không cần AI?". Câu 7: "Thiếu hay mâu thuẫn thì làm gì?". Câu 8: "Ai cam kết độ chính xác?". Áp vào EAIS (02/11) thì câu 1 và câu 8 trượt ở MỌI việc. — [ai-doanh-nghiep-mindset-va-do.md §4, dòng 41–53](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Thước 24 câu, chấm 2 lớp ĐẠT / KHÔNG ĐẠT ("một phần" là KHÔNG ĐẠT). Luật chặn: câu 1 hoặc câu 4 KHÔNG ĐẠT thì mọi kết quả phải ghi là "trên dữ liệu giả lập". EAIS chấm theo thước này ngày 05/11: ĐẠT 11 · KHÔNG ĐẠT 12; MVP M1–M5 0/5. — [ai-doanh-nghiep-mindset-va-do.md §6, dòng 93–106](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md); [eais-2-dinh-nghia-kien-truc-lich-su.md §4, dòng 99](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Cách đo cho tin được:
  - khai trước khi chạy: băm bộ câu trước, mỗi phương án chạy ĐÚNG MỘT lần, ngưỡng chọn trên bộ phát triển, luật chấm không đổi sau khi chạy;
  - dùng câu thật, không dùng câu tự soạn;
  - nhánh nền bắt buộc ("A/B thiếu nhánh 'model + vai' chạy trên cùng câu là không hợp lệ");
  - ≥ 3 lượt mỗi bản;
  - người sửa không thấy bộ giữ lại; có cổng soi đáp án rò vào lời dặn;
  - brief cho người chấm độc lập có nhãn cho câu phải im: IM ĐÚNG / NÓI BỪA / KỲ VỌNG LỖI THỜI;
  - cổng hợp lệ kiểm điều kiện DƯƠNG.
  - Nguồn: [ai-doanh-nghiep-mindset-va-do.md §7, dòng 108–123](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Luật rút từ tenant đầu tiên, đã ghi vào skill `khuon-bai-toan` của repo EAIS và vào luật chung (mục "Tự hỏi" số 5 của `~/.agents/AGENTS.md`):
  - lời giải tạm nằm ngoài hệ phải có hạn ngày, có ADR, và việc đưa nó vào hệ phải đứng ĐẦU lộ trình;
  - làm năng lực trước, tinh chỉnh sau;
  - A/B thiếu nhánh nền là không hợp lệ;
  - thiếu phiếu nhận case thì cổng máy chặn (`kiem-thu.sh` trả rc=4; đã phá thử 9 ca).
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §3, dòng 44–49](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Quy trình đưa khách mới lên (6 pha, có cổng):
  - pha 0: ≥ 30 câu THẬT có đáp án, tách sẵn phát triển / giữ lại; "không có bộ câu + đáp án của khách thì CHƯA dựng";
  - pha 2: cấu hình theo loại câu, CHỈ bằng pack, lõi không có `if tenant`;
  - pha 3: ≥ 3 lượt, nhánh nền;
  - pha 4: cấm vá theo từ, theo câu;
  - pha 5: cảnh báo khi nhà cung cấp trả 4xx; môi trường đo tách khỏi bot thật; kết luận phải qua người soát độc lập.
  - Nguồn: [eais-1-bai-hoc-tenant-dau-tien.md §5, dòng 62–71](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Dấu hiệu sớm là đang đi sai: thêm regex hay danh sách từ cho câu của khách; lời dặn có chữ trùng với đáp án; điểm tăng mà chưa chạy bộ giữ lại; nhánh nền thắng nhánh hệ; 2 bước liên tiếp không tăng. — [eais-1-bai-hoc-tenant-dau-tien.md §6, dòng 73–81](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- Hồ sơ tenant: `che_do_tra_loi` có hai giá trị (`chi_bang_chung` / `bang_chung_va_kien_thuc_nghe`). `kieu_y`: bằng chứng phải dẫn nguồn; kiến thức nghề phải có nhãn; số phải có nguồn hoặc có nhãn loại số. Nguồn "không bao giờ dùng": tin chat, ghi chú nội bộ, đính chính chưa duyệt. Mức M0: chế độ "kiến thức nghề" chỉ bật khi model cục bộ qua được bộ đo; không thì lùi về RAG chặt. — [eais-2-dinh-nghia-kien-truc-lich-su.md §2, dòng 34–55](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Đổi model như một lần phát hành: ứng viên → kiểm năng lực → bộ ca offline → test an toàn → chi phí và độ trễ → chạy bóng hoặc canary → duyệt → kế hoạch rollback. — [ai-doanh-nghiep-mindset-va-do.md §5, dòng 74](file:///home/luannt/application/notes/ai-doanh-nghiep-mindset-va-do.md)
- Bài học đánh giá từ C-1, mang sang ragbot và EAIS:
  - so chunking cùng ngân sách token;
  - đo truy hồi bằng nhãn chunk thật;
  - chốt nhãn trước khi chạy dự đoán, lưu trong git;
  - không để fallback lặng lẽ (ghi `degraded=true`);
  - không ghép điểm từ nhiều lượt chạy;
  - thước tự thân phải trung lập với giả thuyết;
  - luôn có nhánh nền đơn giản nhất;
  - đặt cấu hình chính vào bảng chính.
  - Nguồn: [c1-adapchunk-rut-gia-tri.md §9, dòng 388–397](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- Chấm theo từng phát hiện, không theo cả báo cáo. Trạng thái routine không phải chất lượng sản phẩm. Việc sửa nhỏ có oracle là chỗ model local làm tốt nhất. Ghi và kiểm model thật trước khi chấm model. — [dew-routine-qwen-testweb-ai.md §5, dòng 178–184](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- Dùng audit của model local: "tin phần vị trí code và cơ chế; phần con số, phần 'bác tài liệu gốc' và phần hành vi thư viện thì phải kiểm lại trước khi dùng". — [testweb-ai-19-bao-cao-audit-qwen.md "Model local viết audit", dòng 195](file:///home/luannt/application/notes/testweb-ai-19-bao-cao-audit-qwen.md)
- Cổng: "CI BÁO đỏ, còn thứ CHẶN được merge luôn là git host"; "Cổng chặn oan là cổng sẽ bị tắt"; "Con số nào không truy được về một lệnh đã chạy thì XOÁ, không làm mềm". Bốn số đo của hệ cổng: lỗi thoát lưới / tháng · phút người đọc / mỗi thay đổi · tuổi phát hiện chưa xử lý · % vòng lặp do đề bài sai. — [lam-viec-voi-agent-cong-va-do.md §1–§4, dòng 19, 45, 56–63, 72](file:///home/luannt/application/notes/lam-viec-voi-agent-cong-va-do.md)
- Thang V0–V9: "Known structure must remain known structure. AI should only resolve what is actually uncertain."; "model output ≠ truth"; V9 so 4 nhánh Manual · Direct LLM · Simple RAG/AI · EACL trên correctness, wrong confident answers, permission violations, human correction, latency, cost… — [eais-3-thang-v0-v9-va-blueprint-v3.md Phần 1, dòng 9, 52, 58](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Blueprint (đánh dấu "còn đúng, đã thành luật"): tenant từ identity; lọc quyền trước model; model đề xuất, kiểm tất định duyệt; mỗi run gắn version bundle; "không lưu được vết thì không giao câu trả lời". — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.18, dòng 235](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Tái hiện có 3 loại: trace inspection · deterministic replay trên snapshot · model rerun "không hứa trùng từng chữ". Không lưu chain-of-thought. — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.11, dòng 169](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Memory cho bot: mang sang `USER.md` do người viết (≤ 2 KB), `MEMORY.md` một mục một bài học có nguồn có ngày, trần byte, nhãn nguồn, sha của hồ sơ ghi vào vết, có ca kiểm. — [rag-va-llm-quyet-dinh-ky-thuat.md §7, dòng 148–154](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)

### Inferences
- Câu "determinism lives in the code around the model" khớp gần nguyên văn với dòng 121 của `rag-va-llm…` §5. Đây là luật được rút **từ số đo Jev**, không phải lấy từ video: chủ máy tự ghi rằng "deterministic shell quanh probabilistic core" không phải câu của QuânIT.
- Luật "chốt chặn theo LOẠI câu" và cặp `che_do_tra_loi` / `kieu_y` là lời giải cấu hình cho đúng lớp lỗi đo được ở tenant đầu (3/39 so với 5/9). Có thể dùng chúng làm ví dụ cho khuyến nghị "router theo loại câu + chế độ trả lời theo tenant".

### Gaps
- Notes không cho biết các luật trên đã được cài thành cổng máy ở runtime EAIS tới đâu. Lộ trình 0a–12 có bước 10 "chế độ trả lời". Worktree `w-prov` có các bước 0b–10 chưa commit. EAIS dừng ở `b1a1ebd` (11/11) "chờ chủ dự án chọn khuôn". — [eais-2-dinh-nghia-kien-truc-lich-su.md §3, §5, dòng 69–85, 136](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md); [ghi-chu-con-lai-may-cu.md §4, dòng 84](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Thước 24 câu chấm ĐẠT 11 · KHÔNG ĐẠT 12, cộng lại là 23/24. Notes không giải thích câu còn lại.

## Câu hỏi 4: Những gì còn chưa đo hoặc còn mở trong notes?

### Takeaway
Phần còn mở tập trung ở bốn chỗ:
- **mô hình quyết định tự huấn luyện (Kev):** chỉ có ý định;
- **lặp lại phép đo:** Jev chạy một lần; chunking chưa cân ngân sách token; thí nghiệm memory pha B chưa chạy;
- **cache và hội thoại nhiều lượt:** phạm vi khoá cache là CHUA-DO;
- **vận hành thật:** MVP 0/5; ngưỡng nghiệm thu để trống; chưa có số chi phí trên việc được chấp nhận; chưa tự đo tiêm lệnh.

### Cited Findings
- Kev: chỉ có ý định "train Kev không bắt buộc trả phí Jev", kèm bước tiếp "gold set nhỏ có người duyệt theo loại claim; không coi nhãn Jev là ground truth". Trạng thái sửa luồng review nicetrips: CHUA-DO. — [ghi-chu-con-lai-may-cu.md §7, dòng 112–113](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Câu quyết còn treo ngày 05/11 (số liệu nghề từ model có nhãn): mới là "Khuyên: có", chưa ghi đã chốt. — [eais-1-bai-hoc-tenant-dau-tien.md §7, dòng 83–91](file:///home/luannt/application/notes/eais-1-bai-hoc-tenant-dau-tien.md)
- RAG-8 (nấc agentic): "Hôm đó CHƯA đủ điều kiện mở". — [rag-va-llm-quyet-dinh-ky-thuat.md §6, dòng 144](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)
- Trạng thái EAIS ngày 05/11: MVP M1–M5 0/5 cổng; L4 WORKFLOW và L5 EVENT 0 dòng mã; chưa có xác thực thật (`serve` chỉ chạy `-dev`); test 2.462 tên, 2.236 pass / 1 fail (môi trường) / 225 skip (221 vì không có Postgres). — [eais-2-dinh-nghia-kien-truc-lich-su.md §5, dòng 130–134](file:///home/luannt/application/notes/eais-2-dinh-nghia-kien-truc-lich-su.md)
- Audit EAIS 30/10: "Đã sửa sau đó chưa: CHUA-DO"; từ `ed3f14a` tới HEAD có 62 commit [đo 19/11]. Audit tự ghi "phủ 0% ở mọi nơi". — [lich-su-phien-agent-con-lai.md §3, dòng 78, 93](file:///home/luannt/application/notes/lich-su-phien-agent-con-lai.md)
- Thí nghiệm memory pha B "chưa chạy" (khoảng 48–60 lượt), có ngưỡng lật chốt trước (B-M0 phải giảm truy hồi ≥ 30 %, ≥ 5/6 cặp cùng chiều…). — [lich-su-phien-agent-con-lai.md §4, dòng 101–113](file:///home/luannt/application/notes/lich-su-phien-agent-con-lai.md)
- C-1:
  - ngưỡng nghiệm thu (Hit@5, Faithfulness, độ đúng trích dẫn, p95 độ trễ) "để trống cho tới khi có benchmark";
  - bootstrap CI và Bonferroni "chưa từng chạy";
  - 126 hàm test chưa chạy (CHƯA ĐO);
  - chưa có benchmark vector-only so với hybrid;
  - rủi ro ngưỡng 0,5 áp lên logit reranker: CHƯA ĐO;
  - narrator làm vector mất tên riêng: suy luận, CHƯA ĐO;
  - ragbot chép code C-1 tới đâu (license): CHƯA ĐO.
  - Nguồn: [c1-adapchunk-rut-gia-tri.md §4, §6, §8, §10, dòng 182, 211–212, 254, 278, 286, 403](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)
- ragbot:
  - giá trị condense đang chạy trong DB: CHUA-DO; khoá semantic cache có scope theo conversation hay không: CHUA-DO;
  - bộ test 2–4 (hồi quy số chunk, tách retrieval, đúng khoá cache) tìm theo tên tệp ra 0, "thiếu" là CHUA-DO;
  - 8 việc chưa merge (gồm RBAC route ghi/xoá: "lỗ hổng vẫn mở ở HEAD") áp được hay test xanh: CHUA-DO;
  - "167 passed / 1595 passed" là lời agent tự khai, CHUA-DO.
  - Nguồn: [ragbot-worktree-thang-6-viec-chua-merge.md §2, §3, §5, dòng 41, 46, 76, 119–127](file:///home/luannt/application/notes/ragbot-worktree-thang-6-viec-chua-merge.md)
- workgpt ragbot: có bot nào chứa `${sender_` (làm phá cache) không: CHUA-DO; `$executeRawUnsafe` khai thác được không: CHUA-DO. Đũa Buông: cấu hình thật trong DB có khớp luật không: CHUA-DO. — [ghi-chu-con-lai-may-cu.md §2, §8, dòng 35, 39, 123](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Độ trễ: "Chưa đo tương quan giữa con số này [TTFT p90 25 s] với số routine chạy song song." — [dew-routine-qwen-testweb-ai.md §3, dòng 167](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- Cổng của routine: `only_changed` "chưa từng bị phá"; "các cổng còn lại đã dựng nhưng chưa có số đo về việc chặn". — [dew-routine-qwen-testweb-ai.md §5, dòng 185–189](file:///home/luannt/application/notes/dew-routine-qwen-testweb-ai.md)
- Blueprint: F01–F36 chỉ là "test intent; phải thành fixture + assertion mới gọi là test". Evidence ≠ context, 9 nhánh kết thúc, OutcomeUnknown, baseline B0–B3: "còn đúng; eais-2 không ghi đã cài". Bản `EACL_V3_MASTER_BLUEPRINT.md` (554.806 B) **chưa** được chắt ở đâu. — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.16, dòng 213; §2.18, dòng 236](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md); [ghi-chu-con-lai-may-cu.md §16, dòng 186](file:///home/luannt/application/notes/ghi-chu-con-lai-may-cu.md)
- Unknown còn mở khi viết blueprint: revision thật, app Customer Operations, người nghiệp vụ, ngưỡng/mẫu/chi phí, dữ liệu tiếng Việt đại diện, scorer và test bị skip, provider allowlist. — [eais-3-thang-v0-v9-va-blueprint-v3.md §2.17, dòng 224](file:///home/luannt/application/notes/eais-3-thang-v0-v9-va-blueprint-v3.md)
- Bộ dữ liệu khách: 5 thẻ skill ngành "Khách CHƯA duyệt"; đáp án 10 câu do agent soạn, "khách chưa ký"; tri thức ngành chưa kiểm giấy phép tái dùng. — [00-MUC-LUC.md bảng `du-lieu/`, dòng 31–35](file:///home/luannt/application/notes/00-MUC-LUC.md)

### Inferences
- Chỗ trống lớn nhất cho một báo cáo khuyến nghị là **chưa có vòng đo trên lưu lượng thật sau khi sửa**. Mọi phát hiện về tenant đầu tiên dừng ở 05/11 (bot dừng toàn bộ 05/11 15:58). Các luật đã chốt (chế độ trả lời theo loại câu, `evidence_sufficiency`, ba vùng) chưa có số đo "sau" trong notes.
- Khi khuyến nghị model quyết định tự huấn luyện (kiểu Kev), notes chỉ ủng hộ điều kiện tiên quyết: gold set có người duyệt theo loại claim, không lấy nhãn Jev làm chân lý. Notes không ủng hộ bản thân khoản đầu tư, vì Jev đã không qua cổng ở cả 3 chỗ thử.

### Gaps
- Không có trong notes: số đo tỉ lệ tiêm lệnh thành công trên hệ của chủ máy; số đo chặn oan hay chặn sót của ba vùng sau khi cài; số chi phí và độ trễ đầu-cuối của EAIS trên tenant thật (chỉ có số gateway của ragbot v1 và telemetry model local của dew); bất kỳ thiết kế hay dữ liệu nào của Kev.
- Các tài liệu gốc mà notes trích (`…jev-audit-2410`, `…agentic-rag-{A,C}-0511`, `rag/z-luannt-rag-v2-audit-2610`) không nằm trong thư mục notes, nên không kiểm lại được số gốc. Mọi số ở đây là số đã chắt lọc.
