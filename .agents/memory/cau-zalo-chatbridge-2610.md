---
name: cau-zalo-chatbridge-2610
description: "Cầu webhook chat-crm → EAIS / model (bot Zalo) ở 127.0.0.1:18190; từ 28/10 19:50 nhóm \"tám\" (room 1) đi EAIS 18580 bản lai (model dự phòng có nhãn); script bật/tắt, khoá, việc dở"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-28T12:51:41.161Z
---

> **23/11/2026:** thư mục `eais-wt` (script `bin/`, kết quả `out/`, các worktree) đã gom vào `docs/sources/eais-wt-20261123/` (đọc README ở đó) rồi chuyển vào thùng rác. Mọi đường dẫn `eais-wt/...` dưới đây là lịch sử. Cầu và EAIS KO không còn chạy.

Cầu `cmd/chatbridge` chạy ở `127.0.0.1:18190` từ 26/10/2026. Chat-crm gọi `POST /v1/hooks/chat-question`, cầu trả lời qua callback về chat-crm 18081.

- **TỪ 30/10 16:35:** khoá Jina chính 7f28fb70 CẠN SỐ DƯ (403) sau nhúng 33k đoạn + mock ⇒ EMBED/RERANK dùng khoá dự phòng 3b36bab5 (`.env.truoc-doi-khoa-jina`), EAIS pid 2678213. Hạn mức rerank theo phút: hỏi dồn ~27 lượt/phút ⇒ 429 (mỗi câu gọi rerank ở cả dự phòng S4 lẫn S6). Mock 108 câu + audit độc lập: DEMO-CO-DIEU-KIEN (`GÓI/audit-uc-2026-10-30/AUDIT-MOCK-108-3010.md`).
- **TỪ 30/10 16:05:** EAIS pid 2585552 với ĐƯỜNG LAI (embed `jina-embeddings-v5-text-small`/1024 + rerank `jina-reranker-v3`, khoá Jina 7f28fb70, dự phòng `EAIS_JINA_API_KEY_2`; LLM proxy cũ), kho 818 (gồm VN-TQLT bảng chuẩn), 33.514 vector phủ 100 %; bật bằng `TRA_LOI_MODEL=1 TRUY_HOI_LAI=1 W=scratchpad/wt/ko-lai eais-ko.sh start` + `hybrid_retrieval: true` trong pack. Đo 15 câu: TDS 5/5, câu thật từ tài liệu 4/10 (từ khoá: 3/5, 1/10). RSS ~1 GB. chat-crm 18081 vẫn TẮT.
- (cũ) **TỪ 30/10 14:44:** EAIS pid 2317500, kho **808** (rút VN-TQLT dẹt bảng + phụ lục cũ sang `GÓI/eais/kho-rut-tam/`; thêm DINH-CHINH-TG-MFFT-PA), cầu prompt **v3.1** (20.996 ký tự, sạch mã nội bộ). Audit độc lập 14:2x KHONG-DAT → đã sửa phần mình (`GÓI/audit-uc-2026-10-30/AUDIT-TRIEN-KHAI-3010.md`). **chat-crm API 18081 TẮT từ 29/10 23:18** (không phải việc phiên EAIS) ⇒ chị chưa test được. Mọi khoá Google trong .env (4 chạy) = FREE TIER.
- (cũ) **30/10 13:43–13:45:** EAIS 18580 = main `f24c0e9` (W = `scratchpad/wt/ko-lai`), kho **818 tài liệu** (71 cũ + 17 TDS + 46 tài liệu Việt/đồ án 2K + 684 phần sách; từ điển + ghi chú nghề KHÔNG ở kho — vào prompt), pid 2139957. Cầu pid 2144697, `FALLBACK_SYSTEM_PROMPT` = lời dặn cũ + nghề v3 + 5 thẻ + từ điển (22.258 ký tự, nguồn `GÓI/eais/chuan-hoa/role/FALLBACK-PROMPT-v3.txt`). Sao lưu: `.env.truoc-prompt-v3`, `.env.truoc-combo-3010`, `eais-ko.sh.truoc-lai`, `pack.yaml.truoc-lai`, `sao-luu-db/eais_ko-20261030-1216.dump`, `kho-truoc-gop-*.tgz`.
- **Đường lai (D-RAG-09) cho chị: TẮT** — chủ dự án ra lệnh bật nhưng mọi khoá Google trong `.env` EAIS là BẬC MIỄN PHÍ (429 `…PerDay…-FreeTier`; dữ liệu có thể bị Google dùng); khoá dán chat 403 chưa bật thanh toán. Bật = `TRUY_HOI_LAI=1 eais-ko.sh nap` (nhúng trong lúc bot cũ chạy) → thêm `hybrid_retrieval: true` vào pack → stop/start với `TRUY_HOI_LAI=1 TRA_LOI_MODEL=1`. Kho 818 ≈ 33k đoạn: cần khoá TRẢ PHÍ (Google bật thanh toán hoặc Jina — Jina embed thử 200 ngày 30/10). eais_ko đã có 600 vector `gemini-embedding-001/768`.

- **28/10 09:04–19:50 (đã thay):** binary `952041e`, ROOMS=2 — SAI phòng nên nhóm vẫn đi LLM thuần.
  - (cũ) Phòng `conversation_id` 2 đi EAIS ở `127.0.0.1:18580`: tenant `kieu-oanh-son`, DB `eais_ko` (tmpfs — mất khi container restart), model ở S8 vì pack bật `answer_model: true`.
  - Các phòng khác: LLM thuần + persona "Đen".
- **Thiết kế chốt 28/10 (chủ dự án):** chat-crm CHỈ gửi tin ở MỘT nhóm (room 1) đã bật AI + có @tên bot — đúng thiết kế, không sửa chat-crm; ai @ trong nhóm đều được trả lời; nhóm dùng TOÀN BỘ kho của chị (kể cả phiếu công thức mật — chủ dự án chọn dù đã được báo rủi ro); chị (contact 2) chưa ở trong nhóm, sẽ thêm khi ổn định. Cấu hình đích `EAIS_CHATBRIDGE_EAIS_ROOMS=1` — ĐÃ ÁP 19:50 28/10. Trước khi đổi cầu thật: mock đầu–cuối ở `scratchpad/mock-chay/` (không callback về chat-crm).
- **TỪ 29/10 14:42 cầu thật = binary `f83b25a`** (KO-15 @bot + KO-16 lượt kho vào lịch sử + KO-17 đường ảnh, ĐƯỜNG ẢNH TẮT — "phòng đọc ảnh: []"). Bật ảnh: chủ dự án báo chị → .env `EAIS_CHATBRIDGE_IMAGE_ROOMS=1` + `IMAGE_HOSTS` (+ IMAGE_SYSTEM_PROMPT) → SỬA `cau-zalo.sh` để truyền biến IMAGE_* (chưa làm) → chat-crm gửi `attachments` theo khuôn chốt (`notes/eais/z-luannt-chat-crm-prompt-cho-phien-khac.md` mục 5). Sao lưu binary: `eais-wt/bin/chatbridge.truoc-ko1{5,6,7}`.
- **TỪ 29/10 09:56 cầu thật = binary `76d00c8` (KO-15):** bỏ dấu gọi `@bot` (chat-crm từ 28/10 19:55 thay tag bot bằng `@bot`), câu chỉ lời gọi / câu trỏ ảnh ⇒ câu hỏi lại cố định, log `câu_cố_định=`; sao lưu `eais-wt/bin/chatbridge.truoc-ko15`. Lời dặn nghề v2 (`GÓI/eais/LOI-DAN-NGHE-v2.txt`, thắng chấm mù 11–5) CHƯA bật — chờ chủ dự án.
- **TỪ 28/10 19:50 BẬT THẬT bản lai cho nhóm "tám" (room 1):** cầu binary `8f86f8b` (sha c8232c6b), `.env` `EAIS_CHATBRIDGE_EAIS_ROOMS=1` + `EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM=1` + `FALLBACK_LABEL` / `FALLBACK_SYSTEM_PROMPT` (nhãn "chưa tìm thấy"); EAIS 18580 pack `4117738c` (Tg ngắn + chú thích phiếu, KHÔNG từ khoá "phiếu"). Trước đó ROOMS=2 là LỖI của mình (phòng 1-1, chat-crm không bao giờ gửi) — phiên chat-crm đã chỉ ra. Sao lưu: `scratchpad/bat-that-ko9/env.truoc`, `eais-wt/bin/chatbridge.truoc-ko9`, `cau-zalo.sh.truoc-ko9`. Còn: lời dặn vai 174 ký tự gọi mọi người "chị Kiều Oanh"; lời dặn nghề KO-14 v1 bị nhiễm khoá chấm — cần v2 + chấm mù trên holdout.
- **Bản lai KO-9 (28/10, main `8f86f8b`, chưa push):** cờ `EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM=1` ⇒ phòng EAIS hỏi EAIS trước, chỉ khi OUT_OF_SCOPE / INSUFFICIENT + pass + route RAG / REJECT mới hỏi model kèm nhãn. Cổng bí mật dùng CHUNG `normalization.Raw` với S8 (hai lần tự liệt kê ký tự đã lệch S8). Audit 28/10 (`GÓI/cau-that/AUDIT-NHOM-TAM.md`): chưa nên bật — nhãn "không có trong tài liệu" sai khi S4 / S6 trượt (KO-12 `GÓI/eais/CHAN-DOAN-KO12.md`).
- **Bật / tắt cầu:** `opensource/eais-wt/bin/cau-zalo.sh start|stop|status`.
  - Script đọc `EAIS_CHATBRIDGE_EAIS_ROOMS/_URL/_TOKEN` từ `.env` EAIS.
  - Sau khi bật, script kiểm dòng "đang nghe" có đúng danh sách phòng; sai thì tắt (bắt được binary cũ).
  - Log ở `eais-wt/out/cau-zalo.log`, không chứa nội dung.
- **Bật / tắt EAIS:** `TRA_LOI_MODEL=1 W=<cây main> eais-wt/bin/eais-ko.sh start|stop|status`.
  - `status` không kèm `TRA_LOI_MODEL=1` sẽ báo environ "KHÔNG sạch" — đó là chủ ý.
  - Từ 28/10 10:14: EAIS thật chạy main `f0dc22b` + kho 71 tài liệu (có RS3), bật bằng `eais-ko.sh` hiện tại (KO-5U đã soát ĐẠT).
- **EAIS phải bật TRƯỚC cầu.** EAIS chết thì phòng 2 nhận câu bận, KHÔNG rơi về model.
- **Tin 1–1 của chị chỉ tới cầu khi chat-crm làm luật từ gọi bot** ("Đen ơi" / "@Đen"). Hiện chat-crm chỉ gửi tin nhóm có tag.
- **Persona:** `EAIS_CHATBRIDGE_LLM_SYSTEM_PROMPT` trong `.env` EAIS. KHÔNG để tên người thật trong repo.
- **Khoá:** `EAIS_CHATBRIDGE_KEY` trong `.env` EAIS = `CHAT_AI_API_KEY` trong `chat-crm/application/.local/ai.env`.
- **Sao lưu trước khi bật thật:** `scratchpad/bat-that/` (env, cau-zalo.sh, chatbridge cũ); pack: `pack.yaml.truoc-bat-that`.
- **Chất lượng đo mù** (holdout 28 câu, `notes/eais/z-luannt-eais-case-kieu-oanh/holdout/SO-DANG-KY.md`):
  - câu cần trả lời chỉ ~2/21;
  - biết im 6–7/7, bịa 0–1.
  - Gốc trượt chính: truy hồi. Embedding qua proxy đang chờ chủ dự án quyết.

- **KHÔI PHỤC SAU KHỞI ĐỘNG LẠI MÁY (làm 02/11, 25 phút):** `eais-pg` là tmpfs ⇒ mất `eais_ko`. Thứ tự: `docker start eais-pg` → tạo role `eacl_app` + `eais_app` (LOGIN NOSUPERUSER NOBYPASSRLS, y migration 0001/0002) → `createdb eais_ko` → `docker exec -i eais-pg pg_restore -U postgres -d eais_ko < GÓI/sao-luu-db/<dump mới nhất>` → bật `subllm` (`cd opensource/subllm && setsid nohup bin/subllm >>/tmp/subllm.log`) → `TRA_LOI_MODEL=1 TRUY_HOI_LAI=1 W=~/application/opensource/eais-wt/w-ko eais-wt/bin/eais-ko.sh start` (tự nhúng phần thiếu) → `cau-zalo.sh start`. Worktree trong /tmp MẤT khi khởi động lại ⇒ dùng `eais-wt/w-ko`. Dump đủ vector (33.514 Jina + 600 Gemini cũ): `eais_ko-20261102-0909.dump`. chat-crm KHÔNG thuộc phiên EAIS.

- **TỪ 02/11 10:20: `eais-pg` LƯU BỀN** — override NGOÀI repo `opensource/eais-wt/pg-ben.override.yml` (bỏ tmpfs, volume `eais_eais-pg-data`, `restart: unless-stopped`); đã phá thử `docker restart` không mất. Chạy `docker compose -f deploy/docker-compose.yml up` THIẾU override là compose dựng lại về tmpfs (volume vẫn còn, chạy lại kèm override là gắn lại). **Bật lại sau khởi động: một lệnh `opensource/eais-wt/bin/bat-lai.sh`** (PG → subllm → EAIS → cầu, env -i, dừng nếu DB trống; đã thử tắt cả 3 rồi bật). **12/11: bước proxy trong bat-lai.sh đã sửa sang planport** (`opensource/planport/bin/planport`, log `/tmp/planport.log`, umask 077); bản cũ trỏ thư mục subllm đã xoá → rc=1, không bật EAIS/cầu. Prompt dự phòng v3.2 + nhãn "chưa tra được…"; tiêu đề kho ghi chủ (đồ án của chị / đồ án tham khảo / đính chính của EAIS).

- **Hạn mức LLM là trần CỨNG của mọi buổi đo (02/11):** proxy subllm đi qua 2 tài khoản Codex Plus, mỗi tài khoản có cửa sổ 5 giờ. Một buổi sáng holdout + audit + 3 lượt mock đã đốt hết lúc 10:37 (mở lại 13:54 / 15:33; xem `curl 127.0.0.1:18080/status`). Khi 429, EAIS trích nguyên văn (câu phải im có thể thành RESOLVED) và cầu tắt dự phòng ⇒ mọi số đo trong lúc đó là "SUY GIẢM", không so được. Kiểm `/status` TRƯỚC khi chạy holdout hay mock. Chốt `eais-ko.sh` `chot_nhung_ca_kho` dừng khi không gian vector đang dùng có 0 vector (`NHUNG_LAI_CA_KHO=1` mới cho nhúng lại cả kho).

- **TỪ 02/11 11:44 (đọc TRƯỚC khi bật / sửa):** subllm TỐI GIẢN (client BẮT BUỘC gửi `provider` + `model`, lỗi thì báo, không failover; 3 kiểu claude/codex/gemini) — nhánh local `them-openai-compat` CHƯA commit. EAIS + cầu build từ worktree `eais-wt/w-prov` (main f24c0e9 + thay đổi `GATEWAY_PROVIDER` CHƯA commit); `bat-lai.sh` W = `w-prov`; `.env` EAIS: `EAIS_MODEL=gemini-3.6-flash`, `EAIS_MODEL_GATEWAY_PROVIDER=gemini_a` (launcher đòi biến này). Gemini bậc miễn phí: trần THEO PHÚT, và S8 có `answerBudget` 10 s ⇒ câu chậm rơi về trích nguyên văn. Codex mở 13:54 (hienntt) / 15:33 (Luân). Phạm vi chủ dự án chốt: chỉ EAIS + chat-crm + subllm (bỏ qua worklogapp).

**Why:** phiên sau cần biết cầu và EAIS đang chạy thật cho khách, tắt và bật ở đâu, thứ tự bật thế nào, để không bật trùng hay làm mất phòng của chị.

**How to apply:**
- Trước khi đụng cổng 18190 / 18580 hay `ai.env`: chạy cả hai `status`.
- Thay binary cầu: build từ main, thử trên cổng phụ trước, rồi `stop` → thay → `start`, và kiểm dòng "đang nghe".
- Khởi động lại container PG: phải `eais-ko.sh start` lại để nạp kho.

Liên quan [[eais-rag-gia-tri-2610]], [[zalo-uid-per-viewer-global-id]].

**02/11 16:12 — cầu đọc TỆP + ẢNH (bot thật):** cầu tra DB chat-crm bằng vai `eais_doc_chat` (chỉ SELECT `messages` + `conversation_participants`, tạo trong container có sẵn chat-crm-lite-pg) theo message_id: tin được trích + tệp/ảnh/tin chữ của người hỏi ≤5 phút. Biến `.env` EAIS: `EAIS_CHATBRIDGE_{CHAT_DB_URL,FILE_ROOMS=1,FILE_HOSTS,IMAGE_ROOMS=1,IMAGE_HOSTS}`; `cau-zalo.sh` đã truyền. Triển khai/hoàn tác: `eais-wt/bin/bat-doc-tep.sh [hoan-tac]` (sao lưu `.env.truoc-tep-0211`, `bin/chatbridge.truoc-tep-0211`). Mã ở w-prov `cmd/chatbridge/{ngu_canh,tep}.go` CHƯA commit. Bẫy: URL tệp Zalo chuyển hướng 2 bước sang host khác (phải nằm trong FILE_HOSTS); docx của khách thường là ẢNH dán (công thức/TDS) — chỉ rút chữ thì model nói "không có công thức".
