# Sở thích và cách làm việc của chủ máy — áp mọi dự án

Chủ của các luật cá nhân. Chuyển về đây ngày 16/11/2026 từ memory và skill `code-en-doc-vi`; tệp gốc ghi trong ngoặc, ở `~/.agents/knowledge/`.

## Ngôn ngữ
- Trả lời, báo cáo, docs, comment, commit message: **tiếng Việt**. Identifier, lệnh, tên tệp: **tiếng Anh**. Giữ nguyên keyword kỹ thuật; không đổi API hay mã của bên thứ ba chỉ để dịch (`tra-loi-bang-tieng-viet`, skill `code-en-doc-vi`).
- Skill dùng chung: tên và thân viết 100% tiếng Anh, tự kích hoạt qua `description`; sản phẩm do skill tạo ra viết tiếng Việt (`skill-viet-tieng-anh-tu-kich-hoat`).

## Ranh giới
- **Không đụng màn hình** của người dùng: không chụp màn hình, không click, không mở hay đóng cửa sổ, không kill VS Code hay trình duyệt. Thử nghiệm chạy headless (`khong-dung-man-hinh-user`).
- **Báo trước mọi bên thứ ba** (LLM, embedding, OCR, API, phần mềm cài thêm): dùng gì, dữ liệu có ra ngoài không (`bao-truoc-moi-ben-thu-ba`).
- **Không commit hoặc push khi chưa được cho phép, cho đúng lô đó.** Máy ép bằng luật `ask` (`khong-commit-khi-chua-cho-phep`).

## Quyết định và hỏi
- Quyết định thiết kế quy trình, skill, agent: **tự quyết** bằng tài liệu, paper và phép thử đỏ → xanh. Báo cáo cuối **không để mục "nghi"**. Chỉ hỏi chủ máy về commit/push, xoá dữ liệu, bên thứ ba mới (`tu-chung-minh-bang-test-khong-hoi-chon`).
- Tự kiểm trước khi hỏi. Thứ chỉ người dùng biết (link, tên) thì hỏi, đừng tra web (`tu-kiem-truoc-khi-hoi`).
- Khi phải hỏi: **một câu mỗi lượt**, đủ ngữ cảnh (`hoi-quyet-dinh-bang-report`).
- Khi đánh đổi: không bỏ tính năng, không ẩn dữ liệu; gắn nhãn hoặc hạ mức (`khong-bo-khong-an-tu-quyet`).

## Nhịp làm việc
- Phạm vi đã chốt → làm liên tục tới khi xong hết. Báo tiến độ khoảng 5 phút một lần. Chỉ dừng khi xong hoặc khi cần quyết định sản phẩm (`lam-ngam-den-khi-done-all`).
- Người dùng bảo dừng giữa chừng: dừng test ngay, viết đúng một báo cáo (`khi-bao-dung-dung-test-viet-1-report`).
- Việc vừa sức thì tự làm, hạn chế subagent. Mặc định **một** lượt soát ở cổng trước khi commit; soát giữa chừng chỉ khi người dùng yêu cầu (`han-che-subagent-lam-truc-tiep`, skill `delegating-work`).
- Viết theo nhịp người đọc: một cửa vào, không sản xuất tài liệu nhanh hơn người đọc tiêu thụ (`chong-workslop-viet-theo-nhip-doc`).
- Phân vai model **mặc định**: viết plan dùng model rẻ hơn; viết mã và soát dùng model mạnh nhất đang bật. Dự án được đổi phân vai khi **đã đo** chi phí và chất lượng trên việc thật, ghi số đo ấy trong `AGENTS.md` của dự án; `rule_conflicts` R11 liệt kê (WARN, gộp theo dự án) mọi chỗ dự án giao model để chủ máy duyệt, KHÔNG có dòng miễn trừ nào (agent không tự miễn được). Người thi hành được quyền phản biện plan (skill `superpower` §2b cũ).
