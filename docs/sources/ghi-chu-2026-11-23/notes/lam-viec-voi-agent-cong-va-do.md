# Làm việc với agent: cổng nào thật sự chặn được, và đo hệ cổng thế nào

> Chắt lọc 18/11/2026 từ gói `_luu-tru/z-lam-viec-voi-ai.tar.gz` (khung "làm việc với AI" bản 1.0.0, tiền thân của `agent-environment`). Phần lớn đã chuyển vào `agent-environment` (luật lõi, `setup.md` §5 "Khuyên và chặn"). Tệp này giữ phần CHƯA chuyển.

## 1. Nền tảng nào chặn được merge

| Nền | Cổng chặn merge | Chặn được ai |
|---|---|---|
| GitHub | branch protection + required check | mọi người |
| GitLab | protected branch + pipeline bắt buộc | mọi người |
| Jenkins | job gác + protected branch ở git host | mọi người (Jenkins tự nó không chặn merge) |
| Bitbucket | merge check | mọi người |
| CircleCI / Azure / Drone / Gitea | required status ở git host | mọi người (CI chỉ BÁO, git host mới CHẶN) |
| git tự quản, không CI | `pre-receive` | mọi người đẩy lên (cần quyền máy chủ) |
| chỉ `pre-commit` | — | chỉ người đã cài; `--no-verify` lách được |
| chỉ gõ tay | — | KHÔNG phải cổng |

**Bài học cốt lõi**
- CI BÁO đỏ, còn thứ CHẶN được merge luôn là git host. Có CI đỏ mà vẫn merge được thì vẫn chưa có cổng.
- Hook phía AI (`Stop`) chỉ chặn LƯỢT CỦA AI; người gõ tay đi vòng qua hoàn toàn.
- Soát độc lập tìm ra **7 đường vòng** qua Stop hook. Trong đó có một đường do chính hook tự mách cách tắt; bỏ dòng đó rồi vẫn còn 6.
- Kết luận: Stop hook không phải "cổng mạnh nhất". Phải dựng CI / git host TRƯỚC, vì mọi cổng chạy trên máy của bên bị kiểm chỉ là lời khuyên.

## 2. Phá thử chính các cổng (đã đo)

**Hook "đòi bằng chứng" (Stop): 6/6 ca đúng mong đợi**

| Ca | Mong đợi | Thật |
|---|---|---|
| chưa dùng quy ước plan | cho qua | cho qua |
| plan có, mục BẰNG CHỨNG rỗng | CHẶN (rc=2) | CHẶN |
| có câu "đã test, pass hết" mà không có lệnh | CHẶN | CHẶN |
| có bằng chứng kèm lệnh | cho qua | cho qua |
| plan cũ 5 tiếng | cho qua | cho qua |
| cửa tắt tạm | cho qua | cho qua |

Ca thứ 3 là ca đáng tiền: lời khai không thay được lệnh.

**Cổng "đi lạc việc" (sửa ngoài danh sách tệp đã khai): 5/5 ca đúng mong đợi**
- Sửa đúng tệp đã khai: cho qua.
- Lỡ sửa thêm tệp chưa khai: chặn.
- Khai thừa: cho qua kèm cảnh báo.
- Xoá tệp không khai: chặn.
- Không có plan: bỏ qua.
- Dọc đường cổng **chặn oan một lần** (thư mục chứa chính tệp plan), đã vá bằng cách loại trừ sổ sách của công cụ. **Cổng chặn oan là cổng sẽ bị tắt.**

**Soát độc lập tìm ra trên chính khung này**
- Cổng bằng chứng **nhận transcript bịa 100 %**. Vá: cổng TỰ CHẠY lệnh test thay vì đọc lời kể.
- "Vai soát không có quyền sửa" là SAI, vì vai đó vẫn có Bash. Giữ nguyên vai, nhưng đo md5 cây làm việc trước và sau. Ý này nay thành `review_copy.py` + `fingerprint.py` trong `agent-environment`.
- Báo oan với tên tệp tiếng Việt có dấu cách. Sửa: `-z` + `core.quotepath=false`.
- Báo oan việc của đồng nghiệp. Sửa: lọc theo mốc plan ra đời; việc XOÁ thì luôn tính.
- `git mv` giấu việc xoá. Sửa: tính cả tên cũ.
- **Trong CI, cổng drift thấy 0 tệp nên cho qua tất cả.** Xanh rỗng; luật "xanh cũng phải đọc số" ra đời từ đây.
- Kết quả: 6 phát hiện đã đóng, 4 vá một phần, 1 ghi "KHÔNG LÀM".

## 3. Bốn số đo hệ cổng (ai vận hành cũng phải báo được)

| Chỉ số | Vì sao | Xấu đi nghĩa là |
|---|---|---|
| **lỗi thoát lưới / tháng** | thước đo thật duy nhất của cả hệ cổng | cổng đang là trang trí |
| phút người đọc / mỗi thay đổi được gộp | ngân sách thật của con người | tự động hoá đang CHUYỂN việc, không GIẢM việc |
| tuổi của phát hiện chưa xử lý | tìm ra mà không sửa là chưa tìm | đang sản xuất danh sách |
| % vòng lặp do đề bài sai | biết mình đang chỉnh đúng chỗ chưa | đang đổi model trong khi lỗi nằm ở brief |

**Bẫy Goodhart:** tỉ lệ gộp khoảng 46 % (hơn nửa bị từ chối) là LÀNH MẠNH. Thấy số đó rồi nới cổng là cách nhanh nhất giết cả hệ thống.

## 4. Ba tầng danh tính và luật về con số

- **Tầng máy:** viết ≠ soát ≠ gộp.
- **Tầng tổ chức:** viết luật ≠ giữ cổng ≠ duyệt gộp.
- Ghi rõ đang nói tầng nào; cả hai cùng đúng.
- **Con số nào không truy được về một lệnh đã chạy thì XOÁ, không làm mềm.** Ví dụ đã xoá: "quyết định 80 % kết quả", "~30–60 dòng".
- Ca phá thử do chính người viết cổng nghĩ ra thì ghi kèm "chưa có đối thủ độc lập".
