"""Sinh file từ file mẫu (*.example): điền placeholder "{<tên>}" bằng giá trị trong scripts/.secrets/<env>.env.

scripts/setup-stack.sh gọi cho file mẫu tài khoản hạ tầng (users.acl.example, init-database-with-account.sql.example) — chạy từ gốc repo plexo:

    python3 scripts/lib/fill-placeholders.py <env> <quyền octal> <file mẫu>...

- File đích = file mẫu bỏ đuôi ".example"; luôn sinh lại từ file mẫu (sửa ở file mẫu, không sửa file đích).
- Placeholder dạng "{shared|private.<tầng>.…}" ở bất kỳ đâu trong file; tên không có giá trị trong file secret → dừng,
  không ghi file nào (chạy scripts/setup-stack.sh <env> trước để sinh secret).
- In "+ <file>" khi tạo mới, "~ <file>" khi nội dung đổi; không đổi thì im lặng.
"""
import os
import re
import sys
from pathlib import Path

PLACEHOLDER = re.compile(r"\{((?:shared|private)\.(?:infrastructure|service|ui)(?:\.[A-Za-z0-9_-]+)+)\}")

env, mode, examples = sys.argv[1], int(sys.argv[2], 8), [Path(p) for p in sys.argv[3:]]
if env not in ("local", "dev", "prod"):
    sys.exit(f"Môi trường '{env}' không hợp lệ (local, dev, prod)")
store_path = Path(f"scripts/.secrets/{env}.env")
if not store_path.exists():
    sys.exit(f"Chưa có {store_path} — chạy bash scripts/setup-stack.sh {env} trước")

store = {}
for line in store_path.read_text().splitlines():
    if "=" in line and not line.lstrip().startswith("#"):
        k, v = line.split("=", 1)
        store[k.strip()] = v

outputs, missing = [], []
for ex in examples:
    if not ex.exists():
        sys.exit(f"Không có file mẫu {ex}")
    text = ex.read_text()
    missing += [f"{ex}: {n}" for n in sorted(set(PLACEHOLDER.findall(text))) if not store.get(n)]
    outputs.append((ex.with_suffix(""), PLACEHOLDER.sub(lambda m: store.get(m.group(1), m.group(0)), text)))
if missing:
    print(f"✗ Placeholder chưa có giá trị trong {store_path}:", file=sys.stderr)
    for m in missing:
        print(f"    - {m}", file=sys.stderr)
    sys.exit(f"  → Khai báo trong scripts/placeholders.reqvar rồi chạy bash scripts/setup-stack.sh {env}")

for out, text in outputs:
    if out.is_dir():
        out.rmdir()  # thư mục rỗng do docker tạo khi mount file chưa có
    old = out.read_text() if out.exists() else None
    if old != text:
        fd = os.open(out, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, mode)
        with os.fdopen(fd, "w") as f:
            f.write(text)
        print(f"{'+' if old is None else '~'} {out}")
    os.chmod(out, mode)
