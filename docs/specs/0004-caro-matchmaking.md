# Caro: vào trận và phòng chờ

Cách người chơi bắt đầu một trận Caro: chơi với máy, hoặc chơi online qua **phòng chờ** — phòng tự ghép (*Đấu*: vào phòng, chọn cược / vé rồi *Tìm trận*) hoặc phòng tự tạo có mã để mời bạn. Hai người ở trong phòng chờ, cùng sẵn sàng thì vào trận; trận xong cả hai quay lại phòng chờ để chơi tiếp. Diễn biến trận sau khi bắt đầu: [Caro: diễn biến trận đấu](0005-caro-gameplay.md).

| | |
|---|---|
| Repo | `plexo-caro-game-service` (phòng chờ, ghép trận, WebSocket), `plexo-caro-game-ui` (sảnh, phòng chờ, lối tắt trạng thái phòng) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) · [Phòng chờ](../prototypes/0004-caro-matchmaking/room.html) |
| Điều kiện | Đã đăng nhập ([Tài khoản và phiên](0001-account-and-session.md)) |

## 1. Thuật ngữ

- **Player**: người chơi Caro, tham chiếu một User. Tạo tự động lần đầu User vào game (`GET /me` hoặc khi mở WebSocket).
- **Sảnh** (`/games/caro`): nơi chọn cách chơi, xem trận dở, trận gần đây và thống kê cá nhân.
- **Phòng chờ** (`/games/caro/room`): chỗ hai người chờ nhau giữa các trận. Có 2 **ghế**; mỗi ghế có người chơi, trạng thái **sẵn sàng** và trạng thái **online**.
- **Phòng tự ghép** (`kind = matched`, phòng *Đấu*): tạo khi bấm *Đấu* ở sảnh — vào phòng một mình, chọn cược / vé, bấm *Tìm trận* thì hệ thống tìm đối thủ. Trận có tính điểm xếp hạng mùa ([0010](0010-caro-ranking.md)) và cược ([0009](0009-caro-betting.md)). Không có chủ phòng.
- **Phòng tự tạo** (`kind = custom`): tạo khi bấm *Tạo phòng*; có **mã 6 ký tự** để mời bạn. Người tạo là **chủ phòng**.

## 2. Kết nối realtime

- Mỗi tab mở một WebSocket `wss://api-plexo[-dev].thanhldt.site/caro-game/v1/ws`. Xác thực bằng phiên đăng nhập **trước khi** mở kết nối (lỗi → HTTP 401 / 403, không mở); `Origin` phải là FE được phép.
- Message client → server: `{"type", "id", "payload"}` (`id` tùy chọn, server trả lỗi kèm `reply_to = id`). Server → client: `{"type", "reply_to", "sent_at", "payload"}` — `sent_at`: giờ server lúc gửi (ISO, UTC, mili giây). Mọi mốc thời gian trong message là mốc tuyệt đối của server; FE đếm ngược / tính thời gian đã trôi qua theo **giờ server** (đo độ lệch đồng hồ máy bằng `sent_at`), không theo đồng hồ máy — máy chạy lệch vẫn thấy đúng đồng hồ lượt, đếm ngược, hạn sẵn sàng.
- Ngay khi kết nối, server gửi `session.ready {"active_match_uuid", "room", "rules"}`:
  - `active_match_uuid` khác `null`: đang có trận dở → FE chuyển thẳng tới màn chơi.
  - `room` khác `null` (trạng thái phòng, như `room.state`): đang ở phòng chờ → FE hiện lối tắt / phòng chờ.
  - `rules`: luật chơi và thời lượng server đang áp dụng (cấu hình `game`). FE hiển thị theo đó (luật chơi, đồng hồ lượt, hạn sẵn sàng, thời gian giữ ghế, thông báo), **không hard code** — đổi cấu hình server thì FE tự đúng.
- Một User mở nhiều tab: mọi sự kiện (phòng, trận…) gửi tới **tất cả** tab của User.

## 3. Quy tắc

### Mỗi người chỉ ở một nơi

- Một người ở **tối đa một phòng chờ** và **tối đa một trận** chưa kết thúc.
- Đang ở phòng chờ → không mở phòng *Đấu* / tạo phòng / vào phòng khác / chơi với máy (`PLAYER_IN_ROOM`); phải rời phòng trước. FE vô hiệu các nút này ở sảnh, hover / focus thì hiện tooltip nhắc rời phòng chờ.
- Đang có trận chưa kết thúc → không bắt đầu trận khác (`PLAYER_ALREADY_IN_MATCH`).

### Chơi với máy

- `bot.start {"level": "normal"}` — hiện chỉ có mức `normal`; mức khác → `BOT_UNKNOWN_LEVEL`.
- Trận bắt đầu ngay, không qua phòng chờ; **người chơi luôn cầm X** (đi trước), máy cầm O. Không cược, không điểm.

### Trạng thái phòng

| `status` | Ý nghĩa | Chuyển sang |
|---|---|---|
| `idle` | Phòng tự ghép **chưa tìm**: một người, đang chọn cược / vé. Không giới hạn thời gian | `searching` khi bấm *Tìm trận* |
| `searching` | Phòng tự ghép đang tìm đối thủ (ghế phải trống). Không giới hạn thời gian | `ready_check` khi ghép được; `idle` khi bấm *Hủy* |
| `waiting` | Phòng tự tạo đang chờ đối thủ vào bằng mã. Không giới hạn thời gian | `ready_check` khi có người vào |
| `ready_check` | Đủ 2 người, chờ cả hai sẵn sàng. Phòng tự ghép có hạn **60 giây** (`ready_deadline`), quá hạn → **tách đôi**: mỗi người về phòng *Đấu* riêng ở `idle` | `countdown` khi cả hai sẵn sàng |
| `countdown` | Cả hai đã sẵn sàng, đếm ngược **3 giây** (`countdown_ends_at`) | `playing` khi hết đếm ngược |
| `playing` | Đang có trận (`match_uuid`) | `ready_check` khi trận kết thúc |

- Mỗi thay đổi của phòng (vào / rời, sẵn sàng, online / offline, đổi trạng thái) → server gửi `room.state` (toàn bộ phòng) tới mọi người trong phòng.
- Phòng chỉ tồn tại khi đang dùng (Redis); không lưu lịch sử phòng.

### Phòng tự ghép (*Đấu*)

- Sảnh: nút **Đấu** — *Ghép ngẫu nhiên với người chơi khác · tính điểm xếp hạng mùa và cược* (lúc nghỉ giữa mùa / chưa có mùa: *… · chỉ tính cược*).
- `room.open {"stake_min", "stake_max", "ticket"}` (bấm *Đấu*) → tạo phòng `idle` của mình, ghế giữ khoảng cược và vé gửi lên (FE gửi lựa chọn lần trước — nhớ trên trình duyệt; lần đầu `0 – 0`, không vé). Chưa so số dư, chưa tìm đối thủ.
- Ở `idle`: đổi khoảng cược (`room.stake`, [0009](0009-caro-betting.md#phòng-tự-ghép-đấu)) và vé (`room.ticket`, [0011](0011-caro-tickets.md)) tùy ý.
- `room.find` (nút **Tìm trận**, chỉ khi phòng `idle`): kiểm tra số dư / vé như [0009](0009-caro-betting.md#phòng-tự-ghép-đấu), [0011](0011-caro-tickets.md#chọn-vé); nếu có phòng `searching` của người khác ghép được → vào phòng **chờ lâu nhất**, phòng chuyển `ready_check` (hạn 60 giây tính từ lúc đủ người); chưa có → phòng mình chuyển `searching` (`searching_since`).
- `room.cancel` (nút **Hủy**, chỉ khi phòng `searching`) → về `idle`, đổi lại được cược. Bấm *Hủy* đúng lúc vừa ghép được → `ROOM_INVALID_STATE`; FE không báo lỗi này (`room.state` mới đã tới).
- Từ lúc tìm trận **không đổi được cược** (`ROOM_STAKE_LOCKED`) — muốn đổi thì *Hủy* (hoặc sau khi phòng tách đôi); **vé vẫn đổi được tới khi mình sẵn sàng**.
- Nút chính của phòng theo trạng thái: `idle` → *Tìm trận*; `searching` → *Hủy*; `ready_check` → *Sẵn sàng* (bấm rồi thì *Bỏ sẵn sàng*, không đổi được vé).
- Màn phòng chờ: bên trái là mình; bên phải `idle` → *Bấm Tìm trận để ghép đối thủ*, `searching` → *Đang tìm đối thủ…* kèm thời gian đã tìm; ghép được thì hiện tên đối thủ và tự chuyển về phòng chờ nếu đang ở màn khác.
- Không có chủ phòng, không kick.
- **Tách đôi** — khi phòng đã có hai người mà một người rời (`room.leave`, mất kết nối quá 30 giây, thoát trận) hoặc `ready_check` quá 60 giây: người rời nhận `room.closed` như thường; người **ở lại** (quá hạn: cả hai) **về phòng *Đấu* của mình ở `idle`**, giữ khoảng cược và vé đã chọn, nhận `room.notice {"reason"}` (`opponent_left` / `ready_timeout`) rồi `room.state`. FE hiện thông báo trong phòng (*Đối thủ đã rời phòng.* / *Quá 60 giây mà hai bạn chưa cùng sẵn sàng.*) và người chơi bấm *Tìm trận* lại khi muốn — không tự tìm lại (tránh ghép mãi với người treo máy).
- Hạn 60 giây áp dụng lại **mỗi lần** phòng về `ready_check` (lần đầu ghép được và sau mỗi trận).

### Phòng tự tạo (*Tạo phòng*, mời bạn)

- `room.create` → tạo phòng `waiting` có mã; người tạo là chủ phòng. Mã gồm 6 ký tự chữ hoa và số, **bỏ ký tự dễ nhầm** `0/O`, `1/I/L`. Phòng và mã **không hết hạn**; còn dùng được tới khi phòng bị hủy.
- `room.join {"code"}`: mã **không phân biệt hoa thường**, bỏ khoảng trắng. Vào được → phòng chuyển `ready_check`, không có hạn 60 giây.
  - Mã sai / phòng đã hủy → `ROOM_NOT_FOUND`; phòng của chính mình → `ROOM_SELF_JOIN`; phòng đã đủ 2 người → `ROOM_FULL`; mình nằm trong danh sách đen của phòng → `ROOM_BANNED`.
- Màn phòng chờ: bên phải *Đang chờ đối thủ vào phòng…*; chủ phòng thấy mã (sao chép được).
- **Chủ phòng rời → phòng hủy**, đối thủ (nếu có) nhận `room.closed` lý do `host_left`. **Đối thủ rời → phòng vẫn còn**, về `waiting`.
- `room.kick`: chỉ chủ phòng (`ROOM_NOT_HOST`), khi có đối thủ và phòng chưa vào trận. Đối thủ bị đưa ra khỏi phòng (`room.closed` lý do `kicked`) và vào **danh sách đen** của phòng — không nhập mã vào lại được (`ROOM_BANNED`) cho tới khi phòng bị hủy.

### Sẵn sàng và vào trận

- `room.ready {"ready": true | false}`: bật / tắt sẵn sàng của mình khi phòng ở `ready_check` hoặc `countdown`.
- Cả hai sẵn sàng → `countdown` 3 giây. Trong lúc đếm ngược, một người bỏ sẵn sàng / rời phòng / bị kick → hủy đếm ngược (về `ready_check` hoặc theo quy tắc rời phòng).
- Hết đếm ngược → trận bắt đầu: **người cầm X (đi trước) được chọn ngẫu nhiên**; phòng chuyển `playing`; cả hai nhận `match.started` (toàn bộ trạng thái trận) và chuyển sang màn chơi `/games/caro/play/<match_uuid>`.
- Trận kết thúc → phòng về `ready_check`, **cả hai ghế về chưa sẵn sàng** (phòng tự ghép: hạn 60 giây tính từ lúc trận kết thúc; điểm xếp hạng trên ghế cập nhật theo kết quả trận — [0010](0010-caro-ranking.md#hiển-thị-trong-caro)). Hai người ở lại đánh tiếp với **mức cược đã chốt**; muốn đổi cược thì rời phòng (phòng tách đôi, người rời ra sảnh). Màn chơi hiện hộp kết quả, bấm *Về phòng chờ* để quay lại (xem [diễn biến trận đấu](0005-caro-gameplay.md#kết-thúc)).
- Thao tác phòng khi đang trong trận (`room.leave`, `room.kick`, `room.ready`) → `ROOM_IN_MATCH`; muốn rời thì dùng **Thoát trận** (`match.leave`).

### Rời phòng, mất kết nối

- `room.leave`: rời phòng (áp dụng quy tắc rời của từng loại phòng ở trên). Người rời nhận `room.closed` lý do `left` và về sảnh — kể cả khi đang ở phòng *Đấu* một mình.
- **Đóng hết tab / mất mạng / chuyển sang ứng dụng khác** khi đang ở phòng chờ (chưa vào trận): ghế chuyển `online = false`, người còn lại thấy *mất kết nối*. Quay lại trong **30 giây** (`game.room_disconnect_grace`) → giữ nguyên phòng; quá 30 giây → tự rời phòng như `room.leave` (lý do `disconnected`; phòng tự ghép hai người thì tách đôi).
- Mất kết nối **trong trận**: theo quy tắc của trận (đồng hồ lượt vẫn chạy). Trận kết thúc mà vẫn chưa quay lại → bắt đầu tính 30 giây từ lúc kết thúc.

### Trong lúc chờ (chưa vào trận)

- Dùng được các màn khác của Caro (sảnh, lịch sử…). Rail / top bar có **lối tắt trạng thái phòng**: phòng tự ghép chưa tìm → *Phòng chờ · chưa tìm*; đang tìm → *Đang tìm · m:ss*; phòng tự tạo đang chờ → *Đang chờ đối thủ*; đã đủ người → *Phòng chờ · 2/2*. Bấm vào → về phòng chờ.
- Ghép được đối thủ / đối thủ vào phòng → FE tự chuyển về phòng chờ.

### Từ lúc vào trận

- Không vào được sảnh / màn khác của Caro: mọi route của Caro tự chuyển về màn chơi; mục điều hướng ở rail / tab bar bị vô hiệu (hover / focus hiện tooltip *Đang trong trận, không thể thao tác!*), *Cài đặt* vẫn dùng được. Tắt trang rồi mở lại Plexo → Caro → tự chuyển về trận đang chơi (kể cả trận với máy).

## 4. Luồng

```mermaid
sequenceDiagram
  actor A as Người chơi A
  participant S as plexo-caro-game-service
  actor B as Người chơi B
  Note over A,B: Phòng tự ghép (Đấu)
  A->>S: room.open {stake_min: 0, stake_max: 0, ticket: null}
  S-->>A: room.state {kind: matched, status: idle}
  A->>S: room.find
  S-->>A: room.state {status: searching}
  B->>S: room.open
  S-->>B: room.state {status: idle}
  B->>S: room.find
  S-->>A: room.state {status: ready_check, ready_deadline}
  S-->>B: room.state {status: ready_check, ready_deadline}
  A->>S: room.ready {ready: true}
  B->>S: room.ready {ready: true}
  S-->>A: room.state {status: countdown, countdown_ends_at}
  S-->>B: room.state {status: countdown, countdown_ends_at}
  Note over S: 3 giây
  S-->>A: match.started {...} + room.state {status: playing}
  S-->>B: match.started {...} + room.state {status: playing}
  Note over A,B: ... trận kết thúc
  S-->>A: match.ended + room.state {status: ready_check}
  S-->>B: match.ended + room.state {status: ready_check}
  B->>S: room.leave
  S-->>B: room.closed {reason: left}
  S-->>A: room.notice {reason: opponent_left}
  S-->>A: room.state {status: idle} (phòng Đấu của A, giữ cược / vé)
```

```mermaid
sequenceDiagram
  actor A as Chủ phòng A
  participant S as plexo-caro-game-service
  actor B as Người chơi B
  A->>S: room.create
  S-->>A: room.state {kind: custom, code: "K7M2QX", status: waiting}
  A-->>B: Gửi mã cho bạn (ngoài hệ thống)
  B->>S: room.join {code: "k7m2qx"}
  S-->>A: room.state {status: ready_check}
  S-->>B: room.state {status: ready_check}
  A->>S: room.kick
  S-->>B: room.closed {reason: kicked}
  S-->>A: room.state {status: waiting}
  B->>S: room.join {code: "K7M2QX"}
  S-->>B: error ROOM_BANNED
```

## 5. Message

| Client → Server | Payload | Kết quả |
|---|---|---|
| `bot.start` | `{"level": "normal"}` | `match.started` |
| `room.open` | `{"stake_min", "stake_max", "ticket"}` (tùy chọn) | `room.state` (`idle`) |
| `room.find` | — (phòng *Đấu* của mình, `idle`) | `room.state` (`searching` hoặc `ready_check`) |
| `room.cancel` | — (phòng *Đấu* đang `searching`) | `room.state` (`idle`) |
| `room.create` | — | `room.state` (`waiting`) |
| `room.join` | `{"code"}` | `room.state` (`ready_check`) cho cả hai |
| `room.ready` | `{"ready"}` | `room.state` cho cả hai (+ `match.started` khi hết đếm ngược) |
| `room.kick` | — | `room.closed` cho người bị kick, `room.state` cho chủ phòng |
| `room.leave` | — | `room.closed` cho người rời; người còn lại: phòng tự ghép → `room.notice` + `room.state` (`idle`), phòng tự tạo → `room.closed` (chủ phòng rời) hoặc `room.state` |
| `room.sync` | — | `room.state` hoặc `room.closed {reason: none}` nếu không ở phòng nào |

| Server → Client | Payload |
|---|---|
| `session.ready` | `{"active_match_uuid", "room", "rules"}` (`room` như `room.state` hoặc `null`; `rules {board_size, win_length, turn_timeout_seconds, ready_timeout_seconds, room_disconnect_grace_seconds}`) |
| `room.state` | `room_uuid, kind (matched / custom), code (custom), host_user_uuid (custom), status, seats [{user_uuid, display_name, ready, online, offline_since}] (mình luôn ở ghế đầu; `offline_since` null khi online), searching_since, ready_deadline, countdown_ends_at, match_uuid, last_match {match_uuid, result, you}` |
| `room.closed` | `{"room_uuid", "reason"}` — `left`, `host_left`, `kicked`, `disconnected`, `none` |
| `room.notice` | `{"reason"}` — phòng tự ghép vừa tách đôi, mình về `idle`: `opponent_left`, `ready_timeout` (gửi ngay trước `room.state`) |
| `match.started` | Trạng thái trận — xem [diễn biến trận đấu](0005-caro-gameplay.md#5-message) |
| `error` | `{"code", "message"}` |

## 6. Lỗi

| Mã | Khi nào |
|---|---|
| `PLAYER_ALREADY_IN_MATCH` | Đang có trận dở mà bắt đầu trận khác |
| `PLAYER_IN_ROOM` | Đang ở phòng chờ mà mở phòng *Đấu* / tạo / vào phòng khác / chơi với máy |
| `BOT_UNKNOWN_LEVEL` | Mức máy không tồn tại |
| `ROOM_NOT_FOUND` | Mã sai hoặc phòng đã bị hủy; thao tác phòng khi không ở phòng nào |
| `ROOM_SELF_JOIN` | Vào phòng của chính mình |
| `ROOM_FULL` | Phòng đã đủ 2 người |
| `ROOM_BANNED` | Đã bị chủ phòng kick khỏi phòng này |
| `ROOM_NOT_HOST` | Kick khi không phải chủ phòng (hoặc phòng tự ghép) |
| `ROOM_NO_OPPONENT` | Kick / sẵn sàng khi chưa có đối thủ |
| `ROOM_IN_MATCH` | Rời / kick / đổi sẵn sàng khi phòng đang trong trận |
| `ROOM_INVALID_STATE` | `room.find` khi không ở phòng *Đấu* `idle`; `room.cancel` khi phòng không `searching` |
| `BAD_REQUEST` | Message / payload sai định dạng, `type` không tồn tại |
| `AUTH_UNAUTHENTICATED` | Phiên hết hạn (kết nối bị đóng mã `4401`) |

## 7. Ngoài phạm vi / chưa làm

- Mức cược của phòng, kiểm tra số dư khi tìm trận / tạo phòng / sẵn sàng: [Caro: cược Plexo Coin](0009-caro-betting.md) (M4, chưa triển khai). Ghép theo điểm (M5).
- Nhiều mức máy, mời bạn trong hệ thống (danh sách bạn bè, thông báo), người xem trận, chat trong phòng.
- Chạy nhiều instance service (phòng / ghép trận khóa trong bộ nhớ một instance) — xem [Giới hạn hiện tại](../architecture.md#7-giới-hạn-hiện-tại).

## 8. Lịch sử

- Phase 1: hàng chờ ghép ngẫu nhiên, phòng mã hết hạn sau 5 phút; ghép xong vào trận ngay, trận xong về sảnh.
- Phase 2 (M3, 2026-12-17): thay hàng chờ / phòng mã bằng **phòng chờ** (tự ghép / tự tạo) tồn tại qua nhiều trận: sẵn sàng + đếm ngược 3 giây, hạn 60 giây cho phòng tự ghép, kick + danh sách đen, giữ phòng 30 giây khi mất kết nối, lối tắt trạng thái phòng; `queue.*` / `room.created` / `room.left` thay bằng `room.find` / `room.state` / `room.closed`.
- Phase 2 (M3, 2026-12-18): `session.ready` thêm `rules` (luật chơi / thời lượng từ cấu hình server), ghế trong `room.state` thêm `offline_since` — FE không còn hard code thời lượng.
- Phase 2 (M4, 2026-12-18): phòng chờ có **mức cược** — `room.find` gửi khoảng cược, `room.create` / `room.stake` mức cược phòng tự tạo, `rules.stake_levels`, `room.state` thêm `stake`, `stake_min`, `stake_max` ([0009](0009-caro-betting.md)).
- Phase 2 (2026-12-21, sau test dev): message server → client thêm `sent_at`; FE tính thời gian theo giờ server (máy chạy nhanh 2 phút từng thấy đồng hồ lượt 0:00 ngay khi tới lượt, đếm ngược 3 giây chỉ hiện 1 giây).
- Phase 2 (2026-12-22, sau test dev): phòng *Đấu* — nút *Tìm trận* ở sảnh thành *Đấu*, vào phòng `idle` một mình chọn cược / vé, *Tìm trận* / *Hủy* trong phòng (`room.open`, `room.find` không payload, `room.cancel`); phòng hai người khi một người rời / quá hạn sẵn sàng thì **tách đôi** — người ở lại về `idle` (`room.notice`) thay vì giải tán (bỏ lý do `opponent_left` / `ready_timeout` của `room.closed`); điểm trên ghế cập nhật sau trận.
- Phase 3 (M1, 2026-12-23): thống nhất thuật ngữ theo [bảng thuật ngữ](../glossary.md) — *trận* thay cho *ván* (*ván* chỉ dùng trong *ván cược*).
