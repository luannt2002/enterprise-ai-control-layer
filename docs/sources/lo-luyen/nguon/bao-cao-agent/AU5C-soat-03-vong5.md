KET-LUAN: DAT

Độ phủ: đọc lại đủ 7 dòng đã sửa (03:8, 129, 160, 224, 255, 308, 312) và kiểm 5/5 mục NEW-1…NEW-5 trên bản hiện tại (313 dòng). Mở lại 6 chỗ nguồn: `dew@1cc4a08d` `internal/hooks/runner.go:220-253`, `internal/hooks/hooks.go:23`, `internal/agent/loop_detection.go:11-39`, `internal/agent/agent.go:1458-1505` (đã đọc ở vòng trước, không đổi), w-prov `cmd/eais/server.go:287`, và danh mục `bao-cao-agent/`.

| mục | kết quả | bằng chứng |
|---|---|---|
| NEW-1 (03:160) | ĐÚNG | `loop_detection.go:12-13` đặt cửa sổ 10 và `maxRepeats` 5. Hàm xét `counts[sig] > maxRepeats`, tức từ lần thứ 6. `sig` là băm của cặp lời gọi tool và kết quả. Câu mới "10 bước gần nhất… cặp (lời gọi tool + kết quả) lặp quá 5 lần, tức từ lần thứ 6" khớp. `MAX_REPAIRS` ở `loop.go:41`, `TIMEOUT` ở `loop.go:43`. |
| NEW-2 (03:129, 255) | ĐÚNG | `runner.go:223` là `case 2` chặn lời gọi. `:233` là `case HaltExitCode` dừng cả lượt, và `hooks.go:23` đặt `HaltExitCode = 49`. `:244-253` là `default`, trả `DecisionNone`. Các dải `:223-232`, `:233-243`, `:244-253`, `:223-253` đều đúng. Phép phá (b) vẫn đúng với `exit 1`. |
| NEW-3 (03:308) | ĐÚNG | Danh sách 7 chỗ nay có `runner.go:223-253` và `loop.go:41,43`, đủ với các dải mà thân bài dùng. |
| NEW-4 (03:224, 312) | ĐÚNG | `w-prov/cmd/eais/server.go:287` là hàm `evidence`. Đoạn 287-322 chỉ ghi log rồi trả JSON, không lưu vết (đã mở ở vòng trước). 03:312 không còn liệt kê `/v1/evidence` là chưa đọc, nên hết mâu thuẫn với 03:224. |
| NEW-5 (03:8) | ĐÚNG | Dòng trạng thái ghi vòng 1–3 KHONG-DAT, vòng 4 KHONG-DAT (2 cụm, đã sửa). Trỏ `bao-cao-agent/AU5C-*`; thư mục có `AU5C-soat-03-vong3.md` và `AU5C-soat-03-vong4.md`. |

Lỗi chặn: không còn.

Lỗi nhỏ mới do lượt sửa: không phát hiện. Không có dẫn nguồn mới lệch dòng. Không có chỗ nào gán 📝, 🎬, 💡 thành "QIT nói". Không có phép phá nào bị đổi theo hướng không còn đỏ hoặc lọt.

Không kiểm được (giữ nguyên từ vòng trước):
- số 80/1.000 và spec MCP, vì không mở web;
- phép phá dew (b), (c), vì cần chạy dew với model thật;
- thân `TestBound`;
- phần `answer`, `so1`, `routeStep.ts` ngoài các điểm đã kiểm;
- ghi chú F14, thuộc thư mục `notes/` bị cấm.

Tôi chỉ đọc (`git show`, `cat`, `sed`, `grep`, `ls`). Không sửa tệp, không gọi mạng, không mở `.env*` hay `holdout*`.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/03-BAN-CHAT-TU-LOI-RA-NGOAI.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
