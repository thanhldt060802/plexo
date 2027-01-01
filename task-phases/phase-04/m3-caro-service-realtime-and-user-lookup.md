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

## Kết quả review

**Lần 1 — 2027-01-01** · `plexo-caro-game-service` `develop..phase-04/m3-caro-service-realtime-and-user-lookup` (`37a4197`) · repo `plexo` `main..phase-04/m3-caro-service-realtime-and-user-lookup` (`5099de9`).

Đối chiếu:

- **B6 / D3 — `keepAlive`** (`internal/api/v1/realtime.go:304`): chỉ `return` khi ctx hủy, ping lỗi (kèm `c.cancel()`), hoặc `closeUnauthenticated` trả `true` (chỉ khi `errors.Is(err, ErrUnauthenticated)`; goroutine đóng 4401 + `cancel` như cũ). Lỗi tạm → log, ticker chạy tiếp. Không rò goroutine: `keepAlive` dừng theo ctx của kết nối, hai ticker `Stop` bằng `defer`. Nhánh `match.move` chỉ bỏ qua giá trị trả về — hành vi không đổi. `pingEvery` / `reverifyEvery` mặc định bằng hằng cũ trong `NewRealtimeHandler`. Test bắt đúng lỗi cũ (kiểm lại bên dưới).
- **B9b / D4 phía caro:** `UserDirectory.LookupUsers`, bỏ `token` ở `HistoryService.List` / `Get`, `RankingService.Leaderboard`, handler `match.go`, `ranking.go`; `grep` không còn `TokenFrom`, `GetUsers`, `/admin/v1/users`. Nâng `plexo-common-go` `v0.2.0` (D2). Khớp CP-04-1 / D-067.
- **`lookupUsers` (4xx → 500)** (`internal/service/history.go:153`): nằm trong phạm vi CP-04-1 — CP chỉ chốt hành vi client thư viện (4xx có `code` → `*apperror.Problem`, như `clients/wallet`); cách caro đổi lỗi đó cho người xem là việc của caro. Đúng tầng (service, như `walletError` ở `internal/service/bet.go:52`), có test, có log, tài liệu (`operations.md`, repo doc) khớp code. Không phải vá tạm theo D-058: lỗi cấu hình của caro không được lộ ra thành 403 của người xem. Lệch nhỏ về đồng nhất, xem nhận xét 3.
- **D6:** đúng 3 test, tên ghi ở *Triển khai*; test Postgres dùng migration thật, schema tạm, 20 goroutine. Cơ chế `SKIP` khi thiếu DSN theo mẫu `plexo-common-go/repository/db`; CI mới đặt `PLEXO_TEST_DATABASE_DSN` nên test chạy trong CI — nhưng không có gì bảo đảm nó không bị `SKIP` lặng lẽ, xem nhận xét 2.
- **Ảnh hưởng server** [EN-3a], D-059: đúng thứ tự — M3 không thêm secret / placeholder / compose; cần PR M2 đã merge, lên dev và đã chạy `setup-stack.sh dev` trước khi merge PR caro. Đã đối chiếu nhánh M2 (`cb96e87`): `service/plexo-caro-game-service/config/config.json.dev.example` có `internal_base_url` `http://plexo-admin-service:8080/admin/internal/v1` + `api_key` `{shared.service.internal.caro.admin.api_key}`, `placeholders.reqvar:34` có khóa — khớp `config/config.json.example` của caro. Hậu quả nếu sai thứ tự (503 ở lịch sử / xếp hạng) đã ghi.
- **Quyền** [WF-10a], [GP-4b]: commit caro chỉ đổi code / CI / README của repo; commit `plexo` chỉ đổi file của `implementer` (`doc:architecture`, `doc:repositories`, `doc:operations`, mục của implementer trong file mốc, dòng D-071 nguồn file mốc), `task-phases/README.md` do `charter index` sinh. Không chạm `.charter/` [AS-5a]. Ghi dòng `D-` từ file mốc của mình đúng quyền `implementer` (như D-066) — vấn đề của D-071 là thủ tục duyệt, không phải quyền ghi (nhận xét 1).
- **Đánh số D-071:** không va — D-068..070 đã dùng ở nhánh M5 (`4eb056d`, CP-04-2). Khi PR thứ hai trong hai PR M3 / M5 merge, `decisions.md` sẽ xung đột (cùng thêm sau D-067; `git merge-tree` xác nhận) — giữ cả hai khối, xếp D-068..070 trước D-071. Với nhánh M2 chỉ xung đột `task-phases/README.md` (sinh lại bằng `charter index`); `architecture.md` mục 1 tự gộp được.
- **Kiểm thử local** [WF-3b]: đủ ca D1 (caro, stop / start và restart), D2, D3 (unit + service thật: tắt / bật admin, đăng xuất), D4 / E2E (tên, admin tắt, khóa sai), D6. Chưa có CI — đúng, chạy khi mở PR.
- **Tài liệu** [DC-1a]: repo doc (WebSocket, Khởi tạo Player, Tên User, cấu hình, quy ước test), `architecture.md` mục 1, `operations.md` cập nhật đúng hành vi; contract caro không đổi là đúng. Dòng *Cập nhật* khớp dòng cuối *Lịch sử* [DC-4b]. Không secret [AS-2a]: tài khoản `plexo_test` trong `release.yaml` chỉ tồn tại trong container của job.

Kiểm lại (máy local, 2027-01-01; Postgres tạm `postgres:18-alpine` chạy riêng ở port 55432, dừng và xóa sau khi xong; `plexo-local-postgres` giữ nguyên trạng thái tắt):

| Lệnh | Kết quả |
|---|---|
| `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...` (có `PLEXO_TEST_DATABASE_DSN`) | ✅ mọi package `ok`, lint `0 issues` |
| `go test -race -count=3 -v -run 'TestEnsurePlayerConcurrentSameUser\|TestKeepAlive\|TestGetMeFails…\|TestRealtimeRejects…\|TestLookupUsers' ./internal/...` | ✅ cả 3 lần `PASS`, test Postgres chạy thật (không `SKIP`) |
| Bản sao tạm (worktree): `reverify` trả về code cũ (`closeUnauthenticated` rồi `return` vô điều kiện) → `TestKeepAlive` | ❌ cả hai ca (`timeout waiting for verify after recovery`; `connection not closed after the session expired`) — test bắt đúng lỗi |
| Bản sao tạm: bỏ `.On("CONFLICT (user_uuid) DO NOTHING")` → `TestEnsurePlayerConcurrentSameUser` | ❌ `ensure player: unique violation` — test bắt đúng |
| Không đặt DSN: `go test -v -run TestEnsurePlayer ./internal/repository/db/` | `SKIP`, package vẫn `ok` |
| `go build ./...` qua `src/go.work` | ✅ |
| `charter index`, `charter check` | ✅ sạch |

**Chưa sạch:**

1. **Trung bình** — D-071 và CI có Postgres là quy ước chung mới, chốt không qua checkpoint. `task-phases/decisions.md:77` viết D-071 thành quy ước cho *mọi service* ("Test cần Postgres thật của service … CI của service chạy chúng … Áp dụng đầu tiên ở `plexo-caro-game-service`"), trong khi:
   - `architecture.md:273` (§13) quy định test nghiệp vụ dùng fake, "không cần database"; `architecture.md:165` (§10) yêu cầu `release.yaml` "cùng một khuôn ở mọi repo source code" — job `checks` của caro (`.github/workflows/release.yaml:39-52`, `:93`) giờ khác khuôn đó;
   - [AR-2a] coi đổi "quy ước chung toàn hệ thống" là đổi kiến trúc, phải có checkpoint đã duyệt trước khi code; D-058 (`architecture.md:134`) cũng yêu cầu chốt ở spec / checkpoint rồi ghi quy ước mới vào phần B;
   - tài liệu tự mâu thuẫn: repo doc (`docs/repositories/plexo-caro-game-service.md:96-98`) ghi là quy ước *riêng repo*, còn D-071 ghi là quy ước chung; phần B không có dòng nào.

   D6 ("CI chạy và đạt, kể cả `-race`") buộc caro phải có cách chạy test cần Postgres thật trong CI, nên hướng kỹ thuật hợp lý và nằm trong phạm vi mốc. Chỉ thiếu việc chọn phương án (service container trong mọi CI, hay testcontainers, hay chỉ caro) và phạm vi áp dụng — đó là chỗ [WF-11a] yêu cầu checkpoint. Không phải vượt quyền ghi `doc:decisions`. Đề xuất `orchestrator` hỏi chủ dự án chọn một trong hai:
   - **(a)** Thành quy ước chung: implementer mở checkpoint nhỏ (CP-04-3) ghi phương án đã làm và các lựa chọn khác; sau khi chủ dự án duyệt, D-071 đổi nguồn sang CP (dòng chưa merge nên sửa trực tiếp được), thêm quy ước vào §13 (test tích hợp repository, `PLEXO_TEST_DATABASE_DSN`) và §10 (job `checks` có thể có service Postgres, chạy `-race`); repo doc chỉ link tới §13.
   - **(b)** Chỉ áp dụng cho caro (ngoại lệ do D6): implementer sửa D-071 thành quyết định riêng của `plexo-caro-game-service`, không nêu là quy ước cho service khác; ghi trong §10 / §13 rằng caro có thêm test tích hợp Postgres; chủ dự án xác nhận ngoại lệ (ghi tại chỗ trong file mốc).

   Code không cần đổi ở cả hai phương án.

**Không chặn:**

2. **Thấp** — `internal/repository/db/player_test.go:28`: thiếu DSN thì `t.Skip`, và `go test` không `-v` không in dòng `SKIP`. Nếu service container hoặc biến môi trường trong CI hỏng / bị xóa sau này, CI vẫn xanh mà không chạy ca thứ ba của D6 — bằng chứng "CI chạy và đạt" không đáng tin. Đề xuất: khi `CI=true` (GitHub Actions luôn đặt) mà thiếu DSN thì `t.Fatal` thay vì `Skip`; hoặc ít nhất khi mở PR, `orchestrator` / `tester` xác nhận trong log CI là test đã chạy. Nếu chọn (a) ở nhận xét 1, ghi luôn cách này vào quy ước.
3. **Thấp** — đồng nhất cách xử lý lỗi client nội bộ (D-058): với ví, caro gom mọi lỗi không phải nghiệp vụ (kể cả 4xx do khóa sai) thành một lỗi của caro, có log theo thao tác (`walletError`, `bet.go:52` → 503 `WALLET_UNAVAILABLE`). Còn `lookupUsers` trả 4xx → 500, mạng → 503 `UPSTREAM_UNAVAILABLE`. Cách của `lookupUsers` có lý hơn cho lỗi cấu hình và đã ghi tài liệu, nên không bắt sửa. Chỉ góp ý: hàm dùng chung cho `history.go` và `ranking.go:101` nhưng đặt trong `history.go`; nên chuyển sang file riêng cạnh `UserDirectory` (ví dụ `internal/service/user_directory.go`), giống `walletError` nằm trong `bet.go` cạnh chỗ gọi ví. Nếu sửa thì làm cùng lần sửa nhận xét 1, không cần review riêng.
4. **Thông tin, ngoài phạm vi** — `internal/service/history.go:103`: một trang lịch sử (`page_size` tối đa 100) có thể cần tra tới 101 User (mình + 100 đối thủ khác nhau), vượt giới hạn 100 UUID của API nội bộ (D-067) → 422 → giờ thành 500. Lỗi có từ trước (`GetUsers` cũ cũng giới hạn 100), rất khó gặp. Đề xuất `planner` ghi Backlog: không tra chính mình, hoặc chia lô.

**Kết luận lần 1: chưa sạch** — cần chủ dự án chốt nhận xét 1 và implementer sửa tài liệu theo phương án được chọn; review lại phần tài liệu (code đã sạch).

## Lịch sử

<!-- Mỗi lần đổi trạng thái một dòng; dòng Cập nhật ở bảng đầu ghi giống dòng cuối. -->

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M3 | Bắt đầu mốc |
| 2027-01-01 | PH-04/M3 | B6, B9b, test SPEC-0013 xong ở local, mốc sẵn sàng review |
