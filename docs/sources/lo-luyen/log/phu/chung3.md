# Đợt 3: đọc trọn 100 % ghi chú `notes/eais`, rút giá trị vào danh mục học (chỉ đọc)

**Bối cảnh.** Đây là hơn 2 tuần ghi chú quanh EAIS: audit, plan, nghiên cứu, bàn giao, báo cáo đo, hội thoại học. Chủ dự án muốn hiểu 100 % mọi giá trị trong đó. Danh mục học đánh ID: `/home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md` (ĐỌC TRƯỚC).
**Nguồn sự thật về mã:** EAIS commit `f24c0e9`; bản đang chạy là `eais-wt/w-prov` (= f24c0e9 + phần chưa commit). Báo cáo đọc mã: `/home/luannt/application/notes/lo-luyen/bao-cao-agent/B1..B4-*.md`.

## Luật cứng
1. **Đọc CHỈ bằng tool Read**, từ dòng 1 tới dòng cuối của MỌI tệp trong danh sách. Tệp dài thì đọc bằng offset/limit. Điều phối đo độ phủ bằng máy từ transcript của bạn.
2. Chỉ đọc. Không chạy mã/test/dịch vụ. Không mở tệp NGOÀI danh sách, đặc biệt: `holdout*`, `env-kiem-thu`, `bo-chi-mu*`, `bo-giu-lai`, `cau-that/`, `eais/kho*`, `kiem-thu/luot/`, `.env*`.
3. **Không chép dữ liệu khách** vào báo cáo: không tên khách, tên sản phẩm/mã vật tư, đoạn tài liệu, câu chat nguyên văn. Mô tả cơ chế và con số tổng hợp thôi. Gọi tenant thật là "tenant thật" hoặc "case khách".
4. Không ghi tên hãng / model / endpoint cụ thể. Gọi chung "nhà cung cấp model".
5. **Số liệu:** chép đúng như tệp ghi, kèm nguồn `tệp:dòng` và nhãn `[theo tệp, chưa đo lại]`. Nếu bạn đối chiếu được với mã f24c0e9 bằng `git -C /home/luannt/application/opensource/enterprise-ai-control-layer show f24c0e9:<path>` (được phép) thì ghi `[đối chiếu mã: ĐÚNG/SAI/LỖI THỜI]`.
6. Không sửa tệp nào ngoài ĐÚNG MỘT tệp báo cáo của bạn.

## Đầu ra: ĐÚNG MỘT tệp markdown
1. **Bảng phủ.** Cột: `tệp | dòng | đọc trọn? | loại (audit/plan/nghiên cứu/bàn giao/báo cáo đo/hội thoại học/nhật ký) | ngày`.
2. **Sổ cái từng tệp** (3–8 dòng mỗi tệp):
   - kết luận chính;
   - quyết định đã chốt hoặc đề xuất;
   - số đo quan trọng (kèm `tệp:dòng`);
   - **trạng thái hôm nay**: còn đúng / lỗi thời / mâu thuẫn với tệp khác (nêu tệp);
   - ID danh mục mà tệp phục vụ.
3. **Giá trị rút vào danh mục.** Theo từng ID: công cụ, thước, bài học, phép phá nào đáng đưa vào. Ví dụ: bộ 24 câu chấm tính năng ở `audit-tinh-nang-M-mindset-0511.md`.
4. **Mâu thuẫn và nói ngược giữa các tệp.** Ví dụ đã biết: kết quả Jev S4 từng bị viết là "thua luật". Đúng ra là Jev 24/30, nhỉnh hơn luật B1 23/30, nhưng không qua cổng −30 % lỗi.
5. **Dòng thời gian:** quyết định nào, ngày nào, ai chốt (theo tệp).
6. **Việc treo / quyết định đang chờ chủ dự án** (theo tệp), kèm tệp:dòng.
7. **Bài học đã trả giá** (sai lầm có số, có ngày).
8. **Chưa đọc / không chắc.**

Văn bản cuối trả cho điều phối, ≤ 30 dòng:
- đường dẫn báo cáo;
- số tệp và số dòng đã đọc trọn;
- 5 giá trị quan trọng nhất cho danh mục, kèm tệp:dòng;
- các mâu thuẫn tìm được;
- các việc treo.
