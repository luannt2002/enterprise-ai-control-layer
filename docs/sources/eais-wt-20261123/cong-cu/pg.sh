#!/bin/bash
# Chạy MỘT binary test có PG, lần lượt từng cái (khoá toàn máy). Dùng: pg.sh <database> <binary test> [đối số…]
# Biên dịch trước bằng go.sh test -c -o <binary> ./gói — không giữ khoá PG trong lúc chờ khe Go.
DB=$1; shift; L=/tmp/claude-1000; mkdir -p $L
export EAIS_PG_ADMIN_DSN="postgres://postgres@127.0.0.1:25432/$DB?sslmode=disable" EAIS_PG_DSN="postgres://eais_app@127.0.0.1:25432/$DB?sslmode=disable"
exec flock $L/agent-pg.lock "$@"
