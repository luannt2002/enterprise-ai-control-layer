# 03 — Bản đồ dữ liệu (Shop Chat Mẫu)

> Tenant `shop-chat-mau` (mã `CHT`). Mọi tên và con số trong tệp này là **ví dụ giả lập** (CONVENTIONS §6, §7). Số đo thật, tên bảng của hệ nguồn và đường dẫn bản dump nằm ở `03-data-map.local.md` (chỉ có trên máy, `*.local.md` bị `.gitignore`).
> Liên quan: [00-ROADMAP](00-ROADMAP.md) · schema lab: [`tenants/chat-commerce/lab/`](../../../tenants/chat-commerce/lab/README.md) · lộ trình học: [`docs/study/LO-TRINH-HOC.md`](../../study/LO-TRINH-HOC.md).

## 0. Quyết định gốc (23/11/2026)

Chủ dự án chốt:
- EAIS **tự quản** một DB lab cho tenant app chat, có tên `lab_chat`.
- Schema của DB lab = schema chat của một ứng dụng chat đa kênh viết lại bằng Go (bản v6, **fork**: EAIS sở hữu từ đây) + **phần mở rộng** cho các luồng mà app chat đời trước có dữ liệu nhưng schema gốc chưa nhận.
- Dữ liệu thật của app chat đời trước được nạp **một lần**. Sau đó EAIS **không** đọc DB đời trước, **không** chạy mã của hai ứng dụng kia, **không** đồng bộ logic của chúng. Phạm vi tách hẳn.

Vì thế "nạp qua cửa nạp của ứng dụng chat" (ý cũ ở 00-ROADMAP) được thay bằng: **ETL tất định một lần, giữ đúng các bất biến của schema gốc bằng cổng kiểm** (mục 3). Các bất biến này chép từ danh sách bất biến runtime của chính ứng dụng gốc, cộng thêm phép kiểm riêng của lab.

## 1. Bốn tầng dữ liệu của CHT

Theo khuôn bốn tầng của kiến trúc ([§5.0](../../01-architecture.md)):

| Tầng | Ở CHT là gì | Nằm ở đâu |
|---|---|---|
| OBSERVATION | tin nhắn nguyên văn, kèm người gửi, room, giờ gửi, khoá provider | `messages` + `message_ingestion_keys` (DB lab) |
| INTERPRETATION | người, khách, room, thành viên, loại tin đã chuẩn hoá | `provider_contacts`, `conversations`, `conversation_participants`, payload theo loại tin |
| FACT | giá đã báo, đơn đã chốt, SĐT đã xác nhận: **chưa có**, sẽ do Trạm 1 rút ra | kho sự thật của EAIS (chưa nối) |
| DERIVED | chỉ số: tỉ lệ trả lời đúng hạn, số khách bị bỏ rơi… | tính từ FACT; chưa có |

Nhãn của hệ đời trước (rủi ro, gợi ý AI, vi phạm SLA) **không phải FACT**. Chúng là **nhãn tham chiếu** để đo, và phải được kiểm trước khi tin.

## 2. Schema chuẩn: sáu vùng

```mermaid
flowchart LR
  subgraph P[Vùng 1: danh tính]
    PU[portal_users] --> PA[portal_accounts: tư cách trong tenant]
  end
  subgraph K[Vùng 2: kênh]
    NS[provider_namespaces: không gian uid của một tài khoản] --> PC[provider_connections: tài khoản kênh của doanh nghiệp]
    NS --> CT[provider_contacts: khách trong namespace]
    PA --> PC
    PC --> SH[provider_connection_shares: chia sẻ cho nhân viên]
  end
  subgraph R[Vùng 3: room]
    CV[conversations: direct = 1 khách, group = nhóm] --> CP[conversation_participants: CONNECTION + các CONTACT]
    CV --> ST[conversation_settings · conversation_read_state]
  end
  subgraph M[Vùng 4: tin và outbox]
    MS[messages: seq trong room] --> IK[message_ingestion_keys: INBOUND / ECHO / OUTBOUND]
    MS --> EV[conversation_events: bộ đếm seq chung]
    MS --> RX[message_reactions]
  end
  subgraph J[Vùng 5: chiếu]
    IB[conversation_inbox: tin cuối, chưa đọc, ghim]
  end
  subgraph X[Vùng 6: mở rộng lab EAIS]
    XL[nhãn rủi ro · ghim tin · phân công · SLA · phễu · cuộc gọi · prompt · tài liệu · hồ sơ người · gợi ý AI · lượt dùng AI]
  end
  PC --> CV
  CT --> CP
  CP --> MS
  EV --> IB
  MS --> XL
  CV --> XL
```

Luật thiết kế **bảng dữ liệu của tenant** (đo trên catalog DB lab ngày 23/11; phần mở rộng theo đúng luật này):
- có cột `tenant_id`; khoá ngoại tới bảng có tenant đều mang `tenant_id` ở đầu, nên một dòng của tenant A không thể trỏ sang dòng của tenant B ngay ở tầng PostgreSQL;
- `id` IDENTITY + khoá duy nhất có `tenant_id`: thường là `UNIQUE(tenant_id, id)`; bảng gắn chặt vào room thì dùng khoá theo room (ví dụ `conversation_participants`: `(tenant_id, conversation_id, id)`);
- có đủ cột vòng đời (`version`, `created_at`, `updated_at`, `deleted_at`…) và comment cho mọi bảng, mọi cột.

Ngoại lệ có chủ đích của schema gốc: bảng **toàn cục** không có `tenant_id` (danh tính `portal_users`, trạng thái đăng nhập, `schema_version`, `timeline_state`, `event_quarantines`; và `lab_meta`, `lab_import_report` của lab). Khoá ngoại trỏ tới danh tính toàn cục `portal_users` vì thế không mang `tenant_id`.

Các bảng "máy chạy thật" của schema gốc (journal provider, hàng đợi gửi, thiết bị, phiên đăng nhập, kho media gửi đi) có trong DB lab nhưng **rỗng**: lab không nối provider thật.

## 3. Bất biến phải giữ (cổng của DB lab)

Mã kiểm ở `tenants/chat-commerce/real/etl/20_kiem.sql` (máy cục bộ). Đạt nghĩa là mọi mục ra 0 vi phạm. Cổng đã được phá thử: mỗi đột biến làm đúng mục của nó đỏ (kết quả ở `03-data-map.local.md`).

| Mã | Bất biến |
|---|---|
| B01, B06, B11 | room có **bộ đếm seq chung** cho tin và sự kiện: liên tục từ 1, không khe; seq 1 luôn là `CONVERSATION_CREATED`; `conversation_latest_seq` = seq lớn nhất |
| B04, B18 | mỗi tin có đúng một `MESSAGE_CREATED` cùng seq, và ngược lại |
| B02, B12 | mỗi tin có đúng một khoá INBOUND (khách gửi) hoặc ECHO (chính tài khoản gửi), đúng theo loại người gửi |
| B03 | số thành viên room = số participant đang hoạt động |
| B07, B09 | mỗi room có đúng một participant CONNECTION, và đó là connection của room; room direct có khách là participant |
| B08 | room direct: khoá room = uid của khách trong namespace đó |
| B10 | mọi room có đủ cài đặt, trạng thái đọc, dòng chiếu inbox |
| B05, B16 | inbox chiếu đúng luật chiếu **trong mã** của ứng dụng gốc (không nằm trong schema): tin cuối = seq lớn nhất trong các tin có giờ gửi ≥ giờ lớn nhất − 60 giây; dòng chiếu ở `last_event_seq` = seq lớn nhất của room |
| B05b, B05c | sự kiện đã đánh dấu phát (lab không chạy relay); mốc đã đọc không vượt seq lớn nhất của room |
| B15 | cờ "chưa đọc" và "ghim" của inbox khớp dữ liệu gốc (đúng câu kiểm của ứng dụng gốc) |
| B13, B14 | tin thu hồi có `MESSAGE_DELETED`; **từng** cảm xúc có `REACTION_UPDATED` trỏ đúng tin và đúng người thả, không có sự kiện thừa |
| B17 | payload đúng hợp đồng theo loại tin (ảnh, tệp, video, link cần URL; danh thiếp cần số hoặc uid; sticker cần id và không có chữ) |
| D01–D08 | đối soát: mọi dòng nguồn trong phạm vi có **đúng một** kết cục (nạp / gộp / bỏ bản trùng y hệt / cách ly); kết cục không phải "nạp" phải có mã lý do; mã nguồn trong bảng kết cục phải có thật ở nguồn; số dòng đích = số dòng nạp |

## 4. Luật chuẩn hoá từ app chat đời trước

| Chủ đề | Luật | Vì sao |
|---|---|---|
| Tenant | tenant = khách sở hữu tài khoản kênh (người dùng có quyền quản trị bot) | hệ đời trước không có khái niệm tenant; lớp "tổ chức" gần như không dùng |
| Tài khoản kênh | gộp các bản ghi bot trùng (cùng chủ, cùng kênh, cùng uid) thành **một** connection; bot đã xoá vẫn nạp lịch sử, connection để tắt | đời trước tạo bot mới mỗi lần kết nối lại |
| Khách | khách = (namespace của connection, uid); cùng một người qua hai tài khoản là **hai** contact | uid của một số kênh phụ thuộc tài khoản đang xem |
| Room | room = hội thoại cũ ∪ nhóm ∪ room suy từ tin chưa gắn hội thoại (như ứng dụng gốc tự mở room khi có tin đến) | đời trước có tin không gắn hội thoại |
| Thứ tự tin | seq đánh theo (giờ gửi, id); thiếu giờ thì lấy giờ tin liền trước rồi liền sau | id của đời trước không tăng theo thời gian |
| Hướng tin | người gửi = uid của tài khoản → CONNECTION + khoá ECHO; khác → CONTACT + khoá INBOUND; gửi từ portal thêm khoá OUTBOUND | đúng luật khoá của ứng dụng gốc |
| Khoá trùng | trùng khoá trong cùng room và hướng: bản y hệt thì bỏ; khác nội dung thì giữ cả hai, khoá thêm hậu tố `#dupN` | không mất tin, không trùng khoá |
| Loại tin | ảnh/GIF/hình vẽ → `image`; ghi âm → `file`; link, danh thiếp có số, sticker có id → kiểu riêng; vị trí, cuộc gọi, bình chọn… → **tin chữ tóm tắt** `"[Nhãn] tiêu đề mô tả url"` | đúng luật của ứng dụng gốc: không bỏ loại tin nào |
| Dữ liệu nhạy cảm | không chép mật khẩu, khoá API, token, cookie bot; thẻ ngân hàng chỉ còn nhãn `[Thẻ ngân hàng]` | giảm dữ liệu không cần cho lab |
| Đã đọc | số chưa đọc cũ = N → mốc đọc ngay trước tin khách thứ N tính từ cuối | lịch sử cũ không biến thành hàng nghìn tin chưa đọc giả |
| Thời gian | cột không múi giờ coi là UTC (đã đo trên hai cột) | — |

## 5. Hướng lộn đã gặp (đừng lặp lại)

| Hướng lộn | Hậu quả | Làm đúng |
|---|---|---|
| Viết bảng ánh xạ từ trí nhớ, không đọc cột thật | gần hết tên cột sai; script đầu tiên chạy là hỏng | lấy cột từ catalog của DB nguồn; mỗi luật có lệnh đo kèm |
| Trích tệp, bảng, khoảng dòng không tồn tại | người học mở tệp không có | kiểm mọi tham chiếu `tệp:dòng` bằng script trước khi tin |
| Cho EAIS đọc thẳng DB của hệ đời trước | EAIS lệ thuộc schema cũ mãi mãi; tên sản phẩm lọt vào repo public | nạp một lần vào DB lab do EAIS sở hữu |
| Chèn SQL thẳng mà không có cổng bất biến | dữ liệu "nạp được" nhưng sai luật (khe seq, inbox lệch) mà không ai biết | ETL + cổng bất biến + đột biến chứng minh cổng chặn được |
| Gọi nhãn của hệ cũ là "sự thật" | đo trên nhãn sai | nhãn cũ là tham chiếu; lấy mẫu có người duyệt trước khi dùng làm đáp án |
| Rút "dữ kiện đơn hàng" khi bảng đơn hàng nguồn rỗng | không có đáp án để đo đúng/sai | chọn việc đầu tiên có đáp án thật (mục 6) |
| Đẩy dữ liệu ra dịch vụ huấn luyện bên ngoài | dữ liệu khách rời máy | là quyết định riêng của chủ dự án, không mặc định |

## 6. Trạm 1 (Data Digestion): đầu vào và đáp án có sẵn

Trạm 1 đọc **từ `lab_chat`** (vai `lab_app`), không đọc DB đời trước.

| Bài lab | Đầu vào | Đáp án có sẵn để đo | Cổng ra |
|---|---|---|---|
| T1-a Danh thiếp → SĐT có cấu trúc | tin loại `card` và tin chữ có số | payload `card.phone` (đã qua luật số của ứng dụng gốc); giao với hồ sơ khách có số | độ chính xác trên bộ ca khoá trước; nhánh nền = regex; kỳ vọng phủ SĐT có trần thấp (đo trước, số ở `.local.md`) |
| T1-c Khách chờ quá hạn | dòng thời gian tin trong room | **tính lại tất định** từ `messages` (luật thời gian có test); `sla_breach_log` cũ chỉ để so | luật mới chạy trên cùng dữ liệu; mọi chỗ lệch với nhật ký cũ giải thích được |
| T1-b Gắn nhãn rủi ro cho tin | tin của khách và nhân viên | **chưa có**: `message_risk_labels` là đầu ra của bộ dò cũ, có nhãn đã hỏng âm thầm (00-ROADMAP §5), nên **không** dùng làm đáp án; phải gán nhãn tay một bộ ca trước | precision/recall theo từng nhãn trên bộ ca gán tay, có khoảng tin cậy |

Thứ tự gợi ý: T1-c (tất định, rẻ nhất, đáp án tự tính) → T1-a → T1-b (chỉ sau khi có bộ ca gán tay). Đơn hàng, danh mục sản phẩm, transcript cuộc gọi: **không có đáp án** trong dữ liệu (bảng nguồn rỗng), để sau. Bài nào cũng theo khuôn hợp đồng `docs/viec/*/` và có nhánh nền đơn giản nhất chạy trên cùng bộ ca (`AGENTS.md` §19, §24).

## 7. Cách dùng

```bash
docker compose -f deploy/lab-chat-db.yml up -d --wait      # container eais-lab-pg, cổng 25434, volume bền
psql postgres://lab_app@127.0.0.1:25434/lab_chat            # vai thường cho mã lab
```

Dựng lại từ đầu hoặc khôi phục từ dump: xem `tenants/chat-commerce/lab/README.md`. Bộ ETL và dump là dữ liệu thật nên chỉ có trên máy, trong `tenants/chat-commerce/real/`.
