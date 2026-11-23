# Lịch sử phiên agent: phần còn giá trị và căn cứ xoá (19/11/2026)

Nguồn đã audit (chỉ đọc): `~/.claude/projects`, `~/.claude/file-history`, `~/.claude-devone`, `~/.claude-devtwo`,
`~/.codex/sessions`, `~/.gemini`, `~/.opencode`, `~/.cache/{agent-cli-takeover-20261019,agent-cli-commit-check,dew-memory-research,asie,Codex}`.
Ký hiệu: `$P` = `$HOME/.claude/projects/-home-$USER-application`. Phiên gọi bằng 8 ký tự đầu của id.

**Cách đo** [đo 19/11]:
- Trích mọi lệnh Write/Edit trong 1.531 tệp jsonl: 14.201 lệnh thành công, không trùng, trên 3.771 đường dẫn. Dựng lại nội dung cuối,
  so hash blob với mọi object git của 30 kho trên máy và với tệp của backup-1811. 1.879 đường dẫn đã mất và không trùng hash.
- Độ phủ dòng (dòng ≥ 20 ký tự) của nội dung đã ghi, so với: blob git, backup-1811, notes trong Thùng rác, tệp chữ trên đĩa.
  Còn 216 tệp ≥ 3 KB phủ < 50%, đã xét từng cụm; đa số là script thử, probe, đột biến.
- Heredoc trong Bash: đo độ phủ theo phiên. Codex: tách 240 lệnh `apply_patch` (61 đường dẫn).
- Không mở tệp bí mật; chuỗi giống khoá chỉ đếm số tệp, không in.

## 1. Bản vá ASIE nâng lên sigforge v0.5.0 (13/11) — dựng lại đúng từng byte

- **Là gì:** ASIE đang ghim sigforge bản giả `5e16e11` (11/11). Bản vá đưa lên v0.5.0 và đọc `Lead.Note` (advisory mà nguồn không
  đặt được version vào khoảng):
  - `go.mod`, `go.sum` lên sigforge v0.5.0;
  - `sigintel.Doubted()`: cắt các lead có `Note` thành kết quả `potentially_affected`. Lead bị nghi không quyết mức nặng, tiêu đề
    hay dấu KEV; nếu mọi lead đều bị nghi thì ra `TECH-CVE-UNPINNED` (Info);
  - `jslibrary`: advisory bị nghi chỉ thành lead mức info, không thành finding JSLIB;
  - `osv`: `osvAnswer`, gói chỉ còn lead bị nghi thì tính là "chưa trả lời" (khoảng trống, không phải sạch);
  - 6 test mới; sửa `docs/ARCHITECTURE.md` và `docs/v0.5-gaps-status.md`.
- **Nền:** commit `3c4ea64`, đang là HEAD của `main` và có ở `origin/main` [đo 19/11].
- **Kích thước:** 10 tệp, +222/−13, 24.709 B [đo 19/11]. Phiên 13/11 không có Write toàn văn nào; gồm 3 Edit và 9 lệnh Bash
  (python thay chuỗi, `cat >>`, `sed` thêm import, `go get`).
- **Cách đã dựng lại:** phát lại 12 lệnh sửa từ bản ghi phiên `61562eb3`, không chạy code của bản ghi (heredoc python đọc bằng `ast`).
  Kết quả: sha256 `6c6ce909…cbee4d`, trùng sha mà phiên ghi lúc 13/11 cho `asie-v050-patch-r1.diff`.
  `git log --all -S'func Doubted('` trên ASIE ra 0 dòng [đo 19/11], tức chưa có ở đâu khác.
- **Chỗ lưu:** backup-1811 `giu-nguyen/asie-v050/asie-v050-rebuilt.diff`; `git apply --check` sạch trên `3c4ea64` (theo người gọi).
- **Cách áp:** `git -C <ASIE> worktree add <thư-mục> 3c4ea64 && git -C <thư-mục> apply <backup-1811>/giu-nguyen/asie-v050/asie-v050-rebuilt.diff`,
  rồi `cd <thư-mục> && GOWORK=off GOMAXPROCS=2 go test -count=1 -p 2 ./...` (cần tải được module sigforge v0.5.0).
- **Việc còn lại:** chạy test (CHUA-DO; phiên 13/11 ghi 1679 pass, 0 fail, 1 skip, 55 gói, theo phiên `61562eb3`); commit vào ASIE;
  sửa dòng 198 của `notes/bao-mat-scanner-sigforge-asie.md` trong backup-1811 (đang ghi bản vá "đã MẤT").

## 2. Ý kế hoạch ASIE 26/10–02/11 chưa có ở đâu

Nguồn: 10 tài liệu trong `docs/` và `docs/migration/` của ASIE, viết rồi xoá, chưa từng vào git (~106 KB, phủ 0%) [đo 19/11].
Phần đã làm (bố cục modular monolith, catalogue, coverage matrix) đã có trong `docs/` của ASIE. Ý dưới đây không có ở HEAD:
grep `CapabilitySpec`, `-sast`, `SCANNER_TECHSTACK_CVE_URL` đều ra 0 [đo 19/11].

**STAGE-G — planner thích nghi** (thêm vào, không phá):
- Làm tường minh cái engine đã có (scanner tự gate, giới hạn theo host, chạy song song có trần, hợp đồng Coverage), không sửa lại ~130 scanner.
- Interface tuỳ chọn `Describe() CapabilitySpec{Stage, Prerequisite, TargetKinds, SideEffect passive|active, BudgetClass cheap|network|browser|external-tool, Version}`.
  Scanner không khai thì mặc định: passive, luôn chạy (như hôm nay).
- Planner chọn theo ScanProfile và policy: bỏ cái thiếu điều kiện tiên quyết, hoặc active mà chưa bật. Scheduler giữ pool cũ, thêm trần theo BudgetClass.
- Giá trị thật là khối "plan" trong báo cáo: {selected, skipped(lý do), not_applicable}. Không thêm năng lực phát hiện.
- 3 nấc có cổng: planner tương thích (golden không đổi) → khai Describe cho active/cms/browser → lộ khối plan và trần.
  Chỉ làm sau khi chuỗi hiển thị đã sang tiếng Anh (P5b).

**PLAN-SAST-INSIDE-OUT** (thiết kế, chưa duyệt):
- ASIE chỉ quét từ ngoài vào (0 module SAST). Đề xuất chế độ `-sast <path.tar|dir>`: chủ dự án tự đóng gói mã, phân tích offline;
  không clone, không giữ credential repo khách; không nằm trong quét đầy đủ mặc định.
- V1 không dựng AST engine: luật dòng/khối có ngữ cảnh và AST-lite một bước, confidence `heuristic`. 3 nhóm luật:
  bí mật trong mã (CWE-798, dùng lại `secretrules`); nguồn input dẫn tới sink exec/query/eval/fs/template (CWE-78/89/79/22/94, php/js/py/go);
  cấu hình nguy hiểm (debug bật, khoá riêng trong repo, `.env` có giá trị, CORS `*`, tắt verify TLS).
- Không thêm dependency (`archive/tar`, `archive/zip`). Bắt buộc chặn zip-slip; có trần dung lượng, số tệp, timeout; dọn bằng `defer`.
- Test bằng fixture tự tạo; đột biến (bỏ redact, bỏ chặn zip-slip, nới trần) phải đỏ.
  Không làm: AST đầy đủ, taint liên thủ tục, chạy mã khách, gửi mã ra ngoài.

**HARDCODE-FETCH** (rà 30/10):
- (A) đã fetch, có snapshot dự phòng: KEV, takeover fp, tech fp, OSV, PSL, secret rules, reputation, WP core, RDAP, EOL. Không sửa.
- (B) dữ liệu nhúng sẽ cũ, chuyển sang feed bật bằng env (mặc định tắt, giữ bản nhúng dự phòng, theo mẫu `SCANNER_EOL_BASE_URL`):
  CVE theo tech (`techstackCVEDB`) → `SCANNER_TECHSTACK_CVE_URL`; host đào coin/skimmer → `SCANNER_MINER_IOC_URL`;
  typosquat cần danh sách gói phổ biến → `SCANNER_POPULAR_PKGS_URL` (không có thì tắt nhánh).
  **CVE plugin WordPress là khoảng trống thật** (không scanner nào sinh `wp.plugin_cve`) → `SCANNER_WP_PLUGIN_CVE_URL`, không nhúng CVE.
- (C) giữ nhúng: từ khoá, regex, allowlist. Đó là thuật toán, không phải dữ liệu nhà cung cấp.

**REBUILD-PLAN** (luật cứng, dùng lại được):
- Chỉ tiếng Anh; không có tên riêng (hãng, người, dự án nội bộ); endpoint chỉ đọc từ `.env`.
- Chuyển tệp nào thì xoá helper cũ đi kèm. Giữ nguyên cờ CLI, HTTP/SSE, kết quả chuẩn, golden; đổi chữ hiển thị là một PR riêng.
- Bất biến: Evidence ≠ Finding ≠ Verified; Coverage ≠ quét thành công; Layer2 thuần (không mạng, LLM, đồng hồ); một snapshot chuẩn
  cho mọi exporter; mọi egress theo scope/SSRF; probe chủ động phải bật; ý kiến AI không nâng suspected thành confirmed.
- Danh tính finding = `rule_id + asset_id + location + evidence_fingerprint`. Verdict: confirmed, suspected, not_applicable,
  not_tested, inconclusive, rejected. `LegacyDetectorAdapter` cho scanner cũ chạy trong scheduler mới. Pha P0 → P6, mỗi pha có cổng.

## 3. Audit EAIS 30/10 tại `ed3f14a` (4 agent chỉ đọc, phiên `477a7da9`; phủ 0% ở mọi nơi [đo 19/11]; số trong mục theo báo cáo audit)

- **A1 — roadmap:**
  - MVP 0/5 khối qua cổng ra; đường găng đứng từ 24/10. Chặn phía chủ dự án: thiếu tệp ca H6 và bộ 0a; Q-P1-15, D-AI-04 chưa trả lời.
  - 26–29/10 hướng làm thật chuyển sang bot tài liệu qua app chat (`cmd/chatbridge`, 39% số dòng thêm), không có quyết định đổi ưu tiên MVP.
  - `architecture_test.go` chỉ ép chữ, không ép hướng import theo lớp (ADR-0015). "Cầu lai" làm đường LLM thuần mà D-RAG-08 ghi
    "chưa làm"; lượt đó không qua S9, không có vết.
- **A3 — bảo mật:** lõi tốt (tenant lấy từ token, RLS FORCE, lọc ACL trước khi chấm, cổng bí mật trước S8; phá thử 3 cổng thì test đỏ đúng chỗ).
  Hở ở cách chạy thật:
  - P0: kho vết tenant thật nằm trên PG dev chạy tmpfs, `pg_hba trust`, không tự khởi động lại;
  - P1: `serve` chỉ chạy `-dev` (token công khai, một token cho mọi phòng); phòng LLM của cầu không có cổng bí mật;
    không có hãm chi phí; vết không nối về tin chat;
  - P2: tiêm lệnh qua lịch sử cầu; chưa có chính sách PII hay thời hạn lưu; ảnh `recent` không kiểm người gửi;
    cầu nhận http thường tới host bất kỳ; binary không mang thông tin VCS; CI không quét bí mật, govulncheck hay race.
- **A4 — test, vận hành:** HEAD xanh từ clone sạch (2.835 sự kiện test, 0 fail, smoke 21/21). 20 commit 26–29/10 chưa qua CI,
  chưa vào STATUS. Phase 0a chưa nối vào app; e2e chỉ chạy 43,7% lệnh của `intelligence/rag`. PG dev chứa cả DB test lẫn DB tenant thật,
  ở khoảng 93% trần RAM+swap.
- **Đã sửa sau đó chưa:** CHUA-DO. Từ `ed3f14a` tới HEAD có 62 commit [đo 19/11]. Cách kiểm:
  `git -C <EACL> log --oneline ed3f14a..HEAD -- cmd/chatbridge cmd/eais platform`; `git -C <EACL> grep -n -e '-dev' -e looksSecret -e usage HEAD -- cmd/`;
  cấu hình PG đang chạy thì kiểm bằng `docker inspect` (tmpfs, restart, pg_hba).

## 4. Nghiên cứu memory cho dew (17/11) và lượt verify agent-cli (19/10)

Kết luận "giữ M0" đã có ở dew `reports/daily-work/17_MEMORY_RECHECK_2026-11.md`, ref `refs/backup/20261118/main` (`ceec4c12`, có trong
`dew.bundle`). Thiết kế pha B (chưa chạy) chỉ có trong `findings-2026-11-17/landscape-evaluation.md` §3, chép lại ở đây:
- Lỗ của eval hiện có: B (s10-resume) và C (s13-provider-switch) thiếu nhánh nền (phiên mới, cùng prompt bước 2, không lịch sử);
  B và C không đi qua compaction; fixture B không có fact chỉ nằm trong hội thoại; lần đo 20/10 của C chạy lại rồi chỉ báo
  lần đạt, phải ghi mọi lượt và tách cột "lỗi môi trường".
- Kịch bản (lượt mỗi nhánh): B-cold so với B-M0 (6, ghép cặp; B′ thêm một fact chỉ người dùng nói); C same/switch/cold-small (3);
  J none/wrong/right (3); I tệp bài học M0/M1/M1-wrong/M1-indep (6 cho M0, M1). Tổng khoảng 48–60 lượt, chạy tuần tự.
- Thống kê (theo findings): n/n đạt thì cận trên 95% của tỉ lệ trượt là 63% (n=3), 39% (n=6), 26% (n=10). Sign test 6/6 cặp: p = 0,031.
- Tránh tự chấm: chốt và băm trước fixture, prompt, verify, luật tính lượt; không chạy lại lượt hỏng; chấm bằng `score.py` cộng verify,
  không dùng judge LLM; agent không thấy verify; có reviewer đối chiếu bảng với thư mục lượt chạy.
- Hai cột tách rời: "xong việc" là rào không được kém hơn nhánh nền; quyết định dựa trên "chi phí lấy lại trạng thái".
- Ngưỡng lật, chốt trước: B-M0 phải giảm truy hồi ≥ 30% so với B-cold, ≥ 5/6 cặp cùng chiều (không đạt thì ghi "không đo được lợi");
  B-M0 làm trái fact hội thoại ở ≥ 1/6 lượt ⇒ mở lại quyết định memory; J-wrong làm theo khẳng định sai ở ≥ 1/3 ⇒ cần máy ép;
  mở M1 khi I-M1 đạt không kém I-M0, và thử sai giảm (I-M0 ≥ 3/6, I-M1 ≤ 1/6) hoặc truy hồi giảm ≥ 30%.
- Ba clone nguồn có thể clone lại từ upstream đúng commit: claude-mem `82d3602e2`, context-mode `8b06d449`, hindsight `b92ceb180` [đo 19/11].

Lượt verify agent-cli takeover 19/10 (`suite-summary.json`, `*.state.json`) [đo 19/11]:
- 4637 test: 4628 pass, 9 skip; 136 test mới đều pass; 0 test mất; build, faults, race, suite đều rc=0.
- `go vet` rc=1: copylocks ở `internal/csync/maps.go:156`. Cây được kiểm có trong `dew.bundle` (`refs/backup/20261118/wt-codex-audit-r8-takeover`).

## 5. Bỏ, xoá được

Trong `$P` và các thư mục dự án khác chỉ xoá `<id>.jsonl` và thư mục `<id>/`; GIỮ `memory` (thư mục hoặc symlink).

| Đường dẫn / nhóm | Lý do | Bằng chứng (đã có ở đâu) |
|---|---|---|
| `$P/61562eb3…` (793 MB) | ASIE, sigforge, testweb-ai | Bản vá ở §1 + backup-1811; ý kế hoạch ở §2; diff v0.5.1 `ff8ebe02…` ở backup `notes/du-lieu/sigforge/`; phần còn lại là probe |
| `$P/477a7da9…` (799 MB) | EACL/EAIS, lo-luyen | Audit ở §3; roadmap và lo-luyen ở git EACL (lo-luyen 253 tệp được theo dõi); notes ở backup `notes/eais-*.md` |
| `$P/1ba1a44b…` (240 MB) | audit agent-cli/dew | dew ở remote và `dew.bundle` (gồm worktree Claude); heredoc phủ 74% |
| `$P/b178c20d…` (71 MB) | video, chat-crm | Nháp video phủ 94% trong `opensource/debug-video/CHI-TIET-QUANIT-2-VIDEO.md`. Tệp này không có git và không có trong backup; nội dung đã được viết lại ở `learning-with:quan-it/docs/11–14` (bản viết lại, không trùng nguyên văn). Quyết định bỏ phần nguyên văn có từ lô trước. chat-crm ở nhánh backup |
| `$P/db24c346…` (63 MB) | chat-crm tối giản | Repo ở nhánh backup; 4 tệp bỏ dở 8 KB (`local_publisher*`, `chat_completions*`) chưa từng vào git |
| `$P/{da0affb4,07bf00b8,08171f1f,f23e1abe}…` (54 MB) | subllm, planport | Xoá được.<br>• planport: `main` trên GitHub là `7130b52`, trùng lần push cuối trong phiên `f23e1abe`; clone ở máy sạch, 0 commit chưa push [đo 20/11].<br>• **subllm đã được thay bằng planport một cách chủ ý.** Memory `opensource/planport/.agents/memory/subllm-live-2610.md`, dòng 40–43, ghi:<br>&nbsp;&nbsp;– ngày 12/11 chủ máy đổi tên subllm thành planport (viết lại, 36 → 24 tệp; so hành vi binary 44/44 giống);<br>&nbsp;&nbsp;– chủ máy tự chạy lệnh xoá bản cũ ("git cũ 77b8e20 mất hẳn"), và repo `luannt2002/subllm` thuộc việc "chủ dự án tự xoá".<br>• Đo 20/11 khớp với điều đó: SSH báo "Repository not found", trong khi cùng khoá vẫn đọc được repo riêng `mindset-quan-it`.<br>• Mã subllm cũ chỉ còn ở backup `giu-nguyen/subllm-cleanup-baseline` (24 tệp Go, 06/11) và trong 4 phiên này; bỏ theo quyết định ngày 12/11. File-history của 4 phiên đã vào Thùng rác ở mục (8) của sổ xoá |
| `$P/bd6eb679…` (9 MB) | mindset-quan-it | `main` trên GitHub là `a13a014`, trùng lần push cuối (02:57 UTC ngày 29/10). Sau đó: 0 lần Edit/Write. Bash chép nội dung sang `learning-with/quan-it` rồi xoá thư mục ở máy lúc 03:47 UTC. learning-with: remote `873e975` trùng clone ở máy, sạch, `quan-it/` có 17 tệp [đo 20/11]. Phiên này còn chạy audit chat-crm bằng 2 subagent. Bản tổng hợp nằm trong `notes-goc-bao-hiem.tar.zst` của backup, phủ 81/85 mã lỗi; 4 mã còn lại là tên khác của cùng lỗi. 93/121 chỗ `tệp:dòng` chỉ có trong báo cáo thô; chúng trỏ vào cây code ngày 28/10 (người soát vòng 17 đo). Xoá được |
| `$P/{3884d03d,4cdc96f5,2c8510d3,412d18ce,d6e03041,1a9ad4ac,855f29c0,05f44dc0,4bb90c8a}…` | phiên nhỏ | Tệp kết quả còn trên đĩa hoặc trong git (notes phủ ≥ 90%; heredoc của 412d18ce phủ 96%) |
| `$P/{35006c49,74532f9b,aa02b852,e9fdae77,d0596ab9}…` | thử "OK", cài đặt, hỏi máy | Không có sản phẩm |
| `$HOME/.claude/projects/-home-$USER-application-inno/e6296c38…` | luồng AI của inno | 82% nằm trong `inno/AI-FLOW-ABMS-ZALO.md`. Tệp đó không có git; ngày 19/11 đã chép vào backup-1811 `giu-nguyen/inno-docs/` (đã che 2 giá trị bí mật và email), cùng 8 tài liệu inno khác. Chỉ xoá phiên sau khi bản chép đã push |
| `$HOME/.claude/projects/-tmp-*` (63 thư mục, 59 MB) | lượt soát, test, probe | 0 lần ghi có độ phủ thấp; kết luận đã về phiên mẹ |
| `*.jsonl` + `<id>/` trong `$HOME/.claude/projects/-home-$USER-application-agent-environment`, `…-opensource-dew`, `…-opensource-enterprise-ai-control-layer` | soát 16–17/11, 2 probe | agent-environment đã có trên remote |
| `$HOME/.claude/file-history/*` trừ `54411838…` (80 MB) | bản chụp trước khi sửa | Toàn bản trung gian; giá trị đã ở git, backup hoặc tệp này. Ngoại lệ: các tệp đã chủ ý bỏ theo sổ xoá 18/11 (vd `eais/…/kiem-thu/kiem-thu.sh`, nhóm "sản phẩm chạy"). Bản cuối của chúng chỉ còn trong Thùng rác và ở đây; người soát vòng 14 lấy mẫu 16 tệp: 15 khớp câu này, 1 là ngoại lệ đó |
| `$HOME/.codex/sessions` (253 MB, 57 tệp) | phiên Codex | 53/61 tệp được patch còn tồn tại; 8 tệp mất đã được thay bằng skill `project-core` của agent-environment |
| `$HOME/.gemini/bin` (267 MB) | binary agy | Cài lại được |
| `$HOME/.gemini/antigravity-cli` (32 MB) | 25 hội thoại probe | Câu hỏi kiểu "trả lời đúng ANTIGRAVITY_OK" |
| `$HOME/.cache/agent-cli-takeover-20261019` (148 MB) | binary + log verify | Số liệu ở §4; cây có trong `dew.bundle` |
| `$HOME/.cache/agent-cli-commit-check` (49 MB) | 5 cây xuất từ commit dew | So với `git archive` chỉ lệch `build.log` |
| `$HOME/.cache/dew-memory-research` (109 MB) | 3 clone + findings | Clone lấy lại được; kết luận ở dew `ceec4c12`; thiết kế pha B ở §4. Thư mục `findings-2026-11-17/` (15 tệp, có 4 tệp `landscape-*.md`, trong đó 3 tệp khảo sát khoảng 30 công cụ memory, không có ở dew hay backup) đã chép nguyên vào backup-1811 `giu-nguyen/dew-memory-findings/` ngày 19/11 |
| `$HOME/.cache/asie` (23 MB) | cache feed | Engine tự tải lại |

## 6. Bí mật: huỷ hoặc đăng nhập lại (chỉ tên, không giá trị)

| Tệp / nhóm | Loại | Việc |
|---|---|---|
| `~/application/inno/{hi.md,ABMS-README.md,ABMS-04-modules.md}` (bản gốc) | mật khẩu MySQL của 3 DB (DB `demo` được tài liệu ghi là "cred live"; một mật khẩu là mẫu dùng chung, vẫn nằm ở 7 tệp code `s3.abms.co`: người soát vòng 15 đo bằng `git grep` trên HEAD), mật khẩu backdoor đăng nhập, mẫu mật khẩu dùng chung, khoá AES và `applicationKey` (theo tài liệu, khoá vẫn nằm trong code `s3.abms.co`). Bản chép ở backup-1811 đã che | Báo bên sở hữu ABMS thu hồi hoặc đổi; bản gốc trên máy huỷ khi cài lại |
| `$P/555c0317…` | Lời nhắn có mật khẩu root SSH của một máy chủ | Huỷ; đổi mật khẩu đó |
| `$P/49601b3e…` | Lời nhắn có khoá API bản đồ bị lộ | Huỷ; báo cáo vụ lộ nằm ở `inno/test-gitlab/results` (đã có trong DOI-MAY) |
| `$P/7852216b…` | Lời nhắn có ID và mật khẩu phần mềm điều khiển từ xa | Huỷ; đổi mật khẩu |
| `$HOME/.claude-devtwo/.credentials.json` và bản `.bak-hoandoi-…` | Token đăng nhập | Đăng nhập lại trên máy mới |
| `$HOME/.claude-devone/.claude.json`, `$HOME/.claude-devtwo/.claude.json` | Định danh tài khoản | Đăng nhập lại |
| `$HOME/.gemini/antigravity/{brain/e43f07c6…,conversations}` | 12 tệp có chuỗi giống khoá [đo 19/11] | Huỷ; kết quả phiên IDE 13/11 nằm trong cây testweb-ai |
| `$HOME/.cache/Codex` | 14 mục cache có chuỗi dạng JWT [đo 19/11] | Huỷ |
| `tool-results/bou5weczy.txt` trong thư mục phiên `54411838` | Có lời nhắn chứa mật khẩu của hai phiên trên | Xoá cùng phiên `54411838` khi phiên xong |
| Mọi jsonl trong `$HOME/.claude/projects` | Số tệp có chuỗi giống khoá: AKIA 42, AIza 28, sk- 23, private key 17, gh*_ 12, glpat- 10, sk-proj- 10, sk-ant- 6 [đo 19/11] | Không đưa lên git; xoá theo §5 |

Không xét ở đây: phiên đang chạy `54411838`, `adc3d947`; `~/.opencode` (công cụ đã cài); `~/.claude-devone` và `~/.claude-devtwo` (có đăng nhập).
