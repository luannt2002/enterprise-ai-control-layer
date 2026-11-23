KET-LUAN: KHONG-DAT

# Soát độc lập 6 tài liệu ngày 23/11/2026

Người soát chỉ đọc. Tôi chấm theo yêu cầu gốc (a)–(f) và theo nguồn: code C-1 và Kev trong Thùng rác, ghi chú gốc, code của audit-ai-flow-enterprise, transcript phiên. Tôi không chấm theo lời người viết. Ngoài tệp này, tôi không ghi tệp nào trong các cây được soát. Phép thử chạy trên bản chép ở scratchpad.

## 1. Bảng 6 tài liệu

| # | Tài liệu | Yêu cầu | Kết luận | Lý do |
|---|---|---|---|---|
| 1 | `notes/c1-adapchunk-rut-gia-tri.md` | (a) | DAT | Một tệp, đủ "làm gì / giá trị / mất gì khi xoá". Đối chiếu 25 số với repo: 25 khớp. Có lỗi nhỏ (G1, G7) |
| 2 | `notes/rag-luong-chunking-agentic.md` | (b) | DAT | Đủ 4 ý: ý hay của C-1 (9 ý), RAG + adaptive chunking, RAG thuần với agentic, luồng. Đối chiếu 22 số với ghi chú: 20 khớp, 2 lệch nhỏ (G2, G3). Mọi số [snippet] đều mang nhãn |
| 3 | `notes/ai-doanh-nghiep-do-tin-cay-luong-chuan.md` | (c) | **KHONG-DAT** | **CHẶN-1**: chấm "SLM Kev" dựa trên tiền đề sai, rằng Kev không có thiết kế, dữ liệu hay số đo và là "model chưa tồn tại". 30 số khác đều khớp, kể cả mọi khoảng tin cậy tôi tính lại |
| 4 | `notes/ai-doanh-nghiep-tier-dac-ta.md` | (d) | **KHONG-DAT** | **CHẶN-2**: số fan-in, tức trục "phụ thuộc" của yêu cầu, mâu thuẫn với cột "Dựa vào" và đồ thị của chính tệp, ngay ở câu kết luận "C0.2 (6) cao nhất". Đủ khuôn 5 mục. Số chép từ báo cáo 2 và 3: 24/24 khớp |
| 5 | `notes/hoi-dap-ai-rag-20261123.md` | (e) | DAT | Theo transcript, đủ 6 câu hỏi chính trước lệnh "viết hết report ra trước đi" (04:37Z). 19 số khớp. Mục lục đã cũ (G6) |
| 6 | `audit-ai-flow-enterprise/SOAT-LO-TRINH-PLAYBOOK-20261123.md` | (f) | DAT | Trả lời đúng câu "roadmap này đúng không" và chấm cả 4 ưu tiên. Mở 12 chỗ dẫn code: 12 khớp; riêng `number_format` lệch số dòng. Có ghi chú (G5) |

## 2. Lỗi CHẶN

### CHẶN-1 · Tài liệu 3: Kev bị coi là không tồn tại, nên phần "SLM Kev" của (c) chấm sai

Yêu cầu: "(c) … chấm khung 3 tầng + **SLM Kev** + handler".

Tài liệu ghi:
- `ai-doanh-nghiep-do-tin-cay-luong-chuan.md:5`: "Model Kev chỉ có **một dòng** trong notes …, không có thiết kế, dữ liệu hay số đo, nên báo cáo không gán cho Kev thuộc tính nào".
- `:58`: "Kev chưa có số đo nào, … không phải nhận xét về một model chưa tồn tại".
- `:82` (dòng 14): "Kev chưa có thiết kế hay dữ liệu nên không chấm được".
- `:190` (câu hỏi mở). Lỗi lan sang tài liệu 4 ở `ai-doanh-nghiep-tier-dac-ta.md:457`.

Nguồn có sẵn trên máy, và chính phiên này đã đọc:
- `~/.local/share/Trash/files/kev`. Tệp `.trashinfo` ghi `Path=/home/luannt/application/opensource/kev`, xoá ngày 19/11. Remote là `github.com/jaredpalmer/kev`, HEAD `2074cc4` (22/10/2026).
- `kev/README.md:236`: "Each checkpoint ships with a fitted temperature, so its probabilities are calibrated by default. As served, Kev-9B puts at least 0.9 probability on a wrong answer for 2.4% of new-source questions, against Jev's 3.7% … at a 5% error budget, Kev-4B, 9B and 27B can automate 0.52–0.69 of new-source decisions … Jev 0.70. Check a threshold on your own data". Cùng ý ở `README.md:450`.
- `kev/kev/model.py:205-209`: `class PointerHead`, hai phép chiếu tuyến tính, có `temperature` để hiệu chỉnh.
- Tài liệu 6 dẫn đúng các nguồn này (`SOAT-LO-TRINH-PLAYBOOK-20261123.md:36`). Ghi chú gốc `ghi-chu-goc-20261123/kiem-readme-phan-1-5.md:28, :82, :149` cũng ghi "Kev được đọc từ bản clone cục bộ `jaredpalmer/kev` tại commit `2074cc4`". Như vậy hai tài liệu cùng ngày mâu thuẫn nhau, và tài liệu 3 sai.

Vì sao chặn:
- Khung của chủ máy đặt ngưỡng `≥ 0.90` lên xác suất của Kev (transcript 02:59Z, "Decision SLM như Kev", "< 0.90"). README của Kev có đúng con số đo cho ngưỡng này: 2,4% câu sai vẫn được ≥ 0,9 trên nguồn mới, và phần tự động hoá được ở ngân sách lỗi 5%.
- Tài liệu 3 bỏ qua số đo đó và khẳng định Kev không có dữ liệu. Chiều phán quyết (SỬA hoặc BỎ, ngưỡng phải hiệu chỉnh trên dữ liệu của mình) có lẽ vẫn đứng, nhưng phần chấm "SLM Kev" của yêu cầu (c) được làm trên một tiền đề sai.

Đề xuất (tôi không sửa): đọc README, `evals/` và `experiments/` của Kev. Chấm lại các dòng 12, 14, 25, 29 và mục ngưỡng với số của Kev, so với Jev. Bỏ câu "model chưa tồn tại". Sửa theo ở `tier-dac-ta.md:457`.

### CHẶN-2 · Tài liệu 4: fan-in, trục "phụ thuộc" của (d), mâu thuẫn với dữ liệu của chính tệp

Yêu cầu: "(d) … cái nào có độ phụ thuộc thấp hơn? để xem thử core nằm ở đâu".

Tài liệu ghi:
- `ai-doanh-nghiep-tier-dac-ta.md:64`: "Đếm fan-in thì nhóm cao nhất là C0.2 (6), C0.1 (5), C1.2 (5), C0.4 (4), C0.5 (4)".
- `:194`: "C0.2 … fan-in 6 (cao nhất)".
- Cột "Bị dựa vào bởi" ở `:37-62`.

Tôi đảo ngược cột "Dựa vào" của cùng bảng (`:37-62`) và đếm lại đồ thị mermaid (`:165-169`, chú thích "mũi tên chỉ dựa vào"):

| Thành phần | Tệp ghi | Đếm từ cột "Dựa vào" | Đếm từ đồ thị |
|---|---:|---:|---:|
| C0.2 | **6 (cao nhất)** | 3 (C0.4, C1.2, C1.8) | 3 |
| C0.6 | 3 | **6** (C0.7, C0.8, C1.7, C2.1, C2.8, C2.9) | 4 |
| C1.2 | 5 | **6** (thêm C2.10) | 6 |
| C0.4 | 4 | 3 (không có C2.5) | 1 |
| C0.5 | 4 | 3 (không có C2.1) | 2 |
| C1.3 | 1 | 2 (thêm C2.5) | 2 |
| C0.1 | 5 (có C2.3, thiếu C0.3) | 5 (C0.3, C0.4, C0.6, C1.7, C1.8) | 5 |

Đồ thị còn thiếu 5 cạnh mà cột "Dựa vào" có: C2.1→C0.6, C2.4→C0.4, C2.5→C0.5, C2.6→C0.4, C2.8→C0.6.

Đối chứng ngược: 9 dòng (C0.3, C0.8, C1.1, C1.4–C1.8 và các lá T2) được script đếm khớp với số tệp ghi. Nghĩa là script không báo lệch tràn lan.

Vì sao chặn:
- Câu kết luận về "lõi nằm ở đâu" xếp sai thứ tự. C0.2 không phải cao nhất. C0.6 (Vết) có fan-in cao nhất ngang C1.2, mà lại không có trong nhóm "phải làm trước" ở `:64`.
- Người đọc không phân xử được, vì bảng, đồ thị và câu tổng kết cho ba con số khác nhau.

Đề xuất (tôi không sửa): chọn cột "Dựa vào" làm nguồn duy nhất, sinh cột fan-in và đồ thị từ cột đó, rồi viết lại `:64` và `:194`.

## 3. Ghi chú (không chặn)

- **G1 · Cụm tài liệu 1–5, cách so "86% với 50%".**
  - 50% là bộ 40 tài liệu, phần lớn tiếng Anh, confidence trung bình 0,87 (`bao_cao/ket_qua_md/RESULTS_STRATEGY_SELECTION_40.md`). 86,2% là bộ `data_evaluate`, 29 tài liệu tiếng Việt, confidence 0,90. Hai số là hai bộ khác nhau, không phải một bộ trước và sau khi sửa nhãn. Chính tài liệu 1 ở `:299` ghi rằng không còn nhãn trước khi sửa để đối chiếu.
  - `tier-dac-ta.md:71` ghi "'86%' chỉ còn 50% khi chưa sửa nhãn". Câu này sai như viết.
  - `do-tin-cay:44` ghép confidence 0,90 của bộ 29 với độ đúng 50% của bộ 40; confidence thật của bộ 40 là 0,87.
  - Cách nói tương tự xuất hiện ở `c1:392`, `rag:407`, `tier:282`, `hoi-dap:136`.
  - Sửa: nói rõ là hai bộ khác nhau; bài học vẫn là "nhãn bị sửa sau khi có dự đoán".
- **G2 · Tài liệu 2, `rag-luong-chunking-agentic.md:109`: kết luận về regex sai.** Tài liệu tự ghi là chỉ thử phần đầu của regex. Regex thật (`C-1.2/adapchunk/retriever.py:16-17`) bắt đầu bằng `\b`. Tôi chạy thử trên bản chép bằng `python3 -I`:
  - "Điều 5", "Khoản 2 Điều 5", "Nghị định 15/2020", "Thông tư 09/2020": **không khớp**;
  - "Gemini 2.5 Flash", "Luat 59": khớp.
  - Vậy kênh thưởng **không bao giờ bật** cho số hiệu văn bản tiếng Việt có dấu, chứ không phải "tuỳ chữ cái cuối". Chiều kết luận đúng, nhưng chi tiết sai, và thực tế còn nặng hơn.
- **G3 · Tài liệu 2, `:387`: trộn hai hàng của bảng.** Số 74,61 là của CoT-MAE ColBERT; số 70,34 là của "ColBERT fine-tune". CoT-MAE trên Zalo QA 19 là 72,38 (`retrieval_stack.md:169-170`). Kết luận vẫn đứng.
- **G4 · Mức đọc của Magesh lệch giữa hai tài liệu.** Tài liệu 2 (`:125`, `:365`) ghi [trích], "chưa đối chiếu". Tài liệu 3 (`:21`) ghi [read in full, khoảng 100k/169k ký tự]. Nên thống nhất theo `hallucination_causes.md:132`.
- **G5 · Tài liệu 6.**
  - Dẫn `number_format.py:57-61`; dict thật nằm ở `:59-63`.
  - Nhãn "[đo]" cho cổng SUM ở `:35` không kèm lệnh.
  - Playbook đã có đủ 3 chốt ở `ENTERPRISE_AI_PLAYBOOK.md:125`: SUM, ngưỡng vật lý `0<fuel<=400L`, và định mức. Câu "cần thêm kiểm miền giá trị, đối chiếu định mức" vì vậy trùng thứ playbook đã có. Tài liệu tự khai chưa đọc toàn văn (`:3`, `:104`).
  - Số "max RRF ≈ 0,016": tôi chưa chạy thử.
- **G6 · Tài liệu 5: mục lục cũ.**
  - Không trỏ tới tài liệu 6 (viết sau 3 phút).
  - Ghi "7 audit", nay `ghi-chu-goc` có 8 tệp md.
  - Độ phủ workgpt ghi 61%, nay `PHAN-TICH…md:737,752` ghi khoảng 68%.
  - Câu "7 agent chạy xong thì có kết quả gì?" (03:47Z) không có trong phần hỏi đáp.
  - Tỉ lệ "token đọc vào gấp 53 lần" lấy từ telemetry của routine dew (`dew-routine-qwen-testweb-ai.md:165`), không phải từ chatbot doanh nghiệp.
- **G7 · Tài liệu 1.**
  - Thùng rác còn **hai** bản C-1: `Trash/files/C-1` (lấy từ `ragbot/_external_refs`, HEAD `95afe36`) và `C-1.2`. Câu "bản đọc được cuối cùng" (`:3`) chưa chính xác.
  - Các mục CHƯA ĐO ở `:182, :207, :211, :403` không kèm cách kiểm. Hai mục `:207` và `:211` kiểm được bằng đọc code: `retriever.py:134` gọi `compute_score` mà không có `normalize`; `retriever.py:43, 222-224, 263` dựng cache mà không bao giờ xoá.
- **G8 · Tài liệu 3.**
  - `:173` dẫn `b1a1ebd` về lich-su-phien §3 và eais-2 §5, nhưng dòng đó nằm ở `ghi-chu-con-lai-may-cu.md:84`.
  - `:179` dùng "chunk giả 61%", là số của ragbot v1 (`rag-va-llm…md:25`); `PHAN-TICH…md:687` ghi chưa đối chiếu với code hiện tại.
  - `:5` viết "đối chiếu 7 số then chốt" mà không liệt kê 7 số đó.
- **G9 · Tài liệu 4.** Mục "5.1" của từng thành phần là luồng viết bằng chữ, không phải diagram. Yêu cầu ghi "5.1. Diagram (Work flow)"; diagram chỉ có ở cấp tổng (`:116-170`).

## 4. Đối chiếu số (lấy mẫu)

**Tài liệu 1** (nguồn: repo `Trash/files/C-1.2`). 25 mục, đều khớp:
- HEAD `95afe362c428`, ngày 04/05/2026; 31 commit trên `main` và 47 trên mọi nhánh; 8 commit của "Claude"; 0 stash, 0 tệp bị ignore, 0 LICENSE.
- 4.366 dòng trong `adapchunk/`; 16.111 dòng Python; 126 hàm test trong 14 tệp; `evaluate_ragas.py` 1.548 dòng.
- RAGAS 0,8294/0,7555/0,7199/0,7065/0,6399; baseline thắng 8/12, semantic 4/12; DeepEval 0,8437/0,8321; Hit@4 0,2500/0,2167.
- Số từ ngữ cảnh mỗi câu 1.956/886/572/547/1.139, chạy lại đúng lệnh ở §11.
- Bộ 40 tài liệu: 50%, nhầm 7/10 và 8/10. Bộ 29 tài liệu: 86,21%, cờ `recomputed_from_existing_predictions: true`.
- Lỗi parse 176.354/131.072 token.
- Bảng §7.6 khớp `BANG_DIEM_CHINH_THUC_CHUONG_4.md`; câu "58.4%" trích đúng; `STATE_SNAPSHOT.md:412` ghi "AdapChunk(MIT…)".
- 10 luật kiểm chéo khớp `cross_checker.py:44-204`; hybrid 0,65/0,35/0,12, chuyển sang 0,45/0,55, k1 = 1,5, b = 0,75.
- `config.py` 1000/50/100/25/300; `app.py` top-k 8, ngưỡng 0,35, 10.000, không rerank; `app.py:455` gọi selector không kèm block.
- Đủ 28 trường metadata; `data_evaluate` 30 tệp PDF.

**Tài liệu 2** (nguồn: ghi chú `rag-chunking-agentic/`). 20 khớp, 2 lệch:
- Khớp: bảng FlashRAG và mọi Δ (IRCoT −1,8/−2,0/+6,2/+11,4/+8,9; FLARE −12,6/−16,0; Self-RAG −20,7); Qu 90,59/87,37/84,79, ConditionalQA 68,11, 7,44%; Shaukat 0,459/0,415/0,244; Unstructured 53,19/48,23; BGE-M3 69,2/70,4/71,5 và MLDR 62,2/52,5; MKQA 76,6/76,9; Legal Zalo 51,53/64,43; logit −5,65 và 0,0035; Cohere 30–50 truy vấn; Fusion Tax 13–48% và 8–21%; Adaptive-RAG 54,52%, 47,70/37,97, 27,18/3,08 s; BrowseComp-Plus 3,86/55,9/70,1; FRAMES 0,408/0,474/0,66/0,729; Han 65,77→71,01 so với 71,17, 19,27/96,01; số nội bộ EAIS 0,19, 7/12, 0/94, 18, `ILIKE` +1,5.
- Tôi tính lại bảng cỡ mẫu ±9,0/6,4/4,5/3,2 và 3.663/1.648/733: khớp.
- Lệch: regex (G2), trộn hàng ColBERT (G3).
- Số chỉ có [snippet] (Microsoft, ViLegalExpert, OHRBench, HAKARI, Search-R1-GRPO) đều mang nhãn, không được trình bày như đã xác minh.

**Tài liệu 3** (nguồn: ghi chú `do-tin-cay-ai-doanh-nghiep/` và notes gốc). 30 khớp, 2 lệch:
- Khớp: 80/1.000 bản, 102 token đầu, 992/8, 26→42 s; SGLang 2–18/50 bản, 34,35%; API `2026-10-21`; Jev 0,43–0,53, lật 3/132.
- Khoảng Wilson tôi tính lại: 3/132 [0,78%; 6,47%]; 39/145 [20,3%; 34,6%]; 23/30 [0,59; 0,88]; 24/30 [0,63; 0,90]; 0/94 cận trên 3,93%.
- Cỡ mẫu tôi tính lại: 299/473/628; 29/59/149; 0,98^50 = 36,4% và 0,98^100 = 13,3%; 0,05^(1/8) = 68,8%; 0,99^5 = 95,1%.
- Số nội bộ: 12/16 vai ACL, khoảng 13 giờ, 0 câu bịa ở 3/4 bộ, 16/18, 4/53, 0/10 và 6/10, 0/48, 135/135, 73% và 14%, 10/72 và 20/72.
- Đếm phán quyết: GIỮ 14, SỬA 14, BỎ 3.
- Số bên ngoài: Magesh 47/38/61%; SimpleQA 52/22/26 và 1/24/75; Petrov 4,54 và 2,45; VMLU 91,8/96,8 và 65,4/88,2; SEA-HELM 40,52; NĐ 142 mốc 72 giờ/05 ngày/15 ngày; Điều 35 chuyển tiếp 12/18 tháng; QĐ 33 46 hệ, hạn 01/09/2027.
- Lệch: Kev (CHẶN-1); confidence 0,90 lẽ ra là 0,87 (G1).
- Số chỉ có search snippet đều mang nhãn, và tài liệu tự ghi "chưa đủ để trích như sự thật".

**Tài liệu 4**: 24 số chép từ tài liệu 2 và 3 đều khớp: 2,7→98,3; ≥20%; tau-bench; 9,5–15,5; +14,2; 8,3–23,4 và 4,8–48,3; 0,84/0,85; 86%; 17%; 19,27%; 5,8–8,7 lần; 34–61%; +2–10%; 5–25 điểm; 2,4 ms và 981 ms; 01/03/2027 và 01/09/2027… Số thành phần 8/8/10 = 26 khớp. Lệch: fan-in (CHẶN-2); "86%→50%" (G1).

**Tài liệu 5**: 19 số khớp, gồm 30 nơi gọi model (21 LLM, 7 embedding, 2 moderation) cộng 2 điểm quyết định, 33 điểm chạm, 0/8 T0 ở mức CÓ, 41/1.041 tệp, 47%, `default-secret` cần ≥ 32 ký tự (`PHAN-TICH…md:42,51,60,110,353,640,737`), và tỉ lệ 53:1 (452,5 triệu / 8,5 triệu token). Số 61% đã cũ (G6).

**Tài liệu 6** (nguồn: code). Tôi mở từng chỗ, đều khớp:
- `parse_money_vn("4 ngàn") = 4` (chạy trên bản chép). Đối chứng: "4 nghìn" ra 4000, "4k" ra 4000.
- `grade.py:248-269`: timeout thì `retrieval_adequate: True`.
- `local_guardrail.py:543-556`: judge lỗi thì `return None`, tức cho qua.
- Mặc định `observe` ở `_14_…:328,356,392`.
- `tool-executor.service.ts:223-236`: `ON CONFLICT DO NOTHING`, gửi lỗi thì chỉ `status='failed'`.
- `:94` nối `bankfeeds_payment` vào `createOrder`; `bankfeeds.service.ts:97,120` lấy `args.amount` và `args.durationMonths` do LLM điền.
- `ragbot-prisma.service.ts:139,151`: điểm `ILIKE` cộng vào cosine.
- `assist.service.ts:48`: ngưỡng 0,35.
- Sàn cliff 0,2 (`_01_…:162`), áp ở mọi mode.
- `kev/model.py:209` và `README.md:236`.

## 5. Bí mật

- Quét 13 mẫu: AWS `AKIA`, `sk-`, `ghp_`, `github_pat_`, `glpat-`, `xox*`, `AIza`, khoá PEM, JWT, URI DB có mật khẩu, cặp `api_key/secret/password/token=…`, `hf_`, `Bearer`.
- Đối chứng dương: 5/5 dòng giả bị bắt.
- Kết quả trên 6 tài liệu: 0/0/0/0/0/0.
- `'default-secret'` ở `hoi-dap:138` là tên giá trị mặc định trong code chết, không phải bí mật. Tên "server 130" chỉ là tên rút gọn của máy.

## 6. Lệnh đã chạy (tự chạy lại được)

```bash
cd ~/.local/share/Trash/files/C-1.2 && export GIT_OPTIONAL_LOCKS=0
git rev-list --count main; git rev-list --count --all; git log --all --format=%an | sort | uniq -c
find adapchunk -name '*.py' | xargs wc -l | tail -1; git ls-files '*.py' | xargs wc -l | tail -1
grep -rcE 'def test_' tests
cat QA/rescored_12docs_answer/rescored_12docs_answer_scoreboard.md QA/deepeval_reports_by_doc_mistral_large_2411_full/deepeval_12docs_scoreboard.md
# lệnh đếm từ ở §11 của c1 (chạy lại: 1956/886/572/547/1139)
python3 -I <scratchpad>/rx/t.py                 # regex đầy đủ và regex cụt trên 6 chuỗi (G2)
python3 -I (bản chép number_format.py) "4 ngàn" # ra 4
awk (Wilson, cỡ mẫu, lũy thừa)                  # mục 4, tài liệu 3
awk (đảo cột "Dựa vào", đếm cạnh mermaid)       # CHẶN-2
grep (13 mẫu khoá) + tệp đối chứng dương        # mục 5
jq trên transcript phiên 54411838 (user + queued_command) # thứ tự (a)–(f)
cat ~/.local/share/Trash/info/kev.trashinfo; git -C Trash/files/kev log -1; grep README.md (Kev)
stat (index git trong Thùng rác, 6 tài liệu)    # không đổi sau khi soát
```

## 7. Điều tôi không kiểm được

- **Nguồn web gốc** (arXiv, blog hãng, tài liệu chính chủ, văn bản luật): CHƯA ĐO. Tôi chỉ đối chiếu tài liệu với ghi chú gốc, chưa đối chiếu ghi chú gốc với trang gốc. Lý do: phiên soát không mở mạng.
- **Test của C-1, ragbot và workgpt**: không chạy, vì đó là chạy code repo của người khác, ngoài phạm vi soát tài liệu. Số "126 test" chỉ là số đếm.
- **Nội dung trả lời trong chat so với tài liệu 5**: tôi chỉ đối chiếu danh sách câu hỏi theo transcript, chưa so từng câu trả lời.
- **Kev**: tôi đọc README và `model.py`, chưa chạy lại eval của Kev. Các số 2,4% và 0,52–0,69 là số Kev tự báo.
- **Tài liệu 6**: chưa chạy thử "max RRF ≈ 0,016, chỉ còn 1 chunk"; nhãn "[đo]" của cổng SUM không có lệnh để chạy lại; tôi chưa đọc toàn văn `ENTERPRISE_AI_PLAYBOOK.md`, chỉ grep.
