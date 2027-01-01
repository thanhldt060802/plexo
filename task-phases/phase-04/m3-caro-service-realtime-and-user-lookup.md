# PH-04/M3 — `plexo-caro-game-service`: `keepAlive`, tra User qua API nội bộ, test khởi tạo Player, nâng common-go

| | |
|---|---|
| **Trạng thái** | Đang làm |
| **Spec / DoD** | [Mốc M3](phase.md#mốc) — SPEC-0013 §Service · Backlog B6, B9b · D1 (caro), D2, D3, D4 (phía caro), D6 |
| **Nhánh** | `phase-04/m3-caro-service-realtime-and-user-lookup` (repo `plexo`, `plexo-caro-game-service`) |
| **PR** | — |
| **Checkpoint** | [CP-04-1](cp-04-1-admin-internal-user-lookup.md) — Đã duyệt 2027-01-01 (B9b) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M3 — B6, B9b, test SPEC-0013 xong ở local, mốc sẵn sàng review |

<!-- File mốc là nhật ký: không chép kế hoạch, link về mốc trong phase.md. Mỗi vai trò chỉ ghi thêm vào mục của mình [WF-10a], [DC-5a].
     Trạng thái [WF-2f]: Chưa làm → Đang làm ⇄ Chờ làm rõ → Chờ PR → Đã merge → Đã kiểm trên dev | Hoãn.
     Bảng đầu do implementer cập nhật, trừ Đã kiểm trên dev do tester đặt [WF-10b]. Mục không phát sinh thì không ghi [DC-10b]. -->

## Triển khai

Code: `plexo-caro-game-service` nhánh `phase-04/m3-caro-service-realtime-and-user-lookup`, commit `37a4197`.

**B6 — `keepAlive` không dừng sau lỗi tạm** (`internal/api/v1/realtime.go`, D3)

- Nguyên nhân: nhánh `reverify` gọi `closeUnauthenticated` rồi `return` vô điều kiện; `closeUnauthenticated` giữ kết nối khi lỗi tạm (admin-service không phản hồi) nhưng vòng lặp đã thoát → không ping, không verify lại tới khi kết nối đóng.
- Sửa: `closeUnauthenticated` trả `bool` (đã đóng hay chưa); `keepAlive` chỉ `return` khi ctx hủy, ping lỗi, hoặc phiên thật sự hết hạn (`auth.ErrUnauthenticated` → `error` `AUTH_UNAUTHENTICATED` + đóng 4401). Lỗi tạm: log `ws: verify session failed`, ticker chạy tiếp. Nhánh `match.move` giữ hành vi cũ (lỗi tạm → bỏ nước đó, giữ kết nối).
- Chu kỳ ping / verify thành field `pingEvery` / `reverifyEvery` của `RealtimeHandler` (mặc định 20s / 60s như cũ) để test chạy chu kỳ ngắn.

**B9b — tra tên User qua API nội bộ** ([CP-04-1](cp-04-1-admin-internal-user-lookup.md), D-067; D4 phía caro)

- Nâng `plexo-common-go` `v0.1.4` → **`v0.2.0`** (`GOWORK=off go get …@v0.2.0 && go mod tidy`, theo `development.md` — `GOPRIVATE` + `insteadOf` SSH theo lệnh). Cùng lúc caro có sửa pool Postgres của M1 (D-066, D1).
- `service.UserDirectory` đổi sang `LookupUsers(ctx, uuids)` (= `admin.Client.LookupUsers`); bỏ tham số `token` ở `HistoryService.List` / `Get`, `RankingService.Leaderboard`, handler `match.go`, `ranking.go` không còn gọi `auth.TokenFrom`. Rà: không còn `GetUsers`, `TokenFrom`, `/admin/v1/users` trong caro. Token người chơi chỉ còn dùng để verify phiên của chính kết nối (`Verify`). Tên trong phòng chờ / màn chơi lấy từ User đã verify của từng kết nối — không tra thêm, không đổi.
- Quyết định nhỏ trong phạm vi CP-04-1: hàm `lookupUsers` (`internal/service/history.go`) đổi lỗi 4xx của API nội bộ (khóa sai, tham số sai — `*apperror.Problem` theo client) thành lỗi nội bộ → người xem nhận 500 `INTERNAL_ERROR`, log `lookup users: AUTH_INVALID_INTERNAL_KEY (403): …`; không kết nối được (`ErrUnavailable`) vẫn 503. Lý do: thử ở local với khóa sai, caro trả nguyên `403 AUTH_INVALID_INTERNAL_KEY` cho người chơi — lỗi cấu hình của caro không phải lỗi quyền của người xem (D-058: sửa đúng tầng). Client thư viện giữ nguyên như CP-04-1.
- Cấu hình: `config/config.json.example` của repo caro (local) thêm `services.admin.internal_base_url` (`http://localhost:8102/admin/internal/v1`), `api_key` (`{shared.service.internal.caro.admin.api_key}`). File mẫu dev / prod ở repo `plexo` đã có từ M2 (nhánh `phase-04/m2-admin-internal-user-api`, `service/plexo-caro-game-service/config/config.json.{dev,prod}.example`): cùng khóa, cùng placeholder, địa chỉ `http://plexo-admin-service:8080/admin/internal/v1` — khớp. Placeholder `shared.service.internal.caro.admin.api_key` trong `scripts/placeholders.reqvar` cũng ở M2; nhánh này tạo từ `main` nên chưa có hai thay đổi đó — chúng vào `main` khi PR M2 merge (trước M3).
- Sau M3, caro build lại được qua `src/go.work` (common-go `main` = `v0.2.0`).

**SPEC-0013 §Service — test khởi tạo Player** (D6, đúng 3 test)

| Ca SPEC-0013 | Test | Cách làm |
|---|---|---|
| Khởi tạo Player lỗi → `GET /me` trả lỗi, không có dữ liệu | `TestGetMeFailsWhenPlayerInitFails` (`internal/api/v1/player_test.go`) | Server Huma thật (`httpserver`, `SessionGuard`), `PlayerService.Ensure` giả lỗi → 500 `INTERNAL_ERROR` `application/problem+json`, body không có `user` / `player` / `stats` / `ranking` / `next_season` |
| WebSocket bị từ chối khi khởi tạo Player lỗi | `TestRealtimeRejectsWhenPlayerInitFails` (`internal/api/v1/realtime_test.go`) | `RealtimeHandler` thật sau `httptest`, `websocket.Dial` → không upgrade, HTTP 500 problem `INTERNAL_ERROR` |
| Khởi tạo đồng thời cùng User chỉ có một bản ghi | `TestEnsurePlayerConcurrentSameUser` (`internal/repository/db/player_test.go`) | Postgres thật: 20 goroutine gọi `service.NewPlayerService(db.NewPlayerRepository(…)).Ensure` cùng User → mọi lời gọi thành công, cùng `uuid`, bảng có đúng 1 dòng; gọi lại vẫn trả Player đó |

- Test thứ ba cần Postgres thật (tính nguyên tử nằm ở `INSERT … ON CONFLICT (user_uuid) DO NOTHING` + ràng buộc unique, fake repository không chứng minh được): theo mẫu `plexo-common-go/repository/db` — đọc `PLEXO_TEST_DATABASE_DSN`, thiếu thì bỏ qua; mỗi lần chạy tạo schema `caro_test_<ns>`, dựng bảng từ `migrations/20261120000001_create_players.up.sql`, xóa khi xong.
- D6 yêu cầu CI chạy và đạt kể cả `-race`, trong khi CI của caro chỉ chạy `go test ./...` và không có Postgres → job `checks` (`.github/workflows/release.yaml`) thêm service container `postgres:18-alpine` (tài khoản thử, chỉ tồn tại trong job), `PLEXO_TEST_DATABASE_DSN`, và `go test -race`. Ghi D-071.
- Thêm (không thuộc 3 test D6): `TestKeepAlive` (D3, hai ca), `TestLookupUsers` (`internal/service/history_test.go`: 4xx → lỗi nội bộ, `ErrUnavailable` giữ nguyên).

**Tài liệu đã cập nhật:** [`docs/repositories/plexo-caro-game-service.md`](../../docs/repositories/plexo-caro-game-service.md) (luồng *WebSocket* theo B6, *Khởi tạo Player*, *Tên User*; cấu hình `services.admin.internal_base_url` / `api_key`; *Quy ước code*: test tích hợp, test realtime), [`docs/architecture.md`](../../docs/architecture.md#1-thành-phần) (sơ đồ mục 1: caro → admin tách verify bằng token / tra User bằng `X-Internal-Key` — cùng nội dung với dòng M2 đã sửa, merge không xung đột), [`docs/operations.md`](../../docs/operations.md#3-sự-cố-thường-gặp) (dòng *admin-service chết*; dòng mới *Caro lịch sử / xếp hạng lỗi 500 do khóa nội bộ*), D-071 trong [`decisions.md`](../decisions.md); `README.md` của repo caro (chạy local cần API nội bộ admin, biến `PLEXO_TEST_DATABASE_DSN`). Contract caro không đổi (API, event giữ nguyên). `architecture.md` mục 13 (quy ước gọi admin-service) đã ghi ở M1.

**Ảnh hưởng server** [EN-3a], D-059:

- Caro cần `services.admin.internal_base_url` / `api_key` trong `service/plexo-caro-game-service/config/config.json` trên dev, và admin-service có API nội bộ (port 8080) với `internal.api_keys.caro` — cả hai có sau khi **PR M2 đã merge, lên dev và đã chạy `bash scripts/setup-stack.sh dev`** (bước D-059 của M2). PR caro của M3 chỉ merge sau đó. Nếu caro mới chạy với config cũ: verify phiên vẫn chạy, nhưng lịch sử / xem lại / bảng xếp hạng trả 503 (`internal_base_url` trống).
- M3 không thêm secret / placeholder mới, không đổi compose. Merge PR caro → CD tự deploy image `develop`; không cần thao tác tay thêm nếu bước của M2 đã làm. Kiểm trên dev: `/caro-game/health`, tên ở lịch sử / xếp hạng, log admin có `internal call` `caller=caro`.

## Kiểm thử local

Tầng 1, máy local, 2027-01-01, nhánh `phase-04/m3-caro-service-realtime-and-user-lookup` (caro `37a4197`). E2E chạy admin-service ở nhánh `phase-04/m2-admin-internal-user-api` (`b6d6452`, checkout sẵn có của `src/plexo-admin-service`, không đổi); config local sinh bằng `setup-stack.sh local` với `placeholders.reqvar` của M2 (trả file về như cũ ngay sau đó); Postgres / Redis `plexo-local` bật bằng `start-stack.sh local`, xong tắt lại như lúc đầu.

| Ca | Lệnh / cách làm | Kết quả |
|---|---|---|
| Build, vet, test `-race`, lint (D2, tắt `go.work`) | `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...` (có `PLEXO_TEST_DATABASE_DSN` trỏ Postgres local) | ✅ mọi package `ok`, lint `0 issues` |
| Qua `src/go.work` | `go build ./... && go vet ./... && go test ./...` | ✅ (trước M3 lỗi vì thiếu `GetUsers`) |
| Không có Postgres | `go test -run TestEnsurePlayer ./internal/repository/db/` không đặt biến | ✅ `SKIP` |
| D3 — unit `TestKeepAlive` | Ca 1: verify `ErrUnavailable` ×2 rồi hợp lệ → `keepAlive` không thoát, client vẫn nhận ping sau lỗi, verify lần 4+ vẫn gọi. Ca 2: lỗi tạm → hợp lệ → `ErrUnauthenticated` → nhận `error` `AUTH_UNAUTHENTICATED`, đóng 4401, dừng đúng sau lần verify thứ 3; `-race -count=5` | ✅. Trả nhánh `reverify` về code cũ → cả hai ca lỗi (timeout chờ verify lại / không đóng) — test bắt đúng lỗi |
| D3 — local với service thật | Client WebSocket (Go, `coder/websocket`) mở `ws://localhost:8003/caro-game/v1/ws` lúc 07:36:16; tắt admin-service 07:36:18; 07:37:16 caro log `WARN ws: verify session failed … UPSTREAM_UNAVAILABLE`; bật admin 07:37:25 | ✅ ping tiếp tục đều 20s (#3 07:37:16 → #4, #5, #6 07:38:16); 07:38:16 verify lại thành công (admin `GET /admin/v1/auth/verify` 200); kết nối không đóng |
| D3 — đăng xuất → đóng trong một chu kỳ | `POST /admin/v1/auth/logout` lúc 07:38:22 | ✅ 07:39:16 (lần verify kế tiếp) client nhận `error` `AUTH_UNAUTHENTICATED` rồi đóng `4401 session expired` |
| D6 | `TestGetMeFailsWhenPlayerInitFails`, `TestRealtimeRejectsWhenPlayerInitFails`, `TestEnsurePlayerConcurrentSameUser` (`-race -count=3` với Postgres local) | ✅. Bỏ `ON CONFLICT` trong `playerRepository.Ensure` → `TestEnsurePlayerConcurrentSameUser` lỗi `unique violation` — test bắt đúng |
| D1 — caro, `docker stop` / `start` Postgres | 6 request `/me` để pool có kết nối rỗi; `docker stop plexo-local-postgres`; gọi `/me` khi đang tắt; `docker start`; ngay khi `pg_isready`: `/me`, `/matches`, `/ranking/seasons/{uuid}`, `/tickets`, `/health` đồng thời | ✅ khi tắt: 503 (đúng — không có database / admin); sau khi bật: cả 5 → 200 |
| D1 — caro, `docker restart` Postgres | `docker restart`, rồi 9 request đọc đồng thời; lần nữa `docker restart` rồi ngay `bot.start` (tạo / đọc Player) và `match.resign` → trận lưu Postgres | ✅ 9/9 200; trận `01a2ceb0-…` kết thúc `resign`, `GET /matches/{uuid}` 200. Log caro: 0 dòng `57P01`, 9 dòng `WARN postgres connection is dead, dropping it from the pool`; 5xx ở tầng HTTP chỉ có 2 lần `/me` 503 lúc admin / Postgres đang tắt |
| D4 / E2E — tra tên qua API nội bộ | Đăng nhập `player1` (local seed); gọi `/me`, `/matches`, `/ranking/seasons/{uuid}` của 3 mùa | ✅ tên hiện đúng (`Player 1`; bảng xếp hạng có User khác: `An Nguyễn`, `M1 Tester`); log admin `internal call caller=caro path=/admin/internal/v1/users` + 200 |
| E2E — admin-service tắt | `/me` khi admin tắt | ✅ 503 `UPSTREAM_UNAVAILABLE` |
| E2E — khóa nội bộ sai | Caro chạy config tạm `services.admin.api_key = "wrong"` (port khác, vài giây), gọi bảng xếp hạng | Trước khi thêm `lookupUsers`: người xem nhận `403 AUTH_INVALID_INTERNAL_KEY`. Sau khi sửa: ✅ 500 `INTERNAL_ERROR`, log `lookup users: AUTH_INVALID_INTERNAL_KEY (403): invalid internal key` |
| D4 — rà code | `grep -rn "TokenFrom\|GetUsers\|/admin/v1/users"` trong caro | ✅ không còn |

Chưa chạy: CI trên GitHub (chạy khi mở PR — job mới có Postgres service và `-race`).

## Lịch sử

<!-- Mỗi lần đổi trạng thái một dòng; dòng Cập nhật ở bảng đầu ghi giống dòng cuối. -->

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M3 | Bắt đầu mốc |
| 2027-01-01 | PH-04/M3 | B6, B9b, test SPEC-0013 xong ở local, mốc sẵn sàng review |
