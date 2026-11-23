---
name: eacl-hoc-hieu-mindset-quanit
description: "User học hiểu EACL (opensource/enterprise-ai-control-layer) + mindset QuânIT, vai đồng hành không code; roadmap hợp nhất nằm trong repo ở docs/ROADMAP.md (đã push fe2cb3f); docs/study/ KHÔNG được push"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-26T08:28:43.985Z
---

Từ 21/10/2026: user nhờ đọc + phân tích sâu `opensource/enterprise-ai-control-layer` (EACL, tên cũ đổi ngày 21/10) cùng mindset QuânIT, để hiểu cái khó thật khi tích hợp AI vào hệ doanh nghiệp. Vai: đồng hành học + audit, KHÔNG sửa code repo. Team agent (server khác) code và push thẳng main.

Nguồn:
- Transcript gốc QuânIT: `/home/luannt/application/quanit-docs/nguon/z0luannt-trans-quanit.md` (phụ đề tự động, một dòng, 32.394 ký tự).
- Ghi chú `opensource/answer/z-luannt-learn-ai-with-quan-ai.v0/v1.md` (bản ở gốc đã xoá 26/10 vì trùng): chỉ v1 dòng 4 là lời QuânIT; còn lại là ChatGPT + slide "satellite systems" + khoá Production RAG.
- Video 2 của QuânIT (rủi ro Enterprise AI: MCP đổi, provider ngừng model, vendor rút): KHÔNG có transcript trên máy; chỉ có bài phân tích giọng ChatGPT `~/application/quanit-docs/nguon/z-luannt-it-quanit-26012026.md` (một bài 413 dòng dán 4 lần) ⇒ mọi "tác giả nói" của video 2 chưa kiểm được. Study Guide video 1 + blueprint EACL V1/V3 nằm ở `~/Downloads/` (V3 có 10 khối "Source: Quân IT mindset" giống hệt nhau, văn mẫu).
- **Bộ ôn của user (26/10):** `~/application/quanit-docs/01-mindset-quanit.md` (nhãn 🎙 nguyên văn video A / 📝 video B-C qua tóm tắt / 💡 suy diễn; 49 mảnh 🎙 đã kiểm bằng script) , `04-mindset-blueprint-video-b-c.md` (bảy bất biến, trạng thái dữ liệu/hành động, 4 trường quyết định; ⛔ nền tảng / classifier model / P0–P7), `02-mindset-vao-eais.md` (ý → chỗ trong EAIS → test [ĐO 26/10] → hổng) và `03-jev-va-mindset-quanit.md` ("Jeff" = Jev: đầu ra đóng nhưng KHÔNG tất định; EAIS NO_JEV_NOW ở S4). Để NGOÀI repo EAIS (repo công khai). Bẫy đã gặp khi viết: app `cmd/eais` KHÔNG gọi model trả tiền (S8 = `models.Extractive`, nhúng/xếp lại bị cấm) — đường lai RAG-6 chỉ ở module/bộ đo; NRM-V có 49 ca, 4k là 001–010.
- Đo 26/10: 9 "lời gốc" của cổng QuânIT (ROADMAP-DAY-DU §4.1) đều `grep -F` ra trong transcript, TRỪ câu 9 ("intelligently" thật ra nói về biết giá train để nói chuyện với khách ⇒ suy diễn). `~/application/notes/eais/z-luannt-debug-v3-11.md` dòng 1567–2691 = bản chép dòng 1–1125 (bản TRƯỚC khi sửa nguồn).
- Roadmap: `docs/ROADMAP.md` trong repo, user cho commit + push ngày 21/10 (commit `fe2cb3f`, identity `luannt <luannt.it2002@gmail.com>` cho khớp lịch sử team, push qua alias SSH `github.com-luannt2002`). Bản cũ ngoài repo đã chuyển vào scratchpad/archive.
- `quanit-docs/nguon/EAIS_MASTER_AGENT_PROMPT_DEEP_SPEC.md` (26/10): prompt giao việc (ChatGPT) đòi sinh 20–24 tệp `docs/eais-deep-spec/`, 22 luồng, 9 case, 14 ADR — đánh giá 26/10: KHÔNG chạy nguyên xi (lặp ROADMAP-DAY-DU/ADR, định vị "nền tảng" trái ADR-0013); chỉ lấy checklist §6.3 "đủ sâu", §X cổng chất lượng, bảng test 20 dòng của blueprint §16 làm tiêu chí nghiệm thu. Phân tích blueprint B/C của phiên khác: `quanit-docs/04-mindset-blueprint-video-b-c.md`.
- `docs/study/`: user cho "commit hết" → push ở `a34ab81` sau khi sửa 5 dòng tên cũ (cổng danh tính xanh). Đường dẫn `internal/...` của hệ cũ giữ vì cùng loại đã công khai ở docs/02 (D-V3-07).
- Tách vai từ 21/10 (`acd09c8`): BUILD (team, server) theo brief đứng `docs/PROMPT-BUILD-EACL.md` — làm tới đâu commit + push tới đó, cập nhật `docs/bao-cao/TIEN-DO-BUILD.md`; phiên này = ĐIỀU PHỐI + DEBUG cùng user, không sửa code, lỗi gửi qua `docs/debug-handoff/` (handoff 01 = trích dẫn thiếu "các số khác"). Chương trình thăm dò in bản ghi quyết định ở scratchpad/debug1 (module riêng, replace → repo, toolchain go1.26.4).
- Vòng đồng bộ với team agent (21/10): prompt `docs/PROMPT-AUDIT-ROADMAP.md` (`e62edeb`) — K1–K15 cần xác nhận/bác, Q1–Q13; team phải commit phản hồi ở `docs/bao-cao/2026-10-21-phan-hoi-roadmap.md` và đưa câu loại 2/3 vào CHO (để trống cột Trả lời). Lần sau: pull, đọc tệp phản hồi + diff ROADMAP (Phụ lục F, dòng "Phản hồi team").

- 21/10 tối ĐỔI HƯỚNG (push `65467eb`): D-RM-01 roadmap hiện hành = `docs/ROADMAP-DAY-DU.md` (phạm vi rộng nhất của roadmap gốc 20/10, Phase 0–10, hai chế độ sở hữu A tích hợp / B tự lo, cổng QuânIT 9 câu, luồng L0–L10); `docs/ROADMAP.md` chỉ còn tra cứu. D-RM-02: đổi tên lại toàn bộ code/luồng/md về tên gốc 20/10, GIỮ link git (repo, remote, module Go). BUILD làm việc đổi tên (brief §4 mục 1). Câu mở: D-RM-03 (người nghiệp vụ thật), D-RM-04 (mở Giai đoạn II trước khi đóng G7). Tài liệu mới không được ghi tên cũ cho tới khi BUILD đảo cổng danh tính.
- 22/10 (push `018a029`): BUILD đã đổi tên xong (brief nay là `docs/PROMPT-BUILD-EAIS.md`, cổng danh tính chặn chữ "eacl" — tài liệu mới KHÔNG được ghi chữ đó; tệp untracked `docs/DEBUG-LO-TRINH.md` làm cổng đỏ ở máy local). Chủ dự án chốt D-AI-00 (build ra app chạy được + vết từng bước + không chi tiền model trước CỔNG TRƯỚC AI) và D-MVP-00 (MVP trước = M1–M5 ở ROADMAP-DAY-DU §5b; M4 cần D-RM-04 = A). Kế hoạch workflow tự chạy 7 làn ở brief §9. Còn mở: D-OP-14, D-OP-15, D-RM-03/04/05, D-AI-01, W-G7.
- 22/10 chiều (push `ecdcc99`): `docs/ROADMAP-RAG.md` là tệp RAG TỰ ĐỦ cho BUILD, đã ẩn danh 3 repo ngoài (ragbot = "D", không ghi tên công ty). D-RAG-00: chỉ là tài liệu tham khảo; không mở mã RAG trước khi MVP ra. Team ở `a56e608`: 0/5 khối MVP qua cổng; S4 đã đóng băng ở `a665298`; H4 chưa chạy (chờ soát khoá vòng 4); làn 0 (`cmd/`) còn ở nhánh riêng trên máy team, chưa lên `main`. Trong runtime, model chỉ được gọi ở 1 chỗ: `core/pipeline/ask.go` S8, cho route RAG / HYBRID.
- 22/10 tối: user đổi vai, cho phiên này **viết code RAG trong EAIS** trên nhánh `rag/0-viec`; team BUILD chỉ làm MVP ("lệnh ca MVP ALL-IN": team không sửa intelligence/rag/, tenants/construction/knowledge/, docs/viec/2-tra-quy-trinh/, evals/rag/). H4 đã chạy (104/119, `fe48bda`), nên nhánh RAG gộp được sau khi soát. Đơn vị 1 (Document có version / status / hiệu lực / scope, VersionNotice, frontmatter) + đơn vị 2 (evals/rag chạy 5 ca thật, 2 ca đỏ biết trước: 004 cần phương án b, 005 cần cắt bảng lặp header) CHƯA commit, chờ user cho phép. Câu (a/b/c) về số lấy từ văn bản: khuyên (b), user chưa chốt.
- 21/10 tối, user chốt cách học: học = để hiểu dự án; CHỈ debug khi một tính năng đã "ra" (qua cổng của bước đó). Đã bỏ đường học V0–V9 khỏi roadmap gộp; không đề xuất lại vòng học trên phần chưa xong. `docs/DEBUG-LO-TRINH.md` (untracked) chờ user quyết giữ/xoá.

**Why:** "Mindset QuânIT" trong repo đã đi qua ChatGPT: khẩu hiệu "deterministic shell quanh probabilistic core" là lời ChatGPT. Bài học 21/10: khuyến nghị "chạy W-G7 trên H3, ghim mã" của phiên này trái ADR-0006 §10 (tập đã chạy và công bố thành hồi quy; ghim mã không chặn được bộ chấm và baseline dựng sau khi công bố khớp H3). Chỉ lộ ra nhờ phản biện độc lập.

**How to apply:**
- Repo có cổng danh tính: mọi tệp mới không được chứa tên cũ (regex trong `danh_tinh_test.go`).
- Tách [ĐO]/[ĐO-agent]/[CODE]/[REPO]/[SUY]. "QuânIT nói X" phải trích nguyên văn (grep -F transcript).
- Không đọc bộ giữ lại CHƯA chạy; H3 đã chạy và công bố nên đọc được.
- Quyết định của chủ dự án chỉ ghi trong `docs/CHO-QUYET-DINH.md`; roadmap chỉ ghi ĐỀ XUẤT.
- Khi HEAD đổi: pull ff-only, dời tham chiếu `tệp:dòng` bằng script so khối code cũ/mới, chạy lại Phụ lục C.

Liên quan [[khong-tu-mo-rong-pham-vi]], [[khong-commit-khi-chua-cho-phep]], [[github-luannt2002-vs-luannt-2002]], [[may-luannt-pc-tran-ram-agent]].
