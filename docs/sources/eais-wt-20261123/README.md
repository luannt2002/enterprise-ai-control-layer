# eais-wt: lưu trữ ngày 23/11/2026

Thư mục `~/application/opensource/eais-wt` (524 MB, nằm ngoài git) đã được gom vào đây ngày 23/11/2026, rồi chuyển vào thùng rác của máy cũ. Trước khi gom đã kiểm: không còn gì dùng thư mục này (0 tiến trình, pm2, cron, systemd, symlink; các cổng 18190, 18580, 18080 không nghe).

## Có gì ở đây

| Ở đây | Nguồn cũ | Ghi chú |
|---|---|---|
| `worktree/<tên>.patch`, `worktree/MANIFEST.tsv` | 7 worktree: w-prov, w-i, wp-a, wp-b, wp-s1, w-s2, w-ko | Patch đủ: tính từ commit gốc tới trạng thái lúc gom, kể cả tệp chưa theo dõi. Trừ binary `eais` tự build. MANIFEST ghi commit gốc và băm cây đích. |
| `cong-cu/` | `eais-wt/bin/*`, `shim/go`, `pg-ben.override.yml` | Script vận hành cầu Zalo và EAIS của case KO, kèm các bản `.truoc-*`. Thư mục đổi tên thành `cong-cu` vì `.gitignore` chặn mọi thư mục `bin/`. Script vẫn trỏ đường dẫn `eais-wt/...` cũ: đây là bản lưu, không chạy được nguyên trạng. |
| `out/` | `eais-wt/out/` | Kết quả đo, log, patch theo từng lượt (`ko*`, `v5`, `v6`…), kho KO `out/eais-ko/data/kieu-oanh-son` (820 tệp md). `out/eais-kt/data` trùng y hệt `out/eais-ko/data` (`diff -r` ra 0 khác) nên không chép hai lần. Ba thư mục có mã `.go` (`cau-ban-dang-chay`, `cau-t16`, `cau-t16b`) được nén thành `.tgz` để gofmt và `go vet ./...` của CI không quét. 34 tệp `*.out` thêm bằng `git add -f`. |
| `nhi-phan.tsv` | 18 binary (`chatbridge*`, `eais*`, `winreport`) | **Không** đưa lên git (~330 MB, dựng lại được). Không binary nào đóng dấu `vcs.revision`, nên dựng lại từ patch tương ứng sẽ ra bản cùng chức năng nhưng không trùng byte. Bản gốc nằm trong thùng rác của máy cũ cho tới khi thùng rác bị dọn. |
| `.env.kiem-thu`, `.env.eais-ko-truoc-du-phong-0411` | `env-kiem-thu` (43 biến), `out/eais-ko/.env-truoc-du-phong-0411` | **Bí mật**, bị `.gitignore` chặn (`.env.*`), chỉ có trên máy. Mang tay sang máy mới như các tệp `.env` khác. |

## Tái dựng một worktree

```bash
n=wp-b
b=$(awk -v n=$n '$1==n {print $2}' docs/sources/eais-wt-20261123/worktree/MANIFEST.tsv)
git worktree add --detach ../thu-$n "$b"
git -C ../thu-$n apply --binary "$PWD/docs/sources/eais-wt-20261123/worktree/$n.patch"
```

Kiểm lại: `git -C ../thu-$n add -A && git -C ../thu-$n write-tree` phải ra đúng cột `cay_dich` của MANIFEST.

## Logic trong các worktree đã ở đâu

- **w-prov:** đã vào main ở `b44ff5d`. Trên 83 tệp w-prov đổi, main chứa đủ mọi dòng của nó; main chỉ có thêm dòng ở `.env.example` và `docs/CHO-QUYET-DINH.md`.
- **w-i, w-s2:** patch trùng từng byte với bản ở `docs/bao-cao/2026-11-11-ban-chua-chon/`.
- **wp-a, wp-b, wp-s1:** patch ở đây là trạng thái thật lúc gom; nội dung khác bản ngày 11/11 ở `cmd/chatbridge/main.go`.
- **w-ko:** không có thay đổi; gốc `f24c0e9` đã nằm trong main.
- **Chưa gộp vào mã:** phần của wp-a, wp-b, wp-s1 chưa vào mã sản phẩm. Ngày 11/11, hai vòng soát độc lập đều KHONG-DAT cùng một lớp lỗi (gộp làm đổi hành vi mặc định của mọi pack), nên phải chờ chủ dự án chọn khuôn; xem memory `eais-main-mot-dong-1111`.

## Quét bí mật (theo giá trị, kể cả nội dung trong `.tgz`)

Ra 64 phát hiện, tất cả đều là fixture test của tính năng che khoá (`sk-…` trong câu hỏi giả) hoặc báo nhầm (`PromptTokens: …`).
- 12 trên 14 giá trị bị bắt đã có sẵn trong main.
- 2 giá trị còn lại là cùng một fixture dạng `sk-proj-Abc123DeF456…`, nằm trong bảng ca test `M126` ở `out/ko9-l2-2810.patch:599-600`.
