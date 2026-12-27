# plexo-admin-service

**BE (Go)** · module `plexo-admin-service` · route `api-plexo.thanhldt.site/admin` (local `http://localhost:8002/admin`) · OpenAPI `/admin/docs`

Quy ước chung (tầng, lỗi, thư viện `plexo-common-go`…): [`architecture.md` → B](../architecture.md#b-quy-ước). Tài liệu này chỉ nêu phần riêng của repo.

Nguồn sự thật duy nhất về **User** của cả hệ sinh thái và **xác thực tập trung**: mọi ứng dụng FE đăng nhập qua đây, mọi service khác verify token qua đây. Đồng thời giữ **resource dùng chung** — danh sách ứng dụng mở rộng (`extension-apps`) hiển thị trên plexo-main-ui.

**Tính năng:**

- Đăng ký, đăng nhập (đặt cookie phiên), đăng xuất, verify token → thông tin User đầy đủ.
- Lấy User theo UUID / nhiều UUID (cho service khác ghép tên người chơi…).
- Danh sách ứng dụng mở rộng (người dùng: đang hoạt động; quản trị: tất cả); quản trị thêm / sửa / xóa (header `X-Admin-Key`).
- Seed tài khoản dev khi khởi động (`seed.dev_users`, chỉ dùng local / dev).

API, event, mã lỗi: [`contracts/plexo-admin-service.md`](../contracts/plexo-admin-service.md) [RP-3b].

## Cấu trúc

### Luồng vận hành

- **Đăng nhập**: kiểm tra mật khẩu (bcrypt) → sinh token 32 byte ngẫu nhiên → lưu phiên trong Redis theo SHA-256 của token → đặt cookie `httpOnly` (`Domain = auth.cookie_domain`, `Secure` theo `auth.cookie_secure`).
- **Verify**: tra phiên theo hash token → gia hạn TTL (tối đa tới `session_max_age` kể từ lúc đăng nhập) → trả User.
- **Đăng xuất**: xóa phiên và hash khỏi tập phiên của User; mọi ứng dụng mất phiên ở request tiếp theo.
- Quy tắc nghiệp vụ (đăng ký, đăng nhập, thời hạn phiên, dùng chung phiên): [Tài khoản và phiên](../specs/SPEC-0001-account-and-session.md); ứng dụng mở rộng: [Danh sách ứng dụng mở rộng](../specs/SPEC-0003-extension-apps.md).

```
internal/model/        user.go, extension_app.go, session.go
internal/dto/          auth.go, user.go, extension_app.go
internal/service/      iauth.go + auth.go, iuser.go + user.go, iextension_app.go + extension_app.go, password.go, errors.go
internal/repository/   iuser.go, iextension_app.go, isession.go · db/ (user, extension_app) · redis/ (session)
internal/api/v1/       auth.go, user.go, extension_app.go
```

## Bảng dữ liệu

Postgres `plexo_admin` (user `user_plexo_admin`):

| Bảng | Cột chính |
|---|---|
| `users` | `uuid`, `username` (unique, ≤ 32), `display_name` (≤ 64), `password_hash` (bcrypt), `created_at`, `updated_at` |
| `extension_apps` | `uuid`, `code` (unique), `name` / `description` (jsonb theo locale `{"vi", "en"}`), `path`, `icon_url`, `sort_order`, `is_active`, thời gian. Migration seed sẵn app `caro` (`/games/caro`) |

Redis (ACL user dùng chung `user_plexo`, prefix `admin:`):

| Key | Kiểu | Nội dung | TTL |
|---|---|---|---|
| `admin:session:<sha256(token)>` | string (JSON) | `{user_uuid, created_at, user_agent, ip}` | min(`session_idle_ttl`, thời gian còn lại tới `session_max_age`) |
| `admin:user_sessions:<user_uuid>` | set | Các hash phiên của User | Theo phiên dài nhất |

## Cấu hình

| Khóa | Ý nghĩa |
|---|---|
| `http.base_path`, `http.cors_allowed_origins` | `/admin`; origin FE được gọi kèm credentials |
| `database.*`, `redis.*` | Kết nối Postgres (`host`, `port`, `username`, `password`, `name`, `ssl_mode`, `auto_migrate`) và Redis (`addr`, `username`, `password`, `db`) bằng user riêng của service |
| `auth.cookie_name` / `cookie_domain` / `cookie_secure` | Tên cookie theo môi trường; domain `thanhldt.site` trên server, để trống ở local |
| `auth.session_idle_ttl` / `session_max_age` | Mặc định `168h` / `720h` |
| `auth.admin_api_key` | Khóa cho API quản trị |
| `seed.dev_users` | Tài khoản tạo sẵn (để trống ở prod) |

## Quy ước code

Theo quy ước chung ở [`architecture.md` mục 13](../architecture.md#13-backend-go); repo không có quy ước riêng.
