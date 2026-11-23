# Data Digestion — tiêu hoá dữ liệu (Trạm 1, luồng L1)

> Tài liệu học. Mọi `tệp:dòng` đối chiếu mã ở commit `b1a1ebd` (23/11/2026). Ví dụ dùng tenant giả lập: công trình (`CON`) và shop bán qua chat (`CHT`), không có dữ liệu thật.
> Đọc trước: [LO-TRINH-HOC.md](LO-TRINH-HOC.md) §0 và Bậc 4. Đi tiếp: Bậc 3 (luồng hỏi S0–S10).

## 0. Một câu

**Data Digestion biến bản ghi thô (tin nhắn, phiếu kho, dòng PDF, ô Excel) thành *sự thật có nguồn*: ai, chỉ số gì, ngày nào, bao nhiêu, lấy từ đâu. Bản ghi nào không chắc thì *cách ly kèm lý do*: không đoán, không bỏ im lặng.**

Nó đứng đầu mọi luồng. Câu hỏi, lệnh, báo cáo phía sau chỉ dùng lại thứ mà Data Digestion đã làm ra. Ở đây sai thì phía sau sai theo, dù model giỏi đến đâu.

## 1. Có mấy bước?

**5 giai đoạn để nhớ, 12 khâu trong mã, cộng 1 khâu chuẩn bị.**

| Giai đoạn (để nhớ) | Khâu trong mã | Chạy lúc nào |
|---|---|---|
| ① **Nạp** (Ingestion) | K0 khai nguồn · K1 đọc tệp · K2 khoá bản ghi · K3 ngày giờ | K0 trước khi chạy; K1–K3 lúc nạp |
| ② **Chuẩn hoá** (Normalization, S2) | K4 đọc chữ → giá trị có kiểu | lúc nạp |
| ③ **Nhận diện thực thể** (Entity Resolution, S3) | K5 cụm chữ → đúng một thực thể | lúc nạp |
| ④ **Kiểm, cách ly, khử trùng** | K6 đọc đúng một lượng · K7 miền giá trị · K8 trùng nội dung (TR2) · K9 thành quan sát · K10 nghi gửi lại (TR3) | lúc nạp |
| ⑤ **Nguồn sự thật** (Source of Truth) | K11 lưu thành fact · K12 phân xử nguồn | K11 lúc nạp; **K12 lúc có người hỏi** |

Hai điểm hay bị hiểu sai:
- **Chuẩn hoá (②) chỉ là một khâu**, không phải cả luồng.
- **Phân xử nguồn (K12) không chạy lúc nạp.** Lúc nạp, mọi nguồn được giữ nguyên cạnh nhau, ví dụ phiếu kho 3850 L và ERP 3900 L đều được lưu. Chỉ khi có người hỏi, hệ mới chọn số theo thẩm quyền. Nhờ vậy không mất dấu nguồn nào.

```mermaid
flowchart TD
  K0[K0 khai nguồn trong pack] --> K1[K1 đọc tệp]
  K1 -- thiếu tệp đã khai --> STOP[DỪNG cả lượt: không thay dữ liệu cũ bằng rỗng]
  K1 -- dòng đọc không được --> Q[CÁCH LY kèm lý do]
  K1 --> K2[K2 khoá bản ghi = tệp#record_id]
  K2 -- khoá đã gặp --> Q
  K2 --> K3[K3 ngày giờ]
  K3 -- ngày hỏng --> Q
  K3 --> K4[K4 chuẩn hoá S2: 4k → 4000, khoảng → ước lượng]
  K4 --> K5[K5 thực thể S3: máy 03 → EX-03]
  K5 -- không có / nhiều / mơ hồ --> Q
  K5 --> K6[K6 đọc đúng một lượng, đổi về đơn vị chuẩn]
  K6 -- thiếu lượng / sai loại đơn vị --> Q
  K6 --> K7[K7 miền giá trị]
  K7 -- vô lý --> Q
  K7 --> K8[K8 TR2 trùng nội dung]
  K8 -- cùng bản ghi ở hai tệp --> Q
  K8 --> K9[K9 thành quan sát: giữ nguyên văn, người gửi, giờ]
  K9 --> K10[K10 TR3 nghi gửi lại ≤ 60 phút]
  K10 -- nghi trùng --> Q
  K10 --> K11[K11 lưu fact + bản ghi lượt nạp]
  Q --> K11Q[lưu cách ly: quarantine_records]
  K11 --> K12[K12 lúc HỎI: phân xử theo thẩm quyền và dung sai]
  K12 -- hai nguồn ngang quyền mà lệch --> REVIEW[cần người xét, KHÔNG trả tổng]
```

## 2. Từng khâu

Cửa vào của cả lượt nạp: `ingestion.Ingest` (`data/ingestion/ingest.go:134`), gọi từ lệnh `eais ingest` (`cmd/eais/main.go:63`).

### ① Nạp

| Khâu | Làm gì | Ví dụ | Chặn lỗi gì | Mã |
|---|---|---|---|---|
| **K0** khai nguồn | pack của tenant khai: đọc tệp nào, định dạng gì, cột nào là trường nào, **mang chỉ số nghiệp vụ nào** | phiếu kho luôn là lượng XUẤT; cảm biến luôn là lượng TIÊU THỤ | đoán nghĩa của nguồn | `tenants/<tenant>/pack/sources.yaml`, `lexicon.yaml`, `metrics.yaml` |
| **K1** đọc tệp | csv, xlsx, json, jsonl, pdf theo dòng | `messages.jsonl` | **tệp đã khai mà mất thì DỪNG cả lượt**, vì nạp tiếp sẽ xoá im lặng dữ liệu cũ của tệp đó | `ingest.go:153`, `:159`; `readers.go:38` |
| **K2** khoá bản ghi | khoá = `<tệp>#<record_id>`, đi theo bản ghi tới tận fact | `messages.jsonl#msg-1` | một bản ghi thành hai fact | `ingest.go:205` |
| **K3** ngày giờ | ngày xảy ra; giờ gửi nếu nguồn có | `sent_at` của tin | ngày hỏng lọt vào | `ingest.go:225` |

### ② Chuẩn hoá (S2)

| Khâu | Làm gì | Ví dụ | Chặn lỗi gì | Mã |
|---|---|---|---|---|
| **K4** | gấp ký tự lạ; bỏ dấu để so khớp; đọc số kiểu Việt ("4.000" = 4000, "2,5" = 2.5); hệ số ("k", "tr"); đơn vị ("lít", "đ"); cờ **ước lượng** ("khoảng", "tầm", "~"); ngày; ngày không có trên lịch (31/02) ghi riêng | "khoảng 4k dầu" → 4000 L, `Approx = true` | float sai số; mất chữ "khoảng"; ngày bịa | `ingest.go:311` → `data/normalization/engine.go:62`; luật dấu chấm/phẩy `data/normalization/decimal.go:14-30` |

Kết quả là `NormalizedInput` (`core/contracts/contracts.go:106`). Nó gồm chữ đã chuẩn hoá và các **span**: từng đoạn số, ngày, mã kèm vị trí byte và luật đã bắt nó. Những chỗ **mơ hồ** (ví dụ "DA" là dầu hay dự án) được để riêng chứ không đoán.

### ③ Nhận diện thực thể (S3)

| Khâu | Làm gì | Ví dụ | Chặn lỗi gì | Mã |
|---|---|---|---|---|
| **K5** | khớp cụm chữ với danh mục thực thể và bí danh | "máy 03" → `EX-03`; shop chat: "đũa 40cm" → đúng một mã sản phẩm | gán số cho sai đối tượng | `ingest.go:312` → `data/entityresolution/resolver.go` |

Các nhánh:
- **khớp đúng một** → đi tiếp;
- **khớp nhiều** → cách ly `ambiguous_entity` (`ingest.go:317`). Ví dụ "máy 03" trùng cả EX-03 và DZ-03;
- **không khớp gì** → cách ly `unknown_entity` (`ingest.go:337`). Ngoại lệ: pack bật `CarryEntity` thì lấy thực thể của tin trước, cùng người gửi, cùng ngày, và **ghi chú rõ là kế thừa**.

### ④ Kiểm, cách ly, khử trùng

| Khâu | Làm gì | Ví dụ | Chặn lỗi gì | Mã |
|---|---|---|---|---|
| **K6** | đọc **đúng một** lượng; bỏ số nằm trong tên thực thể; đổi về đơn vị chuẩn của chỉ số | "03" trong "máy 03" không phải lượng | đọc nhầm mã thành số; cộng lít với kg | `ingest.go:343`, `:351`; thiếu → `:372`; sai loại đơn vị → `:388` |
| **K7** | kiểm miền giá trị của chỉ số (`metrics.yaml`) | giá âm, 500.000 lít cho một xe | số vô lý vào tổng | `ingest.go:269` |
| **K8** | **TR2**: cùng loại nguồn, ngày, mã nguồn, chữ → một bản ghi xuất ở hai tệp | cùng phiếu có trong cả bản xuất tuần và tháng | đếm hai lần | `ingest.go:276` |
| **K9** | thành **quan sát**: thực thể, chỉ số, ngày, giá trị, kèm **nguyên văn**, người gửi, giờ gửi | | mất dấu nguồn | `ingest.go:284` |
| **K10** | **TR3** (sau cả lượt): cùng chỉ số, thực thể, ngày, lượng, đơn vị, gửi cách nhau ≤ 60 phút → nghi gửi lại | "máy 03 lấy 4k dầu" gửi hai lần cách 5 phút | cộng đúp | `ingest.go:416`, cửa sổ `:410` |

TR3 **không gộp theo giá trị**: "2k sáng" và "2k chiều" cách nhau hàng giờ vẫn là hai lần cấp. Tin nghi trùng vào cách ly, chờ người quyết, **không cộng**.

### ⑤ Nguồn sự thật

| Khâu | Làm gì | Mã |
|---|---|---|
| **K11** lưu | quan sát → fact, **id của fact = khoá bản ghi nguồn**, nên số nào cũng truy được về đúng dòng gốc. Mỗi lượt nạp có bản ghi lượt và phiên bản dữ liệu; dòng cách ly cũng được lưu | `data/ingestion/bridge.go:33`; `platform/pgstore/load.go:161` (lượt), `:209` (fact); `platform/pgstore/vet.go:170` (cách ly) |
| **K12** phân xử (lúc hỏi) | gom fact theo thực thể và ngày; xếp nguồn theo **thẩm quyền** (số nhỏ thắng); so độ lệch với **dung sai**. Nằm trong dung sai thì lấy nguồn mạnh nhất. Lệch quá dung sai thì ghi xung đột. **Hai nguồn ngang quyền mà lệch** thì đánh dấu cần người xét và **không trả tổng** | `data/sourceoftruth/query.go:66`; thẩm quyền `:132`; dung sai `:140`; ngang quyền `:155`; không trả tổng `:182` |

## 3. Tám lý do cách ly

Định nghĩa ở `data/ingestion/sources.go:20-28`. Dòng cách ly nào cũng có `Reason` (mã) và `Detail` (câu người đọc hiểu).

| Mã | Nghĩa | Khâu |
|---|---|---|
| `unparseable` | dòng, ngày hoặc ô không đọc được | K1, K3, K6 |
| `duplicate` | khoá bản ghi trùng, hoặc cùng bản ghi ở hai tệp | K2, K8 |
| `unknown_entity` | không nhắc đối tượng nào đã biết | K5 |
| `ambiguous_entity` | khớp nhiều đối tượng, hoặc một tin nhắc nhiều đối tượng | K5 |
| `missing_value` | có đối tượng nhưng không có lượng | K6 |
| `unit_dimension` | đơn vị sai loại (kg cho chỉ số tính bằng lít) | K6 |
| `out_of_range` | số nằm ngoài miền hợp lệ của chỉ số | K7 |
| `possible_duplicate` | nghi gửi lại trong 60 phút, chờ người xét | K10 |

## 4. Hai đường dùng cùng luật

- **Đường lô** (tài liệu này): `ingestion.Ingest`, nạp lại toàn bộ dữ liệu của tenant theo lượt.
- **Đường thời gian thực:** `execution/reports/` (báo cáo gửi từng cái). Cùng định nghĩa TR1 (trùng khoá) / TR2 (trùng nội dung) / TR3 (nghi gửi lại), nhưng có **người quyết**: giữ cả hai (`KEEP_BOTH`) hoặc đánh dấu trùng (`MARK_DUPLICATE`). Trùng khoá mà khác nội dung thì cấp khoá có hậu tố băm (`<khoá>~<8 ký tự băm>`) và giữ lại chờ xét (`execution/reports/tr12.go:59`). Luật TR1–TR3 ở đây viết cho **báo cáo ngày** của tenant công trình; dùng cho tin chat hay đơn hàng thì phải chứng minh lại bằng ca thật.

## 5. Tự chạy để thấy

`examples/step1-flow-demo` (nếu có trên máy) chạy đủ ①→④ trên 4 tin mẫu. Kết quả bài 1:

```
KẾT QUẢ INGESTION: 1 Observations sạch | 3 Quarantined (cách ly)
  [OK  ] messages.jsonl#msg-1 -> Entity=EX-03 Metric=reported_fuel Value=4000 L | Raw="máy 03 lấy 4k dầu"
  [CHẶN] messages.jsonl#msg-2 -> Reason=possible_duplicate | ... gửi sau 5m0s (≤ 1h0m0s); chờ người xét, không cộng
  [CHẶN] messages.jsonl#msg-3 -> Reason=unknown_entity | Detail=tin không nhắc thiết bị nào
  [CHẶN] messages.jsonl#msg-4 -> Reason=missing_value | Detail=không thấy lượng trong "máy 03 chạy rất êm"
```

Đổi `activeLesson` thành `"2_normalize"` để xem K4–K5 (span, ca mơ hồ), thành `"3_source_of_truth"` để xem K12 (phiếu kho và ERP lệch nhau).

## 6. Áp vào tenant chat (`CHT`)

| Khâu | Với shop chat | Trạng thái |
|---|---|---|
| K0 | pack `tenants/chat-commerce/pack/`: đơn vị (đ, k, tr, đôi, cái), chỉ số (giá, số lượng, phí ship), nguồn và thẩm quyền | **chưa có** |
| K1–K3 | đầu vào là bảng `messages` của DB lab `lab_chat` (tin, người gửi, room, giờ, khoá provider) | dữ liệu **có sẵn** ([03-data-map](../tenants/chat-commerce/03-data-map.md)) |
| K5 | thực thể = khách, sản phẩm | danh mục sản phẩm **chưa có** |
| K12 | thẩm quyền: bảng giá > tin sale báo giá > tin khách | chưa khai |

Bài đầu tiên nên chọn bài **có đáp án tự tính** (03-data-map §6): "khách chờ quá hạn".

## 7. Tự kiểm

1. Tin "máy 03 chạy rất êm" bị cách ly với lý do gì, ở khâu nào? Vì sao không ghi số 0?
2. Tệp phiếu kho đã khai trong pack mà hôm nay mất, lượt nạp làm gì? Vì sao?
3. Phiếu kho ghi 3850 L, ERP ghi 3900 L: lúc nạp lưu mấy fact? Lúc hỏi trả số nào?
4. "2k dầu" lúc 8h và "2k dầu" lúc 15h cùng máy cùng ngày: có bị coi là trùng không?
5. Vì sao id của fact là khoá bản ghi nguồn chứ không phải số tự tăng?
