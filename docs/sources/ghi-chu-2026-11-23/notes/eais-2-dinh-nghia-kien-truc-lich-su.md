# EAIS: định nghĩa, hồ sơ tenant, kiến trúc đích, lịch sử

> Chắt lọc 18/11/2026. Số liệu là số ghi trong tài liệu gốc (lịch sử đã soát đủ 56 commit id khớp repo). Nguồn: `00-MUC-LUC.md`.

## 1. EAIS là gì

**Định vị (ADR-0013, 24/10):** EAIS là *kiến trúc tham chiếu*, gồm lõi kiểm soát, các module tuỳ chọn, và ví dụ / case study. Fuel là một case study. EAIS KHÔNG phải "nền tảng".

**Nói bằng lời chủ doanh nghiệp:** EAIS đứng giữa phần mềm của công ty và AI, và quyết:
- số lấy từ hệ nào thì chuẩn;
- người hỏi được xem tới đâu;
- câu nào tra thẳng, câu nào mới cần AI;
- câu trả lời có khớp bằng chứng không;
- thao tác ghi có được phép không.

**User story vận hành:** khách mới chỉ cần "điền hồ sơ"; khách thứ N tốn công như khách thứ 2.

**Một tenant hỏi kiến thức khác hẳn RAG thuần.** Ca kiến thức (KO): 24/24 câu là kiến thức nghề, 0 câu tra số; khách cần một chuyên gia R&D có dẫn chứng.
- Kho dùng để làm giàu ngữ cảnh và để dẫn chứng, không để huấn luyện.
- Fine-tune là cổng đóng.

## 2. Hồ sơ tenant (đích)

**Sáu nguyên tắc**
1. Một mã, nhiều hồ sơ; lõi không có `if tenant`.
2. Kênh là bộ chuyển với hợp đồng vào / ra cố định; EAIS giữ lịch sử, không đọc DB của kênh.
3. Nhà cung cấp gắn theo vai và theo tenant; mọi ngưỡng gắn với tên model.
4. Hành vi có `version` + `effective_from`, và được ghi vào vết.
5. Mức dữ liệu ra ngoài là luật cứng: vượt mức thì không khởi động.
6. Mỗi cơ chế phải dùng được cho ≥ 2 miền (ADR-0015).

**Khung hồ sơ:** `kenh`, `muc_du_lieu_ra_ngoai`, `nha_cung_cap`, `vai_tro`, `che_do_tra_loi`, `kieu_y`, `loai_nguon`, `bo_do`.

- `che_do_tra_loi`:
  - `chi_bang_chung`;
  - `bang_chung_va_kien_thuc_nghe`.
- `kieu_y` (luật cho từng loại ý trong câu trả lời):
  - bằng chứng phải dẫn nguồn;
  - kiến thức nghề phải có nhãn;
  - số phải có nguồn, hoặc có nhãn loại số (số người hỏi đưa / số tra bảng / số tính ra).
- `loai_nguon`:
  - **căn cứ**: tài liệu của khách, của nhà sản xuất;
  - **tham khảo**: sách, đồ án của người khác, research;
  - **không bao giờ dùng**: tin chat, ghi chú nội bộ, đính chính chưa duyệt.

**Mức dữ liệu ra ngoài**

| Mức | Được phép |
|---|---|
| M0 | chỉ trên máy. Chế độ "kiến thức nghề" chỉ bật khi model cục bộ qua được bộ đo; không thì lùi về RAG chặt |
| M1 | thêm model ngoài, qua proxy |
| M2 | thêm nhúng / xếp lại ở ngoài |
| M3 | thêm tra web, có nhãn "nguồn ngoài", không trộn vào kho |

Ảnh, tệp, lịch sử: mỗi loại phải được cho phép riêng.

## 3. Kiến trúc đích (sau audit gốc 04/11)

- **Cầu chỉ là kênh:** xác thực, chống trùng, chia tin. Không chứa năng lực.
- **EAIS đi một đường duy nhất:**
  - S2 đọc số theo ngữ pháp cụm số;
  - phiên hội thoại do EAIS giữ;
  - "kế hoạch câu": model đề xuất JSON, bộ kiểm tất định duyệt;
  - S6 tra lai: RRF; lọc TRƯỚC theo tenant / ACL / hiệu lực / loại tài liệu (kind), rồi mới xếp lại; có sàn liên quan cho từng đoạn, k động;
  - một hàm duy nhất lắp ngữ cảnh;
  - cổng "đoạn này có trả lời câu hỏi không";
  - S9 kiểm theo kiểu số.

**Lộ trình 0a → 12, mỗi bước đổi đúng một thứ**

| Bước | Việc |
|---|---|
| 0a–0g | nền đo |
| 1 | luật phủ = 0 (thành tham số pack) |
| 2 | S2 |
| 3 | S9 kiểm theo loại số |
| 4a / 4b | sàn liên quan / cổng chạy bóng |
| 5 | kho có phiên bản |
| 6 | kind |
| 7 | danh mục mã |
| 8 | kế hoạch câu |
| 9 | phiên hội thoại |
| 10 | chế độ trả lời |
| 11 | cầu trở về vai kênh |
| 12 | cắt tài liệu theo cấu trúc |

Ba ADR cần viết: A hồ sơ tenant tri thức · B ranh giới kênh · C kho có phiên bản và kind.

**Phần đã đúng, phải GIỮ NGUYÊN**
- Lõi không có chữ nào của ngành sơn; tenant lấy từ principal, không từ thân yêu cầu.
- Gần như không bịa: 0 câu bịa ở 3/4 bộ đo.
- Vết S0–S10 mang theo phiên bản pack / code / data. Không lưu được vết thì không giao câu trả lời.
- Lọc trước rồi mới xếp; RRF không cộng thẳng hai thang điểm.
- Thiếu vector thì báo lỗi rõ, không âm thầm hạ về tìm từ khoá.
- Bằng chứng được bọc thẻ để chống chèn lệnh.

## 4. Roadmap và thước đo nền

**Chấm EAIS theo thước 24 câu (05/11):** ĐẠT 11 · KHÔNG ĐẠT 12. Các cổng MVP M1–M5: 0/5. Thước đo nằm ở `do-va-cham-ai.md` §1.

**Năm câu hỏi chung trước mọi nấc mới (Q1–Q5)**
1. Có đúng bài toán không?
2. Phần này tất định hay xác suất?
3. Các bên có cùng một bức tranh không?
4. Đã chạy thật chưa?
5. Có người chấm mù không?

**Ba tầng:** lõi giữ nguyên · 8 đường module (V T R E C M A L) · case study là nơi luyện. Khuyên phương án B: EAIS là "lò luyện" tham chiếu theo ADR-0013; việc học về người và quy trình đứng ngoài EAIS.

**Giai đoạn 0 (làm trước mọi nấc mới)**
- 24 commit chạy qua CI.
- 221 test cần Postgres chạy trên một Postgres dùng một lần.
- Có tệp STATUS.
- Có khuôn soát mù.
- Đo pass^3 và có cột chi phí.
- Bộ đếm tắt mềm.
- Có sự đồng ý của tenant.

## 5. Lịch sử phát triển

| Giai đoạn | Mốc |
|---|---|
| 19–20/10: ra đời | từ bài toán "4k lít dầu qua Zalo". MVP của WIN chỉ có QUERY; luồng S0–S10, 7 cổng G1–G7. Ngày 20/10 tự đính chính: chỉ 3/7 cổng là vô điều kiện |
| 20–24/10: nở ra | 7 mặt phẳng, luồng L0–L10. Riêng ngày 23/10 có 355 commit |
| Đổi tên 4 lần | EAIS → EACL (`f4118f1`) → EAIS (D-RM-02) → "Integration Reference Architecture" (ADR-0013, `575ea26`) |
| 24–25/10: thu lại | audit vNext → ADR-0013…0017; push `c4f6f6e`. Phán quyết: giữ và tách dần, không viết lại |
| Quy mô mã | 80 tệp .go (`977168c`) → 331 (`c4f6f6e`) → 383 (`f24c0e9`) |
| 26/10–05/11: tenant thật đầu tiên | bot thật bật 28/10 09:04: cùng 10 câu, EAIS 0/10, model + lời dặn nghề 6/10. Dừng toàn bộ 05/11 15:58. Bài học: `eais-1` |

**Trạng thái 05/11**
- Test: 2.462 tên, trong đó 2.236 pass / 1 fail (do môi trường) / 225 skip (221 skip vì không có Postgres).
- L4 WORKFLOW và L5 EVENT: 0 dòng mã.
- MVP M1–M5: 0/5 cổng.
- Chưa có xác thực thật: `serve` chỉ chạy được ở chế độ `-dev`.

**Mã còn ở đâu:** repo `luannt2002/enterprise-ai-control-layer` (riêng). Mọi nhánh và worktree đã đẩy lên nhánh `backup/20261118/…` ngày 18/11; worktree `w-prov` có các bước 0b–10 chưa commit.
