---
name: yt-dlp-cu-khong-lay-duoc-phu-de
description: "yt-dlp trên luannt-pc là bản 2024.04.09 (apt) — liệt kê được phụ đề nhưng tải về lỗi 400 Precondition / 429 / \"Did not get any data blocks\"; không có ffmpeg/whisper"
metadata:
  node_type: memory
  type: reference
  originSessionId: b178c20d-ad9f-4a8f-852b-77a5fffab142
  modified: 2026-10-27T02:35:17.998Z
---

Đo 27/10/2026 với video QuânIT VZoy3y3P6qY (tiếng Việt, 1:42:45, chỉ có phụ đề tự động vi-orig):
- `/usr/bin/yt-dlp` = 2024.04.09 → `--list-subs` chạy được, nhưng tải phụ đề lỗi (vi: "Did not get any data blocks", en dịch tự động: HTTP 429).
- Không có ffmpeg, whisper, youtube_transcript_api.
- Muốn dùng đường tự-động (phụ đề → LLM) phải cài yt-dlp mới (venv) — báo user trước theo [[bao-truoc-moi-ben-thu-ba]]. Thử lại nhiều lần dễ bị YouTube 429 theo IP.

Liên quan: [[eacl-hoc-hieu-mindset-quanit]] (video B/C QuânIT chưa có transcript).
