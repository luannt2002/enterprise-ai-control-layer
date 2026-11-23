# Bộ chuẩn hoá tri thức — tenant "trợ lý R&D sơn" (gỗ + kim loại, hệ nước)

> **Nguồn:** `audit-uc-2026-10-30/` (AUDIT-USE-CASE + B1–B4), `eais/LOI-DAN-NGHE-v2.*`, `eais/KO14b-CHAM-MU.md`, `cau-that/` (10-cau.json, AUDIT-NHOM-TAM, AUDIT-GOC-RE-2810, mock/kich-ban.json), `eais/pack/`, `eais/kho/docs/`, 15 PDF + 2 ảnh TDS ở góc GÓI. Không đọc `holdout/`.
> **Phiên bản:** 0.1.0 (30/10/2026) · **Trạng thái:** `draft` toàn bộ. RIÊNG TƯ — không đưa vào repo.
> **Đã không làm:** sửa kho / pack / EAIS / repo / cầu; gọi cổng, model, internet, embedding; tạo DB. Lệnh chứng minh không ghi ra ngoài thư mục này: `find GÓI -type f -newer GÓI/audit-uc-2026-10-30/AUDIT-USE-CASE-RD-SON.md -not -path '*/eais/chuan-hoa/*'` ⇒ chỉ ra chính tệp mốc.

## Tệp
| Tệp | Nội dung | Số mục | Trạng thái | Kiểm máy |
|---|---|---|---|---|
| `role/LOI-DAN-v3.txt` | lời dặn vai v3 = v2 + kim loại (gỉ chớp, bám dính, tiền xử lý) + nguồn / liều / an toàn + ảnh 2 nhánh | thân **3 058** ký tự (trần 3 200) | draft, **chưa đo** | `grep -v '^# ' role/LOI-DAN-v3.txt \| python3 -I -c "import sys; print(len(sys.stdin.read()))"` |
| `role/GHI-CHU.md` | đo độ dài, bảng thay đổi so với v2, rủi ro, **đề xuất 3 vai theo người** | 7 khối đổi · 3 vai · 4 điều kiện bật | draft | — |
| `skills/*.md` | 5 thẻ: `tra-so-lieu-tds`, `kien-thuc-nghe`, `chan-doan-loi-mang`, `so-sanh-thiet-ke-cong-thuc`, `xa-giao` (khi nào dùng, hỏi thêm ≤ 2, nguồn ưu tiên, khuôn, cấm, câu thật) | 5 thẻ · câu thật mỗi thẻ: 2 / 9 / 4 / 3 / 3 · chẩn đoán: 10 lỗi, 5 nhóm, 20 dòng mã chuẩn (19 đã kiểm tên theo B3 / của khách, 1 dòng gộp 14 mã chưa kiểm) | draft, chưa nối vào máy | 21 đoạn trích khớp nguyên văn câu thật, 0 lệch |
| `dataset/tds/tds-facts.yaml` | bảng TDS / SDS có cấu trúc: thuộc tính có kiểm soát, giá trị nguyên văn, đơn vị, phương pháp, **cơ sở %**, **loại** (điển hình / quy cách / không ghi / định hướng), trang, tệp, `authority` | 17 sản phẩm (15 PDF + 2 ảnh) · **137 dòng** · 17 dòng liều (11 tổng công thức, 3 theo bột màu, 3 không ghi) · 14 mã thiếu TDS | draft | `python3 -I dataset/tds/kiem-tds.py dataset/tds/tds-facts.yaml GÓI` ⇒ `dong=137 loi=0`; `--phang` in bảng phẳng TSV |
| `dataset/tds/kiem-tds.py` | cổng: mỗi giá trị PDF phải có trong chữ của đúng trang (không dính số khác); ảnh: lượt 1 = lượt 2; đủ trường | phá thử **8/8 bị bắt** (sửa số, sai trang, gán liều mã khác, đổi hoạt chất, bỏ cơ sở %, ảnh lệch…) | draft | lệnh phá thử: thay một giá trị trong bản sao yaml rồi chạy lại ⇒ rc=1 |
| `dataset/tu-dien-vi-en.yaml` | thuật ngữ khách ↔ tiếng Anh | **99 mục** · 35 có ví dụ câu thật | draft, khách chưa duyệt | ví dụ đối chiếu nguyên văn: 35/35 khớp (1 lỗi trích được cổng bắt và sửa) |
| `dataset/cau-vang/khung.json` | khung câu vàng: mã, câu nguyên văn, loại, cần dữ kiện, nguồn dự kiến; `dap_an` / `nguoi_ky` = `null` | **23 câu** (13 kiến thức nghề, 4 chẩn đoán, 2 so sánh / thiết kế, 1 tra TDS, 3 xã giao; 4 có ảnh) | draft, 0 / 23 đã ký | câu lấy thẳng từ tệp nguồn bằng script, 3 câu ảnh tối chỉ có bản trích (`cau_day_du: false`) |
| `dataset/SUA-KHO.md` | lỗi dữ liệu trong kho cần khách xác nhận + khoá mock dính | **7 mục** (S1–S7) · **8 khoá mock** | draft | lệnh `grep` / python ở từng mục |
| `VONG-HOC.md` | vòng học (hàng chờ H1–H5, ai duyệt, 8 đích, chỉ số, cổng bật) + **quy trình 10 bước dùng lại** kèm bẫy đã gặp | 5 nguồn hàng chờ · 8 đích · 10 bước | draft, chỉ giấy | — |

**Thẻ skill và lời dặn chưa được máy dùng.** Lời dặn v3 thay được v2 bằng cấu hình cầu (sau khi đo). Thẻ skill cần mã ở cầu để chọn thẻ theo dấu hiệu câu; trước đó chúng là checklist cho người soát và nguồn để soạn câu vàng.

## Việc chờ khách (một lượt xin, 5 mục, xếp theo giá trị)
1. **TDS PDF** của nguyên liệu sơn kim loại: **CTD-6082, FR-3102** (ưu tiên 1), Texanol, DPnB, MT-4100; kèm **PDF gốc PA-4853 / PA-4855** (thay 2 ảnh).
2. **Xác nhận 4 điểm dữ liệu:** Tg ↔ MFFT của PA-4853 / 4855 (SUA-KHO S1) · MT-902 có phải MT-822 (S3) · AMP96 có phải OS-196 (S4) · % trong bảng công thức tính trên dung dịch pha loãng hay sản phẩm gốc (S6).
3. **Ký đáp án** câu vàng — bắt đầu 10 câu C1–C10; `cau-that/DAP-AN-10-CAU.md` (agent soạn) chỉ đưa làm nháp để chị sửa.
4. **Số phút duyệt mỗi tuần** chị dành được, và 3–5 câu thật mới mỗi tuần (nhất là câu đọc TDS và sơn kim loại).
5. **Đồng ý dữ liệu:** báo chị việc câu hỏi + đoạn kho đã đi qua proxy model (A3); xin đồng ý từng luồng, cả phía **công ty**; ai trong nhóm được đọc tài liệu nội bộ / danh sách nguyên liệu (role/GHI-CHU §4).

## Phản biện brief
1. **"Bộ chuẩn hoá" chưa làm bot trả lời chuẩn hơn ở lần hỏi tới**: không thứ nào ở đây được nối vào cầu / EAIS (đúng luật brief). Giá trị sớm nhất vẫn là bật lời dặn (sau đo) + nạp bảng TDS — cả hai cần một bước của chủ dự án.
2. **Đầu tệp trong `LOI-DAN-v3.txt`** dễ bị dán cả vào model; tôi giữ theo brief nhưng đánh dấu `# ` và ghi lệnh lọc. Nên tách ra nếu người vận hành không lọc.
3. **"Nhập tay 2 lần độc lập"**: tôi là một người đọc 2 lượt (ảnh nguyên + ảnh cắt phóng to), **không phải 2 người độc lập**; xin PDF gốc rẻ và chắc hơn (B4 M8).
4. **Khoá Tg rộng hơn brief nói:** không chỉ M146 / M043 mà **8 khoá mock** dính; M043 còn ép chữ "điển hình" trong khi bảng PA-4855 ghi "Specification Property".
5. **Bộ 23 câu lệch mẫu**: 1 câu tra TDS, 2 câu kim loại, 0 câu phủ định. Không tự soạn thêm để cho "đủ" — lấy từ vòng học.
6. **Cổng kiểm TDS còn hở**: kiểm "giá trị có trên trang", chưa kiểm "giá trị đứng cạnh đúng nhãn" (ghi `shortcut:` trong mã); 20 giá trị ngắn đã soát bằng mắt.

## Chưa làm / chưa kiểm
- Không tự kiểm lại trên web các mã tiêu chuẩn của B3 (cấm internet) — "đã kiểm tên" nghĩa là **B3** đã kiểm.
- Kiến thức nghề trong thẻ (bảng lỗi → giả thuyết, gỉ chớp, bám dính kim loại) là kiến thức chung agent viết, **chưa ai duyệt**.
- Chưa có người thứ hai soát bảng TDS (luật người chấm ≠ người làm): đây là bản tự soát của một người.
- Nháp ở scratchpad `chuan-hoa/` (chữ TDS, ảnh cắt, `q.json`, script sinh khung) — không có chữ sách; xoá khi xong.
