# Lò luyện EAIS: đọc tệp này trước (06/11/2026)

> Thư mục này là **lò luyện** để chủ dự án tự hiểu và tự làm lại các luồng của EAIS, từ lõi model ra ngoài.
> - Vị trí: `docs/sources/lo-luyen/` trong repo EAIS. `.gitignore` của EAIS chỉ mở riêng thư mục này (trừ `lab/` và `log/phu/*.files`), nên lò **được commit** vào repo EAIS. Cổng danh tính và cổng kiến trúc bỏ qua `docs/sources/`.
> - Thư mục cũ `~/application/notes/lo-luyen` giờ là **symlink** trỏ về đây. Đường dẫn cũ vẫn dùng được.

---

## 1. Dùng theo thứ tự này

> ⚠️ **Luật đọc: luật DUY NHẤT của lò** (mọi chỗ khác chỉ trỏ về đây). Luật này là **kỷ luật, không phải cổng máy**: không gì chặn được việc mở tệp. Cổng thật là **Đoán được commit trước khi chạy** (git log là bằng chứng) và ô **"đã lộ"** trong sổ.
> 1. **Đọc tự do:** `README.md`, `04-ROADMAP-LAB.md`, toàn bộ `lab/` (code và sổ của chính anh), `02` (phiếu câu hỏi; định nghĩa "đã hiểu" ở §4), `learning-with/quan-it/docs/08-cong-9-cau-va-kinh-nghiem-nghe.md` dòng 7-17 (L1.1 bước 0), và tài liệu công cụ mà phiếu bắt đọc (Go, Postgres, Claude Code, spec MCP). Trước khi commit Đoán của Buổi 0 thì chỉ đọc README, phiếu tới hết §3 và `lab/SO.md`.
> 2. **Tài liệu subllm:** đọc sau khi commit Đoán của Buổi 0, trừ §9 của `tich-hop-ung-dung.md` và README §Giới hạn (đọc sau L0.1 phá 3).
> 3. **Mọi thứ còn lại là đáp án:** `00`, `01`, `03`, `04-DAP-AN-LAB.md`, `bao-cao-agent/`, `log/` (trừ các tệp bằng chứng `log/*.txt`), `nguon/`, mã EAIS (kể cả `CLAUDE.md`) và các repo vệ tinh mà đáp án dẫn tới. Phần gắn bài (dòng "Bài:" ở `00`, tiêu đề vòng ở `03`, mục §Lx ở đáp án) đọc sau khi **mọi** bài L0.1–L7.3 ghi ở đó ĐẠT (lab A4-#, A2-#, C3 không tính). Phần chung, hoặc tệp bàn nhiều bài, đọc sau L7.3.
> 4. Tra sớm thì được, nhưng **ghi "đã lộ" vào sổ** cho bài liên quan.

1. **`04-ROADMAP-LAB.md`: phiếu lab.** Bắt đầu ở Buổi 0 (§3). Gồm 20 bài mở (L0.1…L7.3, trừ L6.3), cùng hai cổng đóng: L6.3 và L8.
2. Bài nào ĐẠT thì mới mở mục tương ứng của bài đó trong **`04-DAP-AN-LAB.md`** (đáp án).
3. Tra cứu (theo luật đọc ở trên):
   - **`00-DANH-MUC-HIEU-TU-GOC.md`**: tra theo ID, 46 mục từ 0.1 tới 6.6, cùng T7 và T8. Kèm mindset từng người (T7.1).
   - **`03-BAN-CHAT-TU-LOI-RA-NGOAI.md`**: bản chất 5 vòng V0 → V4, và bảng 18 giới hạn.
   - **`01-LUONG-ROADMAP-EAIS.md`**: luồng roadmap của EAIS. Đã đổi hướng mấy lần, đang ở đâu, quyết định nào đang treo.
   - **`02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md`**: phiếu câu hỏi "vì sao" theo từng tầng, và cách học.

## 2. Có gì trong thư mục

| Tệp / thư mục | Là gì | Trạng thái soát độc lập |
|---|---|---|
| `00-DANH-MUC…` | bản đồ tra cứu theo ID | O3, O5 phần B; AU5D vòng 5 **DAT** (06/11) |
| `01-LUONG-ROADMAP-EAIS.md` | luồng roadmap EAIS | O4 DAT; AU5E vòng 2 **DAT** (06/11) |
| `02-MUC-LUC…` | phiếu câu hỏi mindset | O3, O5 phần B; AU5E vòng 2 **DAT** (06/11) |
| `03-BAN-CHAT…` | bản chất từ lõi ra ngoài | O5 hai vòng; AU5C vòng 5 **DAT** (06/11) |
| `04-ROADMAP-LAB.md` | phiếu lab | AU1–AU4; AU5A vòng 1–7 KHONG-DAT (lớp "luật đọc" lặp 4 vòng ⇒ đổi khuôn: một luật đọc duy nhất), **vòng 8 DAT** (06/11) |
| `04-DAP-AN-LAB.md` | đáp án lab, kèm nhật ký audit | AU5B vòng 3 **DAT** (06/11) |
| `bao-cao-agent/` | báo cáo agent (A, AU, AU5A…E, B, C, D, LW, O, R, RM, RN); số tệp và số dòng: `ls bao-cao-agent \| wc -l`, `cat bao-cao-agent/*.md \| wc -l` | **lời khai**, là nguồn của các tệp 00–04 |
| `log/NHAT-KY.md` | nhật ký 05–06/11: việc đã làm, số đã đo, quyết định | — |
| `log/HANG-DOI.md` | hàng đợi các đợt agent | — |
| `log/cong-cu/` | `do_phu.py` (đo độ phủ đọc từ transcript), `trich.py` (rút báo cáo cuối từ transcript) | — |
| `log/phu/` | brief giao agent (`chung*.md`) và danh sách tệp đã đọc (`*.files`) | đường dẫn trong đó là đường dẫn tuyệt đối trên máy |

**Luồng EAIS đọc ở đâu** (đọc trước khi bài liên quan ĐẠT là chấp nhận lộ phần "Đáp án EAIS"; ghi vào sổ). Các luồng thật nằm trong mã. Bản đọc trọn ghi ở `bao-cao-agent/`:
- **B1**: đường hỏi S0 → S10;
- **B2**: dữ liệu, truy hồi, đo;
- **B3**: lệnh C0–C7, Postgres, HTTP, các cổng;
- **B4**: tenant mẫu, cầu chat.

Bản tóm tắt nằm ở `01` §4 và `03` §1–§2 (đáp án, theo luật đọc §1).

## 3. Hệ ID: mọi thứ tra theo mã

| Mã | Nghĩa | Nằm ở |
|---|---|---|
| **0.1 → 6.6** (46 mục, nhóm T0–T6) | khái niệm cần hiểu, từ token (0.1) tới kiến trúc và chi phí (6.6). Mỗi mục có: hiểu gì, tự kiểm, bài nào, đáp án EAIS `tệp:dòng`, mindset | `00` §C |
| **T7, T7.1, T8** | mindset đọc ngang mọi tầng; mục lục ý của từng người; cổng đóng | `00` §C |
| **L0.1 → L7.3**, **L8** | 20 bài mở; L6.3 (đóng); L8 (đóng) | `04-ROADMAP-LAB` §4 (phiếu) · `04-DAP-AN-LAB` (đáp án) |
| **V0, V1, V2a, V2b, V3, V4** | năm vòng bản chất, từ lõi model ra ngoài. Tiêu đề mỗi vòng ghi luôn ID và bài liên quan | `03` §2 |
| **S0 → S10** | 11 bước đường hỏi trong mã EAIS (ACCEPT → RESPOND) | `CLAUDE.md` §11 của EAIS · `bao-cao-agent/B1` |
| **C0 → C7** | các lệnh thực thi tất định của EAIS | `bao-cao-agent/B3` |
| **K1 → K27** | lệnh đã chạy để kiểm luồng roadmap (chạy lại được) | `01` cuối tệp |
| **A, AU, B, C, D, LW, O, R, RM, RN** + số | mã báo cáo agent (A: đọc lần đầu · B: đọc trọn mã · C: repo vệ tinh · D: bản chất · RM/RN: roadmap · R1: nguồn gốc · O: soát độc lập · AU: audit roadmap lab) | `bao-cao-agent/` · trạng thái từng mã ở `log/HANG-DOI.md` |

**Một khái niệm đi qua các tệp thế nào.** Lấy 0.2 (dự đoán token kế tiếp) làm ví dụ:
- `00` 0.2 trỏ sang bài L0.1, L1.2 (mở sau khi hai bài đó ĐẠT);
- trong `03`, nó thuộc vòng V0.

## 4. Chỗ đặt code lab: ĐÃ CHỐT 06/11 → `lab/`

- Code lab nằm ở `lab/` trong thư mục này: Go module `lo`, có **git riêng** (chỉ cục bộ, không có remote).
- Cổng kiến trúc của EAIS (`architecture_test.go`, hàm `sharedGoFiles`) đã thêm **một dòng** để bỏ qua `docs/sources`, giống cổng danh tính. Dòng này ở commit `d0d9554` của EAIS.
- Bảng chân trị đã chạy (`go test -count=1 -run 'TestSharedCodeHasNoDomainLiterals$' .`, `GOPROXY=off GOTOOLCHAIN=go1.26.4`), dùng một tệp thử chứa "lít dầu"; cột "sau khi sửa" lưu ở `log/cong-kien-truc-sau-sua-0611.txt`:

  | tệp thử đặt ở | trước khi sửa | sau khi sửa |
  |---|---|---|
  | `docs/sources/lo-luyen/lab/` | ĐỎ | XANH |
  | `docs/zz_probe_gate/` | — | ĐỎ (cổng vẫn chặn ngoài `docs/sources`) |

- Khung đã dựng (commit `cc0c9aa` trong `lab/`): `core/` (anh tự gõ, có luật deny `Edit(/core/**)`), `wire/`, `cases/`, `runs/`, `cmd/`, `SO.md`. Ngoài ra có `.env` (quyền 600, bị git bỏ qua; chỉ mới điền `LO_SUBLLM_URL`, còn lại anh tự điền).

## 5. Luật đang áp

- **Git:** lò được commit vào repo EAIS (theo lệnh chủ dự án 06/11), trừ `lab/` và `log/phu/*.files` (danh sách đường dẫn có tên thư mục case khách). `lab/` có git riêng và **phải** commit dòng Đoán.
- **Repo EAIS đã private.** Đo 06/11 10:58 khi chưa đăng nhập (`curl` API GitHub): trả **404**, trong khi đối chứng dương `golang/go` trả 200 (`log/trang-thai-dich-vu-repo-0611.txt`, có ghi lệnh). Lần đo trước đó trong cùng ngày trả 200 (không lưu đầu ra).
- **subllm** đang chạy ở `127.0.0.1:18080`: bật 06/11, môi trường sạch, `/healthz` trả 200. Tắt bằng `pkill -x subllm`.
- Chỉ dùng dữ liệu giả. Không đưa dữ liệu hay tên khách vào lò. Không ghi cứng tên nhà cung cấp hay model trong mã: các giá trị đó để trong `.env` của lò.
- Không mở vòng đọc hay audit mới trước khi có bài lab đầu tiên ĐẠT. Lý do: cả 4 tệp tổng hợp đều KHONG-DAT ở lượt soát đầu, cùng một lớp lỗi; xem `log/NHAT-KY.md` (đáp án, theo luật đọc §1).
