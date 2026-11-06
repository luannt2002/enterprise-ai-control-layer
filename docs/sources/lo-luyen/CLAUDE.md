# CLAUDE.md của lò luyện: chỉ một mạch việc

> Chủ dự án chốt ngày 06/11/2026: ở repo EAIS bây giờ **chỉ** làm lò, tức học từ gốc lên theo `README.md` của thư mục này. Làm việc khác là lạc đề.

## Mạch chính (không đổi trừ khi chủ dự án đổi)

1. Viết tệp sâu `keyword/NN-*.md` **theo đúng số** ở `README.md` mục 2, mỗi lần một tệp:
   - khuôn và chuẩn: skill `hoc-sau-keyword`;
   - phần riêng của lò: skill `viet-keyword`.
2. Mỗi tệp phải đi tới **luồng EAIS thật**:
   - các bước S0–S10, C0–C7 và 4 luồng a–d (`README.md` mục 1.2–1.4);
   - mỗi `tệp:dòng` đều đã kiểm.
3. Viết xong tệp nào thì tự soát tệp đó ngay (SELF REVIEW), cập nhật dòng trạng thái ở `README.md`, rồi sang tệp kế.

## Phạm vi: việc của phiên lò, và việc KHÔNG phải của nó

| | Việc của phiên lò | Không phải (giao phiên khác) |
|---|---|---|
| lò | tệp keyword, lab, README, skill, nhật ký trong thư mục này; soát và sửa chúng | — |
| EAIS | đọc mã ở `f24c0e9` để trích `tệp:dòng`; chạy test có sẵn để làm bằng chứng | sửa mã hay tài liệu EAIS ngoài thư mục này; ghi ĐỀ XUẤT vào `log/HANG-DOI.md` |
| subllm (dịch vụ lò **gọi** tới) | gọi `127.0.0.1:18080` từ lab; giữ chỗ lò nhắc tới subllm (cách gọi, đường dẫn tài liệu) **khớp bản subllm hiện tại** | sửa mã, `.env`, bin, khởi động lại subllm, cổng tạm `subllm-lan` → phiên subllm |

## Luật chống lạc đề

- **Dòng đầu mỗi câu trả lời** trả lời đúng câu chủ dự án hỏi: đã xong gì, chưa gì, đang ở keyword nào.
- **Việc phát sinh** (soát tài liệu của agent khác, chỉnh skill, dọn tệp, đổi cấu trúc):
  - chỉ làm khi chủ dự án giao **đích danh**, và làm phần **tối thiểu**;
  - làm xong thì quay lại mạch chính **ngay trong lượt đó**;
  - không được giao thì ghi một dòng vào `log/HANG-DOI.md`, không làm.
- **Không** sửa mã hay tài liệu EAIS ngoài thư mục này.
- **Không** tạo thêm tệp hướng dẫn, mục lục hay báo cáo. Một cửa vào là `README.md`.
- Cuối mỗi lượt báo một dòng: `đang ở NN · đã viết: … · còn: …`.

*Đã trả giá 06/11/2026:* chủ dự án hỏi "đã viết các tệp keyword chưa". Mình lại đi soát tài liệu của agent khác, chỉnh skill, sửa lại 01–05, trong khi 06–17 vẫn chưa có tệp nào.
