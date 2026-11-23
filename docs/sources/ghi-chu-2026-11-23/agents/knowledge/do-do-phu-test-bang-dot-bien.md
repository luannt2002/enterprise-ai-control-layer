---
name: do-do-phu-test-bang-dot-bien
description: "Đo độ phủ test phải bằng ĐỘT BIẾN — mọi proxy (đếm tệp test, grep endpoint, tin màu xanh) đều sai theo cả hai chiều"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: b7f118ad-9f39-4104-a321-11893505edaf
  modified: 2026-08-23T12:55:23.682Z
---

Muốn biết một tệp có lưới test hay không, **chỉ có một phép đo đúng: cố ý phá rồi xem có gì đỏ không.** Mọi cách gián tiếp đều sai, và sai theo **cả hai chiều** — báo có lưới khi không có, và báo không có khi đang có.

Đo được 23/08 trên `labs_crm/project-java`, ba proxy đều hỏng:

| proxy | kết quả | sự thật |
|---|---|---|
| đếm tệp test nhắc tên lớp | `TeamGroupRepository` ra 1 → tưởng có | tệp đó là arch-test, **không chạy dòng nào** |
| grep chuỗi endpoint HTTP | `ReportScheduleRepository` ra 0 → tưởng trống | có `ReportScheduleRepositoryIT` gọi thẳng tầng repository |
| tin bộ test đang xanh | `EmailOutbox` **4 bài xanh** → tưởng an toàn | 4 bài chỉ đếm dòng + đọc `status`, **không bài nào nhìn giá trị** |

Ca thứ ba là ca đắt nhất: đảo hai tham số `to`↔`subject` (thư gửi tới **dòng tiêu đề** làm địa chỉ) mà cả 4 bài vẫn xanh. Tin cái nhãn "có lưới" thì đã ship kèm câu "kiểm răng đạt" — trong khi phép kiểm không có răng.

**Cách phá cho đúng:** đảo hai tham số **cùng kiểu** (`String`↔`String`) trong một câu SQL. Trình biên dịch im, kết quả vẫn là một dòng hợp lệ, chỉ trỏ sai. Đó là lớp lỗi tệ nhất và cũng là phép thử sắc nhất.

**Bẫy ngược lại — đòn phá không đỏ không có nghĩa là lưới hỏng.** Bỏ vế `WHERE deleted_at IS NULL` khi *dựng* index không làm test đỏ, và **test đúng**: index PHẦN cần câu mang đúng vế, nhưng index ĐẦY ĐỦ vẫn phục vụ được câu có thêm vế. Phản xạ sai lúc đó là sửa test cho nó đỏ. Hỏi trước: *"đòn phá này có thật sự làm hỏng hành vi không?"*

Xem [[tri-dut-diem-khong-fix-tam]] (§1 kiểm răng hai chiều) · [[crm-projectjava-build-verify]].
