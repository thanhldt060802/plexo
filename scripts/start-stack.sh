#!/usr/bin/env bash
# Chạy một stack Plexo bằng một lệnh (sau scripts/setup-stack.sh): infrastructure → tạo tài khoản Postgres / Redis
# → service → ui. Chạy lại bao nhiêu lần cũng được (container đang chạy giữ nguyên, cấu hình đổi thì được tạo lại).
#
#   bash scripts/start-stack.sh dev|prod [--pull]   # --pull: kéo image mới của service / ui theo *_IMAGE_TAG trước khi chạy
#   bash scripts/start-stack.sh local               # chỉ Postgres + Redis; BE / FE chạy tay (go run / pnpm dev)
#
# Mặc định không pull: chạy đúng image đã có (image chưa có thì compose tự kéo) — tránh tự nâng phiên bản ở prod
# ngoài quy trình phát hành. Image hạ tầng (postgres, redis, traefik, cloudflared) không bao giờ tự pull.
# Chi tiết: docs/deployment.md — mục "Vận hành".
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/lib/stack.sh

USAGE="Cách dùng: bash scripts/start-stack.sh local|dev|prod [--pull]"
ENV=${1:-}; PULL=""
case "${2:-}" in
  "") ;;
  --pull) [ "$ENV" != local ] || { echo "local không có image service / ui để pull" >&2; exit 1; }; PULL=1 ;;
  *) echo "$USAGE" >&2; exit 1 ;;
esac
[ $# -le 2 ] || { echo "$USAGE" >&2; exit 1; }
require_env "$ENV"
require_docker
load_stack
require_tier_envs

step "infrastructure ($STACK_NAME)"
compose infrastructure up -d

step "Tài khoản Postgres / Redis"
bash infrastructure/postgres/setup.sh "$ENV"
bash infrastructure/redis/setup.sh "$ENV"

for tier in service ui; do
  [ "$ENV" != local ] || break
  step "$tier"
  [ -z "$PULL" ] || compose "$tier" pull
  compose "$tier" up -d
done

echo
if [ "$ENV" = local ]; then
  echo "Hạ tầng local đã chạy. Tiếp theo: chạy từng BE bằng go run ./cmd/server (plexo-admin-service trước), rồi từng FE bằng pnpm dev — docs/development.md."
else
  echo "Stack $STACK_NAME đã chạy:"
  docker compose ls --filter "name=$STACK_NAME-"
fi
