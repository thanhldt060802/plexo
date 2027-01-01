# Chạy local

Môi trường local (`STACK_NAME=plexo-local`) chạy trực tiếp từng service (`go run`, `pnpm dev`), không cần Traefik / Cloudflare Tunnel; Postgres và Redis lấy từ `infrastructure/` của repo `plexo`. Kiến trúc và quy ước: [`architecture.md`](architecture.md).

Mọi repo (cả `plexo` lẫn repo private trong organization `thanhldt-plexo`) dùng git qua **SSH** bằng key của tài khoản GitHub có quyền vào organization — không dùng HTTPS + PAT. Khai báo host SSH riêng trong `~/.ssh/config` (key file quyền `600`; kiểm tra: `ssh -T personal-github` → `Hi <username>!`):

```
Host personal-github
   HostName github.com
   User git
   IdentityFile ~/.ssh/<private-key>
   IdentitiesOnly yes
```

Workspace là repo `plexo`; clone các repository source code vào `src/` (đã ignore, mỗi repo giữ git riêng):

```bash
git clone personal-github:thanhldt060802/plexo.git && cd plexo
git clone personal-github:thanhldt-plexo/<tên-repo>.git src/<tên-repo>   # plexo-common-go, plexo-admin-service, plexo-caro-game-service, plexo-notification-service, plexo-wallet-service, plexo-gift-service, plexo-main-ui, plexo-caro-game-ui
```

Bản clone cũ dùng HTTPS thì đổi remote trong từng repo: `git remote set-url origin personal-github:<owner>/<tên-repo>.git` (`<owner>`: `thanhldt060802` cho `plexo`, `thanhldt-plexo` cho repo còn lại).

Thư viện chung `plexo-common-go` là repo private: lệnh Go cần tải module (`go mod tidy`, `go get`, `go mod download`) phải cho Go tải thẳng qua git (`GOPRIVATE`, không qua proxy / sumdb). Go luôn tải theo đường dẫn module (`https://github.com/thanhldt-plexo/…`, không theo remote của repo) và tắt hỏi mật khẩu của git, nên phải chuyển URL đó sang host SSH trên — nếu không sẽ lỗi `could not read Username`. Mọi thứ đặt theo từng lệnh, không ghi vào cấu hình Go / git chung (`go env -w`, `git config --global`) để không ảnh hưởng dự án khác.

Trong mỗi repo BE (chỉ cho lệnh này):

```bash
GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=url.personal-github:thanhldt-plexo/.insteadOf GIT_CONFIG_VALUE_0=https://github.com/thanhldt-plexo/ GOPRIVATE=github.com/thanhldt-plexo/* GOWORK=off go mod tidy
```

Module đã tải nằm trong cache Go (`~/go/pkg/mod`), build / test sau đó không cần các biến này cho tới khi đổi tag.

Tạo Go workspace để các service dùng bản thư viện trong `src/` (sửa thư viện thấy ngay ở service, không cần tag):

```bash
cd src && go work init ./plexo-common-go ./plexo-admin-service ./plexo-caro-game-service ./plexo-notification-service ./plexo-wallet-service ./plexo-gift-service && go work edit -go=1.26.10 && cd ..
```

`src/go.work` không commit (nằm trong `src/`); thêm repo BE mới thì `go work use ./<repo>`. Chi tiết thư viện: [`repositories/plexo-common-go.md`](repositories/plexo-common-go.md).

Lệnh trong tài liệu này chạy từ gốc repo `plexo` (trừ khi ghi "trong mỗi repo"). Yêu cầu: Docker, Go 1.26+, Node 22 + pnpm 12.

## 1. Hạ tầng và tài khoản (Postgres + Redis)

Từ thư mục gốc repo `plexo` (các repo BE / FE đã clone trong `src/`):

```bash
bash scripts/setup-stack.sh local
```

Script lấy mọi repo trong `src/`: BE có `config/config.json.example`, FE có `.env.example` (các repo phải clone vào `src/`).

Script chỉ sinh file, không chạy gì; lần nào chạy cũng như lần đầu — sinh lại mọi file từ file mẫu với secret trong `scripts/.secrets/local.env`, in secret thêm / bỏ (sửa tay trong file sinh ra bị ghi đè — muốn đổi lâu dài thì sửa file mẫu):

- `infrastructure/.env` từ `infrastructure/.env.local.example` (`STACK_NAME=plexo-local`, port 5432 / 6379);
- `config/config.json` của từng repo BE từ `config.json.example` (placeholder `{…}` khai báo trong `scripts/placeholders.reqvar` cho `local` được điền secret — cùng tên placeholder với file mẫu trên server; Redis dùng chung user `user_plexo`); secret lưu ở `scripts/.secrets/local.env`, giữ nguyên qua các lần chạy;
- `.env` của từng repo FE từ `.env.example` (cùng quy tắc; hiện không có secret, chỉ URL BE local và tên cookie);
- sinh lại file tài khoản hạ tầng từ file mẫu: `infrastructure/redis/users.acl`, `infrastructure/postgres/init-database-with-account.sql`.

Rồi bật Postgres + Redis (không cần Traefik / cloudflared) và tạo tài khoản bằng một lệnh — tương đương hai bước đầu script in ra (`docker compose up -d` trong `infrastructure/`, rồi hai `setup.sh`):

```bash
bash scripts/start-stack.sh local
```

Ở local chỉ Postgres / Redis chạy bằng Docker (BE / FE chạy tay ở mục 2, 3) nên ba script stack chỉ thao tác hai container này:

| Lệnh | Làm gì |
|---|---|
| `bash scripts/start-stack.sh local` | Bật Postgres + Redis, tạo tài khoản còn thiếu (chạy lại bao nhiêu lần cũng được) |
| `bash scripts/stop-stack.sh local` | Tắt (giữ container) |
| `bash scripts/down-stack.sh local` | Gỡ container / network — **dữ liệu giữ nguyên** (`infrastructure/*/data`); xóa dữ liệu: [`deployment.md`](deployment.md) *Thiết lập stack* |

Tắt / bật lại Postgres khi BE đang chạy: trong lúc Postgres tắt, request cần database lỗi (`/health` 503); bật lại thì BE dùng `plexo-common-go` `v0.2.0` trở lên tự bỏ kết nối cũ đã chết và mở kết nối mới, không cần khởi động lại BE (D-066, [`operations.md`](operations.md#3-sự-cố-thường-gặp) *Postgres khởi động lại*). `plexo-caro-game-service` nâng lên `v0.2.0` ở PH-04/M3 — trước đó kết nối cũ trong pool của caro vẫn trả lỗi 500 ở lần dùng đầu (tắt BE trước, hoặc khởi động lại BE sau khi bật lại).

Tài khoản hạ tầng theo file mẫu trong `infrastructure/`. Thêm repo mới: clone vào `src/` rồi chạy lại; repo BE có database thì thêm user / database vào `infrastructure/postgres/*.sql.example`, rồi chạy lại cả ba lệnh. Chi tiết script: [`deployment.md`](deployment.md) (*Thiết lập stack*).

## 2. Backend

Trong mỗi repo BE (`config/config.json` đã có từ bước 1):

```bash
go run ./cmd/server                                # mặc định đọc config/config.json, đổi bằng -config <path>
```

Chạy `plexo-admin-service` trước: service khác dùng nó để xác thực. Nhập giftcode PXC cần `plexo-wallet-service` chạy (gift-service gọi API nội bộ của nó). Tài khoản dev tạo sẵn khi khởi động: `seed.dev_users` trong `config.json` của `plexo-admin-service`. Mỗi BE có tài liệu OpenAPI tự sinh tại `<base_path>/docs`.

### Xem API doc

Mỗi server HTTP của BE có trang doc riêng theo `base_path`: `<base_path>/docs` (giao diện), `<base_path>/openapi.json` / `.yaml`.

| Service | API công khai | API nội bộ (service gọi nhau, header `X-Internal-Key`) |
|---|---|---|
| `plexo-admin-service` | http://localhost:8002/admin/docs | http://localhost:8102/admin/internal/docs |
| `plexo-caro-game-service` | http://localhost:8003/caro-game/docs | http://localhost:8103/caro-game/internal/docs |
| `plexo-wallet-service` | http://localhost:8004/wallet/docs | http://localhost:8104/wallet/internal/docs |
| `plexo-gift-service` | http://localhost:8005/gift/docs | — |

Trang docs có nút nhập token / khóa (security scheme `session` = token phiên dạng Bearer, `adminKey` = `X-Admin-Key`, `internalKey` = `X-Internal-Key`) — nhập một lần cho mọi API; mỗi API ghi rõ cách xác thực nào gọi được ([`architecture.md` mục 12](architecture.md#12-xác-thực)). Gọi thử API nội bộ ở local: khóa nằm trong `config/config.json` của service nhận, khối `internal.api_keys.<tên bên gọi>` (ví dụ `jq -r .internal.api_keys.gift config/config.json` trong repo caro). Trên dev / prod: [`deployment.md` → *Vận hành*](deployment.md#vận-hành).

## 3. Frontend

Trong mỗi repo FE:

```bash
pnpm install
pnpm dev
```

`.env` do `scripts/setup-stack.sh local` sinh từ `.env.example` (mục 1); file mẫu đổi thì chạy lại script.

Mở `http://localhost:3000`; game Caro mở qua `http://localhost:3000/games/caro` — `plexo-main-ui` chuyển tiếp `/games/caro` sang `plexo-caro-game-ui` (biến `CARO_GAME_UI_DEV_URL`) để hai app cùng origin như production.

| Thành phần | URL local |
|---|---|
| `plexo-main-ui` | http://localhost:3000 |
| `plexo-caro-game-ui` | http://localhost:3001/games/caro (mở qua `localhost:3000/games/caro`) |
| `plexo-notification-service` | http://localhost:8001/notification |
| `plexo-admin-service` | http://localhost:8002/admin (API nội bộ http://localhost:8102/admin/internal) |
| `plexo-caro-game-service` | http://localhost:8003/caro-game (API nội bộ http://localhost:8103/caro-game/internal) |
| `plexo-wallet-service` | http://localhost:8004/wallet (API nội bộ http://localhost:8104/wallet/internal) |
| `plexo-gift-service` | http://localhost:8005/gift (handler `wallet.coin` gọi API nội bộ của wallet ở 8104, `caro.ticket` gọi caro ở 8103) |
| Postgres / Redis | `localhost:5432` / `localhost:6379` (theo `POSTGRES_PORT` / `REDIS_PORT`) |

## 4. Kiểm tra code

- BE: `go build ./... && go vet ./... && go test ./... && golangci-lint run ./...` trong mỗi service; sửa `plexo-common-go` thì chạy cả trong thư viện lẫn **mọi** service.
- FE: `pnpm typecheck && pnpm lint && pnpm format:check && pnpm build`; `pnpm format` để tự format.
- **Bộ kiểm thử hồi quy** (luồng chính qua mọi BE, cần đủ 4 BE đang chạy): `cd tests/regression && go test -count=1 . -args -env local` — lần đầu sinh cấu hình bằng `go run ./internal/genconfig local` (đọc `scripts/.secrets/local.env`); cách chạy trên dev, danh sách ca: [`tests/regression/README.md`](../tests/regression/README.md).

## 5. Quy trình làm việc

- Làm việc trên nhánh `develop` (hoặc nhánh tính năng tách từ `develop`); push `develop` tự deploy lên dev (`plexo-dev.thanhldt.site`) để kiểm thử.
- Phát hành prod: [`deployment.md` → Phát hành](deployment.md#phát-hành).
