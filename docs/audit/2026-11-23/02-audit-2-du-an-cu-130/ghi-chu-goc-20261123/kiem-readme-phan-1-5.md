# Kiểm chứng README `audit-ai-flow-enterprise`, Phần I–V (dòng 1–336)

- Ngày kiểm: 23/11/2026. Tệp được kiểm: `/home/luannt/application/opensource/audit-ai-flow-enterprise/README.md`, chỉ đọc, dòng 1–336.
- Vân tay tệp được kiểm: sha256 trước khi kiểm là `7bc05a9c2e0f05dc6991c506fa7df67198f2ac65c5a304a8e11fa3529c35b292`. Lệnh kiểm lại ở mục 6.
- Bên thứ ba đã dùng: chỉ web search và web fetch, với truy vấn chung chung. Không gửi đi nội dung nào của các tệp riêng.

## 0. Kết luận nhanh

**Đếm theo phán quyết** (88 khẳng định ở bảng mục 2; đếm bằng lệnh ở mục 6):

| Phán quyết | Số khẳng định |
|---|---|
| SUPPORTED | 9 |
| PARTLY | 36 |
| WRONG | 15 |
| UNVERIFIABLE | 5 |
| OPINION-REASONABLE | 16 |
| OPINION-MISLEADING | 7 |
| **Tổng** | **88** |

Hướng kiến trúc chung của tài liệu là đúng: để code giữ sự thật, chuẩn hoá đơn vị bằng code, dùng nguồn chuẩn duy nhất, giới hạn quyết định trong tập lựa chọn đóng, lấy báo cáo bằng template hoặc tool. Phần sai nằm ở các cơ chế và các con số được dùng để biện minh cho hướng đó.

**Năm chỗ cần sửa gấp nhất**

1. **Jev và Kev không "tất định", và xác suất 0,95 không có nghĩa là đúng 95%.**
   - Chủ máy đã đo Jev: trên cùng một câu, xác suất dao động 0,43–0,53 quanh ngưỡng 0,5, và 3/132 câu bị lật nhãn.
   - Trên router của EAIS, luật tất định B1 đạt 23/30 mà không gọi model lần nào, còn Jev đạt 24/30. Phán quyết của thí nghiệm là STOP.
   - Chính README của Kev viết "Check a threshold on your own data", và thừa nhận đổi thứ tự phương án có thể đổi đáp án.
   - "Pointer Head của Jev" là suy đoán của một blog bên ngoài. Tác giả blog tự viết: "Neither result is decisive".
   - Mẫu JSON trong README sai định dạng thật của API: `questions` phải là map chứ không phải mảng, phương án nằm trong `criteria`, và kết quả trả về nằm trong `answers`.
2. **Cổng `SUM(rows) == Total` không cho được "100%", và con số "~95% của LlamaParse" không có nguồn.**
   - Phép thử ở mục 6 cho thấy cổng này để lọt hai lỗi: lệch 1.000 lần đồng loạt ở mọi ô (đúng lớp lỗi "4k" mà README nêu), và hai dòng bị gán nhầm số của nhau.
   - Dùng chính cổng này để đo "Ingestion Accuracy" là phép đo vòng tròn.
   - Tài liệu của LlamaParse không công bố con số chính xác nào. Các benchmark cho kết quả từ khoảng 35% tới 96%, phần lớn do chính hãng hoặc đối thủ tự đo, và không bộ nào tách riêng bảng không kẻ khung.
3. **README mô tả MoE sai cơ chế, và tự mâu thuẫn ở phần Tinker.**
   - Expert là khối FFN nằm trong từng layer. Router chọn expert cho từng token ở từng layer. Không có "ông bác sĩ" hay "ông luật sư" nào bên trong model.
   - Mixtral không thấy expert chuyên theo chủ đề: cách chọn expert "more aligned with the syntax rather than the domain".
   - Bằng chứng nhân quả "định tuyến MoE gây bịa" mới chỉ có một paper năm 2026, mức cải thiện khoảng 3,1%.
   - README khuyên dùng Tinker để tránh lỗi MoE, nhưng chính Tinker ra mắt với Qwen-235B-A22B, và Inkling là MoE 975B tổng tham số, 41B tham số hoạt động.
4. **Một số "chốt khoá" của README không khoá được gì.**
   - Semantic cache không đúng "100%": độ tương đồng trung bình của hit đúng là 0,84, của hit sai là 0,85.
   - Cosine "≥ 95%" không phải là "95% đúng ý".
   - Tài liệu dùng hai ngưỡng cố định khác nhau, 0,92 và 0,90, và không ngưỡng nào được suy từ tỉ lệ chi phí giữa trả lời sai và chuyển người.
   - Temperature 0 không khoá được đầu ra: 1.000 lần gọi vẫn cho 80 bản khác nhau. Anthropic còn gỡ hẳn tham số `temperature` từ API version `2026-10-21`.
5. **Hai tiêu chí của Cổng 4 không kiểm được.**
   - "Hallucination 0%" và "Ingestion 100%" không chứng minh được. Tiêu chí đo được có dạng: 0 lỗi trên ít nhất 299 ca chấm mù cho mỗi nhánh thì kết luận được lỗi ≤ 1% với tin cậy 95%.
   - Golden set 100–200 câu chỉ phát hiện được chênh lệch khoảng 10 điểm.
   - Các cổng thiếu hẳn hai lớp lỗi đắt nhất trong số đo của chủ máy: từ chối oan (39/145 câu) và hỏng âm thầm (khoảng 13 giờ không ai biết).

## 1. Cách đọc

**Phán quyết.** Giữ nguyên nhãn tiếng Anh theo yêu cầu:

| Nhãn | Nghĩa |
|---|---|
| SUPPORTED | Bằng chứng xác nhận đúng như README viết |
| WRONG | Bằng chứng bác bỏ khẳng định, hoặc README tự mâu thuẫn |
| PARTLY | Đúng một phần: lệch cơ chế, lệch con số hoặc nói quá |
| UNVERIFIABLE | Không có nguồn công khai, hoặc chỉ là dữ kiện riêng. Bảng ghi kèm cách kiểm |
| OPINION-REASONABLE | Ý kiến khớp bằng chứng và thực hành tốt |
| OPINION-MISLEADING | Ý kiến dẫn tới thiết kế sai, hoặc trái số đo đã có |

**Loại khẳng định:** fact, number, product claim, opinion, analogy.

**Mức đọc nguồn:**

| Nhãn | Nghĩa |
|---|---|
| [read in full] | Đã mở trang hoặc tệp gốc |
| [abstract only] | Chỉ mở trang abstract của paper. Đây là trường hợp riêng của [read in full], ghi rõ để khỏi hiểu là đã đọc toàn văn |
| [search snippet only] | Chỉ thấy đoạn trích của công cụ tìm kiếm. **Số đi kèm chưa xác minh** |
| [qua báo cáo cục bộ] | Số lấy từ hai báo cáo viết hôm nay trên máy. Nhãn đọc gốc của báo cáo được giữ nguyên |
| [tệp cục bộ] | Đọc trực tiếp tệp trên máy |
| [chủ máy đo] | Số đo của chủ máy, ghi trong notes |
| [repo tự báo] | Số do chính repo hoặc hãng công bố. Tôi chưa chạy lại |
| [đo 23/11] | Lệnh tôi chạy trong phiên này, tái lập được ở mục 6 |
| SL | Suy luận của tôi, không có nguồn riêng |

Về độ tin của trích dẫn web:
- Trang mở bằng web fetch được một model nhỏ trích ý, nên trích dẫn có thể lệch.
- Ba nguồn tôi tự trích nguyên văn bằng `pdftotext` hoặc đọc dạng thô: Mixtral, MIT NANDA và trang Tools của spec MCP.
- Kev được đọc từ bản clone cục bộ `jaredpalmer/kev` tại commit `2074cc4` (22/10/2026), đối chiếu với trang GitHub công khai ngày 23/11/2026.

## 2. Bảng từng khẳng định

### Phần I: Giải ảo AI (dòng 3–43)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 1 | 3 | "LLM chỉ là một mô hình thống kê xác suất (Statistical Model) nằm ở lõi giữa (~15–20% hệ thống)" | number | UNVERIFIABLE | README không dẫn nguồn. Phiên này không tìm thấy nghiên cứu nào đo tỉ lệ này | "Phần quyết định độ tin nằm ngoài model, nhưng tỉ lệ tuỳ từng hệ. Hãy đo bằng lỗi và chi phí theo từng tầng của chính dự án, đừng nêu một con số chung." |
| 2 | 3 | "giải quyết 2 bài toán tử huyệt: Tính bất định (Non-deterministic) và Ảo giác (Hallucination)" | opinion | OPINION-MISLEADING | Số đo của chủ máy: EAIS có 0 câu bịa ở 3/4 bộ đo. Lỗi đắt nhất lại là cấu hình (12/16 vai ACL không có trong `policy.yaml`), từ chối oan (39/145 câu) và hỏng âm thầm (khoảng 13 giờ). Nguồn: ai-doanh-nghiep-do-tin-cay-luong-chuan §2 [tệp cục bộ · chủ máy đo] | "Có bốn lớp lỗi phải đo: quyền và cấu hình, im sai (từ chối oan), hỏng âm thầm, rồi mới tới bịa và dao động." |
| 3 | 23 | "Blockchain chỉ là một Database phân tán rất đặc biệt" | analogy | OPINION-REASONABLE | SL | "Đó là sổ cái chỉ ghi thêm (append-only), nhân bản trên nhiều node, có cơ chế đồng thuận chịu lỗi. Chỉ đáng dùng khi các bên không tin một người quản trị chung." |
| 4 | 23 | "không thể lưu trực tiếp âm thanh/hình ảnh dung lượng lớn" | fact | PARTLY | Bitcoin Ordinals: một ảnh gần 4 MB đã được inscribe vào tháng 02/2023, ở block 774.628. Nguồn: The Block; CoinMarketCap Academy [search snippet only] | "Lưu được, nhưng rất đắt và bị nhân bản trên mọi node. Thực hành chuẩn là để hash on-chain, tệp off-chain." |
| 5 | 23 | "mọi thao tác ghi/cập nhật (`update`) đều phải trả phí (`gas`)" | fact | PARTLY | Hyperledger Fabric (chuỗi permissioned) không có khái niệm gas. Nguồn: Espeo; bài VerifyMed 2.0 trên ScienceDirect [search snippet only] | "Đúng với chuỗi công khai kiểu EVM/SVM. Chuỗi permissioned không thu phí giao dịch; chi phí dời sang vận hành node. Và blockchain không có 'update', chỉ có giao dịch mới." |
| 6 | 24 | "thực chất là mạch cảm biến và thuật toán điều khiển đã có từ hàng chục năm trước"; "không tiết kiệm điện hơn" | fact | PARTLY | Máy giặt fuzzy-logic "Aisaigo Day Fuzzy" NA-F50Y5 của Matsushita bán từ năm 1990. Nguồn: kho Đại học Kyushu; Springer [search snippet only]. Vế "không giảm giá, không tiết kiệm điện" không có số đo | "AI-washing có thật. Nhưng nói 'không tiết kiệm điện' thì phải đo từng sản phẩm." |
| 7 | 25 | "chỉ khoảng ~5% dự án AI doanh nghiệp thực sự chạy được trên Production ... 95% còn lại thất bại vì coi AI là cây đũa thần" | number | PARTLY | MIT NANDA, "The GenAI Divide" (07/2025). Bìa ghi "Preliminary Findings". Nguyên văn: "95% of organizations are getting zero return"; "only 5% of custom enterprise AI tools reach production". Mẫu gồm 52 tổ chức, 153 lãnh đạo và hơn 300 sáng kiến công khai, thu từ 01 đến 06/2025. Báo cáo tự ghi "directionally accurate based on individual interviews". Nguyên nhân chính được nêu là "the learning gap" [read in full: các đoạn tóm tắt, 3.2, 4 và mục giới hạn, trên bản PDF mirror] | "Đây là báo cáo sơ bộ, chưa bình duyệt, không phải 'thống kê tại Mỹ'. Đơn vị đếm là tổ chức hoặc pilot có tác động P&L đo được. Nguyên nhân họ nêu là công cụ không học được và không khớp quy trình, không phải 'coi AI là đũa thần'." |
| 8 | 32 | "Thử nghiệm Ring Topology, Star Topology, dùng Hub ... Chuẩn hóa hoàn toàn về TCP/IP, Switch, Ethernet" | analogy | PARTLY | 10BASE-T (IEEE 802.3i, duyệt 28/09/1990) đi dây hình sao. Token Ring cũng đi dây vật lý hình sao qua bộ MAU; chuẩn 802.5 bị rút năm 2008 [search snippet only] | "Hình sao không thua: Ethernet chuyển mạch chính là hình sao. Ethernet thắng Token Ring và FDDI ở tầng liên kết; TCP/IP thắng OSI và IPX ở tầng mạng. Đó là hai cuộc đua khác nhau." |
| 9 | 33 | "Phải bỏ 40 USD mua phần mềm Netscape Navigator để duyệt web" | number | PARTLY | Thông cáo ngày 15/12/1994: $39 cho một người dùng thương mại; miễn phí cho giáo dục, tổ chức phi lợi nhuận và dùng thử. Nguồn: bản lưu thông cáo trên www-talk; hồ sơ DOJ [search snippet only] | "$39 với người dùng thương mại. Sinh viên và người dùng thử tải về miễn phí." |
| 10 | 33 | "thời kỳ loạn chuẩn của Adobe Flash, ActiveX ... chuẩn hóa toàn cầu về HTML5 / CSS / JS" | fact | SUPPORTED | Adobe cho Flash hết hạn ngày 31/12/2020, chặn nội dung Flash từ 12/01/2021 và khuyên chuyển sang HTML5, WebGL, WebAssembly. Microsoft cho IE11 nghỉ hưu ngày 15/06/2022 (Windows blog 19/05/2021) [search snippet only] | — |
| 11 | 34 | "Kỹ sư chỉ việc chọn đúng mảnh ghép" | opinion | OPINION-REASONABLE | SL | "Các mảnh ghép đã chuẩn, nhưng queue và cache vẫn chỉ mở khi số đo đòi (luật capability gate của EAIS, AGENTS.md §19)." |
| 12 | 35 | "Đang kết tinh thành chuẩn công nghiệp rõ ràng: Data Digestion → Deterministic Router (`Jev`/`Kev`) → ... → Domain Expert Fine-tuning (`Tinker`)" | opinion | OPINION-MISLEADING | MCP đã được chuyển cho Agentic AI Foundation thuộc Linux Foundation ngày 09/12/2025 [search snippet only]. Jev là model hosted của một công ty, "not fine-tuned or LoRA-adapted with customer data" (docs.typesafe.ai/models) [read in full]. Kev là một repo Apache-2.0 của một cá nhân [read in full]. Tinker là API của một hãng [read in full] | "Trong chuỗi này chỉ MCP là chuẩn đa hãng. Ba tên còn lại là sản phẩm riêng lẻ. Hãy gọi đúng tên lớp năng lực (decision classifier, fine-tuning service), đừng gọi tên sản phẩm là chuẩn." |
| 13 | 35 | "MCP (Model Context Protocol của Anthropic)" | fact | PARTLY | Anthropic khởi xướng MCP, rồi chuyển cho AAIF ngày 09/12/2025 [search snippet only]. Spec hiện hành là bản 2026-07-28 trên modelcontextprotocol.io [read in full] | "Do Anthropic khởi xướng, nay do AAIF/Linux Foundation quản trị. Nên ghi kèm phiên bản spec." |
| 14 | 40 | "Nếu AI cắt lệch 1–2 chữ ... Không chết ai, không mất tiền" | opinion | OPINION-REASONABLE | Ngoại lệ đáng nhớ: bot MyCity của New York tư vấn trái luật dù trang có dòng cảnh báo (The Markup, 29/03/2024) [read in full · qua báo cáo cục bộ] | "Phân loại theo hậu quả, không theo loại nội dung. Nội dung 'marketing' đăng công khai vẫn có thể mang rủi ro pháp lý." |
| 15 | 43 | "đơn vị làm kỹ thuật phải ký SLA ... cam kết tỷ lệ uptime và ngưỡng độ chính xác tối thiểu" | opinion | OPINION-REASONABLE | Để cam kết được: 0 lỗi trên 299 ca chấm mù thì kết luận được lỗi ≤ 1% với tin cậy 95%. Nguồn: ai-doanh-nghiep-do-tin-cay, mục 30 [tệp cục bộ · tự tính lại 23/11] | "Cam kết độ chính xác phải đi kèm định nghĩa phép đo, cỡ mẫu, phạm vi nhánh và độ phủ (tỉ lệ câu được trả lời)." |
| 16 | 43 | "con AI không đi tù và không đền tiền — người kỹ sư / công ty triển khai hệ thống phải chịu trách nhiệm pháp lý" | fact | PARTLY | Moffatt v. Air Canada (14/02/2024): công ty triển khai bot chịu trách nhiệm. Toà viết "It makes no difference whether the information comes from a static page or a chatbot" [read in full · qua báo cáo cục bộ]. Luật AI 134/2025 đặt nghĩa vụ lên nhà cung cấp và bên triển khai [bản dịch · qua báo cáo cục bộ] | "Pháp nhân triển khai chịu trách nhiệm trước khách; phần chia với nhà thầu do hợp đồng quy định. Cá nhân kỹ sư không mặc định phải chịu." |

### Phần II: Bản chất toán học và ba "tử huyệt" (dòng 49–87)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 17 | 49 | "bản chất cốt lõi của LLM vẫn không đổi: Nó là một Mô hình Thống kê Xác suất (Statistical Model)" | opinion | OPINION-REASONABLE | Anthropic (27/03/2025): khi cộng số, Claude "employs multiple computational paths that work in parallel". Tức là model có tính toán bên trong, nhưng lời nó tự kể về cách tính không đáng tin [read in full] | "Model là một phân phối xác suất có điều kiện, có hậu huấn luyện. Bên trong có tính toán thật nhưng không kiểm được từ ngoài, nên con số phải tính ngoài model." |
| 18 | 53 | "nếu một dữ kiện ... đạt '95% có vẻ là đúng ý A' ..., mệnh đề `if` truyền thống vẫn đánh giá là `False`" | fact | PARTLY | Đúng với phép so `==` trên chuỗi thô. Phần mềm cổ điển còn có chuẩn hoá, regex, edit distance, BM25. Ví dụ BM25 đạt MRR@10 51,53 trên Legal Zalo 21, so với 64,43 của BGE-M3 (arXiv 2412.00657) [read in full · qua báo cáo cục bộ] | "`if` trên chuỗi thô thì trượt. Chuẩn hoá cộng truy hồi lexical đã xử lý được phần lớn biến thể trước khi cần tới embedding." |
| 19 | 55 | "máy tính lần đầu tiên xử lý được vùng xám" | fact | WRONG | Fuzzy logic đã vào máy giặt bán đại trà năm 1990 (xem dòng 6) [search snippet only]. Ở câu hỏi về thực thể, BM25 đạt 71,2 so với 49,7 của DPR (EntityQuestions) [read in full · qua báo cáo cục bộ] | "Vùng xám đã được xử lý bằng fuzzy logic, IR xác suất và edit distance từ hàng chục năm. Embedding chỉ thêm một cách đo ngữ nghĩa." |
| 20 | 55 | "Nếu độ tương đồng ngữ nghĩa ≥ 95%, hãy coi như là True và kích hoạt hành động" | fact | WRONG | vCache (arXiv 2502.03771): độ tương đồng trung bình của hit đúng là 0,84, của hit sai là 0,85; ngưỡng tĩnh 0,99 vẫn lỗi 1,7–2,5% [read in full · qua báo cáo cục bộ]. Aurelio: trước khi hiệu chỉnh, điểm thô của mọi router lệch 0,15–0,33 [search snippet only] | "Cosine không phải phần trăm 'đúng ý'. Ngưỡng phải hiệu chỉnh riêng cho từng model embedding trên tập có nhãn. Và không ngưỡng nào tách được 'đơn 123' với 'đơn 124'." |
| 21 | 56 | "hỏi 'Doanh thu năm 2026 là bao nhiêu?' mà 100 lần ra 100 con số khác nhau" | fact | PARTLY | Thinking Machines (10/09/2025): gọi 1.000 lần ở T=0 ra 80 bản khác nhau; 102 token đầu giống hệt, sau đó tách thành 992 và 8 lần [read in full · qua báo cáo cục bộ]. Truy hồi trên cùng một index cho cùng kết quả; dao động sinh ra ở bước sinh chữ | "Dao động có thật nhưng ít hơn nhiều so với '100/100', và đến từ bước sinh chứ không từ semantic search. Số doanh thu phải lấy từ tool." |
| 22 | 80 | "Grok được train nặng trên dữ liệu mạng xã hội X (Twitter)" | fact | PARTLY | DPC Ireland mở điều tra ngày 11/04/2025 về việc dùng "personal data comprised in publicly-accessible posts ... for the purposes of training ... Grok" [read in full]. Tỉ trọng dữ liệu X trong tập huấn luyện không được công bố | "X có dùng bài đăng công khai để train Grok. Chữ 'nặng' thì không kiểm được." |
| 23 | 80 | "khi ép nó xử lý văn bản hành chính/tài chính chuẩn mực (formal) sẽ phát sinh độ lệch" | product claim | UNVERIFIABLE | Không có số đo nào | "Cách kiểm: dùng cùng một bộ văn bản hành chính tiếng Việt, chạy ít nhất 3 lượt, so Grok với hai model khác, chấm mù." |
| 24 | 81 | "Khi bị nén chung vào một hệ Vector Embedding tổng quát ... không còn giữ được độ chính xác chuyên sâu của ngành hẹp" | fact | PARTLY | Fine-tune embedding cho luật Việt nâng MRR@10 trên TVPL từ 32,68 lên 74,61, nhưng ngoài miền (Zalo QA) lại tụt từ 76,69 xuống 70,34 (arXiv 2412.00657). Đổi embedding tạo khác biệt 7,44% F1, lớn hơn đổi chunker (arXiv 2410.13070) [read in full · qua báo cáo cục bộ] | "Đo Recall@k trên corpus của ngành. Nếu thiếu thì fine-tune embedding theo miền, và giữ model gốc làm một nhánh." |
| 25 | 64 | "Ép vào Vector Space chung → Mất quan hệ toán học (Total != SUM)" | fact | WRONG | Lỗi SUM/Total là lỗi parse và biểu diễn bảng. Uber Genie mất cấu trúc bảng ở bước loader; ragbot v1 xoá header bảng ở bước làm sạch. Nguồn: rag-luong-chunking-agentic; rag-va-llm §1 [tệp cục bộ] | "Quan hệ cộng dọc mất ở bước parse hoặc chunk, không phải do 'vector space chuyên ngành'. Giữ bảng nguyên khối và tính bằng code." |
| 26 | 83 | "bên trong một model lớn chứa hàng chục Expert Models nhỏ hơn, nối với nhau qua nhiều nhánh đường dẫn" | fact | WRONG | Mixtral (arXiv 2401.04088, 08/01/2024): "each layer is composed of 8 feedforward blocks (i.e. experts)... a router network selects two experts", cho mỗi token ở mỗi layer [read in full] | "Expert là khối FFN bên trong từng layer, không phải model con. Mỗi token được định tuyến lại ở mỗi layer. Các model đóng (Claude, GPT) không công bố có dùng MoE hay không." |
| 27 | 84 | "Nếu nó rẽ sai chỉ một nhánh ngay từ đầu, hệ quả giống hệt như bắt một ông Bác sĩ trả lời câu hỏi về Luật" | fact | PARTLY | Mixtral, mục Routing analysis: "we do not observe obvious patterns in the assignment of experts based on the topic"; cách chọn "more aligned with the syntax rather than the domain" [read in full]. Bằng chứng nhân quả duy nhất tìm được là CoR (arXiv 2604.14246, 15/04/2026, ACL 2026): định tuyến top-k tĩnh để các expert giữ kiến thức hiếm "dormant"; sửa định tuyến tăng độ đúng sự thật 3,1% [abstract only]. MoE còn bị nghi là một nguồn dao động khi phục vụ theo batch (blog 152334H, 05/08/2023, tác giả tự gọi là giả thuyết) [search snippet only] | "Bên trong MoE không có 'bác sĩ' hay 'luật sư'; định tuyến diễn ra theo token. Có bằng chứng mới, mức nhỏ (khoảng 3%), rằng top-k bỏ sót kiến thức hiếm. Doanh nghiệp không sửa được router bên trong model đóng; việc của mình là kiểm đầu ra." |
| 28 | 86 | "Mạng nơ-ron (Neural Network) gồm hàng tỷ nút (nodes) liên kết qua các trọng số" | fact | PARTLY | Mixtral: "47B parameters ... 13B active". Đơn vị đếm là tham số (trọng số), không phải nút [read in full] | "Hàng tỷ tham số, không phải hàng tỷ nút." |
| 29 | 86 | "Đôi khi chỉnh lệch một tham số (hyperparameter) là model từ thông minh biến thành ngô nghê" | opinion | PARTLY | README của Kev: "Fine-tuning can make the base model worse at individual tasks. Date arithmetic was the clearest case" [read in full · repo tự báo]. Interpretability đã giải thích được một phần các mạch bên trong (Anthropic, 27/03/2025) [read in full] | "Câu này trộn hai khái niệm: trọng số (học được) và hyperparameter (người đặt). Hậu huấn luyện có thể làm hỏng một kỹ năng cụ thể, nên phải có bộ hồi quy." |
| 30 | 87 | "Nhiều hãng AI đã cố tình đưa bộ dữ liệu Benchmark vào tập huấn luyện" | fact | PARTLY | GSM1k (arXiv 2405.00332, 01/05/2024): điểm sụt "up to 8%"; "several families of models" overfit có hệ thống; "many models, especially those on the frontier, show minimal signs of overfitting". Paper không khẳng định có chủ ý [abstract only] | "Nhiễm benchmark đã được đo ở một số họ model; chủ ý thì chưa ai chứng minh. Hệ quả vẫn vậy: đánh giá trên câu thật của chính doanh nghiệp." |
| 31 | 87 | "model đạt điểm Benchmark kỷ lục trên giấy tờ, nhưng khi va vào dữ liệu thực tế ... thất bại thảm hại" | opinion | OPINION-REASONABLE | Chủ máy đo: bộ cs100 đạt 73% nhưng câu thật chỉ 14%; Jev "100%" trên 30 task tổng hợp, còn task thật đạt 54–100% [tệp cục bộ · chủ máy đo]. Kev-4B đạt 0,873 trên nguồn đã train, 0,817 trên nguồn mới [read in full · repo tự báo] | Đồng ý. Thêm: tách bộ phát triển và bộ giữ lại, khoá băm bộ câu trước khi chạy. |

### Phần III, Trụ cột 1: nạp và tiêu hoá dữ liệu (dòng 93–160)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 32 | 93 | "Trước khi nghĩ tới chuyện Train hay Fine-tune model, doanh nghiệp bắt buộc phải xây vững 3 trụ cột" | opinion | OPINION-REASONABLE | Báo cáo RAG xếp thứ tự đầu tư: parse → chunk → hybrid → rerank → … [tệp cục bộ]. Với việc nạp kiến thức, RAG thắng fine-tune (arXiv 2312.05934) [abstract only] | Đồng ý. |
| 33 | 140 | "chỗ `4k lít dầu` bị AI hoặc parser hiểu nhầm thành `4 lít dầu` (sai lệch gấp 1.000 lần!)" | fact | SUPPORTED | ai-doanh-nghiep-mindset-va-do.md:31: "4000", "4k", "bốn ngàn" bị nhập thành 4 L [tệp cục bộ · dữ kiện riêng của chủ máy, không có nguồn công khai] | — |
| 34 | 143–144 | "Viết hàm chuẩn hóa tiếng Việt bằng code cứng có Unit Test 100% ... Chốt chặn ngưỡng nghiệp vụ" | opinion | OPINION-REASONABLE | Khớp yếu tố 7 (GIỮ) của báo cáo độ tin cậy. Bỏ dấu tiếng Việt làm macro-F1 sụt 9,51–15,47 điểm (Ha et al.) [read in full · qua báo cáo cục bộ] | "Coverage 100% không có nghĩa là đúng; cần thêm mutation test cho đơn vị và bậc số. '4k' có thể là 4.000 đồng chứ không phải 4.000 lít, nên đơn vị phải lấy từ ngữ cảnh hoặc hỏi lại. Lưu kèm `raw_text`." |
| 35 | 103, 146, 149 | "độ chính xác khi đọc dạng bảng PDF không kẻ khung này cũng chỉ dừng ở ~95%" | number | UNVERIFIABLE | Docs Tables của LlamaParse không công bố con số chính xác nào. Bảng không viền được xử lý bằng `aggressive_table_extraction`, và docs cảnh báo tuỳ chọn này có thể sinh dương tính giả [read in full]. ParseBench (09/04/2026, nhóm LlamaIndex): abstract chỉ có điểm tổng 84,9% [abstract only]. Điểm bảng ở các benchmark khác: 90,7% (ParseBench), 74,6 (RD-TableBench, trong paper Nemotron Parse 1.1), 34,7–47,2% (LongArray, do đối thủ Extend tự đo) [search snippet only]. Không nguồn nào tách riêng bảng không kẻ khung | "Không có 'trần ~95%' nào được công bố. Số dao động theo benchmark và thường do hãng tự đo. Hãy đo trên 50–100 bảng thật của chính doanh nghiệp, chấm từng ô." |
| 36 | 150 | "AI mất hoàn toàn nhận thức về cấu trúc toán học dọc-ngang của bảng" | fact | PARTLY | Hướng đúng: chunk theo element, giữ bảng nguyên khối đạt 53,19% so với 48,23% (Unstructured trên FinanceBench, số do hãng tự đo). Uber Genie: loader làm mất bảng, gây "significant accuracy gaps" [read in full · qua báo cáo cục bộ] | "Không mất 'hoàn toàn' nếu bảng được giữ nguyên khối dưới dạng markdown hoặc HTML. Nhưng phép cộng vẫn phải giao cho code." |
| 37 | 152 | "Dùng Layout Parser (`LlamaParse` với `merge_continued_tables=True` hoặc `Docling`)" | product claim | PARTLY | Tham số có thật ở LlamaParse v2, đường dẫn `output_options.markdown.tables.merge_continued_tables`, thay cho `merge_tables_across_pages_in_markdown` của v1. Công dụng: "Merge a table that spans several pages into one". Tier `fast` "runs no AI model" [read in full] | "Tham số này nối bảng trải qua nhiều trang, không giải bài bảng không viền. Bảng không viền cần `aggressive_table_extraction` và tier từ `cost_effective` trở lên. Docling chưa kiểm trong phiên này." |
| 38 | 156 | "Nếu Khác nhau (tức là đã rơi vào 5% sai số của parser do mất dòng, lệch cột)" | fact | PARTLY | SL: tổng lệch còn có thể do chính báo cáo gốc cộng sai, do làm tròn, hoặc do dòng tổng phụ và dòng ẩn | "Phân loại nguyên nhân lệch (parser, nguồn, làm tròn) trước khi giao cho người sửa." |
| 39 | 156 | "Nhờ cổng này, dữ liệu đã vào trong hệ thống đạt độ chính xác 100% thay vì 95%" | number | WRONG | Phép thử ở mục 6 (lệnh tái lập được). Cổng chặn được ca mất dòng, nhưng cho qua hai ca: đọc "1.200" thành 1,2 ở mọi ô (lệch 1.000 lần, đúng lớp lỗi "4k" của chính README), và gán nhầm số giữa hai dòng. Bảng không có dòng Total thì không áp được cổng [đo 23/11] | "Cổng tổng là điều kiện cần, chưa đủ. Muốn nói tỉ lệ đúng thì chấm tay một mẫu ngẫu nhiên, từng ô: 0 ô sai trên 299 ô thì kết luận được lỗi ≤ 1% với tin cậy 95%." |
| 40 | 160 | "Nếu doanh nghiệp từ chối làm sạch Database và không quy định rõ ... Single Source of Truth, hãy từ chối triển khai AI" | opinion | OPINION-REASONABLE | Khớp yếu tố 5 (GIỮ) và yếu tố 4 (SỬA: không xoá bản hết hạn mà gắn `effective_from`/`effective_to`) của báo cáo độ tin cậy [tệp cục bộ] | "Thu hẹp phạm vi thay vì từ chối: chọn use case đã có nguồn chuẩn. Với khách chỉ có Zalo hay Excel, đối soát là một phần của sản phẩm (chế độ B của EAIS)." |

### Phần III, Trụ cột 2: Router và Classifier (dòng 112, 166–228)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 41 | 166 | "hỏi 100 lần, dù cách hỏi khác nhau, hệ thống vẫn ... trả ra thông tin chính xác tuyệt đối" | opinion | OPINION-MISLEADING | Chỉ đường không sinh chữ (template, SQL/API) mới cho kết quả giống từng byte. Đường phân loại vẫn lật nhãn ở vùng sát ngưỡng. Nguồn: bảng ba loại đường đi trong báo cáo độ tin cậy [tệp cục bộ] | "Hứa ba mức khác nhau: giống từng byte ở đường không sinh chữ; cùng quyết định ngoài dải chết ở đường phân loại; mọi khẳng định truy được về nguồn ở đường sinh tự do." |
| 42 | 172 | "Rule Engine & Semantic Cache ... 100% (~1–5ms)" | number | WRONG | vCache: hit đúng 0,84, hit sai 0,85. CacheAttack: tấn công va chạm cache đạt tỉ lệ hit 86,9%. Yếu tố 9 của báo cáo độ tin cậy: BỎ [read in full · qua báo cáo cục bộ] | "Rule khớp chính xác có precision cao trên những ca khớp, nhưng độ phủ thấp. Semantic cache không đạt 100%; cấm dùng ở nhánh có thực thể, số liệu hay phạm vi quyền." |
| 43 | 173 | "Embedding Semantic Router (VD: Aurelio `semantic-router`) ... ~85% – 90% (~5–15ms)" | number | PARTLY | Aurelio PR #724 (merge 15/10/2026) trên CLINC150 với 15 intent: FastEmbed đạt top-1 97,3%, end-to-end 92,0%, loại câu ngoài phạm vi 82,0%, p50 2,9 ms. Dùng embedding OpenAI thì p50 là 394 ms [read in full · số do hãng tự đo] | "Không có một con số chung: kết quả phụ thuộc bộ intent và việc embedding chạy cục bộ hay qua API. Đo trên câu thật của mình." |
| 44 | 174 | "VD: `Jev` / `jaredpalmer/kev` - System One API" | product claim | PARTLY | Jev: "TypeSafe's flagship model and the first System One model", endpoint `POST /v1/systemone` [read in full]. Kev: "Small Jev-like decision models you can train and run yourself... The API matches TypeSafe's System One" [read in full] | "Đây là hai thứ khác nhau. Jev là dịch vụ đóng của TypeSafe, không fine-tune được. Kev là bản mở, tự host, giấy phép Apache-2.0, chỉ tương thích về API." |
| 45 | 174 | "Dùng mô hình nhỏ (0.8B–9B dựa trên Qwen3.5)" | number | PARTLY | Kev 1.0 có 0.8B, 4B, 9B trên Qwen3.5-*-Base, và thêm 27B trên Qwen3.8-27B [read in full]. Kích thước và nền của Jev không được công bố; blog của Hume đoán "likely using sparse MoE" [read in full] | "Đúng cho ba bản Kev nhỏ, không áp được cho Jev." |
| 46 | 176 | "Giải phẫu kiến trúc Pointer Head của `Jev` / `Kev` (`/v1/systemone`)" | product claim | UNVERIFIABLE | Với Jev: TypeSafe không mô tả kiến trúc bên trong (docs.typesafe.ai/introduction) [read in full]. Kev được thiết kế dựa trên blog "Jev's Architecture Unmasked" (Archer Hume, 17/09/2026). Tác giả blog tự ghi "This is clearly all quite speculative" và "Two readouts fit the evidence... Neither result is decisive" [read in full] | "Pointer Head là kiến trúc của Kev. Với Jev, đó chỉ là suy đoán từ việc thăm dò hộp đen." |
| 47 | 178 | "Pointer Head dùng 2 phép chiếu tuyến tính ... giữa token cuối của câu hỏi và token đóng của từng đáp án" | product claim | SUPPORTED | `kev/model.py:209`: `self.q, self.k = nn.Linear(d, dp), nn.Linear(d, dp)`. README của Kev: "scores each option's `</opt>` hidden state against the question's `<decide>` hidden state" [read in full · clone @2074cc4]. Phán quyết này chỉ áp cho Kev | — |
| 48 | 178 | "trong đúng 1 lượt chạy prefill (single forward pass)" | product claim | PARTLY | README của Kev: Qwen3.5 và 3.8 có lớp Gated DeltaNet bỏ qua attention mask, nên với mọi Kev hiện tại "each question runs as its own row"; state chỉ được tính một lần rồi cache. Server còn có endpoint `/v1/systemone/separate` [read in full] | "Tính state một lượt, rồi mỗi câu hỏi chạy một hàng riêng. Không phải một forward duy nhất cho mọi câu hỏi." |
| 49 | 174 | "Tất định (Deterministic) theo ngưỡng xác suất đã hiệu chỉnh" | fact | WRONG | Chủ máy đo Jev ngày 24/10: cùng một câu, xác suất dao động 0,43–0,53 quanh ngưỡng 0,5, lật 3/132 câu. Nguồn: rag-va-llm §5 [tệp cục bộ · chủ máy đo]. README của Kev: "Changing option order can change an answer"; xác suất của bản 27B khi phục vụ ở bf16 lệch tới 0,022 so với đường đánh giá fp32 [read in full · repo tự báo] | "Đầu ra là tập đóng (closed-set), không phải tất định. Tính tất định nằm ở code bọc quanh: ngưỡng do app giữ, có dải chết, có ba vùng." |
| 50 | 174 | "Không bao giờ bịa ra nhãn ngoài danh sách" | product claim | SUPPORTED | Pointer head chỉ chấm điểm các phương án được gửi vào (`kev/model.py:216–217`). Jev: "No text generation, no parsing" [read in full]. Lưu ý: với câu hỏi không thể biết đáp án, Jev vẫn trả lời với độ tin ≥ 0,9 ở 9% số câu (Kev-9B: 0%) [read in full · repo tự báo] | "Không bịa nhãn, nhưng vẫn bị ép phải chọn. Luôn thêm phương án 'khác' hoặc 'không đủ thông tin'." |
| 51 | 179 | "Khi model trả về `0.95`, nghĩa là độ tin cậy thực tế đạt 95%" | fact | WRONG | README của Kev: hiệu chỉnh chỉ là một nhiệt độ duy nhất, fit trên tập dev; Kev-9B vẫn đặt ≥ 0,9 vào đáp án sai ở 2,4% câu thuộc nguồn mới (Jev: 3,7%); và "Check a threshold on your own data before you rely on it" [read in full]. Chủ máy đo: một model nói 0,90, model khác hỏi cùng ý chỉ 0,63 (rag-va-llm §5) [tệp cục bộ] | "Hiệu chỉnh là tính chất trung bình trên một phân phối dữ liệu. Phải đo lại reliability diagram và ECE trên dữ liệu tiếng Việt của chính mình." |
| 52 | 174 | "Trái tim điều hướng của Enterprise" | opinion | OPINION-MISLEADING | Chủ máy đo trên EAIS (64 câu soạn mù, khoá băm trước): luật B1 đạt 23/30 với 0 lời gọi model, Jev 24/30, B1 rồi Jev 25/30, phán quyết STOP. Dùng Jev thay rerank: 27/36 so với 31/36, phán quyết REJECT. Nguồn: rag-va-llm §5 [tệp cục bộ · chủ máy đo] | "Thứ tự nên là: luật trước, rồi encoder fine-tune, rồi LLM hoặc Jev cho ca ngoài phạm vi. Model chỉ được vào khi giảm được ít nhất 30% lỗi so với luật." |
| 53 | 180 | "Nhờ cơ chế Attention Mask cô lập, trong 1 lần gọi API ... `choice`, `noul`, `score`" | product claim | PARTLY | Một request trộn được nhiều loại câu hỏi: TypeSafe viết "Any mix of question types can go in a single request" [read in full]. Jev 1.14 có thêm loại `Box` [read in full]. Cô lập bằng mask chỉ áp cho nền attention-only; Kev hiện tại cô lập bằng cách cho mỗi câu một hàng riêng [read in full] | — |
| 54 | 183–206 | `"questions": [ { "id": "route_target", "type": "choice", "options": [...] } ]` | product claim | WRONG | `kev/api.py:46`: `questions: dict[str, Question]`. Phương án nằm trong `criteria` (dict với choice, list với score; `api.py:20–37`). Ví dụ curl của Kev dùng map theo id [read in full]. Việc server sẽ trả lỗi 422 là suy từ kiểu Pydantic, CHƯA ĐO | "Đổi thành map theo id, ví dụ `"route_target": {"type": "choice", "instructions": ..., "criteria": {...}}`." |
| 55 | 209–223 | `"decisions": {... "needs_generative_ai": { "true": 0.04, "false": 0.96 } ...}` | product claim | WRONG | Kev trả về trong `answers`. Câu noul trả một số duy nhất (`"noul": 0.93`). Câu choice trả `choice`, `confidence`, `probabilities`. Câu score trả `score` (giá trị kỳ vọng), `legend`, `probabilities` [read in full]. TypeSafe: "Noul returns `noul` (0–1)" [read in full] | — |
| 56 | 210 | "Kết quả trả về sau ~25ms" | number | PARTLY | README của Kev (thời gian model, chưa tính HTTP): Kev-4B trên H100 18,1 ms, Kev-9B trên H100 24,0 ms, Kev-4B trên L40S 41,5 ms, Kev-4B trên Apple M5 721 ms [read in full · repo tự báo]. Aurelio đo Jev: p50 257 ms, p95 434 ms [read in full · bên thứ ba tự đo]. TypeSafe công bố 70–500 ms [search snippet only] | "~25 ms là thời gian model trên GPU trung tâm dữ liệu. Thời gian đầu–cuối qua HTTP là hàng trăm mili giây." |
| 57 | 219–228 | `"has_required_params": { "true": 0.93 ...}`, `"financial_critical": 0.70`, cho câu "báo cáo ... quý 3" không có năm | number | WRONG | Ví dụ tự mâu thuẫn với luật ở dòng 228 của chính README: thiếu năm, hoặc `prob < 0.92`, thì phải hỏi lại. Vậy mà dòng 227 cho ca này đi thẳng tới Report Builder [đọc README] | "Ví dụ phải minh hoạ đúng luật của tài liệu: ca này phải ra Clarification ('quý 3 của năm nào?')." |
| 58 | 227 | "điều hướng thẳng sang công cụ phần mềm `Report Builder` ... kết xuất file chuẩn 100%, không để LLM tự viết báo cáo" | opinion | OPINION-REASONABLE | Khớp yếu tố 15 và 18 (GIỮ) của báo cáo độ tin cậy: route template có 0 lời gọi model [tệp cục bộ] | "'100%' ở đây là lặp lại được, chưa phải là đúng. Vẫn phải đo độ đúng của từng trường." |
| 59 | 112, 228, 318 | "độ tự tin dưới ngưỡng cam kết (`prob < 0.92`)" và "≥ 0.90 cho luồng tự động" | number | OPINION-MISLEADING | Tài liệu dùng hai ngưỡng, 0,92 và 0,90. Ngưỡng nên suy từ τ = 1 − C_người/C_sai: được 0,80 khi một câu sai đắt gấp 5 lần một lần chuyển người, 0,90 khi gấp 10, 0,95 khi gấp 20, 0,98 khi gấp 50, và chỉ áp trên điểm đã hiệu chỉnh. Dải chết phải rộng ít nhất bằng biên độ lật đã đo (Jev: 0,10). Nguồn: báo cáo độ tin cậy, mục 13 [tệp cục bộ · tự tính lại 23/11] | "Mỗi nhánh một ngưỡng, có phiếu ghi n, model, ngày. 'Hỏi lại' phải do tín hiệu có cấu trúc kích hoạt (thiếu tham số theo schema), không do điểm thấp." |

### Phần III, Trụ cột 3: Context Builder và MCP (dòng 119–124, 235–253)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 60 | 235 | "Nhiều người hiểu sai RAG là công nghệ AI. Thực chất, RAG là kỹ thuật ... (Context Engineering)" | fact | PARTLY | Lewis et al. (22/05/2020) định nghĩa RAG là "models which combine pre-trained parametric and non-parametric memory", truy cập qua "a pre-trained neural retriever", kèm "fine-tuning recipe" [abstract only]. Chỉ thay retriever tốt hơn đã thêm 14,2 điểm cho agent [read in full · qua báo cáo cục bộ] | "Lắp ghép ngữ cảnh là việc của kỹ thuật phần mềm, nhưng chất lượng RAG phụ thuộc chủ yếu vào các model học được (embedding, reranker), nên phải đo chúng." |
| 61 | 237 | "Context Builder kích hoạt Skill / Tool tạo câu lệnh SQL truy vấn vào Database sạch" | opinion | OPINION-MISLEADING | Nếu hiểu là để LLM viết SQL thì câu này trái với luận điểm tất định của chính tài liệu. Yếu tố 15 (GIỮ) của báo cáo độ tin cậy: LLM chỉ trích tham số ra JSON, code chạy truy vấn cố định, có validator [tệp cục bộ] | "Với số liệu tài chính, dùng truy vấn tham số hoá viết sẵn. Text-to-SQL chỉ dùng để khám phá dữ liệu, có người duyệt." |
| 62 | 240 | "Khi gói Context đã chuẩn xác gần như tuyệt đối (99.9%), lúc đó mới quăng qua cho Model" | number | UNVERIFIABLE | Tài liệu không định nghĩa phép đo cho con số 99,9%. Ngữ cảnh đúng cũng chưa đủ: tóm tắt một văn bản có sẵn vẫn bịa 7–13% (Vectara, 22/10/2026) [read in full · qua báo cáo cục bộ]; model chấp nhận nội dung truy xuất bị cài sai hơn 60% số lần (ClashEval) [abstract only · qua báo cáo cục bộ] | "Kiểm cả đầu ra: câu trích phải khớp chuỗi con của nguồn, và mọi con số trong câu trả lời phải nằm trong tập số của bằng chứng." |
| 63 | 246–248 | "Nhét Full-Text ... Nhỏ – Vừa (1–3 file hợp đồng ...)"; "RAG ... Rất rẻ và nhanh (chỉ gửi ~2.000 token ...)" | opinion | OPINION-REASONABLE | Self-Route: long-context đạt 49,70 so với 37,33 của RAG trên Gemini-1.5-Pro, và RAG k=5 chỉ dùng 17% số token [read in full · qua báo cáo cục bộ]. NoLiMa: 11/13 model tụt dưới 50% mức nền ở 32K token [abstract only · qua báo cáo cục bộ]. Anthropic: kho dưới 200K token có thể bỏ RAG [read in full · qua báo cáo cục bộ] | "Quyết theo bốn biến: độ dài hiệu dụng đo trên chính model đang dùng, loại câu hỏi, chi phí, và ACL. Con số '2.000 token' là tuỳ ý." |
| 64 | 251 | "Mỗi framework (LangChain, Eliza, Computer Use...) tự chế một kiểu nối API riêng" | fact | PARTLY | Spec MCP: lấy cảm hứng từ Language Server Protocol, chuẩn hoá kết nối giữa host, client và server qua JSON-RPC 2.0 [read in full] | "Computer Use là năng lực của model, không phải framework. MCP chuẩn hoá việc khám phá và vận chuyển tool; nó không phát minh ra tool calling." |
| 65 | 251 | "nếu để LLM tự tính `1 + 1` ..., nó sẽ dùng xác suất ngôn ngữ để đoán chứ không tính thật" | fact | PARTLY | Anthropic (27/03/2025): phép cộng dùng "multiple computational paths that work in parallel". Nhưng khi tính cos của một số lớn, Claude "does claim to have run a calculation" trong khi "no evidence at all" [read in full] | "Model có tính bên trong, nhưng không tin được và không kiểm được. Đó mới là lý do phải đưa phép tính ra tool." |
| 66 | 252 | "bọc mọi API nội bộ, Database Query, và Công cụ tính toán (Calculator) thành các đầu cắm tiêu chuẩn có JSON Schema chặt chẽ" | product claim | PARTLY | Spec MCP 2026-07-28: `inputSchema` "MUST be a valid JSON Schema object", còn `outputSchema` là tuỳ chọn. "Servers MUST: Validate all tool inputs; Implement proper access controls". Và "MCP itself cannot enforce these security principles at the protocol level" [read in full] | "Có schema, nhưng 'chặt' tới đâu là do người viết server. Phân quyền (RBAC) không nằm trong giao thức. Bên trong backend của mình, gọi hàm trực tiếp đơn giản hơn; MCP chỉ đáng dùng khi có consumer bên ngoài." |
| 67 | 253 | "Gọi MCP Tool `calculator` (Code thực thi phép toán chính xác 100%)" | fact | PARTLY | Code tính đúng, nhưng LLM vẫn là bên chọn đối số, nên lỗi dời sang bước trích tham số. Báo cáo độ tin cậy ghi "Đúng schema ≠ đúng", và proxy planport từng bỏ qua tham số mà vẫn trả 200 [tệp cục bộ] | "Đo exact-match của từng đối số, không chỉ đo phép tính." |
| 68 | 124 | "LLM diễn đạt kết quả (Temp=0, Bám sát Context)" | fact | WRONG | Ở T=0 vẫn ra 80/1.000 bản khác nhau (Thinking Machines, 10/09/2025). Anthropic gỡ `temperature`, `top_p`, `top_k` từ API version `2026-10-21`, và trả lỗi 400 trên Claude 4.7 trở về sau [read in full · qua báo cáo cục bộ] | "Ghim snapshot và API version, lưu output nguyên văn, kiểm trích dẫn bằng code." |

### Phần IV: Fine-tuning, YOLO, Tinker (dòng 261–282)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 69 | 267–268 | "RAG ... dữ liệu sự thật thay đổi liên tục" / "Fine-tuning ... kỹ năng chuyên môn sâu, quy tắc ngầm của ngành, định dạng đặc thù" | fact | SUPPORTED | Ovadia et al. (10/12/2023): "RAG consistently outperforms it, both for existing knowledge encountered during training and entirely new knowledge" [abstract only] | — |
| 70 | 273 | "Model YOLO pre-trained ... đưa vào camera công trường Việt Nam sẽ nhận diện trượt hàng loạt" | opinion | OPINION-REASONABLE | Tài liệu không có số đo | "Đo trước: mAP của model pre-trained trên 200–500 khung hình gán nhãn từ chính camera đó. Các lớp như mũ bảo hộ, áo phản quang không có trong COCO, nên đằng nào cũng phải train." |
| 71 | 274–277 | "Đưa lên nền tảng ... Roboflow để quy hoạch dataset, gán nhãn, tăng cường dữ liệu ... quản lý phiên bản model" | product claim | SUPPORTED | Roboflow có Annotate, dataset version là "frozen-in-time snapshot", có augmentation và hosted training cho YOLO26, YOLO11, YOLOv12. Nguồn: docs Ultralytics; blog Roboflow [search snippet only] | "Thêm cổng giấy phép. Ultralytics YOLO dùng AGPL-3.0; dùng trong sản phẩm đóng phải mua Enterprise License, 'even if you train your own model' (ultralytics.com/license) [read in full]. Phương án Apache-2.0 là RF-DETR bản N/S/M/L; bản XL/2XL dùng giấy phép PML 1.0 [search snippet only]." |
| 72 | 280 | "Tinker (do Thinking Machines Lab của Mira Murati & John Schulman phát triển)" | fact | SUPPORTED | Bài "Announcing Tinker" ngày 01/10/2025, private beta [read in full]. Murati là nhà sáng lập, Schulman là chief scientist [search snippet only] | — |
| 73 | 280 | "Thay vì phụ thuộc vào các Frontier Model khổng lồ (vừa đắt, vừa đóng, vừa dễ bị lỗi rẽ nhánh MoE)" | opinion | WRONG | Tự mâu thuẫn. Tinker ra mắt với "large mixture-of-experts models such as Qwen-235B-A22B" [read in full]. Inkling (15/07/2026) là "Mixture-of-Experts transformer with 975B total parameters, 41B active" và "available for fine-tuning on Tinker today" [read in full] | "Đi đường Tinker không thoát được MoE. Lý do thật để chọn model open-weight là chi phí, quyền kiểm soát dữ liệu và quyền sửa trọng số." |
| 74 | 281 | "lấy một Base Open-Weight Model (như dòng Inkling, Qwen, Llama) ... LoRA ... `sample()`, `forward_backward()`, `optim_step()`, custom loss/reward" | product claim | SUPPORTED | Docs Tinker: "Tinker implements low-rank adaptation (LoRA) fine-tuning, not full fine-tuning". Các primitive: `forward_backward()`, `optim_step()`, `sample()`, `save_state()`. Hỗ trợ model từ 1B tới hơn 1T tham số, cả dense lẫn MoE [read in full] | "Nên ghi rõ: chỉ hỗ trợ LoRA, và tải được trọng số ra ngoài." |
| 75 | 282 | "Biến một Base Model nhỏ gọn thành một Model Chuyên Gia ..., loại bỏ hoàn toàn sự nhiễu loạn của các nhánh kiến thức không liên quan" | opinion | OPINION-MISLEADING | README của Kev: "Fine-tuning can make the base model worse at individual tasks"; "Knowledge questions are set by the base model" [read in full]. Inkling 975B không thể gọi là "nhỏ gọn". Docs Tinker: "It's not a magic black box" [read in full] | "Fine-tune dạy một hành vi hẹp. Nó không xoá kiến thức thừa, và có thể làm hỏng kỹ năng khác, nên cần bộ hồi quy trước và sau." |
| 76 | 282 | "(... chuyên gia phân loại quyết định kiểu `Jev`/`Kev`)", huấn luyện qua Tinker | product claim | PARTLY | Jev "is not fine-tuned or LoRA-adapted with customer data" [read in full]. Kev fine-tune bằng skill `kev-finetune` chạy trên Modal; `--init_from` nạp cả adapter và pointer head [read in full]. Tinker có huấn luyện được một head không phải LM (như pointer head) hay không: không thấy trong các trang đã đọc, CHƯA ĐO | "Muốn có decision model riêng: fine-tune Kev bằng công cụ của Kev, hoặc fine-tune một encoder tiếng Việt, rồi đo so với luật B1." |

### Phần V: Kinh tế hạ tầng và các cổng (dòng 288–331)

| # | Dòng | Trích (≤25 từ) | Loại | Phán quyết | Bằng chứng (nguồn · ngày · mức đọc) | Chuyên gia sẽ nói |
|---|---|---|---|---|---|---|
| 77 | 288 | "phải nắm rõ các con số kinh tế và hạ tầng ('Talk Intelligently')" | opinion | OPINION-REASONABLE | Nhưng bảng 5.1 ngay sau đó không có con số nào: không giá, không số giờ, không điểm hoà vốn [đọc README] | "Đưa công thức hoà vốn: số giờ GPU mỗi năm nhân giá thuê, so với CAPEX khấu hao cộng điện cộng nhân sự, tính theo mức sử dụng đã đo." |
| 78 | 294 | "CAPEX = 0đ. Trả tiền theo gói hoặc theo lượng Compute Units ... tương ứng với dung lượng Dataset và số giờ train" | fact | PARTLY | FAQ của Colab: dùng compute unit; hết unit thì quay về chính sách miễn phí [read in full]. Giá theo các trang bên thứ ba: Pay As You Go $9,99 cho 100 CU; Pro $9,99/tháng cho 100 CU; Pro+ $49,99/tháng cho 600 CU. Google không công bố giá theo từng loại GPU [search snippet only, chưa xác minh] | "Compute unit tiêu theo loại runtime nhân thời gian chạy, không theo dung lượng dataset." |
| 79 | 295 | "Giai đoạn PoC ... Dataset vừa phải, không bị cấm đưa lên Cloud" | opinion | OPINION-REASONABLE | Colab cấm "media serving, or other web service offerings not related to interactive compute". Với tính năng AI của Colab: "Human reviewers may read ... your prompts". Muốn tài nguyên được bảo đảm thì dùng Colab Enterprise [read in full] | "Colab dành cho thử nghiệm tương tác, không dùng để phục vụ inference. Dữ liệu nhạy cảm thì đi Colab Enterprise hoặc VM cloud trong project của chính doanh nghiệp." |
| 80 | 296 | "Có ngay GPU mạnh (L4, A100, H100) trong vài phút" | fact | PARTLY | FAQ của Colab: "Colab resources are not guaranteed"; loại GPU "vary over time"; GPU cao cấp "subject to availability" [read in full]. H100 chỉ có cho Pro+ từ 08/2026 [search snippet only] | "Colab không cam kết GPU. Cần cam kết thì thuê VM cloud có quota." |
| 81 | 297 | "Giới hạn thời gian chạy liên tục của phiên (session timeout trên Colab)" | fact | SUPPORTED | FAQ: bản miễn phí chạy "at most 12 hours"; Pro+ chạy "up to 24 hours"; có idle timeout [read in full] | — |
| 82 | 294–295 | "mua card GPU RTX 4090 / A6000 / L40S ... Chạy Inference 24/7 ... (như host model `kev-4b` ...)" | product claim | PARTLY | Giấy phép driver GeForce (v. 25/02/2025), mục 2.8: phần mềm GeForce "is not licensed for datacenter deployment" [read in full]. RTX 4090 ra mắt 12/10/2022; RTX 5090 ra mắt 30/01/2025 với giá $1.999 [search snippet only]. README của Kev: Kev-4B chạy trên L40S, H100; Kev-0.8B chạy trên L4 hoặc "any 4 GB GPU" [read in full] | "Card GeForce dành cho máy trạm. Chạy 24/7 trong phòng máy thì dùng dòng có driver datacenter (L40S, RTX PRO). Kiểm giấy phép trước khi báo giá." |
| 83 | 296 | "Không tốn phí theo từng token; độ trễ mạng nội bộ cực thấp; kiểm soát 100% dữ liệu" | opinion | OPINION-REASONABLE | SL | "Đúng về mô hình chi phí. Còn '100%' phụ thuộc việc doanh nghiệp tự vá lỗi, phân quyền và sao lưu." |
| 84 | 303 | "Cổng trước chưa ĐẠT thì tuyệt đối không mở cổng sau" | opinion | OPINION-REASONABLE | Xem mục 5: phần lớn mục trong bốn cổng không có tiêu chí đạt, nên "ĐẠT" chưa được định nghĩa | "Mỗi mục cần một phép đo và một ngưỡng. Mỗi cổng phải từng chặn được ít nhất một ca cố ý phá." |
| 85 | 327 | "Xây dựng bộ Golden Dataset (100–500 câu hỏi/báo cáo thực tế khó nhất ...)" | number | PARTLY | 100–200 câu chỉ thấy được chênh lệch khoảng 10 điểm, và chỉ khi so theo cặp. Với n=100, nửa độ rộng khoảng tin cậy là ±9,0 điểm. Nguồn: Miller (Anthropic); bảng tự tính trong báo cáo RAG [tệp cục bộ · tự tính] | "Đủ để chặn hồi quy lớn. Muốn so chênh 3–5 điểm thì cần vài trăm tới hơn nghìn câu. Chỉ lấy câu 'khó nhất' làm lệch ước lượng: cần một phần đại diện và một phần khó, tách bộ phát triển với bộ giữ lại, khoá băm trước khi chạy." |
| 86 | 329 | "Ingestion Accuracy ... Phải đạt 100% ... (nhờ cổng Reconciliation chặn 5% lỗi của Parser ...)" | number | WRONG | Đo bằng chính cổng đó là phép đo vòng tròn. Phép thử ở mục 6: cổng để lọt 2/3 lớp lỗi được thử [đo 23/11] | "Chấm tay một mẫu ngẫu nhiên, từng ô: 0 ô sai trên 299 ô thì kết luận được lỗi ≤ 1% với tin cậy 95%." |
| 87 | 330 | "Routing Precision ... trên những ca vượt ngưỡng `prob >= 0.90`" | number | PARTLY | Đo được, nhưng thiếu độ phủ (bao nhiêu phần trăm ca vượt ngưỡng) và tỉ lệ lật khi gọi lại. Chủ máy đo được 9–10/52 ý đổi tầng giữa hai lượt chạy (eais-1 §4) [qua báo cáo cục bộ · chủ máy đo] | "Báo cặp precision–coverage, chạy ít nhất 3 lượt, có nhánh nền là luật." |
| 88 | 331 | "Hallucination Rate ... Phải bằng 0% trên các luồng Critical" | number | WRONG | 0 lỗi trên n ca chỉ cho cận trên khoảng 3/n với tin cậy 95%: cần 299 ca liên tiếp không lỗi để nói ≤ 1%, hoặc 473 ca nếu có 1 lỗi [tệp cục bộ · tự tính]. Chủ máy từng áp luật tuyệt đối "mọi số phải có nguồn", và câu trả lời tệ hơn: 10/72 so với 20/72 (eais-1 §7) [qua báo cáo cục bộ · chủ máy đo] | "Cam kết có dạng 'không quá p%, tin cậy 95%, trên n ca chấm mù theo từng nhánh', và báo kèm độ phủ." |

## 3. Jev, Kev và `/v1/systemone`: phần nào kiểm công khai được, phần nào chỉ chủ máy biết

| Khẳng định trong README | Kiểm công khai được không | Kết quả | Nguồn | Cách kiểm phần còn mở |
|---|---|---|---|---|
| Endpoint `POST /v1/systemone` | Có | Đúng | docs.typesafe.ai/models [read in full]; README của Kev [read in full] | — |
| Jev là model của TypeSafe, chỉ có dạng hosted, không fine-tune được | Có | Đúng; README không nói rõ điều này | docs.typesafe.ai/models: "not fine-tuned or LoRA-adapted with customer data"; Jev 1.14 dùng được từ 14/10/2026 [read in full]. Ngày ra mắt Jev 15/09/2026 [search snippet only] | — |
| Kiến trúc Pointer Head của Jev | Không | Chỉ là suy đoán | Blog của Hume, 17/09/2026: "Neither result is decisive" [read in full] | Chỉ TypeSafe xác nhận được. Có thể dò hành vi (đổi thứ tự phương án, thêm phương án) như Hume đã làm |
| Pointer Head của Kev: 2 phép chiếu tuyến tính, so `</opt>` với `<decide>` | Có (mã nguồn) | Đúng | `kev/model.py:205–218` [read in full] | — |
| Kev 0.8B–9B dựa trên Qwen3.5 | Có | Đúng một phần (còn bản 27B trên Qwen3.8) | README của Kev; trang GitHub ngày 23/11/2026 [read in full] | — |
| Xác suất đã hiệu chỉnh; 0,95 nghĩa là đúng 95% | Có số do repo tự báo | Sai như README viết | README của Kev, mục Calibration và Limitations [read in full · repo tự báo] | `uv run python -m kev.benchmark --run jaredpalmer/kev-4b --suite evals/v9/transfer-v9` (README của Kev, dòng 380). Lệnh này cần GPU và tải trọng số từ Hugging Face (bên thứ ba), nên phiên này CHƯA CHẠY |
| ~25 ms | Có số do repo tự báo | Đúng một phần (thời gian model trên H100) | README của Kev, mục Serving Performance [read in full · repo tự báo] | Đo p50/p95 đầu–cuối trên máy và mạng thật |
| Định dạng request/response trong README | Có (mã nguồn) | Sai | `kev/api.py:13–46`; ví dụ curl của Kev [read in full] | Gửi đúng payload của README tới một Kev server cục bộ và ghi mã HTTP trả về (CHƯA ĐO) |
| Jev "tất định" | TypeSafe không tuyên bố điều này; docs không nói tới tính tất định | Số đo của chủ máy bác bỏ | rag-va-llm §5 [tệp cục bộ · chủ máy đo] | — |
| Thí nghiệm Jev ngày 24/10: 0,43–0,53; lật 3/132; luật 23/30 so với Jev 24/30; rerank 31/36 so với Jev 27/36; chặn 8/8 nhưng loại oan 6 câu | Không: dữ kiện riêng của chủ máy | Khớp ở cả ba tệp notes | rag-va-llm §4–§5; ai-doanh-nghiep-do-tin-cay §1–§2 [tệp cục bộ] | Mở tệp gốc `…jev-audit-2410` trong repo EAIS (báo cáo độ tin cậy cũng ghi đây là câu hỏi mở). Gọi lại 132 câu, mỗi câu 20 lần, ở giờ cao điểm và giờ thấp điểm. Ghi trường `model`: Jev 1.14 có từ 14/10/2026, trước ngày thí nghiệm, nên không rõ chủ máy đã đo bản 1.13 hay 1.14 |
| "host model `kev-4b`" (dòng 295) | Không: kế hoạch riêng | Notes của chủ máy chỉ có một dòng về Kev: "train Kev không bắt buộc trả phí Jev" (ghi-chu-con-lai-may-cu.md:112). Báo cáo C4 (05/11/2026) đã audit một bản clone của `kev`. Bản clone cục bộ đó đã bị chuyển vào Thùng rác ngày 19/11/2026 | [tệp cục bộ] | Viết brief riêng cho Kev, kèm gold set có người duyệt. Cổng nhận: giảm ít nhất 30% lỗi so với luật B1 |

## 4. Đối chiếu với ba tài liệu cục bộ

Ba tài liệu: `ai-doanh-nghiep-do-tin-cay-luong-chuan.md` (gọi tắt "ĐTC"), `rag-luong-chunking-agentic.md` ("RAG"), và `rag-va-llm-quyet-dinh-ky-thuat.md` §4–§6 ("RLQ").

**README khớp với các tài liệu cục bộ**

| Ý trong README | Dòng | Tài liệu cục bộ |
|---|---|---|
| Code giữ sự thật; gọi tool cứng; Report Builder không cần LLM | 93, 114, 227 | ĐTC yếu tố 1, 2, 15, 18 (GIỮ) |
| Chuẩn hoá đơn vị bằng code, kiểm ngưỡng vật lý | 142–144 | ĐTC yếu tố 7 (GIỮ); số "4k → 4 L" của chủ máy |
| Một nguồn sự thật; dọn bảng rác | 158–160 | ĐTC yếu tố 5 (GIỮ) |
| Quyết định trên tập lựa chọn đóng, không sinh chữ | 174, 178 | ĐTC yếu tố 11 (GIỮ); RLQ §5 ("'Đóng' thì đúng") |
| Không nhét bảng thô vào vector; giữ cấu trúc bảng | 150–152 | RAG: luồng nạp giữ bảng nguyên khối |
| RAG cho dữ liệu thay đổi, fine-tune cho hành vi | 263–269 | RAG: thứ tự đầu tư; EAIS chỉ mở fine-tune theo bằng chứng |
| Benchmark khác thực tế | 87 | ĐTC bảng niềm tin: cs100 73% so với câu thật 14% |
| Hỏi lại thay vì đoán | 228 | ĐTC: các nhánh `CLARIFICATION_REQUIRED`, `SOURCE_CONFLICT` (nhưng phải do tín hiệu có cấu trúc kích hoạt) |

**README mâu thuẫn với các tài liệu cục bộ**

| Ý trong README | Dòng | Tài liệu cục bộ nói gì |
|---|---|---|
| Semantic cache đúng 100% | 172 | ĐTC yếu tố 9: BỎ (hit đúng 0,84, hit sai 0,85) |
| Jev/Kev tất định; 0,95 nghĩa là đúng 95% | 174, 179 | ĐTC yếu tố 12: BỎ. RLQ §5: 0,43–0,53, lật 3/132; một model nói 0,90, model khác 0,63 |
| Jev/Kev là "trái tim điều hướng" | 174 | ĐTC yếu tố 14: SỬA. RLQ §5: 23/30 so với 24/30, phán quyết STOP |
| Ngưỡng cố định 0,92 hoặc 0,90 | 112, 228, 318 | ĐTC yếu tố 13: SỬA (τ suy từ tỉ lệ chi phí, có dải chết) |
| Temperature 0 | 124 | ĐTC yếu tố 19: BỎ |
| Hallucination 0%; Ingestion 100% | 329–331 | ĐTC yếu tố 30 (cần 299/473/628 ca); luật tuyệt đối cho kết quả 10/72 so với 20/72 |
| Golden set 100–500 câu là đủ | 327 | RAG và ĐTC: 100–200 câu chỉ thấy được chênh khoảng 10 điểm |
| Hai "tử huyệt" là bất định và ảo giác | 3 | ĐTC §2: lỗi đắt nhất là cấu hình, im sai và hỏng âm thầm |
| Chọn full-text hay RAG chỉ theo cỡ kho | 246 | ĐTC yếu tố 16: SỬA (quyết theo bốn biến) |
| Cosine ≥ 95% thì coi là True | 55 | RLQ §4: biết im là phán đoán về nghĩa, ngưỡng điểm không làm được (điểm câu bẫy 8,3–23,4 nằm lọt trong dải 4,8–48,3 của câu đúng) |

**Có trong tài liệu cục bộ nhưng README thiếu hẳn:**
- Chỉ số từ chối oan (39/145 câu).
- Cổng bắt hỏng âm thầm: cờ `degraded`, cảnh báo khi nhà cung cấp trả 4xx (sự cố khoảng 13 giờ).
- Test âm cho ACL và tenant (12/16 vai ACL thiếu).
- Vết và version bundle cho mỗi lượt.
- Chống tiêm lệnh bằng giới hạn năng lực, không bằng bộ lọc.
- Luật AI Việt Nam: công bố là AI (Điều 11), báo sự cố trong 72 giờ.
- Đặc thù tiếng Việt: mất dấu, tách từ cho BM25.
- Ngân sách token khi so sánh các cách chunk.

**Phiên này kiểm thêm, hai tài liệu cục bộ chưa phủ:** cơ chế MoE, Tinker và Inkling, cách quản trị và phạm vi spec MCP, số của LlamaParse, Colab, giấy phép GeForce, giấy phép AGPL của YOLO.

## 5. Bốn cổng (stage gates): mục nào đo được, thiếu tiêu chí gì

Ý nghĩa cột "Đo được như viết": CÓ là có phép đo và ngưỡng; MỘT PHẦN là có phép đo nhưng không có ngưỡng; KHÔNG là chỉ có câu hỏi.

| Cổng · mục | Dòng | Đo được như viết | Tiêu chí đạt còn thiếu (đề xuất) |
|---|---|---|---|
| 1 · Phân loại rủi ro (Criticality) | 306 | KHÔNG | Mỗi luồng có một phiếu tự phân loại theo Điều 9–10 Luật AI 134/2025 và danh mục hành động rủi ro cao. Đạt khi 100% luồng có phiếu đã được ký duyệt |
| 1 · Kiểm toán dữ liệu | 307–309 | MỘT PHẦN | Ba bộ đếm: số bảng không có chủ; tỉ lệ khoá `NULL`; số cặp báo cáo cùng thực thể nhưng khác giá trị (đích: 0, hoặc đã có quyết định nguồn nào thắng). Thêm số vai ACL thiếu trong policy (đích 0/16) |
| 1 · Quyết định Go/No-Go | 310 | KHÔNG | Định nghĩa "chuẩn" bằng chính ba bộ đếm ở trên |
| 1 · Bộ chuẩn hoá đơn vị | 311 | KHÔNG ("đã liệt kê hết" không kiểm được) | Bộ biến thể sinh tự động, mutation test cho đơn vị và bậc số. Trên ít nhất 299 tin nhắn thật có nhãn: 0 lỗi lệch bậc 10³. Lưu `raw_text` |
| 1 · Đối soát bảng | 312 | CÓ (có hoặc không), nhưng chưa đủ | Thêm: tỉ lệ bảng không có dòng Total (cổng không áp được); chấm tay mẫu ngẫu nhiên từng ô; test đột biến hoán đổi giá trị và đổi bậc (mục 6) |
| 2 · Tách việc của code và AI | 315 | KHÔNG | Mỗi route gắn nhãn "có model" hoặc "không model"; đếm lời gọi model theo route bằng usage runtime. Route "không model" phải ra đúng 0 lời gọi |
| 2 · Taxonomy (`choice`/`noul`/`score`) | 316–317 | MỘT PHẦN | Bắt buộc có nhãn "khác" hoặc "không đủ thông tin"; đo recall của câu ngoài phạm vi; validator đếm nhãn nằm ngoài tập phải ra 0 |
| 2 · Ngưỡng ≥ 0,90 | 318 | CÓ (có số), nhưng không có căn cứ | τ suy từ tỉ lệ chi phí, đặt trên điểm đã hiệu chỉnh (phiếu ghi n, model, ngày). Dải chết rộng ít nhất bằng biên độ lật đã đo. Đo lại mỗi khi đổi model, prompt hay index |
| 2 · Luồng hỏi lại | 319 | KHÔNG | Do tín hiệu có cấu trúc kích hoạt (thiếu tham số bắt buộc theo schema; hai intent dẫn đầu sát điểm nhau). Đo tỉ lệ hỏi thừa và tỉ lệ bỏ sót thiếu tham số. Ví dụ ở dòng 185 thiếu năm phải bị bắt |
| 2 · (thiếu) Nhánh nền | — | — | So luật B1 với model trên cùng bộ câu thật, ít nhất 3 lượt. Model chỉ vào khi giảm ít nhất 30% lỗi (theo luật của chủ máy) |
| 3 · Bản đồ nguồn ngữ cảnh | 322 | MỘT PHẦN (là tài liệu) | Mỗi intent ghi nguồn, nguồn nào có thẩm quyền, độ mới. Đo Recall@k trên nhãn span, ở cùng ngân sách token |
| 3 · MCP tool có JSON Schema và RBAC | 323 | MỘT PHẦN | Mỗi tool có tác dụng phụ phải có test cho phép và test từ chối. Probe gửi schema sai phải bị từ chối, không được trả 200. Theo spec, server MUST kiểm đầu vào và kiểm quyền |
| 3 · "Không để LLM tự tính nhẩm" | 323 | KHÔNG | Kiểm bằng code: mọi con số trong câu trả lời phải nằm trong tập số của bằng chứng hoặc output tool. Đo tỉ lệ số không có nguồn (loại "số của khách" phải bằng 0) |
| 3 · Xung đột ngữ cảnh | 324 | KHÔNG | Bộ câu có gieo sẵn xung đột. Đo tỉ lệ ra đúng nhánh `SOURCE_CONFLICT` |
| 3 · (thiếu) ACL và tenant | — | — | Lọc trước truy hồi; test âm chéo tenant phải ra 0 ở retrieval, prompt, response và log |
| 4 · Golden set 100–500 câu | 327 | MỘT PHẦN | Khoá băm bộ câu trước khi chạy; tách bộ phát triển và bộ giữ lại; dùng câu thật, phân tầng theo loại; ít nhất 3 lượt; người sửa không được thấy bộ giữ lại |
| 4 · Ingestion 100% | 329 | KHÔNG (vòng tròn) | Chấm tay từng ô trên mẫu ngẫu nhiên: 0/299 ô sai thì lỗi ≤ 1% với tin cậy 95% |
| 4 · Routing precision khi prob ≥ 0,90 | 330 | MỘT PHẦN | Báo thêm độ phủ, tỉ lệ đẩy sang người oan, và tỉ lệ lật khi gọi lại 20 lần |
| 4 · Hallucination 0% | 331 | KHÔNG | "0 lỗi trên n ca liên tiếp, chấm mù, theo từng nhánh": 299 ca nếu 0 lỗi, 473 ca nếu 1 lỗi, 628 ca nếu 2 lỗi |
| 4 · Quyết định fine-tune | 332 | KHÔNG | Lỗi tái hiện được; nhánh nền (prompt, luật, tool) đã thử mà không giải được; giảm ít nhất 30% lỗi trên bộ giữ lại; đã kiểm giấy phép (YOLO dùng AGPL; driver GeForce có điều khoản datacenter) |
| (thiếu ở mọi cổng) | — | — | Tỉ lệ từ chối oan theo loại câu; cổng bắt hỏng âm thầm (cờ `degraded`, cảnh báo 4xx); p95 độ trễ và chi phí theo tenant; dòng công bố AI do code chèn; quy trình báo sự cố 72 giờ; kiểm lại mỗi khi đổi model, prompt hay index |

Tổng kết bốn cổng: trong 18 mục được viết (không tính các dòng "thiếu"), 2 mục CÓ phép đo (một trong hai mục đó lại không có căn cứ cho ngưỡng), 6 mục MỘT PHẦN, 10 mục KHÔNG. Đếm bằng lệnh ở mục 6. Nguyên tắc "cổng trước chưa ĐẠT thì không mở cổng sau" vì thế chưa áp được.

## 6. Lệnh tái lập

**Cổng `SUM(rows) == Total` trên bốn ca** [đo 23/11]. Chạy ở locale C để dấu chấm là dấu thập phân:

```bash
LC_ALL=C awk 'function gate(n,r,t, a,i,s,k){k=split(r,a," ");s=0;for(i=1;i<=k;i++)s+=a[i];printf "%-40s sum=%s total=%s -> %s\n",n,s,t,(s==t?"PASS":"RECONCILIATION_FAILED")} BEGIN{gate("goc: Xe A=1200, Xe B=2300","1200 2300",3500);gate("parser mat 1 dong","1200",3500);gate("doc 1.200 thanh 1.2 o MOI o (lech x1000)","1.2 2.3",3.5);gate("gan nham so giua 2 dong","2300 1200",3500)}'
```

Kết quả nguyên văn:

```
goc: Xe A=1200, Xe B=2300                sum=3500 total=3500 -> PASS
parser mat 1 dong                        sum=1200 total=3500 -> RECONCILIATION_FAILED
doc 1.200 thanh 1.2 o MOI o (lech x1000) sum=3.5 total=3.5 -> PASS
gan nham so giua 2 dong                  sum=3500 total=3500 -> PASS
```

Bảng chân trị:

| Ca | Dữ liệu đúng? | Cổng nói |
|---|---|---|
| Gốc | Đúng | PASS |
| Mất một dòng | Sai | Chặn |
| Lệch 1.000 lần đồng loạt | Sai | **PASS** |
| Hoán đổi giá trị giữa hai dòng | Sai | **PASS** |

Cổng chặn được 1/3 lớp lỗi đã thử.

Một quan sát phụ: lần chạy đầu tiên dùng locale mặc định của máy (`LC_NUMERIC=vi_VN`), awk đọc "1.2" thành 1 và in "3,5". Cùng một đoạn code cho kết quả khác chỉ vì locale, nên bộ chuẩn hoá số phải cố định locale.

**Đếm phán quyết ở mục 0** (đếm trên cột phán quyết của bảng mục 2):

```bash
F=/tmp/claude-1000/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/scratchpad/kiem-readme-phan-1-5.md
grep -E '^\| [0-9]+ \|' "$F" | awk -F' \\| ' '{print $5}' | sort | uniq -c
```

**Đếm mức đo được của các mục trong bốn cổng (mục 5):**

```bash
grep -E '^\| [1-4] · ' "$F" | grep -v '(thiếu)' | awk -F' \\| ' '{split($3,a," "); print a[1]" "a[2]}' | sed 's/ (.*//' | sort | uniq -c
# kết quả 23/11: 2 CÓ, 10 KHÔNG, 6 MỘT PHẦN (18 mục)
```

**README không bị sửa:**

```bash
sha256sum /home/luannt/application/opensource/audit-ai-flow-enterprise/README.md
# trước khi kiểm: 7bc05a9c2e0f05dc6991c506fa7df67198f2ac65c5a304a8e11fa3529c35b292
# sau khi viết báo cáo (23/11): 7bc05a9c2e0f05dc6991c506fa7df67198f2ac65c5a304a8e11fa3529c35b292 (khớp)
```

**Đọc mã Kev** (bản clone cục bộ ở Thùng rác, origin `github.com/jaredpalmer/kev`, HEAD `2074cc4`):

```bash
K=/home/luannt/.local/share/Trash/files/kev
sed -n '205,223p' $K/kev/model.py
sed -n '13,46p' $K/kev/api.py
```

## 7. Nguồn

Mỗi nguồn ghi ngày của nguồn và mức đọc. Ngày truy cập của mọi nguồn web là 23/11/2026.

**Tệp cục bộ (đọc ngày 23/11/2026):**
- `~/application/notes/ai-doanh-nghiep-do-tin-cay-luong-chuan.md` (23/11/2026) [read in full]
- `~/application/notes/rag-luong-chunking-agentic.md` (23/11/2026) [read in full]
- `~/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md` (chắt lọc 18/11/2026), đọc §1–§7 [read in full]
- `~/application/notes/ai-doanh-nghiep-mindset-va-do.md:31`; `~/application/notes/ghi-chu-con-lai-may-cu.md:112` [đọc dòng]
- `~/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/nguon/bao-cao-agent/C4-jev-research-decision-model.md` (05/11/2026), đọc §0–1 và grep phần còn lại
- Bản clone `jaredpalmer/kev` @`2074cc4` (22/10/2026): `README.md` các mục Highlights, Models, Kev 1.0, Quick Start, What to Expect, How It Works, Calibration, Limitations; `kev/model.py:205–223`; `kev/api.py:13–46` [read in full]

**Jev, Kev, router:**
- TypeSafe, Introduction: https://docs.typesafe.ai/introduction [read in full]
- TypeSafe, Models (Jev 1.14 từ 14/10/2026): https://docs.typesafe.ai/models [read in full]
- Archer Hume, "Jev's Architecture Unmasked", 17/09/2026: https://archerhume.com/posts/jevs-architecture-unmasked [read in full]
- jaredpalmer/kev: https://github.com/jaredpalmer/kev [read in full, trang repo]
- Aurelio semantic-router PR #724, 15/10/2026: https://github.com/aurelio-labs/semantic-router/pull/724 [read in full]
- Aurelio docs, Benchmarks: https://docs.aurelio.ai/docs/semantic-router/v1/user-guide/concepts/benchmarks [search snippet only]
- MarkTechPost, Jev ra mắt (19/09/2026), trang gốc trả 403: https://www.marktechpost.com/2026/09/19/typesafe-ai-releases-jev/ [search snippet only]

**Tinker, Inkling:**
- Thinking Machines, "Announcing Tinker", 01/10/2025: https://thinkingmachines.ai/blog/announcing-tinker/ [read in full]
- Tinker docs: https://tinker-docs.thinkingmachines.ai/tinker/ [read in full]
- Thinking Machines, "Inkling", 15/07/2026: https://thinkingmachines.ai/news/introducing-inkling/ [read in full]
- Wikipedia, Thinking Machines Lab (Murati, Schulman) [search snippet only]

**MCP:**
- Spec 2026-07-28: https://modelcontextprotocol.io/specification/latest [read in full]
- Spec 2026-07-28, Tools: https://modelcontextprotocol.io/specification/2026-07-28/server/tools [read in full]
- Chuyển MCP cho AAIF/Linux Foundation, 09/12/2025 (The New Stack; IT Brief) [search snippet only]

**MoE, đánh giá, RAG:**
- Jiang et al., "Mixtral of Experts", arXiv 2401.04088, 08/01/2024 [read in full: abstract và mục Routing analysis, trích bằng pdftotext]
- "Awakening Dormant Experts" (CoR), arXiv 2604.14246, 15/04/2026 [abstract only]
- 152334H, "Non-determinism in GPT-4 is caused by Sparse MoE", 05/08/2023 [search snippet only]
- Zhang et al. (GSM1k), arXiv 2405.00332, 01/05/2024 [abstract only]
- Lewis et al., arXiv 2005.11401, 22/05/2020 [abstract only]
- Ovadia et al., arXiv 2312.05934, 10/12/2023 [abstract only]
- Anthropic, "Tracing the thoughts of a large language model", 27/03/2025 [read in full]
- Lấy qua hai báo cáo cục bộ, giữ nguyên nhãn gốc của báo cáo: Thinking Machines về nondeterminism (10/09/2025); Anthropic model deprecations (gỡ temperature); vCache; CacheAttack; Moffatt v. Air Canada; Self-Route; NoLiMa; Vectara; ClashEval; Miller "Adding Error Bars to Evals"; Kalai et al.; Uber Genie; Unstructured; arXiv 2412.00657; arXiv 2410.13070; Ha et al.

**Bảng PDF:**
- LlamaParse, Tables: https://developers.llamaindex.ai/llamaparse/parse/features/tables/ [read in full]
- LlamaParse, Migration v1→v2 [search snippet only]
- ParseBench, arXiv 2604.08538, 09/04/2026 [abstract only]; số điểm bảng 90,7% và 94,6 [search snippet only]
- Nemotron Parse 1.1, arXiv 2511.20478 (RD-TableBench 74,6) [search snippet only]
- Extend.ai, bài review LlamaParse (đối thủ tự đo) [search snippet only]

**Phần I:**
- MIT NANDA, "The GenAI Divide: State of AI in Business 2025", 07/2025 (bản PDF mirror trên cloudelligent.com) [read in full: các đoạn tóm tắt, 3.2, 4 và mục giới hạn, trích bằng pdftotext]
- DPC Ireland, 11/04/2025: https://www.dataprotection.ie/en/news-media/latest-news/data-protection-commission-announces-commencement-inquiry-x-internet-unlimited-company-xiuc [read in full]
- Netscape, thông cáo 15/12/1994 (bản lưu www-talk); hồ sơ DOJ [search snippet only]
- Adobe, Flash EOL; Microsoft Windows blog 19/05/2021 [search snippet only]
- Máy giặt fuzzy của Matsushita, 1990 (kho Đại học Kyushu; Springer) [search snippet only]
- 10BASE-T và Token Ring (bằng sáng chế USPTO; slide IEEE) [search snippet only]
- Hyperledger Fabric không có gas; Bitcoin Ordinals 4 MB [search snippet only]

**Hạ tầng và giấy phép:**
- Google Colab FAQ: https://research.google.com/colaboratory/faq.html [read in full]
- Giá Colab theo các trang bên thứ ba (fastero, gpuperhour, relayx) [search snippet only]
- NVIDIA, giấy phép driver GeForce, v. 25/02/2025, mục 2.8: https://www.nvidia.com/en-us/drivers/geforce-license/ [read in full]
- RTX 5090 ra mắt 30/01/2025, giá $1.999 (wccftech; runpod) [search snippet only]
- Ultralytics, License: https://www.ultralytics.com/license [read in full]
- Roboflow (docs Ultralytics phần Roboflow; blog Roboflow); giấy phép RF-DETR (blog.roboflow.com; roboflow.com/model-licenses/rf-detr) [search snippet only]

## 8. Giới hạn của lần kiểm này

**Chưa chạy:**
- Kev: cả benchmark lẫn việc gửi payload của README tới server. Lý do: cần tải trọng số từ Hugging Face (bên thứ ba) và cần GPU. Vì vậy hệ quả "server trả lỗi 422" chỉ là suy từ kiểu Pydantic.
- Docling: không kiểm.
- Thí nghiệm Jev gốc của chủ máy: chỉ đọc qua bản chắt lọc, chưa mở tệp `…jev-audit-2410`.

**Chỉ thấy qua đoạn trích tìm kiếm, nên chưa xác minh:**
- Giá Colab.
- Điểm bảng của ParseBench, RD-TableBench và LongArray.
- Ngày ra mắt Jev (15/09/2026).
- Độ trễ 70–500 ms do TypeSafe công bố.
- Giá $39 của Netscape.
- Các mốc Flash, IE, 10BASE-T và Ordinals.
- Mốc chuyển MCP cho AAIF.

**Cách đọc các trang web:** web fetch đưa trang cho một model nhỏ trích ý. Những chỗ có trích dẫn nguyên văn quan trọng (Mixtral, MIT NANDA) tôi đã tự trích bằng `pdftotext`. Trang Tools của spec MCP được trả về dạng thô.

**Về bản clone Kev:** bản cục bộ nằm trong Thùng rác (`~/.local/share/Trash/files/kev`). Phần mô tả repo trên trang GitHub ngày 23/11/2026 khớp với README của bản clone: nền Qwen3.5/3.8, bốn cỡ, giấy phép Apache-2.0. Nội dung từng tệp mã thì chưa đối chiếu với bản trên GitHub.

**Các tệp phát sinh khác:** web fetch tự lưu hai bản PDF tải về dưới `~/.claude/projects/-home-luannt-application/54411838-…/tool-results/`. Tôi đã xoá các tệp phụ của mình trong scratchpad (awk, các bản text trích từ PDF). Chỉ còn đúng tệp báo cáo này.
