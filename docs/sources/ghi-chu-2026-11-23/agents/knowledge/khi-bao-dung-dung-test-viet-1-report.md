---
name: khi-bao-dung-dung-test-viet-1-report
description: "feedback — user bảo \"stop\" giữa đợt multi-agent: dừng test ngay, agent viết nốt code + commit nhánh tạm, viết ĐÚNG 1 file md report đã làm/còn làm, không push phần chưa qua cổng"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 1878d3df-3f9c-47eb-9038-919616ab6fec
  modified: 2026-10-13T08:45:13.474Z
---

Khi user bảo dừng giữa một đợt nhiều agent ("stop đi, test thì stop, code thì làm tiếp cho xong, ghi hết vào report"):
1. Gửi lệnh dừng cho MỌI agent, rồi tự dừng các tiến trình test đang chạy/đang xếp hàng (lệnh dừng chỉ tới agent ở lượt công cụ kế tiếp, nên chúng sẽ phóng lượt mới — lặp vài nhịp tới khi `ps` sạch).
2. Agent viết nốt code tới khi build/vet được, commit vào nhánh tạm, tạo patch, báo ngắn: xong-có-test-xanh / code-xong-CHƯA-ĐO / chưa làm.
3. Viết ĐÚNG 1 file md (ở chat-crm: `application/docs/architecture/NN-BAO-CAO-….md`): tóm tắt, đã làm theo gói + mức bằng chứng (ĐÃ CHẠY / agent khai / CHƯA ĐO), lỗi cổng đã bắt, còn làm theo thứ tự, câu cần user quyết, trạng thái từng nơi chứa code, lệnh tiếp tục. Rồi DỪNG, không tự phóng đợt sau.

**Why:** 13/10/2026 user hỏi "sao lâu thế", rồi chốt dừng; muốn một chỗ đọc duy nhất thay vì chat dài. Đã làm đúng như trên và user không phản đối.

**How to apply:** "push khi xong và chuẩn" là CÓ ĐIỀU KIỆN — gói còn soát KHONG-DAT thì KHÔNG push dù user đã cho phép push trước đó; ghi vào report là câu cần quyết. Thấy thay đổi lạ trong cây chính (phiên khác đang làm song song) thì không commit, không đụng, không dời HEAD; ghi vào report. Liên quan [[audit-chi-doc-mot-file-output]], [[lam-ngam-den-khi-done-all]].
