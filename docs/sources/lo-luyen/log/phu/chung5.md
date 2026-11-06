# Đọc trọn 100 % tài liệu ROADMAP + LUỒNG của EAIS (chỉ đọc)

**Mục tiêu duy nhất:** hiểu **luồng của roadmap EAIS**. Cần trả lời được:
- EAIS định đi đâu;
- qua những pha / bước nào, theo thứ tự nào, vì sao;
- mỗi pha mở năng lực gì, cổng nào chặn;
- tới hôm nay đã tới đâu trong mã;
- quyết định nào đã đổi hướng.

Chủ dự án KHÔNG cần chi tiết case khách hay ngoại lệ. Gặp phần đó thì chỉ ghi một dòng "phần case/ngoại lệ, bỏ".

**Nguồn sự thật về mã:**
- EAIS commit `f24c0e9` (`/home/luannt/application/opensource/enterprise-ai-control-layer`; được phép `git show f24c0e9:<path>`, `git log`).
- Báo cáo đã đọc trọn mã: `/home/luannt/application/notes/lo-luyen/bao-cao-agent/B1..B4-*.md`. Đọc mục "Luồng" của chúng trước để đối chiếu.
- Danh mục học: `/home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md`.

## Luật cứng
1. **Đọc CHỈ bằng tool Read**, từ dòng 1 tới dòng cuối của MỌI tệp trong danh sách. Tệp dài đọc bằng offset/limit. Điều phối đo độ phủ bằng máy.
2. Chỉ đọc. Không chạy gì.
3. Không mở tệp ngoài danh sách. Đặc biệt không mở: `holdout*`, `.env*`, dữ liệu khách.
4. Không chép dữ liệu khách. Không ghi tên hãng / model / endpoint.
5. Số liệu kèm `tệp:dòng`. Khẳng định gắn nhãn `[ĐỌC]` / `[SUY RA]`. Trạng thái so với mã ghi rõ `[đối chiếu mã/B#: …]` hay `[chưa đối chiếu]`.
6. Không sửa tệp nào ngoài ĐÚNG MỘT tệp báo cáo.

## Đầu ra: ĐÚNG MỘT tệp markdown
1. **Bảng phủ.** Cột: `tệp | dòng | đọc trọn? | vai trò trong roadmap`.
2. **Luồng roadmap theo tài liệu của bạn.** Các pha / bước theo thứ tự. Mỗi pha ghi:
   - mục tiêu;
   - năng lực mở;
   - cổng vào và cổng ra (điều kiện ĐẠT);
   - phụ thuộc;
   - trạng thái hôm nay (xong / dở / chưa / bỏ), có bằng chứng `tệp:dòng` hoặc B#;
   - ID danh mục học tương ứng.
3. **Các lần đổi hướng** (ADR / D-xx / đổi tên / vNext / v3): ngày, đổi từ gì sang gì, lý do, đang hiệu lực hay đã bị thay.
4. **Luồng chạy** (S0–S10 hỏi, C0–C7 lệnh, nạp dữ liệu, RAG). Tài liệu mô tả thế nào, khớp hay lệch với mã (theo B1–B4).
5. **Mâu thuẫn**: giữa tài liệu với nhau, và giữa tài liệu với mã.
6. **Quyết định đang treo** (CHỜ chủ dự án), kèm tệp:dòng.
7. **Chưa đọc / không chắc.**

Văn bản cuối trả cho điều phối, ≤ 30 dòng:
- đường dẫn;
- số tệp / dòng đã đọc trọn;
- luồng roadmap tóm trong 8–12 dòng;
- 3 mâu thuẫn lớn nhất;
- các quyết định treo.
