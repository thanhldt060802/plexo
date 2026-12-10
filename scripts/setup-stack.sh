#!/usr/bin/env bash
# Thiết lập cấu hình một stack Plexo: sinh file cấu hình (không commit) và file tài khoản hạ tầng; không chạy gì cả.
# Chạy lại bao nhiêu lần cũng được: thứ gì đã có thì giữ nguyên, chưa có thì tạo.
#
#   bash scripts/setup-stack.sh dev|prod                  # server: bản clone /srv/plexo/<env>
#   bash scripts/setup-stack.sh local <config.json>...    # máy dev: config.json của từng repo BE
#
# Script không tự đoán giá trị nào — mọi thứ lấy từ file:
# - File mẫu là nguồn sự thật, chỉ tạo file còn thiếu (file đã có không bị sửa; khác cấu trúc file mẫu → cảnh báo):
#     <tầng>/.env.<env>.example → <tầng>/.env   (tầng: infrastructure, service, ui; local chỉ infrastructure)
#     service/<repo>/config/config.json.<env>.example → config.json   (local: <config.json>.example)
# - scripts/placeholders.reqvar: danh sách placeholder "{<tên>}" được điền và cách lấy giá trị (gen / gen:<n> / input).
# - scripts/.secrets/<env>.env (không commit): giá trị đã điền, khóa = tên placeholder. Giá trị trong file cấu hình
#   đang có thắng file lưu. Script không bao giờ tự xóa khóa: khóa không còn trong placeholders.reqvar → dừng, báo lệch.
# - Placeholder "input" (ví dụ token tunnel) không bao giờ được hỏi hay tự sinh: còn trống ở file nào thì mỗi lần chạy
#   đều liệt kê ra và dừng — điền vào file đó rồi chạy lại.
# Đủ secret thì luôn sinh lại (ghi đè) file tài khoản hạ tầng từ file mẫu — infrastructure/redis/users.acl,
# infrastructure/postgres/init-database-with-account.sql — và in các bước chạy tiếp theo; tạo tài khoản trong Postgres / Redis là việc
# của infrastructure/postgres/setup.sh và infrastructure/redis/setup.sh (sau khi bật hạ tầng).
#
# Chi tiết: docs/deployment.md — mục "Server: một bản clone repo plexo cho mỗi môi trường".
set -euo pipefail

ENV=${1:-}
[ $# -gt 0 ] && shift
case "$ENV" in
  dev|prod) ;;
  local) [ $# -gt 0 ] || { echo "local: truyền đường dẫn config.json của từng repo BE" >&2; exit 1; } ;;
  *) echo "Cách dùng: bash scripts/setup-stack.sh dev|prod  |  bash scripts/setup-stack.sh local <config.json>..." >&2; exit 1 ;;
esac

# Đường dẫn config local tính theo thư mục đang đứng, trước khi chuyển về gốc bản clone
CONFIGS=()
for c in "$@"; do CONFIGS+=("$(cd "$(dirname "$c")" && pwd)/$(basename "$c")"); done
cd "$(dirname "$0")/.."

command -v python3 >/dev/null || { echo "Cần cài python3" >&2; exit 1; }

# ── 1. Cấu hình ─────────────────────────────────────────────────────────────
# scripts/lib/setup-config.py in ra stdout các placeholder input còn trống ("missing <tên> <file> <khóa> <có trong file lưu: 1|0>").

STEP1=$(python3 scripts/lib/setup-config.py "$ENV" "${CONFIGS[@]}")

# ── 2. Secret input còn trống → liệt kê và dừng ─────────────────────────────

MISSING=()
while IFS=$'\t' read -r kind name file key instore; do
  [ "$kind" = missing ] || continue
  hint=""; [ "$instore" = 1 ] && hint=" (đã có trong scripts/.secrets/$ENV.env — chép sang)"
  MISSING+=("$name → $file ($key)$hint")
done <<< "$STEP1"
if [ ${#MISSING[@]} -gt 0 ]; then
  echo
  echo "Cần điền secret (input) — điền vào file rồi chạy lại lệnh setup-stack vừa chạy:"
  for m in "${MISSING[@]}"; do echo "  - $m"; done
  exit 1
fi

# ── 3. File tài khoản hạ tầng (luôn sinh lại từ file mẫu) ───────────────────

# users.acl: 644 — container Redis (user khác) đọc file mount vào. .sql: 600 — chứa mật khẩu, setup.sh đưa vào psql qua stdin.
python3 scripts/lib/fill-placeholders.py "$ENV" 644 infrastructure/redis/users.acl.example
python3 scripts/lib/fill-placeholders.py "$ENV" 600 infrastructure/postgres/init-database-with-account.sql.example

STACK_NAME=$(sed -n 's/^STACK_NAME=//p' infrastructure/.env)
echo
echo "Cấu hình stack $STACK_NAME đã đủ. Secret lưu ở scripts/.secrets/$ENV.env."
echo "Tiếp theo (từ gốc repo plexo):"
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
