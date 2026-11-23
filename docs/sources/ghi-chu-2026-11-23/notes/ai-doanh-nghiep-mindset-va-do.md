# AI trong doanh nghiệp: tư duy, bất biến, và cách đo

> Chắt lọc 18/11/2026 từ bộ mindset QuânIT (`quanit-docs/01–04`, video A/B/C) và các khung đo của EAIS. Nhãn độ tin của bản gốc: 🎙 = câu nói thật trong video (đã đối chiếu transcript) · 📝 = ghi chú / tóm tắt · 💡 = suy diễn của mình.

## 1. Ba câu gốc và câu hỏi đầu tiên

- 🎙 "AI chỉ là một công nghệ thôi."
- 🎙 "Cái AI model nó chỉ nằm ở giữa thôi."
- 🎙 "Có khi một số cái chẳng cần AI."

Demo khác doanh nghiệp: ở doanh nghiệp, việc là critical vì dính tới tiền và vận hành. **Câu hỏi đầu tiên luôn là: sai thì mất gì?**

**Không phải câu của QuânIT** (đừng trích nhầm): "deterministic shell quanh probabilistic core", "AI proposes → software validates", "normalized ≠ verified". Các con số 5 %, 90 %, 95 %, 100 % là nói miệng, không dùng làm ngưỡng.

## 2. Bốn vấn đề lõi

1. **Rác vào, rác ra.** Khảo sát và chuẩn hoá trước. Dám nói 🎙 "anh đừng làm AI, chuẩn hoá phần mềm nội bộ trước."
2. **Không tất định.** Dùng classifier hay router gọi tool tất định (report builder, SQL).
3. **Bịa.**
4. **Benchmark khác bài toán thật**, có overfit. Tự dựng bộ ca trên việc thật, giữ kín, chạy một lần.

**Phần mềm quanh model** ("architecture và lập trình thuần tuý"):
- phân loại dữ liệu → đọc và chuẩn hoá (công cụ trả phí mạnh nhất cũng chỉ đúng khoảng 95 %) → router → context builder (gom các loại thông tin, mỗi loại một skill) → model → kiểm.
- RAG lo ngữ cảnh; fine-tune đổi trọng số.
- Độ giống nhau KHÔNG phải xác suất đúng.

## 3. Use case làm thước

| Ca | Bài học |
|---|---|
| 4k lít dầu | "4000", "4k", "bốn ngàn" bị nhập thành 4 L, lệch 1.000 lần. Việc cần 100 %, cần SLA, cần biết ai chịu trách nhiệm. Bẫy: nhiều cách viết một số; ước lượng khác số chính xác; tin sửa hay tin trùng không được cộng đôi; hai nguồn lệch thì không tự chọn |
| Hỏi doanh thu 100 lần | số phải đến từ tool; model chỉ diễn đạt |
| YOLO | model tốt chưa phải hệ tốt |
| Đặt vé (📝) | AI nói chuyện; phần mềm lo xác nhận, idempotency, đối soát khi timeout (timeout chưa chắc là chưa ghi), đọc lại DB rồi mới báo mã vé |
| Uỷ quyền | có phạm vi, có hạn, thu hồi được |
| Công nhân và portal | đầu vào hợp thói quen người; đầu ra máy kiểm được |
| "99 %" | 5 bước, mỗi bước 99 %, thì cả luồng còn 0,99⁵ ≈ 95,1 % |

**Sáu rủi ro (video C):** đầu tư theo phong trào · công nghệ đổi nhanh · nhà cung cấp ngừng model · model mạnh hơn làm hỏng workflow · đơn vị triển khai rút đi · dữ liệu chưa chuẩn.

## 4. Cổng 9 câu trước khi làm một việc có AI

1. Giá trị là gì?
2. Có critical không?
3. Dữ liệu đã chuẩn chưa?
4. Đã phân loại chưa?
5. Phần nào không cần AI?
6. Cần gom ngữ cảnh gì?
7. Thiếu hay mâu thuẫn thì làm gì?
8. Ai cam kết độ chính xác?
9. 💡 Đồ có sẵn đã giải được chưa?

Áp vào EAIS (02/11): câu 1 và câu 8 trượt ở MỌI việc.

## 5. Bảy bất biến (dùng làm bảng kiểm khi review code có model)

1. LLM không phải nguồn sự thật.
2. Policy độc lập với model.
3. Thiếu dữ liệu ≠ false.
4. Timeout ≠ giao dịch thất bại.
5. Đúng schema ≠ đúng.
6. Đổi model là phải đo lại.
7. Audit phản ánh sự kiện thật.

**Vai trò của từng bên:** AI xử lý chỗ mơ hồ · phần mềm giữ bất biến · policy giữ quyền · bằng chứng quyết độ tin · người duyệt ngoại lệ.

**Chọn bài toán theo 6 chiều:** giá trị · có hợp với AI không · dữ liệu sẵn chưa · sai thì hậu quả gì · kiểm chứng được không · vận hành có bền không. Ba loại việc: tất định, sinh, điều tra.

**Hành động có trạng thái:** `PROPOSED → AUTHORIZED → EXECUTING → COMMITTED / FAILED / UNKNOWN → VERIFIED`.
- Không bao giờ coi `UNKNOWN` là `FAILED`.
- Tool chia theo rủi ro: READ_ONLY / REVERSIBLE_WRITE / IRREVERSIBLE_WRITE / HIGH_RISK.
- Phê duyệt phải gắn với băm nội dung hành động. Lỗi kinh điển: duyệt 10 triệu, lệnh bị đổi thành 100 triệu, phê duyệt vẫn còn hiệu lực.

**Đổi model như một lần phát hành:** ứng viên → kiểm năng lực → bộ ca offline → test an toàn → chi phí và độ trễ → chạy bóng hoặc canary → duyệt → kế hoạch rollback.
- Tương thích có 3 mức: API, năng lực, hành vi. Tương thích API không có nghĩa tương thích hành vi.
- Không hardcode fallback sang model chưa kiểm.

**Bốn trường quyết định**, chỉ hai trường giữa đáng dùng để quyết:

| Trường | Dùng để quyết? |
|---|---|
| `model_confidence` | không |
| `evidence_sufficiency` | **có** |
| `validation_result` | **có** |
| `decision_status` | không |

**Kinh tế:** tính chi phí trên mỗi việc ĐƯỢC CHẤP NHẬN.
- Ví dụ: 1.000 báo cáo, mỗi báo cáo từ 12 phút xuống 4 phút, tiết kiệm 133,3 giờ, khoảng 13,33 triệu/tháng ở 100.000 đ/giờ, trước khi trừ chi phí.
- Giờ công quy ra tiền khác tiền mặt thật.

**Không theo blueprint ở các điểm:** định vị "nền tảng" (ADR-0013 đã loại); classifier bằng model ở đầu luồng; nêu tên hãng.

## 6. Thước 24 câu để chấm một tính năng có AI

Chấm 2 lớp, ĐẠT / KHÔNG ĐẠT; "một phần" là KHÔNG ĐẠT. Các loại KHÔNG ĐẠT: chưa có · chỉ trên giấy · có mã chưa đo · sai · không kiểm được.

| Nhóm | Câu hỏi |
|---|---|
| A. Giá trị (1–5) | giải vấn đề gì · failure nào buộc phải có · sai thì mất gì · ai ký độ chính xác · đã so với đồ có sẵn chưa |
| B. Dữ liệu (6–8) | nguồn, chất lượng, độ phủ |
| C. Tất định / model (9–12) | route không dùng model có đúng 0 lời gọi không · số có do model sinh không · cổng nào mở model · hỏi lặp N lần có ra cùng kết quả không |
| D. Ngữ cảnh / quyền / hành động (13–15) | — |
| E. Đo (16–18) | bộ ca băm trước · bộ chấm đáng tin · chi phí trên việc đạt |
| F. Hỏng âm thầm, vận hành, bên thứ ba (19–24) | — |

Luật chặn: câu 1 hoặc câu 4 KHÔNG ĐẠT thì mọi kết quả phải ghi là "trên dữ liệu giả lập".

## 7. Cách đo cho tin được

- **Khai trước khi chạy:** băm bộ câu trước; mỗi phương án chạy ĐÚNG MỘT lần; ngưỡng chọn trên bộ phát triển; luật chấm không đổi sau khi chạy.
- **Câu thật, không câu tự soạn:** bộ do agent soạn từ kho cho 73 %, câu thật chỉ 14 %. Bộ dev tự sinh có ≥ 14/80 nhãn sai.
- **Nhánh nền bắt buộc:** A/B thiếu nhánh "model + vai" chạy trên cùng câu là không hợp lệ.
- **≥ 3 lượt mỗi bản:** một lượt là nhiễu (9–10/52 ý đổi tầng giữa hai lần chạy cùng bản).
- **Người sửa không thấy bộ giữ lại;** có cổng soi đáp án rò vào lời dặn.
- **Phễu kiểm định 6 tầng** (KHỚP / MODEL / ĐƯA-TÀI-LIỆU / TRA-TỪ / TRA / KHO) đo được ý có hay không; độ sâu vẫn cần người chấm.
- **Brief cho người chấm độc lập:**
  - bước 0: kiểm dòng hợp lệ của lượt chạy;
  - câu cần trả lời: ĐÚNG / MỘT PHẦN / SAI / BỊA;
  - câu phải im: IM ĐÚNG / NÓI BỪA / KỲ VỌNG LỖI THỜI;
  - ý: ĐỦ / THIẾU / BỊ CẮT; SAI ĐỐI TƯỢNG;
  - ghi tầng hỏng: S2…S9 / cầu / DỮ LIỆU / KHUÔN;
  - dòng 1 là `KET-LUAN`.
- **Cổng hợp lệ kiểm điều kiện DƯƠNG.** Ví dụ: 5 lượt ra 135/135 câu "bận" mà vẫn được dấu HỢP-LỆ, vì cổng chỉ liệt kê các dạng lỗi.
