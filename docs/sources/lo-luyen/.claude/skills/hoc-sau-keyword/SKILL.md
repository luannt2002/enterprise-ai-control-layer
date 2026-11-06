---
name: hoc-sau-keyword
description: Biến MỘT chủ đề hoặc keyword (ví dụ "context window", "RAG", "RLS", "Kafka partition") thành MỘT tệp hiểu sâu theo khuôn User story / Pre-condition / Acceptance criteria / Definition of Done / Description + Diagram, có lý thuyết tới cơ chế, thí nghiệm chạy thật, đối chiếu mã dự án và nhãn mức bằng chứng cho từng khẳng định. Dùng khi chủ dự án đưa một chủ đề hay keyword và muốn hiểu sâu rồi ứng dụng; cũng dùng để soát hoặc nâng cấp một tệp keyword đã có.
---

# Học sâu một keyword

Một keyword vào, **một tệp** ra. Tệp đó phải làm người đọc **hiểu tới cơ chế**, **tự chạy thấy**, và **biết rõ điều gì đã chứng minh, điều gì chưa**.

Chi tiết riêng của lò EAIS (đường dẫn, đánh số, subllm, commit) nằm ở skill `viet-keyword`. Tệp này là **chuẩn chung**, áp cho mọi chủ đề.

## 1. Đầu vào

| Cần | Mặc định nếu chủ dự án không nói |
|---|---|
| keyword hoặc chủ đề | bắt buộc |
| việc thật cần nó (bài toán nào, hệ nào) | hỏi **một** câu; không có thì lấy dự án đang làm |
| dự án đối chiếu + commit | dự án hiện tại, `git rev-parse --short HEAD` |
| ngân sách gọi API trả phí | **0**: chỉ chạy thử khô, viết lệnh cho người học tự chạy |
| người đọc | chủ dự án: backend Go / Postgres, muốn hiểu cơ chế |

## 2. Đầu ra

- **Một** tệp `NN-<KEYWORD>.md` theo khuôn mục 4.
- Mã thí nghiệm, mỗi thí nghiệm một thư mục.
- Một dòng trạng thái ở roadmap (nếu dự án có roadmap).
- **Không** tạo thêm tệp hướng dẫn, tóm tắt hay báo cáo.

## 3. Quy trình: 9 bước, có cổng, không bỏ bước

1. **Khuôn bài toán.** Viết 3 dòng, chưa viết dòng nào khác:
   - keyword này trả lời câu hỏi thật nào;
   - nó nằm ở bước nào trong luồng của dự án;
   - phải hiểu keyword nào trước.

   Keyword đứng trước chưa có thì **dừng và báo**, đừng viết bù vào tệp này.
2. **Nguồn.** Lập danh sách nguồn **đã mở** và nguồn **chưa mở**.
   - Kiến thức hay đổi (API, spec, giá, giới hạn model) phải mở trang gốc, ghi ngày mở.
   - Không mở được thì ghi "(chưa mở khi viết)" và không trích số.
3. **Đối chiếu mã.** Chạy `git show <commit>:<tệp> | grep -n` rồi `sed -n 'a,bp'`.
   - Số dòng lấy từ lệnh vừa chạy.
   - Gắn nhãn mức bằng chứng (mục 5) cho **mọi** câu nói về hệ thống.
   - Ví dụ trong bài phải **khớp luật của chính hệ**: đọc đúng hàm kiểm trước khi chọn ví dụ "đúng".
4. **Viết phiếu** (mục 1–4 của khuôn):
   - AC dạng Cho / Khi / Thì, đòi **cơ chế**, có cột "Kiểm ở";
   - DoD gồm những ô **không tự tích được** khi chưa có bằng chứng.
5. **Lý thuyết** (5.2). Mỗi mục theo thứ tự:
   1. cơ chế;
   2. vì sao;
   3. ví dụ trong miền thật;
   4. hệ quả;
   5. **khi nào điều này sai hoặc không áp dụng**.
6. **Thí nghiệm** (5.5) theo hợp đồng ở mục 6.
   - Mã có bộ đọc hoặc bộ kiểm thì phải có test, cộng một đột biến làm test đỏ.
7. **Tự soát** (ghi rõ là SELF REVIEW), danh sách ở mục 8.
8. **Soát độc lập** (khi chủ dự án cho phép): phiên riêng, chỉ đọc, **mù tác giả**.
   - Không kèm lý lẽ của người viết.
   - Chưa soát thì ghi "chưa soát độc lập" ở đầu tệp.
9. **Nhật ký sửa** (5.11) và dòng trạng thái ở roadmap.

## 4. Khuôn tệp

```
# NN. <Keyword>: <một câu định nghĩa>
> Đọc trước · Mục roadmap · Thời lượng: CHƯA ĐO · Soát độc lập: chưa / ĐẠT <ngày>
## 1. User story          Là <vai thật>, tôi muốn <hiểu gì>, để <quyết định đúng gì>. + một kịch bản hỏng thật.
## 2. Pre-condition       bảng: điều kiện | kiểm bằng lệnh nào
## 3. Acceptance criteria bảng: # | Cho | Khi | Thì | Kiểm ở (5.2.x / TNn / câu n)
## 4. Definition of Done  ô tích: đoán trước có giờ · chạy đủ TN, lưu đầu ra · tự kiểm trước khi mở đáp án · đạt mọi AC · câu mang đi
## 5. Description (Request & Spec)    Request một dòng · Gồm · Không gồm
### 5.1 Diagram           sơ đồ ASCII toàn cảnh
### 5.2 Lý thuyết         5.2.N, từ gốc ra
### 5.3 Hiểu lầm hay gặp  bảng ≥ 6: hiểu sai → thật ra
### 5.4 Nối keyword       trước dùng gì · sau dẫn tới đâu
### 5.5 Thực hành         ≥ 3 thí nghiệm, theo hợp đồng mục 6
### 5.6 Trong dự án       bảng: ý → dự án làm gì → tệp:dòng → MỨC BẰNG CHỨNG; + luồng liên quan
### 5.7 Mindset           câu trích có nguồn (🎙 chỉ cho nguyên văn đã mở); khung nghĩ áp vào keyword
### 5.8 Tự kiểm           6–8 câu, đáp án trong <details>
### 5.9 Đọc thêm          tách: đã mở / chưa mở
### 5.10 Chưa chứng minh  điều gì mới ở mức THEORY / DOC_CLAIM / UNKNOWN, và cách nâng mức
### 5.11 Nhật ký sửa      ngày · sửa gì · ai phát hiện
```

Đầu ra chạy lúc viết để trong `<details>` "(mở sau khi tự chạy)". Phần giải thích để trong `<details>` riêng.

## 5. Thang bằng chứng: mọi khẳng định về hệ thống phải mang một nhãn

| Nhãn | Nghĩa | Ví dụ |
|---|---|---|
| `THEORY` | kiến thức chung hoặc bài nghiên cứu, có nguồn | attention tính trên n² cặp |
| `DOC_CLAIM` | tài liệu hay báo cáo nói vậy, **chưa đọc mã** | "README ghi S9 có 5 bộ kiểm" |
| `SOURCE_VERIFIED` | đã đọc mã ở commit cụ thể, có tệp:dòng | `knowledge.go:329-349 @f24c0e9` |
| `TEST_VERIFIED` | đã chạy test, có lệnh và đầu ra | `go test -run X` → `ok` |
| `RUNTIME_VERIFIED` | có vết chạy thật trên hệ thật | request / response đã che dữ liệu nhạy cảm |
| `UNKNOWN` | chưa đủ bằng chứng; không kết luận | |

**Không nâng mức** chỉ vì thấy tên hàm, thấy tên tệp, hay vì agent kể "đã chạy". Đọc mã chưa phải chạy test.

## 6. Hợp đồng một thí nghiệm

Mỗi thí nghiệm ghi đủ:

1. **Đoán trước** (có giờ) và **cổng quyết định**: số nào thì kết luận gì.
2. **Cố định:** model hoặc phiên bản, seed, fixture (băm trước), lệnh chạy.
3. **Thay đổi:** đúng **một** biến mỗi lần.
4. **Đo:** đầu ra thô lưu ở `runs/`; đã che khoá, dữ liệu khách, tài liệu nội bộ trước khi lưu.
5. **Cỡ mẫu:**
   - n < 20 mỗi điều kiện ⇒ gắn **SMOKE**: chỉ cho thấy hiện tượng **có thể** xảy ra, **không** kết luận tỉ lệ;
   - muốn nói tỉ lệ thì cần nhiều mẫu và báo cả khoảng dao động.
6. **Cách đọc:** kết quả nào cũng hợp lệ ("9/9 đúng" cũng là kết quả), và nói mỗi kết quả nghĩa là gì.
7. **Vế đỏ:** một cách phá làm thí nghiệm hoặc test ra đỏ.
8. **Chi phí:**
   - lời gọi trả phí chạy **1 lần** trước, xem `usage`, rồi mới chạy đủ;
   - không có ngân sách được duyệt thì chỉ chạy khô;
   - có trần số lời gọi.
9. **Dọn:** tệp tạm nằm ở thư mục nháp; không dùng lệnh xoá trong kịch bản.

**Bộ đọc hoặc bộ kiểm** (parser, validator):
- gặp đầu vào mơ hồ thì trả `AMBIGUOUS` hoặc `NEEDS_REVIEW`, **không** âm thầm chọn một cách hiểu;
- test phải có ca dương, ca âm, ca mơ hồ.

## 7. Luật số

Mọi con số thuộc đúng một trong các loại sau:
- do lệnh vừa chạy sinh ra;
- có nguồn kèm ngày;
- ghi "(minh hoạ)";
- là phép tính, ghi "tính bằng …".

**Tỉ lệ phải tính lại từ chính các hằng số trong bài**, không viết theo cảm giác.

## 8. Tự soát trước khi báo xong (SELF REVIEW)

- Mỗi `🎙` có `nguồn:dòng` đã mở.
- Mỗi tham chiếu `5.x`, `TNn` trỏ tới mục có thật.
- Mỗi `tệp:dòng` đã qua bước 3, và có nhãn ở mục 5.
- Mỗi số đúng luật mục 7; tính lại mọi tỉ lệ.
- Mỗi thí nghiệm đủ 9 ý của mục 6; thí nghiệm n nhỏ đã gắn SMOKE.
- Ví dụ "đúng" không trái luật của chính hệ (đã đọc hàm kiểm liên quan).
- Mã: `gofmt -l` rỗng, `go vet` sạch, đầu ra tất định; test xanh, đột biến đỏ.
- Mục 5.10 liệt kê đủ chỗ chưa chứng minh.

## 9. Chống workslop

- Một keyword, một tệp; mỗi ý ở **một** chỗ, chỗ khác chỉ trỏ tới.
- Không viết nhanh hơn người đọc học được. Đo **số AC đạt trên mỗi giờ đọc**, không đo số dòng.
- Bài dài không phải bằng chứng. Thứ thay được lời kể là lệnh chạy lại được.

## 10. Cấm

- Mở `.env*`, dữ liệu khách, holdout; ghi tên khách vào tệp.
- Ghi cứng tên hãng, model, endpoint, khoá trong mã thí nghiệm.
- Gọi API trả phí khi chưa có ngân sách được duyệt.
- Commit khi chủ dự án chưa ra lệnh cho đúng lần đó.
- Dùng agent phụ để **viết** (chủ dự án chốt một người viết). Agent phụ chỉ dùng để **soát**: chỉ đọc, mù tác giả.

## 11. Bài học đã trả giá (chỉ thêm, không sửa)

| Ngày | Lỗi | Luật sinh ra |
|---|---|---|
| 06/11 | ghi `caller.go:27`, thật ra là `:28` | số dòng lấy từ lệnh vừa chạy (bước 3) |
| 06/11 | gắn 🎙 cho một câu tự diễn đạt | 🎙 chỉ cho nguyên văn đã mở |
| 06/11 | tệp 02 viết "hơn 99 % là lịch sử"; tính từ hằng số trong mã ra 10.140 / 10.500 = **96,57 %** (agent ngoài phát hiện) | tính lại mọi tỉ lệ (mục 7) |
| 06/11 | phiếu MCP viết bước bắt tay `initialize` theo trí nhớ; spec 2026-07-28 đã đổi | kiến thức hay đổi phải mở nguồn gốc có ngày (bước 2) |
| 06/11 | tệp 03 lấy "định mức 400 lít theo QT-01" làm câu trả lời đúng từ tài liệu, trong khi mã EAIS chặn mọi lượng lít lấy từ tài liệu (`knowledge.go:329-349`) | ví dụ phải khớp luật của hệ (bước 3) |
| 06/11 | bộ kiểm số đọc "4,000" thành 4 mà không báo mơ hồ | bộ đọc trả `AMBIGUOUS` (mục 6) |
| 06/11 | thí nghiệm 3 lần mỗi vị trí nhưng viết như thể đã có kết luận | n nhỏ ⇒ SMOKE (mục 6) |
