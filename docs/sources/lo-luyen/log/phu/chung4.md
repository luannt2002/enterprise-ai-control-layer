# Đợt 4: đọc trọn 100 % phần còn lại của EAIS và eais-wt (chỉ đọc)

**Bối cảnh.** Chủ dự án muốn hiểu 100 % EAIS để dựng "lò luyện" tự học lại từ gốc. Mã chạy (117 tệp Go) đã được đọc trọn; báo cáo nằm ở `/home/luannt/application/notes/lo-luyen/bao-cao-agent/B1..B4-*.md`, nên đọc mục 1–3 của báo cáo nào liên quan tới phần của bạn. Danh mục học đánh ID: `/home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md`.
- Repo: `/home/luannt/application/opensource/enterprise-ai-control-layer`, commit `f24c0e9`.
- Bản đang chạy cho khách: `eais-wt/w-prov` (= f24c0e9 + phần chưa commit).

## Luật cứng
1. **Đọc CHỈ bằng tool Read**, từ dòng 1 tới dòng cuối của MỌI tệp trong danh sách. Tệp dài thì đọc bằng offset/limit. Điều phối đo độ phủ bằng máy từ transcript của bạn. Bash chỉ để grep / wc / `git show f24c0e9:<path>` / `git log`.
2. **Chỉ đọc.** Không go build / go test / chạy script / docker / dịch vụ.
3. Không mở tệp NGOÀI danh sách, đặc biệt:
   - `docs/g7/holdout*`: bộ đo mù; đọc là hỏng phép đo.
   - `.env*`, `eais-wt/env-kiem-thu`: chứa khoá.
   - `eais-wt/wp-fix-*`.
   - dữ liệu khách ở `notes/`.
4. Không chép dữ liệu khách hay thuật ngữ / mã vật tư của khách; mô tả cơ chế thôi. Không ghi tên hãng / model / endpoint cụ thể.
5. **Số liệu:** ghi `tệp:dòng`.
   - Khẳng định không hiển nhiên gắn `[ĐỌC]` hoặc `[SUY RA]`.
   - "Test X bắt lỗi Y" mà chưa chạy thì ghi `[SUY RA từ đọc thân test]`.
6. Không sửa tệp nào ngoài ĐÚNG MỘT tệp báo cáo của bạn.

## Đầu ra: ĐÚNG MỘT tệp markdown
1. **Bảng phủ.** Cột: `tệp | dòng | đọc trọn? | ID danh mục`. Liệt kê mọi tệp.
2. **Sổ cái theo loại tệp:**
   - **Tài liệu (md):**
     - nói gì;
     - quyết định nào (ADR / D-xx), trạng thái ĐỀ XUẤT hay đã chốt;
     - **còn khớp mã f24c0e9 không**: đối chiếu với B1–B4 hoặc `git show`; ghi KHỚP / LỖI THỜI / MÂU THUẪN kèm tệp:dòng.
   - **Test (`_test.go`):** mỗi tệp liệt kê từng `func Test…`, mỗi hàm 1 dòng: giữ bất biến gì; loại (đơn vị / cần PG / cổng AST / E2E / bảng ca); điều kiện SKIP; đột biến nào nó sẽ bắt. Cuối mỗi package: **lỗ** = hành vi quan trọng mà không test nào giữ (đối chiếu "LỖ" trong B1–B4: xác nhận hay bác).
   - **Script / config (sh, py, yaml, json):** làm gì, ai gọi (CI / Makefile / người), đọc biến môi trường nào (chỉ tên), rủi ro. Tệp dữ liệu ca (cases): lược đồ, số ca theo lớp (đếm bằng lệnh), phân bố ca âm.
   - **Biến thể eais-wt (diff / tệp chưa track):** biến thể đổi gì so với f24c0e9, mục đích (thí nghiệm A/B nào), khác `w-prov` ở đâu, có thứ gì chỉ nằm ở biến thể mà không nằm ở main hay w-prov, rủi ro.
3. **Giá trị rút vào danh mục học** theo ID: bài, phép phá, thước.
4. **Mâu thuẫn**: tài liệu nói một đằng, mã làm một nẻo; tài liệu với tài liệu.
5. **Chưa đọc / không chắc**, kèm cách kiểm.

Văn bản cuối trả cho điều phối, ≤ 30 dòng:
- đường dẫn báo cáo;
- số tệp / dòng đã đọc trọn;
- 5 điều quan trọng nhất, kèm tệp:dòng;
- mâu thuẫn;
- lỗ.
