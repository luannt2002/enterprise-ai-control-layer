# Bài học kỹ thuật đã trả giá — áp mọi dự án

Mỗi dòng là một luật đã sinh ra từ sự cố thật. Chi tiết (vì sao, ngày, số đo) nằm ở tệp memory ghi trong ngoặc, thư mục `~/.agents/knowledge/`. Chuyển về đây ngày 16/11/2026, vì memory chỉ nạp khi mở phiên đúng một thư mục và không tới subagent.

## Kiểm chứng
- Cổng chạy nền: **rỗng không phải xanh**. Kiểm số test theo tên > 0; lệnh nền dùng đường dẫn tuyệt đối (`background-gate-empty-is-not-green`).
- Đo độ phủ test bằng **đột biến**. Đếm tệp test, grep endpoint hay nhìn màu xanh đều không phải bằng chứng (`do-do-phu-test-bang-dot-bien`).
- Gỡ mutant hay thử nghiệm: **chép bản sao trước**, không dùng `git checkout` trên cây có thay đổi chưa commit (`hoan-tac-mutant-bang-ban-sao`).
- Chấm chỉ 2 lớp `DAT` / `KHONG-DAT`; "đạt một phần" là `KHONG-DAT` (`cham-2-lop-dat-khong-dat`).
- Soát phải chấm theo **yêu cầu gốc** của người dùng lẫn sự thật trong code, không chỉ "khớp spec" (`soat-phai-cham-dung-yeu-cau-goc`).
- Audit chỉ đọc: đúng **một** tệp output, không tạo tệp nháp, kể cả trong scratchpad; tự chứng minh repo không đổi. Luật này bị vi phạm 7 lần ngày 23/11, nên phải ép bằng cơ chế: đưa agent **bản chép dùng-xong-bỏ** thay vì cây thật, và Python luôn chạy `-I -B` (vì `-I` một mình vẫn ghi `.pyc`) (`audit-chi-doc-mot-file-output`).
- Đo hành vi regex, parse, tách từ bằng **đúng runtime đích**. `grep -P` ở locale C coi byte ngoài ASCII là ký tự không thuộc từ, nên `\b` khác `re` của Python với chữ có dấu; ngày 23/11 đã kết luận sai vì vậy (`do-bang-runtime-dich`).
- Lấy `load1` làm cổng cho việc chờ mạng là sai: load đếm cả tiến trình đang chờ mạng. Đo 08/09: `load1=6.59` trong khi CPU chỉ dùng 22–27% (skill `superpower` §3 cũ).

## Thao tác nguy hiểm
- Cờ `--force` (`db:push --force`, `push --force`) là **tín hiệu dừng lại đọc**. Ngày 22/08 đã xoá mất 3 bảng thật (`drizzle-push-xoa-bang-that`).
- Trước khi đổi tên hoặc dời thư mục: `find / -lname '*<tên>*'` để tìm symlink trỏ vào nó (`doi-ten-thu-muc-kiem-symlink`).
- Chạy server nền để test: `cd X && cmd & P=$!` bắt pid của subshell, nên kill hụt. Sau khi tắt phải kiểm `ss -ltnp` (`chay-nen-test-bat-pid-dung`).
- Trị dứt điểm, cấm fix tạm; không tin agent tự khai (`tri-dut-diem-khong-fix-tam`).

## Code và repo
- Trước khi thêm field, entity hay query: **đọc pattern nền** sẵn có (BaseEntity, bảng config…) (`code-read-base-patterns-first`).
- Không hard-code tên nhà cung cấp, endpoint, tên model vào code, test hay docs; chỉ ghi trong `.env` (`khong-hard-code-nha-cung-cap`).
- Repo công khai: trước khi push, quét IP nội bộ, tên dự án riêng, tên máy, tên routine (`repo-cong-khai-che-ten-rieng`).
- GitHub push-protection chặn fixture secret giả trong test: tách chuỗi sau tiền tố; không bấm "allow" (`github-push-protection-test-secret-fixtures`).
- Giao việc cho agent hoặc hệ khác bằng **một** tệp md tự chứa (`giao-agent-mot-tep-md-tu-lam`).
- Chỉ kết luận "commit chưa có trên server" sau khi `git fetch`; ngày 23/11 có 2 báo động nhầm. `xoa_duoc.py` tự báo LOI khi còn nhánh server chưa tải về mà có commit chưa chứng minh được (`fetch-truoc-khi-ket-luan-server`).

## Săn điểm mù — đã trả giá
- 10/09/2026: cả buổi chỉ vá đúng thứ được hỏi. Ba phát hiện đắt nhất (Postgres rảnh gấp 150 lần vì nghẽn ở Go; reaction/receipt không gom lô; đĩa còn 15%) đều do người dùng gợi ra hoặc đo vào phút chót.
- 05/11/2026: 9 ngày vá trong một khuôn sai. Năng lực khách cần đã được chọn từ ngày đầu nhưng làm ở kênh ngoài hệ, không hạn, rồi xếp vào bước 10. Bốn bản phân tích gốc đầu sai vì đọc sổ ghi chưa đủ: viết gốc chỉ từ điều đã đối chiếu nguồn. Ví dụ quy trình khuôn cho một dự án: skill `khuon-bai-toan` trong repo EAIS.
