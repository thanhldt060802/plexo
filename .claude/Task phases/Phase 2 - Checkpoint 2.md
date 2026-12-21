# PHASE 2 — Checkpoint 2: API theo tài nguyên, xác thực bằng middleware tách riêng

> Trạng thái: **đã triển khai** (2026-12-22, chưa deploy) — duyệt 2026-12-22; kết quả ở [`Phase 2.md`](Phase%202.md) mục *Sửa sau test dev*. Phát sinh sau test dev ([`Phase 2.md`](Phase%202.md) mục *Sửa sau test dev*).
> Áp dụng cho mọi service; quy tắc nghiệp vụ bị ảnh hưởng sửa ở spec khi triển khai (mục 6).
> File này chỉ ghi phần kỹ thuật.

## Kết quả duyệt

Duyệt toàn bộ 7 điểm ở mục 7, không đổi (2026-12-22).

### Thay đổi khi triển khai (2026-12-22)

- **Bảng xếp hạng (`GET /ranking/seasons/{uuid}`) và chi tiết trận (`GET /matches/{uuid}`) giữ chỉ người dùng đăng nhập** (bỏ khỏi điểm 4): hai API này tra tên User qua `GET /admin/v1/users` bằng token phiên của người xem — quản trị gọi bằng `X-Admin-Key` không có token, khóa quản trị của caro khác của admin-service; chi tiết trận lại trình bày theo góc nhìn "của mình". Người dùng chọn thu hẹp (hướng B); việc còn lại vào [`Backlog.md`](Backlog.md) (API nội bộ tra User của admin-service + format cho quản trị), làm ở Phase 3.
- `RequireAdminKey` cũng đánh dấu quản trị vào context (để `IsAdmin` đúng ở mọi API quản trị). API nội bộ dùng `InternalKeyGuard` (security scheme `internalKey`) cho đồng nhất.

## 1. Vấn đề và nguyên tắc

Hiện API quản trị nằm ở đường dẫn riêng theo **người gọi**: `GET /caro-game/v1/ranking/admin/seasons`, `GET /admin/v1/extension-apps/manage`. Cùng một tài nguyên có hai đường dẫn, hai format.

Nguyên tắc mới (REST: URL định danh **tài nguyên**, không định danh người gọi):

- **Một tài nguyên = một đường dẫn, một format trả về.** Người chơi và quản trị gọi cùng endpoint; ai được gọi do **middleware** của endpoint quyết định, cách xác thực nằm ở header (cookie / `Authorization` / `X-Admin-Key`).
- **Mỗi cách xác thực một middleware riêng**, không gộp một middleware rồi chia trường hợp. Endpoint khai báo chuỗi middleware theo ai được gọi (mục 2).
- **Kết quả phụ thuộc người gọi chỉ khi bắt buộc** (dữ liệu người chơi không được thấy); khi đó vẫn cùng schema, chỉ khác phạm vi dữ liệu, ghi rõ trong mô tả API.
- Khi có phân quyền thật (thay `X-Admin-Key`, [`architecture.md` mục 12](../../docs/architecture.md#12-xác-thực)) chỉ thay middleware, không đổi đường dẫn.

## 2. Middleware (`plexo-common-go/auth`)

| Middleware | Có sẵn? | Hành vi |
|---|---|---|
| `RequireSession` | Có — **sửa** | Như cũ: đọc token (Bearer / cookie), verify, đưa User + token vào context; thiếu → 401 `AUTH_UNAUTHENTICATED`. **Thêm**: request đã được xác thực là quản trị (`IsAdmin(ctx)`) → bỏ qua, gọi tiếp. |
| `RequireAdminKey` | Có — giữ | `X-Admin-Key` phải khớp; sai / thiếu / cấu hình rỗng → 403 `AUTH_INVALID_ADMIN_KEY`. Thêm: đánh dấu quản trị vào context. |
| `AllowAdminKey` | **Mới** | Không có header `X-Admin-Key` → gọi tiếp (middleware sau xét phiên). Có header và khớp → đánh dấu quản trị, gọi tiếp. **Có header nhưng sai** (hoặc cấu hình rỗng) → 403 `AUTH_INVALID_ADMIN_KEY` ngay, không rơi xuống xét phiên (gửi khóa sai là lỗi của bên gọi, báo rõ thay vì trả 401 khó hiểu). |
| `RequireInternalKey` | Có — giữ | API nội bộ, không đổi. |

Hàm mới: `IsAdmin(ctx) bool`. `UserFrom(ctx)` trả `nil, false` khi quản trị gọi (không có User).

Khai báo theo endpoint:

| Ai được gọi | Chuỗi middleware |
|---|---|
| Chỉ người dùng đăng nhập | `{requireSession}` |
| Chỉ quản trị | `{requireAdminKey}` |
| Người dùng **hoặc** quản trị | `{allowAdminKey, requireSession}` (thứ tự bắt buộc) |

**OpenAPI**: `plexo-common-go/httpserver` khai báo security scheme `session` (cookie `plexo_session` / Bearer) và `adminKey` (header `X-Admin-Key`); helper gắn `Security` cho operation theo chuỗi middleware (người dùng hoặc quản trị → hai phương án thay thế nhau). Trang docs có nút nhập khóa một lần cho mọi API, thay cho dòng mô tả "Yêu cầu header `X-Admin-Key`" ở từng API.

## 3. Rà soát endpoint (API public; API nội bộ không đổi)

Quy tắc phân loại: API **"của mình"** (`/me`, ví, vé, nhập giftcode, lịch sử của mình, WebSocket) → chỉ người dùng. API **ghi dữ liệu dùng chung** → chỉ quản trị. API **đọc dữ liệu dùng chung** → người dùng hoặc quản trị.

### `plexo-admin-service` (`/admin/v1`)

| Method | Path | Hiện tại | Mới | Ghi chú |
|---|---|---|---|---|
| POST | `/auth/register`, `/auth/login` | — | — | |
| POST / GET | `/auth/logout`, `/auth/verify` | Session | Session | |
| GET | `/users/{uuid}`, `/users?uuids=` | Session | **Session hoặc AdminKey** | Quản trị tra User |
| GET | `/extension-apps` | Session (đang bật, `{items}`) | **Session hoặc AdminKey**, phân trang `{items, page, page_size, total}` | Người dùng: chỉ ứng dụng đang bật; quản trị: mọi ứng dụng. **Gộp** `GET /extension-apps/manage` (bỏ) |
| POST / PATCH / DELETE | `/extension-apps[/{uuid}]` | AdminKey | AdminKey | |

### `plexo-caro-game-service` (`/caro-game/v1`)

| Method | Path | Hiện tại | Mới | Ghi chú |
|---|---|---|---|---|
| GET | `/me`, `/tickets`, `/matches`, `/ws` | Session | Session | Của mình |
| GET | `/matches/{uuid}` | Session (người tham gia) | Session | ~~Session hoặc AdminKey~~ — giữ như cũ, xem *Thay đổi khi triển khai* |
| GET | `/ranking/seasons` | Session (mùa đã bắt đầu) | **Session hoặc AdminKey** | Mọi mùa kể cả sắp tới, cùng kết quả cho mọi người gọi (mùa sắp tới vốn đã lộ qua `next_season`). **Gộp** `GET /ranking/admin/seasons` (bỏ) |
| GET | `/ranking/seasons/{uuid}` | Session | Session | ~~Session hoặc AdminKey~~ — giữ như cũ, xem *Thay đổi khi triển khai* |
| POST | `/ranking/seasons` | (`/ranking/admin/seasons`) | AdminKey | Đổi đường dẫn |
| PATCH / DELETE | `/ranking/seasons/{uuid}` | (`/ranking/admin/seasons/{uuid}`) | AdminKey | Đổi đường dẫn |
| GET | `/stats/overview`, `/stats/matches/daily` | Session | **Session hoặc AdminKey** | Dashboard quản trị sau này |

**Format mùa thống nhất** (`/ranking/seasons`, `season` của bảng xếp hạng, `next_season` / `ranking.season` của `/me`): `{uuid, name, starts_at, ends_at, status}` — `status` `upcoming | active | ended` thay cho `current` (bool). Bỏ `created_at` / `updated_at` khỏi response (không ai dùng).

### `plexo-wallet-service` (`/wallet/v1`)

Mọi API public là "của mình" (`/me…`) → Session, **không đổi**. Chưa có API quản trị ví (tra ví người khác → để Backlog khi cần).

### `plexo-gift-service` (`/gift/v1`)

| Method | Path | Mới | Ghi chú |
|---|---|---|---|
| POST | `/redemptions` | Session | Của mình |
| POST | `/redemptions/{uuid}/retry` | AdminKey | |
| * | `/handlers…`, `/codes…` | AdminKey | Người chơi không xem handler / danh sách code |

Không có tài nguyên nào hai bên cùng dùng → **không đổi đường dẫn**, chỉ chuyển sang khai báo security mới.

## 4. Ảnh hưởng FE

- `plexo-caro-game-ui`: type `Season` dùng `status` thay `current`; danh sách mùa ở trang xếp hạng / thẻ sảnh lọc bỏ `upcoming` (mùa sắp tới vẫn lấy từ `next_season`).
- `plexo-main-ui`: `GET /extension-apps` gửi `page_size=100` (tối đa) vì nay có phân trang; chỉ đọc `items` như cũ.

## 5. Phát hành và deploy

1. `plexo-common-go`: middleware + security scheme + test → tag **`v0.1.3`** (bạn push tag).
2. Các service lên `v0.1.3`, sửa endpoint theo mục 3; test unit / build / lint; E2E local.
3. Deploy dev cùng một đợt: admin-service + main-ui, caro-service + caro-ui (format mùa đổi → BE và FE phải lên cùng lúc), wallet + gift (chỉ đổi khai báo security).
4. Cấu hình server **không đổi** (không thêm khóa / placeholder). Đường dẫn cũ `/ranking/admin/seasons`, `/extension-apps/manage` trả 404 sau deploy.

## 6. Tài liệu cập nhật khi triển khai

`architecture.md` mục 12 (middleware xác thực, bảng ai được gọi) và phần B (quy ước: API theo tài nguyên, không tách đường dẫn theo người gọi; chuỗi middleware); spec 0003 (ứng dụng mở rộng), 0010 (mùa: API, format), 0006 (thống kê / chi tiết trận cho quản trị), 0001 (mục phân quyền); `docs/repositories/` của admin / caro / wallet / gift / main-ui / caro-ui; `Phase 2.md`.

## 7. Điểm cần duyệt

| # | Điểm |
|---|---|
| 1 | Nguyên tắc mục 1: một tài nguyên một đường dẫn, quyền do middleware |
| 2 | `AllowAdminKey`: thiếu header → xét phiên; **có header sai → 403 ngay** (không rơi xuống xét phiên) |
| 3 | `RequireSession` bỏ qua khi đã là quản trị (cách hai middleware tách riêng phối hợp trong chuỗi) |
| 4 | Phân loại endpoint mục 3, gồm các API **mới mở cho quản trị**: `/users…`, `/matches/{uuid}`, `/ranking/seasons/{uuid}`, `/stats/…` |
| 5 | `GET /ranking/seasons` trả mọi mùa (kể cả sắp tới) cho mọi người gọi; format mùa dùng `status` |
| 6 | `GET /extension-apps` gộp, phân trang, phạm vi theo người gọi |
| 7 | Security scheme trong OpenAPI (nút nhập khóa trên trang docs) |
