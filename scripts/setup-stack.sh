#!/usr/bin/env bash
# Thiết lập một stack Plexo: tạo file cấu hình (không commit) và tài khoản Postgres / Redis.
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
# Tài khoản (bật postgres + redis của stack nếu chưa chạy), theo config.json:
#   - khối "database": user + database Postgres (owner là user đó);
#   - khối "redis":    ACL user trong infrastructure/redis/users.acl (thêm user → restart redis).
#   Tài khoản đã có không bị đổi mật khẩu, không bao giờ bị xóa; cuối cùng thử đăng nhập bằng mật khẩu trong config.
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
command -v docker >/dev/null || { echo "Cần cài docker" >&2; exit 1; }
docker compose version >/dev/null 2>&1 || { echo "Cần cài plugin docker compose (v2)" >&2; exit 1; }
if ! err=$(docker info 2>&1 >/dev/null); then
  echo "Không dùng được Docker: daemon chưa chạy hoặc user chưa thuộc group docker" >&2
  echo "$err" | grep -m1 -i -E "error|denied|cannot" >&2 || true
  exit 1
fi

# ── 1. Cấu hình ─────────────────────────────────────────────────────────────
# In ra stdout: tài khoản ("pg <user> <db> <pw>", "rd <user> <pw>"), placeholder input còn trống ("noinput <tên> <file>").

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
used = {name for *_, found in parsed for name in found.values()}

# Tên khai báo mà không file mẫu nào dùng (file mẫu trong repo plexo + file mẫu local được truyền vào)
everywhere = set()
for ex in [*Path(".").glob("*/.env.*.example"), *Path("service").glob("*/config/*.example"), *(ex for ex, _ in configs)]:
    everywhere |= {v[1:-1] for _, v in slots(load(ex)) if re.fullmatch(r"\{.+\}", v)}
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

def ask(name):
    try:
        with open("/dev/tty", "r+") as tty:
            import getpass
            return getpass.getpass(f"Nhập {name} cho môi trường {env} (để trống nếu chưa có): ", stream=tty).strip()
    except OSError:
        return ""

creating = {name for ex, out, tpl, found in parsed if not out.exists() for name in found.values()}
missing = set()
for name in sorted(used - set(store)):
    kind = kinds[name]
    if kind == "input":
        if (v := ask(name) if name in creating else ""): store[name] = v
        else: missing.add(name)
    else:
        store[name] = secrets.token_hex(int(kind.split(":")[1]) if ":" in kind else 24)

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
    for name in found.values():
        if name in missing: print("noinput", name, out, sep="\t")
stop_on_errors()

# ── tài khoản Postgres / Redis từ config.json ──
for ex, out, tpl, found in parsed:
    if is_env(out): continue
    cfg = json.loads(out.read_text())
    db, rd = cfg.get("database") or {}, cfg.get("redis") or {}
    if db.get("username"): print("pg", db["username"], db["name"], db["password"], sep="\t")
    if rd.get("username"): print("rd", rd["username"], rd["password"], sep="\t")

# ── file lưu ──
for k in sorted(set(store) - set(old)): log(f"+ {STORE}: {k}")
write_private(STORE, f"# Do scripts/setup-stack.sh quản lý — khóa = tên placeholder trong {REQVAR}. KHÔNG commit; sao lưu cùng dữ liệu stack.\n"
              + "".join(f"{k}={store[k]}\n" for k in sorted(store)))
STORE.parent.chmod(0o700)
PY
)

# ── 2. Tài khoản Postgres / Redis ───────────────────────────────────────────

set -a; . infrastructure/.env; set +a
PG_CONTAINER=$STACK_NAME-postgres
RD_CONTAINER=$STACK_NAME-redis

# Gom tài khoản từ mọi config (bước 1 đã kiểm tra placeholder mật khẩu khớp username)
declare -A PG_PW PG_DB RD_PW
NOINPUT=()
while IFS=$'\t' read -r kind a b c; do
  case "$kind" in
    pg) PG_PW[$a]=$c; PG_DB[$b]=$a ;;
    rd) RD_PW[$a]=$b ;;
    noinput) NOINPUT+=("$a — điền vào $b") ;;
  esac
done <<< "$STEP1"

# Redis: thêm ACL user còn thiếu (file do script quản lý, không commit)
ACL=infrastructure/redis/users.acl
ACL_CHANGED=""
[ -d "$ACL" ] && rmdir "$ACL" 2>/dev/null # thư mục rỗng do docker tạo khi file chưa có
mkdir -p "$(dirname "$ACL")" # bản clone mới chưa có infrastructure/redis (bị ignore)
if [ ! -e "$ACL" ]; then
  printf '# Do scripts/setup-stack.sh tạo — mỗi dòng một ACL user lấy từ khối "redis" của config.json\nuser default off\n' > "$ACL"
  chmod 644 "$ACL"
  ACL_CHANGED=1
fi
for u in "${!RD_PW[@]}"; do
  grep -q "^user $u " "$ACL" && continue
  echo "user $u on >${RD_PW[$u]} ~* &* +@all -@dangerous" >> "$ACL"
  echo "+ Redis ACL user $u"
  ACL_CHANGED=1
done

if ! err=$(cd infrastructure && docker compose up -d postgres redis 2>&1 >/dev/null); then
  echo "Không bật được postgres / redis của $STACK_NAME:" >&2; echo "$err" >&2; exit 1
fi
if [ -n "$ACL_CHANGED" ]; then (cd infrastructure && docker compose restart redis >/dev/null 2>&1); fi

# Chờ Postgres nhận kết nối TCP (lúc khởi tạo lần đầu server tạm chỉ nghe socket)
for _ in $(seq 60); do
  docker exec "$PG_CONTAINER" pg_isready -q -h 127.0.0.1 -U "$POSTGRES_USER" 2>/dev/null && break
  sleep 1
done
docker exec "$PG_CONTAINER" pg_isready -q -h 127.0.0.1 -U "$POSTGRES_USER" || { echo "Postgres của $STACK_NAME chưa sẵn sàng" >&2; exit 1; }

# Postgres: tạo user / database còn thiếu
for d in "${!PG_DB[@]}"; do
  u=${PG_DB[$d]}
  docker exec -i "$PG_CONTAINER" psql -U "$POSTGRES_USER" -d postgres -qAt -v ON_ERROR_STOP=1 \
    -v u="$u" -v pw="${PG_PW[$u]}" -v db="$d" <<'SQL'
SELECT NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'u') AS need_role \gset
\if :need_role
  CREATE ROLE :"u" LOGIN PASSWORD :'pw';
  \echo + Postgres user :u
\endif
SELECT NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = :'db') AS need_db \gset
\if :need_db
  CREATE DATABASE :"db" OWNER :"u";
  REVOKE ALL ON DATABASE :"db" FROM PUBLIC;
  \echo + Postgres database :db (owner :u)
\endif
SQL
done

# Kiểm tra đăng nhập bằng đúng mật khẩu trong config. Đi qua IP mạng của container như service thật:
# image Postgres tin (trust) kết nối 127.0.0.1 nên thử qua localhost không kiểm tra mật khẩu.
FAIL=""
PG_IP=$(docker exec "$PG_CONTAINER" sh -c 'hostname -i' | awk '{print $1}')
docker exec -e PGPASSWORD="$POSTGRES_PASSWORD" "$PG_CONTAINER" psql -h "$PG_IP" -U "$POSTGRES_USER" -d postgres -qAtc 'SELECT 1' >/dev/null 2>&1 \
  || { echo "! Postgres: không đăng nhập được superuser $POSTGRES_USER bằng POSTGRES_PASSWORD trong infrastructure/.env" >&2; FAIL=1; }
for d in "${!PG_DB[@]}"; do
  u=${PG_DB[$d]}
  docker exec -e PGPASSWORD="${PG_PW[$u]}" "$PG_CONTAINER" psql -h "$PG_IP" -U "$u" -d "$d" -qAtc 'SELECT 1' >/dev/null 2>&1 \
    || { echo "! Postgres: không đăng nhập được $u / $d bằng mật khẩu trong config" >&2; FAIL=1; }
done
# Redis vừa restart: chờ server trả lời (user default đã tắt nên câu trả lời là NOAUTH)
for _ in $(seq 30); do
  docker exec "$RD_CONTAINER" redis-cli ping 2>&1 | grep -q -E "NOAUTH|PONG" && break
  sleep 1
done
for u in "${!RD_PW[@]}"; do
  [ "$(docker exec "$RD_CONTAINER" redis-cli --no-auth-warning --user "$u" --pass "${RD_PW[$u]}" ping 2>/dev/null)" = PONG ] \
    || { echo "! Redis: không đăng nhập được $u bằng mật khẩu trong config" >&2; FAIL=1; }
done
[ -n "$FAIL" ] && { echo "Tài khoản đã có nhưng mật khẩu khác config / .env — sửa file cho khớp (xem scripts/.secrets/$ENV.env hoặc bản sao lưu) hoặc đổi mật khẩu tài khoản" >&2; exit 1; }

echo
echo "Stack $STACK_NAME sẵn sàng: ${#PG_DB[@]} database Postgres, ${#RD_PW[@]} ACL user Redis. Secret lưu ở scripts/.secrets/$ENV.env."
for n in "${NOINPUT[@]}"; do echo "  Chưa có giá trị (input): $n rồi chạy lại script."; done
if [ "$ENV" = local ]; then
  echo "Tiếp theo: chạy từng service (go run ./cmd/server, pnpm dev)."
else
  echo "Tiếp theo: cd infrastructure && docker compose --profile server up -d, rồi service/ và ui/ (docker compose up -d)."
fi
exit 0
