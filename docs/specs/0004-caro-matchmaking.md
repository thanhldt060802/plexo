# Caro: vào trận

Cách người chơi bắt đầu một trận Caro: chơi với máy, ghép ngẫu nhiên với người khác qua hàng chờ, hoặc mời bạn bằng mã phòng. Diễn biến trận sau khi bắt đầu: [Caro: diễn biến trận đấu](0005-caro-gameplay.md).

| | |
|---|---|
| Repo | `plexo-caro-game-service` (ghép trận, WebSocket), `plexo-caro-game-ui` (sảnh, hộp thoại chờ) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) (hàng chờ, phòng) |
| Điều kiện | Đã đăng nhập ([Tài khoản và phiên](0001-account-and-session.md)) |

## 1. Thuật ngữ

- **Player**: người chơi Caro, tham chiếu một User. Tạo tự động lần đầu User vào game (`GET /me` hoặc khi mở WebSocket).
- **Sảnh** (`/games/caro`): nơi chọn cách chơi, xem trận đang dở và thống kê cá nhân.
- **Hàng chờ**: danh sách người đang chờ ghép ngẫu nhiên, theo thứ tự vào trước.
- **Phòng**: chỗ chờ riêng có **mã 6 ký tự** để mời một người cụ thể.

## 2. Kết nối realtime

- Mỗi tab mở một WebSocket `wss://api-plexo[-dev].thanhldt.site/caro-game/v1/ws`. Xác thực bằng phiên đăng nhập **trước khi** mở kết nối (lỗi → HTTP 401 / 403, không mở); `Origin` phải là FE được phép.
- Message client → server: `{"type", "id", "payload"}` (`id` tùy chọn, server trả lỗi kèm `reply_to = id`). Server → client: `{"type", "reply_to", "payload"}`.
- Ngay khi kết nối, server gửi `session.ready {"active_match_uuid"}`: khác `null` nghĩa là đang có trận dở — sảnh hiện nút **tiếp tục**.
- Một User mở nhiều tab: mọi sự kiện (ghép trận, nước đi…) gửi tới **tất cả** tab của User.

## 3. Quy tắc

### Mỗi người chỉ ở một nơi

- Đang có trận chưa kết thúc → không bắt đầu trận khác, không vào hàng chờ / tạo / vào phòng (`PLAYER_ALREADY_IN_MATCH`).
- Vào hàng chờ → tự hủy phòng của mình (nếu có). Tạo / vào phòng → tự rời hàng chờ. Bắt đầu chơi với máy → tự rời hàng chờ và hủy phòng.
- **Đóng tab cuối cùng** (không còn kết nối nào) → tự rời hàng chờ và hủy phòng.

### Chơi với máy

- `bot.start {"level": "normal"}` — hiện chỉ có mức `normal`; mức khác → `BOT_UNKNOWN_LEVEL`.
- Trận bắt đầu ngay; **người chơi luôn cầm X** (đi trước), máy cầm O.

### Ghép ngẫu nhiên (hàng chờ)

- `queue.join`: nếu đã có người chờ → ghép ngay với **người chờ lâu nhất**; chưa có → vào hàng chờ, nhận `queue.joined`. Gửi lại khi đang chờ không tạo bản ghi thứ hai.
- Người đang chờ mà đã vào trận khác (ví dụ ở tab khác) → bị bỏ khỏi hàng chờ (nhận `queue.left`), thử người kế tiếp.
- `queue.leave`: rời hàng chờ → `queue.left`. Không có thời hạn chờ.

### Mời bạn (phòng)

- `room.create` → `room.created {"code", "expires_at"}`. Đang có phòng thì trả lại phòng cũ (không tạo mã mới).
- Mã gồm 6 ký tự chữ hoa và số, **bỏ ký tự dễ nhầm** `0/O`, `1/I/L`.
- Phòng **hết hạn sau 5 phút** (`game.room_ttl`); hộp thoại chờ hiện mã và thời gian còn lại, hết giờ thì tự đóng. Hết hạn thì mã không còn dùng được.
- `room.join {"code"}`: mã **không phân biệt hoa thường**, bỏ khoảng trắng. Vào thành công → phòng bị xóa, trận bắt đầu cho cả hai.
- Vào chính phòng của mình → `ROOM_SELF_JOIN`; mã sai / hết hạn → `ROOM_NOT_FOUND`.
- `room.leave`: chủ phòng hủy phòng → `room.left {"code"}`.

### Bắt đầu trận online

- Ghép xong (hàng chờ hoặc phòng), **người cầm X (đi trước) được chọn ngẫu nhiên**; cả hai nhận `match.started` (toàn bộ trạng thái trận) và chuyển sang màn chơi `/games/caro/play/<match_uuid>`.

## 4. Luồng

```mermaid
sequenceDiagram
  actor A as Người chơi A
  participant S as plexo-caro-game-service
  actor B as Người chơi B
  A->>S: Mở WebSocket
  S-->>A: session.ready {active_match_uuid: null}
  Note over A,B: Mời bằng phòng
  A->>S: room.create
  S-->>A: room.created {code: "K7M2QX", expires_at}
  A-->>B: Gửi mã cho bạn (ngoài hệ thống)
  B->>S: room.join {code: "k7m2qx"}
  S-->>A: match.started {...}
  S-->>B: match.started {...}
  Note over A,B: Hoặc ghép ngẫu nhiên
  A->>S: queue.join
  S-->>A: queue.joined
  B->>S: queue.join
  S-->>A: match.started {...}
  S-->>B: match.started {...}
```

## 5. Message

| Client → Server | Payload | Kết quả |
|---|---|---|
| `bot.start` | `{"level": "normal"}` | `match.started` |
| `queue.join` / `queue.leave` | — | `queue.joined` hoặc `match.started` / `queue.left` |
| `room.create` | — | `room.created` |
| `room.join` | `{"code"}` | `match.started` (cho cả hai) |
| `room.leave` | — | `room.left` |

| Server → Client | Payload |
|---|---|
| `session.ready` | `{"active_match_uuid"}` |
| `queue.joined` / `queue.left` | `{}` |
| `room.created` / `room.left` | `{"code", "expires_at"}` / `{"code"}` |
| `match.started` | Trạng thái trận — xem [diễn biến trận đấu](0005-caro-gameplay.md#5-message) |
| `error` | `{"code", "message"}` |

## 6. Lỗi

| Mã | Khi nào |
|---|---|
| `PLAYER_ALREADY_IN_MATCH` | Đang có trận dở mà bắt đầu / chờ trận khác; hoặc chủ phòng đã vào trận khác khi có người vào phòng |
| `BOT_UNKNOWN_LEVEL` | Mức máy không tồn tại |
| `ROOM_NOT_FOUND` | Mã sai hoặc phòng đã hết hạn / bị hủy |
| `ROOM_SELF_JOIN` | Vào phòng của chính mình |
| `BAD_REQUEST` | Message / payload sai định dạng, `type` không tồn tại |
| `AUTH_UNAUTHENTICATED` | Phiên hết hạn (kết nối bị đóng mã `4401`) |

## 7. Ngoài phạm vi / chưa làm

- Ghép theo trình độ, nhiều mức máy, thời gian chờ tối đa trong hàng chờ.
- Mời bạn trong hệ thống (danh sách bạn bè, thông báo), người xem trận.
- Chạy nhiều instance service (ghép trận đang khóa trong bộ nhớ một instance) — xem [Giới hạn hiện tại](../architecture.md#7-giới-hạn-hiện-tại).

## 8. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
