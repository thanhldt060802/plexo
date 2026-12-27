# SPEC-0003 — Danh sách ứng dụng mở rộng

| | |
|---|---|
| **Vấn đề** | Trang chủ của `plexo-main-ui` liệt kê các ứng dụng trong hệ sinh thái (ví dụ game Caro) để người dùng mở; danh sách do quản trị viên quản lý. |
| **Trạng thái** | Hiện hành |
| **Tạo** | 2026-11-20 · PH-01 (trước kit) |
| **Duyệt** | 2026-12-28 · D-060 — chủ dự án duyệt chuyển sang khuôn kit |
| **Cập nhật** | 2026-12-28 · D-060 — Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ |
| **Triển khai ở** | PH-01, PH-02 |
| **Repo** | `plexo-admin-service` (lưu và quản lý), `plexo-main-ui` (hiển thị) |
| **Liên quan** | Giao diện: Prototype: [Trang chủ](../prototypes/SPEC-0003-extension-apps/home.html) · Chi tiết kỹ thuật: [`plexo-admin-service`](../repositories/plexo-admin-service.md), [`plexo-main-ui`](../repositories/plexo-main-ui.md) · Contract: [`plexo-admin-service`](../contracts/plexo-admin-service.md) |

## Thuật ngữ

- **Ứng dụng mở rộng** (`extension_app`): một ứng dụng FE riêng chạy chung domain, mở bằng đường dẫn `path` (ví dụ Caro: `/games/caro`).

## Quy tắc nghiệp vụ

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
- Tên / mô tả theo ngôn ngữ người dùng đang chọn ([Ngôn ngữ và giao diện](SPEC-0002-user-preferences.md)).
- Bấm vào thẻ → mở `path` trên cùng domain (chuyển trang thật, không phải điều hướng nội bộ — mỗi ứng dụng là một app Next.js riêng); phiên đăng nhập dùng chung nên không phải đăng nhập lại.
- Có trạng thái đang tải / danh sách rỗng / lỗi.

### Quản trị

- Thêm / sửa một phần / xóa bằng API, quản trị xác thực bằng header `X-Admin-Key` (chưa có giao diện quản trị, chưa có phân quyền). Xem danh sách dùng chung API với người dùng (`GET /admin/v1/extension-apps`, có phân trang): người dùng chỉ thấy ứng dụng đang bật, quản trị thấy mọi ứng dụng (kể cả đang tắt).
- Mặc định có sẵn ứng dụng `caro` (`/games/caro`) do migration tạo.

## Contract đề xuất

Đã triển khai; contract hiện hành ở [`plexo-admin-service` → SPEC-0003](../contracts/plexo-admin-service.md#spec-0003) [RS-6c]: `EXTENSION_APP_NOT_FOUND`, `EXTENSION_APP_CODE_TAKEN`, `AUTH_UNAUTHENTICATED`, `AUTH_INVALID_ADMIN_KEY`, `VALIDATION_FAILED`.

## Ngoài phạm vi

- Giao diện quản trị, phân quyền quản trị viên thay cho `X-Admin-Key`.
- Ẩn / hiện ứng dụng theo từng User.

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2026-11-20 | PH-01 | chốt toàn bộ nội dung trên. | 2026-11-20 |
| 2026-12-22 | PH-02 | (sau test dev) quản trị xem danh sách bằng chung `GET /extension-apps` (bỏ `/extension-apps/manage`), có phân trang cho mọi người gọi ([Phase 2 Checkpoint 2](../../task-phases/legacy/ph-02/checkpoint-2.md)). | 2026-12-22 |
| 2026-12-28 | D-060 | Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ | 2026-12-28 |
