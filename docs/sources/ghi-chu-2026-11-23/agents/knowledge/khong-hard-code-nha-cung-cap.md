---
name: khong-hard-code-nha-cung-cap
description: "CẤM ghi tên nhà cung cấp / endpoint / tên model (LLM, embedding, rerank) vào code, comment, test, docs của repo — code chỉ biết GIAO THỨC, mọi thứ còn lại ở .env"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-23T07:52:23.105Z
---

User 23/10/2026 (EAIS nhánh rag/0-viec), khi mình viết adapter tên theo hãng + endpoint mặc định của hãng: "không có hard code, hard docs provider vào code, comment đi nhé? clean hết? cấm".

**Why:** repo công khai và độc lập nhà cung cấp; đổi nhà cung cấp phải chỉ là đổi .env, không sửa code / docs.
**How to apply:** adapter đặt tên theo giao thức (chat completions, /embeddings, /rerank), BaseURL + model + khoá bắt buộc từ biến môi trường, không có giá trị mặc định trỏ tới một hãng, không header riêng của hãng; comment / test / docs / .env.example không nêu tên hãng hay model — nói theo vai trò ("API embedding đã cấu hình"). Tên hãng chỉ nằm trong .env (bị git chặn) và trong lời nói với user. Trước khi commit: grep diff tìm tên hãng / model. Liên quan [[bao-truoc-moi-ben-thu-ba]] [[repo-cong-khai-che-ten-rieng]].
