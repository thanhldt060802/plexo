# SPEC-0001 — Tài khoản và phiên đăng nhập dùng chung

| | |
|---|---|
| **Vấn đề** | Đăng ký, đăng nhập, đăng xuất và cách một phiên đăng nhập được dùng chung cho mọi ứng dụng trong hệ sinh thái Plexo. |
| **Trạng thái** | Hiện hành |
| **Tạo** | 2026-11-20 · PH-01 (trước kit) |
| **Duyệt** | 2026-12-28 · D-060 — chủ dự án duyệt chuyển sang khuôn kit |
| **Cập nhật** | 2026-12-28 · D-060 — Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ |
| **Triển khai ở** | PH-01 |
| **Repo** | `plexo-admin-service` (nguồn sự thật của User và phiên), `plexo-main-ui` (form đăng nhập / đăng ký), mọi FE và service khác (dùng phiên) |
| **Liên quan** | Giao diện: Prototype: [Đăng nhập](../prototypes/SPEC-0001-account-and-session/login.html), [Đăng ký](../prototypes/SPEC-0001-account-and-session/register.html) · Chi tiết kỹ thuật: [`architecture.md` → Xác thực](../architecture.md#4-xác-thực-và-đăng-nhập-liên-ứng-dụng), [`plexo-admin-service`](../repositories/plexo-admin-service.md) · Contract: [`plexo-admin-service`](../contracts/plexo-admin-service.md) |

## Thuật ngữ

- **User**: tài khoản dùng chung cho mọi ứng dụng (`uuid`, `username`, `display_name`). Ứng dụng khác chỉ tham chiếu `user_uuid` (ví dụ Player của Caro).
- **Phiên**: một lần đăng nhập thành công trên một trình duyệt / thiết bị. Một User có thể có nhiều phiên cùng lúc.
- **Token**: chuỗi ngẫu nhiên đại diện cho phiên, nằm trong cookie `httpOnly` (tên theo môi trường) — JavaScript của trang không đọc được.

## Quy tắc nghiệp vụ

### Đăng ký

- `username`: 3–32 ký tự chữ, số, gạch dưới; bỏ khoảng trắng đầu cuối, **lưu chữ thường** — `Player1` và `player1` là một tài khoản. Trùng → `USER_USERNAME_TAKEN`.
- `display_name`: 1–64 ký tự (bỏ khoảng trắng đầu cuối), không cần duy nhất.
- Mật khẩu: 8–72 ký tự; FE yêu cầu nhập lại để xác nhận.
- Đăng ký xong FE **tự đăng nhập** bằng tài khoản vừa tạo rồi chuyển tới `returnTo`.

### Đăng nhập

- Đăng nhập bằng `username` (không phân biệt hoa thường) + mật khẩu.
- Sai tên hoặc sai mật khẩu trả cùng một lỗi `AUTH_INVALID_CREDENTIALS` (không tiết lộ tài khoản có tồn tại hay không; thời gian xử lý như nhau).
- Thành công: tạo phiên mới, đặt cookie phiên, trả thông tin User.
- Đã đăng nhập mà mở trang đăng nhập → chuyển thẳng tới `returnTo`.

### Thời hạn phiên

- Phiên hết hạn khi **không dùng quá 7 ngày** (`session_idle_ttl`) — mỗi lần được kiểm tra (verify) thì gia hạn lại.
- Dù dùng liên tục, phiên **không sống quá 30 ngày** kể từ lúc đăng nhập (`session_max_age`) — sau đó phải đăng nhập lại.
- User bị xóa → mọi phiên của User đó mất hiệu lực ở lần kiểm tra tiếp theo.

### Dùng chung phiên giữa các ứng dụng

- Mọi FE chạy chung một origin (`plexo[-dev].thanhldt.site`, mỗi ứng dụng một đường dẫn, ví dụ `/games/caro`) nên **đăng nhập một lần dùng cho mọi ứng dụng**; API (`api-plexo[-dev]…`) cùng site nên trình duyệt tự gửi cookie kèm.
- Ứng dụng khác **không tự đăng nhập**: chưa có phiên → chuyển sang trang đăng nhập của `plexo-main-ui` kèm `returnTo` = trang đang mở; đăng nhập xong quay lại đúng trang đó.
- `returnTo` chỉ nhận đường dẫn tương đối trên cùng origin (bắt đầu bằng `/`, không phải `//`); giá trị khác bị thay bằng `/` (chống chuyển hướng ra site lạ).
- Service khác xác định User bằng cách gửi token tới `plexo-admin-service` để verify mỗi request — không tự giải mã token.

### Đăng xuất

- Đăng xuất **chỉ hủy phiên hiện tại** (thiết bị khác vẫn đăng nhập); cookie bị xóa.
- Mọi ứng dụng dùng phiên đó mất đăng nhập ở request tiếp theo; WebSocket đang mở bị đóng trong tối đa ~60 giây (xem mục 4).
- Phiên đã hết hạn khi bấm đăng xuất vẫn coi như đăng xuất thành công. Sau đó chuyển tới trang đăng nhập (từ Caro: `returnTo=/games/caro`).

### Phiên hết hạn khi đang dùng

| Nơi phát hiện | Hành vi |
|---|---|
| Trang được render ở server | Chuyển sang trang đăng nhập (kèm `returnTo`) |
| Request API từ trình duyệt trả `401` | Chuyển sang `/login?returnTo=<trang hiện tại>` |
| WebSocket (Caro) | Server kiểm tra lại phiên **mỗi nước đi** và **mỗi 60 giây**; phiên không còn → gửi `error AUTH_UNAUTHENTICATED`, đóng kết nối mã `4401`; FE chuyển sang đăng nhập. `plexo-admin-service` tạm không phản hồi thì giữ kết nối (không coi là hết phiên) |

## Luồng

```mermaid
sequenceDiagram
  actor U as Người dùng
  participant P as plexo-main-ui
  participant C as Ứng dụng khác (vd. Caro UI)
  participant A as plexo-admin-service
  participant S as Service khác (vd. Caro service)
  Note over U,S: Mở ứng dụng khi chưa đăng nhập
  U->>C: GET /games/caro/history
  C-->>U: Chưa có cookie → /login?returnTo=/games/caro/history
  U->>P: Nhập username + mật khẩu
  P->>A: POST /admin/v1/auth/login
  A-->>P: 200 User + Set-Cookie (phiên mới)
  P-->>U: Chuyển tới returnTo
  Note over U,S: Dùng ứng dụng với phiên sẵn có
  U->>C: GET /games/caro/history (cookie tự gửi kèm)
  C->>S: GET /caro-game/v1/me (Bearer token)
  S->>A: GET /admin/v1/auth/verify
  A-->>S: 200 User (gia hạn phiên)
  S-->>C: 200 dữ liệu
  Note over U,S: Đăng xuất
  U->>C: Bấm đăng xuất
  C->>A: POST /admin/v1/auth/logout
  A-->>C: 204 + xóa cookie
  C-->>U: /login?returnTo=/games/caro
```

## Contract đề xuất

Đã triển khai; contract hiện hành ở [`plexo-admin-service` → SPEC-0001](../contracts/plexo-admin-service.md#spec-0001) [RS-6c]: `AUTH_INVALID_CREDENTIALS`, `AUTH_UNAUTHENTICATED`, `USER_USERNAME_TAKEN`, `VALIDATION_FAILED`.

## Ngoài phạm vi

- Phân quyền (role). Quản trị tạm dùng `X-Admin-Key` (mỗi service một khóa) — cách tách quyền theo middleware: [`architecture.md` mục 12](../architecture.md#12-xác-thực).
- Đổi mật khẩu, quên mật khẩu, đổi tên hiển thị, xóa tài khoản.
- Đăng xuất mọi thiết bị, xem danh sách phiên.
- Đăng nhập bằng bên thứ ba (Google…), giới hạn số lần đăng nhập sai.

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2026-11-20 | PH-01 | chốt toàn bộ nội dung trên. | 2026-11-20 |
| 2026-12-28 | D-060 | Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ | 2026-12-28 |
