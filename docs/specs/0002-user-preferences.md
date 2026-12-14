# Ngôn ngữ và giao diện dùng chung

Người dùng chọn ngôn ngữ và giao diện sáng / tối một lần, áp dụng cho mọi ứng dụng FE của Plexo trên cùng trình duyệt.

| | |
|---|---|
| Repo | `plexo-main-ui`, `plexo-caro-game-ui` (mọi FE mới cũng phải theo) |
| Chi tiết kỹ thuật | [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs) |
| Giao diện | Nút ngôn ngữ / giao diện trên header của mọi [prototype](../prototypes/README.md) |

## 1. Quy tắc

### Ngôn ngữ

- Hỗ trợ **tiếng Việt (`vi`, mặc định)** và **tiếng Anh (`en`)**.
- Ngôn ngữ không nằm trên URL; lưu ở cookie `NEXT_LOCALE` (đường dẫn `/`, 1 năm) — mọi ứng dụng cùng origin đọc chung cookie này, đổi ở ứng dụng nào cũng áp dụng cho ứng dụng khác.
- Giá trị cookie không hợp lệ / không có → tiếng Việt.
- Đổi ngôn ngữ: trang hiện tại render lại bằng ngôn ngữ mới, không mất trạng thái điều hướng.
- Dữ liệu có bản dịch từ server (ví dụ tên ứng dụng mở rộng) hiển thị theo ngôn ngữ đang chọn.
- Lỗi từ API: server trả mã lỗi + message tiếng Anh; FE hiển thị câu đã dịch theo **mã lỗi** (mã chưa có bản dịch thì dùng câu lỗi chung).

### Giao diện

- Ba lựa chọn: **sáng**, **tối**, **theo hệ thống** (mặc định).
- Lưu trong trình duyệt theo origin nên dùng chung giữa các ứng dụng; không lưu trên server (đổi thiết bị phải chọn lại).

### Vị trí điều khiển

- Có ở trang công khai (đăng nhập, đăng ký) và trong ứng dụng sau khi đăng nhập (thanh điều hướng của plexo-main-ui và Caro).

## 2. Ngoài phạm vi / chưa làm

- Lưu lựa chọn theo tài khoản (đồng bộ giữa các thiết bị).
- Thêm ngôn ngữ khác.

## 3. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
