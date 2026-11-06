KET-LUAN: KHONG-DAT

**Tóm tắt.** Có 1 lỗi CHẶN: L5.2 và L5.3 không có nguồn điểm để làm như đề đã viết. Bảng §7 ghi "có" ở ít nhất 12 dòng mà thực tế chỉ là MỘT PHẦN. 8 ID còn THIẾU mà vẫn luyện được trong ràng buộc đã chốt: 2.7, 3.0, 3.5, 6.5, 6.6, cộng dịch vụ chậm, chữ rời máy và hooks. 04 không có chữ "ragbot" nào, dù 00 §E nói lộ trình được dựng để chữa đúng các lỗi đó.

**Lệnh đã chạy (chỉ đọc):**
- `cat -n 04-ROADMAP-LAB.md`; Read `00` dòng 40–761 và `03` toàn tệp.
- `sed -n 118,176p B1…`; `sed -n 169,253p B2…`; `sed -n 130,215p B3…`; `sed -n 136,181p B4…`; `sed -n 229,260p O1…`; `sed -n 30,80p 02…`.
- `grep -n "<từ>" 04-ROADMAP-LAB.md` với các từ: ragbot | A4-L | cổng | hook | chunk/cắt | cache | timeout/chậm | hoà | bí mật | ratchet | độ tin | các ID | tiền.
- `grep -n 'L[0-9]' A4-ha-tang-ai.md`; `sed -n 79,100p subllm/README.md`; mục 9 của `subllm/docs/tich-hop-ung-dung.md`.

### A. Phủ theo ID của `00` (tính "luyện" = có đề + đoán + phép phá chạm đúng cơ chế)
| ID | Bài thật sự luyện (04:dòng) | TT | Thiếu gì (nguồn) |
|---|---|---|---|
| 0.1 | L0.1: đoán (04:105), đọc usage (04:101) | MỘT PHẦN | Không phép phá nào chạm token [ĐỌC] |
| 0.2 | L0.1 (04:102,106,112) | MỘT PHẦN | Phá 3 chỉ lộ "field bị bỏ qua". Không tách được ý "temp 0 vẫn không tất định" (00:82) vì subllm bỏ temperature [SUY RA] |
| 0.3 | L1.2 nhánh A (04:161,164) | MỘT PHẦN | Không có phép phá dời đáp án vào giữa ngữ cảnh (00:87-90) |
| 0.4 | L1.3, 6 ca không có đáp án (04:179,183) | MỘT PHẦN | 04 không trỏ tới 0.4. "Model mạnh hơn không thay được bước kiểm" (00:103) không bài nào chạy |
| 0.5, 3.4 | L6.3 đóng (04:375) | THIẾU (do ràng buộc) | Chấp nhận |
| 0.6 | Nhánh nền L1.1/L5.1; model nhỏ/lớn ở L5.3 | MỘT PHẦN | Không chạm embed, rerank, decision |
| 1.1, 1.3, 1.5 | L0.1 phá 1; L1.1 phá 2; pass^5 ở L1.2 + L0.2 phá 5 | CÓ | |
| 1.2 | L0.1 phá 2 | CÓ | Bẫy timeout và thử lại (00:148-154) chưa có, xem 03#16 |
| 1.4 | L1.3, L4.2 | CÓ | Prompt cache: subllm không lộ ra, chấp nhận |
| 2.1, 2.2, 2.3, 2.6 | L2.1, L3.1, L2.3, L2.2 | CÓ | |
| 2.4 | L4.1, L4.2 | CÓ | Thiếu bẫy env lọt sang tiến trình con và bẫy Instructions vào system prompt (00:228). Phá "client lạ" chạy qua stdio nhưng không nói danh tính lấy ở đâu (04:278) [SUY RA, nghi] |
| 2.5 | Buổi 0, L4.2, Buổi 3, L7.2 | MỘT PHẦN | Hooks fail-open (00:243-251): grep "hook" trong 04 = 0 |
| 2.7 | Chỉ có ở dòng Đáp án L3.1 (04:254) | THIẾU | 00:282 trỏ "A4-L3", bài này không nằm trong 20 bài |
| 3.0 | — | THIẾU | 00:291-301 |
| 3.2 | L6.1 phần 0, chỉ phần nạp (04:355-358) | MỘT PHẦN | 40 "đoạn" đã cắt sẵn (04:346), không có bài cắt đoạn. 00:306 trỏ A4-L10, không có trong 04 |
| 3.3 | L6.1 | MỘT PHẦN | Có đề và đoán, không có phép phá chạm BM25. Thiếu `ts_rank_cd` (00:326) |
| 3.5 | — | THIẾU | RRF không cần embedding (gộp BM25 với grep) |
| 3.6, 3.7, 3.10 | L6.1, L6.2, L7.1 | CÓ | |
| 3.8 | Recall@3 ở L6.1, L6.2 | MỘT PHẦN | Không có phép phá "chấm trên ngữ cảnh vàng" (00:378). 00:376 trỏ A4-L9, không có trong 04 |
| 3.9 | L6.1 + L6.2 | MỘT PHẦN | Không có bảng cứu/hỏng theo từng câu (00:391) |
| 4.1 | L5.1 | CÓ | |
| 4.2 | L5.1 nhánh C = INCONCLUSIVE (04:306) | THIẾU | Xem P1 |
| 4.3, 4.4 | L5.2, L5.3 | nghi CHẶN | Không có nguồn điểm (P1) |
| 4.5 | L5.1: cổng ghi trước + phá 2 | MỘT PHẦN | Chưa luyện: "lỗi thật nằm ở quyền + tìm tài liệu" và "phán quyết mong manh ±1 câu" (00:470-473) |
| 5.1, 5.3–5.6 | L0.2, L7.2, L7.3, L3.2, phép phá ở mọi bài | CÓ | |
| 5.2 | L7.1, mục "Thêm" (04:387-390) | MỘT PHẦN | Không đoán, không phá. Luật McNemar tự ĐẠT khi < 10 cặp lệch (00:500) |
| 6.1 | Nhánh nền; L5.2 phá 2 | MỘT PHẦN | "Chậm nguy hơn chết" và "không giữ giao dịch khi gọi AI" (00:546-547): 0 phép phá |
| 6.2 | L5.3 | MỘT PHẦN | Phá chỉ chạm routing, không chạm cách ghi tiền (lỗ 3, 03:258-266). 04 không nói giá lấy từ đâu |
| 6.3, 6.4 | Thêm AST ở L5.3, Buổi 0; L2.2, L2.3, L6.1 | CÓ | |
| 6.5 | — | THIẾU | Không bài nào lắp S0→S10 (00:582-588) |
| 6.6 | — | THIẾU | 00:590-598 |
| T7 | Dòng Mindset, đoán, nhánh nền | MỘT PHẦN | Chưa luyện: góp ý (2) và (3) của TD, luật "điều tra chỉ đọc trước khi sửa" (00:616-619) |
| T8 | L8 đóng | THIẾU, đúng thiết kế | |

### B. Luồng EAIS
| Luồng (nguồn) | Bài | TT / thiếu gì |
|---|---|---|
| S0 (B1:124) | L2.3 Thêm (04:236) | MỘT PHẦN: chỉ có ca thân request mang tenant |
| S1, S2, S6 answerMetric, S5+ confirmClaims | L2.3, L1.1, L1.2, L1.2 Thêm | CÓ |
| S3 | L1.2 Thêm | CÓ. Thiếu ca > 1 ứng viên ⇒ hỏi lại |
| S4 (B1:128) | L5.1, rewrite ở L1.3 | MỘT PHẦN: dò chỉ mục (chính là "luật 23/30", 00:472) không được luyện, vì L5 đi trước L6 |
| S5 (B1:130) | L5.1 | MỘT PHẦN: L5.1 không có quyền. "lineage lỗi ⇒ không cho qua": 0 phép phá |
| S7 | L1.3, L6.2 | MỘT PHẦN: không có trần token đầu vào (03:48) |
| S8 + lùi, vai ANSWER (B1:145) | L6.2 (a) | MỘT PHẦN: (a) chỉ là một người giải riêng, không phải đường lùi khi model lỗi |
| S9 | L1.2, L6.2 | CÓ. Thiếu phép phá lỗ 1(b) (03:242) |
| S10 | L3.2 | MỘT PHẦN: L3.2 không có PG, nên không luyện vết lưu bền / không ghi đè |
| Vai REWRITE (B1:144) | L1.3 | MỘT PHẦN: không có bước lọc chuỗi giống bí mật trước khi gửi |
| EMBED, RERANK, DECIDE; đường lai H1–H14 (B2:211+) | L6.3, L5.1 C | THIẾU (do ràng buộc). Riêng H7–H9 (RRF) làm được không cần nhúng |
| TypedClaims [w-prov] (B1 §3.3) | — | THIẾU. CÓ THỂ bỏ qua vì chưa commit |
| B2 §3.1 S2→S5 | L1.1, L1.2, L5.1 | CÓ |
| B2 §3.2 bước 3, 4, 8 | L6.1 | CÓ |
| B2 bước 5: IDF chỉ tính trên đoạn thấy được (B2:199) | — | THIẾU |
| B2 bước 9: hoà tất định, thông báo phiên bản (B2:205) | — | THIẾU |
| B2 §3.3 G6/G7: không lớp nào thua, cổng mù (B2:244-248) | L0.2, L7.1 | MỘT PHẦN |
| B3 §3.1–3.4: serve/BYPASSRLS, vết trước khi giao, lệnh, nạp | L2.2, L3.2, L2.2, L6.1 phần 0 | CÓ |
| B3 §3.5 Migrate + Ready (B3:152, 196-213) | — | THIẾU, không có dòng nào trong §7.4 |
| B3 §3.6 HTTP | Đã loại, có lý do (04:520) | Chấp nhận |
| B4 §3.3: WIN sinh thế giới tất định + ratchet (B4:176-180) | — | THIẾU, không có dòng nào trong §7.4 |

**03 §1, 18 giới hạn:**
- CÓ: #1, #3, #4, #5, #9, #13, #14, #15.
- MỘT PHẦN:
  - #2: trần token;
  - #6: phá (b);
  - #7 và #18: "chữ rời máy" là THIẾU; riêng "năng lực nào tồn tại" ở #18 thì CÓ qua AST ở L5.3;
  - #8: ai sinh khoá (03:277);
  - #10: fail-closed;
  - #11: ngưỡng biết im chọn trên bộ nào;
  - #17: ghi tiền.
- Nghi CHẶN: #12 (P1).
- THIẾU: #16. 03:62 ghi bài L0.1 và L5.3, nhưng grep "timeout|chậm" trong 04 chỉ ra 04:30 và 04:277, không có phép phá nào.

### C. Danh sách chủ dự án
| Nhóm | Mục | TT | Ghi chú |
|---|---|---|---|
| Slide | AI model, Tools | CÓ | |
| Slide | Router | CÓ | Phụ thuộc P1 |
| Slide | MCPs | CÓ | Thiếu bẫy |
| Slide | RAG | MỘT PHẦN | |
| Slide | Skills | MỘT PHẦN | Không có đoán (04:291-294) |
| Slide | Recursive training | THIẾU, đóng | Nghĩa chưa rõ vì slide là 📝 |
| 5 năng lực | #1 Engineering Mindset | MỘT PHẦN | |
| 5 năng lực | #2 Spec & Context, #4 Verification | CÓ | |
| 5 năng lực | #3 Agentic Workflow & Harness | MỘT PHẦN | Thiếu hooks |
| 5 năng lực | #5 Learning & CI | MỘT PHẦN | |
| 7 chủ đề | Agent Verification, Evidence-based, Agentic RAG | CÓ | |
| 7 chủ đề | Deterministic tool execution | CÓ | Riêng "ai sinh khoá" mới MỘT PHẦN |
| 7 chủ đề | Specialized model routing | CÓ | Phụ thuộc P1 |
| 7 chủ đề | Retrieval engineering, Compute-aware | MỘT PHẦN | |
| — | Jev | THIẾU | |

### D. Chỗ §7 của 04 nói CÓ nhưng thực tế chưa đủ
| Chỗ trong §7 | Thực tế |
|---|---|
| 04:464 RAG; 04:465 Skills; 04:485 Retrieval | MỘT PHẦN |
| 04:472 "cổng ghi sẵn ở **mọi** bài" | Chỉ L5.1 có (04:300-311). Khuôn chung ở 04:85 chỉ ghi Đoán, không ghi cổng [ĐỌC] |
| 04:476 "Buổi 5 hồi cứu" | Chỉ có ở tuần 1 (04:433). Không có ratchet |
| 04:487 "cột tiền / ms từ L0.2" | Đặc tả L0.2 (04:122-130) không có cột tiền hay ms [ĐỌC] |
| 04:484 routing | Treo vì P1 |
| 04:499 S4, 500 S5, 502 S7, 503 S8, 505 S10, 513 Usage — đều ghi "có" | MỘT PHẦN. 515 McNemar ghi "bổ sung" nhưng không có phép phá |
| Dòng còn thiếu trong §7.4 | Ready/migrate, WIN/ratchet, 4 vai khi lỗi, trần giờ (03#16), chữ rời máy (03#18) |
| Trường "Bài:" của 00 | Trỏ tới A4-L0/L2/L3/L6/L7/L9/L10 (00:201,282,306,376,425; A4:126-139). Các bài này không có trong 04 |

### E. Đề xuất, xếp theo mức quan trọng với người mới
**P1 — CHẶN** [ĐỌC 04:305-306,316; O1:243]. O1 lấy điểm từ nhánh C (logprob). 04 bỏ nhánh C nhưng L5.2 vẫn dùng "điểm của B", mà B chỉ trả nhãn.
- Sửa ở L5.1 B: điểm = số lần ra nhãn đa số / 5. Thêm trường `tin` tự khai trong JSON để so.
- Phá ở L5.2: dùng `tin` tự khai làm điểm. Bảng ba vùng trên nửa kiểm phải đếm số câu "cho qua" mà sai; `kiem` không in cột này thì đỏ.
- Sửa này nâng 4.2 và Jev lên MỘT PHẦN.
- CÓ THỂ thêm: đảo thứ tự 4 nhãn trong prompt, rồi đếm số câu lật (permutations, 00:420).

**P2 — NÊN, L6.1 phần 0 (3.2, ragbot lỗi 2 và 8).**
- Đề: cho 5 tài liệu dài (có bảng lặp header, có fence ``` không đóng); anh tự viết bộ cắt đoạn.
- Phá:
  - cắt cố định theo số từ → ca hỏi về cột bảng phải đỏ;
  - fence nuốt phần sau → độ phủ tính trên tài liệu gốc phải đỏ.

**P3 — NÊN, L6.1 (3.5, ragbot lỗi 7, B2:205).**
- Đề: gộp BM25 và grep bằng RRF k=60, phá hoà theo (mã tài liệu, dòng).
- Phá:
  - dùng chung một ngưỡng cho điểm RRF và điểm BM25 → 8 ca không đáp án phải đỏ;
  - bỏ luật phá hoà, lấy thứ tự từ map của Go → 10 lần chạy ra hơn một thứ tự thì đỏ.

**P4 — NÊN, L0.1 (03#16, 6.1, bẫy của 1.2).**
- Đề: dựng server giả bằng `httptest`, trả chậm 61 s; trần tổng (kể cả thử lại) đọc từ `.env`.
- Đoán: thực tế phải chờ bao lâu.
- Phá: timeout 60 s × 2 lần thử lại mà không có trần tổng → test đo thời gian chờ phải đỏ.
- Trả lại chữ "timeout" vào phá 2 của L5.2 như O1:247 đã có.

**P5 — NÊN, L2.3 Thêm (03#7 và #18; đây cũng là ràng buộc của chính anh).**
- Đề: `core/llm.Call` là cửa duy nhất ra subllm và từ chối gửi chuỗi giống khoá.
- Phá: tắt bộ lọc → chuỗi lọt vào body gửi đi (đọc log của server giả) thì đỏ.

**P6 — NÊN, L3.1 (2.7).**
- Đề: mỗi lời gọi tool có đúng một kết quả; `finish_reason` khác stop thì không chạy tool.
- Phá:
  - JSON tool bị cụt (kiểu B, `max_tokens` nhỏ) mà host vẫn chạy → đỏ;
  - host tự sửa args hỏng của `open_ticket` → đỏ.

**P7 — NÊN, L7.3 (03:277 và 00:547).**
- Phá:
  - để agent tự sinh khoá chống trùng rồi thử lại 3 lần → ra hơn 1 phiếu thì đỏ;
  - mở BEGIN rồi mới gọi model chậm → đếm được `idle in transaction` > 0 thì đỏ.

**P8 — NÊN, L6.2 (3.0).**
- Đề: nhánh (c) nhét trọn 40 đoạn của đúng tenant/vai vào ngữ cảnh.
- Đoán: điểm hoà vốn.
- Phá: nhét cả 2 tenant → ca âm về quyền phải đỏ.

**P9 — NÊN, L6.2, thêm phá 3 và 4 (3.8, 03:242).**
- Phá 3: khi thiếu đoạn truy hồi, bộ chấm lùi về đoạn vàng → `kiem` phải ra 2, không ra PASS.
- Phá 4: ý dẫn đoạn B mà mang số của đoạn A → đỏ.

**P10 — NÊN, L7.1 (6.5).**
- Đề: nhánh nền = đường hỏi lắp từ L1.1 → L1.2 → L5.1 → L6.1 → L6.2 → L3.2; vẽ lại S0→S10 không nhìn tài liệu.
- Phá: đặt bước quyền sau truy hồi → ca âm phải đỏ.

**P11 — NÊN.**
- L6.1 (S5, ragbot lỗi 10): tệp ACL không đọc được mà Retrieve vẫn trả đoạn → đỏ.
- L6.2 (S8): subllm tắt hoặc trả sai khuôn → phải ra trích nguyên văn có nhãn dự phòng; ra 5xx thì đỏ.

**P12 — NÊN, Buổi 0 bước 3 (2.5).**
- Đề: thêm một hook chặn ghi vào `core/`.
- Phá: cho hook thoát bằng mã lạ hoặc quá hạn, xem lệnh ghi còn chạy không. Hành vi phải đo trên bản Claude Code đang cài [SUY RA].

**P13 — NÊN, L0.2 (năng lực #5, 3.9, ratchet của B4).**
- Đề: `kiem` giữ `passing.txt` và in bảng cứu/hỏng theo từng câu.
- Phá: tổng điểm tăng nhưng hỏng một ca cũ → phải ra 1.

**P14 — NÊN, L5.3 (6.2).**
- Đề: tiền = token × giá ghi tay trong `.env`. subllm dùng gói thuê bao (README:23) nên không trả giá.
- Phá: ghi cả lượt cascade dưới một tên model → số liệu lệch với số request server giả đếm được thì đỏ.

**P15 — NÊN.**
- L7.1 (5.2): bộ giữ lại có < 10 cặp lệch → `kiem` ra 2; chạy bộ giữ lại lần 2 → `kiem` từ chối.
- §4 khuôn chung (năng lực #1): commit cổng quyết định cùng với Đoán; sửa cổng sau run đầu → đỏ.

**CÓ THỂ:**
- 0.3 (L1.2): dời dòng "Máy 03" lên đầu / giữa / cuối sổ rồi đo.
- 0.4 (L5.3): chạy L1.2 nhánh A bằng model lớn.
- 3.3: phá đặt b=0 (bỏ chuẩn hoá độ dài).
- 3.4: pgvector lọc sau khi quét chỉ mục. Làm được bằng vector ngẫu nhiên, nhưng cần image có pgvector, phải hỏi trước.
- B2 bước 5: tính IDF trên toàn kho.
- L2.2: bảng mới quên RLS FORCE → chương trình phải từ chối khởi động; bảng vết chỉ GRANT SELECT, INSERT.
- 6.6: thêm trường người ký vào bộ ca, thiếu thì `kiem` ra 2.
- Skills: thêm một dòng đoán.
- 4.5: tính khoảng cách ±1 câu tới cổng.
- Sửa trường "Bài: A4-L*" trong 00.

### F. Chưa kiểm được
- Chưa mở mã EAIS (`git show f24c0e9`); mọi `tệp:dòng` EAIS lấy theo B1–B4 và 03.
- Chưa mở learning-with, C1–C5, D0–D4, R1, O2–O5, toàn bộ 01.
- Chưa xem usage của subllm có trường cache không.
- Chưa kiểm cách hook của bản Claude Code đang cài xử lý mã thoát lạ.
- Chưa kiểm subllm có đủ hai model nhỏ/lớn cho L5.3 không.
- Mọi "phải đỏ" ở trên là [CHƯA CHẠY].

Không chạy mã, không mở `holdout*` hay `.env*`.
Rủi ro: nếu không sửa P1, anh sẽ kẹt ở L5.2, và L5.3 kẹt theo vì cascade cần điểm của bước trước.
