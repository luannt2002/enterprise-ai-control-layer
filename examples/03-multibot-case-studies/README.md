# Multi-Workspace Case Studies (30 Real Public Docs & Sheets)

Thư mục này tổng hợp toàn bộ **30 tài liệu công khai (HTTP 200 OK)** rút từ hệ thống bot thực tế (4 Google Docs xuất DOCX giữ bảng + 26 Google Sheets) chia thành **6 Case Study đa ngành** để test lặp lại toàn bộ luồng `Upload → TieredParser → AutoContextualizer → IngestDryRun → Dual-View Chunking → Adaptive CAG/RAG → S9 Validation`.

---

## 1. Sáu Case Study Trọng Tâm (Để Test Đủ Happy / Teencode / Song Ngữ / Flood / OOD)

| Case Study | Workspace / Ngành | Tài liệu thật tiêu biểu | Đặc thù dữ liệu cần kiểm chứng | Câu hỏi test mẫu |
| :--- | :--- | :--- | :--- | :--- |
| **CS-01** | **Spa & Làm đẹp** | `doc_29` (`BangGiaSpa`, `316B`, 12 chunks) · `doc_25` (82 dòng, có cột trống tên `Col4`) | Bảng giá quá ngắn & cụt ngữ cảnh; cần `AutoContextualizer` + `AdaptiveRetriever` (CAG) hoặc `WorkspaceGlossary` | `"gia triet long mep bn v shop"`, `"How much is full body combo 10?"` |
| **CS-02** | **Thời trang bán lẻ** | `doc_43` (`DuLieuThoiTrang`, `1.7KB`, 6 chunks) | Bảng 10 cột có URL ảnh/video, mã SKU (`CS003`), tên chất liệu | `"cho em hoi price va chat lieu cua ma CS003 a"` |
| **CS-03** | **SaaS & Brand Guideline** | `doc_03` (`166KB` DOCX, 192 chunks) · `doc_07` (`9.7KB` DOCX, 19 chunks) | Google Docs dài có đường kẻ ngang `____`, heading nhiều cấp, callout box 1 cột | `"ZaloBot do công ty nào phát triển?"`, `"Brand DNA T.A.S.K gồm gì?"` |
| **CS-04** | **Cam kết SLA B2B (Bảng Word)** | `doc_08` (`72.9KB` DOCX, 15 chunks, `cov=0.99`) | Google Docs chứa bảng 30 hàng + header/footer chứa MST, Hotline, số trang | `"Tỷ lệ đảm bảo vận hành và hotline hỗ trợ VIHAT là gì?"` |
| **CS-05** | **FAQ Mua xe / Trả góp (Flood Cell)** | `doc_39` (`35.1KB`, 105 chunks, 2 flood) · `doc_31` (`10.6KB`, 27 chunks, 4 flood) | Cột câu hỏi nhồi nhiều biến thể phân cách dấu phẩy; cần Dual-View `CleanTabularForEmbedding` | `"Căn cước trên VNeID có đăng ký Grab được không?"`, `"Tiền cọc Xanh SM?"` |
| **CS-06** | **QA Test Cases & Quản lý Yêu cầu** | `doc_40` (`25.8KB`, 57 chunks, 10 flood) · `doc_22` (`36.3KB`, 92 chunks, 1 flood) · `doc_13` (4 flood) | Bảng lớn nhiều dòng, nhiều ô nhồi bước kiểm thử; kiểm chứng `IngestDryRun` (`YELLOW`) & `Coverage >= 0.97` | `"Liệt kê deadline yêu cầu mục 1"`, + OOD (`"Viết hàm Python quicksort"`) + Prompt Injection |

---

## 2. Danh Sách Đầy Đủ Toàn Bộ 30 Link Tài Liệu Public (HTTP 200 OK)

### A. Google Docs (4 tài liệu — tự động xuất `export?format=docx` giữ nguyên bảng & heading)
1. `doc_03` (`166 KB`, `192` chunks, `GREEN`, `cov=0.96`, Brand Guideline): https://docs.google.com/document/d/17197b63qkfClkTSetWTc_rZyN61bnnf7vQdWKcCqb18/edit?usp=sharing
2. `doc_04` (`10.2 KB`, `19` chunks, `GREEN`, `cov=0.97`, Tài liệu quy trình): https://docs.google.com/document/d/1ANWdkUzLtnes16ykIgqTttuD15XDuo-YJaATO5Evo94/edit?tab=t.0#heading=h.oc33oxfrvcd2
3. `doc_07` (`9.7 KB`, `19` chunks, `GREEN`, `cov=1.00`, Sản phẩm ZaloBot): https://docs.google.com/document/d/1dwJoVWKEtaDDtFVajyzRzJZKWVdRcEvLwCgXJoQr9hY/edit?tab=t.0#heading=h.4k44q9xkrk2x
4. `doc_08` (`72.9 KB`, `15` chunks, `GREEN`, `cov=0.99`, Cam kết SLA VIHAT 30 hàng): https://docs.google.com/document/d/1w7nxq1FP_ICqOOSfrLTO0HHmGeOhwYjG/edit

### B. Google Sheets (26 tài liệu — tự động xuất `export?format=csv` + delimiter/BOM/empty-col/flood-cell firewall)
5. `doc_10` (`6.2 KB`, `59` chunks, `GREEN`, `cov=0.97`): https://docs.google.com/spreadsheets/d/1-bN64DAXW1ShhPUuz9kRQ3zFdQQQPp2pHIjnPrFqUCo/edit?gid=0#gid=0
6. `doc_13` (`3.7 KB`, `5` chunks, `YELLOW`, `4` flood, `cov=0.99`): https://docs.google.com/spreadsheets/d/12SYTh8EFovkzNkYrjyDRhkCsGIL19RETXi1vLpbpsos/edit?gid=470786865#gid=470786865
7. `doc_14` (`3.7 KB`, `56` chunks, `YELLOW`, `1` flood, `cov=0.94`): https://docs.google.com/spreadsheets/d/12ng6WDydipgwxYsTL3R6PCuuAfcsJqUrIEt5DLFbao0/edit?gid=1017231042#gid=1017231042
8. `doc_15` (`7.7 KB`, `26` chunks, `GREEN`, `cov=0.97`): https://docs.google.com/spreadsheets/d/15iqfnK9WCI7lWWXpsrJ5Yn2rm-vnFggqvXwPnXqjMrM/edit?gid=0#gid=0
9. `doc_16` (`41 B`, `3` chunks, `GREEN`, `cov=0.80`): https://docs.google.com/spreadsheets/d/16iXukg8LLo16vdKcsk5zv7xB9HEBHlnZUNNrGDcH8Zk/edit?gid=29184322#gid=29184322
10. `doc_17` (`11.6 KB`, `45` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/18sDh8pzR2GvTrTH79V_sveJl5jEZVmqrU5Tbd2Wn7G8/edit?gid=0#gid=0
11. `doc_20` (`7.6 KB`, `25` chunks, `GREEN`, `cov=0.97`): https://docs.google.com/spreadsheets/d/1CHx9XOwT5f7BcqWFSZzKF2WGVvfljbNfOrYNtXnve1s/edit?gid=0#gid=0
12. `doc_21` (`12.2 KB`, `39` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/1EExyLwCfPAhffEtbW8Xiv4fdBCyPkt9mDy2_mQkE49s/edit?gid=0#gid=0
13. `doc_22` (`36.3 KB`, `92` chunks, `YELLOW`, `1` flood, `cov=0.97`): https://docs.google.com/spreadsheets/d/1FG4GFz9WKjun-ztn7o828e_S6bW1EUxBkK9LIro5L8E/edit?gid=473436559#gid=473436559
14. `doc_24` (`151 B`, `3` chunks, `GREEN`, `cov=0.91`): https://docs.google.com/spreadsheets/d/1KL1ELDEJtPo1azy-V9cGXDlV3MgZCFx_Tea0GfdqyMQ/edit?gid=0#gid=0
15. `doc_25` (`5.6 KB`, `82` chunks, `YELLOW`, `1` flood, `cov=0.97`): https://docs.google.com/spreadsheets/d/1OrxC0uPkC66ioM1_5ER1XTRzBrACaZAVQE-hdMctwyU/edit?gid=749628067#gid=749628067
16. `doc_26` (`533 B`, `6` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/1TlXuW7UJQ1WrOyZxS3ZQDZ5GR5YtqhB02JnqeR0ZN2s/edit?gid=263010860#gid=263010860
17. `doc_27` (`1.7 KB`, `15` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/1Ttx_A0bztHxjeUtX0SYjzICbctD7CASdWHgWq2ymL_A/edit?gid=758488312#gid=758488312
18. `doc_29` (`316 B`, `12` chunks, `GREEN`/`YELLOW`, `cov=0.96`, BangGiaSpa): https://docs.google.com/spreadsheets/d/1YReM0tEpl8EMKqwV734R8IbzEufesX7u5RkkrRQGrhU/edit?gid=0#gid=0
19. `doc_30` (`8.2 KB`, `28` chunks, `GREEN`, `cov=0.97`): https://docs.google.com/spreadsheets/d/1ZeQWLmlRR17o5hPmQ6eLKnpTOE35SaAZ7bP29EaYqu4/edit?gid=0#gid=0
20. `doc_31` (`10.6 KB`, `27` chunks, `YELLOW`, `4` flood, `cov=0.98`): https://docs.google.com/spreadsheets/d/1bGxoDhW3BLWfpJ9k4RRAgLpmX-fMBZhVYhFRhzuTb5s/edit?gid=311110033#gid=311110033
21. `doc_32` (`17.6 KB`, `37` chunks, `GREEN`, `cov=0.95`): https://docs.google.com/spreadsheets/d/1bGxoDhW3BLWfpJ9k4RRAgLpmX-fMBZhVYhFRhzuTb5s/edit?gid=378435165#gid=378435165
22. `doc_36` (`2.2 KB`, `28` chunks, `GREEN`, `cov=0.95`): https://docs.google.com/spreadsheets/d/1gRCX9TXltpAfE37UWqG-vPoBqcVBxYtxtVjchlL6u0Q/edit?usp=sharing
23. `doc_37` (`10.5 KB`, `35` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/1gwrR5lMHC7r38SX4oAgsNdfCAXhkNCe80YEhW7x3X6I/edit?gid=0#gid=0
24. `doc_38` (`2.1 KB`, `2` chunks, `GREEN`, `cov=0.97`): https://docs.google.com/spreadsheets/d/1nXKGzNc4Q4vHOKpcaxI5a0V9PNAzd9s7z2GFBE1Tacg/edit?gid=0#gid=0
25. `doc_39` (`35.1 KB`, `105` chunks, `YELLOW`, `2` flood, `cov=0.98`, FAQ Mua xe): https://docs.google.com/spreadsheets/d/1nmD4uTr5U0OgqMGKLdjfu6Z06mWuVsflXRFEbacFerE/edit?gid=0#gid=0
26. `doc_40` (`25.8 KB`, `57` chunks, `YELLOW`, `10` flood, `cov=0.98`, Bộ Test Cases): https://docs.google.com/spreadsheets/d/1oi_Z4shWJqHrW9FKk1g5duXo4B2591ryCit_h73gEHA/edit?gid=0#gid=0
27. `doc_41` (`3.8 KB`, `22` chunks, `GREEN`, `cov=0.92`): https://docs.google.com/spreadsheets/d/1picnypTYev-rCxMddcxu-SdGMwgucpIUHnUkhnuRdO8/edit?gid=1891404376#gid=1891404376
28. `doc_42` (`10.6 KB`, `12` chunks, `GREEN`, `cov=0.98`): https://docs.google.com/spreadsheets/d/1qV-fbiCuh1kLDi-wMC0OPgzs6odND4YOVNO3em3S39E/edit?gid=0#gid=0
29. `doc_43` (`1.7 KB`, `6` chunks, `GREEN`, `cov=0.98`, DuLieuThoiTrang): https://docs.google.com/spreadsheets/d/1uH0XKz4XqJM9AqC8ous9U_IHiF4k2fYuM7wt2Sdkjbg/edit?gid=0#gid=0
30. `doc_44` (`1.6 KB`, `23` chunks, `GREEN`, `cov=0.99`): https://docs.google.com/spreadsheets/d/1xPDHMb_jtZq4dM5aTFWQ6EBEqGkRJg-tD2e8oxQbh8s/edit?hl=vi

---

## 3. Lệnh Chạy Test

```bash
# Chạy offline (kiểm chứng URL parsing + cấu trúc 30 case study, 0 cần mạng)
go test -v -count=1 ./examples/03-multibot-case-studies/...

# Chạy LIVE tải thật toàn bộ 30 link qua TieredParser + AutoContextualizer + IngestDryRun
EAIS_LIVE_CASES=1 go test -v -count=1 ./examples/03-multibot-case-studies/...
```
