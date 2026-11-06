# Đợt 6: phân tích BẢN CHẤT từng vòng, từ lõi model ra ngoài (chỉ đọc)

**Chủ dự án** là backend Go/Postgres, mới dùng AI qua prompt. Anh ấy muốn hiểu **bản chất**: mỗi vòng của một hệ AI tồn tại vì GIỚI HẠN nào của vòng bên trong, chạy ra sao, hỏng ở đâu, và vì sao buộc phải có vòng tiếp theo bên ngoài. Bỏ qua bot và chat-crm của khách.

**Bản đồ 5 vòng** (lõi → ngoài):
- V0 model;
- V1 phần mềm bọc sát lõi (trạng thái hội thoại, gom ngữ cảnh, đầu ra có cấu trúc, kiểm đầu ra, đường lùi);
- V2a vệ tinh hành động (tool calling, MCP, skills, thực thi tất định, quyền / hook);
- V2b vệ tinh tri thức và quyết định (RAG, router / ý định, decision model kiểu Jev);
- V3 vòng agent + kiểm chứng + bằng chứng (agent loop, eval, vết, đột biến, người chấm);
- V4 kiến trúc / vận hành / chi phí / quản trị (lõi tất định – rìa xác suất, cổng năng lực, đa tenant, chi phí, ai ký độ chính xác).

**Đọc trước.** Các tệp trong `/home/luannt/application/notes/lo-luyen/`:
- `00-DANH-MUC-HIEU-TU-GOC.md`: bản đồ tra cứu, có ID mục;
- `01-LUONG-ROADMAP-EAIS.md`;
- trong `bao-cao-agent/`, chọn báo cáo liên quan tới vòng của bạn: B1–B4 (mã EAIS), C1–C5 (answer / chunking / dew / jev-research / mindset), R1 (nguồn gốc đã mở), O3, O4 (lỗi soát đã gặp).

**Tất cả báo cáo đó là LỜI KHAI.** Mọi `tệp:dòng` EAIS bạn đưa vào phải tự kiểm bằng `git -C /home/luannt/application/opensource/enterprise-ai-control-layer show f24c0e9:<path> | sed -n 'a,bp'`. Repo khác ở `/home/luannt/application/opensource/` thì đọc trực tiếp.

## Luật (rút từ các lần soát trước: đừng lặp lại lỗi)

1. Chỉ đọc. Không chạy mã repo, test hay dịch vụ. Không mở `holdout*`, `.env*`, dữ liệu khách. Không ghi tên hãng / model / endpoint: dùng "nhà cung cấp model", "chatbot".
2. **Nhãn:**
   - `[ĐỌC]` = thấy trong mã / tệp, kèm `tệp:dòng`;
   - `[SUY RA]` = suy luận;
   - `[ĐO]` chỉ dùng khi là kết quả lệnh bạn vừa chạy (vd đếm grep);
   - số của tài liệu / repo ghi `[số của repo, chưa chạy lại]`.
3. **Mindset:**
   - chỉ trích câu ĐÃ CÓ trong `learning-with` (commit 19b49fe), tối đa 15 chữ, kèm `tệp:dòng`;
   - nhãn đúng như learning-with ghi (🎙 / 🎬 / 📝 / 💡 / 📄 / 💬);
   - 📝 / 🎬 / 💡 không được viết thành "QIT nói" hay "LT nói";
   - không gán khung "Goal-first / 5 năng lực / 4 ô" cho QIT / LT / TD.
4. Kiến thức nền (logits, sampling, RRF…) dùng hiểu biết chung thì ghi `[SUY RA]` hoặc dẫn R1.
5. Không chép mã dài quá 5 dòng.

## Đầu ra: ĐÚNG MỘT tệp, tối đa 220 dòng, đúng 8 mục

1. **Bản chất** (3–6 câu, first principles): vòng này tồn tại vì giới hạn nào của vòng trong; nó giải đúng cái gì và KHÔNG giải cái gì.
2. **Luồng:** một request đi qua vòng này, từng bước có `tệp:dòng` EAIS đã kiểm. Kèm sơ đồ ASCII nhỏ.
3. **Đối chứng:** 1–2 repo khác làm cùng việc theo cách khác (answer, dew/fantasy, jev-research, C-1…). Ghi đúng / sai, đánh đổi.
4. **Hỏng ở đâu, đo bằng gì:** cái gì vỡ TRƯỚC, hỏng âm thầm ở đâu, lệnh hoặc phép phá nào bắt được. Ưu tiên bẫy đã thấy trong mã.
5. **Vì sao vòng ngoài kế tiếp phải tồn tại:** giới hạn còn lại của vòng này.
6. **Mindset gắn với vòng:** QIT / LT / TD / EAIS, đúng nhãn.
7. **5 câu suy luận ngược.** Ví dụ: "nếu model hoàn hảo thì vòng này còn cần không?", "bỏ bước X thì cái gì vỡ?". Mỗi câu kèm lời đáp ngắn và nguồn.
8. **Chưa kiểm / không chắc.**

Văn bản cuối trả cho điều phối, tối đa 15 dòng: đường dẫn, 3 ý bản chất quan trọng nhất, các `tệp:dòng` đã tự kiểm (số lượng), chỗ lệch với các báo cáo trước.
