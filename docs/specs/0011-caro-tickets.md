# Caro: vé điểm

**Vé điểm** là item đầu tiên của Caro. Mỗi vé thay đổi số điểm xếp hạng được / mất của **một trận xếp hạng**: giảm số điểm bị trừ khi thua, hoặc cộng thêm điểm khi thắng. Người chơi nhận vé qua giftcode và chọn vé trong phòng *Đấu*. Điểm xếp hạng: [Caro: điểm xếp hạng theo mùa](0010-caro-ranking.md); giftcode: [Giftcode](0008-giftcode.md).

| | |
|---|---|
| Repo | `plexo-caro-game-service` (kho vé, chọn vé trong phòng chờ, áp vé khi tính điểm, handler giftcode `caro.ticket` — API nội bộ), `plexo-gift-service` (khai báo handler), `plexo-caro-game-ui` (xem / chọn vé, hiển thị) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-gift-service`](../repositories/plexo-gift-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) (thẻ *Vé điểm*) · [Phòng chờ](../prototypes/0004-caro-matchmaking/room.html) (thanh vé, chọn / đổi vé, hết vé) · [Màn chơi](../prototypes/0005-caro-gameplay/play.html) (phần vé ở hộp kết quả) |
| Điều kiện | Đã đăng nhập ([Tài khoản và phiên](0001-account-and-session.md)) |

## 1. Thuật ngữ

- **Loại vé** (`kind`):

| Mã | Tên | Tác dụng | Có tác dụng khi |
|---|---|---|---|
| `minus_50` | Giảm trừ 50% | Thua chỉ bị trừ **một nửa** số điểm | Thua |
| `minus_100` | Giảm trừ 100% | Thua **không** bị trừ điểm | Thua |
| `plus_50` | Cộng thêm 50% | Thắng được cộng thêm **50%** số điểm | Thắng |
| `plus_100` | Cộng thêm 100% | Thắng được cộng **gấp đôi** số điểm | Thắng |

- **Kho vé**: số vé từng loại của một người chơi (số nguyên ≥ 0). Vé **không hết hạn**, giữ qua các mùa.
- **Vé đã chọn**: vé người chơi gắn với ghế của mình ở phòng tự ghép, tối đa **1 vé**; áp dụng cho mỗi ván trong phòng tới khi đổi / bỏ.

Caro chưa có item nào khác nên kho vé là bảng riêng cho vé điểm; một hệ thống kho đồ (inventory) chung chỉ làm khi có game cần kho đồ thật sự.

## 2. Quy tắc

### Nhận vé

- Qua giftcode, handler **`caro.ticket`** (`plexo-caro-game-service`), dữ liệu quà `{"minus_50": n, "minus_100": n, "plus_50": n, "plus_100": n}`: mỗi khóa tùy chọn, `n` nguyên 1–100 (schema `payload_schema` của handler, gift-service kiểm tra khi admin tạo / sửa code), ít nhất một khóa; khóa lạ → lỗi dữ liệu. Caro kiểm tra lại khi nhận (0–100, tổng > 0, không khóa lạ → `422 VALIDATION_FAILED`, gift-service không gọi lại). Mỗi (phần quà, User) chỉ cộng vé một lần: gọi lại cùng phần quà trả kho hiện tại, không cộng thêm. Ví dụ phần quà *2 vé Giảm trừ 100%, 1 vé Cộng thêm 50%*: `{"minus_100": 2, "plus_50": 1}`.
- Trao cả phần quà trong một lần (mọi loại vé, tất cả hoặc không). Chống trao hai lần theo (mã phần quà, User) như [hợp đồng handler](0008-giftcode.md#4-hợp-đồng-handler-mức-luồng): gọi lại → trả kết quả cũ, không cộng thêm vé.
- User chưa từng vào Caro vẫn nhận được (tạo người chơi Caro như lần đầu mở game).
- Chưa có nguồn vé nào khác (thưởng cuối mùa / Marketplace: sau này).

### Chọn vé

- Chỉ ở **phòng tự ghép** (*Đấu*, luồng phòng: [0004](0004-caro-matchmaking.md#phòng-tự-ghép-đấu)). Phòng tự tạo và chơi với máy không có điểm xếp hạng nên không có vé.
- `room.open {…, "ticket": "<kind>"}` (bấm *Đấu*) — vé ban đầu, tùy chọn; không gửi / `null` = không dùng vé. Loại vé sai → `TICKET_INVALID`; kho không còn vé loại đó → `TICKET_NOT_AVAILABLE`, không tạo phòng.
- `room.find` (*Tìm trận*) kiểm tra lại kho với vé đang chọn: hết → `TICKET_NOT_AVAILABLE`, phòng vẫn `idle`.
- `room.ticket {"ticket": "<kind>" | null}`: đổi / bỏ vé trong phòng tự ghép ở mọi trạng thái (chưa tìm, đang tìm, đã ghép) **khi mình chưa sẵn sàng** (`ROOM_SELF_READY`) — khác với cược, vé không bị khóa khi tìm trận; phòng tự tạo → `TICKET_NOT_ALLOWED`. Chọn vé đã hết → `TICKET_NOT_AVAILABLE`. Đổi vé **không** làm đối thủ về chưa sẵn sàng.
- Vé đã chọn **chỉ mình thấy** (đối thủ không biết mình dùng vé gì).
- **Sau trận về phòng chờ vẫn giữ vé đã chọn.** Mỗi lần bấm sẵn sàng (`room.ready {"ready": true}`) đều kiểm tra kho: không còn vé loại đã chọn → `TICKET_NOT_AVAILABLE`, không đổi trạng thái; người chơi đổi vé khác hoặc bỏ vé rồi sẵn sàng lại.
- Lúc nghỉ giữa mùa vẫn chọn được vé, nhưng trận không tính điểm nên vé không có tác dụng và không bị trừ (FE ghi chú *Đang nghỉ giữa mùa: vé không có tác dụng và không bị trừ*).
- FE nhớ vé đã chọn lần trước (trên trình duyệt, như mức cược; cập nhật mỗi lần đổi) và gửi trong `room.open`; loại đã hết thì gửi *Không dùng vé*. Phòng tách đôi (người ở lại về `idle`) vẫn giữ vé đã chọn.

### Áp vé khi tính điểm

Vé đi vào bước **điều chỉnh** của [công thức điểm](0010-caro-ranking.md#điểm-của-một-trận) (sau mức tối đa 40, trước bước không âm). Gọi `P` là số điểm sau công thức và mức tối đa (luôn chẵn):

| Vé | Thua (bị trừ `P`) | Thắng (được cộng `P`) |
|---|---|---|
| `minus_50` | điều chỉnh `+P/2` → bị trừ `P/2` | 0 |
| `minus_100` | điều chỉnh `+P` → không bị trừ | 0 |
| `plus_50` | 0 | điều chỉnh `+P/2` → được `1,5 × P` |
| `plus_100` | 0 | điều chỉnh `+P` → được `2 × P` |

- Vé cộng thêm có thể đưa số điểm một trận **vượt 40** (tối đa 80).
- Sau điều chỉnh vẫn áp bước **không âm** như cũ.
- **Vé chỉ bị trừ khỏi kho khi có tác dụng**: tính điểm hai lần (có vé / không vé), số điểm được / mất cuối cùng khác nhau mới trừ 1 vé. Không bị trừ khi: hòa; thắng với vé giảm trừ; thua với vé cộng thêm; thua khi đang 0 điểm; thắng 0 điểm (hệ số hai người dẫn 5); trận không tính điểm (nghỉ giữa mùa).
- Vé của trận được **chốt lúc trận bắt đầu**: vé đã chọn (đã kiểm tra còn trong kho khi bấm sẵn sàng) được chép vào trận. Mỗi người chỉ ở một phòng / một trận và chỉ trận xếp hạng mới trừ vé, nên từ lúc sẵn sàng tới lúc trận kết thúc kho không thể bớt vé loại đó. Vé bị trừ trong cùng giao dịch ghi điểm; kho có ràng buộc số vé ≥ 0 làm chốt chặn cuối (không phải một trường hợp nghiệp vụ).
- Vé đã dùng được ghi vào điểm của trận (`match_ratings.ticket`) để hộp kết quả / xem lại hiện lại.

### Ví dụ

| Tình huống | Không vé | Có vé | Vé bị trừ |
|---|---|---|---|
| Thua, công thức −24, có 318 điểm, `minus_100` | −24 | 0 | Có |
| Thua −24, `minus_50` | −24 | −12 | Có |
| Thua −24, chỉ còn 10 điểm, `minus_50` | −10 | −10 (−12 rồi không âm → −10) | **Không** (kết quả như nhau) |
| Thua −24, còn 20 điểm, `minus_50` | −20 | −12 | Có |
| Thắng +22, `plus_50` | +22 | +33 | Có |
| Thắng +40 (đã chạm tối đa), `plus_100` | +40 | +80 | Có |
| Thắng 0 (dẫn 5), `plus_100` | 0 | 0 | Không |
| Thắng +22, `minus_100` | +22 | +22 | Không |
| Hòa, bất kỳ vé | 0 | 0 | Không |

### Hiển thị

- **Sảnh**: thẻ *Vé điểm* luôn hiện đủ 4 loại kèm số vé (*−50% ×2*, *−100% ×1*, …; loại 0 vé mờ, kể cả khi chưa có vé nào), ghi chú *Chọn vé trong phòng Đấu. Vé chỉ bị dùng khi có tác dụng.* Không có dòng hướng dẫn nhận vé.
- **Phòng chờ tự ghép**: thanh vé dưới thanh mức cược — *Vé Giảm trừ 100% · còn 1* + tác dụng + *Chỉ bạn thấy vé này* (chưa chọn: *Không dùng vé*), nút *Đổi vé* / *Chọn vé* (vô hiệu khi đã sẵn sàng) mở hộp thoại chọn vé — *Không dùng vé* + 4 loại kèm số còn (loại 0 vé bị vô hiệu), mô tả tác dụng của vé đang chọn; vé đã chọn hết số lượng: thanh viền đỏ *còn 0*, bấm sẵn sàng → *Bạn đã hết vé Giảm trừ 100%. Chọn vé khác hoặc không dùng vé để sẵn sàng.*
- **Hộp kết quả** (theo phía mình): thêm dòng *Vé Giảm trừ 100% +24* / *Vé Cộng thêm 50% +11* trong các phần điểm. **Xem lại trận**: số điểm sau trận kèm vé đã dùng.
- Số vé ở sảnh cập nhật sau trận (cùng lúc với thẻ mùa).

## 3. Luồng

```mermaid
sequenceDiagram
  actor U as Người chơi
  participant G as plexo-gift-service
  participant S as plexo-caro-game-service
  U->>G: Nhập giftcode (phần quà caro.ticket {"minus_100": 2})
  G->>S: Trao phần quà (lượt nhập, phần quà, User, payload) — API nội bộ
  S-->>G: OK (kho: minus_100 = 2)
  U->>S: room.open {stake_min: 0, stake_max: 0, ticket: "minus_100"}
  Note over S: Kiểm tra kho còn vé → tạo phòng idle, ghế giữ vé đã chọn; U bấm Tìm trận (room.find, kiểm tra lại), ghép được
  S-->>U: room.state {ticket: "minus_100", ...}
  U->>S: room.ready {ready: true}
  Note over S: Kiểm tra lại kho; ... trận diễn ra, U thua
  Note over S: Tính điểm có vé / không vé → khác nhau → trừ 1 vé (cùng transaction ghi điểm)
  S-->>U: match.ended {rating: {..., ticket: "minus_100", parts: {adjust: 24}}}
  S-->>U: room.state {ticket: "minus_100", ...} (giữ vé đã chọn; client đọc lại GET /tickets → minus_100: 1)
```

## 4. API và message

| Bên gọi | API |
|---|---|
| `plexo-gift-service` | `POST /caro-game/internal/v1/gift-parts/ticket` (`X-Internal-Key`) — handler `caro.ticket` theo [hợp đồng chung](0008-giftcode.md#4-hợp-đồng-handler-mức-luồng); kết quả `{tickets: {minus_50, minus_100, plus_50, plus_100}}` (kho sau khi trao) |
| Người chơi | `GET /caro-game/v1/tickets` → kho của mình `{minus_50, minus_100, plus_50, plus_100}` (client đọc lại sau trận xếp hạng và khi gặp `TICKET_NOT_AVAILABLE`) |

| Client → Server | Payload | Kết quả |
|---|---|---|
| `room.open` | thêm `"ticket"` (`"<kind>"` \| `null`, tùy chọn) | `room.state` |
| `room.ticket` | `{"ticket": "<kind>" \| null}` — phòng tự ghép (mọi trạng thái), mình chưa sẵn sàng | `room.state` cho mình |

| Server → Client | Trường thêm |
|---|---|
| `room.state` | `ticket` (vé mình đã chọn, `null` nếu không; chỉ phòng tự ghép, không có vé của đối thủ) |
| `match.ended` | `rating.ticket` (vé đã dùng, `null` nếu không) |

REST lịch sử / chi tiết trận ([0006](0006-caro-history-and-stats.md)): `rating.ticket`.

## 5. Lỗi

| Mã | Khi nào |
|---|---|
| `TICKET_INVALID` | Loại vé không tồn tại |
| `TICKET_NOT_AVAILABLE` | Kho không còn vé loại đã chọn (mở phòng *Đấu*, tìm trận, đổi vé, bấm sẵn sàng) |
| `TICKET_NOT_ALLOWED` | Chọn vé ở phòng tự tạo |
| `ROOM_SELF_READY` | Đổi vé khi mình đã sẵn sàng |

## 6. Ngoài phạm vi / chưa làm

- Nguồn vé khác giftcode (thưởng cuối mùa, Marketplace), tặng / bán vé cho người khác.
- Lịch sử nhận / dùng vé riêng (vé đã dùng xem ở hộp kết quả / xem lại trận; vé nhận xem ở lượt nhập giftcode).
- Kho đồ (inventory) chung cho nhiều loại item.

## 7. Lịch sử

- Phase 2 (M6, 2026-12-20): chốt luật vé — 4 loại (−50%, −100%, +50%, +100%), chọn trước khi tìm trận, 1 vé / trận, chỉ trừ khi có tác dụng, không hết hạn, giữ vé đã chọn sau trận và kiểm tra lại khi sẵn sàng.
- Phase 2 (M6, 2026-12-20): triển khai — kho vé đọc qua `GET /tickets` (không gắn vào `GET /me` / `room.state`); handler `caro.ticket` qua API nội bộ caro (cổng 8080, `/caro-game/internal`); gift-service giới hạn 1–100 mỗi loại trong schema; prototype đã chốt.
- Phase 2 (2026-12-22, sau test dev): chọn vé trong phòng *Đấu* (vé ban đầu gửi trong `room.open`, đổi bằng `room.ticket` ở mọi trạng thái tới khi sẵn sàng) thay cho hộp thoại *Tìm trận*; thẻ *Vé điểm* ở sảnh luôn hiện đủ 4 loại, bỏ dòng hướng dẫn nhận vé.
