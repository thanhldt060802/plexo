# PH-04/M1 — `plexo-common-go`: pool Postgres bỏ kết nối chết, client tra User nội bộ, tag mới

| | |
|---|---|
| **Trạng thái** | Đang làm |
| **Spec / DoD** | [Mốc M1](phase.md#mốc) — Backlog B5, B9a · D1 (phần thư viện), D2 (tag) |
| **Nhánh** | `phase-04/m1-common-go-db-and-user-client` (repo `plexo`, `plexo-common-go`) |
| **PR** | — |
| **Checkpoint** | [CP-04-1](cp-04-1-admin-internal-user-lookup.md) — Đã duyệt 2027-01-01 (B9a) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M1 — CP-04-1 đã duyệt; B9a xong ở local, mốc sẵn sàng review |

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
| Chạy lại toàn bộ thư viện sau B9a (gồm B5) | `GOWORK=off go build ./... && go vet ./... && go test -race -count=1 ./... && golangci-lint run ./...`; `GOOS=windows go build ./...` | ✅ mọi package `ok` (kể cả `database`), lint `0 issues` |
| BE build bằng bản đang sửa (sau B9a) | Như trên, qua `src/go.work` | ✅ admin, wallet, gift, notification. caro ❌ đúng dự kiến (thiếu `GetUsers` — 5a, sửa ở M3); caro `GOWORK=off go build ./...` ✅ |

Chưa chạy: gọi `LookupUsers` vào admin-service thật (API nội bộ chưa có — M2, kiểm E2E ở M2 / M3); kiểm D1 với các BE thật đang chạy (dừng / bật Postgres, gọi API) thuộc M2 / M3 sau khi nâng tag.

## Lịch sử

<!-- Mỗi lần đổi trạng thái một dòng; dòng Cập nhật ở bảng đầu ghi giống dòng cuối. -->

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M1 | Bắt đầu mốc |
| 2027-01-01 | PH-04/M1 | B5 xong ở local; B9a chờ duyệt CP-04-1 |
| 2027-01-01 | PH-04/M1 | CP-04-1 đã duyệt; B9a xong ở local, mốc sẵn sàng review |
