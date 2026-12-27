# plexo-caro-game-service — Contract

<!-- Nơi duy nhất định nghĩa chi tiết endpoint / event của service: request, response, trường, mã lỗi [RS-6a].
     Cột Dùng ở liệt kê các SPEC dùng endpoint / event; đọc trước khi sửa [RS-6b]. Không có trạng thái, chỉ nội dung đã chốt [DC-1a].
     Mục API chuyển từ docs/repositories/; mục SPEC-<NNNN> tách nguyên văn từ spec khi chuyển sang kit (D-060).
     Ở mục SPEC-<NNNN>, cột Dùng ở ghi spec gốc; spec mở rộng message / trường ghi ở mục của spec đó. -->

## API

Auth ([`architecture.md` mục 12](../architecture.md#12-xác-thực)): `Session` = cookie phiên hoặc Bearer (verify qua `plexo-admin-service`); `AdminKey` = header `X-Admin-Key` (`auth.admin_api_key`; để trống = tắt); `Session / AdminKey` = một trong hai (có `X-Admin-Key` sai → 403). Không ghi auth = `Session`.

| Endpoint | Mô tả | Dùng ở |
|---|---|---|
| `GET /caro-game/v1/me` | User đang đăng nhập + Player + thống kê thắng / thua / hòa + `ranking` (điểm / hạng / chuỗi mùa đang diễn ra, `null` khi nghỉ giữa mùa / chưa có mùa) + `next_season` (mùa sắp bắt đầu gần nhất, `null` nếu chưa có lịch). Lần đầu vào game tạo Player tham chiếu User | SPEC-0004, SPEC-0006, SPEC-0010 |
| `GET /caro-game/v1/matches?page&page_size&mode=pvp\|bot` | Lịch sử trận đã kết thúc của mình (mới nhất trước), kèm `rating` của mình ở trận xếp hạng | SPEC-0006 |
| `GET /caro-game/v1/matches/{uuid}` | Chi tiết trận kèm toàn bộ nước đi và `rating`; chỉ người tham gia xem được | SPEC-0006 |
| `GET /caro-game/v1/ranking/seasons` | **Session / AdminKey**: `{items}` mọi mùa kể cả sắp tới, mới nhất trước — mùa `{uuid, name, starts_at, ends_at, status}` (`upcoming` / `active` / `ended`, cùng format ở `/me` và bảng xếp hạng) | SPEC-0010 |
| `GET /caro-game/v1/ranking/seasons/{uuid}` | Top 100 của mùa + dòng của mình (`SEASON_NOT_FOUND` khi mùa không có / chưa bắt đầu) | SPEC-0010 |
| `POST /caro-game/v1/ranking/seasons` | **AdminKey**: tạo mùa `{name, starts_at, ends_at}` | SPEC-0010 |
| `PATCH /caro-game/v1/ranking/seasons/{uuid}` | **AdminKey**: sửa tên / lúc bắt đầu / lúc kết thúc theo trạng thái mùa (spec 0010 mục *Mùa*) | SPEC-0010 |
| `DELETE /caro-game/v1/ranking/seasons/{uuid}` | **AdminKey**: xóa mùa chưa bắt đầu | SPEC-0010 |
| `GET /caro-game/v1/tickets` | Kho vé điểm của mình `{minus_50, minus_100, plus_50, plus_100}` | SPEC-0011 |
| `GET /caro-game/v1/stats/overview` | **Session / AdminKey**: Số người chơi, số trận (theo chế độ, kết quả), trận đang chơi, số phòng tự ghép đang tìm đối thủ (`queue_size`) | SPEC-0006 |
| `GET /caro-game/v1/stats/matches/daily?from&to&tz` | **Session / AdminKey**: Số trận kết thúc theo ngày và chế độ (mặc định 7 ngày, tối đa 90; `tz` múi giờ IANA, mặc định UTC; ngày trống trả 0) | SPEC-0006 |
| `GET /caro-game/v1/ws` | WebSocket chơi game (giao thức bên dưới) | SPEC-0004, SPEC-0005, SPEC-0009, SPEC-0010, SPEC-0011 |

Quy tắc lịch sử / thống kê: [Caro: lịch sử và thống kê](../specs/SPEC-0006-caro-history-and-stats.md); xếp hạng: [Caro: điểm xếp hạng theo mùa](../specs/SPEC-0010-caro-ranking.md). Khi có phân quyền chỉ cần đổi guard của `StatsHandler`.

**API nội bộ** (server HTTP thứ hai, `internal_http`: cổng 8080 trong network `plexo-<env>`, không qua Traefik; local `http://localhost:8103`; header `X-Internal-Key` theo `internal.api_keys`):

| Endpoint | Bên gọi | Mô tả | Dùng ở |
|---|---|---|---|
| `POST /caro-game/internal/v1/gift-parts/ticket` | `plexo-gift-service` (`gift`) | Handler giftcode `caro.ticket` ([spec 0011](../specs/SPEC-0011-caro-tickets.md)): cộng vé theo `payload`, idempotent theo (`part_uuid`, `user_uuid`); trả `{result: {tickets}}` (kho sau khi trao) | SPEC-0011, SPEC-0008 |

### WebSocket `/caro-game/v1/ws`

Xác thực bằng token như REST **trước khi** upgrade (lỗi → HTTP 401 / 403); `Origin` phải nằm trong `http.cors_allowed_origins`. Giao thức (message, luồng, lỗi) là contract với FE, đặc tả ở spec: [Caro: vào trận](../specs/SPEC-0004-caro-matchmaking.md) (kết nối, `bot.*`, `room.*`), [Caro: diễn biến trận đấu](../specs/SPEC-0005-caro-gameplay.md) (`match.*` gồm `match.leave`, `opponent.*`) [Caro: cược Plexo Coin](../specs/SPEC-0009-caro-betting.md) (`room.stake`, trường `stake*`, lỗi `STAKE_*` / `WALLET_UNAVAILABLE`) [Caro: điểm xếp hạng theo mùa](../specs/SPEC-0010-caro-ranking.md) (`rules.ranking`, ghế `points`, `match.ended.rating`) và [Caro: vé điểm](../specs/SPEC-0011-caro-tickets.md) (`room.find.ticket`, `room.ticket`, `room.state.ticket`, `rating.ticket`, lỗi `TICKET_*` / `ROOM_SELF_READY`).

## SPEC-0004

Tách từ [SPEC-0004](../specs/SPEC-0004-caro-matchmaking.md) khi chuyển sang kit (D-060).

### Message

| Client → Server | Payload | Kết quả | Dùng ở |
|---|---|---|---|
| `bot.start` | `{"level": "normal"}` | `match.started` | SPEC-0004 |
| `room.open` | `{"stake_min", "stake_max", "ticket"}` (tùy chọn) | `room.state` (`idle`) | SPEC-0004 |
| `room.find` | — (phòng *Đấu* của mình, `idle`) | `room.state` (`searching` hoặc `ready_check`) | SPEC-0004 |
| `room.cancel` | — (phòng *Đấu* đang `searching`) | `room.state` (`idle`) | SPEC-0004 |
| `room.create` | — | `room.state` (`waiting`) | SPEC-0004 |
| `room.join` | `{"code"}` | `room.state` (`ready_check`) cho cả hai | SPEC-0004 |
| `room.ready` | `{"ready"}` | `room.state` cho cả hai (+ `match.started` khi hết đếm ngược) | SPEC-0004 |
| `room.kick` | — | `room.closed` cho người bị kick, `room.state` cho chủ phòng | SPEC-0004 |
| `room.leave` | — | `room.closed` cho người rời; người còn lại: phòng tự ghép → `room.notice` + `room.state` (`idle`), phòng tự tạo → `room.closed` (chủ phòng rời) hoặc `room.state` | SPEC-0004 |
| `room.sync` | — | `room.state` hoặc `room.closed {reason: none}` nếu không ở phòng nào | SPEC-0004 |

| Server → Client | Payload | Dùng ở |
|---|---|---|
| `session.ready` | `{"active_match_uuid", "room", "rules"}` (`room` như `room.state` hoặc `null`; `rules {board_size, win_length, turn_timeout_seconds, ready_timeout_seconds, room_disconnect_grace_seconds}`) | SPEC-0004 |
| `room.state` | `room_uuid, kind (matched / custom), code (custom), host_user_uuid (custom), status, seats [{user_uuid, display_name, ready, online, offline_since}] (mình luôn ở ghế đầu; `offline_since` null khi online), searching_since, ready_deadline, countdown_ends_at, match_uuid, last_match {match_uuid, result, you}` | SPEC-0004 |
| `room.closed` | `{"room_uuid", "reason"}` — `left`, `host_left`, `kicked`, `disconnected`, `none` | SPEC-0004 |
| `room.notice` | `{"reason"}` — phòng tự ghép vừa tách đôi, mình về `idle`: `opponent_left`, `ready_timeout` (gửi ngay trước `room.state`) | SPEC-0004 |
| `match.started` | Trạng thái trận — xem [diễn biến trận đấu](#spec-0005) | SPEC-0004 |
| `error` | `{"code", "message"}` | SPEC-0004 |

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `PLAYER_ALREADY_IN_MATCH` | Đang có trận dở mà bắt đầu trận khác | SPEC-0004 |
| `PLAYER_IN_ROOM` | Đang ở phòng chờ mà mở phòng *Đấu* / tạo / vào phòng khác / chơi với máy | SPEC-0004 |
| `BOT_UNKNOWN_LEVEL` | Mức máy không tồn tại | SPEC-0004 |
| `ROOM_NOT_FOUND` | Mã sai hoặc phòng đã bị hủy; thao tác phòng khi không ở phòng nào | SPEC-0004 |
| `ROOM_SELF_JOIN` | Vào phòng của chính mình | SPEC-0004 |
| `ROOM_FULL` | Phòng đã đủ 2 người | SPEC-0004 |
| `ROOM_BANNED` | Đã bị chủ phòng kick khỏi phòng này | SPEC-0004 |
| `ROOM_NOT_HOST` | Kick khi không phải chủ phòng (hoặc phòng tự ghép) | SPEC-0004 |
| `ROOM_NO_OPPONENT` | Kick / sẵn sàng khi chưa có đối thủ | SPEC-0004 |
| `ROOM_IN_MATCH` | Rời / kick / đổi sẵn sàng khi phòng đang trong trận | SPEC-0004 |
| `ROOM_INVALID_STATE` | `room.find` khi không ở phòng *Đấu* `idle`; `room.cancel` khi phòng không `searching` | SPEC-0004 |
| `BAD_REQUEST` | Message / payload sai định dạng, `type` không tồn tại | SPEC-0004 |
| `AUTH_UNAUTHENTICATED` | Phiên hết hạn (kết nối bị đóng mã `4401`) | SPEC-0004 |

## SPEC-0005

Tách từ [SPEC-0005](../specs/SPEC-0005-caro-gameplay.md) khi chuyển sang kit (D-060).

### Message

| Client → Server | Payload | Kết quả | Dùng ở |
|---|---|---|---|
| `match.move` | `{"match_uuid", "seq", "x", "y"}` | `match.moved` (+ `match.ended`) cho cả hai | SPEC-0005 |
| `match.resign` | `{"match_uuid"}` | `match.ended` (+ `room.state` nếu trận online) cho cả hai | SPEC-0005 |
| `match.leave` | `{"match_uuid"}` | `match.ended` cho cả hai; người thoát nhận `room.closed {reason: left}`, người còn lại `room.closed` hoặc `room.state` theo quy tắc rời phòng | SPEC-0005 |
| `match.sync` | `{"match_uuid"}` | `match.state` cho người gửi | SPEC-0005 |

| Server → Client | Payload | Dùng ở |
|---|---|---|
| `match.started` / `match.state` | `match_uuid, mode, board_size, win_length, you, players {x, o: {user_uuid, display_name} \| null nếu là máy}, bot_level, moves [{seq, x, y, symbol, played_at}], turn, turn_deadline, status (playing / ended), result, end_reason, winning_line, ranked, opponent_online` (`ranked`: trận tính điểm xếp hạng; `opponent_online`: `null` với trận máy) | SPEC-0005 |
| `match.moved` | `{"match_uuid", "seq", "x", "y", "symbol", "next_turn", "turn_deadline"}` — `next_turn` rỗng khi nước này kết thúc trận | SPEC-0005 |
| `match.ended` | `{"match_uuid", "result", "reason", "winning_line"}` | SPEC-0005 |
| `opponent.disconnected` / `opponent.reconnected` | `{"match_uuid"}` | SPEC-0005 |
| `match.ended` (thêm) | `ranked` — trận xếp hạng mà `rating = null` nghĩa là đang tính điểm (lưu trận chậm) | SPEC-0005 |
| `match.rated` | `{"match_uuid", "rating"}` — điểm của người nhận (cùng dạng `match.ended.rating`), chỉ gửi khi trận xếp hạng được lưu muộn (mục 3) | SPEC-0005 |
| `error` | `{"code", "message"}`, `reply_to` = `id` của message gây lỗi | SPEC-0005 |

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `MATCH_NOT_FOUND` | Trận không tồn tại / đã lưu xong / mình không tham gia | SPEC-0005 |
| `MATCH_ALREADY_ENDED` | Đi, đầu hàng hoặc thoát khi trận đã kết thúc | SPEC-0005 |
| `MATCH_NOT_IN_ROOM` | `match.leave` với trận không thuộc phòng chờ (chơi với máy) | SPEC-0005 |
| `MATCH_NOT_YOUR_TURN` | Chưa tới lượt | SPEC-0005 |
| `MATCH_STALE_STATE` | `seq` không khớp — cần `match.sync` | SPEC-0005 |
| `MATCH_CELL_OCCUPIED` | Ô đã có quân | SPEC-0005 |
| `MATCH_OUT_OF_BOUNDS` | Ô ngoài bàn | SPEC-0005 |
| `AUTH_UNAUTHENTICATED` | Phiên hết hạn (kết nối bị đóng mã `4401`) | SPEC-0005 |

## SPEC-0006

Tách từ [SPEC-0006](../specs/SPEC-0006-caro-history-and-stats.md) khi chuyển sang kit (D-060).

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `MATCH_NOT_FOUND` (404) | Trận không tồn tại, chưa kết thúc, hoặc mình không tham gia | SPEC-0006 |
| `STATS_INVALID_RANGE` (422) | `from` sau `to` hoặc khoảng vượt 90 ngày | SPEC-0006 |
| `STATS_INVALID_TIMEZONE` (422) | `tz` không phải múi giờ IANA hợp lệ | SPEC-0006 |
| `AUTH_UNAUTHENTICATED` (401) | Chưa đăng nhập / phiên hết hạn | SPEC-0006 |

## SPEC-0009

Tách từ [SPEC-0009](../specs/SPEC-0009-caro-betting.md) khi chuyển sang kit (D-060).

### Message

Bổ sung cho bảng message ở [0004](#spec-0004) và [0005](#spec-0005):

| Client → Server | Payload | Kết quả | Dùng ở |
|---|---|---|---|
| `room.open` | `{"stake_min", "stake_max"}` (tùy chọn, mặc định 0 – 0) | `room.state` | SPEC-0009 |
| `room.find` | — (dùng khoảng cược của ghế; kiểm tra số dư) | `room.state` | SPEC-0009 |
| `room.create` | `{"stake"}` (tùy chọn, mặc định 0) | `room.state` | SPEC-0009 |
| `room.stake` | Phòng tự tạo: `{"stake"}` — chỉ chủ phòng; phòng *Đấu*: `{"stake_min", "stake_max"}` — chỉ khi `idle` | `room.state` (phòng tự tạo: cho cả hai) | SPEC-0009 |

| Server → Client | Trường thêm | Dùng ở |
|---|---|---|
| `session.ready` | `rules.stake_levels` (mảng mức cược khi tìm trận) | SPEC-0009 |
| `room.state` | `stake` (mức cược của phòng; `null` khi phòng tự ghép chưa tìm / đang tìm), `stake_min`, `stake_max` (khoảng cược của mình, chỉ phòng tự ghép) | SPEC-0009 |
| `match.started` / `match.state` | `stake` (0 khi không cược hoặc chơi với máy), `room_kind` (`matched` / `custom`; không có với trận máy) | SPEC-0009 |
| `match.ended` | `stake` | SPEC-0009 |

REST lịch sử / chi tiết trận ([0006](../specs/SPEC-0006-caro-history-and-stats.md)) thêm `stake` và `room_kind` (`matched` / `custom`; `null` với trận máy).

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `STAKE_INVALID` | Mức cược / khoảng cược sai (ngoài `stake_levels` ở phòng *Đấu*, âm, quá giới hạn, `stake_min > stake_max`, thiếu một đầu); `room.stake` gửi `stake` cho phòng *Đấu* hoặc `stake_min` / `stake_max` cho phòng tự tạo | SPEC-0009 |
| `STAKE_EXCEEDS_BALANCE` | `stake_max` lớn hơn số dư khi bấm *Tìm trận*; mức cược của phòng lớn hơn số dư khi sẵn sàng; thiếu tiền lúc giữ cược | SPEC-0009 |
| `ROOM_HOST_READY` | Chủ phòng đổi mức cược khi đã sẵn sàng | SPEC-0009 |
| `ROOM_NOT_HOST` | Đổi mức cược phòng tự tạo khi không phải chủ phòng | SPEC-0009 |
| `ROOM_STAKE_LOCKED` | Đổi khoảng cược phòng *Đấu* khi phòng không ở `idle` (đang tìm / đã ghép / trong trận) | SPEC-0009 |
| `WALLET_UNAVAILABLE` | Không đọc được số dư / không giữ được tiền vì ví lỗi | SPEC-0009 |

## SPEC-0010

Tách từ [SPEC-0010](../specs/SPEC-0010-caro-ranking.md) khi chuyển sang kit (D-060).

### Message / API

| Server → Client | Trường thêm | Dùng ở |
|---|---|---|
| `session.ready` | `rules.ranking {window_start, window_step, window_step_seconds, window_open_seconds}` (ngưỡng 100, 50, 10, 60) | SPEC-0010 |
| `room.state` | ghế: `points` (điểm mùa hiện tại lúc bấm tìm, chỉ phòng tự ghép; không có khi bấm tìm lúc nghỉ giữa mùa); phòng đang tìm: `searching_since` để FE tính phạm vi | SPEC-0010 |
| `match.ended` | `rating` theo góc nhìn người nhận (`null` khi không phải trận xếp hạng): `{season: {uuid, name}, delta, points, win_streak, loss_streak, parts: {base, pair, streak, cap, adjust, floor}, ticket}` (`adjust`: phần do vé điểm, `ticket`: vé đã dùng hoặc `null`) — các phần theo thứ tự tính, cộng lại bằng `delta` (`cap`: phần cắt để không quá 40, `floor`: phần không trừ vì điểm không âm) | SPEC-0010 |

| REST (`/caro-game/v1`) | Nội dung | Dùng ở |
|---|---|---|
| `GET /me` | thêm `ranking {season, points, rank, win_streak, loss_streak}` (mùa đang diễn ra; `null` khi nghỉ giữa mùa / chưa có mùa; `rank` `null` khi chưa chơi trận xếp hạng) và `next_season` (mùa sắp bắt đầu gần nhất, `null` nếu chưa có lịch). Mùa = `{uuid, name, starts_at, ends_at, status}` (`status`: `upcoming` / `active` / `ended` lúc trả về; cùng format ở mọi API) | SPEC-0010 |
| `GET /ranking/seasons` | người dùng hoặc quản trị: `{items}` — mọi mùa kể cả sắp tới, mới nhất trước (cùng kết quả cho mọi người gọi; FE chỉ liệt kê mùa đã bắt đầu, mùa sắp tới lấy từ `next_season`) | SPEC-0010 |
| `GET /ranking/seasons/{uuid}` | top 100 (`rank`, người chơi, `points`, `wins`, `losses`, `draws`) + `me` (cùng trường, `null` nếu chưa có hạng) | SPEC-0010 |
| `GET /matches`, `/matches/{uuid}` | thêm `rating` của mình như trong `match.ended` (`null` nếu không phải trận xếp hạng) | SPEC-0010 |

| Quản trị (`/caro-game/v1/ranking/seasons`, header `X-Admin-Key`) | Nội dung | Dùng ở |
|---|---|---|
| `POST` | tạo `{name, starts_at, ends_at}` → 201, trả mùa | SPEC-0010 |
| `PATCH /{uuid}` | sửa `{name?, starts_at?, ends_at?}` theo bảng ở mục *Mùa* → mùa | SPEC-0010 |
| `DELETE /{uuid}` | xóa mùa chưa bắt đầu → 204 | SPEC-0010 |

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `SEASON_NOT_FOUND` (404) | `GET /ranking/seasons/{uuid}` với mùa không có / chưa bắt đầu; API quản trị với `uuid` không có | SPEC-0010 |
| `SEASON_OVERLAP` (409) | tạo / sửa làm mùa trùng thời gian mùa khác | SPEC-0010 |
| `SEASON_STARTED` (409) | xóa, hoặc đổi lúc bắt đầu của mùa đã bắt đầu | SPEC-0010 |
| `SEASON_ENDED` (409) | đổi lúc bắt đầu / kết thúc của mùa đã kết thúc | SPEC-0010 |
| `SEASON_START_IN_PAST` (422) | lúc bắt đầu không ở tương lai (tạo, hoặc đổi của mùa chưa bắt đầu) | SPEC-0010 |
| `SEASON_END_IN_PAST` (422) | lúc kết thúc mới của mùa đang diễn ra sớm hơn hiện tại quá 1 phút | SPEC-0010 |
| `SEASON_INVALID_RANGE` (422) | lúc kết thúc không sau lúc bắt đầu | SPEC-0010 |
| `SEASON_NAME_INVALID` (422) | tên toàn khoảng trắng | SPEC-0010 |
| `AUTH_INVALID_ADMIN_KEY` (403) | API quản trị thiếu / sai `X-Admin-Key` | SPEC-0010 |

## SPEC-0011

Tách từ [SPEC-0011](../specs/SPEC-0011-caro-tickets.md) khi chuyển sang kit (D-060).

### API và message

| Bên gọi | API | Dùng ở |
|---|---|---|
| `plexo-gift-service` | `POST /caro-game/internal/v1/gift-parts/ticket` (`X-Internal-Key`) — handler `caro.ticket` theo [hợp đồng chung](plexo-gift-service.md#hợp-đồng-handler-mức-luồng); kết quả `{tickets: {minus_50, minus_100, plus_50, plus_100}}` (kho sau khi trao) | SPEC-0011 |
| Người chơi | `GET /caro-game/v1/tickets` → kho của mình `{minus_50, minus_100, plus_50, plus_100}` (client đọc lại sau trận xếp hạng và khi gặp `TICKET_NOT_AVAILABLE`) | SPEC-0011 |

| Client → Server | Payload | Kết quả | Dùng ở |
|---|---|---|---|
| `room.open` | thêm `"ticket"` (`"<kind>"` \| `null`, tùy chọn) | `room.state` | SPEC-0011 |
| `room.ticket` | `{"ticket": "<kind>" \| null}` — phòng tự ghép (mọi trạng thái), mình chưa sẵn sàng | `room.state` cho mình | SPEC-0011 |

| Server → Client | Trường thêm | Dùng ở |
|---|---|---|
| `room.state` | `ticket` (vé mình đã chọn, `null` nếu không; chỉ phòng tự ghép, không có vé của đối thủ) | SPEC-0011 |
| `match.ended` | `rating.ticket` (vé đã dùng, `null` nếu không) | SPEC-0011 |

REST lịch sử / chi tiết trận ([0006](../specs/SPEC-0006-caro-history-and-stats.md)): `rating.ticket`.

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `TICKET_INVALID` | Loại vé không tồn tại | SPEC-0011 |
| `TICKET_NOT_AVAILABLE` | Kho không còn vé loại đã chọn (mở phòng *Đấu*, tìm trận, đổi vé, bấm sẵn sàng) | SPEC-0011 |
| `TICKET_NOT_ALLOWED` | Chọn vé ở phòng tự tạo | SPEC-0011 |
| `ROOM_SELF_READY` | Đổi vé khi mình đã sẵn sàng | SPEC-0011 |
