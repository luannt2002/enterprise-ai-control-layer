# Đợt 2: đọc 100% các repo chủ dự án đã nêu, gắn vào danh mục học (chỉ đọc)

**Bối cảnh.** Chủ dự án là backend Go/Postgres, tới giờ mới dùng AI qua prompt. Anh ấy muốn hiểu lại từ gốc: LLM, tool calling, agent, MCP, RAG, decision model (Jev), routing, verification, kiến trúc. Danh mục học đánh ID nằm ở `/home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md`. ĐỌC NÓ TRƯỚC. Việc của bạn là biến repo được giao thành **mẫu vật cho các ID trong danh mục**.

## Luật cứng
1. **Đọc mã CHỈ bằng tool Read**, không dùng cat/sed/head cho mã. Điều phối đo độ phủ bằng máy từ transcript của bạn. Tệp dài thì đọc bằng offset/limit cho tới dòng cuối. Bash chỉ dùng cho grep, wc, git log, git ls-files, find.
2. **Chỉ đọc.** Không cài, không build, không chạy mã, test hay script của repo (là mã tải về, chưa tin được). Không bật dịch vụ.
3. **Không in bí mật.** Gặp khoá hay token trong tệp thì chỉ ghi "có bí mật ở tệp:dòng", không chép giá trị. Không mở `.env*`.
4. Không ghi tên hãng, model hay endpoint cụ thể vào báo cáo. Gọi chung là "nhà cung cấp model".
5. **Không sửa tệp nào** ngoài ĐÚNG những tệp bạn được phép ghi (nêu ở phần riêng).
6. **Đo, đừng đoán.**
   - Số trong báo cáo phải đến từ lệnh bạn vừa chạy.
   - Mỗi khẳng định không hiển nhiên gắn nhãn `[ĐỌC]` (thấy trong mã, kèm tệp:dòng) hoặc `[SUY RA]`.
   - "Ai gọi hàm này" phải có lệnh grep đã chạy.
7. Repo bên thứ ba: chỉ học ý. Không chép đoạn mã dài hơn 5 dòng vào báo cáo.

## Đầu ra: ĐÚNG MỘT tệp báo cáo markdown
1. **Bảng phủ.** Gồm các cột: `tệp | dòng (wc -l) | đọc trọn? | ID danh mục`. Liệt kê mọi tệp trong danh sách, không bỏ tệp nào.
2. **Repo này dạy gì cho từng ID.** Với mỗi ID mà repo là mẫu vật, viết:
   - (a) cơ chế, kèm tệp:dòng;
   - (b) chỗ repo làm ĐÚNG, đáng học;
   - (c) chỗ làm SAI hoặc lỗ, kèm tệp:dòng;
   - (d) so với EAIS: giống hay khác, và cách nào tốt hơn trong ca nào.
3. **Luồng chính.** Một lượt chạy đi qua các hàm nào, theo tệp:dòng. Chỗ nào gọi model, DB, mạng.
4. **Bài lab đề xuất** (≥ 3), xếp từ thấp lên. Mỗi bài có:
   - đề (nêu hành vi, không nêu cơ chế);
   - phép phá;
   - đáp án (tệp:dòng);
   - ID danh mục.
5. **Điều danh mục đang thiếu hoặc nói sai** so với những gì bạn đọc được. Phần này quý nhất.
6. **Chưa đọc / không chắc**, kèm cách kiểm.

**Văn bản cuối trả cho điều phối, ≤ 30 dòng:**
- đường dẫn báo cáo;
- số tệp và số dòng đã đọc trọn;
- 5 điều quan trọng nhất, kèm tệp:dòng;
- các điều danh mục thiếu hoặc sai.
