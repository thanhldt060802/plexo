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

# ── Dùng cho scripts/start-stack.sh, stop-stack.sh, down-stack.sh, clean-logs.sh ──

# Tầng của stack theo thứ tự chạy. Local: service / UI chạy bằng go run / pnpm dev, chỉ có infrastructure.
stack_tiers() {
  if [ "$ENV" = local ]; then echo infrastructure; else echo infrastructure service ui; fi
}

# docker compose trong thư mục của tầng; infrastructure ở dev / prod kèm --profile server (Traefik, cloudflared).
compose() {
  local tier=$1; shift
  local profile=()
  [ "$tier" = infrastructure ] && [ "$ENV" != local ] && profile=(--profile server)
  (cd "$tier" && docker compose "${profile[@]}" "$@")
}

# Mọi tầng của stack đã có .env (do setup-stack.sh sinh) và cùng STACK_NAME với infrastructure/.env.
require_tier_envs() {
  local tier name
  for tier in $(stack_tiers); do
    [ -f "$tier/.env" ] || { echo "Chưa có $tier/.env — chạy bash scripts/setup-stack.sh $ENV trước" >&2; exit 1; }
    name=$(sed -n 's/^STACK_NAME=//p' "$tier/.env")
    [ "$name" = "$STACK_NAME" ] || { echo "$tier/.env có STACK_NAME=$name, khác infrastructure/.env ($STACK_NAME) — chạy lại setup-stack.sh" >&2; exit 1; }
  done
}

step() { printf '\n── %s\n' "$*"; }
