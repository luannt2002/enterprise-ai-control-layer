---
name: khong-dung-man-hinh-user
description: "Feedback — never drive the user's desktop (screenshots, XTEST clicks/typing, popping windows); test headless via CLI/logs only"
metadata:
  node_type: memory
  type: feedback
  originSessionId: e12ec6ba-9acc-46d3-bfac-ce7a7f3d4734
  modified: 2026-10-12T10:37:26.987Z
---

Never test by driving the user's live desktop: no screenshots (gnome-screenshot/xwd), no synthetic clicks or keystrokes (python-xlib XTEST), no opening terminal/app windows, no app restarts that pop windows — without asking first.

**Why:** 2026-10-12 I UI-tested WorkGPT Studio Code Mate by screenshot+click on the user's screen while they were working; focus fights closed dialogs, the Vietnamese Telex IME mangled typed text, and the user said "tắt cái vụ chụp màn hình ngu đó đi… tôi cần dùng máy nữa".

**How to apply:** verify via headless runs (`claude -p`, curl to the gateway), process/env inspection, transcripts and app logs. If a check truly needs the GUI, ask the user to do the click and report, or ask before taking over. Related: [[workgpt-studio-claude-home-local]].
