# 17. Kinh nghiệm: các ca hỏng thật

> **Đọc trước:** 15 (cả hệ), 16 (khung nghĩ). Tệp này không có lý thuyết mới; nó là **sổ ca hỏng có tên**, mỗi ca thành một luật hay một cổng.
> **Mục tương ứng trong roadmap:** 7.9 (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md`); tệp hiểu 1 §5.3; tệp hiểu 3 §13.2, §14.5; `nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).
> **Không có tên khách thật.** Tenant thật được gọi là "tenant thật đầu tiên".

---

## 1. User story

> **Là** người đã trả giá bằng thời gian và tiền,
> **tôi muốn** mỗi lần hỏng thành một **ca có tên**: chuyện gì, hỏng ở tầng nào, keyword nào, cổng nào lẽ ra phải chặn, bài học gì,
> **để** lần sau chặn được bằng **cổng**, không phải bằng trí nhớ.

**Kịch bản thật:** chính sổ ca ở tệp này. 12 ca thật do **người viết chọn và tự gán tầng** (💡), đếm bằng máy ở TN1. **SMOKE** (12 < 20 ca): cho thấy hình dạng, chưa phải phép đo.
- **10 ca** hỏng ở **quy trình** (làm qua loa, tự chấm bài, đi lạc việc, sai khuôn bài toán);
- **2 ca** hỏng ở tầng sản phẩm (VALIDATION, INFRASTRUCTURE);
- **0 ca** gán ở tầng **MODEL** khi gán theo tầng **nên sửa**; gán theo tầng **hỏng** thì ca "xong ảo" là MODEL (5.2.2).

Trong 12 ca này, không lần hỏng nào sửa được bằng "đổi model mạnh hơn". Đó là P10 của EAIS. Lưu ý thiên lệch chọn mẫu: phần lớn ca lấy từ sổ luật quy trình và case tự chấm, nên tự nhiên nghiêng về "quy trình"; tách 10 lỗi của bot RAG cũ thành 10 ca riêng thì đếm thành **quy trình 10 · sản phẩm 11 · MODEL 0** (5.2.2). Hai cách đếm đó gán tầng theo chỗ **nên sửa**. Gán theo chỗ **hỏng** thì ca "xong ảo" (💡 người viết lò, ở tệp hiểu 3 (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:266`, `:418`; dòng `:262` chỉ là hàng "xong ảo" của bảng), gom hai ca dưới chữ "xong ảo": agent gửi thông báo tới danh sách rỗng và ca CI/CD gán nhầm bằng chứng; hai ca nằm trong bảng "hai ví dụ quái thai" của mục "Tử huyệt 2: ảo giác" ở `qit/15:82-92`, dòng nguồn không có chữ "đã xong") là **MODEL = 1**. Điều đứng vững: không ca nào **sửa được** bằng đổi model mạnh hơn.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 15, 16 | AC của hai tệp đó đã tích trong `lab/SO.md` |
| đứng trong repo EAIS (TN2, TN3 cần `git`) | `git rev-parse --show-toplevel` ra thư mục EAIS |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw17/...` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | một ca hỏng thật | kể lại | nói đủ 5 ý: **chuyện gì xảy ra · tầng hỏng · keyword liên quan · cổng nào lẽ ra phải chặn · bài học**, kèm **nguồn** | 5.2.1, 5.2.3–5.2.6, TN1, câu 1 |
| AC2 | tầng hỏng | phân loại | phân biệt tầng **sản phẩm** (P10 của EAIS) với tầng **quy trình** (ba kiểu hỏng + sai khuôn bài toán); nói vì sao không ép mọi ca vào P10 | 5.2.2, câu 2 |
| AC3 | một ca | được hỏi "sửa ở đâu" | sửa ở **tầng cao nhất**: một lần thì nói lại; lặp thì luật / skill; cả lớp thì lint / CI / routine; nói ca đó đang ở lớp nào, nên tới lớp nào | 5.2.7, câu 3 |
| AC4 | một cổng anh đang tin | trước khi dựa vào nó | **phá thử** một lần và ghi kết quả; cổng chưa chặn lần nào thì chưa phải cổng | TN3, câu 4 |
| AC5 | việc viết và học | đo | đo sản lượng bằng **người hiểu**, không bằng số dòng; dùng lệnh ở TN2 trên chính lò | TN2, câu 5 |
| AC6 | sổ ca | trước khi commit | không tên khách thật, không mã sản phẩm của khách | DoD, câu 6 |

Phiếu 17 ở `README.md` ghi 5 ý cho mỗi ca, danh sách ca, và nay cả AC2–AC5. Chúng thêm ở đây trước (AC6 cũng nằm trong danh sách AC của phiếu), vì các ca thật đòi: 10/12 ca không có tầng trong P10, và hai ca thật hôm nay (cổng tên hãng, lò viết nhanh hơn người đọc) chỉ lộ ra khi phá thử và đo.

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:` kèm giờ, commit trước khi chạy.
- [ ] Đã chạy TN1, TN3 (`go test ./kw17/...` xanh; phá thử cổng tên hãng cục bộ thì đỏ; đột biến bộ lint thì đỏ).
- [ ] Đã chạy TN2 trên lò, ghi số vào `SO.md` cùng ngày đo.
- [ ] Thêm **một ca của chính anh** vào sổ ở TN1, đủ 5 ý + nguồn, qua lint.
- [ ] Đã trả lời 6 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Không có tên khách thật trong mọi thứ anh viết.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** biến kinh nghiệm thành luật và cổng, có nguồn.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 7.9 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:563`, bài tập lấy dự án RAG cũ của anh): ca "10 lỗi của bot RAG cũ" ở 5.2.4 và TN1.
  - khuôn một ca có tên; hai trục tầng hỏng;
  - 12 ca thật, chia 4 nhóm;
  - từ ca thành luật: sửa ở tầng cao nhất;
  - ba mẫu lặp lại giữa các ca.
- **Không gồm:**
  - dữ liệu, câu hỏi, tên của khách;
  - ca chưa có nguồn: không ghi.

### 5.1 Diagram (workflow)

**Một câu:** mỗi ca hỏng đi qua 5 ô; ô cuối không phải "bài học" bằng chữ mà là **một cổng** ở lớp cao nhất có thể; cổng mới phải được phá thử một lần.

```text
 CA HỎNG (có nguồn: tệp:dòng, sổ ghi, lệnh)
    │
    ▼
 1 chuyện gì xảy ra ── số đo, không tính từ
    │
    ▼
 2 tầng hỏng ──┬── SẢN PHẨM: P10 (DATA … ROUTER … MODEL … VALIDATION … INFRASTRUCTURE)
               └── QUY TRÌNH: làm qua loa · tự chấm bài · đi lạc việc · sai khuôn bài toán
    │
    ▼
 3 keyword liên quan (01–17)
    │
    ▼
 4 cổng lẽ ra phải chặn ── đang ở lớp nào?  chữ / luật / skill  →  test / lint / CI / hook / script
    │
    ▼
 5 bài học ── một câu, không tên công nghệ ──► luật mới / test mới / skill mới ──► PHÁ THỬ một lần
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Một ca có tên: 5 ý và một nguồn

**Vì sao phải có tên.** LT xây bộ skill của mình bằng cách nhìn từng kiểu hỏng:

🎙 LT: *"I built pstack very incrementally — started with just really observing all the different failure modes that agents were having, and every time I saw that I just said: okay, I'm going to make that a skill."* (`lt/04:11`)

- ca không tên thì không tra lại được, không đếm được, không biết nó lặp;
- OmniHub ghi luật cho mục "Gotchas": chỉ ghi bẫy **gặp thật**, có lệnh và đầu ra; chỉ thêm, không sửa (tệp hiểu 3 §13.5).

**Năm ý** (phiếu 17), cộng **nguồn**:

| Ý | Viết thế nào | Viết sai |
|---|---|---|
| chuyện gì xảy ra | số đo và sự kiện: "14/76 lượt chấm có quyền ghi" | tính từ: "người chấm hơi lỏng" |
| tầng hỏng | một tên trong hai trục (5.2.2) | "nhiều lý do" |
| keyword | số keyword trong lò | — |
| cổng lẽ ra phải chặn | cổng cụ thể và lớp của nó: "script A/B từ chối so khi khác câu" | "cẩn thận hơn" |
| bài học | một câu, không tên công nghệ | đoạn văn |
| **nguồn** | `tệp:dòng`, mục sổ, lệnh | "nhớ là vậy" |

TN1 kiểm khuôn này bằng máy: đủ 5 ý, tầng hợp lệ, và **nguồn chỉ tới chỗ kiểm được** (có số, mục `§`, hay đường dẫn); nguồn kiểu "nhớ là vậy" bị báo `MƠ HỒ`. Kiểm này thô (`shortcut` ở `reChoKiem`): có một chữ số hay một "/" là qua, nên "khoảng 2 tuần trước" hay "anh A/B nói" vẫn lọt. Máy không kiểm được nguồn có **đúng** không: việc đó là của người soát.

#### 5.2.2 Hai trục tầng hỏng: sản phẩm và quy trình

**Trục sản phẩm: P10 của EAIS** (`CLAUDE.md:544` @`f24c0e9`):

DATA · PARSING · NORMALIZATION · ENTITY · SOURCE_AUTHORITY · ROUTER · RETRIEVAL · CONTEXT · MODEL · SKILL · TOOL · WORKFLOW · AUTH · TENANCY · VALIDATION · INFRASTRUCTURE.

Đây là danh sách để gỡ một **câu trả lời sai** của hệ (keyword 15).

**Trục quy trình** (`~/.claude/CLAUDE.md:9-14`, cộng câu 5 dòng 35):

| Kiểu hỏng | Dấu hiệu |
|---|---|
| **làm qua loa** | bỏ bước khó, báo "xong hết" |
| **tự chấm bài** | test đỏ thì sửa test cho xanh; thước đo không độc lập |
| **đi lạc việc** | nhờ sửa 1 tệp mà đổi chục tệp; được hỏi một việc lại đi làm việc phụ |
| **sai khuôn bài toán** | vá giỏi trong một khuôn sai; nhánh nền thắng, 2 bước không tăng mà vẫn vá |

**Vì sao không ép mọi ca vào P10:**
- P10 trả lời "**hệ** sai ở tầng nào";
- nhiều ca đắt nhất là "**người build** sai ở bước nào" (keyword 16);
- ép G3 "đo không cùng câu" vào VALIDATION là che mất: sản phẩm không sai, **phép đo** sai.

**Đếm trên 12 ca** (TN1, SMOKE, tầng do người viết gán): quy trình 10 · VALIDATION 1 · INFRASTRUCTURE 1 · **MODEL 0** (gán theo tầng nên sửa; theo tầng hỏng thì ca "xong ảo" là MODEL).

**Cách đếm quyết định tiêu đề.** Ca "10 lỗi của bot RAG cũ" được gộp thành 1 ca quy trình (gốc chung: không có thước đúng / sai tin được). Tách ra theo bảng ở 5.2.4 thì 9 lỗi thuộc tầng sản phẩm, 1 lỗi (chấm trên ngữ cảnh vàng) thuộc quy trình: tổng thành quy trình 10 · sản phẩm 11 (gồm 9 lỗi RAG, VALIDATION, INFRASTRUCTURE) · **MODEL 0**. Vì vậy câu "đa số hỏng ở quy trình" phụ thuộc cách đếm. Câu "không ca nào **sửa được** bằng đổi model" thì không phụ thuộc. Còn câu "không ca nào **hỏng** ở tầng MODEL" thì sai: ca "xong ảo" hỏng ở chính model, chỉ là phải sửa ở cổng đọc lại.

#### 5.2.3 Nhóm 1: sai khuôn bài toán (G1–G4 của case thật)

Nguồn: tệp hiểu 1 §5.3; `~/.claude/CLAUDE.md:38`.

| Ca | Chuyện gì | Tầng | Keyword | Cổng lẽ ra phải chặn | Bài học |
|---|---|---|---|---|---|
| **G1** lời giải ngoài hệ | năng lực khách cần (model trả lời chung, có nhãn) làm ở **cầu chat**, ngoài S0–S10, không hạn ngày; cầu mọc thành "bộ não thứ hai" | sai khuôn bài toán | 15, 16 | lời giải tạm ngoài hệ phải có **hạn ngày** và **việc đưa về**; cổng cứng có thể là test "mọi lượt bot có vết S0–S10" | năng lực loại câu chủ đạo cần thì làm **trước**, **trong** hệ |
| **G2** năng lực xếp sau tinh chỉnh | việc đưa năng lực đó vào EAIS xếp ở bước 10, sau các bước vá S2, S4, S6, S9 | sai khuôn bài toán | 16 | thứ tự bước do chủ dự án duyệt theo Q1, trước khi vá | tinh chỉnh khâu là việc **sau** năng lực còn thiếu |
| **G3** đo không cùng câu | 03–05/11 so nhánh dự phòng với đường tài liệu trên hai bộ câu khác nhau, dù nhánh nền cùng câu đã có từ 28/10 | làm qua loa | 08, 16 | script A/B từ chối so khi khác câu (`lab/kw16/khuon`) | chỉ so trên cùng câu, luôn có nhánh nền |
| **G4** luật 2 vòng không giữ được | luật "2 vòng soát cùng lớp ⇒ đổi thiết kế" áp 5 lần rồi bị vượt | sai khuôn bài toán | 14, 16 | luật dừng là chữ; cần máy kiểm trong script A/B | luật hay bị vượt thì đưa xuống **lớp cứng** |

#### 5.2.4 Nhóm 2: đo và chấm không độc lập

| Ca | Chuyện gì | Tầng | Keyword | Cổng lẽ ra phải chặn | Bài học | Nguồn |
|---|---|---|---|---|---|---|
| **"xong" ảo, gán nhầm bằng chứng** | agent khẳng định đã deploy qua CI/CD, đưa làm bằng chứng một lần chạy CI của người khác (`qit/15:92`); ở lò: ghi giờ tương lai vào sổ thay đổi (05/11); cùng họ lỗi H32 "log thành công giả" và H36 "model nói xong, backend chưa ghi" | VALIDATION | 05, 08 | chỉ báo xong khi **đọc lại** (C7 của EAIS); mọi "đã chạy" kèm ID; giờ lấy bằng `date` | xong là trạng thái đọc lại được, không phải câu nói | tệp hiểu 3, bảng 36 hỏng (H32, H36) và dòng 418 |
| **người chấm có quyền ghi** | 14/76 lượt chấm có quyền ghi; 9/76 kèm lý lẽ người làm; 0/76 khác họ model. Theo nguồn, đọc 14 transcript thì mọi lần ghi bằng `Write` / `Edit` đều vào tệp báo cáo của chính lượt đó hay bản sao trong `/tmp`, cộng ghi thêm vào sổ đăng ký holdout; 0 lần vào bộ câu, đáp án chuẩn hay mã; phần lệnh Bash chưa kết luận tuyệt đối (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:923`) | tự chấm bài | 08, 14 | chọn loại phiên **không có Edit** khi tạo; script kiểm `git diff` rỗng sau soát; prompt soát không kèm lý lẽ | người chấm phải bị kiểm, không chỉ được dặn | tệp hiểu 3 §14.5 |
| **10 lỗi của bot RAG cũ** | đoạn giả điểm 1.0 (61 % lượt đi qua); lọc quyền không tác dụng; RAGAS chấm trên ngữ cảnh vàng; fail-open… Gốc chung: *"chưa từng có một con số đúng / sai tin được"* | tự chấm bài | 03, 08, 10 | thước đo đúng / sai độc lập với hệ: Recall@k trên tập có đáp án, kiểm số, ca âm | không có con số đúng / sai tin được thì không thấy hỏng | `nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E |

**Mười lỗi đó, từng lỗi một, theo P10** (💡 người viết gán tầng, từ bảng §E):

| Lỗi | Tầng P10 |
|---|---|
| đoạn giả điểm 1.0; hai thang điểm chung một ngưỡng | RETRIEVAL |
| dọn rác mất header bảng; đoạn bị nén mất đuôi | PARSING |
| lọc quyền không tác dụng | AUTH |
| RAGAS chấm trên ngữ cảnh vàng | (quy trình) tự chấm bài |
| đổi chiều embedding thì vector thành NULL | DATA |
| lời chào bị xếp chitchat nên mất tài liệu | ROUTER |
| không nhận số kiểu Việt ("1tr499", "799k") | NORMALIZATION |
| fail-open: guard lỗi thì trả rỗng, chữ tới người dùng trước guard | VALIDATION |

Không lỗi nào ở tầng MODEL.

#### 5.2.5 Nhóm 3: viết nhiều, đi lạc

| Ca | Chuyện gì | Tầng | Keyword | Cổng lẽ ra phải chặn | Bài học | Nguồn |
|---|---|---|---|---|---|---|
| **vòng tài liệu** | 14 vòng "AI viết → audit → AI viết" trong 46 giờ: 12.093 dòng tài liệu, 0 tệp mã, 0 câu trả lời của chủ dự án; lời khuyên "dừng viết" đưa ≥ 6 lần không tác dụng | đi lạc việc | 14, 16 | cổng G1–G4 của OmniHub: đóng băng 7 ngày; chỉ audit khi sổ có thêm dòng ĐÃ CHẠY; chủ đề phân tích 2 lần chưa được trả lời thì không phân tích lần 3 | lời khuyên là rào mềm; 6 lần nhắc không bằng một cổng | tệp hiểu 3 §13.2 mục 11 |
| **lò viết nhanh hơn người đọc** | ngày 06/11: +9.932 dòng tệp keyword đã commit (đo 17:20); sổ học có 0 dòng Đoán, 0 dòng giờ được điền (TN2) | đi lạc việc | 16, 17 | đo dòng viết so với dòng sổ học trước khi viết tiếp | sản lượng đo bằng người hiểu, không bằng dòng | TN2 |
| **lạc đề trong lò** | được hỏi "đã viết các tệp keyword chưa", lại đi soát tài liệu agent khác, chỉnh skill, sửa lại 01–05 | đi lạc việc | 14 | luật ở `lo-luyen/CLAUDE.md` (mềm); ĐỀ XUẤT hook `Stop` kiểm câu cuối có dòng trạng thái | dòng đầu trả lời đúng câu hỏi, rồi làm mục kế | `lo-luyen/CLAUDE.md:34` |

**Tự soi ca thứ hai.** Người viết lò này mắc đúng lỗi của "vòng tài liệu", ở quy mô nhỏ hơn: viết 17 tệp trong một ngày khi người đọc chưa bắt đầu tệp 01. Ghi nó vào sổ là bước đầu. Bước tiếp theo **không** phải viết thêm, mà là để anh làm Buổi 0 và tệp 01, rồi đo lại TN2.

#### 5.2.6 Nhóm 4: tin cổng chưa phá, tối ưu nhầm tầng

| Ca | Chuyện gì | Tầng | Keyword | Cổng lẽ ra phải chặn | Bài học | Nguồn |
|---|---|---|---|---|---|---|
| **cổng tên hãng không quét lab** | 4 tài liệu của lò ghi "CI quét tên hãng trong mã lab". Phá thử 06/11: cổng của EAIS bỏ qua mọi tệp `docs/` (`ten_hang_test.go:105`); quét bằng danh sách băm của cổng thì 1 tên hãng đã lọt vào comment `lab/kw11/cache` | làm qua loa | 08, 14 | phá thử mọi cổng trước khi tin; cổng cục bộ cho lò (TN3); ĐỀ XUẤT cổng EAIS quét thêm lab | cổng chưa chặn lần nào thì chưa phải cổng | keyword 14 mục 5.11; `log/NHAT-KY.md` |
| **tối ưu nhầm tầng** | suýt tối ưu Postgres trong khi Postgres **rảnh gấp 150 lần**, nghẽn ở Go; reaction không gom lô (1.000 tim = 1.000 lượt đi về); đĩa còn 15 % | INFRASTRUCTURE | 11, 15 | đo từng tầng trước khi tối ưu (CPU / IO của DB, profile ứng dụng, dung lượng đĩa) | sàn thường nằm chỗ không ai ngờ; đo để bác bỏ chính mình | `~/.claude/CLAUDE.md:37` |

#### 5.2.7 Từ ca thành luật: sửa ở tầng cao nhất

Luật 3 của anh (`~/.claude/CLAUDE.md`, "Sửa ở TẦNG CAO NHẤT"): một lần thì nói lại · lặp thì luật / skill · cả lớp thì lint / CI / routine · routine sai thì sửa routine (`~/.claude/CLAUDE.md:19`). Áp vào 12 ca:

| Ca | Đang ở lớp | Nên tới lớp | Trạng thái 06/11 |
|---|---|---|---|
| G1 lời giải ngoài hệ | luật chữ (`~/.claude/CLAUDE.md` câu 5) | test "mọi lượt có vết S0–S10" | ĐỀ XUẤT |
| G3 đo không cùng câu | luật chữ | script A/B gọi `cungCau` | có hàm (`lab/kw16/khuon`), chưa có script |
| G4 luật 2 vòng | luật chữ, bị vượt 5 lần | script A/B gọi `dungVa` | có hàm, chưa có script |
| người chấm có quyền ghi | luật chữ | chọn loại phiên lúc tạo + kiểm `git diff` | ĐỀ XUẤT (tệp hiểu 3 §14.6) |
| vòng tài liệu | lời khuyên | cổng G1–G4 có lệnh `find` / `grep` | đề xuất của OmniHub, chờ quyết |
| lò viết nhanh hơn người đọc | chưa có | đo TN2 trước khi viết tiếp | có lệnh (TN2) |
| lạc đề trong lò | luật trong `lo-luyen/CLAUDE.md` | hook `Stop` | ĐỀ XUẤT |
| cổng tên hãng không quét lab | tin tài liệu | cổng cục bộ + cổng EAIS | cổng cục bộ **có** (TN3); cổng EAIS chờ quyết (`log/HANG-DOI.md`) |
| "xong" ảo | đã có ở sản phẩm: C7 đọc lại | — | có trong EAIS (keyword 05) |
| G2 năng lực xếp sau tinh chỉnh | luật chữ (`~/.claude/CLAUDE.md` câu 5) | phiếu việc có ô "thứ tự bước, chủ dự án duyệt theo Q1", lint chặn khi thiếu (`lab/kw16/phieu`) | ĐỀ XUẤT |
| 10 lỗi của bot RAG cũ | chưa có thước (bot cũ) | bộ đo đúng / sai độc lập chạy trong CI | có ở EAIS: bộ đo `evals/rag`, S9 kiểm số (keyword 08, 10) |
| tối ưu nhầm tầng | luật chữ (`~/.claude/CLAUDE.md`, "Cái gì vỡ TRƯỚC") | việc tối ưu nào cũng kèm số đo từng tầng trước khi sửa | ĐỀ XUẤT |

**Đọc bảng:** phần lớn ca vẫn ở lớp **chữ**. Đó chính là ca G4 lặp lại ở cấp cả hệ thống: biết luật mà luật chưa được máy ép.

#### 5.2.8 Ba mẫu lặp lại giữa các ca

💡 người viết rút từ 12 ca; mỗi mẫu có ít nhất 3 ca làm chứng.

| Mẫu | Ca làm chứng | Câu hỏi chặn nó (keyword 16) |
|---|---|---|
| **luật nằm ngoài chỗ máy ép** | G1, G4, lạc đề, cổng tên hãng, người chấm | Q4: chứng minh bằng chạy thật chưa? cổng đã phá thử chưa? |
| **thước đo không độc lập với cái được đo** | G3, người chấm, 10 lỗi RAG cũ, "xong" ảo | Q5: người chấm và thước đo có độc lập không? |
| **đo hoạt động thay vì đo kết quả** | vòng tài liệu, lò viết nhanh hơn người đọc, tối ưu nhầm tầng | Q1: "tốt" là gì, đo bằng gì? |

Không mẫu nào là "model chưa đủ giỏi".


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: 12 ca là SMOKE do người viết chọn; không suy ra tỉ lệ chung cho mọi dự án.
- 5.2.2: tầng do người viết gán; người khác có thể gán khác (5.10).
- 5.2.7: "sửa ở tầng cao nhất" có giá: cổng cứng chặn oan cũng tốn. Cổng mới phải đo cả tỉ lệ chặn oan.
- 5.2.7: ca đã có cổng ở sản phẩm (C7 đọc lại) thì không cần dựng thêm.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Bài học là ghi lại để nhớ." | Bài học chưa thành cổng thì sẽ lặp; G4 áp 5 lần rồi vượt (5.2.7). |
| 2 | "Lỗi của AI là do model." | 12 ca thật (SMOKE): không ca nào sửa được bằng đổi model; 1 ca ("xong ảo") có gốc ở model nhưng phải sửa bằng cổng đọc lại (TN1, 5.2.2). |
| 3 | "Mọi lỗi đều xếp được vào P10." | P10 là tầng của **sản phẩm**; phần lớn ca đắt là lỗi **quy trình** (5.2.2). |
| 4 | "Cổng đã viết test là cổng chạy." | Cổng tên hãng có test xanh mà bỏ qua cả thư mục lab; chỉ phá thử mới thấy (TN3). |
| 5 | "Viết nhiều tài liệu là làm được nhiều." | Sản lượng là người hiểu; 9.932 dòng trong một ngày, sổ học 0 dòng (TN2). |
| 6 | "Sổ ca hỏng là để đổ lỗi." | Sổ ghi tầng và cổng, không ghi người; mục đích là cổng mới, không phải người có lỗi. |
| 7 | "Ca của khách thì ghi đủ tên cho dễ tra." | Không tên khách thật, không mã sản phẩm của khách trong repo; dùng "tenant thật đầu tiên". |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **16:** Q1–Q5 và chuỗi 8 bước là chỗ đặt mỗi ca: ca bỏ qua câu nào, bước nào.
  - **15:** P10, cổng năng lực đóng.
  - **14:** lớp mềm và lớp cứng; sửa ở tầng cao nhất.
  - **08:** người chấm ≠ người làm, so theo tên, đột biến.
- **Sau:** không còn keyword. Bước sau là **bài cuối** (`lab/04-ROADMAP-LAB.md`), và mỗi ca anh gặp khi làm lab là một dòng mới trong sổ ở TN1.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Ba thí nghiệm:
- TN1 kiểm sổ ca bằng máy;
- TN2 đo chính lò;
- TN3 dựng và phá thử một cổng còn thiếu.

#### Thí nghiệm 1 (Go): sổ ca hỏng, lint 5 ý + nguồn

- **Mục tiêu:** mỗi ca đủ 5 ý và nguồn; đếm ca theo tầng.
- **Mã:** `lab/kw17/soca/main.go`.
  - 12 ca của mục 5.2 dưới dạng dữ liệu.
  - Luật: đủ chuyện, cổng thiếu, bài học, nguồn; nguồn chỉ tới chỗ kiểm được (không thì `MƠ HỒ`); tầng thuộc P10 hoặc trục quy trình; keyword trong 01–17.
  - Test: 12 ca thật đều đạt, sổ có ≥ 10 ca (rỗng không phải xanh); ca thiếu nguồn và tầng lạ bị bắt; nguồn "nhớ là vậy" bị báo `MƠ HỒ` (đột biến tắt kiểm này làm test đỏ, đã chạy 09/11).
- **Đoán trước:** trong 12 ca, bao nhiêu ca ở tầng MODEL?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ca của anh qua lint ⇒ thêm vào sổ; anh gán tầng MODEL ⇒ hỏi lại: đã thử sửa ở tầng khác chưa (P10).
- **Lưu:** đầu ra thô vào `lab/runs/kw17-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw17/soca | tee runs/kw17-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw17/soca | tee -a runs/kw17-tn1.txt
  ```
- **Vế đỏ:** bỏ dòng kiểm tầng. Test phải đỏ. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw17-tang`, `dotbien:kw17-nguon-mo-ho`, `dotbien:kw17-keyword`.
- **Làm thêm:** thêm **một ca của chính anh** vào `soCa`, đủ 5 ý + nguồn, chạy lại test.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
G1 lời giải ngoài hệ             sai khuôn bài toán   15,16     đủ 5 ý + nguồn
G2 năng lực xếp sau tinh chỉnh   sai khuôn bài toán   16        đủ 5 ý + nguồn
G3 đo không cùng câu             làm qua loa          08,16     đủ 5 ý + nguồn
G4 luật 2 vòng không giữ được    sai khuôn bài toán   14,16     đủ 5 ý + nguồn
xong ảo, gán nhầm bằng chứng     VALIDATION           05,08     đủ 5 ý + nguồn
người chấm có quyền ghi          tự chấm bài          08,14     đủ 5 ý + nguồn
vòng tài liệu                    đi lạc việc          14,16     đủ 5 ý + nguồn
lò viết nhanh hơn người đọc      đi lạc việc          16,17     đủ 5 ý + nguồn
10 lỗi của bot RAG cũ            tự chấm bài          03,08,10  đủ 5 ý + nguồn
tối ưu nhầm tầng                 INFRASTRUCTURE       11,15     đủ 5 ý + nguồn
lạc đề trong lò                  đi lạc việc          14        đủ 5 ý + nguồn
cổng tên hãng không quét lab     làm qua loa          08,14     đủ 5 ý + nguồn

đếm theo tầng:
  P10 · INFRASTRUCTURE               1
  P10 · VALIDATION                   1
  quy trình · làm qua loa            2
  quy trình · sai khuôn bài toán     3
  quy trình · tự chấm bài            2
  quy trình · đi lạc việc            3
  P10 · MODEL                        0
```

Lúc viết, đột biến "bỏ kiểm tầng" làm `TestBatCaThieu` đỏ (`rc=1`); gỡ bằng bản sao thì xanh.
</details>

<details><summary>Giải thích</summary>

- Lint không biết một ca có **đúng** không; nó chỉ chặn ca **thiếu**: thiếu nguồn là ca kể theo trí nhớ, mà trí nhớ chính là thứ đã sai ở bốn bản phân tích gốc đầu tiên của case thật (`~/.claude/CLAUDE.md:38`).
- Việc gán tầng là **phán đoán** (💡). Hai người có thể gán G3 khác nhau. Điều không đổi: không ca nào sửa được bằng đổi model. Gán theo tầng hỏng thì ca "xong ảo" thành MODEL = 1.
- Ca anh thêm vào nên là ca **của anh**, có nguồn anh mở được. Không có ca nào thì ghi "chưa có": sổ rỗng không phải xanh, nhưng sổ bịa còn tệ hơn.
</details>

#### Thí nghiệm 2 (git): đo chính lò, viết so với đọc

- **Mục tiêu:** đo sản lượng bằng người hiểu, trên dữ liệu thật của lò.
- **Làm** (ở thư mục gốc repo EAIS; mọi số đọc từ git ở một mốc giờ, nên chạy lại ra đúng số cũ):
  ```bash
  L=docs/sources/lo-luyen
  UNTIL='2026-11-06 17:21'   # mốc đo; đo mới thì đổi thành giờ hiện tại
  REV=$(git rev-list -1 --before="$UNTIL" HEAD)
  {
  echo "mốc: $UNTIL · commit $(git rev-parse --short "$REV")"
  echo "dòng tệp keyword: $(git grep -c '' "$REV" -- "$L/keyword/[0-9]*.md" | awk -F: '{s+=$NF} END{print s}') trong $(git grep -c '' "$REV" -- "$L/keyword/[0-9]*.md" | wc -l) tệp"
  git log --until="$UNTIL" --format='@%ad' --date=format:%d/%m --numstat -- $L/keyword \
    | awk '/^@/{d=$1;next} NF==3{a[d]+=$1} END{for(k in a) print substr(k,2) ": +" a[k] " dòng"}' | sort -t/ -k2,2n -k1,1n
  SO=$(git show "$REV:$L/lab/SO.md")
  echo "Đoán đã điền: $(echo "$SO" | grep -cE 'Đoán: [a-d]=[^` ]') · giờ đã điền: $(echo "$SO" | grep -cE '^- giờ: *[0-9]')"
  } | tee "$L/lab/runs/kw17-tn2.txt"
  ```
- **Đoán trước:** tỉ lệ dòng viết trên dòng sổ học là bao nhiêu?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): lần đo tới dòng sổ học vẫn 0 ⇒ dừng viết tài liệu mới; dòng sổ học tăng ⇒ đúng nhịp.
- **Lưu:** đầu ra thô vào `lab/runs/kw17-tn2.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** chạy riêng mẫu đếm Đoán trên một dòng đã điền: ``printf 'Đoán: a=1\n' | grep -cE 'Đoán: [a-d]=[^` ]'`` phải ra 1. Ra 0 ⇒ mẫu `grep` sai, số "0 Đoán" ở trên không tin được.
- **Ghi:** số đo và ngày đo vào `SO.md`. Đo lại sau khi xong Buổi 0 và tệp 01.

<details><summary>Đầu ra (chạy lại đúng lệnh ở trên ngày 09/11; mở sau khi tự chạy)</summary>

```text
mốc: 2026-11-06 17:21 · commit e02f986
dòng tệp keyword: 9926 trong 17 tệp
06/11: +9932 dòng
Đoán đã điền: 0 · giờ đã điền: 0
```

Lần đo đầu (06/11 17:20) đếm dòng tệp keyword ở cây làm việc nên ra 9983, không chạy lại được (các sửa sau soát vòng 1 lúc đó chưa commit); lệnh nay đọc mọi số từ git ở một mốc giờ, nên ra 9926 ở commit `e02f986` và chạy lại lúc nào cũng ra đúng số đó. Bản đầu của khối này in nhãn khác lệnh ("cây làm việc", "khối bài đã mở"): người soát bắt được, đã thay bằng đầu ra thật.
</details>

<details><summary>Giải thích</summary>

- 9.932 dòng trên 0 dòng sổ học: tỉ lệ **vô hạn**. Không cần thêm thống kê nào để biết lò đang viết nhanh hơn người đọc.
- Đây không phải số để tự trách; đây là **thước** cho bước sau. Lần đo tới, số dòng tài liệu nên gần đứng yên, còn số dòng sổ học phải tăng. Ngược lại là vòng tài liệu (5.2.5).
- Thước này thô: dòng sổ học chưa chắc là hiểu. Nhưng 0 dòng chắc chắn là chưa học.
</details>

#### Thí nghiệm 3 (Go): dựng một cổng còn thiếu, rồi phá thử nó

- **Mục tiêu:** sửa ca "cổng tên hãng không quét lab" ở **lớp cao nhất mà lò được phép chạm**, và chứng minh cổng mới chặn được.
- **Mã:** `lab/kw17/tenhang/main.go`.
  - Đọc **chính danh sách băm** của cổng EAIS ở gốc repo (`ten_hang_test.go`), nên không chép tên hãng nào vào lò.
  - Quét mọi tệp mã (`.go .sh .py .yaml .yml .json`) trong `docs/sources/lo-luyen`, kể cả tệp chưa track; tách từ gần như cổng EAIS (chữ thường, mảnh CamelCase, chữ ↔ số; khác ở vài ca, xem Giải thích).
  - Test: không tệp nào của lò có tên hãng; danh sách băm ≥ 10 và số tệp quét ≥ 50 (rỗng không phải xanh); tách từ bắt được một tên giả dính trong định danh.
  - Giới hạn (ghi `shortcut` trong mã): cổng chỉ chạy khi có người chạy `go test` trong lab. CI của EAIS không chạy lab, nên cổng thật vẫn là ĐỀ XUẤT ở `log/HANG-DOI.md`.
- **Đoán trước:** cổng của EAIS có chặn được một tên hãng trong mã lab không? Cổng này thì sao?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cổng cục bộ đỏ với tệp tạm ⇒ cổng thật; xanh ⇒ cổng hỏng, sửa trước khi tin.
- **Lưu:** đầu ra thô vào `lab/runs/kw17-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw17/tenhang | tee runs/kw17-tn3.txt
  GOTOOLCHAIN=local go test -count=1 ./kw17/tenhang | tee -a runs/kw17-tn3.txt
  ```
- **Vế đỏ:** tạo `lab/kw17/tenhang/zz_thu.go` (gói `main`) có một comment chứa tên một hãng model bất kỳ anh biết, chạy test (phải đỏ), rồi **chuyển** tệp đó ra ngoài repo (không để lại). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw17-tach-tu`, `dotbien:kw17-cho-phep`. Ca mơ hồ: tệp được tạm giữ (`choPhep`, như `tenHangChoPhep` của EAIS) mà có tên hãng thì là "cần người xem": test không đỏ (chỉ ghi `t.Logf`, chỉ thấy khi chạy `go test -v`), nên tín hiệu này hiện ở đầu ra của `go run ./kw17/tenhang` (dòng đầu khối Làm), mỗi tệp kèm nhãn `CẤM` hay `CẦN NGƯỜI XEM`; mục giữ không còn tên hãng thì đỏ (THỪA).

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
băm cấm: 25 · tệp mã của lò đã quét: 107 · tệp có tên hãng: 0
```
(Chạy lại 10/11 sau soát vòng 11: 107 tệp; trước đó 105, 99, 89, 86, 80, lúc viết là 68. Số tệp tăng theo mã của lò, hai số còn lại không đổi.)

Phá thử lúc viết: tệp tạm có một tên hãng trong comment →

```text
main_test.go:22: docs/sources/lo-luyen/lab/kw17/tenhang/zz_pha_cong.go: 1 từ trùng danh sách tên hãng — tên hãng, model, endpo…
```

`rc=1`; chuyển tệp tạm ra scratchpad thì `rc=0`. (Đầu ra 06/11; test đã thêm ca nên dòng `t.Errorf` đó nay là `lab/kw17/tenhang/main_test.go:24`, chạy lại sẽ in số dòng 24.) Cùng loại tệp tạm đó, đặt trong lab và stage vào git, cổng của EAIS vẫn `ok` (keyword 14, 5.11).
</details>

<details><summary>Giải thích</summary>

- Cổng EAIS và cổng này dùng **cùng** danh sách băm. Khác nhau đắt nhất là **phạm vi quét**: một dòng `strings.HasPrefix(rel, "docs/")` trong cổng EAIS là đủ để cả lab nằm ngoài tầm. Còn ba chỗ khác: cổng EAIS bỏ qua cả `testdata/` (`ten_hang_test.go:105`); cổng EAIS có danh sách tạm giữ `tenHangChoPhep` (`ten_hang_test.go:50-51`, đang rỗng); cổng lò tách mảnh định danh bằng biểu thức ASCII (`lab/kw17/tenhang/main.go:22`), còn cổng EAIS tách theo lớp Unicode (`ten_hang_test.go:55-70`), nên hai cổng tách khác nhau ở vài ca. Cổng lò có một lỗ (đo 09/11 bằng test dò với tên giả trên hàm `tu`): tên viết hoa toàn bộ đứng ngay trước một từ viết hoa chữ đầu ("HANGXYZClient" ra mảnh "hangxyzc"), hay tên đứng ngay sau một cụm viết hoa ("XYZBrandname" ra "randname"), bị tách lệch và lọt; còn "abcXYZClient" vẫn ra mảnh "abc". Lỗ này ghi `shortcut` ngay ở `reManh` (`lab/kw17/tenhang/main.go:22`).
- Đây là "sửa ở tầng cao nhất" **trong phạm vi được phép**: lò không được sửa mã EAIS, nên dựng cổng cục bộ và ghi ĐỀ XUẤT cho cổng thật. Không lặng lẽ sửa `ten_hang_test.go`.
- Cổng mới phải tự chứng minh: phá thử một lần (đỏ đúng lý do), và kiểm "rỗng không phải xanh" (đọc được danh sách băm, quét đủ tệp).
</details>

### 5.6 Trong EAIS (commit `f24c0e9`) và trong luật của anh

| Ý trong keyword này | Ở đâu | Vị trí | Mức |
|---|---|---|---|
| P10: gỡ theo tầng trước khi đổi model | `CLAUDE.md` EAIS §10 | `CLAUDE.md:544` | `SOURCE_VERIFIED` |
| phát triển theo lỗi: ca → lỗi → tái hiện → gốc → năng lực nhỏ nhất → test → số đo → cổng | `CLAUDE.md` §24 | `CLAUDE.md:997` | `SOURCE_VERIFIED` |
| ba kiểu hỏng của quy trình | luật của anh | `~/.claude/CLAUDE.md:9-14` | `SOURCE_VERIFIED` |
| sai khuôn bài toán, luật dừng | luật của anh câu 5 | `~/.claude/CLAUDE.md:35`; ca trả giá `:37`, `:38` | `SOURCE_VERIFIED` (luật); nội dung ca là `DOC_CLAIM` |
| cổng tên hãng bỏ qua `docs/` | cổng EAIS | `ten_hang_test.go:105` | `TEST_VERIFIED` (phá thử 06/11) |
| cổng tên hãng cục bộ cho lò | lab | `lab/kw17/tenhang` | `TEST_VERIFIED` (TN3, cả vế đỏ) |
| G1–G4 | tệp hiểu 1 | §5.3 | `DOC_CLAIM` |
| 14/76, 9/76 | tệp hiểu 3 | §14.5 (đo bằng script trên transcript phiên) | `DOC_CLAIM` trong lò; đo ở phiên 05/11 |
| lò viết nhanh hơn người đọc | git của EAIS | TN2 | `SOURCE_VERIFIED` (đếm từ `git log`, lệnh chạy 06/11) |

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a), (b) Hỏi** | ca "lời giải ngoài hệ": phần lớn lượt bot đi vòng S4–S9, không có vết S10 (`core/pipeline/ask.go:359`; `nguon/01-LUONG-ROADMAP-EAIS.md` §4, `DOC_CLAIM`) |
| **(c) Lệnh ghi** | ca "xong ảo": C7 đọc lại mới báo DONE (`execution/commands/pipeline.go:56-59`, keyword 05) |
| **L8** chứng minh | cổng, phá thử, thước đo độc lập |
| **L10** điều phối chủ dự án ↔ agent | phần lớn ca là lỗi quy trình build (10/12 khi gộp ca RAG; SMOKE) |

### 5.7 Mindset

- 🎙 LT: *"I built pstack very incrementally — started with just really observing all the different failure modes that agents were having, and every time I saw that I just said: okay, I'm going to make that a skill."* (`lt/04:11`)
- 🎙 LT: *"Every time you have to do that, you should consider that as a code smell, an anti-pattern, …"* (`lt/03:96`, trích đầy đủ ở keyword 14). Nhắc lại trong review một lần nữa là một ca nữa chưa thành cổng.
- 🎙 QIT: *"anh em phải thử"* (`qit/08:48`). Phá thử là thử cổng của chính mình.
- **Luật của anh:** "Cổng: chưa CHẶN được lần nào = chưa phải cổng → cố tình phá thử ≥ 1 lần để chứng minh" (`~/.claude/CLAUDE.md`, đầu tệp).
- 💡 Người viết: sổ ca hỏng có giá trị khi nó **làm đổi một cổng**, không phải khi nó dài.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 | mỗi mẫu ở 5.2.8 ứng với Q1, Q4, Q5 |
| chuỗi Goal-first | **Continuous Learning** (chính); ca nào cũng chỉ về một bước bị bỏ qua |
| 5 năng lực | **Learning & Continuous Improvement** |
| Known / Unknown | mỗi ca là một *unknown unknown* đã được biến thành *known*; TN3 là cách chủ động đi tìm nó |

### 5.8 Tự kiểm

**Câu 1.** Viết đủ 5 ý + nguồn cho ca "người chấm có quyền ghi", không nhìn bảng.

<details><summary>Đáp án</summary>

- **Chuyện:** 14/76 lượt chấm có quyền ghi; 9/76 kèm lý lẽ người làm; 0/76 khác họ model; theo nguồn, đọc 14 transcript thì mọi lần ghi bằng `Write` / `Edit` đều vào tệp báo cáo của chính lượt đó hay bản sao trong `/tmp`, cộng ghi thêm vào sổ đăng ký holdout; 0 lần vào bộ câu, đáp án chuẩn hay mã; phần lệnh Bash chưa kết luận tuyệt đối (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:923`).
- **Tầng:** quy trình, tự chấm bài.
- **Keyword:** 08, 14.
- **Cổng:** chọn loại phiên không có Edit khi tạo; script kiểm `git diff` rỗng sau soát; prompt soát không kèm lý lẽ.
- **Bài học:** người chấm phải bị kiểm, không chỉ được dặn.
- **Nguồn:** tệp hiểu 3 §14.5.
</details>

**Câu 2.** Vì sao G3 "đo không cùng câu" không nên xếp vào tầng VALIDATION của P10?

<details><summary>Đáp án</summary>

- VALIDATION là tầng **của hệ**: S9 kiểm câu trả lời trước khi giao.
- G3 không phải hệ trả lời sai, mà **phép đo** của người build sai: so hai nhánh trên hai bộ câu khác nhau.
- Xếp vào VALIDATION thì người sửa sẽ đi sửa S9, trong khi cái cần sửa là script A/B. Gán sai tầng là sửa sai chỗ.
</details>

**Câu 3.** Ca G4 "luật 2 vòng" đang ở lớp nào, nên tới lớp nào, và tới đó bằng cách nào?

<details><summary>Đáp án</summary>

- **Đang ở:** luật chữ trong `~/.claude/CLAUDE.md` câu 5; đã bị vượt 5 lần.
- **Nên tới:** lớp cứng trong script A/B.
- **Cách:** script gọi `dungVa` (`lab/kw16/khuon`) sau mỗi bước; trả DỪNG hay CẦN NGƯỜI XEM thì script **không** mở bước vá mới, ghi lý do vào sổ, chờ chủ dự án chọn khuôn. Phá thử: đưa chuỗi điểm 5 → 5 → 4, xem script có dừng không.
</details>

**Câu 4.** Kể một cổng anh đang tin trong công việc hằng ngày mà chưa từng phá thử. Phá thử nó thế nào?

<details><summary>Đáp án</summary>

Ví dụ:
- **hook chặn commit khi lint đỏ:** cố ý làm lint đỏ rồi commit; hook phải chặn bằng `exit 2`, không phải `exit 1` (keyword 14);
- **CI cấm SKIP ngoài danh sách cho phép:** thêm một test **mới** `t.Skip()` (không có trong `scripts/cong/skip-cho-phep.txt`) trên nhánh nháp; CI phải đỏ;
- **luật deny `Edit(/core/**)`:** thử ghi `core/` bằng lệnh shell (Buổi 0 bước 3).

Ghi kết quả, kể cả khi cổng chặn đúng: "đã phá thử ngày …, chặn" là bằng chứng.
</details>

**Câu 5.** Theo TN2, việc tiếp theo đúng của lò là gì: viết thêm, hay học?

<details><summary>Đáp án</summary>

- **Học.** Tài liệu đã đủ 17 tệp; sổ học 0 dòng.
- Bước tiếp: Buổi 0 (bước 3 phá cổng, bước 5 viết mù), rồi tệp 01 và bài L0.1.
- Đo lại TN2 sau đó: số dòng tài liệu gần như đứng yên, số dòng sổ học tăng. Đó là sản lượng đúng.
</details>

**Câu 6.** Một ca có câu hỏi thật của khách, tên sản phẩm của khách. Ghi vào sổ thế nào?

<details><summary>Đáp án</summary>

- Viết lại thành **hình dạng** của câu ("câu hỏi có số viết kiểu Việt, nhiều ý"), bỏ tên khách, bỏ mã sản phẩm; gọi "tenant thật đầu tiên".
- Câu gốc nằm ở sổ ghi riêng của case, ngoài repo. Sổ ca trong repo chỉ cần đủ để **dựng lại cổng**, không cần dữ liệu khách.
</details>

### 5.9 Đọc thêm

- **Đã mở khi viết:**
  - tệp hiểu 1 §5.3; tệp hiểu 3 §13.2, §13.5, §14.5, bảng 36 hỏng và dòng 418; `nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E;
  - `~/.claude/CLAUDE.md` dòng 9–14, 35–38; `lo-luyen/CLAUDE.md:34`; `ten_hang_test.go` của EAIS;
  - `learning-with` @`873e975`: `lt/03`, `lt/04`, `qit/08`.
- **Chưa mở khi viết:** sổ ghi chi tiết của case thật (ngoài repo, có dữ liệu khách); báo cáo audit RAG cũ (A4 §3) ngoài phần §E đã dẫn.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| gán tầng cho 12 ca | 💡 phán đoán của người viết | một người khác gán độc lập, so theo tên ca |
| G1–G4, 14/76, 10 lỗi RAG cũ | `DOC_CLAIM` (tệp hiểu, báo cáo agent) | mở sổ ghi gốc / transcript và đếm lại |
| ca "tối ưu nhầm tầng" | `DOC_CLAIM` (`~/.claude/CLAUDE.md:37`) | mở báo cáo đo của buổi đó |
| hook `Stop` chống lạc đề, script A/B có `dungVa` | `UNKNOWN` (chưa dựng) | dựng, rồi phá thử một lần |
| cổng tên hãng cục bộ chạy đều đặn | chỉ chạy khi có người chạy `go test` trong lab | đưa vào CI (ĐỀ XUẤT ở `log/HANG-DOI.md`) |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw17/soca`: `TestThieuTungY` (`dotbien:kw17-cong-thieu`, `dotbien:kw17-thieu-keyword`).
- TN2 đọc mọi số từ git ở một mốc giờ; chạy lại 09/11 ra 9926 dòng ở `e02f986`, +9932 dòng ngày 06/11.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw17/soca`: test nguồn là đường dẫn (`dotbien:kw17-duong-dan`).
- ca `qit/15:91` gắn 📝: xếp vào "xong ảo" là của người ghi.

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- chữ "xong ảo" nay gắn nhãn người viết lò (tệp hiểu 3); hai ca 📝 dẫn `qit/15:82-92`.
- `kw17/soca`: test nguồn có "§" (`dotbien:kw17-dau-muc`); `kw17/tenhang`: test phạm vi đuôi tệp và từ viết thường (`dotbien:kw17-duoi-quet`, `dotbien:kw17-chu-thuong`), in theo tên.
- khối vế đỏ TN3 ghi chú số dòng nay là 24; AC6; DoD có ô "Đoán" kèm giờ.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- bảng "Áp vào 12 ca" đủ 12 hàng (thêm G2, 10 lỗi bot RAG cũ, tối ưu nhầm tầng).
- `kw17/soca`: keyword phải đúng hai chữ số ("0a" bị bắt; `dotbien:kw17-keyword-chu`), mọi tầng P10 và quy trình có test (`dotbien:kw17-moi-tang`).
- nhỏ: lỗ tách từ camelCase có từ viết tắt ghi là `shortcut`; `reManh` dẫn `lab/kw17/tenhang/main.go:22`; README thêm 17 vào Q1, Q4, Q5 và sửa AC1 phiếu 17.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: keyword không neo hai đầu ("123" lọt) → `TestKeywordNeoHaiDau`, kèm biên "01", "17" (`dotbien:kw17-neo`, `dotbien:kw17-bien-01`).
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): nguồn chỉ có dấu cách là thiếu nguồn, đúng một lỗi (`dotbien:kw17-nguon-cach`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: "cần người xem, không đỏ, không xanh" mà test chỉ `t.Logf` nên chạy không `-v` thì tín hiệu mất → `go run ./kw17/tenhang` in nhãn `CẤM` / `CẦN NGƯỜI XEM` cạnh từng tệp; tệp sửa câu cho đúng chỗ tín hiệu hiện ra.
- nên sửa: luật "keyword là 01–17" mới ghim ca một keyword → `TestMoiKeywordDeuDuocKiem` (`["08", "99"]`; `dotbien:kw17-moi-keyword`).
- nhỏ: số tệp quét ở khối đầu ra TN3 đo lại; dẫn tệp hiểu 3 (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:266`, `:418`) thay `:262`; "0 ca MODEL" nói rõ là gán theo tầng nên sửa; lỗ tách từ tả lại theo test dò (tên viết hoa toàn bộ dính từ sau, tên ngay sau cụm viết hoa) và ghi `shortcut` ở `reManh`; "CI cấm SKIP" thêm "ngoài danh sách cho phép".

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa: nguồn có một chữ số ("TN2", "dòng 5") chưa có ca → `TestNguonMotChuSo` (`dotbien:kw17-nguon-mot-so`).
- nhỏ: câu "nguồn kiểu nhớ là vậy bị báo MƠ HỒ" nói rõ kiểm thô (`shortcut` ghi ở `reChoKiem`); số tệp quét ở TN3 đo lại.

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa: phạm vi quét chỉ được giữ bằng sàn "≥ 50 tệp", cả một thư mục rơi khỏi quét mà test xanh (đúng lớp lỗi của ca cổng EAIS bỏ `docs/`) → `TestQuetMoiThuMuc` trên gốc repo giả (`dotbien:kw17-quet-moi-thu-muc`).
- nên sửa: mảnh viết hoa toàn bộ (`HANGXYZ3`, `myHANGXYZ`) chưa có ca → thêm vào `TestTachTuBatTenDinh` (`dotbien:kw17-manh-hoa`).
- để lại, ngoài bảng: không quét tên tệp vẫn xanh.

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 17 của `README.md`; thêm AC2–AC5 vì 10/12 ca không có tầng trong P10, và hai ca thật hôm nay chỉ lộ ra khi phá thử và đo | — |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): `ten_hang_test.go:107` → `:105`; 12 ca không gắn SMOKE mà trình bày như phép đo → gắn SMOKE, nói thiên lệch chọn mẫu, đếm theo hai cách (gộp / tách ca RAG); khối đầu ra TN2 không sinh từ đúng lệnh → chạy lại đúng lệnh, dán đầu ra thật | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm ; bảng luồng thêm luồng a–d và bước S / C kèm `tệp:dòng` | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: `lo-luyen/CLAUDE.md:34`; "MODEL 0" chỉ đúng khi gán theo tầng nên sửa, theo tầng hỏng thì ca "xong ảo" là MODEL = 1; ca "xong ảo" kể đúng ca CI/CD (`qit/15:92`); `kw17/soca`: nguồn mơ hồ là MƠ HỒ; lint / CI / routine; `RUNTIME_VERIFIED` thành `SOURCE_VERIFIED`; số tệp quét 75. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: phiếu 17 ở README sửa theo tệp (AC1–AC6, 12 ca); cổng tên hãng có kênh "cần người xem" (`choPhep`); ba chỗ khác cổng EAIS; nguồn ca "xong ảo" là `qit/15:91-92`; `kw17/soca` có test luật keyword. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5: **ĐẠT** (3/17 cả lò, ngưỡng trượt ⇒ khuôn B) | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | soát độc lập vòng 10: KHÔNG ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
