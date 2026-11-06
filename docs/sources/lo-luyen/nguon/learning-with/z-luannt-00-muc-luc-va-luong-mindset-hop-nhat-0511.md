# Mục lục 3 tệp hiểu + luồng mindset hợp nhất (05/11/2026)

> Tệp này **không thêm kiến thức mới**. Nó (1) chỉ đường đọc 3 tệp hiểu, (2) gộp mindset của cả 3 vào **một** luồng để dùng hằng ngày.
> Mọi dòng đều trỏ về tệp nguồn. Phần gộp là 💡 (mình hệ thống hoá), không phải lời của Quân IT, Lauren Tan hay anh đi trước.
> Khung xương là [`LUONG-MINDSET.md`](../../opensource/learning-with/LUONG-MINDSET.md) của learning-with. Tệp này lắp thêm những gì tệp 1 và tệp 3 bổ sung.

## 0. Ba tệp là gì, nối với nhau thế nào

```text
TỆP 2  learning-with @19b49fe ─── MINDSET GỐC: học từ 3 người (Quân IT · anh đi trước · Lauren Tan) + luồng 8 bước
   │                                "nghĩ thế nào"
   ▼
TỆP 3  video Quân IT + research + OmniHub + case study ─── MINDSET MỞ RỘNG + CÁCH VẬN HÀNH + BẰNG CHỨNG KHOA HỌC
   │                                "lõi tất định / rìa xác suất" · làm việc với AI theo vai, brief, phán quyết · người chấm có thật độc lập?
   ▼
TỆP 1  EAIS @f24c0e9 ─── NƠI ÁP DỤNG + BÀI HỌC ĐÃ TRẢ GIÁ
                                    sinh ra đúng mindset (bài dầu 4k) → nở rộng → thu lại → áp cho khách thật → vấp G1–G4
```

| # | Tệp | Mốc | Soát độc lập |
|---|---|---|---|
| 1 | [EAIS — lịch sử phát triển + toàn bộ luồng](../eais/z-luannt-eais-lich-su-phat-trien-0511.md) | `f24c0e9` | ĐẠT |
| 2 | [learning-with — hiểu toàn bộ](z-luannt-learning-with-hieu-toan-bo-0511.md) | `19b49fe` | ĐẠT |
| 3 | [Video QIT "tử huyệt LLM" + research + OmniHub + case study](z-luannt-quanit-video-tu-huyet-llm-0511.md) | 05/11 | **chưa** |
| + | [EAIS — audit lại từ đầu + roadmap tích hợp 8 đường + câu hỏi "lò luyện"](../eais/z-luannt-eais-audit-roadmap-tich-hop-0511.md) | `f24c0e9` | **chưa** |
| + | [**Giải phẫu hệ AI (cái gì trong / ngoài LLM) + mổ EAIS + roadmap ĐỤC LẠI EAIS 11 pha**](z-luannt-giai-phau-he-ai-va-lo-luyen-0511.md) | `f24c0e9` | **chưa** |

---

## 1. Mục lục

### 1.1 Đọc theo mục đích
| Mục đích | Đọc theo thứ tự | Thời lượng ước |
|---|---|---|
| **A. Nắm mindset trong 30 phút** | tệp 2 [§1](z-luannt-learning-with-hieu-toan-bo-0511.md#L17) → [§5](z-luannt-learning-with-hieu-toan-bo-0511.md#L105) → tệp này §2 → tệp 3 [§4](z-luannt-quanit-video-tu-huyet-llm-0511.md#L109) → [§14.4](z-luannt-quanit-video-tu-huyet-llm-0511.md#L899) | [GIẢ ĐỊNH — CHƯA ĐO] |
| **B. Hiểu EAIS và vì sao vấp** | tệp 1 [§1](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L33) → [§2](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L49) → [§5.3 G1–G4](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L125) → [§9.1 bốn luồng](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L191) → tệp 2 [§7](z-luannt-learning-with-hieu-toan-bo-0511.md#L135) → tệp 3 [§9](z-luannt-quanit-video-tu-huyet-llm-0511.md#L408) | |
| **C. Làm việc với AI hằng ngày** | tệp này §2–§3 → tệp 3 [§13.2](z-luannt-quanit-video-tu-huyet-llm-0511.md#L656) (brief, phán quyết, G1–G4) → [§14.6](z-luannt-quanit-video-tu-huyet-llm-0511.md#L927) (soát mù) | |
| **D. Kỹ thuật AI (RAG, tool, router, bằng chứng, compute)** | tệp 3 [§5](z-luannt-quanit-video-tu-huyet-llm-0511.md#L132) → [§12](z-luannt-quanit-video-tu-huyet-llm-0511.md#L459) | |

> ⚠️ Nếu đang học Pilot OmniHub: làm **Buổi 0** trước khi đọc tệp 3 §7, §13 (xem cảnh báo đầu tệp 3).

### 1.2 Mục lục đầy đủ từng tệp
**Tệp 1 — EAIS** (237 dòng)
- [§0 Mốc đối chiếu](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L6) — commit, nhánh, binary đang chạy
- [§1 Một trang](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L33) — 5 chặng: ra đời → nở → thu lại → áp khách → dừng
- [§2 Ra đời](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L49) — bài dầu 4k, WIN MVP, S0–S10, G1–G7
- [§3 Tên đổi 4 lần](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L65) · [§4 Các đợt 20–25/10](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L77)
- [§5 Áp cho tenant thật](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L92) — [5.1 commit](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L97) · [5.2 vận hành](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L112) · [**5.3 gốc G1–G4**](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L125)
- [§6 Hiện tại](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L139) · [§7 Lệnh đối chiếu](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L163) · [§8 Chưa kiểm](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L175)
- [§9 Toàn bộ luồng](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L185) — [9.1 bốn luồng](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L191) · [9.2 chạy thật](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L203) · [9.3 mức hiểu 17,5 %](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L211) · [9.4 phát hiện mới](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L224) · [9.5 vận hành](../eais/z-luannt-eais-lich-su-phat-trien-0511.md#L233)

**Tệp 2 — learning-with** (158 dòng)
- [§1 Một trang](z-luannt-learning-with-hieu-toan-bo-0511.md#L17) — 3 người, 3 câu chốt
- [§2 Lịch sử commit](z-luannt-learning-with-hieu-toan-bo-0511.md#L31) · [§3 Quy ước nhãn](z-luannt-learning-with-hieu-toan-bo-0511.md#L39)
- [§4 Từng tệp](z-luannt-learning-with-hieu-toan-bo-0511.md#L57) — [4.1 quan-it](z-luannt-learning-with-hieu-toan-bo-0511.md#L59) · [4.2 lauren-tan](z-luannt-learning-with-hieu-toan-bo-0511.md#L77) · [4.3 LUONG-MINDSET](z-luannt-learning-with-hieu-toan-bo-0511.md#L95)
- [§5 Ba mindset: khớp và căng](z-luannt-learning-with-hieu-toan-bo-0511.md#L105) · [§6 Audit 10 chỗ lệch](z-luannt-learning-with-hieu-toan-bo-0511.md#L114) · [§7 Soi vào EAIS](z-luannt-learning-with-hieu-toan-bo-0511.md#L135)

**Tệp 3 — video + research + OmniHub + case study** (950 dòng)
- [§0 Một trang](z-luannt-quanit-video-tu-huyet-llm-0511.md#L26) · [§1 Nguồn và mức đọc](z-luannt-quanit-video-tu-huyet-llm-0511.md#L39)
- **Video:** [§2 nội dung](z-luannt-quanit-video-tu-huyet-llm-0511.md#L56) · [§3 kiểm 14 khẳng định](z-luannt-quanit-video-tu-huyet-llm-0511.md#L86) · [**§4 mindset M1–M9**](z-luannt-quanit-video-tu-huyet-llm-0511.md#L109)
- **Research:** [§5 rút logic](z-luannt-quanit-video-tu-huyet-llm-0511.md#L132) (tầng L0–L6, 7 cấp tất định, máy trạng thái số liệu, MCP, RAG, bằng chứng, cache, router, 62 playbook, 1.152 thẻ test) · [§6 lab zip](z-luannt-quanit-video-tu-huyet-llm-0511.md#L274)
- **OmniHub:** [§7 bản ChatGPT (tham khảo)](z-luannt-quanit-video-tu-huyet-llm-0511.md#L295) · [**§13 bản repo thật**](z-luannt-quanit-video-tu-huyet-llm-0511.md#L633) — [13.1 đính chính](z-luannt-quanit-video-tu-huyet-llm-0511.md#L646) · [**13.2 làm việc với AI**](z-luannt-quanit-video-tu-huyet-llm-0511.md#L656) · [13.5 skill](z-luannt-quanit-video-tu-huyet-llm-0511.md#L732) · [13.6 ba skill lõi](z-luannt-quanit-video-tu-huyet-llm-0511.md#L747) · [13.7 phiếu học](z-luannt-quanit-video-tu-huyet-llm-0511.md#L773)
- **Áp dụng:** [§9 soi vào EAIS](z-luannt-quanit-video-tu-huyet-llm-0511.md#L408) · [§10 đề xuất dọn](z-luannt-quanit-video-tu-huyet-llm-0511.md#L432)
- **Đào sâu:** [§12 bảy chủ đề](z-luannt-quanit-video-tu-huyet-llm-0511.md#L459) — agentic RAG · kiểm agent · thực thi tool tất định · định tuyến model · truy hồi · bằng chứng · compute
- **Case study:** [§14 LLM chấm bài của chính nó](z-luannt-quanit-video-tu-huyet-llm-0511.md#L817) — [14.4 mindset](z-luannt-quanit-video-tu-huyet-llm-0511.md#L899) · [**14.5 đo trên 76 lượt soát**](z-luannt-quanit-video-tu-huyet-llm-0511.md#L909) · [14.6 đề xuất](z-luannt-quanit-video-tu-huyet-llm-0511.md#L927)

---

## 2. Luồng mindset hợp nhất (💡)

### 2.1 Năm câu hỏi gốc — mỗi câu chặn một kiểu hỏng
| # | Câu hỏi | Từ đâu | Chặn kiểu hỏng | EAIS đã vấp chưa (tệp 1) |
|---|---|---|---|---|
| Q1 | **Đúng bài toán chưa? Có cần AI không? "Tốt" là phù hợp + chi phí** | Quân IT (tệp 2 §5) | làm đúng một bài sai | **Có — G1, G2:** khách cần trợ lý chuyên gia, mình vá trong khuôn "chỉ trả lời từ tài liệu" 9 ngày (nguồn: ~/.claude/CLAUDE.md, mục "Đã trả giá 2026-11-05") |
| Q2 | **Phần nào là lõi tất định, phần nào để LLM ở rìa?** | Quân IT video "tử huyệt" (tệp 3 §4 M2) | để LLM quyết số / quyền / "xong" | Không — EAIS sinh ra đúng từ câu này (bài dầu 4k, model chỉ diễn đạt; tệp 1 §2) |
| Q3 | **Hai bên đã thấy cùng một bức tranh chưa?** | anh đi trước (tệp 2 §5) | giao việc lệch ý | **Có:** chủ dự án phải "nói lại 1 lần nữa" (tệp 2 §7) |
| Q4 | **Hệ có tự làm đúng và chứng minh bằng chạy thật được không?** | Lauren Tan (tệp 2 §5) | báo xong bằng lời khai | **Có:** 221 test bỏ qua vì không có PG; bot thật chạy mã không có trên `main` (tệp 1 §6, §9.5) |
| Q5 | **Người chấm có thật độc lập không** — mù tác giả, chỉ đọc, đo được sức bắt lỗi? | case study tự ưu ái (tệp 3 §14) + OmniHub soát mù (tệp 3 §13.2) | tự chấm bài | **Có:** 14/76 lượt chấm có quyền ghi, 9/76 kèm lý lẽ người làm, 0/76 khác họ model (tệp 3 §14.5) |

Q1–Q4 là khung có sẵn ở learning-with. **Q2 và Q5 là phần tệp 3 thêm vào.**

### 2.2 Tám bước — mỗi bước bật gì, thêm gì, EAIS dạy gì
Tám bước theo slide Quân IT. Review / Test thấy sai thì quay về Design / Planning; số đo sau Release là đầu vào Ideas vòng sau. **Tám việc, không phải tám agent.**

| Bước | Câu bật (tệp 2 / LUONG) | Thêm từ tệp 3 | Bài học EAIS (tệp 1) | Qua bước khi có |
|---|---|---|---|---|
| **1 Ideas** | Q1: bài toán có thật không, sai mất gì, phần nào chẳng cần AI (cổng 9 câu) | phiếu ≤ 10 dòng **không tên công nghệ** (OmniHub E02); **khuôn đúng chưa** — nhu cầu theo lời khách → năng lực cần → hệ đã có chưa (CLAUDE.md câu 5); Q2 tất định / xác suất | ra đời đúng (bài dầu); **G1:** lời giải làm ngoài hệ, không đưa về | phiếu có dòng "không làm", "phần nào không cần AI", nhu cầu bằng lời khách |
| **2 Brainstorming** | quan sát → giả thuyết → thử; 2–3 phương án cạnh tranh | **đoán trước, có giờ**, rồi mới đo (OmniHub 5 nhịp); **nhánh nền đơn giản nhất chạy trên CÙNG câu**; phép thử phân cột "đo ra ngược thì có làm khác không?" (nguyen-ly-goc) | **G3:** đo không cùng câu | kết quả thử bác được ít nhất một phương án |
| **3 System design** | tốt = phù hợp + chi phí; chốt dạng dữ liệu và ranh giới trước | **"cách đơn giản nhất" đứng TRƯỚC "Chốt"**; máy trạng thái `Raw → Candidate → … → Accepted`; bằng chứng ràng **ID**, không ràng "gần giờ"; 7 cấp tất định tách riêng (tệp 3 §5.2–5.7) | S0–S10 + route AGENT / TOOL khoá = đúng hướng lõi tất định; roadmap "phạm vi rộng nhất" phải thu lại bằng ADR-0013 | bất biến + ranh giới giao dịch + kịch bản lỗi + người canh có tên và ngày |
| **4 Planning** | DB trước, API sau; chia đơn vị kiểm được; giao việc 1→2→3 + 5 yếu tố; AI nhắc lại | brief **≤ 15 dòng**, có **"Xong khi" là một phép thử TRƯỢT được**; thiếu thì AI trả việc; ≤ 3 câu chặn (OmniHub 12 §7) | **G2:** năng lực khách cần xếp ở bước 10, sau các bước tinh chỉnh | brief + bản nhắc lại khớp + sổ test viết trước, đỏ đúng lý do |
| **5 Coding** | điều tra chỉ đọc trước khi sửa; diff nhỏ nhất | Chế độ Học: **người gõ phần lõi**, AI gõ phần dán ống; AI kèm "không khen, nói cái gì vỡ trước" (hoc-cung-toi) | bot thật chạy binary dựng từ cây **chưa commit** | diff nhỏ + build / lint / unit tự chạy |
| **6 Review** | nút thắt đã dời sang Review; phiên khác soi 5 góc | **soát MÙ:** không nhãn tác giả, **không kèm lý lẽ người làm**, chỉ đọc, khác họ model nếu có; lỗi lặp lần 2 → cổng cứng; **lệch quá 2 vòng → dừng, viết lại đề** | **G4:** luật "2 vòng" áp 5 lần rồi bị vượt; 14/76 người chấm có quyền ghi | mỗi phát hiện có `file:line` + kịch bản lỗi + phân loại SỰ KIỆN / ĐỀ BÀI / ĐÁNH ĐỔI |
| **7 Test** | verification = chạy thật; PASS / FAIL / INCONCLUSIVE | phán quyết **do script tính từ mã thoát**; **SKIP là đỏ**; thiếu PG là INCONCLUSIVE; chấm **kết cục**, không lời khai; **pass^k** cho việc trực tiếp với khách; mỗi phép phá phải làm test đỏ | 221 test bỏ qua vì không PG; A/B mỗi câu chỉ 1 lần (chưa đo dao động) | bằng chứng chạy thật + phép phá đã đỏ |
| **8 Release** | người kiểm độc lập với người viết; có đường lùi; số đo về lại bước 1 | tách **Dev Complete** và **Release Ready**; đơn vị đo = **chi phí trên kết quả ĐÃ KIỂM** | 24 commit chưa push, có dòng chặn push; bot thật tắt khi đổi binary | bản đã chạy + cách lùi + số đo + một dòng Gotcha có lệnh |

### 2.3 Luật luôn bật — ở bước nào cũng vậy (gộp, bỏ trùng)
| # | Luật | Nguồn |
|---|---|---|
| L1 | Hỏi / giao / bàn giao: **kể đủ 1→2→3**, nói đang ở chặng nào; nghe xong **nhắc lại** rồi mới mở nhánh mới; câu đã có lời đáp thì khép | anh đi trước (tệp 2); OmniHub luật 3 dòng |
| L2 | Sắp đụng code đang có: **điều tra chỉ đọc trước**, báo cáo có `file:line`, tách sự thật khỏi suy luận | Lauren (tệp 2); OmniHub RE-01 |
| L3 | Ai báo "xong": **đòi lệnh + kết cục**, không nhận lời khai; `rc=0` chỉ là máy có chạy | Lauren; CLAUDE.md; tệp 3 §12.2 |
| L4 | Ràng buộc phải nhắc trong review ⇒ **xoá cả loại lỗi bằng thiết kế → lint / CI → skill** | Lauren (tệp 2) |
| L5 | **Thông tin tác giả là biến gây nhiễu:** người chấm không thấy nhãn, không thấy lý lẽ, không có quyền ghi | case study (tệp 3 §14.4 S2) |
| L6 | **Số chưa đo ghi CHƯA ĐO;** tài liệu, bài báo, agent cũng là lời khai ⇒ **đọc bảng, không đọc phần mở đầu** | CLAUDE.md; tệp 3 §14.2 |
| L7 | **Khuôn ≠ nội dung:** tài liệu dài thì đo xem bao nhiêu là khuôn (báo cáo research 94 %; OmniHub §11 là 390 đề bài) rồi rút bảng sinh | tệp 3 §5, §7 |
| L8 | **Hai vòng là hết:** cùng lớp lỗi 2 vòng soát / 2 bước không tăng / nhánh nền thắng ⇒ dừng vá, xét lại khuôn; chủ đề phân tích 2 lần chưa được trả lời thì không phân tích lần 3 | CLAUDE.md câu 5; OmniHub G3 |
| L9 | **Trạng thái nằm ở sổ / tệp, không nằm trong chat** — đổi phiên, đổi model không mất gì | OmniHub (tệp 3 §13.7) |

### 2.4 Hai chế độ và bốn bậc leo
| | Chế độ **Học** | Chế độ **Thực thi** |
|---|---|---|
| Khi nào | cơ chế mình chưa làm chủ | cơ chế đã "thoát Học": teach-back sạch + 2 câu chuyển giao chưa lộ + tự bắt được lỗi người khác cài, **ở hai lát liền** |
| Ai soạn trước | **người**; AI hỏi lại, phản biện, chấm theo cơ chế | AI được làm nhiều hơn; số bước co giãn theo rủi ro, bước bỏ phải ghi lý do |
| Nguồn | OmniHub 12 §3, §10 (tệp 3 §13.2) | như trên (ĐỀ XUẤT, chưa duyệt) |

**Bốn bậc leo** (LUONG §4): một AI đúng kỷ luật → **người viết ≠ người kiểm** → rào chắn cứng → mở rộng nhiều agent (mỗi agent có DB, cổng, hàng đợi riêng). Tương ứng nấc OmniHub: B1 (gộp kiểm chứng + soát mù) → B3 (cổng cứng từ lỗi lặp) → B7 (nhiều agent).
**Tập trước ở bước 5 → 6 → 7.** Bậc trước chưa xong thì chưa lên bậc sau.

### 2.5 Chỗ các mindset còn căng nhau — chưa gộp được, đừng ép
| Căng | Bên này | Bên kia | Ai quyết |
|---|---|---|---|
| Thứ tự làm | Quân IT video A: chuẩn hoá dữ liệu trước rồi mới AI | bản tóm tắt ChatGPT video C: làm từng phần | giữ cả hai (tệp 2 §5) |
| Model | video "tử huyệt": model nhỏ, một việc, chạy local | frontier + agentic khi câu nhiều bước | đo nhánh nền trên cùng câu (tệp 3 §12.4) |
| Phạm vi | "đừng dựng sẵn nền tảng" | roadmap EAIS "phạm vi rộng nhất" | đã thu lại bằng ADR-0013 (tệp 1 §1) |
| Soát khác họ model | OmniHub dùng Gemini cho soát mù | chính OmniHub ghi hiệu quả **chưa đo**; Chae 2026: khi chấm mù, tự ưu ái gần như biến mất | đo bằng lỗi cài sẵn trước (tệp 3 §14.6) |
| Agentic RAG | có ích ở câu nhiều bước | EAIS chưa đủ điều kiện mở RAG-8 | cổng RAG-8 (tệp 3 §12.1) |
| Người thứ tư của bộ mindset | UB (có nguồn, về thiết kế mã) | Phạm Hiếu (0 nguồn) [SUY RA — ĐÃ BỎ, xem tệp 3 §13.1] | **chủ dự án** (tệp 3 §13.1) |

---

## 3. Mang đi một trang

```text
CÂU HỎI   Q1 đúng bài toán?   Q2 lõi tất định / rìa xác suất?   Q3 cùng bức tranh?   Q4 chứng minh bằng chạy thật?   Q5 người chấm mù và độc lập?
LUỒNG     1 Ideas → 2 Brainstorm → 3 Design → 4 Planning → 5 Coding → 6 Review → 7 Test → 8 Release   (sai thì quay về đúng bước sinh lỗi)
LUẬT      1→2→3 + nhắc lại · đọc trước sửa · đòi lệnh + kết cục · lỗi lặp thành cổng · mù tác giả · chưa đo là chưa đo
          · khuôn ≠ nội dung · hai vòng là hết · trạng thái ở sổ
CHẾ ĐỘ    Học (người soạn trước, AI chấm) → Thực thi (chỉ cơ chế đã thoát Học)
EAIS      sinh ra đúng Q2 · vấp Q1 (G1, G2) · vấp Q4 (test bỏ qua, mã chưa commit chạy thật) · vấp Q5 (người chấm có quyền ghi, kèm lý lẽ)
```

**Một dòng:** Quân IT chọn đúng bài và chỉ ra phần nào phải tất định; anh đi trước giữ hai bên cùng một bức tranh; Lauren Tan biến kỷ luật thành rào chắn và bằng chứng chạy thật; case study nhắc rằng **người chấm cũng phải được kiểm**.
