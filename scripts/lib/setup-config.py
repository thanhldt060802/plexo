"""Phần chính của scripts/setup-stack.sh — chỉ setup-stack.sh gọi file này (đã cd về gốc repo plexo):

    python3 scripts/lib/setup-config.py <env> [<config.json | .env tuyệt đối>...]   # local: file cấu hình của repo trong src/

1. Đọc scripts/placeholders.reqvar → các secret của <env> (cột môi trường bỏ trống = mọi môi trường).
2. Cập nhật file lưu scripts/.secrets/<env>.env theo danh sách đó: khóa đã có giữ giá trị; khóa mới thì sinh (gen) hoặc
   tạo rỗng chờ nhập (input); khóa không còn khai báo thì bỏ. In khóa thêm / bỏ kèm giá trị.
3. Xóa rồi tạo lại mọi file từ file mẫu *.example: chuỗi "{<tên>}" có trong file lưu được thay bằng giá trị, chuỗi "{…}"
   khác giữ nguyên. Không đọc file cũ.
Lỗi (reqvar sai định dạng, thiếu file mẫu) → "✗ …", exit 1, không ghi gì. Còn input rỗng → cảnh báo, exit 10.
"""
import json, os, re, secrets, sys
from pathlib import Path

env, local_files = sys.argv[1], [Path(p) for p in sys.argv[2:]]
REQVAR = Path("scripts/placeholders.reqvar")
STORE = Path(f"scripts/.secrets/{env}.env")
NAME = re.compile(r"(shared|private)\.(infrastructure|service|ui)(\.[A-Za-z0-9_-]+)+")
KIND = re.compile(r"gen|gen:[1-9][0-9]*|input")
ENVS = {"local", "dev", "prod"}
PLACEHOLDER = re.compile(r"\{((?:shared|private)\.[^{}\s\"']+)\}")

errors = []
def stop_on_errors():
    if errors:
        for e in errors: print(f"✗ {e}")
        sys.exit(1)

def recreate(path, text, mode=0o600):
    # Xóa file cũ rồi tạo mới hoàn toàn
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.is_dir(): path.rmdir()  # thư mục rỗng do docker tạo khi mount file chưa có
    path.unlink(missing_ok=True)
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, mode)
    with os.fdopen(fd, "w") as f: f.write(text)
    os.chmod(path, mode)  # umask có thể bớt quyền lúc tạo

def read_env(path):
    out = {}
    for line in path.read_text().splitlines():
        if "=" in line and not line.lstrip().startswith("#"):
            k, v = line.split("=", 1); out[k.strip()] = v
    return out

# ── 1. placeholders.reqvar → secret của môi trường này ──
kinds = {}
for i, line in enumerate(REQVAR.read_text().splitlines(), 1):
    line = line.split("#", 1)[0].strip()
    if not line: continue
    where, parts = f"{REQVAR}:{i}", line.split()
    if len(parts) not in (2, 3): errors.append(f"{where}: cần '<tên> <loại> [<môi trường>]'"); continue
    name, kind, envs = parts[0], parts[1], set(parts[2].split(",")) if len(parts) == 3 else ENVS
    if not NAME.fullmatch(name): errors.append(f"{where}: tên '{name}' sai định dạng <shared|private>.<infrastructure|service|ui>.<…>")
    if not KIND.fullmatch(kind): errors.append(f"{where}: loại '{kind}' không hợp lệ (gen, gen:<n>, input)")
    if envs - ENVS: errors.append(f"{where}: môi trường '{parts[2]}' không hợp lệ (local, dev, prod, phân cách dấu phẩy)")
    if name in kinds: errors.append(f"{where}: '{name}' khai báo hai lần")
    if env in envs: kinds[name] = kind

# ── file mẫu → file đích (quyền) ──
files = [(Path(f"{t}/.env.{env}.example"), Path(f"{t}/.env"), 0o600)
         for t in (["infrastructure"] if env == "local" else ["infrastructure", "service", "ui"])]
if env == "local":
    files += [(Path(f"{p}.example"), p, 0o600) for p in local_files]
else:
    files += [(ex, ex.parent / "config.json", 0o600) for ex in sorted(Path("service").glob(f"*/config/config.json.{env}.example"))]
# users.acl: 644 — container Redis (user khác) đọc file mount vào. .sql: 600 — setup.sh đưa vào psql qua stdin.
files += [(Path("infrastructure/redis/users.acl.example"), Path("infrastructure/redis/users.acl"), 0o644),
          (Path("infrastructure/postgres/init-database-with-account.sql.example"),
           Path("infrastructure/postgres/init-database-with-account.sql"), 0o600)]
for ex, _, _ in files:
    if not ex.is_file(): errors.append(f"Không có file mẫu {ex}")
stop_on_errors()

# ── 2. file lưu ──
old = read_env(STORE) if STORE.exists() else {}
store = {}
for name in sorted(kinds):
    if name in old: store[name] = old[name]
    elif kinds[name] == "input": store[name] = ""
    else: store[name] = secrets.token_hex(int(kinds[name].split(":")[1]) if ":" in kinds[name] else 24)
recreate(STORE, f"# Do scripts/setup-stack.sh quản lý — khóa = secret của môi trường {env} trong {REQVAR}.\n"
         f"# Secret input (giá trị rỗng): nhập giá trị vào đây rồi chạy lại setup-stack. KHÔNG commit; sao lưu cùng dữ liệu stack.\n"
         + "".join(f"{k}={store[k]}\n" for k in sorted(store)))
STORE.parent.chmod(0o700)

# ── 3. sinh file: thay "{<tên>}" có trong file lưu, còn lại giữ nguyên ──
fill = lambda s: PLACEHOLDER.sub(lambda m: store.get(m.group(1), m.group(0)), s)
def fill_json(node):
    if isinstance(node, dict): return {k: fill_json(v) for k, v in node.items()}
    if isinstance(node, list): return [fill_json(v) for v in node]
    return fill(node) if isinstance(node, str) else node
for ex, out, mode in files:
    if ex.name.endswith(".json.example"):  # điền trong giá trị JSON để giá trị có ký tự đặc biệt vẫn đúng cú pháp
        text = json.dumps(fill_json(json.loads(ex.read_text())), indent=4, ensure_ascii=False) + "\n"
    else:
        text = fill(ex.read_text())
    recreate(out, text, mode)

# ── báo cáo ──
added, removed = sorted(set(store) - set(old)), sorted(set(old) - set(store))
print(f"Secret trong {STORE}: " + ("không thay đổi" if not added and not removed else f"thêm {len(added)}, bỏ {len(removed)}"))
for k in added: print(f"  + {k}={store[k]}" + ("   (input — cần nhập)" if kinds[k] == "input" else ""))
for k in removed: print(f"  - {k}={old[k]}")
if pending := [k for k in sorted(store) if kinds[k] == "input" and not store[k]]:
    print(f"\n⚠ Cần nhập giá trị cho secret input vào {STORE}, rồi chạy lại setup-stack:")
    for k in pending: print(f"  - {k}")
    sys.exit(10)
