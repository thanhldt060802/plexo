#!/usr/bin/env bash
# Dọn file log BE cũ của một stack: xóa *.log trong /app/tmp (mount service/<repo>/tmp) không ghi thêm quá N ngày.
# Logger của BE chỉ xoay vòng (console-<ngày>[.<n>].log), không tự xóa — dọn là việc của hạ tầng: chạy tay
# hoặc đặt cron hằng tuần (docs/deployment.md — mục "Cron", crontab của root). Xóa từ trong container vì file thuộc root.
#
#   bash scripts/clean-logs.sh dev|prod [--days N]     # mặc định giữ 14 ngày; chỉ service đang chạy
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/lib/stack.sh

USAGE="Cách dùng: bash scripts/clean-logs.sh dev|prod [--days N]"
ENV=${1:-}; DAYS=14
case "$ENV" in
  dev|prod) ;;
  local) echo "local không ghi file log (log.file rỗng) — không có gì để dọn" >&2; exit 1 ;;
  *) echo "$USAGE" >&2; exit 1 ;;
esac
if [ $# -eq 3 ] && [ "$2" = --days ]; then DAYS=$3
elif [ $# -ne 1 ]; then echo "$USAGE" >&2; exit 1
fi
[[ "$DAYS" =~ ^[1-9][0-9]*$ ]] || { echo "--days phải là số nguyên dương" >&2; exit 1; }
require_docker
load_stack
require_tier_envs

echo "Xóa file log BE của $STACK_NAME không ghi thêm quá $DAYS ngày:"
total=0
for svc in $(compose service ps --services --status running); do
  deleted=$(compose service exec -T "$svc" find /app/tmp -type f -name '*.log' -mmin +$((DAYS * 1440)) -print -delete)
  n=$(printf '%s' "$deleted" | grep -c . || true)
  total=$((total + n))
  echo "  $svc: $n file${deleted:+ — $(printf '%s' "$deleted" | xargs -n1 basename | paste -sd' ')}"
done
echo "Tổng: $total file."
