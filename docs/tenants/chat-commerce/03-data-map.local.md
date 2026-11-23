# 03 — Bản đồ dữ liệu: phần nội bộ (số thật, tên bảng nguồn, đường dẫn)

> Repo private (chủ dự án quyết 23/11/2026): tệp `*.local.md` được đưa lên git để đổi máy làm tiếp; không chép sang repo PUBLIC nào. Bản công khai: [03-data-map.md](03-data-map.md). Dựng ngày 23/11/2026.

## 1. Ở đâu

| Thứ | Vị trí |
|---|---|
| DB lab | container `eais-lab-pg` (`deploy/lab-chat-db.yml`), `127.0.0.1:25434`, DB `lab_chat`; vai `lab_app` (thường) và `postgres` (quản trị), xác thực trust chỉ trên loopback |
| DB nguồn (chỉ đọc) | container `uat-workgpt-local-pg`, `127.0.0.1:25433`, DB `uat_workgpt_ai` (bản chép cục bộ của hệ workgpt; bản gốc ở máy test, không đụng tới) |
| Schema fork | `tenants/chat-commerce/lab/schema/01–05` = 5 tệp `application/schema/*.sql` của repo `~/application/chat-crm`, HEAD `40e509f`, schema đổi lần cuối ở `1b64ad7` (29/10/2026); sha256 khớp từng tệp lúc chép (portal `8cad7997…`, chat `523999ee…`, quarantine `862b63ba…`, external_incoming `4f8e3118…`, version `75148d8f…`) |
| Bộ ETL | `tenants/chat-commerce/real/etl/`: `00_nap_nguon.sh` (staging chỉ đọc, bỏ cột bí mật), `10_etl_loi.sql`, `12_etl_mo_rong.sql`, `15_doi_soat.sql`, `20_kiem.sql` (26 mã D01–D08, B01–B18; ra 46 dòng kiểm), `22_van_tay.sql`, `dung_lab.sh` (dựng → kiểm → đổi tên → dump), `dot_bien_cong.sh` (15 đột biến), `van_tay_nguon.sh` |
| Bản dump | `tenants/chat-commerce/real/db/` (xem mục 4) |
| Khảo sát ánh xạ đầy đủ (95 dòng, 25 mục dữ liệu bẩn) | `~/application/notes/du-lieu/chuyen-db-workgpt-chatcrm/khao-sat-mapping.md` |

## 2. Số dòng đích (DB lab)

| Bảng | Dòng | Bảng | Dòng |
|---|---|---|---|
| `messages` | 83.658 | `message_risk_labels` | 1.178 |
| `conversation_events` | 91.224 | `call_logs` | 653 |
| `message_ingestion_keys` | 84.910 | `message_reactions` | 407 |
| `conversation_participants` | 51.165 | `provider_connections` / `provider_namespaces` | 281 / 281 |
| `provider_contacts` | 29.689 | `conversation_funnel_log` | 143 |
| `conversations` (+ settings, read_state, inbox 1–1) | 6.864 | `ai_prompts` | 131 |
| `conversation_tags` / `tags` | 122 / 74 | `conversation_pinned_messages` | 73 |
| `conversation_assignment_log` | 67 | `ai_usage_log` | 54 |
| `portal_accounts` / `portal_users` | 53 / 47 | `knowledge_documents` | 49 |
| `sla_breach_log` / `sla_policies` | 28 / 4 | `funnel_stages` | 27 |
| `ai_assist_suggestions` | 15 | `conversation_hidden_messages` | 12 |
| `provider_connection_shares` | 9 | `crm_persons` / `crm_person_contacts` | 2 / 2 |

## 3. Đối soát nguồn → đích (bảng `lab_import_report` trong DB)

Cột: nạp · gộp (vào dòng đích khác cùng khoá tự nhiên) · bỏ bản trùng y hệt · cách ly · **tổng = số dòng nguồn** · lý do.

| Bảng nguồn | Nạp | Gộp | Bỏ trùng | Cách ly | Tổng | Lý do (không nạp) |
|---|---|---|---|---|---|---|
| `ai_assist_feedback` | 1 | 0 | 0 | 0 | 1 |  |
| `ai_assist_suggestions` | 15 | 0 | 0 | 0 | 15 |  |
| `ai_assist_usage` | 54 | 0 | 0 | 0 | 54 |  |
| `chat_funnel_logs` | 143 | 0 | 0 | 25 | 168 | khong_xac_dinh_room 25 |
| `conv_assignment_log` | 67 | 0 | 0 | 0 | 67 |  |
| `conv_permission` | 0 | 0 | 0 | 3 | 3 | khong_co_chia_se_theo_room 3 |
| `crm_person_links` | 2 | 0 | 0 | 0 | 2 |  |
| `crm_persons` | 2 | 0 | 0 | 0 | 2 |  |
| `funnel_stages` | 27 | 0 | 0 | 0 | 27 |  |
| `organization_bots` | 0 | 0 | 0 | 1 | 1 | mo_hinh_to_chuc_khong_dung 1 |
| `organization_members` | 0 | 0 | 0 | 3 | 3 | mo_hinh_to_chuc_khong_dung 3 |
| `organizations` | 0 | 0 | 0 | 2 | 2 | mo_hinh_to_chuc_khong_dung 2 |
| `zalo_workgpt_account_and_bot` | 290 | 12 | 0 | 4 | 306 | gop_cung_tai_khoan 12; bot_bi_loai 4 |
| `zalo_workgpt_audit_messages` | 1.178 | 0 | 0 | 11 | 1.189 | tin_khong_duoc_nap 11 |
| `zalo_workgpt_bot` | 281 | 12 | 0 | 12 | 305 | gop_cung_tai_khoan 12; bot_khong_chu 6; kenh_khong_ho_tro 6 |
| `zalo_workgpt_bot_connect_user` | 4.486 | 390 | 0 | 455 | 5.331 | thieu_row_bot_id 439; trung_contact 390; uid_khong_hop_le 11; bot_bi_loai 5 |
| `zalo_workgpt_call_logs` | 653 | 0 | 0 | 0 | 653 |  |
| `zalo_workgpt_conversation` | 6.316 | 694 | 0 | 51 | 7.061 | gop_room 694; bot_bi_loai 42; khoa_khong_hop_le 9 |
| `zalo_workgpt_customer` | 47 | 0 | 0 | 70 | 117 | khong_co_quyen_tren_bot_nao 70 |
| `zalo_workgpt_customer_document` | 34 | 0 | 0 | 5 | 39 | workflow_khong_co_prompt 5 |
| `zalo_workgpt_group` | 525 | 2.902 | 0 | 657 | 4.084 | trung_hoi_thoai 2.894; khong_xac_dinh_bot 657; gop_room 8 |
| `zalo_workgpt_group_detail` | 20.159 | 0 | 0 | 1.985 | 22.144 | nhom_khong_co_room 1.774; uid_khong_hop_le 211 |
| `zalo_workgpt_message_reactions` | 407 | 30 | 0 | 32 | 469 | tin_dich_khong_duoc_nap 32; thay_bang_ban_moi_hon 30 |
| `zalo_workgpt_messages` | 83.658 | 0 | 288 | 8.410 | 92.356 | tin_khong_gan_bot 7.308; khong_xac_dinh_room 879; trung_y_het 288; bot_bi_loai 223 |
| `zalo_workgpt_pinned_messages` | 73 | 0 | 0 | 0 | 73 |  |
| `zalo_workgpt_prompt` | 131 | 0 | 0 | 0 | 131 |  |
| `zalo_workgpt_setting_bot_reply_group` | 671 | 0 | 0 | 350 | 1.021 | khong_co_room 350 |
| `zalo_workgpt_sla_notification_log` | 28 | 0 | 0 | 0 | 28 |  |
| `zalo_workgpt_tag` | 74 | 3 | 0 | 14 | 91 | khong_xac_dinh_bot 14; gop_ten 3 |
| `zalo_workgpt_tag_user` | 122 | 0 | 0 | 22 | 144 | khong_xac_dinh_room 22 |
| `zalo_workgpt_time_sla` | 4 | 0 | 0 | 0 | 4 |  |
| `zalo_workgpt_user_chat` | 2.265 | 0 | 0 | 126 | 2.391 | khong_xuat_hien_o_ket_noi_nao 126 |
| `zalo_workgpt_user_documents` | 15 | 0 | 0 | 0 | 15 |  |

`zalo_workgpt_google_storage_upload` (6.816) chỉ là bảng tra URL media cho tin, không chuyển dòng. 126 bảng nguồn còn lại không thuộc phạm vi (56 bảng rỗng; phần có dữ liệu: chiến dịch gửi hàng loạt, tính tiền/token, phiên đăng nhập, cấu hình hệ thống, hàng đợi sao lưu media, bản sao lưu `bak_*`).

## 4. Bằng chứng (23/11/2026, lượt dựng cuối)

| Kiểm | Kết quả |
|---|---|
| Cổng 46 mục (D01–D08, B01–B18) | lần dựng 1 và 2: 46/46 = 0 |
| Đột biến (`etl/dot_bien_cong.sh`) | 15/15 đỏ đúng mục; bản thật 46/46 = 0 |
| Dựng lại từ đầu lần 2 | vân tay 51 bảng trùng lần 1 (`etl/van_tay_lab_chat_build_*.txt`) |
| Khôi phục dump vào DB trống | vân tay trùng |
| DB nguồn trước/sau | `pg_stat_user_tables` 160 bảng không đổi (0 lệnh ghi) |
| Test Go so theo tên (6 gói quét docs/tenants) | 1082/1082 trùng nhánh gốc, 0 đỏ mới |

## 5. Đưa lên git (chủ dự án quyết 23/11, repo private)

- `tenants/chat-commerce/real/db/lab_chat_20261123110557.dump`: dump `lab_chat` (pg_dump -Fc). 13 chuỗi dạng token (JWT/Facebook) trong nội dung tin đã thay bằng `[da-che-token]`.
- `tenants/chat-commerce/real/nguon/uat_workgpt_ai_che-bi-mat.sql.gz`: dump DB nguồn, **đã đặt rỗng 28 cột bí mật** (632 ô) và che 14 chuỗi token trong tin/URL. Đủ để chạy lại ETL ở máy mới (ETL không đọc cột bí mật).
- Bản đủ bí mật (19 bảng, CSV): `~/bi-mat-workgpt-20261123/` (quyền 600, KHÔNG lên git) — mang tay cùng các tệp `.env`.
- Quét giá trị (FB/Google/JWT/khoá API/bcrypt/khoá riêng/DSN có mật khẩu) trên mọi tệp commit: 0.

Khôi phục ở máy mới: README `tenants/chat-commerce/lab/README.md` (bước 2a). Dựng lại DB nguồn: `zcat …che-bi-mat.sql.gz | psql` vào một DB trống, rồi `dung_lab.sh` (đổi SRC_CT/SRC_DB nếu khác).
