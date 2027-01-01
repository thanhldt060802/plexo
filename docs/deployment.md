# Triển khai

Hướng dẫn dựng môi trường trên server (domain, Cloudflare, GitHub, runner, server), phát hành và vận hành. Kiến trúc môi trường: [`architecture.md` → Môi trường](architecture.md#3-môi-trường).

| | prod | dev |
|---|---|---|
| FE / API | `plexo.thanhldt.site` / `api-plexo.thanhldt.site` | `plexo-dev.thanhldt.site` / `api-plexo-dev.thanhldt.site` |
| Nguồn | Tag version `v*` tạo từ nhánh `main` | Nhánh `develop` |
| Image | `:v1.0.2`, `:latest`, `:<sha>` | `:develop-latest`, `:develop-<sha>` |
| Deploy | **Thủ công** trên server (pull khi phát hành) | **Tự động** sau mỗi push `develop` (self-hosted runner `homelab-server-01`) |
| Thư mục trên server | `/srv/plexo/prod` | `/srv/plexo/dev` |
| `STACK_NAME` | `plexo-prod` | `plexo-dev` |

Push `main` không build image (chỉ thông báo commit). Pull request vào `main` / `develop` chạy CI (kiểm tra code). Không tạo tag version từ `develop`.

## Thiết lập lần đầu

### 1. Domain → Cloudflare

Domain `thanhldt.site` mua ở TENTEN (vẫn đăng ký ở TENTEN); chỉ phần DNS chuyển sang Cloudflare để dùng Cloudflare Tunnel (server không cần IP công khai / mở port, HTTPS do Cloudflare cấp). Làm **một lần cho cả domain**, trước mọi bước tạo tunnel.

Dashboard Cloudflare có **hai cấp menu** — dễ nhầm, mỗi bước dưới đây ghi rõ cấp nào:

| Cấp | Nhận biết | Menu trái | Dùng cho |
|---|---|---|---|
| **Tài khoản** (màn hình chính khi vào dashboard) | Thanh trên chỉ có *Default account* | Account home, **Domains** (Overview / Registrations / Transfers), Compute, **Networking** (Tunnels…), Zero Trust… | Thêm domain (a), tunnel + route (mục 2) |
| **Domain** (bấm vào `thanhldt.site`) | Thanh trên có `thanhldt.site` *free*; đầu menu có **Back to Domains** | Overview, DNS, **SSL/TLS**, Security, Network, Rules… | Trạng thái Active (b.4), SSL (c), bản ghi DNS |

Từ cấp domain về cấp tài khoản: **Back to Domains**. Mục *Network* ở cấp domain là cài đặt mạng của domain, **không** phải nơi tạo tunnel.

**a. Thêm domain vào Cloudflare** (cấp tài khoản)

1. **Domains → Overview → Add domain** → **Connect an existing domain** (không chọn *Buy a new domain* / *Transfer a domain* — chuyển nơi đăng ký, có phí; *Domains → Registrations* chỉ dành cho domain mua tại Cloudflare nên trống là đúng).
2. *Connect your domain*: nhập `thanhldt.site`; *Additional configuration* (Search / Training / Agents = *Allow (do not block)*, *Personal Agents*, công tắc *Enable Bot Preference Sync* và *Share site and page insights*) để mặc định — chỉ ảnh hưởng bot, đổi sau được; *Import DNS records*: **Automatic** → **Continue**.
3. *Select a plan for thanhldt.site*: bấm **Select plan ở cột Free ($0)** — nút xanh nổi bật là của **Pro ($25/tháng)**, đừng bấm nhầm.
4. *Review your DNS records*: domain không dùng cho gì khác nên *0 DNS records in this zone*; bỏ qua 3 gợi ý (MX, `www`, bản ghi gốc), **không thêm bản ghi tay** (bản ghi của Plexo do route tunnel tự tạo) → **Continue to activation** → hộp *Add records later* → **Confirm** (zone Active nhờ nameserver, không cần bản ghi).
5. *Update your nameservers to activate Cloudflare*: Cloudflare cấp **2 nameserver** riêng cho tài khoản — hiện tại `nola.ns.cloudflare.com` và `tim.ns.cloudflare.com` (thêm lại domain sau khi xóa vẫn được cấp đúng cặp này; xem lại ở cấp domain → **DNS → Settings** → *Cloudflare Nameservers*). Mục *Delete your other nameservers* liệt kê NS đang có ở TENTEN. *Make sure DNSSEC is off*: `dig +short DS thanhldt.site` không trả gì là tắt. *Only allow Cloudflare IP addresses at your origin*: bỏ qua — server không mở port, mọi traffic đi qua tunnel. Để tab mở, sang TENTEN (b) rồi quay lại bấm **I updated my nameservers**.

**b. Đổi nameserver ở TENTEN**

1. `id.tenten.vn` → menu trái **Quản lý dịch vụ → Tên miền** → bánh răng ở cột *Thao tác* của `thanhldt.site` → **Cài đặt NS** (không phải *Cài đặt DNS* — mục đó sửa bản ghi trên máy chủ DNS của TENTEN).
2. Hộp *Cập nhật thông tin nameserver* (mặc định 2 ô NS1 / NS2, nút *THÊM NS* thêm ô, tối đa 13): NS1 = `nola.ns.cloudflare.com`, NS2 = `tim.ns.cloudflare.com`, không có ô thừa (NS mặc định trước đó của TENTEN là `tenten.ns1.vn` / `tenten.ns2.vn`) → nút cam **CẬP NHẬT**. Không bấm các nút *Cập nhật* màu xanh ở danh sách phía trên (chúng đặt NS về TENTEN / dịch vụ khác). Nếu TENTEN chặn vì tài khoản chưa **eKYC** thì xác thực trước.
3. Kiểm tra registry `.site` đã nhận NS mới (lần gần nhất: vài phút):
   ```bash
   dig NS thanhldt.site @ns01.trs-dns.com +norecurse +noall +authority
   ```
4. Cloudflare → **I updated my nameservers** → cấp domain → **Overview**: trong lúc chờ hiện *Waiting for your registrar to propagate your new nameservers* (nút **Check nameservers now**); khi xong đổi thành **Your domain is now protected by Cloudflare** (*DNS Setup: Full*, Cloudflare gửi email) — lần gần nhất ~10 phút sau khi đổi NS. Khi zone còn chờ, Cloudflare chưa proxy nên host của tunnel chưa truy cập được dù đã có bản ghi.

**c. Cấu hình SSL** (cấp domain; cả domain — đã làm thì môi trường sau không cần làm lại):

- **SSL/TLS → Overview** phải ghi *Current encryption mode: Full*. Nút **Configure** mở *Encryption mode and origin connection settings*: để mặc định **Automatic SSL/TLS (recommended)** (*Currently running: Full*) hoặc chọn **Full**; không đổi gì thì không bấm *Save*. Với tunnel, chế độ này gần như không ảnh hưởng: đoạn Cloudflare ↔ server do `cloudflared` mã hóa, giao thức tới origin là Service URL của route (`http://traefik:80`).
- **SSL/TLS → Edge Certificates**: chứng chỉ *Universal* `*.thanhldt.site, thanhldt.site` trạng thái **Active** (*Managed* — Cloudflare tự gia hạn, ngày *Expires on* chỉ là hạn của bản hiện tại). **Always Use HTTPS** phải **bật** (kiểm tra — domain thêm lại có thể giữ cài đặt cũ; chưa bật thì bật) — truy cập `http://` được chuyển sang `https://`, áp dụng cho mọi host của domain. Các mục khác (HSTS, Minimum TLS, Total TLS, ACM…) để nguyên.
- HTTPS chỉ ngừng khi domain hết hạn ở TENTEN (đang **tắt** tự động gia hạn — tự gia hạn trước *Ngày hết hạn*) hoặc nameserver không còn trỏ về Cloudflare.

> Máy trong LAN vẫn phân giải sai sau khi domain đã Active (ví dụ ra IP lạ / IPv6 `fd..`) là do cache DNS cũ: `resolvectl flush-caches`, hoặc chờ cache router hết hạn. Kiểm tra DNS công khai: `dig +short plexo-dev.thanhldt.site @1.1.1.1` (phải ra IP Cloudflare).

### 2. Cloudflare Tunnel (mỗi môi trường một tunnel)

Token của tunnel phải điền trước khi bật hạ tầng (cloudflared cần nó), còn route chỉ thêm được sau khi tunnel đã kết nối — nên làm xen kẽ Cloudflare ↔ server theo thứ tự (ví dụ prod; dev thay `prod` bằng `dev`):

1. **Cloudflare — tạo tunnel, lấy token** (cấp tài khoản; đang ở cấp domain thì **Back to Domains** trước): **Networking → Tunnels → Create Tunnel**, *Tunnel name* `plexo-prod` → **Create Tunnel**. Trang hiện *Tunnel ID*, *Operating System* → chọn **Docker**, ô *Run tunnel with Docker* và *Connection Status: No connection detected yet*. Nút copy cạnh ô lệnh copy **cả lệnh** `docker run …` — dán ra chỗ tạm (không phải chat / file trong repo), lấy phần sau `--token ` (chuỗi `eyJ...` tới hết dòng); **không** chạy lệnh `docker run` (container `cloudflared` của stack sẽ chạy nó). Nút *Continue* lúc này còn khóa — để tab mở, hoặc *Cancel* rồi quay lại sau (tunnel vẫn được giữ, mở lại trong *Networking → Tunnels*).
2. **Server — clone + `setup-stack.sh`** (mục 5): `bash scripts/setup-stack.sh prod` lần đầu cảnh báo *Cần nhập giá trị cho secret input* → dán token vào dòng `private.infrastructure.cloudflare.tunnel_token=` của `scripts/.secrets/prod.env` rồi chạy lại (script lưu token vào `scripts/.secrets/prod.env`).
3. **Server — bật hạ tầng** + tài khoản Postgres / Redis theo các bước script in ra (mục 5) → `cloudflared` kết nối: *Connection Status* báo **Tunnel connected successfully**, nút **Continue** mở.
4. **Cloudflare — thêm route**: **Continue** dẫn thẳng tới bước thêm route; hoặc *Networking → Tunnels* → mở tunnel (tab **Overview / Routes / Live logs**) → **Routes → Add route → Published application** (Cloudflare tự tạo bản ghi DNS). Tab *Routes* hiện sơ đồ và bảng *Order / Destination / Type / Service*. Hộp *Add a route* có 4 loại (*Published application*, *Private hostname*, *Private CIDR*, *Workers VPC*) — chọn **Published application**. Form *Add published application*: **Subdomain** (optional), **Domain** (chọn zone `thanhldt.site`), ô *Full hostname* tự ghép (trống subdomain thì là chính `thanhldt.site` — không dùng), **Path** (optional, để trống), **Service URL**; *Additional application settings* để mặc định → **Add route**. Subdomain chỉ một cấp (nhiều cấp cần Advanced Certificate Manager). Service URL phải có scheme:

| Tunnel | Subdomain | Domain | Path | Service URL | Full hostname |
|---|---|---|---|---|---|
| `plexo-dev` | `plexo-dev` | `thanhldt.site` | (trống) | `http://traefik:80` | `plexo-dev.thanhldt.site` |
| `plexo-dev` | `api-plexo-dev` | `thanhldt.site` | (trống) | `http://traefik:80` | `api-plexo-dev.thanhldt.site` |
| `plexo-prod` | `plexo` | `thanhldt.site` | (trống) | `http://traefik:80` | `plexo.thanhldt.site` |
| `plexo-prod` | `api-plexo` | `thanhldt.site` | (trống) | `http://traefik:80` | `api-plexo.thanhldt.site` |

Prod **không** có hậu tố môi trường (`plexo`, không phải `plexo-prod`); đối chiếu dòng *Full hostname* của form trước khi bấm *Add route* — phải khớp host mà image FE (`PROD_NEXT_PUBLIC_*` / `DEV_NEXT_PUBLIC_*`) và CORS / cookie của BE đang dùng, sai host thì trang mở được nhưng gọi API, đăng nhập, WebSocket lỗi.

`traefik` là tên service trong network của stack — cloudflared của stack nào chỉ thấy Traefik của stack đó. WebSocket (`wss://`) đi qua tunnel không cần cấu hình thêm.

- Domain phải đã được thêm vào Cloudflare (bước 1) **trước khi** thêm route: route tạo khi chưa có domain vẫn lưu được nhưng không có bản ghi DNS — xóa route rồi thêm lại; khi thêm đúng, Cloudflare báo *DNS record created* (CNAME `<host>` → `<tunnel-id>.cfargotunnel.com`, Proxied).
- **Kiểm tra** (sau bước 4): `https://plexo[-dev].thanhldt.site` và `https://api-plexo[-dev].thanhldt.site` trả **404 page not found** (của Traefik, khi chưa deploy service) là tunnel đã thông. Sau đó mới chạy `service/` rồi `ui/` (mục 5, *Phát hành*); khi đã chạy: `curl -s -o /dev/null -w '%{http_code}\n' https://plexo[-dev].thanhldt.site` ra `307` (FE chuyển hướng), API gốc `/` vẫn `404` (không có route) là bình thường.

### 3. GitHub: secrets và variables

Repo `plexo` (tài liệu + deploy) **public** ở tài khoản cá nhân `thanhldt060802`; 7 repo source code và thư viện `plexo-common-go` **private** trong organization `thanhldt-plexo`. Workflow không dùng GitHub Environments (private repo trên GitHub Free không cấu hình được); giá trị theo môi trường phân biệt bằng tiền tố `DEV_` / `PROD_`.

Đặt tại **Settings → Secrets and variables → Actions** của từng repo source code (tab *Secrets* / *Variables*). Chỉ giá trị cho quyền truy cập (token, key, mật khẩu) mới là secret; giá trị chỉ để nhận diện (username, chat ID, App ID…) là variable — secret bị che thành `***` ở mọi chỗ trong log. Tên không được bắt đầu bằng `GITHUB_`. Organization dùng gói Team trở lên thì có thể đặt một lần ở cấp organization — GitHub Free không cho private repo đọc secrets / variables cấp organization.

| Loại | Tên | Giá trị | Repo |
|---|---|---|---|
| Variable | `DOCKERHUB_USERNAME` | Tài khoản Docker Hub (`thanhldt060802`) | 7 repo |
| Secret | `DOCKERHUB_TOKEN` | Access token Docker Hub (quyền Read & Write) | 7 repo |
| Variable | `TELEGRAM_BOT_CHAT_ID` | Chat nhận thông báo | 7 repo + `plexo-common-go` |
| Secret | `TELEGRAM_BOT_TOKEN` | Token bot Telegram | 7 repo + `plexo-common-go` |
| Variable | `DEV_DEPLOY_DIR` | `/srv/plexo/dev` | 7 repo |
| Variable | `GHAPP_PLEXO_CI_APP_ID` | App ID của GitHub App `plexo-ci` (xem dưới) | 5 repo BE |
| Secret | `GHAPP_PLEXO_CI_PRIVATE_KEY` | Nội dung file private key (`.pem`) của GitHub App `plexo-ci` | 5 repo BE |
| Variable | `DEV_NEXT_PUBLIC_ADMIN_API_URL` | `https://api-plexo-dev.thanhldt.site/admin/v1` | `plexo-main-ui`, `plexo-caro-game-ui` |
| Variable | `PROD_NEXT_PUBLIC_ADMIN_API_URL` | `https://api-plexo.thanhldt.site/admin/v1` | `plexo-main-ui`, `plexo-caro-game-ui` |
| Variable | `DEV_NEXT_PUBLIC_WALLET_API_URL` | `https://api-plexo-dev.thanhldt.site/wallet/v1` | `plexo-main-ui`, `plexo-caro-game-ui` |
| Variable | `PROD_NEXT_PUBLIC_WALLET_API_URL` | `https://api-plexo.thanhldt.site/wallet/v1` | `plexo-main-ui`, `plexo-caro-game-ui` |
| Variable | `DEV_NEXT_PUBLIC_GIFT_API_URL` | `https://api-plexo-dev.thanhldt.site/gift/v1` | `plexo-main-ui` |
| Variable | `PROD_NEXT_PUBLIC_GIFT_API_URL` | `https://api-plexo.thanhldt.site/gift/v1` | `plexo-main-ui` |
| Variable | `DEV_NEXT_PUBLIC_CARO_GAME_API_URL` | `https://api-plexo-dev.thanhldt.site/caro-game/v1` | `plexo-caro-game-ui` |
| Variable | `PROD_NEXT_PUBLIC_CARO_GAME_API_URL` | `https://api-plexo.thanhldt.site/caro-game/v1` | `plexo-caro-game-ui` |
| Variable | `DEV_NEXT_PUBLIC_CARO_GAME_WS_URL` | `wss://api-plexo-dev.thanhldt.site/caro-game/v1/ws` | `plexo-caro-game-ui` |
| Variable | `PROD_NEXT_PUBLIC_CARO_GAME_WS_URL` | `wss://api-plexo.thanhldt.site/caro-game/v1/ws` | `plexo-caro-game-ui` |
| Variable | `DEV_NEXT_PUBLIC_PLEXO_UI_URL` | `https://plexo-dev.thanhldt.site` | `plexo-caro-game-ui` |
| Variable | `PROD_NEXT_PUBLIC_PLEXO_UI_URL` | `https://plexo.thanhldt.site` | `plexo-caro-game-ui` |

- Build develop dùng biến `DEV_*`, build tag `v*` dùng `PROD_*`. Thiếu biến `NEXT_PUBLIC_*` nào thì bước build image FE báo lỗi (không build ra image thiếu URL).
- **Docker Hub**: mỗi repo source code một repository cùng tên (`plexo-admin-service`, `plexo-caro-game-service`, `plexo-notification-service`, `plexo-wallet-service`, `plexo-gift-service`, `plexo-main-ui`, `plexo-caro-game-ui`).
- **GitHub App `plexo-ci`** — để CI của repo BE tải module private `plexo-common-go` (token ngắn hạn mỗi job, không phải gia hạn như PAT):
  1. Organization `thanhldt-plexo` → **Settings → Developer settings → GitHub Apps → New GitHub App**: tên `plexo-ci`, Homepage URL bất kỳ (ví dụ URL của organization), **bỏ chọn Webhook → Active**; *Repository permissions*: **Contents → Read-only** (Metadata tự là Read-only), không cấp quyền nào khác; *Where can this GitHub App be installed*: **Only on this account** → **Create GitHub App**.
  2. Trang của app: ghi lại **App ID**; **Generate a private key** → tải file `.pem` (giữ riêng, không commit, không gửi qua chat).
  3. **Install App** → organization `thanhldt-plexo` → **Only select repositories** → chọn `plexo-common-go` → **Install**.
     Không thấy organization ở bước này → app đã bị tạo dưới tài khoản cá nhân: trang app → **Advanced → Transfer ownership of this GitHub App** → `thanhldt-plexo` (giữ nguyên App ID và key), rồi cài lại. Không chuyển app sang public (*Any account*).
  4. Ở 5 repo BE: variable `GHAPP_PLEXO_CI_APP_ID` = App ID, secret `GHAPP_PLEXO_CI_PRIVATE_KEY` = toàn bộ nội dung file `.pem`.
  - Workflow lấy token bằng `actions/create-github-app-token` (giới hạn `repositories: plexo-common-go`) cho `go mod download` và truyền vào Docker build qua BuildKit secret `github_token`. Đổi key: tạo key mới trên trang app, cập nhật secret, xóa key cũ.
- **Repo `plexo-common-go`**: chỉ dùng `main` + tag `v*`, CI kiểm tra code (không build image); secret `TELEGRAM_BOT_TOKEN` + variable `TELEGRAM_BOT_CHAT_ID` cho thông báo commit.
- **Nhánh**: tạo `develop` từ `main` ở mọi repo source code (repo mới: tạo `develop` ngay khi khởi tạo; chỉ push sau khi server đã có cấu hình của service — thứ tự ở D-059) sau khi server dev đã sẵn sàng (push `develop` là deploy ngay).

### 4. Self-hosted runner

Runner `homelab-server-01` đăng ký ở **cấp organization** (Settings → Actions → Runners), có **custom label `homelab-server-01`** (workflow chọn bằng `runs-on: [self-hosted, homelab-server-01]`) và runner group cho phép các repo Plexo dùng.

- Cài thành service systemd để tự chạy khi boot: trong thư mục runner `sudo ./svc.sh install <user-runner> && sudo ./svc.sh start` (kiểm tra: `systemctl list-units 'actions.runner.*'`).
- User chạy runner phải dùng được Docker (`sudo usermod -aG docker <user>`) và có quyền đọc / ghi `/srv/plexo/dev`. Nếu repository Docker Hub để private: `docker login` một lần trên server bằng user đó.

### 5. Server: một bản clone repo `plexo` cho mỗi môi trường

Thư mục `/srv/plexo` thuộc user chạy runner; clone **bằng chính user đó** (không `sudo`) để job deploy ghi được vào bản clone:

```bash
sudo mkdir -p /srv/plexo && sudo chown -R <user-runner> /srv/plexo
git clone https://github.com/thanhldt060802/plexo.git /srv/plexo/dev
git clone https://github.com/thanhldt060802/plexo.git /srv/plexo/prod
```

**Thiết lập stack** — hai phần: `scripts/setup-stack.sh` chỉ **sinh file** (không chạy gì, không cần Docker), rồi các `setup.sh` của hạ tầng **tạo tài khoản** trong container đang chạy. Tất cả **chạy lại bao nhiêu lần cũng được**: `setup-stack.sh` lần nào chạy cũng **như lần đầu** — chỉ khác là đã có file lưu secret; `setup.sh` chỉ tạo tài khoản còn thiếu. Script **không tự đoán giá trị nào**: mọi thứ lấy từ file mẫu `*.example`, danh sách placeholder `scripts/placeholders.reqvar` và file lưu secret. `setup-stack.sh` cần `python3` (có sẵn trên Ubuntu); `setup.sh` cần thêm Docker có plugin `docker compose` v2, dùng được bằng user đang chạy (thiếu thì dừng và báo rõ).

```bash
cd /srv/plexo/prod                       # dev: /srv/plexo/dev và thay prod bằng dev
bash scripts/setup-stack.sh prod         # lần đầu: cảnh báo secret input → nhập vào scripts/.secrets/prod.env rồi chạy lại
bash scripts/start-stack.sh prod --pull  # = 4 bước setup-stack in ra (dưới đây), theo đúng thứ tự
```

`start-stack.sh` làm đúng các bước *Tiếp theo* mà `setup-stack.sh` in ra — chạy tay từng bước cũng được:

```bash
(cd infrastructure && docker compose --profile server up -d)
bash infrastructure/postgres/setup.sh prod && bash infrastructure/redis/setup.sh prod
(cd service && docker compose pull && docker compose up -d)
(cd ui && docker compose pull && docker compose up -d)
```

Mỗi lần chạy, `setup-stack.sh`:

1. Đọc `scripts/placeholders.reqvar` (mục 4) rồi cập nhật file lưu `scripts/.secrets/<env>.env` theo các secret của môi trường đó: khóa đã có **giữ giá trị**; khóa mới thì sinh (loại `gen`) hoặc tạo **rỗng** chờ nhập (loại `input`); khóa không còn khai báo thì **bỏ**. In ra các khóa thêm (`+ tên=giá trị`) / bỏ (`- tên=giá trị cũ`) — lần đầu là toàn bộ secret; không có gì thì `không thay đổi`.
2. Xóa rồi tạo lại mọi file cấu hình (mục 1) và file tài khoản hạ tầng (mục 2) từ file mẫu: placeholder `{<tên>}` có trong file lưu được thay bằng giá trị, còn lại giữ nguyên; không in đường dẫn file.
3. Secret `input` còn rỗng → cảnh báo **nhập giá trị vào chính file lưu** rồi chạy lại `setup-stack.sh`.
4. In các bước tiếp theo như khối lệnh trên (local: chỉ Postgres / Redis, rồi `go run` / `pnpm dev`) — còn cảnh báo thì kèm ghi chú **chỉ chạy sau khi đã xử lý hết cảnh báo**.

Secret được in ra màn hình (lúc tạo / bỏ) — giá trị luôn tra lại được trong file lưu.

**1. Cấu hình** — mỗi lần chạy **xóa rồi tạo lại hoàn toàn** từ file mẫu của đúng môi trường + file lưu, không đọc file cũ. Container đang chạy vẫn dùng cấu hình cũ cho tới khi developer chạy lại tầng đó (`docker compose up -d` / restart) — chạy bước nào là do developer biết đã đổi gì:

| File tạo ra | File mẫu | Nội dung |
|---|---|---|
| `infrastructure/.env` | `infrastructure/.env.<env>.example` | `STACK_NAME`, port Postgres / Redis, mật khẩu `postgres`, `CLOUDFLARE_TUNNEL_TOKEN` |
| `service/.env` | `service/.env.<env>.example` | `STACK_NAME`, `PLEXO_<REPO>_IMAGE_TAG` của từng BE, `API_DOMAIN` |
| `ui/.env` | `ui/.env.<env>.example` | `STACK_NAME`, `PLEXO_<REPO>_IMAGE_TAG` của từng FE, `WEB_DOMAIN`, `SESSION_COOKIE_NAME` |
| `service/<repo>/config/config.json` | `config.json.<env>.example` của **mọi** service | Cấu hình service |
| Local: `src/<repo>/config/config.json`, `src/<repo>/.env` | `config.json.example` (BE), `.env.example` (FE) của mọi repo trong `src/` | Cấu hình chạy local |

Giá trị theo môi trường (domain, port, cookie, tag…) nằm sẵn trong file mẫu của môi trường đó; muốn đổi thì sửa file mẫu. Placeholder trong file mẫu được điền theo mục 4. Placeholder `input` (token tunnel) **không bao giờ được hỏi**: nhập vào file lưu (không phải file sinh ra), rồi chạy lại để các file nhận giá trị.

Giá trị **sửa tay** trong file sinh ra (ví dụ ghim `*_IMAGE_TAG` để rollback) **bị ghi đè** mỗi lần chạy: cần giữ thì tự sao lưu trước (`cp service/.env service/.env.bk`), chạy script, rồi chỉnh tay lại trước khi chạy `infrastructure` / `service` / `ui`. File cấu hình đổi thì `docker compose up -d` lại tầng đó để container nhận cấu hình mới (`config.json` của BE: restart service).

**2. File tài khoản hạ tầng** — `setup-stack.sh` **luôn sinh lại** file đích từ file mẫu (commit), điền placeholder `{…}` bằng giá trị trong `scripts/.secrets/<env>.env`:

| File mẫu (commit) | File sinh ra (không commit) | Nội dung |
|---|---|---|
| `infrastructure/redis/users.acl.example` | `users.acl` (quyền `644`, Redis đọc lúc khởi động) | `user default off` + ACL user dùng chung `user_plexo` |
| `infrastructure/postgres/init-database-with-account.sql.example` | `init-database-with-account.sql` (`600`) | Mỗi service: user Postgres (mật khẩu = placeholder `database.password` của service) rồi database (owner là user đó, `REVOKE ALL FROM PUBLIC`) |

File mẫu là **nguồn sự thật** về tài khoản hạ tầng: thêm user / database / ACL user là sửa file mẫu (mỗi file có hướng dẫn ở đầu), không sửa file sinh ra. Tên user / database / placeholder phải khớp khối `database` / `redis` trong `config.json.<env>.example` của service.

**3. Tạo tài khoản** (sau khi bật hạ tầng):

- `bash infrastructure/postgres/setup.sh <env>` — chạy `init-database-with-account.sql` bằng superuser trong container Postgres: chỉ tạo user / database **chưa có** (không đổi mật khẩu, không xóa); cuối cùng thử đăng nhập superuser và từng user vào database của nó bằng mật khẩu trong file lưu, báo lỗi nếu không khớp.
- `bash infrastructure/redis/setup.sh <env>` — restart redis để nạp `users.acl` (mỗi lần chạy; dữ liệu giữ nhờ AOF), rồi thử `AUTH` từng ACL user.
- Hai script dừng nếu env không khớp `STACK_NAME` trong `infrastructure/.env` (một bản clone = một môi trường) hoặc container chưa chạy.

**4. Khai báo secret và file lưu.** Mọi secret khai báo trong `scripts/placeholders.reqvar` — mỗi dòng `<tên> <loại> [<môi trường>]`:

```
private.infrastructure.postgres.password                         gen
private.infrastructure.cloudflare.tunnel_token                   input   dev,prod
private.service.plexo-admin-service.seed.dev_users.0.password    gen:8   local,dev
```

- **Tên**: `<phạm vi>.<tầng>.<…>` — phạm vi `shared` (nhiều nơi dùng chung **một** giá trị, ví dụ mật khẩu Redis `user_plexo`) hoặc `private` (một chủ sở hữu); tầng `infrastructure` / `service` / `ui`. Đây là quy ước để biết secret dùng ở đâu, phạm vi thế nào — script chỉ kiểm tra định dạng, không kiểm tra nơi dùng. Quy ước thêm: `private.service.<repo>.*` cho secret của một service, mật khẩu khối `database` / `redis` kết thúc bằng `.<username>.password`.
- **Loại**: `gen` sinh ngẫu nhiên 24 byte (hex); `gen:<n>` sinh `n` byte (mật khẩu seed ngắn cho dễ gõ); `input` người dùng tự nhập vào file lưu, không bao giờ tự sinh (còn rỗng thì script cảnh báo).
- **Môi trường**: `local`, `dev`, `prod` phân cách dấu phẩy; bỏ trống = mọi môi trường. Secret không thuộc môi trường đang chạy thì không có trong file lưu của môi trường đó (local không có token tunnel, prod không có mật khẩu seed).
- **Khóa API nội bộ** ([`architecture.md` mục 12](architecture.md#12-xác-thực)): mỗi cặp bên gọi → bên nhận một secret `shared.service.internal.<gọi>.<nhận>.api_key` (`gen`), dùng ở hai file mẫu — bên nhận `internal.api_keys.<gọi>`, bên gọi `services.<nhận>.api_key`. Các cặp hiện có: `gift.wallet`, `caro.wallet`, `gift.caro`, `caro.admin` (PH-04: caro tra tên User qua `GET /admin/internal/v1/users`; `plexo-admin-service` có `internal_http` cổng 8080). Thêm cặp mới: thêm dòng vào `placeholders.reqvar` và sửa cả hai file mẫu trong cùng thay đổi, rồi làm việc trên server theo thứ tự D-059 trước khi merge code service dùng khóa.

File lưu `scripts/.secrets/<env>.env` (quyền `600`, không commit), **khóa là tên secret**:

- Là **nguồn duy nhất** của giá trị secret; khóa = đúng các secret của môi trường đó trong `placeholders.reqvar` — **không phụ thuộc file mẫu**. Sửa secret (kể cả `input`) là sửa ở đây rồi chạy lại script. Đổi mật khẩu ở đây **không** đổi mật khẩu của tài khoản đã có trong Postgres / Redis (`setup.sh` không sửa tài khoản đã có, sẽ báo không đăng nhập được).
- **Sinh file từ file mẫu**: chuỗi `{<tên>}` ở bất kỳ đâu trong file mẫu (`.env`, `config.json`, `users.acl.example`, `.sql.example`) mà **có trong file lưu** được thay bằng giá trị; chuỗi `{…}` khác — kể cả `{private.…}` không khai báo — **giữ nguyên** (dùng được làm giá trị thật).
- **Đổi tên / bỏ secret** trong `placeholders.reqvar` = bỏ khóa cũ (in `- tên=giá trị cũ`) + thêm khóa mới với giá trị **mới**: muốn giữ giá trị cũ (ví dụ mật khẩu của tài khoản đã có) thì chép giá trị cũ vào khóa mới trong file lưu rồi chạy lại. File mẫu còn dùng tên đã bỏ thì chuỗi `{tên}` được giữ nguyên trong file sinh ra.
- **Cập nhật config theo file mẫu mới** (thêm / bớt khối, đổi giá trị): `git pull` rồi chạy lại script — mọi file tự sinh lại, secret cũ giữ nguyên, secret mới được sinh; rồi `docker compose up -d` lại tầng có file đổi (`config.json` của BE: restart service).
- **Sao lưu file lưu cùng dữ liệu stack**: mất cả file lưu lẫn `.env` / config thì không khôi phục được mật khẩu của tài khoản đã có.

Giá trị theo môi trường (đặt trong file mẫu):

| | `dev` | `prod` |
|---|---|---|
| `STACK_NAME` | `plexo-dev` | `plexo-prod` |
| FE / API | `plexo-dev.thanhldt.site` / `api-plexo-dev.thanhldt.site` | `plexo.thanhldt.site` / `api-plexo.thanhldt.site` |
| Cookie phiên | `plexo_dev_session` | `plexo_session` |
| Postgres / Redis (127.0.0.1) | `5433` / `6380` | `5432` / `6379` |
| `*_IMAGE_TAG` | `develop-latest` | `latest` |
| Tài khoản seed | `player1`, `player2` | Không có |

- Cần dùng secret (ví dụ `admin_api_key` — header `X-Admin-Key`, mật khẩu `player1` / `player2`) thì tra trong `scripts/.secrets/<env>.env`.
- **Thêm service mới** (có database / Redis): thêm `service/<repo>/config/config.json.<env>.example` (khối `database` theo quy ước `plexo_<service>` / `user_plexo_<service>`, `redis.username = user_plexo` với mật khẩu `{shared.service.redis.user_plexo.password}`), khai báo placeholder mới trong `scripts/placeholders.reqvar`, thêm khối compose trong `service/` và biến `PLEXO_<REPO>_IMAGE_TAG` trong `service/.env.<env>.example`, thêm user / database vào `infrastructure/postgres/*.sql.example` (và ACL user vào `users.acl.example` nếu dùng user Redis riêng), rồi chạy lại `bash scripts/setup-stack.sh <env>` và hai `setup.sh` → có config, user và database mới; sau đó deploy service. Trên server: `git pull` rồi chạy đúng các lệnh đó (mọi file tự sinh lại, secret cũ giữ nguyên, secret mới được sinh).
- Muốn tạo lại từ đầu cho stack chưa có dữ liệu: dừng hạ tầng, xóa `scripts/.secrets/<env>.env` (và các file trên), `infrastructure/postgres/data`, `infrastructure/redis/data`, rồi chạy lại từ `setup-stack.sh`.
- Đổi token tunnel về sau: sửa `private.infrastructure.cloudflare.tunnel_token` trong `scripts/.secrets/<env>.env`, chạy lại script rồi `docker compose --profile server up -d`.

**Chạy hạ tầng của stack** (Postgres, Redis, Traefik, cloudflared) là bước `docker compose --profile server up -d` ở trên — tunnel trên Cloudflare chuyển sang **Healthy**. Service do CI deploy: stack dev tự cập nhật sau mỗi push `develop`; stack prod chạy `docker compose pull && docker compose up -d` trong `service/` rồi `ui/` sau khi đã có tag version (xem *Phát hành*).

## Phát hành

Lệnh build / deploy một repo. Phát hành **nhiều repo** lên prod (bộ phiên bản, thứ tự deploy, migration an toàn, checklist, ghi chú phát hành): [`release.md`](release.md). Thao tác quản trị và xử lý sự cố nghiệp vụ: [`operations.md`](operations.md).

1. Làm việc trên `develop`: mỗi push tự build image `:develop-latest` / `:develop-<sha>` và deploy lên dev (Telegram báo kết quả) → kiểm thử trên `plexo-dev.thanhldt.site`.
2. Pull request `develop` → `main` ở các repo thay đổi; CI chạy trên PR.
3. Merge rồi tạo tag version trên `main` (chọn PATCH / MINOR / MAJOR theo [`architecture.md`](architecture.md) mục 10 — *Đánh version*):

   ```bash
   git checkout main && git pull
   git tag v1.0.2 && git push origin tag v1.0.2
   ```

   CI build image `:v1.0.2`, `:latest`, `:<sha>` với cấu hình prod; Telegram báo image sẵn sàng. Chờ build xong rồi mới pull trên server.
4. Trên server prod (`*_IMAGE_TAG=latest`, hoặc ghim từng ứng dụng, ví dụ `PLEXO_ADMIN_SERVICE_IMAGE_TAG=v1.0.2` trong `service/.env` / `ui/.env`), BE trước rồi FE:

   ```bash
   cd /srv/plexo/prod/service && docker compose pull && docker compose up -d
   cd /srv/plexo/prod/ui && docker compose pull && docker compose up -d
   ```

   Chỉ phát hành một repo: `docker compose pull <service> && docker compose up -d <service>` trong thư mục tương ứng.

**Rollback / ghim phiên bản**: đặt `<TÊN>_IMAGE_TAG` của ứng dụng cần đổi trong `service/.env` / `ui/.env` về phiên bản trước (ví dụ `PLEXO_ADMIN_SERVICE_IMAGE_TAG=v1.0.1`, hoặc `develop-<sha>` ở dev) rồi `docker compose pull <tên> && docker compose up -d <tên>` (`<tên>` = service compose, ví dụ `plexo-admin-service`); các ứng dụng khác giữ nguyên. Ở dev, ứng dụng đang ghim tag khác `develop-latest` thì push `develop` vẫn build image nhưng **không** đổi phiên bản đang chạy — đặt lại `develop-latest` khi muốn nhận bản mới. Chạy lại `setup-stack.sh` sẽ đưa tag về giá trị của file mẫu (báo `~ …_IMAGE_TAG`) — cần giữ bản ghim thì sao lưu `.bk` và chỉnh lại như mục *Thiết lập stack*.

## Vận hành

- Ba compose project mỗi stack: `infrastructure/` (`<STACK_NAME>-infrastructure`), `service/` (`<STACK_NAME>-service`, BE), `ui/` (`<STACK_NAME>-ui`, FE) — cùng network `<STACK_NAME>`; chạy theo thứ tự infrastructure → service → ui. Xem theo project: `docker compose ls`, `docker compose -p <project> ps -a`.
- Mọi container đặt `restart: unless-stopped`: reboot server thì Docker (bật `systemctl enable docker`) tự chạy lại; service BE có thể khởi động lại vài lần tới khi Postgres sẵn sàng.
- **Chạy / tắt / gỡ cả stack bằng một lệnh** (từ gốc bản clone, sau `setup-stack.sh`; local xem [`development.md`](development.md) mục 1 — chỉ Postgres / Redis):

  | Lệnh | Làm gì |
  |---|---|
  | `bash scripts/start-stack.sh <env> [--pull]` | `infrastructure` (`--profile server`) → hai `setup.sh` → `service` → `ui`. Mặc định **không pull**: chạy đúng image đang có theo `*_IMAGE_TAG` (chưa có thì compose tự kéo) — tránh tự nâng phiên bản ở prod ngoài quy trình *Phát hành*; `--pull` kéo bản mới của image service / ui. Image hạ tầng không tự pull. Chạy lại bao nhiêu lần cũng được; `setup.sh` của Redis restart redis mỗi lần (dữ liệu giữ nhờ AOF). |
  | `bash scripts/stop-stack.sh <env>` | `docker compose stop` theo thứ tự `ui` → `service` → `infrastructure`; container giữ nguyên. |
  | `bash scripts/down-stack.sh <env>` (prod: thêm `--yes`) | `docker compose down` theo thứ tự `ui` → `service` → `infrastructure` (kèm profile — không sót Traefik / cloudflared). Chỉ gỡ container / network: **dữ liệu giữ nguyên** (`infrastructure/*/data`, `service/*/tmp`, `scripts/.secrets`); xóa dữ liệu theo *Thiết lập stack* (tạo lại từ đầu). Prod thiếu `--yes` thì dừng và giải thích. |

  Ba script kiểm tra env khớp `STACK_NAME` của bản clone và mọi tầng đã có `.env`, không hỏi tương tác; tầng nào lỗi thì dừng ngay.
- **Log**:
  - Container (stdout): `docker compose logs -f <tên>` trong `service/` hoặc `ui/`. Mọi container giới hạn **10 MB × 3 file** (khối `x-logging` trong ba file compose) — chỉ giữ log gần nhất, không để truy vết xa.
  - File log BE: `service/<service>/tmp/` (mount `/app/tmp`), xoay vòng theo ngày `console-<yyyy-MM-dd>.log` (`log.rotate`: `daily` / `hourly`), trong ngày vượt `log.max_size_mb` (100) thì sang phần `console-<ngày>.1.log`, `.2.log`… Đổi kiểu xoay vòng / dung lượng trong `config.json.<env>.example` của service rồi `setup-stack.sh` + restart service.
  - **Dọn file log** — service không tự xóa: `bash scripts/clean-logs.sh <env> [--days N]` xóa file `*.log` không ghi thêm quá N ngày (mặc định **14**) trong từng BE đang chạy (chạy `find` trong container vì file thuộc root) và in file đã xóa. Chạy tự động hằng tuần bằng cron — xem [Cron](#cron).
- Dữ liệu Postgres / Redis của stack nằm trong `infrastructure/postgres/data`, `infrastructure/redis/data` của bản clone đó; secret của stack nằm trong `scripts/.secrets/<env>.env` — sao lưu cùng nhau (chuyển server: [Chuyển sang server mới](#chuyển-sang-server-mới)).
- Cập nhật cấu hình compose: `git pull` trong bản clone rồi `docker compose up -d` lại.
- Kiểm tra nhanh: `https://api-<app>[-<env>].thanhldt.site/<service>/health` của từng BE.
- **API doc**: API công khai xem qua Traefik — `https://api-<app>[-<env>].thanhldt.site/<service>/docs`. **API nội bộ** (cổng 8080, base `/<service>/internal`) không có route Traefik và không publish cổng ra host — cố ý, không mở ra internet. Xem trên server:
  - Đặc tả: `docker exec <STACK_NAME>-<repo> wget -qO- http://localhost:8080/<service>/internal/openapi.yaml` (ví dụ `docker exec plexo-dev-plexo-caro-game-service wget -qO- http://localhost:8080/caro-game/internal/openapi.yaml`; image BE là Alpine, có `wget`).
  - Giao diện doc từ máy mình qua SSH tunnel: trên server lấy IP container trong network stack `docker inspect -f '{{(index .NetworkSettings.Networks "plexo-dev").IPAddress}}' plexo-dev-plexo-caro-game-service`, rồi trên máy mình `ssh -N -L 18103:<IP>:8080 <user>@<server>` và mở `http://localhost:18103/caro-game/internal/docs` (đóng tunnel khi xong). IP container đổi sau mỗi lần tạo lại container → lấy lại khi cần.
  - Gọi thử: khóa nằm trong `service/<repo>/config/config.json` của service nhận (`internal.api_keys.<bên gọi>`), lấy trực tiếp trên server, không chép ra ngoài.

## Cron

Việc định kỳ trên server (dev / prod). **Mọi cron của Plexo đặt trong crontab của root** — một chỗ duy nhất để quản lý, không rải theo user; root gọi được docker và đọc được bản clone.

- Sửa: `sudo crontab -e`; xem: `sudo crontab -l`.
- Lệnh luôn `cd /srv/plexo/<env> && bash scripts/<script>.sh <env> …` — script nằm trong repo, cập nhật theo `git pull`, không viết logic thẳng vào crontab.
- Output ghi vào `/var/log/plexo-<env>-<việc>.log` (`>> … 2>&1`), **không ghi vào bản clone** (file thuộc root nằm giữa thư mục của user chạy stack, `git status` báo file lạ). Xem: `sudo tail -n 50 /var/log/plexo-<env>-<việc>.log`.
- Dev và prod lệch giờ nhau để không chạy cùng lúc trên cùng server.

| Việc | Script | Lịch (dev / prod) | Log |
|---|---|---|---|
| Dọn file log BE cũ (giữ 14 ngày) — [Log](#vận-hành) | `scripts/clean-logs.sh <env>` | Chủ nhật 3:00 / 3:30 | `plexo-<env>-clean-logs.log` |

Crontab root đầy đủ (chỉ giữ dòng của môi trường có trên server đó):

```
0 3 * * 0 cd /srv/plexo/dev && bash scripts/clean-logs.sh dev >> /var/log/plexo-dev-clean-logs.log 2>&1
30 3 * * 0 cd /srv/plexo/prod && bash scripts/clean-logs.sh prod >> /var/log/plexo-prod-clean-logs.log 2>&1
```

**Thêm cron mới**: script trong `scripts/` nhận `<env>`, chặn `local`, không hỏi tương tác, in rõ đã làm gì (mẫu: `clean-logs.sh`); thêm một dòng vào bảng và khối crontab trên trong cùng thay đổi; mục *Server* của báo cáo ghi lệnh `sudo crontab -e` cần thêm / sửa ở từng môi trường. Đổi lịch / bỏ cron cũng sửa ở đây trước.

## Chuyển sang server mới

Trạng thái của một stack chỉ gồm 3 thứ — mọi file khác (`.env`, `config.json`, `users.acl`, `infrastructure/postgres/*.sql`) script tạo lại được từ file mẫu + file lưu secret (kể cả token tunnel):

| Mang theo | Nội dung |
|---|---|
| `infrastructure/postgres/data` | Dữ liệu Postgres (User, trận đấu…) và tài khoản Postgres |
| `infrastructure/redis/data` | Dữ liệu Redis (phiên đăng nhập, trận đang chơi) |
| `scripts/.secrets/<env>.env` | Secret của stack — thiếu file này script sinh mật khẩu mới, không khớp tài khoản trong dữ liệu |

Làm cho từng môi trường (ví dụ `dev`; prod thay `dev` bằng `prod`):

1. **Chuẩn bị server mới** như *Thiết lập lần đầu*: swap khoảng 2 GB (tránh OOM khi chạy hai stack và lúc deploy — xem dưới), Docker (`systemctl enable docker`), `git`, `python3`, user chạy stack trong group `docker`, `docker login` nếu repository Docker Hub private; stack dev cài thêm self-hosted runner (mục 4) — label `homelab-server-01` chỉ nên có trên **một** runner, gỡ runner ở server cũ.
2. **Clone** bản clone mới như mục 5 (`/srv/plexo/dev`, bằng user chạy runner) — **chưa chạy** `setup-stack.sh`.
3. **Dừng stack cũ** để dữ liệu không đổi giữa chừng (Postgres đang chạy mà chép thì dữ liệu có thể hỏng):

   ```bash
   cd /srv/plexo/dev && bash scripts/down-stack.sh dev      # prod: bash scripts/down-stack.sh prod --yes
   ```

   Từ lúc này tới khi server mới chạy, môi trường không truy cập được. Dừng cả cloudflared cũ (đã gỡ ở lệnh trên) là bắt buộc: hai server cùng token tunnel thì Cloudflare chia traffic cho cả hai.
4. **Đóng gói và chép sang** (thư mục dữ liệu thuộc user của container nên cần `sudo`, giữ nguyên owner / quyền bằng `-p` và `--numeric-owner`):

   ```bash
   # server cũ
   cd /srv/plexo/dev && sudo tar --numeric-owner -czpf ~/plexo-dev-backup.tar.gz infrastructure/postgres/data infrastructure/redis/data scripts/.secrets/dev.env
   # server mới (sau khi chép file sang, ví dụ scp)
   cd /srv/plexo/dev && sudo tar --numeric-owner -xzpf ~/plexo-dev-backup.tar.gz && sudo chown -R "$USER" scripts/.secrets
   ```

   File backup chứa secret và dữ liệu người dùng: xóa khỏi cả hai server sau khi xong.
5. **Thiết lập và chạy** trên server mới theo mục 5: `bash scripts/setup-stack.sh dev` (token tunnel đã có trong file lưu, không phải điền lại), rồi `bash scripts/start-stack.sh dev` — `infrastructure` (`--profile server`), hai `setup.sh` (tài khoản đã có trong dữ liệu được giữ, bước kiểm tra phải đăng nhập được), rồi `service` → `ui`. Chép các dòng cron Plexo (`sudo crontab -l` ở server cũ) vào `sudo crontab -e` ở server mới — xem [Cron](#cron); xóa ở server cũ.
6. **Kiểm tra**: tunnel trên Cloudflare **Healthy** (chỉ 1 connector, của server mới), `/<service>/health` của từng BE, đăng nhập bằng tài khoản cũ được. Ổn định rồi mới xóa bản clone và dữ liệu ở server cũ.

**Swap** (server hiện tại `homelab-server-01` đã có `/swapfile` 2 GB) — kiểm tra `swapon --show`; chưa có thì:

```bash
sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile
sudo mkswap /swapfile && sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
echo 'vm.swappiness=10' | sudo tee /etc/sysctl.d/99-swappiness.conf && sudo sysctl --system
swapon --show && free -h
```
