# Năm bản chưa chọn — giữ trong main dạng patch (11/11/2026)

> **Vì sao là patch, không phải mã chạy:** năm cây làm việc dưới đây sửa CÙNG các tệp mà cây chính `w-prov` (đã gộp vào main, xem
> `docs/bao-cao/2026-11-11-gop-main.md`) cũng sửa, mỗi bản một kiểu khác. Gộp tất cả thành một cây chạy được thì phải chọn từng tệp một — đó là
> quyết định của chủ dự án, không phải của người gộp. Nên mỗi bản được giữ nguyên vẹn ở đây, áp lại được đúng gốc của nó.
> Bỏ ra ngoài: tệp chạy đã biên dịch `eais` (22 MB) ở gốc mỗi cây.

| bản | gốc | tệp | sửa muộn nhất | khác bản đã gộp (`w-prov`) |
|---|---|---|---|---|
| `wp-a.patch` | `f24c0e9` | 37 | 03/11 09:48 | 20 tệp cùng tên khác nội dung (5 ở `cmd/chatbridge/`, 4 ở `intelligence/models/`, 3 ở `core/pipeline/`) |
| `wp-b.patch` | `f24c0e9` | 45 | 02/11 19:41 | 28 tệp khác; 3 tệp `w-prov` không có |
| `wp-s1.patch` | `f24c0e9` | 39 | 02/11 20:31 | 22 tệp khác |
| `w-s2.patch` | `f24c0e9` | 7 | 02/11 11:26 | 4 tệp khác (`data/normalization/`); 3 tệp `w-prov` không có; cây ở nhánh `ko/s2-so-va-tach-y` (0 commit riêng) |
| `w-i.patch` | `c4f6f6e` | 51 | 26/10 17:15 | 25 tệp khác; 34/51 tệp đã y hệt main (phần còn lại là bản cũ trước các commit 27/10) |

Số trong bảng đo ngày 11/11 bằng `git status --porcelain --untracked-files=all` và `cmp` từng tệp giữa các cây. Vai của từng bản `wp-*` không được ghi
trong repo; bản đồ máy (`~/AGENTS.md`) chỉ ghi `w-prov` là cây làm việc chính. Đó là lý do `w-prov` là bản được gộp làm mã chạy.

## Áp lại một bản

```bash
git worktree add --detach /tmp/ban-wp-a f24c0e9          # w-i.patch thì dùng gốc c4f6f6e
git -C /tmp/ban-wp-a apply "$PWD/docs/bao-cao/2026-11-11-ban-chua-chon/wp-a.patch"   # chạy ở gốc repo
```

Đã kiểm 11/11: áp cả năm bản lên đúng gốc rồi so `cmp` từng tệp với cây gốc — lệch 0 tệp ở cả năm bản.
