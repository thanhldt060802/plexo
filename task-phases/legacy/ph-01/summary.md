# PHASE 1 — Tổng kết

> **Lưu trữ** — tài liệu của Phase 1, giữ nội dung như lúc duyệt; tên repo / thư mục / đường dẫn và tham chiếu tài liệu đã cập nhật đến **2026-12-07** (repo `plexo`, `plexo-admin-service`, `plexo-caro-game-service`, `plexo-notification-service`, `plexo-main-ui`, `plexo-caro-game-ui`), chỗ thiết kế đã thay đổi về sau có ghi chú **Cập nhật**. Tài liệu hiện hành: `docs/` — kiến trúc và quy ước ở `docs/architecture.md` (quy ước: phần B), chạy local `docs/development.md`, triển khai `docs/deployment.md`, tồn đọng `docs/backlog.md` (**Cập nhật** 2026-12-16: nay ở `.claude/Task phases/Backlog.md`); khi mâu thuẫn, `docs/` thắng.

> Kết quả thực hiện `Phase 1.md` theo thiết kế `Phase 1 - Checkpoint 1.md`. Hoàn thành 2026-11-23.
> Kiến trúc và quy ước: `docs/architecture.md` (quy ước: phần B; lúc tổng kết nằm ở `.claude/CLAUDE.md` mục 6).

## 1. Definition of Done

| Tiêu chí | Trạng thái | Ghi chú |
|---|---|---|
| Chạy được toàn hệ thống ở local theo hướng dẫn | ✅ | Theo thống nhất (A6): chạy từng thành phần theo `docs/development.md` (Postgres + Redis bằng docker compose, BE `go run`, FE `pnpm dev`), không gom thành một lệnh. |
| Đăng nhập ở `plexo-main-ui` → mở Caro → vào game không cần đăng nhập lại | ✅ | Cookie phiên dùng chung (cùng origin). |
| Mở `plexo-caro-game-ui` khi chưa đăng nhập → đăng nhập → quay lại đúng game | ✅ | Quay lại đúng trang đang mở (ví dụ `/games/caro/history`). |
| Chơi trọn một trận với bot | ✅ | Kết thúc bằng 5 quân liên tiếp. |
| Chơi trọn một trận online giữa hai trình duyệt | ✅ | Thử 2026-11-23 với user (player2) trên trình duyệt riêng. |
| Lịch sử trận hiển thị đúng; API thống kê đúng | ✅ | Đối chiếu với database; lịch sử đúng ở cả hai người chơi. |
| Mọi bước kiểm tra ở mục 7 đều sạch | ✅ | BE: `go build / vet / test` + `golangci-lint` (service và `common/`). FE: `tsc --noEmit`, `lint`, `format:check`, `build`. |
| Mỗi repo có README (cách chạy, cấu trúc, quy tắc kiến trúc; FE: quy tắc atomic) | ✅ | 6 repo. |
| Tài liệu kiến trúc trong `plexo` và bảng repository trong `CLAUDE.md` đã cập nhật | ✅ | `docs/architecture.md`; bảng mục 2. |
| Quy ước đã chốt ghi vào `CLAUDE.md` mục 6 | ✅ | **Cập nhật**: nay ở `docs/architecture.md` phần B. |

## 2. Điểm khác so với spec / thiết kế ban đầu (đã thống nhất trong quá trình làm)

| Nội dung | Thay đổi |
|---|---|
| Cấu hình BE | `config/config.json` thay vì biến môi trường (FE vẫn `.env`). |
| Đăng nhập liên ứng dụng | Cùng origin, cookie `httpOnly` dùng chung — không cần mã dùng một lần. |
| Đường dẫn API | Kiểu REST và có phiên bản `/v1` (`/admin/v1/auth/verify`, `/admin/v1/users/{uuid}` …). |
| Kiến trúc BE | Đổi từ chia theo module nghiệp vụ sang **chia theo tầng** (`model / dto / service / repository / api/v1`) + repository generic trong `common/`. |
| Phiên đăng nhập | Token opaque trong Redis; thêm giới hạn `session_max_age` (30 ngày) bên cạnh `session_idle_ttl` (7 ngày, gia hạn khi dùng). |
| Ứng dụng mở rộng | Lưu thành resource `extension-apps` trong `plexo-admin-service`; API ghi dùng `X-Admin-Key`. |
| Trạng thái trận | Trận đang chơi, hàng chờ, phòng lưu ở Redis; Postgres chỉ lưu trận đã kết thúc. |
| Giao thức WebSocket | Thêm `room.left`, mã lỗi `BOT_UNKNOWN_LEVEL`, `ROOM_*`. |
| API thống kê | Thêm tham số `tz` (múi giờ tính ngày), mặc định 7 ngày gần nhất; lỗi `STATS_INVALID_*`. |

## 3. Lỗi phát hiện khi kiểm thử (đã sửa)

- `common/database`: service dừng khi chưa có migration nào (bước 1).
- `plexo-caro-game-ui`: logo bị xuống dòng / che trên mobile (bước 5).
- `plexo-caro-game-ui`: vào hàng chờ khi đã có người chờ sẵn thì không tự chuyển sang màn chơi (bước 8, phát hiện khi chơi thật giữa hai trình duyệt).

## 4. Tồn đọng và đề xuất

**Nên làm trước khi deploy**
1. ~~**Go 1.24 đã hết hỗ trợ**~~ — **Đã làm (2026-11-23)**: toàn bộ BE lên Go 1.26 (`go.mod` 1.26.10, `golang:1.26-alpine`, runtime `alpine:3.23`, CI `1.26.x`), thư viện lên bản mới nhất (Huma v2.41.0, go-redis v9.23.0, `x/crypto` v0.59.0…).
2. ~~**`NEXT_PUBLIC_*` gắn vào bundle lúc build**~~ — **đã xử lý (2026-11-25)**: CI truyền build-arg từ Variables của GitHub Environment (`dev` / `prod`), Dockerfile FE báo lỗi nếu thiếu. **Cập nhật**: không dùng GitHub Environments (repo private gói Free) — Variables đặt ở từng repo với tiền tố `DEV_` / `PROD_` (`docs/architecture.md` mục 10).
3. ~~**Compose deploy (`plexo/service`) chưa chạy thử thật**~~ — **đã chạy thử local (2026-11-25)** 2 stack `plexo-prod` / `plexo-dev` song song sau Traefik riêng (tách biệt host, cookie, phiên). Còn lại: chạy thật trên server qua Cloudflare Tunnel (hướng dẫn trong `docs/deployment.md`). **Cập nhật**: stack dev chạy thật trên server từ 2026-11-30; stack prod chưa dựng.

**Cải tiến sau** (**Cập nhật**: các mục 4–11 đã chuyển sang `docs/backlog.md`, theo dõi ở đó; từ 2026-12-16 file này nằm ở [`Backlog.md`](../../backlog.md))
4. `plexo-caro-game-service` chỉ chạy được một instance (khóa trận, hẹn giờ, WebSocket trong bộ nhớ). Mở rộng: khóa lạc quan theo `version` + pub/sub Redis.
5. Trận lưu Postgres lỗi chỉ thử lại khi khởi động lại → thêm job thử lại định kỳ.
6. `match.state` chưa mang trạng thái kết nối của đối thủ: tải lại trang khi đối thủ đang offline thì không thấy thông báo; tải lại trang làm đối thủ thấy thông báo mất kết nối chớp nhanh.
7. Khóa theo trận trong bộ nhớ không được dọn sau khi trận kết thúc (rất nhỏ, nhưng tăng dần theo số trận).
8. Đồng hồ lượt phía client tính theo giờ máy người chơi (lệch giờ máy → lệch vài giây hiển thị).
9. Chưa có phân quyền: API thống kê chỉ yêu cầu đăng nhập; API quản trị dùng `X-Admin-Key` (kế hoạch: tính năng quản lý API key).
10. Component UI trùng giữa `plexo-main-ui` và `plexo-caro-game-ui` → cân nhắc package UI chung khi có thêm ứng dụng.
11. Thư mục `common/` được copy thủ công giữa các service → tách thành repository chung khi ổn định. **Cập nhật**: đã làm (2026-12-07) — repo `plexo-common-go`. Mục 10 (package UI chung): quyết định không làm — mỗi UI một bản sắc riêng (`docs/architecture.md` mục 14).

## 5. Việc của chủ dự án

> **Cập nhật**: đã làm xong — repo GitHub (`plexo` ở tài khoản cá nhân, 5 repo source code trong organization `thanhldt-plexo`), repository Docker Hub cùng tên repo, secrets / variables CI (`docs/deployment.md`).

- Commit / push 5 repo mới (`plexo-admin-service`, `plexo-caro-game-service`, `plexo-main-ui`, `plexo-caro-game-ui`) và thay đổi trong `plexo`, `plexo-notification-service` (chưa commit gì trong Phase 1).
- Tạo repo GitHub (private), repository Docker Hub (`<tên repo>`), secrets / variables CI (`DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_BOT_CHAT_ID` — xem `deployment.md` §3) cho các repo mới.
- Dữ liệu test trong database local (user `alice_01`, `tester_ui`, `refactor_u` và các trận thử) có thể xóa bằng cách dừng Postgres và xóa `infrastructure/postgres/data` của repo `plexo` (mất toàn bộ dữ liệu local).
