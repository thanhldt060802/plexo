#!/usr/bin/env bash
# Thiết lập cấu hình một stack Plexo: sinh file cấu hình (không commit) và file tài khoản hạ tầng; không chạy gì cả.
# Chạy lại bao nhiêu lần cũng được: mỗi lần đều sinh lại mọi file từ file mẫu với secret đã lưu (như lần đầu, đủ secret).
#
#   bash scripts/setup-stack.sh dev|prod                  # server: bản clone /srv/plexo/<env>
#   bash scripts/setup-stack.sh local                     # máy dev: mọi repo trong src/ (BE: config/config.json, FE: .env)
#   bash scripts/setup-stack.sh local <config.json|.env>... # máy dev: chỉ các file được truyền (repo ở chỗ khác)
#
# Script không tự đoán giá trị nào — mọi thứ lấy từ file:
# - File mẫu là nguồn sự thật: mọi file cấu hình luôn được sinh lại (chỉ ghi khi đổi, báo khóa thêm / bớt / đổi giá trị;
#   giá trị sửa tay ngoài secret bị ghi đè — cần giữ thì tự sao lưu .bk rồi chỉnh lại sau mỗi lần chạy):
#     <tầng>/.env.<env>.example → <tầng>/.env   (tầng: infrastructure, service, ui; local chỉ infrastructure)
#     service/<repo>/config/config.json.<env>.example → config.json   (local: <config.json>.example, <.env>.example của FE)
# - scripts/placeholders.reqvar: danh sách placeholder "{<tên>}" được điền và cách lấy giá trị (gen / gen:<n> / input).
# - scripts/.secrets/<env>.env (không commit): giá trị đã điền, khóa = tên placeholder. Secret trong file cấu hình
#   đang có (ví dụ token vừa điền) được đọc trước khi sinh lại và thắng file lưu. Script không bao giờ tự xóa khóa: khóa không còn trong placeholders.reqvar → dừng, báo lệch.
# - Placeholder "input" (ví dụ token tunnel) không bao giờ được hỏi hay tự sinh: chưa có giá trị (cả file lẫn file lưu)
#   thì mỗi lần chạy đều liệt kê ra và dừng — điền vào file sinh ra rồi chạy lại.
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
  local) ;;
  *) echo "Cách dùng: bash scripts/setup-stack.sh dev|prod  |  bash scripts/setup-stack.sh local [<config.json|.env>...]" >&2; exit 1 ;;
esac

# Đường dẫn config local tính theo thư mục đang đứng, trước khi chuyển về gốc bản clone
CONFIGS=()
for c in "$@"; do CONFIGS+=("$(cd "$(dirname "$c")" && pwd)/$(basename "$c")"); done
cd "$(dirname "$0")/.."

# local không truyền file → mọi repo clone trong src/: BE có config/config.json.example, FE có .env.example
if [ "$ENV" = local ] && [ ${#CONFIGS[@]} -eq 0 ]; then
  for ex in src/*/config/config.json.example src/*/.env.example; do
    [ -f "$ex" ] && CONFIGS+=("$PWD/${ex%.example}")
  done
  [ ${#CONFIGS[@]} -gt 0 ] || { echo "Không tìm thấy src/*/config/config.json.example hay src/*/.env.example — clone repo vào src/ hoặc truyền đường dẫn file" >&2; exit 1; }
  echo "Repo trong src/: $(printf '%s\n' "${CONFIGS[@]}" | sed -E 's#.*/src/([^/]+)/.*#\1#' | sort -u | paste -sd' ')"
fi

command -v python3 >/dev/null || { echo "Cần cài python3" >&2; exit 1; }

# ── 1. Cấu hình ─────────────────────────────────────────────────────────────
# scripts/lib/setup-config.py sinh lại mọi file cấu hình, in ra stdout các placeholder input chưa có giá trị ("missing <tên> <file> <khóa>").

STEP1=$(python3 scripts/lib/setup-config.py "$ENV" "${CONFIGS[@]}")

# ── 2. Secret input còn trống → liệt kê và dừng ─────────────────────────────

MISSING=()
while IFS=$'\t' read -r kind name file key; do
  [ "$kind" = missing ] || continue
  MISSING+=("$name → $file ($key)")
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
