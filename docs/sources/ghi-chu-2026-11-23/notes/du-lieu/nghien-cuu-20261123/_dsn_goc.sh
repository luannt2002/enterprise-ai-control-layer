# Nạp chuỗi kết nối DB gốc (dòng 3 của ~/application/z-luannt-audit-ai.md) thành biến môi trường libpq (PGHOST, PGPORT, PGUSER,
# PGPASSWORD, PGDATABASE), để mật khẩu KHÔNG nằm trong argv của lệnh nào: argv đọc được bằng `ps` bởi mọi tài khoản trên máy, còn
# biến môi trường của tiến trình chỉ chính chủ và root đọc được. Sửa theo lượt soát 3 (L-10). Không in giá trị nào.
# Dùng: source _dsn_goc.sh; nap_dsn_goc <tên DB>; docker run … -e PGUSER -e PGPASSWORD -e PGHOST -e PGPORT -e PGDATABASE … psql / pg_dump (không đối số kết nối)
nap_dsn_goc() {
  local db=${1:?tên DB} dsn re pw
  dsn=$(sed -n '3p' "$HOME/application/z-luannt-audit-ai.md" | grep -o 'postgresql://[^ ]*' | head -1)
  re='^postgres(ql)?://([^:@/]+)(:([^@]*))?@([^:/?]+)(:([0-9]+))?/([^?]*)(\?.*)?$'
  [[ $dsn =~ $re ]] || { echo "không tách được chuỗi kết nối ở dòng 3" >&2; return 2; }
  [ -z "${BASH_REMATCH[9]}" ] || { echo "chuỗi kết nối có tham số thêm (?…): chưa hỗ trợ, dừng thay vì bỏ qua im lặng" >&2; return 2; }
  pw=${BASH_REMATCH[4]}
  pw=$(printf '%b' "${pw//%/\\x}")   # giải mã %XX của URL (nếu có)
  export PGUSER=${BASH_REMATCH[2]} PGPASSWORD=$pw PGHOST=${BASH_REMATCH[5]} PGPORT=${BASH_REMATCH[7]:-5432} PGDATABASE=$db
}
