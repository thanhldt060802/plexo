# PH-04/M2 — `plexo-admin-service`: API nội bộ tra User; admin / wallet / gift nâng `plexo-common-go` `v0.2.0`

| | |
|---|---|
| **Trạng thái** | Đang làm |
| **Spec / DoD** | [Mốc M2](phase.md#mốc) — Backlog B5, B9a · D1 (admin, wallet, gift trên local), D2, D4 (phía admin-service), D13 (contract admin, deployment) |
| **Nhánh** | `phase-04/m2-admin-internal-user-api` (repo `plexo`, `plexo-admin-service`, `plexo-wallet-service`, `plexo-gift-service`) |
| **PR** | — |
| **Checkpoint** | [CP-04-1](cp-04-1-admin-internal-user-lookup.md) — Đã duyệt 2027-01-01 (D-067) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M2 — Xong ở local, sẵn sàng review |

<!-- File mốc là nhật ký: không chép kế hoạch, link về mốc trong phase.md. Mỗi vai trò chỉ ghi thêm vào mục của mình [WF-10a], [DC-5a].
     Trạng thái [WF-2f]: Chưa làm → Đang làm ⇄ Chờ làm rõ → Chờ PR → Đã merge → Đã kiểm trên dev | Hoãn.
     Bảng đầu do implementer cập nhật, trừ Đã kiểm trên dev do tester đặt [WF-10b]. Mục không phát sinh thì không ghi [DC-10b]. -->

## Triển khai

Theo [CP-04-1](cp-04-1-admin-internal-user-lookup.md#thiết-kế-chi-tiết) đã duyệt (1A · 2a · 3a · 4a · 5a, D-067); không có lựa chọn kỹ thuật mới ngoài checkpoint.

**`plexo-admin-service`** (`425c941`):

- HTTP server nội bộ thứ hai **trong cùng tiến trình**, theo khuôn `plexo-wallet-service` (`internal/app/app.go`): `config.InternalHTTP` (`internal_http`: port 8080 trong container, local 8102, base `/admin/internal`, không CORS), `config.Internal` (`internal.api_keys`), chạy song song server công khai bằng `runner.Run(ctx, a.http, a.internal)`; `/admin/internal/health` kiểm database.
- `internal/api/internalv1/` (`v1.go`, `user.go`): `GET /admin/internal/v1/users?uuids=…` với `auth.InternalKeyGuard(cfg.Internal)`; dùng lại `dto.ListUsersInput` (1 – 100, `maxItems:"100"`) và `service.GetMany` của API công khai — UUID sai định dạng / thiếu / quá 100 → 422 `VALIDATION_FAILED`, UUID không tồn tại bị bỏ qua.
- `dto.ListUsersOutput.Body` đổi sang `admindto.UsersResponse` dùng chung (`Items []auth.User`) — body API công khai `GET /admin/v1/users` không đổi (đã kiểm bằng curl).
- Test: `internal/dto/user_test.go` (`maxItems` của `uuids` = `admindto.MaxUserUUIDs` — struct tag không dùng được hằng); `internal/api/internalv1/user_test.go` (server `httpserver` thật + service thật, repo giả: khóa đúng / thiếu / sai / khóa rỗng trong config, 422, đúng 100 và 101 UUID, không lộ `password_hash`; gọi bằng `clients/admin.LookupUsers` của `v0.2.0`).
- `config/config.json.example` (local: `internal_http` 8102, `internal.api_keys.caro`), `Dockerfile` (`EXPOSE 8000 8080`), `README.md`.
- `go.mod`: `plexo-common-go` `v0.1.4` → `v0.2.0`.

**`plexo-wallet-service`** (`16bdc74`), **`plexo-gift-service`** (`f1dc1d1`): chỉ nâng `plexo-common-go` lên `v0.2.0` (`go get …@v0.2.0 && go mod tidy`, `GOWORK=off`), không đổi code — D1 có hiệu lực cho hai BE này.

**Repo `plexo`** — khóa nội bộ caro → admin và cấu hình mẫu:

- `scripts/placeholders.reqvar`: `shared.service.internal.caro.admin.api_key  gen` (mọi môi trường); `scripts/setup-stack.sh` không cần sửa (đọc khai báo chung).
- `service/plexo-admin-service/config/config.json.{dev,prod}.example`: `internal_http` (8080, `/admin/internal`), `internal.api_keys.caro`.
- `service/plexo-caro-game-service/config/config.json.{dev,prod}.example`: `services.admin.internal_base_url` (`http://plexo-admin-service:8080/admin/internal/v1`), `services.admin.api_key`. Thêm ngay ở M2 để việc trên server (D-059) làm một lần cho cả hai bên; caro bản hiện tại (`plexo-common-go` `v0.1.4`) bỏ qua hai khóa này (viper không báo khóa lạ). File mẫu local trong repo caro (`config/config.json.example`) và code caro đổi ở M3.
- `service/docker-compose.yaml`: chỉ thêm chú thích cổng nội bộ của admin (không publish cổng, không label Traefik) — định nghĩa service không đổi.

**Tài liệu đã cập nhật:** [`contracts/plexo-admin-service.md`](../../docs/contracts/plexo-admin-service.md) (mục *API nội bộ*), [`architecture.md`](../../docs/architecture.md) (sơ đồ §1: mũi tên caro → admin nội bộ; bảng routing §2; port local §2; ví dụ API nội bộ §12), [`repositories/plexo-admin-service.md`](../../docs/repositories/plexo-admin-service.md) (đầu trang, tính năng, cấu trúc, cấu hình), [`development.md`](../../docs/development.md) (API doc / URL nội bộ 8102; ghi chú tắt / bật Postgres theo D-066), [`deployment.md`](../../docs/deployment.md) (*Khai báo secret*: khóa API nội bộ theo cặp, cặp `caro.admin`).

**Ảnh hưởng server** [EN-3a] — **có**, dev (prod chưa deploy — D-062; khi phát hành prod làm cùng thứ tự). Theo D-059, làm **trước khi merge PR `plexo-admin-service`**:

| Thứ tự | Việc | Ghi chú |
|---|---|---|
| 1 | Merge PR repo `plexo` vào `main` | Chỉ cấu hình mẫu / tài liệu; an toàn với image đang chạy |
| 2 | Trên server: `cd /srv/plexo/dev && git checkout main && git pull` | |
| 3 | `bash scripts/setup-stack.sh dev` | In `+ shared.service.internal.caro.admin.api_key=…` (secret mới, tự sinh); sinh lại `service/plexo-admin-service/config/config.json` (có `internal_http`, `internal`) và `service/plexo-caro-game-service/config/config.json` (có `services.admin.internal_base_url`, `api_key`) |
| 4 | `infrastructure/*/setup.sh dev` | Không cần — không đổi tài khoản Postgres / Redis (chạy lại cũng không sao) |
| 5 | `docker compose up -d` tầng `service/` | Định nghĩa compose không đổi nên không tạo lại container; admin / caro đang chạy bỏ qua khóa mới, không cần restart |
| 6 | Merge PR `plexo-admin-service` vào `develop` → CI deploy image mới (tạo lại container, đọc config mới) | Kiểm: `docker exec plexo-dev-plexo-admin-service wget -qO- http://localhost:8080/admin/internal/health`; gọi thử theo [`deployment.md` → *Vận hành*](../../docs/deployment.md#vận-hành) (khóa lấy trên server) |
| — | PR `plexo-wallet-service`, `plexo-gift-service` | Không phụ thuộc cấu hình mới, merge được bất kỳ lúc nào sau bước 1 |

Nếu image admin mới lỡ chạy với config cũ (chưa có `internal_http` / `internal`): service vẫn lên, server nội bộ nghe cổng ngẫu nhiên và mọi lời gọi bị 403 — không ảnh hưởng API công khai; chạy bước 2–3 rồi `docker compose restart plexo-admin-service` trong `service/`. M3 (caro dùng `LookupUsers`) chỉ merge sau khi M2 lên dev.

## Kiểm thử local

Tầng 1, máy local, 2027-01-01, nhánh `phase-04/m2-admin-internal-user-api`. Lệnh Go dùng `GOWORK=off` (theo `go.mod`, `plexo-common-go` `v0.2.0` từ GitHub); caro không đổi ở mốc này.

| Ca | Lệnh / cách làm | Kết quả |
|---|---|---|
| Build, vet, test, lint admin / wallet / gift (D2) | Trong từng repo: `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...` | ✅ mọi package `ok`, lint `0 issues` cả ba repo |
| caro vẫn build theo `go.mod` | `GOWORK=off go build ./...` trong `plexo-caro-game-service` (`v0.1.4`, chưa đổi) | ✅ |
| Test API nội bộ (D4) | `TestLookupUsers`, `TestLookupUsersWithSharedClient` (`internal/api/internalv1`), `TestListUsersInputMaxItemsMatchesShared` (`internal/dto`) | ✅. Đổi tạm `maxItems` thành 99 → cả `TestListUsersInputMaxItemsMatchesShared` và ca *đúng MaxUserUUIDs → 200* lỗi — test bắt đúng |
| Sinh khóa bằng script trung tâm | `bash scripts/setup-stack.sh local` | ✅ `thêm 1`: `shared.service.internal.caro.admin.api_key`; `config.json` local của admin có `internal_http` 8102, `internal.api_keys.caro` đã điền |
| E2E API nội bộ với admin thật (Postgres / Redis local) | Chạy admin, gọi `GET http://localhost:8102/admin/internal/v1/users` | ✅ khóa caro → admin: 200, 2 User (`player1`, `player2`), bỏ UUID không tồn tại; thiếu khóa / sai khóa / khóa cặp caro → wallet: 403 `AUTH_INVALID_INTERNAL_KEY`; `uuids=abc`, 101 UUID, thiếu `uuids`: 422 `VALIDATION_FAILED`; đường dẫn nội bộ trên cổng công khai 8002: 404; log `internal call caller=caro`; `/admin/internal/health` 200; OpenAPI `/admin/internal/openapi.json` có `uuids` `minItems 1` / `maxItems 100`, security `internalKey`; API công khai `GET /admin/v1/users` (cookie phiên) trả body như cũ |
| D1 — `docker restart` Postgres khi admin / wallet / gift đang chạy | Làm ấm pool (40 request song song), `docker restart plexo-local-postgres`, chờ `pg_isready`, ngay sau đó 50 request song song: admin (`/v1/users`, `/v1/auth/verify`, `/v1/extension-apps`, ghi `POST /v1/auth/register`, nội bộ `/internal/v1/users`), wallet (`/v1/me`, `/v1/me/transactions`, nội bộ `POST /internal/v1/balances`), gift (`GET /v1/codes`, ghi `POST /v1/codes`); làm hai lần | ✅ mọi request 200 / 201, không 500; `/health` năm server 200 không cần khởi động lại; log mỗi BE có `WARN postgres connection is dead, dropping it from the pool`, không có `57P01` |
| D1 — đối chứng bản cũ | Cùng cách trên với wallet build từ `develop` (`plexo-common-go` `v0.1.4`) | ❌ đúng dự kiến: 2 request `POST /wallet/internal/v1/balances` trả 500, log `FATAL: terminating connection due to administrator command (SQLSTATE=57P01)` — ca kiểm bắt đúng lỗi, bản mới đã sửa |
| D1 — dừng rồi bật Postgres | Làm ấm pool, `docker stop`, gọi API khi đang tắt, `docker start`, chờ `pg_isready`, 50 request song song như trên | Khi đang tắt: `/health` 503, API cần database 500 / 503 (đúng — không có server). Sau khi bật: ✅ mọi request 200 / 201, `/health` 200, không `57P01` trong log |

Chưa chạy (ngoài phạm vi tầng 1 của M2): caro gọi `LookupUsers` vào admin (M3); D1 với caro (M3); kiểm trên dev (tầng 2, `tester`, sau bước 6 ở *Ảnh hưởng server*).

## Lịch sử

<!-- Mỗi lần đổi trạng thái một dòng; dòng Cập nhật ở bảng đầu ghi giống dòng cuối. -->

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M2 | Bắt đầu mốc |
| 2027-01-01 | PH-04/M2 | Xong ở local, sẵn sàng review |
