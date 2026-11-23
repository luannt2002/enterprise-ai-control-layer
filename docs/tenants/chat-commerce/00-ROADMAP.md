# 00 — Roadmap case study: tenant bán hàng qua chat (`CHT`)

> **DOCS_ONLY** (23/11/2026): tenant này có tài liệu và schema DB lab (`tenants/chat-commerce/lab/`); chưa có pack, nên chưa chạy được trên `cmd/eais`.
>
> **Shop Chat Mẫu** (slug `shop-chat-mau`, mã `CHT`) là doanh nghiệp **hư cấu**: bán đồ gia dụng qua Zalo, Messenger và web chat, CSKH cũng qua chat. Mọi tên, sản phẩm và con số trong tệp này là ví dụ giả lập, **trừ mục 5**: mục đó là bài học định tính, ẩn danh, đo trên dữ liệu thật; số cụ thể chỉ ở tệp `.local.md`.
>
> **Dữ liệu thật** dùng để học và đo nằm ngoài git:
> - DB mẫu cục bộ: bản clone của một hệ chat đa kênh đang chạy thật;
> - các bộ ca thật đặt ở `tenants/chat-commerce/real/` (bị `.gitignore`).
>
> Chi tiết gắn máy và mọi số đo thật nằm ở `docs/tenants/chat-commerce/00-ROADMAP.local.md`, tệp chỉ có trên máy (`*.local.md` bị `.gitignore`).
>
> **Đọc trước:**
> - `docs/study/LO-TRINH-HOC.md` (thứ tự học, đối chiếu luồng chuẩn với mã);
> - `docs/ROADMAP-DAY-DU.md` §4–§5 (hai cổng, luồng L0–L10).
>
> Mục lục mọi roadmap: `docs/MUC-LUC-ROADMAP.md`.

## 0. Vì sao có tenant này

Hai tenant tham chiếu hiện có:
- `CON` (xây dựng) dùng để **khám phá** kiến trúc;
- `SPT` (thể thao) dùng để **tấn công** kiến trúc bằng dữ liệu realtime.

`CHT` là case study **chuẩn hoá và ứng dụng**. Nó tấn công EAIS ở năm chỗ mà hai tenant kia không có:

| Chỗ | Vì sao khó | Luồng EAIS bị thử |
|---|---|---|
| Hội thoại nhiều kênh, một khách nhiều tài khoản | cùng một người có tài khoản Zalo, Messenger, web khác nhau; ghép nhầm là rò dữ liệu | L1, L7 |
| Giá và đơn hàng nằm trong chữ tự do | "520k", "2 đôi 40cm", báo giá rồi sửa giá; tin chốt đơn hiếm và thiếu thành phần | L1, L2 |
| Nhiều nguồn giá với thẩm quyền khác nhau | bảng giá, tin báo giá của sale, tin của khách | L1 (nguồn sự thật) |
| Cam kết thời gian phản hồi | khách chờ không ai trả lời là mất đơn, mà lỗi này **im lặng** | L5, L7 |
| DB của hệ cũ bẩn và không đồng nhất | enum lệch hoa thường, kiểu cột sai khi chép, bảng bị bỏ mà code vẫn đọc | L1, L8 |

## 1. Ba lớp dữ liệu

> **Đổi 23/11 (chủ dự án quyết):** EAIS tự quản DB lab `lab_chat`; nạp một lần bằng ETL có cổng bất biến, **không** qua cửa nạp của ứng dụng chat và không đồng bộ logic của hai ứng dụng kia. Chi tiết, bất biến, luật chuẩn hoá: [03-data-map](03-data-map.md).

```mermaid
flowchart LR
  OLD[DB app chat đời trước: bản clone cục bộ, chỉ đọc] --> GATE0{Container nguồn sống, cổng lab trống?}
  GATE0 -- thiếu điều kiện --> STOP[Dừng, báo bước hỏng; DB lab cũ giữ nguyên]
  GATE0 -- có --> ETL[ETL tất định một lần: staging → schema lab]
  ETL --> CHECK{Cổng đối soát + bất biến đạt?}
  CHECK -- lỗi: có mục vi phạm --> KEEP[Giữ DB build để xem; không đổi tên]
  CHECK -- đạt --> NEW[DB lab lab_chat: fork schema chat v6 + mở rộng EAIS]
  NEW --> EAIS[EAIS lab đọc qua vai lab_app]
  ETL -- dòng không nạp được --> Q[Cách ly kèm mã lý do trong lab_import_report]
```

1. **DB app chat đời trước (nguồn):** bản clone cục bộ của hệ chat Node.js đang chạy thật, dựng bằng `pg_dump` cộng `pg_restore`. Schema và số dòng đã so với bản gốc. **Không bao giờ ghi vào DB nguồn**; ETL chỉ đọc, có vân tay trước/sau.
2. **DB lab (đích, EAIS sở hữu):** schema chat v6 của ứng dụng chat viết lại bằng Go, **fork** sang `tenants/chat-commerce/lab/schema/`, cộng phần mở rộng cho các luồng của hệ đời trước. Bất biến của schema gốc được giữ bằng cổng kiểm (03-data-map §3), đã phá thử để chứng minh cổng chặn được.
3. **Dữ kiện của EAIS:** giá, đơn và chỉ số rút ra từ chat (Trạm 1), lưu trong kho sự thật của EAIS, kèm nguồn gốc và thẩm quyền. Chưa làm; đầu vào là DB lab (03-data-map §6).

Bộ đọc ngữ cảnh của cầu chat (`cmd/chatbridge/ngu_canh.go`) đọc đúng loại schema của ứng dụng chat mới (bảng tin nhắn và người tham gia hội thoại, có `tenant_id`). Vì vậy DB mẫu chuẩn hoá cũng là dữ liệu thật đầu tiên cho cầu này.

## 2. Tất cả luồng, áp vào tenant này

Luồng gốc và hiện trạng chung: `ROADMAP-DAY-DU.md` §5. Mã cụ thể: `docs/study/LO-TRINH-HOC.md` Bậc 1–9 và mục 10.

| Luồng | Với `CHT` là gì | EAIS đã có [CODE] | Còn thiếu cho `CHT` | Pha |
|---|---|---|---|---|
| L0 Đưa AI vào một việc | chọn MỘT trong ba việc ở mục 4, qua cổng 9 câu; có người ký độ chính xác | khuôn `docs/viec/*/CONG-QUANIT.md`, `HOP-DONG.md` | chưa có việc nào của tenant | 0 |
| L1 Dữ liệu | chuẩn hoá DB cũ sang DB mẫu; rút dữ kiện giá, đơn, SĐT từ chat, kèm cổng toán học và cách ly | `data/ingestion/` (cách ly luôn kèm lý do); `execution/reports/` (khử trùng TR1–TR3, bốn kết cục); `data/normalization/` (đọc số tiếng Việt) | pack của tenant: đơn vị "k", "ngàn", "tr", "đôi", "cái"; bộ đọc nguồn từ DB mẫu | 1, 4 |
| L2 Hỏi (S0–S10) | khách và sale hỏi giá, mã sản phẩm, chính sách | trọn S0–S10 (`core/pipeline/ask.go`); mẫu câu; kiểm S9 | ý định và chỉ số bán hàng; dữ kiện giá có thẩm quyền | 3 |
| L3 Làm | tạo phiếu "khách chờ quá hạn", tạo đơn nháp | C0–C7 có đọc lại (`execution/commands/pipeline.go`) | lệnh của tenant; người duyệt hành động rủi ro cao | 5 |
| L4 Quy trình | đơn: chốt → giao → thanh toán | chưa có | — | sau Pha 5 |
| L5 Sự kiện | tin mới; khách chờ quá N phút | chưa có (`EntryEvent` chưa dùng) | bộ dò thời gian phản hồi viết đúng (mục 5) | 3 (nếu chọn việc b) |
| L6 Tri thức | chính sách đổi trả, bảng giá dạng tệp, tài liệu khách dạng bảng tính | RAG có phiên bản, lọc quyền trước khi xếp hạng, `Extractive` mặc định | nạp tài liệu của tenant | 3 |
| L7 Kiểm soát | đa tenant; vai chủ shop, sale, CSKH; dòng công bố AI | RLS FORCE 16/16 bảng; chặn vai superuser; quyền đóng mặc định | xác thực thật; dòng công bố AI; hạn mức theo tenant | 2 |
| L8 Chứng minh | bộ ca thật trích từ DB mẫu; bộ giữ lại chạy một lần | `evals/`, McNemar, đột biến, soát độc lập | bộ ca của tenant | mọi pha |
| L9 Vận hành | DB mẫu và ứng dụng chat chạy cục bộ | dựng PG dev (`deploy/docker-compose.yml`) | — | 1 |
| L10 Điều phối người–agent | sổ quyết định, soát độc lập | có | — | mọi pha |

## 3. Các pha và cổng ra

Cổng ra nào cũng là **nhị phân** và có **ca âm** chứng minh cổng đỏ được (`ROADMAP-DAY-DU.md` §4.2).

| Pha | Việc | Cổng ra | Trạng thái 23/11 |
|---|---|---|---|
| **0 Quyết định** | trả lời các câu `Q-CHT-*` ở `docs/CHO-QUYET-DINH.md` §6 | mọi câu `Q-CHT-*` có trả lời | chờ chủ dự án |
| **1 DB lab chuẩn hoá** | (1) clone giống bản gốc; (2) bảng ánh xạ bảng và cột cũ sang mới; (3) ETL một lần vào DB lab do EAIS sở hữu; (4) đối soát | với từng bảng nguồn: số dòng = nạp + gộp + bỏ trùng + cách ly; cổng bất biến 0 vi phạm và đã phá thử; dựng lại lần hai cho cùng vân tay; khôi phục từ dump cho cùng vân tay; 0 lệnh ghi lên DB nguồn | đang đóng: kết quả đo ở `03-data-map.local.md` |
| **2 Pack** | `intents`, `lexicon`, `metrics` (thẩm quyền theo từng chỉ số), `policy` (vai), `sources`, `templates` (có dòng công bố AI), `tools`, `pack` | pack nạp được; đã thêm `shop-chat-mau` và `chat-commerce` vào `tenantMarkers` (`architecture_test.go:57`), và `TestSharedCodeHasNoTenantLiterals` vẫn xanh | chưa |
| **3 Việc đầu tiên chạy trọn** | việc đã chọn ở Pha 0, chạy trọn luồng | bộ ca thật khoá trước; nhánh nền chạy trên cùng bộ ca; kết quả có khoảng tin cậy; bộ giữ lại chạy một lần | chưa |
| **4 Rút dữ kiện từ chat** | giá báo, đơn hàng (cổng tiền hàng + ship − giảm = tổng), SĐT; danh thiếp là nguồn có cấu trúc | lệch thì HELD, có người nhận; 0 dữ kiện không có nguồn; số dự kiến đo trước khi xây | chưa; đo trước cho thấy sản lượng nhỏ (số ở tệp `.local.md`) |
| **5 Lệnh có kiểm soát** | phiếu, đơn nháp qua C0–C7; người duyệt hành động rủi ro cao | DONE / UNKNOWN / FAILED đúng nghĩa; test âm quyền | chưa |
| **6+ Mở rộng T2** | router học, nhận dạng giọng nói cho cuộc gọi có ghi âm, thị giác cho ảnh khách gửi, semantic cache dạng gợi ý | mỗi thứ phải có ca lỗi đo được và thắng nhánh nền (`AGENTS.md` §19, §38) | đóng |

## 4. Ba ứng viên cho việc đầu tiên (Pha 0 chọn)

| Việc | Giá trị | Đầu vào | Cửa ra kiểm được bằng gì | Ghi chú |
|---|---|---|---|---|
| **(a) Trả lời giá và sản phẩm đúng** | khách được báo đúng giá, sale đỡ việc | câu hỏi tự do, có câu không dấu, mã sản phẩm | giá phải có trong dữ kiện có thẩm quyền; S9 khoá số; mơ hồ thì hỏi lại | cần Pha 2 và dữ kiện giá |
| **(b) Bắt khách bị bỏ rơi** | không mất đơn vì không ai trả lời | dòng thời gian tin nhắn | luật thời gian tất định; đối chiếu được với hội thoại thật | rẻ nhất; bài học của hệ cũ ở mục 5 |
| **(c) Nhập đơn từ chat** | đơn vào hệ không cần gõ lại | tin chốt đơn | cổng tiền hàng + ship − giảm = tổng; lệch thì HELD | đo trước cho thấy rất ít tin chốt đơn đủ thành phần |

## 5. Bài học từ DB của hệ cũ (đã đo, ẩn danh)

Số cụ thể và lệnh đo: tệp `.local.md`.

- **Bộ dò "khách chờ không ai trả lời" của hệ cũ hỏng âm thầm:**
  - nó đọc một bảng "tin cuối hội thoại" mà nền tảng đã thôi cập nhật;
  - con trỏ quét chạy cùng điều kiện "tin đã cũ hơn N phút", nên mỗi tin chỉ được xét đúng lúc nó chưa đủ tuổi.
  - Kết quả: cảnh báo báo 0 suốt nhiều tháng, trong khi cron vẫn chạy đều.
  - Việc (b) phải làm khác:
    - đọc nguồn đang được cập nhật;
    - con trỏ chỉ đi tới phần đã đủ điều kiện;
    - ghi theo kiểu `ON CONFLICT DO NOTHING`;
    - có cảnh báo khi nguồn ngừng có dòng mới.
- **Phần lớn hồ sơ khách thiếu SĐT**, nhưng rất ít khách từng tự gửi số của mình trong chat. Bóc SĐT từ tin nhắn chỉ nâng độ phủ được vài điểm phần trăm, không lên được mức "gần đủ" như kỳ vọng.
- **Tin chốt đơn có đủ "tổng" và số tiền rất hiếm**, so với hàng chục nghìn tin nhắn. Việc (c) có sản lượng nhỏ.
- **Enum bẩn:** kênh vừa viết thường vừa viết hoa ở các bảng khác nhau; có chuỗi tự do lọt vào cột loại kênh; có giá trị chữ "NULL" bên cạnh NULL thật. Pha 1 phải chuẩn hoá theo danh mục đóng, có CHECK.
- **Chép DB qua một định dạng trung gian làm đổi kiểu cột** (thời gian, mảng). Pha 1 dùng `pg_dump` và `pg_restore`, rồi so schema.

## 6. Tài liệu theo khuôn tenant (viết dần theo pha)

Theo khuôn của `docs/tenants/construction/`: `01-business-map` · `02-domain-map` · `03-data-map` (gồm ánh xạ cũ sang mới, bản công khai) · `04-workflow-map` · `05-problem-catalog` · `06-ai-opportunity-map` · `07-failure-catalog` · `08-test-cases`. Pha 1 viết `02` và `03`; Pha 0 và Pha 3 viết `01`, `04`, `06`; mỗi lỗi đo được thì vào `05` và `07`; bộ ca vào `08`.

## 7. Câu chờ quyết

Ở `docs/CHO-QUYET-DINH.md` §6, gồm `Q-CHT-1` tới `Q-CHT-5`: chế độ A/B; đích dữ liệu và cách nạp; việc đầu tiên; EAIS đọc DB của ứng dụng chat thế nào; ai ký độ chính xác.
