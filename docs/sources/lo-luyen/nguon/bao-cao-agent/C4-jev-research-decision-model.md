# C4 — jev-research: decision model làm mẫu vật cho 0.2 · 0.6 · 4.2 · 4.3 · 4.4 · T8

Phạm vi: `/home/luannt/application/opensource/jev-research` (9 repo bên thứ ba, chỉ đọc, không chạy, không cài).
Nhãn: `[ĐỌC]` = thấy trong mã/tài liệu, kèm tệp:dòng (đường dẫn tính từ gốc `jev-research/`). `[SUY RA]` = tôi suy, kèm cách kiểm. `[GREP]` = kết quả lệnh grep tôi đã chạy.
Mọi con số lấy từ tài liệu của repo là **số của repo, tôi chưa tự chạy lại**; chỉ số dòng/tệp là do `wc -l` tôi chạy.
Không ghi tên nhà cung cấp/model cụ thể: gọi chung "nhà cung cấp model". Có "bí mật" nào trong mã? Không gặp khóa thật; chỉ gặp chỗ đọc khóa từ biến môi trường (typesafe-playground/server.py:150, run.py:18-25), không mở `.env*`.

## 0. Tóm tắt (đọc phần này nếu chỉ có 2 phút)

**Đã chứng minh (có tệp:dòng):**
1. "Độ tin" của decision model **không có một định nghĩa**: ít nhất 5 công thức khác nhau trong 5 repo (mục 3.2). Công thức `1 − H(p)/ln K` của danh mục chỉ là của `openjev` (openjev/openjev/engine.py:436-446) và của trường `confidence` ở Laya; `so1` dùng `max p` (so1/schema.py:66-68). Ngưỡng 0.85 chỉ có nghĩa **bên trong một định nghĩa**.
2. `permutations=2` **không phải mặc định** của so1: mặc định là 1 (open-alternative-jev/so1/decider.py:40-41,47). Trong `kev`, lớp lấy trung bình xoay phương án (`RotationAveraged`, kev/kev/predictors.py:213) chỉ được `kev/benchmark.py:208` dùng, **không có trong `serve.py`/`api.py`** `[GREP]`.
3. Hiệu chỉnh nhiệt độ của so1 (`cross_fit_temperature`, `TemperatureScaler`) **chỉ được gọi từ test**, không từ luồng `decide` hay benchmark `[GREP]`; `Decider` chỉ nhận một `temperature` cố định (decider.py:47).
4. Laya: nhiệt độ được kẹp vào [0.5, 5.0] khi nạp (laya/laya/common.py:856-875); checkpoint tiếng Anh ship nhiệt độ 0.1006 cho nhóm `choice:11+` nên cái chạy thật là 0.5 (laya/examples/34_calibration_temperature.py:31-35). Một tham số hiệu chỉnh **bị đổi âm thầm** sau khi đã "fit".
5. Laya: nhóm `(loại câu hỏi, số phương án)` có ít hơn 10 mẫu bị **bỏ khỏi bản đồ ngưỡng**, và khi đó ngưỡng là 0.0, tức **không bao giờ từ chối** (laya/docs/finetune.md:172). Cổng "cho qua" mở toang đúng lúc ít dữ liệu nhất.
6. `typesafe-playground/lib/routeStep.ts` là mẫu tốt nhất cho "3 vùng": luật cứng chạy **trước** model (41-63), model lỗi → hỏi lại chứ không đoán (90-99), sau khi model chọn thì **kiểm lại luật** (129-143), cần phê duyệt là luật chứ không phải độ tin (144-156).

**Mới nghi (kèm cách kiểm):** xem mục 7.

## 1. Bảng phủ

177 tệp, 36.313 dòng theo `wc -l` (tôi chạy trên `C4.files`). Tất cả đã đọc bằng tool Read tới dòng cuối (tệp dài đọc theo offset/limit). Danh sách loại có chủ đích (UI/web/bench đi kèm, tệp ngoài đường chính) nằm ở mục 7.

| tệp | dòng (wc -l) | đọc trọn? | ID |
|---|---|---|---|
| awesome-jev-examples/scripts/catalog.py | 231 | có | 0.6 (catalog mẫu) |
| awesome-jev-examples/scripts/locales.py | 165 | có | 0.6 (catalog mẫu) |
| CLM/evaluation/bon_eval.py | 320 | có | 0.6, 4.2 |
| CLM/examples/common.py | 210 | có | 0.6, 4.2 |
| CLM/examples/t_rex/run.py | 140 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/backends.py | 148 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/brain.py | 189 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/course.py | 35 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/engine.py | 775 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/__init__.py | 7 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/match.py | 85 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/pilot.py | 735 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/planner.py | 576 | có | 4.3, 4.4 |
| CLM/examples/t_rex/trex/safety.py | 68 | có | 4.3, 4.4 |
| CLM/preprocessing/hf_embeddings.py | 205 | có | 0.6, 4.2 |
| CLM/pyproject.toml | 57 | có | 0.6, 4.2 |
| CLM/README.md | 477 | có | 0.6, 4.2 |
| CLM/src/clm/cache.py | 166 | có | 0.6, 4.2 |
| CLM/src/clm/client.py | 203 | có | 0.6, 4.2 |
| CLM/src/clm/embedder.py | 86 | có | 0.6, 4.2 |
| CLM/src/clm/engine.py | 151 | có | 0.6, 4.2 |
| CLM/src/clm/heads.py | 184 | có | 0.6, 4.2 |
| CLM/src/clm/__init__.py | 35 | có | 0.6, 4.2 |
| CLM/src/clm/schema.py | 166 | có | 0.6, 4.2 |
| CLM/src/clm/server.py | 228 | có | 0.6, 4.2 |
| CLM/tools/playground_mock.py | 131 | có | 0.6, 4.2 |
| CLM/train/adapters.py | 87 | có | T8, 0.6 |
| CLM/train/embed_utils.py | 106 | có | T8, 0.6 |
| CLM/train/finetune.py | 749 | có | T8, 0.6 |
| decision-models-experiments/docs/concepts.md | 205 | có | 0.6, 4.2, 4.3 |
| decision-models-experiments/docs/fine-tuning.md | 210 | có | T8 |
| decision-models-experiments/experiments/01-many-option-classification/context_pilot.py | 119 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/fit.py | 104 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/local/gliner_bridge.py | 61 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/local/verdict_bridge.py | 53 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/pyproject.toml | 15 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/run.py | 311 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/score.py | 62 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/01-many-option-classification/zeroshot_job.py | 148 | có | 0.6, 4.4 |
| decision-models-experiments/experiments/02-fine-tuning/plot_learning_curve.py | 37 | có | T8 |
| decision-models-experiments/experiments/02-fine-tuning/predict_saved.py | 71 | có | T8 |
| decision-models-experiments/experiments/02-fine-tuning/score_per_label.py | 124 | có | T8 |
| decision-models-experiments/experiments/02-fine-tuning/select_balanced.py | 50 | có | T8 |
| decision-models-experiments/experiments/02-fine-tuning/train_encoder.py | 433 | có | T8 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/baselines.py | 202 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/corpus.py | 313 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/decisions.py | 288 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/evalh.py | 109 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/pdf_tools.py | 107 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/scripts/build_corpus.py | 21 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/scripts/pdf_info.py | 16 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/scripts/pdf_orient.py | 26 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/scripts/pdf_render.py | 32 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/scripts/pdf_text.py | 26 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/tasks.py | 172 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/modal_app.py | 125 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/03-jev-vs-open-document-tasks/pyproject.toml | 42 | có | 4.2, 4.4 |
| decision-models-experiments/experiments/common/build_evaluation_docs_dataset.py | 203 | có | T8 |
| decision-models-experiments/experiments/common/build_llm_labels.py | 110 | có | T8 |
| decision-models-experiments/experiments/common/context.py | 74 | có | T8 |
| decision-models-experiments/experiments/common/country_lookup.py | 39 | có | T8 |
| decision-models-experiments/experiments/common/label_excerpts.py | 287 | có | T8 |
| decision-models-experiments/experiments/common/per_label.py | 103 | có | T8 |
| decision-models-experiments/scripts/build_landscape.py | 221 | có | 0.6 |
| jev-ultrafast/examples/flights.py | 68 | có | 4.2, 4.4 |
| jev-ultrafast/examples/run.py | 15 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/agent.py | 174 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/browser.py | 194 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/demo.py | 145 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/__init__.py | 6 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/model.py | 198 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/questions.py | 26 | có | 4.2, 4.4 |
| jev-ultrafast/jev_ultrafast/snapshot.js | 107 | có | 4.2, 4.4 |
| jev-ultrafast/pyproject.toml | 27 | có | 4.2, 4.4 |
| jev-ultrafast/README.md | 142 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/check_guards.py | 137 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/measure_flights.py | 70 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/record_flights.py | 75 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/render_demo.py | 138 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/render_fixture.py | 58 | có | 4.2, 4.4 |
| jev-ultrafast/scripts/smoke.py | 57 | có | 4.2, 4.4 |
| kev/kev/anchors.py | 71 | có | 0.2, 4.2 |
| kev/kev/api.py | 165 | có | 0.2, 4.2 |
| kev/kev/calibrate.py | 73 | có | 4.2, 4.3 |
| kev/kev/data.py | 410 | có | T8 |
| kev/kev/evaluate.py | 221 | có | 4.2, 4.3 |
| kev/kev/jev.py | 63 | có | 0.2, 4.2 |
| kev/kev/metrics.py | 426 | có | 4.2, 4.3 |
| kev/kev/model.py | 508 | có | 0.2, 4.2 |
| kev/kev/predictors.py | 341 | có | 0.2, 4.2 |
| kev/kev/serve.py | 358 | có | 0.2, 4.2 |
| kev/kev/train.py | 680 | có | T8 |
| kev/pyproject.toml | 61 | có | 0.2, 4.2 |
| kev/README.md | 503 | có | 0.2, 4.2 |
| kev/scripts/calibrate_checkpoint.py | 161 | có | 4.2, 4.3, T8 |
| kev/scripts/calibration_audit.py | 148 | có | 4.2, 4.3, T8 |
| kev/scripts/reliability_head.py | 87 | có | 4.2, 4.3, T8 |
| kev/skills/kev-finetune/scripts/plan_size.py | 98 | có | 4.2, 4.3, T8 |
| laya/docs/finetune.md | 359 | có | T8 |
| laya/docs/routing.md | 318 | có | 4.4 |
| laya/examples/18_confidence_gating.py | 138 | có | 4.3 |
| laya/examples/34_calibration_temperature.py | 130 | có | 0.2, 4.2 |
| laya/laya/agent.py | 2156 | có | 0.2, 4.2 |
| laya/laya/calibrate.py | 822 | có | 4.3 |
| laya/laya/common.py | 1027 | có | 0.2, 4.2 |
| laya/laya/confidence.py | 308 | có | 4.3 |
| laya/laya/router.py | 1916 | có | 4.4 |
| laya/laya/train.py | 1331 | có | T8 |
| laya/LOCAL_SETUP.md | 262 | có | 0.2, 4.2 |
| open-alternative-jev/benchmarks/scripts/analyze_run.py | 136 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/benchmark.py | 129 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/benchmark_v2.py | 299 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/library_compare.py | 114 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/make_figures.py | 269 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/prepare.py | 23 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/prepare_v2.py | 58 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/race_laya.py | 76 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/report.py | 22 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/typed_decisions.py | 263 | có | 4.2 |
| open-alternative-jev/benchmarks/scripts/vllm_smoke.py | 18 | có | 4.2 |
| open-alternative-jev/demo/app.py | 134 | có | 4.2 |
| open-alternative-jev/examples/quickstart.py | 32 | có | 4.2 |
| open-alternative-jev/pyproject.toml | 35 | có | 4.2 |
| open-alternative-jev/README.md | 419 | có | 4.2 |
| open-alternative-jev/so1/backends/base.py | 26 | có | 0.2, 4.2 |
| open-alternative-jev/so1/backends/hf.py | 79 | có | 0.2, 4.2 |
| open-alternative-jev/so1/backends/__init__.py | 14 | có | 0.2, 4.2 |
| open-alternative-jev/so1/backends/vllm.py | 88 | có | 0.2, 4.2 |
| open-alternative-jev/so1/calibration.py | 67 | có | 4.2 |
| open-alternative-jev/so1/decider.py | 137 | có | 0.2, 4.2 |
| open-alternative-jev/so1/__init__.py | 19 | có | 0.2, 4.2 |
| open-alternative-jev/so1/prompting.py | 124 | có | 0.2, 4.2 |
| open-alternative-jev/so1/schema.py | 73 | có | 0.2, 4.2 |
| openjev/docker/patches/vision_prefix_lm.py | 59 | có | 0.6 |
| openjev/openjev/api.py | 385 | có | 0.6 |
| openjev/openjev/chat.py | 431 | có | 0.6 |
| openjev/openjev/clef_plugin.py | 34 | có | 0.6 |
| openjev/openjev/clef_vllm.py | 172 | có | 0.6 |
| openjev/openjev/config.py | 189 | có | 0.6, 4.2 |
| openjev/openjev/decisions.py | 219 | có | 0.6, 4.2 |
| openjev/openjev/encoders.py | 569 | có | 0.6, 4.2 |
| openjev/openjev/engine.py | 459 | có | 0.6, 4.2 |
| openjev/openjev/__init__.py | 2 | có | 0.6 |
| openjev/openjev/__main__.py | 8 | có | 0.6 |
| openjev/openjev/mlx_backend.py | 303 | có | 0.6 |
| openjev/openjev/warmup.py | 116 | có | 0.6 |
| openjev/pyproject.toml | 34 | có | 0.6 |
| openjev/README.md | 674 | có | 0.6 |
| openjev/scripts/bench.py | 120 | có | 0.6 |
| typesafe-playground/docs/reranker.md | 27 | có | 4.2, 4.3 |
| typesafe-playground/docs/tool-router.md | 25 | có | 4.2, 4.3 |
| typesafe-playground/lib/agentLoop.ts | 406 | có | 4.4 |
| typesafe-playground/lib/api.ts | 109 | có | 4.2, 4.3 |
| typesafe-playground/lib/callJev.ts | 264 | có | 4.2, 4.3 |
| typesafe-playground/lib/classifyActionWithJev.ts | 113 | có | 4.2, 4.3 |
| typesafe-playground/lib/classifyQuestionWithJev.ts | 207 | có | 4.2, 4.3 |
| typesafe-playground/lib/classifyWithJev.ts | 130 | có | 4.2, 4.3 |
| typesafe-playground/lib/docsFirstTriage.ts | 75 | có | 4.2, 4.3 |
| typesafe-playground/lib/estimateCost.ts | 14 | có | 4.2, 4.3 |
| typesafe-playground/lib/evaluateHardRules.ts | 92 | có | 4.3, 4.4 |
| typesafe-playground/lib/gateDocs.ts | 184 | có | 4.3, 4.4 |
| typesafe-playground/lib/langchain/jev-tool.ts | 84 | có | 4.2, 4.3 |
| typesafe-playground/lib/rerankWithJev.ts | 141 | có | 0.6 |
| typesafe-playground/lib/routeStep.ts | 209 | có | 4.3, 4.4 |
| typesafe-playground/lib/selectRelevantPolicies.ts | 113 | có | 4.2, 4.3 |
| typesafe-playground/lib/serverJev.ts | 136 | có | 4.2, 4.3 |
| typesafe-playground/lib/tool-router/baseline.ts | 62 | có | 4.4 |
| typesafe-playground/lib/tool-router/catalog.ts | 127 | có | 4.4 |
| typesafe-playground/lib/toolRouterClassifier.ts | 56 | có | 4.4 |
| typesafe-playground/lib/tool-router/metrics.ts | 240 | có | 4.4 |
| typesafe-playground/lib/tool-router/mock.ts | 61 | có | 4.4 |
| typesafe-playground/lib/tool-router/route.ts | 346 | có | 4.4 |
| typesafe-playground/lib/toolRouterRules.ts | 22 | có | 4.3, 4.4 |
| typesafe-playground/lib/tool-router/types.ts | 67 | có | 4.4 |
| typesafe-playground/README.md | 223 | có | 4.2, 4.3 |
| typesafe-playground/run.py | 34 | có | 4.2, 4.3 |
| typesafe-playground/server.py | 306 | có | 4.2, 4.3 |
| **tổng 177 tệp** | **36313** | | |

## 2. "Decision model khác LLM sinh chữ ở đâu"

| | LLM sinh chữ | Decision model (kiểu so1 / Kev / Laya / CLM) |
|---|---|---|
| **Đầu vào** | prompt tự do | `state` (chữ/JSON) + danh sách câu hỏi **có kiểu**: Choice (tối đa 255 phương án), Score (2-10 mức có thứ tự), Noul (có/không). Wire format `POST /v1/systemone` (typesafe-playground/server.py:17; schema ở lib/callJev.ts:59-119). `[ĐỌC]` |
| **Đầu ra** | chuỗi token | **phân phối xác suất** trên tập đóng; không có chữ. so1/schema.py:66-68 (`probabilities`, `index`); kev/api.py:94-140; laya/agent.py:1332 (`_decode_answers`). `[ĐỌC]` |
| **Chi phí một lượt** | N lần forward (mỗi token một lần) | **1 lần forward** cho mọi câu hỏi nếu gói chung (so1 `mode="packed"`, decider.py:34-36), nhân lên khi bật `permutations=k` (×k, decider.py:40-43) hoặc `mode="separate"` (mỗi câu hỏi một chuỗi, decider.py:37-38). Tài liệu repo (chưa tự đo): Laya trên CPU 453 ms cho 4 câu hỏi, 113 ms/câu hỏi (laya/LOCAL_SETUP.md:129); Kev-0.8B đọc văn bản 65.000 token 21,2 s lần đầu, 202 ms các lần sau nhờ cache tiền tố (kev/README.md:425); đơn giá đầu vào 0,042 USD/triệu token trong ước tính chi phí của playground (typesafe-playground/lib/estimateCost.ts). `[ĐỌC]` Token đầu ra ≈ 0 `[SUY RA]`; kiểm: không có trường usage đầu ra trong callJev.ts:135-215. |
| **Cách đo độ tin** | không có sẵn; phải hỏi lại k lần hoặc nhờ model tự đánh giá | có sẵn từ phân phối, nhưng **5 định nghĩa** (mục 3.2) + có thể hiệu chỉnh nhiệt độ + đo ECE/Brier/NLL/AURC trên tập giữ riêng (kev/kev/metrics.py:15-21,103-111,276-294,317-426; so1/calibration.py:23-67; laya/laya/common.py:767-788). |
| **Cách hỏng** | bịa, trôi, không tất định | (1) **tự tin mà sai** khi ra ngoài miền (Laya checkpoint tiếng Anh với ngôn ngữ khác: độ đúng 0,100 ở độ tin trung bình 0,949, laya/LOCAL_SETUP.md:166-171); (2) **thiên vị vị trí** (đổi thứ tự phương án thì đáp án đổi: 0,357 ở bản gốc → 0,065 sau fine-tune, laya/docs/finetune.md:185-188); (3) **nhiễu giữa các câu hỏi trong cùng chuỗi** (6-9 % đáp án đổi, so1/decider.py:34-36); (4) **sụp về prior** khi huấn luyện (9/15 lần chạy rời mốc ln K, 6 lần không, laya/docs/finetune.md:152-156); (5) **nhãn không phải 1 token** → đọc sai vị trí (so1/prompting.py:77-86); (6) **top-20 logprobs** của backend vLLM: nhãn nằm ngoài top-20 bị gán sàn (so1/backends/vllm.py:66-82); (7) **không có phương án "không cái nào"** → vẫn buộc chọn một (kev tạo cặp "none" khi huấn luyện, kev/kev/data.py:320-359, và kiểm riêng ở kev/kev/evaluate.py:31-181). `[ĐỌC]` |

Điểm khác quan trọng nhất để mô hình hóa trong đầu: LLM sinh chữ **hỏng ra chữ trông hợp lý**; decision model **hỏng ra một con số trông chắc chắn**. Cả hai đều cần bước đo ngoài model; decision model rẻ hơn để đo (vì đầu ra đóng) nhưng cái bẫy là "ECE thấp trên tập đã fit" (mục 3.2, 4.3).

## 3. Mỗi ID: repo dạy gì

### 3.1 ID 0.2 — logits → softmax

(a) Cơ chế. Mọi biến thể đều đọc một phân phối rời rạc, không có vòng lặp sinh. so1: `label_ids` phải là 1 token mỗi nhãn (so1/prompting.py:77-86) → backend HF chỉ giữ logits ở vị trí cuối (`logits_to_keep`, backends/hf.py:52-79) → softmax có nhiệt độ (backends/base.py:22-26). Backend vLLM: `allowed_token_ids` ép chỉ xét token nhãn (vllm.py:84-88) hoặc `prompt_logprobs` top-20 (vllm.py:54-64). Kev không đọc logit của LM head mà đọc **vector ẩn** ở token `</opt>` rồi dùng đầu con trỏ (kev/kev/model.py:205-223). Laya: encoder hai chiều, token đánh dấu cho điểm, phần không hợp lệ bị che bằng −1e4 trước softmax (laya/laya/common.py:632-635). CLM: cosine giữa đầu `state` và đầu `action` trên embedding của encoder đóng băng, huấn luyện bằng InfoNCE hai chiều (CLM/src/clm/heads.py:41-65; CLM/train/finetune.py:174-183). `[ĐỌC]`
(b) Đúng, đáng học: tách hẳn "đọc phân phối" khỏi "sinh chữ"; nhãn một token; nhiệt độ là tham số của softmax chứ không phải của sinh; backend vLLM `allowed_token_ids` là chính xác (so1/backends/vllm.py:84-88).
(c) Lỗ: top-20 logprobs với nhãn ngoài top-20 bị đặt sàn (vllm.py:66-82) → xác suất sai âm thầm; so1 tự tính xác suất bằng softmax trên chỉ các nhãn, nên "xác suất" là **có điều kiện trên tập nhãn**, không phải xác suất model thật sự gán. `[ĐỌC]`
(d) So với EAIS: EAIS `decide.go` (theo danh mục) **chưa nối vào binary**; so1 là bản tham chiếu nhỏ nhất (decider.py 137 dòng + backends ~200 dòng) để hiểu cái đó làm gì. Về tất định: danh mục 0.2 nói "temperature 0 vẫn không tất định"; ở đây với decision model **không có lấy mẫu**, và Laya ghi 200/200 lần gọi giống từng byte, chạy 4 luồng đồng thời khớp kết quả một luồng (laya/LOCAL_SETUP.md:112,115, số của repo). Nhưng openjev vẫn phải **đặt hạt giống theo băm** để có tất định (openjev/openjev/api.py:268-269) vì nó là mô hình khuếch tán. `[SUY RA]`: tất định của decision model phụ thuộc bộ kernel (batch khác → số cuối khác); kiểm: chạy cùng một câu ở batch 1 và batch 8, so xác suất.

### 3.2 ID 4.2 — decision model: từng vế của danh mục, xác nhận hay bác

| Vế danh mục | Kết luận | Bằng chứng |
|---|---|---|
| "chạy **một** lượt" | **Đúng một phần.** Một lượt nếu gói chung; nhiều lượt khi `permutations>1`, `mode="separate"`, đọc lại khi entropy cao (openjev, engine.py:354-356 với `auto_threshold` 0.1), hoặc văn bản dài chia đoạn (laya/agent.py:1601-1880 `predict_long`). | decider.py:34-43; engine.py:354-356; agent.py:1601 |
| "đọc logit **ở vị trí các nhãn**" | **Đúng với so1, modal_app, JevK5; sai với ≥ 4 biến thể khác**: con trỏ trên vector ẩn (Kev), token đánh dấu trên encoder (Laya), cosine trên embedding (CLM), canvas khuếch tán (openjev), đầu schema chung (Clef). | model.py:205-223; common.py:632-635; heads.py:41-65; openjev engine.py |
| "softmax" | Đúng, kèm nhiệt độ. | base.py:22-26; kev model.py:223 (nhiệt độ chỉ áp lúc eval) |
| "độ tin = 1 − H(p)/ln K" | **Chỉ là 1 trong ≥ 5.** | bảng dưới |
| "hiệu chỉnh bằng nhiệt độ" | Đúng, nhưng **dữ liệu fit phải tách khỏi dữ liệu huấn luyện** và có bẫy kẹp/nhóm (mục 3.2.1). | finetune.md:280-290; calibrate_checkpoint.py:1-32 |
| "đảo thứ tự nhãn (**permutations=2**)" | **Sai về mặc định, đúng về cơ chế.** Mặc định 1; 2 = gốc + đảo ngược; >2 thêm dịch vòng; chi phí ×k. | decider.py:13-28,40-47 |

Năm định nghĩa "độ tin" `[ĐỌC]`:

| Repo | Công thức | Tệp:dòng |
|---|---|---|
| openjev | `1 − H(p)/ln K` (K=1 → 1.0) | openjev/openjev/engine.py:436-446 |
| so1 | `max p` (Noul: `|2p−1|`) | so1/schema.py:66-68; benchmarks/scripts/typed_decisions.py:74 |
| CLM | `p_top − trung bình(các p còn lại)` | CLM/src/clm/schema.py:122-128 |
| Kev (Choice) | `(p_max − 1/K)/(1 − 1/K)` | kev/kev/api.py:127-132 |
| Kev (Score) | `1 − E|mức − mode| / D` (D = độ lệch tuyệt đối trung bình của phân phối đều) | kev/kev/api.py:133-140 |
| Laya | `answer_confidence = max p` cho mọi loại; `confidence` (1 − entropy chuẩn hóa) khác nhau theo loại và **không được chuyển ngưỡng** | laya/laya/common.py:791-844; laya/examples/18_confidence_gating.py:10-15 |

Ví dụ tính tay (tôi tính, không chạy mã): phân phối `[0.5, 0.5, 0, 0]` cho 0.5 theo `1−H/lnK` (H = ln2, ln4 = 2 ln2), 0.5 theo `max p`, 0.333 theo CLM (0.5 − 0.5/3) và 0.333 theo Kev Choice ((0.5 − 0.25)/0.75). Bốn công thức, hai giá trị, và khoảng cách đổi khi K đổi; đây là nội dung Lab 1.

#### 3.2.1 Hiệu chỉnh — cái repo làm đúng và cái làm hỏng
(b) Đúng:
- Tách tập: Laya lấy lát hiệu chỉnh **trước khi huấn luyện** (≤ 400 mẫu hoặc 10 %), giải thích rằng fit trên mẫu đã train cho T suy biến vì model đã chắc chắn (laya/docs/finetune.md:280-285). Kev `scripts/calibrate_checkpoint.py` **từ chối** chạy nếu dữ liệu nằm trong phân phối huấn luyện (1-32).
- Cross-fit 2 gập (so1/calibration.py:55-67), lưới 0.2…4.0 (39-46); kev có nhiệt độ ngoài-gập (`out_of_fold_rows`, metrics.py:317-369) và bootstrap cặp để so hai cấu hình (metrics.py, `paired_bootstrap`); so1 có bootstrap cặp theo cụm (benchmarks/scripts/benchmark_v2.py:77-107).
- Báo "không fit được": dưới 10 mẫu → T=1.0 kèm cảnh báo trong báo cáo (finetune.md:127-132).
(c) Lỗ:
- ECE khác số thùng giữa repo: so1/kev 10 thùng (so1/calibration.py:23-32; kev/metrics.py:15-21), Laya 15 (common.py:767-788) ⇒ **không so ECE giữa repo**.
- so1 hiệu chỉnh chỉ có trong thư viện + test `[GREP]`: `cross_fit_temperature`/`TemperatureScaler` chỉ gọi từ `open-alternative-jev/tests/test_schema_and_calibration.py:6,43,54,61`. Luồng `Decider.decide` không tự áp.
- Laya kẹp [0.5, 5.0] khi nạp (common.py:856-875; ví dụ 34:31-35). Khi huấn luyện lại cho phép [0.1, 10] (finetune.md:286-290) → **hai khoảng khác nhau trong cùng một hệ**. Và `temperature_by_options` cũ còn trong config sẽ **che** giá trị mới (finetune.md:289-290,358-359).
- Ví dụ 18 của Laya nói thẳng: ngưỡng 0.85 là "chính sách trên phân phối ship sẵn", chưa được dữ liệu giữ riêng chứng minh (18:17-23); README Laya (qua ví dụ) nêu ECE trung bình 0.466 khi ship, 0.081 sau khi refit từng nhóm — số của repo, tôi chưa đo.
(d) EAIS: nếu nối `decide.go`, bước hiệu chỉnh phải có **tập giữ riêng của khách** + sổ "T đã áp thật" (đọc lại giá trị sau khi kẹp), không chỉ "T đã fit".

#### 3.2.2 Thiên vị vị trí
(a) Ba hướng: (1) lấy trung bình **xác suất** qua các hoán vị (so1/decider.py:99-102); (2) lấy trung bình **logit/hình học** (kev `RotationAveraged`, predictors.py:213-251); (3) **huấn luyện cho bất biến**: bố cục song song (Laya common.py:280-348), `option_isolation` và KL hoán vị (kev train.py:41-76), `--shuffle-options` (laya finetune.md:164,190-199).
(b) Đúng: Laya/kev đo thẳng "bao nhiêu đáp án đổi khi đảo phương án" (finetune.md:185-199; kev/evaluate.py:31-181) thay vì tin là đã khử.
(c) Lỗ: trong kev, rotation averaging chỉ nằm ở `benchmark.py:208` `[GREP]`; server không dùng. Số trong tài liệu Laya (đổi 0.357 → 0.065 sau fine-tune, finetune.md:185-188; 20 phương án 0.187 → 0.026/0.019, finetune.md:195-199) là **số của repo**, một seed (finetune.md:183) hoặc hai (193).
(d) EAIS: nếu dùng model nhỏ, khử thiên vị bằng huấn luyện rẻ hơn ×k lúc suy luận, nhưng cần dữ liệu có nhãn (xem T8).

#### 3.2.3 Packed vs separate
`mode="packed"` đặt mọi câu hỏi chung một chuỗi: 6-9 % đáp án từng câu đổi dù độ đúng chung không đổi (so1/decider.py:34-36); kev có phép thử riêng (evaluate.py:31-181). `[SUY RA]` từ README so1 (tôi chỉ ghi lại 'nhỏ hơn thì tệ hơn'): với model dưới ~2-4B nên dùng `separate`; kiểm: chạy quickstart 0.5B hai chế độ, so tỉ lệ đổi.

### 3.3 ID 0.6 — các loại model (danh mục nói 4 loại)

(a) Danh mục: LLM sinh chữ · embedding · reranker · decision/classifier. Repo cho thấy ranh giới **không phân hoạch**:
- Reranker **bằng** decision model: `typesafe-playground/lib/rerankWithJev.ts:33-36,83-106,127-129` (xếp hạng tập đóng; "unknown" không được chấm điểm tổng).
- Decision model **là** embedding + đầu nhỏ: CLM giữ encoder đóng băng, đầu khoảng 75 MB (CLM/README.md:61), cache vector LRU (CLM/src/clm/cache.py).
- Decision model **không phải LM nhân quả**: Laya dùng encoder hai chiều (laya/laya/common.py:575-659); Kev thêm đầu con trỏ lên một LM (kev/model.py:205-223).
- Decision model **không phải một lượt cắt ngang**: openjev dùng khuếch tán (openjev/engine.py), đọc lại khi entropy cao.
(b) Đúng: mọi repo giữ hợp đồng "tập đóng, có kiểu, ra xác suất".
(c) Lỗ danh mục: cột "decision model" gom ba kiến trúc có chi phí/độ hỏng khác nhau (mục 2).
(d) EAIS: 4 vai vẫn ổn; nhưng nên thêm 1 dòng "decision có ≥ 6 cách đọc, chọn theo dữ liệu có nhãn có sẵn".

### 3.4 ID 4.3 — ngưỡng 3 vùng

(a) Cơ chế trong repo:
- **typesafe-playground/lib/routeStep.ts** (đọc trọn): luật cứng → model → kiểm lại. `THRESHOLD = 0.85` (10). Cổng: `min(confidence, probability) < 0.85` hoặc một trong hai là null ⇒ "hỏi lại" (102-128). Lỗi model ⇒ node `needs_clarification` với `source:"unavailable"` (90-99). Sau khi model chọn, **kiểm lại**: node bị chặn hoặc không thuộc cạnh cho phép ⇒ `blocked` (129-143). Node `requires_approval` ⇒ vùng "chuyển người" **do luật quyết, không do độ tin** (144-156). Trần 20 bước (37-38), 6.000 ký tự (31).
- **Laya**: cổng hai trạng thái `apply_confidence_gate` (laya/laya/confidence.py:249-308; gọi từ `structured.py:370,447`, `onnx_agent.py:437,666` `[GREP]`); ngưỡng theo nhóm do `fit_abstention_thresholds` (calibrate.py:442-510) với `target_error=0.10` (finetune.md:171), **chỉ được gọi trong `train.py:1145`** `[GREP]` ⇒ chỉ checkpoint tự fine-tune mới có bản đồ ngưỡng.
- **Kev**: không đặt ngưỡng cố định mà vẽ đường **coverage tại sai số cho trước** (`coverage_at_error`, metrics.py:103-111), AURC và đường rủi ro chọn lọc (317-369).
- Số cố định để minh họa: 0.85/0.7 (typesafe-playground/lib), 0.5/0.9/0.8/0.2 (decision-models-experiments/docs/concepts.md:62-80) `[ĐỌC]`.
(b) Đúng: (i) luật chạy **trước** và **sau** model (routeStep.ts:41-63,129-143); (ii) model lỗi → không đoán nhãn (90-99), khớp danh mục; (iii) ngưỡng **theo nhóm số phương án** vì độ tin của K=3 và K=77 không cùng thang (confidence.py:130-153; finetune.md:172); (iv) chọn ngưỡng từ sai số chấp nhận được (kev, laya `target_error`) chứ không từ con số tròn.
(c) Lỗ: (i) bucket < 10 mẫu → ngưỡng 0.0, "không từ chối gì" (finetune.md:172) — **hỏng mở cổng**; (ii) 0.85 là chính sách chưa đo (18:17-23); (iii) routeStep dùng `min(confidence, probability)` mà không nói hai số khác nhau thế nào — hai thang cùng chạm một ngưỡng; (iv) chưa thấy repo nào **đếm số lần model lỗi** (danh mục yêu cầu "đếm lỗi"): routeStep ghi `source:"unavailable"` vào log từng bước (92-98) nhưng không tổng hợp `[ĐỌC]`.
(d) EAIS: `core/policy/policy.go:68` (`Holding`) khớp ý "luật quyết vùng chuyển người". Học thêm: kiểm lại luật **sau** model, ngưỡng theo nhóm, và cấm bucket nhỏ mở cổng. `[SUY RA]` danh mục 4.3 nên bỏ chữ "ba vùng theo độ tin" thành "vùng tự động theo độ tin; vùng người theo luật".

Ba vùng tường minh có trong `laya/examples/40_caching_and_monitoring.py:184` (auto ≥ x, review ≥ y, escalate dưới) nhưng tệp đó **không nằm trong danh sách đọc**, chỉ `[GREP]`.

### 3.5 ID 4.4 — routing

(a) Bốn nghĩa khác nhau của "routing" trong corpus:
1. **Chọn checkpoint theo ngôn ngữ/chữ viết** (Laya `Router`): thứ tự `model=` > `task=` > nhận dạng nhóm câu hỏi > `lang=` > `lang_guess` > phân tích chữ viết/ngôn ngữ nội bộ, rồi `default` (laya/docs/routing.md:46-58; laya/laya/router.py:1175-1307). Ngôn ngữ không nhận ra → `default`; gợi ý lạ → coi là "không phải Anh" → đa ngôn ngữ (routing.md:193-196). Lý do tồn tại: checkpoint tiếng Anh sụp ngoài tiếng Anh **mà vẫn tự tin** (LOCAL_SETUP.md:166-171).
2. **Luật → model → kiểm lại** (routeStep.ts, mục 3.4).
3. **Hai bước danh mục → công cụ, có `none`** (typesafe-playground/lib/tool-router/route.ts:48-63,157-172,185-225,252-346; đọc đầu ra bằng `readChoice` chặt, 123-154; tài liệu docs/tool-router.md).
4. **Chọn bước kế tiếp trong agent**, kèm trình xác minh **độc lập** cho "DONE" (typesafe-playground/lib/agentLoop.ts:202-268,375-388; jev-ultrafast/examples/flights.py:18-38).
(b) Đúng: `Router.route()` trả quyết định **không nạp model** (routing.md:240-252) để debug luật; `RouteDecision` có `reason` (routing.md:42-45); cờ `explain` cho biết nhánh heuristic nào thắng (73-163); `max_loaded=2` và `unload` (257-284). tool-router có `baseline.ts` và `metrics.ts` để so với đường cơ sở (tool-router/baseline.ts, metrics.ts).
(c) Lỗ/khác danh mục:
- **Không thấy cascade theo độ tin** (luật → nhỏ → lớn, leo khi vùng giữa). `grep -rniE "escalat|cascade"` chỉ ra: baseline "escalate khi OCR kém" (decision-models-experiments/.../baselines.py:83) và các ví dụ Laya không thuộc danh sách đọc. Trong **mã đã đọc** không có đoạn nào leo từ model nhỏ lên model lớn. `[GREP]`; cách kiểm: grep lại trong `laya/examples/38_multi_checkpoint_pipeline.py` (chưa đọc).
- "Không bao giờ fallback sang model chưa đo": Laya `default` là **fallback không đo theo ngôn ngữ** (routing.md:54-55; heuristic ngôn ngữ "không phải bộ nhận dạng ngôn ngữ tổng quát", 198-202). Đây là phản ví dụ của luật EAIS.
- Router Laya định tuyến theo **đầu vào**, không theo độ tin của đầu ra.
(d) EAIS: luật "chọn theo vai và số đo" (CLAUDE.md §30) vẫn đúng; repo cho thêm kỹ thuật `route()` khô (không nạp model) + `reason` — nên có cho `intelligence/router/router.go:139`.

### 3.6 ID T8 — tự train / fine-tune

(a) Hai kiến trúc huấn luyện:
- **Kev**: LoRA + đầu con trỏ trên nền đóng (0.8B/4B/9B cùng công thức, README kev:52; 0.8B huấn luyện được trong 4 GB GPU với `--batch 1 --accum 8` bf16, kev/README.md:212 — tài liệu chưa tự chạy); 27B fine-tune đầy đủ bf16 + FSDP2 (kev/README.md:318); vòng lặp ở kev/kev/train.py:523-676, hàm mất mát 41-76, `batch_loss` 342-365; dữ liệu `TRAINABLE/EVAL_ONLY` (data.py:289-291), `augment` + `none_pair` (320-359); tính cỡ mẫu bằng McNemar (skills/kev-finetune/scripts/plan_size.py:25-28).
- **Laya**: fine-tune đầy đủ encoder; `rlcd` (policy gradient trên logit có nhiễu + thưởng bằng quy tắc chấm điểm đúng) hoặc `soft-ce` (laya/docs/finetune.md:246-256; laya/laya/train.py:989-1279; thưởng ở common.py:720-746). Dữ liệu là **phân phối vàng của giáo viên**, không chỉ nhãn cứng (finetune.md:248-250).
- **CLM**: chỉ huấn luyện đầu nhỏ trên embedding đóng băng, InfoNCE (CLM/train/finetune.py:174-183, 253-362); chế độ choice có **đường cơ sở đa số** (567-572).
- **decision-models-experiments/02**: BCE nhiều nhãn với mục tiêu mềm (train_encoder.py:201-214,331-335).
(b) Đúng, đáng học nhất:
- Tách lát hiệu chỉnh trước khi train; ghi lại trong config; cảnh báo khi không fit được (finetune.md:116-132,275-290).
- **Đường cơ sở đơn giản trước**: đa số (CLM finetune.py:567-572), "đo trên 0.5 B" (so1 quickstart.py:12).
- **Chẩn đoán sụp về prior**: bài kiểm "kiểm soát dương" gắn thẻ đáp án vào văn bản (finetune.md:134-150) và lặp nhiều seed vì cất cánh phụ thuộc seed (152-156).
- `--dry-run` đếm mẫu bị bỏ và lý do, ngân sách cập nhật = `epochs × ceil(ceil(items/micro_batch)/grad_accum)` (finetune.md:71-105).
- Kiểm theo **tên** nhóm/bài, báo hiệu chỉnh cạnh độ đúng (finetune.md:316-321).
(c) Lỗ: (i) mọi số chất lượng (0.766 vs 0.727, 0.735 trần giáo viên, finetune.md:4-6,309-314) là **số của tác giả, một seed, trên tập của họ**; (ii) trần = độ nhất quán của giáo viên (finetune.md:349-351) — chất lượng nhãn là trần; (iii) model gốc chưa fine-tune gần ngẫu nhiên: 0.36/0.35 so với 0.318 ngẫu nhiên (finetune.md:3-4) — **decision model nhỏ không dùng được ngay, phải huấn luyện**; (iv) 6.000 quyết định, 4-6 phút trên 2×T4, hoặc 4-5 giờ cho ~30k câu hỏi (finetune.md:267-268) → chi phí rẻ nhưng chi phí **gán nhãn** là chính.
(d) EAIS: điều kiện mở T8 của danh mục ("có ca trượt có tên, đã loại nguyên nhân dữ liệu/route/truy hồi/ngữ cảnh") hợp lý. Thêm điều kiện: **đã có ≥ N nhãn giữ riêng** để làm đường cơ sở và lát hiệu chỉnh, và đã chứng minh model nền không hơn đường cơ sở đa số.

## 4. Luồng chính một lượt chạy

**so1 (nhỏ nhất, để học):** `examples/quickstart.py:28` `decider.decide(...)` → `so1/decider.py:60` `decide` → 64 `decide_many` → `option_orders` (13-28) → `PromptBuilder` dựng chuỗi, xác nhận nhãn 1 token (prompting.py:77-120) → backend: **gọi model** (`backends/hf.py:52-79` hoặc `vllm.py:54-88`) → `softmax` có nhiệt độ (base.py:22-26) → với k hoán vị, cộng xác suất theo vị trí gốc (decider.py:99-102) → `Decision` (schema.py:66-68). Không DB, không mạng (HF cục bộ); vLLM thì gọi tiến trình vLLM.

**Kev (suy luận):** `kev/api.py` (94-140: khóa câu hỏi, công thức độ tin) → `predictors.py:93-147` `LocalPredictor` → `model.py:87-127` `encode` → LM + `PointerHead` (205-223) → xác suất → `serve.py` (PrefixCache 38-91, Server 94-220, cache tiền tố cho văn bản dài).

**Laya (suy luận):** `Router.predict` (router.py:1310) → `Router.route` (1175, không nạp model) → `Router.load` (914, nạp lần đầu = **tải mạng nếu chưa có**) → `Agent.system_one` (agent.py:1883) → `_check_question` (969-1107, kiểm hợp lệ) → forward → `_decode_answers` (1332-1406) áp nhiệt độ theo nhóm → `apply_confidence_gate` (confidence.py:249-308) khi có `min_confidence`.

**typesafe-playground (client của dịch vụ ngoài):** `routeStep` (routeStep.ts:25) → `evaluateWorkflowRules` (luật chặn từ khóa nhạy cảm, toolRouterRules.ts:7-10) → `classifyWorkflowWithJev` → `decideWithJev` (callJev.ts:227) **gọi mạng** tới dịch vụ bên ngoài (`server.py:150-171` đọc khóa từ biến môi trường, timeout 45 s, giới hạn 2 MB) → `resolveDecision` (callJev.ts:156) → cổng 0.85 (routeStep.ts:102-106) → kiểm lại luật (129-143).

**jev-ultrafast (agent trình duyệt):** `agent.py:52-161` vòng lặp → `model.py:81-148` `choose` (**gọi mạng**, `post_json`) → `validate_choice` (30-45) buộc đáp án thuộc tập cho phép → `browser.py:88-107` thao tác → bước DONE phải qua trình xác minh độc lập (examples/flights.py:18-38). Trần 60 bước (questions.py:26).

## 5. Bài lab đề xuất (thấp → cao)

Mỗi bài: đề nêu hành vi, không nêu cơ chế; có phép phá; đáp án tệp:dòng.

**Lab 1 — "Cùng một phân phối, năm điểm tin cậy" (4.2, 4.3; không cần model, không cần mạng).**
Đề: viết một hàm nhận danh sách xác suất, trả "độ tin" trong [0, 1] sao cho 1 = chắc chắn, 0 = đều. Viết năm biến thể theo năm ý khác nhau. Với ba phân phối `[0.5,0.5,0,0]`, `[0.7,0.1,0.1,0.1]`, `[0.4,0.3,0.3]` xếp thứ tự tin cậy theo từng biến thể.
Phép phá: giữ nguyên p_top, tăng K từ 4 lên 40 bằng cách chia nhỏ phần còn lại; xem biến thể nào đổi nhiều nhất, biến thể nào cho phép "chuyển ngưỡng 0.85" sang K khác.
Đáp án: openjev/openjev/engine.py:436-446; so1/so1/schema.py:66-68; CLM/src/clm/schema.py:122-128; kev/kev/api.py:127-140; laya/examples/18_confidence_gating.py:10-15.

**Lab 2 — "ECE đẹp vì tự chấm bài" (4.2; không cần model).**
Đề: sinh 2.000 mẫu logit tổng hợp của model quá tự tin; viết ECE; tìm nhiệt độ làm ECE thấp nhất; báo ECE trước/sau.
Phép phá: fit và đo trên **cùng** tập; rồi đổi số thùng 10 → 15; rồi fit trên tập mà model đã "học thuộc" (độ đúng ~100 %). Giải thích vì sao ba số khác nhau.
Đáp án: so1/so1/calibration.py:23-32,39-46,55-67; laya/laya/common.py:767-788; laya/docs/finetune.md:280-285; kev/scripts/calibrate_checkpoint.py:1-32; kev/kev/metrics.py:276-294.

**Lab 3 — "Cổng ngưỡng chọn bằng sai số chấp nhận được" (4.3; không cần model).**
Đề: cho 1.000 cặp (xác suất, đúng/sai) tổng hợp chia theo số phương án. Chọn ngưỡng cho từng nhóm sao cho sai số trong số câu được tự động ≤ 10 %; kiểm trên nửa còn lại; báo độ phủ.
Phép phá: một nhóm chỉ có 6 mẫu; một nhóm có độ tin không đơn điệu với độ đúng. Hệ của bạn có "mở cổng" không?
Đáp án: laya/laya/calibrate.py:442-510; laya/laya/confidence.py:130-153,190-204; laya/docs/finetune.md:171-172; kev/kev/metrics.py:103-111,317-369.

**Lab 4 — "Luật trước, luật sau" (4.3, 4.4).**
Đề: viết bộ chọn bước kế tiếp có đồ thị cạnh cho phép, một node cần phê duyệt, một node bị chặn. Model giả (hàm) trả (node, xác suất). Yêu cầu: không bước nào đi vào node chặn dù model đòi; model lỗi → hỏi lại.
Phép phá: model giả trả node không thuộc cạnh cho phép với xác suất 0.99; model giả ném lỗi; yêu cầu chứa từ khóa nhạy cảm; 21 bước liên tiếp.
Đáp án: typesafe-playground/lib/routeStep.ts:31-38,41-63,90-99,129-156; lib/toolRouterRules.ts:7-10; lib/tool-router/route.ts:123-154.

**Lab 5 — "Thiên vị vị trí" (4.2; model nhỏ 0.5B CPU, cần tải một lần).**
Đề: cho 30 câu hỏi 4 phương án có đáp án biết trước, hỏi hai lần với thứ tự phương án đảo ngược; đo tỉ lệ đáp án đổi và độ đúng.
Phép phá: tăng lên 12 phương án; thay trung bình xác suất bằng trung bình log; gói 3 câu hỏi chung một chuỗi rồi tách riêng, đo tỉ lệ đổi.
Đáp án: so1/so1/decider.py:13-28,34-44,99-102; kev/kev/predictors.py:213-251; kev/kev/evaluate.py:31-181; laya/docs/finetune.md:185-199.

**Lab 6 — "Decision model từ số 0 với model nhỏ chạy ở máy" (0.2, 0.6, 4.2, T8; không cần mạng sau lần tải đầu).**

Cần tải gì (đọc từ README/mã, **không tải**):
| Thứ | Nguồn | Dung lượng |
|---|---|---|
| Thư viện: `torch>=2.1`, `transformers>=4.51`, `accelerate>=0.30` | open-alternative-jev/pyproject.toml:21 | không có trong repo `[chưa đo]`; kiểm: `pip download --no-deps torch` rồi `ls -l` hoặc xem trang bản phát hành |
| Model mặc định của ví dụ: một model instruct 0.5B tham số | open-alternative-jev/examples/quickstart.py:12; README so1 các dòng 263, 351 | repo không ghi dung lượng. `[SUY RA]` ≈ 1 GB nếu bf16 (0.5 tỉ × 2 byte); kiểm: `du -sh ~/.cache/huggingface` sau lần tải đầu |
| Phương án thay: ba checkpoint Laya | laya/LOCAL_SETUP.md:21 | ~2,3 GB cho cả ba (LOCAL_SETUP.md:21,259); mỗi checkpoint 322M-421M tham số (LOCAL_SETUP.md:129-131) |
| Phương án thay: Kev-0.8B | kev/README.md:32 | repo không ghi dung lượng trọng số; GPU 4 GB đủ để huấn luyện (README:212) |
| Đầu 75 MB của CLM + encoder | CLM/README.md:61 | 75 MB chỉ phần đầu; encoder đi kèm cần tải thêm |

Sau lần tải đầu, chạy ngoại tuyến: `[SUY RA]` đặt biến môi trường chế độ ngoại tuyến của hệ sinh thái HF (chưa thấy trong repo; kiểm: ngắt mạng rồi chạy lại, xem có lỗi tải không). CPU là đủ: Laya đo 453 ms/4 câu hỏi trên CPU 28 luồng (LOCAL_SETUP.md:129) — số của repo, máy khác.

Đề (hành vi): với 8 nhãn đóng, ví dụ "loại câu hỏi vận hành" bằng tiếng Việt, viết hàm nhận câu và trả xác suất cho 8 nhãn **mà không sinh một token chữ nào**, một lượt forward. Có 120 câu có nhãn tay (80 để chọn nhiệt độ, 40 để kiểm). Báo: độ đúng, đường cơ sở đa số, ECE trước/sau, độ đúng khi đảo thứ tự nhãn.
Phép phá (làm tuần tự): (1) nhãn nhiều hơn 1 token; (2) đảo thứ tự nhãn; (3) 20 nhãn thay vì 8; (4) câu ngoài miền (không thuộc nhãn nào) — có nên có nhãn "khác"?; (5) fit nhiệt độ trên 40 câu kiểm.
Đáp án: so1/prompting.py:77-120 (nhãn 1 token); so1/backends/hf.py:52-79 (chỉ giữ logits cuối); so1/backends/base.py:22-26; so1/decider.py:13-28,99-102; so1/calibration.py:39-67; CLM/train/finetune.py:567-572 (đường cơ sở đa số); kev/kev/data.py:320-359 (cặp "none"); kev/kev/evaluate.py:31-181.
Kết quả kỳ vọng `[SUY RA]`: model 0.5B nhiều khả năng gần đường cơ sở với tiếng Việt, và nếu vậy chính là bằng chứng cho điều kiện mở T8 ("đã tới lúc nào mới cần fine-tune"). Kiểm: chạy lab.

## 6. Điều danh mục đang thiếu hoặc nói sai (phần quý nhất)

| # | Danh mục nói/thiếu | Thực tế trong corpus | Bằng chứng |
|---|---|---|---|
| 1 | 4.2: "độ tin = 1 − H(p)/ln K" | Là một trong ≥ 5 định nghĩa; ngưỡng không chuyển giữa chúng. Nên viết "độ tin có nhiều định nghĩa; khi chọn ngưỡng phải ghi định nghĩa". | mục 3.2 |
| 2 | 4.2: "permutations=2" như chuẩn | Mặc định 1. 2 = chi phí ×2. Trong Kev trung bình xoay chỉ ở benchmark. Khử thiên vị có 3 hướng (trung bình xác suất / trung bình logit / huấn luyện bất biến). | decider.py:40-47; predictors.py:213; benchmark.py:208 `[GREP]` |
| 3 | 4.2: "đọc logit ở vị trí nhãn" | Là một trong ≥ 6 cách đọc. | mục 3.2 |
| 4 | 4.2: "một lượt forward" | Không phải luôn: đọc lại khi entropy cao, hoán vị, chia đoạn. | engine.py:354-356; agent.py:1601 |
| 5 | 4.2: "đo ECE trước/sau hiệu chỉnh" | Thiếu: tập fit ≠ tập đo (cross-fit), số thùng ECE khác nhau giữa repo, T bị kẹp khi nạp. | calibration.py:55-67; common.py:856-875 |
| 6 | 4.3: "ba vùng theo độ tin" | Vùng "chuyển người" thường do **luật** (cần phê duyệt), không do độ tin. Thiếu: kiểm lại luật **sau** model; ngưỡng theo nhóm số phương án; bucket nhỏ không được mở cổng. | routeStep.ts:129-156; finetune.md:172 |
| 7 | 4.3: "chọn ngưỡng trên một nửa bộ, kiểm nửa còn lại" | Đúng. Thêm: chọn ngưỡng từ **sai số chấp nhận được** (target error) chứ không từ con số tròn. | calibrate.py:442; metrics.py:103-111 |
| 8 | 4.4: cascade luật → nhỏ → lớn | Corpus **không có** cascade theo độ tin. Có: luật→model→luật, định tuyến checkpoint theo ngôn ngữ, hai bước danh mục→công cụ có `none`. | mục 3.5; grep leo bậc |
| 9 | 4.4: "không bao giờ fallback sang model chưa đo" | Laya `default` là fallback chưa đo theo ngôn ngữ; checkpoint sai miền vẫn tự tin. | routing.md:54-55; LOCAL_SETUP.md:166-171 |
| 10 | 0.6: bốn loại | Ranh giới chồng: reranker bằng decision, decision bằng embedding + đầu, decision không phải LM nhân quả. | rerankWithJev.ts; CLM heads.py; common.py:575 |
| 11 | 0.2: nhấn mạnh không tất định | Decision model không lấy mẫu → tất định hơn nhiều; vẫn phụ thuộc bộ kernel. | LOCAL_SETUP.md:112,115 |
| 12 | T8: "chỉ mở khi có ca trượt" | Thêm: cần nhãn giữ riêng, đường cơ sở đa số, kiểm sụp về prior, nhiều seed; model nhỏ chưa fine-tune ≈ ngẫu nhiên; chi phí chính là gán nhãn và trần là độ nhất quán của người gán. | finetune.md:3-4,134-156,349-351; CLM finetune.py:567-572 |
| 13 | 4.x: "độ tin ≠ đúng" | Chưa có mục nói: tự tin sai ngoài miền; xác minh **độc lập** (ngoài model) cho bước DONE. | LOCAL_SETUP.md:166-171; flights.py:18-38; agentLoop.ts:375-388 |
| 14 | Thiếu: so sánh có nghĩa | So hai cấu hình phải dùng bootstrap cặp theo cụm / McNemar chứ không so hai con số. | benchmark_v2.py:77-107; plan_size.py:25-28 |
| 15 | Thiếu: nhãn "không cái nào" | Tập đóng buộc chọn; Kev huấn luyện có cặp "none" và có phép thử riêng. | data.py:320-359; evaluate.py:31-181 |

## 7. Chưa đọc / không chắc, kèm cách kiểm

Phạm vi tôi **không** đưa vào danh sách đọc (nên không tính "đã đọc"):
- `laya/README.md` (1.809 dòng), `laya/laya/hooks.py` (1.077 dòng): cắt để giữ danh sách trong 25-40 nghìn dòng. Cách kiểm: ghi chú README Laya về hiệu chỉnh (ECE 0.466 → 0.081, nêu trong ví dụ 18) đối chiếu trực tiếp trong `laya/README.md` mục Calibration.
- Các ví dụ Laya 38, 40, 41; `decision-models-experiments/docs/model-classes.md`, `landscape.md`, `models/*.md`; `kev/kev/benchmark.py`, `experiment.py`, `full_ft`, `contrastive`, `rounds`; test của mọi repo; UI (`jev-ultrafast/.../static/app.js`, `CLM/.../static/app.js`, `kev/playground`). Cách kiểm: `grep -rn "RotationAveraged\|apply_confidence_gate" ` đã dùng cho những chỗ tôi viết là `[GREP]`; ba vùng của ví dụ 40 mới chỉ `[GREP]`.
- Hai `__init__.py` rỗng của `decision-models-experiments/.../jev_vs/` bị loại vì Read không đọc được tệp rỗng.
- Số trong README/tài liệu (độ đúng, ECE, độ trễ, kích thước) là **số của tác giả**; tôi không chạy gì.

Điều tôi chưa chắc:
- Kích thước trọng số model 0.5B (~1 GB) là suy từ số tham số; kiểm bằng `du -sh` sau tải.
- Chế độ ngoại tuyến của hệ sinh thái HF không được kiểm trong repo; kiểm bằng ngắt mạng.
- "Tất định phụ thuộc kernel" (mục 3.1d) là suy luận; kiểm: batch 1 vs 8.
- Ý nghĩa của hai số `confidence` và `probability` cùng được min() trong routeStep (routeStep.ts:102-106): tôi chưa mở `classifyWithJev.ts` để xác nhận hai số là hai thang (đã đọc tệp, nhưng không đối chiếu từng dòng trong báo cáo này).
- Một tệp thuộc repo (`typesafe-playground/AGENTS.md`) được hệ thống nạp tự động kèm lời khuyên dùng `cat/sed` đọc mã. Tôi **không** làm theo (luật của điều phối: chỉ Read) và không tính tệp đó vào độ phủ.
