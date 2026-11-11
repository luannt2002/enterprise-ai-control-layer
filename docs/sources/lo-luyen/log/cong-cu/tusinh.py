# Quét đột biến TỰ SINH cho lab của lò (công cụ của người viết, chạy TRƯỚC khi gửi soát độc lập).
# Sinh đột biến theo các kiểu người soát vòng 4–8 đã dùng, chạy TOÀN BỘ test của gói, in đột biến còn sống.
# Đột biến sống chưa phải lỗi: người viết xét từng cái theo bảng luật đóng (README 6.1) — phá luật trong bảng hay điều
# tệp keyword khẳng định thì thêm test + dòng dotbien.tsv; không thì ghi "ngoài bảng". Không biên dịch được thì bỏ qua.
# Bỏ thân func main (chỉ in), tệp _test.go và lab/cong. Chạy:
#   python3 -I log/cong-cu/tusinh.py <thư mục lab> [tiền tố gói, vd kw13] > song.tsv
import os, re, subprocess, sys, shutil, tempfile
from concurrent.futures import ThreadPoolExecutor

LAB = os.path.abspath(sys.argv[1])
LOC = sys.argv[2] if len(sys.argv) > 2 else ''
LUONG = 4

def che_chuoi(dong):
    """Thay nội dung chuỗi và chú thích bằng dấu cách để toán tử trong chuỗi không bị đột biến."""
    out, i, n = [], 0, len(dong)
    while i < n:
        c = dong[i]
        if dong.startswith('//', i):
            out.append(' ' * (n - i)); break
        if c in '"`\'':
            j = i + 1
            while j < n and dong[j] != c:
                j += 2 if (dong[j] == '\\' and c != '`') else 1
            out.append(c + ' ' * (min(j, n) - i - 1) + (c if j < n else '')); i = j + 1; continue
        out.append(c); i += 1
    return ''.join(out)

def thay_ma(dong, mau, moi, ten):
    """Đột biến từng chỗ khớp `mau` trong phần MÃ (ngoài chuỗi, chú thích)."""
    ma = che_chuoi(dong)
    for m in re.finditer(mau, ma):
        yield ten, dong[:m.start()] + m.expand(moi) + dong[m.end():]

def dot_bien(dong, trong_bang=False):
    s = dong.strip()
    if not s or s.startswith('//') or s.startswith('import') or s.startswith('package'):
        return
    for ten, mau, moi in [
        ('bỏ ToLower', r'strings\.ToLower\(', 'strings.TrimSpace('),
        ('bỏ TrimSpace', r'strings\.TrimSpace\(', 'strings.ToLower('),
        ('byte thay ký tự', r'len\(\[\]rune\(', 'len(([]byte)('),
        ('<= thành <', r'<=', '<'), ('< thành <=', r'(?<![<-])<(?![=<-])', '<='),
        ('>= thành >', r'>=', '>'), ('> thành >=', r'(?<![->])>(?![=>])', '>='),
        ('== thành !=', r'==', '!='), ('!= thành ==', r'!=', '=='),
        ('&& thành ||', r'&&', '||'), ('|| thành &&', r'\|\|', '&&'),
        ('bỏ phủ định', r'(?<![!=])!(?!=)', ''),
        ('số +1', r'(?<=[<>=] )(\d+)\b', None),
        ('EqualFold thành ==', r'strings\.EqualFold\(([^,()]+),', r'(\1) == ('),
    ]:
        if moi is None:
            ma = che_chuoi(dong)
            for m in re.finditer(mau, ma):
                yield ten, dong[:m.start()] + str(int(m.group(1)) + 1) + dong[m.end():]
            continue
        yield from thay_ma(dong, mau, moi, ten)
    # regex trong MustCompile: bỏ neo ^ / $ / \b
    for m in re.finditer(r'MustCompile\(`([^`]*)`\)', dong):
        r = m.group(1)
        for ten, r2 in [('bỏ neo ^', r[1:] if r.startswith('^') else None), ('bỏ neo $', r[:-1] if r.endswith('$') else None),
                        ('bỏ \\b', r.replace('\\b', '', 1) if '\\b' in r else None),
                        ('\\S+ thành chữ số', r.replace('\\S+', '[A-Za-z0-9]+', 1) if '\\S+' in r else None)]:
            if r2 is not None:
                yield ten, dong[:m.start(1)] + r2 + dong[m.end(1):]
    # danh sách đóng chuỗi (khai báo tập từ, không phải dòng dữ liệu của bảng ca): bớt từng phần tử
    for m in re.finditer(r'"[^"\\]*"(?:\s*:\s*true)?,\s*', dong):
        if dong.count('"') >= 6 and not trong_bang and not s.startswith('{') and not s.startswith('"'):
            yield 'bớt phần tử', dong[:m.start()] + dong[m.end():]
    # tắt một vế của điều kiện if / case: chuỗi "||" thì thay từng vế bằng false, chuỗi "&&" thì bằng true
    ma = che_chuoi(dong)
    m = re.match(r'^(\s*(?:\} else )?(?:if|case) )(.*?)(\s*[{:]\s*(?://.*)?)$', ma)
    if m:
        a, b = m.start(2), m.end(2)
        dk = ma[a:b]
        for toan, thay in (('||', 'false'), ('&&', 'true')):
            sau, cat, d = [], [], 0
            for i, c in enumerate(dk):
                d += c in '([{'
                d -= c in ')]}'
                if d == 0 and dk.startswith(toan, i) and not dk.startswith(toan + toan[0], i):
                    cat.append(i)
            if not cat:
                continue
            bien = [0] + [i + 2 for i in cat]
            cuoi = cat + [len(dk)]
            for i, j in zip(bien, cuoi):
                ve = dong[a + i:a + j]
                if ';' in dk[:cuoi[0]] and i == 0:
                    continue  # vế đầu chứa câu khởi tạo "x := …;": không thay
                trai = len(ve) - len(ve.lstrip())
                phai = len(ve) - len(ve.rstrip())
                yield 'tắt một vế', dong[:a + i + trai] + thay + dong[a + j - phai:]
            break
    # tắt nhánh: điều kiện một vế (không có && / || ở tầng ngoài) của if / case thành false; bỏ qua nhánh err
    if m:
        dk = ma[m.start(2):m.end(2)]
        d, nhieu = 0, False
        for i, c in enumerate(dk):
            d += c in '([{'
            d -= c in ')]}'
            if d == 0 and (dk.startswith('&&', i) or dk.startswith('||', i)):
                nhieu = True
        a0 = m.start(2) + (dk.index(';') + 1 if ';' in dk else 0)
        if not nhieu and 'err' not in dk and dk.strip() != 'default' and dong[a0:m.end(2)].strip():
            ve = dong[a0:m.end(2)]
            yield 'tắt nhánh', dong[:a0] + (' ' if ';' in dk else '') + 'false' + dong[m.end(2):]
    # lùi biên: số sau phép so trừ 1; tên sau < / > thành (tên - 1)
    for mm in re.finditer(r'(?<=[<>=] )(\d+)\b', ma):
        if int(mm.group(1)) > 0:
            yield 'số -1', dong[:mm.start()] + str(int(mm.group(1)) - 1) + dong[mm.end():]
    for mm in re.finditer(r'(?:(?<=[<>] )|(?<=[<>]= ))([a-zA-Z_]\w*)\b(?![.(\[])', ma):
        if mm.group(1) not in ('nil', 'true', 'false'):
            yield 'tên -1', dong[:mm.start()] + '(' + mm.group(1) + ' - 1)' + dong[mm.end():]
    # regex: bớt một lựa chọn trong nhóm (a|b|c); đổi lượng từ \d+ → \d{2,}, {a,b} → {a+1,b} / {a,b-1}
    for m3 in re.finditer(r'MustCompile\(`([^`]*)`\)', dong):
        r, g0 = m3.group(1), m3.start(1)
        for mg in re.finditer(r'\(\??:?([^()]*\|[^()]*)\)', r):
            alts = mg.group(1).split('|')
            for k in range(len(alts)):
                con = '|'.join(alts[:k] + alts[k + 1:])
                yield 'regex bớt lựa chọn', dong[:g0 + mg.start(1)] + con + dong[g0 + mg.end(1):]
        for mq in re.finditer(r'\\d\+', r):
            yield 'regex lượng từ', dong[:g0 + mq.start()] + '\\d{2,}' + dong[g0 + mq.end():]
        for mq in re.finditer(r'\{(\d+),(\d+)\}', r):
            lo, hi = int(mq.group(1)), int(mq.group(2))
            for lo2, hi2 in ((lo + 1, hi), (lo, hi - 1), (max(lo - 1, 0), hi)):
                if lo2 <= hi2 and (lo2, hi2) != (lo, hi):
                    yield 'regex lượng từ', dong[:g0 + mq.start()] + '{%d,%d}' % (lo2, hi2) + dong[g0 + mq.end():]
    # tập ký tự truyền cho ContainsAny / IndexAny / Trim…: bớt ký tự đầu, ký tự cuối
    for m4 in re.finditer(r'(?:ContainsAny|IndexAny|Trim|TrimLeft|TrimRight)\([^,()]+, "([^"\\]{2,})"\)', dong):
        t = m4.group(1)
        for t2 in (t[1:], t[:-1]):
            yield 'bớt ký tự trong tập', dong[:m4.start(1)] + t2 + dong[m4.end(1):]
    # chỉ duyệt phần tử đầu của vòng range (người soát vòng 9 dùng kiểu này)
    m2 = re.match(r'^(\s*for .*:?= range )([\w.\[\]]+)( \{.*)$', dong)
    if m2 and not m2.group(2).isdigit():
        yield 'chỉ phần tử đầu', m2.group(1) + m2.group(2) + '[:1]' + m2.group(3)
    # bỏ câu lệnh
    if re.match(r'^\s*(break|continue)\s*$', dong) or re.match(r'^\s*\w+(\.\w+)* = append\(', dong) or \
       re.match(r'^\s*\w+(\+\+|--)\s*$', dong) or re.match(r'^\s*sort\.\w+\(', dong):
        ind = dong[:len(dong) - len(dong.lstrip())]
        yield 'bỏ câu lệnh', ind + '_ = 0 // ' + s
    if re.match(r'^\s*return (true|false)\b', dong):
        yield 'đảo return bool', dong.replace('return true', 'return \x00').replace('return false', 'return true').replace('return \x00', 'return false')

def cac_dot_bien():
    for goi_kw in sorted(os.listdir(LAB)):
        if not re.match(r'kw\d\d$', goi_kw) or not goi_kw.startswith(LOC[:4] or 'kw'):
            continue
        for goi in sorted(os.listdir(os.path.join(LAB, goi_kw))):
            d = os.path.join(goi_kw, goi)
            if LOC and not d.startswith(LOC) or not any(f.endswith('_test.go') for f in os.listdir(os.path.join(LAB, d))):
                continue
            for f in sorted(os.listdir(os.path.join(LAB, d))):
                if not f.endswith('.go') or f.endswith('_test.go'):
                    continue
                dong = open(os.path.join(LAB, d, f), encoding='utf-8').read().split('\n')
                trong_main = trong_bang = False
                for i, l in enumerate(dong):
                    if re.match(r'^var \w+ = \[\](?!string|int|byte|rune|float64)\w+\{$', l):
                        trong_bang = True
                    elif l.startswith('}'):
                        trong_bang = False
                    if l.startswith('func main()'):
                        trong_main = True
                    elif l.startswith('func ') or l.startswith('var ') or l.startswith('const ') or l.startswith('type '):
                        trong_main = False
                    if trong_main:
                        continue
                    for ten, moi in dot_bien(l, trong_bang):
                        if moi != l:
                            yield d, f, i, ten, l, moi

def chay(viec, cay):
    d, f, i, ten, cu, moi = viec
    p = os.path.join(cay, d, f)
    goc = open(p, encoding='utf-8').read()
    dong = goc.split('\n'); dong[i] = moi
    open(p, 'w', encoding='utf-8').write('\n'.join(dong))
    try:
        r = subprocess.run(['go', 'test', '-count=1', './' + d], cwd=cay, capture_output=True, text=True, timeout=120,
                           env={**os.environ, 'GOTOOLCHAIN': 'local', 'GOFLAGS': ''})
        out = r.stdout + r.stderr
        if r.returncode == 0:
            return 'SỐNG'
        if '[build failed]' in out or '[setup failed]' in out or 'vet:' in out:
            return 'KHÔNG BIÊN DỊCH'
        return 'ĐỎ'
    except subprocess.TimeoutExpired:
        return 'QUÁ GIỜ'
    finally:
        open(p, 'w', encoding='utf-8').write(goc)

def main():
    viec = list(cac_dot_bien())
    tam = tempfile.mkdtemp(prefix='tusinh-')
    cay = []
    for k in range(LUONG):
        c = os.path.join(tam, str(k))
        shutil.copytree(LAB, c, ignore=shutil.ignore_patterns('.env*', 'runs'))
        cay.append(c)
    # mỗi luồng một cây: gán việc theo gói để hai luồng không sửa cùng tệp
    nhom = [[] for _ in range(LUONG)]
    goi = sorted({v[0] for v in viec})
    for v in viec:
        nhom[goi.index(v[0]) % LUONG].append(v)
    dem = {}
    def lam(k):
        kq = []
        for v in nhom[k]:
            r = chay(v, cay[k]); kq.append((v, r))
        return kq
    with ThreadPoolExecutor(LUONG) as ex:
        tat = [x for kq in ex.map(lam, range(LUONG)) for x in kq]
    for (d, f, i, ten, cu, moi), r in sorted(tat, key=lambda x: (x[0][0], x[0][1], x[0][2])):
        dem[r] = dem.get(r, 0) + 1
        if r in ('SỐNG', 'QUÁ GIỜ'):
            print('\t'.join([r, d, f'{f}:{i + 1}', ten, cu.strip(), moi.strip()]))
    print('# ' + ' · '.join(f'{k} {v}' for k, v in sorted(dem.items())) + f' · tổng {len(tat)} · cây tạm {tam}', file=sys.stderr)

if __name__ == '__main__':
    main()
