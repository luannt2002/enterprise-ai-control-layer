# Soát `z-luannt-audit-ai.md`: hiểu đúng, kiểm từng khẳng định, và trả lời câu "đã có EAIS thì làm gì trước" (23/11/2026)

> **Tệp được soát:** `~/application/z-luannt-audit-ai.md`. Tệp dài 1.282 dòng, sửa lần cuối lúc 12:36 ngày 23/11 (kiểm lại tối 23/11: không đổi). Tôi chỉ đọc, không sửa tệp gốc. Lúc đầu tôi không nối vào DB nào. Sau khi chủ máy xác nhận 160 là máy test, tôi đo DB bằng phiên chỉ đọc (mục 11.4).
>
> **Đối chiếu với:**
> - repo EAIS `~/application/opensource/enterprise-ai-control-layer` (HEAD `b1a1ebd`, 11/11);
> - bản chép ragbot và workgpt trong `~/application/opensource/audit-ai-flow-enterprise/`;
> - các báo cáo cùng ngày: bản phân tích hai dự án (PT), soát toàn văn playbook (SPT), soát lộ trình (SLT), [mindset tổng hợp](ai-doanh-nghiep-mindset-tong-hop.md), [đặc tả tier](ai-doanh-nghiep-tier-dac-ta.md).
>
> **Nhãn:**
> - **[đo]**: tôi chạy lệnh trong lượt này; lệnh ở mục 9.
> - **[code]**: tôi mở đúng dòng đó.
> - **[lời khai]**: số do agent kia báo, chưa ai đo lại.
>
> Dòng `Lx` là dòng trong tệp được soát.

## 0. Kết luận

**Tệp là gì.** Không phải tài liệu thiết kế. Đây là chuỗi hội thoại giữa bạn và một agent khác, giữ nguyên cả vết lệnh của agent đó ("Analyzed", "Ran", "Created"). Dòng 318–333 có thêm giọng của một trợ lý thứ ba, đang tóm tắt "bản đính kèm". Dòng 101–166 lặp nguyên văn dòng 34–99. Trong lúc nói chuyện, agent kia tạo 5 tệp trong thư mục audit (mục 1).

**Phần đúng, nên giữ** (khớp [mindset tổng hợp](ai-doanh-nghiep-mindset-tong-hop.md)):
1. AI xử lý "vùng xám" của dữ liệu phi cấu trúc; code và DB giữ số và quyết định; LLM đứng cuối, chỉ diễn đạt (N2).
2. Thứ tự kinh doanh: nhập liệu (Data Digestion) → router tới công cụ có sẵn → trợ lý nội bộ → bot phục vụ khách (giống SLT).
3. **Lấy EAIS làm lõi, không viết lại từ đầu; hai repo trên server 130 chỉ là kho tham khảo.** Hướng này đúng, nhưng vì một lý do mà tài liệu không nêu: trong ba codebase, EAIS là cái duy nhất có nền T0 thật (mục 3). Cả workgpt lẫn ragbot đều đạt 0/8 T0 ở mức CÓ (PT).
4. EAIS cần dữ liệu doanh nghiệp thật để thoát dữ liệu giả lập "seed 42" (D-RM-03).

**Phần kỹ thuật cụ thể không dùng được như đang viết** [đo]:
- **11/38 đường dẫn vào EAIS không tồn tại**, và 2 chỗ dẫn quá cuối tệp. Bảng "8 tệp Go lõi, đọc 30 phút là hiểu 100% EAIS" (L782–788) có **6 tệp không tồn tại**. Hàm `Engine.Ask` mà tài liệu bảo "chỉ cần đọc" cũng **không tồn tại**.
- Các tên route, tên bảng và mã lỗi ở phần "Trạm" phần lớn **không có trong code** (mục 3, dòng 17–19 của bảng).
- **Đề xuất port `number_format` của ragbot sang EAIS là port lỗi.** Chạy thật, ragbot ra "1tr5" = 1.005.000, "2tr5" = 2.005.000, "4 ngàn" = 4. Trong khi EAIS **đã có** "ngàn", "1tr6" = 1,6 triệu và "1tr499" = 1.499.000, kèm test (mục 4).
- **Trạng thái thật của EAIS bị bỏ qua:**
  - MVP **chưa ra**;
  - Fuel WIN đạt **0/7** cổng trên bộ giữ lại;
  - nhánh gộp ngày 11/11 **chưa qua soát độc lập và đột biến**;
  - HEAD dừng với lời "**dừng vá, chờ chủ dự án chọn khuôn**".

  Tài liệu khen đúng những phần chưa được soát ("khung thép 2.475 test đang xanh"); con số đó là của ngày 24/10.

**Bí mật và dữ liệu cá nhân** (mục 6):
- L3 có chuỗi kết nối DB kèm mật khẩu tài khoản `postgres` (superuser) dạng rõ. **Chủ máy xác nhận 23/11: `10.0.1.160` là máy test, không lo lộ mật khẩu**, nên việc đổi mật khẩu đã được bỏ.
- Vẫn cần một vai chỉ-đọc không phải superuser, nhưng vì lý do kỹ thuật: EAIS từ chối mọi vai superuser hoặc BYPASSRLS (mục 7, bước 0).
- L207 có tên và số điện thoại của một người; nhiều dòng khác có tên khách, địa chỉ, đơn hàng. Nếu đây là dữ liệu test thì không cần che. Nếu là bản chép từ prod thì nên che khi đưa vào bộ ca.

**Phân tích sâu thêm (mục 11):**
- Trong 5 tệp agent kia sinh ra, tệp "giải phẫu" bám code (31/31 đường dẫn có thật), còn tệp "các Trạm" thì bịa (8/14 đường dẫn không tồn tại, 24 lần nhắc định danh không có trong code).
- Luồng hỏi thật S0–S10, đọc từ code.
- Kế hoạch đọc thẳng DB WorkGPT và ghi ngược vào bảng CRM **trái chế độ A trong hợp đồng vận hành của chính EAIS**.
- Đo DB `uat_workgpt_ai` chỉ đọc (mục 11.4):
  - 92.356 tin, dữ liệu còn sống tới 20/11;
  - SĐT phủ 10,71%, và bóc từ tin nhắn thì trần chỉ 12,9%, nên mục tiêu ">80%" không đạt được theo cách này;
  - chỉ 42 tin giống chốt đơn;
  - **bộ dò `bot_no_reply` hỏng âm thầm**: thiết kế watermark chỉ bắt khoảng 14% ca; từ 09/07/2026 bộ dò đọc một bảng đã ngừng cập nhật, nên từ 08/2026 bắt 0/266.

**Trả lời câu bạn hỏi** ("đã có EAIS thì nên làm gì trước"): mục 7, cộng bước chèn ở 11.5. Ngắn gọn: vai chỉ-đọc không phải superuser (EAIS bắt buộc) → gỡ quyết định đang chặn EAIS → bộ ca thật khoá trong git → pack đúng khuôn → một lát Data Digestion hẹp, ghi vào kho của EAIS chứ không ghi vào DB UAT.

## 1. Cấu trúc tệp và 5 tệp agent kia sinh ra

| Dòng | Nội dung |
|---|---|
| 1–4 | Câu hỏi của bạn: "đã có EAIS… nên làm cái gì trước"; kèm chuỗi kết nối DB (mục 6) |
| 6–99 | Video QuânIT: AI làm gì và không làm gì; bản đồ 5 công nghệ; 4 ưu tiên |
| 101–166 | Lặp nguyên văn 34–99: 65/66 dòng trùng [đo] |
| 166–315 | Agent nối `10.0.1.160:5432`, đo 13 DB; nêu 4 "mỏ vàng và điểm mù", 4 luồng Digestion |
| 318–333 | Trợ lý thứ ba tóm tắt và **cảnh báo đúng** (L333): "tin chứa chuỗi giống SĐT" chưa phải "SĐT của đúng khách" |
| 334–451 | Quét 160 bảng của `uat_workgpt_ai`; đề xuất dùng nó làm "phòng lab", chọn 3 doanh nghiệp mẫu |
| 456–491 | "Universal AI Base" 5 tầng: lõi giữ luật, adapter giữ tên bảng |
| 496–580 | Chọn EAIS làm lõi; 6 chỗ "đắp" từ ragbot/workgpt |
| 584–701 | "Giải phẫu 100%" EAIS, 8 phần; "đục 5 mũi"; lộ trình 2 pha |
| 705–831 | "6 viên gạch" nếu viết từ đầu; "8 tệp lõi"; 4 bước đặt tay code |
| 836–882 | Hiểu luồng qua 4 câu hỏi ở 4 trạm |
| 884–1245 | Trạm 0–7 chi tiết, kèm "nằm ở đâu trong code EAIS" |
| 1246–1282 | Mục lục của `STATION_BY_STATION_MASTER_BLUEPRINT.md` |

Năm tệp agent kia tạo, tất cả nằm trong `audit-ai-flow-enterprise/` [đo số dòng]:

| Tệp | Số dòng |
|---|---|
| `UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md` | 163 |
| `UNIVERSAL_AI_BASE_ARCHITECTURE.md` | 217 |
| `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` | 158 |
| `EAIS_100_PERCENT_FLOW_ANATOMY.md` | 345 |
| `STATION_BY_STATION_MASTER_BLUEPRINT.md` | 956 (L1281 dẫn tới L1045, quá cuối tệp) |

Chúng nằm cùng thư mục với bản chép có bí mật và dữ liệu khách. Thư mục đó sẽ bị xoá khi xong L5, nên phải quyết có giữ 5 tệp này không trước khi xoá.

## 2. Mindset của tài liệu, diễn lại cho đúng

Ý gốc dùng được: **"Bánh mì kẹp tất định".** Đầu vào phi cấu trúc thì để model đọc. Ngay sau đó là code chuẩn hoá và đối soát. Ở giữa, router đưa câu hỏi số liệu thẳng vào SQL hoặc công cụ. Gom ngữ cảnh xong thì để LLM diễn đạt. Sau cùng là code kiểm số. Ý này khớp N2, N7, N13 của [mindset tổng hợp](ai-doanh-nghiep-mindset-tong-hop.md) và bất biến 1 của QuânIT.

Ba chỗ mindset của tài liệu lệch so với bằng chứng:
1. **Thiếu T0 làm trước.** Không có bước nào về danh tính, quyền truy cập, vết, bộ ca khoá trước, pháp lý dữ liệu, trước khi đem dữ liệu khách thật vào làm "phòng lab". EAIS có sẵn nhiều mảnh T0, nhưng tài liệu không dựa vào chúng để xếp thứ tự.
2. **Hứa "100%" bằng cổng yếu.** Tài liệu có 57 lần "100%" [đo]. Cổng `SUM(dòng) == Total` để lọt lỗi lệch 1.000 lần ở mọi ô và lỗi đổi số giữa hai dòng (SPT, [đo]). Kết luận "Database sạch 100%" (L71) và "chạy chuẩn 100% từ tuần đầu" (L99) không có phép đo nào.
3. **Gọi Jev/Kev là "Deterministic Router ~25ms" với ngưỡng `prob < 0.90`** (L45). Số đo của chủ máy: xác suất dao động 0,43–0,53, lật 3/132 câu; "~25ms" chưa ai đo; ngưỡng phải suy từ tỉ lệ chi phí (N8).

## 3. Kiểm các khẳng định về EAIS

| # | Khẳng định (dòng) | Kết quả | Bằng chứng |
|---|---|---|---|
| 1 | Go 1.26 (L531) | ĐÚNG | `go.mod`: `go 1.26.0`, toolchain 1.26.4 [đo] |
| 2 | "~2.475 test đang xanh" (L533, L668) | MỘT PHẦN | Số đo ngày 24/10 ở `a35f3d8` (`docs/STATUS.md:30`); bản chốt sau đó là 2.482. Ở HEAD chưa ai đo. Nhánh gộp ngày 11/11 **chưa qua soát độc lập và đột biến** (`STATUS.md:3-7`) [đo] |
| 3 | "69+ đột biến" | ĐÚNG | `CHANGELOG.md:400` [đo] |
| 4 | 9 câu Cổng QuânIT trích nguyên văn (L531) | ĐÚNG | `docs/ROADMAP-DAY-DU.md:95-110` [code] |
| 5 | `pgstore` từ chối superuser và BYPASSRLS (L623, L672) | ĐÚNG | `platform/pgstore/pgstore.go:42-61`, `knowledge_sql.go:53-57` [code] |
| 6 | `ProtocolDecide = "typed_questions"`, `Choice`, `Propositions` (L542) | ĐÚNG | `intelligence/models/decide.go:21, 48, 67` [code] |
| 7 | 0 lời gọi model trên route số liệu (L543) | ĐÚNG theo lời repo | `README.md:98`; chưa chạy |
| 8 | `settle()` hồi sinh bản bị bác; khoá tư vấn FNV-64a (L630–631) | ĐÚNG cơ chế | `execution/reports/tr3.go:19-21`, `engine.go:67-78` [code]. "Triệt tiêu 100% deadlock" thì chưa đo |
| 9 | "716.133 câu tổ hợp" là của `BindClaims` (L675) | GÁN NHẦM | Đó là corpus của **cổng phán quyết câu xác nhận** (`CHANGELOG.md:183`) [đo] |
| 10 | "13 bảng" (L621) | SAI SỐ | Migrations 0001–0011 tạo **16** bảng, đúng danh sách tài liệu tự liệt kê [đo] |
| 11 | Trích README L33–35 về "seed 42" và `whole_tables` | MỘT PHẦN | Nội dung có thật nhưng ở `README.md:295, 332`. L34–35 nói D-RM-03 và nút thắt S4 [đo] |
| 12 | "repo hơn 800 files" (L771) | SAI | 1.178 tệp được theo dõi [đo] |
| 13 | "lõi chỉ 8 tệp Go, khoảng 3.500 dòng" (L776) | SAI | 183 tệp Go không tính test, 44.943 dòng. Riêng `ask.go` 1.972, `intent.go` 2.095, `rag.go` 1.483 [đo] |
| 14 | "`Engine.Ask` hơn 150 dòng ở `ask.go:105-260`" (L790) | SAI | Không có `Engine.Ask`. Hàm điều phối là `(a *Ask) Handle`, `ask.go:121-378` (258 dòng); hai nhánh trả lời ở `:493-691` và `:692-999` [đo] |
| 15 | Bảng "8 tệp lõi" (L782–788) | SAI | **Không tồn tại:** `core/contracts/types.go`, `data/normalization/vietnamese.go`, `execution/reports/service.go`, `data/sourceoftruth/reconciler.go`, `execution/commands/executor.go`, `reliability/validation/validator.go` [đo] |
| 16 | Mọi đường dẫn EAIS trong tài liệu | 11/38 KHÔNG TỒN TẠI; 2 dẫn quá cuối tệp | Thêm 5 tệp không có: `data/ingestion/service.go`, `data/pgstore/store.go`, `intelligence/intent/detector.go`, `reliability/audit/logger.go`, `security/auth/authorizer.go`. Dẫn quá cuối tệp: `kiem_so.go` (77 dòng, dẫn L1-L140), `decide.go` (112 dòng, dẫn L1-L120) [đo] |
| 17 | Route `RouteStructuredFact`, `RouteCommand`, `RouteKnowledgeRAG` (L784, L951–958, L1167–1171) | KHÔNG CÓ | 0 tệp. Route thật: `RouteSQLQuery`, `RouteCalculation`, `RouteRAG`, `RouteHybrid`, `RouteClarification`, `RouteHumanEscalation`, `RouteReject`, `RoutePlan`, `RouteCheck`, `RouteDirectLLM`, `RouteAgent` [đo] |
| 18 | Bảng `evidence_chunks`, `audit_traces`, `command_log`, `audit_events` (Trạm 1, 5, 6) | KHÔNG CÓ | 0 migration nào tạo [đo] |
| 19 | Mã `DIMENSION_MISMATCH`, `APPROX_DROPPED`, `UNBOUND_NUMBER_IN_TEXT`, `MATH_MISMATCH`, `StatusContested`, `StatusBlockedValidation` | KHÔNG CÓ | 0 tệp. Chỉ `SUBJECT_MISMATCH` là có [đo] |
| 20 | S9 kiểm "6 chiều" | L545 ĐÚNG; L1039–1045 LỆCH | `Claim` (`core/contracts/contracts.go`) có chủ thể / chỉ số / kỳ / giá trị kèm đơn vị / nguồn. Phần Trạm 6 đổi thành Number / Unit / Subject / Dimension / Period / Approx: bỏ "nguồn", thêm "Approx" [code] |
| 21 | Pack có 8 tệp YAML (L652) | ĐÚNG | `tenants/construction/pack/`: `pack, lexicon, sources, metrics, intents, policy, templates, tools`. Nhưng "Bước 1" (L801–803) lại bảo tạo `dimensions.yaml`, `units.yaml`, `statuses.yaml`, ba tệp không có trong khuôn pack [đo] |
| 22 | "S2 thiếu tiền ghép thương mại '1tr499', '2tr5'" (L566, L687) | SAI CHIỀU | Mục 4 |
| 23 | chatbridge "chỉ nhận webhook 1 kênh Zalo OA" (L824) | SAI | Đây là cầu webhook chung cho ứng dụng chat khi có người tag bot. **Chế độ mặc định `llm` gọi model thẳng**; chỉ phòng trong `EAIS_CHATBRIDGE_EAIS_ROOMS` mới đi qua EAIS (`cmd/chatbridge/README.md`) [code] |
| 24 | "Đã đọc hết 100% các gói mã nguồn" (L523, L613) | SAI | Vết lệnh của chính agent: mở tối đa 7.167 dòng trong 25 tệp Go (cận trên). Repo có 44.943 dòng trong 183 tệp. Agent **không mở** `intent.go` (S4, 2.095 dòng), tức "nút thắt số 1" [đo] |

**Đọc bảng thế nào.** Phần tài liệu **dẫn lại lời README hay STATUS** của EAIS phần lớn đúng (dòng 1–8). Phần **tự dựng "bản đồ" và "Trạm"** thì bịa tên tệp, tên route, tên bảng và mã lỗi (dòng 13–19). Người mới đọc theo bản đồ đó sẽ đi tìm những thứ không tồn tại.

## 4. "Rút ruột" ragbot và workgpt: chạy thật trên đúng ví dụ của tài liệu

**`parse_money_vn` của ragbot (`number_format.py`): đúng 9/12** [đo, chạy mã gốc]:

| Chuỗi | ragbot ra | Đúng phải là |
|---|---|---|
| "4 ngàn" | 4 | 4.000 |
| "1tr5" | 1.005.000 | 1.500.000 |
| "2tr5" | 2.005.000 | 2.500.000 |
| "4k", "4.000", "4 nghìn", "1tr499", "200tr", "100 triệu", "520.000đ", "520k", "0,52 triệu" | đúng | |

Tài liệu ghi `1tr5 → 1500000` (L136) và đề xuất port `_TR_COMPOUND_RE` sang EAIS để xử lý "1tr499", "2tr5" (L566, L687). Nhưng EAIS **đã có** những ca này [code]:
- `data/normalization/engine.go:41` có "ngàn" = 1000;
- comment `:407-408` ghi "1tr6" = 1,6 triệu, "1tr499" = 1.499.000;
- test `NRM-V-017` khẳng định "giá 1tr6" = 1.600.000 VND, `NRM-V-019` khẳng định "1tr499" = 1.499.000.

Tức là port nguyên văn sẽ **thay bộ đúng bằng bộ sai**. Chạy trực tiếp bộ của EAIS trên "1tr5", "2tr5", "4 ngàn" thì CHƯA ĐO được: build cần module `golang.org/x/text v0.43.0` mà cache chưa có, và tôi không tải từ mạng. Lưu ý: EAIS để các hậu tố lóng ("k", "tr", "củ") cho **pack khai báo** (`engine.go:39`). Pack mới cho WorkGPT phải khai đủ ba hậu tố này.

**`query_range_parser` của ragbot** [đo, chạy mã gốc]:
- "trên 1000 lít" bị hiểu thành lọc giá ≥ 1.000đ;
- "từ 500k đến 1tr5" cho trần 1.000.000;
- "bao nhiêu mẫu" ra `None`, dù tài liệu (L567) khẳng định bộ này nhận được kiểu câu đó;
- "dưới 2tr", "dưới 100k", "đắt nhất" thì đúng.

Bộ này chỉ hiểu giá (SPT), nên chưa đủ làm router.

**Ba mẫu khác tài liệu đề xuất lấy về:**
- **`tool-executor.service.ts:212-239`**, được nêu làm mẫu "khoá chống trùng" (L93, L160). Chính chỗ này là lỗi đã xác nhận: gửi email lỗi vẫn để lại dòng, nên lần sau báo "đã gửi" (PT, SPT). Mẫu đúng là claim rồi nhả claim của `portal-payment.service.ts:77-200` (SPT).
- **`detect_cross_row_misattribution`** của ragbot, đề xuất port để vá điểm mù `whole_tables` của S9 (L568). Theo SPT, bộ dò này chỉ hiểu chữ ASCII và chạy ở chế độ chỉ quan sát. Nên port **ý tưởng**, viết lại có test bằng bộ vector của EAIS; không chép mã.
- **"Code 130: `ragbot/app/services/kev_service.py`"** (L1164): tệp không tồn tại trong bản ragbot từ server 130 [đo].

## 5. Số liệu DB trên `10.0.1.160`: lời khai, có mâu thuẫn nội bộ

Lúc viết mục này, tôi **không** nối DB: không dùng chuỗi kết nối nằm trong tệp, và không dùng tài khoản superuser. Mọi số ở mục này là [lời khai] của agent kia. Sau khi chủ máy xác nhận 160 là máy test, tôi đo lại bằng phiên chỉ đọc. Kết quả đối chiếu từng khẳng định nằm ở **mục 11.4**.

**Mâu thuẫn ngay trong tài liệu:**
- Số tin nhắn của `uat_workgpt_ai`: 88.886 (L203) so với 92.356 (L359, L400, L483, L805).
- Số tệp đính kèm: 6.680 (L246, L287) so với 6.816 (L361, L372, L408, L483).
- Số kênh: "10 kênh" (L188) so với "12 kênh" (L399, L824, L1118).

**Phát hiện đáng giữ, nhưng cần đo lại bằng vai chỉ-đọc:**
- Enum không thống nhất (`chat`/`CHAT`, `zalo`/`ZALO`, `web`/`webbot`), có cả chuỗi rác trong `channel_type` (L220–234). Truy vấn lọc theo một giá trị sẽ bỏ sót mà không báo lỗi. Đây là lỗi "hỏng âm thầm" thật.
- Các bảng CRM đích gần như trống, trong khi dữ liệu thô nằm trong chat (L353–363).

**Phải hiểu đúng trước khi đặt mục tiêu:**
- Câu "phủ SĐT từ 10,7% lên >80–85%" (L259, L278) là **mục tiêu**, chưa có phép đo nào.
- Tin chứa chuỗi giống SĐT không có nghĩa là SĐT của chính khách đó. Chính L333 đã cảnh báo điều này. Ngoài ra, 26.161 tin là tin nhóm Zalo (L400): trong nhóm, gán SĐT nhầm người rất dễ xảy ra. Muốn tự điền thì phải đo độ chính xác gán theo từng người trên bộ ca gán tay.

## 6. An ninh, dữ liệu cá nhân và cách agent kia làm việc

1. **L3 có chuỗi kết nối PostgreSQL kèm mật khẩu tài khoản `postgres` (superuser) dạng rõ**, trỏ tới server có 13 DB. Tệp nằm ở gốc `~/application`, không có git. Ngày 20/11, phần không có ở đâu khác của 7 tệp `z-luannt-*` cũ đã được trích nguyên văn vào `giu-nguyen/z-luannt-trich/` của `backup-1811` (`DOI-MAY.md:89`). Tệp này mới tạo nên chưa nằm trong số đó, nhưng nếu đi theo cùng quy trình mà chưa che thì mật khẩu sẽ bị trích theo.
   **Chủ máy quyết 23/11:** `10.0.1.160` là máy test, không lo lộ mật khẩu; không đổi mật khẩu. Vai chỉ-đọc không phải superuser vẫn cần, vì lý do ở mục 7, bước 0.
2. **Dữ liệu cá nhân thật trong tệp:**
   - L207 có tên và SĐT của một người;
   - L360, L403, L911 có tên khách, địa chỉ, đơn hàng;
   - `UNIVERSAL_AI_BASE_ARCHITECTURE.md` và `STATION_BY_STATION_MASTER_BLUEPRINT.md` mỗi tệp có 1 dòng chứa số dạng SĐT di động. Tôi chỉ đếm, chưa mở, nên chưa rõ là số mẫu hay số thật.

   **Việc cần làm:** thay bằng dữ liệu đã che.
3. **Agent kia nối DB bằng superuser và lấy mẫu nội dung của 13 DB**, gồm cả DB của dự án khác (`worklog_uat`, `abms_devnew`, `ragbot_v2_dev`) (L166–184, L334–343). Cách làm này trái quyền tối thiểu, và trái chính nguyên tắc của EAIS (từ chối mọi vai superuser).
4. **Dùng dữ liệu khách thật làm "phòng lab"** (L387–451) đúng về nhu cầu (D-RM-03), nhưng phải làm đúng trình tự:
   - có cơ sở pháp lý để xử lý dữ liệu cá nhân;
   - che dữ liệu trước khi đưa vào bộ ca;
   - giữ bộ ca ở nơi được phép;
   - tính tới Luật AI 134/2025, hiệu lực từ 01/03/2026 ([báo cáo độ tin cậy](ai-doanh-nghiep-do-tin-cay-luong-chuan.md)).
5. **Đề xuất ghi ngược vào DB UAT** (điền `zalo_workgpt_user_chat.phone`, tạo `crm_persons`, `crm_orders`; L278, L359–363). DB này dùng chung với app khác. Chỉ nên ghi vào kho riêng của EAIS hoặc vào một bản sao, trừ khi có người chịu trách nhiệm duyệt.
6. **Dấu hiệu xu nịnh.** Bốn câu trả lời mở đầu bằng "Đúng 100%" hoặc "chuẩn xác 100%" ngay sau khi bạn nêu ý (L387, L656, L706, L836) [đo]. Chỉ có một lần phản biện thật ("cấm viết lại từ đầu", L665–678), và lần đó đúng. Khi agent đồng ý ngay mà không kèm số đo, nên đòi lệnh chạy.

## 7. Trả lời câu gốc: đã có EAIS thì nên làm gì trước?

Thứ tự dưới đây theo nguyên tắc "đúng khuôn trước, tinh chỉnh sau" (N1) và luật nhà "2 vòng KHONG-DAT cùng lớp thì dừng vá, xét lại khuôn". Chính EAIS đang đứng ở điểm dừng đó.

| Bước | Làm gì | Vì sao trước | Kiểm bằng gì |
|---|---|---|---|
| 0 | Tạo một vai chỉ-đọc, **không phải superuser**, cho `uat_workgpt_ai` | EAIS từ chối mọi vai superuser hoặc BYPASSRLS, cả ở kho của nó (`platform/pgstore/pgstore.go:55-61`) lẫn ở nguồn SQL tri thức (`platform/pgstore/knowledge_sql.go:53-57`) [code]. Dùng tài khoản `postgres` thì EAIS không chạy. Việc đổi mật khẩu thì bỏ: chủ máy xác nhận 160 là máy test | EAIS khởi động được với vai mới; vai mới không ghi được |
| 1 | Gỡ quyết định đang chặn EAIS: chọn khuôn cho lớp "đổi hành vi mặc định mọi pack"; soát độc lập và chạy đột biến cho nhánh gộp `b44ff5d` | HEAD đang "dừng vá, chờ chủ dự án chọn khuôn". Xây tiếp trên nền chưa soát là thêm rủi ro | `docs/CHO-QUYET-DINH.md` có lời quyết; lượt soát mới DAT; danh mục đột biến chạy lại đều bị bắt |
| 2 | Bộ ca thật đã che, **khoá trong git trước khi chạy**: lấy từ `uat_workgpt_ai` bằng vai chỉ-đọc, 1–3 bot có dữ liệu thật, gán nhãn tay (đơn, giá, SĐT đúng người), kèm nhánh nền. Chạy baseline của EAIS hiện tại | Thoát "seed 42" (D-RM-03); mọi bước sau cần số trước và số sau trên cùng bộ (N4) | Số ca, nhãn, sha của bộ ca nằm trong git trước lần chạy đầu |
| 3 | Pack `workgpt_crm` theo **khuôn thật 8 tệp** (`pack, lexicon, sources, metrics, intents, policy, templates, tools`); lexicon khai `k`, `tr`, `củ` | EAIS để tiếng lóng cho pack. Tài liệu bảo tạo `dimensions.yaml`, `units.yaml`, `statuses.yaml` là sai khuôn | Pack biên dịch qua `Compile`; bộ vector NRM của pack mới xanh |
| 4 | Một lát Data Digestion hẹp (đơn hàng trong chat): S2 của EAIS → bóc tách → **cổng toán theo từng trường và đơn vị** cộng định mức, không chỉ `SUM == Total` → giữ `HELD` khi lệch. **Ghi vào kho của EAIS, không ghi vào DB UAT** | Đây là ưu tiên số 1 của chính tài liệu, nhưng có cổng đủ mạnh | Độ chính xác và độ phủ trên bộ ca bước 2; chỉ cho tự ghi sau ≥299 ca liên tiếp chấm mù không lỗi |
| 5 | Router S4: dùng số đo của chính EAIS (13/15 ca đỏ H1 sai đầu tiên ở S4; 7/92 câu quy trình tới được RAG; `README.md:34`) để quyết D-RAG-03 (dự phòng B1) và cách dùng `Decide` (Jev/Kev) | "Nút thắt số 1" của EAIS. Ngưỡng phải suy từ tỉ lệ chi phí, chạy ≥3 lượt (N8) | Tỉ lệ đúng S4 trên bộ ca, trước và sau |
| 6 | Port **ý tưởng** từ ragbot, kèm test bằng vector của EAIS: dò số lấy nhầm hàng khác (cross-row), kiểm số trong câu trả lời. **Không** port mã `number_format` hay `query_range_parser` | Mục 4: mã ragbot sai đúng ở các ca được nhắm | Vector NRM và S9 của EAIS phải còn xanh; thêm ca "1tr5", "4 ngàn", "trên 1000 lít" |
| 7 | Bật chatbridge chế độ `eais` cho đúng phòng thử | Mặc định là `llm`, tức gọi model thẳng, bỏ qua EAIS | Vết `eais trace` có cho mọi câu ở phòng thử |

Bỏ khỏi lộ trình gần: fine-tune bằng Tinker hay Roboflow (Trạm 7), và "Universal AI Base" viết mới. Cả hai đều cần bước 2 và bước 4 có số đo trước.

## 8. Bản đồ đọc EAIS đã kiểm, thay bảng "8 tệp" của tài liệu

Mọi tệp dưới đây có thật [đo]; số trong ngoặc là số dòng. Đọc theo thứ tự luồng hỏi:

| Bước | Tệp |
|---|---|
| Điều phối S0–S10 | `core/pipeline/ask.go` (1.972): `(a *Ask) Handle` ở `:121-378`; nhánh số liệu `answerMetric` `:493-691`; nhánh tài liệu `answerKnowledge` `:692-999` |
| Hợp đồng dữ liệu | `core/contracts/contracts.go` (`Value`, `Span`, `Claim`, `NormalizedInput`) |
| S2 chuẩn hoá | `data/normalization/engine.go` (831), `numwords_vi.go`, `lexicon.go` (`Compile`) |
| S3 thực thể | `data/entityresolution/resolver.go` (287) |
| S4 ý định | `intelligence/intent/intent.go` (2.095); `intelligence/models/decide.go` (112) |
| S5 định tuyến | `intelligence/router/router.go` (312) |
| S6–S7 tri thức | `intelligence/rag/rag.go` (1.483), `semantic.go` (400) |
| Số liệu nguồn sự thật | `data/sourceoftruth/query.go` (358) |
| S9 kiểm số | `reliability/validation/binding.go` (146), `knowledge.go` (351) |
| S10 vết | `observability/traces/trace.go` (94) |
| Nạp dữ liệu | `data/ingestion/ingest.go` (459) |
| Kho báo cáo ngày | `execution/reports/engine.go` (612), `tr3.go` (214), `doc.go` (48) |
| Lệnh có kiểm soát | `execution/commands/command.go` (209) |
| Kho Postgres | `platform/pgstore/pgstore.go` (278) |
| Cầu chat | `cmd/chatbridge/` (`main.go` 384, `ngu_canh.go` 220, `kiem_so.go` 77) |
| Pack mẫu | `tenants/construction/pack/` (8 tệp) |
| Schema | `db/migrations/0001…0011` (16 bảng) |

## 9. Lệnh đã chạy (chạy lại được, đều chỉ đọc)

```bash
N=~/application/notes/du-lieu/nghien-cuu-20261123; E=~/application/opensource/enterprise-ai-control-layer
# mọi đường dẫn EAIS trong tài liệu: có hay không, dẫn quá cuối tệp không
python3 -I -B $N/kiem_duong_dan_tai_lieu.py ~/application/z-luannt-audit-ai.md $E
# chạy thật parse_money_vn và query_range_parser của ragbot trên ví dụ của tài liệu
python3 -I -B $N/thu_parse_tien_ragbot.py ~/application/opensource/audit-ai-flow-enterprise/ragbot/src
# trạng thái và kích thước EAIS
git -C $E log -1 --format='%h %ad %s' --date=short; sed -n 1,10p $E/docs/STATUS.md
git -C $E ls-files | wc -l; git -C $E ls-files '*.go' | grep -v _test.go$ | xargs cat | wc -l
# tên route, bảng, mã lỗi mà tài liệu nêu
grep -rln RouteStructuredFact --include=*.go $E | wc -l
grep -h -i -o 'create table \(if not exists \)\?[a-z_.]*' $E/db/migrations/*.sql | awk '{print $NF}' | sort -u
for c in DIMENSION_MISMATCH APPROX_DROPPED UNBOUND_NUMBER_IN_TEXT MATH_MISMATCH StatusContested; do grep -rln $c --include=*.go $E | wc -l; done
# test sẵn có của EAIS cho tiền ghép
grep -n 'NRM-V-017\|NRM-V-019' $E/data/normalization/engine_test.go
# đếm dòng có chuỗi kết nối kèm mật khẩu và số dạng SĐT (chỉ đếm, không in giá trị), có đối chứng dương qua stdin
grep -c 'postgres\(ql\)\?://[^ ]*:[^ ]*@' ~/application/z-luannt-audit-ai.md
```

## 10. Còn CHƯA ĐO

- ~~Mọi số trên DB `10.0.1.160`~~: đã đo `uat_workgpt_ai` chỉ đọc (mục 11.4). 13 DB còn lại trên máy đó chưa đo.
- Bộ chuẩn hoá S2 của EAIS chạy trực tiếp trên "1tr5", "2tr5", "4 ngàn": thiếu module `golang.org/x/text v0.43.0` trong cache, và tôi không tải từ mạng.
- Nội dung 2 dòng có số dạng SĐT trong 2 tệp agent kia tạo: chưa mở.
- Số test ở HEAD hiện tại của EAIS: chưa chạy bộ test.

## 11. Phân tích sâu thêm (23/11, chiều, sau khi chủ máy xác nhận 160 là máy test)

### 11.1 Năm tệp "blueprint": tin tệp nào

Chạy cùng script kiểm đường dẫn, cộng đếm các định danh không có trong code [đo]:

| Tệp | Đường dẫn vào EAIS | Định danh không có trong code | Đánh giá |
|---|---|---|---|
| `EAIS_100_PERCENT_FLOW_ANATOMY.md` (345 dòng) | 31/31 có thật | 0 | **Đáng đọc nhất.** Viết sau khi agent mở code thật. Các mẫu tôi kiểm đều khớp: S2 đọc "rưỡi" và nghìn viết cách (`numwords_vi.go`, `ruleSpaceThousands`); `settle()`; khoá FNV-64a; C0–C7 có đọc lại và ba trạng thái DONE / UNKNOWN / FAILED (`execution/commands/command.go:1-2, 33-55`). Riêng nhãn "100%" thì sai (mục 3, dòng 24) |
| `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` (158) | 9/9 | 0 | Đường dẫn đúng. Nội dung đề xuất mắc cùng lỗi với tài liệu gốc: port mã ragbot, đọc thẳng DB (11.3) |
| `UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md` (163) | không dẫn EAIS | 0 | Số liệu DB là lời khai (mục 5) |
| `UNIVERSAL_AI_BASE_ARCHITECTURE.md` (217) | không dẫn EAIS | 0 | Kiến trúc mới viết thêm; trái với kết luận "lấy EAIS làm lõi, không build mới" của chính tài liệu |
| `STATION_BY_STATION_MASTER_BLUEPRINT.md` (956) | **8/14 không tồn tại** | **24 lần** (tên route, bảng, mã lỗi, tệp bịa) | **Không dùng để học code.** Viết sau cùng, theo kiểu tường thuật |

**Quy luật:** chất lượng giảm dần theo thời gian của cuộc hội thoại. Tệp viết ngay sau khi mở code thì bám code; tệp viết sau đó, để "giảng" cho dễ hiểu, thì tự đặt tên. Muốn tin một tệp như vậy, chạy `kiem_duong_dan_tai_lieu.py` trên nó trước.

### 11.2 Luồng hỏi thật của EAIS, đọc từ `core/pipeline/ask.go:121-378`

| Chặng | Làm gì | Ở đâu |
|---|---|---|
| S0 | Kiểm đầu vào, trần 2.000 ký tự | `validateRequest`, `MaxTextRunes` (`:38`) |
| S1 | Tenant lấy từ principal đã xác thực, phải trùng tenant của runtime; gắn tenant vào context để tầng lưu trữ đặt GUC cho RLS | `:130-136` |
| S2 | Chuẩn hoá bằng lexicon của pack | `a.RT.Normalizer.Normalize` (`:144-146`) |
| S3 | Nhận dạng thực thể theo danh mục của tenant | `entityresolution.Resolve` (`:148-150`) |
| S4 | Ý định theo luật trước. Hai lớp phụ, mặc định tắt: **dò chỉ mục tri thức** (tất định) cho câu mở hội thoại mà luật không nhận; **viết lại câu bằng model** cho câu nối tiếp có lịch sử. Thứ tự này chọn theo số đo ngày 26/10 | `:156-188` |
| Lọc quyền ý định | Câu hỏi lại chỉ được kể những ý định người hỏi có quyền, không lộ nhãn | `:192-200` |
| S5 | Định tuyến theo ý định, quyền và phạm vi; đọc danh mục lỗi thì báo lỗi hạ tầng, không mở toang | `router.Route` (`:210-216`) |
| Cổng câu xác nhận | Câu xác nhận nêu nhiều con số, hoặc mốc thời gian không đọc được, hoặc nhóm số mơ hồ ("bể 2 500 lít") thì chuyển sang hỏi lại, không tự chọn cách đọc | `:218-250` |
| S6–S9, nhánh số liệu (`SQL_QUERY`, `CALCULATION`, `HYBRID`) | Lấy số từ nguồn sự thật (`a.RT.Metrics.Query` trên `a.Deps.Facts`), rồi kiểm bằng `validation.Fidelity` và `validation.BindClaims`. HYBRID chỉ nối phần tài liệu khi phần số liệu đã có câu trả lời | `answerMetric` (`:493-691`), `:290-310` |
| S6–S9, nhánh tri thức (`RAG`) | Câu nhiều vế thì tách (bằng model khi lớp viết lại đã tách, không thì tách tất định theo "và", ",", "?") rồi trả lời từng vế | `answerKnowledge` (`:692-999`), `answerParts` (`:1000`) |
| Route chưa nối | `DIRECT_LLM`, `FULL_TEXT_SEARCH`, `TOOL`, `WORKFLOW`, `AGENT` báo lỗi cấu hình, không giả vờ trả lời | `:328-331` |
| S10 | Che tên thực thể ngoài phạm vi người hỏi; câu chứa chuỗi giống bí mật thì không trích vào vết; dựng bản ghi quyết định để phát lại; lấy dấu vân tay của chính câu đã giao | `:333-373` |

Ba điều tài liệu gốc nói sai về luồng này:
1. Không có `Engine.Ask`.
2. Trong luồng hỏi **không có "MCP Tools"**: route `TOOL` chưa được nối.
3. Lệnh ghi (C0–C7) là luồng **riêng**, nhận yêu cầu có cấu trúc chứ không nhận chữ tự do (`command.go:1-2`), nên không phải "Ngả 3" của router.

### 11.3 Kế hoạch của tài liệu so với hợp đồng vận hành của chính EAIS (`enterprise-ai-control-layer/AGENTS.md`)

| Luật của EAIS | Tài liệu đề xuất | Đánh giá |
|---|---|---|
| §9, hai chế độ sở hữu. **A (Tích hợp):** doanh nghiệp đã có CRM/ERP/app có API thì "EAIS đọc và ghi qua API bằng token của người dùng"; "Ở chế độ A, EAIS không đọc database của khách vòng qua quyền của app". **B (Tự lo):** doanh nghiệp chỉ có Zalo/Excel/giấy thì EAIS tự thu, chuẩn hoá, đối soát, lưu trữ | Adapter đọc thẳng `zalo_workgpt_messages` từ DB (L270–285, L483, L805–814); ghi ngược `crm_persons`, `crm_orders`, `user_chat.phone` (L278, L359–363, L569) | **Trái chế độ A**, vì WorkGPT là app có API và có bảng CRM. Các bảng `crm_*` còn không nằm trong schema của `workgpt_master_ragbot`, tức thuộc một service khác [đo]. Ngoại lệ hợp lý duy nhất là trích **bộ ca đánh giá offline**, không phục vụ người dùng; muốn dùng ngoại lệ đó thì chủ dự án phải ghi quyết định |
| §9, "EAIS KHÔNG phải… CRM / ERP thay thế khi khách đã có" | Điền dữ liệu vào `crm_persons`, `crm_orders`, `crm_products` thay cho app | Trái |
| §19, capability mặc định ĐÓNG cho tới khi có bằng chứng: model phân loại ý định, MCP, agent, vision, fine-tuning | Trạm 5 "MCP Calculator", Trạm 7 "Tinker / Roboflow / YOLO", "đặt Jev/Kev vào S4" như việc mặc định | Trái thứ tự. Mỗi thứ phải có một lỗi tái lập được, mà khả năng hiện có không giải nổi, trước khi mở |
| §24 + §38, "Failure cụ thể nào đang buộc EAIS phải có thứ này?" | "5 mũi đục", tức một danh sách tính năng cần thêm | Đảo ngược. Đúng luật là chạy baseline trên bộ ca thật (Pha 1 của chính tài liệu), lấy lớp lỗi đầu tiên làm việc đầu tiên |
| §16, §17: không đưa hành vi riêng của một tenant vào phần dùng chung; pack mô tả cấu hình, code mới là hành vi | "Thêm chế độ đọc schema WorkGPT vào `cmd/chatbridge/ngu_canh.go`" (L565) | Nên là adapter hoặc cấu hình theo tenant |

**Câu hỏi kiến trúc còn mở, không phải lỗi đã chứng minh:** chính `cmd/chatbridge/ngu_canh.go` của EAIS đọc thẳng DB của ứng dụng chat (`CHAT_DB_URL`, pool chỉ-đọc, `:3, :43`). Tôi không tìm thấy ADR nào cho việc này. Trong `docs/CHO-QUYET-DINH.md` chỉ có D-KO-ANH (28/10), là quyết định cho ảnh đi thẳng tới model. Nếu ứng dụng chat là "app của khách" thì đây cũng là chế độ A; chủ dự án nên chốt và ghi ADR.

### 11.4 Đo DB `uat_workgpt_ai` trên máy test 160, chỉ đọc

**Cách đo.**
- Chạy `psql` trong image `postgres:17` có sẵn. Phiên xin mặc định `default_transaction_read_only=on` qua `PGOPTIONS` (bộ đo tự in ra `on`) và `statement_timeout` 60 giây. Đây là mặc định của phiên do client xin, không phải khoá phía server: một vai superuser có thể `SET` lại. Từ tối 23/11, mọi phép đo chạy trên bản clone cục bộ bằng vai thường `workgpt_app` (`chay_do_db_local.sh`).
- Chỉ in số đếm và ID bot; không in nội dung tin, SĐT, tên khách hay chuỗi kết nối.
- Lần đầu bộ phân loại quyền chặn, và tôi đã dừng. Tôi chạy sau khi chủ máy xác nhận 160 là máy test và cho dùng tài khoản trong tệp.
- Số dưới đây lấy từ lần chạy lại chiều tối 23/11. Lệnh, chạy trong `notes/du-lieu/nghien-cuu-20261123/`: `bash chay_do_db_160.sh <DB> <tệp .sql>`.
  - DB `uat_workgpt_ai`: `do_db_160_chi_doc.sql`, `do_db_160_bo_sung.sql`, `do_db_160_chon_viec.sql`, `do_db_160_bot_no_reply.sql`, `do_db_160_mui_gio.sql`, `do_db_160_latest.sql`, `do_db_160_conversation.sql`, `do_db_160_wm_time.sql`, `do_db_160_cot.sql`.
  - DB `ragbot_dev`: `do_db_160_cron_cot.sql`, `do_db_160_cron_audit.sql`, `do_db_160_cron_wm.sql`.
  - DB `postgres`: `do_db_160_ten_db.sql`, chỉ liệt kê tên DB.

**Đối chiếu với khẳng định của tài liệu:**

| Khẳng định (dòng) | Đo được | Kết luận |
|---|---|---|
| 88.886 (L203) hay 92.356 tin (L359…) | `zalo_workgpt_messages` = **92.356**; tin cuối 20/11/2026 08:47; 961–1.346 tin/tháng từ 08/2026 (tháng 11 tính tới ngày 20) | 92.356 đúng; 88.886 là số cũ. Dữ liệu còn sống |
| 6.680 (L246) hay 6.816 tệp (L361…) | `zalo_workgpt_google_storage_upload` = **6.816** | 6.816 đúng |
| "10 kênh" (L188) hay "12 kênh" (L399…) | bảng bot có 12 giá trị `channel_type`, trong đó 2 là chuỗi rác ("payment 1.7 million", "gói test zalo_oa…", 6 dòng); còn 10 kênh thật | Hai số đều đúng, đếm hai cách khác nhau |
| Enum bẩn `chat`/`CHAT`, `zalo`/`ZALO`, `web`/`webbot`, rác trong `channel_type` (L220–234) | `msg_type` chỉ có `CHAT` viết hoa, nhưng có 503 NULL thật cộng **1 dòng là chuỗi "NULL"**. Tệp tải lên có `ZALO` (148) cạnh `zalo` (5.415). Tin có `webbot` (1.182) cạnh `web` (2.557). Bot có 2 giá trị rác như trên | Đúng, trừ cặp `chat`/`CHAT` (không có ở DB này). Lọc theo một giá trị sẽ sót mà không báo lỗi |
| Bảng CRM đích gần như trống (L353–363) | `crm_persons` 2, `crm_person_links` 2; `crm_orders`, `crm_order_items`, `crm_products`, `crm_payments`, `crm_activities`, `crm_merge_suggestions` đều 0 | Đúng |
| Phủ SĐT 10,7% → mục tiêu ">80–85%" (L259, L278) | Có SĐT 256/2.391 = **10,71%**. Tin có chuỗi giống SĐT di động: 701 (mẫu chặt), 727 (cho phép dấu cách, chấm, gạch), 3.911 (mẫu lỏng); 89–92 số khác nhau. 241/701 (34,4%) tin đó do **phía bot hoặc nhân viên** gửi. Khách đang thiếu SĐT mà chính họ từng gửi số: **49–53**/2.135 | Số nền 10,7% đúng. Mục tiêu 80% **không thể đạt bằng cách bóc từ tin nhắn**: điền hết số khách tự gửi thì trần chỉ là 12,76–12,92% |
| "Mỏ vàng" đơn hàng | Tin giống chốt đơn (có "tổng" và số tiền): **42**. Tin có số tiền: 2.066 | Nhỏ. Không đủ làm bộ ca "nhập đơn" |
| Top bot là nguồn dữ liệu lớn | Bot 5: 24.593 tin nhưng chỉ **25 người gửi**, tin cuối 13/01/2026. Trong top 10, chỉ bot 144 (messenger, 5.849 tin, 31 người gửi, tin cuối 18/11) và bot 83 (zalo, tin cuối 20/11) còn hoạt động. Có 7.308 tin **không gắn bot nào** (`row_bot_id` rỗng), 212 người gửi | Nhiều tin, ít khách. Muốn có bộ ca đa dạng thì phải gộp nhiều bot |

`CONTACT_CARD`: 343 tin danh thiếp. Đây là nguồn SĐT có cấu trúc, chưa đo phần nằm trong đó. `zalo_workgpt_audit_messages`: 1.189 dòng.

**Bộ dò `bot_no_reply` của workgpt hỏng âm thầm, đã chứng minh bằng code và DB.**

Đo DB xác nhận phát hiện W5b-R1 (đọc từ code, ghi chú gốc `w5b…md:23-25`), và tìm thêm nguyên nhân làm nhãn tắt hẳn từ 07/2026. Lỗi có ba lớp.

**Lớp 1, thiết kế (W5b-R1, lý do 1; code).**
- Cron `bot-audit-sync` chạy mỗi 5 phút (`cron/cron.manager.ts:54-58`). `cron_job_settings` của DB `ragbot_dev` không có dòng nào cho job này, nên lịch mặc định đang có hiệu lực.
- Mỗi lượt chỉ quét tin có `id > watermark`, rồi dời watermark lên id lớn nhất của cả bảng tin nhắn (`modules/bot-audit/bot-audit.service.ts:371-376, 479-491`). Vậy mỗi tin chỉ được xét một lần.
- Nhãn chỉ gắn khi lúc quét, tin vẫn là tin cuối của hội thoại **và đã cũ hơn 5 phút** (`:403-428`, điều kiện 5 phút ở `:426`). Lượt quét đúng giờ xét tin lúc tin mới 0–5 phút tuổi, nên nhãn chỉ bắn được khi lượt quét bị trễ.

**Lớp 2, mới, đo DB: bộ dò đọc một bảng đã bị bỏ.**
- Bộ dò bắt buộc tin phải khớp `message_id` với `zalo_workgpt_messages_latest`. Bảng này **ngừng cập nhật từ 09/07/2026 07:08**: 1.071 dòng, dòng mới nhất mang mốc đó.
- Tin khách có `message_id` khớp bảng này: tháng 04–07/2026 có 12–36 tin mỗi tháng (20, 12, 36, 36); tháng 08–11/2026 có **0/240, 0/446, 0/692, 0/330**.
- Nền tảng nay ghi tin cuối của hội thoại vào `zalo_workgpt_conversation`: 7.061 hội thoại, `last_time` mới nhất 20/11/2026 08:47:49, trùng từng giây với tin cuối của bảng tin nhắn.
- Trong repo workgpt không có chỗ nào ghi `messages_latest`. Có hai chỗ còn đọc nó: `bot-audit`, và `modules/bot/bot.repository.ts:163-168` (hàm `findUserInfoByBot`, gọi ở `bot.service.ts:535`) lấy tin cuối của từng khách. Vậy danh sách khách theo bot cũng đang hiện tin cuối dừng ở 09/07/2026 (lượt soát 3 chỉ ra; ảnh hưởng lên giao diện chưa đo).

**Lớp 3, bác bỏ một phần W5b-R1 (lý do 2: "lệch 7 giờ").** Lý do này không đứng với hai bảng `messages` và `messages_latest`. Đo số tin theo giờ trong ngày (`do_db_160_mui_gio.sql`):
- tin dồn vào 2–10 giờ, giảm ở 5 giờ và 11–12 giờ, gần như vắng ở 17–23 giờ;
- theo giờ VN, đó là giờ hành chính 9–17h, nghỉ trưa 12h, bữa tối 18–19h, và ban đêm;
- vậy cột `time` lưu UTC, và phép so với `NOW() AT TIME ZONE 'UTC'` là đúng múi.

Ghi chú múi giờ mà W5b dựa vào (`cron/handlers/reengage.handler.ts:11`, "giờ VN lưu như UTC") nói về `zalo_workgpt_conversation.last_time`. Nhưng `last_time` trùng từng giây với `time`, mà `time` lưu UTC, nên chính ghi chú đó cũng đáng ngờ. Hệ quả với cron reengage (`:68` so với `now() AT TIME ZONE 'Asia/Ho_Chi_Minh'`) chưa kiểm; đã ghi vào L11 của sổ việc.

**Số đo** (`do_db_160_bot_no_reply.sql`, sửa sau lượt soát 3, chạy trên bản clone cục bộ đã so khớp bản gốc). "Ca" là tin của khách thoả cùng bộ lọc với code, **gửi thẳng tới bot** (`latest.receiver_id = b.uid`, `bot-audit.service.ts:425`), và đã là tin cuối của hội thoại ít nhất 5 phút. "Ca có nhãn" là **phần giao**: chính tin đó mang nhãn `bot_no_reply`.

| Giai đoạn | Ca theo định nghĩa của code | Ca có nhãn | Bắt được | Nhãn tổng | Ca chat nhóm (ngoài định nghĩa) |
|---|---|---|---|---|---|
| 05/2025–07/2026 | 2.148 | 295 | **13,7%** | 305 | 1.620 |
| 08/2026–11/2026 | 266 (49, 18, 161, 38) | **0** | **0%** | 0 | 61 |

- Kiểm định nghĩa bằng dữ liệu: 301/303 tin mang nhãn là tin gửi thẳng tới bot.
- Trong 08–11/2026 còn có 147 tin khách gửi thẳng tới bot sau tin cuối cùng của bot trong hội thoại, tức không bao giờ được trả lời.
- **Đính chính:** bản trước của mục này đếm cả tin nhóm (3.768 và 327 ca) và ghi tỉ số nhãn trên ca (8,1%) thay vì phần giao. Lượt soát 3 chỉ ra lỗi này (CHẶN-5, `du-lieu/nghien-cuu-20261123/soat-doc-lap-lan-3.md`).
- Lưu ý về dữ liệu: id tin nhắn không tăng theo thời gian (khoảng id 55.959–91.065 chứa tin từ 05/2025 tới 09/2026), nên DB UAT từng được nạp hoặc khôi phục dữ liệu. Tỉ lệ 13,7% vì vậy có nhiễu, chỉ dùng làm cận.

**Cron không chết, nhưng nhãn vẫn bằng 0** (`do_db_160_cron_audit.sql`, `do_db_160_cron_wm.sql` trên `ragbot_dev`):
- Log `cron_job_runs` bắt đầu từ 07/09/2026. Từ đó tới 23/11: 11.950 lượt, 0 lượt lỗi, khoảng cách trung vị đúng 300 giây.
- Có 38 lần trễ quá 5,5 phút, dài nhất khoảng 6 ngày.
- Watermark trong log (93.348) trùng watermark và id lớn nhất của `uat_workgpt_ai`, nên đây đúng là cron đồng bộ DB này.
- Sau 38 lần trễ, tồn đọng toàn tin cũ hơn 5 phút, vậy mà vẫn 0 nhãn. Điều này khớp với lớp 2: không tin nào còn khớp `messages_latest`.
- Nhãn từ khoá vẫn được ghi (`churn_risk` lần cuối 10/11/2026).

**Hệ quả:** báo cáo "bot không trả lời" trên dashboard của workgpt (`bot-audit.service.ts:164-178`) luôn báo thấp. Từ 08/2026 nó báo 0, trong khi có 266 lượt khách nhắn thẳng cho bot rồi chờ quá 5 phút.
- **Sửa:**
  1. đọc `zalo_workgpt_conversation` (`last_sender_id`, `last_time`, `row_bot_id`) thay cho `messages_latest`;
  2. tách bước dò "không trả lời" khỏi watermark tăng dần: mỗi lượt quét lại các hội thoại có tin cuối từ khách và cũ hơn 5 phút, rồi ghi bằng `ON CONFLICT DO NOTHING`;
  3. thêm cảnh báo khi bảng nguồn ngừng có dòng mới. Chính lần hỏng này kéo dài 4 tháng mà không ai biết.
- **Test (đỏ trước, xanh sau):** khách gửi tin lúc t, không ai trả lời. Quét lúc t+1 phút thì chưa có nhãn; quét lúc t+6 phút thì có đúng 1 nhãn. Code hiện tại đỏ ở bước t+6, vì hai lý do: watermark đã đi qua tin đó, và tin không có trong `messages_latest`.

Nhãn `complaint` cũng ngừng từ 03/03/2026, dù sau đó vẫn có hàng nghìn tin. Nhãn này dò bằng từ khoá, không dính watermark 5 phút, nên chưa kết luận được là hỏng. Cách kiểm: chạy lại danh sách `KEYWORDS` của nhãn này trên tin sau 03/03, đếm số tin khớp.

**Chưa đo:**
- 26.161 tin nhóm Zalo (L400);
- 13 DB còn lại trên máy 160;
- việc `update_info` có ghi vào `user_chat.phone` hay không. Backend nhận `PUT` nằm ở repo khác; xem Phụ lục E5 của bản phân tích hai dự án.

### 11.5 Cập nhật thứ tự làm (bổ sung mục 7)

Chèn một bước giữa bước 1 và bước 2: **chốt WorkGPT thuộc chế độ A hay B** (§9 của EAIS).
- **Chế độ A** (mặc định, vì WorkGPT có API và CRM): Data Digestion đọc tin qua API của WorkGPT, ghi kết quả qua API (hoặc vào kho của EAIS dưới dạng đề xuất chờ duyệt). Bộ ca đánh giá offline trích từ DB được, nếu chủ dự án ghi quyết định ngoại lệ.
- **Chế độ B:** chỉ hợp lý nếu WorkGPT không giữ sự thật CRM. Điều này trái với việc nó có sẵn các bảng `crm_*`.

Bước này quyết định Data Digestion đọc từ đâu và ghi vào đâu, nên phải chốt trước khi viết dòng adapter nào.
