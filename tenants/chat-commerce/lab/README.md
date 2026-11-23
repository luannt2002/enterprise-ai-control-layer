# DB lab của tenant app chat (`CHT`)

Schema và cách vận hành DB lab `lab_chat`. Bản đồ dữ liệu, bất biến và luật chuẩn hoá: [`docs/tenants/chat-commerce/03-data-map.md`](../../../docs/tenants/chat-commerce/03-data-map.md).

## Schema

| Tệp | Nội dung | Nguồn |
|---|---|---|
| `schema/01-portal.sql` … `schema/05-version.sql` | schema chat v6: danh tính, kênh, room, tin, outbox, chiếu inbox (36 bảng) | **fork** từ một ứng dụng chat đa kênh viết bằng Go; chép nguyên từng byte, không sửa |
| `schema/10-ext-kenh.sql` | thêm kênh lưu lịch sử (ZALO_OA, ZALO_MINIAPP, WEB, LINE, SHOPEE, TIKTOK_SHOP, KAKAOTALK) | EAIS |
| `schema/11-ext-lab-meta.sql` | `lab_meta` (nguồn gốc bản dựng), `lab_import_report` (đối soát) | EAIS |
| `schema/12-ext-luong.sql` | 14 bảng luồng nghiệp vụ: nhãn rủi ro, ghim tin, phân công, SLA, phễu, cuộc gọi, prompt, tài liệu, hồ sơ người, gợi ý AI, lượt dùng AI | EAIS |

Luật sửa: **không** sửa tệp `0x`. Mọi thay đổi của EAIS viết thành tệp `1x` mới, theo đúng quy ước bảng của schema gốc (`03-data-map.md` §2).

## Vận hành

```bash
# 1. bật container lab (bền qua khởi động lại; khác deploy/docker-compose.yml dùng tmpfs cho test)
docker compose -f deploy/lab-chat-db.yml up -d --wait

# 2a. khôi phục từ bản dump (dữ liệu thật, chỉ có trên máy)
docker exec -i eais-lab-pg createdb -U postgres lab_chat
docker exec -i eais-lab-pg psql -U postgres -c "DO \$\$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'lab_app') THEN CREATE ROLE lab_app LOGIN NOSUPERUSER NOBYPASSRLS; END IF; END \$\$"   # vai không nằm trong dump
docker exec -i eais-lab-pg pg_restore -U postgres -d lab_chat --no-owner < tenants/chat-commerce/real/db/<bản dump>.dump

# 2b. hoặc dựng lại từ đầu từ bản chép của hệ nguồn (cần container nguồn, chỉ đọc)
bash tenants/chat-commerce/real/etl/dung_lab.sh

# 3. kết nối
psql postgres://lab_app@127.0.0.1:25434/lab_chat     # vai thường: đọc/ghi dữ liệu, không superuser
psql postgres://postgres@127.0.0.1:25434/lab_chat    # quản trị
```

`dung_lab.sh` dựng vào một DB build mới, chạy đối soát và cổng bất biến, và **chỉ đổi tên thành `lab_chat` khi cổng đạt**. DB lab cũ được đổi tên thành `lab_chat_cu_<giờ>`, không bị xoá.

## Ranh giới

- Dữ liệu thật, bộ ETL (chứa tên bảng của hệ nguồn) và bản dump nằm ở `tenants/chat-commerce/real/`, bị `.gitignore`. Repo này public.
- Mã lab của EAIS **ghi** vào DB lab thì phải giữ các bất biến ở `03-data-map.md` §3; chạy lại cổng sau mỗi lần ghi.
- DB lab không nối provider thật: không gửi tin ra kênh nào.
