#!/usr/bin/env bash
# Thiết lập cấu hình một stack Plexo: sinh file cấu hình (không commit) và file tài khoản hạ tầng; không chạy gì cả.
# Lần nào chạy cũng như lần đầu — chỉ khác là đã có file lưu secret:
#
#   bash scripts/setup-stack.sh dev|prod     # server: bản clone /srv/plexo/<env>
#   bash scripts/setup-stack.sh local        # máy dev: mọi repo trong src/ (BE: config/config.json, FE: .env)
#
# 1. File lưu scripts/.secrets/<env>.env (không commit) — nguồn duy nhất của giá trị secret, khóa = tên placeholder
#    (khai báo trong scripts/placeholders.reqvar, loại gen / gen:<n> / input) mà các file mẫu đang dùng: khóa đã có
#    giữ giá trị, khóa mới thì sinh (gen) hoặc tạo rỗng chờ người dùng nhập (input), khóa không còn dùng thì bỏ.
#    In ra các khóa thêm / bỏ kèm giá trị.
# 2. Xóa rồi tạo lại mọi file cấu hình từ file mẫu + file lưu (sửa tay trong file sinh ra bị mất):
#      <tầng>/.env.<env>.example → <tầng>/.env   (tầng: infrastructure, service, ui; local chỉ infrastructure)
#      service/<repo>/config/config.json.<env>.example → config.json
#      local: src/<repo>/config/config.json.example → config.json (BE), src/<repo>/.env.example → .env (FE)
# 3. Xóa rồi tạo lại file tài khoản hạ tầng: infrastructure/redis/users.acl, infrastructure/postgres/init-database-with-account.sql.
# 4. Secret input còn rỗng → cảnh báo nhập vào file lưu rồi chạy lại; in các bước tiếp theo (chỉ chạy khi hết cảnh báo).
# Tạo tài khoản trong Postgres / Redis là việc của infrastructure/postgres/setup.sh, infrastructure/redis/setup.sh.
#
# Chi tiết: docs/deployment.md — mục "Server: một bản clone repo plexo cho mỗi môi trường".
set -euo pipefail

ENV=${1:-}
case "$ENV" in
  dev|prod|local) [ $# -eq 1 ] || { echo "Cách dùng: bash scripts/setup-stack.sh dev|prod|local" >&2; exit 1; } ;;
  *) echo "Cách dùng: bash scripts/setup-stack.sh dev|prod|local" >&2; exit 1 ;;
esac
cd "$(dirname "$0")/.."
command -v python3 >/dev/null || { echo "Cần cài python3" >&2; exit 1; }

# local: mọi repo clone trong src/ — BE có config/config.json.example, FE có .env.example
CONFIGS=()
if [ "$ENV" = local ]; then
  for ex in src/*/config/config.json.example src/*/.env.example; do
    [ -f "$ex" ] && CONFIGS+=("$PWD/${ex%.example}")
  done
  [ ${#CONFIGS[@]} -gt 0 ] || { echo "Không tìm thấy src/*/config/config.json.example hay src/*/.env.example — clone các repo vào src/" >&2; exit 1; }
  echo "Repo trong src/: $(printf '%s\n' "${CONFIGS[@]}" | sed -E 's#.*/src/([^/]+)/.*#\1#' | sort -u | paste -sd' ')"
fi

# ── 1–2. File lưu secret + file cấu hình (exit 10: còn secret input rỗng, file vẫn đã sinh đủ) ──
PENDING=""
python3 scripts/lib/setup-config.py "$ENV" "${CONFIGS[@]}" || { rc=$?; [ $rc -eq 10 ] || exit $rc; PENDING=1; }

# ── 3. File tài khoản hạ tầng ──
# users.acl: 644 — container Redis (user khác) đọc file mount vào. .sql: 600 — chứa mật khẩu, setup.sh đưa vào psql qua stdin.
python3 scripts/lib/fill-placeholders.py "$ENV" 644 infrastructure/redis/users.acl.example
python3 scripts/lib/fill-placeholders.py "$ENV" 600 infrastructure/postgres/init-database-with-account.sql.example

# ── 4. Bước tiếp theo ──
echo
if [ -n "$PENDING" ]; then
  echo "Tiếp theo — CHỈ chạy sau khi đã nhập đủ secret ở cảnh báo trên và chạy lại setup-stack (từ gốc repo plexo):"
else
  echo "Tiếp theo (từ gốc repo plexo; file cấu hình đổi thì chạy lại lệnh của tầng đó để container nhận cấu hình mới):"
fi
if [ "$ENV" = local ]; then
  echo "  1. (cd infrastructure && docker compose up -d)"
  echo "  2. bash infrastructure/postgres/setup.sh local && bash infrastructure/redis/setup.sh local"
  echo "  3. Chạy từng service: go run ./cmd/server (BE, plexo-admin-service trước), pnpm dev (FE)"
else
  echo "  1. (cd infrastructure && docker compose --profile server up -d)"
  echo "  2. bash infrastructure/postgres/setup.sh $ENV && bash infrastructure/redis/setup.sh $ENV"
  echo "  3. (cd service && docker compose pull && docker compose up -d)"
  echo "  4. (cd ui && docker compose pull && docker compose up -d)"
fi
