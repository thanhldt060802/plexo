# Caro: cược Plexo Coin

Trận Caro online có thể có **mức cược** bằng Plexo Coin (PXC): lúc trận bắt đầu, ví giữ tiền cược của cả hai; trận kết thúc thì người thắng nhận toàn bộ, hòa thì mỗi người nhận lại tiền của mình. Cách giữ / chia tiền phía ví: [Plexo Coin và ví](0007-plexo-coin-wallet.md#tiền-cược); phòng chờ và vào trận: [Caro: vào trận và phòng chờ](0004-caro-matchmaking.md).

| | |
|---|---|
| Repo | `plexo-caro-game-service` (mức cược của phòng, kiểm tra số dư, giữ / chia tiền), `plexo-wallet-service` (đọc số dư, giữ / chia / hủy cược — API nội bộ), `plexo-caro-game-ui` (chọn mức cược, hiển thị) |
| Chi tiết kỹ thuật | [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-wallet-service`](../repositories/plexo-wallet-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |
| Giao diện | Prototype: [Sảnh](../prototypes/0004-caro-matchmaking/lobby.html) (chọn mức cược khi tìm trận) · [Phòng chờ](../prototypes/0004-caro-matchmaking/room.html) · [Màn chơi](../prototypes/0005-caro-gameplay/play.html) · [Lịch sử](../prototypes/0006-caro-history-and-stats/history.html) |
| Điều kiện | Đã đăng nhập ([Tài khoản và phiên](0001-account-and-session.md)) |

## 1. Thuật ngữ

- **Mức cược** (`stake`): số PXC **mỗi người** đặt vào một trận; số nguyên ≥ 0. `0` = không cược (không gọi ví).
- **Các mức cược khi tìm trận** (`stake_levels`): 0, 10, 20, …, 100 — từ cấu hình server, gửi cho FE trong `session.ready.rules`.
- **Khoảng cược** (`stake_min` – `stake_max`): các mức người chơi chấp nhận khi tìm trận; chọn một mức thì `stake_min = stake_max`.
- **Số dư**: số dư khả dụng trong ví ([0007](0007-plexo-coin-wallet.md#1-thuật-ngữ)).

## 2. Quy tắc

### Phạm vi

- Áp dụng cho trận online ở cả **phòng tự ghép** và **phòng tự tạo**. Chơi với máy không có cược.
- Mức cược là của **phòng**: mọi ván trong phòng dùng cùng mức (phòng tự tạo: tới khi chủ phòng đổi).
- Không thu phí: tổng tiền giữ được chia lại hết cho hai người.

### Phòng tự ghép (*Tìm trận*)

- `room.find {"stake_min", "stake_max"}`: hai giá trị phải thuộc `stake_levels`, `stake_min ≤ stake_max` (sai → `STAKE_INVALID`); `stake_max` lớn hơn số dư → `STAKE_EXCEEDS_BALANCE`, không tạo phòng (FE báo *Số dư không đủ*). Không gửi payload = `0 – 0`.
- Ghép với phòng đang tìm **chờ lâu nhất** mà khoảng cược **giao** với khoảng của mình. Mức cược của phòng = **mức lớn nhất cả hai chấp nhận** = `min(stake_max của hai người)`.
  - Ví dụ: 30–60 gặp 40 → 40; 30–60 gặp 20–50 → 50; 0–20 gặp 30–50 → không ghép được.
- Phòng đang tìm hiện khoảng cược đã chọn; ghép được thì hiện mức cược của phòng. Muốn đổi khoảng: rời phòng rồi tìm lại.
- FE: bấm *Tìm trận* mở bảng chọn mức (một mức hoặc một khoảng); chọn được mọi mức, **không** so với số dư lúc chọn — chỉ báo *Số dư không đủ* khi server từ chối lúc bấm tìm. Lần đầu mặc định `0`; các lần sau nhớ lựa chọn trước (trên trình duyệt).

### Phòng tự tạo (*Tạo phòng*)

- `room.create {"stake"}`: chủ phòng nhập mức cược bất kỳ, số nguyên `0 – 1.000.000.000` (sai → `STAKE_INVALID`); **không** so với số dư lúc tạo / đổi — số dư chỉ kiểm tra khi bấm sẵn sàng. Không gửi = `0`.
- `room.stake {"stake"}`: **chỉ chủ phòng** (`ROOM_NOT_HOST`), khi **chính mình chưa sẵn sàng** (`ROOM_HOST_READY`) — kể cả khi đối thủ đã sẵn sàng; cùng giới hạn như lúc tạo. Đổi được → đối thủ **về chưa sẵn sàng**, cả hai nhận `room.state`. Không đổi trong lúc đếm ngược / đang trong trận (chủ phòng đã sẵn sàng).
- Vào phòng bằng mã khi số dư nhỏ hơn mức cược: **vào được**, nhưng không bấm sẵn sàng được (xem dưới).

### Sẵn sàng

- `room.ready {"ready": true}` khi số dư < mức cược của phòng → `STAKE_EXCEEDS_BALANCE`, không đổi trạng thái. Kiểm tra lại **mỗi lần** bấm sẵn sàng (giữa các ván số dư có thể không còn đủ).
- FE không tự so số dư: nút *Sẵn sàng* luôn bấm được, server từ chối thì báo *Số dư không đủ*.

### Giữ tiền (trận bắt đầu)

- Hết đếm ngược 3 giây, nếu mức cược > 0: service giữ tiền của **cả hai** trong một thao tác (mã tham chiếu `caro:match:<match_uuid>`), **rồi** mới bắt đầu trận.
- Giữ không được → **trận không bắt đầu**, phòng về `ready_check`, cả hai ghế về chưa sẵn sàng (phòng tự ghép: hạn 60 giây tính lại từ lúc này):
  - Có người thiếu tiền → người thiếu nhận `error STAKE_EXCEEDS_BALANCE` (FE báo *Số dư không đủ* như khi bấm sẵn sàng). Đây là **chốt chặn phòng hờ**: số dư đã kiểm tra lúc sẵn sàng, và ở Phase 2 không có gì khác trừ tiền trong lúc chờ (mỗi người một phòng / một trận); sau này có đường trừ tiền khác (Marketplace, game khác có cược) thì mới có thể xảy ra.
  - Ví lỗi / không gọi được (ví dụ wallet-service đang restart / deploy) → cả hai nhận `error WALLET_UNAVAILABLE`.
- Số dư trên header của cả hai giảm đúng mức cược ngay khi trận bắt đầu.

### Chia tiền (trận kết thúc)

| Kết quả | Người thắng | Người thua |
|---|---|---|
| Thắng / thua (5 quân, hết giờ, đầu hàng, thoát trận) | nhận `2 × mức cược` | nhận 0 (mất tiền cược) |
| Hòa (bàn kín) | mỗi người nhận lại `mức cược` | |

- Chia ngay khi trận kết thúc (sau khi lưu trận). Gọi ví lỗi → trận vẫn kết thúc bình thường với người chơi; service **thử chia lại định kỳ** tới khi xong (ví trả kết quả cũ nếu đã chia). Ví tự hoàn tiền cho cả hai nếu ván giữ quá 24 giờ ([0007](0007-plexo-coin-wallet.md#tiền-cược)) — chỉ xảy ra khi Caro lỗi kéo dài.
- Giữ tiền xong mà tạo trận lỗi (lỗi hệ thống) → hủy ván cược, hoàn đủ tiền cho cả hai; phòng về `ready_check` như khi giữ không được.

### Chi tiết giao dịch trong ví

- Lúc giữ: *Mã trận* (`01a273c8…`), *Chế độ* (*Online · Tự ghép* / *Online · Phòng riêng*; `en`: *Online · Auto match* / *Online · Private room*), *Mức cược* (`50 PXC`).
- Lúc chia: gửi lại *Mã trận* kèm đường dẫn trang xem lại (`/games/caro/history/<match_uuid>`) → giá trị thành link. Trận bị hủy không có link.
- Chi tiết dùng chung cho cả hai người của ván (ví lưu theo ván), nên **không** có trường kết quả theo từng người; thắng / thua / hòa xem ở trang xem lại trận. Loại giao dịch đủ phân biệt: thắng → *Nhận tiền cược* `+2 × mức cược`; hòa → *Nhận tiền cược* `+mức cược`; thua → không có giao dịch nhận.

### Hiển thị trong Caro

- **Phòng chờ**: mức cược của phòng (*Cược 50 PXC*, *Không cược* khi 0); phòng đang tìm: khoảng cược (*Cược 30–60 PXC*); phòng tự tạo: chủ phòng có nút đổi mức cược (vô hiệu khi mình đã sẵn sàng); bấm sẵn sàng khi thiếu tiền → thông báo *Số dư không đủ*.
- **Lối tắt trạng thái phòng**: không đổi.
- **Màn chơi**: mức cược trong thẻ thông tin trận (cùng *Chế độ*: *Online · Tự ghép* / *Online · Phòng riêng*); hộp kết quả hiện số PXC được / mất theo góc nhìn: thắng `+50 PXC`, thua `−50 PXC`, hòa `±0 PXC` (mức cược 0 thì không hiện).
- **Lịch sử, xem lại, trận gần đây ở sảnh**: số PXC được / mất dưới nhãn kết quả, như trên (trận không cược: không hiện); xem lại trận ghi thêm loại phòng và mức cược.
- Số dư trên header Caro cập nhật khi trận bắt đầu và khi chia tiền xong.

## 3. Luồng

```mermaid
sequenceDiagram
  actor A as Người chơi A
  participant S as plexo-caro-game-service
  participant W as plexo-wallet-service
  actor B as Người chơi B
  A->>S: room.find {stake_min: 30, stake_max: 60}
  S->>W: Đọc số dư A
  S-->>A: room.state {status: searching, stake_min: 30, stake_max: 60}
  B->>S: room.find {stake_min: 20, stake_max: 50}
  S->>W: Đọc số dư B
  S-->>A: room.state {status: ready_check, stake: 50}
  S-->>B: room.state {status: ready_check, stake: 50}
  A->>S: room.ready {ready: true}
  B->>S: room.ready {ready: true}
  Note over S: Đọc số dư khi sẵn sàng; đếm ngược 3 giây
  S->>W: Giữ cược (caro:match:M, 50, [A, B])
  W-->>S: OK
  S-->>A: match.started {stake: 50}
  S-->>B: match.started {stake: 50}
  Note over A,B: ... A thắng
  S->>W: Chia (caro:match:M, {A: 100, B: 0})
  S-->>A: match.ended + room.state
  S-->>B: match.ended + room.state
```

## 4. Message

Bổ sung cho bảng message ở [0004](0004-caro-matchmaking.md#5-message) và [0005](0005-caro-gameplay.md#5-message):

| Client → Server | Payload | Kết quả |
|---|---|---|
| `room.find` | `{"stake_min", "stake_max"}` (tùy chọn, mặc định 0 – 0) | `room.state` |
| `room.create` | `{"stake"}` (tùy chọn, mặc định 0) | `room.state` |
| `room.stake` | `{"stake"}` — chỉ chủ phòng tự tạo | `room.state` cho cả hai |

| Server → Client | Trường thêm |
|---|---|
| `session.ready` | `rules.stake_levels` (mảng mức cược khi tìm trận) |
| `room.state` | `stake` (mức cược của phòng; `null` khi phòng tự ghép đang tìm), `stake_min`, `stake_max` (khoảng cược của mình, chỉ phòng tự ghép) |
| `match.started` / `match.state` | `stake` (0 khi không cược hoặc chơi với máy), `room_kind` (`matched` / `custom`; không có với trận máy) |
| `match.ended` | `stake` |

REST lịch sử / chi tiết trận ([0006](0006-caro-history-and-stats.md)) thêm `stake` và `room_kind` (`matched` / `custom`; `null` với trận máy).

## 5. Lỗi

| Mã | Khi nào |
|---|---|
| `STAKE_INVALID` | Mức cược / khoảng cược sai (ngoài `stake_levels` khi tìm trận, âm, quá giới hạn, `stake_min > stake_max`) |
| `STAKE_EXCEEDS_BALANCE` | `stake_max` lớn hơn số dư khi tìm trận; mức cược của phòng lớn hơn số dư khi sẵn sàng; thiếu tiền lúc giữ cược |
| `ROOM_HOST_READY` | Chủ phòng đổi mức cược khi đã sẵn sàng |
| `ROOM_NOT_HOST` | Đổi mức cược khi không phải chủ phòng (hoặc phòng tự ghép) |
| `WALLET_UNAVAILABLE` | Không đọc được số dư / không giữ được tiền vì ví lỗi |

## 6. Ngoài phạm vi / chưa làm

- Phí / hoa hồng, cược bên ngoài (người xem cược).
- Kết quả theo từng người trong chi tiết giao dịch ví.

## 7. Lịch sử

- Phase 2 (M5, 2026-12-19): ghép trận xét thêm chênh điểm xếp hạng — [Caro: điểm xếp hạng theo mùa](0010-caro-ranking.md#ghép-trận-theo-điểm-tìm-trận).
- Phase 2 (M4, 2026-12-18): chốt nghiệp vụ cược và prototype; triển khai `plexo-caro-game-service` (mức cược phòng, kiểm tra số dư, giữ / chia cược, job chia lại), `plexo-wallet-service` (API đọc số dư), `plexo-caro-game-ui`.
