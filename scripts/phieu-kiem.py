#!/usr/bin/env python3
"""Phễu kiểm định một lượt hỏi có đáp án chuẩn: mỗi Ý BẮT BUỘC của đáp án chết ở TẦNG nào.

    python3 -I scripts/phieu-kiem.py --ca <ca.yaml> --kho <thư mục .md của kho> --lan <thư mục lần chạy> [--lan …]
        [--eais <url gốc EAIS>] [--json <ra.json>] [--so <ra.json lần trước>] [--soi-ro <lời dặn / luật> …]
    python3 -I scripts/phieu-kiem.py --tu-kiem

Mỗi ý, mỗi lần chạy, xếp vào MỘT tầng theo thứ tự (dừng ở tầng đầu tiên trả lời được):
    KHỚP           câu trả lời của câu đó có một dấu hiệu của ý
    KHO            không tài liệu nào trong kho có dấu hiệu — thiếu dữ liệu (hoặc ý là kiến thức nghề ngoài kho)
    MODEL          đoạn chứa ý (dò bằng câu diễn ý) ĐÃ được đưa cho câu đó mà bài không dùng
    ĐƯA-TÀI-LIỆU   tài liệu chứa ý đã được đưa nhưng không xác định được đúng đoạn (tầng tra hẹp, hoặc model bỏ qua)
    TRA-TỪ         kho có, câu diễn ý tra ra đoạn chứa ý, nhưng câu tra thật không đưa — lệch từ ngữ / xếp hạng
    TRA            kho có chữ, cả câu diễn ý cũng không tra ra
Dữ liệu riêng của tenant (ý, dấu hiệu, câu diễn ý, cụm rào, nhãn đánh số câu) nằm trong tệp ca, không nằm ở đây.
Lần chạy = thư mục có luot/*.jsonl (nhật ký lượt của cầu: tra_loi, doan_dua). Câu diễn ý gọi POST <eais>/v1/evidence, khoá đọc từ biến
môi trường EAIS_TOKEN (không qua argv). --so: so theo TÊN ý với kết quả lần trước; có ý từ KHỚP tụt xuống thì mã thoát 1 (cổng).
--soi-ro: cổng chống RÒ ĐÁP ÁN — tệp lời dặn / luật nào chung từ ≥ ro_toi_da (mặc định 1) cụm ro_cum (mặc định 5) từ liên tiếp với đáp án
(ngoài cụm đề bài cũng có) thì mã thoát 1. Cụm 4 từ chặn oan thuật ngữ ("độ cứng bút chì"); đo 03/11: 5 từ chặn v4 / v4.1 (2 cụm), qua bản sạch (0).
"""
import argparse
import glob
import json
import os
import re
import sys
import tempfile
import unicodedata
import urllib.request

import yaml

TANG = ["KHỚP", "MODEL", "ĐƯA-TÀI-LIỆU", "TRA-TỪ", "TRA", "KHO"]


DASH = str.maketrans({"–": "-", "—": "-", "µ": "μ"})  # gạch ngang dài / micro ký hiệu: cùng một chữ, khác mã Unicode


def N(s):
    return " ".join(unicodedata.normalize("NFC", s or "").lower().translate(DASH).split())


def L(s):
    """Như N nhưng GIỮ xuống dòng (tách "Câu N" ở đầu dòng cần nó)."""
    return "\n".join(" ".join(x.split()) for x in unicodedata.normalize("NFC", s or "").lower().translate(DASH).splitlines())


def has(text, marks):
    t = N(text)
    return any(N(m) in t for m in marks)


def doc_of(chunk_id):
    return re.split(r"[@#]", chunk_id, maxsplit=1)[0]


def split_numbered(text, label):
    """Tách chữ theo "<nhãn> N." / "<nhãn> N:" ở đầu dòng → {N: đoạn}. Số lặp chỉ giữ lần đầu."""
    t, out = L(text), {}
    marks = [(m.group(1), m.start()) for m in re.finditer(rf"(?m)^\W*{re.escape(N(label))}\s*(\d{{1,3}})\s*[.:]", t)]
    seen = []
    for k, s in marks:
        if k not in dict(seen):
            seen.append((k, s))
    for i, (k, s) in enumerate(seen):
        out[k] = t[s:seen[i + 1][1] if i + 1 < len(seen) else len(t)]
    return out


def load_kho(folder):
    """{id tài liệu: chữ đã chuẩn hoá} từ các tệp .md (id lấy ở đầu tệp, không có thì tên tệp)."""
    out = {}
    for p in glob.glob(os.path.join(folder, "**", "*.md"), recursive=True):
        s = open(p, encoding="utf-8").read()
        m = re.search(r"(?m)^id:\s*(\S+)", s[:400]) if s.startswith("---") else None
        out[m.group(1) if m else os.path.splitext(os.path.basename(p))[0]] = N(s)
    return out


def load_run(folder, message_id):
    rec = None
    for p in sorted(glob.glob(os.path.join(folder, "luot", "*.jsonl"))):
        for line in open(p, encoding="utf-8"):
            r = json.loads(line)
            if str(r.get("message_id")) == str(message_id):
                rec = r  # lần cuối của tin đó
    if rec is None:
        sys.exit(f"{folder}: không có lượt message_id={message_id} trong luot/*.jsonl")
    return rec


def probe(eais, token, text, marks, k=8):
    """id các đoạn trả về cho câu diễn ý mà CÓ dấu hiệu của ý."""
    req = urllib.request.Request(eais.rstrip("/") + "/v1/evidence", json.dumps({"text": text, "k": k}).encode(),
                                 {"Content-Type": "application/json", "Authorization": "Bearer " + token})
    with urllib.request.urlopen(req, timeout=60) as r:
        ev = json.load(r).get("evidence") or []
    return [e["id"] for e in ev if has(N(e.get("text", "")), marks)]


def classify(answer, kho_docs, given, probe_ids):
    if answer is not None and has(answer, MARKS):
        return "KHỚP"
    if not kho_docs:
        return "KHO"
    if given and set(probe_ids) & set(given):
        return "MODEL"
    if given and kho_docs & {doc_of(i) for i in given}:
        return "ĐƯA-TÀI-LIỆU"
    return "TRA-TỪ" if probe_ids else "TRA"


MARKS = []  # dấu hiệu của ý đang xét (classify đọc qua biến này để chữ ký gọn)


def run(ca, kho, runs, prober):
    global MARKS
    label = ca.get("nhan_cau", "Câu")
    hedges = ca.get("cau_rao", [])
    key = {}
    if ca.get("dap_an"):
        s = open(ca["dap_an"], encoding="utf-8").read()
        if ca.get("dap_an_tu"):
            s = s[s.find(ca["dap_an_tu"]):]
        key = split_numbered(s, label)
    recs = [load_run(r, ca["message_id"]) for r in runs]
    answers = [split_numbered(r.get("tra_loi", ""), label) for r in recs]
    givens = [{str(g.get("cau", "")): g.get("doan") or [] for g in r.get("doan_dua") or []} for r in recs]
    rows = []
    for y in ca["y_bat_buoc"]:
        MARKS = y["tu_khoa"]
        q = str(y["cau"])
        nm = [N(m) for m in MARKS]
        kd = {d for d, body in kho.items() if any(m in body for m in nm)}  # thân kho đã chuẩn hoá lúc nạp
        pid = prober(y["dien_y"], MARKS) if prober and y.get("dien_y") and kd else []
        tang = [classify(a.get(q), kd, g.get(q), pid) for a, g in zip(answers, givens)]
        rows.append({"cau": q, "ten": y["ten"], "loai": y.get("loai", ""), "tang": tang, "kho": sorted(kd)[:6], "so_tai_lieu": len(kd),
                     "dien_y_ra": pid[:4], "co_nhat_ky_doan_dua": [q in g for g in givens]})
    lens = []
    for q in sorted({str(y["cau"]) for y in ca["y_bat_buoc"]}, key=int):
        lens.append({"cau": q, "dap_an": len(key.get(q, "")), "bai": [len(a.get(q, "")) for a in answers],
                     "rao": [sum(a.get(q, "").count(N(h)) for h in hedges) for a in answers]})
    # lượt có câu tra lỗi (EAIS bận / hạn mức phía sau) đo một hệ khác: 03/11 chạy 2 lần song song ⇒ 503, một câu nhận 0 đoạn, điểm tụt oan
    errs = [sum(1 for k in r.get("kho") or [] if k.get("loi")) for r in recs]
    return {"message_id": ca["message_id"], "lan": runs, "y": rows, "do_dai": lens, "loi_tra": errs}


def report(res):
    out = [f"# Phễu kiểm định — tin {res['message_id']}", "", "Lần chạy: " + " · ".join(f"l{i + 1} = `{r}`" for i, r in enumerate(res["lan"])), ""]
    if any(res["loi_tra"]):
        out += ["**LẦN CHẠY BẨN — câu tra lỗi: " + " · ".join(f"l{i + 1} = {n}" for i, n in enumerate(res["loi_tra"])) + ". Không dùng lần có lỗi để kết luận; chạy lại tuần tự.**", ""]
    out += ["## Tổng theo tầng", "", "| tầng | " + " | ".join(f"l{i + 1}" for i in range(len(res["lan"]))) + " |",
            "|---|" + "---|" * len(res["lan"])]
    for t in TANG:
        out.append(f"| {t} | " + " | ".join(str(sum(r["tang"][i] == t for r in res["y"])) for i in range(len(res["lan"]))) + " |")
    out += ["", f"Tổng ý: {len(res['y'])}. Ý không ổn định giữa các lần: {sum(len(set(r['tang'])) > 1 for r in res['y'])}.", "",
            "## Từng ý", "", "| câu | ý | loại | tầng (theo lần) | kho có (số tài liệu) | diễn ý tra ra |", "|---|---|---|---|---|---|"]
    for r in res["y"]:
        miss = "" if all(r["co_nhat_ky_doan_dua"]) else " (thiếu nhật ký doan_dua)"
        out.append(f"| {r['cau']} | {r['ten']} | {r['loai']} | {' / '.join(r['tang'])}{miss} | {r['so_tai_lieu']} {', '.join(r['kho'][:3])} | {', '.join(r['dien_y_ra'])} |")
    out += ["", "## Độ dài và rào đón", "", "| câu | đáp án (ký tự) | bài (theo lần) | gấp | câu rào |", "|---|---|---|---|---|"]
    for d in res["do_dai"]:
        ratio = " / ".join(f"{b / d['dap_an']:.1f}" for b in d["bai"]) if d["dap_an"] else "?"
        out.append(f"| {d['cau']} | {d['dap_an']} | {' / '.join(map(str, d['bai']))} | {ratio} | {' / '.join(map(str, d['rao']))} |")
    return "\n".join(out) + "\n"


def compare(old, new):
    """Theo TÊN ý (không đếm số): ý KHỚP ở MỌI lần cũ mà mới có lần không KHỚP là TỤT."""
    before = {(r["cau"], r["ten"]): r["tang"] for r in old["y"]}
    tut, len_ = [], []
    for r in new["y"]:
        b = before.get((r["cau"], r["ten"]))
        if b is None:
            continue
        if all(t == "KHỚP" for t in b) and any(t != "KHỚP" for t in r["tang"]):
            tut.append(r)
        elif all(t != "KHỚP" for t in b) and all(t == "KHỚP" for t in r["tang"]):
            len_.append(r)
    missing = sorted(set(before) - {(r["cau"], r["ten"]) for r in new["y"]})
    return tut, len_, missing


def leak(answer_key, text, question_text="", n=5):
    """Cụm n từ của đáp án có trong text (bỏ cụm cũng có trong đề: lời dặn được phép nhắc lại câu hỏi).
    shortcut: chỉ bắt chép gần nguyên văn — rò đã DIỄN ĐẠT LẠI thì lọt (v4.1 rò 3 cơ chế, cổng chỉ thấy 2 cụm); cần người soát đọc lời dặn mỗi lần đổi."""
    w = lambda s: re.findall(r"\w+%?", N(s))
    grams = lambda ws: {" ".join(ws[i:i + n]) for i in range(len(ws) - n + 1)}
    return sorted(grams(w(answer_key)) & grams(w(text)) - grams(w(question_text)))


def self_test():
    d = tempfile.mkdtemp()
    os.makedirs(f"{d}/kho"), os.makedirs(f"{d}/run/luot")
    open(f"{d}/kho/a.md", "w").write("---\nid: TDS-A\n---\nChất A có hoạt chất 33 %. Chống vỏ cam.")
    open(f"{d}/kho/b.md", "w").write("---\nid: SACH-B\n---\nHiệu ứng Marangoni gây miệng núi lửa.")
    open(f"{d}/da.txt", "w").write("ĐÁP ÁN\nCâu 1: 33 %\nCâu 2: vỏ cam\nCâu 3: Marangoni\nCâu 4: BIT\nCâu 5: 33 %")
    open(f"{d}/run/luot/l.jsonl", "w").write(json.dumps({"message_id": "9", "kho": [{"cau_tra": "x", "doan": [], "loi": "503"}], "tra_loi": "Câu 1. hoạt chất 33 %\nCâu 2. láng\nCâu 3. bẩn\nCâu 4. x\nCâu 5. y\nCâu 6. z",
        "doan_dua": [{"cau": "1", "doan": ["TDS-A@v1#1"]}, {"cau": "2", "doan": ["TDS-A@v1#1"]}, {"cau": "5", "doan": ["TDS-A@v1#0"]}]}) + "\n")
    ca = {"message_id": "9", "dap_an": f"{d}/da.txt", "dap_an_tu": "ĐÁP ÁN", "cau_rao": ["chưa thể"], "y_bat_buoc": [
        {"cau": 1, "ten": "33", "tu_khoa": ["33 %"], "dien_y": "x"}, {"cau": 2, "ten": "vỏ cam", "tu_khoa": ["vỏ cam"], "dien_y": "x"},
        {"cau": 3, "ten": "marangoni", "tu_khoa": ["marangoni"], "dien_y": "x"}, {"cau": 4, "ten": "bit", "tu_khoa": ["benzisothiazolinone"], "dien_y": "x"},
        {"cau": 5, "ten": "33 b", "tu_khoa": ["33 %"], "dien_y": "x"}, {"cau": 6, "ten": "tra", "tu_khoa": ["miệng núi lửa"], "dien_y": "x"}]}
    fake = {"vỏ cam": ["TDS-A@v1#1"], "marangoni": ["SACH-B@v1#2"], "33 %": ["TDS-A@v1#1"]}
    res = run(ca, load_kho(f"{d}/kho"), [f"{d}/run"], lambda text, marks: fake.get(marks[0], []))
    got = [r["tang"][0] for r in res["y"]]
    assert got == ["KHỚP", "MODEL", "TRA-TỪ", "KHO", "ĐƯA-TÀI-LIỆU", "TRA"], got
    assert res["do_dai"][0]["dap_an"] > 0 and res["do_dai"][0]["bai"][0] > 0, res["do_dai"]
    old = {"y": [{"cau": "2", "ten": "vỏ cam", "tang": ["KHỚP"]}, {"cau": "3", "ten": "marangoni", "tang": ["TRA"]}, {"cau": "9", "ten": "mất", "tang": ["KHỚP"]}]}
    tut, _, missing = compare(old, res)
    assert [r["ten"] for r in tut] == ["vỏ cam"] and missing == [("9", "mất")], (tut, missing)
    assert "| KHỚP | 1 |" in report(res) and res["loi_tra"] == [1] and "LẦN CHẠY BẨN" in report(res)
    key = "Câu 1: Vì sao dùng A? Phá bọt siloxane len vào vách vi bọt rồi vỡ"
    assert leak(key, "ví dụ: phá bọt siloxane len vào vách bọt", "Câu 1: Vì sao dùng A?") == ["bọt siloxane len vào vách", "phá bọt siloxane len vào"]
    assert leak(key, "thuật ngữ: vào vách vi bọt", "") == []  # 4 từ trùng: không chặn
    assert leak(key, "trả lời: Vì sao dùng A? nêu cơ chế", "Câu 1: Vì sao dùng A?") == []
    print("tự kiểm: đạt (6 nhánh tầng + độ dài + cổng so theo tên + soi rò)")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ca"), ap.add_argument("--kho"), ap.add_argument("--lan", action="append", default=[])
    ap.add_argument("--eais"), ap.add_argument("--json"), ap.add_argument("--so"), ap.add_argument("--tu-kiem", action="store_true")
    ap.add_argument("--soi-ro", action="append", default=[])
    a = ap.parse_args()
    if a.tu_kiem:
        return self_test()
    if not a.ca:
        ap.error("cần --ca")
    ca = yaml.safe_load(open(a.ca, encoding="utf-8"))
    if a.soi_ro:
        s = open(ca["dap_an"], encoding="utf-8").read()
        i = s.find(ca.get("dap_an_tu", "")) if ca.get("dap_an_tu") else 0
        key, qs = s[max(i, 0):], "\n".join(re.findall(rf"(?m)^\W*{re.escape(ca.get('nhan_cau', 'Câu'))}\s*\d+\s*[.:].*$", s))
        bad = 0
        for p in a.soi_ro:
            hit = leak(key, open(p, encoding="utf-8").read(), qs, ca.get("ro_cum", 5))
            ok = len(hit) < ca.get("ro_toi_da", 1)
            bad += not ok
            print(f"soi rò {p}: {len(hit)} cụm trùng đáp án — {'qua' if ok else 'CHẶN'} {hit[:8]}")
        if bad:
            sys.exit(1)
        if not a.lan:
            return
    if not (a.kho and a.lan):
        ap.error("cần --kho, --lan")
    token = os.environ.get("EAIS_TOKEN", "")
    prober = (lambda text, marks: probe(a.eais, token, text, marks)) if a.eais and token else None
    if not prober:
        print("(không dò câu diễn ý: thiếu --eais hoặc EAIS_TOKEN — TRA-TỪ / MODEL không tách được)", file=sys.stderr)
    kho = load_kho(a.kho)
    if not kho:
        sys.exit(f"{a.kho}: không có tệp .md")  # kho rỗng ⇒ mọi ý thành KHO: báo oan, dừng
    res = run(ca, kho, a.lan, prober)
    print(report(res))
    if a.json:
        json.dump(res, open(a.json, "w", encoding="utf-8"), ensure_ascii=False, indent=1)
    if a.so:
        tut, len_, missing = compare(json.load(open(a.so, encoding="utf-8")), res)
        print(f"## So với lần trước (theo tên ý)\n\nLên: {len(len_)} · Tụt: {len(tut)} · Ý cũ không còn trong ca: {len(missing)}")
        for r in tut:
            print(f"- TỤT câu {r['cau']}: {r['ten']} → {' / '.join(r['tang'])}")
        for m in missing:
            print(f"- MẤT Ý câu {m[0]}: {m[1]}")
        if tut or missing or any(res["loi_tra"]):
            sys.exit(1)


if __name__ == "__main__":
    main()
