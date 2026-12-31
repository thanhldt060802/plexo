# CP-04-1 — API nội bộ tra User của `plexo-admin-service` và client trong `plexo-common-go`

| | |
|---|---|
| **Mục tiêu** | Chốt thiết kế API nội bộ tra User (đường dẫn, trường, giới hạn số UUID, cặp khóa), DTO dùng chung và hàm client `clients/admin` — kèm số phiên bản tag `plexo-common-go` |
| **Cho mốc** | PH-04/M1 (thư viện); dùng ở PH-04/M2 (admin-service), PH-04/M3 (caro) |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2027-01-01 · PH-04/M1 |
| **Duyệt** | 2027-01-01 · CP-04-1 — chủ dự án duyệt 1A · 2a · 3a · 4a · 5a |
| **Cập nhật** | 2027-01-01 · CP-04-1 — Đã duyệt 1A · 2a · 3a · 4a · 5a (tag `v0.2.0`); làm rõ câu chữ "server nội bộ" |
| **Quyết định sinh ra** | D-067 |

<!-- Chỉ dùng để chọn phương án kỹ thuật cho một mốc khi nghiệp vụ không đổi [WF-11a].
     Trạng thái: Nháp → Chờ duyệt → Đã duyệt | Từ chối | Hoãn (kèm lý do) | Thay bởi CP-<…>.
     Sau duyệt không sửa thiết kế; điều chỉnh nhỏ ghi ở "Điều chỉnh sau duyệt" [DC-5a]. -->

## Bối cảnh

- `plexo-caro-game-service` lấy tên User (đối thủ, lịch sử, xếp hạng, phòng chờ) bằng `admin.Client.GetUsers(ctx, token, uuids)` → `GET /admin/v1/users?uuids=…` với **token phiên của người xem** (`internal/service/history.go`, `ranking.go`). Quản trị gọi bằng `X-Admin-Key` không có token nên không tra được tên (Backlog B9, [`phase.md`](phase.md#phạm-vi) B9a / B9b; cần cho M4 — D-065).
- Pattern sẵn có cho API nội bộ (D-017, [`architecture.md` §12](../../docs/architecture.md#12-xác-thực)): **HTTP server thứ hai trong cùng tiến trình / container của service** (port 8080; không phải service hay container mới — như `plexo-wallet-service`, `plexo-caro-game-service` đang có), base `/<service>/internal`, không label Traefik, `auth.InternalKeyGuard` (`X-Internal-Key`, thiếu / sai → 403 `AUTH_INVALID_INTERNAL_KEY`), khóa theo cặp `shared.service.internal.<gọi>.<nhận>.api_key`. Client mẫu: `clients/wallet` (`Config{base_url, api_key, timeout}`, lỗi 4xx có `code` → `*apperror.Problem`, còn lại → `ErrUnavailable`).
- `plexo-admin-service` **chưa có** HTTP server nội bộ (port 8080) trong tiến trình của nó; endpoint công khai `GET /admin/v1/users?uuids=a,b` (Session / AdminKey, 1 – 100 UUID, trả `{items: [User]}`, UUID không tồn tại bị bỏ qua) dùng `service.GetMany`.
- Kiểu `auth.User` (`uuid`, `username`, `display_name`, `created_at`, `updated_at`) đã ở `plexo-common-go/auth`, là body của API công khai.

Nghiệp vụ không đổi: caro vẫn hiện đúng tên như hiện tại, chỉ đổi cách lấy.

## Phương án

**1. Đường dẫn và cách gửi danh sách UUID**

| | A. `GET /admin/internal/v1/users?uuids=a,b` | B. `POST /admin/internal/v1/users/lookup` body `{user_uuids: [...]}` |
|---|---|---|
| Giống gì | Cùng đường dẫn / tham số với API công khai (một tài nguyên một đường dẫn — D-036), chỉ khác server và guard | Giống `POST /wallet/internal/v1/balances` (đọc nhiều User bằng body) |
| admin-service | Dùng lại `dto.ListUsersInput` / `ListUsersOutput`, `service.GetMany` — chỉ đăng ký thêm trên HTTP server nội bộ (port 8080) của chính admin-service | Thêm input mới; đường dẫn kiểu động từ (`/lookup`) lệch REST |
| Giới hạn | 100 UUID ≈ 3,7 KB URL — dưới giới hạn mặc định của Go `net/http` (1 MB header) | Không giới hạn bởi URL |

**2. Giới hạn số UUID mỗi lần gọi**

- (a) 1 – 100 như API công khai; client **không** tự chia lô — bên gọi đã ≤ 100 (xếp hạng top 100, trang lịch sử, phòng chờ 2 người).
- (b) Client tự chia lô 100 — thêm vòng lặp và nhiều request ẩn cho trường hợp chưa có.

**3. Trường trả về**

- (a) `{items: [User]}` đúng schema `auth.User` của API công khai (UUID không tồn tại bị bỏ qua, không theo thứ tự gửi).
- (b) Rút gọn `{items: [{uuid, display_name}]}` — schema thứ hai cho cùng tài nguyên.

**4. Client trong `clients/admin`**

- (a) Mở rộng `admin.Config` thêm `internal_base_url`, `api_key`; thêm method `LookupUsers(ctx, uuids)` trên `admin.Client` có sẵn — mỗi service gọi một mục `services.admin` trong config như hiện tại.
- (b) Kiểu riêng `admin.InternalClient` + `admin.InternalConfig`, service gọi khai báo mục config thứ hai (`services.admin_internal`).

**5. Hàm cũ `GetUsers(ctx, token, uuids)`** (chỉ caro dùng)

- (a) Bỏ ngay trong tag này → phá vỡ API → tag **`v0.2.0`** (MINOR, [`architecture.md` §10](../../docs/architecture.md#10-github-và-cicd)). admin / wallet / gift (M2) không dùng nên nâng không phải sửa; caro chuyển sang `LookupUsers` cùng lúc nâng thư viện ở M3 (đúng phạm vi B9b).
- (b) Giữ, đánh dấu `Deprecated`, tag **`v0.1.5`** (PATCH); bỏ ở lần nâng sau — để lại code chết và một việc dọn dẹp.

## Đề xuất

**1A · 2a · 3a · 4a · 5a**:

- 1A, 3a: một tài nguyên một đường dẫn, một format (D-036, [`architecture.md` §12](../../docs/architecture.md#12-xác-thực)); admin-service chỉ gắn handler sẵn có lên HTTP server nội bộ (port 8080) chạy trong cùng tiến trình, không thêm service / container / nghiệp vụ.
- 2a: đủ cho mọi chỗ dùng hiện có; thêm chia lô khi có nhu cầu thật (không làm trước).
- 4a: giống `clients/wallet` — một service một `Config`, một `Client`.
- 5a: không để lại code chết (D-058); bên dùng duy nhất đổi trong cùng phase ở M3.

## Thiết kế chi tiết

**API nội bộ `plexo-admin-service`** (code và contract thuộc M2):

| | |
|---|---|
| Server | HTTP server thứ hai **trong cùng tiến trình `plexo-admin-service`** (không phải service mới; khai báo `internal_http` như wallet / caro, chạy song song server công khai bằng `runner`): port 8080 trong container (local **8102**, theo 8103 caro / 8104 wallet), base path `/admin/internal`, không label Traefik |
| Endpoint | `GET /admin/internal/v1/users?uuids=<uuid>,<uuid>…` · `auth.InternalKeyGuard(cfg.Internal)` |
| Tham số | `uuids`: 1 – 100 UUID, phân tách bằng dấu phẩy; sai định dạng / ngoài 1 – 100 → 422 `VALIDATION_FAILED` (như API công khai) |
| Trả về | 200 `{"items": [User]}` — `User` = `auth.User`; UUID không tồn tại bị bỏ qua |
| Khóa | Thiếu / sai `X-Internal-Key` → 403 `AUTH_INVALID_INTERNAL_KEY`. admin-service: `internal.api_keys.caro = {shared.service.internal.caro.admin.api_key}`; placeholder mới `shared.service.internal.caro.admin.api_key  gen` trong `scripts/placeholders.reqvar` (việc trên server theo D-059 — M2) |

**`plexo-common-go`** (M1):

- `services/admin/dto/user.go` ↔ `plexo-admin-service/internal/dto/user.go`:
  - `const MaxUserUUIDs = 100`;
  - `type UsersResponse struct { Items []auth.User \`json:"items"\` }` — body của cả API công khai và nội bộ (admin-service dùng cho `ListUsersOutput.Body` ở M2; thẻ `maxItems:"100"` của `ListUsersInput` phải khớp hằng — struct tag không dùng được hằng, có test đối chiếu).
- `clients/admin`:
  - `Config` thêm `InternalBaseURL string \`mapstructure:"internal_base_url"\`` (ví dụ `http://plexo-admin-service:8080/admin/internal/v1`) và `APIKey string \`mapstructure:"api_key"\`` (khóa caro → admin); service chỉ verify phiên (wallet, gift) để trống.
  - `func (c *Client) LookupUsers(ctx context.Context, uuids []string) ([]auth.User, error)`: rỗng → `nil, nil`; gọi `GET {internal_base_url}/users?uuids=…` kèm `X-Internal-Key`; 4xx có `code` → `*apperror.Problem` (như `clients/wallet`); lỗi mạng / 5xx / thiếu `internal_base_url` → `ErrUnavailable` (có log).
  - Bỏ `GetUsers(ctx, token, uuids)`.
- Tag **`v0.2.0`** (gồm cả sửa pool Postgres của M1 — D-066).

**Cấu hình caro** (M3): `services.admin.internal_base_url`, `services.admin.api_key = {shared.service.internal.caro.admin.api_key}` trong `service/plexo-caro-game-service/config/config.json.<env>.example`.

## Ảnh hưởng

| Repo / tài liệu | Mốc | Thay đổi |
|---|---|---|
| `plexo-common-go` | M1 | `services/admin/dto`, `clients/admin` (`Config`, `LookupUsers`, bỏ `GetUsers`), tag `v0.2.0`; `docs/repositories/plexo-common-go.md` |
| `plexo-admin-service` | M2 | HTTP server nội bộ (port 8080, cùng tiến trình) + endpoint, config `internal_http`, `internal`; nâng `v0.2.0`; `docs/contracts/plexo-admin-service.md`, `docs/repositories/plexo-admin-service.md` |
| `plexo-wallet-service`, `plexo-gift-service` | M2 | Nâng `v0.2.0`, không sửa code |
| `plexo-caro-game-service` | M3 | `UserDirectory.LookupUsers` thay `GetUsers(token, …)`; bỏ truyền token xuống service; config; nâng `v0.2.0` |
| Repo `plexo` | M2 | `scripts/placeholders.reqvar`, `service/plexo-admin-service/config/*.example` (`internal_http`, `internal`), `service/plexo-caro-game-service/config/*.example` (`services.admin.*`), compose (không mở port 8080 ra ngoài); `docs/deployment.md`, `docs/development.md` (port 8102), `docs/architecture.md` (mũi tên caro → admin nội bộ) |

## Kết quả duyệt

2027-01-01, chủ dự án duyệt trong chat: ý 2, 3, 5 đồng ý ngay; ý 1, 4 hỏi lại vì hiểu "server nội bộ mới" là service mới — sau khi làm rõ đó là HTTP server thứ hai (port 8080) trong cùng tiến trình `plexo-admin-service`, theo khuôn API nội bộ như wallet / caro, không có label Traefik → duyệt 1A và 4a. Chốt **1A · 2a · 3a · 4a · 5a**, tag `plexo-common-go` **`v0.2.0`** (D-067). Câu chữ ở *Bối cảnh*, *Phương án*, *Thiết kế chi tiết*, *Ảnh hưởng* đã sửa cho rõ điểm này (thiết kế không đổi).

## Điều chỉnh sau duyệt

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | CP-04-1 | Bản đầu | |
| 2027-01-01 | CP-04-1 | Chờ duyệt: đề xuất 1A · 2a · 3a · 4a · 5a (tag `v0.2.0`) | |
| 2027-01-01 | CP-04-1 | Đã duyệt 1A · 2a · 3a · 4a · 5a (tag `v0.2.0`); làm rõ câu chữ "server nội bộ" | 2027-01-01 |
