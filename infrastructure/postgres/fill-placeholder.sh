#!/usr/bin/env bash
# Sinh infrastructure/postgres/init-database-with-account.sql (không commit) từ file .sql.example, điền secret từ
# scripts/.secrets/<env>.env. Luôn sinh lại từ file mẫu — sửa ở *.sql.example, không sửa *.sql.
# scripts/setup-stack.sh tự gọi file này.
#
#   bash infrastructure/postgres/fill-placeholder.sh local|dev|prod
#
# Quyền 600: chứa mật khẩu; setup.sh đưa nội dung vào psql qua stdin nên container không cần đọc file.
set -euo pipefail
cd "$(dirname "$0")/../.."
[ $# -eq 1 ] || { echo "Cách dùng: bash infrastructure/postgres/fill-placeholder.sh local|dev|prod" >&2; exit 1; }
python3 scripts/lib/fill-placeholders.py "$1" 600 infrastructure/postgres/init-database-with-account.sql.example
