# SPEC-0008 — Giftcode

| | |
|---|---|
| **Vấn đề** | Quản trị viên tạo giftcode; người dùng nhập code ở ứng dụng chính Plexo để nhận quà. Một giftcode gồm **một hoặc nhiều phần quà**, mỗi phần do một **handler** (API của một service) trao: ví dụ vừa tặng Plexo Coin (`plexo-wallet-service`), vừa tặng vé điểm Caro (`plexo-caro-game-service`), vừa tặng item của game khác. Phase 2 có hai handler: tặng Plexo Coin (`wallet.coin`) và vé điểm Caro (`caro.ticket`, [0011](SPEC-0011-caro-tickets.md)). |
| **Trạng thái** | Hiện hành |
| **Tạo** | 2026-12-16 · PH-02 (trước kit) |
| **Duyệt** | 2026-12-28 · D-060 — chủ dự án duyệt chuyển sang khuôn kit |
| **Cập nhật** | 2026-12-28 · D-060 — Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ |
| **Triển khai ở** | PH-02 |
| **Repo** | `plexo-gift-service` (handler, giftcode, lượt nhập), service có handler (Phase 2: `plexo-wallet-service`), `plexo-main-ui` (nhập code) |
| **Liên quan** | Giao diện: Prototype: [Nhập giftcode](../prototypes/SPEC-0008-giftcode/redeem.html) · Chi tiết kỹ thuật: [`plexo-gift-service`](../repositories/plexo-gift-service.md) · Contract: [`plexo-gift-service`](../contracts/plexo-gift-service.md) |

## Bối cảnh

Điều kiện: Đã đăng nhập ([Tài khoản và phiên](SPEC-0001-account-and-session.md))

## Thuật ngữ

- **Handler**: một API trao quà của một service, khai báo trong database của `plexo-gift-service` (mã, địa chỉ gọi, khóa, định dạng dữ liệu quà). Service mới muốn trao quà qua giftcode = viết API theo hợp đồng chung (mục 4) rồi thêm một handler, không sửa code `plexo-gift-service`.
- **Giftcode**: mã người dùng nhập, kèm tiêu đề (ví dụ *Quà Tết 2027*) và các giới hạn (lượt, hạn dùng).
- **Phần quà** (`part`): phần của giftcode do **một service** trao = một handler + **dữ liệu quà** (`payload`, JSON theo định dạng của handler) + **mô tả** (ví dụ *1.000 PXC*). Dữ liệu quà có thể chứa **nhiều item** (ví dụ phần `caro.ticket`: 2 vé miễn trừ + 1 vé cộng điểm). Một giftcode có 1–20 phần quà, mỗi handler tối đa một phần.
- **Item**: một món quà cụ thể bên trong dữ liệu quà; do service của phần quà tự định nghĩa và xử lý, `plexo-gift-service` không đọc từng item.
- **Lượt nhập** (`redemption`): một người dùng nhập một giftcode; ghi kết quả **theo từng phần quà** (một lần gọi handler cho cả phần, thành công hoặc lỗi cho cả phần — không ghi theo từng item).

## Quy tắc nghiệp vụ

### Handler

| Trường | Quy tắc |
|---|---|
| `code` | Duy nhất, chữ thường / số, phân cấp bằng `.` (ví dụ `wallet.coin`, `caro.ticket`), ≤ 64 ký tự |
| `service` | Tên service sở hữu (tên repo), để hiển thị / tra cứu |
| `url` | Địa chỉ nội bộ đầy đủ của API trao quà (khác nhau theo môi trường: mỗi môi trường một database) |
| `api_key` | Khóa gửi kèm khi gọi (`X-Internal-Key`); **lưu mã hóa**, không bao giờ trả ra API |
| `timeout` | Thời gian chờ tối đa mỗi lần gọi (mặc định 5 giây) |
| `payload_schema` | Định dạng dữ liệu quà (JSON Schema) — kiểm tra lúc tạo giftcode |
| `name`, `description` | Theo ngôn ngữ (`vi`, `en`), cho quản trị |
| `is_active` | Tắt → mọi giftcode có phần quà dùng handler này tạm không nhập được |

Phase 2 có sẵn handler `wallet.coin` → `plexo-wallet-service`, dữ liệu quà `{"amount": <số nguyên dương PXC>}`.

### Giftcode

| Trường | Quy tắc |
|---|---|
| `code` | 4–32 ký tự chữ / số, **không phân biệt hoa thường** (lưu chữ hoa). Quản trị tự đặt (ví dụ `TET2027`) hoặc để hệ thống sinh 12 ký tự ngẫu nhiên (bỏ ký tự dễ nhầm `0 O 1 I L`). Trùng → `GIFT_CODE_TAKEN` |
| `title` | Tiêu đề theo ngôn ngữ (`vi`, `en`), ví dụ *Quà Tết 2027*; hiện cho người dùng sau khi nhập (cùng `code`) |
| `parts` | 1–20 phần quà; mỗi phần: handler đang bật + `payload` đúng định dạng của handler + `description` theo ngôn ngữ (`vi`, `en`) mô tả phần quà (chưa hiện cho người dùng; dùng cho thư thông báo ở phase sau — mục 6) |
| `max_redemptions` | Tùy chọn: tổng số lượt nhập tối đa; bỏ trống = không giới hạn |
| `expires_at` | Tùy chọn: sau thời điểm này không nhập được |
| `is_active` | Tắt → không nhập được |

- Tạo hàng loạt: bỏ trống `code` và gửi `quantity` (tối đa 1000) → sinh chừng đó code ngẫu nhiên, cùng phần quà và cấu hình (thường dùng mỗi code `max_redemptions = 1`).
- Mỗi người dùng nhập một giftcode **một lần**.
- Phần quà (`parts`) không sửa sau khi tạo; sửa được `title`, `max_redemptions`, `expires_at`, `is_active`. Không xóa giftcode đã có lượt nhập (chỉ tắt).

### Nhập giftcode

- Chỉ ở `plexo-main-ui`: bấm **avatar** ở góc phải header → menu tài khoản (*Nhập giftcode*, *Cài đặt*, *Đăng xuất*; sau này thêm tải ảnh đại diện) → *Nhập giftcode* → hộp thoại. Bỏ khoảng trắng và dấu `-` người dùng gõ thêm.
- Kiểm tra theo thứ tự: code tồn tại và đang bật → người này chưa nhập — **mỗi người nhập một code một lần**: đã có lượt nhập (đã nhận đủ quà, đang chờ tự gọi lại hay chờ quản trị) → `GIFT_CODE_ALREADY_REDEEMED`, không gọi handler; riêng request tới **đúng lúc lượt nhập đang được trao** (bấm hai lần, hai tab) → thông báo đã phát quà như dưới → mọi handler của code đang bật → chưa hết hạn → còn lượt. Code không tồn tại và code bị tắt trả **cùng một lỗi** `GIFT_CODE_NOT_FOUND`.
- Hợp lệ → tạo lượt nhập, giữ một lượt của code, gọi **lần lượt mọi handler** của các phần quà.
- **Thông báo cho người dùng**: lần nhập thành công — mọi phần quà đã trao **hoặc** có phần đang chờ tự gọi lại / chờ quản trị — và request nhập khác tới đúng lúc lượt nhập đang được trao đều hiện **cùng một thông báo** `<code> - <title> đã được phát đến bạn!` (ví dụ *TET2027 - Quà Tết 2027 đã được phát đến bạn!*); không hiện chi tiết từng phần quà hay số dư. Dữ liệu liên quan trên UI (ví dụ số dư header) tự cập nhật.
- **Có phần quà lỗi / không phản hồi**:
  - Chưa phần nào thành công → hủy lượt nhập, trả lại lượt cho code, báo `GIFT_HANDLER_UNAVAILABLE`; người dùng nhập lại sau như lần đầu.
  - Đã có phần thành công (quà đã trao, không thu hồi) → lượt nhập ở trạng thái **đang xử lý**, giữ lượt của code; hệ thống **tự gọi lại** các phần còn thiếu (mỗi phút, tối đa 24 giờ); người dùng thấy thông báo đã phát quà như trên; nhập lại → `GIFT_CODE_ALREADY_REDEEMED` (không gọi handler — phần còn thiếu do hệ thống tự gọi lại). Hết 24 giờ vẫn lỗi → lượt nhập *lỗi*, quản trị xử lý tay.
  - Phần quà bị handler từ chối (lỗi 4xx: dữ liệu sai, sai khóa…) → không gọi lại; lượt nhập *lỗi*, giữ lượt của code, quản trị xử lý (sửa handler rồi gọi lại thủ công). Người dùng thấy thông báo đã phát quà như trên; nhập lại → `GIFT_CODE_ALREADY_REDEEMED`.
- Gọi lại không trao quà hai lần: mỗi lần gọi mang mã lượt nhập + mã phần quà (mã phần quà của giftcode, giống nhau ở mọi lượt nhập), handler phải trả lại kết quả cũ nếu User đã nhận phần quà đó. Một người bấm nhập nhiều lần cùng lúc → chỉ một lượt nhập, quà trao một lần; request tới khi lượt nhập **đang được trao** nhận thông báo đã phát quà, tới **sau đó** nhận `GIFT_CODE_ALREADY_REDEEMED` (ví dụ tab thứ hai; trong một tab nút nhập bị khóa khi đang gửi).
- **Chống dò code**: mỗi người dùng tối đa **10 lần nhập sai trong 10 phút**; vượt → `GIFT_TOO_MANY_ATTEMPTS` tới khi hết khung 10 phút.
- **Ghi đầy đủ mỗi lượt nhập**: ai, code nào, lúc nào, trạng thái; với từng phần quà: handler, dữ liệu quà, trạng thái, số lần gọi, kết quả / lỗi gần nhất, thời điểm thành công.

### Quản trị

- Handler: tạo / sửa / xem (không trả `api_key`; gửi `api_key` mới để đổi khóa). Giftcode: tạo (một hoặc hàng loạt) / sửa / xem (kèm số lượt đã nhập). Lượt nhập: xem theo code, kèm trạng thái từng phần quà; gọi lại thủ công một lượt nhập *lỗi*. API quản trị dùng header `X-Admin-Key` (chưa có giao diện quản trị).

## Luồng

```mermaid
sequenceDiagram
  actor U as Người dùng
  participant M as plexo-main-ui
  participant G as plexo-gift-service
  participant W as plexo-wallet-service
  participant C as Service khác (vd. Caro, sau này)
  U->>M: Avatar → Nhập giftcode "tet2027"
  M->>G: Nhập code TET2027
  G->>G: Kiểm tra code, hạn, lượt, đã nhập chưa → tạo lượt nhập R, giữ 1 lượt
  G->>W: Phần quà wallet.coin (R, phần 1, User, {amount: 250})
  W-->>G: OK
  G->>C: Phần quà caro.ticket (R, phần 2, User, {...})
  alt Mọi phần thành công
    C-->>G: OK
    G-->>M: succeeded, code + title
    M-->>U: "TET2027 - Quà Tết 2027 đã được phát đến bạn!"
  else Phần 2 lỗi, phần 1 đã trao
    C--xG: Lỗi / không phản hồi
    G-->>M: processing, code + title
    M-->>U: "TET2027 - Quà Tết 2027 đã được phát đến bạn!"
    Note over G: Tự gọi lại phần 2 mỗi phút (tối đa 24 giờ)
  end
```

## Contract đề xuất

Đã triển khai; contract hiện hành ở [`plexo-gift-service` → SPEC-0008](../contracts/plexo-gift-service.md#spec-0008) [RS-6c]: `plexo-gift-service`, `GIFT_CODE_NOT_FOUND`, `GIFT_CODE_EXPIRED`, `GIFT_CODE_EXHAUSTED`, `GIFT_CODE_ALREADY_REDEEMED`, `GIFT_REDEMPTION_IN_PROGRESS`, `GIFT_TOO_MANY_ATTEMPTS`, `GIFT_HANDLER_UNAVAILABLE`, `GIFT_CODE_TAKEN`, `GIFT_HANDLER_NOT_FOUND`, `GIFT_HANDLER_CODE_TAKEN`, `GIFT_INVALID_PAYLOAD`, `GIFT_REDEMPTION_NOT_FOUND`, `GIFT_REDEMPTION_NOT_RETRYABLE`, `AUTH_UNAUTHENTICATED`, `AUTH_INVALID_ADMIN_KEY`, `VALIDATION_FAILED`.

## Ngoài phạm vi

- Giao diện quản trị; phân quyền quản trị thay `X-Admin-Key`.
- Handler item game khác — thêm khi tính năng item của service đó được làm.
- **Hòm thư** (phase sau, `plexo-notification-service`): thông báo đổi thành `<code> - <title> đã được phát đến bạn, vui lòng kiểm tra hòm thư`; mỗi phần quà trao xong gửi một thư (cùng `title`, kèm mô tả phần quà và app). Ghi ở [Phase 2](../../task-phases/legacy/ph-02/plan.md) mục 5.
- Giftcode chỉ dành cho một nhóm người dùng; nhập giftcode ở FE khác ngoài `plexo-main-ui`; tải ảnh đại diện (menu avatar).

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2026-12-16 | PH-02 | (Checkpoint 1) chốt toàn bộ nội dung trên; chưa triển khai (M1). | 2026-12-16 |
| 2026-12-16 | PH-02/M1 | triển khai `plexo-gift-service`; làm rõ thứ tự kiểm tra (lượt nhập đang trao dở được gọi tiếp trước khi xét hạn / lượt), lỗi 4xx của handler, nhập đồng thời, lỗi quản trị gọi lại. | 2026-12-16 |
| 2026-12-17 | PH-02/M1 | giftcode đổi `description` → `title`, mỗi phần quà có `description`; nhập thành công và đang trao quà hiện cùng thông báo `<code> - <title> đã được phát đến bạn!`; hòm thư để phase sau. | 2026-12-17 |
| 2026-12-17 | PH-02/M1 | FE — hộp thoại nhập giftcode mở từ menu avatar ở `plexo-main-ui`. | 2026-12-17 |
| 2026-12-20 | PH-02/M6 | thêm handler `caro.ticket` (vé điểm Caro, [0011](SPEC-0011-caro-tickets.md)) trong `seed.handlers`. | 2026-12-20 |
| 2026-12-21 | PH-02 | quy ước mỗi handler một API nội bộ `…/internal/v1/gift-parts/<loại>`; `wallet.coin` đổi từ `/wallet/internal/v1/gift-parts` sang `…/gift-parts/coin`, `caro.ticket` từ `/caro-game/internal/v1/gift-parts` sang `…/gift-parts/ticket`. | 2026-12-21 |
| 2026-12-22 | PH-02 | (kiểm thử toàn hệ thống) **mỗi người nhập một code một lần** — đã có lượt nhập thì nhập lại báo `GIFT_CODE_ALREADY_REDEEMED`, không gọi tiếp phần quà còn thiếu (hệ thống tự gọi lại / quản trị xử lý); chỉ request tới đúng lúc lượt nhập đang được trao mới nhận thông báo đã phát quà (đúng yêu cầu [Phase 2 mục 2.2](../../task-phases/legacy/ph-02/plan.md#22-giftcode-plexo-gift-service)). | 2026-12-22 |
| 2026-12-28 | D-060 | Chuyển sang khuôn charter-kit; contract hiện hành tách sang docs/contracts/ | 2026-12-28 |
