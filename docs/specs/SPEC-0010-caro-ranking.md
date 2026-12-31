# SPEC-0010 — Caro: điểm xếp hạng theo mùa

| | |
|---|---|
| **Vấn đề** | Trận ở **phòng tự ghép** cộng / trừ **điểm xếp hạng** của mùa hiện tại. Điểm phụ thuộc chuỗi thắng / thua với các đối thủ khác nhau và lịch sử đối đầu giữa hai người; mùa giải do admin tạo, mỗi mùa có một bảng xếp hạng. *Tìm trận* ghép người gần điểm nhau trước. Điểm xếp hạng độc lập với Plexo Coin: tiền cược ([0009](SPEC-0009-caro-betting.md)) vẫn tính như cũ. |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2026-12-19 · PH-02 (trước kit) |
| **Duyệt** | 2027-01-01 · REQ-0003 — chủ dự án duyệt quản trị xem bảng xếp hạng một mùa và điểm hai bên trong chi tiết trận |
| **Cập nhật** | 2027-01-01 · REQ-0003 — Chốt Q1–Q5: bảng quản trị như người dùng (top 100), chỉ API; xem đủ bảng / tra hạng User để Backlog |
| **Triển khai ở** | PH-02 |
| **Repo** | `plexo-caro-game-service` (mùa giải + API quản trị mùa, tính điểm khi trận kết thúc, ghép theo điểm, bảng xếp hạng), `plexo-caro-game-ui` (điểm ở sảnh / phòng chờ / hộp kết quả / lịch sử, trang *Xếp hạng*) |
| **Liên quan** | Giao diện: Prototype: [Bảng xếp hạng](../prototypes/SPEC-0010-caro-ranking/leaderboard.html) · điểm trên [Sảnh](../prototypes/SPEC-0004-caro-matchmaking/lobby.html), [Phòng chờ](../prototypes/SPEC-0004-caro-matchmaking/room.html), [Màn chơi](../prototypes/SPEC-0005-caro-gameplay/play.html), [Lịch sử](../prototypes/SPEC-0006-caro-history-and-stats/history.html) · Chi tiết kỹ thuật: [`plexo-caro-game-service`](../repositories/plexo-caro-game-service.md), [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) · Contract: [`plexo-caro-game-service`](../contracts/plexo-caro-game-service.md) |

## Bối cảnh

Điều kiện: Đã đăng nhập ([Tài khoản và phiên](SPEC-0001-account-and-session.md)); API quản trị mùa, danh sách mùa và bảng xếp hạng một mùa: quản trị (`X-Admin-Key`) gọi được ([REQ-0003](../requirements/REQ-0003-caro-admin-view.md) cho bảng xếp hạng)

## Thuật ngữ

- **Điểm** (`points`): điểm xếp hạng Caro của một người trong một mùa; số nguyên ≥ 0, đầu mùa là 0.
- **Mùa** (`season`): mùa giải do admin tạo — **tên**, **lúc bắt đầu**, **lúc kết thúc** (không gồm thời điểm kết thúc); định danh bằng `uuid`.
- **Nghỉ giữa mùa**: khoảng thời gian không thuộc mùa nào (giữa hai mùa, trước mùa đầu tiên, hoặc chưa có lịch mùa sau).
- **Trận xếp hạng**: trận online ở phòng tự ghép, bắt đầu trong một mùa (không phải lúc nghỉ).
- **Đã gặp**: hai người đã có ít nhất một trận xếp hạng với nhau trong mùa (kể cả hòa).
- **Dẫn** (`lead`): X dẫn Y *n* nghĩa là X đã thắng Y *n* trận xếp hạng liên tiếp gần nhất giữa hai người trong mùa (1 ≤ n ≤ 5). Giữa hai người có tối đa một bên dẫn.
- **Chuỗi thắng** `W` / **chuỗi thua** `L`: của từng người trong mùa; tại một thời điểm ít nhất một trong hai bằng 0.

## Quy tắc nghiệp vụ

### Phạm vi

- Chỉ **trận xếp hạng** cộng / trừ điểm. Phòng tự tạo chỉ có cược; chơi với máy không có cả hai.
- Mỗi game một hệ điểm riêng; spec này chỉ cho Caro.

### Mùa

- Mùa do **admin quản lý** qua API (quản trị xác thực bằng header `X-Admin-Key`, chưa có giao diện): tạo, xem, sửa, xóa. Mỗi mùa có tên, lúc bắt đầu, lúc kết thúc.
- **Không chồng nhau**: hai mùa không được trùng khoảng thời gian (database cũng chặn); nối liền nhau (mùa sau bắt đầu đúng lúc mùa trước kết thúc) hoặc có **khoảng nghỉ** ở giữa đều được.
- **Tạo**: tên không trống, lúc bắt đầu ở **tương lai**, lúc kết thúc sau lúc bắt đầu.
- **Sửa** (chỉ đổi các trường được gửi):

  | Trạng thái mùa | Được sửa |
  |---|---|
  | Chưa bắt đầu | Tên, lúc bắt đầu (vẫn ở tương lai), lúc kết thúc |
  | Đang diễn ra | Tên, lúc kết thúc **≥ hiện tại** — kết thúc sớm hoặc kéo dài (không chồng mùa sau). Gửi lúc kết thúc trễ hơn hiện tại tối đa 1 phút = kết thúc ngay (lấy đúng lúc server nhận) |
  | Đã kết thúc | Chỉ tên — kết quả cuối mùa giữ cố định |

- **Xóa**: chỉ mùa **chưa bắt đầu**; mùa đã bắt đầu (đang diễn ra / đã kết thúc) không xóa được.
- Trận tính vào **mùa đang diễn ra lúc trận bắt đầu** (lúc bắt đầu ≤ t < lúc kết thúc), kể cả khi trận kết thúc sau khi mùa đã đóng.
- **Nghỉ giữa mùa / chưa có mùa**: trận *Tìm trận* chỉ tính cược — không cộng / trừ điểm, không ghép theo điểm, phòng chờ không hiện điểm. Mùa bắt đầu thì tính điểm bình thường.
- Mùa mới: điểm, chuỗi, "đã gặp" và hệ số hai người đều bắt đầu lại từ 0 (dữ liệu mùa cũ giữ nguyên để xem lại).
- Tên mùa hiển thị ở mọi nơi là tên **hiện tại** (admin đổi tên thì lịch sử cũng hiện tên mới).

### Chuỗi thắng / thua

Với trận **A thắng B**:

| | Người thắng A | Người thua B |
|---|---|---|
| Luôn luôn | `L_A` về 0 | `W_B` về 0 |
| Chuỗi tăng 1 khi | `W_A + 1` nếu B **chưa gặp** A trong mùa **hoặc B đang dẫn A** | `L_B + 1` nếu A **chưa gặp** B trong mùa **hoặc B đang dẫn A** |
| Còn lại (A đang dẫn B; hai người mới chỉ hòa nhau) | `W_A` giữ nguyên | `L_B` giữ nguyên |

- Áp dụng cho mọi trận thắng / thua, kể cả trận 0 điểm.
- **Hòa**: không đổi chuỗi của ai (W, L của cả hai giữ nguyên, không đứt chuỗi).

### Hệ số hai người

| Trước trận | A thắng B | Sau trận |
|---|---|---|
| Chưa gặp / mới chỉ hòa | phần hai người = 0 | A dẫn 1 |
| A dẫn n (1–5) | phần hai người = **−0,2n** (n = 5 → không cộng / trừ) | A dẫn min(n + 1, 5) |
| B dẫn n (1–5) | phần hai người = **+0,2n** | **A dẫn 1** (đổi chiều) |

- Hòa: không đổi hệ số (B đang dẫn 2, hòa → vẫn dẫn 2).

### Điểm của một trận

Mỗi bên tính riêng:

```
điểm = 20 × (1 + phần hai người + phần chuỗi của mình)
phần chuỗi = 0,1 × (k − 3)   nếu chuỗi của mình VỪA TĂNG lên k ≥ 4 trong trận này, ngược lại 0
```

- Người thắng **được cộng** điểm của mình, người thua **bị trừ** điểm của mình. Phần hai người giống nhau cho cả hai; phần chuỗi tính theo chuỗi của từng người (W của người thắng, L của người thua), nên số cộng và số trừ có thể khác nhau.
- Chuỗi bị reset hoặc giữ nguyên → phần chuỗi = 0 (chuỗi cũ không làm tăng / giảm điểm trận này).
- **Tối đa 40** điểm mỗi bên một trận. Kết quả luôn là số nguyên chẵn (bội của 2).
- **Điều chỉnh** (chỗ cho vé điểm M6): sau công thức, điểm của mỗi người đi qua bước điều chỉnh (giảm trừ / cộng thêm) theo vé điểm — luật ở [Caro: vé điểm](SPEC-0011-caro-tickets.md); không có vé thì bước này không đổi gì.
- **Không âm**: người thua chỉ bị trừ tới 0; người thắng vẫn được cộng đủ.
- Hòa: 0 điểm cho cả hai.

### Ví dụ

| Tình huống (A thắng B) | A | B | Sau trận |
|---|---|---|---|
| Lần đầu gặp; A: W 3, B: L 4 | +22 (W → 4) | −24 (L → 5) | A dẫn 1 |
| A: L 3, đang dẫn B 3 | +8 (L → 0, W giữ 0) | −8 (W → 0, L giữ) | A dẫn 4 |
| A dẫn 5 | 0 | 0 | A vẫn dẫn 5; L_A, W_B về 0 |
| B dẫn 3; A: W 4; B: W 6, L 0 | 20 × (1 + 0,6 + 0,2) = **+36** (W → 5) | 20 × (1 + 0,6) = **−32** (W → 0, L → 1) | A dẫn 1 |
| Như trên nhưng B có 10 điểm | +36 | −10 (về 0) | A dẫn 1 |
| A: W 5, thua đối thủ mới C | −20 (W → 0, L → 1) | C: +20 | C dẫn 1 |
| A: W 3 hòa, rồi thắng đối thủ mới | hòa: 0, W giữ 3 → trận sau +22 (W → 4) | | |

### Ghép trận theo điểm (*Đấu* → *Tìm trận*)

- Hai phòng tự ghép đang tìm ghép được khi **khoảng cược giao nhau** ([0009](SPEC-0009-caro-betting.md#phòng-tự-ghép-đấu)) **và** chênh điểm mùa hiện tại không quá **ngưỡng**:
  - ngưỡng = `100 + 50 × ⌊t / 10 giây⌋`, với *t* là thời gian chờ của người **đã chờ lâu hơn** trong hai người;
  - *t* ≥ 60 giây → bỏ điều kiện điểm (chỉ còn mức cược).
- Trong các phòng thỏa điều kiện, ghép với phòng **chờ lâu nhất** (như trước).
- Server thử ghép khi có người bấm tìm **và định kỳ** (vài giây một lần) để hai người đang cùng tìm ghép được khi ngưỡng nới ra.
- Nghỉ giữa mùa / chưa có mùa: không ai có điểm → chỉ xét mức cược. Người bấm tìm lúc nghỉ (không có điểm) gặp người bấm tìm khi mùa đã bắt đầu: không xét điểm.
- Ngưỡng (100, 50, 10 giây, 60 giây) từ cấu hình server, gửi cho FE trong `rules` (FE hiện phạm vi đang tìm).

### Bảng xếp hạng

- Mỗi mùa một bảng: người đã chơi **ít nhất 1 trận xếp hạng** trong mùa, xếp theo điểm giảm dần; bằng điểm → ai **đạt điểm đó trước** (lần đổi điểm gần nhất sớm hơn) đứng trên.
- Trả về **top 100** và **hạng của mình** (kèm điểm, chuỗi, số trận thắng / thua / hòa trong mùa); chưa chơi trận xếp hạng nào trong mùa → không có hạng.
- Danh sách mùa để chọn lấy **từ các mùa admin đã tạo**, chỉ gồm mùa **đã bắt đầu** (đang diễn ra và đã kết thúc), mới nhất trước; mùa sắp tới chưa có bảng (chỉ hiện ở dòng đếm ngược). Mùa đã qua giữ nguyên kết quả cuối (trận bắt đầu cuối mùa và kết thúc sau đó vẫn được tính vào mùa cũ).
- Không có thưởng cuối mùa (ngoài phạm vi Phase 2; dự kiến phát quà theo mùa qua gift-service — chưa có spec).

### Quản trị xem bảng xếp hạng và điểm trong trận

- Quản trị gọi `GET /ranking/seasons/{uuid}` bằng `X-Admin-Key` (không cần phiên): cùng bảng như người dùng — top 100, cùng quy tắc xếp hạng; mùa không có hoặc chưa bắt đầu → `SEASON_NOT_FOUND`. Quản trị không có hạng nên `me` luôn `null`. Có header `X-Admin-Key` nhưng sai → `AUTH_INVALID_ADMIN_KEY`.
- Tên người chơi trên bảng lấy tại thời điểm xem như với người dùng.
- Chi tiết trận xếp hạng khi quản trị xem ([0006](SPEC-0006-caro-history-and-stats.md#quản-trị-xem-chi-tiết-trận)): thấy điểm của **cả hai bên** (`ratings {x, o}`, mỗi bên cùng nội dung `rating` mà người đó thấy: mùa, số điểm được / mất, điểm sau trận, chuỗi, các phần, vé). Người chơi vẫn chỉ thấy điểm của mình.
- Chưa có giao diện quản trị: gọi API trực tiếp (trang tài liệu API có ô nhập khóa); không có prototype.

### Hiển thị trong Caro

- **Rail / tab bar**: mục mới *Xếp hạng* → trang `/games/caro/ranking` (cùng quy tắc vô hiệu khi đang trong trận như các mục khác).
- **Sảnh**: thẻ mùa **luôn hiện** — *Xếp hạng · {tên mùa}*, điểm, hạng (*#12* / *Chưa xếp hạng*), chuỗi hiện tại (*Chuỗi thắng 4* / *Chuỗi thua 2*), còn bao lâu hết mùa. Chưa có mùa nào: *{tên mùa} bắt đầu sau …* (đã có lịch) hoặc *Chưa có thông tin mùa giải mới* (chưa có lịch). Nghỉ giữa mùa: *Xếp hạng · nghỉ giữa mùa* — *{tên mùa} bắt đầu sau …* hoặc *Chưa có thông tin mùa giải mới*, bấm để xem mùa trước.
- **Thời gian còn lại / bắt đầu sau** (thẻ mùa, trang Xếp hạng), tính theo giờ server và làm tròn xuống: từ 1 ngày → *còn N ngày* / *bắt đầu sau N ngày*; dưới 1 ngày → *N giờ*; dưới 1 giờ → *N phút*; dưới 1 phút → *sắp kết thúc* / *sắp bắt đầu*. Tới mốc bắt đầu / kết thúc mùa, thẻ mùa và trang Xếp hạng **tự chuyển** sang trạng thái mới (đọc lại `/me`, danh sách mùa) — không cần tải lại trang.
- **Phòng chờ** (tự ghép, khi mùa đang diễn ra): điểm của mỗi người dưới tên — lấy lúc mở phòng / bấm *Tìm trận*, **cập nhật sau mỗi trận** theo kết quả tính điểm; đang tìm: *Đối thủ trong khoảng 220–420 điểm* (tính từ điểm của mình và thời gian mình đã chờ; sau 60 giây *Đối thủ ở mọi mức điểm*).
- **Hộp kết quả** (trận xếp hạng): số điểm được / mất và điểm mới (*+22 điểm · 342*), các phần khác 0 (*Cơ bản +20*, *Đối đầu · đã thắng 3 trận liền −12*, *Chuỗi thắng 4 +2*, *Tối đa 40 điểm mỗi trận*, *Vé điểm*, *Không trừ dưới 0*), chuỗi mới (*Chuỗi thắng 4* / *Chuỗi giữ nguyên (…)*; hòa: *Hòa: giữ nguyên điểm và chuỗi*); cùng số PXC như M4.
- **Lịch sử, trận gần đây**: số điểm được / mất cạnh số PXC (*+50 PXC · +22 điểm*); **xem lại**: *+22 điểm ({tên mùa} · 342 điểm sau trận)* (chỉ trận xếp hạng). Lúc nghỉ, phòng chờ đang tìm hiện *Đang nghỉ giữa mùa · trận không tính điểm*.
- **Trang Xếp hạng**: chọn mùa theo tên, thời gian mùa, top 100 (hạng, tên, điểm, thắng / thua / hòa), dòng của mình ghim dưới cùng khi không nằm trong phần đang thấy. Nghỉ giữa mùa: thẻ *Đang nghỉ giữa mùa* (đếm ngược tới mùa sau nếu đã có lịch) trên bảng mùa vừa kết thúc. Chưa có mùa nào: đếm ngược tới mùa đầu hoặc *Chưa có thông tin mùa giải mới*.

## Luồng

```mermaid
sequenceDiagram
  actor A as Người chơi A
  participant S as plexo-caro-game-service
  participant DB as Postgres
  actor B as Người chơi B
  A->>S: room.find {stake_min, stake_max}
  Note over S: A: 340 điểm, chờ; ngưỡng ±100, nới 50 mỗi 10 giây
  B->>S: room.find {...}
  Note over S: B: 480 điểm — chênh 140 > 100, chưa ghép
  Note over S: 10 giây sau (thử ghép định kỳ): ngưỡng 150 → ghép A–B
  S-->>A: room.state {ready_check, seats[].points}
  S-->>B: room.state {ready_check, seats[].points}
  Note over A,B: ... sẵn sàng, trận (mùa = mùa lúc bắt đầu), A thắng
  S->>DB: Lưu trận + tính điểm, chuỗi, hệ số (cùng giao dịch)
  S-->>A: match.ended {rating: +22, 362}
  S-->>B: match.ended {rating: −24, 456}
```

## Contract đề xuất

Đã triển khai; contract hiện hành ở [`plexo-caro-game-service` → SPEC-0010](../contracts/plexo-caro-game-service.md#spec-0010) [RS-6c]: `session.ready`, `room.state`, `match.ended`, `GET /me`, `GET /ranking/seasons`, `GET /ranking/seasons/{uuid}`, `GET /matches`, `POST`, `PATCH /{uuid}`, `DELETE /{uuid}`, `SEASON_NOT_FOUND`, `SEASON_OVERLAP`, `SEASON_STARTED`, `SEASON_ENDED`, `SEASON_START_IN_PAST`, `SEASON_END_IN_PAST`, `SEASON_INVALID_RANGE`, `SEASON_NAME_INVALID`, `AUTH_INVALID_ADMIN_KEY`.

Phần đổi ([REQ-0003](../requirements/REQ-0003-caro-admin-view.md), chưa triển khai):

| Endpoint | Đổi | Dùng ở |
|---|---|---|
| `GET /caro-game/v1/ranking/seasons/{uuid}` | Auth `Session` → **`Session / AdminKey`**. Quản trị: cùng `season`, `top` như người dùng; `me` = `null` | SPEC-0010 |
| `GET /caro-game/v1/matches/{uuid}` | Thêm `ratings {x, o}` cho quản trị — chi tiết ở [SPEC-0006 → Contract đề xuất](SPEC-0006-caro-history-and-stats.md#contract-đề-xuất) | SPEC-0006, SPEC-0010 |

| Lỗi | Đổi |
|---|---|
| `AUTH_INVALID_ADMIN_KEY` (403) | Thêm cho `GET /ranking/seasons/{uuid}`: có header `X-Admin-Key` nhưng sai |

## Ngoài phạm vi

- Thưởng cuối mùa (dự kiến phát quà qua gift-service, chưa có spec), hạng / bậc (đồng, bạc…), điểm cho phòng tự tạo.
- Giao diện quản trị mùa và bảng xếp hạng (hiện gọi API quản trị trực tiếp).
- Quản trị xem đủ bảng xếp hạng ngoài top 100 (phân trang), tra hạng của một User — để Backlog.
- Cập nhật bảng xếp hạng realtime (trang tải lại khi mở / đổi mùa).

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2026-12-19 | PH-02/M5 | chốt nghiệp vụ điểm xếp hạng, mùa, bảng xếp hạng, ghép theo điểm cùng prototype; triển khai `plexo-caro-game-service` (mùa, tính điểm cùng giao dịch lưu trận, ghép theo điểm + job ghép định kỳ, API bảng xếp hạng), `plexo-caro-game-ui` (trang *Xếp hạng*, thẻ mùa, điểm ở phòng chờ / hộp kết quả / lịch sử). Thêm `rules.ranking.season_start` và phần `cap` trong `rating.parts` lúc code; mốc / độ dài mùa lưu trong bảng `app_settings` (migration ghi lúc triển khai), không nằm trong cấu hình. | 2026-12-19 |
| 2026-12-20 | PH-02/M5 | mùa giải **do admin quản lý** thay cho mùa 90 ngày nối tiếp — bảng `seasons` (tên, bắt đầu, kết thúc, không chồng nhau, có thể nghỉ giữa mùa), API quản trị `X-Admin-Key`; trận lúc nghỉ chỉ tính cược. Mùa định danh bằng `uuid` (`GET /ranking/seasons/{uuid}`, `rating.season {uuid, name}`), `/me` thêm `next_season`, bỏ `rules.ranking.season_start` và bảng `app_settings` (chưa lên môi trường nào nên sửa thẳng migration M5); UI hiện tên mùa, trạng thái nghỉ giữa mùa ở sảnh / phòng chờ / trang Xếp hạng. | 2026-12-20 |
| 2026-12-20 | PH-02/M6 | bước *điều chỉnh* dùng cho vé điểm ([0011](SPEC-0011-caro-tickets.md)); `rating` thêm `ticket` (vé đã dùng, `null` nếu không). | 2026-12-20 |
| 2026-12-22 | PH-02 | (sau test dev) API mùa theo tài nguyên — quản trị dùng chung `/ranking/seasons` (bỏ `/ranking/admin/seasons`); `GET /ranking/seasons` trả mọi mùa kể cả sắp tới cho người dùng và quản trị; format mùa `status` thay `current` ([Phase 2 Checkpoint 2](../../task-phases/legacy/ph-02/checkpoint-2.md)). | 2026-12-22 |
| 2026-12-22 | PH-02 | (sau test dev) thẻ mùa ở sảnh luôn hiện (*Chưa có thông tin mùa giải mới*); thời gian còn lại hiện theo ngày / giờ / phút (trước đây làm tròn lên theo ngày: còn 7 phút hiện *còn 1 ngày*), tự chuyển trạng thái khi tới mốc mùa; điểm trên ghế phòng chờ cập nhật sau trận (trước đây giữ điểm lúc bấm tìm). | 2026-12-22 |
| 2026-12-28 | D-060 | Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ | 2026-12-28 |
| 2027-01-01 | REQ-0003 | Quản trị xem bảng xếp hạng một mùa và điểm hai bên trong chi tiết trận | |
| 2027-01-01 | REQ-0003 | Chốt Q1–Q5: bảng quản trị như người dùng (top 100), chỉ API; xem đủ bảng / tra hạng User để Backlog | 2027-01-01 |
