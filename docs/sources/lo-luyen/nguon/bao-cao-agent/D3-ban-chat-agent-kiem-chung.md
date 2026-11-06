# D3 — V3: vòng agent + kiểm chứng + bằng chứng (bản chất)

> Chỉ đọc. Viết tắt: `E@` = `enterprise-ai-control-layer` ở `f24c0e9` (đọc bằng `git show f24c0e9:<tệp> | sed -n`); `DW` = `opensource/dew/internal`; `FT` = thư viện `fantasy@v0.45.1` trong `~/go/pkg/mod/charm.land/`; `LW` = `learning-with@19b49fe`.
> Nhãn: `[ĐỌC]` thấy trong mã; `[SUY RA]` suy luận; `[ĐO]` đếm bằng lệnh vừa chạy; `[repo]` = số do tài liệu/repo ghi, chưa chạy lại. Tất cả `tệp:dòng` EAIS và dew dưới đây tôi tự mở lại; không chạy mã, test hay dịch vụ.

## 1. Bản chất

V2 cho model quyền hành động, nhưng model chỉ sinh chuỗi khả dĩ kế tiếp `[SUY RA]`, kiến thức nền, nên nó không tự biết lúc nào "xong" và cũng không tự biết mình sai. V3 tồn tại để lấy **quyền quyết "xong"** ra khỏi model: vòng trong (model chọn tool, lặp tới khi hết tool call) bị bọc bởi vòng ngoài (một phép đo tất định quyết xong / chưa / không đo được), kèm trần và phát hiện kẹt do code giữ. Phần "bằng chứng" làm một việc khác nhưng cùng gốc: biến một lần chạy may rủi thành thứ người ngoài tái lập được (bộ ca băm trước, k lần, nhánh nền, so theo cặp, vết không ghi đè). V3 **không** giải: (a) bộ ca có đúng đề không (chấm đúng đề sai vẫn xanh); (b) người chấm bị đánh lừa (bộ chấm đầu tiên của EAIS bị phá 133/170 đòn `[repo]`, xem mục 4); (c) quyết định sản phẩm: ai ký ngưỡng, ai trả chi phí k lần, giữ vết bao lâu. Ba việc đó là của V4.

## 2. Luồng

**2a. Vòng agent (vật thật là dew + fantasy; EAIS KHÔNG có).** EAIS cài 7 route (`E@ intelligence/intent/intent.go:266-267`), route AGENT/WORKFLOW/TOOL rơi vào `default` và trả `FaultCode` "chưa có capability" (`E@ core/pipeline/ask.go:319-321`); hằng `RouteAgent` chỉ là tên (`E@ core/contracts/contracts.go:211-212`); `CLAUDE.md:868-869` ghi Agent "mở khi có business case". `[ĐỌC]`

```
dew loop (ngoài, verify quyết)               fantasy Stream (trong, model quyết)
 đo NỀN -> lượt agent ------------------->    for stepNumber := 0; ; stepNumber++ (FT agent.go:943)
 đo verify: PASS | FAIL | UNMEASURED          dừng khi StopWhen thoả HOẶC hết tool call (:1077-1080)
 FAIL -> lượt sửa | STALLED | MAX_REPAIRS     StopWhen của dew = hết ngữ cảnh + lặp (DW agent.go:1458-1505)
 PASS -> GREEN | NO_CHANGE
```

Từng bước dew `[ĐỌC]`: ba trạng thái `loop.go:30-32`; 10 lý do dừng `:39-50`; đo nền trước khi làm `:190-212` (PASS sẵn thì ghi `BaselinePass`, `:199-202`); ghi `attempt_begin` TRƯỚC khi chạy lượt `:276-277`; nhánh lỗi runtime `:291-330`; verify PASS: nếu xanh sẵn và cây không đổi thì `NO_CHANGE` chứ không `GREEN` `:374-380`; FAIL: cùng chữ ký lỗi + cùng dấu vân tay cây thì `STALLED` `:394-397`, hết lượt sửa thì `MAX_REPAIRS` `:398-399` (mặc định 2 theo comment `:72-74`). Lượt bị cắt giữa chừng **không bao giờ GREEN** dù verify xanh (`:226-228`, `:244-245`). Vân tay cây = HEAD + diff + nội dung tệp chưa theo dõi (`DW cmd/loop.go:343-377`).

**2b. Vòng chấm của EAIS (dựng bằng Go, chạy ngoài đường hỏi).**
1. Đóng băng bộ giữ lại: chỉ ghi sha256 + số đếm, không ghi nội dung ca, "phiên viết mã không được đọc" (`E@ scripts/cam-ket-giu-lai.py:1-9`).
2. Chạy MỘT lần: từ chối nếu băm lệch, đã có lần chạy hoàn tất, cây git bẩn, chưa push (`E@ scripts/chay-giu-lai.sh:11-24`); mã thoát 0 = "chạy hoàn tất dù có ca trượt" (`:22`), tức `rc=0` không phải ĐẠT.
3. `RunWin` chấm từng ca bằng kỳ vọng nhị phân, không so chuỗi, không model làm giám khảo (`E@ evals/runner.go:45-47`); asker không đếm được lời gọi model thì ca `model_calls` trượt (`:20-22`).
4. Nhánh nền: RAG trần cùng chỉ mục, cùng gateway, 1 lời gọi, không quyền/route/ràng buộc (`E@ evals/baseline/baseline.go:1-7`).
5. `CompareG7` nhận k lượt mỗi hệ, từ chối nếu khác bộ ca (`E@ evals/g7.go:125-147`), k ≥ 3 và lẻ (`:37`, `:169`), áp 7 luật, `Pass` = AND tất cả (`:247-251`).
6. `verdict` thêm lớp thứ ba: model giả, chạy khô, bộ chấm chưa đóng băng, sai tham số ⇒ mã 2 "CHẶN" dù luật tính ra ĐẠT; ĐẠT mã 0, trượt mã 1 (`E@ tenants/construction/win/g7run/main.go:150-168`). Lượt vô hiệu (đường tất định không ổn định, chạm trần ngân sách) làm `gatePass` sai (`:485-492`, `:545-556`).

**2c. Vết trên đường hỏi (runtime).** `/v1/ask` → `handle` → `traces.NewRecord` → `persist` (thử lại tối đa 3 lần cho lỗi hạ tầng, `E@ cmd/eais/server.go:328-342`) → `SaveDecision` (`:310`). Lưu vết hỏng thì **không giao câu**, trả lỗi không kèm trace_id (`:251-261`); lưu được mới đặt `X-Trace-Id` và trả (`:262-263`). `SaveDecision`: tenant phải khớp ngữ cảnh (`E@ platform/pgstore/vet.go:60-62`), `ON CONFLICT DO NOTHING`, cùng khoá khác nội dung ⇒ `FaultData`, không ghi đè (`:100-105`); vai ứng dụng chỉ có SELECT + INSERT (`:5-6`). `Replay` chạy lại từ bản ghi, cố ý tắt model để không tốn tiền, nên chỉ kiểm phần tất định (`E@ core/pipeline/ask.go:464-478`).

## 3. Đối chứng

| trục | dew + fantasy (C3) | EAIS |
|---|---|---|
| ai quyết "xong" | lệnh verify thoát 0 (`DW loop/loop.go:466`) | luật D5 + bộ đếm độc lập + điều kiện CHẶN |
| trần số bước trong một lượt | **không có**: `grep StepCountIs\|MaxSteps\|maxSteps` trong dew = 0 `[ĐO]`; hàm có sẵn ở `FT agent.go:37` mà không dùng. Biên thật: ngữ cảnh, tối đa 10 lần tóm tắt (`DW agent/agent.go:63`), phát hiện lặp | không có vòng agent nên không có khái niệm |
| trần cấp lệnh | `MaxRepairs` + `MaxDuration` (`loop.go:72-74`, kiểm trước mỗi lượt `:267-273`) | trần ngân sách 15 USD, `-budget` phải > 0 và ≤ trần (`main.go:77-78`, `:344-345`) |
| không đo được | `UNMEASURED` (`loop.go:209-212`) | không có chữ INCONCLUSIVE trong `evals/`, `win/`, `scripts/cong` `[ĐO]`; tương đương là mã 2 CHẶN, `mutate.sh` rc 5/6 (`E@ scripts/mutate.sh:15`) |
| nhánh nền | đo verify trước khi sửa; xanh sẵn là cảnh báo | RAG trần chạy cùng bộ ca |
| chống "sửa test cho xanh" | một câu trong prompt (`loop.go:457-459`, dùng ở `:466`, `:478`); grep `protect\|deny\|_test.go` trong `loop.go`, `cmd/loop.go` = 0 `[ĐO]` | chấm bằng code, giữ lại chạy một lần, đột biến |

Đúng/sai/đánh đổi: dew giữ vòng agent sát lõi, rẻ, nhưng "xong" chỉ đúng chừng nào verify đo đúng việc, và luật cấm sửa test chỉ là chữ (lớp mềm; `[SUY RA]` model có thể làm trái, chưa thử). EAIS không có agent nên không gặp bài "dừng đúng lúc", đổi lại đã trả giá rất kỹ cho bài "chấm đúng" (47 tệp đột biến `[ĐO]`, bộ giữ lại, ratchet). Hai nơi bù cho nhau: lò cần trần của EAIS (ngân sách + k lẻ) cộng vòng STALLED/NO_CHANGE của dew.

**Đối chứng 2: quy trình soát O2/O3/O4 là một ca thật của "người chấm khác người làm".** Đã giữ đúng khuôn: người soát không sửa (O2 ghi "không ghi tệp nào"; O3 trả danh sách "Tệp cần sửa" thay vì tự sửa), kết luận `KET-LUAN` ở dòng đầu, mọi dòng kèm lệnh.
- **Bắt được (tôi mở lại 3 điểm, cả 3 đúng):** `intents.yaml:5` có `knowledge_fallback` làm sai "0 pack bật" (O4); `cmd/chatbridge/README.md` dài 212 dòng làm sai "grep = 0" (O4); `23.090` nằm ở `0003_model_pricing.sql` chứ không ở `strategy.go` (O3, tôi thấy tệp SQL có chuỗi, chưa đọc dòng). Loại lỗi khó nhất chúng bắt được là lỗi **thiết kế/ý định** chứ không phải sai chữ: phiếu hỏi lộ đáp án (O3 C1), nhãn 📝 bị viết thành lời 🎙 (O3 C2), kết quả đo bị nói ngược (O2 C1), đề xuất xoá tệp mất nguồn (O2 C2). Số liệu của chúng: O2 75 khẳng định / 2 chặn; O3 74 dòng mẫu, 61 đúng / 7 chặn; O4 48 khẳng định / 3 chặn `[repo của O2-O4, chưa chạy lại]`.
- **Bỏ sót hoặc chưa chứng minh được (tôi tự thấy):**
  1. `00-DANH-MUC…:466` ghi "(B2, `[ĐỌC]`)" ở đầu mục và `[ĐO]` ở cuối cùng bullet, cho một dòng mã `g7.go:239-242`: nhãn tự mâu thuẫn, đúng loại lỗi O3 C7 đã nêu mà nó chỉ sửa 4 chỗ; các `[ĐO]` ở `:331`, `:388`, `:394` cũng gắn cho dòng mã (mới nghi cùng lớp; cách kiểm: hỏi tác giả có chạy lệnh nào ra con số đó không).
  2. O3 #59 xác nhận số dòng của luật McNemar tự ĐẠT, nhưng không hỏi luật đó đứng một mình hay bị AND với luật khác (mục 4, H1).
  3. O3 #61 xác nhận "0 lần trong CI" (đúng, tôi `git grep` lại = 0 `[ĐO]`) nhưng bỏ sót ý nặng hơn nằm ngay trong `mutate.sh:16-18` (mục 4, H5).
  4. Trong tệp, chỉ O2 có "Vòng 2"; O3 và O4 chỉ có KHONG-DAT `[ĐO] grep`. Tệp 00/02 được sửa lúc 18:57:43 sau O3 (18:50:46), tệp 01 lúc 19:00:20 sau O4 (18:57:22) `[ĐO ls --time-style]`. Tức là chỗ sửa của 00/01/02 chưa có phiên soát lại độc lập; chính `00:22` tự ghi "chưa qua soát độc lập" (trung thực).
  5. Người chấm không được đo: O2#45 ghi không lượt nào đặt `model` (kế thừa mặc định `[repo của O2]`) và O2-O4 không nhắc "lỗi cài sẵn" (`grep 'cài sẵn\|lỗi cài\|plant'` = 0 `[ĐO]`), dù chính `00-DANH-MUC…` mục 5.3 đề ra "đo người chấm bằng lỗi cài sẵn". Ba lượt đầu đều KHONG-DAT (3/3) nên không biết tỉ lệ dương tính giả; ở 3 điểm tôi mở lại, lập luận của chúng đứng được. Tôi cũng là model cùng họ với người viết: giới hạn của chính bản này.

## 4. Hỏng ở đâu, đo bằng gì

Thứ tự "vỡ trước" `[SUY RA]`: bộ chấm/bộ ca (rẻ nhất để hỏng, đắt nhất để phát hiện) → nhánh nền → cổng không đỏ được → vết → vòng agent.

**Đã chứng minh (có tệp:dòng)**
- **H1. McNemar tự ĐẠT khi dưới 10 cặp lệch** (`E@ evals/g7.go:239-242`, ngưỡng `:44`, `:314`). Comment `:235` cho thấy cố ý ("ghi giới hạn, không chặn"). `v.Pass` là AND 7 luật (`:247-251`) và luật `lead` đòi ≥ 4 lớp, mỗi lớp ≥ 12 ca và hơn ≥ 20 điểm (`:38-42`, `:84`, `:158`), tức mỗi lớp chênh ≥ 3 ca (12×20% = 2,4). `[SUY RA]` Vì vậy PASS không-có-ý-nghĩa khó chạm tới nhưng KHÔNG được ép bằng luật nào: số lệch theo đa số từng ca (`:298`) khác số chênh theo trung vị lượt (`:156`). Ảnh hưởng tới các báo cáo trước: B2:344 và `00:466` nói "lỗ hổng cổng" mạnh hơn mã cho phép. Phép phá: đổi `:314` `n >= G7McNemarMinDiscordant` thành `n >= 1`, test `TestCompareG7McNemar` phải đỏ (B2:337, `[repo]`, tôi chưa chạy).
- **H2. Nhánh nền thành hình nộm.** Chính comment của repo ghi baseline top-3 chỉ chứa chuỗi đáp án ở 10/60 ca, top-10 ở 43/60 `[repo]`, nên đặt `DefaultTopK = 10` (`E@ evals/baseline/baseline.go:24-32`). Bẫy: baseline luôn là truy hồi từ khoá (`:69` không gắn Semantic, B2:163 `[repo]`), nên nếu EAIS bật lai thì hai bên khác truy hồi. Cách kiểm: `grep -n Semantic tenants/construction/win evals/baseline` (B2:163 ghi không có chỗ gắn).
- **H3. Bộ chấm bị phá.** 170 đòn trong `evals/testdata/g7-tan-cong.json` `[ĐO grep '"id"']`; tài liệu ghi 109 sai-mà-ĐẠT + 24 đúng-mà-TRƯỢT (`E@ docs/bao-cao/2026-10-21-overnight.md:73` `[repo]`); ratchet `g7-tan-cong-lech.txt` còn 118 dòng không-chú-thích `[ĐO]` (con số 122 của tài liệu là lúc đầu). Hệ quả đang có hiệu lực: `scorerFrozen = false` (`g7run/main.go:71`) ⇒ G7 luôn CHẶN (`:158-159`); test chỉ đường ĐẠT khi đủ điều kiện ở `g7run_test.go:1130-1134`.
- **H4. `rc=0` ≠ đúng.** `chay-giu-lai.sh:22` (0 = chạy hoàn tất kể cả ca trượt); lượt hỏng hạ tầng mới được chạy lại (`:14-16`).
- **H5. Cổng đột biến không ép được.** `ci.yml` không có `mutate` hay `dot-bien` (`git grep -c` rỗng `[ĐO]`; CI chỉ có go vet, gofmt, test có PG, cổng SKIP, cổng WIN theo tên, smoke: `ci.yml:67-105`). Có 47 tệp `scripts/dot-bien*` `[ĐO ls-tree]`. Chính `mutate.sh:16-18` nói chỉ 3 danh mục đếm kết cục và thoát khác 0; còn lại "in rc từng dòng và thoát 0 dù có dòng rc=5 (nền đỏ)". `[ĐỌC]` Nền xanh là điều kiện (`:8-9`; rc 5 = nền đỏ, rc 6 = đỏ sai chỗ, `:15`): tốt, nhưng mã thoát tổng của đa số danh mục không phải cổng. `so-than` (đổi kỳ vọng mà giữ tên test) chỉ chạy khi đặt `CONG_MOC`, và CI không đặt (`scripts/cong/cong.sh:32-37`).
- **H6. "Không vết không giao" không đồng đều.** `/v1/ask` giữ câu (`server.go:259`); `/v1/commands` vẫn giao kết quả, chỉ bỏ `trace_id` (`:419-424`; lệnh đã có tác dụng phụ, A2:32 đã ghi). `/v1/evidence` ở `w-prov` (chưa commit) chỉ ghi một dòng log, có comment `shortcut:` "không có vết P8" (`w-prov/cmd/eais/server.go:282-286`, `:321`). Bộ đếm `TraceSaveFailed` chỉ được in một lần lúc tắt tiến trình (`E@ cmd/eais/main.go:259`); `[ĐO grep]` ngoài test và danh mục đột biến không thấy chỗ đọc nào khác ⇒ trong lúc chạy, "mất vết" không có ai nhìn thấy (`[SUY RA]`, còn `/healthz` chưa đọc). Không có DELETE nên chưa có chính sách lưu giữ (`vet.go:23`).
- **H7. Vòng agent dew.** Lặp A,B,A,B…: cửa sổ 10, ngưỡng "hơn 5" (`DW agent/loop_detection.go:12-13`, `:33`), mỗi chữ ký đúng 5 lần ⇒ không bị bắt, và chưa đủ 10 bước thì không xét (`:20-22`) `[SUY RA, tính từ mã; chưa chạy]`.

**Mới nghi (kèm cách kiểm)**
- Agent sửa tệp test/verify rồi `GREEN`: cách kiểm = cho lượt agent làm đúng việc đó trong repo thử và đọc `stop_reason`; kỳ vọng hiện tại: GREEN (không có chốt máy nào trong `loop.go`).
- `ci.yml:94-95` cổng WIN theo tên "bộ rỗng ⇒ đỏ" (comment `:92-93`): chưa mở `winreport/cong` để thấy phép đếm tên > 0.

## 5. Vì sao vòng ngoài kế tiếp (V4) phải tồn tại

Bằng chứng V3 chỉ đúng trên **bộ ca đã chọn**, với **ngưỡng đã chọn**, trên **tiền đã tiêu**. Ba thứ đó không tự đúng: (1) ai ký "độ chính xác chấp nhận được": G7 cần ≥ 100 ca mỗi lớp ≥ 5 ca và đã có hợp đồng ngân sách (`main.go:77-78`), nhưng quyết định ngưỡng là của chủ dự án; (2) dữ liệu vết là dữ liệu khách: tenant, RLS, retention, che bí mật (`vet.go:3-23`); (3) chi phí kiểm chứng tự nó thành bài toán: k ≥ 3 lượt × 2 hệ × bộ ca, kèm trần 15 USD. Thêm nữa, mỗi cổng mới lại cần được chứng minh là đỏ được (mục 7). V4 là nơi "lõi tất định, rìa xác suất" và "cổng năng lực mặc định đóng" (`E@ CLAUDE.md:853-855`) quyết cái gì được mở.

## 6. Mindset gắn với vòng

- LT 🎙 "an eval is essentially like a unit test for an agent" (`LW lauren-tan/docs/06-evals-brainmaxxing-va-noodle.md:11`).
- LT 🎙 "when you don't have a verification skill, YOU are the verifier" (`LW lauren-tan/docs/02-verification-va-feature-map.md:18`): vòng ngoài của dew là cách tự động hoá chính vai đó.
- LT 🎙 "agents can actually tell and when they do they change their behavior" (`LW …/06-evals-brainmaxxing-va-noodle.md:19`): chấm theo tên thư mục/cách đặt ca có thể bị model đoán ra.
- LT 🎙 "when I looked at the actual tool calls" (`LW …/01-duong-cong-tin-cay-va-vai-tro-moi.md:28`): đọc lời gọi thật, không đọc lời kể.
- QIT 🎙 "những cái bài kiểm tra trong cái lúc mà anh em đi học" (`LW quan-it/docs/02-bon-van-de-loi.md:59`): benchmark khác bài toán thật; đó là lý do cần bộ ca của chính khách.
- EAIS (`CLAUDE.md` của repo): gate mới chưa từng fail thì tạo negative case (`:46-48`); "Người chấm ≠ người làm" (`:54-56`); capability "mặc định ĐÓNG nếu chưa có evidence" (`:855`); không dùng LLM-as-judge làm bằng chứng duy nhất khi có đo tất định (`:993`).
- TD: không có nguồn trong `learning-with@19b49fe` (`git grep -w TD` rỗng `[ĐO]`), nên không gắn.

## 7. Năm câu suy luận ngược

1. **Nếu model hoàn hảo, V3 còn cần không?** Vòng sửa-lặp (`MAX_REPAIRS`, `STALLED`) bớt việc, nhưng "xong" là định nghĩa của con người nên verify vẫn cần; vết và bộ ca cũng vậy vì chúng là thứ người ngoài kiểm. Vòng đo nền và bộ giữ lại càng cần, vì hệ hoàn hảo càng khó thấy sai. `[SUY RA]`; nguồn: `loop.go:199-202`, `chay-giu-lai.sh:11-24`.
2. **Bỏ nhánh nền thì vỡ gì?** Điểm EAIS không còn nghĩa so sánh; repo tự ghi "nếu RAG trần làm tốt ngang EAIS thì luận đề sai" (`baseline.go:6-7`). Ngược lại, nhánh nền yếu giả (top-3) còn tệ hơn không có (`:24-31`).
3. **Bỏ trần và phát hiện lặp thì sao?** Mất cả hai đầu: tiền và thời gian không có giới hạn ở tầng lượt. dew chỉ còn trần mềm (ngữ cảnh, 10 lần tóm tắt `agent.go:63`) và `MaxDuration` ở tầng lệnh (`loop.go:267-273`); mẫu A,B lọt (H7). Trần bước của lò phải do mình đặt. Nguồn: C3:138, `FT agent.go:37`.
4. **Người chấm = người làm (cùng phiên, có quyền Edit) thì sao?** Đúng kiểu hỏng "tự chấm bài": sửa test cho xanh. dew chỉ chặn bằng một câu chữ (`loop.go:457-459`); EAIS chặn bằng máy: kỳ vọng nhị phân (`runner.go:45-47`), bộ đếm viết tay không lấy từ pack (`main.go:194-196`), giữ lại chạy một lần (`chay-giu-lai.sh:14`), tấn công bộ chấm (H3). Thiên vị tự ưu ái của model chấm là R1 5.3 (`arXiv 2404.13076`, mở rộng sang cùng họ model là `[SUY RA]`).
5. **Lưu vết hỏng mà vẫn giao thì sao?** Lượt đã giao nhưng không tái hiện được. EAIS chọn từ chối câu ở `/v1/ask` (`server.go:259`) và chấp nhận lệch ở lệnh vì tác dụng phụ đã xảy ra (`:419-424`). Hệ quả: chỉ tiêu "mọi lượt có vết" chỉ đúng cho lượt hỏi đã xác thực (`vet.go:19-21`); lượt lệnh và lượt `evidence` phải đếm riêng, và bộ đếm hiện chỉ in lúc tắt (H6).

## 8. Chưa kiểm / không chắc

- Không chạy bất kỳ test, đột biến hay lệnh `go` nào: mọi "test X phải đỏ" (kể cả B2:336-344) là `[repo]`/dự đoán.
- Chưa mở `winreport/cong`, `winrun.go:235` (người gọi `Replay`), `g7run/evidence.go` (manifest băm), thân các `traces/*_test.go`, `scripts/dot-bien/*.sh` (47 tệp, chỉ đếm).
- H1: nhận định "khó chạm" là `[SUY RA]`; chưa dựng ví dụ số liệu để thử hai cách đếm (trung vị lượt vs đa số ca) lệch nhau đến đâu.
- Số 133/170, 109/24, "10/60, 43/60" là `[repo]`; chỉ đếm lại được 170 đòn và 118 dòng ratchet.
- `w-prov` chưa commit nên dòng `w-prov/cmd/eais/server.go:282-286` có thể đổi; chưa xác nhận bot thật đang chạy bản đó.
- dew: chưa kiểm cơ chế `permission` có chặn việc ghi vào tệp test trong lúc chạy `dew loop` hay không (có thể bù cho việc `loop.go` không có chốt); chưa xem `/healthz` của EAIS có lộ bộ đếm hay không.
- Không mở lại các nguồn ngoài của R1 (5.1-5.4); không kiểm tính đúng của tên/ngày bài báo.
- Phần "O2/O3/O4 bắt được/bỏ sót": chỉ đối chiếu 3 điểm bắt được và 5 điểm bỏ sót ở trên; chưa đối chiếu hết 75+74+48 dòng của chúng, nên "bỏ sót" là mẫu chứ không phải tỉ lệ.
