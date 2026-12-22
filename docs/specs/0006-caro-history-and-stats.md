# Caro: lịch sử và thống kê

Xem lại các trận đã chơi, xem lại từng nước, thống kê thắng / thua của bản thân và số liệu tổng quan của game.

| | |
|---|---|
| Repo | `plexo-caro-game-service` (REST), `plexo-caro-game-ui` (sảnh, `/games/caro/history`) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Lịch sử](../prototypes/0006-caro-history-and-stats/history.html), [Xem lại trận](../prototypes/0006-caro-history-and-stats/replay.html), thống kê ở [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) |
| Điều kiện | Mọi API cần đăng nhập; API thống kê: đăng nhập hoặc quản trị (`X-Admin-Key`) |

## 1. Quy tắc

### Lịch sử trận

- Chỉ gồm trận **đã kết thúc** mà mình tham gia (trận đang chơi chưa có ở đây — có trận dở thì FE tự chuyển về màn chơi).
- Mới nhất trước; lọc theo chế độ (`pvp` / `bot` / tất cả); phân trang (mặc định 20 trận / trang, tối đa 100).
- Mỗi trận hiện: chế độ, người chơi hai quân (tên hiển thị, hoặc máy), quân của mình, kết quả theo góc nhìn của mình (`outcome`: thắng / thua / hòa) và lý do kết thúc, số nước, thời gian bắt đầu / kết thúc.
- Nhãn kết quả (lịch sử, xem lại, trận gần đây ở sảnh, hộp kết quả cuối trận): thắng → **Chiến thắng**; thua do mình thoát trận (`end_reason = left`) → **Thất bại (thoát trận)**; thua vì lý do khác → **Thất bại**; hòa → **Hòa**. Lý do kèm theo dùng cùng bảng góc nhìn với hộp kết quả ([0005 — Kết thúc](0005-caro-gameplay.md#kết-thúc)).
- Tên người chơi lấy từ `plexo-admin-service` tại thời điểm xem (đổi tên hiển thị thì lịch sử hiện tên mới).

### Xem lại trận

- Chi tiết trận kèm **toàn bộ nước đi** theo thứ tự; **chỉ người tham gia** xem được — người khác nhận `MATCH_NOT_FOUND` như trận không tồn tại.
- Điều khiển: về đầu / lùi / tiến / tới cuối (kèm số nước *Nước k / n*); tới cuối thì tô chuỗi thắng (nếu có).

### Thống kê cá nhân

- Trả kèm `GET /me` và hiện ở sảnh: tổng số trận, thắng, thua, hòa — tính **mọi chế độ** (cả trận với máy), chỉ trận đã kết thúc.
- Thẻ *Thống kê của bạn* ở sảnh: hàng trên *Số trận* và *Tỉ lệ thắng* (= thắng / tổng số trận, làm tròn tới số nguyên %; chưa có trận: *—*), hàng dưới *Thắng / Thua / Hòa*. Tỉ lệ thắng tính ở FE từ các số trên.

### Thống kê tổng quan (chưa có giao diện)

- `GET /stats/overview`: số người đã từng vào game, số trận đã kết thúc (theo chế độ, theo kết quả `x_win` / `o_win` / `draw`), số trận đang chơi, số phòng tự ghép đang tìm đối thủ.
- `GET /stats/matches/daily?from&to&tz`: số trận kết thúc theo từng ngày và chế độ.
  - Mặc định 7 ngày gần nhất tính tới hôm nay; khoảng tối đa **90 ngày**, `from` không được sau `to`.
  - `tz`: múi giờ IANA (ví dụ `Asia/Ho_Chi_Minh`) để chia ngày, mặc định `UTC`.
  - Ngày không có trận vẫn trả về với giá trị 0.
- Chỉ trả số liệu tổng hợp, không có dữ liệu cá nhân; mọi User đã đăng nhập và quản trị (`X-Admin-Key`) đều gọi được (chưa có phân quyền).

## 2. Lỗi

| Mã | Khi nào |
|---|---|
| `MATCH_NOT_FOUND` (404) | Trận không tồn tại, chưa kết thúc, hoặc mình không tham gia |
| `STATS_INVALID_RANGE` (422) | `from` sau `to` hoặc khoảng vượt 90 ngày |
| `STATS_INVALID_TIMEZONE` (422) | `tz` không phải múi giờ IANA hợp lệ |
| `AUTH_UNAUTHENTICATED` (401) | Chưa đăng nhập / phiên hết hạn |

## 3. Ngoài phạm vi / chưa làm

- Giao diện thống kê tổng quan, bảng xếp hạng, điểm / Elo.
- Xem lịch sử của người khác, chia sẻ trận.
- Phân quyền cho API thống kê.

## 4. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
- Phase 2 (M3, 2026-12-17): nhãn kết quả *Chiến thắng / Thất bại / Thất bại (thoát trận) / Hòa*; thống kê tổng quan đếm phòng đang tìm đối thủ thay cho hàng chờ.
- Phase 2 (M4, 2026-12-18): lịch sử / chi tiết trận thêm `stake`, `room_kind`; số PXC được / mất dưới nhãn kết quả ([0009](0009-caro-betting.md)).
- Phase 2 (sau test dev, 2026-12-22): API thống kê cho cả quản trị (`X-Admin-Key`) — [Phase 2 Checkpoint 2](../../.claude/Task%20phases/Phase%202%20-%20Checkpoint%202.md).
- Phase 2 (sau test dev, 2026-12-22): thẻ thống kê ở sảnh thêm *Tỉ lệ thắng*, bố cục số trận + tỉ lệ thắng / thắng – thua – hòa.
- Phase 2 (kiểm thử toàn hệ thống, 2026-12-22): bỏ *thanh trượt theo nước* ở màn xem lại cho khớp prototype đã chốt và UI.
