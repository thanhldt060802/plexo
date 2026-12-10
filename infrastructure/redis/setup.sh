#!/usr/bin/env bash
# Nạp ACL user Redis của stack: users.acl (do fill-placeholder.sh sinh) mới hơn lúc Redis khởi động, hoặc có user
# chưa đăng nhập được → restart redis để đọc lại; rồi thử đăng nhập từng user bằng mật khẩu trong scripts/.secrets/<env>.env.
# Chạy lại bao nhiêu lần cũng được: không có gì đổi thì không restart.
#
#   bash infrastructure/redis/setup.sh local|dev|prod      (sau khi bật hạ tầng)
set -euo pipefail
cd "$(dirname "$0")/../.."
. scripts/lib/stack.sh
ENV=${1:-}
require_env "$ENV"
require_docker
load_stack
RD=$STACK_NAME-redis
ACL=infrastructure/redis/users.acl
[ -f "$ACL" ] || { echo "Chưa có $ACL — chạy bash scripts/setup-stack.sh $ENV" >&2; exit 1; }
require_running "$RD"

# User và mật khẩu theo users.acl.example (dòng "user <tên> on >{<placeholder>} …")
declare -A PW
while read -r u name; do
  PW[$u]=$(secret "$name") || exit 1
done < <(sed -nE 's/^user ([^ ]+) on >\{([^}]+)\}.*/\1 \2/p' infrastructure/redis/users.acl.example)

# Chờ Redis trả lời (user default đã tắt nên câu trả lời là NOAUTH)
wait_redis() {
  for _ in $(seq 30); do
    docker exec "$RD" redis-cli ping 2>&1 | grep -q -E "NOAUTH|PONG" && return 0
    sleep 1
  done
  echo "Redis của $STACK_NAME không trả lời" >&2; exit 1
}
# Chỉ xác thực mật khẩu (AUTH luôn được phép), không phụ thuộc quyền lệnh của user
can_login() { [ "$(docker exec "$RD" redis-cli --no-auth-warning AUTH "$1" "${PW[$1]}" 2>/dev/null)" = OK ]; }
all_login() {
  local u
  for u in "${!PW[@]}"; do can_login "$u" || return 1; done
}

wait_redis
started=$(date -d "$(docker inspect -f '{{.State.StartedAt}}' "$RD")" +%s)
if [ "$(stat -c %Y "$ACL")" -gt "$started" ] || ! all_login; then
  (cd infrastructure && docker compose restart redis >/dev/null 2>&1) || { echo "Không restart được redis của $STACK_NAME" >&2; exit 1; }
  echo "~ Restart redis để nạp $ACL"
  wait_redis
fi

FAIL=""
for u in "${!PW[@]}"; do
  can_login "$u" || { echo "! Redis: không đăng nhập được $u bằng mật khẩu trong scripts/.secrets/$ENV.env" >&2; FAIL=1; }
done
[ -z "$FAIL" ] || exit 1
echo "Redis của $STACK_NAME sẵn sàng: ${#PW[@]} ACL user, đăng nhập được bằng mật khẩu trong scripts/.secrets/$ENV.env."
