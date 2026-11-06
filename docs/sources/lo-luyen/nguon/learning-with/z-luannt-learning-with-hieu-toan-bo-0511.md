# learning-with — hiểu toàn bộ, tính tới commit `19b49fe` (05/11/2026)

Tệp này ghi learning-with là gì, đổi gì theo từng commit, mỗi tệp nói gì, ba mindset ghép lại ra sao, chỗ nào còn lệch, và nó soi
vào EAIS thế nào. Mọi mốc có commit id để đối chiếu bằng `git show <id>`. Bản 2: sửa theo soát độc lập (KET-LUAN: DAT, 13 lỗi nhỏ).

## 0. Mốc đối chiếu

| Mốc | Giá trị | Kiểm bằng |
|---|---|---|
| Repo | `/home/luannt/application/opensource/learning-with`, remote `github.com-luannt2002:luannt2002/learning-with` (PUBLIC), nhánh duy nhất `main` | `git remote -v`; `git ls-remote origin` |
| **Commit mới nhất** | **`19b49fe`** 05/11/2026 15:58 — "Thêm bài 11: master prompt nghiên cứu và audit (bản làm sạch của tệp nháp)" | `git log -1` |
| Kéo về | 05/11 16:08 (reflog) `git fetch` thấy `497d073..19b49fe` (2 commit mới), `git pull --ff-only`; cây máy sạch trước và sau | `git status --short` rỗng |
| Tổng | **3 commit** · **31 tệp `.md`** được theo dõi · **4.437 dòng** (≈ 316 KB) | `git ls-files '*.md' \| wc -l`; `cat … \| wc -lc` |
| Tệp nháp riêng | `lauren-tan/index1.md` bị `.gitignore` chặn; **không có trên máy này** | `ls lauren-tan/index1.md` → không có |
| Mức đọc | **31 / 31 tệp, đọc trọn từng dòng** (quan-it đọc sáng 05/11; `git diff --stat 497d073 HEAD -- quan-it` rỗng ⇒ không đổi; phần mới đọc chiều 05/11) | — |

## 1. Một trang

```text
learning-with = ghi chép CÁ NHÂN, CÔNG KHAI, mindset học từ người khác — mỗi người một thư mục, chỉ .md, câu trích ngắn có nhãn nguồn
├─ quan-it/      (29/10)  AI trong doanh nghiệp · backend Go chịu tải cao · nghề engineer thời AI           ← "đúng bài toán chưa?"
├─ lauren-tan/   (05/11)  agentic engineering: verification, Feature Map, rào chắn cứng, pstack, evals    ← "hệ có tự làm đúng và chứng minh được không?"
├─ (một anh đi trước, giấu tên, nằm trong lauren-tan/07 + LUONG)  giao tiếp: kể đủ 1→2→3, nghe nhắc lại      ← "hai bên cùng một bức tranh chưa?"
└─ LUONG-MINDSET.md  (05/11)  TỆP CHUẨN: ghép 3 mindset vào MỘT luồng 8 bước Ideas → … → Release (slide Quân IT)
                              + 4 luật luôn bật · 4 bậc tập · 5 câu tự hỏi cuối tuần
```

Ba câu chốt: AI chỉ là một công nghệ, model nằm ở giữa, có khi chẳng cần AI (Quân IT, nguyên văn video A) · kỹ năng quan trọng nhất khi làm
với agent là **verification** (Lauren, gần nguyên văn) · kể đủ bối cảnh 1→2→3 rồi mới hỏi một chặng (anh đi trước, diễn đạt lại).

## 2. Lịch sử theo commit

| Commit | Lúc | Thay đổi | Quy mô |
|---|---|---|---|
| `497d073` | 29/10 10:45 | Khởi tạo: `README.md` + `quan-it/` (README + docs 00–14) — mindset Quân IT (3 video AI + 2 buổi Go + video 28/10 nghề) | 17 tệp, +1.704 |
| `5b49386` | 05/11 15:46 | Thêm `LUONG-MINDSET.md` (thay `ROADMAP.md` nháp chưa từng commit, vốn xếp Test trước Review — ngược slide gốc) + `lauren-tan/` (README + docs 00–10); README thêm nhãn 📄 / 💬, luật góp ý riêng, luật "một luồng chung"; `.gitignore` chặn `lauren-tan/index1.md`. Sửa gán nhầm cho Quân IT trong các bài lauren-tan (3 trạng thái kết luận, phê duyệt gắn băm, pipeline 7 bước là ChatGPT / người ghi; "normalized ≠ verified" gắn 📝); thống nhất "luồng 8 bước"; sửa theo soát độc lập (luật review của Lauren là "mỗi lần", ví dụ SQL `ON CONFLICT`, nhãn 🎙 / 📄 sai chỗ, bỏ số chưa đo) | 15 tệp, +1.366 |
| `19b49fe` | 05/11 15:58 | Thêm `lauren-tan/docs/11` — master prompt (ChatGPT soạn) giao coding agent nghiên cứu 3 mindset rồi audit workspace local; bản làm sạch (bỏ toàn văn buổi nói, ẩn tên người góp ý, bỏ đường dẫn / công cụ nội bộ, bỏ ảnh & link theo dõi) | 3 tệp, +1.371 / −1 |

## 3. Quy ước (README gốc; nhãn ⚠️ và cột "trích là lời?" lấy từ README của từng thư mục)

- **Chỉ `.md`**; không chép code dài, không đăng toàn văn phụ đề / tài liệu người khác; **ghi công + link** đầu mỗi thư mục.
- **Nhãn nguồn** cho từng ý — quyết định có được nói "X nói…" hay không:

| Nhãn | Nghĩa | Trích là lời người đó? |
|---|---|---|
| 🎙 | Quân IT: nguyên văn, đối chiếu được với phụ đề tự động video A · Lauren: "gần nguyên văn" từ bản ghi buổi nói (đã bỏ từ đệm), **link / ngày chưa ghi nên người đọc chưa đối chiếu được** (§6 mục 1) | được |
| 🎬 | ý video qua bản ghi Gemini (buổi Go P1 / P2, video 28/10) | không |
| 📝 | ý qua bản tóm tắt / phân tích của AI (video B / C, ghi chú nghiên cứu) | không |
| 📄 | nguyên văn / cấu trúc từ repo công khai (pstack, verification-skill-example, how, brainmaxxing, noodle) | được, ghi repo |
| 💬 | góp ý riêng của người thật, mình diễn đạt lại | không |
| 💡 | người ghi tự rút ra / hệ thống hoá | không |
| ⚠️ | số nói miệng / tự thuật — hiểu quy mô, **không dùng làm ngưỡng / KPI** | cẩn trọng |

- **Góp ý riêng** của người chưa đồng ý nêu tên: ghi vai trò («một anh đi trước»), nhãn 💬, chỉ giữ ý.
- **Một luồng chung:** cách ghép mindset chỉ ở `LUONG-MINDSET.md`; bài con nói khác thì sửa bài con.

## 4. Từng tệp nói gì

### 4.1 `quan-it/` (16 tệp, không đổi từ `497d073`)

| # | Ý chính |
|---|---|
| 00 | nguồn: video A (phụ đề, 🎙), B / C (tóm tắt ChatGPT, 📝), Go P1 / P2 + video 28/10 (bản ghi Gemini, 🎬); "deterministic shell…" KHÔNG có trong video A; "Jeff" là Jev |
| 01 | AI chỉ là một tech stack; bài học blockchain; hype ≠ giá trị; demo ≠ doanh nghiệp (critical = tiền + vận hành) |
| 02 | 4 vấn đề lõi: rác vào rác ra · không tất định (kéo về hệ quy chiếu bằng router + tool) · bịa · benchmark ≠ bài thật |
| 03 | phần mềm quanh model: phân loại / đọc dữ liệu → router → tool tất định hoặc context builder (A B C D E) → model → hỏi lại; RAG là kỹ thuật gom ngữ cảnh; MCP |
| 04 | use case: ⭐ 4k lít dầu qua Zalo (đúng 100 %, SLA, ai chịu trách nhiệm) · hỏi doanh thu 100 lần · "anh đừng làm AI" · YOLO · (📝) tổng đài đặt vé, CEO uỷ quyền, 99 % của cái gì |
| 05 | (📝 video C) rủi ro: theo phong trào, MCP / SDK đổi, hãng ngừng model, model mạnh hơn làm hỏng, vendor rút; tương thích API ≠ hành vi |
| 06 | (💡 ChatGPT hệ thống hoá) 5 vai, 7 bất biến, normalized ≠ verified, UNKNOWN ≠ FAILED, phê duyệt gắn băm, 12 nguyên tắc, 5 tầng. §9: ChatGPT **đề xuất** dựng cả "nền tảng AI"; **người ghi phản đối** (💡, suy từ 🎙 "có khi một số cái chẳng cần ai") |
| 07 | Jev: "tất định" nằm ở code quanh model; thử thật: luật 23/30 vs Jev 24/30 (bản luật có lỗi); "phát hiện đắt hơn cả Jev": phần lớn câu trượt do thiếu cấu hình quyền |
| 08 | cổng 9 câu (câu 9 là suy diễn); câu 1 hoặc 8 ✗ ⇒ "trên dữ liệu giả lập"; dám nói "không" |
| 09 | câu hay bị gán nhầm cho Quân IT, kèm số đếm trong phụ đề |
| 10 | 34 câu tự kiểm |
| 11–13 | (🎬 diễn giả khách mời, không phải Quân IT) Go: Vault, log có cấu trúc, APM, Kafka partition + key, monolith trước, gRPC cần LB L7 + TLS; chỗ video nói chưa chuẩn |
| 14 | (🎬) nút thắt dời Coding → Review → Test; đừng "one-shot"; "What is good?" = phù hợp nhất + chi phí; ý tưởng "chưa ai làm" thường tồi |

### 4.2 `lauren-tan/` (13 tệp, mới 05/11)

| # | Ý chính |
|---|---|
| README | Lauren Tan (@poteto): Trust Curve, 5 repo cốt lõi, Dune + 5 lớp chắn, nối 3 mindset; nhãn riêng (🎙 bản ghi buổi nói — **link chưa ghi**; tiểu sử chưa đối chiếu) |
| 00 | nguồn: buổi nói (URL / ngày chưa ghi), pstack (nằm ở `cursor/plugins`), verification-skill-example, how, brainmaxxing, noodle; ⚠️ 1.000 PR / tháng, 600 PR refactor là tự thuật trong môi trường "unlimited tokens" |
| 01 | AI là bạn pair, không thuê ngoài tư duy; mất tin vì agent đoán mò; Micromanager → Head Chef; Trust Curve (💡 4 nấc) — **không nhảy cóc**; agent "Benny" tái hiện bug trên cloud |
| 02 | ⭐ verification = agent tự chạy app thật (CDP, simulator, HTTP, trace); không có thì **người là nút thắt**; `control-glass` có tay chân mà "mù đường" ⇒ **Feature Map** (scoped, actionable, sweepable; 4 câu mỗi tệp); 5 nhịp Match → Doctor → Drive → Evidence → Cleanup |
| 03 | "before AI slop we had human slop"; brownfield an toàn hơn greenfield vibe-code ("organic architecture"); **Dune: shortest path is the best path**; cấm `useEffect`, cấm comment rác bằng lint; **5 lớp: Codebase, CI (CỨNG) — Rules, Skills, Bot review (MỀM)**; 🎙 **mỗi lần** người phải chặn một ràng buộc bằng comment review là code smell ⇒ xoá loại lỗi / lint / CI |
| 04 | pstack xây dần từ quan sát lỗi agent; prompt ngắn + quy trình mạnh: **5 yếu tố Goal · Done check · Proof · Known context · Real constraints**; `/poteto-mode` định tuyến **23 playbook** (5 nhóm) |
| 05 | 12 skill (`/in-your-own-words`, `/how`, `/why`, `/architect`, `/arena`, `/statechart`, `/tdd`, `/swarm`, `/interrogate`, `/blast-radius`, `/unslop`, `/show-me-your-work`) + 12 / 24 nguyên tắc (Attack the Premise, Fix Root Causes, Shape of Data First, Prove It Works, Don't Leave Multi-Model Feedback to Humans…) |
| 06 | evals = unit test cho skill: rubric, **thư mục mù** (agent biết bị chấm thì đổi hành vi), judge khác họ model, hill-climb; brainmaxxing reflect → ruminate → **meditate (cắt tỉa)**; noodle (Go); 💡 cảnh báo của người ghi (thêm theo master prompt, Lauren không nhắc): **worktree không cô lập DB / Redis / Kafka / cổng** |
| 07 | ⭐ (📝) tách 3 tầng **WHAT (8 bước) ≠ WHO (đồng nghiệp AI + hợp đồng bàn giao) ≠ HOW (runtime + kiểm chứng)**; 6 câu tuyển đồng nghiệp AI; 3 góp ý của anh đi trước (💬); 3 trạng thái PASS / FAIL / INCONCLUSIVE (💡 ChatGPT hệ thống hoá); 2 ví dụ (gửi trùng tin; 4k dầu) |
| 08 | (💡 cả bài) 7 bẫy (overhead đa agent, trạng thái chung, đồng thuận giả, injection, test dễ qua, ảo giác CI xanh, process theater / DSL); 4 mức tự chủ L1–L4 (⭐ L3); Cách A (runtime sẵn) vs B (tự viết orchestrator); 3 cấp đồng nghiệp AI; lộ trình P0–P5 |
| 09 | 35 câu tự kiểm |
| 10 | giáo trình từ số 0 trên một tính năng thật: Understand → Verify → Improve → Review → Reuse; mẫu prompt Step 1 (CODE FACT / INFERENCE / UNKNOWN); 5 câu chấm báo cáo AI |
| 11 | (📝 ChatGPT soạn) master prompt 14 phần: research → audit local → map vào pipeline → thiết kế đích → gap KEEP / IMPROVE / MERGE / REMOVE / ADOPT / EXPERIMENT / DEFER / REJECT → roadmap phase 0–8 → 15 tệp đầu ra; chạy 3 lần: audit → chọn thay đổi → pilot |

### 4.3 `LUONG-MINDSET.md` (tệp chuẩn)

- **8 bước** (slide Quân IT): mỗi bước có *bật câu hỏi gì · làm gì · qua bước khi có gì · bẫy*. Review / Test thấy sai ⇒ quay về Design /
  Planning; số đo sau Release ⇒ đầu vào Ideas vòng sau. 8 bước là **8 việc**, không phải 8 agent.
- **4 luật luôn bật:** kể đủ 1→2→3 + nhắc lại ý người kia (💬) · điều tra chỉ đọc trước khi sửa · "xong" phải có bằng chứng chạy thật ·
  ràng buộc phải nhắc trong review ⇒ thành test / lint / CI.
- **Việc nhỏ không đi đủ 8 bước:** chọn playbook theo loại việc (investigation, bug-fix, perf-issue, feature).
- **4 bậc tập:** một AI đúng kỷ luật → người viết ≠ người kiểm → rào chắn cứng → mở rộng; tập trước ở bước 5 → 6 → 7.
- **5 câu tự hỏi cuối tuần** (cuối cùng: "quy trình còn gọn và phục vụ sản phẩm thật, hay mình đang đẻ thêm tệp quy trình?").

## 5. Ba mindset: khớp và căng

| | Quân IT | Anh đi trước (💬) | Lauren Tan |
|---|---|---|---|
| Câu gốc | đúng bài toán chưa? tốt là gì? | cùng một bức tranh chưa? | hệ tự làm đúng và chứng minh được không? |
| Lo phần | vì sao làm, khi nào xong, nút thắt ở đâu | mọi lần hỏi / giao / bàn giao | rào chắn trong code, playbook, bằng chứng runtime |
| Khớp | Quân IT và Lauren: chống "one-shot", chống nhồi nhiều agent khi gốc chưa vững, đòi bằng chứng thay lời khai · cả ba: ưu tiên gọn (anh đi trước chỉ nói ba ý ở lt/07:25–35 — kể đủ 1→2→3, coi AI như đồng nghiệp và lắng nghe, câu đã có lời đáp thì khép; không suy diễn thêm cho anh ấy) |||
| Căng | Quân IT (video A) "chuẩn hoá trước rồi mới AI" vs đề xuất ChatGPT (video C) "làm từng phần" — repo giữ cả hai giọng, không gộp · Lauren làm ở lab "unlimited tokens" ⇒ con số quy mô không chép được |||

## 6. Audit (mình tự soát, CHƯA có người soát độc lập)

**Đã chuẩn:** kỷ luật nhãn nguồn chặt (câu 🎙 Quân IT đối chiếu phụ đề, câu hay gán nhầm có bảng riêng); góp ý riêng được ẩn tên; số
tự thuật gắn ⚠️; tệp chuẩn duy nhất cho luồng; bài con tự ghi chỗ lệch với tệp chuẩn (lt/10 §3 về thứ tự Verify / Review, lt/11 đầu bài về
"7 giai đoạn" vs 8 bước).

**Chỗ lệch / nhỏ** — 05/11 chiều đã sửa trong cây làm việc của repo (mục 1–6, 8–10; mục 7 không phải lỗi), **CHƯA commit / push**. Mục 1 sửa bằng cách ghi rõ "chưa đối chiếu được", KHÔNG tự gắn link (không có bản ghi gốc để xác nhận đúng buổi nói):

| # | Chỗ | Vấn đề |
|---|---|---|
| 1 | `lauren-tan/README.md` bảng nhãn, `00` §1 | 🎙 của Lauren "được trích là lời Lauren" nhưng **link + ngày buổi nói chưa ghi** ⇒ người đọc không tự đối chiếu được (khác chuẩn 🎙 của Quân IT) |
| 2 | `lauren-tan/README.md` | tiểu sử Lauren tự ghi "chưa đối chiếu nguồn" — vẫn nằm ở đoạn mở đầu |
| 3 | `lauren-tan/docs/09` câu 32 vs `08` §2 | 09 ghi "nên đặt mục tiêu ở L2–L3", 08 ghi "⭐ L3 là điểm ngọt" |
| 4 | `07` §3 vs `08` §3 | chữ "tầng" mang hai nghĩa: 3 tầng WHAT / WHO / HOW (07) và "6 tầng" thứ tự học (08) |
| 5 | `00` §1 | "`hiring-without-whiteboards` >53.000 stars" — số không ghi ngày đo |
| 6 | `lauren-tan/README.md:8` "5 repo cốt lõi" | `pstack` nằm ở `cursor/plugins`, không ở các repo GitHub `poteto` (link trong 00 đã đúng; xếp chung "5 repo cốt lõi" dễ hiểu nhầm) |
| 7 | `.gitignore` | chặn `lauren-tan/index1.md` nhưng tệp không có trên máy này (nháp nằm máy khác hoặc đã xoá) — không phải lỗi, chỉ ghi nhận |
| 8 | `lauren-tan/docs/02:149` vs `:169` | tên 5 nhịp lệch: "Launch → Doctor…" vs "Match → Doctor…" (07:135, 08:47 dùng Launch) |
| 9 | `lauren-tan/docs/00:7` vs `README:16` | 🎙 của Lauren: 00 ghi "nguyên văn", README ghi "gần nguyên văn" |
| 10 | `lauren-tan/README.md:56` | còn chữ cũ "comment lặp lại trên PR" — commit `5b49386` đã sửa luật thành "mỗi lần" ở các bài khác |

## 7. Soi vào EAIS (SUY RA — để dùng khi audit EAIS)

| Mindset | Ở EAIS đã có | Ở EAIS còn thiếu / lệch |
|---|---|---|
| Quân IT: đúng bài toán, có khi chẳng cần AI, 4k dầu | Fuel QUERY 0 lời gọi model; 4 nghĩa một con số; S9 kiểm số (test 15/15 xanh 05/11) | "đừng dựng sẵn nền tảng" vs roadmap "phạm vi rộng nhất"; câu 8 "ai ký độ chính xác" chưa có người ký |
| Lauren: verification, rào chắn cứng | cổng máy (CI cấm SKIP, cổng danh tính, tên hãng, đột biến); vết S0–S10; người viết ≠ người soát; `docs/03-proof-harness.md` (thang bằng chứng D0–D4 — khái niệm khác, không phải công cụ cho agent tự chạy app) | **chưa có Verification Harness kiểu Lauren / Feature Map** (agent tự bật app, bắn request, thu bằng chứng); **rào chắn cứng đang bị đi vòng:** bot thật chạy binary dựng từ cây w-prov chưa commit, 24 commit chưa qua CI; luật "2 vòng soát" là lớp MỀM (lớp 3 Rules) ⇒ đã bị vượt 04–05/11; 221 test PG chưa chạy ⇒ chưa thể kết luận (💡 tinh thần Prove It Works; nhãn INCONCLUSIVE là 💡 ChatGPT hệ thống hoá) |
| Anh đi trước: 1→2→3, nghe nhắc lại | brief "mục tiêu · ràng buộc · cách chứng minh" | 05/11: chủ dự án phải nhắc lại ("nói lại 1 lần nữa") ⇒ điều phối chưa nhắc lại ý trước khi làm (`/in-your-own-words`) |

## 8. Lệnh đối chiếu

```bash
cd /home/luannt/application/opensource/learning-with
git fetch origin && git log --oneline HEAD..origin/main          # có commit mới chưa
git log --format='%h %ad %s' --date=format:'%d/%m %H:%M'         # 3 commit
git show --stat 5b49386; git show --stat 19b49fe
git diff --stat 497d073 HEAD -- quan-it                          # rỗng = quan-it không đổi
git ls-files '*.md' | wc -l                                      # 31
```

## 9. Chưa kiểm

- Nguồn gốc ngoài repo: video Quân IT, buổi nói và các repo của Lauren — **không mở**; câu 🎙 / 📄 tin theo nhãn của repo.
- Bản ghi buổi nói Lauren (để kiểm câu 🎙) và tệp nháp `index1.md` — không có trên máy.
- Mục §6 là tự soát; chưa có người soát độc lập.
