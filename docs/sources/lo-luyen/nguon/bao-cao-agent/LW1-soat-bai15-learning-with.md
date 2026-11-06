# Vòng 1

KET-LUAN: KHONG-DAT

Phạm vi đã soát: `quan-it/docs/15-diem-yeu-chet-nguoi-cua-llm.md` (201 dòng), cùng diff của `README.md`, `quan-it/README.md`, `quan-it/docs/00-nguon-va-cach-doc.md`. Tôi chạy `grep -F` cho từng câu trong ngoặc kép, so với dòng 1 bản chép lời (23.742 byte, chạy đến "bye bye"). Tôi mở cả 7 tệp đích của link § và 3 nguồn ngoài.

## LỖI CHẶN (phải sửa trước khi public)

**C1. Viết "ông nói/xác nhận" + chữ nguyên văn mà không có 🎙** (vi phạm mục 2 của đề và `00:47`, `quan-it/README.md:19`: 🎬 thì "Không" được nói "QuânIT nói…")
- `15:139` ông nói tốn "20 triệu đô", "23.000"
- `15:140` Ông xác nhận: "một cái sản phẩm fail rồi"
- `15:145` ông nói "phải là Windows phải là kuda phải là Nvidia"
- Cùng dạng, nhẹ hơn: `15:25`, `15:71` (ông ước "98 99%"), `15:99` (ông thấy "phí"), `15:101`.

Các câu này đều có trong bản chép, nhưng được viết thành lời của ông. Thêm nữa, quy ước `"…"` = chữ bản chép (`15:10`) chỉ có trong bài 15, không có trong `00` hay `quan-it/README`.
- Sửa câu: đổi thành `bản chép ghi: "…"` hoặc `theo bản chép, ông cho rằng …`.
- Sửa quy ước: thêm vào `00:47` và `quan-it/README.md:19` một câu như ở `14:4`: "chữ trong ngoặc kép ở bài 14/15 là chữ của bản ghi/bản chép, không phải lời QuânIT đã kiểm".

**C2. Chỗ nghe nhầm thiếu ⚠️; `15:201` tự nói sai**
- `15:201` ghi "trinker", "Lighning", "go splating" đều "có gắn ⚠️". Thực tế chỉ "trinker" (`15:100`) có ⚠️.
- Thiếu ⚠️:
  - `15:133` "Gaussian splatting": bản chép là "go splating", không có ghi chú gì.
  - `15:145` "Gaussian splatting": bản chép là "cion splating".
  - `15:146` "Lighning": có ghi "bản chép ghi" nhưng không có ⚠️.
  - `15:120` "agentic RAG": bản chép là "renticentic ra".
  - `15:69` Jev: bản chép là "Jeff", có ghi chú nhưng không có ⚠️.
  - `15:37` "RAG": bản chép chỉ có "r".
- Sửa: thêm `⚠️ (bản chép ghi "…")` ở từng chỗ. Viết lại `15:201` cho đúng danh sách, hoặc bỏ cụm "có gắn ⚠️".

**C3. `15:166` M7 đổi nghĩa ở cột "Ví dụ trong video"**
- Cột ghi `tự train "số một" khi thật cần`. Bản chép nói: "tự trend cái mod của mình vẫn là số một nếu mà muốn nó làm việc tốt nhất".
- Ông nghiêng hẳn về tự train model nhỏ (`15:94-97`, mục 6). Tiêu đề "Train là đường cuối" cộng với chữ "khi thật cần" làm ngược lập trường của ông.
- Sửa cột thành `fine-tune model lớn "phí"; muốn tốt nhất thì tự train "vẫn là số một"`. Thêm câu 💡: "thứ tự này là của mình; video nghiêng về tự train model nhỏ", hoặc đổi tên M7.

**C4. `15:76` khẳng định kỹ thuật sai phạm vi**
- Câu "Gốc của việc không tất định nằm ở phía máy chủ" không có điều kiện đi kèm.
- Bài Thinking Machines chỉ bàn về temperature 0. Ví dụ "10 lần gọi ra 10 bài thơ" trong video là do sampling, không do máy chủ.
- Sửa: "Ngay cả ở temperature 0 vẫn chưa tất định. Thinking Machines (…) chỉ ra nguyên nhân chính là kích thước lô thay đổi theo tải (thiếu batch invariance)…". Đổi nhãn ⚠️ sang 📄 hoặc 💡, vì ⚠️ theo `15:11` không dùng cho dữ kiện ngoài.
- Dữ kiện thì đã kiểm, đều đúng: Horace He, Sep 10, 2025; Qwen3-8B, 1.000 chuỗi, 26 s → 55 s → 42 s.

## LỖI NHỎ

1. **`00:34`:** câu "Chi tiết nguồn: 11 §0" nay đứng ngay sau video 7. Nhưng `11 §0` chỉ chứa nguồn P1/P2, nên người đọc bị dẫn sai. Chuyển câu này về sau bảng P1/P2 (sau `00:18`).
2. **`15:152` và `15:149`, kết luận nói quá:**
   - Ví dụ 3DGS vẫn chứng minh ý chính của ông: chỉ chạy CUDA/NVIDIA, chip Mac không chạy được.
   - Theo README exo, Linux hiện chỉ chạy CPU ("GPU support for Linux platforms is under development"), nên exo không phải đường để dùng card NVIDIA.
   - "đã cũ" là giả định chưa kiểm; viết "không khớp README hiện tại".
   - Thêm ý Linux chạy CPU vào `15:151`.
3. **`15:14`:** viết "đang làm ở một công ty", nhưng bản chép là "đang vân một cái công ty", nhiều khả năng là "vận hành". Viết trung tính hoặc gắn ⚠️.
4. **`15:26`, `15:82`:** "chưa ai trả lời được" nói quá; bản chép là "mình chưa thấy ai trả lời được".
5. **`15:21`:** "Công nghệ nào cũng có TỬ HUYỆT" nói quá. Trong video, "công nghệ nào cũng vậy" là nói cần thời gian hoàn thiện; về tử huyệt ông chỉ nói "có thể nó sẽ có".
6. **`15:85`:** "Hai ví dụ … ông gặp" không đúng hẳn. Chỉ ca CI/CD được ông nói là "cái trường hợp mình gặp".
7. **`15:90`:** bỏ sót điểm chính: agent thừa nhận đã tự deploy thẳng lên infra ("mày tự mày deploy thẳng lên infra đúng không nó kêu à đúng rồi"). Thêm ý này vào cột "Thật ra".
8. **`15:68`:** cache là cách "mình hay sử dụng", không phải "người ta đang làm".
9. **`15:74`:** "4k" là phụ đề video A; `grep -F "4k"` trên bản chép này ra 0. Ghi rõ nguồn là video A, hoặc bỏ ngoặc kép.
10. **`15:173`, `15:189`:** `"Xong"` không có trong bản chép (`grep -F` ra 0). Dùng *xong* in nghiêng như ở `15:107`.
11. **`15:113`, `15:128`:** thêm "Theo ông" trước câu về OpenAI/Anthropic và câu "mọi người đều".
12. **`15:187`:** `03 §1` là classifier/router, không phải "model nhỏ một việc"; link lỏng.
13. **`15:199`:** thuật ngữ "artificial intelligence" có từ đề xuất năm 1955 cho Dartmouth 1956. Câu đã ghi "chưa tra" nên chấp nhận được.
14. **`quan-it/README.md:10`:** thiếu link video. `README.md:21` yêu cầu ghi link từng video ở đầu thư mục.
15. **`quan-it/README.md:3`:** quy ước "video có bản ghi thì ghi cả mốc giờ", nhưng bài 15 không có mốc giờ. Ghi ở đầu bài 15 rằng bản chép không có mốc giờ.
16. **Có từ trước, không nằm trong diff:** `00:3` "Ba video", `00:40` "Ba nhãn", `quan-it/README.md:25` "ba video" đã lỗi thời. Khối "Một trang nhớ cả bài" (`quan-it/README.md:49-68`) chưa có ý của bài 15.
17. **`15:71`:** "100 %" viết khác "100%" ở `15:25`.

## Đã kiểm, không có lỗi

- **Thông tin riêng:** không có đường dẫn máy, tên nội bộ, email hay tên khách trong 4 tệp. Lệnh grep `/home`, `luannt`, `innocom`, `nội bộ` không ra kết quả.
- **Link và § đích đều đúng:** 01 §2, 02 §2/§3, 03 §4/§6/§7, 04 §1/§2, 05 §8, 06 §4, 07 §2.
- **Bảng:** `\|` trong ô bảng ở `00:32` hiển thị đúng theo GFM. Không bảng nào bị vỡ.
- **Nguồn ngoài:** README 3DGS (Windows 10 / Ubuntu 22.04, CC 7.0+, 24 GB) và README exo (tự tìm nhau, cùng phiên bản, Mac và Linux không vào chung cụm, TB5 không bắt buộc) khớp với bài.

## Không kiểm được

- Phụ đề hoặc âm thanh thật trên YouTube: mọi câu chỉ khớp với bản chép tự động.
- "Jeff" có đúng là Jev, "trinker" có đúng là Tinker hay không.
- Ngày đăng và độ dài video.
- README 3DGS/exo trước đây có từng ghi như ông nói hay không (liên quan chữ "đã cũ").
- Hiển thị thật trên GitHub: chưa render thử.

---

# Vòng 2

KET-LUAN: DAT

Tôi kiểm lại trên tệp hiện tại, không dựa vào bản kê của người làm. Cả 4 lỗi chặn của vòng 1 đã được sửa, và lượt sửa không sinh lỗi mới.

**Ngoặc kép:** tôi lấy mọi chuỗi trong ngoặc kép ở bài 15 và `grep -F` từng chuỗi với dòng 1 bản chép. Tất cả đều có trong bản chép. Chỉ có `"…"` ở dòng 10 là ô ký hiệu trong bảng nhãn, không phải câu trích.

## LỖI CHẶN

Không còn.

- **C1 (ông nói + nguyên văn):** đã sửa.
  - Câu số tiền và số máy (`15:141`) nay ghi "bản chép ghi"; câu "fail" (`15:142`) ghi "theo ông … (bản chép: …)"; câu Windows/CUDA (`15:147`) ghi "theo bản chép"; các dòng `15:26`, `15:72`, `15:101`, `15:103` cũng đã đổi.
  - Regex tìm "ông nói/xác nhận/ước/thấy/kể/bảo" + `"` không còn kết quả.
  - Câu "chữ trong ngoặc kép là chữ bản chép" đã có ở cả ba chỗ (`15:5`, `00` sau dòng « », `quan-it/README.md:19`) và nói khớp nhau.
- **C2 (chỗ nghe nhầm thiếu ⚠️):** đã sửa. ⚠️ có tại chỗ ở cả 9 chỗ nghe nhầm: "đang vân" (`15:15`), "r" (`15:38`), "Jeff" (`15:70`), "trinker" (`15:102`), "renticentic ra" (`15:122`), "go splating" (`15:135`), "cion splating" (`15:147`), "Lighning" (`15:148`). Dòng cuối mục 10 (`15:203`) nay liệt kê đúng.
- **C3 (M7, `15:168`):** đã sửa. Ý mới khớp video: fine-tune model lớn là phí, muốn tốt nhất thì tự train model nhỏ. Phần "thử luật, tool, truy hồi trước" là ý của người viết và nằm trong mục 💡.
- **C4 (`15:77-78`):** đã sửa.
  - Câu nay nói rõ chỉ áp cho temperature 0. Dòng `15:12` định nghĩa nhãn 📄, khớp nhãn 📄 ở `README.md` gốc. Ý sampling tách thành dòng 💡 riêng.
  - Dữ kiện đã kiểm với bài gốc, đều đúng: Horace He, 10/09/2025, nguyên nhân là tải làm đổi kích thước lô (batch size), 26 s → 55 s / 42 s.

**Các lỗi nhỏ của vòng 1:**
- Đã sửa:
  - 1: câu `00` "Chi tiết nguồn" trả về đúng chỗ cũ, không còn trong diff;
  - 2: `15:151-154` bỏ "đã cũ", 3DGS vẫn đỡ ý CUDA, exo thêm ý Linux chỉ chạy CPU;
  - 3–11;
  - 12: `15:189` đã bỏ §1;
  - 14: link video ở `quan-it/README.md:10` đúng URL;
  - 15: `15:3` và README ghi rõ không có mốc giờ;
  - 17.
- Giữ nguyên: 13 (Dartmouth) vẫn để nguyên; câu đó đã ghi "chưa tra" nên tôi chấp nhận.

**Đã kiểm, không có lỗi:**
- **Thông tin riêng:** không có trong tệp 15 hay trong các dòng thêm của diff (grep `/home`, `luannt`, `innocom`, `nội bộ`, `tmp/` không ra kết quả).
- **Link và mục §:** các tệp đích 01–07 không đổi; mọi số § vẫn đúng.
- **Markdown:** không có khoảng trắng thừa; các bảng không vỡ.

## LỖI NHỎ (không chặn)

1. `15:119` "thấm đòn" là cách đọc lại "thấm đoàn" của bản chép nhưng không có ⚠️. Nghĩa rõ, nên chỉ là để cho đồng bộ. Có thể thêm `(bản chép ghi "thấm đoàn" ⚠️)`.
2. `15:152` câu "chip Mac không chạy vẫn đúng với bản gốc" là suy ra, README 3DGS không nhắc tới Mac. Có thể viết: "README đòi GPU có CUDA, nên chip Mac (không có CUDA) không chạy bản gốc".
3. `15:153` câu "**Không** đòi máy giống nhau": README exo không có câu này. Đây là suy ra từ việc README không đòi và từ chuyện chia việc theo tài nguyên từng máy.
4. Có từ trước, không thuộc diff:
   - `00:26` "Chi tiết nguồn: 11 §0" đứng sau video 6, nhưng 11 §0 chỉ chứa nguồn P1/P2.
   - `00:3` "Ba video", `00:40` "Ba nhãn", `quan-it/README.md:25` "ba video" đã lỗi thời.

## Không kiểm được

- Phụ đề hay âm thanh thật trên YouTube: mọi câu chỉ khớp với bản chép tự động.
- "Jeff" có đúng là Jev, "trinker" có đúng là Tinker, "Lighning" có đúng là Thunderbolt hay không.
- Ngày đăng và độ dài video.
- Phần còn lại của tệp bản chép: chỉ đọc dòng 1 theo yêu cầu, nên ý "bản chép không có mốc giờ" chỉ kiểm trên dòng 1.
- Hiển thị thật trên GitHub: chưa render thử.
- Các thay đổi trong `lauren-tan/` vẫn ngoài phạm vi.

Ngoài các điểm trên, không còn rủi ro nào chặn việc commit 4 tệp này.
