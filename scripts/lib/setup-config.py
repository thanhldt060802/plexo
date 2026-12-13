"""Phần cấu hình của scripts/setup-stack.sh: sinh file cấu hình từ file mẫu, điền / sinh secret, cập nhật file lưu.

Chỉ setup-stack.sh gọi file này (đã cd về gốc repo plexo):

    python3 scripts/lib/setup-config.py <env> [<config.json | .env tuyệt đối>...]   # local: config.json của BE, .env của FE

- Thông báo tiến trình / lỗi in ra stderr; lỗi → exit 1 (chưa ghi file lưu).
- stdout: mỗi placeholder input chưa có giá trị một dòng "missing\t<tên>\t<file>\t<khóa>" để setup-stack.sh liệt kê
  và dừng.
- Mọi file cấu hình luôn được sinh lại từ file mẫu (giá trị sửa tay ngoài secret bị ghi đè); chỉ ghi khi nội dung đổi,
  ghi đè tại chỗ (giữ inode — an toàn với file đang mount vào container), báo khác biệt theo khóa, không in giá trị.
Quy tắc đầy đủ: đầu scripts/setup-stack.sh và docs/deployment.md (mục 5).
"""
import json, os, re, secrets, sys
from pathlib import Path

env, local_configs = sys.argv[1], [Path(c) for c in sys.argv[2:]]
REQVAR = Path("scripts/placeholders.reqvar")
STORE = Path(f"scripts/.secrets/{env}.env")
NAME = re.compile(r"(shared|private)\.(infrastructure|service|ui)(\.[A-Za-z0-9_-]+)+")
KIND = re.compile(r"gen|gen:[1-9][0-9]*|input")

errors = []
def log(msg): print(msg, file=sys.stderr)
def error(msg): errors.append(msg)
def stop_on_errors():
    if errors:
        for e in errors: log(f"✗ {e}")
        sys.exit(1)

def write_private(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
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

def load_text(path, text):
    # như load() nhưng từ nội dung (path chỉ để biết loại file)
    if not is_env(path): return json.loads(text)
    return {k.strip(): v for line in text.splitlines()
            if "=" in line and not line.lstrip().startswith("#") for k, v in [line.split("=", 1)]}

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

def flat(node, path=()):
    # {"a.b.0": giá trị lá} — so khác biệt giữa file cũ và file sinh lại
    if isinstance(node, dict) and node:
        out = {}
        for k, v in node.items(): out |= flat(v, path + (k,))
        return out
    if isinstance(node, list) and node:
        out = {}
        for i, v in enumerate(node): out |= flat(v, path + (i,))
        return out
    return {".".join(map(str, path)): node}

unreadable = set()
def try_load(path):
    if path in unreadable: return None
    try: return load(path)
    except (ValueError, OSError):
        log(f"! {path} không đọc được — bỏ qua giá trị trong file, sinh lại từ file mẫu")
        unreadable.add(path)
        return None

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

# Tên khai báo mà không file mẫu nào dùng (file mẫu trong repo plexo + file mẫu local được truyền vào)
everywhere = set()
for ex in [*Path(".").glob("*/.env.*.example"), *Path("service").glob("*/config/*.example"), *(ex for ex, _ in configs)]:
    everywhere |= {v[1:-1] for _, v in slots(load(ex)) if re.fullmatch(r"\{.+\}", v)}
everywhere |= infra_used
for name in sorted(set(kinds) - everywhere): log(f"! {REQVAR}: {name} không có trong file mẫu nào — bỏ dòng này nếu không dùng nữa")

# ── giá trị trong file đang có ──
old = read_env(STORE) if STORE.exists() else {}
current, source = {}, {}
for ex, out, tpl, found in parsed:
    if not out.exists() or (cur := try_load(out)) is None: continue
    for pos, name in found.items():
        v = get_at(cur, pos)
        if not isinstance(v, str) or v in ("", f"{{{name}}}"): continue
        if name in current and current[name] != v:
            error(f"{name} khác nhau giữa {source[name]} và {out} — sửa cho khớp rồi chạy lại")
        current.setdefault(name, v); source.setdefault(name, out)
stop_on_errors()

# ── file lưu lệch placeholders.reqvar: không tự đổi / xóa khóa ──
if removed := sorted(set(old) - set(kinds)):
    log(f"✗ {STORE} có khóa không còn trong {REQVAR}:")
    for k in removed: log(f"    - {k}")
    # input chưa từng có giá trị (ví dụ token tunnel để trống) không phải tên mới của khóa nào
    if added := sorted(n for n in used if n not in old and (kinds[n] != "input" or n in current)):
        log("  Placeholder chưa có trong file lưu (có thể là tên mới của khóa trên):")
        for k in added: log(f"    + {k}")
    log(f"  → Cùng một secret thì đổi tên khóa trong {STORE}; không dùng nữa thì xóa dòng đó. Rồi chạy lại.")
    sys.exit(1)

# ── điền giá trị: file đang có → file lưu → gen / input ──
store = dict(old)
for name, v in current.items():
    if name in old and old[name] != v: log(f"~ {name}: dùng giá trị trong {source[name]} (khác {STORE})")
    store[name] = v

for name in sorted(used - set(store)):
    if kinds[name] != "input":
        store[name] = secrets.token_hex(int(kinds[name].split(":")[1]) if ":" in kinds[name] else 24)

# ── sinh lại mọi file cấu hình từ file mẫu, báo khác biệt so với file cũ ──
def render(ex, tpl, found):
    if is_env(ex):
        lines = []
        for line in ex.read_text().splitlines():
            k = line.split("=", 1)[0].strip()
            lines.append(f"{k}={store.get(found[(k,)], '')}" if "=" in line and not line.lstrip().startswith("#") and (k,) in found else line)
        return "\n".join(lines) + "\n"
    for pos, name in found.items(): set_at(tpl, pos, store.get(name, ""))
    return json.dumps(tpl, indent=4, ensure_ascii=False) + "\n"

for ex, out, tpl, found in parsed:
    text = render(ex, tpl, found)
    old_text = out.read_text() if out.is_file() else None
    if old_text != text:
        if old_text is None:
            log(f"+ {out}")
        else:
            old_cur = try_load(out)
            if old_cur is None:
                log(f"~ {out}: sinh lại toàn bộ (file cũ không đọc được)")
            else:
                new, before = flat(load_text(ex, text)), flat(old_cur)
                changes = [f"+ {k}" for k in new if k not in before] + [f"- {k}" for k in before if k not in new] \
                        + [f"~ {k}" for k in new if k in before and new[k] != before[k]]
                log(f"~ {out}: {', '.join(changes) if changes else 'định dạng / comment theo file mẫu'}")
        write_private(out, text)
    # input chưa có giá trị (cả file lẫn file lưu) → setup-stack.sh liệt kê và dừng
    for pos, name in found.items():
        if kinds[name] == "input" and not store.get(name):
            print("missing", name, out, ".".join(map(str, pos)), sep="\t")

# ── file lưu ──
for k in sorted(set(store) - set(old)): log(f"+ {STORE}: {k}")
write_private(STORE, f"# Do scripts/setup-stack.sh quản lý — khóa = tên placeholder trong {REQVAR}. KHÔNG commit; sao lưu cùng dữ liệu stack.\n"
              + "".join(f"{k}={store[k]}\n" for k in sorted(store)))
STORE.parent.chmod(0o700)
