# Ngôn ngữ và giao diện dùng chung

Người dùng chọn ngôn ngữ và giao diện sáng / tối một lần, áp dụng cho mọi ứng dụng FE của Plexo trên cùng trình duyệt.

| | |
|---|---|
| Repo | `plexo-main-ui`, `plexo-caro-game-ui` (mọi FE mới cũng phải theo) |
| Chi tiết kỹ thuật | [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs) |
| Giao diện | [Cài đặt — main-ui](../prototypes/0002-user-preferences/settings.html) · Caro: trạng thái *Cài đặt* ở [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) · trang công khai: nút trên header ([Đăng nhập](../prototypes/0001-account-and-session/login.html)) |

## 1. Quy tắc

### Ngôn ngữ

- Hỗ trợ **tiếng Việt (`vi`, mặc định)** và **tiếng Anh (`en`)**.
- Ngôn ngữ không nằm trên URL; lưu ở cookie `NEXT_LOCALE` (đường dẫn `/`, 1 năm) — mọi ứng dụng cùng origin đọc chung cookie này, đổi ở ứng dụng nào cũng áp dụng cho ứng dụng khác.
- Giá trị cookie không hợp lệ / không có → tiếng Việt.
- Đổi ngôn ngữ: trang hiện tại render lại bằng ngôn ngữ mới, không mất trạng thái điều hướng.
- Dữ liệu có bản dịch từ server (ví dụ tên ứng dụng mở rộng) hiển thị theo ngôn ngữ đang chọn.
- Lỗi từ API: server trả mã lỗi + message tiếng Anh; FE hiển thị câu đã dịch theo **mã lỗi** (mã chưa có bản dịch thì dùng câu lỗi chung).

### Giao diện

- Gọi là **Chủ đề** trên giao diện. Ba lựa chọn: **sáng**, **tối**, **theo hệ thống** (mặc định).
- Lưu trong trình duyệt theo origin nên dùng chung giữa các ứng dụng; không lưu trên server (đổi thiết bị phải chọn lại).

### Vị trí điều khiển

- **Trang công khai** (đăng nhập, đăng ký): nút ngôn ngữ và chủ đề ngay trên header.
- **Sau khi đăng nhập**: gom vào hộp thoại **Cài đặt** (mục *Chủ đề*, *Ngôn ngữ*; đổi là áp dụng ngay, không có nút lưu). Hộp thoại là chỗ đặt các cài đặt sau này (ví dụ *Âm thanh* của game).
  - `plexo-main-ui`: bấm avatar → menu tài khoản → *Cài đặt*.
  - Caro: mục *Cài đặt* ở cuối rail, ngay trên *Plexo Games* (màn rộng); nút bánh răng trên top bar (màn hẹp).

## 2. Ngoài phạm vi / chưa làm

- Lưu lựa chọn theo tài khoản (đồng bộ giữa các thiết bị).
- Thêm ngôn ngữ khác.

## 3. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
- Phase 2 (M2, 2026-12-17): sau khi đăng nhập, ngôn ngữ / chủ đề chuyển từ header vào hộp thoại *Cài đặt*; đổi tên *Giao diện* thành *Chủ đề*.
