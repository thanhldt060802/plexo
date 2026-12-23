#!/usr/bin/env bash
# Tắt một stack Plexo: ui → service → infrastructure (docker compose stop — giữ container, chạy lại bằng start-stack.sh).
#
#   bash scripts/stop-stack.sh local|dev|prod      # local: chỉ Postgres + Redis (BE / FE chạy tay thì tự tắt)
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/lib/stack.sh

ENV=${1:-}
[ $# -eq 1 ] || { echo "Cách dùng: bash scripts/stop-stack.sh local|dev|prod" >&2; exit 1; }
require_env "$ENV"
require_docker
load_stack
require_tier_envs

for tier in $(stack_tiers | tr ' ' '\n' | tac); do
  step "$tier ($STACK_NAME)"
  compose "$tier" stop
done
echo
echo "Đã tắt stack $STACK_NAME (container giữ nguyên). Chạy lại: bash scripts/start-stack.sh $ENV"
