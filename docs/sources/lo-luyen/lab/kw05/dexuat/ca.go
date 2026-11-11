// Các đề nghị mẫu, mỗi cái dừng ở một cổng khác nhau (thứ tự khớp test).
package main

var (
	taiXe  = nguoiHoi{"tài xế", "cong-ty-A", map[string]bool{"doc_dau": true}}
	thuKho = nguoiHoi{"thủ kho", "cong-ty-A", map[string]bool{"doc_dau": true, "tao_phieu": true}}
	cacCa  = []struct {
		nh  nguoiHoi
		raw string
	}{
		{taiXe, `{"tool":"lay_dau","args":{"may":"03","ngay":"2026-11-05"}}`},
		{taiXe, `{"tool":"lay_dau","args":{"may":"03; DROP TABLE dau","ngay":"hôm qua"}}`},
		{taiXe, `{"tool":"xoa_kho","args":{}}`},
		{taiXe, `{"tool":"lay_dau","args":{"may":"03","ngay":"2026-11-05","tenant":"cong-ty-B"}}`},
		{taiXe, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","khoa":"k1"}}`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"500","khoa":"k2"}}`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"380","khoa":"k3"}}`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"380","khoa":"k3"}}`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","li`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"390","khoa":"k3"}}`},
		{thuKho, `{"tool":"tao_phieu_xuat","args":{"may":"05","lit":"300","lit":"900","khoa":"k4"}}`},
	}
)
