# Caro: diễn biến trận đấu

Từ lúc trận bắt đầu tới khi kết thúc: hai bên trao đổi message gì, lượt đi diễn ra thế nào, khi nào thắng / thua / hòa, và chuyện gì xảy ra khi mất kết nối. Cách bắt đầu trận: [Caro: vào trận](0004-caro-matchmaking.md).

| | |
|---|---|
| Repo | `plexo-caro-game-service` (engine trận, luật, bot, hẹn giờ), `plexo-caro-game-ui` (màn chơi `/games/caro/play/<match_uuid>`) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Màn chơi](../prototypes/0005-caro-gameplay/play.html) |

## 1. Thuật ngữ

- **Chế độ**: `pvp` (hai người) hoặc `bot` (người với máy).
- **Quân**: `X` luôn đi trước, `O` đi sau. `you` = quân của người đang xem.
- **Nước đi**: đặt một quân vào ô `(x, y)` trống — `x` là cột, `y` là hàng, tính từ 0.
- **`seq`**: số thứ tự nước đi trong trận, bắt đầu từ 1.
- **Hạn lượt** (`turn_deadline`): thời điểm người đang tới lượt phải đi xong.

## 2. Luật

Cấu hình theo môi trường (`game` trong `config.json` của service); giá trị hiện tại:

| Luật | Giá trị |
|---|---|
| Bàn cờ | 15 × 15 (`board_size`) |
| Thắng | Có **≥ 5** quân cùng loại liên tiếp (`win_length`) theo hàng ngang, dọc hoặc chéo — dài hơn 5 vẫn thắng |
| Chặn hai đầu | **Tắt** (`block_both_ends`). Bật thì chuỗi bị quân đối thủ chặn cả hai đầu không tính thắng (mép bàn không tính là bị chặn) |
| Hòa | Bàn kín mà không ai thắng |
| Thời gian mỗi lượt | **30 giây** (`turn_timeout`) — hết giờ thì người đang tới lượt **thua** |

Các giá trị trên là cấu hình `game` của server; FE nhận qua `session.ready.rules` để hiển thị.

### Lượt đi

- Chỉ người tới lượt mới được đi; ô phải nằm trong bàn và còn trống.
- Client gửi `seq` = **số nước đã đi + 1**. Sai `seq` (gửi trùng, bấm hai lần, trạng thái trên máy đã cũ) → `MATCH_STALE_STATE`, client gửi `match.sync` để lấy lại trạng thái rồi đi lại.
- Mỗi nước đi server kiểm tra lại phiên đăng nhập (đã đăng xuất thì không đi được nữa, kết nối bị đóng mã `4401`).
- Nước hợp lệ → server báo `match.moved` cho **cả hai bên** (mọi tab), kèm lượt tiếp theo và hạn lượt mới. Nước tạo chuỗi thắng / làm kín bàn → trận kết thúc ngay.
- Đồng hồ chạy **phía server**; client chỉ hiển thị đếm ngược theo `turn_deadline`.

### Chơi với máy

- Người chơi cầm X. Máy đi **ngay sau** nước của người chơi, trong cùng lần xử lý: người chơi nhận **2** `match.moved` liên tiếp (nước của mình, rồi nước của máy).
- Lượt của máy không tính giờ; lượt người chơi vẫn 30 giây.
- Máy mức `normal` (heuristic): thắng ngay nếu được → chặn nước thắng ngay của đối thủ → chọn ô có điểm tấn công / phòng thủ cao nhất (ưu tiên tấn công khi bằng điểm). Cùng thế cờ luôn ra cùng nước đi.

### Kết thúc

| `end_reason` | Khi nào | `result` |
|---|---|---|
| `five_in_row` | Một bên tạo chuỗi thắng | Bên đó thắng (`x_win` / `o_win`), kèm `winning_line` (các ô của chuỗi) |
| `timeout` | Người tới lượt hết 30 giây | Bên còn lại thắng |
| `resign` | Một bên gửi `match.resign` (**đầu hàng**), bất kể lượt ai | Bên còn lại thắng |
| `left` | Một bên gửi `match.leave` (**thoát trận**), bất kể lượt ai | Bên còn lại thắng |
| `board_full` | Bàn kín, không ai thắng | `draw` |

- Kết thúc → cả hai nhận `match.ended`; màn chơi hiện hộp thoại kết quả: tiêu đề *Chiến thắng* / *Thất bại* / *Hòa*, kèm lý do **theo góc nhìn của mình** (FE tự dựng từ `end_reason` + `result` + quân của mình):

  | `end_reason` | Người thắng thấy | Người thua thấy |
  |---|---|---|
  | `five_in_row` | Có 5 quân liên tiếp. | Đối thủ đã đủ 5 quân liên tiếp. |
  | `resign` | Đối thủ đầu hàng. | Bạn đã đầu hàng. |
  | `timeout` (kể cả mất kết nối / bỏ đi không quay lại kịp) | Đối thủ đầu hàng. | Bạn đã hết thời gian lượt đi. |
  | `left` | Đối thủ đã thoát trận. | Bạn đã thoát trận. |
  | `board_full` | Hòa — Bàn cờ đã kín. | |

  - Trận online (trong [phòng chờ](0004-caro-matchmaking.md#sẵn-sàng-và-vào-trận)): server gửi tiếp `room.state` (phòng về chờ sẵn sàng); hộp kết quả có *Về phòng chờ* và *Xem lại trận*, kèm trạng thái sẵn sàng của đối thủ (phòng *Đấu*: hết hạn mà chưa cùng sẵn sàng thì mỗi người về phòng riêng). Đối thủ thoát trận mà mình còn ở phòng: phòng *Đấu* — *Đối thủ đã rời phòng. Bạn về phòng Đấu của mình, giữ nguyên cược và vé.*; phòng tự tạo (mình là chủ phòng) — *Đối thủ đã rời phòng. Phòng vẫn mở, gửi mã phòng để mời người khác.* Không còn ở phòng (chủ phòng tự tạo thoát trận): *Phòng chờ đã đóng vì chủ phòng thoát trận.*, nút *Về sảnh*.
  - Chơi với máy: *Chơi trận mới* / *Xem lại trận* / *Về sảnh*.

### Đầu hàng, thoát trận (online)

- **Đầu hàng** (`match.resign`): thua, cả hai về phòng chờ như mọi trận kết thúc.
- **Thoát trận** (`match.leave`): thua, rồi **rời phòng chờ** về sảnh — áp dụng quy tắc rời phòng ([phòng *Đấu* tách đôi — người ở lại về phòng riêng chưa tìm; chủ phòng tự tạo rời thì hủy phòng, khách rời thì phòng còn](0004-caro-matchmaking.md#rời-phòng-mất-kết-nối)). Hộp xác nhận: *Bạn sẽ thua trận này và rời phòng chờ về sảnh.*. Lý do kết thúc `left`; lịch sử của người thoát hiện *Thất bại (thoát trận)*.
- Cả hai có hộp xác nhận ở FE trước khi gửi. Chơi với máy chỉ có đầu hàng (không có phòng chờ).
- Trận đã kết thúc được lưu vào lịch sử ([Caro: lịch sử và thống kê](0006-caro-history-and-stats.md)); không đi / đầu hàng được nữa (`MATCH_ALREADY_ENDED`).

## 3. Mất kết nối, kết nối lại, restart

- **Đối thủ mất kết nối** (đóng hết tab / mất mạng) trong trận `pvp`: mất kết nối quá **5 giây** (`game.opponent_offline_grace`) thì bên kia mới nhận `opponent.disconnected` và thấy nhãn *Mất kết nối* **cạnh tên đối thủ** (không chèn thông báo phía trên bàn cờ để bàn cờ không bị đẩy xuống làm đánh hụt), ô trạng thái bên cạnh bàn cờ giải thích đồng hồ vẫn chạy — tải lại trang / mạng chập chờn ngắn không làm đối thủ thấy thông báo; **đồng hồ vẫn chạy** — không quay lại kịp thì thua do hết giờ. Quay lại sau khi đã báo → `opponent.reconnected`.
- `match.started` / `match.state` mang `opponent_online` (đối thủ có đang kết nối không, theo cùng quy tắc 5 giây): mình tải lại trang / kết nối lại khi đối thủ đang mất kết nối vẫn thấy thông báo ngay.
- **Mình mất kết nối**: FE tự kết nối lại (chờ 1s, 2s, 4s… tối đa 10s), nhận `session.ready` có `active_match_uuid` rồi gửi `match.sync` → `match.state` (toàn bộ trạng thái) và chơi tiếp. Trong lúc mất kết nối màn chơi hiện nhãn *Đang kết nối lại…* **cạnh tên mình** (bàn cờ khóa, không bị đẩy xuống).
- Mở trận dở từ sảnh (nút tiếp tục) hoặc tải lại trang: cũng đồng bộ bằng `match.sync`.
- Mở màn chơi của trận **đã kết thúc** (trận kết thúc trước khi trang kịp đồng bộ — ví dụ đối thủ đầu hàng ngay khi trận bắt đầu — hoặc mở lại đường dẫn cũ): `match.sync` trả `MATCH_NOT_FOUND` vì trận đã lưu xong → FE đọc chi tiết trận (`GET /matches/{uuid}`, [0006](0006-caro-history-and-stats.md)) và hiện bàn cờ cuối cùng hộp kết quả như lúc trận vừa kết thúc (kể cả số PXC / điểm). Chỉ khi không đọc được trận (không tồn tại / không tham gia) mới hiện *Trận đấu không còn diễn ra*.
- **Service restart**: trận đang chơi nằm trong Redis nên không mất; khi khởi động service đặt lại hẹn giờ lượt, người chơi kết nối lại và chơi tiếp. Hạn lượt đã qua trong lúc restart → xử thua ngay khi service chạy lại.
- Lưu trận kết thúc vào DB bị lỗi: người chơi vẫn thấy trận kết thúc bình thường; service giữ trạng thái và **thử lưu lại định kỳ** (mỗi phút, `game.persist_retry_interval`) và khi khởi động, không cần khởi động lại service. Lưu được thì trận vào lịch sử, tính điểm xếp hạng và chia cược như bình thường; điểm xếp hạng tính trong cùng giao dịch ghi trận nên lúc trận kết thúc chưa có (`match.ended.rating = null`): hộp kết quả trận xếp hạng hiện *Đang tính điểm…*; lưu được → service gửi `match.rated` cho cả hai, hộp kết quả điền điểm và điểm trên ghế phòng chờ cập nhật theo. Kết quả, lý do, số PXC vẫn hiện ngay; số dư ví chia sau khi trận lưu xong (job chia lại cược).
- Trận không có thay đổi nào trong 2 giờ (`state_ttl`) bị dọn khỏi Redis — thực tế không xảy ra vì lượt người chơi luôn có hạn 30 giây.

## 4. Luồng

```mermaid
sequenceDiagram
  actor A as A (X)
  participant S as plexo-caro-game-service
  actor B as B (O)
  S-->>A: match.started {you: X, turn: X, turn_deadline}
  S-->>B: match.started {you: O, turn: X, turn_deadline}
  A->>S: match.move {seq: 1, x: 7, y: 7}
  S-->>A: match.moved {seq: 1, symbol: X, next_turn: O, turn_deadline}
  S-->>B: match.moved {seq: 1, ...}
  B->>S: match.move {seq: 1, x: 8, y: 8}
  S-->>B: error MATCH_STALE_STATE
  B->>S: match.sync → nhận match.state, đi lại với seq: 2
  Note over A,B: ... tới khi A có 5 quân liên tiếp
  A->>S: match.move {seq: 9, ...}
  S-->>A: match.moved {seq: 9, next_turn: ""}
  S-->>A: match.ended {result: x_win, reason: five_in_row, winning_line}
  S-->>B: match.moved + match.ended
```

## 5. Message

| Client → Server | Payload | Kết quả |
|---|---|---|
| `match.move` | `{"match_uuid", "seq", "x", "y"}` | `match.moved` (+ `match.ended`) cho cả hai |
| `match.resign` | `{"match_uuid"}` | `match.ended` (+ `room.state` nếu trận online) cho cả hai |
| `match.leave` | `{"match_uuid"}` | `match.ended` cho cả hai; người thoát nhận `room.closed {reason: left}`, người còn lại `room.closed` hoặc `room.state` theo quy tắc rời phòng |
| `match.sync` | `{"match_uuid"}` | `match.state` cho người gửi |

| Server → Client | Payload |
|---|---|
| `match.started` / `match.state` | `match_uuid, mode, board_size, win_length, you, players {x, o: {user_uuid, display_name} \| null nếu là máy}, bot_level, moves [{seq, x, y, symbol, played_at}], turn, turn_deadline, status (playing / ended), result, end_reason, winning_line, ranked, opponent_online` (`ranked`: trận tính điểm xếp hạng; `opponent_online`: `null` với trận máy) |
| `match.moved` | `{"match_uuid", "seq", "x", "y", "symbol", "next_turn", "turn_deadline"}` — `next_turn` rỗng khi nước này kết thúc trận |
| `match.ended` | `{"match_uuid", "result", "reason", "winning_line"}` |
| `opponent.disconnected` / `opponent.reconnected` | `{"match_uuid"}` |
| `match.ended` (thêm) | `ranked` — trận xếp hạng mà `rating = null` nghĩa là đang tính điểm (lưu trận chậm) |
| `match.rated` | `{"match_uuid", "rating"}` — điểm của người nhận (cùng dạng `match.ended.rating`), chỉ gửi khi trận xếp hạng được lưu muộn (mục 3) |
| `error` | `{"code", "message"}`, `reply_to` = `id` của message gây lỗi |

## 6. Lỗi

| Mã | Khi nào |
|---|---|
| `MATCH_NOT_FOUND` | Trận không tồn tại / đã lưu xong / mình không tham gia |
| `MATCH_ALREADY_ENDED` | Đi, đầu hàng hoặc thoát khi trận đã kết thúc |
| `MATCH_NOT_IN_ROOM` | `match.leave` với trận không thuộc phòng chờ (chơi với máy) |
| `MATCH_NOT_YOUR_TURN` | Chưa tới lượt |
| `MATCH_STALE_STATE` | `seq` không khớp — cần `match.sync` |
| `MATCH_CELL_OCCUPIED` | Ô đã có quân |
| `MATCH_OUT_OF_BOUNDS` | Ô ngoài bàn |
| `AUTH_UNAUTHENTICATED` | Phiên hết hạn (kết nối bị đóng mã `4401`) |

## 7. Ngoài phạm vi / chưa làm

- Xin hòa, đi lại (undo), chat trong trận, tạm dừng đồng hồ khi mất kết nối.
- Tổng thời gian cả trận, luật mở đầu (ví dụ cấm đi gần tâm).
- Nhiều instance service — xem [Giới hạn hiện tại](../architecture.md#7-giới-hạn-hiện-tại).

## 8. Lịch sử

- Phase 1: chốt toàn bộ nội dung trên.
- Phase 2 (M3, 2026-12-17): trận online nằm trong phòng chờ — hết trận về phòng chờ (*Về phòng chờ*), thêm *Thoát trận* (`match.leave`: thua + rời phòng, `end_reason = left`). Tiêu đề kết quả *Chiến thắng / Thất bại / Hòa*, lý do theo góc nhìn người xem.
- Phase 2 (M3, 2026-12-18): các giá trị trong bảng luật chơi FE nhận qua `session.ready.rules` ([0004](0004-caro-matchmaking.md#2-kết-nối-realtime)), không hard code.
- Phase 2 (M4, 2026-12-18): `match.started` / `match.state` / `match.ended` thêm `stake` (`match.started` / `match.state` thêm cả `room_kind`); thẻ thông tin trận hiện chế độ theo loại phòng và mức cược, hộp kết quả hiện số PXC được / mất ([0009](0009-caro-betting.md)).
- Phase 2 (2026-12-22, sau test dev): thoát trận ở phòng *Đấu* — phòng tách đôi thay vì giải tán ([0004](0004-caro-matchmaking.md)); hộp kết quả của người ở lại có *Về phòng chờ* và ghi chú đối thủ đã rời (trước đây báo phòng đã giải tán và chỉ có *Về sảnh*, kể cả chủ phòng tự tạo vẫn còn phòng).
- Phase 3 (M1, 2026-12-23): thống nhất thuật ngữ theo [bảng thuật ngữ](../glossary.md) — *trận* thay cho *ván* (*ván* chỉ dùng trong *ván cược*). Nút hộp kết quả chơi với máy: *Chơi trận mới*.
- Phase 3 (M3, 2026-12-23): `match.started` / `match.state` thêm `opponent_online`; báo đối thủ mất kết nối sau 5 giây; nhãn mất kết nối / đang kết nối lại đặt cạnh tên người chơi thay cho thông báo trên bàn cờ; màn chơi của trận đã kết thúc hiện hộp kết quả từ chi tiết trận; thử lưu trận lỗi định kỳ, thêm `match.rated` khi lưu muộn.
