# Mục lục roadmap của EAIS

> Một cửa vào cho mọi tài liệu roadmap: cái nào **hiện hành**, cái nào chỉ để **tra cứu**, cái nào là **lịch sử**, và đọc theo thứ tự nào. Lập ngày 23/11/2026, mốc mã `b1a1ebd`.
>
> Thứ bậc khi các tệp nói khác nhau: theo câu "Thứ bậc khi mâu thuẫn" ở phần đầu `docs/ROADMAP-DAY-DU.md`.

## 1. Đọc theo thứ tự nào

1. **Học EAIS từ cơ bản tới nâng cao:** `docs/study/LO-TRINH-HOC.md`. Chín bậc, từ chọn việc tới T2; mỗi bậc gắn với mã ở `b1a1ebd`.
2. **Roadmap hiện hành:** `docs/ROADMAP-DAY-DU.md` (D-RM-01). Hai cổng ở §4; mọi luồng L0–L10 ở §5; MVP ở §5b; các phase ở §6.
3. **Case study đang mở:** `docs/tenants/chat-commerce/00-ROADMAP.md`. Tenant bán hàng qua chat (`CHT`), dùng DB mẫu cục bộ làm dữ liệu, áp mọi luồng L0–L10 vào một tenant.
4. **Trạng thái và câu chờ quyết:** `docs/STATUS.md` (đầu tệp) và `docs/CHO-QUYET-DINH.md`.

## 2. Mọi tài liệu roadmap

| Tệp | Trạng thái | Dùng để |
|---|---|---|
| `docs/ROADMAP-DAY-DU.md` | **HIỆN HÀNH** từ 21/10/2026 (D-RM-01) | bản đồ luồng L0–L10, hai cổng, MVP, phase. Cột "Hiện có" ghi ở mốc `d6afad7`, nên một số ô đã cũ so với mã (`docs/study/LO-TRINH-HOC.md` §12) |
| `docs/ROADMAP-RAG.md` | hiện hành cho riêng RAG; làm sau MVP (D-RAG-00) | mindset RAG, bốn luồng, các nấc RAG-0…RAG-8 |
| `docs/tenants/chat-commerce/00-ROADMAP.md` | **mới, 23/11/2026**; DOCS_ONLY | case study chuẩn hoá và ứng dụng cho một tenant bán hàng qua chat |
| `docs/study/LO-TRINH-HOC.md` | hiện hành (bản 3, 23/11/2026) | lộ trình học; không phải roadmap xây |
| `docs/viec/*/` | hợp đồng từng việc (`CONG-QUANIT.md`, `HOP-DONG.md`, `KE-HOACH.md`) | L0 áp cho từng việc nghiệp vụ |
| `docs/ROADMAP.md` | chỉ để tra cứu (tạo 21/10; D-RM-01 thay ngay tối 21/10) | roadmap hợp nhất với khung QuânIT (đặt dưới tên cũ của dự án) |
| `docs/05-master-roadmap.md` | lịch sử (roadmap gốc tạo 20/10, Phase 0–10) | phạm vi rộng nhất mà `ROADMAP-DAY-DU.md` kế thừa |
| `docs/v3/*` | lịch sử (V3, R0–R12, tạo 20/10; D-RM-01 thay tối 21/10) | ma trận hiện trạng, DAG, backlog của V3 |
| `docs/study/README.md` | lịch sử (lộ trình học 2.1, 21/10) | bản trước của lộ trình học |

## 3. Quan hệ giữa các thế hệ

```mermaid
flowchart LR
  R05[05-master-roadmap: tạo 20/10] --> V3[v3 R0–R12: tạo 20/10, hiện hành ngày 20/10]
  V3 --> R1[ROADMAP.md hợp nhất với QuânIT: tạo 21/10]
  R1 -- bị D-RM-01 thay tối 21/10 --> RD[ROADMAP-DAY-DU: hiện hành]
  V3 -- bị D-RM-01 thay tối 21/10 --> RD
  R05 -- phạm vi rộng nhất được giữ --> RD
  RD --> RAG[ROADMAP-RAG: nhánh RAG]
  RD --> CHT[tenants/chat-commerce/00-ROADMAP: case study]
  RD --> HOC[study/LO-TRINH-HOC: lộ trình học]
```

## 4. Khi thêm roadmap mới
- Thêm một hàng ở mục 2, ghi trạng thái và ngày.
- Roadmap mới **trỏ** vào luồng ở `ROADMAP-DAY-DU.md` §5, không chép lại sơ đồ.
- Số đo trên dữ liệu thật không vào git (`docs/CONVENTIONS.md` §7): đặt ở tệp `*.local.md` hoặc ở `tenants/<tenant>/real/`.
