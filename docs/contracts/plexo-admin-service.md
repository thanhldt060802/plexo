# plexo-admin-service — Contract

<!-- Nơi duy nhất định nghĩa chi tiết endpoint / event của service: request, response, trường, mã lỗi [RS-6a].
     Cột Dùng ở liệt kê các SPEC dùng endpoint / event; đọc trước khi sửa [RS-6b]. Không có trạng thái, chỉ nội dung đã chốt [DC-1a].
     Mục API chuyển từ docs/repositories/; mục SPEC-<NNNN> tách nguyên văn từ spec khi chuyển sang kit (D-060).
     Ở mục SPEC-<NNNN>, cột Dùng ở ghi spec gốc; spec mở rộng message / trường ghi ở mục của spec đó. -->

## API

Auth ([`architecture.md` mục 12](../architecture.md#12-xác-thực)): `Session` = cookie phiên (tên theo `auth.cookie_name`) hoặc `Authorization: Bearer <token>`; `AdminKey` = header `X-Admin-Key`; `Session / AdminKey` = một trong hai (`SessionOrAdminKeyGuard`; có `X-Admin-Key` sai → 403, không xét phiên).

| Endpoint | Auth | Mô tả | Dùng ở |
|---|---|---|---|
| `POST /admin/v1/auth/register` | — | Đăng ký `{username, display_name, password}` → `201 User`; username / tên hiển thị được bỏ khoảng trắng đầu cuối rồi mới kiểm tra (tên hiển thị rỗng / > 64 ký tự → `422 VALIDATION_FAILED`) | SPEC-0001 |
| `POST /admin/v1/auth/login` | — | `{username, password}` → `200 User` + Set-Cookie | SPEC-0001 |
| `POST /admin/v1/auth/logout` | Session (không bắt buộc) | Xóa phiên (nếu còn) + cookie → `204`; phiên đã hết hạn / không có token vẫn `204` | SPEC-0001 |
| `GET /admin/v1/auth/verify` | Session | Thông tin User của token (gia hạn phiên) | SPEC-0001 |
| `GET /admin/v1/users/{uuid}` | Session / AdminKey | Lấy User theo UUID | SPEC-0001 |
| `GET /admin/v1/users?uuids=a,b` | Session / AdminKey | Lấy nhiều User (tối đa 100) | SPEC-0001 |
| `GET /admin/v1/extension-apps?page&page_size` | Session / AdminKey | Ứng dụng mở rộng theo thứ tự hiển thị (phân trang): người dùng chỉ thấy ứng dụng đang hoạt động, quản trị thấy tất cả | SPEC-0003 |
| `POST /admin/v1/extension-apps` | AdminKey | Tạo ứng dụng mở rộng | SPEC-0003 |
| `PATCH /admin/v1/extension-apps/{uuid}` | AdminKey | Cập nhật một phần | SPEC-0003 |
| `DELETE /admin/v1/extension-apps/{uuid}` | AdminKey | Xóa | SPEC-0003 |

### API nội bộ

HTTP server thứ hai của service: port 8080 trong container (local 8102), base `/admin/internal`, không qua Traefik — chỉ service khác trong mạng stack gọi được ([`architecture.md` mục 12](../architecture.md#12-xác-thực), D-017). Header `X-Internal-Key` khớp khóa của một bên gọi trong `internal.api_keys`; thiếu / sai → `403 AUTH_INVALID_INTERNAL_KEY`. Khóa của `caro`: placeholder `shared.service.internal.caro.admin.api_key`. Client dùng chung: `plexo-common-go/clients/admin.LookupUsers` (D-067).

| Endpoint | Bên gọi | Mô tả | Dùng ở |
|---|---|---|---|
| `GET /admin/internal/v1/users?uuids=a,b` | `plexo-caro-game-service` (`caro`) | Tra nhiều User để hiện tên (service game: đối thủ, lịch sử, xếp hạng, phòng chờ) mà không cần phiên của người xem. `uuids`: 1 – 100 UUID (`MaxUserUUIDs`), phân tách bằng dấu phẩy; thiếu / sai định dạng / quá 100 → `422 VALIDATION_FAILED`. `200 {"items": [User]}` — cùng schema với `GET /admin/v1/users` (`UsersResponse` trong `plexo-common-go/services/admin/dto`); UUID không tồn tại bị bỏ qua, không theo thứ tự gửi | SPEC-0004, SPEC-0006, SPEC-0010 |

`User` = `{uuid, username, display_name, created_at, updated_at}` (`plexo-common-go/auth.User`), như API công khai.

## SPEC-0001

Tách từ [SPEC-0001](../specs/SPEC-0001-account-and-session.md) khi chuyển sang kit (D-060).

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `AUTH_INVALID_CREDENTIALS` (401) | Sai username hoặc mật khẩu | SPEC-0001 |
| `AUTH_UNAUTHENTICATED` (401) | Không có token, token sai, phiên hết hạn / đã đăng xuất | SPEC-0001 |
| `USER_USERNAME_TAKEN` (409) | Đăng ký trùng username | SPEC-0001 |
| `VALIDATION_FAILED` (422) | Dữ liệu không đúng định dạng | SPEC-0001 |

## SPEC-0003

Tách từ [SPEC-0003](../specs/SPEC-0003-extension-apps.md) khi chuyển sang kit (D-060).

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `EXTENSION_APP_NOT_FOUND` (404) | UUID không tồn tại | SPEC-0003 |
| `EXTENSION_APP_CODE_TAKEN` (409) | Trùng `code` | SPEC-0003 |
| `AUTH_UNAUTHENTICATED` (401) | Xem danh sách khi chưa đăng nhập | SPEC-0003 |
| `AUTH_INVALID_ADMIN_KEY` (403) | API quản trị sai / thiếu `X-Admin-Key` | SPEC-0003 |
| `VALIDATION_FAILED` (422) | Sai định dạng trường | SPEC-0003 |
