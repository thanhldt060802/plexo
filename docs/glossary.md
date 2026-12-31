# Thuật ngữ

Tên gọi thống nhất giữa spec, giao diện (i18n `vi` / `en`) và code (API, DB, message). **Định nghĩa đầy đủ ở mục *Thuật ngữ* của spec** — file này chỉ là bảng tra và không định nghĩa lại.

Dùng cho cả ba nơi:

- **Tài liệu** (spec, prototype, `architecture.md`, `docs/repositories/`, `docs/contracts/`, tài liệu phase): cột **Tiếng Việt**, kèm cột **Mã** khi nói tới API / DB.
- **Giao diện** (chữ trên UI, `messages/vi.json` / `en.json` của mọi FE): cột **Tiếng Việt** cho `vi`, cột **English** cho `en`.
- **Code** (tên trường API, cột DB, message WebSocket, hằng số): cột **Mã**.

- Dùng đúng cột tương ứng ở bảng dưới. Tên khác chỉ dùng khi đã ghi ở cột *Ghi chú* (ví dụ nhãn theo góc nhìn người xem).
- Thuật ngữ mới (spec mới, mã mới) → thêm dòng trong cùng thay đổi [RS-5e].
- *Mã*: tên trong API / DB / message WebSocket (`snake_case`); `—` = không có mã riêng.

## Chung và tài khoản

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Plexo | Plexo | `plexo` | Hệ sinh thái; cũng là mã ứng dụng chính trong giao dịch ví | — |
| Ứng dụng chính | Main app | — | `plexo-main-ui` | — |
| Ứng dụng mở rộng | Extension app | `extension-apps` | Ứng dụng / game mở từ trang chính (Caro…) | [0003](specs/SPEC-0003-extension-apps.md#thuật-ngữ) |
| User / tài khoản | User / account | `user`, `user_uuid` | Một tài khoản dùng cho mọi ứng dụng; chỉ lưu ở `plexo-admin-service` | [0001](specs/SPEC-0001-account-and-session.md#thuật-ngữ) |
| Tên đăng nhập | Username | `username` | | [0001](specs/SPEC-0001-account-and-session.md#thuật-ngữ) |
| Tên hiển thị | Display name | `display_name` | | [0001](specs/SPEC-0001-account-and-session.md#thuật-ngữ) |
| Phiên đăng nhập | Session | `session` | Cookie phiên dùng chung giữa các FE | [0001](specs/SPEC-0001-account-and-session.md#thuật-ngữ) |
| Đăng nhập / Đăng ký / Đăng xuất | Sign in / Sign up / Sign out | — | Không dùng *Log in*, *Register*, *Log out* trên UI | [0001](specs/SPEC-0001-account-and-session.md) |
| Ngôn ngữ, Chủ đề (Sáng / Tối / Theo hệ thống) | Language, Theme (Light / Dark / System) | — | | [0002](specs/SPEC-0002-user-preferences.md) |
| Quản trị viên | Admin | `X-Admin-Key` | Gọi API quản trị bằng admin key (mỗi service một khóa) | [`architecture.md` §12](architecture.md#12-xác-thực) |
| Góc nhìn quản trị | Admin view | `ratings` | Quản trị đọc tài nguyên "của người chơi" (chi tiết trận, bảng xếp hạng): trường "của mình" để `null`, dữ liệu trình bày theo từng bên | [0006](specs/SPEC-0006-caro-history-and-stats.md#quản-trị-xem-chi-tiết-trận), [0010](specs/SPEC-0010-caro-ranking.md#quản-trị-xem-bảng-xếp-hạng-và-điểm-trong-trận) |
| API nội bộ, khóa nội bộ | Internal API, internal key | `/<service>/internal/…` | Service gọi service, không ra Internet | [`architecture.md` §12](architecture.md#12-xác-thực) |

## Ví Plexo Coin

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Plexo Coin | Plexo Coin | `PXC` | Đơn vị hiển thị: `PXC` | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Ví | Wallet | `account` | Một ví mỗi User | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Số dư khả dụng | Available balance | `balance` | Con số trên header | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Đang giữ / Số tiền hệ thống đang giữ | Held / Held by the system | `held` | | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Khoản đang giữ | Held amount | — | Tiền cược của một ván cược chưa kết thúc | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Giao dịch | Transaction | `transaction` | Chỉ thêm, không sửa / xóa | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Loại giao dịch: Nhận từ giftcode / Đặt cược / Nhận tiền cược / Hoàn cược | Giftcode reward / Stake / Winnings / Stake refund | `gift_redeem` / `bet_hold` / `bet_payout` / `bet_refund` | | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Ứng dụng (của giao dịch) | App | `app` | `plexo`, `caro`… | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Ván cược | Bet | `bet` | Tiền cược của các người chơi trong **một trận** (≠ *trận*) | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |
| Chi tiết giao dịch | Details | `details` | | [0007](specs/SPEC-0007-plexo-coin-wallet.md#thuật-ngữ) |

## Giftcode

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Giftcode | Giftcode | `code` | Viết liền, cả `vi` và `en` | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Nhập giftcode / Nhận quà | Redeem giftcode / Redeem | — | | [0008](specs/SPEC-0008-giftcode.md) |
| Tiêu đề | Title | `title` | Hiện trong thông báo sau khi nhập | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Handler | Handler | `handler` | API trao quà của một service | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Phần quà | Part | `part` | Một handler + dữ liệu quà + mô tả | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Dữ liệu quà | Payload | `payload` | | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Item | Item | — | Món quà trong dữ liệu quà, do service của phần quà định nghĩa | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |
| Lượt nhập | Redemption | `redemption` | Trạng thái `processing` / `failed` / `succeeded` | [0008](specs/SPEC-0008-giftcode.md#thuật-ngữ) |

## Caro — phòng và trận

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Cờ Caro | Caro | `caro` | | [0005](specs/SPEC-0005-caro-gameplay.md#thuật-ngữ) |
| Người chơi | Player | `player` | Tham chiếu một User | [0004](specs/SPEC-0004-caro-matchmaking.md#thuật-ngữ) |
| Sảnh | Lobby | — | | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Chơi với máy | Play vs computer | `bot` | Lịch sử: *Với máy* / *Vs computer* | [0005](specs/SPEC-0005-caro-gameplay.md#thuật-ngữ) |
| Phòng chờ | Waiting room | `room` | Chỗ hai người chờ nhau giữa các trận | [0004](specs/SPEC-0004-caro-matchmaking.md#thuật-ngữ) |
| Phòng *Đấu* (phòng tự ghép) | Duel | `room_kind = matched` | Nút sảnh và nhãn phòng: *Đấu*; spec gọi *phòng tự ghép*; chi tiết giao dịch: *Online · Tự ghép* / *Online · Auto match* | [0004](specs/SPEC-0004-caro-matchmaking.md#thuật-ngữ) |
| Phòng tự tạo | Private room | `room_kind = custom` | Nhãn theo góc nhìn: *Phòng của bạn* / *Your room* (chủ phòng), *Phòng bạn bè* / *Friend's room* (khách); chi tiết giao dịch: *Online · Phòng riêng* / *Online · Private room* | [0004](specs/SPEC-0004-caro-matchmaking.md#thuật-ngữ) |
| Mã phòng | Room code | `code` | | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Chủ phòng | Host | — | | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Ghế | Seat | `seats` | Mỗi phòng 2 ghế (trong `room.state`) | [0004](specs/SPEC-0004-caro-matchmaking.md#thuật-ngữ) |
| Tìm trận | Find match | `searching` | | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Sẵn sàng / Bỏ sẵn sàng | Ready / Cancel ready | `ready_check` | | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Tách đôi | Split | — | Phòng hai người tách thành hai phòng *Đấu* | [0004](specs/SPEC-0004-caro-matchmaking.md) |
| Trận | Match | `match` | Đơn vị chơi; không gọi là *ván* (*ván* chỉ dùng trong *ván cược*). UI `en` dùng *game* trong câu tự nhiên (*New game*, *Duel games*) | [0005](specs/SPEC-0005-caro-gameplay.md#thuật-ngữ) |
| Lượt / Nước đi | Turn / Move | `turn_deadline`, `match.move` | | [0005](specs/SPEC-0005-caro-gameplay.md#thuật-ngữ) |
| Đầu hàng | Resign | `resign` | | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Thoát trận | Leave match | `left` | | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Hết giờ | Timeout | `timeout` | Hộp kết quả người thắng ghi *Đối thủ đầu hàng.* (cố ý, spec 0005) | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Bàn kín (hòa) | Board full | `board_full` | | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Chiến thắng / Thất bại / Hòa | Victory / Defeat / Draw | `result`: `x_win` / `o_win` / `draw` | Lịch sử theo góc nhìn: `outcome` thắng / thua / hòa | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Mất kết nối | Disconnected | `offline_since` | | [0005](specs/SPEC-0005-caro-gameplay.md) |
| Xem lại | Replay | — | | [0006](specs/SPEC-0006-caro-history-and-stats.md) |
| Lịch sử trận đấu, Thống kê | Match history, Stats | — | | [0006](specs/SPEC-0006-caro-history-and-stats.md) |

## Caro — cược, xếp hạng, vé điểm

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Mức cược | Stake | `stake` | Số PXC **mỗi người** đặt; `0` = *Không cược* / *No stake* | [0009](specs/SPEC-0009-caro-betting.md#thuật-ngữ) |
| Các mức cược | Stake levels | `stake_levels` | | [0009](specs/SPEC-0009-caro-betting.md#thuật-ngữ) |
| Khoảng cược (Một mức / Khoảng) | Stake range (One level / Range) | `stake_min`, `stake_max` | | [0009](specs/SPEC-0009-caro-betting.md#thuật-ngữ) |
| Điểm (điểm xếp hạng) | Points | `points` | Đơn vị ngắn: *điểm* / *pts* | [0010](specs/SPEC-0010-caro-ranking.md#thuật-ngữ) |
| Mùa | Season | `season` | | [0010](specs/SPEC-0010-caro-ranking.md#thuật-ngữ) |
| Nghỉ giữa mùa | Between seasons | — | | [0010](specs/SPEC-0010-caro-ranking.md#thuật-ngữ) |
| Trận xếp hạng | Ranked match | — | Trận online ở phòng *Đấu* trong một mùa | [0010](specs/SPEC-0010-caro-ranking.md#thuật-ngữ) |
| Hạng / Bảng xếp hạng | Rank / Leaderboard | `rank` | Mục điều hướng: *Xếp hạng* / *Ranking* | [0010](specs/SPEC-0010-caro-ranking.md) |
| Chuỗi thắng / chuỗi thua | Win streak / loss streak | `win_streak`, `loss_streak` | | [0010](specs/SPEC-0010-caro-ranking.md) |
| Vé điểm | Point ticket | `ticket` | | [0011](specs/SPEC-0011-caro-tickets.md#thuật-ngữ) |
| Loại vé: Giảm trừ 50% / Giảm trừ 100% / Cộng thêm 50% / Cộng thêm 100% | Loss −50% / Loss −100% / Win +50% / Win +100% | `minus_50` / `minus_100` / `plus_50` / `plus_100` | | [0011](specs/SPEC-0011-caro-tickets.md#thuật-ngữ) |

## Caro — giao diện game và vào game

| Tiếng Việt | English | Mã | Ghi chú | Spec |
|---|---|---|---|---|
| Khung ngang | Landscape stage | — | Khung 16:9 chứa mọi màn, co giãn vừa màn hình | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Thanh trên | Top bar | — | Người chơi, số dư PXC, icon Lịch sử / Xếp hạng / Cài đặt | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Thanh vé | Ticket strip | — | Dưới thanh trên ở sảnh | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Bảng phủ | Overlay panel | — | Lịch sử, xem lại, xếp hạng hiện trên nền sảnh | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Thông báo xoay ngang | Rotate prompt | — | UI: *Xoay ngang điện thoại để chơi* / *Rotate your phone to play* | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Toàn màn hình | Fullscreen | — | Bắt buộc ở mọi màn Caro | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Màn chắn toàn màn hình | Fullscreen gate | — | UI: *Bật toàn màn hình để chơi* / *Go fullscreen to play* | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Thêm vào Màn hình chính | Add to Home Screen | — | Mở Caro từ biểu tượng này (dạng ứng dụng) được coi như toàn màn hình; cách chơi toàn màn hình trên iPhone | [0012](specs/SPEC-0012-caro-game-ui.md#thuật-ngữ) |
| Về trang chủ Plexo | Back to Plexo | — | Mục trong Cài đặt, thay *Plexo Games* của rail cũ | [0012](specs/SPEC-0012-caro-game-ui.md#cài-đặt) |
| Khởi tạo người chơi | Player initialization | `player` | Tạo bản ghi Player lần đầu vào game | [0013](specs/SPEC-0013-caro-game-entry.md#thuật-ngữ) |
| Màn khởi động / Không vào được game | Loading screen / Can't enter the game | — | UI: *Đang vào game…* / *Entering the game…* | [0013](specs/SPEC-0013-caro-game-entry.md#thuật-ngữ) |
