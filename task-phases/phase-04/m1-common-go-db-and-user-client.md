# PH-04/M1 — `plexo-common-go`: pool Postgres bỏ kết nối chết, client tra User nội bộ, tag mới

| | |
|---|---|
| **Trạng thái** | Đã merge |
| **Spec / DoD** | [Mốc M1](phase.md#mốc) — Backlog B5, B9a · D1 (phần thư viện), D2 (tag) |
| **Nhánh** | `phase-04/m1-common-go-db-and-user-client` (repo `plexo`, `plexo-common-go`) |
| **PR** | [plexo-common-go#1](https://github.com/thanhldt-plexo/plexo-common-go/pull/1), [plexo#6](https://github.com/thanhldt060802/plexo/pull/6) (merge sau #1) |
| **Checkpoint** | [CP-04-1](cp-04-1-admin-internal-user-lookup.md) — Đã duyệt 2027-01-01 (B9a) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M1 — Đã merge; tag `plexo-common-go` `v0.2.0` (`fb6d381`) |

<!-- File mốc là nhật ký: không chép kế hoạch, link về mốc trong phase.md. Mỗi vai trò chỉ ghi thêm vào mục của mình [WF-10a], [DC-5a].
     Trạng thái [WF-2f]: Chưa làm → Đang làm ⇄ Chờ làm rõ → Chờ PR → Đã merge → Đã kiểm trên dev | Hoãn.
     Bảng đầu do implementer cập nhật, trừ Đã kiểm trên dev do tester đặt [WF-10b]. Mục không phát sinh thì không ghi [DC-10b]. -->

## Triển khai

**B5 — pool Postgres bỏ kết nối đã chết** (`plexo-common-go/database`)

- Nguyên nhân (đọc mã `pgdriver` v1.3.0, tái hiện với Postgres thật): khi Postgres dừng / khởi động lại, mỗi kết nối rỗi trong pool nhận `ErrorResponse` FATAL `57P01` rồi bị đóng. Lần dùng sau, `pgdriver` vẫn ghi câu lệnh được (socket chưa báo lỗi khi ghi), đọc ra FATAL, đóng kết nối nhưng trả **lỗi gốc** chứ không phải `driver.ErrBadConn` → `database/sql` không thử kết nối khác → request 500. Mỗi kết nối rỗi lỗi đúng một lần.
- Chọn cách sửa (Backlog để ngỏ hai hướng, chốt ở mốc — D-066): **kiểm kết nối khi lấy lại từ pool**. `Open` gắn `pgdriver.WithResetSessionFunc(checkConnReuse)`; `database/sql` gọi hàm này trước khi dùng lại kết nối đã dùng. Hàm đọc thử không chặn một byte trên socket (`syscall.Read` qua `SyscallConn`, như `go-sql-driver/mysql`; với TLS đọc trên `tls.Conn.NetConn()`): chưa có gì để đọc → dùng tiếp; có dữ liệu chờ (FATAL), EOF hoặc lỗi socket → `driver.ErrBadConn` → pool bỏ kết nối, lấy kết nối khác / mở mới, request không thấy lỗi. Có log `WARN postgres connection is dead, dropping it from the pool`.
  - Không chọn hướng "đổi `57P01` / lỗi mạng thành `driver.ErrBadConn`": `database/sql` sẽ chạy lại câu lệnh, trong khi lỗi mạng giữa chừng không cho biết câu lệnh đã chạy hay chưa (tài liệu `driver.ErrBadConn` cấm trả trong trường hợp đó) — có thể ghi trùng.
  - Không chọn `SELECT 1` mỗi lần lấy kết nối: thêm một vòng gọi cho mọi truy vấn; đọc thử không gửi gì tới Postgres.
  - Giới hạn còn lại: câu lệnh **đang chạy** đúng lúc Postgres dừng vẫn lỗi (không thể thử lại an toàn); `pgdriver` đóng kết nối đó nên không ảnh hưởng request sau. Ngoài unix (`conncheck_other.go`) không kiểm — service chỉ chạy Linux.
- File: `database/database.go` (`newConnector`), `database/conncheck.go`, `database/conncheck_unix.go`, `database/conncheck_other.go`, `database/conncheck_test.go`.
- Hiệu lực cho từng BE khi BE nâng lên tag mới (M2: admin, wallet, gift; M3: caro).

**B9a — client tra User qua API nội bộ** (`clients/admin`, DTO dùng chung) theo [CP-04-1](cp-04-1-admin-internal-user-lookup.md) đã duyệt (1A · 2a · 3a · 4a · 5a, D-067):

- `services/admin/dto/user.go`: `MaxUserUUIDs = 100`, `UsersResponse{Items []auth.User}`.
- `clients/admin/client.go`: `Config` thêm `internal_base_url`, `api_key`; `LookupUsers(ctx, uuids)` gọi `GET {internal_base_url}/users?uuids=…` kèm `X-Internal-Key`, không gửi token; rỗng → `nil, nil`; 4xx có `code` → `*apperror.Problem` (như `clients/wallet`); mạng / 5xx / thiếu `internal_base_url` → `ErrUnavailable`. Bỏ `GetUsers(ctx, token, uuids)`. `Verify` giữ nguyên hành vi (lỗi khác 401 vẫn → `ErrUnavailable`); phần gửi / đọc request tách thành `newRequest` / `do` dùng chung cho hai hàm.
- Sửa sau review lần 1: `do` từng đổi mọi 401 thành `auth.ErrUnauthenticated` cả với `LookupUsers`. Như vậy lệch CP-04-1 ("4xx có `code` → `*apperror.Problem`"), và nếu `internal_base_url` trỏ nhầm sang API công khai thì caro có thể coi như người xem mất phiên. Nay 401 → `ErrUnauthenticated` chỉ áp cho API theo token (`Verify`); API nội bộ trả 401 có `code` → `*apperror.Problem`, không có `code` → `ErrUnavailable`.
- Hệ quả của 5a: khi `src/go.work` dùng bản đang sửa, `plexo-caro-game-service` không build (`*admin.Client` thiếu `GetUsers`) cho tới khi M3 chuyển sang `LookupUsers`; build theo `go.mod` (`GOWORK=off`, `v0.1.4`) vẫn đạt. admin / wallet / gift / notification không dùng `GetUsers`.
- `docs/architecture.md` §13 (quy ước gọi admin-service: tra User qua API nội bộ, không chuyển token người xem) ghi theo D-067; caro theo quy ước này từ M3.

**Phát hành tag** (D2, [`release.md` §6](../../docs/release.md#6-phát-hành-plexo-common-go)) — **`v0.2.0`** (CP-04-1 ý 5a: bỏ `GetUsers` là phá vỡ API → MINOR):

| Thứ tự | Việc | Ai |
|---|---|---|
| Trước merge | Code B5 + B9a trên nhánh mốc, tầng 1 thư viện (build / vet / test `-race` / lint) và build / vet / test mọi BE qua `src/go.work`; review; PR vào `main` của `plexo-common-go` và PR repo `plexo` | `implementer`, `reviewer`, `orchestrator` |
| Merge | Chủ dự án merge PR `plexo-common-go` (và PR repo `plexo`) | Chủ dự án |
| Sau merge | CI `main` xanh → `git tag v0.x.y <commit merge> && git push origin v0.x.y` → CI của tag xanh; file mốc → `Đã merge` (ghi tag) trên `phase-04/dev` | `implementer` (khi `orchestrator` báo đã merge) |
| Sau tag | Các BE `go get …@v0.x.y && go mod tidy` (`GOWORK=off`), kiểm khi tắt `go.work` — thuộc M2 (admin, wallet, gift), M3 (caro) | M2, M3 |

Thư viện không deploy nên mốc này không có tầng 2 trên dev cho riêng nó [WF-3c]; D1 trên dev kiểm ở M2 / M3 sau khi BE nâng tag.

**Đã phát hành** (2027-01-01): plexo-common-go#1 merge vào `main` ở commit `fb6d3819178f5c6cc013503afd8a8e029057ef3e`; CI `main` xanh; tag **`v0.2.0`** gắn đúng commit đó; [CI của tag](https://github.com/thanhldt-plexo/plexo-common-go/actions/runs/53030778108) xanh. Trạng thái `Đã kiểm trên dev` do `tester` đặt [WF-10b], sau khi các BE dùng `v0.2.0` (M2, M3) lên dev.

**Tài liệu đã cập nhật:** [`docs/repositories/plexo-common-go.md`](../../docs/repositories/plexo-common-go.md) (dòng `database`, `clients/admin`, thêm `services/admin/dto`), [`docs/architecture.md`](../../docs/architecture.md#13-backend-go) §13 (danh sách package, `services/admin/dto`, quy ước gọi admin-service), [`docs/operations.md`](../../docs/operations.md#3-sự-cố-thường-gặp) (dòng *Postgres khởi động lại*), D-066, D-067 trong [`decisions.md`](../decisions.md). Contract admin-service (endpoint nội bộ) thuộc M2.

**Ảnh hưởng server** [EN-3a]: không có ở mốc này (thư viện không chạy trên server). Khóa nội bộ caro → admin là việc của M2 (D-059).

## Kiểm thử local

Tầng 1, máy local, 2027-01-01, nhánh `phase-04/m1-common-go-db-and-user-client`:

| Ca | Lệnh / cách làm | Kết quả |
|---|---|---|
| Build, vet, test, lint thư viện | `GOWORK=off go build ./... && go vet ./... && go test -race ./... && golangci-lint run ./...` trong `src/plexo-common-go` | ✅ mọi package `ok`, lint `0 issues` |
| Build chéo | `GOOS=windows go build ./...`, `GOOS=darwin go vet ./database` | ✅ |
| Test tự động D1 (thư viện) | `TestPoolDropsConnTerminatedByServer` (server Postgres giả: 2 kết nối rỗi nhận FATAL `57P01` rồi bị đóng → 3 truy vấn liền sau đều thành công, server nhận đúng 1 kết nối mới), `TestConnCheck` (sống / bên kia đóng / có dữ liệu chờ); `go test -race -count=3 ./database/` | ✅. Bỏ `WithResetSessionFunc` thì `TestPoolDropsConnTerminatedByServer` lỗi ở truy vấn đầu sau khi server đóng — test bắt đúng lỗi |
| Postgres thật — `docker restart` | Postgres 18 (container tạm `postgres:18-alpine`, port 55432), chương trình dùng `database.Open`, 4 kết nối rỗi, `docker restart`, rồi 20 truy vấn đồng thời | Bản `v0.1.4`: 4 truy vấn lỗi `FATAL: terminating connection due to administrator command (SQLSTATE=57P01)`. Bản sửa: ✅ 0 lỗi, 4 dòng `WARN … dropping it from the pool` |
| Postgres thật — dừng rồi bật | `docker stop`, truy vấn khi đang tắt, `docker start`, 20 truy vấn đồng thời | Khi đang tắt: `connection refused` (đúng — không có server). Sau khi bật: ✅ 0 lỗi |
| BE build bằng bản đang sửa (sau B5) | `go build ./... && go vet ./... && go test ./...` trong `plexo-admin-service`, `plexo-wallet-service`, `plexo-gift-service`, `plexo-caro-game-service`, `plexo-notification-service` (qua `src/go.work`) | ✅ |
| Test client tra User nội bộ (B9a) | `TestClient` (`clients/admin`): `Verify` đúng / sai token; `LookupUsers` gửi `X-Internal-Key`, không gửi `Authorization`, ghép `uuids`, bỏ UUID không tồn tại; rỗng → không gọi; 422 `VALIDATION_FAILED` và 403 `AUTH_INVALID_INTERNAL_KEY` → `*apperror.Problem` đúng `code` / `status`; thiếu `internal_base_url`, 5xx, không kết nối được → `ErrUnavailable` | ✅ |
| Sửa sau review lần 1: 401 của `LookupUsers` | `TestClient` thêm hai ca: `internal_base_url` trỏ nhầm sang API công khai, trả 401 `AUTH_UNAUTHENTICATED` → `*apperror.Problem` 401, không phải `auth.ErrUnauthenticated`; 401 không body → `ErrUnavailable`. Trả code `do` về như cũ thì `TestClient` lỗi | ✅ |
| Chạy lại toàn bộ thư viện sau B9a (gồm B5; chạy lại sau khi sửa theo review) | `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...`; `GOOS=windows go build ./...` | ✅ mọi package `ok` (kể cả `database`), lint `0 issues` |
| BE build bằng bản đang sửa (sau B9a) | Như trên, qua `src/go.work` | ✅ admin, wallet, gift, notification. caro ❌ đúng dự kiến (thiếu `GetUsers` — 5a, sửa ở M3); caro `GOWORK=off go build ./...` ✅ |

Chưa chạy: gọi `LookupUsers` vào admin-service thật (API nội bộ chưa có — M2, kiểm E2E ở M2 / M3); kiểm D1 với các BE thật đang chạy (dừng / bật Postgres, gọi API) thuộc M2 / M3 sau khi nâng tag.

## Kết quả review

**Lần 1 — 2027-01-01** · `plexo-common-go` `main..phase-04/m1-common-go-db-and-user-client` (`f17a679`, `952c612`) · repo `plexo` `main..phase-04/m1-common-go-db-and-user-client` (`6ed5903`, `2be2e38`).

Đối chiếu:

- **Nội dung:** diff khớp mốc M1 ([`phase.md`](phase.md#mốc), B5, B9a; D1 phần thư viện, D2 tag sau merge) và CP-04-1 đã duyệt (1A · 2a · 3a · 4a · 5a): `services/admin/dto` (`MaxUserUUIDs`, `UsersResponse`), `Config.InternalBaseURL` / `APIKey`, `LookupUsers` (rỗng → `nil, nil`; thiếu `internal_base_url` → `ErrUnavailable`; `X-Internal-Key`, không gửi `Authorization`), bỏ `GetUsers`. Không làm ngoài phạm vi (API nội bộ admin-service, cấu hình, contract để M2). Sửa CP-04-1 ở `2be2e38` là làm rõ câu chữ cùng lúc ghi duyệt, thiết kế không đổi [DC-5a].
- **`checkConnReuse` / `connCheck`:** `database/sql` gọi `ResetSession` chỉ khi lấy lại kết nối đã dùng, giữ khóa riêng của kết nối — không có goroutine khác đọc / ghi socket lúc kiểm, không race. `raw.Read` với callback trả `true` không chờ netpoller; `syscall.Read` không chặn vì fd của Go ở chế độ non-blocking; nhánh `n == 0 && err == nil` → EOF, `n > 0` → dữ liệu chờ, `EAGAIN` → sống (`database/conncheck_unix.go:30`). Byte đọc nhầm chỉ mất khi kết nối đằng nào cũng bị bỏ. Kết nối rỗi của Postgres không nhận dữ liệu không mời trừ FATAL / `NotificationResponse` (LISTEN) — không BE nào dùng LISTEN (`grep` `src/plexo-*-service`), nên không có rủi ro đánh dấu nhầm kết nối tốt. Bộ đệm `pgdriver` trống sau `ReadyForQuery`, nên đọc thẳng socket không bỏ sót. Với TLS (`database/conncheck.go:27`) kiểm trên `NetConn()` như `go-sql-driver/mysql` (`rawConn`); mọi config mẫu đang `ssl_mode: disable`. `database/sql` thử tối đa 2 kết nối cũ rồi mở mới (`maxBadConnRetries`), nên dù nhiều kết nối rỗi cùng chết request vẫn không lỗi. Đúng D-066.
- **`LookupUsers`:** nhánh 4xx có `code` → `*apperror.Problem` (giữ `Status`), mạng / 5xx / lỗi decode → `ErrUnavailable` có log — giống hệt `clients/wallet` (`clients/wallet/client.go:121-132`). `Verify` giữ hành vi cũ (`withProblem = false`). Một điểm lệch nhỏ, xem bên dưới.
- **Quyền:** mỗi commit chỉ đổi file của `implementer` [WF-10a], [GP-4b]: code `src/`, checkpoint, `doc:architecture`, `doc:repositories`, `doc:operations`, các mục của implementer trong file mốc, dòng D-066 / D-067 của tài liệu nguồn (file mốc, CP) trong `doc:decisions`; `task-phases/README.md` do `charter index` sinh. Không chạm `.charter/` [AS-5a].
- **Kiểm thử local:** *Kiểm thử local* có đủ ca DoD phần thư viện (D1: test tự động + Postgres thật `docker restart` / dừng – bật; B9a: test client đủ nhánh lỗi) [WF-3b]; ca D1 với BE thật và E2E `LookupUsers` ghi rõ để M2 / M3, đúng phạm vi.
- **Tài liệu** [DC-1a]: `architecture.md` §13 (package, `services/admin/dto`, quy ước gọi admin-service), `repositories/plexo-common-go.md` (`database`, `clients/admin`, `services/admin/dto`), `operations.md` (*Postgres khởi động lại*) đã cập nhật đúng hành vi mới. Dòng *Cập nhật* khớp dòng cuối *Lịch sử* ở file mốc và CP-04-1 [DC-4b]. Không có secret [AS-2a] (`charter check` sạch).
- **`plexo-caro-game-service` không build qua `src/go.work`:** chấp nhận được — là hệ quả của 5a chủ dự án đã duyệt (D-067); CI và build theo `go.mod` (`GOWORK=off`, ghim `v0.1.4`) vẫn đạt; caro chuyển sang `LookupUsers` cùng lúc nâng tag ở M3, cùng phase. Ngoại lệ với câu "thư viện thay đổi thì chạy lại kiểm tra của mọi service trước khi phát hành" (`architecture.md` §13) đã ghi ở *Triển khai* và *Kiểm thử local*. Không cần sửa `development.md` (tạm thời, hết ở M3). Đề xuất `orchestrator` ghi điểm này trong mô tả PR `plexo-common-go` và nhắc implementer M2 / M3: chạy kiểm caro bằng `GOWORK=off` cho tới khi M3 đổi code.

Kiểm lại (máy local, 2027-01-01):

| Lệnh | Kết quả |
|---|---|
| `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...` trong `src/plexo-common-go` | ✅ mọi package `ok`, lint `0 issues` |
| `GOOS=windows go build ./...`, `GOOS=darwin go vet ./database` | ✅ |
| `go test -race -count=10 -run 'TestPoolDrops\|TestConnCheck' ./database/` | ✅ ổn định |
| Bản sao tạm bỏ `WithResetSessionFunc` → `TestPoolDropsConnTerminatedByServer` | ❌ `query 0 after restart: pgdriver: Exec: unexpected message` — test bắt đúng lỗi |
| `go build ./... && go vet ./... && go test ./...` qua `src/go.work`: admin, wallet, gift, notification | ✅ |
| Như trên: caro | ❌ đúng dự kiến (`*admin.Client` thiếu `GetUsers`, `internal/app/app.go:89`, `:96`); `GOWORK=off go build ./...` ✅ |
| `charter index`, `charter check` | ✅ sạch |

Nhận xét không chặn:

1. **Thấp** — `clients/admin/client.go:110`: `do` đổi mọi 401 thành `auth.ErrUnauthenticated` kể cả khi `withProblem = true` (`LookupUsers`), lệch câu chữ CP-04-1 *Thiết kế chi tiết* ("4xx có `code` → `*apperror.Problem`") và chú thích `LookupUsers` (`client.go:66-68`). API nội bộ trả 403 khi sai khóa nên bình thường không gặp; nhưng nếu `internal_base_url` cấu hình nhầm sang API công khai (`/admin/v1`, cần phiên → 401) thì caro nhận `ErrUnauthenticated` và có thể coi như người xem mất phiên (ví dụ `plexo-caro-game-service/internal/api/v1/realtime.go:307`) thay vì `ErrUnavailable` / lỗi cấu hình. Đề xuất: chỉ áp nhánh 401 → `ErrUnauthenticated` khi `!withProblem`, thêm ca test 401 cho `LookupUsers`. Có thể sửa trong mốc này trước PR hoặc ở M3 khi caro bắt đầu dùng — `orchestrator` quyết.
2. **Thông tin** — kiểm trên `tls.Conn.NetConn()` có thể bỏ nhầm kết nối TLS còn sống nếu server gửi bản ghi TLS lúc kết nối đang rỗi (ví dụ KeyUpdate); chỉ tốn một lần mở kết nối mới, không gây lỗi request. Hiện mọi môi trường `ssl_mode: disable`; không cần làm gì.

**Kết luận: sạch** — có thể mở PR (`plexo-common-go` vào `main`, repo `plexo`). Tag `v0.2.0` là việc sau merge, chưa tạo — đúng [`release.md` §6](../../docs/release.md#6-phát-hành-plexo-common-go).

**Lần 2 — 2027-01-01** · chỉ phần sửa nhận xét 1 của lần 1: `plexo-common-go` `5d912bc`, repo `plexo` `072b60e`.

- `clients/admin/client.go:111`: nhánh 401 → `auth.ErrUnauthenticated` nay chỉ khi `!withProblem` (`Verify`); `LookupUsers` nhận 401 có `code` → `*apperror.Problem` (giữ `Status`), không `code` → `ErrUnavailable`. Khớp CP-04-1 *Thiết kế chi tiết* và `clients/wallet`; chú thích `do` cập nhật đúng hành vi. `Verify` không đổi (ca token sai vẫn → `ErrUnauthenticated`).
- `clients/admin/client_test.go`: thêm hai ca (`internal_base_url` trỏ nhầm API công khai → 401 `AUTH_UNAUTHENTICATED` là `*apperror.Problem`, không phải `ErrUnauthenticated`; 401 không body → `ErrUnavailable`). Bản sao tạm trả nhánh 401 về như cũ → `TestClient` lỗi — test bắt đúng.
- `docs/repositories/plexo-common-go.md` đã ghi "4xx có `code` của API nội bộ → `*apperror.Problem`", không cần sửa. File mốc (`072b60e`) chỉ đổi bảng đầu, *Triển khai*, *Kiểm thử local*, *Lịch sử* — mục của `implementer` [WF-10a]; dòng *Cập nhật* khớp dòng cuối *Lịch sử* [DC-4b].
- Kiểm lại: `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...` trong `src/plexo-common-go` ✅ mọi package `ok`, lint `0 issues`; `charter index`, `charter check` ✅ sạch.

**Kết luận: sạch** — nhận xét 1 của lần 1 đã xử lý; có thể mở PR.

## Lịch sử

<!-- Mỗi lần đổi trạng thái một dòng; dòng Cập nhật ở bảng đầu ghi giống dòng cuối. -->

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M1 | Bắt đầu mốc |
| 2027-01-01 | PH-04/M1 | B5 xong ở local; B9a chờ duyệt CP-04-1 |
| 2027-01-01 | PH-04/M1 | CP-04-1 đã duyệt; B9a xong ở local, mốc sẵn sàng review |
| 2027-01-01 | PH-04/M1 | Sửa theo review lần 1: 401 của API nội bộ trả `*apperror.Problem` (`LookupUsers`) |
| 2027-01-01 | PH-04/M1 | Chờ PR: plexo-common-go#1, plexo#6 |
| 2027-01-01 | PH-04/M1 | Đã merge; tag `plexo-common-go` `v0.2.0` (`fb6d381`) |
