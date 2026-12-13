"""Phần cấu hình của scripts/setup-stack.sh: cập nhật file lưu secret rồi sinh lại mọi file cấu hình từ file mẫu.

Chỉ setup-stack.sh gọi file này (đã cd về gốc repo plexo):

    python3 scripts/lib/setup-config.py <env> [<config.json | .env tuyệt đối>...]   # local: config.json của BE, .env của FE trong src/

Mỗi lần chạy giống hệt lần đầu, chỉ khác là đã có file lưu:
- File lưu scripts/.secrets/<env>.env là nguồn DUY NHẤT của giá trị secret (kể cả input — người dùng nhập vào đây).
  Khóa = placeholder mà các file mẫu đang dùng: khóa đã có giữ giá trị; khóa mới thì sinh (gen) hoặc tạo rỗng chờ nhập
  (input); khóa không còn dùng thì bỏ. In khóa thêm / bỏ kèm giá trị (bỏ thì còn thấy giá trị cũ trên màn hình).
- File cấu hình sinh lại hoàn toàn từ file mẫu + file lưu, không đọc file cũ (sửa tay bị ghi đè). Chỉ ghi khi nội dung
  khác, ghi đè tại chỗ (giữ inode — container đang mount file vẫn thấy bản mới khi restart).
- Lỗi khai báo → in "✗ …", exit 1, không ghi gì. Còn input rỗng → in cảnh báo, exit 10 (vẫn ghi đủ file).
Quy tắc đầy đủ: docs/deployment.md (mục 5).
"""
import json, os, re, secrets, sys
from pathlib import Path

env, local_configs = sys.argv[1], [Path(c) for c in sys.argv[2:]]
REQVAR = Path("scripts/placeholders.reqvar")
STORE = Path(f"scripts/.secrets/{env}.env")
NAME = re.compile(r"(shared|private)\.(infrastructure|service|ui)(\.[A-Za-z0-9_-]+)+")
KIND = re.compile(r"gen|gen:[1-9][0-9]*|input")

errors = []
def error(msg): errors.append(msg)
def stop_on_errors():
    if errors:
        for e in errors: print(f"✗ {e}")
        sys.exit(1)

def write_if_changed(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.is_dir(): path.rmdir()  # thư mục rỗng do docker tạo khi mount file chưa có
    if not path.is_file() or path.read_text() != text:
        fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
        with os.fdopen(fd, "w") as f: f.write(text)
    os.chmod(path, 0o600)

def is_env(path): return path.name.startswith(".env") or path.suffix == ".env"

def read_env(path):
    out = {}
    for line in path.read_text().splitlines():
        if "=" in line and not line.lstrip().startswith("#"):
            k, v = line.split("=", 1); out[k.strip()] = v
    return out

def load(path): return read_env(path) if is_env(path) else json.loads(path.read_text())

def slots(node, path=()):
    # (vị trí, chuỗi) của mọi giá trị chuỗi: khóa .env, hoặc đường dẫn JSON
    if isinstance(node, dict):
        for k, v in node.items(): yield from slots(v, path + (k,))
    elif isinstance(node, list):
        for i, v in enumerate(node): yield from slots(v, path + (i,))
    elif isinstance(node, str):
        yield path, node

def set_at(node, path, value):
    for p in path[:-1]: node = node[p]
    node[path[-1]] = value

def get_at(node, path):
    for p in path:
        try: node = node[p]
        except (KeyError, IndexError, TypeError): return None
    return node

# ── placeholders.reqvar ──
kinds = {}
for i, line in enumerate(REQVAR.read_text().splitlines(), 1):
    line = line.split("#", 1)[0].strip()
    if not line: continue
    where, parts = f"{REQVAR}:{i}", line.split()
    if len(parts) != 2: error(f"{where}: cần đúng hai cột '<tên> <loại>'"); continue
    name, kind = parts
    if not NAME.fullmatch(name): error(f"{where}: tên '{name}' sai định dạng <shared|private>.<infrastructure|service|ui>.<…>")
    if not KIND.fullmatch(kind): error(f"{where}: loại '{kind}' không hợp lệ (gen, gen:<n>, input)")
    if name in kinds: error(f"{where}: '{name}' khai báo hai lần")
    kinds[name] = kind
stop_on_errors()

# ── file mẫu → file đích: (mẫu, đích, tầng, repo sở hữu private.service.<repo>.*) ──
targets = [(Path(f"{t}/.env.{env}.example"), Path(f"{t}/.env"), t, None)
           for t in (["infrastructure"] if env == "local" else ["infrastructure", "service", "ui"])]
if env == "local":
    # BE: src/<repo>/config/config.json (tầng service); FE: src/<repo>/.env (tầng ui)
    configs = [(Path(f"{c}.example"), c) for c in local_configs]
    targets += [(ex, out, "ui", out.parent.name) if is_env(out) else (ex, out, "service", out.parent.parent.name)
                for ex, out in configs]
else:
    configs = [(ex, ex.parent / "config.json") for ex in sorted(Path("service").glob(f"*/config/config.json.{env}.example"))]
    targets += [(ex, out, "service", out.parent.parent.name) for ex, out in configs]
for ex, *_ in targets:
    if not ex.exists(): error(f"Không có file mẫu {ex}")
stop_on_errors()

def placeholders_of(ex, layer, owner, tpl):
    # {vị trí: tên} của placeholder trong file mẫu, kèm kiểm tra phạm vi / tầng / username
    found = {}
    for pos, v in slots(tpl):
        m = re.fullmatch(r"\{(.+)\}", v)
        if not m: continue
        name = m.group(1)
        if name not in kinds:
            if re.match(r"(shared|private)\.", name): error(f"{ex}: '{v}' không có trong {REQVAR} (gõ nhầm, hoặc thiếu khai báo)")
            continue
        scope, tier = name.split(".")[:2]
        if tier != layer: error(f"{ex}: {name} thuộc tầng {tier}, file này ở tầng {layer}")
        elif scope == "private" and owner and not name.startswith(f"private.{layer}.{owner}."):
            error(f"{ex}: {name} là private của chủ khác — trong file của {owner} chỉ dùng private.{layer}.{owner}.*")
        found[pos] = name
    if not is_env(ex):
        for block in ("database", "redis"):
            name, user = found.get((block, "password")), get_at(tpl, (block, "username"))
            if name and not name.endswith(f".{user}.password"):
                error(f"{ex}: {block}.password dùng {name} nhưng {block}.username là '{user}' — tên phải kết thúc bằng .{user}.password")
    return found

parsed = []
for ex, out, layer, owner in targets:
    tpl = load(ex)
    parsed.append((ex, out, tpl, placeholders_of(ex, layer, owner, tpl)))
stop_on_errors()

# File mẫu tài khoản hạ tầng: setup-stack.sh điền bằng scripts/lib/fill-placeholders.py; ở đây chỉ để sinh đủ secret chúng cần
INFRA = [Path("infrastructure/redis/users.acl.example"), *sorted(Path("infrastructure/postgres").glob("*.sql.example"))]
PH = re.compile(r"\{((?:shared|private)\.[^{}\s]+)\}")
infra_used = set()
for ex in INFRA:
    if not ex.exists(): error(f"Không có file mẫu {ex}"); continue
    for name in PH.findall(ex.read_text()):
        if name not in kinds: error(f"{ex}: '{{{name}}}' không có trong {REQVAR} (gõ nhầm, hoặc thiếu khai báo)")
        elif kinds[name] == "input": error(f"{ex}: {name} là input — file tài khoản hạ tầng chỉ dùng secret gen")
        infra_used.add(name)
stop_on_errors()
used = {name for *_, found in parsed for name in found.values()} | infra_used

# ── file lưu: khóa = placeholder đang dùng ──
old = read_env(STORE) if STORE.exists() else {}
store = {}
for name in sorted(used):
    if name in old: store[name] = old[name]
    elif kinds[name] == "input": store[name] = ""
    else: store[name] = secrets.token_hex(int(kinds[name].split(":")[1]) if ":" in kinds[name] else 24)
added, removed = sorted(set(store) - set(old)), sorted(set(old) - set(store))

# ── sinh lại mọi file cấu hình từ file mẫu + file lưu ──
for ex, out, tpl, found in parsed:
    if is_env(ex):
        lines = []
        for line in ex.read_text().splitlines():
            k = line.split("=", 1)[0].strip()
            lines.append(f"{k}={store[found[(k,)]]}" if "=" in line and not line.lstrip().startswith("#") and (k,) in found else line)
        text = "\n".join(lines) + "\n"
    else:
        for pos, name in found.items(): set_at(tpl, pos, store[name])
        text = json.dumps(tpl, indent=4, ensure_ascii=False) + "\n"
    write_if_changed(out, text)

write_if_changed(STORE, f"# Do scripts/setup-stack.sh quản lý — khóa = placeholder trong {REQVAR} mà file mẫu đang dùng.\n"
                 f"# Secret input (giá trị rỗng): nhập giá trị vào đây rồi chạy lại setup-stack. KHÔNG commit; sao lưu cùng dữ liệu stack.\n"
                 + "".join(f"{k}={store[k]}\n" for k in sorted(store)))
STORE.parent.chmod(0o700)

# ── báo cáo ──
print(f"Secret trong {STORE}: " + ("không thay đổi" if not added and not removed else f"thêm {len(added)}, bỏ {len(removed)}"))
for k in added: print(f"  + {k}={store[k]}" + ("   (input — cần nhập)" if kinds[k] == "input" else ""))
for k in removed: print(f"  - {k}={old[k]}")
pending = [k for k in sorted(store) if kinds[k] == "input" and not store[k]]
if pending:
    print(f"\n⚠ Cần nhập giá trị cho secret input vào {STORE}, rồi chạy lại setup-stack:")
    for k in pending: print(f"  - {k}")
    sys.exit(10)
