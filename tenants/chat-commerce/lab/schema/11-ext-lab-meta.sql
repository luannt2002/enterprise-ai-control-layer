-- Siêu dữ liệu của DB lab: ai dựng, từ nguồn nào, đối soát ra sao. Không chứa dữ liệu khách.
CREATE TABLE lab_meta (
  lab_key boolean PRIMARY KEY DEFAULT true CHECK(lab_key),
  schema_fork_from text NOT NULL,
  built_at timestamptz NOT NULL DEFAULT now(),
  etl_version text NOT NULL,
  source_fingerprint text NOT NULL,
  note text
);
COMMENT ON TABLE lab_meta IS 'Đúng một dòng: nguồn gốc của DB lab (schema fork từ đâu, ETL bản nào, vân tay nguồn lúc dựng).';
COMMENT ON COLUMN lab_meta.lab_key IS 'Khoá hằng true: bảng chỉ có một dòng.';
COMMENT ON COLUMN lab_meta.schema_fork_from IS 'Repo và commit mà các tệp 01–05 được chép nguyên từng byte.';
COMMENT ON COLUMN lab_meta.built_at IS 'Lúc dựng DB lab.';
COMMENT ON COLUMN lab_meta.etl_version IS 'Phiên bản bộ chuyển dữ liệu (tên + ngày).';
COMMENT ON COLUMN lab_meta.source_fingerprint IS 'Vân tay nguồn lúc dựng (băm của bảng số dòng nguồn); khác đi nghĩa là nguồn đã đổi.';
COMMENT ON COLUMN lab_meta.note IS 'Ghi chú tự do.';

CREATE TABLE lab_import_report (
  source_table text NOT NULL,
  outcome text NOT NULL CHECK(outcome IN ('IMPORTED','MERGED','DUPLICATE_DROPPED','QUARANTINED')),
  reason text NOT NULL DEFAULT '',
  row_count bigint NOT NULL CHECK(row_count >= 0),
  PRIMARY KEY(source_table, outcome, reason)
);
COMMENT ON TABLE lab_import_report IS 'Đối soát lúc dựng: mỗi dòng nguồn trong phạm vi rơi vào đúng một kết cục; tổng theo bảng nguồn = số dòng nguồn.';
COMMENT ON COLUMN lab_import_report.source_table IS 'Tên bảng nguồn (hệ cũ).';
COMMENT ON COLUMN lab_import_report.outcome IS 'IMPORTED: thành dòng đích; MERGED: gộp vào dòng đích khác (cùng khoá tự nhiên); DUPLICATE_DROPPED: bản trùng y hệt; QUARANTINED: không đưa vào, có lý do.';
COMMENT ON COLUMN lab_import_report.reason IS 'Mã lý do (rỗng khi IMPORTED).';
COMMENT ON COLUMN lab_import_report.row_count IS 'Số dòng nguồn có kết cục này.';
