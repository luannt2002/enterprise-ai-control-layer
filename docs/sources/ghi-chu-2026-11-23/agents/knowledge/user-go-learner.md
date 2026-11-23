---
name: user-go-learner
description: "Who the user is and what they're learning (Go beginner, ~1yr dev experience)"
metadata: 
  node_type: memory
  type: user
  originSessionId: b099b879-d1d9-4de2-bbfe-3d010b3295ff
---

Người dùng là dev BE có ~1 năm kinh nghiệm. ĐÃ hiểu luồng backend (request/response, API, CRUD, status code, kiến trúc) — chỉ KHÔNG biết cú pháp/idiom Go. Đang học Go trong dự án `learn_go`. Mục tiêu: đọc hiểu codebase Go và tự dựng/chạy BE Go. Giao tiếp bằng tiếng Việt.

QUAN TRỌNG: KHÔNG dạy lại khái niệm BE (đã biết). Tập trung "thứ này trong ngôn ngữ khác → Go làm thế nào". Nhưng cú pháp Go thuần (pointer, struct, map...) thì vẫn cần giải thích kỹ vì mới với Go.

Môi trường: Linux Mint 22.3 (nền Ubuntu), x86_64. Go cài qua `sudo apt install golang-go` (cần user tự nhập sudo).

Tài liệu đã tạo trong learn_go/:
- `index.md` — hướng dẫn setup & chạy Hello World
- `roadmap_learn_go.md` — tài liệu core concepts Go (biến, pointer, struct, method, interface, slice/map, error, goroutine, context...)
- `labs_30_days.md` — kế hoạch 30 ngày thực hành, xây dần lên REST API Task (layer handler/service/repository) + Docker
- `hello/` — project hello world mẫu (go.mod + main.go)

**How to apply:** Giải thích bằng tiếng Việt, không dạy lại lập trình cơ bản (đã có 1 năm KN), tập trung idiom/mindset Go. Có thể hỗ trợ theo từng ngày trong labs_30_days.md.
