#!/usr/bin/env bash
# Tạo user / database Postgres của stack: chạy init-database-with-account.sql (do fill-placeholder.sh sinh)
# trong container Postgres đang chạy, rồi thử đăng nhập bằng đúng mật khẩu trong scripts/.secrets/<env>.env.
# Chạy lại bao nhiêu lần cũng được: SQL chỉ tạo thứ chưa có — không xóa, không đổi mật khẩu.
#
#   bash infrastructure/postgres/setup.sh local|dev|prod      (sau khi bật hạ tầng)
set -euo pipefail
cd "$(dirname "$0")/../.."
. scripts/lib/stack.sh
ENV=${1:-}
require_env "$ENV"
require_docker
load_stack
PG=$STACK_NAME-postgres
SQL=infrastructure/postgres/init-database-with-account.sql
[ -f "$SQL" ] || { echo "Chưa có $SQL — chạy bash scripts/setup-stack.sh $ENV" >&2; exit 1; }
require_running "$PG"

# Chờ Postgres nhận kết nối TCP (lúc khởi tạo lần đầu server tạm chỉ nghe socket)
for _ in $(seq 60); do
  docker exec "$PG" pg_isready -q -h 127.0.0.1 -U "$POSTGRES_USER" 2>/dev/null && break
  sleep 1
done
docker exec "$PG" pg_isready -q -h 127.0.0.1 -U "$POSTGRES_USER" || { echo "Postgres của $STACK_NAME chưa sẵn sàng" >&2; exit 1; }

docker exec -i "$PG" psql -U "$POSTGRES_USER" -d postgres -qAt -v ON_ERROR_STOP=1 < "$SQL" \
  || { echo "Lỗi khi chạy $SQL" >&2; exit 1; }

# Kiểm tra đăng nhập bằng đúng mật khẩu trong file secret. Đi qua IP mạng của container như service thật:
# image Postgres tin (trust) kết nối 127.0.0.1 nên thử qua localhost không kiểm tra mật khẩu.
FAIL=""
PG_IP=$(docker exec "$PG" sh -c 'hostname -i' | awk '{print $1}')
login() { docker exec -e PGPASSWORD="$3" "$PG" psql -h "$PG_IP" -U "$1" -d "$2" -qAtc 'SELECT 1' >/dev/null 2>&1; }
login "$POSTGRES_USER" postgres "$POSTGRES_PASSWORD" \
  || { echo "! Postgres: không đăng nhập được superuser $POSTGRES_USER bằng POSTGRES_PASSWORD trong infrastructure/.env" >&2; FAIL=1; }
declare -A PW
while read -r u name; do
  PW[$u]=$(secret "$name") || exit 1 # setup-stack.sh luôn sinh đủ secret trước khi sinh file .sql
done < <(sed -nE "s/^CREATE ROLE ([A-Za-z0-9_]+) LOGIN PASSWORD '\{([^}]+)\}';.*/\1 \2/p" "$SQL.example")
while read -r db u; do
  [ -n "${PW[$u]:-}" ] || { echo "! Postgres: database $db có owner $u nhưng không có dòng CREATE ROLE $u trong $SQL.example" >&2; FAIL=1; continue; }
  login "$u" "$db" "${PW[$u]}" || { echo "! Postgres: không đăng nhập được $u / $db bằng mật khẩu trong scripts/.secrets/$ENV.env" >&2; FAIL=1; }
done < <(sed -nE 's/^CREATE DATABASE ([A-Za-z0-9_]+) OWNER ([A-Za-z0-9_]+);.*/\1 \2/p' "$SQL.example")
[ -z "$FAIL" ] || { echo "Sửa cho khớp: user đã có mà mật khẩu khác file secret (xem scripts/.secrets/$ENV.env hoặc bản sao lưu, hoặc đổi mật khẩu user), hoặc khai báo user / database trong $SQL.example cho đủ" >&2; exit 1; }

echo "Postgres của $STACK_NAME sẵn sàng: ${#PW[@]} user, đăng nhập được bằng mật khẩu trong scripts/.secrets/$ENV.env."
