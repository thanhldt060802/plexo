<h1>Plexo</h1>

**Plexo** là hệ sinh thái ứng dụng cá nhân: một ứng dụng chính và các ứng dụng mở rộng (game…) dùng chung **một tài khoản, một lần đăng nhập** — đăng nhập ở Plexo rồi mở bất kỳ ứng dụng nào mà không phải đăng nhập lại.

- 🌐 **Bản chính thức**: [plexo.thanhldt.site](https://plexo.thanhldt.site) · bản thử nghiệm: [plexo-dev.thanhldt.site](https://plexo-dev.thanhldt.site)
- 🎮 **Ứng dụng hiện có**: Cờ Caro — chơi với máy, chơi online (ghép ngẫu nhiên hoặc phòng riêng), realtime, lịch sử và xem lại trận.

## Tính năng

| | |
|---|---|
| **Tài khoản dùng chung** | Đăng ký / đăng nhập một lần cho mọi ứng dụng; phiên an toàn bằng cookie `httpOnly`, đăng xuất ở một nơi là thoát mọi nơi |
| **Ứng dụng mở rộng** | Danh sách ứng dụng quản lý tập trung; mỗi ứng dụng là một app riêng nhưng cùng origin |
| **Cờ Caro** | Bot, chơi online realtime qua WebSocket, đồng hồ lượt phía server, kết nối lại không mất trận, lịch sử + xem lại từng nước, thống kê |
| **Đa ngôn ngữ, giao diện sáng / tối** | Tiếng Việt / English, responsive từ mobile |

## Công nghệ

| Mảng | Công nghệ |
|---|---|
| Backend | Go 1.26 · Huma v2 (OpenAPI tự sinh) · bun (PostgreSQL) · go-redis · WebSocket (`coder/websocket`) · `log/slog` |
| Frontend | Next.js 15 (App Router) · React 19 · TypeScript · Tailwind CSS · TanStack Query · next-intl · Atomic Design |
| Dữ liệu | PostgreSQL 18 (mỗi service một database) · Redis 8 (phiên đăng nhập, trạng thái realtime) |
| Hạ tầng | Docker Compose · Traefik v3 · Cloudflare Tunnel (không mở port, HTTPS do Cloudflare) · server homelab |
| CI/CD | GitHub Actions · Docker Hub · self-hosted runner (tự deploy môi trường dev) · thông báo Telegram |

## Kiến trúc tổng quan

```
 Người dùng ──HTTPS──▶ Cloudflare ──Tunnel──▶ Traefik ─┬─▶ plexo.thanhldt.site       /             plexo-main-ui (Next.js)
                                                       │                           /games/caro   plexo-caro-game-ui (Next.js)
                                                       └─▶ api-plexo.thanhldt.site   /admin        plexo-admin-service (Go)
                                                                                   /caro-game    plexo-caro-game-service (Go)
                                                                                   /notification plexo-notification-service (Go)
                                                                                   /wallet       plexo-wallet-service (Go)
                                                                                   /gift         plexo-gift-service (Go)
                                                           PostgreSQL + Redis (mỗi service dữ liệu riêng)
```

Microservice nhỏ, mỗi service một repository, dữ liệu riêng và giao tiếp qua API; `plexo-admin-service` là nguồn sự thật duy nhất về User và xác thực tập trung. Mỗi môi trường (prod / dev) là một stack độc lập trên cùng server.

| Repository | Vai trò |
|---|---|
| `plexo` (repo này) | Tài liệu, hạ tầng (`infrastructure/`) và cấu hình deploy (`service/` cho BE, `ui/` cho FE) |
| `plexo-common-go` | Thư viện Go dùng chung cho các BE (cấu hình, HTTP server, xác thực, Postgres / Redis…) |
| `plexo-admin-service` | User, đăng nhập / xác thực tập trung, ứng dụng mở rộng |
| `plexo-caro-game-service` | Engine game Caro, bot, ghép trận, realtime, lịch sử, thống kê |
| `plexo-notification-service` | Thông báo (đang phát triển) |
| `plexo-wallet-service` | Ví Plexo Coin (PXC): số dư, giao dịch, tiền cược |
| `plexo-gift-service` | Giftcode: nhập code nhận quà từ nhiều service |
| `plexo-main-ui` | Ứng dụng chính: đăng nhập, đăng ký, danh sách ứng dụng |
| `plexo-caro-game-ui` | Giao diện game Caro |

Repo `plexo` public; các repo source code và thư viện private trong organization `thanhldt-plexo`. Khi phát triển, repo `plexo` là thư mục workspace và các repo đó được clone vào `src/` của nó (đã ignore) — xem [`docs/development.md`](docs/development.md).

## Tài liệu

| Tài liệu | Nội dung |
|---|---|
| [`docs/architecture.md`](docs/architecture.md) | Kiến trúc chung và mọi quy ước code / hạ tầng |
| [`docs/specs/`](docs/specs/README.md) | Đặc tả nghiệp vụ đã chốt (tài khoản, phiên, Caro…) |
| [`docs/requirements/`](docs/requirements/README.md) | Yêu cầu gốc (REQ) và đối chiếu với spec, từ Phase 4 |
| [`docs/contracts/`](docs/contracts/) | API, message WebSocket, mã lỗi hiện hành của từng service |
| [`docs/repositories/`](docs/repositories/) | Từng repo: mục đích, cấu trúc, dữ liệu, cấu hình, quy ước code |
| [`docs/development.md`](docs/development.md) | Chạy local |
| [`docs/deployment.md`](docs/deployment.md) | Dựng môi trường trên server, phát hành, vận hành |
| [`docs/release.md`](docs/release.md) | Quy trình phát hành nhiều repo: bộ phiên bản, thứ tự deploy, migration an toàn, checklist; ghi chú phát hành ở [`docs/releases/`](docs/releases/README.md) |
| [`docs/operations.md`](docs/operations.md) | Vận hành nghiệp vụ: thao tác quản trị qua API, xử lý sự cố thường gặp |
| [`docs/glossary.md`](docs/glossary.md) | Thuật ngữ vi / en và mã dùng trong API / DB |
| [`tests/regression/`](tests/regression/README.md) | Bộ kiểm thử hồi quy — 25 ca luồng chính, chạy một lệnh trên local / dev |
| [`task-phases/`](task-phases/README.md) | Các phase triển khai (mục lục, trạng thái, vấn đề chưa đóng); Phase 1–3 ở [`task-phases/legacy/`](task-phases/legacy/README.md) |
| [`task-phases/backlog.md`](task-phases/backlog.md) | Tồn đọng kỹ thuật, cải tiến và việc vận hành chưa làm |
| [`task-phases/decisions.md`](task-phases/decisions.md) | Mục lục các quyết định đã chốt và nơi ghi lý do |
| [`access.md`](access.md) | Quyền truy cập theo môi trường (local / dev / prod) |
| [`AGENTS.md`](AGENTS.md), [`.charter/`](.charter/) | Điểm vào cho AI agent; luật và vai trò từ charter-kit (submodule ghim tag) |
