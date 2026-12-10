# Backlog

Việc đã biết nhưng chưa làm: tồn đọng kỹ thuật, cải tiến, việc vận hành chưa chốt. Không chứa spec tính năng của phase (spec nằm ở [`.claude/Task phases/`](../.claude/Task%20phases/)).

- Thêm mục khi phát hiện việc cần làm mà chưa làm ngay; ghi rõ vùng ảnh hưởng và lý do.
- Làm xong → xóa mục khỏi file này trong cùng thay đổi; nếu là quyết định / quy ước mới thì ghi vào [`architecture.md`](architecture.md).

## Vận hành / DevOps

| Việc | Lý do / ghi chú |
|---|---|
| Bước gửi Telegram trong workflow: `continue-on-error: true` + `curl --retry 3 --retry-all-errors` | Runner `homelab-server-01` thỉnh thoảng lỗi `curl (35)` khi gọi Telegram (mạng ISP), làm job báo đỏ dù build / deploy đã xong — phải re-run tay. Áp dụng cho workflow của 5 repo source code. |
| Thêm swap (khoảng 2 GB) cho server | Server chưa có swap; thêm để tránh OOM khi chạy song song hai stack (dev + prod) và lúc deploy. |
| `setup-stack.sh`: báo rõ khi không hỏi được placeholder `input` | Không mở được `/dev/tty` (ví dụ shell sau khi đổi user không có terminal) thì `ask()` im lặng bỏ qua, chỉ cuối output mới ghi "Chưa có giá trị (input)". In ngay `! Không hỏi được <tên> (không có terminal) — điền vào <file> rồi chạy lại`. |

## Kỹ thuật (tồn đọng từ Phase 1)

| Việc | Vùng | Lý do / ghi chú |
|---|---|---|
| Chạy nhiều instance `plexo-caro-game-service` | `plexo-caro-game-service` | Khóa trận, hẹn giờ lượt, WebSocket nằm trong bộ nhớ instance. Hướng: khóa lạc quan theo `version` + pub/sub Redis. |
| Job thử lại định kỳ khi lưu trận vào Postgres lỗi | `plexo-caro-game-service` | Hiện chỉ thử lại khi khởi động lại service. |
| `match.state` mang trạng thái kết nối của đối thủ | `plexo-caro-game-service`, `plexo-caro-game-ui` | Tải lại trang khi đối thủ offline không thấy thông báo; tải lại trang làm đối thủ thấy thông báo mất kết nối chớp nhanh. |
| Dọn khóa theo trận trong bộ nhớ sau khi trận kết thúc | `plexo-caro-game-service` | Nhỏ nhưng tăng dần theo số trận. |
| Đồng hồ lượt phía client theo độ lệch giờ server | `plexo-caro-game-ui` | Đang tính theo giờ máy người chơi → lệch giờ máy thì lệch vài giây hiển thị. |
| Phân quyền / quản lý API key | `plexo-admin-service` | API thống kê chỉ yêu cầu đăng nhập; API quản trị dùng một `X-Admin-Key` chung. |
