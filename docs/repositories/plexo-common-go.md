# plexo-common-go

**Thư viện Go** · module `github.com/thanhldt-plexo/plexo-common-go` · repo private, không build image, không deploy

Quy ước chung: [`architecture.md` → B](../architecture.md#b-quy-ước) (mục 13 — *Thư viện chung `plexo-common-go`*).

Code hạ tầng dùng chung cho mọi repo BE (`plexo-admin-service`, `plexo-caro-game-service`, `plexo-notification-service`, `plexo-wallet-service`, `plexo-gift-service` và service sau này), để các service chỉ chứa nghiệp vụ. Không chứa nghiệp vụ của service nào, không import code của service.

## Cấu trúc

| Package | Nội dung |
|---|---|
| `apperror` | Lỗi chuẩn RFC 9457 (`application/problem+json`) kèm `code` |
| `auth` | Lấy token từ cookie / `Authorization: Bearer`; middleware `RequireSession(cfg, verifier)`, `RequireAdminKey(cfg)`, `AllowAdminKey(cfg)`, `RequireInternalKey(cfg)` (API nội bộ, `X-Internal-Key`); `Guard` (`SessionGuard`, `AdminKeyGuard`, `SessionOrAdminKeyGuard`, `InternalKeyGuard` — chuỗi middleware + security OpenAPI, `guard.Protect(op)`; [`architecture.md` mục 12](../architecture.md#12-xác-thực)); `SecuritySchemes()` (httpserver gắn vào OpenAPI); `UserFrom(ctx)` / `TokenFrom(ctx)` / `IsAdmin(ctx)` / `CallerFrom(ctx)` |
| `clients/admin` | Client gọi `plexo-admin-service`: `Verify` bằng token của User (API công khai `base_url`; cũng là `auth.Verifier` của service khác); `LookupUsers` tra nhiều User qua API nội bộ (`internal_base_url` — port 8080 của admin-service, `api_key` = khóa bên gọi → admin, 1 – 100 UUID; CP-04-1, D-067). Lỗi 4xx có `code` của API nội bộ → `*apperror.Problem`, mạng / 5xx → `ErrUnavailable` |
| `clients/wallet` | Client gọi API nội bộ `plexo-wallet-service` từ service game (đọc số dư `Balances`, giữ / chia / hủy cược, `InsufficientUsers`) |
| `config` | Đọc `config.json` bằng viper |
| `database` | Kết nối Postgres bằng bun (ghép DSN từ từng trường, escape mật khẩu) + chạy migration. Pool kiểm kết nối rỗi trước khi dùng lại (`ResetSession`: đọc thử không chặn trên socket — `conncheck_unix.go`): kết nối đã bị Postgres đóng (`57P01`, EOF, lỗi socket) → `driver.ErrBadConn`, `database/sql` bỏ và lấy kết nối khác (D-066) |
| `httpserver` | HTTP server Huma (`humago`): middleware request id / log / recover / CORS, `/health`, `/docs` (kèm security scheme `session` / `adminKey` / `internalKey`), `HandleRaw` cho endpoint không qua Huma |
| `logger` | `log/slog` (JSON / text); ghi thêm ra file tùy chọn (`file`), xoay vòng theo `rotate` (`daily` / `hourly` — chèn kỳ vào tên: `console-2026-12-23.log`, `console-2026-12-23-15.log`) và chia phần khi vượt `max_size_mb` (`console-2026-12-23.1.log`…; khởi động lại trong kỳ thì ghi tiếp phần cuối). Không tự xóa file cũ — dọn là việc của hạ tầng (`plexo/scripts/clean-logs.sh`) |
| `pagination` | Tham số / kết quả phân trang `{items, page, page_size, total}` |
| `redis` | Kết nối Redis (go-redis, ACL user) — trong service import với tên `commonredis` |
| `repository`, `repository/db` | `Repository[T]` generic, `ErrNotFound`, `ErrUniqueViolation`; triển khai bun `Base[T]` |
| `runner` | Chạy song song các thành phần dài hạn (HTTP server, worker…), dừng theo context |
| `ws` | `OriginPatterns` kiểm tra `Origin` cho WebSocket |
| `services/admin/dto` | ↔ `plexo-admin-service/internal/dto`: `UsersResponse` (`{items: [User]}` của tra nhiều User, công khai và nội bộ), `MaxUserUUIDs` (100) |
| `services/gift/dto` | ↔ `plexo-gift-service/internal/dto`: hợp đồng gọi handler giftcode `HandlerRequest` / `HandlerResponse` (spec 0008) |
| `services/wallet/dto` | ↔ `plexo-wallet-service/internal/dto`: chi tiết giao dịch `Details` / `Field` / `Item` / `Text`, `BalancesRequest` / `BalancesResponse`, `HoldBetRequest`, `SettleBetRequest`, `Bet` + trạng thái ván |
| `services/wallet/service` | ↔ `plexo-wallet-service/internal/service/errors.go`: mã lỗi `WALLET_*` |

`services/<service>/<tầng>` là thành phần riêng của một service mà service khác cũng cần, soi gương `internal/<tầng>` của service sở hữu — quy tắc ở [`architecture.md`](../architecture.md) mục 13 (*Thư viện chung*).

## Quy ước code

### Dùng trong service

```bash
go get github.com/thanhldt-plexo/plexo-common-go@<tag> && go mod tidy   # kèm các biến GOPRIVATE / GIT_CONFIG_* / GOWORK=off, xem development.md
```

```go
import "github.com/thanhldt-plexo/plexo-common-go/httpserver"
```

- Repo private: lệnh tải module chạy kèm `GOPRIVATE=github.com/thanhldt-plexo/*` và git qua SSH (đặt theo từng lệnh, không dùng `go env -w` / `git config --global`) — cách làm ở [`development.md`](../development.md). `GOWORK=off` để cập nhật `go.mod` / `go.sum` theo tag thật thay vì bản trong `src/go.work`.
- CI / Docker của service tải bằng token GitHub App — xem [`deployment.md`](../deployment.md) (*GitHub: secrets và variables*).
- `.golangci.yml` của service khai báo module này trong `goimports.local-prefixes` (nhóm import riêng).
- Package trùng tên với package của service hoặc thư viện ngoài thì import với alias `common<tên>` (chữ thường): `commonauth`, `commonconfig`, `commonrepo` (`repository`), `commonredis` (`redis`, trùng `go-redis` và `internal/repository/redis`).

### Phát triển và phát hành

- Làm việc trên `main` (không có nhánh `develop`, không deploy). CI (`.github/workflows/ci.yaml`) chạy build / vet / lint / test trên push `main`, pull request và tag.
- Sửa cùng lúc với service ở local: `src/go.work` của workspace `plexo` `use` thư viện và các service — service build bằng bản đang sửa, không cần tag (xem [`development.md`](../development.md)). Trước khi phát hành, chạy kiểm tra của **mọi** service.
- Phát hành: tag semver `v0.MINOR.PATCH` trên `main` (thay đổi phá vỡ API → tăng MINOR khi còn `v0`, còn lại PATCH; lên `v2+` phải đổi đường dẫn module — xem [`architecture.md`](../architecture.md) mục 10 *Đánh version*), rồi cập nhật từng service bằng `go get …@<tag> && go mod tidy` và push `develop` của service đó.

```bash
git tag v0.2.0 && git push origin tag v0.2.0
```

### Kiểm tra code

```bash
go build ./... && go vet ./... && go test ./... && golangci-lint run ./...
```
