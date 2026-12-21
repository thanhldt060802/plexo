# Danh sách ứng dụng mở rộng

Trang chủ của `plexo-main-ui` liệt kê các ứng dụng trong hệ sinh thái (ví dụ game Caro) để người dùng mở; danh sách do quản trị viên quản lý.

| | |
|---|---|
| Repo | `plexo-admin-service` (lưu và quản lý), `plexo-main-ui` (hiển thị) |
| Chi tiết kỹ thuật | [`plexo-admin-service`](../repositories/plexo-admin-service.md), [`plexo-main-ui`](../repositories/plexo-main-ui.md) |
| Giao diện | Prototype: [Trang chủ](../prototypes/0003-extension-apps/home.html) |

## 1. Thuật ngữ

- **Ứng dụng mở rộng** (`extension_app`): một ứng dụng FE riêng chạy chung domain, mở bằng đường dẫn `path` (ví dụ Caro: `/games/caro`).

## 2. Quy tắc

### Thông tin một ứng dụng

| Trường | Quy tắc |
|---|---|
| `code` | Mã định danh duy nhất, chữ thường / số, nối bằng `-` (ví dụ `caro`), ≤ 64 ký tự. Trùng → `EXTENSION_APP_CODE_TAKEN` |
| `name`, `description` | Nội dung theo **từng ngôn ngữ hỗ trợ**: bắt buộc đủ `vi` và `en`, mỗi bản 1–500 ký tự |
| `path` | Đường dẫn trên domain FE, bắt đầu bằng `/` (chữ thường, số, `-`, `/`), ≤ 255 ký tự |
| `icon_url` | Tùy chọn, URL; khi cập nhật gửi chuỗi rỗng để xóa icon |
| `sort_order` | Số thứ tự hiển thị (mặc định 0) |
| `is_active` | Mặc định bật; tắt thì ẩn khỏi trang chủ nhưng vẫn giữ dữ liệu |

### Hiển thị (người dùng đã đăng nhập)

- Chỉ hiện ứng dụng đang bật, sắp theo `sort_order` tăng dần, trùng thì theo `code`.
- Tên / mô tả theo ngôn ngữ người dùng đang chọn ([Ngôn ngữ và giao diện](0002-user-preferences.md)).
- Bấm vào thẻ → mở `path` trên cùng domain (chuyển trang thật, không phải điều hướng nội bộ — mỗi ứng dụng là một app Next.js riêng); phiên đăng nhập dùng chung nên không phải đăng nhập lại.
- Có trạng thái đang tải / danh sách rỗng / lỗi.

### Quản trị

- Thêm / sửa một phần / xóa bằng API, quản trị xác thực bằng header `X-Admin-Key` (chưa có giao diện quản trị, chưa có phân quyền). Xem danh sách dùng chung API với người dùng (`GET /admin/v1/extension-apps`, có phân trang): người dùng chỉ thấy ứng dụng đang bật, quản trị thấy mọi ứng dụng (kể cả đang tắt).
- Mặc định có sẵn ứng dụng `caro` (`/games/caro`) do migration tạo.

## 3. Lỗi

| Mã | Khi nào |
|---|---|
| `EXTENSION_APP_NOT_FOUND` (404) | UUID không tồn tại |
| `EXTENSION_APP_CODE_TAKEN` (409) | Trùng `code` |
| `AUTH_UNAUTHENTICATED` (401) | Xem danh sách khi chưa đăng nhập |
| `AUTH_INVALID_ADMIN_KEY` (403) | API quản trị sai / thiếu `X-Admin-Key` |
| `VALIDATION_FAILED` (422) | Sai định dạng trường |

## 4. Ngoài phạm vi / chưa làm

- Giao diện quản trị, phân quyền quản trị viên thay cho `X-Admin-Key`.
- Ẩn / hiện ứng dụng theo từng User.

## 5. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
- Phase 2 (sau test dev, 2026-12-22): quản trị xem danh sách bằng chung `GET /extension-apps` (bỏ `/extension-apps/manage`), có phân trang cho mọi người gọi ([Phase 2 Checkpoint 2](../../.claude/Task%20phases/Phase%202%20-%20Checkpoint%202.md)).
