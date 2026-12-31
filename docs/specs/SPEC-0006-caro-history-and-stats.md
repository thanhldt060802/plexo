# SPEC-0006 — Caro: lịch sử và thống kê

| | |
|---|---|
| **Vấn đề** | Xem lại các trận đã chơi, xem lại từng nước, thống kê thắng / thua của bản thân và số liệu tổng quan của game. |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2026-11-20 · PH-01 (trước kit) |
| **Duyệt** | 2027-01-01 · REQ-0003 — chủ dự án duyệt quản trị xem chi tiết trận (góc nhìn quản trị, `ratings`) |
| **Cập nhật** | 2027-01-01 · REQ-0003 — Chốt Q1–Q5: không xem trận đang diễn ra, ratings chỉ cho quản trị, chỉ API; danh sách trận của User để Backlog |
| **Triển khai ở** | PH-01, PH-02 |
| **Repo** | `plexo-caro-game-service` (REST), `plexo-caro-game-ui` (sảnh, `/games/caro/history`) |
| **Liên quan** | Giao diện: Prototype: [Lịch sử](../prototypes/SPEC-0006-caro-history-and-stats/history.html), [Xem lại trận](../prototypes/SPEC-0006-caro-history-and-stats/replay.html), thống kê ở [Sảnh](../prototypes/SPEC-0004-caro-matchmaking/lobby.html) · Chi tiết kỹ thuật: [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) · Contract: [`plexo-caro-game-service`](../contracts/plexo-caro-game-service.md) |

## Bối cảnh

Điều kiện: Mọi API cần đăng nhập; API thống kê và chi tiết trận: đăng nhập hoặc quản trị (`X-Admin-Key`) ([REQ-0003](../requirements/REQ-0003-caro-admin-view.md))

## Quy tắc nghiệp vụ

### Lịch sử trận

- Chỉ gồm trận **đã kết thúc** mà mình tham gia (trận đang chơi chưa có ở đây — có trận dở thì FE tự chuyển về màn chơi).
- Mới nhất trước; lọc theo chế độ (`pvp` / `bot` / tất cả); phân trang (mặc định 20 trận / trang, tối đa 100).
- Mỗi trận hiện: chế độ, người chơi hai quân (tên hiển thị, hoặc máy), quân của mình, kết quả theo góc nhìn của mình (`outcome`: thắng / thua / hòa) và lý do kết thúc, số nước, thời gian bắt đầu / kết thúc.
- Nhãn kết quả (lịch sử, xem lại, trận gần đây ở sảnh, hộp kết quả cuối trận): thắng → **Chiến thắng**; thua do mình thoát trận (`end_reason = left`) → **Thất bại (thoát trận)**; thua vì lý do khác → **Thất bại**; hòa → **Hòa**. Lý do kèm theo dùng cùng bảng góc nhìn với hộp kết quả ([0005 — Kết thúc](SPEC-0005-caro-gameplay.md#kết-thúc)).
- Tên người chơi lấy từ `plexo-admin-service` tại thời điểm xem (đổi tên hiển thị thì lịch sử hiện tên mới) — với cả người chơi và quản trị (cách tra là kỹ thuật nội bộ, không phụ thuộc phiên của người xem).

### Xem lại trận

- Chi tiết trận kèm **toàn bộ nước đi** theo thứ tự. Người dùng: **chỉ người tham gia** xem được — người khác nhận `MATCH_NOT_FOUND` như trận không tồn tại. Quản trị: xem được mọi trận ([bên dưới](#quản-trị-xem-chi-tiết-trận)).
- Điều khiển: về đầu / lùi / tiến / tới cuối (kèm số nước *Nước k / n*); tới cuối thì tô chuỗi thắng (nếu có).

### Quản trị xem chi tiết trận

- Quản trị gọi `GET /matches/{uuid}` bằng `X-Admin-Key` (không cần phiên), xem được **mọi trận đã kết thúc**, cả online lẫn với máy. Trận không tồn tại hoặc chưa kết thúc → `MATCH_NOT_FOUND`, như với người dùng; quản trị không xem trận đang diễn ra (số trận đang chơi có ở [thống kê tổng quan](#thống-kê-tổng-quan-chưa-có-giao-diện)). Có header `X-Admin-Key` nhưng sai → `AUTH_INVALID_ADMIN_KEY`.
- **Góc nhìn quản trị** — cùng một format với người dùng (một tài nguyên, một format), các trường "của mình" không có nghĩa thì để `null`:
  - `my_symbol`, `outcome`, `rating` → `null`;
  - kết quả đọc theo quân: `result` (`x_win` / `o_win` / `draw`), `end_reason`, `players.x` / `players.o` như hiện tại;
  - thêm `ratings {x, o}`: điểm xếp hạng của **từng quân** (cùng nội dung `rating` mà người đó thấy — [0010](SPEC-0010-caro-ranking.md#điểm-của-một-trận)); `null` nếu không phải trận xếp hạng. Người dùng gọi thì `ratings` là `null` — người chơi vẫn chỉ thấy điểm của mình như hiện tại.
- Người dùng gọi: không đổi gì.
- Chưa có giao diện quản trị: gọi API trực tiếp (trang tài liệu API có ô nhập khóa); không có prototype.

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

## Contract đề xuất

Đã triển khai; contract hiện hành ở [`plexo-caro-game-service` → SPEC-0006](../contracts/plexo-caro-game-service.md#spec-0006) [RS-6c]: `MATCH_NOT_FOUND`, `STATS_INVALID_RANGE`, `STATS_INVALID_TIMEZONE`, `AUTH_UNAUTHENTICATED`.

Phần đổi ([REQ-0003](../requirements/REQ-0003-caro-admin-view.md), chưa triển khai):

| Endpoint | Đổi | Dùng ở |
|---|---|---|
| `GET /caro-game/v1/matches/{uuid}` | Auth `Session` → **`Session / AdminKey`**. Quản trị: mọi trận đã kết thúc; `my_symbol`, `outcome`, `rating` = `null`. Thêm trường `ratings`: `{x, o}`, mỗi bên cùng format `rating` (`null` nếu không phải trận xếp hạng; bên là máy luôn `null`); người dùng gọi thì `ratings` = `null` | SPEC-0006, SPEC-0010 |

| Lỗi | Đổi |
|---|---|
| `MATCH_NOT_FOUND` (404) | Khi nào: trận không tồn tại, chưa kết thúc, hoặc (người dùng) mình không tham gia |
| `AUTH_INVALID_ADMIN_KEY` (403) | Thêm cho `GET /matches/{uuid}`: có header `X-Admin-Key` nhưng sai |

## Ngoài phạm vi

- Giao diện thống kê tổng quan, bảng xếp hạng, điểm / Elo.
- Xem lịch sử của người khác, chia sẻ trận.
- Quản trị xem danh sách trận / lịch sử trận của một User (`GET /matches` vẫn chỉ cho người dùng) — để Backlog.
- Quản trị xem trận đang diễn ra.
- Giao diện quản trị.
- Phân quyền cho API thống kê và quản trị.

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2026-11-20 | PH-01 | chốt toàn bộ nội dung trên. | 2026-11-20 |
| 2026-12-17 | PH-02/M3 | nhãn kết quả *Chiến thắng / Thất bại / Thất bại (thoát trận) / Hòa*; thống kê tổng quan đếm phòng đang tìm đối thủ thay cho hàng chờ. | 2026-12-17 |
| 2026-12-18 | PH-02/M4 | lịch sử / chi tiết trận thêm `stake`, `room_kind`; số PXC được / mất dưới nhãn kết quả ([0009](SPEC-0009-caro-betting.md)). | 2026-12-18 |
| 2026-12-22 | PH-02 | (sau test dev) API thống kê cho cả quản trị (`X-Admin-Key`) — [Phase 2 Checkpoint 2](../../task-phases/legacy/ph-02/checkpoint-2.md). | 2026-12-22 |
| 2026-12-22 | PH-02 | (sau test dev) thẻ thống kê ở sảnh thêm *Tỉ lệ thắng*, bố cục số trận + tỉ lệ thắng / thắng – thua – hòa. | 2026-12-22 |
| 2026-12-22 | PH-02 | (kiểm thử toàn hệ thống) bỏ *thanh trượt theo nước* ở màn xem lại cho khớp prototype đã chốt và UI. | 2026-12-22 |
| 2026-12-28 | D-060 | Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ | 2026-12-28 |
| 2027-01-01 | REQ-0003 | Quản trị xem chi tiết mọi trận đã kết thúc, format góc nhìn quản trị | |
| 2027-01-01 | REQ-0003 | Chốt Q1–Q5: không xem trận đang diễn ra, ratings chỉ cho quản trị, chỉ API; danh sách trận của User để Backlog | 2027-01-01 |
