# Kiến trúc và quy ước Plexo

Tài liệu chung của hệ sinh thái Plexo: kiến trúc tổng thể (phần A) và **mọi quy ước đã thống nhất** khi viết code / triển khai (phần B). Chi tiết riêng của từng repo: [`docs/repositories/`](repositories/). Chạy local: [`development.md`](development.md). Triển khai: [`deployment.md`](deployment.md).

> Phần B là nguồn duy nhất của quy ước. Chốt quy ước mới → ghi vào đây (cùng commit với thay đổi).

---

# A. Kiến trúc

## 1. Thành phần

| Repository | Loại | Trách nhiệm | Route (prod) | Tài liệu |
|---|---|---|---|---|
| `plexo` | Tài liệu / DevOps | Tài liệu chung, docker-compose hạ tầng (`infrastructure/`) và deploy: BE (`service/`), FE (`ui/`) | — | [deployment](deployment.md) |
| `plexo-common-go` | Thư viện Go | Code hạ tầng dùng chung cho mọi BE (cấu hình, HTTP server, lỗi, xác thực, Postgres / Redis, repository generic, WebSocket) | — | [plexo-common-go](repositories/plexo-common-go.md) |
| `plexo-admin-service` | BE (Go) | Nguồn sự thật duy nhất về User; đăng ký / đăng nhập / đăng xuất / verify; danh sách ứng dụng mở rộng | `api-plexo.thanhldt.site/admin/v1` | [plexo-admin-service](repositories/plexo-admin-service.md) |
| `plexo-caro-game-service` | BE (Go) | Game Caro: tham chiếu User, engine trận đấu, bot, phòng chờ, WebSocket, lịch sử, thống kê | `api-plexo.thanhldt.site/caro-game/v1` | [plexo-caro-game-service](repositories/plexo-caro-game-service.md) |
| `plexo-wallet-service` | BE (Go) | Ví Plexo Coin: số dư, giao dịch, giữ / chia / hủy cược, trao PXC của giftcode; API nội bộ cho service khác | `api-plexo.thanhldt.site/wallet/v1` | [plexo-wallet-service](repositories/plexo-wallet-service.md) |
| `plexo-gift-service` | BE (Go) | Giftcode: handler trao quà, giftcode nhiều phần quà, nhập code, tự gọi lại phần quà lỗi | `api-plexo.thanhldt.site/gift/v1` | [plexo-gift-service](repositories/plexo-gift-service.md) |
| `plexo-notification-service` | BE (Go) | Thông báo (chưa có nghiệp vụ) | `api-plexo.thanhldt.site/notification/v1` | [plexo-notification-service](repositories/plexo-notification-service.md) |
| `plexo-main-ui` | FE (Next.js) | Ứng dụng chính: đăng nhập, đăng ký, danh sách ứng dụng mở rộng | `plexo.thanhldt.site/` | [plexo-main-ui](repositories/plexo-main-ui.md) |
| `plexo-caro-game-ui` | FE (Next.js) | Giao diện game Caro | `plexo.thanhldt.site/games/caro` | [plexo-caro-game-ui](repositories/plexo-caro-game-ui.md) |

Repo `plexo` public ở tài khoản cá nhân `thanhldt060802`; 7 repo source code và thư viện `plexo-common-go` private trong GitHub organization `thanhldt-plexo`.

```
              plexo.thanhldt.site (cùng origin)                     api-plexo.thanhldt.site
                ┌───────────────────────────────────────┐      ┌─────────────────────────────────────────────┐
 Người dùng ──▶ │ Traefik                               │      │ Traefik                                     │
                │  /games/caro/* ──▶ plexo-caro-game-ui :3000 │      │  /admin/*        ──▶ plexo-admin-service        :8000 │
                │  /*            ──▶ plexo-main-ui     :3000 │      │  /caro-game/*    ──▶ plexo-caro-game-service    :8000 │
                └───────────────────────────────────────┘      │  /notification/* ──▶ plexo-notification-service :8000 │
                                                               │  /wallet/*       ──▶ plexo-wallet-service       :8000 │
                                                               │  /gift/*         ──▶ plexo-gift-service         :8000 │
                                                               └─────────────────────────────────────────────┘
       Cookie plexo_session (httpOnly, SameSite=Lax, Domain=thanhldt.site) gửi kèm tới cả FE lẫn API (REST + WebSocket)

   plexo-caro-game-service ──(network nội bộ, Bearer token của User)──▶ plexo-admin-service: verify, lấy thông tin User
   plexo-admin-service     ──▶ Postgres (plexo_admin)     + Redis (prefix admin:)
   plexo-caro-game-service ──▶ Postgres (plexo_caro_game) + Redis (prefix caro:)
   plexo-wallet-service    ──▶ Postgres (plexo_wallet)
   plexo-gift-service      ──▶ Postgres (plexo_gift)      + Redis (prefix gift:)
   plexo-wallet-service, plexo-gift-service ──(Bearer token của User)──▶ plexo-admin-service: verify
   plexo-gift-service ──(:8080 nội bộ, X-Internal-Key)──▶ plexo-wallet-service: trao phần quà PXC
   plexo-gift-service ──(:8080 nội bộ, X-Internal-Key)──▶ plexo-caro-game-service: trao vé điểm Caro
```

## 2. Routing

| | Prod (dev: thay `plexo` bằng `plexo-dev`) | Local (chạy trực tiếp, không Traefik) |
|---|---|---|
| plexo-main-ui | `plexo.thanhldt.site/` | `http://localhost:3000` |
| plexo-caro-game-ui | `plexo.thanhldt.site/games/caro` | `http://localhost:3001/games/caro`, nên mở qua `localhost:3000/games/caro` (plexo-main-ui chuyển tiếp bằng Next.js `rewrites`) để cùng origin như production |
| plexo-notification-service | `api-plexo.thanhldt.site/notification` | `http://localhost:8001/notification` |
| plexo-admin-service | `api-plexo.thanhldt.site/admin` | `http://localhost:8002/admin` |
| plexo-caro-game-service | `api-plexo.thanhldt.site/caro-game`; API nội bộ `http://plexo-caro-game-service:8080/caro-game/internal` (chỉ trong mạng stack) | `http://localhost:8003/caro-game`; nội bộ `http://localhost:8103/caro-game/internal` |
| plexo-wallet-service | `api-plexo.thanhldt.site/wallet`; API nội bộ `http://plexo-wallet-service:8080/wallet/internal` (chỉ trong mạng stack) | `http://localhost:8004/wallet`; nội bộ `http://localhost:8104/wallet/internal` |
| plexo-gift-service | `api-plexo.thanhldt.site/gift` | `http://localhost:8005/gift` |

- BE: API nghiệp vụ dưới `/<service>/v1/...`; `/<service>/health`, `/<service>/docs` (OpenAPI tự sinh), `/<service>/openapi.json` không có version.
- FE: mọi ứng dụng cùng origin; ứng dụng chính ở root, game ở `/games/<game-name>` (Next.js `basePath`). Chuyển giữa các ứng dụng FE bằng điều hướng thường (thẻ `<a>`), không dùng router nội bộ.

## 3. Môi trường

Domain `thanhldt.site` dùng chung cho mọi dự án cá nhân: mỗi app / môi trường một cặp host `<app>[-<env>].thanhldt.site` (FE) và `api-<app>[-<env>].thanhldt.site` (BE) — luôn 1 cấp vì chứng chỉ miễn phí (Universal SSL) của Cloudflare chỉ phủ `*.thanhldt.site`. Server không có IP công khai: traffic vào qua **Cloudflare Tunnel** (HTTPS do Cloudflare).

```
 Người dùng ──HTTPS──▶ Cloudflare ──Tunnel plexo-<env>──▶ cloudflared ──▶ Traefik ──▶ container của stack
```

| | prod (`plexo-prod`, `/srv/plexo/prod`) | dev (`plexo-dev`, `/srv/plexo/dev`) | local (`plexo-local`) |
|---|---|---|---|
| FE / API | `plexo.thanhldt.site` / `api-plexo.thanhldt.site` | `plexo-dev.thanhldt.site` / `api-plexo-dev.thanhldt.site` | `localhost:3000` / `localhost:800x` |
| Nguồn | Tag `v*` tạo từ `main` | Nhánh `develop` | Code đang sửa |
| Image | `:vX.Y.Z`, `:latest`, `:<sha>` | `:develop-latest`, `:develop-<sha>` | — (`go run`, `pnpm dev`) |
| Triển khai | Thủ công trên server (`docker compose pull && up -d`) | Tự động: job CI trên self-hosted runner `homelab-server-01` | — |
| Cookie phiên | `plexo_session` | `plexo_dev_session` | `plexo_session` |

- Mỗi môi trường là một **stack** (`STACK_NAME=<app>-<env>`) = một bản clone repo `plexo` với `.env` riêng: Postgres, Redis, Traefik, cloudflared và các service riêng. Traefik không mở port, chỉ nhận container có label `plexo.stack=<STACK_NAME>`; mọi tên container / network / router có tiền tố stack.
- Cookie phiên do API đặt và phải được gửi tới cả FE lẫn API; hai host khác nhánh subdomain nên cookie có `Domain=thanhldt.site`. Phiên prod và dev không lẫn nhau nhờ **tên cookie riêng**; token của môi trường này cũng bị môi trường kia từ chối (mỗi môi trường một Redis).

## 4. Xác thực và đăng nhập liên ứng dụng

- **Token**: 32 byte ngẫu nhiên (opaque) do `plexo-admin-service` sinh khi đăng nhập. Redis lưu phiên theo SHA-256 của token (`admin:session:<hash>`).
- **Hết hạn**: không dùng quá `session_idle_ttl` (mặc định 7 ngày, gia hạn mỗi lần verify), hoặc quá `session_max_age` (mặc định 30 ngày) kể từ lúc đăng nhập.
- **Vận chuyển**: cookie `httpOnly` dùng chung cho mọi ứng dụng FE (cùng origin) và gửi kèm tới API (cùng site). Service nhận token từ cookie hoặc `Authorization: Bearer` (Server Component của FE, service gọi service).
- **Verify**: `GET /admin/v1/auth/verify` trả đầy đủ thông tin User. Service khác verify mỗi request (và mỗi nước đi / mỗi 60s với WebSocket) bằng client chung `plexo-common-go/clients/admin`.
- **Đăng xuất**: xóa phiên trong Redis → mọi ứng dụng mất phiên ngay ở request tiếp theo; WebSocket đang mở bị đóng (mã `4401`) chậm nhất ~60 giây.
- **Chưa có phân quyền**: quản trị dùng header `X-Admin-Key` (giá trị trong `config.json` của từng service) — ai được gọi API nào: mục 12.
- **CSRF / WebSocket hijacking**: `SameSite=Lax` + CORS chỉ cho phép origin cấu hình (kèm credentials); WebSocket kiểm tra header `Origin` trước khi upgrade.

Quy tắc và luồng đăng nhập / đăng xuất liên ứng dụng (kèm sơ đồ): [spec Tài khoản và phiên](specs/SPEC-0001-account-and-session.md).

## 5. Dữ liệu

Mỗi stack một instance Postgres và một instance Redis, dùng chung cho các service của stack đó; mỗi service một database + user Postgres riêng; Redis dùng chung một ACL user cho cả stack (`user_plexo`), mỗi service một prefix key riêng. Không service nào đọc dữ liệu của service khác: trao đổi qua API.

| Service | Postgres (database / user: bảng) | Redis (ACL user / prefix: nội dung) |
|---|---|---|
| plexo-admin-service | `plexo_admin` / `user_plexo_admin`: `users`, `extension_apps` | `user_plexo` / `admin:`: phiên đăng nhập |
| plexo-caro-game-service | `plexo_caro_game` / `user_plexo_caro_game`: `players` (tham chiếu `user_uuid`), `matches`, `match_moves` | `user_plexo` / `caro:`: trận đang chơi, phòng chờ |
| plexo-wallet-service | `plexo_wallet` / `user_plexo_wallet`: `accounts` (tham chiếu `user_uuid`), `transactions`, `bets`, `bet_entries` | — |
| plexo-gift-service | `plexo_gift` / `user_plexo_gift`: `gift_handlers`, `gift_codes`, `gift_code_parts`, `gift_redemptions`, `gift_redemption_parts` | `user_plexo` / `gift:`: chống dò code, khóa lượt nhập |

- ID: UUID v7 sinh trong Go. Migration SQL nằm trong repo của service, tự chạy khi khởi động.
- Dữ liệu tạm của nghiệp vụ realtime (trận đang chơi) chỉ nằm trong Redis; kết thúc mới ghi Postgres. Chi tiết bảng / key: tài liệu của từng service.

## 6. Realtime

- WebSocket do service game phục vụ (ví dụ `wss://api-plexo.thanhldt.site/caro-game/v1/ws`); một kết nối mỗi tab trình duyệt.
- Message JSON `{type, id, payload}` (client → server) / `{type, reply_to, payload}` (server → client).
- Client tự kết nối lại (1s → 10s) rồi đồng bộ trạng thái; đồng hồ lượt chạy phía server. Giao thức Caro: [spec vào trận](specs/SPEC-0004-caro-matchmaking.md), [spec diễn biến trận](specs/SPEC-0005-caro-gameplay.md).

## 7. Giới hạn hiện tại

- `plexo-caro-game-service` chạy **một instance**: khóa trận, hẹn giờ lượt và kết nối WebSocket nằm trong bộ nhớ của instance. Muốn chạy nhiều instance cần khóa / pub-sub qua Redis.
- Biến `NEXT_PUBLIC_*` của FE được gắn vào bundle lúc build, nên image FE gắn với một môi trường: CI build riêng cho dev (`develop`) và prod (tag `v*`), không dùng lại image dev cho prod.
- Chưa có phân quyền; API thống kê chỉ yêu cầu đăng nhập.

Hướng xử lý và các tồn đọng khác: [`Backlog.md`](../task-phases/backlog.md).

---

# B. Quy ước

## 8. Chung

- **Tiêu chuẩn code** (D-058). Chạy được chỉ là một phần; mọi thay đổi, dù là tính năng mới hay sửa lỗi, phải đạt cả bốn điều:
  - **Kiến trúc mở rộng được:** thêm tính năng, loại dữ liệu hay service mới bằng cách thêm vào theo pattern đã có (ví dụ thêm handler giftcode mới kèm API mới), không sửa chắp vá phần cũ. Trách nhiệm tách rõ giữa các tầng và các service.
  - **Đồng nhất toàn hệ thống**, nhất là các service Go: cùng cấu trúc tầng, cách đặt tên, xử lý lỗi, logging, cấu hình và test như các service đang có (mục 13), để code mới đọc như cùng một người viết. FE theo **Atomic Design** (mục 14).
  - **Sửa lỗi đúng gốc, không vá tạm:** không hardcode giá trị, không `setTimeout` chờ cho qua, không bắt lỗi rồi bỏ qua, không thêm nhánh đặc biệt cho một trường hợp, không tắt lint hay kiểm tra kiểu. Tìm nguyên nhân và sửa ở đúng tầng. Cần thay đổi lớn hơn phạm vi thì đề xuất và hỏi.
  - **Đổi công nghệ hay kiến trúc chỉ khi có yêu cầu đặc thù:** đề xuất và chốt ở spec hoặc checkpoint, ghi quy ước mới vào phần B. Không tự đổi trong lúc code.
- **Tái sử dụng**, không viết trùng lặp. **Thay đổi tối thiểu**: chỉ sửa những gì cần cho yêu cầu. Thấy chỗ nên refactor thì báo để ghi Backlog.
- **Cấu hình** không hardcode (host, port, credential, đường dẫn): BE `config/config.json` (không commit) + `config/config.json.example`; FE `.env` (không commit) + `.env.example`; repo `plexo` chỉ commit file `*.example` — file mẫu theo môi trường: `<tầng>/.env.<env>.example`, `service/<repo>/config/config.json.<env>.example`.
- **Không commit secret** (key, token, mật khẩu, `.env` thật).
- **Đường dẫn trong tài liệu**: ở `docs/repositories/<repo>.md` và các quy ước BE / FE, đường dẫn file tính từ **gốc repo đó** (ví dụ `src/lib/api-client.ts` của `plexo-main-ui` nằm ở `src/plexo-main-ui/src/lib/api-client.ts` trong workspace). Ở `development.md`, `deployment.md`, đường dẫn tính từ gốc repo `plexo`, nơi `src/` là thư mục chứa các repo source code.
- **Thời gian** — server chỉ xử lý **mốc tuyệt đối**, hiển thị tùy người xem:
  - Lưu / xử lý: DB dùng `timestamptz`; API, message WebSocket truyền ISO 8601 có múi giờ (khuyến nghị UTC `…Z`), không bao giờ gửi giờ "trơn" không múi giờ. Logic BE không dựa vào `TZ` của container.
  - Hiển thị: FE định dạng mọi ngày giờ theo **múi giờ của người xem** (trình duyệt) — cookie `plexo_tz` (tên múi giờ IANA, dùng chung giữa các ứng dụng cùng origin như cookie ngôn ngữ) do `TimeZoneSync` (`src/lib/i18n/`) đặt từ `Intl.DateTimeFormat().resolvedOptions().timeZone`, `getRequestConfig` đọc để đặt `timeZone` của next-intl; chưa có cookie / khác múi giờ trình duyệt → `Asia/Ho_Chi_Minh`, client đặt cookie rồi `router.refresh()`.
  - Luật theo lịch (reset hằng ngày, "ngày" thống kê, mốc do admin nhập…): giờ chuẩn của hệ thống là `Asia/Ho_Chi_Minh`, spec ghi rõ; code chỉ định múi giờ tường minh, mốc admin nhập phải kèm múi giờ. Người xem vẫn thấy mốc đó quy đổi sang giờ của họ.
  - **"Bây giờ" trên FE là giờ server, không phải đồng hồ máy** (máy có thể chạy lệch): mọi chỗ so thời điểm hiện tại với mốc server gửi — đếm ngược, thời gian đã trôi qua, "bắt đầu sau…", "còn N ngày"… — lấy giờ server = đồng hồ máy + độ lệch đo được từ `sent_at` của message WebSocket (đo ngay khi kết nối nhờ `session.ready`, đổi độ lệch thì giao diện cập nhật ngay). Đồng hồ máy chỉ dùng để đo khoảng thời gian giữa các lần đo; múi giờ máy chỉ dùng để hiển thị. Trong caro-ui: `serverNow()` (`src/lib/realtime/server-clock.ts`), hook `useServerNow`, `useCountdown`, `useElapsed`; không dùng `Date.now()` / `new Date()` / `useNow` của next-intl cho "bây giờ".
- **Tên field JSON**: snake_case cho request, response, message WebSocket và query param (đồng nhất với cột DB).
- **Kết nối Postgres / Redis** khai báo theo từng trường trong `config.json`, không dùng chuỗi DSN: `database` gồm `host`, `port`, `username`, `password`, `name`, `ssl_mode` (`disable` trong stack — Postgres chỉ ở network nội bộ; `require` / `verify-full` khi dùng database bên ngoài), `auto_migrate`; `redis` gồm `addr`, `username`, `password`, `db`. `plexo-common-go/database` tự ghép DSN (escape mật khẩu).
- **Tên tài khoản**: Postgres user `user_plexo_<service>` và database `plexo_<service>` theo tên repo bỏ tiền tố `plexo-` và hậu tố `-service`, viết snake_case (`plexo-caro-game-service` → `caro_game`), ví dụ `user_plexo_admin` / `plexo_admin`. Redis dùng chung ACL user `user_plexo`; prefix key ngắn theo service (`admin:`, `caro:`).

## 9. Routing, môi trường và hạ tầng

- Mọi service / ứng dụng chạy sau **Traefik**, không expose port ra ngoài.
- **Host**: FE `<app>[-<env>].thanhldt.site`, BE `api-<app>[-<env>].thanhldt.site` (1 cấp). Plexo prod: `plexo` + `api-plexo`; dev: `plexo-dev` + `api-plexo-dev`.
- **Cookie phiên**: `cookie_domain` của plexo-admin-service = `thanhldt.site`; **tên cookie riêng theo app / môi trường** (`plexo_session` prod, `plexo_dev_session` dev) — khớp `auth.cookie_name` của mọi BE và `SESSION_COOKIE_NAME` của FE.
- **BE**: port **8000** trong container; route `<api-domain>/<service-name>/v1/...` với `<service-name>` = tên repo bỏ tiền tố `plexo-` và hậu tố `-service` (`/admin`, `/caro-game`, `/notification`, `/wallet`, `/gift`); `/health`, `/docs`, `/openapi.json` ở gốc `/<service-name>`. Service gọi nhau qua network nội bộ, không đi qua domain public.
- **FE**: port **3000** trong container; cùng origin, ứng dụng chính ở root, game ở `/games/<game-name>` (Next.js `basePath`).
- **Repo `plexo`**: `infrastructure/` (Postgres, Redis, Traefik, cloudflared — Traefik / cloudflared thuộc profile `server`), `service/` (compose + config BE), `ui/` (compose FE) — mỗi thư mục một compose project (`<STACK_NAME>-infrastructure|service|ui`), chung network `<STACK_NAME>`.
- **Tên trong compose**: tên repo kebab-case (`plexo-admin-service`, `plexo-caro-game-service`, `plexo-notification-service`, `plexo-wallet-service`, `plexo-gift-service`, `plexo-main-ui`, `plexo-caro-game-ui`) dùng chung cho tên service compose (cũng là hostname nội bộ, ví dụ `http://plexo-admin-service:8000`), container `<STACK_NAME>-<tên>`, thư mục `service/<tên>/` và `COMPOSE_SERVICE` trong CI. Tag image **riêng từng ứng dụng**: biến `<TÊN_SNAKE_HOA>_IMAGE_TAG` trong `service/.env` / `ui/.env` (ví dụ `PLEXO_ADMIN_SERVICE_IMAGE_TAG`) để ghim / rollback từng ứng dụng.
- **Triển khai**: mỗi môi trường một bản clone repo `plexo` (`/srv/plexo/prod`, `/srv/plexo/dev`), cấu hình sinh bằng `scripts/setup-stack.sh dev|prod` (chỉ sinh file), tài khoản Postgres / Redis tạo bằng `infrastructure/postgres/setup.sh`, `infrastructure/redis/setup.sh` (đều chạy lại được: đã có thì giữ, thiếu thì tạo); mọi tên theo `STACK_NAME=<app>-<env>`.
- **Local**: chạy trực tiếp từng service (`go run`, `pnpm dev`), Postgres / Redis từ `infrastructure/` của repo `plexo` (`STACK_NAME=plexo-local`). Port: `plexo-main-ui` 3000, `plexo-caro-game-ui` 3001, `plexo-notification-service` 8001, `plexo-admin-service` 8002, `plexo-caro-game-service` 8003, `plexo-wallet-service` 8004 (nội bộ 8104), `plexo-gift-service` 8005. `plexo-main-ui` chuyển tiếp `/games/*` sang app game (`rewrites`, biến `*_DEV_URL`).

## 10. GitHub và CI/CD

- **Tên repository**: kebab-case, chữ thường. Repo tài liệu / DevOps là `plexo`; repo source code là `plexo-<tên>-service` (BE) hoặc `plexo-<tên>-ui` (FE), riêng ứng dụng chính là `plexo-main-ui`; repo thư viện dùng chung là `plexo-common-<nền tảng>` (hiện có `plexo-common-go` cho BE — không build image, không deploy). Tên repo dùng nguyên cho: repo GitHub, thư mục `src/<repo>`, `docs/repositories/<repo>.md`, image Docker Hub, tên trong compose (mục 9), Go module / `name` trong `package.json`, `app.name` trong config, tên workflow (`<repo> | CI/CD`). Trong tài liệu và comment, nhắc tới repo bằng tên này (ví dụ `plexo-admin-service`).
- Không dùng GitHub Environments (private repo trên GitHub Free không có): secrets (`DOCKERHUB_*`, `TELEGRAM_*`) và variables đặt ở **từng repo**; variable theo môi trường có tiền tố `DEV_` / `PROD_`.
- **Module private `plexo-common-go`**: CI của repo BE lấy token ngắn hạn của GitHub App (quyền chỉ đọc `plexo-common-go`) bằng `actions/create-github-app-token` từ variable `GHAPP_PLEXO_CI_APP_ID` + secret `GHAPP_PLEXO_CI_PRIVATE_KEY` (đặt ở từng repo BE), dùng cho `go mod download` (git `insteadOf` + `GOPRIVATE`) và truyền vào Docker build bằng BuildKit secret `github_token` (không nằm trong image).
- `.github/workflows/release.yaml`, cùng một khuôn ở mọi repo source code:
  - Pull request vào `main` / `develop` → chỉ CI (build, lint, test).
  - Push `develop` → CI + image `:develop-latest`, `:develop-<sha>` (variables `DEV_*`) + CD lên dev bằng self-hosted runner `[self-hosted, homelab-server-01]`: `docker compose pull/up <service>` trong `${DEV_DEPLOY_DIR}/<COMPOSE_DIR>` (`DEV_DEPLOY_DIR=/srv/plexo/dev`; `COMPOSE_DIR` = `service` với BE, `ui` với FE).
  - Push tag `v*` (chỉ tạo từ `main`) → CI + image `:<tag>`, `:latest`, `:<sha>` (variables `PROD_*`). **Không CD prod**: trên server tự `docker compose pull && up -d`.
  - Push `main` → không build image (chỉ `notification.yaml` báo commit). Không tạo tag từ `develop`.
  - FE nhận `NEXT_PUBLIC_*` qua build-arg từ Variables `DEV_NEXT_PUBLIC_*` / `PROD_NEXT_PUBLIC_*` (Dockerfile báo lỗi nếu thiếu).
- `.github/workflows/notification.yaml` (mọi repo source code và `plexo-common-go`): báo Telegram khi push nhánh, tạo pull request và push tag (tin "New tag" kèm link trang tag — ngay khi tag lên, trước thông báo "Release" của `release.yaml` sau khi build image).
- Mọi bước gửi Telegram (`notification.yaml`, `release.yaml`) đặt `continue-on-error: true` và `curl --retry 3 --retry-all-errors --retry-delay 5 --max-time 30`: mạng runner lỗi khi gọi Telegram không làm job báo đỏ (build / deploy đã xong).
- Image Docker Hub: `<DOCKERHUB_USERNAME>/<tên repo>` (ví dụ `thanhldt060802/plexo-admin-service`).
- **Đánh version** — tag semver `vMAJOR.MINOR.PATCH` tạo trên `main`; mỗi repo đánh version độc lập (không cần đồng bộ số giữa các repo). Tag đã push không xóa / tạo lại — lỗi thì phát hành bản kế tiếp.
  - **Repo source code (app)** — version của bản phát hành (tag = tag image Docker), bắt đầu `v1.0.0` khi lên prod lần đầu:

    | Tăng | Khi nào | Ví dụ |
    |---|---|---|
    | PATCH `v1.0.1` | Sửa lỗi, không thêm tính năng | Sửa lỗi ghép trận Caro |
    | MINOR `v1.1.0` | Thêm tính năng, client / service đang gọi vẫn chạy | Phase 2 thêm chat, bạn bè, phòng chờ |
    | MAJOR `v2.0.0` | Thay đổi phá vỡ: API mà client đang gọi, luồng chính, hoặc giao diện làm lại toàn bộ | BE bỏ / đổi API UI cũ đang dùng; UI đổi hẳn layout |

    App không bị import nên lên `v2`, `v3`… chỉ là tag mới, không đổi gì trong code.
  - **Version app ≠ version API**: route `/<service>/v1/...` là version của hợp đồng API, độc lập với tag app. Thêm tính năng → app tăng MINOR, API vẫn `/v1`; chỉ khi phá vỡ hợp đồng mới thêm `/v2` (giữ `/v1` song song tới khi mọi client chuyển xong) — lúc đó app thường lên MAJOR.
  - **Thư viện (`plexo-common-<nền tảng>`)** — version là cam kết API với code import nó. Ở `v0.MINOR.PATCH` khi API còn thay đổi (phá vỡ API → tăng MINOR, thêm tính năng tương thích / sửa lỗi → PATCH); lên `v1.0.0` khi API đã ổn định (dự kiến sau Phase 2). Với Go, từ `v2` trở lên đường dẫn module **bắt buộc** có hậu tố major (`github.com/thanhldt-plexo/plexo-common-go/v2`: sửa dòng `module` + import nội bộ, mọi service đổi import sang `/v2/...`; repo GitHub giữ nguyên tên) — nên ở `v0` / `v1` càng lâu càng tốt.

## 11. Dữ liệu

- **PostgreSQL**: một instance mỗi stack; **mỗi service một database + user riêng** (user là owner, chỉ có quyền trên database của mình).
- **Redis**: một instance mỗi stack; **một ACL user dùng chung** (`user_plexo`, quyền `~* &* +@all -@dangerous`) — service đặc biệt có thể khai báo `redis.username` riêng. Mỗi service **bắt buộc dùng prefix key riêng** (`<prefix>:`); Redis không chặn truy cập chéo nên đây là quy ước trong code.
- **Khai báo tài khoản**: file mẫu trong `infrastructure/` là nguồn sự thật — `postgres/init-database-with-account.sql.example` (user + database của từng service), `redis/users.acl.example` (ACL user); mật khẩu là placeholder secret. `scripts/setup-stack.sh` sinh file thật (không commit, mỗi lần chạy đều ghi đè từ file mẫu), `setup.sh` tạo tài khoản chưa có trong container. Tên user / database / placeholder phải khớp khối `database` / `redis` trong `config.json.<env>.example` của service.
- **Secret trong file mẫu**: ghi placeholder `{<shared|private>.<tầng>.<chủ sở hữu>.<đường dẫn>}` (không bao giờ ghi giá trị thật), khai báo kèm loại (`gen` / `gen:<n>` / `input`) và môi trường (tùy chọn) trong `scripts/placeholders.reqvar`; `setup-stack.sh` lưu giá trị ở `scripts/.secrets/<env>.env` (không commit, khóa = tên) rồi điền vào file sinh ra — placeholder không khai báo được giữ nguyên. Secret dùng chung giữa nhiều service (mật khẩu Redis `user_plexo`) là `shared`, còn lại `private` của đúng chủ sở hữu. Chi tiết: [`deployment.md`](deployment.md).
- Không service nào đọc database / key của service khác — trao đổi qua API.
- **Liên kết User**: User chỉ lưu ở `plexo-admin-service`. Service cần dữ liệu riêng theo User thì có **một bảng liên kết** với `uuid` riêng (PK) + `user_uuid` `NOT NULL UNIQUE` (không có khóa ngoại thật vì khác database), ví dụ `players` (caro), `accounts` (wallet); các bảng khác trong service tham chiếu `uuid` của bảng liên kết, không tham chiếu thẳng `user_uuid`. API giữa các service và API công khai vẫn dùng `user_uuid` — service tự đổi sang uuid nội bộ. Bản ghi liên kết tạo khi lần đầu được dùng tới. Bảng chỉ ghi lại một sự kiện của User mà service không có bảng liên kết (ví dụ `redemptions` của gift) lưu `user_uuid` trực tiếp.
- Migration bằng code (`bun/migrate`), nằm trong repo của service.
- **Cấu hình "cứng"** — giá trị đặt một lần rồi không được đổi vì dữ liệu phụ thuộc vào nó (hiện chưa service nào cần; mùa xếp hạng Caro ban đầu định dùng nhưng đã chuyển sang bảng `seasons` do admin quản lý): không đặt trong `config.json`, mà lưu trong bảng **`app_settings`** của service (`key` varchar PK dạng `<nhóm>.<tên>`, `value` jsonb, `created_at`). Giá trị đầu tiên do migration ghi (`INSERT … ON CONFLICT (key) DO NOTHING`); service đọc lúc khởi động. Muốn đổi là thao tác dữ liệu có chủ đích (SQL tay, cân nhắc dữ liệu đã có), không phải sửa config. Cấu hình chỉnh được bất cứ lúc nào (ngưỡng, chu kỳ, timeout…) vẫn ở `config.json`; dữ liệu nghiệp vụ admin quản lý (VD mùa giải) là bảng riêng kèm API quản trị.

## 12. Xác thực

- Token **opaque tự generate**; payload phiên lưu trong Redis của `plexo-admin-service` (key theo hash của token, hết hạn bằng TTL).
- Token nằm trong **cookie `httpOnly` dùng chung** giữa các ứng dụng FE.
- Service nhận token từ `Authorization: Bearer <token>` hoặc cookie. Chưa có phân quyền: quản trị dùng header **`X-Admin-Key`** (`auth.admin_api_key` trong `config.json` của từng service — mỗi service một khóa). Sau này thay bằng tính năng quản lý API key riêng.
- **API theo tài nguyên, không theo người gọi** (REST): một tài nguyên một đường dẫn, một format trả về — người dùng và quản trị gọi cùng endpoint (ví dụ `GET /caro-game/v1/ranking/seasons`), **không** tách `/admin/...`, `/manage`. Ai được gọi do middleware của endpoint quyết định. Kết quả chỉ khác theo người gọi khi bắt buộc (dữ liệu người dùng không được thấy, ví dụ ứng dụng mở rộng đang tắt), vẫn cùng schema, ghi rõ trong mô tả API.
- **Mỗi cách xác thực một middleware riêng** (`plexo-common-go/auth`): `RequireSession(cfg, verifier)` (token phiên; đưa User / token vào context), `RequireAdminKey(cfg)` (`X-Admin-Key` bắt buộc), `AllowAdminKey(cfg)` (không có header → middleware sau xét phiên; khớp → đánh dấu quản trị; **có nhưng sai → 403 ngay**), `RequireInternalKey(cfg)` (mục dưới). `RequireSession` bỏ qua request đã được đánh dấu quản trị. Endpoint khai báo bằng **`auth.Guard`** — chuỗi middleware + security OpenAPI đi cùng nhau, gắn bằng `guard.Protect(op)`:

  | Ai được gọi | Guard | Chuỗi middleware |
  |---|---|---|
  | Chỉ người dùng đăng nhập (API "của mình": `/me`, ví, vé, nhập giftcode, lịch sử của mình) | `SessionGuard` | `RequireSession` |
  | Chỉ quản trị (ghi dữ liệu dùng chung) | `AdminKeyGuard` | `RequireAdminKey` |
  | Người dùng hoặc quản trị (đọc dữ liệu dùng chung) | `SessionOrAdminKeyGuard` | `AllowAdminKey` → `RequireSession` |
  | Service khác (API nội bộ) | `InternalKeyGuard` | `RequireInternalKey` |

  Handler nhận guard qua constructor (tạo một lần ở `internal/app`), không tự ghép middleware. Lấy thông tin trong handler: `auth.UserFrom(ctx)` / `auth.TokenFrom(ctx)` (không có khi quản trị gọi), `auth.IsAdmin(ctx)`. Trang docs (`<base_path>/docs`) có security scheme `session` (Bearer), `adminKey`, `internalKey` — nhập token / khóa một lần cho mọi API.
- **API nội bộ giữa các service** (ví dụ gift → wallet, game → wallet): HTTP server thứ hai trong container ở port **8080**, base path `/<service>/internal`, **không có label Traefik** (chỉ gọi trong mạng Docker). Yêu cầu header **`X-Internal-Key`**: bên nhận cấu hình `internal.api_keys` = `{tên bên gọi: khóa}`, mỗi cặp (gọi → nhận) một khóa do `setup-stack.sh` sinh (placeholder `shared.service.internal.<bên gọi>.<bên nhận>.api_key`); `auth.InternalKeyGuard(cfg)` (sai khóa → 403 `AUTH_INVALID_INTERNAL_KEY`), tên bên gọi lấy bằng `auth.CallerFrom(ctx)` và được ghi log.
  - **Handler giftcode**: mỗi handler `<service>.<loại>` là một API nội bộ `POST /<service>/internal/v1/gift-parts/<loại>` ở service sở hữu quà (hợp đồng chung: [contract handler](contracts/plexo-gift-service.md#hợp-đồng-handler-mức-luồng)); trao quà kiểu mới → thêm handler + API mới; handler của service Plexo khai báo trong `seed.handlers` của gift (chi tiết: [`plexo-gift-service` → *Tổ chức handler*](repositories/plexo-gift-service.md#tổ-chức-handler-nguyên-tắc)).

## 13. Backend (Go)

**Nền tảng**

- **Go 1.26** — đồng nhất giữa `go.mod` (directive `go 1.26.x`, cả service lẫn `plexo-common-go`), `Dockerfile` (`golang:1.26-alpine`) và CI (`actions/setup-go`, `go-version: "1.26.x"`). Khi Go ra bản mới, giữ BE ở một trong hai bản Go còn được hỗ trợ.
- **Module name**: trùng tên repo (`plexo-notification-service`); thư viện chung là `github.com/thanhldt-plexo/plexo-common-go`.
- **API**: Huma v2 (adapter `humago`, `ServeMux` chuẩn), đường dẫn kiểu REST. Thành công trả thẳng resource; danh sách phân trang `{"items", "page", "page_size", "total"}`; lỗi RFC 9457 (`application/problem+json`) kèm field `code` (`<NGHIỆP_VỤ>_<LỖI>`), lỗi 5xx không trả chi tiết nội bộ.
- **ORM**: bun. **Logging**: `log/slog` (JSON, mỗi request có `X-Request-ID`).
- **ID**: UUID v7 sinh trong Go bằng `uuid.NewV7()` khi tạo bản ghi; cột `uuid` (khóa chính) không có default.
- **Thư viện đã duyệt**: `github.com/coder/websocket`, `github.com/redis/go-redis/v9`, `golang.org/x/crypto/bcrypt`, `github.com/google/uuid` (cùng các thư viện nền đang dùng trong `plexo-common-go`). Thêm thư viện khác phải hỏi trước.
- **Lint / test**: `golangci-lint`; test dùng package `testing` chuẩn.
- **Version thư viện**: `go get -u ./...` + `go mod tidy` (làm ở `plexo-common-go` trước, phát hành tag, rồi tới từng service); directive `go` chỉ trong 1.26.x — thư viện nào đòi Go mới hơn thì giữ bản cũ.
- **Migration**: cặp `migrations/<yyyyMMddHHmmss>_<tên>.up.sql` / `.down.sql`, tự chạy khi khởi động nếu `database.auto_migrate = true`.
- **Docker**: build `golang:1.26-alpine`, runtime `alpine:3.23`; config mount vào `/app/config`, log vào `/app/tmp`.
- **Log**: stdout (Docker giữ, giới hạn 10 MB × 3 file mỗi container — khối `x-logging` trong compose) và file `log.file` trên dev / prod, xoay vòng theo `log.rotate` (`daily` / `hourly` — `console-<ngày>[-<giờ>].log`) và chia phần theo `log.max_size_mb` (`console-<ngày>.<n>.log`). Service không tự xóa file log: dọn bằng `scripts/clean-logs.sh` (hạ tầng, [`deployment.md`](deployment.md) *Vận hành*).

**Thư viện chung `plexo-common-go`**

- Repo riêng `thanhldt-plexo/plexo-common-go`, module `github.com/thanhldt-plexo/plexo-common-go`, private. Mọi code hạ tầng dùng chung giữa các BE nằm ở đây, không import code của service. Chi tiết: [`repositories/plexo-common-go.md`](repositories/plexo-common-go.md).
- Gồm: `apperror` (lỗi RFC 9457), `auth` (token, middleware `RequireSession` / `RequireAdminKey` / `AllowAdminKey` / `RequireInternalKey`, `Guard`, security scheme OpenAPI), `clients/admin` (gọi plexo-admin-service: `Verify` bằng token — cũng là `Verifier`; `LookupUsers` qua API nội bộ), `clients/wallet` (gọi API nội bộ plexo-wallet-service), `config` (viper), `database` (bun + migration), `httpserver` (Huma, middleware request id / log / recover / CORS, `/health`, `/docs`, `HandleRaw`), `logger`, `pagination`, `redis`, `repository` (`Repository[T]`, `ErrNotFound`, `ErrUniqueViolation`) + `repository/db` (`Base[T]`), `runner`, `ws` (`OriginPatterns`).
- **Thành phần riêng của một service mà service khác cũng cần** (dto của API nội bộ, mã lỗi để bên gọi xử lý…) đặt ở `services/<service>/<tầng>`, **soi gương `internal/<tầng>` của service sở hữu** — đọc đường dẫn import là biết vị trí gốc:
  ```
  services/wallet/dto/      ↔ plexo-wallet-service/internal/dto/                (Details, HoldBetRequest, Bet…)
  services/wallet/service/  ↔ plexo-wallet-service/internal/service/errors.go   (mã lỗi WALLET_*)
  services/admin/dto/       ↔ plexo-admin-service/internal/dto/                 (UsersResponse, MaxUserUUIDs — tra nhiều User)
  services/gift/dto/        ↔ plexo-gift-service/internal/dto/                  (HandlerRequest — hợp đồng gọi handler giftcode)
  ```
  - Chỉ một service dùng → giữ trong `internal/` của service đó; khi service thứ hai cần mới chuyển sang `services/<service>/<tầng>` (giữ tên tầng, tên file).
  - Service sở hữu **dùng thẳng** bản trong thư viện (nhúng vào input / output Huma, dùng hằng mã lỗi), không khai báo lại — thư viện là nguồn duy nhất.
  - `clients/<service>` chỉ chứa code gọi HTTP, kiểu dữ liệu lấy từ `services/<service>/…`.
  - Import với alias `<service><tầng>`: `walletdto`, `walletsvc` (tránh trùng `dto` / `service` của service đang import).
  - Ngoại lệ: kiểu gắn với xác thực (`auth.User` — response verify của plexo-admin-service) nằm trong `auth` cùng middleware.
- **Import trong service**: package trùng tên với package của service hoặc thư viện ngoài dùng alias `common<tên>` chữ thường — `commonauth`, `commonconfig`, `commonrepo` (`repository`), `commonredis` (`redis`); trong chính thư viện, `go-redis` import với tên `goredis`.
- **Phát hành**: làm việc trên `main`, phát hành bằng tag semver `v0.MINOR.PATCH` (thay đổi phá vỡ API → tăng MINOR khi còn `v0`; quy ước đầy đủ: mục 10 — *Đánh version*); service ghim version trong `go.mod` và cập nhật bằng `go get github.com/thanhldt-plexo/plexo-common-go@<tag> && go mod tidy`.
- **Repo private**: `GOPRIVATE=github.com/thanhldt-plexo/*` (tải thẳng qua git, không qua proxy / sumdb) — local dùng quyền git của người dùng, CI / Docker dùng token GitHub App (mục 10).
- **Sửa cùng lúc với service ở local**: `src/go.work` (không commit) `use` cả thư viện lẫn các service → service build bằng bản thư viện đang sửa, không cần tag (xem [`development.md`](development.md)). Thư viện thay đổi thì chạy lại kiểm tra của mọi service trước khi phát hành.

**Cấu trúc service — chia theo tầng**

```
cmd/server/            # Entry: đọc config → logger → app.New → app.Run (tắt graceful khi SIGINT/SIGTERM)
config/                # config.json.example
internal/app/          # Wiring: repository → service → api (inject qua constructor, phụ thuộc interface)
internal/config/       # Struct config của service
internal/model/        # Model (bun, payload Redis…)
internal/dto/          # Input / output Huma + hàm chuyển model → response
internal/service/      # Nghiệp vụ: i<tên>.go (interface) + <tên>.go (triển khai) + errors.go (lỗi nghiệp vụ) + *_test.go
internal/repository/   # i<tên>.go (interface) + db/ (Postgres – bun) · redis/ · es/ … (mỗi công nghệ một thư mục)
internal/api/v1/       # Handler API v1 (thêm v2/ song song khi cần)
internal/<domain>/     # (tùy chọn) logic thuần không IO của domain, ví dụ internal/caro/ (luật, bot) + test riêng
migrations/            # SQL, bun/migrate
```

- **Hướng phụ thuộc**: `api` → `service` (interface) → `repository` (interface) ← `repository/db|redis|…`. `service` không import bun / Redis. Handler không chứa nghiệp vụ.
- **Inject qua constructor** (`NewXxxService(repo …) XxxService`), mọi thứ nối trong `internal/app/app.go`.
- **Repository generic**: interface nhúng `plexo-common-go/repository.Repository[T]` (Create, GetByUUID, Update, DeleteByUUID, List) rồi thêm hàm đặc thù; triển khai bun nhúng `plexo-common-go/repository/db.Base[T]`. Repository trả `ErrNotFound` / `ErrUniqueViolation`; service đổi sang lỗi nghiệp vụ trong `service/errors.go`.
- **Test nghiệp vụ** ở `service/*_test.go` với fake repository / fake service (không cần database).
- Gọi `plexo-admin-service` từ service khác qua `plexo-common-go/clients/admin`: verify phiên bằng token của User đang đăng nhập (`Verify`); tra thông tin User khác (tên đối thủ, xếp hạng…) bằng `LookupUsers` qua API nội bộ (`X-Internal-Key`), **không** chuyển token của người xem sang service khác (D-067).
- Endpoint không qua Huma (WebSocket) đăng ký bằng `httpserver.Server.HandleRaw`; kiểm tra `Origin` bằng `plexo-common-go/ws.OriginPatterns`.

**Kiểm tra code** (trước khi báo xong):

```bash
go build ./... && go vet ./... && go test ./... && golangci-lint run ./...   # trong mỗi service và trong plexo-common-go
```

## 14. Frontend (Next.js)

**Công nghệ** (không thêm thư viện ngoài danh sách khi chưa hỏi):

- Next.js 15 (App Router, thư mục `src/`, `output: "standalone"`), React 19, TypeScript strict.
- Tailwind CSS 3 + `tailwind-merge` + `clsx`, icon `lucide-react`, `next-themes` (dark mode) — trừ `plexo-caro-game-ui` (chỉ nền tối, xem *Caro: giao diện kiểu game* bên dưới).
- `@tanstack/react-query` v5; `formik` + `yup`; `next-intl` (`vi`, `en`; locale lưu ở cookie `NEXT_LOCALE`, **không** gắn vào URL, mặc định `vi`).
- Realtime: API `WebSocket` có sẵn của trình duyệt.
- **pnpm 12**: version dependency theo khoảng (`^`), tôn trọng `minimumReleaseAge` mặc định (không thêm ngoại lệ); script build của dependency phải được duyệt trong `pnpm-workspace.yaml` (`allowBuilds`). ESLint 9 (flat config) + Prettier (`prettier-plugin-tailwindcss`).

**Kiến trúc: Atomic Design**

```
messages/               # vi.json, en.json — mọi text trên UI
src/
  app/                  # Route (App Router) theo route group: (public), (dashboard), (game)…; page.tsx thật mỏng
    layout.tsx  Providers.tsx   # Provider gốc (ThemeProvider, QueryClientProvider…)
  components/           # UI dùng chung: atoms/ molecules/ organisms/ templates/ (mỗi tầng có index.ts)
  features/<tinh-nang>/ # api.ts  queries.ts  types.ts  schemas.ts (yup)  server.ts (chỉ phía server)  hooks/  components/
  lib/                  # API client, utils (cn), constants, i18n, query client, realtime/
  hooks/                # Hook dùng chung
  types/                # Type dùng chung
  middleware.ts         # (ứng dụng mở rộng) chưa có cookie → đăng nhập ở plexo-main-ui
```

| Tầng | Nội dung |
|---|---|
| `atoms/` | Phần tử nhỏ nhất: Button, Input, Label, Spinner… |
| `molecules/` | Ghép từ atoms, một chức năng nhỏ: FormField, Pagination… |
| `organisms/` | Khối UI hoàn chỉnh: Header, Modal, danh sách… |
| `templates/` | Bố cục trang, nhận dữ liệu qua props |

- Tầng dưới **không import** tầng trên; component trong `components/` **chỉ nhận props** (không gọi API, không import `features/` / `app/`) — ESLint kiểm tra tự động (`no-restricted-imports` trong `eslint.config.mjs`).
- Không tạo thư mục component song song (`components/ui`, `components/common`, `shared/`…). Component riêng của một tính năng nằm trong `features/<tinh-nang>/components/`.
- Mỗi loại phần dùng chung chỉ có **một** nơi: `src/lib/`, `src/hooks/`, `src/types/`.
- Component trùng nhau giữa các repo FE được chấp nhận (chưa có package UI chung).

**Quy ước code**

- File component PascalCase, mỗi component một file; hook `useXxx`. Chỉ `"use client"` khi thật sự cần; ưu tiên Server Component.
- Không hardcode text (dùng `next-intl`); form schema `yup` có message là key i18n trong `validation`.
- Lỗi validate của field chỉ hiện **từ lần submit đầu tiên** (rời field trước đó không báo đỏ), sau đó cập nhật theo giá trị đang nhập — hook `useFieldError` (`src/hooks/useFieldError.ts`); lỗi từ API hiện dưới form sau khi submit.
- Gọi API qua `apiRequest` (`src/lib/api-client.ts`): trình duyệt dùng cookie (`credentials: "include"`), server truyền `token`; lỗi ném `ApiError` có `code` — dịch qua `useErrorMessage` (key trong `errors`).
- Điều hướng sang app FE khác dùng thẻ `<a>` / `window.location`, không dùng `next/link`; `returnTo` luôn qua `safeReturnTo` (chỉ đường dẫn tương đối).
- **Mỗi UI một bản sắc riêng**: không có package UI dùng chung — mỗi repo FE tự quản lý bộ giao diện (layout, component, theme) phù hợp ngữ cảnh của mình (ví dụ game có layout giải trí riêng); component giống nhau giữa các repo ở giai đoạn đầu được chấp nhận. Thứ các UI phải thống nhất là **hợp đồng chung**: API của BE, cookie phiên (`SESSION_COOKIE_NAME`), đăng nhập tập trung ở `plexo-main-ui` (`/login?returnTo=`).
- Ứng dụng mở rộng không có trang đăng nhập riêng: `middleware.ts` (chưa có cookie) và layout (phiên hết hạn) chuyển sang `plexo-main-ui` `/login?returnTo=<basePath + đường dẫn hiện tại>`.
- Đếm ngược theo mốc thời gian server gửi dùng chung `src/hooks/useCountdown`; "bây giờ" theo giờ server cho phần hiển thị khác (thời gian tương đối, số ngày còn lại) dùng `src/hooks/useServerNow`.
- Realtime qua `src/lib/realtime` (`GameSocket` tự kết nối lại + `RealtimeProvider`, một kết nối mỗi tab); logic nghiệp vụ ở hook trong `features/<tính năng>/hooks`.
- Responsive từ mobile; mọi màn hình có trạng thái loading / empty / error.
- Màn hình mới / đổi màn hình: prototype HTML trong [`docs/prototypes/`](prototypes/README.md) được chốt trước khi code; prototype dùng đúng class Tailwind, icon lucide và text `vi` như code.

**Caro: giao diện kiểu game** (`plexo-caro-game-ui`, SPEC-0012, D-063; quy ước chốt ở [CP-04-2](../task-phases/phase-04/cp-04-2-caro-ui-foundation.md), D-068 – D-070) — riêng repo này, ngoài các quy ước trên:

- **Khung ngang:** mọi màn vẽ trong một khung logic **960 × 540** (`StageTemplate`), co giãn đều bằng `transform: scale(k)` cho vừa vùng an toàn (`env(safe-area-inset-*)`), `k = min(rộng / 960, cao / 540)` — `useStageScale()` trả `k`. Class Tailwind tính theo px logic (khớp prototype); chỗ tự tính vị trí từ `getBoundingClientRect` phải chia `k`. Tooltip, hộp thoại, bảng phủ nằm **trong** khung (không portal ra `body`) để co giãn cùng khung; chỉ màn chắn toàn màn hình và thông báo xoay ngang phủ cả trang theo px thật. Không cuộn trang; danh sách dài dùng `ScrollArea` (ẩn thanh cuộn, mờ mép 28 px).
- **Thang chữ:** `tailwind.config.ts` thay hẳn thang `fontSize` mặc định: `xs` 17 · `sm` 18 · `base` 20 · `lg` 22 · `xl` 26 · `2xl` 30 · `3xl` 36 · `4xl` 44 · `5xl` 52 (px logic). Chữ nhỏ nhất 17 px logic để còn ≥ 11 px thật khi cạnh ngắn màn hình 360 px (`k` = 0,667); không dùng `text-[<n>px]` nhỏ hơn 17. Phông Nunito qua `next/font/google` (biến `--font-game`, class `font-game`).
- **Một giao diện nền tối:** không có `next-themes`, không có chủ đề sáng / tối; màu bản sắc (`stage`, `ink-x`, `ink-o`…) khai báo trong `tailwind.config.ts`.
- **Toàn màn hình:** Fullscreen API trên `document.documentElement` (không dùng fullscreen của Phaser); dạng ứng dụng (`display-mode: standalone | fullscreen`, `navigator.standalone`) coi như toàn màn hình; không có Fullscreen API (iPhone) → màn chắn hướng dẫn thêm vào Màn hình chính — nhận biết theo khả năng trình duyệt, không đọc User-Agent (`features/stage`).
- **Cổng vào game phía trình duyệt** (`GameEntry`): `GET /me` qua react-query (`useMeQuery`, không tự thử lại, chờ tối đa 10 s — quá giờ là lỗi mạng) rồi mới mở WebSocket, chờ `session.ready` tối đa 10 s; màn cần dữ liệu người chơi đọc `useMe()`, đọc lại bằng `invalidateQueries(meKeys.me)`. Không có Server Component gọi API.
- **Phaser** (bàn cờ, từ M6): `phaser@^4.3.0`; mã Phaser chỉ ở `src/features/board/` (ESLint chặn import `phaser` ở chỗ khác); component bọc nạp `import("phaser")` trong `useEffect`, mỗi màn có bàn cờ một `Phaser.Game`, hủy khi rời màn; React giữ trạng thái trận, cảnh chỉ vẽ và báo ô được chọn.

**Kiểm tra code** (trước khi báo xong):

```bash
pnpm typecheck && pnpm lint && pnpm format:check && pnpm build
```
