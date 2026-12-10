# Hàm dùng chung cho infrastructure/*/setup.sh — source sau khi đã cd về gốc repo plexo.

require_env() {
  case "${1:-}" in
    local|dev|prod) ;;
    *) echo "Cách dùng: bash $0 local|dev|prod" >&2; exit 1 ;;
  esac
}

require_docker() {
  command -v docker >/dev/null || { echo "Cần cài docker" >&2; exit 1; }
  docker compose version >/dev/null 2>&1 || { echo "Cần cài plugin docker compose (v2)" >&2; exit 1; }
  local err
  if ! err=$(docker info 2>&1 >/dev/null); then
    echo "Không dùng được Docker: daemon chưa chạy hoặc user chưa thuộc group docker" >&2
    echo "$err" | grep -m1 -i -E "error|denied|cannot" >&2 || true
    exit 1
  fi
}

# Nạp infrastructure/.env (STACK_NAME, POSTGRES_USER, POSTGRES_PASSWORD…)
load_stack() {
  [ -f infrastructure/.env ] || { echo "Chưa có infrastructure/.env — chạy bash scripts/setup-stack.sh $ENV trước" >&2; exit 1; }
  set -a; . infrastructure/.env; set +a
  # Một bản clone = một môi trường: chặn chạy nhầm env (STACK_NAME=<app>-<env>)
  [ "${STACK_NAME##*-}" = "$ENV" ] \
    || { echo "infrastructure/.env là của stack $STACK_NAME, không phải môi trường $ENV — chạy đúng môi trường của bản clone này" >&2; exit 1; }
}

require_running() {
  [ "$(docker inspect -f '{{.State.Running}}' "$1" 2>/dev/null)" = true ] \
    || { echo "Container $1 chưa chạy — bật hạ tầng trước (cd infrastructure && docker compose $([ "$ENV" = local ] || echo '--profile server ')up -d)" >&2; exit 1; }
}

# Giá trị của placeholder trong scripts/.secrets/<env>.env
secret() {
  local v
  v=$(grep -m1 "^$1=" "scripts/.secrets/$ENV.env" 2>/dev/null | cut -d= -f2-) || true
  [ -n "$v" ] || { echo "Không có $1 trong scripts/.secrets/$ENV.env" >&2; return 1; }
  printf '%s' "$v"
}
