# A3 — Cách chủ dự án làm việc qua 6 repo (báo cáo agent Sonnet, chỉ đọc, 05/11/2026)

> Nguồn: subagent A3 (Sonnet, read-only). Lưu nguyên văn để gộp. **Chưa kiểm lại từng dòng bởi điều phối** — phần dùng vào roadmap sẽ được đối chiếu lại.

Kết luận gọn: chủ dự án chỉ viết sigforge và answer; pitboard, rea, hindsight, C-1 là bản clone của người khác. Cách làm của chủ thể hiện rõ nhất ở `sigforge/CLAUDE.md` (luật vận hành cho agent), `answer/WORKFLOW.md` + `VERIFY_PLAN.md`, và hai ghi chú ở gốc `opensource/`. Ba repo clone (rea, pitboard, hindsight) được chọn làm "đáp án senior" vì chúng cứng tay đúng ở những chỗ chủ dự án đang tự đòi cho mình.

## 0. Độ phủ
| Repo | Của ai | Commit / tác giả | Quy mô | Đã đọc | % |
|---|---|---|---|---|---|
| sigforge | **Tự viết** (`luannt2002/sigforge`) | 18 commit, cả 18 của luannt2002, 04–05/11 | Go 77 tệp, 9.312 dòng mã + 6.960 dòng test; md riêng 1.659 | CLAUDE.md (35 dòng), README (217), docs/ARCHITECTURE, CODE-MAP, accuracy; một phần `unified.go`, `refresh.go` | md ≈ 29 %; mã < 1 % |
| answer | **Tự viết** (`luannt-2002/answer`) | 1 commit, 22/10 | Go 4.345 dòng + test 6.382; Python `ingest/`; md 11.347 (10.480 dòng là 2 tệp học) | WORKFLOW.md (441, đọc trọn), VERIFY_PLAN 130/425, learn.v1 ≈ 250/7.329 | luật ≈ 66 %; ghi chú học ≈ 5 %; mã 0 % |
| C-1 | Clone (`thanhhuy1111/C-1`, luận văn AdapChunk) | 31 commit (24 của Thanh Huy, 7 của "Claude") | Python 16.111; md 4.047 | README, TECHNICAL_REVIEW 90/521, EXTERNAL_EVALUATION_GUIDE 60/177, báo cáo tuần 80/162 | ≈ 7 % |
| pitboard | Clone (`datlechin/pitboard`) | 272 commit, ≈ 263 của Ngô Quốc Đạt | Rust 185.133; md 8.334 | AGENTS.md (260, đọc trọn), CONTRIBUTING 80/690, ARCHITECTURE ≈ 230/4.972 | ≈ 7 % |
| rea | Clone (`morluto/rea`) | 1 commit, 16/10 | TS src 464.556 dòng + tests 266.307; md 37.775 | AGENTS.md (123, đọc trọn), tool-design 140, testing ≈ 70, CONTRIBUTING 75, `domain/evidence.ts:125-140` | ≈ 1,2 % |
| hindsight | Clone (`vectorize-io/hindsight`) | 3.652 commit | mã 836.184 dòng; md 166.039 | CLAUDE.md ≈ 125/520, README system-tests / system-evals, `stub_server.py:55-70` | ≈ 0,1 %; dựa vào ghi chú của chủ |
| `luannt-hindsight-1610.md` | ghi chú của chủ (852 dòng) | — | — | 1-260, 351-500, 740-852 | ≈ 65 % |
| `luannt-mattpocock-skills-1310.md` | ghi chú của chủ (621 dòng) | — | — | 1-50, 260-290, 540-621 | ≈ 25 % |

## 1. Từng repo (tóm)
- **sigforge**: nền dữ liệu intel dạng tệp, **không DB, không LLM** [SUY RA từ tài liệu + danh sách package]. `framework/` không import `modules/` (`docs/ARCHITECTURE.md:24`); matcher và merge viết hàm thuần; adapter fetch tắt mặc định, chỉ dữ liệu đi qua mạng (`:51-61`). Trạng thái hợp nhất có 7 giá trị: `not_checked`, `source_unavailable` không bao giờ được coi là "an toàn" (`unified.go:15-23`). CVSS / EPSS thiếu thì `nil`, không phải 0. Cổng chống lùi `refresh.Gate` (`refresh.go:54-66`).
  - `CLAUDE.md` (gitignore, chỉ ở máy): gate máy `flock GOMAXPROCS=4 GOMEMLIMIT=3GiB`; 1 main + 2 sub, giao nhau 0; chỉ comment TẠI SAO; honest-data: UNKNOWN, banner phiên bản chỉ là LEAD; không vendor dữ liệu bên thứ ba; không commit khi chưa có lệnh; giao MỤC TIÊU, grader ≠ author.
  - Bài học trả giá: Apache-Coyote bị nhận nhầm, bắt được bằng spot-check LIVE chứ không bằng unit test (`docs/accuracy.md:83-85`); con số 1.000 chỉ chứng minh baseline của chính nó; độ phủ fixture 29/58 được in ra (`:35-39`).
  - Lệch: `ARCHITECTURE.md:11` ghi 3 lệnh CLI, README có 12.
- **answer**: RAG đa tenant, Go phục vụ + Python nạp, ranh giới là Postgres (`WORKFLOW.md:100-121`).
  - Luật trong `WORKFLOW.md`: viết lại từng dòng, cấm copy; verify bằng lệnh và kiểm chỉ số ĐO CÁI GÌ (năm kết luận bị số đo lật, `:40-56`); tối ưu đúng chỗ số đo chỉ ra (code cục bộ 16 ms = 0,085 %, lời gọi LLM gắn nhãn intent 4.016 ms = 21 %, `:59-68`); test phải đỏ ít nhất một lần, "guard the guard" (`:86-96`); **HALLU = 0**, ứng dụng không tự viết chữ cho khách (`:176-218`); nhãn lỗi theo "do ai" (`:359-390`); checklist "CHƯA verify — cần chạy lệnh gì" (`:434-441`).
  - Bỏ bước tách từ tiếng Việt vì đo: 0/2 so với 2/2, tốn 826–896 ms (`:126-136`); ghép chuỗi thay vì gọi LLM viết lại câu (`:300-301`).
  - `VERIFY_PLAN.md`: độ phủ dòng nói dối ⇒ đơn vị đúng là **bước của luồng**, ba mức bằng chứng L1 / L2 / L3 (`:10-27`); `step_registry_test` đọc danh sách bước bằng AST (`:29-42`); P0 `parse` tìm ra 5 lỗi mất dữ liệu (`:108-130`).
  - Hai tệp học v0 / v1: v1 dòng 4 là transcript thô video Quân IT; phần sau do ChatGPT soạn, nhãn `[VIDEO] / [GIẢI THÍCH] / [HIỆU CHỈNH]`; mục 8 "4k lít" (`v1:1094-1139`), mục 9 vỏ tất định (`:1143-1181`), mục 28 20 câu first-principles (`:1801-1830`).
- **pitboard** (Rust, chuyển tài khoản Claude / Codex): danh sách "Never" cứng (`AGENTS.md:8-208`); test tự kiểm cái chặn có chặn thật (`harness.rs:101-109`); chỉ chạy trong HOME thùng rác; "session machine" là ngoại lệ duy nhất; red trước green; mọi khẳng định về công cụ phải ghi "đọc từ build có tên"; clippy cấm `std::env::var` / `fs::write` ngoài chỗ cho phép (`ARCHITECTURE.md:944-1000`); sổ đăng ký `Read | NotRead | Pending` (`:2007-2040`); tệp trạng thái có số `schema` (`:1912-1960`).
- **rea** (MCP và CLI dùng chung một catalog, reverse engineering): phân biệt quan sát / suy dẫn / suy luận / chưa biết (`AGENTS.md:5`; `evidence.ts:134`); đóng khi mơ hồ (`CONTRIBUTING.md:149-165`); cấu hình chỉ cộng thêm, có kế hoạch, chờ duyệt (`AGENTS.md:11`); sửa tại gốc (`:25-29`); thứ tự hiệu năng: token / ngữ cảnh → thời gian phân tích → CPU / RAM, tách cold / warm (`:41-58`); `NOT_ENOUGH_INFO` (`:83-92`); agent không tự tick "đã review" (`:94-112`); "thiếu phủ là unknown, không phải vắng" (`tool-design.md:55`); vòng đời công cụ (`:71-140`); verify bằng Codex CLI thật (`client-verification.md:446-470`).
- **hindsight** (bộ nhớ agent retain / recall / reflect): `/code-review` bắt buộc trước khi push; dead-code là cổng CI; blackbox story qua SDK; LLM-judge độc lập với model đang test (`CLAUDE.md:257-304`); stub server "an unmatched call fails the test" (`stub_server.py:62-67`); với model thật, kết quả chỉ có nghĩa dưới dạng **tỉ lệ**.
  - Ghi chú của chủ: nhãn ✅ / 🔎 rồi CHẠY / TĨNH / ISSUE; tự sửa lần 1; 11 bất biến rút từ 1.534 issue.
- **C-1** (AdapChunk, luận văn chunking thích nghi): đánh giá tách tầng ingestion / chunking / metadata / retrieval / generation (`EXTERNAL_EVALUATION_GUIDE.md:5-40`); chunk đúng không vào top-k ⇒ lỗi retrieval / chunking, vào top-k mà trả lời sai ⇒ lỗi generation; bootstrap CI (`EVALUATION_PLAN.md:99-185`).

## 2. Mẫu "cách chủ dự án muốn làm" (mỗi mẫu ≥ 2 nguồn)
M1 đo, đừng đoán · M2 nhãn bằng chứng · M3 không có bằng chứng = chưa biết, không bao giờ = an toàn · M4 người chấm ≠ người làm · M5 test / cổng phải đỏ được · M6 cổng máy thay lời dặn · M7 đọc trước, sửa ở gốc · M8 đóng khi mơ hồ · M9 lõi tất định, ít lời gọi ra ngoài · M10 trả giá thì ghi lại kèm số và tự sửa chính mình. (Nguồn chi tiết ở báo cáo gốc của agent, mục 2.)

## 3. Mindset theo tên
- `grep -riE 'lauren|\bTD\b|anh đi trước'` trong phạm vi 6 repo + 2 ghi chú: **0 kết quả** ⇒ thấy mindset qua nội dung, không qua tên người.
- **Quân IT** thể hiện rõ: answer learn.v1, sigforge không dùng LLM, answer đo LLM-intent tốn 21 %. **Thiếu:** chưa repo nào làm tường minh bài "đo xem có cần AI không".
- **Lauren Tan** — chạy thật, rào cứng, harness, evals: có đủ cả bốn. **"Đường cong tin cậy" thì không thấy ở đâu** ⇒ khoảng trống của lò.
- **TD** — giao mục tiêu, khép câu bằng checklist: có. **"Kể đủ 1→2→3" chưa thành khuôn tường minh** ở đâu.
- **Mâu thuẫn:**
  - `sigforge/CLAUDE.md` bị gitignore ⇒ luật cốt lõi không có trong lịch sử git;
  - answer chọn không auth (có điều kiện) nhưng ghi chú hindsight coi "mặc định không auth" là rủi ro;
  - ghi chú mattpocock tự nhận review vẫn chạy trong phiên của tác giả;
  - test DB của answer bị SKIP khi thiếu DSN.

## 4. Bài lab rút ra (đáp án senior)
| # | Bài | Đáp án senior |
|---|---|---|
| L1 | Chuẩn hoá "4k lít" bằng code thuần | answer learn.v1:1094-1139; sigforge framework/ |
| L2 | Kiểu trạng thái trung thực (chưa kiểm ≠ sạch) | sigforge `unified.go:15-23` |
| L3 | Chấm tách tầng: retrieval miss hay generation error | C-1 `EXTERNAL_EVALUATION_GUIDE.md:16-40` |
| L4 | Golden + hard-negative + in độ phủ | sigforge `accuracy.md` |
| L5 | Đo cái gì trước khi kết luận | answer `WORKFLOW.md:40-68` |
| L6 | Cổng đỏ được, AST step registry | answer `WORKFLOW.md:86-96`, `VERIFY_PLAN.md:29-42` |
| L7 | Báo cáo agent có nhãn bằng chứng | rea `AGENTS.md:5,87-92`, `evidence.ts:134` |
| L8 | AGENTS.md: cấm cứng, đóng khi mơ hồ | rea, pitboard `AGENTS.md` |
| L9 | Lint chặn API nguy hiểm | pitboard `ARCHITECTURE.md:944-1000` |
| L10 | Stub harness tất định cho LLM | hindsight `stub_server.py:55-70` |
| L11 | LLM-judge độc lập, kết quả dạng tỉ lệ | hindsight `CLAUDE.md:286-304`, system-evals |
| L12 | Đa tài khoản / khoá không chạm thứ thật | pitboard |
| L13 | Bộ nhớ agent retain / recall / reflect | hindsight (qua ghi chú) |
| L14 | Hàng đợi việc nền không lease | hindsight ghi chú |
| L15 | Vòng đời tool | rea `tool-design.md:71-140` |

Thứ tự đề xuất [SUY RA]: L1, L2, L5, L6 → L3, L4, L10, L11 → L7, L8, L9 → L12–L15.

## 5. Chưa đọc / chưa chắc
- Mã của cả 6 repo gần như chưa mở (mô tả hành vi lấy từ tài liệu).
- Câu "sigforge không có LLM" là SUY RA.
- answer: `VERIFY_PLAN` từ dòng 130 trở đi, `ingest/`, ≈ 7.000 dòng giữa của learn.v1 chưa đọc.
- rea / pitboard / hindsight: phần lớn chưa đọc; số liệu hindsight lấy từ ghi chú của chủ.
- Không biết các commit của sigforge do người hay do agent viết.
