# Việc đang mở, tách theo luồng (23/11/2026)

> Một luồng = một phạm vi. Không làm việc của luồng này trong luồng khác. Mỗi luồng ghi: mục tiêu, điều kiện, xong khi nào, phạm vi (làm / không làm), trạng thái, việc tiếp theo, và chỗ chờ chủ máy quyết.
> Phiên hiện tại đã rất dài (đã nén ngữ cảnh một lần). Đề nghị: phiên này chỉ làm cho xong **L5**; các luồng khác mở phiên riêng trong đúng thư mục dự án, bắt đầu bằng việc đọc mục của luồng đó trong tệp này.

| Luồng | Tên | Trạng thái | Chờ chủ máy |
|---|---|---|---|
| L1 | Dọn máy trước khi cài lại | phần tự làm được đã xong (lô C–H, C-1) | chọn mục bỏ ở nhóm A; chép tay bí mật; dọn Thùng rác |
| L2 | Đẩy lô 6 lên backup-1811 | chưa làm | cho phép commit + push |
| L3 | KDC-04 (agent-environment) | đứng yên từ 18/11 | không (cần phiên riêng) |
| L4 | Kiến thức RAG / AI doanh nghiệp | 6 tệp notes xong, kể cả mindset tổng hợp và hỏi đáp; soát lần 1 trả KHONG-DAT, đã sửa; soát lần 2 trả KHONG-DAT (CHẶN-3 độ phủ, CHẶN-4 sơ đồ), đã sửa tối 23/11; chờ soát lần 3 | — |
| L5 | Audit 2 dự án (`audit-ai-flow-enterprise`) | **xong 23/11, chiều**: `PHAN-TICH-SAU-2-DU-AN-20261123.md` (1.086 dòng, phụ lục A–F) + 14 ghi chú gốc + 2 bản soát playbook; **mọi tệp trong `src/` đã có người mở** (workgpt 369/369, ragbot 652/652); `scripts/` (189) và `alembic/` (317) của ragbot chưa ai mở. Soát lần 2: KHONG-DAT (`notes/du-lieu/nghien-cuu-20261123/soat-doc-lap-lan-2.md`); đã sửa CHẶN-3, CHẶN-4 và N1–N14 tối 23/11, chờ soát lần 3 | xoá bản chép sau khi chuyển báo cáo ra (mục L5) |
| L6 | Vá lỗi bảo mật workgpt đã xác nhận | chưa làm, chưa thuộc phạm vi | quyết có vá không, ai deploy |
| L7 | Rút luật / skill từ phiên (harvest) | **partial 23/11**: `xoa_duoc.py` có test; 3 dòng luật và 2 tệp knowledge; harvest ở `notes/box/harvest/`; phần chạm `agent-environment` còn là đề xuất | cho sửa skill `delegating-work` và hook (sau KDC-04); có cài mermaid-cli không |
| L8 | Việc treo từ trước (khoá cần thu hồi, công cụ, memory) | chưa làm | thu hồi khoá là việc của chủ máy |
| L9 | Worktree nháp của phiên khác trong `/tmp` | chưa làm | quyết bỏ |
| L10 | Vá lỗi ragbot đã xác nhận (mới, 23/11 chiều) | chưa làm, chưa thuộc phạm vi | quyết có vá không, ai deploy; trả lời 5 câu đo ở mục L10 |
| L12 | Case study tenant app chat `CHT` trong EAIS + DB lab do EAIS tự quản (mới, 23/11 tối) | chủ dự án đổi hướng 23/11: EAIS tự quản DB lab `lab_chat` (fork schema chat-crm v6 + 14 bảng luồng workgpt), nạp một lần, không đồng bộ logic hai dự án kia. Đã dựng: container `eais-lab-pg` (25434), ETL + đối soát + cổng 44 mục ở `tenants/chat-commerce/real/etl/` (gitignored), tài liệu `docs/tenants/chat-commerce/03-data-map.md` (+ `.local.md`), `tenants/chat-commerce/lab/`; khảo sát ánh xạ xong (`notes/du-lieu/chuyen-db-workgpt-chatcrm/khao-sat-mapping.md`); soát 11 tài liệu của agent khác đang chạy; chưa commit, chưa soát độc lập | cho commit lô EAIS (sau một lượt soát độc lập); trả lời `Q-CHT-1`, `Q-CHT-3`, `Q-CHT-5`; chọn bài lab Trạm 1 đầu tiên |
| L11 | Bộ dò `bot_no_reply` của workgpt hỏng âm thầm (mới, 23/11 tối) | đã chứng minh bằng code và DB máy test, chưa sửa | quyết có sửa không; đây cũng là ứng viên (b) cho "việc nghiệp vụ đầu tiên" |
| — | `wechat-nodejs`, `agent-wechat` | việc mới của chủ máy | **ngoài phạm vi, không đụng** |

---

## L1. Dọn máy trước khi cài lại

- **Mục tiêu:** bỏ hết thứ đã có bản ở nơi khác hoặc sinh lại được, không mất dữ liệu.
- **Điều kiện:** mỗi lần xoá chạy đủ quy trình: ghi gần đây, tiến trình (có đối chứng dương), symlink, `gio trash`, xác minh trong Thùng rác, ghi sổ `da-xoa-20261119.txt`. Thiếu một bước thì không xoá.
- **Xong khi:** mọi mục còn lại trong `~/application` đều thuộc một trong hai nhóm: "giữ có lý do" hoặc "đã chép tay ra ổ ngoài rồi xoá".
- **Làm:** `~/application/*` và các tệp bên ngoài đã ghi trong DOI-MAY.
- **Không làm:**
  - đổi `.env` hay quyền tệp khi chưa được duyệt;
  - xoá vĩnh viễn (dọn Thùng rác);
  - đụng `wechat-nodejs`, `agent-wechat`;
  - đụng thư mục audit (L5).
- **Trạng thái:** sổ mục 12–16 (lô E, F, G, H, C-1). `~/application` còn 3,3G; Thùng rác 61G.
- **Chờ chủ máy quyết:**
  1. Nhóm A có bỏ không:
     - `model-bench/runs` (239M);
     - `eais-wt/bin/chatbridge.truoc-*` (~108M);
     - `testweb-ai/.crush/crush.db` (135M);
     - `sigforge/.cache` (206M);
     - các cache sinh lại được: `ragbot/.mypy_cache`, `.pytest_cache`, `.ruff_cache`, `testweb-ai/backend/coverage`, `planport/bin`;
     - `opensource/superpowers` (11M; muốn bỏ thì sửa dòng trong `box.md`).
  2. Chép tay bí mật ở DOI-MAY §3 ra ổ ngoài hoặc ổ mã hoá. Đây là việc của chủ máy.
  3. Nhóm C (dữ liệu làm việc chỉ có trên máy): giữ hay bỏ từng mục.
  4. `learn_claudecode/bin/credentials.json`: token đăng nhập Claude, quyền 664, chưa có trong DOI-MAY §3. Thêm vào danh sách? Có `chmod 600` không?
  5. Dọn Thùng rác (`gio trash --empty`), rồi `git worktree prune` ở testweb-ai, dew, EAIS, sigforge.
  6. `labs_crm`: chủ ý xoá trên GitHub, hay cần khôi phục trong hạn 90 ngày?

## L2. Đẩy lô 6 lên backup-1811

- **Mục tiêu:** mọi thứ phiên này tạo ra có bản ngoài máy.
- **Điều kiện:** được cho phép commit cho đúng lô này; quét bí mật (có đối chứng dương); soát độc lập bằng `review_copy.py` trước khi commit (luật nhà).
- **Xong khi:** clone mới của backup-1811 có đủ các mục dưới đây, và khớp theo nội dung.
- **Làm (danh sách lô 6):**
  - notes:
    - `c1-adapchunk-rut-gia-tri.md`;
    - `rag-luong-chunking-agentic.md`;
    - `ai-doanh-nghiep-do-tin-cay-luong-chuan.md`;
    - `ai-doanh-nghiep-tier-dac-ta.md`;
    - `hoi-dap-ai-rag-20261123.md`, `ai-doanh-nghiep-mindset-tong-hop.md` (thêm 23/11);
    - `00-MUC-LUC.md` (21 tệp);
    - `notes/du-lieu/nghien-cuu-20261123/`: 13 ghi chú, các bản soát độc lập, 6 script đo (thêm `kiem_fanin.py`);
    - `notes/box/harvest/` (catalog + báo cáo harvest 23/11);
    - các báo cáo audit, **sau khi** chuyển ra khỏi thư mục audit (mục L5) và quét bí mật. Thư mục audit thì không bao giờ được đưa lên;
    - `notes/du-lieu/sigforge/v060-2026-11-19/` (chưa có trong backup);
  - memory sigforge mới (20/11);
  - sổ xoá mục 11–16; các sửa ở `DOI-MAY.md`, `REPO-NGOAI.md`;
  - công cụ `xoa_duoc.py` (sửa 23/11: báo LOI khi chưa fetch), `test_xoa_duoc_fetch.sh`, `phu.py`;
  - `~/.agents/rules/lessons.md` và `~/.agents/knowledge/` (3 tệp mới hoặc sửa ngày 23/11, cộng `INDEX.md`). **Cần kiểm trước:** `backup-1811` đã chứa `~/.agents` chưa. DOI-MAY ghi thư mục này "chỉ có trên máy, không có git", và phiên này chưa tìm thấy bản clone nào của `backup-1811` để đối chiếu;
  - thư mục `truoc-xoa-lo-E/`, `truoc-xoa-lo-G/`, `truoc-xoa-lo-H/`;
  - tệp này.
- **Không làm:** đưa bí mật lên (các `.env`, cookie phiên Zalo, `credentials.json`); đổi repo sang công khai. `~/application/z-luannt-audit-ai.md` không được đưa lên repo công khai nào, vì có IP nội bộ và mật khẩu của máy test 160. Đưa lên `backup-1811` (riêng tư) thì do chủ máy quyết; chủ máy đã xác nhận 160 là máy test.
- **Trạng thái:** chưa bắt đầu.
- **Chờ chủ máy:** cho phép commit + push lô 6.

## L3. KDC-04 (agent-environment, rule conflicts)

- **Mục tiêu:** soát độc lập bản sửa vòng 6–7; DAT thì commit và merge `main` theo `kdc04/commit-plan.md`.
- **Điều kiện:** khôi phục nhánh `feat/defining-tasks-harvesting-logic`; chạy `review_copy.py`.
- **Xong khi:** người soát trả `KET-LUAN: DAT`, đã merge.
- **Làm:** repo `agent-environment`. **Không làm:** sửa luật ngoài KDC-04.
- **Trạng thái:** đứng yên từ 18/11; phiên này không đụng.
- **Việc tiếp:** mở phiên riêng trong `~/application/agent-environment`.

## L4. Kiến thức RAG / AI doanh nghiệp

- **Mục tiêu:** kiến thức của các đợt nghiên cứu nằm bền trong `~/application/notes/`.
- **Xong khi:** 4 tệp đã có, bản nháp nghiên cứu nằm ngoài `/tmp`, các báo cáo đã qua một lượt soát độc lập.
- **Làm:** `notes/` và `notes/du-lieu/`. **Không làm:** sửa code dự án dựa trên báo cáo (việc đó thuộc phiên của từng dự án).
- **Trạng thái (23/11, chiều):**
  - đã xong 6 tệp: `c1-adapchunk-rut-gia-tri.md`, `rag-luong-chunking-agentic.md`, `ai-doanh-nghiep-do-tin-cay-luong-chuan.md`, `ai-doanh-nghiep-tier-dac-ta.md`, `hoi-dap-ai-rag-20261123.md`, `ai-doanh-nghiep-mindset-tong-hop.md` (tệp mindset là cửa vào);
  - 13 bản nháp nghiên cứu đã nằm ở `notes/du-lieu/nghien-cuu-20261123/`;
  - soát độc lập lần 1 (`soat-doc-lap-6-tai-lieu.md`) trả `KHONG-DAT` với 2 lỗi CHẶN: Kev bị coi là không tồn tại; fan-in mâu thuẫn. Kèm 9 ghi chú G1–G9. Cả hai lỗi CHẶN và 9 ghi chú đã sửa ngày 23/11;
  - phép đo mới khi sửa: regex số hiệu của C-1 không khớp "Điều 5", và thưởng khớp mã cho chunk sai cũng bằng 1,00. Script đo nằm ở `notes/du-lieu/nghien-cuu-20261123/`;
  - đặc tả tier: cột fan-in sinh lại từ cột "Dựa vào", có cổng `kiem_fanin.py` (lệch 0; bản cũ lệch 45; 2 đột biến đều bị bắt); thêm 26 sơ đồ 5.1. Cú pháp mermaid chưa có parser để kiểm (CHƯA ĐO).
- **Việc tiếp:** soát độc lập lần 2 trên bản đã sửa.

## L5. Audit 2 dự án (`~/application/opensource/audit-ai-flow-enterprise`)

- **Mục tiêu:** hiểu luồng ứng dụng AI thật của workgpt_master_ragbot và ragbot; chấm README của agent khác; xếp lỗi theo tier C0–C2.
- **Điều kiện:** chỉ đọc; không sửa README (người chấm không sửa bài); không chạy code hay test.
- **Xong khi:** có **một** tệp phân tích trong thư mục audit gồm:
  - chấm README (Phần I–V và VI–VII);
  - luồng thật của 2 dự án;
  - bảng điểm chạm model;
  - bảng tier có / một phần / thiếu;
  - lỗi theo mức, kèm cách phá thử;
  - mẫu làm tốt;
  - bài học.
- **Làm:** đọc 2 bản chép trong thư mục audit; đối chiếu với repo cục bộ.
- **Không làm:**
  - sửa lỗi (đó là L6);
  - xoá hay dọn thư mục audit;
  - push gì lên đâu.
- **Kết quả (23/11):**
  - cả hai dự án đạt 0/8 thành phần T0 ở mức CÓ;
  - workgpt có 30 nơi gọi model, ragbot có 33;
  - README của agent kia: Phần VI–VII đúng 79,6% (`KHONG-DAT`), Phần I–V sai hoặc dẫn sai 22/88; chỉ nêu 2/10 lỗi nặng nhất.
- **Có người ghi song song trong thư mục audit:** lúc 11:28, một bên khác (không phải phiên này) sửa `README.md` và tạo `ENTERPRISE_AI_PLAYBOOK.md`. Hai bên không ghi chung tệp nào: phiên này chỉ ghi `PHAN-TICH-SAU-2-DU-AN-20261123.md`. Số dòng trích README trong tệp phân tích có thể lệch theo bản README mới.
- **Bí mật trong thư mục audit:** `admin_workgpt_dev/workgpt_master_ragbot/google-oauth-app.json` (quyền 600) chứa client secret và refresh token OAuth Google thật, dùng chung cho mọi tenant. Thư mục audit không bao giờ được đưa lên backup-1811 hay bất cứ đâu. Khi xong L5 thì xoá bản chép (bản gốc còn trên server).
- **Trạng thái (23/11, chiều):**
  - đã đọc xong qua 3 đợt (W1–W3, R1–R2; W4; W5a, W5b, R3a–R3d), cộng 31 tệp workgpt cuối do phiên này tự đọc. Độ phủ đo bằng `notes/du-lieu/nghien-cuu-20261123/do_phu_doc.py`, chỉ tính `src/`: workgpt 369/369 tệp, ragbot 652/652 tệp (Phụ lục F, mục F0). Ngoài `src/` chưa ai mở: ragbot `scripts/` 189 tệp (ghi chú nhắc tên 5), `alembic/` 317 tệp (nhắc tên 12), `tests/` 894 tệp;
  - Phụ lục F có 11 phát hiện mới mức Cao, đều ở ragbot. 11 phát hiện nặng nhất đã tự kiểm lại bằng code, 2 trong số đó chạy thật mã gốc (nén prompt, bộ lọc cliff), và cả 11 đều khớp;
  - soát toàn văn playbook xong (`SOAT-PLAYBOOK-TOAN-VAN-20261123.md`): 131 khẳng định, đúng rõ 27,5%;
  - "đọc 100%" của README là sai (41/1.041 tệp).
- **Dữ liệu nhạy cảm trong bản chép, ngoài `google-oauth-app.json`** (chỉ đếm, không mở):
  - `ragbot/var/parsed_md`: 315 tệp, 17MB, toàn văn tài liệu khách;
  - `ragbot/logs/trace`: 2.908 tệp vết request, có prompt và câu trả lời thô.
- **Trước khi xoá bản chép** (cần chủ máy cho phép xoá):
  1. chuyển `PHAN-TICH-SAU-2-DU-AN-20261123.md`, `SOAT-LO-TRINH-PLAYBOOK-20261123.md`, `SOAT-PLAYBOOK-TOAN-VAN-20261123.md` và `ghi-chu-goc-20261123/` sang `~/application/notes/du-lieu/audit-2-du-an-20261123/`;
  2. sửa các đường dẫn trỏ tới chúng ở `hoi-dap-ai-rag-20261123.md`, `ai-doanh-nghiep-mindset-tong-hop.md` và tệp này;
  3. quét bí mật các tệp đã chuyển, có đối chứng dương;
  4. quyết giữ hay bỏ 5 tệp do bên ghi khác tạo trong thư mục này ngày 23/11 (`UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md`, `UNIVERSAL_AI_BASE_ARCHITECTURE.md`, `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md`, `EAIS_100_PERCENT_FLOW_ANATOMY.md`, `STATION_BY_STATION_MASTER_BLUEPRINT.md`). Phần dẫn code EAIS của chúng có nhiều đường dẫn không tồn tại (`notes/soat-z-luannt-audit-ai-20261123.md` §3);
  5. rồi mới `gio trash` bản chép, theo quy trình xoá 5 bước.
- **Không đụng:** `README.md`, `ENTERPRISE_AI_PLAYBOOK.md`, `STATION_BY_STATION_MASTER_BLUEPRINT.md` và các tệp `EAIS_*`, `UAT_*`, `UNIVERSAL_*` của bên ghi khác.
- **Nguồn gốc (chủ máy trả lời 23/11):** thư mục audit được chủ máy chép từ server 130 (`Host 10.0.1.130` trong `~/.ssh/config`), nên là **bản mới nhất** của cả hai dự án. Bản gốc nằm trên server, vì vậy bản chép này **không phải bản duy nhất**. Các tệp sửa ngày 23/11 lúc 09:46 và 10:12 là sửa trên server. Repo `workgpt_master_ragbot` cục bộ (`001fdc7`, 22/10) đã cũ; lấy bản mới thì lấy từ server, không lấy từ máy này. Theo chủ máy, có thể từng có một bản audit trước đó, nhưng đã lỗi thời.

## L6. Vá lỗi bảo mật workgpt đã xác nhận

- **Mục tiêu:** đóng các lỗ đã đọc code xác nhận ngày 23/11.
- **Lỗi đã xác nhận (đọc code 23/11; danh sách đủ nằm trong tệp phân tích của L5):**
  - **cao:** tool `bankfeeds_payment` lấy số tiền và `durationMonths` do LLM điền (`tool-executor.service.ts:94`, `bankfeeds.service.ts:65`, `:418`). Khách chỉ cần thương lượng trong chat là có thể trả 500k mà nhận 36 tháng. Nhánh portal-payment làm đúng, nên dùng làm khuôn sửa;
  - **cao:** `POST ragbot/webhooks/chatinno-claim` không xác thực; `handleClaim` tin `callback_query.from.email` và `chat.id` lấy từ body, nên có thể giả người "nhận lead" và đẩy tên + SĐT khách vào hội thoại do kẻ tấn công chọn. Whitelist cho mọi người khi `LEAD_CLAIM_ALLOWED_EMAILS` rỗng;
  - **cao:** SSRF: server tải URL ảnh do khách gửi, cho đi theo redirect, không chặn đích nội bộ (`utils/media-extractor.ts:117-139`, `vision-extract.executor.ts:46-52`);
  - **cao nếu chưa đặt khoá:** `ChatApiKeyGuard` cho qua khi thiếu `RAGBOT_CHAT_API_KEY` (dòng 35–44); một khoá dùng chung cho mọi tenant; bot, tenant và khách lấy từ body; nhận mọi JWT còn hạn. Phạm vi bảo vệ gồm chat, documents, `assist/*` (cả `extensions/apply`), `sales-core`, `billing/orders`, `call-qc`;
  - **thấp (đính chính 23/11):** fallback `'default-secret'` ở `auth.module.ts:33` và `chat-api-key.guard.ts:80` thực tế **không với tới được**. Lúc khởi động `config/env.ts:55-56,103` bắt cả hai secret dài ≥32 ký tự, và `jwt.strategy.ts:9-10` ném lỗi khi thiếu. Vẫn nên xoá đi cho sạch.
- **Điều kiện:** các lỗi trên đều có trong bản mới nhất (lấy từ server 130). Cần có quyền ghi trên server 130 hoặc trên repo (GitLab của repo này đã mất quyền), và kiểm môi trường chạy thật có đặt `JWT_ACCESS_SECRET` và `RAGBOT_CHAT_API_KEY` không (chưa đo; chỉ được đọc tên biến, không in giá trị).
- **Xong khi:** mỗi lỗi có test âm, đỏ trên bản cũ và xanh trên bản vá; đã deploy; đã kiểm lại trên môi trường thật.
- **Không làm trong phiên này.** Mở phiên riêng trong repo dự án, sau khi chủ máy quyết.

## L7. Rút luật / skill từ phiên (harvest)

- **Mục tiêu:** các bước làm tay nhiều lần thành script, luật hoặc skill.
- **Ứng viên:**
  - quy trình xoá an toàn (5 bước) thành một script;
  - `xoa_duoc.py`, `phu.py`, `do_phu_doc.py` đưa vào kho công cụ chung;
  - `lessons.md`:
    - "fetch trước khi kết luận 'không có trên server'" (2 báo động nhầm);
    - "đếm lại lời khai của agent" (100% thực ra là 4%; 86% là con số trên bộ có nhãn sửa sau khi đã có dự đoán);
    - "ngày sửa của thư mục đánh lừa";
    - "đo bằng đúng runtime của ngôn ngữ đích": `grep -P` ở locale C hiểu `\b` theo byte, khác `re` của Python;
    - "kiểm lại phát hiện nặng trước khi báo" (`default-secret`, `bot-uid.ts`: 2 báo động giả bị chặn);
  - brief đọc code (skill `delegating-work` hoặc `defining-tasks`): "không ghi tệp nào, kể cả scratchpad; Python luôn `-I -B`". Đã lặp 7 lần trong phiên;
  - cổng nhất quán cho tài liệu có bảng phụ thuộc: `kiem_fanin.py` (sinh từ một cột nguồn, phá thử bằng đột biến);
  - khung tier và 15 câu tự soát thành mẫu brief cho dự án AI.
- **Điều kiện:** L5 xong. **Làm:** theo skill `harvesting-logic`. **Không làm:** sửa luật lõi `AGENTS.md` khi chưa được duyệt.
- **Kết quả 23/11 (harvest `~/application/notes/box/harvest/runs/20261123T0619Z-phien-23-11.md`, catalog cùng thư mục): `partial`.**
  - **Đã làm:**
    - `xoa_duoc.py` báo LOI khi còn nhánh server chưa tải mà có commit chưa chứng minh. Bằng chứng: test 4 ca đỏ trên bản cũ, xanh trên bản mới; 2 đột biến đều bị bắt; 2 repo thật giữ nguyên kết luận.
    - `lessons.md`: sửa dòng "audit chỉ đọc" (bản chép dùng-xong-bỏ, `-I -B`; đã đo `-I` một mình vẫn ghi `.pyc`); thêm "đo bằng runtime đích" và "fetch trước khi kết luận server", kèm 2 tệp knowledge mới.
    - `layout_check.py` ra 0 lỗi, `rule_conflicts.py` ra 0 xung đột.
  - **Còn đề xuất (FEAT-002 và các mục khác):**
    - khuôn brief chỉ-đọc trong skill `delegating-work` và hook chặn ghi cho subagent: repo `agent-environment` đang ở nhánh KDC-04, và hook đụng settings nên phải hỏi;
    - kỹ thuật "đo bằng mã gốc" thành mục trong skill: phải có test áp lực theo `writing-skills`;
    - self-test cho `do_phu_doc.py` và `kiem_fanin.py`; checklist "sửa một khẳng định thì grep mọi tài liệu";
    - mermaid-cli: bên thứ ba, phải chờ chủ máy cho phép.
  - **Thêm sau lượt soát 2 (23/11 tối):**
    - **Cổng mới `kiem_so_do.py`**: mỗi sơ đồ 5.1 phải có cạnh "thiếu điều kiện" và cạnh lỗi hoặc hết giờ. Bằng chứng: đỏ 41 chỗ trên bản cũ; 5/5 đột biến đỏ; bản thật xanh.
    - **`kiem_fanin.py` đọc thêm câu kết luận** (vá lỗ N7). Bằng chứng: 5 đột biến không tương đương đều đỏ, gồm M5 của người soát. Đột biến bỏ mục cuối danh sách thì tương đương, nên xanh là đúng.
    - **Ứng viên sửa skill `defining-tasks`**: `check_task.py` chỉ kiểm có khối mermaid, không kiểm nhánh lỗi và nhánh thiếu tiền điều kiện. Chính skill đòi ba nhánh đó, và lượt soát 2 đếm 14/26 sơ đồ thiếu nhánh thiếu tiền điều kiện. Sửa ở `agent-environment` theo `writing-skills`, kèm test đỏ trước.
    - **Bài học đột biến**: phải `diff` bản đột biến với bản gốc trước khi đọc kết quả cổng. Lượt này có một đột biến "sống sót" chỉ vì mẫu `awk` không khớp dòng nào, tức đột biến chưa hề được áp.
    - **Bài học sơ đồ**: vẽ sơ đồ xong phải so từng nhánh với "If unmet" và AC của chính thành phần. Hai sơ đồ (C1.4, C2.2) từng vẽ ngược văn bản; cổng cấu trúc không bắt được lớp lỗi này, chỉ người đọc bắt được.
  - "Đếm lại lời khai của agent" và "kiểm lại phát hiện nặng" đã có trong luật cũ (`tri-dut-diem-khong-fix-tam`), nên không thêm dòng mới. "Ngày sửa của thư mục đánh lừa" mới có 1 ca, chưa đủ thành luật.

## L8. Việc treo từ trước (mang sang từ các phiên trước)

- **Thu hồi khoá (việc của chủ máy):**
  - mật khẩu root SSH;
  - mật khẩu phần mềm điều khiển từ xa;
  - khoá maps API;
  - PAT GitLab "audit v2" và `~/.ssh/id_ed25519_gitlab_audit`;
  - khoá API trong `notes/security-innocom/z-.ms` cũ;
  - ~~mật khẩu `postgres` của `10.0.1.160`~~: **chủ máy quyết 23/11 là không cần đổi**, vì 160 là máy test. Vẫn cần một vai chỉ-đọc không phải superuser, vì EAIS từ chối vai superuser (`notes/soat-z-luannt-audit-ai-20261123.md` §7, bước 0).
- **Công cụ:**
  - `backup_audit.py` bỏ qua `.local` (`SKIP_DIRS`);
  - `review_copy.py` đôi khi để sót bản chép trong `/tmp`.
- **Memory:** memory của ASIE trỏ tới một tệp đã xoá.
- **Dự án** (làm trong phiên của từng dự án):
  - brief cho Kev: Kev là model mở `jaredpalmer/kev`, có số đo của tác giả nhưng chưa có số trên dữ liệu của chủ máy;
  - chạy lại Jev ≥3 lượt;
  - lộ trình 5 pha ragbot/EAIS (trong báo cáo độ tin cậy).
- **Ràng buộc cũ đã hết hiệu lực:** "không push diff sigforge v0.5.1 lên bản công khai trước khi phát hành", vì v0.6.0 đã phát hành (tag `v0.6.0` = `main`).

## L9. Worktree nháp của phiên khác trong `/tmp`

- **Là gì:**
  - 30 worktree nháp sigforge (2 phiên, 19–20/11). Bản cuối = tag `v0.6.0` đã lên GitHub; các bản trung gian không có trên server.
  - 51 bản ghi worktree EAIS mà thư mục đã mất (chỉ là metadata).
- **Chờ chủ máy:** bỏ các bản nháp trung gian? (Chúng sẽ mất khi khởi động lại máy.)

## L10. Vá lỗi ragbot đã xác nhận (mới, 23/11 chiều)

- **Mục tiêu:** đóng các lỗ của ragbot ở Phụ lục F, mục F2 của bản phân tích. Bản mới nhất nằm trên server 130.
- **Ba việc rẻ, làm trước:**
  - tắt nén prompt, hoặc bỏ các mẫu "tham khảo/nguồn/xem thêm" (F-H1);
  - public path về mức `guest` (F-H2);
  - chặn `/api/ragbot/test/*` và `/health/models` ở gateway (F-H4).
- **Chờ chủ dự án đo** (đây là thứ không tự đoán được):
  1. gateway có chặn `/api/ragbot/test/*` và `/health/models` từ ngoài không;
  2. `system_config` trên prod có ghi đè `prompt_compression` không;
  3. caller của `POST /chat` có gửi `external_message_id` không;
  4. schema `outbox` trên prod có khớp baseline không, tức `record_tenant_id NOT NULL`;
  5. env prod: `APP_ENV`, có `JWT_PUBLIC_KEY_PATH` không. Chỉ đọc tên biến, không in giá trị.
- **Xong khi:** mỗi lỗi có test âm, đỏ trên bản cũ và xanh trên bản vá; đã deploy; đã kiểm lại trên môi trường thật.
- **Không làm trong phiên này.** Mở phiên riêng trong repo ragbot.

## L11. Bộ dò `bot_no_reply` của workgpt hỏng âm thầm (mới, 23/11 tối)

- **Lỗi, hai lớp.**
  1. Thiết kế (W5b-R1). Cron 5 phút, mỗi tin chỉ được xét một lần theo watermark `id`, mà nhãn lại đòi tin đã cũ hơn 5 phút (`modules/bot-audit/bot-audit.service.ts:371-376, 403-428, 479-491`). Kết quả: chỉ bắn khi cron trễ.
  2. **Bảng nguồn đã bị bỏ (mới, đo DB).** Bộ dò đọc `zalo_workgpt_messages_latest`, bảng ngừng cập nhật từ 09/07/2026. Nền tảng nay dùng `zalo_workgpt_conversation`.
  - Lý do "lệch 7 giờ" của W5b không đứng: cột `time` lưu UTC, đo bằng phân bố giờ trong ngày.
- **Số đo** (máy test 160, chỉ đọc; tệp SQL và lệnh ở `notes/soat-z-luannt-audit-ai-20261123.md` §11.4):
  - 05/2025–07/2026: bắt 295/2.148 ca đúng định nghĩa (13,7%; dữ liệu UAT từng được nạp lại nên có nhiễu). Bản trước ghi 305/3.768 (8,1%), sai vì đếm cả tin nhóm (lượt soát 3, CHẶN-5);
  - 08–11/2026: bắt **0/266**, và 0 tin khách khớp `messages_latest`;
  - `bot.repository.ts:163-168` (`findUserInfoByBot`) cũng đọc `messages_latest`, nên danh sách khách theo bot hiện tin cuối dừng ở 09/07;
  - cron chạy đều: 11.950 lượt từ 07/09, 0 lỗi, 38 lần trễ; vẫn 0 nhãn.
- **Sửa:** đọc `zalo_workgpt_conversation`; tách bước dò khỏi watermark (quét lại hội thoại có tin cuối của khách cũ hơn 5 phút, ghi `ON CONFLICT DO NOTHING`); cảnh báo khi bảng nguồn ngừng có dòng mới.
- **Phát hiện phụ, chưa kiểm hệ quả:** `cron/handlers/reengage.handler.ts:11` ghi `zalo_workgpt_conversation.last_time` là "giờ VN lưu như UTC", rồi `:68` so với `now() AT TIME ZONE 'Asia/Ho_Chi_Minh'`. Số đo cho thấy `last_time` trùng từng giây với `time`, mà `time` lưu UTC. Nếu vậy, cửa sổ "khách im N giờ" của reengage lệch 7 giờ, và tin nhắc lại có thể bị gửi sớm. Cách kiểm: đọc giá trị N trong cấu hình, rồi so mốc gửi tin reengage với `last_time` trên log gửi.
- **Test:** đỏ trên bản cũ ở bước "quét lại lúc t+6 phút"; xanh trên bản vá. Bộ đo DB ở trên dùng được làm phép so trước và sau trên dữ liệu thật.
- **Điều kiện:** quyền ghi repo workgpt (GitLab đã mất quyền) hoặc server 130; xem prod có đổi lịch cron trong `cron_job_settings` không.
- **Không làm trong phiên này.**
