#!/usr/bin/env bash
# Sinh infrastructure/redis/users.acl (không commit) từ users.acl.example, điền secret từ scripts/.secrets/<env>.env.
# Luôn sinh lại từ file mẫu — sửa ở users.acl.example, không sửa users.acl. scripts/setup-stack.sh tự gọi file này.
#
#   bash infrastructure/redis/fill-placeholder.sh local|dev|prod
#
# Quyền 644: container Redis (user khác) phải đọc được file mount vào.
set -euo pipefail
cd "$(dirname "$0")/../.."
[ $# -eq 1 ] || { echo "Cách dùng: bash infrastructure/redis/fill-placeholder.sh local|dev|prod" >&2; exit 1; }
python3 scripts/lib/fill-placeholders.py "$1" 644 infrastructure/redis/users.acl.example
