---
name: do-bang-runtime-dich
description: "Đo hành vi regex/parse/tách từ bằng đúng runtime của code đích (vd Python re), không bằng grep -P: ở locale C, \\b và \\w của grep hiểu theo byte nên sai với chữ tiếng Việt có dấu. 23/11/2026 đã kết luận sai vì vậy."
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-23T06:30:00.000Z
---

Muốn biết một regex, parser hay bộ tách từ của dự án xử lý chuỗi thế nào thì chạy **đúng mã đó, trên đúng runtime đó**. Có ba cách, đã dùng được: đọc pattern từ tệp nguồn bằng `ast`, rồi chạy bằng `re`; tách đúng một hàm bằng `ast` rồi `exec`; hoặc giả lập (stub) các gói nặng để import được module. Không chép tay pattern, và không thử bằng `grep -P`.

**Why:** Ngày 23/11/2026, khi phân tích repo C-1 (AdapChunk), tôi thử phần đầu regex thực thể `[a-zA-Z]+\s+[0-9]` bằng `LC_ALL=C grep -oP`. Kết quả "Điều 5" khớp "u 5", nên tôi kết luận "kênh thưởng bật hay không tuỳ chữ cái cuối của từ". Kết luận đó sai.
- Ở chế độ byte, `\b` của grep coi byte ngoài ASCII là ký tự không thuộc từ, nên giữa "ề" và "u" có ranh giới từ.
- `re` của Python hiểu Unicode: "ề" là ký tự thuộc từ, nên regex thật (`\b[a-zA-Z]+…`) **không khớp** "Điều 5", "Thông tư 09/2020", "Nghị định 15/2020".
- Người soát độc lập chỉ ra lỗi này. Đo tiếp bằng chính hàm `_exact_entity_bonus` của C-1 thì thấy thêm: thưởng vẫn bật, nhưng cho chunk của **văn bản khác** chỉ trùng chữ số cũng bằng 1,00, ngang chunk đúng. Lý do là token được so bằng chuỗi con. Chunk đối chứng không trùng số được 0,00.
- Script: `~/application/notes/du-lieu/nghien-cuu-20261123/thu_regex_c1.py`, `thu_bonus_c1.py`.

**How to apply:**
- Mọi khẳng định "regex/parser X làm Y với chuỗi Z" phải có lệnh chạy bằng runtime đích, kèm một chuỗi đối chứng cho kết quả ngược lại.
- Chuỗi tiếng Việt có dấu luôn nằm trong bộ thử: "Điều 5", "Thông tư 09/2020", "4 ngàn", "1tr5", "1.500.000".
- Repo thiếu dependency thì giả lập gói nặng; `python3 -I -B` để không ghi `__pycache__` vào repo.
- Ví dụ khác cùng phiên: `thu_nen_prompt_ragbot.py` chạy thật `compress_chunks` của ragbot (bỏ qua `ragbot/shared/__init__.py` cần pydantic); `thu_cliff_ragbot.py` tách `_cliff_detect_filter` bằng `ast`.
- Liên quan [[tri-dut-diem-khong-fix-tam]], [[background-gate-empty-is-not-green]].
