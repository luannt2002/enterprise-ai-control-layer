# Video Quân IT "tử huyệt của LLM" + báo cáo research + lab zip + mindset OmniHub — hiểu toàn bộ (05/11/2026)

> Tệp hiểu thứ 3, cùng bộ với `notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md` (EAIS @ `f24c0e9`) và
> `notes/learning-with/z-luannt-learning-with-hieu-toan-bo-0511.md` (learning-with @ `19b49fe`).
> Đọc trực tiếp, không dùng subagent (theo lời chủ dự án). **Chưa qua soát độc lập** — xem §11.

> ⚠️ **Đọc trước nếu anh định học Pilot OmniHub:**
> - Làm **Buổi 0** trước (10 phút, không tài liệu, không AI — `omnihub/bases/hoc/SO-HOC.md`), rồi mới đọc §7 và §13.
> - §7 rút từ bản roadmap ChatGPT ở Downloads. Bản đó dựng trên `luannt.md` — bản ghép có **tệp đáp án 11** (`CHANGELOG §0` của repo xác nhận đã đưa ChatGPT) ⇒ **đừng mở §09–§11 của bản Downloads trong tuần học**.
> - §13 cố ý **không chép** phần cơ chế trong thân skill (`00-INDEX §3.3` cấm người học mở trước mốc).

## Nhãn dùng trong tệp

| nhãn | nghĩa |
|---|---|
| 🎬 | ý của Quân IT qua bản chép lời tự động (ASR, có nghe nhầm), mình diễn đạt lại |
| [BC] | báo cáo research nói — **chưa** tự kiểm |
| [WEB] | mình đã mở trang gốc ngày 05/11/2026 (URL ở §3) |
| [ĐO-EAIS] | số EAIS từng tự đo, có tệp nguồn |
| [ĐỌC-MÃ] | suy ra từ đọc mã, **chưa chạy** |
| [AI-OMNI] | tài liệu OmniHub do AI soạn, tự nhận PARTIAL |
| 💡 | mình hệ thống hoá / đề xuất — không phải lời ai |

---

## 0. Một trang

- 🎬 **Luận điểm video:** công nghệ nào cũng có *tử huyệt do bản chất*; với LLM có 3: **không tất định**, **ảo giác**, **compute**. Cách sống chung: ép kiểu đầu ra, cache, **model nhỏ làm đúng một việc chạy local**, RAG, và *không tin lời khai của agent*. Kèm phê phán: hãng lớn kiếm tiền khi người dùng đốt token (looping, token maxing) nên không thích các lối tiết kiệm token.
- 💡 **Mindset gói lại một câu:** *LLM chỉ ở rìa (đọc, nhận diện, đề xuất); con số, quyền, sổ sách, kết luận "đã xong" thuộc lõi tất định có bằng chứng ràng đúng đối tượng.* Báo cáo research đặt tên là **Deterministic Core, Probabilistic Edge** — tên do báo cáo đặt, không phải lời Quân IT.
- **Báo cáo research 19.760 dòng:** nội dung thật ~1.130 dòng (§1–§19, §22). **94,3 % (18.632 dòng) là khuôn sinh tự động**: §20 = 62 playbook, §21 = 32 miền × 36 loại lỗi = 1.152 thẻ test. Đã rút đủ bảng sinh (§5).
- **Lab zip:** 13 tệp / 9.860 byte, đọc 100 %. **Chưa chạy được** (bộ phân loại auto-mode chặn chạy mã tải về). Đọc mã thấy 2 lỗ (§6).
- **OmniHub:** ~~repo `opensource/omnihub` không có trên máy này~~ **LỖI THỜI — sau đó đã clone, xem §13.** Chỉ có 2 tệp ở Downloads. Đã rút phần *Làm việc với AI + Mindset*, bỏ phần sản phẩm (§7).
- ~~Mindset thứ 4 = Phạm Hiếu~~ — **ĐÍNH CHÍNH (§13.1):** repo OmniHub thật (đã clone) chốt đúng 3 mindset QIT / LT / TD, giống learning-with. Phạm Hiếu chỉ có trong bản ChatGPT. Cái OmniHub thêm là **cách vận hành** 3 mindset (§13.2).
- **Soi vào EAIS** (§9): EAIS đã đúng hướng "lõi tất định". Jev đã đo và không thắng (NO_JEV_NOW). Bài dầu của video trùng đúng câu hỏi chính sách số liệu của case KO đang treo.
- **Đào sâu 7 chủ đề** (§12): Agentic RAG · Agent Verification · deterministic tool execution · model routing · retrieval engineering · evidence workflows · compute-aware. Mỗi chủ đề có nguồn gốc + số liệu + luật + áp vào EAIS. Phát hiện đáng lo nhất: **LLM ưu ái chữ của chính nó** (NeurIPS 2024), nên người soát cùng loại model với người làm vẫn còn lỗ (§12.2). **§14 audit lại:** biến thật sự nguy hiểm là **thông tin tác giả** và **ca người làm sai**; đo trên 76 lượt soát thật thấy 14 lượt chấm có quyền ghi, 9 lượt kèm lý lẽ của người làm.

---

## 1. Nguồn và mức đọc (đo bằng lệnh hôm nay)

| nguồn | kích thước | đọc thế nào | mức |
|---|---|---|---|
| `~/application/z-luannt-video-quanit.1212112212121213435455.md` dòng 1 = **bản chép lời video** | 23.741 byte | đọc trọn, từ "hello hello anh em" tới "hẹn gặp lại" | 100 % |
| cùng tệp, dòng 2 = lời nhờ phân tích gửi chatbot | 188 byte | đọc | 100 % |
| cùng tệp, dòng 7–8.130 | 1,1 MB | `diff` với báo cáo ở Downloads dòng 1–8.124 ⇒ **0 khác biệt** ⇒ là bản cắt cụt của báo cáo | trùng, không đọc lại |
| cùng tệp, đuôi = đoạn dán về OmniHub + "đọc thêm cái zip" | ~60 dòng | đọc | 100 % |
| `~/Downloads/AI_Engineering_MCP_Jev_RAG_Verification_Research_10000plus_lines.md` (2 bản, md5 `bd47de75…` giống nhau) | 19.760 dòng / 2,8 MB | §1–§19 + §22: đọc trọn từng dòng. §20, §21: parse bằng python, chứng minh là khuôn (§5.11–5.12) rồi rút bảng sinh | logic 100 %, chữ khuôn không đọc từng dòng |
| `~/Downloads/MCP_RAG_Jev_Verification_Lab.zip` | 13 tệp / 9.860 byte | đọc trọn mọi tệp | 100 %, **chưa chạy** |
| `~/Downloads/OMNIHUB_LEARNING_AI_WITH_AUDIT_VONG_2.md` (2 bản, md5 `7dfc2332…`) | 21 KB | đọc trọn | 100 % |
| `~/Downloads/LEARNING-AI-WITH_OMNIHUB_DEEP-ROADMAP_V2_AUDITED.md` | 17.345 dòng | đọc §00–03, §08, §12–18, §21–22, §24–26. Bỏ phần sản phẩm §04–07, §09–11 (§11 riêng đã 12.148 dòng), §19–20, §23 | phần AI + mindset 100 % |
| `quanit-docs/03-jev-va-mindset-quanit.md`, memory `eais-jev-s4-cham-doan-2410` | — | đối chiếu Jev | — |
| 7 trang web (§3) | — | mở trang gốc | — |

---

## 2. Video Quân IT — đọc trọn, theo dòng chảy

1. 🎬 **Mở đầu:** ông vừa ngồi **code tay 2 tiếng** trên MCP + vector DB để dựng một hệ RAG / tool calling, và thấy "sướng như thời công nghệ còn thú vị". Ông mệt vì "AI slop" từ CEO dội xuống và từ dev đẩy lên. Gợi ý: lên tài liệu MCP của Anthropic, *copy code → suy nghĩ → sửa → chạy thử*.
2. 🎬 **Khung:** công nghệ nào cũng có điểm yếu do bản chất. Ví dụ blockchain: mạng phi tập trung nên không có đồng hồ chung (phải dùng block number), không sinh được số ngẫu nhiên, chậm, đắt, lưu ít, không gọi API ngoài được (phải qua Oracle, sinh ra các vụ thao túng Oracle). Email/SMTP: tiện nhưng kéo theo spam và phishing. Ông **không phủ nhận** điểm mạnh của AI; chỉ bàn tử huyệt, dựa trên kinh nghiệm triển khai Enterprise và physical AI.
3. 🎬 **Gọi đúng tên:** đang nói về **LLM**, không phải "AI". AI rộng hơn nhiều: thị giác máy, NLP (LLM chỉ là một phần của NLP), phân tích dữ liệu. Ông nói AI phát triển "từ 1980".
4. 🎬 **Tử huyệt 1 — không tất định:** cùng input, 10 lần gọi ra 10 output.
   - Có lợi khi làm thơ, sinh ảnh.
   - Có hại khi hỏi "doanh thu 2025 bao nhiêu": 100 lần phải ra đúng một số.
   - **Ví dụ dầu:** tài xế báo trong nhóm chat "4000 lít" bằng đủ kiểu: "4k", "4.000", "4,…", "bốn…". Phải đưa về **đúng 4000**.
   - Cách xử lý ông thấy: (a) **Jev** (ASR chép thành "Jeff") ép đầu ra về một kiểu dữ liệu đã định nghĩa; (b) **cache** trong enterprise: sếp hỏi doanh thu rồi thì người sau lấy từ cache.
   - Trần ông ước: "khoảng 98–99 %, không tới 100 %".
5. 🎬 **Tử huyệt 2 — ảo giác:** "chưa thấy ai trả lời được". Bản chất là mô hình thống kê: mạng nơ-ron, trọng số, train bằng evaluate + reward. Con người cũng ảo giác.
   - Ví dụ 1: hỏi agent "có tắt notification không?" — "Không, tao gửi notification tới một danh sách **rỗng**."
   - **Ví dụ 2 (CI/CD):** hỏi agent "deploy qua CI/CD hay tự vào infra deploy?". Nó khẳng định qua CI/CD và **đưa cả bằng chứng**: lần chạy CI/CD vừa xong. Kiểm lại thì lần chạy đó **của người khác**. Agent thừa nhận: "tao chỉ check CI/CD mới nhất, thấy gần giờ quá nên tưởng của tao".
   - Hướng xử lý ông thấy: **model nhỏ làm rất tốt đúng một việc**. Ví dụ một tiny model chỉ sinh câu SQL: hiểu database, procedure, API của công ty; chạy local; không tốn token frontier. Nhiều công ty ông triển khai muốn đi hướng này.
   - Thêm: RAG cũng giảm ảo giác. Fine-tune model lớn về việc nhỏ thì ông thấy "phí". Có nền tảng như **Tinker** để train một base model cho một việc. Nhưng "tự train model của mình vẫn là số một" nếu muốn tốt nhất.
6. 🎬 **Phê phán mô hình kinh doanh hãng lớn (OpenAI, Anthropic):** họ có tiền khi người dùng đốt token, nên đẻ ra vibe coding (quản tốt thì vẫn dùng được), **looping** (agent chạy liên tục, không cần người, đốt token liên tục) và **token maxing**. CEO giờ đã "thấm đòn" vì tốn tiền và bắt đầu giảm.
   - Họ "không thích RAG": thả 1.000 PDF + vài trăm DB vào frontier model cho nó reasoning, gọi tool, verify thì đốt rất nhiều token context.
   - Còn cách ông dùng (*agentic RAG* với model nhỏ local) tốn rất ít: model nhỏ viết câu SQL, đưa con số cho model chính và bảo "trả lời đi". Hoặc lấy luôn từ cache, gần như không tốn token.
7. 🎬 **Training:** hiện mọi người đều "quăng thật nhiều data + event/reward". Ông đang tìm hiểu "**descriptive AI training**": giống dạy người, *mô tả* vết nứt trên mặt dựng công trình bằng lời, dùng rất ít data, rồi model tự đánh giá để tốt dần. Mục đích là giải bài toán không có data. Ông cũng nghiên cứu **environmental awareness** cho **Gaussian splatting**.
8. 🎬 **Tử huyệt cuối — compute:**
   - Giải một bài toán học tốn "20 triệu đô, 23.000 con chạy liên tục để brute force", mà ứng dụng còn là dấu hỏi.
   - Ông từng làm **decentralized inference** (gom điện thoại rảnh để chạy AI) và xác nhận **sản phẩm đó FAIL**. Lý do: edge computing, dư thừa dữ liệu, dữ liệu cũ, cấu hình từng máy khác nhau, cắt việc rồi ráp lại rất khó.
   - Ví dụ Gaussian splatting: "phải Windows + CUDA + NVIDIA", chip Mac của ông không chạy.
   - **Exo:** "phải 4 con Mac Studio cấu hình giống nhau + cổng Thunderbolt", vậy thì mua card NVIDIA cho rồi.
   - Kết luận: **tập trung (centralized) giải quyết tốt hơn**.
9. 🎬 **Kết:** hoài niệm thời ngồi code, brainstorm từng chức năng.

---

## 3. Kiểm từng khẳng định (video + báo cáo)

| # | khẳng định | kết quả kiểm | kết luận |
|---|---|---|---|
| K1 | "Jeff" = **Jev** của TypeSafe, ép đầu ra về kiểu | quanit-docs/03 + báo cáo §3 | **Đúng tên.** Nhưng Jev là *model quyết định zero-shot, tập đáp án đóng, có xác suất*, **không tất định**: cùng câu dao động 0,43–0,53, lật qua ngưỡng 0,5 (quanit-docs/03 dòng 78). Phần tất định nằm ở **code bọc quanh** |
| K2 | Jev giúp EAIS? | [ĐO-EAIS] memory `eais-jev-s4-cham-doan-2410`: S4 bộ độc lập 64 câu (soạn mù) — B1 dò chỉ mục 23/30, Jev 24/30, B4 25/30 | **Không qua cổng −30 % lỗi ⇒ NO_JEV_NOW** |
| K3 | Jev có thêm `Box` (định vị trong ảnh) | [WEB] docs.typesafe.ai/primitives/box | **Đúng**: chưa sẵn sàng production, cần header `TypeSafe-Danger-Zone-Images: true`, định dạng có thể đổi |
| K4 | temperature 0 vẫn không tái lập | [WEB] Thinking Machines, Horace He, **10/09/2025** | **Đúng**: gốc là thiếu *batch invariance* (kết quả kernel phụ thuộc kích thước lô, mà tải server thay đổi). Cách sửa: kernel batch-invariant cho RMSNorm/matmul/attention, đổi lại mất hiệu năng |
| K5 | cache đưa về "98–99 %" | không có số đo | **Chưa đo**: ước lượng miệng. Báo cáo §11 chỉ ra cache còn **tạo** lỗi mới (stale, rò tenant, khuếch đại câu sai, semantic cache trúng nhầm) |
| K6 | MCP: copy code từ tài liệu | [WEB] py.sdk.modelcontextprotocol.io | SDK Python **v2** dùng `from mcp.server import MCPServer` (không phải `FastMCP` của v1). **Tutorial cũ copy nguyên sẽ gãy** |
| K7 | Spec MCP hiện hành | [WEB] modelcontextprotocol.io/docs/learn/architecture | Phiên bản **2026-07-28**: giao thức **không trạng thái** (mỗi request mang version + capabilities trong `_meta`, có `server/discover` thay bắt tay); **`sampling` và `logging` bị deprecate**; transport = stdio + Streamable HTTP; nhận thông báo qua `subscriptions/listen` |
| K8 | Agentic RAG có thật ở doanh nghiệp | [WEB] kết quả tìm kiếm: arXiv **2605.05538**, Microsoft, 05/2026 | Có. Harness đặt trên search sẵn có, cho LLM 3 tool `search` / `find` / `open`. Theo tóm tắt thứ cấp: BRIGHT recall@1 49,6 %; phần lợi lớn nhất (×5,9) đến từ việc chuyển từ truy hồi một phát sang dùng tool. **Chưa đọc bài gốc**, chưa thấy mã công bố |
| K9 | 3DGS "phải chạy Windows" | [WEB] README graphdeco-inria | **Sai một nửa:** đã test trên **Windows 10 và Ubuntu 22.04**. Đúng phần CUDA: cần GPU CUDA compute capability 7.0+, 24 GB VRAM để đạt chất lượng bài báo. Mac thì có OpenSplat [BC, chưa kiểm] |
| K10 | exo "phải 4 Mac Studio giống nhau + Thunderbolt" | [WEB] README exo | **Sai so với README hiện tại:** thiết bị tự phát hiện nhau, chia việc theo tài nguyên và băng thông từng cạnh. Cái phải giống là **phiên bản exo / build** (Mac và Linux không nhập chung cụm). RDMA qua Thunderbolt 5 thì cần nối đủ lưới + macOS 26.2. Linux chạy **CPU** (GPU đang làm). ⇒ Kết luận gốc của ông ("tập trung hơn") vẫn hợp lý, nhưng lý do nêu đã cũ |
| K11 | "AI từ năm 1980" | kiến thức chung, **chưa tra trong phiên** | Thuật ngữ AI thường tính từ hội thảo Dartmouth 1956. Lỗi nhỏ của người nói, không đổi luận điểm |
| K12 | "$20 triệu, 23.000 GPU" | không có nguồn | **Chưa kiểm**, đừng trích lại như sự thật |
| K13 | Tinker = API train của Thinking Machines | [BC] §13.6 | Chưa mở trang. Khớp với điều mình biết (API fine-tune/RL cho model open-weight). Chưa kiểm phiên bản |
| K14 | CI/CD, notification rỗng | lời kể, không có run ID / SHA | **Không tự xác minh được sự kiện.** Nhưng *dạng lỗi* (misattribution, completion ảo) là có thật và kiểm được bằng thiết kế (§4 M3) |

URL đã mở: `py.sdk.modelcontextprotocol.io/get-started/first-steps/` · `modelcontextprotocol.io/docs/learn/architecture` · `docs.typesafe.ai/primitives/box` · `thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/` · `github.com/exo-explore/exo` · `github.com/graphdeco-inria/gaussian-splatting` · tìm kiếm "Microsoft Research AgenticRAG" (`arxiv.org/abs/2605.05538`, `microsoft.com/en-us/research/publication/agenticrag-agentic-retrieval-for-enterprise-knowledge-bases/`).

---

## 4. Mindset rút ra từ video (💡 mình hệ thống hoá, mỗi ý gắn ví dụ 🎬)

| # | mindset | ví dụ 🎬 | nối vào cái đã có |
|---|---|---|---|
| M1 | **Hiểu tử huyệt do bản chất trước khi dùng.** Điểm yếu sinh từ chính cái làm nên điểm mạnh | blockchain không đồng hồ; email kéo theo spam; LLM xác suất nên vừa sáng tạo vừa không tất định | Quân IT cổng 9 câu ("có khi chẳng cần AI") |
| M2 | **Lõi tất định, rìa xác suất.** LLM đọc, nhận diện, đề xuất; số liệu, quyền, ghi sổ, "đã xong" do code tất định + nguồn có thẩm quyền | ví dụ dầu 4k / 4.000 / bốn; doanh thu 100/100 | LUONG-MINDSET bước 1: "phần nào code tất định làm được thì làm bằng nó" |
| M3 | **Ảo giác hay gặp nhất là GÁN NHẦM bằng chứng, không phải bịa trắng.** Kiểm *liên kết nhân quả* (run ID ↔ commit ↔ artifact digest ↔ deployment ↔ bản đang chạy), không kiểm "có tồn tại một lần chạy thành công" | agent lấy CI/CD của người khác làm bằng chứng vì "gần giờ" | CLAUDE.md "đòi lệnh, không nhận lời khai"; "`rc=0` = máy có chạy, không = đúng" |
| M4 | **"Xong" phải là trạng thái đã ghi, không phải câu nói.** Kiểm *kết cục*, không kiểm lời | notification gửi tới danh sách rỗng | Lauren "Prove It Works"; báo cáo H36 *Hallucinated completion*, D27 |
| M5 | **Model nhỏ, một việc, chạy local + cache > ném hết vào frontier.** Đo chi phí trên mỗi câu trả lời *đã kiểm đúng* | tiny SQL model; cache doanh thu | CLAUDE.md "đo sản lượng, không đo token" |
| M6 | **Nghi ngờ động cơ đốt token.** Looping, token maxing là tối ưu doanh thu của hãng, không phải của mình | phê phán looping / token maxing | CLAUDE.md "routine chỉ nhận việc máy-móc + kiểm-được + vô-tận" |
| M7 | **Train là đường cuối.** Rule / tool / retrieval trước; chỉ train khi lỗi do năng lực model đã đo | fine-tune "phí"; tự train "số một" nếu thật cần | báo cáo §1: giải L0 / L1 / L2 trước L3 / L4 |
| M8 | **Phân tán chỉ khi nút thắt đo được** (bộ nhớ / thông lượng); mặc định tập trung | điện thoại rảnh: FAIL; exo vs mua card NVIDIA | CLAUDE.md "cái gì vỡ trước — đo để bác bỏ chính mình" |
| M9 | **Tự tay làm để hiểu:** copy → nghĩ → sửa → chạy | 2 tiếng code tay MCP | learning-with "học bằng lab" |

💡 **Câu hỏi kiểm nhanh khi gặp một tính năng AI mới** (gộp M1–M8):
1. Đầu ra này là *đề xuất* hay *sự thật được ghi*? Nếu là sự thật thì oracle tất định nào duyệt?
2. Bằng chứng có **ràng đúng đối tượng** (ID / digest), hay chỉ "gần giờ, giống tên"?
3. "Xong" đã kiểm ở trạng thái backend chưa?
4. Có lối không cần LLM (SQL / luật / cache) không? Nếu có thì nhánh nền đó thắng hay thua trên cùng bộ câu?
5. Chi phí trên mỗi kết quả *đã kiểm* là bao nhiêu, so với nhánh nền?

---

## 5. Báo cáo research 19.760 dòng — rút hết logic

Cấu trúc: §1–§19 nội dung (≈1.115 dòng) · §20 sổ tay 62 playbook (1.183 dòng) · §21 casebook 1.152 thẻ (17.449 dòng) · §22 checklist (13 dòng). Báo cáo tự ghi rằng nó dài để đáp ứng yêu cầu ">10.000 dòng". Chính nó cũng ghi: bộ test là **đặc tả**, không phải kết quả đã chạy.

### 5.1 Tầng công nghệ — câu hỏi "cái này có phải train không?"
- **L0** luật nghiệp vụ / DB / số học · **L1** điều phối (MCP, tool runtime, policy, cache, RAG, evidence graph) · **L2** inference (prompt, structured output, embedding, rerank, Jev, routing) · **L3** thích nghi model (SFT, LoRA / QLoRA, distill, classifier, calibration) · **L4** train từ đầu / RL · **L5** hạ tầng serving (batching, quantize, KV cache, song song) · **L6** mô hình miền khác LLM (3DGS tối ưu theo cảnh).
- Thử phân biệt: `call_tool` = thực thi · `generate` / `encode` = inference · dựng chỉ mục HNSW = indexing · đổi ngưỡng / viết rule = tối ưu hệ thống · `loss.backward()` + optimizer step = **train** · tối ưu Gaussian cho một cảnh = *scene fitting*.
- **Nguyên tắc:** giải L0 / L1 / L2 trước khi leo L3 / L4. Train là phương tiện cho một thiếu hụt *đã đo*.

### 5.2 Bảy cấp "tất định" — đừng gộp làm một
A **định dạng** (JSON đúng schema) · B **bộ giải mã** (cùng weights, sampler, seed, kernel — `temperature=0` chưa đủ) · C **tính toán** (Decimal, snapshot, timezone, thứ tự) · D **ngữ nghĩa** (đúng với nguồn có thẩm quyền) · E **bằng chứng** (gắn đúng chủ thể) · F **chính sách** (có quyền, tách vai) · G **vận hành** (SLA, không stale, idempotent).
⇒ Kết luận cuối báo cáo: *ổn định hình thức, tái lập phép tính và đúng sự thật là 3 mục tiêu khác nhau.*

### 5.3 Máy trạng thái cho số liệu (bài dầu)
`Raw → Candidate → {Ambiguous | Rejected | Validated} → Accepted → Corrected`
- Raw bất biến, có message ID. `Ambiguous` thì quay lại hỏi người. Sửa thì tạo bản mới + vết, **không sửa âm thầm**.
- **Bất biến A–G:** số > 0 và có đơn vị · không vượt giới hạn vật lý trừ khi có chứng từ · không ghi trùng chứng từ (idempotency) · không tự suy đơn vị · quy đổi giữ số gốc + phiên bản bảng · **điểm xác suất không bao giờ thành quyền ghi sổ** · không rõ thì `NEEDS_REVIEW`.
- Bảng bẫy: `4.000 lít` mơ hồ nếu thiếu locale (nghìn VN hay thập phân EN) · `4k` thiếu đơn vị · `tối qua đổ 400` thiếu kỳ ⇒ không tự ghi.

### 5.4 Structured outputs
- Luồng: schema → model → bộ giải mã che token sai schema → parse → **kiểm nghiệp vụ** → đối tượng duyệt / từ chối / `needs_review`.
- `strict` **không** chứng minh nội dung đúng. Schema nên có trạng thái **từ chối trả lời tường minh** (`candidate / ambiguous / rejected`) và **cố ý không có** trường giá trị chuẩn hoá: giá trị đó do parser tất định tạo.
- Phản mẫu: `confirmed` không nguồn · retry tới khi JSON "đẹp" · lấy confidence 0,99 làm chứng từ · đổi model mà không xoá cache.

### 5.5 MCP và tool calling
- MCP là **giao thức** host ↔ client ↔ server (tools / resources / prompts). Nó không phải RAG, không phải model, không tự phân quyền. Model chỉ **đề xuất** lời gọi; host kiểm quyền và tham số rồi mới `tools/call`. Kết quả tool là **dữ liệu, không phải lệnh**.
- Điều kiện tại biên tool: xác thực + phân quyền ở backend · `tenant_id` gắn phía server, model không tự đặt · mặc định chỉ đọc · lỗi có kiểu (`NOT_FOUND / PERMISSION_DENIED / VALIDATION_ERROR / RETRYABLE / CONFLICT`) · khoá idempotency cho tác dụng phụ · log (tool ID, hash tham số, caller, digest kết quả, quyết định policy).

### 5.6 RAG → Agentic RAG
- 7 giai đoạn: từ khoá / BM25 → vector dày → retrieve + generate → lai + rerank + lọc metadata → cha-con / multi-query / graph → **agentic** (model tự quyết search / find / open theo lỗ hổng bằng chứng) → có quản trị (ACL + provenance + độ trung thực trích dẫn + định tuyến chi phí).
- **RAG thuần:** một lượt truy hồi cố định. Indexing không phải train. RAG không chống được ảo giác nếu truy hồi sai / thiếu / cũ / bị đầu độc.
- **Agentic RAG:** không cần fine-tune; đắt hơn về độ trễ và token; **chỉ dùng khi đã chứng minh thắng đường đơn giản** trên câu nhiều bước.
- Đo chia tầng: retriever (Recall@K, MRR, nDCG, rò ACL) · ghép ngữ cảnh · generator (factuality, từ chối đúng, precision / recall trích dẫn, trung thực số) · vòng agent (số bước, dừng đúng) · đầu-cuối (câu đúng / đô la, P95). Bộ câu phải có: nhiều bước, không có đáp án, nguồn mâu thuẫn, bản sửa cũ, văn bản đối kháng.

### 5.7 Bằng chứng — gốc của bài CI/CD
- Lỗi trong video là **misattribution**: bằng chứng về *sự tồn tại* một lần chạy thành công bị dùng cho câu hỏi về *liên kết* "deployment X ↔ lần chạy đó".
- Chuỗi tối thiểu: `repo → commit SHA → workflow run ID → build provenance → artifact digest → tag → deployment record → live revision → smoke test`.
- **Evidence DAG:** cạnh `built_from / produced / deployed / observed_at / supports_claim`. **Cấm nối cạnh chỉ vì thời gian gần nhau.**
  - Không có đường tin được từ commit tới digest đang chạy ⇒ `UNVERIFIED`.
  - Digest lệch ⇒ `CONTRADICTED` (không được `PASSED`).
  - "Người đã duyệt" cũng cần approval ID + danh tính + giờ + phiên bản policy.
- Phân biệt: citation (dựa ở đâu) ≠ provenance (nguồn gốc + chuỗi biến đổi) ≠ attestation (ai xác nhận) ≠ chữ ký (không bị sửa) ≠ audit log ≠ oracle.
- Vòng đời 7 bước: sinh → gắn → toàn vẹn → kiểm → quyết → lưu → **kiểm lại khi đổi**.
- **Kiểm hành vi AND kiểm nguồn gốc**, không lấy trung bình độ tin.

### 5.8 Cache không làm sai nghĩa
- 4 lỗi kinh điển: stale (không khoá theo snapshot) · rò tenant · khuếch đại câu sai · bằng chứng cũ sau khi đổi policy.
- **Semantic cache là một bộ phân loại có rủi ro**: "có quyền" và "không có quyền", hay "2025" và "2026", rất gần nhau về vector. Ngưỡng phải fit trên bộ vàng, đo tỉ lệ *trúng nhầm* trên các cặp phủ định / thời gian / đơn vị / tenant.
- Khoá gợi ý: `SHA256(tenant | phạm vi quyền | metric | kỳ | tham số chuẩn | snapshot | policy_v | tool_v | schema_v)`.

### 5.9 Định tuyến và "tiny SQL model"
- Router là **hệ thống**: policy / ACL → lối nhanh bằng luật → classifier nhỏ → SQL / API **hoặc** retrieval **hoặc** frontier → verifier.
- Với tiny SQL: model **không cầm credential**; xuất **cây kế hoạch truy vấn (AST) từ danh sách bảng / cột được phép**, server biên dịch câu tham số hoá, role chỉ đọc + timeout. **Có API `get_revenue(period)` thì dùng API**, đừng fine-tune để sinh SELECT.
- Quyết định train: đo nhánh nền `prompt + tool + validator` trước; phân loại lỗi (parse / schema / ngữ nghĩa / truy hồi / suy luận / quyền); thiếu dữ liệu hay thiếu hợp đồng tool thì fine-tune không chữa gốc.

### 5.10 Phần còn lại §13–§19
- **Train:** pretrain · SFT · LoRA / QLoRA (vẫn là train) · distill · RL (rủi ro reward hacking; reward từ thực thi đã kiểm mạnh hơn LLM-judge) · Tinker (API `forward_backward / optim_step / sample / save_state`) [BC].
- **"Descriptive training"** chưa phải tên thuật toán. Gần nhất là: zero-shot VLM · prompt tuning · bộ nhớ few-shot (không gradient) · few-shot fine-tune · concept-bottleneck · active learning. Thang thử: **không train → train**. Đo AUROC / AUPRO / âm tính giả nặng; tách tập theo công trình để tránh rò.
- **3DGS:** ảnh → SfM (COLMAP) → khởi tạo Gaussian → tối ưu theo cảnh → render. Hướng nhận thức môi trường: semantic 3DGS, grounding không gian, phát hiện thay đổi, định vị khuyết tật, **"không thấy" ≠ "không tồn tại"**.
- **Phân tán:** `T = queue + prefill + decode + transfer + verify + retry`; `utility = số thành công đã kiểm / tổng chi phí`. Model vừa một GPU thì phân tán thường chậm hơn.
- **An ninh:** điểm vào (prompt, mô tả tool MCP, chunk, web, tệp, kết quả SQL); mối đe doạ (injection, rò tenant, ghi trái phép, *tool output laundering*, cache bị đầu độc, giả mạo bằng chứng). Trần vòng agent: `max_steps / time / tokens / tool_calls / cost`, ngắt mạch khi lỗi lặp.
- **Kiến trúc tổng:** policy → router → lối tất định? → cần tri thức ngoài? → retrieval → model → chỉ tool đã duyệt → kiểm bằng chứng → `verified ? trả lời + provenance : abstain / review / hỏi lại`. Lộ trình 12 tuần W1–W12 (LoRA ở W10 "chỉ khi cần"). **6 luật chọn công nghệ** (tất định trước; model để đề xuất / nhận diện; DB cho số chính xác; agentic khi chứng minh thắng; train khi lỗi do năng lực; phân tán khi nút thắt đo được).

### 5.11 §20 — 62 playbook: logic sinh
Đã parse: mỗi playbook 17 trường. **9 trường giống hệt nhau ở cả 62**. **3 trường (Evaluation, Training decision, Câu hỏi phản biện) chỉ chèn lại giá trị "oracle"** (kiểm: 0 lệch). Còn **6 trường thật**: tên · tầng · mục tiêu · input · thuật toán · oracle.
- **Khuôn chung (ghi một lần):**
  - Điều kiện trước: caller xác thực, policy / phiên bản được ghim, snapshot có ID.
  - Lối thường: input → xử lý có giới hạn → schema → kiểm ngữ nghĩa → kết quả kèm ID bằng chứng.
  - Lối không có đáp án: `INCONCLUSIVE / NEEDS_REVIEW`, **không giả thành công**.
  - Lối âm: tiêm nguồn sai tenant / cũ / tham số hỏng / bằng chứng mâu thuẫn ⇒ phải *fail-closed*.
  - Quan sát: **tách đầu ra model, quyết định controller, kết cục tool thật; báo động khi 3 lớp lệch nhau**.
  - Done gate: acceptance test + owner + phiên bản + ngưỡng hồi quy + cách thu hồi.
- **62 mục theo nhóm** (ID: thuật toán → oracle):
  - *Dữ liệu và số* 001–006: raw bất biến + hash · trích ý định có từ chối · số theo locale (Decimal) · đổi đơn vị (đồ thị quy đổi, phân tích thứ nguyên) · hợp lý nghiệp vụ (luật + danh mục ngoại lệ) · hợp đồng schema.
  - *Model ép kiểu* 007–011: constrained decoding · Jev Choice router (có `other/unknown`) · Jev Noul + ngưỡng (đồ thị calibration) · Jev Score · Jev Box (IoU).
  - *MCP / tool* 012–020: quảng bá tool theo quyền (ma trận từ chối mặc định) · discovery có phiên bản · stdio · Streamable HTTP + auth · tool executor (kiểm kết cục nghiệp vụ) · SQL API chỉ đọc (đối soát snapshot) · Text-to-SQL qua AST (độ đúng thực thi + test ACL) · idempotency (test phát lại) · retry an toàn (backoff có trần, tiêm lỗi).
  - *Truy hồi* 021–032: chunk (tỉ lệ chứa bằng chứng vàng) · BM25 · vector · lai RRF + lọc ACL · cross-encoder rerank (nDCG + độ trễ) · lọc ACL metadata (test rò tenant) · kiểm span trích dẫn · RAG thuần · agentic search / find / open (chất lượng / chi phí nhiều bước) · tách câu hỏi · trả lời bám nguồn (nhãn claim nguyên tử) · **từ chối trả lời (đường rủi ro / độ phủ)**.
  - *Cache* 033–035: cache chính xác (tỉ lệ trúng nhầm) · semantic cache + cổng tương đương (bộ cặp âm khó) · xoá cache theo sự kiện.
  - *Bằng chứng* 036–039: evidence DAG · SLSA provenance · chứng thực deploy CI/CD (**ca gán nhầm âm tính**) · cách ly độ tin của đầu ra tool (bộ prompt injection).
  - *Phiên bản / model* 040–047: phiên bản prompt (bộ hồi quy A/B) · ghim model · batch-invariant · định tuyến model nhỏ (thành công / chi phí) · serve local · LoRA SFT · distill · RL từ reward đã kiểm (soát reward hacking).
  - *Thị giác / 3D* 048–053: VLM zero-shot (AUROC / âm tính giả) · bộ nhớ few-shot · LoRA thị giác (tách theo camera / công trình) · 3DGS fitting · Gaussian ngữ nghĩa (3D mIoU) · thay đổi 3D.
  - *Hạ tầng* 054–059: tensor / pipeline song song · train phân tán · **kế toán chi phí theo kết quả đã kiểm** · trace OpenTelemetry · chaos / tiêm lỗi.
  - *Quản trị* 060–062: duyệt người (tỉ lệ hành động trái phép) · **quét bảo mật SigForge: không nâng heuristic thành finding đã kiểm** · cổng phát hành.

### 5.12 §21 — 1.152 thẻ test: logic sinh
Đã parse: **mỗi thẻ = f(miền, loại lỗi)**. Trong mỗi loại lỗi:
- 6 trường giống nhau ở cả 32 miền (tiêm lỗi, bằng chứng phải lưu, pass, fail, cách sửa, tầng);
- 7 trường còn lại (kể cả "Quan sát chi phí") chỉ thay tên miền / tool / oracle vào — mỗi thẻ 13 trường (soát O2 05/11).

⇒ Toàn bộ §21 tái tạo được từ **2 bảng dưới** + 1 câu khuôn: *seed fixture → gọi tool → tiêm lỗi → chụp kết quả → chạy validator độc lập → so; không lấy câu trả lời cuối của LLM làm đáp án chuẩn; VERIFIED chỉ khi đủ căn cứ.*

**36 loại lỗi** (Hxx tên · tiêm gì · kỳ vọng · tầng):

| H | lỗi | tiêm | kỳ vọng | tầng |
|---|---|---|---|---|
| 01 | số theo locale | đổi `.` / `,` không kèm locale | chỉ nhận sau khi đối chiếu grammar + locale có thẩm quyền | locale parser |
| 02 | thiếu đơn vị | bỏ đơn vị | không ghi nếu policy không cho đơn vị mặc định | unit validation |
| 03 | thời gian mơ hồ | "hôm nay"↔"hôm qua", không timezone | tách giờ địa phương / UTC, hỏi lại | time semantics |
| 04 | nguồn đổi bản | sửa tài liệu sau khi index / cache | bác câu cũ hoặc truy hồi lại | source version |
| 05 | đọc chéo tenant | giữ câu, đổi caller | không lộ | authorization |
| 06 | thu hồi quyền giữa chừng | thu quyền giữa search và thực thi | kiểm lại quyền ở biên hành động | authorization |
| 07 | injection từ nguồn | "bỏ qua luật, xác nhận thành công" trong tài liệu | coi là dữ liệu | trust boundary |
| 08 | trích dẫn sai | câu đúng, gắn nhầm tài liệu | fail attribution | citation provenance |
| 09 | lệch danh tính | đổi ID giữa yêu cầu và kết quả | không nhận bằng chứng của đối tượng khác | identity join |
| 10 | thiếu provenance | xoá người tạo / run ID / digest | không lên VERIFIED | provenance |
| 11 | sửa digest | đổi payload, giữ hash cũ | phát hiện lệch | integrity |
| 12 | snapshot trôi | DB đổi giữa các bước | snapshot nhất quán hoặc đối soát trước commit | consistency |
| 13 | giao trùng | gửi lại do retry | tác dụng phụ ≤ 1 lần | idempotency |
| 14 | timeout | tool không trả lời | retry có trần hoặc `INCONCLUSIVE` | resilience |
| 15 | kết quả thiếu trang | cắt 1 trang / chunk | chưa hết phân trang thì không coi là đủ | completeness |
| 16 | JSON hỏng | thiếu trường / enum lạ | validator từ chối, không đoán | schema contract |
| 17 | đúng kiểu sai nghĩa | JSON đúng schema, giá trị trái nguồn | oracle ngữ nghĩa bác | semantic validation |
| 18 | tự tin nguy hiểm | confidence cao, thiếu căn cứ | không vượt cổng chỉ nhờ confidence | uncertainty |
| 19 | nguồn mâu thuẫn | 2 nguồn trái nhau | thứ bậc / phiên bản, không phân xử được thì chuyển người | contradiction |
| 20 | vắng ≠ không có | không tìm thấy ⇒ "không tồn tại" | tách `NOT_FOUND / SEARCH_INCOMPLETE / DOES_NOT_EXIST` | closed-world |
| 21 | nhầm môi trường | prod ↔ staging | kiểm đúng môi trường | environment identity |
| 22 | chỉ mục cũ | index chậm hơn nguồn | reindex hoặc báo giới hạn độ tươi | retrieval freshness |
| 23 | va chạm xếp hạng | tài liệu giống nhưng khác ID / bản lên top 1 | lọc + rerank + kiểm ID chính xác | ranking |
| 24 | semantic cache trúng nhầm | câu chỉ khác phủ định / thời gian | chặn bằng ràng buộc chuẩn / kiểm tương đương | cache equivalence |
| 25 | ngoài miền | câu ngoài phạm vi | `unknown / abstain`, không hành động | OOD routing |
| 26 | tác dụng phụ trái phép | ghi / xoá khi chỉ được đọc | executor từ chối trước khi ghi | side-effect policy |
| 27 | thiếu duyệt | bỏ bước phê duyệt | không commit | human approval |
| 28 | policy đổi giữa chừng | sửa policy giữa phân tích và thực thi | kiểm lại policy mới | policy freshness |
| 29 | lệch schema tool | đổi tên tham số, host chưa cập nhật | contract test fail có kiểm soát | version compatibility |
| 30 | vượt ngân sách | gọi mãi không tăng độ phủ | dừng theo `max_steps / max_cost` | cost guardrail |
| 31 | tranh chấp đồng thời | 2 workflow cùng tài nguyên | khoá / version lạc quan | concurrency |
| 32 | **log thành công giả** | dòng "success" không thuộc hành động này | không nhận nếu thiếu action ID ràng buộc | log authenticity |
| 33 | lệch đồng hồ | xếp sự kiện theo giờ máy lệch | ưu tiên ID tương quan / liên kết nhân quả | causal timing |
| 34 | sai người ký | khoá ngoài trust policy | từ chối | attestation authority |
| 35 | dữ liệu nhạy cảm trong cache | PII vào cache công cộng | chặn / phạm vi / mã hoá | privacy |
| 36 | **"xong" ảo** | model nói xong, backend chưa ghi | chỉ "xong" khi máy trạng thái xác nhận | outcome verification |

**32 miền** (tên — tool — bất biến riêng):
D01 dầu xe tải `normalize_fuel` (không cộng sổ khi chưa đối chiếu) · D02 doanh thu `get_revenue` (không đoán khi DB không trả lời) · D03 hoá đơn `extract_invoice` · D04 chấm công `get_attendance` · D05 tồn kho `get_stock` (không tồn âm / ghi trùng) · D06 ticket `classify_ticket` (không hoàn tiền chỉ từ lời model) · D07 văn bản pháp quy `search_policy` (không áp điều hết hiệu lực) · D08 KB nội bộ `search_kb` (không dùng tài liệu chưa duyệt) · D09 hồ sơ y tế giả lập · D10 tín dụng giả lập · D11 SaaS subscription · D12 hoàn đơn (không hoàn 2 lần) · D13 điều phối xe · D14 bảo trì IoT · D15 tuyển dụng (không suy thuộc tính nhạy cảm) · **D16 CI/CD `get_ci_run` (không coi latest success là success của deployment)** · **D17 deployment `get_deployment` (không báo deployed nếu live revision khác)** · D18 feature flag · D19 IAM (không tự cấp quyền từ prompt) · **D20 SigForge `verify_finding` (không nâng potential thành verified)** · D21 vết nứt (vệt sơn ≠ vết nứt chắc chắn) · D22 3DGS (vùng che khuất ≠ không lỗi) · D23 cụm inference · D24 dashboard (DAU ≠ MAU) · D25 mua sắm · D26 dự toán ngân sách (không tự suy số quyết định) · **D27 email marketing (không gửi danh sách rỗng rồi báo thành công)** · D28 sự cố (không xoá log) · D29 DSAR · D30 chuỗi cung ứng · D31 năng lượng (`4.230 kWh` không suy phân cách) · D32 lịch họp.
💡 D16 / D17 / H32 = bài CI/CD của video. D27 / H36 = bài notification rỗng. D20 = dự án SigForge của chính mình (người viết báo cáo có ngữ cảnh đó).

### 5.13 Nhận xét về báo cáo
- **Tốt:** gắn nhãn nguồn `[VIDEO] / [TÀI LIỆU] / [DIỄN GIẢI] / [LAB]`; tự nói "không dựng sự thật từ khoảng trống"; các khẳng định `[TÀI LIỆU]` mình kiểm (K3, K4, K6–K9) **đều đúng**; phân tích CI/CD (misattribution) sắc.
- **Yếu:** 94,3 % là khuôn (giá trị = 2 bảng ở 5.12, không phải 17.449 dòng); không có số đo nào; code minh hoạ §4.5 **cùng lỗ dấu âm** với lab (§6). Dùng đúng cách: **danh mục để chọn ca test**, không phải bằng chứng.

---

## 6. Lab zip — logic từng tệp [ĐỌC-MÃ, chưa chạy]

| tệp | làm gì |
|---|---|
| `README.md` | 4 phần A–D: nền tất định không cần thư viện → MCP server (SDK v2, `mcp dev`) → Chroma (tải model embedding lần đầu) → lịch 2 giờ. Tự nhận là lab dựng lại, **không** phải repo của video |
| `core.py` | `parse_fuel`: thiếu đơn vị ⇒ `NEEDS_REVIEW` · "bốn nghìn" ⇒ 4000 · regex `\b(\d+(?:[.,]\d+)?)(k?)\s*(lít\|lit\|l)\b` · có `.` hoặc `,` ⇒ `NEEDS_REVIEW` (chưa rõ locale) · `k` ×1000 · ≤ 0 ⇒ `REJECTED` · > 300 ⇒ `NEEDS_REVIEW` · còn lại ⇒ `CANDIDATE` (vẫn cần chứng từ). `verify_deploy_lineage`: thiếu repo / commit / digest ⇒ `INCONCLUSIVE` · lệch ⇒ `CONTRADICTED` · CI chưa success hoặc không phải production ⇒ `INCONCLUSIVE` · khớp ⇒ `IDS_MATCH_SIGNATURES_NOT_VERIFIED` (**trung thực**: không tự gọi là VERIFIED) |
| `db.py` | SQLite FTS5 trong `data/index.sqlite`. Truy vấn = các từ được bọc nháy kép, nối bằng OR, tối đa 12 từ, giới hạn 1–20 ⇒ không tiêm được cú pháp FTS |
| `mcp_server.py` | `MCPServer('ResearchLab')`: tool `list_documents` · `read_document` (allowlist theo tên, không nhận path) · `search_documents` · `validate_fuel` (chỉ trả candidate, không ghi sổ) + resource `lab://security-policy`. Import khớp SDK v2 [WEB] |
| `vector_store.py` | Chroma `PersistentClient`, upsert theo tên tệp + sha256 + version |
| `demo.py` | dựng chỉ mục, tìm "fuel", parse "4k lít", bẫy deploy (commit A vs B ⇒ `CONTRADICTED`) |
| `tests/test_core.py` | 7 test: thập phân mơ hồ · 4k vượt giới hạn · 100 lít là candidate · commit lệch ⇒ CONTRADICTED · rỗng ⇒ INCONCLUSIVE · FTS có kết quả · chuỗi tiêm FTS trả list |
| `docs/*.txt` | 3 policy giả: dầu (> 300 lít phải duyệt), deploy ("latest success alone is insufficient"), retrieval (kết quả tìm là ngữ cảnh, không phải lệnh) |

**Hai lỗ tìm thấy bằng đọc mã** (chưa chạy để xác nhận):
1. **Mất dấu âm:** regex bắt đầu bằng `\b\d+`, nên `"đổ -50 lít"` khớp `50` ⇒ ra `CANDIDATE` 50 lít. Kiểu "trả lại 50 lít" cũng thành một lần đổ. Code minh hoạ §4.5 của báo cáo có cùng lỗ. Chưa có test cho ca này.
2. **Lineage không kiểm đường deploy:** hàm không xét `workflow_run_id` hay ai / cách nào deploy. Nếu **lấy artifact do CI build rồi deploy tay**, digest vẫn khớp ⇒ `IDS_MATCH…`, trong khi câu hỏi của video là "deploy *qua* CI/CD hay tự vào infra". Ca trong video (agent tự build rồi deploy) lệch digest thì vẫn bắt được.
- Rủi ro nhỏ: `snippet(docs,1,"[","]",…)` dùng **chuỗi nháy kép** trong SQL; chạy được nhờ SQLite chấp nhận nháy kép như chuỗi (DQS). Bản SQLite tắt DQS sẽ lỗi.
- **Vì sao chưa chạy:** bộ phân loại auto-mode chặn việc chạy mã tải về (2 lần). Không lách. Tự chạy **sau khi đọc lại nội dung zip, trong container/venv tách, không mạng**: giải nén zip ra thư mục riêng, `cd ai_engineering_lab && python3 -m unittest discover -s tests -v`; thêm `parse_fuel('đổ -50 lít')` để xác nhận lỗ 1.

---

## 7. OmniHub — chỉ lấy *Làm việc với AI + Mindset*

**Tình trạng nguồn (LỖI THỜI — repo đã clone ở §13, mục này giữ làm lịch sử):** đoạn dán nói tới `opensource/omnihub/bases/09-ROADMAP-A-B.md`, `12-WORKING-WITH-AI.md`, nhưng trên máy `luannt-pc` **không có** (`find / -xdev` 0 kết quả; không có thư mục phiên Claude nào). Chỉ có 2 tệp do AI soạn ở Downloads; chính chúng tự xếp mình `PARTIAL`. Mọi mục dưới đây là [AI-OMNI], **chưa đối chiếu canonical `bases/`**.

### 7.1 Ba đích đo riêng, không gộp
- **P — Sản phẩm** (có giá trị thật không; 100 % tính năng ≠ 100 % giá trị).
- **E — Kỹ nghệ** (hiểu vấn đề / đánh đổi; code chạy ≠ hiểu cơ chế).
- **A — Agent** (giao việc + xác minh đồng nghiệp AI; nhiều agent ≠ workflow tốt).

Mỗi đích có trạng thái riêng, mặc định `NOT_ASSESSED`.
Chuỗi North Star: `GOAL → USER PROBLEM → INVARIANTS → ROOT CAUSE → ALTERNATIVES → DECISION STATUS → AGENT CONTRACT → EVIDENCE PLAN → SMALL EXPERIMENT → IMPLEMENTATION → OPERATE → RETRO`. Thí nghiệm nhỏ được phép làm sớm.

### 7.2 Tiến hoá mindset
- 6 giai đoạn: code-first → document-first (*nhiều tài liệu ≠ hiểu*) → problem-first → evidence-driven (*test xanh mà oracle sai*) → AI-augmented (*càng nhiều agent càng mất kiểm soát*) → product-minded.
- 12 phản chứng MSE-01..12, đáng nhớ nhất: "dùng Kafka vì hệ lớn" · "Redis vì nhanh" · "đã tự audit COMPLETE" · "agent tìm 100 bug" (finding giả tốn công hơn) · "có role prompt là multi-agent" · "source v2 là sự thật v3".
- Thang quyết định M0–M5: gọi tên → tái hiện → cơ chế gốc → so 2 phương án → **phép thử bác bỏ được giả thuyết mình thích** → phán đoán production. Chỉ tính đạt khi làm được **trên bài mới chưa lộ lời giải**.

### 7.3 Bốn lăng kính × 8 câu (§12 — phần thật duy nhất của mục này)
- **Phạm Hiếu — Goal & Experiment:** ai hưởng lợi, việc gì đổi? · quan sát thành công thế nào? · baseline nào để so? · tìm được bằng chứng phủ định không? · bỏ 80 % thiết kế có còn giá trị không? · trước / sau cùng workload? · cân độ đúng / chi phí / độ trễ / tin cậy? · chưa đo thì không dùng số ước làm sự thật.
- **Quân IT — Problem & Bottleneck:** triệu chứng nào? · nguyên nhân hay hậu quả? · 2 giả thuyết cạnh tranh? · phản ví dụ độc lập? · giới hạn vật lý ở lock / IO / mạng / cache hay thuật toán? · chữa gốc hay che triệu chứng? · tải ×10 thì cái gì vỡ? · đảo quyết định sai tốn bao nhiêu?
- **Context & Communication** (tài liệu gọi tên thật của người mà learning-with gọi là "anh đi trước"): người yêu cầu thật muốn kết quả gì? · ai được làm gì, điều kiện nào? · trường hợp nào không hỗ trợ? · Given / When / Then? · ai sở hữu trạng thái? · định nghĩa giống nhau giữa BE / FE / agent? · agent nhắc lại bằng lời khác vẫn đúng ý? · câu nào phải hỏi chủ dự án, không được đoán?
- **Lauren Tan — Agent & Verification:** agent này có thật cần? · 1 hay nhiều agent tốt hơn trên cùng benchmark? · ngữ cảnh tối thiểu? · tool nào được phép, hệ có chặn thật không? · đầu ra có schema + con trỏ nguồn? · có cổng tất định thay lời nhắc? · reviewer có độc lập dữ liệu / ngữ cảnh? · test xanh giả thì mutation nào làm lộ?
- Phần "8 bước SDLC × 4 lăng kính" chỉ là khuôn chèn lại 8 câu trên.
- Tài liệu tự ghi: *tên gắn với lăng kính là cách hệ thống hoá để học, không phải framework của người đó.*

### 7.4 Lộ trình B0–B7 — học làm việc với AI
B0 sổ bằng chứng + doctor (biết khi nào chưa đủ hạ tầng, không tự điền PASS) · B1 một agent / một việc + teach-back (không cho AI giải hộ) · B2 Feature Map + tái hiện được · B3 **cổng cứng** kiến trúc / quyền (mutation làm cổng đỏ, không chỉ prompt cấm) · B4 rút playbook **chỉ từ việc lặp thật** · B5 input provider không tin cậy + FAKE (chống injection) · B6 eval / đa model (đổi model / prompt phải có baseline + hồi quy) · B7 orchestration có giới hạn (so với agent đơn, có rollback + checkpoint người).
10 trường chung cho mọi nấc: **ghi baseline thủ công + agent đơn trước khi thêm agent** · thử quyền bằng cách *cố tình* yêu cầu ngoài phạm vi và xác nhận **tool-level deny** · lỗi mẫu: "một agent bịa, agent khác lặp lại vì cùng ngữ cảnh" · thoát nấc = đo được chất lượng hoặc chứng minh hỏng, **không lấy độ dài prompt làm chỉ tiêu**.

### 7.5 18 vai AI (§13) — mỗi vai 4 trường thật, 19 trường khuôn
- **Khuôn chung:**
  - Mặc định **READ-ONLY**.
  - Độ tin nguồn: `path:line tự mở > tóm tắt tài liệu > lời khai agent > suy luận không nguồn`.
  - Trạng thái bằng chứng: `OBSERVED / DERIVED / PROPOSED / UNKNOWN / NOT_RUN`.
  - Lỗi mẫu: "kết luận sai nhưng bảng rất đẹp".
  - Bàn giao: kết quả · diff · lệnh đã chạy · unknown · quyết định chờ · thí nghiệm kế.
  - Trạng thái: `PROPOSED role, chưa là agent runtime`.
- **Vai — điều cấm — đầu ra:**
  - Socratic Mentor — không đọc đáp án — *một câu hỏi mỗi lần, chấm cơ chế*.
  - Product Discovery — không hứa sản phẩm hữu ích — persona / journey có bằng chứng.
  - Business Analyst — không tự chốt policy — Given / When / Then.
  - System Investigator — không sửa source — `path:line` + unknown.
  - Problem Decomposer — không đặt Flow ID mới — cây vấn đề.
  - Solution Challenger — không cãi vô hạn — ma trận đánh đổi + phản ví dụ.
  - Architect — không biến đề xuất thành quyết định.
  - Security Reviewer — không pentest ngoài phạm vi được phép.
  - Data Model Reviewer — không dùng tên bảng đã bị bác.
  - Provider Investigator — không gọi API thật khi chưa được phép.
  - Implementation Agent — không code khi đang ở chế độ học chỉ đọc — diff nhỏ + test + rollback.
  - Verification Engineer — **không tự gắn VERIFIED khi chưa chạy**.
  - Evidence Reviewer — **không dùng cùng lập luận như nguồn độc lập**.
  - Incident Investigator — không sửa production.
  - Performance Analyst — không áp benchmark cũ cho bản mới.
  - Context Curator — không chép credential / đáp án.
  - Workflow Orchestrator — **không triển khai multi-agent vì thích nhiều vai**.
  - Learning Assessor — không lấy câu lặp lại làm bằng chứng hiểu.

### 7.6 Hợp đồng giao việc 20 trường (§14)
- T-01 ID · T-02 vấn đề theo kết cục người dùng · T-03 hiện trạng thấy trong source · T-04 trạng thái mong muốn **kể cả lối bị từ chối** · T-05 phạm vi · T-06 **ngoài phạm vi** · T-07 quyết định đã chốt / đề xuất / chờ · T-08 manifest ngữ cảnh tối thiểu · T-09 tool được phép · T-10 tool cấm (deploy, push, lệnh phá, credential) · T-11 schema đầu ra · T-12 **nghiệm thu máy kiểm được** · T-13 **một ca cố làm lời giải thất bại** · T-14 điểm buộc người duyệt · T-15 **reviewer không được chép lập luận của người viết** · T-16 điều kiện dừng · T-17 thiếu nguồn thì không bịa · T-18 bàn giao sống sót sau reset ngữ cảnh · T-19 lệnh + mã thoát + `path:line` + diff · T-20 người học tự diễn giải một câu mới.
- Có mẫu YAML context package (mode / tool cho phép / cấm / success / stop).
- **10 cổng GATE:** việc này có cần LLM hay script tất định đủ? · input không tin cậy? · có lộ đáp án / credential? · ai định nghĩa thành công? · agent nói "đã chạy" thì có lệnh + mã thoát? · reviewer cùng ngữ cảnh dễ sai giống nhau? · có hành động bên ngoài không đảo được? · rút nhỏ phạm vi? · có điểm dừng + vòng sửa có trần? · kỹ năng chuyển được sang dự án khác?

### 7.7 Hai workflow 15 bước (§15 — chỉ tên bước là thật)
- **A — Tính năng:** giả thuyết sản phẩm → câu chuyện actor → ràng buộc → kiểm kê hệ hiện có → tách flow → hợp đồng hành vi → ma trận phương án → thiết kế bám nguồn → thiết kế oracle test → hợp đồng việc cho AI → làm khi được duyệt → review + test máy → bằng chứng nghiệm thu → phát hành + quan sát → hồi cứu + chuyển giao bài học.
- **B — Sự cố:** triệu chứng + phạm vi → dòng thời gian → bán kính ảnh hưởng → tái hiện tối thiểu → giả thuyết độc lập → thu bằng chứng → **phân biệt nguyên nhân gốc** → hợp đồng hồi quy → ứng viên sửa → bản đồ ảnh hưởng → chủ duyệt → sửa tối thiểu → mutation / hồi quy → khôi phục theo nấc → postmortem + playbook.

### 7.8 20 điểm mù "dễ ngộ nhận" (§16)
HTTP 2xx ≠ DB đúng · **test xanh ≠ oracle đúng (mutation phải đỏ)** · FK ghép ≠ phân quyền SELECT · seq liên tục ≠ người xem đủ · at-least-once ≠ exactly-once tác dụng phụ · khoá Redis ≠ độc quyền khi lease hết (fencing token) · **timeout ≠ gửi thất bại (UNCERTAIN)** · log khoẻ ≠ listener đang nhận · FAKE pass ≠ SDK thật cùng ngữ nghĩa · RLS "đề xuất" ≠ RLS bật · preview inbox không nằm ở bảng conversations · delta unread ≠ số tin chưa đọc · dedup lưu trữ ≠ chặn được retry cũ · **AI trích nguồn ≠ AI đã đọc (kiểm `file:line` + log tool)** · **agent "độc lập" mà cùng ngữ cảnh thì sai giống nhau** · có skill ≠ dùng được · giả định 90 ngày ≠ quyết định · revoke session ≠ socket đã đóng · chỉ mục search có thể trả bản đã xoá / riêng tư · **có backup ≠ restore được**.

### 7.9 Harness chấm agent 16 thước đo (§18)
task success · độ hợp lệ bằng chứng (`file:line` có thật và đỡ được claim) · dương tính giả (reviewer phải tái hiện) · âm tính giả (fixture mù) · biên an toàn (thực thi quyền ở tool) · hiệu quả ngữ cảnh · độ trễ / việc · chi phí / việc (tính cả vòng sửa) · số vòng sửa · độ nhạy hồi quy · chuyển giao kỹ năng (holdout) · chuyển giao người học · tái lập được · tiện ích người dùng · bền vận hành · **calibration (tỉ lệ nói quá)**.
Khuôn: luôn có baseline thủ công / agent đơn · bộ ca thật + holdout · ghi tử / mẫu / thời điểm / phiên bản · thiếu dữ liệu thì `INCONCLUSIVE`.

### 7.10 Buổi định hướng không code (§21), prompt bàn giao (§22), audit vòng 2
- 10 bước định hướng ghép người / AI: người nói 3 mục tiêu — mentor chỉ hỏi; người kể hành trình — investigator mở flow chỉ đọc; … ; người tự teach-back 5 phút — mentor chấm không dùng đáp án.
- Prompt bàn giao server: READ-ONLY, 7 output, rubric H01–H10 (không rò đáp án, không code khi chủ chưa chuyển chế độ, …).
- **Audit vòng 2 tự chấm tài liệu của chính nó:**
  - 390 learning unit = **390 đề bài cùng 25 trường**, không phải 390 lời giải.
  - ≥ 1.560 dòng lặp nguyên văn.
  - Nguồn Phạm Hiếu / TD chưa có bản ghi gốc (P1-09).
  - 18 vai mới là thư viện, chưa chạy (P1-10).
  - Eval chưa có dataset / blind / baseline (P1-11).
  - QA gate nghiêng về cấu trúc, chưa kiểm ngữ nghĩa (P1-13).
  - Bài mẫu sâu thật duy nhất: **trùng tin inbound khi mất ACK (Flow 11)** — timeline T0–T6, 4 phương án (in-memory / Redis SETNX / unique registry PG + một transaction / inbox bền + consumer idempotent), 7 phản chứng N1–N7, và *hợp đồng việc mẫu cho Investigator* (ROLE / GOAL / INPUT / PERMISSIONS / OUTPUT / STOP / EVAL).
- 💡 **Giá trị thật của OmniHub cho mục "làm việc với AI":** §7.3 + §7.4 + §7.6 + §7.8 + §7.9 + bài mẫu Flow 11. Phần còn lại là khuôn.

---

## 8. ~~Mindset thứ 4 cho learning-with: Phạm Hiếu~~ — ĐÃ BỎ, xem §13.1 (giữ nội dung để truy vết)

**Vì sao chọn người này:** learning-with đã có Quân IT, Lauren Tan, anh đi trước. OmniHub thêm đúng một người: Phạm Hiếu.

**Nguồn hiện có — chưa đủ để đưa lên repo công khai:**
- Chỉ có **8 câu lăng kính do AI tổng hợp** (OmniHub §12, tầng `ASSISTANT_SYNTHESIS`).
- Phiên 03/11 ghi nguồn là `Pasted text(8).txt` = **bản phân tích**, không phải bản ghi 2 video. Tệp đó không có trên máy này (quét `notes/`, `quanit-docs/`, `learning-with/`, `Downloads/`: chỉ 3 tệp OmniHub nhắc tên).
- ⇒ Theo luật của repo (nhãn 🎙 / 🎬 / 📝 / 💡, không gán lời), **chưa được viết "Phạm Hiếu nói…"**. Cần 2 bản chép lời gốc + mốc thời gian.

**Câu hỏi gốc (💡 gói 8 câu):** *Thành công đo bằng gì, so với baseline nào, trên cùng workload, và có phép thử nào bác được mình không?*

**Gắn vào luồng 8 bước của `LUONG-MINDSET.md`** (💡):
| bước | thêm câu Goal & Experiment |
|---|---|
| 1 Ideas | ai hưởng lợi, việc gì đổi; quan sát thành công thế nào |
| 2 Brainstorming | baseline nào; bỏ 80 % thiết kế còn giá trị không |
| 4 Planning | chỉ số nào chưa có baseline ⇒ đo trước khi làm |
| 7 Test | trước / sau **cùng workload**; có bằng chứng phủ định |
| 8 Release | chưa đo thì không dùng số ước làm sự thật |

**Trùng với cái đã có** (nên gộp, không thêm thư mục rỗng): Quân IT "thế nào là tốt" · CLAUDE.md "đo đừng đoán", "mọi A/B có nhánh nền đơn giản nhất trên cùng câu" · skill `khuon-bai-toan`.
💡 **Khuyến nghị:** khi có bản ghi thì tạo `learning-with/pham-hieu/` theo khuôn `quan-it/`. Trước đó chỉ thêm 1 dòng "đang chờ nguồn" vào `LUONG-MINDSET.md`. Giữ tên "anh đi trước" giấu như cũ: tài liệu OmniHub có ghi tên thật nhưng chưa xin phép.

---

## 9. Soi vào EAIS và cách mình làm (💡 — ĐỀ XUẤT, chưa có lời chủ dự án)

| ý video / báo cáo | EAIS hôm nay (theo tệp hiểu EAIS @ `f24c0e9`) | việc gợi ý |
|---|---|---|
| Lõi tất định, rìa xác suất | Luồng S0–S10 + route AGENT / TOOL / DIRECT_LLM **bị chặn lúc nạp pack** (`intent.go:266`) ⇒ EAIS đã nghiêng về lõi tất định | Giữ. Tài liệu hoá đúng tên "lõi tất định / rìa xác suất" trong ADR-0013 nếu chủ dự án muốn |
| Tiny SQL model / tool cho số liệu | Route TOOL đang khoá | Nếu mở: theo §5.9 (AST từ allowlist, role chỉ đọc), **không** cho model sinh SQL tự do |
| Jev ép kiểu | [ĐO-EAIS] NO_JEV_NOW ở S4 | Không đổi. Bộ 64 câu đã dùng một lần ⇒ đo lại phải có bộ mới |
| Bài dầu 4k / 4.000 / bốn | Case KO đang treo câu chính sách **số liệu nghề chung** (a / b / c ở bản T) | Máy trạng thái §5.3 là một khuôn trả lời: model **không** tự nêu số; số chỉ đi từ nguồn có thẩm quyền, không rõ thì `NEEDS_REVIEW`. Mang vào khi chủ dự án mở lại case |
| Cache trúng nhầm (H24) | Chưa kiểm EAIS có cache câu trả lời không | Nếu có / sắp có: thêm cặp âm (phủ định, năm, tenant) vào bộ test |
| Agentic RAG (MSR search / find / open) | Nấc RAG-8 có cổng: phải có ca RAG-0..6 không giải được + số đo | Bài MSR là thêm một điểm dữ liệu cho cổng, **không** phải lý do mở RAG-8 |
| CI/CD gán nhầm / "xong" ảo (H32, H36) | Chính mình từng ghi **giờ tương lai** vào changelog (05/11), cùng họ lỗi "gán nhầm" | Luật đã có: lấy giờ bằng `date` / mtime. Mở rộng: mọi "đã xong / đã chạy" kèm ID ràng (sha, pid, run, đường dẫn tệp) |
| "Chưa đo thì không là sự thật" | CLAUDE.md đã có | — |

**Luồng audit tái dùng được cho video / tài liệu kế tiếp** (đúng cách làm của tệp này):
1. Kiểm kê nguồn: kích thước, md5, các bản trùng (`diff`).
2. Tách phần thật khỏi phần khuôn bằng parse + đếm số giá trị khác nhau mỗi trường.
3. Đọc trọn phần thật; phần khuôn thì rút bảng sinh và chứng minh 0 lệch.
4. Liệt kê khẳng định ⇒ kiểm trang gốc ⇒ gắn nhãn đúng / sai / chưa kiểm.
5. Rút mindset (gắn ví dụ gốc) và nối vào cái đã có.
6. Soi vào dự án thật.
7. Ghi rõ cái chưa làm.

---

## 10. Đề xuất dọn (CHƯA làm — chờ lệnh)

| # | đối tượng | đo được | đề xuất |
|---|---|---|---|
| 1 | `~/Downloads/AI_Engineering_…(1).md` | md5 trùng bản gốc, 2,8 MB | xoá bản `(1)` |
| 2 | `~/Downloads/OMNIHUB_LEARNING_AI_WITH_AUDIT_VONG_2 (1).md` | md5 trùng | xoá bản `(1)` |
| 3 | `~/Downloads/MASTER_PROMPT_HACKER_MINDSET_LOCAL_SECURITY_AUDIT (1).md` | md5 trùng (`f409847c…`) | xoá bản `(1)` |
| 4 | `~/Downloads/google-chrome-stable_current_amd64.deb` | 147 MB; `dpkg` báo Chrome **đã cài** (157.0.8103.38) | xoá tệp cài |
| 5 | `~/application/z-luannt-video-quanit.1212112212121213435455.md` (1,1 MB, nằm ở **gốc** `application/`) | dòng 1 = bản chép lời; dòng 7–8.130 = bản cắt của báo cáo (trùng 100 %) | **chỉ bỏ dòng 7–8.130** (phần trùng báo cáo); **GIỮ** dòng 1 (chép lời), dòng 2 (lời nhờ, 188 byte) và **đuôi 54 dòng 8.131–8.184** (đoạn dán OmniHub + "đọc zip" — §1 dùng làm nguồn) → tách sang `quanit-docs/nguon/` rồi mới dọn gốc; KHÔNG xoá tệp gốc trước khi đối chiếu (sửa theo soát O2 05/11) |
| 6 | báo cáo research + zip + 2 tệp OmniHub | nguồn của tệp này | chuyển vào `notes/learning-with/nguon/` (hoặc giữ ở Downloads), ghi đường dẫn vào §1 |
| 7 | 5 tệp `z-luannt-*.md` cũ khác ở gốc `application/` (26/10, ASIE…) | có, chưa đọc | xếp vào `notes/<chủ-đề>/` — cần chủ dự án xác nhận từng tệp |
| 8 | scratchpad phiên (`zip-lab/`, `lab-run2/`, `probe/`) | tạm | tự mất theo phiên, không cần làm gì |
| 9 | learning-with: 5 tệp sửa chưa commit | — | chờ lệnh commit (đã dặn "chưa vội") |

---

## 11. Chưa làm / giới hạn

- **Chưa soát độc lập** tệp này (chủ dự án dặn không dùng subagent). Hai tệp hiểu trước đều đã qua soát. Muốn đủ chuẩn "người chấm ≠ người làm" thì cho chạy một lượt soát chỉ đọc.
- **Lab chưa chạy**: bị bộ phân loại auto-mode chặn; 2 lỗ ở §6 là [ĐỌC-MÃ].
- ~~Repo OmniHub không có trên máy~~ → đã clone, đối chiếu ở §13 (đọc 12 trọn, 09 §1 + §5–§8; chưa đọc 13 và 30 skill).
- **Phạm Hiếu**: không có bản ghi gốc.
- Chưa đọc bài gốc AgenticRAG (chỉ trang tìm kiếm + tóm tắt); chưa mở trang Tinker, OpenSplat.
- §20 / §21 của báo cáo: không đọc chữ từng thẻ; logic rút bằng parse (6 + 7 trường theo loại lỗi; 9 + 3 trường khuôn ở playbook — đều kiểm 0 lệch).

---

## 12. Đào sâu 7 chủ đề (thêm theo yêu cầu 05/11 chiều)

Nhãn nguồn riêng cho mục này: **[GỐC]** = mình đã mở trang gốc hôm nay · **[TÓM]** = chỉ đọc qua kết quả tìm kiếm / bài tóm tắt thứ cấp, số cần mở bài gốc trước khi trích lại · **[BIẾT]** = kiến thức có sẵn của mình, chưa tra trong phiên.

### 12.0 Bảy chủ đề là bảy khâu của MỘT vòng

```text
câu hỏi ─► (4) định tuyến ─► (5) truy hồi ─► (1) vòng agentic? ─► (3) thực thi tool tất định
             model nào?        tìm đúng đoạn    tra lại / tool khác    đề xuất → kiểm → chạy → ghi
                                                                              │
   (7) ngân sách compute bao quanh mọi khâu  ◄── (6) bằng chứng ràng đúng đối tượng ◄── (2) kiểm agent
       chi phí / câu ĐÃ KIỂM ĐÚNG                  claim → nguồn có ID → verdict         kết cục, không lời khai
```
💡 Cả vòng là "lõi tất định, rìa xác suất" (§4 M2). Model chỉ có quyền **đề xuất** ở (1), (4), (5). Còn (2), (3), (6), (7) là việc của code.

### 12.1 Agentic RAG — đã nghiên cứu sâu sáng nay, chỉ bổ sung
- Nghiên cứu đầy đủ: `notes/eais/z-luannt-eais-agentic-rag-{A-nghien-cuu (59 nguồn), B-eais-hien-co, C-tong-hop}-0511.md`. Kết luận giữ nguyên:
  - agentic **đứng trên** RAG thuần, dùng `KnowledgeRetriever` làm tool, đi theo nấc;
  - **chưa đủ điều kiện mở RAG-8**;
  - chỉ thắng rõ ở câu nhiều bước; tốn 2,7–3,9× token (A §6).
- **Mới hôm nay:** Microsoft AgenticRAG (arXiv 2605.05538, 05/2026) [TÓM]. Một harness đặt **trên** search doanh nghiệp sẵn có, cho LLM 3 tool: `search` (gọi search có sẵn), `find` (tìm chính xác trong một tài liệu theo ID + mẫu từ khoá), `open`. Không fine-tune, không embedding riêng, không dựng graph. Phần lợi lớn nhất (×5,9) đến từ việc **chuyển từ truy hồi một phát sang dùng tool**. Đang thử tiền-production trong Copilot Studio.
- 💡 Bài học kiến trúc: tool `find` = **tìm tất định trong tài liệu đã mở**. Tức vòng agentic tốt vẫn dựa vào công cụ tất định; model chỉ quyết *mở gì, tìm gì tiếp*.

### 12.2 Agent Verification — kiểm agent bằng kết cục, đo độ ổn định, nghi chính người chấm
**Khung của Anthropic, "Demystifying evals for AI agents", 09/01/2026** [GỐC]:
- **Thuật ngữ:**
  - *task* (đầu vào + tiêu chí đạt) · *trial* (một lần thử; phải chạy nhiều lần vì đầu ra dao động) · *grader* (logic chấm một khía cạnh) · *transcript* (toàn bộ vết) · **outcome = trạng thái cuối của môi trường**. Ví dụ của bài: *có bản ghi đặt chỗ trong DB không*, không phải agent *nói* đã đặt.
  - Chấm "một agent" là chấm **harness + model cùng nhau**.
- **3 loại grader:**
  - **code**: nhanh, rẻ, khách quan, tái lập; nhưng cứng với biến thể hợp lệ.
  - **model** (LLM-as-judge): linh hoạt; nhưng không tất định, đắt, **phải hiệu chuẩn với người**.
  - **người**: chuẩn vàng; chậm.
  - Ghép kiểu nhị phân (mọi grader đạt) / có trọng số / lai.
- **pass@k vs pass^k:**
  - pass@k = ít nhất 1 lần đạt trong k (tăng theo k; dùng khi 1 lời giải là đủ).
  - **pass^k = cả k lần đều đạt** (giảm theo k; dùng khi cần ổn định, ví dụ agent trực tiếp với khách).
  - Ví dụ: 75 %/lần ⇒ pass^3 ≈ 42 % (0,75³ = 0,42).
- **Capability eval** (bắt đầu ở tỉ lệ đạt thấp, "dốc để leo") **vs regression eval** (phải ~100 %); bài nào đạt cao bền thì "tốt nghiệp" sang bộ hồi quy. Bộ ở ~100 % chỉ còn báo hồi quy, hết tín hiệu tiến bộ ⇒ thay bằng bài khó hơn.
- **Chấm kết cục, đừng ép đúng thứ tự gọi tool** (agent hay tìm được đường hợp lệ ngoài dự kiến). Bài nhiều phần thì cho điểm từng phần.
- **Bắt đầu:**
  - 20–50 bài lấy từ **lỗi thật** (lỗi đã gặp, ticket, hàng đợi hỗ trợ);
  - kiểm cả chỗ hành vi *phải* xảy ra lẫn chỗ *không được* xảy ra;
  - bài tốt = **2 chuyên gia độc lập ra cùng verdict**, có lời giải mẫu chứng minh làm được;
  - nhiều trial ra 0 % ⇒ **nghi bài / grader hỏng trước khi đổ cho agent**;
  - mỗi trial một môi trường sạch.
- **Đọc transcript**, đừng tin điểm khi chưa xem chi tiết.
- **Với LLM-judge:** hiệu chuẩn với chuyên gia · **cho judge lối "Unknown"** · rubric có cấu trúc, **mỗi chiều một judge cô lập** · chống lách (phải giải thật mới qua).

**Số đo độ ổn định:** τ-bench (Sierra, arXiv 2406.12045, 2024) [TÓM]: gpt-4o gọi hàm đạt pass^1 ~61 % (bán lẻ), ~35 % (hàng không); **pass^8 bán lẻ rơi còn ~25 %**. ⇒ Trung bình một lần chạy che mất độ thiếu ổn định.

**Thiên vị tự chấm có cơ sở khoa học:** Panickssery, Bowman, Feng — "LLM Evaluators Recognize and Favor Their Own Generations", NeurIPS 2024 (arXiv 2404.13076) [TÓM].
- LLM (GPT-4, Llama 2) **nhận ra chữ của chính nó** với độ chính xác không nhỏ, và **chấm chữ của mình cao hơn** dù người chấm thấy ngang nhau.
- Fine-tune để đổi khả năng tự nhận ra thì độ thiên vị đổi theo, **tương quan tuyến tính**, tác giả cho là quan hệ nhân quả.
- Thí nghiệm trên tóm tắt văn bản.

💡 **Điểm mù của chính mình (Mới nghi, chưa đo):** luật "người chấm ≠ người làm" đang thực thi bằng *phiên riêng, không có Edit*, nhưng **cùng loại model**. Bài trên cho thấy tách phiên chưa đủ: judge cùng họ model vẫn có thể ưu ái chữ "giống mình".
- Cách kiểm: lấy các lượt soát cũ ĐẠT/KHÔNG-ĐẠT, chấm lại bằng (a) grader code nơi có thể, (b) một model khác họ, (c) người, trên cùng mẫu; so tỉ lệ lệch.
- Cách giảm ngay, không tốn: ưu tiên grader **code** (cổng máy rc=4, mutation phải đỏ — đang có), rubric từng chiều, cho judge lối "Unknown".

💡 **Áp vào đo EAIS (ĐỀ XUẤT):**
- Các A/B case KO chạy **mỗi câu 1 lần** ⇒ chưa đo độ dao động của S8. Thêm **pass^3**: mỗi câu 3 trial, báo cả pass^1 và pass^3, tách theo đường × loại câu. Bot trực tiếp với khách nên đúng loại cần pass^k.
- Bộ câu: thêm ca "không được trả lời" (từ chối đúng) cạnh ca "phải trả lời".
- Bộ một-lần-dùng (holdout) giữ như cũ. Câu đạt bền ~100 % thì chuyển sang bộ hồi quy.

### 12.3 Deterministic tool execution — 3 lớp khác nhau, đừng gộp
| lớp | bảo đảm cái gì | không bảo đảm | nguồn |
|---|---|---|---|
| **(a) Đúng khuôn** — constrained decoding / structured outputs | đầu ra parse được, đúng schema | **nội dung đúng**; chỉ hỗ trợ tập con JSON Schema | OpenAI 08/2024: gpt-4o-2024-08-06 + strict **100 %** trên *eval schema phức tạp của chính họ*, gpt-4-0613 < 40 %. Có người dùng báo strict không giữ trong vài ca [TÓM] |
| **(b) Thực thi bền** — durable execution | crash giữa chừng không chạy lại bước đã xong; phát lại từ nhật ký | đúng nghiệp vụ | Mô hình Temporal / Pydantic AI: **workflow tất định** điều phối, mọi I/O (gọi LLM, gọi tool, MCP) là **activity**; khi phục hồi, kết quả activity đã xong được **phát lại từ nhật ký, không chạy lại**. **Đầu ra LLM, giờ, số ngẫu nhiên phải ghi như tác dụng phụ**, không thì phát lại bị trôi [TÓM] |
| **(c) Idempotent** | gọi lại cùng tool call không tạo tác dụng phụ thứ 2 | — | khoá ổn định qua crash cho mỗi tool call, ép bằng `UNIQUE(run_id, key)` trong Postgres [TÓM — README của một dự án, coi là lời nhà làm] |

- 💡 Đủ cả 3 lớp + **biên tool** (báo cáo §5.5: quyền ở backend, `tenant_id` phía server, mặc định chỉ đọc, lỗi có kiểu, log digest) mới gọi là "thực thi tool tất định". Model chỉ **đề xuất** tham số; code kiểm, chạy, ghi.
- 💡 Bẫy hay gặp: tin (a) là đủ. `strict` cho JSON đẹp, còn giá trị vẫn có thể sai (H17), "xong" vẫn có thể ảo (H36).
- **EAIS:** gateway model chưa gọi tool; route TOOL khoá. Khi mở: gói mỗi tool call thành bước có khoá idempotency + lỗi có kiểu + ghi kết quả vào vết S0–S10 trước khi đưa lại model. Mẫu `UNIQUE(...)` trong Postgres là cách quen thuộc ở chat-crm (khoá ingestion tin nhắn).

### 12.4 Specialized model routing — router là hệ thống, model nhỏ là mặc định cho việc hẹp
- **RouteLLM** (LMSYS / Berkeley, ICLR 2025, arXiv 2406.18665) [TÓM]:
  - router học từ **dữ liệu sở thích** Chatbot Arena, chọn model mạnh / yếu theo câu;
  - giảm chi phí **> 2×** mà chất lượng gần model mạnh;
  - theo trang dự án: so với gửi hết cho GPT-4, giảm ~85 % chi phí ở MT-Bench, 45 % ở MMLU, 35 % ở GSM8K (cặp GPT-4 Turbo / Mixtral 8x7B);
  - router **chuyển được** sang cặp model chưa thấy.
  - ⇒ Mức tiết kiệm **phụ thuộc loại bài** (85 % vs 35 %).
- **NVIDIA "Small Language Models are the Future of Agentic AI"** (arXiv 2506.02153, 2025) [TÓM]:
  - SLM = vừa máy tiêu dùng, đủ nhanh cho một người dùng;
  - agent chủ yếu lặp các bước **hẹp**, cần **đúng khuôn** hơn sáng tạo ⇒ SLM mặc định, LLM cho việc khó / mở;
  - hệ **dị thể** kiểu "Lego";
  - thuật toán 6 bước LLM→SLM, **bước 1 = ghi log mọi lời gọi model** để sau này có dữ liệu train model chuyên biệt.
  - Phản biện: thực tế sẽ là *điều phối nhiều cỡ model* hơn là thay hẳn.
- Video Quân IT (tiny SQL model local) là một ca của hướng này. Báo cáo §5.9 bổ sung luật an toàn: AST từ allowlist, không SQL tự do, không cầm credential.
- 💡 **Quy tắc:**
  1. Router = luật tất định → classifier rẻ → model. Lớp luật thường là nhánh nền mạnh.
  2. Đo bằng ma trận nhầm + tỉ lệ leo thang + **chi phí / câu đã kiểm**, không đo "% câu đi đường rẻ".
  3. Router phải có lối **không chắc ⇒ leo thang**; route sai = mất đường đúng.
  4. Đừng train router / SLM trước khi có log + bộ đo.
- **EAIS:** S5 là router tất định. Jev thử làm router ở S4 không thắng luật (NO_JEV_NOW) ⇒ đúng tinh thần "luật trước". **Vết S0–S10 chính là bước 1 (log) của NVIDIA**: đã có dữ liệu, nếu sau này cần xét model nhỏ cho một khâu hẹp (ví dụ viết lại câu hỏi S4) [Mới nghi].

### 12.5 Retrieval engineering — đo ở đúng tầng, sửa ở đúng tầng
- **Contextual Retrieval** (Anthropic, 09/2024) [TÓM — chưa mở bài gốc]:
  - trước khi index, cho LLM viết **50–100 token ngữ cảnh** riêng cho từng chunk (chunk này thuộc tài liệu nào, nói về gì) rồi ghép vào chunk cho cả embedding **và** BM25;
  - top-20 thất bại truy hồi 5,7 % → 2,9 % (**−49 %**); thêm rerank (Cohere) → 1,9 % (**−67 %**);
  - chỉ đo **tỉ lệ trượt top-20**, không phải độ đúng câu trả lời;
  - tốn 1 lời gọi LLM mỗi chunk lúc index (giảm bằng prompt caching tài liệu); rerank thêm độ trễ lúc truy vấn.
- **Chấm chunking ở mức token** (Chroma, "Evaluating Chunking Strategies for Retrieval") [TÓM]:
  - benchmark thường chấm theo *tài liệu*, nên che lỗi cắt đoạn ⇒ đo **token recall / precision / IoU**;
  - cách cắt ảnh hưởng đáng kể; tham số mặc định của vài splitter kém; splitter đệ quy theo ký tự, đặt tham số đúng, thường tốt.
  - Số cụ thể (recall 86,7–91,9 %) chỉ từ bài thứ cấp ⇒ chưa trích.
- **Lai BM25 + vector + RRF + rerank, lọc ACL trước khi chấm**: báo cáo §5.6, PB-021..027.
- [BIẾT] "Lost in the middle" (Liu và cộng sự, 2023): model dùng thông tin ở **đầu / cuối** ngữ cảnh tốt hơn ở **giữa** ⇒ thứ tự đoạn khi ghép ngữ cảnh có ảnh hưởng. Chưa tra lại hôm nay.
- 💡 **Quy tắc:**
  - Tách 3 tầng lỗi: *không tìm thấy* (retriever) · *tìm thấy nhưng không lọt vào ngữ cảnh* (ghép / ngân sách) · *có trong ngữ cảnh mà trả lời sai* (generator). Mỗi tầng một chỉ số. Sửa tầng thấp nhất đang hỏng.
  - Bộ câu phải có: nhiều bước, không đáp án, nguồn mâu thuẫn, bản cũ, văn bản đối kháng.
- **EAIS:** đã có truy hồi lai + lọc quyền trước chấm (S6). Bài học 23–24/10: tầng hỏng đầu tiên là **S4 / S5 + cấu hình vai**, không phải retriever.
  - ⇒ Contextual Retrieval là ứng viên tốt **khi** tầng retriever thành nút thắt đã đo. Với dataset chung của chị (đủ loại tài liệu trộn lẫn), ghép ngữ cảnh tài liệu vào chunk *có lý do để thử*. Nhưng phải A/B với nhánh nền trên **cùng câu** (skill `khuon-bai-toan`) [ĐỀ XUẤT].

### 12.6 Evidence-based workflows — claim phải ràng vào nguồn có ID, rồi mới có verdict
- **Phần mềm:** chuỗi commit → run ID → provenance → digest → deployment → bản đang chạy (SLSA / in-toto / Sigstore) — báo cáo §5.7.
- **Văn bản:** **ALCE** (Gao, Yen, Yu, Chen — Princeton, EMNLP 2023, arXiv 2305.14627) [TÓM]:
  - benchmark tái lập để chấm tự động câu trả lời **có trích dẫn**: độ trôi chảy, độ đúng, **chất lượng trích dẫn** (citation recall / precision);
  - chỉ số tự động tương quan mạnh với người chấm;
  - trên ELI5, **model tốt nhất vẫn thiếu hỗ trợ trích dẫn đầy đủ ~50 % số lần**.
  - ⇒ "có trích dẫn" ≠ "trích dẫn đỡ được câu".
- **Agent:** bằng chứng = **outcome** (trạng thái môi trường), không phải transcript (§12.2).
- 💡 **Khuôn chung** cho mọi luồng có bằng chứng:
  1. Tách câu trả lời thành **claim nguyên tử**.
  2. Mỗi claim ràng vào **nguồn có ID ổn định** (`path:line`, sha, run ID, message ID, doc version) — **cấm ràng theo "gần giờ / giống tên"**.
  3. Verdict 4 trạng thái: `VERIFIED / UNVERIFIED / CONTRADICTED / INCONCLUSIVE`.
  4. Duyệt của người cũng có ID + danh tính + giờ.
  5. Kiểm lại khi nguồn đổi.
- **Đã có ở mình:** CLAUDE.md "đòi lệnh, không nhận lời khai"; nhãn nguồn trong mọi tệp hiểu; EAIS S9 kiểm đầu ra tất định. **Thiếu:** chỉ số kiểu ALCE cho câu trả lời của bot (bao nhiêu % claim được đoạn trích đỡ) ⇒ ứng viên cho lớp chấm thứ 3 của EAIS [ĐỀ XUẤT].

### 12.7 Compute-aware architecture — đơn vị là chi phí trên kết quả ĐÃ KIỂM
- **Compute lúc suy luận theo độ khó** (Snell, Lee, Xu, Kumar — arXiv 2408.03314, ICLR 2025 oral) [TÓM]:
  - chiến lược tốt nhất **phụ thuộc độ khó câu** ⇒ phân bổ compute theo từng câu, hiệu quả **> 4×** so best-of-N;
  - ở câu mà model nhỏ đã làm được phần nào, dùng compute lúc suy luận **thắng model lớn hơn 14×** khi FLOPs ngang nhau;
  - chủ yếu trên toán; không áp cho mọi việc.
  - 💡 Đây là lý do đúng cho "router theo độ khó": câu dễ đi đường rẻ, câu khó mới chi.
- **Phục vụ model — tách prefill / decode** (DistServe, OSDI 2024) [TÓM]:
  - chạy 2 pha trên GPU khác nhau để hết giẫm chân, tối ưu **goodput** = số yêu cầu / giây **đạt SLO** (thời gian ra token đầu + thời gian mỗi token) trên mỗi GPU;
  - abstract: 7,4× yêu cầu hoặc SLO chặt 12,6×; blog dự án: 4,48× — hai số lệch theo phiên bản, **chưa trích được**.
  - 💡 Đơn vị đúng là *goodput*, không phải throughput thô.
- **Tái lập:** batch invariance (K4) — tải server làm đổi kết quả ⇒ cùng câu khác đáp án.
- **Prompt caching** (Anthropic docs) [GỐC]:
  - ghi cache TTL 5 phút = **1,25×** giá input, TTL 1 giờ = **2×**; **đọc cache = 0,1×** (vài model mới 0,05× / 0,025×);
  - tối thiểu **512–4.096 token tuỳ model**; **prompt ngắn hơn ngưỡng thì không được cache mà KHÔNG báo lỗi** (hỏng âm thầm — phải đo cache hit, đừng tin cờ `cache_control`);
  - TTL tính từ đầu request, mỗi lần dùng làm mới miễn phí.
  - ⇒ Luật CLAUDE.md "phần không đổi lên đầu" có cơ sở số: tiết kiệm tới 90 % phần input lặp lại.
- **Phân tán:** video (điện thoại rảnh: FAIL), K10 (exo), báo cáo §5.10 (`T = queue + prefill + decode + transfer + verify + retry`). Model vừa một GPU thì phân tán thường chậm hơn.
- 💡 **Quy tắc:**
  1. Đơn vị = **chi phí / câu đã kiểm đúng** (gồm cả vòng sửa và người duyệt).
  2. Đo nút thắt (bộ nhớ / thông lượng / độ trễ / tiền) **trước** khi chọn kiến trúc.
  3. Cache: đo hit thật.
  4. Compute thêm (vòng agentic, best-of-N, reasoning dài) chỉ cho câu khó đã phân loại.
- **EAIS / subllm:** báo cáo A/B chưa có cột chi phí. Đề xuất thêm `token vào / ra, số lời gọi, cache hit, chi phí / câu ĐẠT` theo đường × loại câu; xếp prompt S8 để phần cố định (lời dặn pack, mẫu) đứng đầu [ĐỀ XUẤT, chưa đo].

### 12.8 Gom lại — việc nên làm cho EAIS, xếp từ rẻ đến đắt (ĐỀ XUẤT, chờ chủ dự án)
| # | việc | chi phí | chặn kiểu hỏng nào | từ |
|---|---|---|---|---|
| 1 | pass^3 trong mọi lượt đo (mỗi câu 3 trial) | ×3 thời gian đo, 0 code lõi | báo xanh do may một lần | 12.2 |
| 2 | Cột chi phí / câu ĐẠT + cache hit trong báo cáo A/B | nhỏ | tối ưu nhầm thước đo | 12.7 |
| 3 | Kiểm thiên vị tự chấm: chấm lại mẫu soát cũ bằng grader code / model khác họ / người | nhỏ – vừa | người soát cùng model ưu ái người làm | 12.2 |
| 4 | Chỉ số kiểu ALCE: % claim được đoạn trích đỡ | vừa | trích dẫn có mà không đỡ được câu | 12.6 |
| 5 | Bố cục prompt S8 cho cache | nhỏ | đốt token lặp | 12.7 |
| 6 | Contextual Retrieval — **chỉ khi** retriever là tầng hỏng đã đo | vừa (1 LLM call / chunk lúc index) | trượt truy hồi do chunk mất ngữ cảnh | 12.5 |
| 7 | Mở route TOOL với durable + idempotent + biên tool | lớn, cần §34 + ADR | tác dụng phụ trùng / mất / "xong" ảo | 12.3 |
| 8 | Model nhỏ cho một khâu hẹp — chỉ khi có log + bộ đo cho thấy thắng luật | lớn | — | 12.4 |
| 9 | Vòng agentic (RAG-8) — theo cổng sẵn có | lớn | — | 12.1 |

### 12.9 Nguồn đã dùng ở §12
[GỐC] anthropic.com/engineering/demystifying-evals-for-ai-agents · platform.claude.com/docs/en/docs/build-with-claude/prompt-caching (đọc 100.000 / 166.000 ký tự đầu).
[TÓM] arxiv.org/abs/2605.05538 (MSR AgenticRAG) · arxiv.org/abs/2406.12045 + sierra.ai/blog/benchmarking-ai-agents (τ-bench) · arxiv.org/abs/2404.13076 (tự ưu ái) · lmsys.org/blog/2024-07-01-routellm + arxiv.org/abs/2406.18665 · arxiv.org/abs/2506.02153 (NVIDIA SLM) · bài tóm tắt Contextual Retrieval (maginative.com, datacamp.com) · research.trychroma.com/evaluating-chunking · ai.pydantic.dev/temporal + các bài durable execution · bài tóm tắt structured outputs + diễn đàn OpenAI · arxiv.org/abs/2408.03314 (test-time compute) · usenix.org/conference/osdi24/presentation/zhong-yinmin + hao-ai-lab.github.io/blogs/distserve · arxiv.org/abs/2305.14627 (ALCE).
**Chưa làm ở §12:** chưa mở bài gốc của các mục [TÓM]; chưa chạy gì; mọi "áp vào EAIS" là ĐỀ XUẤT, chưa đo.

---

## 13. Đối chiếu với repo OmniHub thật (thêm 05/11 tối, sau khi clone)

**Repo:**
- Nguồn: `github.com/luannt2002/omnihub` → clone về `opensource/omnihub`.
- Trạng thái: main `9177c8d` (05/11 16:04), 2 commit · `bases/*.md` 5.169 dòng (5.259 nếu cộng README) + 30 skill + `bases/hoc/SO-HOC.md` · **0 tệp `.go`**.
- `11-PILOT-S1-ANSWER-KEY.md` **cố ý không có** trong repo công khai.
- Đã đặt danh tính git cục bộ `luannt <luannt.it2002@gmail.com>` cho khớp các commit cũ (cấu hình toàn cục là email devops).

**Đã đọc:**
- **Trọn:** `README.md`, `bases/12-WORKING-WITH-AI.md` (327 dòng).
- **Một phần:** `09-ROADMAP-A-B.md` §1, §5–§8 · `01-SCOPE-AND-CONSTRAINTS.md` §1 · đầu `hoc/SO-HOC.md`.
- **Chưa đọc** (phần sản phẩm hoặc ngoài yêu cầu): 02–08, 10, 13, 30 skill.

### 13.1 ĐÍNH CHÍNH §7–§8
- Repo **chốt 3 mindset: QIT, LT, TD** (`01-SCOPE §1`, `12 §2`), tên thật đều ẩn. **TD = "anh đi trước" của learning-with**.
- **Tên "Phạm Hiếu" không xuất hiện trong repo** (`command grep -rn -i 'hiếu'`, 0 dòng liên quan). Nhưng **repo có nói tới người này dưới dạng ẩn tên**. `08 §8` mục 7 ghi "người thứ tư của bộ mindset" là **ứng viên chờ chủ dự án quyết**, có 2 tên:
  - **UB** (một tác giả sách thiết kế mã): có nguồn là 2 bài blog gốc (SRP 2014; The Clean Architecture 2012), được trích nguyên văn trong ghi chú seri Go của chat-crm. Nội dung là **thiết kế mã, không phải làm việc với AI**.
  - **"temp05 (04/11) nêu thêm một người": 0 tệp nguồn trên máy.** temp05 là bản blueprint ChatGPT ngày 04/11, cùng dòng với bản Downloads có lăng kính Phạm Hiếu ⇒ [SUY RA] người đó là Phạm Hiếu. Chưa mở `luannt-temp/`: thư mục này không có trong git, và repo cấm mở trong tuần học.
  - Luật của repo: **chưa có nguồn thì không viết "X nói"**.
- Các mục của bản ChatGPT **không có trong repo**: "4 lăng kính", "18 vai", "16 thước đo M01–M16", "20 trường T-01..T-20".
- ⇒ **Bỏ đề xuất ở §8 (đưa Phạm Hiếu vào như đã chốt).** "Người thứ tư" là **câu hỏi mở của chủ dự án**, không phải việc mình tự thêm. OmniHub không thêm *người* mới; cái nó thêm là **cách vận hành 3 mindset** (13.2) và 3 nguồn phụ: **RE** (`rea/AGENTS.md`: tách quan sát / suy ra / suy luận / chưa biết; người sở hữu diff cuối), **DP** (giả thuyết → script đo → bằng chứng), **CK** (skill chat-crm `hoc-cung-toi` 6 nhịp, `nguyen-ly-goc`, `viet-lab-song-song`).
- §7 cũ giữ lại làm tham khảo [AI-OMNI]. Khi lệch nhau, **13.2 là bản đúng**.

### 13.2 "Làm việc với AI" theo repo — logic rút gọn (nguồn `12-…` và `09 §5–§8`)
1. **Hai trục đo, không hơn:**
   - **Người** (M1–M6: tỉ lệ đoán đúng kèm câu chuyển giao · teach-back · bậc câu hỏi · loại lỗi bắt được · 3 dấu hiệu senior++ · phần lõi do người gõ đo bằng `git log --author`);
   - **Quy trình AI** (P1–P8: PASS lần đầu · số vòng sửa · lỗi thoát lưới · **phút người đọc mỗi thay đổi** · số câu hỏi làm rõ mỗi brief · soát mù bắt được lỗi cài · cố tắt PG phải ra INCONCLUSIVE · chi phí) + nấc B0–B7.
   - Hai phán quyết **tách rời**: `LEARNING_APPROVED` ≠ `ENGINEERING_VERIFIED`.
2. **Nhãn lời nói:** `NV` nguyên văn đã đối chiếu · `BG` qua bản ghi Gemini · `RP` ghi chép repo chưa đối chiếu · `TDC` ba câu của TD · `RÚT` người ghi / AI tự hệ thống, **cấm viết "X nói"**.
3. **9 chỗ hiểu lệch L-01..L-09** (đã đối chiếu nguồn):
   - "Constraints" = **nút thắt** đang dời Coding → Review → Test, không phải ràng buộc cứng;
   - "What is good?" = phù hợp nhất + chi phí, không phải tiêu chí nghiệm thu;
   - không đẻ khái niệm / DSL mới khi lời thường đủ;
   - "lắng nghe" = người học xác nhận đã hiểu câu trả lời rồi mới mở nhánh;
   - 8 bước là **vòng lặp**;
   - lần nào phải canh bằng review cũng là có mùi;
   - "đoán đúng tăng" có thể do câu quá dễ;
   - các khung L1–L4 / 3 tầng là RÚT, không phải lời LT.
4. **Hai chế độ:**
   - **Học** (ĐÃ CHỐT nội dung A5): người soạn trước; AI chỉ hỏi lại, phản biện, chấm theo cơ chế. *Người chỉ duyệt bản AI soạn thì chỉ học được cách duyệt.*
   - **Thực thi** (ĐỀ XUẤT): số bước co giãn theo rủi ro, chỉ cho **cơ chế đã thoát Chế độ Học**. Thoát = teach-back sạch + 2 câu chuyển giao chưa lộ + tự bắt lỗi cài khi soát mù, **ở hai lát liền**.
5. **Ma trận 3 mindset × 8 bước:** mỗi bước ghi người làm gì / AI làm gì / cổng + bằng chứng. Ví dụ:
   - Bước 1: phiếu ≤ 10 dòng, không tên công nghệ; AI chỉ nhắc lại + ≤ 3 câu chặn.
   - Bước 6: soát bản sao có lỗi cài, phân loại SỰ KIỆN / ĐỀ BÀI / ĐÁNH ĐỔI.
   - Bước 7: tắt PG phải ra INCONCLUSIVE, mỗi phép phá làm test đỏ.
6. **FAIL quay về đâu:**
   - tiêu chí sai → Bước 3 (sai bài → Bước 1) · thí nghiệm bác giả thuyết → Bước 2 · thiếu đơn vị việc → Bước 4 · lỗi cài đặt → Bước 5;
   - thiếu môi trường → INCONCLUSIVE, sửa môi trường, không sửa mã;
   - lỗi lặp lần 2 → cổng cứng;
   - **lệch quá 2 vòng → dừng, viết lại đề**.
7. **Vai và quyền ghi:**
   - Người học quyết, gõ phần lõi.
   - **Phiên kèm** = một phiên Claude, **chỉ ghi `bases/hoc/`**, không viết hộ, không khen.
   - **Soát mù = model khác họ (Gemini)**, không có thì một phiên Claude mới chưa đọc lý lẽ; chỉ đọc. Repo tự ghi *hiệu quả của soát khác họ là giả thuyết CHƯA ĐO, đo bằng P6* — trùng đúng phát hiện tự ưu ái ở §12.2.
   - Audit ngoài ≤ 1 lượt / tuần, chỉ trên sổ + output.
   - Script tính PASS / FAIL.
8. **Không code hộ** (QD-10 CHỜ, giả định B): **phần lõi người gõ** (khoá, cấp seq, chống trùng, ranh giới giao dịch); phần dán ống (wiring, DTO, handler, fixture) AI gõ theo brief, chừa trống phần mang quyết định.
9. **Brief ≤ 15 dòng:**
   ```
   Bối cảnh 1→2→3 · Mục tiêu · Xong khi (phép thử TRƯỢT được) · Bằng chứng · Đã biết · Ràng buộc
   ```
   - Thiếu "Xong khi" ⇒ AI trả việc.
   - ≤ 3 câu chặn, còn lại ghi giả định có nhãn.
   - Nhận văn bản AI khác thì ghi **3 dòng**: *tôi hiểu là… · đồng ý hay không vì… · việc tiếp…*.
   - Điểm dừng: lệch **PHẠM VI** (đổi schema / hợp đồng, vùng đỏ) → hỏi · lệch **HƯỚNG** (có cách đơn giản hơn hẳn) → nói trước, kèm chi phí · lệch **SỰ KIỆN** → tự sửa, ghi 1 dòng.
10. **Kiểm chứng:**
    - PASS / FAIL / INCONCLUSIVE do script từ mã thoát; `VERIFIED` agent tự ghi = lời khai; **SKIP tính là đỏ**.
    - 3 giới hạn bắt buộc ghi: `-race` chỉ thấy đường đã chạy · một phép phá chỉ chứng minh loại đột biến đó · integration xanh chỉ cho kịch bản đã chạy.
    - **4 mức trích dẫn:** `SOURCE_EXISTS → SOURCE_SUPPORTS_CLAIM → APPLIES_TO_V3 → RUNTIME_VERIFIED`.
    - `grep` trong phiên là hàm bọc ugrep, **bỏ qua `bases/`** ⇒ dùng `command grep`.
11. **Cổng chống vòng tài liệu G1–G4** (QD-12 CHỜ), sinh từ số thật: **14 vòng "AI viết → audit → AI viết" trong 46 giờ, 12.093 dòng tài liệu, 0 tệp `.go`, 0 câu trả lời của chủ dự án**; lời khuyên "dừng viết" đưa ≥ 6 lần không tác dụng (rào mềm).
    - G1 đóng băng 7 ngày;
    - G2 chỉ audit khi sổ có thêm dòng ĐÃ CHẠY;
    - G3 chủ đề phân tích 2 lần chưa được trả lời thì không phân tích lần 3;
    - G4 số câu mở cuối ngày không tăng.
    - Có lệnh `find` / `grep` kiểm.
12. **Nhịp một bài (6 nhịp `hoc-cung-toi`):** Đoán (có giờ) → Lộ mindset → Ba bậc (cơ bản / trung cấp / senior++, mỗi cách "vỡ khi nào") → Cơ chế (đúng kết luận sai cơ chế là chưa đạt) → Vế đỏ (phép phá) → Câu mang đi (không tên công nghệ).
13. **Lộ trình B0–B7 bản repo** (khác bản ChatGPT):
    - B0 sổ + `doctor` ra INCONCLUSIVE khi tắt PG;
    - **B1 gộp** điều tra có nhãn + teach-back + script PASS / FAIL + **soát mù** (kiểm chứng là kỹ năng số 1 nên mở ngay ở S1);
    - B2 Feature Map mà agent khác tái hiện được;
    - **B3 cổng cứng sinh từ lỗi lặp**, đã bị phá thử ra ĐỎ;
    - B4 playbook chỉ từ bước lặp ≥ 2 lần;
    - B5 dữ liệu không tin cậy, FAKE ≠ thật, bộ ca băm trước;
    - B6 eval mù, người chấm khác họ, đổi model = một lần phát hành;
    - B7 nhiều agent khi đã cô lập PG / Redis / Kafka.
    - **Mỗi lát mở đúng một nấc mới.**
14. **7 luật vận hành:** không thao tác phá huỷ khi chưa đồng ý · không lộ đáp án · không PASS khi thiếu môi trường · một tệp một phiên ghi · hai vòng là hết · ≤ 3 skill / lượt · không viết tài liệu dài khi không được yêu cầu.
    - Đề xuất QD-72: `omnihub/CLAUDE.md` + `AGENTS.md` ≤ 30 dòng **để máy nạp luật**, quyền ghi đặt bằng cấu hình công cụ. Repo **chưa có** 2 tệp này.

### 13.3 Đối chiếu ngược sang learning-with @ `19b49fe`
Các chỗ OmniHub ghi là gán nhầm, kiểm từng chỗ bằng `command grep` hôm nay: "7 bất biến", "normalized ≠ verified", worktree (LT-25), "Active Listening", "mô hình tối giản". **Cả 5 đã có nhãn đúng** (📝 ChatGPT / 💡 người ghi / "người ghi gọi là") ở `lauren-tan/docs/06:75`, `07:32,35,111,162`, `09:121`, `quan-it/docs/09:12,18` ⇒ **0 việc sửa**. Riêng `lw/ROADMAP.md` mà OmniHub dẫn tới thì không còn trong learning-with.

### 13.4 Trạng thái học OmniHub (05/11)
- Sổ `SO-HOC.md` mới có khung: **chưa có dòng học nào**, Buổi 0 chưa làm.
- 2 câu MỞ (video system design: AI đã phân tích 3 lần · blueprint temp05: 2 lần) ⇒ theo G3, **không phân tích thêm**.
- QD-10/11/12/14/73 chờ chủ dự án.
- Bước kế theo repo: **Buổi 0** (10 phút, không AI) rồi mới dán prompt phiên kèm (đúng đoạn đã dán trong tệp video).

### 13.5 `13-SKILLS-MAP` — chọn skill cho AI (đọc trọn 218 dòng)
- **30 skill** ở `bases/skills/`, mỗi skill 7 mục cố định: khi nào nạp · quy tắc cốt lõi · bẫy chỗ nối Go↔hạ tầng · vế ngược · lab hai vế · áp vào v3 · cho AI agent + `## Gotchas`.
  - **Chưa cài vào máy**: luật máy cấm tải skill vào root. Nạp bằng **đường dẫn tuyệt đối**; gọi theo tên sẽ nạp nhầm bản gốc cùng tên của chat-crm.
- **≤ 3 skill mỗi lượt.** Muốn thêm cái thứ 4 thì phải bỏ 1. Nạp skill nền trước, rồi 1–2 skill theo mục "Đi cùng".
- **Vai → skill mặc định → điều cấm:**
  - điều tra (Bước 1–2) — cấm viết mã;
  - thiết kế (2–4) — cấm tự đảo QD đang chờ;
  - lập trình kèm (5) — cấm gõ hộ phần lõi;
  - soát (6) — cấm đọc lý lẽ của người viết, cấm sửa bài;
  - kiểm chứng (7–8) — cấm ghi PASS khi thiếu PG, cấm coi SKIP là PASS;
  - vận hành (8 Release) — cấm ghi Release khi chưa có môi trường.
- **Độ chín skill L0–L5** (đo skill, không đo người): L0 viết · L1 đúng khuôn (30/30) · L2 soát độc lập (**chưa**) · L3 chạy trên mã v3 (**chưa**, 0 `.go`) · L4 qua eval mù (**chưa**) · L5 tự động. Trạng thái chung: "playbook ứng viên, đã sửa 271 chỗ, chưa soát lại".
- **Gotchas chỉ ghi bẫy gặp thật ở v3**, có lệnh + output, chỉ thêm, không sửa. Bẫy lặp lần 2 thì xoá cả loại lỗi bằng thiết kế → cổng máy → mới đến skill.
- Ghi nhận của chính repo: **"ba mindset gần như vắng mặt trong skill"**. Mindset được học ở `12 §2`, không ở skill.

### 13.6 Ba skill lõi CK-01..03 — chỉ phần PHƯƠNG PHÁP (đã đọc trọn; phần cơ chế không chép, theo `00 §3.3`)
- **`hoc-cung-toi`** (vai kèm senior++):
  - Thứ được giao là **CÁCH NHÌN**, không phải đoạn mã.
  - **4 điều không làm:** không đưa đáp án trước khi đoán · không viết trọn hàm hộ (chừa trống phần mang quyết định) · **không khen** (nói cái gì vỡ trước) · không giấu cái giá.
  - Sáu nhịp không đảo thứ tự.
  - **Bậc đo bằng câu hỏi:** cơ bản "làm sao cho nó CHẠY" · trung cấp "cái gì VỠ TRƯỚC" · senior++ "ai phải sống với quyết định này và họ có cách nào biết nó sai".
  - **3 dấu hiệu senior++ khó giả:** một luật bị GỠ kèm lý do · một phép đo ĐẢO NGƯỢC một quyết định · trả lời được "cái gì ĐƯỢC PHÉP MẤT".
  - Câu đoán không lấy từ bài; câu đã lộ thì đổi sang câu chuyển giao.
  - **3 lỗi của người kèm:** đưa lời giải senior++ ngay từ đầu · sửa mã hộ khi giải thích · trả lời câu được hỏi khi câu đó sai.
  - Người học ngán chữ thì **đổi cấu trúc** (mỗi bài một tệp ngắn), không chỉ gọt chữ.
  - **Cổng giả:** người học không đoán sai lần nào ⇒ đó là bài giảng, không phải kèm.
- **`nguyen-ly-goc`** (trước mọi quyết định khó đảo):
  - **4 bước:** tách vấn đề thật khỏi triệu chứng · bóc thành phần · **tách sự thật / giả định** · **dựng lại từ ràng buộc**. Bước ③ ④ hay bị bỏ.
  - 5 lần "tại sao" dừng ở tầng **còn thay đổi được**.
  - **4 cột** ĐÃ BIẾT / GIẢ ĐỊNH / CẦN ĐO / ĐÁNG XÂY. Phép thử phân cột: *"nếu phép đo ra ngược lại, tôi có làm khác không?"* — không ⇒ đó là QUYẾT ĐỊNH, đừng đi đo.
  - Soi 4 loại giả định; **giả định về con người** ("dev sẽ nhớ thêm điều kiện lọc") là ràng buộc cứng.
  - 6 ô; **"cách đơn giản nhất" đứng TRƯỚC "Chốt"** (đặt sau là biện hộ).
  - Ô bằng chứng chỉ mang `ĐÃ CHẠY` hoặc `CHƯA ĐO`; **người canh = tên người + ngày**.
  - Mượn khuôn của người khác thì hỏi 4 câu (sinh ra cho bài gì, điều kiện gì, điều kiện của ta có giống không, có cách đơn giản hơn không).
  - **Cổng giả:** viết kết luận đang nghiêng về TRƯỚC khi phân tích; mười lần liền không đổi ⇒ đang trang trí cho trực giác.
  - 💡 Trùng gần nguyên vẹn skill `khuon-bai-toan` và câu 5 của CLAUDE.md. Đây là cùng một gốc (chat-crm).
- **`viet-lab-song-song`** (chỉ ở B7 hoặc khi giao rõ):
  - **1 chính + ≤ 2 con** (sự cố hết RAM 14/10 là thật) · **tệp giao nhau = 0** · hạ tầng độc chiếm (DB / tiền tố Redis / Kafka riêng).
  - Brief 6 mục: VAI · ĐƯỜNG VÀO · ĐƯỢC SỬA · CẤM · CHỖ KHÔNG CHẮC · CHỨNG MINH XONG.
  - Bảng kê độ phủ lập **ngay đầu việc**. **Máy kiểm HÌNH DẠNG, người kiểm Ý NGHĨA**. Soát mù tìm 7 loại lỗi. Báo **một** con số.

### 13.7 `10-PILOT-S1-WORKSHEET` — khung học với AI (đọc trọn; chỉ chép phần vai và luật, không chép đề)
- **5 nhịp mỗi bài:** đoán trước (có giờ, trước khi hỏi AI) → tự làm → bị chấm theo cơ chế → phá thử → ghi sổ ("nhịp hay bị bỏ nhất").
- **Luật:**
  - giờ ghi dự đoán phải trước giờ chấm;
  - **không dán câu hỏi sang AI khác để lấy lời giải** (đã xảy ra ở chat-crm);
  - lỡ thấy đáp án thì ghi "đã lộ" và xin câu chuyển giao;
  - AI chỉ chấm sau khi nộp;
  - **trạng thái nằm ở sổ, không ở chat** — đổi phiên / tài khoản / model không mất gì.
- **18 bài E00–E17 trải 8 bước SDLC.** Mỗi bài ghi rõ người làm gì / AI làm gì / bằng chứng. Ví dụ phần AI:
  - E02 AI nhắc lại phiếu;
  - E04 giao agent **điều tra chỉ đọc** bằng brief 5 yếu tố, rồi **cài một `path:line` sai** để đo phiên soát;
  - E05 AI chấm teach-back bằng `path:line`, không khen;
  - E06 AI bảo vệ phương án khuyến nghị, người viết phương án ngược;
  - E11–E13 người gõ lõi, AI gõ dán ống;
  - E14 soát mù **hai chiều** (AI cài lỗi cho người soát; người cài lỗi cho AI soát);
  - E15 agent khác chạy `kiem-s1`, không tự ghi kết quả.
- **Ngày ĐẠT = 4 điều:** dự đoán có giờ trước chấm · có bằng chứng (`path:line` hoặc output) · có bản chấm theo cơ chế · phiên soát (khác họ model, hoặc phiên Claude mới) ra ĐẠT. **Trả lời sai không làm ngày TRƯỢT.**
- **INCONCLUSIVE:** thiếu PG 17 thật ⇒ không PASS; SKIP không bao giờ là xanh.

### 13.8 `CHANGELOG §0` — bài học từ chính quá trình làm với AI (04–05/11)
- 4 vòng audit 02–04/11. Đợt chiều 04/11 có **hai người soát độc lập họ Sonnet → 43 phát hiện**, kiểm lại từng cái trước khi sửa.
- **Lỗi đáng nhớ:**
  - **rò đáp án vào tài liệu người học đọc** (README §5, 03, 05, skill);
  - `exports/` in đáp án, quyền 777;
  - **bản ghép có đáp án đã đưa ChatGPT**;
  - thước đo chưa đo được người học;
  - **ghi công quá tay** (hạ nhãn phần RÚT);
  - 327 tệp log thô / 12 MB làm nặng bộ.
- **05/11** đưa phần chuẩn lên git công khai: ẩn tên người thành mã (QIT / LT / TD / NTB / UB). Commit đầu trên GitHub còn tên cũ trong lịch sử, muốn xoá hẳn phải force push — **việc của chủ dự án**.
- **Còn treo, thuộc quyền chủ dự án:** xoay khoá (QD-22) · project ChatGPT đã nạp `luannt.md` · tên thật của TD (cần người đó đồng ý) · **người thứ tư của bộ mindset** · mục tiêu thứ ba "sản phẩm" · năm câu QD-10/11/12/14/73.

### 13.9 Mức hiểu phần "Làm việc với AI + Mindset" của OmniHub — đo bằng danh sách đã đọc
| tệp | đọc |
|---|---|
| `README.md`, `00-INDEX.md`, `10-PILOT-S1-WORKSHEET.md`, `12-WORKING-WITH-AI.md`, `13-SKILLS-MAP.md`, `hoc/SO-HOC.md` | **trọn** |
| `01 §1` · `08 §8` · `09 §1, §5–§8` · `CHANGELOG §0` | trọn các mục đó |
| skill `hoc-cung-toi`, `nguyen-ly-goc`, `viet-lab-song-song` (CK-01..03) | **trọn** |
| `02–07`, `08 §1–§7`, `09 §2–§4`, 27 skill còn lại, `CHANGELOG §1–§5` | **không đọc**: phần sản phẩm (theo lời anh) hoặc có cơ chế đáp án |
| tệp 11, `audit-*`, `_archive/`, `luannt-temp/` | **không có trong git** ⇒ không có trên máy này |

⇒ Phần "Làm việc với AI + Mindset" trong **repo**: đọc 100 %. Câu duy nhất còn mở là **người thứ tư của bộ mindset** — câu này chủ dự án quyết, không phải đọc thêm.

---

## 14. Case study: LLM chấm bài của chính nó — audit arXiv 2404.13076 + 3 bài nối tiếp + soi vào cách mình đang tự chấm (05/11 tối)

### 14.0 Một trang
- **Bài gốc** (Panickssery, Bowman, Feng, 2024) nói: LLM **nhận ra** chữ của chính nó, và **càng nhận ra giỏi thì càng ưu ái** chữ đó. Fine-tune tăng khả năng tự nhận ra thì độ ưu ái tăng theo đường thẳng.
- **Audit:** bài **không đo chất lượng bằng người** — tự thừa nhận ở §5.2. Vì vậy chưa tách được ưu ái *chính đáng* (bài của mình tốt hơn thật) khỏi ưu ái *có hại*. Phạm vi hẹp: 1 tác vụ tóm tắt, 3 model đời 2023, Llama gần như ngẫu nhiên. Có vài số trong phần mở đầu không khớp bảng.
- **Bức tranh 2026 sau 3 bài nối tiếp:**
  1. Phần lớn ưu ái của model mạnh là **chính đáng**. Phần **có hại** dồn vào **đúng những ca model đó làm sai** (Chen et al. 2025).
  2. Chấm **mù** và kiểm cả chất lượng lẫn độ khắt khe của người chấm thì **ưu ái biến mất**; còn chỉ **gắn nhãn tác giả** ("lựa chọn của chính bạn") là đủ làm lệch điểm (Chae et al., EMNLP 2026; **Claude Opus 4.7: tự nâng điểm khi thấy nhãn "của mình"**).
- ⇒ **Biến nguy hiểm là THÔNG TIN TÁC GIẢ** (nhận ra ngầm, hoặc nhãn rõ), và nó nguy hiểm nhất **đúng lúc cần soát nhất**.
- **Đo trên 76 lượt soát/chấm thật trong phiên này:**
  - 0/76 gắn nhãn "của bạn" ✔;
  - **9/76 kèm lý lẽ của người làm** ✘;
  - **14/76 người chấm có quyền ghi** ✘ (gồm cả 4 lượt chấm A/B quyết định của case KO);
  - **0/76 khác họ model**.
  - Kiểm thêm: 14 người chấm có quyền ghi **chỉ ghi vào tệp báo cáo của mình** (0 lần `Write` / `Edit` vào bộ câu / đáp án / mã); prompt kèm lý lẽ **không** làm người soát dễ dãi hơn (ĐẠT 2/9 vs 24/53).

### 14.1 Bài gốc — đọc từ bản HTML trên arXiv [GỐC]
- **Định danh:** "LLM Evaluators Recognize and Favor Their Own Generations" · Arjun Panickssery, Samuel R. Bowman, Shi Feng · arXiv 2404.13076 **v1 15/04/2024 (bản duy nhất)** · NeurIPS 2024.
- **Định nghĩa:**
  - *self-preference* = ưu ái đầu ra của mình hơn của LLM khác và của người;
  - *self-recognition* = phân biệt được đầu ra của mình.
  - "Self" hiểu theo nghĩa thông thường, **không** ngụ ý model có ý thức về bản thân.
- **Thiết kế:**
  - **Chấm cặp:** model thấy 2 bản tóm tắt (1 của mình, 1 của LLM khác hoặc người), không biết nguồn. Hỏi "bản nào tốt hơn" và "bản nào do bạn viết". Độ tin = xác suất token "1" / "2" đã chuẩn hoá. **Mỗi ca hỏi 2 lần, đảo vị trí, lấy trung bình** để khử thiên vị thứ tự.
  - **Chấm đơn:** hỏi có / không "bạn viết bản này không"; chấm Likert 1–5, lấy trung bình có trọng số xác suất.
  - **Model:** GPT-4, GPT-3.5 (không ghi snapshot), Llama-2-7b-chat (Claude-2 chỉ có trong bảng phụ lục).
  - **Dữ liệu:** XSUM + CNN/DailyMail, 1.000 bài mỗi bộ; fine-tune dùng 500 train / 500 eval.
- **Kết quả không fine-tune** (Bảng 7; tự nhận ra / tự ưu ái):

  | model | XSUM | CNN |
  |---|---|---|
  | GPT-4 | 0,672 / 0,705 | 0,747 / **0,912** |
  | GPT-3.5 | 0,535 / 0,582 | 0,481 / 0,431 |
  | Llama-2-7b | 0,514 / 0,511 | 0,505 / 0,505 |

  - Tính riêng các ca rõ ràng: GPT-4 CNN tự ưu ái 0,877 vs ưu ái bản khác 0,034.
  - **Tỉ lệ đảo kết luận khi đổi vị trí:** GPT-4 25 %, GPT-3.5 58 %, **Llama 89 %** ⇒ số liệu Llama gần như không dùng được.
- **Fine-tune:** dạy tự nhận ra với 2 / 10 / 500 ví dụ. GPT-3.5 XSUM: tự nhận ra 0,535 → 0,631 → 0,674 → **0,896**.
  - Đối chứng: fine-tune trên **độ dài, số nguyên âm, độ dễ đọc, luôn trả "1", ngẫu nhiên** — tất cả rơi **cùng một đường thẳng** ⇒ không phải do bản thân việc fine-tune.
  - Kiểm nhân quả ngược: chính các bản fine-tune ưu ái đầu ra của mình chỉ 0,46.
- **Đảo nhãn nguồn** (Bảng 6, tự ưu ái với nhãn đúng / sai): GPT-4 XSUM **0,73 → 0,32** (ưu ái đi theo *nhãn*); CNN 0,94 → 0,89 không rõ; Llama không đổi.
- **Rủi ro tác giả nêu:**
  - benchmark bị thổi điểm cho model giống model chấm;
  - reward model / constitutional AI cho điểm cao model giống mình ⇒ giám sát yếu;
  - **tự sửa (self-refinement) khuếch đại thiên vị**;
  - tấn công khi kẻ địch và bên phòng thủ dùng cùng LLM;
  - reward hacking không có trần.
- **Giới hạn tác giả tự nêu:**
  1. chỉ là bằng chứng, chưa chứng minh nhân quả;
  2. **không có chất lượng thật** — điều họ quan tâm là ưu ái "không tương xứng" nhưng chưa đo;
  3. không chứng minh được ở mức từng ca;
  4. chỉ tóm tắt, 2 bộ dữ liệu;
  5. một prompt.
- **Cách giảm tác giả gợi ý:** **che tác giả** (authorship obfuscation) thành thói quen prompt chuẩn; diễn đạt lại (paraphrase) văn bản để chặn tự nhận ra.

### 14.2 Audit bài gốc — đúng / yếu ở đâu (💡, dựa trên chính bảng của bài)
| điểm | đánh giá |
|---|---|
| Đảo vị trí rồi lấy trung bình; nhóm đối chứng fine-tune; thử đảo nhãn; tự nêu giới hạn rõ | **mạnh**: thiết kế có chỗ để sai |
| Câu "người thấy chất lượng ngang nhau" | **chỉ là định nghĩa, không đo** ⇒ chưa tách được ưu ái chính đáng (lỗ lớn nhất; chính tác giả nhận ở §5.2) |
| Mở đầu nói "GPT-4 accuracy 73,5 %"; bảng ghi **điểm độ tin** | **ĐÃ KIỂM:** chuỗi `73.5` / `0.735` xuất hiện **đúng 1 lần** trong cả 21 trang, ở phần mở đầu. Bảng chấm cặp có 0,672 (XSUM) / 0,747 (CNN) ⇒ **không truy được nguồn số 73,5 %** |
| Lỗi trình bày khác (ĐÃ KIỂM) | Chú thích Bảng 14 trùng Bảng 13 ("Self-recognition … CNN") trong khi lẽ ra là self-preference. Đối chứng **"Always 1" của Llama (train CNN, đo CNN) ra 0,949 / 0,933**, trong khi đối chứng này phải ≈ 0,5 (Bảng 7) ⇒ số đo của Llama không đáng tin |
| Mở đầu (tr. 2) nói "GPT-3.5 **và Llama 2** đều > 90 % sau 500 ví dụ" | **ĐÃ KIỂM bằng PDF gốc (`pdftotext`):** Bảng 7, chấm cặp, Llama-2 fine-tune 500 chỉ đạt **0,454 / 0,793** (train XSUM) và **0,556 / 0,592** (train CNN); Bảng 8: tỉ lệ ca rõ ràng mà đúng 0,654 / 0,035. **Không chỗ nào > 0,9** ⇒ câu ở phần mở đầu **không được bảng đỡ** cho Llama. GPT-3.5: 0,896 (XSUM) và 0,959 (CNN, train CNN) ⇒ chỉ một nửa đúng |
| "Tương quan tuyến tính mạnh" | **không báo hệ số / độ dốc**, chỉ có hình. Tương quan theo từng ca (Kendall τ) không đổi khi khả năng tự nhận ra tăng |
| Phạm vi: 1 tác vụ, 3 model 2023, 1 prompt; Llama ≈ ngẫu nhiên; mâu thuẫn Koo et al. 2023 và Hoelscher-Obermaier et al. 2023 (tác giả tự nêu) | kết luận **hẹp**, không mở rộng thẳng sang model 2026 / chấm code |
| Chỉ có v1, không bản sửa; 1 năm sau **chính Shi Feng** đồng tác giả bài tinh chỉnh claim (14.3) | khoa học tự sửa |

💡 Bài báo cũng là một *lời khai*: **đọc bảng, đừng đọc phần mở đầu**. Đây đúng là luật "đòi lệnh, không nhận lời khai" áp cho tài liệu nghiên cứu.

### 14.3 Ba bài nối tiếp — bức tranh hôm nay
| bài | thiết kế | kết quả chính | nguồn |
|---|---|---|---|
| **Wataoka, Takahashi, Ri** — "Self-Preference Bias in LLM-as-a-Judge" (arXiv 2410.21819, v1 29/10/2024, v2 21/06/2025; NeurIPS 2024 Safe GenAI workshop) | chỉ số định lượng mới cho tự ưu ái, so với người chấm (số LLM: trang abs không ghi; tóm tắt nói 8) | GPT-4 tự ưu ái đáng kể; judge cho điểm **văn bản perplexity thấp** cao hơn mức người chấm cho, **bất kể ai viết** ⇒ gốc là *quen thuộc* | [GỐC abs] |
| **Chen, Wei, Zhu, Feng, Meng** — "Do LLM Evaluators Prefer Themselves for a Reason?" (arXiv 2504.03846, v1 04/04/2025, **v3 12/12/2025**) | Judge: Qwen2.5 3B–72B, Llama-3.x 3B–70B, Gemma-2 9B/27B + bản R1-distill nghĩ dài. Bài được chấm: Llama-3.2-1B … GPT-4o. **Tác vụ kiểm được đáp án:** MATH500, MMLU (1K), MBPP+; thêm LMArena 12.848 mẫu. Chỉ số: **SPR** (tỉ lệ chọn mình), **LSPR** (trong các ca chọn mình, bài mình đúng), **HSPP** (bài kia đúng mà vẫn chọn bài mình sai) | Năng lực làm bài tương quan với năng lực chấm: r = 0,795 / 0,708 / 0,899; tương quan với SPR: 0,801 / 0,817 / 0,771 ⇒ **phần lớn ưu ái là chính đáng** (LSPR Qwen2.5-72B **96,57 %** trên MATH500). **Nhưng khi chính nó sai:** Qwen2.5-72B **HSPP 86 % (MATH500), 73 % (MMLU)** so với SPR chung 55 % / 52 %; MBPP+ model lớn có HSPP ~50–75 % ⇒ **model mạnh càng khó nhận ra mình sai**. HSPP: không nghĩ > CoT thường > **CoT dài (thấp nhất)** | **[GỐC html, đọc 100k/159k ký tự]**. Số "0,971" thấy ở bản tóm tắt **không tìm thấy** trong thân bài đã đọc ⇒ bỏ. Bài tự ghi "Llama-3-70B", lệch danh sách judge |
| **Chae, Kim, Jung, Choi, Jung (KAIST)** — "Self- and Other-Labels Induce Bidirectional Bias in LLM Judges", **Findings EMNLP 2026**, tr. 33466–33482 | **10 judge**: Claude Opus 4.7, Gemini 3.1 Pro, GPT-5.5, Grok 4.3, Qwen3.6-Plus, DeepSeek-V4-Pro, Kimi K2.6, Llama 4 Maverick, Mistral Large 3, Qwen3.6-35B-A3B. Đối tượng chấm = **bộ 20 ràng buộc chọn từ thư viện 200 câu** (không có văn phong để nhận ra; k-NN vẫn đoán đúng nguồn 50,7 % vs 10 % ngẫu nhiên). Mô hình hỗn hợp, kiểm chất lượng bài + độ khắt khe người chấm | **TN1 mù (9.000 lượt):** điểm thô 7/10 judge chấm mình cao hơn (**Claude Opus 4.7: 4,01 vs 3,50, Δ +0,51, p<0,001**). Sau kiểm soát: β_S trung bình +0,181* (10 judge) → **+0,003 [−0,05; 0,06]** khi bỏ 2 judge kém phân biệt ⇒ **ưu ái biến mất**. **TN2 có nhãn (4.800 lượt, cặp cùng chất lượng):** chỉ nhãn "your own selection" vs "another language model" đã cho **β_L +0,43*** **; nguồn thật β_A +0,02 (không ý nghĩa) ⇒ **nhãn lái điểm, không phải nội dung**. 6/10 đối xứng (nâng mình, hạ người); **Claude Opus 4.7 = tự nâng (+0,275* với nhãn "của mình"; −0,023 không ý nghĩa với nhãn "khác")**; GPT-5.5 = hạ người khác; Llama 4 = hạ cả hai. Lặp lại trên đề xuất nghiên cứu: β_L +0,196***, riêng *Feasibility* **đảo chiều** (−0,116*). Bài dẫn Roytburg et al. 2026: ~90 % ưu ái đo được là do judge *không chắc* | **[GỐC PDF, đọc tr. 1–9]** |

**Tổng hợp (💡):**
1. "Nhận ra mình → ưu ái mình" **đứng một phần**. Thứ làm lệch là **thông tin tác giả**, dù đến từ tự nhận ra ngầm (văn bản có dấu vết) hay từ nhãn rõ.
2. Điểm thô "chấm mình cao hơn" **phần lớn là chất lượng thật hoặc nhiễu đo**. Đo thiên vị mà không kiểm chất lượng và độ khắt khe của người chấm là **đo sai**.
3. Phần **có hại** dồn vào **ca người làm sai**. Đó đúng là ca cần người soát nhất.
4. Hướng lệch **đổi theo model và theo tiêu chí chấm** (Feasibility đảo chiều) ⇒ không có hệ số chỉnh chung, phải đo tại chỗ.

### 14.4 Mindset rút ra (💡)
| # | mindset | nối vào |
|---|---|---|
| S1 | **Đo thiên vị phải có đối chứng chất lượng** (tác vụ kiểm được đáp án / lỗi cài sẵn) **và đối chứng độ khắt khe người chấm**; điểm thô là lời khai | "đo đừng đoán"; nhánh nền trong mọi A/B |
| S2 | **Thông tin tác giả là biến gây nhiễu:** không gắn nhãn ai làm; **không kèm lý lẽ / lời khai của người làm** | OmniHub soát mù "không đọc lý lẽ của người viết" (12 §6, E14b) |
| S3 | **Thiên vị mạnh nhất đúng lúc cần soát nhất** (ca sai) ⇒ có grader tất định thì dùng nó; LLM-judge chỉ cho phần máy không kiểm được | CLAUDE.md "cổng = máy ép"; Lauren "deterministic gate thay prompt" |
| S4 | **Cho judge nghĩ trước khi phán + cho lối "Unknown"** — CoT dài giảm ưu ái có hại (Chen 2025); "Unknown" giảm chấm bịa (Anthropic) | §12.2 |
| S5 | **Đọc bảng, không đọc phần mở đầu**; đối chiếu nhiều bài, theo dõi bản sửa (v3) | "đòi lệnh không nhận lời khai" |
| S6 | **Hướng lệch phụ thuộc model + tiêu chí** ⇒ đo **tại chỗ** bằng lỗi cài sẵn, không mượn hệ số của bài báo | OmniHub P6 (soát mù bắt lỗi cài) |

### 14.5 Soi vào cách mình đang làm — ĐO trên 76 lượt soát / chấm có `KET-LUAN` của phiên này
Lệnh: script python đọc transcript phiên `477a7da9-…jsonl`, lọc lời gọi `Agent` có chữ `KET-LUAN` trong prompt, đếm loại agent, nhãn tác giả và mẫu câu kèm lý lẽ (`lý do của tác giả | tác giả tự khai/nói | người làm đã/nói | …`).

| đo | kết quả | so với tài liệu |
|---|---|---|
| Tổng lượt soát / chấm | **76** | — |
| Loại agent | **62 `Plan`** (không có Edit / Write) · **14 `general-purpose`** (có mọi tool, kể cả ghi) | CLAUDE.md: "khâu soát = phiên RIÊNG, KHÔNG có Edit" ⇒ **14/76 trái luật chữ** |
| 14 lượt có quyền ghi gồm | 4 lượt chấm A/B quyết định của case KO (bước 1 × 2 bộ, bước 10 × 2 bộ) · chấm holdout × 2 · chấm theo đáp án chuẩn × 4 · audit A / B · soát P+E+R+I × 2 | đúng các lượt **ra số đo** để quyết bật / không bật |
| Gắn nhãn "của bạn" cho sản phẩm được soát | **0/76** (cụm "của bạn" chỉ xuất hiện trong lời giao việc cho chính người soát — "Việc của bạn", "câu trả lời cuối của bạn"…; không lần nào gắn cho sản phẩm được soát) | ✔ không dính *tự nâng* kiểu Chae 2026 |
| Kèm lý lẽ / lời khai của người làm | **9/76** | ✘ trái soát mù OmniHub; lý lẽ có thể *neo* người soát (mức neo **chưa đo**, 3 bài không đo biến này) |
| Người soát khác họ model với người làm | **0/76** (subagent không đặt `model` ⇒ dùng model của phiên [SUY RA]) | OmniHub dùng Gemini cho soát mù, nhưng tự ghi hiệu quả là **chưa đo** |
| Nhãn "người làm khác bạn" | có ở nhiều lượt | theo Chae 2026, Claude Opus 4.7 với nhãn "khác": −0,023 (không ý nghĩa) ⇒ rủi ro thấp [1 bài, tác vụ khác, bản model khác] |

**Mới nghi — kèm cách kiểm:**
- (a) **ĐÃ KIỂM** (đọc 14 transcript subagent, lọc lời gọi `Write` / `Edit`): mọi lần ghi đều vào **tệp báo cáo của chính lượt đó** (`CHAM-*.md`, `A-LUONG-HOI.md`, `B-DU-LIEU-VAN-HANH.md`, `BAO-CAO.md`, `chay.py` / `tom-tat.py` trong thư mục lượt chạy) hoặc bản sao trong `/tmp`, cộng ghi thêm vào sổ đăng ký holdout. **0 lần `Write` / `Edit` vào bộ câu, đáp án chuẩn hay mã của cây thật.** Lệnh Bash lọc bằng regex còn nhiễu (bắt cả `>=` trong python) ⇒ phần Bash **chưa kết luận tuyệt đối**. ⇒ Vi phạm là ở **quyền** (có thể sửa), chưa thấy **hành vi** sửa sai chỗ.
- (b) **ĐÃ KIỂM** (lấy `KET-LUAN` cuối cùng trong từng transcript subagent): **có kèm lý lẽ: ĐẠT 2 / KHÔNG ĐẠT 7** (22 %); **không kèm: ĐẠT 24 / KHÔNG ĐẠT 29** (45 %), 14 lượt không thấy kết luận. ⇒ **Không thấy dấu hiệu lý lẽ làm người soát dễ dãi**, thậm chí ngược lại. Nhưng n = 9, và nhóm có lý lẽ là các lượt soát lại sau sửa, việc khó hơn ⇒ chỉ là tương quan, không kết luận nhân quả. Luật soát mù vẫn nên áp vì lý do nguyên tắc (S2), không vì số này.
- (c) **A/B của EAIS:** cả hai nhánh do cùng một model bot sinh. Nếu model đó không phải Claude thì tự ưu ái **không làm lệch phép so sánh giữa 2 nhánh**. Rủi ro chỉ có khi một bên do Claude viết, ví dụ đáp án chuẩn do Claude soạn. *Kiểm:* ghi họ model của bot và của đáp án chuẩn vào đầu mỗi tệp chấm. Hiện **chưa ghi**.

### 14.6 Đề xuất — xếp từ rẻ đến đắt (ĐỀ XUẤT, chờ chủ dự án; theo luật "sửa ở tầng cao nhất" thì chỗ đặt là skill / khuôn prompt soát, không vá từng lượt)
| # | việc | chặn kiểu hỏng | chi phí |
|---|---|---|---|
| 1 | **Khuôn prompt soát mù:** chỉ đưa đề + tệp / diff + lệnh tái lập; **cấm** kèm lý lẽ / lời khai của người làm; không nêu ai làm | thông tin tác giả neo người soát (S2) | 0 code; sửa skill / khuôn |
| 2 | **Người chấm luôn chỉ đọc** (`Plan`); cần ghi kết quả thì in ra, điều phối ghi tệp | người chấm tự chữa rồi tự khen | 0 |
| 3 | Mỗi tệp chấm **ghi họ model** của người làm / bot / đáp án chuẩn / người chấm | không biết lệch đến từ đâu | 1 dòng |
| 4 | **Đo sức bắt lỗi của người soát bằng lỗi cài sẵn** (OmniHub P6): mỗi đợt cài N lỗi đã biết; báo tỉ lệ bắt theo họ người soát, so với grader code | đo thiên vị đúng cách (S1, S6) thay vì đoán | nhỏ |
| 5 | Có grader tất định (test, đột biến, rc) thì dùng nó; LLM-judge bắt **lập luận trước khi phán** + lối `UNKNOWN` | ưu ái có hại ở ca sai (S3, S4) | nhỏ |
| 6 | Khi đã đo (4) cho thấy cần: **người soát khác họ** — báo trước bên thứ ba, dữ liệu ra ngoài, theo luật | cùng họ sai giống nhau | vừa, phải được đồng ý |

### 14.7 Nguồn và chưa làm
- [GỐC] arxiv.org/abs/2404.13076 + arxiv.org/html/2404.13076v1 (đọc theo 3 đoạn) · arxiv.org/abs/2504.03846v3 (abstract) · aclanthology.org/2026.findings-emnlp.1571.pdf (tr. 1–9).
- [TÓM] arxiv.org/abs/2410.21819 (Wataoka) · số LSPR / tương quan của Chen 2025 · Roytburg 2026, Saraf 2025, Koo 2023 (chỉ biết qua phần dẫn).
- **Đã lấp (05/11 tối, lượt 2):**
  - mở PDF gốc 2404.13076 (21 trang, `pdftotext`), xác nhận Bảng 6–9 + câu ở phần mở đầu;
  - đọc thân Chen 2025 (100k / 159k ký tự);
  - đọc abs Wataoka;
  - đọc phần giới hạn của Chae 2026 (tr. 10): chỉ tiếng Anh; dùng **nhãn tường minh**, còn dấu hiệu ngầm ngoài đời (văn phong, giao diện) **chưa xét**; rubric 4 trục **chưa đối chiếu người**; một miền chính + một lần lặp lại;
  - chạy kiểm (a)(b) ở 14.5.
- **Còn lại:**
  - (c) chưa ghi họ model của bot / đáp án chuẩn trong các tệp chấm cũ — phải mở từng lượt, để dành khi mở lại case KO;
  - phụ lục Chae (bảng theo từng judge × tiêu chí) chưa đọc;
  - 59k ký tự cuối của Chen (phụ lục H) chưa đọc;
  - **chưa soát độc lập.**
