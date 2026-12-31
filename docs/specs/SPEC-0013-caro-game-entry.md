# SPEC-0013 — Caro: vào game và khởi tạo người chơi

| | |
|---|---|
| **Vấn đề** | Dữ liệu game của một User (người chơi Caro) được tạo lần đầu khi vào game. Spec này bảo đảm: khởi tạo không để lại dữ liệu dở, và **khởi tạo / đọc dữ liệu người chơi thất bại thì không vào được game** — người dùng thấy màn *Không vào được game* và thử lại được. |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2027-01-01 · REQ-0002 |
| **Duyệt** | 2027-01-01 · REQ-0002 — chủ dự án duyệt cổng vào game (chỉ vào khi /me và session.ready thành công) và prototype |
| **Cập nhật** | 2027-01-01 · REQ-0002 — Sửa theo góp ý duyệt: không tự thử lại, màn khởi động chờ cả session.ready, màn chắn toàn màn hình phủ trên |
| **Triển khai ở** | — |
| **Repo** | `plexo-caro-game-ui` (màn khởi động, cổng vào game), `plexo-caro-game-service` (giữ nguyên hành vi đã rà soát, bổ sung test) |
| **Liên quan** | Prototype: [Màn khởi động](../prototypes/SPEC-0013-caro-game-entry/boot.html) · [SPEC-0004](SPEC-0004-caro-matchmaking.md#thuật-ngữ) (Player) · [SPEC-0012](SPEC-0012-caro-game-ui.md) (khung ngang) · [SPEC-0001](SPEC-0001-account-and-session.md) · Contract: [`plexo-caro-game-service`](../contracts/plexo-caro-game-service.md) |

## Bối cảnh

Điều kiện: đã đăng nhập ([0001](SPEC-0001-account-and-session.md)).

Chủ dự án giữ cách **khởi tạo lười** (dữ liệu game tạo khi vào game lần đầu, không tạo lúc đăng ký). Ví Plexo Coin chuyển sang tạo qua message queue ở phase sau (Backlog), không thuộc spec này.

**Rà soát luồng hiện tại** (code `plexo-caro-game-service`, `plexo-caro-game-ui`, 2027-01-01):

| Đường vào | Hành vi hiện tại | Đánh giá |
|---|---|---|
| Đăng ký tài khoản ([0001](SPEC-0001-account-and-session.md)) | Chỉ tạo User ở `plexo-admin-service`; không tạo dữ liệu game | Đúng thiết kế lười |
| `GET /me` | Tạo Player nếu chưa có (một lệnh chèn bỏ qua khi trùng `user_uuid`, rồi đọc lại) → thống kê → điểm mùa; bước nào lỗi → trả lỗi 5xx, không trả dữ liệu | Đạt: khởi tạo nguyên tử, gọi lại an toàn |
| Mở bất kỳ route Caro | Layout gọi `GET /me` phía server trước khi dựng màn; 401 → đăng nhập; lỗi khác → trang lỗi chung *Đã có lỗi xảy ra* + *Thử lại* | Chặn được việc vào game. Thiếu: màn riêng nói rõ không vào được game, lối *Về trang chủ Plexo*; nút *Thử lại* của trang lỗi chỉ dựng lại phía trình duyệt, chưa chắc gọi lại `GET /me` — phải kiểm khi triển khai |
| Kết nối WebSocket | Tạo / đọc Player trước khi nâng cấp kết nối; lỗi → trả HTTP lỗi, không mở kết nối; client tự kết nối lại | Đạt |
| REST khác (lịch sử, xem lại, xếp hạng của mình) và bắt đầu trận | Tạo / đọc Player lại; lỗi → 5xx | Đạt |
| Handler giftcode `caro.ticket` ([0011](SPEC-0011-caro-tickets.md#nhận-vé)) | Tạo Player nếu chưa có; lỗi → handler báo lỗi, gift-service thử lại (D-019) | Đạt |
| Kho vé, điểm mùa, thống kê | Không cần bản ghi khởi tạo: chưa có dòng = 0 vé / chưa có hạng / 0 trận | Không phát sinh dữ liệu dở |

Kết luận: phía service đã bảo đảm không có Player thì không thao tác được và khởi tạo không để dữ liệu dở; phần còn thiếu nằm ở giao diện — làm trong giao diện mới ([SPEC-0012](SPEC-0012-caro-game-ui.md)).

## Thuật ngữ

- **Khởi tạo người chơi**: tạo bản ghi Player tham chiếu User ở lần đầu User dùng Caro (định nghĩa Player: [0004](SPEC-0004-caro-matchmaking.md#thuật-ngữ)).
- **Màn khởi động**: màn hiện trước mọi màn của Caro trong lúc kiểm tra dữ liệu người chơi.

## Quy tắc nghiệp vụ

### Dữ liệu khởi tạo

- Dữ liệu khởi tạo của Caro chỉ gồm **một bản ghi Player** (`user_uuid` duy nhất). Không tạo lúc đăng ký; tạo ở lần đầu một đường vào bất kỳ ở bảng trên cần tới.
- Khởi tạo **nguyên tử và gọi lại an toàn**: hoặc có đủ, hoặc không có gì; gọi lại (cùng lúc nhiều tab / nhiều request) không tạo trùng, không lỗi.
- Sau này Caro cần thêm dữ liệu khởi tạo cho người chơi (ví dụ kho đồ có sẵn vật phẩm) thì phải tạo trong **cùng thao tác** khởi tạo Player (một giao dịch), giữ hai tính chất trên.

### Cổng vào game

- Mọi route của Caro ([SPEC-0012](SPEC-0012-caro-game-ui.md#nguyên-tắc-chung)) đi qua **màn khởi động** gồm hai bước: (1) `GET /me` thành công (Player có, đọc được thống kê và điểm mùa); (2) kết nối realtime nhận được `session.ready` (để biết trận dở / phòng chờ, luật chơi — không chớp qua sảnh khi đang có trận dở). Xong cả hai mới dựng màn đích. Lúc chờ: tên game, thanh tiến trình, *Đang vào game…*. Chưa xong thì **không** hiện sảnh, thanh trên, màn đích; `GET /me` chưa thành công thì **không** mở kết nối realtime.
- `GET /me` trả 401 → chuyển sang đăng nhập với `returnTo` như hiện tại.
- Lỗi khác (5xx, mạng, quá thời gian chờ) → màn **Không vào được game**:
  - lỗi từ server: *Chưa tải được dữ liệu người chơi của bạn. Vui lòng thử lại sau ít phút.*;
  - không kết nối được máy chủ: *Không kết nối được tới máy chủ. Kiểm tra kết nối mạng và thử lại.* (chữ `errors.NETWORK_ERROR` hiện có);
  - nút **Thử lại**: gọi lại `GET /me` thật sự; trong lúc chờ nút bị vô hiệu, màn hiện *Đang vào game…*; thành công thì vào **đúng màn của đường dẫn ban đầu** (ví dụ link xem lại trận từ ví);
  - nút **Về trang chủ Plexo**.
  - Chỉ có hai nút này; **không tự thử lại** — lỗi là hiện màn này ngay, người dùng bấm *Thử lại*.
- Bước (2): trong lúc chờ hiện *Đang kết nối…*. Kết nối realtime vẫn tự kết nối lại như hiện tại (1 s, 2 s, 4 s… tối đa 10 s). Quá thời gian chờ mà chưa có `session.ready` (con số chốt ở checkpoint) → hiện *Đang kết nối…* + *Không kết nối được tới máy chủ. Kiểm tra kết nối mạng và thử lại.* với hai nút *Thử lại* (kết nối lại ngay) và *Về trang chủ Plexo*; kết nối được lúc nào thì vào màn đích lúc đó. Bước này không phải lỗi khởi tạo: Player đã có từ bước (1).
- Đã vào game rồi mà một API khác lỗi: báo ngay tại màn đó như hiện tại (trạng thái lỗi của từng màn), không đưa về màn khởi động.
- Màn khởi động và màn lỗi nằm trong khung ngang; chưa toàn màn hình thì màn chắn toàn màn hình phủ lên trên, các bước tải vẫn chạy bên dưới ([SPEC-0012](SPEC-0012-caro-game-ui.md#toàn-màn-hình-bắt-buộc)).

### Service

- Giữ nguyên hành vi đã rà soát ở bảng trên; không đổi API.
- Có test tự động cho: khởi tạo Player lỗi → `GET /me` trả lỗi, không trả dữ liệu; kết nối WebSocket bị từ chối khi khởi tạo Player lỗi; gọi khởi tạo đồng thời cho cùng User chỉ có một bản ghi.

## Luồng

Dùng [`GET /me`](../contracts/plexo-caro-game-service.md) và kết nối WebSocket hiện có; không thêm endpoint / event.

```mermaid
sequenceDiagram
  actor U as Người chơi
  participant UI as plexo-caro-game-ui
  participant S as plexo-caro-game-service
  participant DB as Postgres
  U->>UI: Mở /games/caro/... (từ Plexo hoặc đường dẫn)
  UI->>S: GET /me
  S->>DB: Tạo Player nếu chưa có (một lệnh, bỏ qua khi trùng) + đọc lại
  alt Thành công
    S-->>UI: 200 {user, player, stats, ranking, next_season}
    UI->>S: Mở WebSocket
    S-->>UI: session.ready {active_match_uuid, room, rules}
    UI-->>U: Màn đích (sảnh / phòng chờ / màn chơi…)
  else 401
    S-->>UI: 401
    UI-->>U: Chuyển sang đăng nhập (returnTo)
  else Lỗi khác
    S-->>UI: 5xx / lỗi mạng
    UI-->>U: Không vào được game (Thử lại · Về trang chủ Plexo)
    U->>UI: Thử lại
    UI->>S: GET /me
  end
```

## Ngoài phạm vi

- **Kiểm tra ví** khi vào game và tạo ví / người chơi qua message queue khi User đăng ký: làm cùng mục Backlog message queue ở phase sau.
- Các game khác ngoài Caro (áp dụng cùng quy tắc khi có game mới).
- Đổi cách khởi tạo sang tạo sẵn lúc đăng ký.

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | REQ-0002 | Bản đầu | |
| 2027-01-01 | REQ-0002 | Sửa theo góp ý duyệt: không tự thử lại, màn khởi động chờ cả session.ready, màn chắn toàn màn hình phủ trên | 2027-01-01 |
