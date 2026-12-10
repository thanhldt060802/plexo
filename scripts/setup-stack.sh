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
# Đủ secret thì sinh lại file tài khoản hạ tầng từ file mẫu (infrastructure/redis/fill-placeholder.sh,
# infrastructure/postgres/fill-placeholder.sh) và in các bước chạy tiếp theo; tạo tài khoản trong Postgres / Redis là việc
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
# In ra stdout: placeholder input còn trống ("missing <tên> <file> <khóa> <có trong file lưu: 1|0>").

STEP1=$(python3 - "$ENV" "${CONFIGS[@]}" <<'PY'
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

def slots(node, path=()):
    # (vị trí, chuỗi) của mọi giá trị chuỗi: khóa .env, hoặc đường dẫn JSON
    if isinstance(node, dict):
        for k, v in node.items(): yield from slots(v, path + (k,))
    elif isinstance(node, list):
        for i, v in enumerate(node): yield from slots(v, path + (i,))
    elif isinstance(node, str):
        yield path, node

def shape(node, prefix=""):
    # Các khóa của object lồng nhau (bỏ qua phần tử mảng) — so cấu trúc file với file mẫu
    if isinstance(node, dict):
        for k, v in node.items():
            yield prefix + k
            yield from shape(v, prefix + k + ".")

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
    configs = [(Path(f"{c}.example"), c) for c in local_configs]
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
        elif scope == "private" and owner and not name.startswith(f"private.service.{owner}."):
            error(f"{ex}: {name} là private của chủ khác — trong config của {owner} chỉ dùng private.service.{owner}.*")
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

# File mẫu tài khoản hạ tầng: điền bởi infrastructure/*/fill-placeholder.sh; ở đây chỉ để sinh đủ secret chúng cần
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
    if not out.exists(): continue
    cur = load(out)
    if diff := sorted(set(shape(tpl)) ^ set(shape(cur))):
        log(f"! {out} khác cấu trúc file mẫu ({', '.join(diff[:5])}{'…' if len(diff) > 5 else ''}) — xóa file rồi chạy lại để tạo theo file mẫu")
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

# ── tạo file còn thiếu, kiểm tra file đã có ──
for ex, out, tpl, found in parsed:
    if not out.exists():
        if is_env(ex):
            lines = []
            for line in ex.read_text().splitlines():
                k = line.split("=", 1)[0].strip()
                lines.append(f"{k}={store.get(found[(k,)], '')}" if "=" in line and not line.lstrip().startswith("#") and (k,) in found else line)
            write_private(out, "\n".join(lines) + "\n")
        else:
            for pos, name in found.items(): set_at(tpl, pos, store.get(name, ""))
            write_private(out, json.dumps(tpl, indent=4, ensure_ascii=False) + "\n")
        log(f"+ {out}")
    for pos, v in slots(load(out)):
        if re.fullmatch(r"\{(.+)\}", v) and v[1:-1] in kinds:
            error(f"{out}: còn placeholder {v} — điền giá trị thật hoặc xóa file rồi chạy lại")
    # input còn trống trong file (file mới tạo khi chưa có giá trị, hoặc file đã có để trống)
    cur = load(out)
    for pos, name in found.items():
        if kinds[name] == "input" and not get_at(cur, pos):
            print("missing", name, out, ".".join(map(str, pos)), int(bool(store.get(name))), sep="\t")
stop_on_errors()

# ── file lưu ──
for k in sorted(set(store) - set(old)): log(f"+ {STORE}: {k}")
write_private(STORE, f"# Do scripts/setup-stack.sh quản lý — khóa = tên placeholder trong {REQVAR}. KHÔNG commit; sao lưu cùng dữ liệu stack.\n"
              + "".join(f"{k}={store[k]}\n" for k in sorted(store)))
STORE.parent.chmod(0o700)
PY
)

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

bash infrastructure/redis/fill-placeholder.sh "$ENV"
bash infrastructure/postgres/fill-placeholder.sh "$ENV"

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
