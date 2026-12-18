# plexo-caro-game-service

**BE (Go)** · module `plexo-caro-game-service` · route `api-plexo.thanhldt.site/caro-game` (local `http://localhost:8003/caro-game`) · OpenAPI `/caro-game/docs`

Quy ước chung: [`architecture.md` → B](../architecture.md#b-quy-ước). Tài liệu này chỉ nêu phần riêng của repo.

## Mục đích

Toàn bộ nghiệp vụ game Caro: người chơi (tham chiếu User của `plexo-admin-service`), engine trận đấu, bot, chơi online qua phòng chờ (tự ghép / tự tạo), realtime qua WebSocket, lịch sử trận và thống kê.

## Tính năng

- Chơi với bot (người chơi cầm X, đi trước).
- Chơi online qua **phòng chờ**: *Tìm trận* (phòng tự ghép) hoặc tạo phòng có mã 6 ký tự để mời bạn; cùng sẵn sàng thì vào trận, hết trận về phòng chờ chơi tiếp.
- Đồng hồ lượt phía server (hết giờ → thua), đầu hàng, kết nối lại không mất trận (kể cả khi restart service).
- Lịch sử trận đã kết thúc, xem lại từng nước; thống kê cá nhân và thống kê tổng quan / theo ngày.
- Cược Plexo Coin cho trận online; điểm xếp hạng theo mùa 90 ngày cho trận tự ghép, bảng xếp hạng, *Tìm trận* ghép theo điểm.

## API

Mọi API cần đăng nhập (cookie phiên hoặc Bearer, verify qua `plexo-admin-service`).

| Method | Path | Mô tả |
|---|---|---|
| GET | `/caro-game/v1/me` | User đang đăng nhập + Player + thống kê thắng / thua / hòa + `ranking` (điểm / hạng / chuỗi mùa hiện tại, `null` trước khi có mùa). Lần đầu vào game tạo Player tham chiếu User |
| GET | `/caro-game/v1/matches?page&page_size&mode=pvp\|bot` | Lịch sử trận đã kết thúc của mình (mới nhất trước), kèm `rating` của mình ở trận xếp hạng |
| GET | `/caro-game/v1/matches/{uuid}` | Chi tiết trận kèm toàn bộ nước đi và `rating`; chỉ người tham gia xem được |
| GET | `/caro-game/v1/ranking/seasons` | Các mùa đã bắt đầu, mới nhất trước |
| GET | `/caro-game/v1/ranking/seasons/{number}` | Top 100 của mùa + dòng của mình (`SEASON_NOT_FOUND` khi mùa chưa bắt đầu) |
| GET | `/caro-game/v1/stats/overview` | Số người chơi, số trận (theo chế độ, kết quả), trận đang chơi, số phòng tự ghép đang tìm đối thủ (`queue_size`) |
| GET | `/caro-game/v1/stats/matches/daily?from&to&tz` | Số trận kết thúc theo ngày và chế độ (mặc định 7 ngày, tối đa 90; `tz` múi giờ IANA, mặc định UTC; ngày trống trả 0) |
| GET | `/caro-game/v1/ws` | WebSocket chơi game (giao thức bên dưới) |

Quy tắc lịch sử / thống kê: [Caro: lịch sử và thống kê](../specs/0006-caro-history-and-stats.md); xếp hạng: [Caro: điểm xếp hạng theo mùa](../specs/0010-caro-ranking.md). Khi có phân quyền chỉ cần đổi middleware của `StatsHandler`.

### WebSocket `/caro-game/v1/ws`

Xác thực bằng token như REST **trước khi** upgrade (lỗi → HTTP 401 / 403); `Origin` phải nằm trong `http.cors_allowed_origins`. Giao thức (message, luồng, lỗi) là contract với FE, đặc tả ở spec: [Caro: vào trận](../specs/0004-caro-matchmaking.md) (kết nối, `bot.*`, `room.*`), [Caro: diễn biến trận đấu](../specs/0005-caro-gameplay.md) (`match.*` gồm `match.leave`, `opponent.*`) [Caro: cược Plexo Coin](../specs/0009-caro-betting.md) (`room.stake`, trường `stake*`, lỗi `STAKE_*` / `WALLET_UNAVAILABLE`) và [Caro: điểm xếp hạng theo mùa](../specs/0010-caro-ranking.md) (`rules.ranking`, ghế `points`, `match.ended.rating`).

## Luồng vận hành

Quy tắc nghiệp vụ (ghép trận, luật, lượt đi, kết thúc, kết nối lại): [`docs/specs/`](../specs/README.md). Phần kỹ thuật:

- **Đồng thời**: thay đổi phòng chờ tuần tự bằng một mutex; mỗi trận một khóa theo `match_uuid` (nước đi, đầu hàng, hết giờ không chen nhau). Hẹn giờ lượt trong bộ nhớ (`scheduler.go`).
- **Kết thúc**: ghi trận + nước đi vào Postgres trong một transaction rồi xóa khỏi Redis. Lưu lỗi → đánh dấu chờ ghi, giữ trạng thái và thử lại khi service khởi động.
- **Khởi động**: `Recover` đọc tập trận đang chơi trong Redis, đặt lại hẹn giờ lượt, thử lưu lại trận chờ ghi; sau đó phòng chờ: coi mọi ghế là mất kết nối (giữ ghế `room_disconnect_grace` tính từ lúc khởi động), đặt lại hạn sẵn sàng / đếm ngược, phòng đang `playing` mà trận đã kết thúc thì về `ready_check`.
- **Phòng chờ** (`RoomService`): mọi thay đổi phòng chạy tuần tự dưới một khóa (một instance). Sự kiện trận đi qua `MatchNotifiers` — tầng realtime gửi `match.ended` trước, phòng chờ nhận sau để về `ready_check` (thoát trận `left` thì người thoát rời phòng). Thứ tự khóa: khóa trận → khóa phòng; khi giữ khóa phòng không gọi hàm có khóa trận.
- **Cược** (`bet.go`, [spec 0009](../specs/0009-caro-betting.md)): gọi API nội bộ `plexo-wallet-service` qua `clients/wallet` (port `Wallet` trong service). Đọc số dư khi `room.find` / `room.ready` (ngoài khóa phòng nếu được); hết đếm ngược thì giữ cược (`caro:match:<match_uuid>`) **trong** khóa phòng trước khi tạo trận (ví chậm thì phòng khác chờ tối đa `services.wallet.timeout`); tạo trận lỗi sau khi giữ → hủy cược. Kết thúc trận: lưu trận với `bet_status = held` rồi chia ngay; lỗi → job `BetSettler` (`game.bet_settle_interval`, mặc định 1m) chia lại các trận `held` đã kết thúc quá 30 giây; ví báo ván đã đóng / không còn → `cancelled`.
- **Xếp hạng** ([spec 0010](../specs/0010-caro-ranking.md)): luật tính điểm thuần trong `internal/ranking` (`Win`, `Seasons`, `Window`). Trận tự ghép chốt `season` lúc bắt đầu (lưu trong trạng thái Redis). Kết thúc trận: `CreateWithMoves` gọi callback tính điểm **trong cùng transaction** lưu trận — khóa `season_players` của hai người (tạo nếu thiếu, `SELECT … FOR UPDATE` theo thứ tự uuid) và dòng `season_pairs`, tính bằng `ranking.Win`, ghi điểm / chuỗi / hệ số và `match_ratings`; lưu xong mới gửi `match.ended` kèm `rating` theo từng người. Bước *điều chỉnh* (vé điểm M6) là hàm `Adjuster`, M5 chưa đổi gì.
- **Ghép theo điểm**: `room.find` đọc điểm mùa hiện tại (ngoài khóa phòng), ghép với phòng đang tìm chờ lâu nhất có khoảng cược giao nhau và chênh điểm trong ngưỡng (`ranking.window_*`, theo thời gian chờ của người chờ lâu hơn). Job `RoomMatcher` (`ranking.match_sweep_interval`, mặc định 2s) duyệt các phòng đang tìm và gộp cặp ghép được: người ở phòng mới hơn chuyển sang phòng cũ (nhận `room.state` với `room_uuid` khác, không có `room.closed`).
- **WebSocket**: verify lại phiên mỗi nước đi và mỗi 60s (lỗi tạm thời của plexo-admin-service thì giữ kết nối), ping mỗi 20s; một User nhiều kết nối, sự kiện gửi tới mọi kết nối; kết nối đầu tiên / cuối cùng của User là online / offline.

## Dữ liệu

Postgres `plexo_caro_game` (user `user_plexo_caro_game`):

| Bảng | Cột chính |
|---|---|
| `players` | `uuid`, `user_uuid` (unique, tham chiếu User của plexo-admin-service), `created_at` |
| `matches` | `uuid`, `mode` (`pvp` / `bot`), `board_size`, `win_length`, `player_x_uuid`, `player_o_uuid`, `bot_level`, `result` (`x_win` / `o_win` / `draw`), `end_reason` (`five_in_row` / `timeout` / `resign` / `left` / `board_full`), `winning_line`, `move_count`, `stake` (PXC mỗi người, 0 = không cược), `room_kind` (`matched` / `custom`, null với trận máy / trận trước M4), `bet_status` (`none` / `held` / `settled` / `cancelled`; index một phần cho `held`), `started_at`, `ended_at` |
| `match_moves` | `match_uuid`, `seq`, `x`, `y`, `symbol`, `played_at` |
| `app_settings` | Cấu hình "cứng" (`key` PK, `value` jsonb, `created_at` — quy ước: [architecture.md mục 11](../architecture.md#11-dữ-liệu)). `ranking.seasons` = `{"start": "<RFC3339>", "length_days": 90}`: migration `20261219000002` ghi mốc 00:00 giờ Việt Nam ngày chạy migration; service đọc lúc khởi động (không có key → tắt xếp hạng, log cảnh báo). **Không sửa** sau khi đã có mùa — số mùa của dữ liệu tính từ mốc này |
| `matches.season` | Mùa xếp hạng của trận (chốt lúc bắt đầu); null = không xếp hạng |
| `season_players` | PK (`season`, `player_uuid`): `points`, `win_streak`, `loss_streak`, `wins`, `losses`, `draws`, `points_changed_at` (xếp bằng điểm: ai đạt trước đứng trên), `updated_at`; index xếp hạng (`season`, `points` DESC, `points_changed_at`, `player_uuid`) |
| `season_pairs` | PK (`season`, `player_a_uuid`, `player_b_uuid`, a < b): `leader_uuid` (null = chưa ai dẫn), `lead` (0–5) — "đã gặp" = có dòng |
| `match_ratings` | PK (`match_uuid`, `player_uuid`): `season`, `delta`, `points_after`, các phần `base` / `pair` / `streak` / `cap` / `adjust` / `floor`, `win_streak_after`, `loss_streak_after` |

Redis (ACL user dùng chung `user_plexo`, prefix `caro:`) — chỉ dữ liệu đang diễn ra:

| Key | Nội dung |
|---|---|
| `caro:match:<uuid>`, `caro:matches:active` | Trạng thái trận đang chơi (hết hạn sau `game.state_ttl`), tập trận đang chơi |
| `caro:user_match:<user_uuid>` | Trận đang chơi của User |
| `caro:room:<room_uuid>`, `caro:rooms` | Phòng chờ (JSON: loại, trạng thái, ghế, danh sách đen, hạn) và tập mọi phòng; không hết hạn, xóa khi phòng giải tán |
| `caro:room_code:<code>`, `caro:user_room:<user_uuid>` | Mã phòng tự tạo → phòng; User → phòng đang ở |
| `caro:rooms_searching` | Phòng tự ghép đang tìm đối thủ (sorted set theo lúc bắt đầu tìm) |

## Cấu hình chính (`config.json`)

| Khóa | Ý nghĩa |
|---|---|
| `database.*`, `redis.*` | Kết nối Postgres / Redis bằng user riêng của service (cùng dạng với plexo-admin-service) |
| `auth.cookie_name` | Khớp cookie phiên của môi trường |
| `services.admin.base_url`, `timeout` | Gọi `plexo-admin-service` qua network nội bộ (`http://plexo-admin-service:8000/admin/v1` trên server) |
| `services.wallet.base_url`, `api_key`, `timeout` | API nội bộ `plexo-wallet-service` (`http://plexo-wallet-service:8080/wallet/internal/v1` trên server, local `http://localhost:8104/wallet/internal/v1`); khóa: placeholder `shared.service.internal.caro.wallet.api_key` (khớp `internal.api_keys.caro` của wallet) |
| `game.*` | `board_size`, `win_length`, `block_both_ends`, `turn_timeout` (30s), `state_ttl` (2h), `ready_timeout` (60s, hạn sẵn sàng của phòng tự ghép), `ready_countdown` (3s), `room_disconnect_grace` (30s, giữ ghế khi mất kết nối), `stake_levels` (mức cược khi tìm trận, mặc định 0–100 bước 10), `bet_settle_interval` (1m, chu kỳ chia lại tiền cược) |
| `ranking.*` | Ghép theo điểm: `window_start` (100), `window_step` (50), `window_step_interval` (10s), `window_open_after` (60s, bỏ điều kiện điểm), `match_sweep_interval` (2s, chu kỳ job ghép). Mốc / độ dài mùa **không** ở đây mà ở bảng `app_settings` (key `ranking.seasons`) |

## Cấu trúc riêng

```
internal/caro/         Domain thuần, không IO: board.go, rule.go (luật thắng), bot/ (bot heuristic) + test
internal/ranking/      Luật xếp hạng thuần: tính điểm một trận, mùa, ngưỡng ghép theo điểm + test
internal/model/        app_setting.go, player.go, match.go (Postgres), match_state.go (Redis), room.go (phòng chờ), ranking.go, stats.go
internal/dto/          player.go, match.go, ranking.go, stats.go (REST), realtime.go (message WebSocket)
internal/service/      player, match (engine trận đấu), room (phòng chờ, hẹn giờ sẵn sàng / đếm ngược / giữ ghế, mức cược, ghép theo điểm, job RoomMatcher), bet (giữ / chia cược, job BetSettler), rating (tính điểm khi lưu trận), ranking (mùa, bảng xếp hạng), history, stats, scheduler.go (hẹn giờ lượt), errors.go
internal/repository/   iapp_setting, iplayer, imatch, imatch_state, iroom, iranking, istats · db/ (app_setting, player, match, ranking, stats) · redis/ (match_state, room)
internal/api/v1/       player.go (/me), match.go, ranking.go, stats.go, realtime.go + realtime_hub.go (WebSocket)
```

- Chạy **một instance** (khóa trận, hẹn giờ, kết nối WebSocket trong bộ nhớ) — xem [Giới hạn hiện tại](../architecture.md#7-giới-hạn-hiện-tại).
