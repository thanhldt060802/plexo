#!/usr/bin/env bash
# Gỡ một stack Plexo: ui → service → infrastructure (docker compose down — xóa container và network của stack).
# KHÔNG xóa dữ liệu: Postgres / Redis (infrastructure/*/data), file log BE (service/*/tmp), file lưu secret
# (scripts/.secrets) đều là thư mục trên máy, chạy lại bằng start-stack.sh là có lại như cũ.
# Muốn xóa dữ liệu: docs/deployment.md — mục "Thiết lập stack" (tạo lại từ đầu).
#
#   bash scripts/down-stack.sh local|dev       # local: chỉ Postgres + Redis
#   bash scripts/down-stack.sh prod --yes      # prod phải kèm --yes
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/lib/stack.sh

USAGE="Cách dùng: bash scripts/down-stack.sh local|dev|prod [--yes]"
ENV=${1:-}; YES=""
case "${2:-}" in
  "") ;;
  --yes) YES=1 ;;
  *) echo "$USAGE" >&2; exit 1 ;;
esac
[ $# -le 2 ] || { echo "$USAGE" >&2; exit 1; }
require_env "$ENV"
if [ "$ENV" = prod ] && [ -z "$YES" ]; then
  echo "Gỡ stack prod làm người dùng không truy cập được tới khi chạy lại (dữ liệu giữ nguyên)." >&2
  echo "Chắc chắn thì chạy lại kèm --yes: bash scripts/down-stack.sh prod --yes" >&2
  exit 1
fi
require_docker
load_stack
require_tier_envs

for tier in $(stack_tiers | tr ' ' '\n' | tac); do
  step "$tier ($STACK_NAME)"
  compose "$tier" down
done
echo
echo "Đã gỡ container / network của stack $STACK_NAME; dữ liệu giữ nguyên. Chạy lại: bash scripts/start-stack.sh $ENV"
