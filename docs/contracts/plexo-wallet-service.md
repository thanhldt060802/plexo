# plexo-wallet-service — Contract

<!-- Nơi duy nhất định nghĩa chi tiết endpoint / event của service: request, response, trường, mã lỗi [RS-6a].
     Cột Dùng ở liệt kê các SPEC dùng endpoint / event; đọc trước khi sửa [RS-6b]. Không có trạng thái, chỉ nội dung đã chốt [DC-1a].
     Mục API chuyển từ docs/repositories/; mục SPEC-<NNNN> tách nguyên văn từ spec khi chuyển sang kit (D-060).
     Ở mục SPEC-<NNNN>, cột Dùng ở ghi spec gốc; spec mở rộng message / trường ghi ở mục của spec đó. -->

## API

**Công khai** (qua Traefik) — cần đăng nhập (cookie phiên hoặc Bearer, verify qua `plexo-admin-service`):

| Endpoint | Mô tả | Dùng ở |
|---|---|---|
| `GET /wallet/v1/me` | `{balance, held}` — số dư khả dụng, tổng đang giữ (chưa có ví → 0) | SPEC-0007 |
| `GET /wallet/v1/me/holds` | Các khoản đang giữ: `{app, reference, stake, held_at, details}`, mới nhất trước | SPEC-0007 |
| `GET /wallet/v1/me/transactions?page&page_size` | Lịch sử giao dịch (mới nhất trước, không kèm `details`): `{uuid, app, type, amount, balance_after, created_at}` | SPEC-0007 |
| `GET /wallet/v1/me/transactions/{uuid}` | Một giao dịch kèm `details`; không phải của mình → 404 `WALLET_TRANSACTION_NOT_FOUND` | SPEC-0007 |

**Nội bộ** (port 8080, không có label Traefik) — header `X-Internal-Key`, khóa theo bên gọi ở `internal.api_keys`:

| Endpoint | Bên gọi | Mô tả | Dùng ở |
|---|---|---|---|
| `POST /wallet/internal/v1/balances` | Service game | Số dư khả dụng của nhiều User (`walletdto.BalancesRequest`, 1 – 100 UUID) → `{items: [{user_uuid, balance}]}` theo thứ tự gửi; User chưa có ví → 0 (không tạo ví) | SPEC-0009 |
| `POST /wallet/internal/v1/bets` | Service game | Giữ cược mọi người chơi trong một thao tác (`walletdto.HoldBetRequest`). Thiếu tiền → 409 `WALLET_INSUFFICIENT_BALANCE`, User thiếu ở `errors[].value`. Cùng `reference` khác tham số → 409 `CONFLICT` | SPEC-0009, SPEC-0007 |
| `POST /wallet/internal/v1/bets/{reference}/settle` | Service game | Chia tiền (`walletdto.SettleBetRequest`): tổng `payouts` = tổng đang giữ, người không có trong `payouts` nhận 0; `details` gộp vào chi tiết của ván theo `key` | SPEC-0009, SPEC-0007 |
| `POST /wallet/internal/v1/bets/{reference}/cancel` | Service game | Hoàn đủ tiền đang giữ | SPEC-0009, SPEC-0007 |
| `POST /wallet/internal/v1/gift-parts/coin` | `plexo-gift-service` | Handler giftcode `wallet.coin` theo hợp đồng `giftdto.HandlerRequest`, payload `{"amount": <PXC>}` (1 – 1.000.000.000) → `{result: {transaction_uuid, amount, balance_after}}` | SPEC-0008, SPEC-0007 |

Kiểu request / response và mã lỗi dùng chung với bên gọi: `plexo-common-go/services/wallet/{dto,service}`, `services/gift/dto`; service game gọi qua `plexo-common-go/clients/wallet`.

Gọi lại cùng thao tác trả kết quả cũ: giữ cùng `reference` + cùng tham số; chia lại cùng `payouts`; hủy lại; trao lại cùng `part_uuid`. Ván đã đóng nhận thao tác khác → 409 `WALLET_BET_CLOSED`.

## SPEC-0007

Tách từ [SPEC-0007](../specs/SPEC-0007-plexo-coin-wallet.md) khi chuyển sang kit (D-060).

### API (mức luồng)

| Ai gọi | Thao tác | Ghi chú | Dùng ở |
|---|---|---|---|
| Người dùng | Xem ví (số dư, đang giữ) | Cần đăng nhập | SPEC-0007 |
| Người dùng | Các khoản đang giữ | Cần đăng nhập | SPEC-0007 |
| Người dùng | Lịch sử giao dịch (phân trang), chi tiết một giao dịch | Cần đăng nhập; chỉ xem giao dịch của mình (giao dịch người khác → `WALLET_TRANSACTION_NOT_FOUND`) | SPEC-0007 |
| Service game | Đọc số dư của nhiều User | API nội bộ; kiểm tra mức cược trước khi giữ ([Caro: cược](../specs/SPEC-0009-caro-betting.md)) | SPEC-0007 |
| Service game | Giữ cược / chia / hủy | API nội bộ, không ra Internet | SPEC-0007 |
| `plexo-gift-service` | Cộng coin cho một lượt nhập giftcode | API nội bộ | SPEC-0007 |

Đường dẫn, request / response cụ thể: tài liệu repo `plexo-wallet-service`.

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `WALLET_INSUFFICIENT_BALANCE` (409) | Giữ cược khi có người không đủ số dư khả dụng (kèm danh sách User thiếu) | SPEC-0007 |
| `WALLET_BET_NOT_FOUND` (404) | Chia / hủy ván cược không tồn tại | SPEC-0007 |
| `WALLET_BET_CLOSED` (409) | Chia / hủy ván cược đã được chia hoặc đã tự hủy do quá hạn, với kết quả khác lần trước | SPEC-0007 |
| `WALLET_TRANSACTION_NOT_FOUND` (404) | Giao dịch không tồn tại hoặc không phải của mình | SPEC-0007 |
| `WALLET_INVALID_PAYOUT` (422) | Tổng chia khác tổng đang giữ, chia cho người không thuộc ván, số âm | SPEC-0007 |
| `AUTH_UNAUTHENTICATED` (401) | Xem ví khi chưa đăng nhập | SPEC-0007 |
| `AUTH_INVALID_INTERNAL_KEY` (403) | Gọi API nội bộ sai / thiếu khóa | SPEC-0007 |
| `VALIDATION_FAILED` (422) | Sai định dạng | SPEC-0007 |
