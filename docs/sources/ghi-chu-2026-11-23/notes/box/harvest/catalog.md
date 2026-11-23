# Catalog harvest: box (máy điều phối)

Logic và tính năng rút từ việc thật trên máy này, dùng chung cho nhiều dự án. Mỗi lần harvest có một báo cáo ở `runs/`. Trạng thái chỉ lên VERIFIED khi có người khác kiểm lại; không tự gán.

| ID | Name | Becomes | Grade | State | Where (path / skill / script) | Last replay (date: result) |
|---|---|---|---|---|---|---|
| LOGIC-001 / FEAT-001 | Chấm repo xoá được chưa, không kết luận "còn riêng" khi chưa fetch | script | A | TESTED | `~/backup-doi-may-20261118/xoa_duoc.py` + `test_xoa_duoc_fetch.sh` | 2026-11-23: T1–T4 đạt; 2 đột biến bị bắt; 2 repo thật giữ kết luận |
| LOGIC-002 | Đo hành vi bằng chạy mã gốc trên runtime đích, có đối chứng | luật + đề xuất skill | A | luật: IMPLEMENTED; skill: PROPOSED | `~/.agents/rules/lessons.md` (`do-bang-runtime-dich`); script mẫu ở `~/application/notes/du-lieu/nghien-cuu-20261123/thu_*.py` | 2026-11-23: 4 script, đối chứng đúng chiều |
| LOGIC-003 / FEAT-002 | Agent chỉ-đọc: bản chép dùng-xong-bỏ, không ghi ngoài kết quả, Python `-I -B` | luật + hook/khuôn brief | A/B | luật: IMPLEMENTED; hook: PROPOSED | `lessons.md` (`audit-chi-doc-mot-file-output`) | 2026-11-23: đo `-I` ghi 1 `.pyc`, `-I -B` ghi 0 |
| LOGIC-004 | Độ phủ đọc code = danh sách giao ∪ trích tên ở ghi chú đợt trước | script | B | IMPLEMENTED_UNTESTED | `~/application/notes/du-lieu/nghien-cuu-20261123/do_phu_doc.py` | 2026-11-23: workgpt 338/369 tệp (98,1% dòng); ragbot 652/652 |
| LOGIC-005 | Dữ liệu dẫn xuất trong tài liệu sinh từ một cột nguồn, chặn bằng cổng | check | A | IMPLEMENTED_UNTESTED (chạy tay) | `~/application/notes/du-lieu/nghien-cuu-20261123/kiem_fanin.py` | 2026-11-23: bản sửa lệch 0; bản cũ lệch 45; 2 đột biến bị bắt |
| LOGIC-006 | Sửa một khẳng định thì grep mọi tài liệu cùng cụm | checklist | B | PROPOSED | — | 2026-11-23: "86/50%" ở 8 chỗ trong 5 tệp |
| LOGIC-007 | Tự mở code kiểm phát hiện nặng trước khi báo | dùng lại luật đã có | B | (luật có sẵn) | `lessons.md` (`tri-dut-diem-khong-fix-tam`) | 2026-11-23: 11/11 khớp; 2 báo động giả bị chặn |
| LOGIC-008 | Thiếu parser mermaid để kiểm cú pháp sơ đồ | tích hợp (bên thứ ba) | C | PROPOSED, NEEDS_VALIDATION | — | — |
