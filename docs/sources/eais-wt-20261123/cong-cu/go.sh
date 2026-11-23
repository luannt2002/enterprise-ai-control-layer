#!/bin/bash
# Chặn build Go: 2 khe flock toàn máy + chờ MemAvailable >= 3000MB; GOMAXPROCS=2 GOMEMLIMIT=2GiB -p=2. Hết 30 phút chờ: rc=75 (BLOCKED).
L=/tmp/claude-1000; mkdir -p $L; end=$((SECONDS+1800))
while :; do
  for s in 1 2; do
    exec 9>$L/agent-go.slot$s
    if flock -n 9; then
      while [ "$(awk '/MemAvailable/{print int($2/1024)}' /proc/meminfo)" -lt 3000 ]; do
        [ $SECONDS -gt $end ] && { echo "go.sh: hết giờ chờ RAM" >&2; exit 75; }; sleep 5
      done
      export GOMAXPROCS=2 GOMEMLIMIT=2GiB GOFLAGS="${GOFLAGS:+$GOFLAGS }-p=2"
      go "$@"; exit $?
    fi
    exec 9>&-
  done
  [ $SECONDS -gt $end ] && { echo "go.sh: hết giờ chờ khe" >&2; exit 75; }; sleep 3
done
