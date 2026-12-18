# Plexo Coin và ví

Plexo Coin (`PXC`) là tiền tệ ảo dùng chung trong hệ sinh thái Plexo: nhận từ giftcode, dùng để cược trong game (sau này mua item ở Marketplace). Mỗi người dùng có một ví; mọi thay đổi số dư được ghi lại thành giao dịch.

| | |
|---|---|
| Repo | `plexo-wallet-service` (ví, giao dịch, tiền cược), `plexo-main-ui` (trang ví, số dư trên header), mọi FE (số dư trên header), service game (cược), `plexo-gift-service` (phần quà PXC của giftcode) |
| Chi tiết kỹ thuật | `plexo-wallet-service` (tài liệu repo tạo khi tạo repo) |
| Giao diện | Prototype: [Ví Plexo Coin](../prototypes/0007-plexo-coin-wallet/wallet.html) |
| Điều kiện | Đã đăng nhập ([Tài khoản và phiên](0001-account-and-session.md)) |

## 1. Thuật ngữ

- **Ví** (`account`): một ví cho mỗi User, tạo tự động lần đầu được dùng tới (số dư 0).
- **Số dư khả dụng** (`balance`): số PXC dùng được ngay; là con số hiện trên header.
- **Đang giữ** (`held`): PXC đã đặt cược cho một trận đang diễn ra, chưa dùng được cho tới khi trận kết thúc.
- **Giao dịch** (`transaction`): một lần số dư khả dụng thay đổi (nhận giftcode, giữ tiền cược, nhận tiền thắng, hoàn tiền…). Giao dịch chỉ thêm, không sửa, không xóa. Mỗi giao dịch ghi **ứng dụng** phát sinh và **loại** giao dịch.
- **Ứng dụng** (`app`): nơi phát sinh giao dịch — `plexo` (ứng dụng chính, ví dụ giftcode), `caro`, sau này `marketplace`, game khác… Trùng với `code` của [ứng dụng mở rộng](0003-extension-apps.md) khi là ứng dụng mở rộng.
- **Ván cược** (`bet`): tiền cược của các người chơi trong một trận, định danh bằng mã tham chiếu do service game đặt (ví dụ `caro:match:<match_uuid>`).
- **Khoản đang giữ**: tiền cược của một ván chưa kết thúc — như một giao dịch trung gian: sinh ra cùng giao dịch `bet_hold`, mất đi khi ván được chia / hủy (lúc đó có giao dịch `bet_payout` / `bet_refund`). Tổng các khoản đang giữ = số đang giữ.
- **Chi tiết giao dịch** (`details`): thông tin giao dịch này dùng vào việc gì, do service phát sinh giao dịch cung cấp (JSON, mỗi ứng dụng khác nhau): trận nào (Caro), giftcode nào, item nào đã mua / bán (Marketplace)… Khoản đang giữ dùng chung chi tiết của giao dịch `bet_hold`.

## 2. Quy tắc

### Số dư

- PXC là **số nguyên không âm**; không có số lẻ.
- Tài khoản mới có **0 PXC**; coin chỉ đến từ giftcode (Phase 2 chưa có nạp tiền).
- Số dư khả dụng và số đang giữ **không bao giờ âm**: thao tác làm số dư âm bị từ chối toàn bộ, không trừ một phần.
- Mọi thay đổi số dư khả dụng tạo đúng một giao dịch, ghi kèm số dư sau giao dịch; tổng các giao dịch luôn bằng số dư hiện tại.

### Chống cộng / trừ hai lần

- Mỗi thao tác từ service khác mang **mã tham chiếu duy nhất** (lượt nhập giftcode, mã trận…). Gọi lại cùng thao tác với cùng mã → trả lại kết quả lần đầu, **không** cộng / trừ thêm.

### Tiền cược

Dùng cho mọi game có cược (Caro ở Phase 2; game nhiều người sau này):

1. **Giữ** — lúc trận bắt đầu, service game yêu cầu giữ mức cược của **mọi** người chơi trong một thao tác: số dư khả dụng → đang giữ. Một người không đủ → không ai bị giữ, trận không bắt đầu (`WALLET_INSUFFICIENT_BALANCE`). Mức cược 0 → không gọi ví.
2. **Chia** — lúc trận kết thúc, service game gửi số PXC mỗi người nhận lại; tổng phải **bằng đúng** tổng tiền đang giữ của ván (không sinh thêm, không mất coin). Ví dụ Caro cược 50: thắng nhận 100, thua nhận 0; hòa mỗi người nhận 50.
3. **Hủy** — trận không diễn ra được (lỗi hệ thống) → trả lại đủ tiền đang giữ cho từng người.

- Không thu phí: toàn bộ tiền đang giữ được chia lại cho người chơi.
- Một ván cược chỉ được chia **một lần**; chia / hủy lại → trả kết quả cũ.
- Ván cược còn giữ quá **24 giờ** (service game lỗi, không gửi kết quả) → ví tự hủy, hoàn tiền cho từng người; service game gửi kết quả sau đó nhận `WALLET_BET_CLOSED`.

### Giftcode tặng coin

- Một giftcode có thể gồm nhiều phần quà cho nhiều service ([Giftcode](0008-giftcode.md)); ví **chỉ** xử lý phần tặng PXC (`{"amount": <số nguyên dương PXC>}`) và ghi một giao dịch `gift_redeem` (`app = plexo`). Phần quà là item game / Marketplace do service tương ứng xử lý, **không** tạo giao dịch ví.

### Loại giao dịch

Loại là danh sách mở (thêm loại mới không đổi cấu trúc dữ liệu); mỗi loại có dấu cố định.

| Loại | Dấu | Ý nghĩa | Phase |
|---|---|---|---|
| `gift_redeem` | + | Nhận PXC từ giftcode | 2 |
| `bet_hold` | − | Đặt cược vào một trận (tiền chuyển sang *đang giữ*) | 2 |
| `bet_payout` | + | Nhận tiền khi chia cược (thắng, hòa, chia theo hạng) | 2 |
| `bet_refund` | + | Hoàn tiền cược (trận bị hủy / quá hạn) | 2 |
| `purchase` | − | Mua item | Marketplace |
| `sale_income` | + | Nhận tiền bán item | Marketplace |
| `purchase_refund` | + | Hoàn tiền mua item | Marketplace |
| `deposit` | + | Nạp tiền | Khi có nạp tiền |

### Chi tiết giao dịch

- **Mọi giao dịch đều có chi tiết**, ít nhất một trường cho biết giao dịch dùng vào việc gì (giữ cược thiếu chi tiết → `VALIDATION_FAILED`). Giftcode: ví tự ghi trường *Giftcode*; tiền cược: service game gửi lúc giữ cược, có thể bổ sung lúc chia.
- Service phát sinh giao dịch gửi kèm chi tiết; ví lưu nguyên (JSON) cùng giao dịch, không tự hiểu nội dung — ứng dụng mới không phải sửa ví hay FE.
- Chi tiết gồm danh sách **trường hiển thị** (nhãn theo ngôn ngữ `vi` / `en`, giá trị, đường dẫn tùy chọn trên domain FE) và tùy chọn danh sách **item** (tên theo ngôn ngữ, số lượng, số PXC). Không ghi đích danh người chơi khác (game nhiều người; quyền riêng tư).
- Trường có đường dẫn: **giá trị hiển thị thành link** (chữ màu link kèm `›`), bấm vào mở trang đó; không có nút / chữ riêng cho link.
- Ví dụ: Caro — *Mã trận* (`01a273c8…`; khi chia tiền, service game gửi lại trường này kèm đường dẫn trang xem lại trận → giá trị thành link; trận bị hủy thì không có trang xem lại), *Chế độ* (Online / Phòng riêng), *Mức cược*; giftcode — *Giftcode* `TET2027`; Marketplace (sau này) — danh sách item đã mua / bán.

### Hiển thị

- **Số dư trên header của mọi FE**: số dư khả dụng kèm icon đồng xu và `PXC` (màn hẹp chỉ hiện số). Mỗi FE tự trình bày theo bản sắc giao diện của mình; chỉ ở `plexo-main-ui` bấm vào số dư mới mở trang ví (`/wallet`), ở game chỉ để xem.
- **Trang ví** (`/wallet` của `plexo-main-ui`, cùng layout trang chính), hai thẻ cạnh nhau, chọn thẻ nào thì bên dưới hiện danh sách tương ứng (mặc định thẻ đầu):
  - **Số dư khả dụng** → **Lịch sử giao dịch**: mới nhất trước, phân trang 20 dòng; mỗi dòng — loại + ứng dụng (ví dụ *Đặt cược · Cờ Caro*, *Nhận tiền cược · Cờ Caro*, *Nhận từ giftcode · Plexo*), thời gian, số PXC có dấu (`+100`, `−50`), số dư sau giao dịch. Không ghi tên đối thủ.
  - **Số tiền hệ thống đang giữ** (luôn hiện, kể cả 0) → **Các khoản hệ thống đang giữ**: mỗi khoản một dòng — ứng dụng, thời điểm giữ, số PXC; không có khoản nào → thông báo trống.
- Bấm một dòng (giao dịch hoặc khoản đang giữ) → hộp thoại **chi tiết giao dịch**: loại, ứng dụng, số PXC, số dư sau giao dịch (khoản đang giữ: trạng thái *Đang giữ*), thời gian, mã giao dịch, rồi các trường / item trong chi tiết.
- Tên hiển thị theo loại giao dịch: `gift_redeem` → *Nhận từ giftcode*, `bet_hold` → *Đặt cược*, `bet_payout` → *Nhận tiền cược* (thắng, hòa hay chia theo hạng: chi tiết dùng chung cho cả ván nên không ghi kết quả từng người — xem qua link trận trong chi tiết), `bet_refund` → *Hoàn cược*; loại mới thêm tên khi thêm loại.
- Tên ứng dụng lấy theo [ứng dụng mở rộng](0003-extension-apps.md) (`caro` → *Cờ Caro*), `plexo` → *Plexo*.
- Số định dạng theo ngôn ngữ (`1.250` với `vi`, `1,250` với `en`).

## 3. Luồng

```mermaid
sequenceDiagram
  participant G as Service game (vd. Caro)
  participant W as plexo-wallet-service
  Note over G: Hai người cùng sẵn sàng, cược 50
  G->>W: Giữ cược (ref caro:match:M, 50, [A, B])
  alt Cả hai đủ số dư
    W-->>G: OK (A, B: −50 khả dụng, +50 đang giữ)
    Note over G: Trận diễn ra
    G->>W: Chia (ref M, {A: 100, B: 0})
    W-->>G: OK (A: +100 khả dụng)
  else Có người thiếu
    W-->>G: WALLET_INSUFFICIENT_BALANCE (ai thiếu)
    Note over G: Không bắt đầu trận
  end
```

## 4. API (mức luồng)

| Ai gọi | Thao tác | Ghi chú |
|---|---|---|
| Người dùng | Xem ví (số dư, đang giữ) | Cần đăng nhập |
| Người dùng | Các khoản đang giữ | Cần đăng nhập |
| Người dùng | Lịch sử giao dịch (phân trang), chi tiết một giao dịch | Cần đăng nhập; chỉ xem giao dịch của mình (giao dịch người khác → `WALLET_TRANSACTION_NOT_FOUND`) |
| Service game | Đọc số dư của nhiều User | API nội bộ; kiểm tra mức cược trước khi giữ ([Caro: cược](0009-caro-betting.md)) |
| Service game | Giữ cược / chia / hủy | API nội bộ, không ra Internet |
| `plexo-gift-service` | Cộng coin cho một lượt nhập giftcode | API nội bộ |

Đường dẫn, request / response cụ thể: tài liệu repo `plexo-wallet-service`.

## 5. Lỗi

| Mã | Khi nào |
|---|---|
| `WALLET_INSUFFICIENT_BALANCE` (409) | Giữ cược khi có người không đủ số dư khả dụng (kèm danh sách User thiếu) |
| `WALLET_BET_NOT_FOUND` (404) | Chia / hủy ván cược không tồn tại |
| `WALLET_BET_CLOSED` (409) | Chia / hủy ván cược đã được chia hoặc đã tự hủy do quá hạn, với kết quả khác lần trước |
| `WALLET_TRANSACTION_NOT_FOUND` (404) | Giao dịch không tồn tại hoặc không phải của mình |
| `WALLET_INVALID_PAYOUT` (422) | Tổng chia khác tổng đang giữ, chia cho người không thuộc ván, số âm |
| `AUTH_UNAUTHENTICATED` (401) | Xem ví khi chưa đăng nhập |
| `AUTH_INVALID_INTERNAL_KEY` (403) | Gọi API nội bộ sai / thiếu khóa |
| `VALIDATION_FAILED` (422) | Sai định dạng |

## 6. Ngoài phạm vi / chưa làm

- Nạp tiền, rút tiền, chuyển coin giữa người dùng.
- Marketplace.
- Quản trị điều chỉnh số dư bằng tay.

## 7. Lịch sử

- Phase 2 (Checkpoint 1, 2026-12-16): chốt toàn bộ nội dung trên (kèm mục tiền đang giữ, chi tiết giao dịch); chưa triển khai (M1).
- Phase 2 (M1, 2026-12-17): triển khai `plexo-wallet-service`; FE — số dư trên header (`plexo-main-ui` bấm mở `/wallet`, `plexo-caro-game-ui` chỉ xem), trang ví, chi tiết giao dịch.
- Phase 2 (M4, 2026-12-18): thêm API nội bộ đọc số dư cho service game; chi tiết ván cược không ghi kết quả từng người; Caro bắt đầu dùng giữ / chia cược ([0009](0009-caro-betting.md)).
