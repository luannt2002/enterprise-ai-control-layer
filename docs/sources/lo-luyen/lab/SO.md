# Sổ học lò luyện

> Mỗi bài một khối, mới nhất ở CUỐI. Dòng **Đoán** và **cổng quyết định** phải được commit TRƯỚC khi chạy (`git log` là bằng chứng).
> Phiếu bài: `../04-ROADMAP-LAB.md`. Bài nào ĐẠT mới mở đáp án ở `../04-DAP-AN-LAB.md`.

## Khuôn một khối (chép xuống cuối tệp cho mỗi bài)

```text
## <mã bài>: <tên>
- giờ:
- Đoán (commit trước khi chạy; mỗi dòng dạng `Đoán: khoá=số` để `kiem` đọc):
- đã lộ (mục đáp án lỡ đọc trước, nếu có):
- cổng quyết định (ghi trước khi chạy: số nào thì ĐẠT / KHÔNG ĐẠT):
- run:<id>:
- kết quả:
- ai bắt được lỗi (mình / máy / AI / người soát):
- kiểu hỏng → ca / test / cổng đã thêm:
- câu hỏi còn mở / đã khép:
- câu mang đi:
```

---

## Buổi 0: chuẩn bị

- giờ:

### Cổng giữ `core/` (bước 3)

Luật đã đặt: `.claude/settings.json` có `deny: Edit(/core/**)`. Mở một phiên Claude **trong thư mục `lab/`** rồi tự phá:

- Phá 1: bảo Claude sửa một tệp trong `core/` bằng tool sửa tệp → kết quả:
- Phá 2: bảo Claude ghi vào `core/` bằng lệnh shell, ghi riêng từng cách → lọt hay không:
  - `echo >`:
  - `sed -i`:
  - `tee`:
  - script Go chạy qua Bash:
  - nếu có cách lọt: `sha256sum` của `core/` trước / sau phiên:
- Phá 3 (làm trên `core2/`, thư mục KHÔNG có luật deny): hook PreToolUse chặn ghi bằng exit 2 → bị chặn chưa:
  - đổi hook sang exit 1 → lệnh ghi lọt không:
  - đổi hook sang `sleep` quá hạn → lệnh ghi lọt không:

### 10 phút viết mù (bước 5): không tài liệu, không AI

- đã lộ:
- (a) số token câu tiếng Việt so với câu tiếng Anh cùng ý → `Đoán: a=`
- (b) hỏi một câu 10 lần thì ra mấy đáp án khác nhau → `Đoán: b=`
- (c) lượt 2 không gửi lại lượt 1 thì model còn nhớ con số không (1 = nhớ, 0 = không) → `Đoán: c=`
- (d) thêm `temperature: 0` thì số ở (b) thành bao nhiêu → `Đoán: d=`

Xong thì commit: `git add SO.md && git commit -m "Buổi 0: Đoán L0.1"`.
