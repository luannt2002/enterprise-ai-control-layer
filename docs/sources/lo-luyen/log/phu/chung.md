# Việc: đọc TRỌN 100% một nhóm tệp mã chạy của EAIS, viết sổ cái từng tệp (chỉ đọc)

Bối cảnh: chủ dự án đang dựng "lò luyện" để tự đục lại EAIS từ mức thấp nhất. Đợt trước đọc được 45,5% mã chạy.
Đợt này phải phủ 100%: mỗi tệp trong danh sách của bạn được đọc TỪ DÒNG ĐẦU TỚI DÒNG CUỐI.

## Nguồn
- Main (chuẩn): /home/luannt/application/opensource/enterprise-ai-control-layer (commit f24c0e9). Trích dẫn dạng `pkg/tep.go:N`.
- Bản đang chạy cho khách = main + phần CHƯA commit ở /home/luannt/application/opensource/eais-wt/w-prov
  (cùng gốc f24c0e9). Với mỗi package của bạn, chạy
  `git -C /home/luannt/application/opensource/eais-wt/w-prov diff HEAD -- <pkg>` và
  `git -C /home/luannt/application/opensource/eais-wt/w-prov ls-files --others --exclude-standard -- <pkg>`,
  đọc trọn tệp mới không-test. Trích dẫn dạng `[w-prov] pkg/tep.go:N`.

## Luật cứng
1. **Đọc mã CHỈ bằng tool Read** (không cat/sed/head/less cho mã) — điều phối đo độ phủ bằng máy từ transcript
   của bạn. Tệp > 2000 dòng: đọc nhiều lần bằng offset/limit cho tới hết. Bash chỉ dùng cho grep/wc/git diff/git ls-files/git log.
2. Chỉ đọc. Không go build, không go test, không chạy binary/script/docker, không bật dịch vụ.
3. Không mở `.env*`, `holdout/`, `env-kiem-thu`, dữ liệu/chat của khách. Không in khoá.
4. Phần w-prov có dấu vết miền nghề của khách: mô tả cơ chế, KHÔNG trích thuật ngữ / mã vật tư / tên khách.
5. Không ghi tên hãng / model / endpoint cụ thể vào báo cáo (gọi chung: "nhà cung cấp model", "dịch vụ embed").
6. Không đụng `eais-wt/wp-fix-s9`, `eais-wt/wp-fix-vet`. Không sửa tệp nào ngoài ĐÚNG MỘT tệp báo cáo của bạn.
7. Số trong báo cáo phải từ lệnh bạn vừa chạy; ghi `[ĐỌC]` (thấy trong mã) hoặc `[SUY RA]` (suy luận) cho mọi khẳng định không hiển nhiên.
   "Ai gọi tệp/hàm này" phải có lệnh grep đã chạy, không đoán.

## Đầu ra: ĐÚNG MỘT tệp markdown (đường dẫn ở phần riêng bên dưới)
1. **Bảng phủ**: `tệp | số dòng (wc -l) | đọc trọn? | mới/sửa ở w-prov?` — mọi tệp trong danh sách, không bỏ tệp nào.
2. **Sổ cái từng tệp** (mỗi tệp 3–8 dòng): làm gì · hàm/kiểu vào chính · ai gọi (grep) · bất biến/bẫy kèm `tệp:dòng` ·
   phần w-prov thêm gì (nếu có).
3. **Luồng của package**: dữ liệu đi vào → ra qua các hàm nào (tệp:dòng), chỗ nào gọi model / DB / mạng, chỗ nào tất định.
4. **Cổng chứng minh**: liệt kê TÊN test của package (`grep -n '^func Test'` trên *_test.go), gom theo bất biến nó giữ
   (đọc tên + lướt; KHÔNG cần đọc trọn thân test, ghi rõ là chỉ lướt).
5. **Phép phá cho lò luyện** (≥ 2 mỗi package): sửa dòng nào (tệp:dòng) → hành vi đổi ra sao → test nào (theo tên, tìm
   bằng grep) nên đỏ. Nếu không tìm ra test nào bắt được ⇒ ghi "LỖ: không test nào bắt" — đây là phát hiện quý.
6. **Nợ / bất thường** thấy được (mã chết, chú thích lệch mã, lời hứa trong docs/CLAUDE.md mà mã không giữ).
7. **Chưa đọc / không chắc**: liệt kê thật, kèm cách kiểm.

Trả về cho điều phối (văn bản cuối của bạn) ≤ 40 dòng: đường dẫn tệp báo cáo · số tệp/dòng đã đọc trọn · 5 phát hiện
quan trọng nhất kèm tệp:dòng · các "LỖ" tìm thấy.
