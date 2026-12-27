# PHASE 2 — Checkpoint 1: thiết kế M1 (Plexo Coin + giftcode)

> Trạng thái: **đã duyệt** (2026-12-16) — tiếp theo: triển khai M1 theo mục 7. Yêu cầu: [`Phase 2.md`](plan.md) mục 2.1, 2.2.
> Nghiệp vụ: [spec 0007 Plexo Coin và ví](../../../docs/specs/SPEC-0007-plexo-coin-wallet.md), [spec 0008 Giftcode](../../../docs/specs/SPEC-0008-giftcode.md) (đã chốt). Giao diện: [prototype ví](../../../docs/prototypes/SPEC-0007-plexo-coin-wallet/wallet.html), [prototype nhập giftcode](../../../docs/prototypes/SPEC-0008-giftcode/redeem.html) (đã chốt).
> File này chỉ ghi phần kỹ thuật; quy tắc nghiệp vụ ở spec.

## Kết quả duyệt lần 1

| # | Điểm | Kết quả |
|---|---|---|
| 1 | API nội bộ: port 8080 không qua Traefik + khóa theo cặp service | Duyệt |
| 2 | Địa chỉ / khóa handler giftcode | **Đổi**: quản lý trong database (mục 4) |
| 3 | Ván cược giữ quá 24 giờ thì ví tự hoàn tiền | Duyệt |
| 4 | Chống dò giftcode 10 lần sai / 10 phút | Duyệt |
| 5 | Trang ví `/wallet` | Duyệt, cùng layout trang chính hiện tại; **nhập giftcode chuyển sang menu avatar** |
| 6 | Header màn hẹp gom ngôn ngữ / giao diện vào nút cài đặt | Duyệt |

Thay đổi khác: giao dịch ghi **ứng dụng** + loại giao dịch mở rộng được (spec 0007); một giftcode **nhiều phần quà / nhiều handler**, sau khi nhập **chỉ hiện mô tả** (spec 0008); số dư trên header game **chỉ để xem**, mỗi FE tự trình bày theo bản sắc riêng.

---

## 1. Thành phần

| | `plexo-wallet-service` | `plexo-gift-service` |
|---|---|---|
| Route public | `api-plexo[-dev].thanhldt.site/wallet/v1` | `api-plexo[-dev].thanhldt.site/gift/v1` |
| API nội bộ | `http://plexo-wallet-service:8080/wallet/internal/v1` | — (chỉ gọi đi) |
| Local | `:8004` (public), `:8104` (nội bộ) | `:8005` |
| Postgres | `plexo_wallet` / `user_plexo_wallet` | `plexo_gift` / `user_plexo_gift` |
| Redis | Không dùng | `gift:` (đếm lần nhập sai) |
| Gọi tới | `plexo-admin-service` (verify phiên) | `plexo-admin-service` (verify), handler của các service (nội bộ) |

```
 plexo-main-ui ──(cookie)──▶ /wallet/v1 (ví, giao dịch)          /gift/v1 (nhập code) ◀──(cookie)── plexo-main-ui
                               plexo-wallet-service ◀──:8080 nội bộ + X-Internal-Key── plexo-gift-service ──▶ handler service khác (sau này)
                                       ▲
                   service game (M4) ──┘ :8080 nội bộ + X-Internal-Key (giữ / chia / hủy cược)
```

## 2. API nội bộ giữa các service (đã duyệt)

- Service có API nội bộ mở thêm HTTP server thứ hai ở port **8080** trong container (base path `/<service>/internal`), **không có label Traefik**. Hai `httpserver.Server` của `plexo-common-go` chạy chung `runner.Run`.
- Header `X-Internal-Key`; bên nhận cấu hình `internal.api_keys` = `{tên bên gọi: khóa}`, so khớp hằng thời gian, log ghi tên bên gọi. Mỗi cặp (gọi → nhận) một khóa, sinh bằng `setup-stack.sh` (placeholder `shared.service.internal.<bên gọi>.<bên nhận>.api_key`, `gen`).
- **`plexo-common-go`** (tag `v0.MINOR` mới): `auth.RequireInternalKey(keys)` (lỗi `AUTH_INVALID_INTERNAL_KEY` 403); `clients/wallet` (giữ / chia / hủy cược) cho service game.
- Ghi quy ước vào `architecture.md` phần B (mục 9 port, mục 12 xác thực) khi làm.

## 3. `plexo-wallet-service`

### Dữ liệu (Postgres `plexo_wallet`)

| Bảng | Cột chính | Ghi chú |
|---|---|---|
| `accounts` | `user_uuid` (PK), `balance` bigint, `held` bigint, `created_at`, `updated_at` | `CHECK (balance >= 0 AND held >= 0)`; tạo khi lần đầu được dùng tới |
| `transactions` | `uuid`, `user_uuid`, `app` (`plexo`, `caro`…), `type`, `amount` (có dấu), `balance_after`, `ref_type` (`gift_part` / `bet`…), `ref_id`, `details` jsonb (chi tiết giao dịch, định dạng bên dưới), `created_at` | Index `(user_uuid, created_at desc)`; unique `(type, ref_type, ref_id, user_uuid)` chống ghi hai lần. `type` / `app` là text, kiểm tra theo danh sách trong code (thêm loại không cần migration) |
| `bets` | `uuid`, `reference` (unique, ví dụ `caro:match:<uuid>`), `app`, `stake`, `status` (`held` / `settled` / `cancelled` / `expired`), `details` jsonb, `payouts` jsonb, `created_at`, `closed_at` | Khoản đang giữ = `bet_entries` của bet `held`; chi tiết lấy từ `bets.details` |
| `bet_entries` | `bet_uuid`, `user_uuid`, `stake` | PK `(bet_uuid, user_uuid)` |

- Mọi thao tác đổi số dư: **một transaction Postgres**, khóa các dòng `accounts` bằng `SELECT … FOR UPDATE` theo thứ tự `user_uuid`, rồi ghi `transactions`.
- Gọi lại cùng thao tác → tìm theo `reference` / unique của `transactions` → trả kết quả cũ.
- Job mỗi 10 phút: `bets` `held` quá 24 giờ → `expired`, hoàn tiền (`bet_refund`).
- Mô tả hiển thị của giao dịch dựng ở FE từ `app` + `type` (i18n); phần chi tiết hiển thị nguyên theo `details`.
- **Định dạng `details`** (service phát sinh gửi, ví kiểm tra cấu trúc rồi lưu nguyên, tối đa 8 KB):
  ```json
  {
    "fields": [
      {"key": "match", "label": {"vi": "Mã trận", "en": "Match ID"}, "value": "01a273c8-…", "href": "/games/caro/history/01a273c8-…"},
      {"key": "mode", "label": {"vi": "Chế độ", "en": "Mode"}, "value": {"vi": "Online", "en": "Online"}}
    ],
    "items": [
      {"name": {"vi": "Kiếm gỗ", "en": "Wooden sword"}, "quantity": 1, "amount": 120}
    ]
  }
  ```
  `value` là chuỗi hoặc chuỗi theo ngôn ngữ; `href` là đường dẫn tương đối trên domain FE (không nhận URL ngoài); `items` tùy chọn (Marketplace). Không chứa tên / username người chơi khác.
- `bet_hold` lưu `details` của bet; `bet_payout` / `bet_refund` dùng lại `details` của bet, thêm trường kết quả nếu service game gửi lúc chia (`settle.details`, gộp theo `key`). Giftcode: `details` = trường *Giftcode* (mã code).

### API

| Method | Path | Auth | Mô tả |
|---|---|---|---|
| GET | `/wallet/v1/me` | Session | `{balance, held}` |
| GET | `/wallet/v1/me/holds` | Session | Các khoản đang giữ: `{app, reference, stake, held_at, details}` |
| GET | `/wallet/v1/me/transactions?page=&page_size=` | Session | Giao dịch, mới nhất trước (không kèm `details`) |
| GET | `/wallet/v1/me/transactions/{uuid}` | Session | Một giao dịch kèm `details`; không phải của mình → 404 `WALLET_TRANSACTION_NOT_FOUND` |
| POST | `/wallet/internal/v1/bets` | Internal | `{reference, app, stake, user_uuids[], details}` → giữ cược; thiếu tiền → 409 kèm `user_uuids` thiếu |
| POST | `/wallet/internal/v1/bets/{reference}/settle` | Internal | `{payouts: {user_uuid: amount}, details?}` |
| POST | `/wallet/internal/v1/bets/{reference}/cancel` | Internal | Hoàn tiền đang giữ |
| POST | `/wallet/internal/v1/gift-parts` | Internal | Handler `wallet.coin` theo hợp đồng chung (mục 4) — **Cập nhật** 2026-12-21: `/wallet/internal/v1/gift-parts/coin` |

## 4. `plexo-gift-service`

### Dữ liệu (Postgres `plexo_gift`)

Ứng với ví dụ của bạn: `code_redeem_handlers` → `gift_handlers`, `code_redeems` → `gift_codes`, `code_redeem_details` → `gift_code_parts`; thêm 2 bảng ghi lượt nhập.

| Bảng | Cột chính | Ghi chú |
|---|---|---|
| `gift_handlers` | `uuid`, `code` (unique, ví dụ `wallet.coin`), `service`, `url`, `api_key_encrypted`, `timeout_ms`, `payload_schema` jsonb, `name` jsonb, `description` jsonb, `is_active`, thời gian | Handler: gọi đâu, bằng khóa nào, dữ liệu quà dạng gì |
| `gift_codes` | `uuid`, `code` (unique, chữ hoa), `description` jsonb, `max_redemptions` (null = không giới hạn), `redeemed_count`, `expires_at` (null), `is_active`, thời gian | Thông tin tổng quan |
| `gift_code_parts` | `uuid`, `code_uuid`, `handler_uuid`, `payload` jsonb, `sort_order` | Từng phần quà = phần của **một service**; `payload` có thể chứa nhiều item (service tự định nghĩa); unique `(code_uuid, handler_uuid)` |
| `gift_redemptions` | `uuid`, `code_uuid`, `user_uuid`, `status` (`processing` / `succeeded` / `failed`), `created_at`, `completed_at` | Unique `(code_uuid, user_uuid)` |
| `gift_redemption_parts` | `redemption_uuid`, `code_part_uuid`, `handler_uuid`, `payload` jsonb (chụp lại lúc nhập), `status` (`pending` / `succeeded` / `failed`), `attempts`, `last_error`, `result` jsonb, `next_attempt_at`, `succeeded_at` | PK `(redemption_uuid, code_part_uuid)` — kết quả **theo phần quà** (một lần gọi handler cho cả phần), không theo từng item |

- **Khóa handler lưu mã hóa** (AES-256-GCM, thư viện chuẩn Go) bằng khóa chủ `security.handler_key_secret` trong config (placeholder `gen:32`); API không bao giờ trả khóa. Lộ database mà không có config thì không đọc được khóa.
- **Khởi tạo theo môi trường**: config `seed.handlers` (như `seed.dev_users` của admin-service) khai báo handler mặc định — lúc khởi động tạo nếu chưa có và cập nhật `url` / khóa theo config. Phase 2 seed `wallet.coin` → `http://plexo-wallet-service:8080/wallet/internal/v1/gift-parts` (local `http://localhost:8104/…`), khóa = khóa nội bộ `gift → wallet` do `setup-stack.sh` sinh. Handler khác thêm / sửa bằng API quản trị; mọi thứ được quản lý trong database.
- `payload_schema`: JSON Schema đơn giản, kiểm tra bằng validator có sẵn của Huma (không thêm thư viện).

### Nhập code

1. Chuẩn hóa code; kiểm tra giới hạn nhập sai (Redis `gift:attempts:<user_uuid>`, `INCR` + TTL 10 phút khi lỗi).
2. Đã có lượt nhập của người này: `succeeded` → `GIFT_CODE_ALREADY_REDEEMED`; `processing` → gọi tiếp phần còn `pending` (bước 4). *(Đổi 2026-12-22: mọi lượt nhập đã có → `GIFT_CODE_ALREADY_REDEEMED`, trừ lượt nhập đang được trao → 202; không gọi tiếp — [Phase 2](plan.md), spec 0008.)*
3. Transaction: kiểm tra code + mọi handler đang bật, hạn; `UPDATE gift_codes SET redeemed_count = redeemed_count + 1 WHERE … AND (max_redemptions IS NULL OR redeemed_count < max_redemptions)` (0 dòng → hết lượt); thêm `gift_redemptions` (`processing`) + các `gift_redemption_parts` (`pending`).
4. Gọi lần lượt các handler (ngoài transaction), mỗi phần quà ghi kết quả ngay sau khi gọi.
5. Tất cả `succeeded` → lượt nhập `succeeded`, trả mô tả. Không phần nào thành công → xóa lượt nhập, trả lại lượt (`redeemed_count − 1`), `GIFT_HANDLER_UNAVAILABLE`. Có phần thành công, phần khác lỗi tạm thời → giữ `processing`, đặt `next_attempt_at`, trả `GIFT_REDEMPTION_IN_PROGRESS`. Lỗi 4xx từ handler → phần quà `failed`, lượt nhập `failed`.
6. **Job gọi lại** mỗi phút: phần quà `pending` có `next_attempt_at` tới hạn (tối đa 24 giờ từ lúc nhập, rồi `failed`).

**Hợp đồng handler**: `POST <url>` + `X-Internal-Key`, body `{redemption_uuid, part_uuid, user_uuid, code, payload}` → `200 {result}` (JSON tùy ý); 4xx = dữ liệu sai, không gọi lại; khác = gọi lại. Handler chống xử lý hai lần theo `(redemption_uuid, part_uuid)` (ở ví: unique `transactions` với `ref_type = gift_part`, `ref_id = part_uuid`).

### API

| Method | Path | Auth | Mô tả |
|---|---|---|---|
| POST | `/gift/v1/redemptions` | Session | `{code}` → `200 {code, description}` hoặc `202 GIFT_REDEMPTION_IN_PROGRESS` |
| GET / POST / PATCH | `/gift/v1/handlers[/{uuid}]` | AdminKey | Handler (`api_key` chỉ ghi, không đọc) |
| GET / POST / PATCH | `/gift/v1/codes[/{uuid}]` | AdminKey | Giftcode kèm `parts` (POST hỗ trợ `quantity`) |
| GET | `/gift/v1/codes/{uuid}/redemptions` | AdminKey | Lượt nhập + trạng thái từng phần quà |
| POST | `/gift/v1/redemptions/{uuid}/retry` | AdminKey | Gọi lại phần quà lỗi của một lượt nhập |

## 5. FE

**`plexo-main-ui`** (cùng layout trang chính hiện tại; layout trang chính bàn sau Cờ tỷ phú):
- Header: số dư (bấm → `/wallet`); **avatar mở menu tài khoản**: tên + username, *Nhập giftcode*, *Đăng xuất* (nút đăng xuất riêng trên header bỏ đi; sau này thêm tải ảnh đại diện); màn hẹp gom ngôn ngữ / giao diện vào nút cài đặt.
- Trang `/wallet` (route group `(dashboard)`): số dư, đang giữ, lịch sử giao dịch phân trang. Không có nút nhập giftcode.
- Hộp thoại nhập giftcode: thành công chỉ hiện mô tả; `202` hiện *Đang trao quà, vui lòng đợi*. Thành công / đang trao → invalidate `["wallet", "me"]`.
- Thêm: `features/wallet`, `features/giftcode`; organism `Modal`, `DropdownMenu` (menu avatar), `WalletBalance`; biến `NEXT_PUBLIC_WALLET_API_URL`, `NEXT_PUBLIC_GIFT_API_URL`.

**`plexo-caro-game-ui`**: số dư trên header hiện tại, **chỉ để xem** (không link); header Caro làm lại ở M2 theo bản sắc riêng. Biến `NEXT_PUBLIC_WALLET_API_URL`.

Biến mới thêm vào `.env.example`, `ui/.env.<env>.example`, Variables `DEV_` / `PROD_` của repo GitHub.

## 6. Hạ tầng (repo `plexo`)

- `infrastructure/postgres/init-database-with-account.sql.example`: user + database `plexo_wallet`, `plexo_gift`.
- `scripts/placeholders.reqvar`: mật khẩu Postgres 2 service; `auth.admin_api_key` của gift-service; khóa nội bộ `gift → wallet` (dùng ở `internal.api_keys` của wallet và `seed.handlers` của gift); `security.handler_key_secret` của gift-service.
- `service/docker-compose.yaml`: 2 khối service (Traefik `PathPrefix(/wallet)`, `PathPrefix(/gift)` → port 8000; port 8080 không có label); `service/.env.<env>.example`: `PLEXO_WALLET_SERVICE_IMAGE_TAG`, `PLEXO_GIFT_SERVICE_IMAGE_TAG`.
- `service/<repo>/config/config.json.<env>.example` cho 2 service.
- `scripts/setup-stack.sh`: kiểm tra theo `CLAUDE.md` mục 5; chạy lại stack local từ đầu.
- Tài liệu: `architecture.md`, `docs/repositories/plexo-wallet-service.md`, `plexo-gift-service.md`, `development.md`, `deployment.md` nếu có bước mới.

**Việc bạn tự làm**: tạo repo GitHub `thanhldt-plexo/plexo-wallet-service`, `plexo-gift-service` (secrets / variables như repo BE hiện có, GitHub App đọc `plexo-common-go`), repo Docker Hub; Variables FE mới; trên server chạy lại `setup-stack.sh` + `setup.sh` theo `CLAUDE.md` mục 7.

## 7. Thứ tự làm sau khi duyệt

1. `plexo-common-go`: `RequireInternalKey`, `clients/wallet` + test → tag.
2. `plexo-wallet-service` (khung từ `plexo-notification-service`) → test nghiệp vụ (giữ / chia / hủy, chống lặp, thiếu tiền, quá hạn, handler giftcode).
3. `plexo-gift-service` → test (nhiều phần quà, một phần lỗi, gọi lại, hết lượt, hết hạn, đã nhập, chống dò, mã hóa khóa).
4. Hạ tầng repo `plexo` + chạy stack local từ đầu.
5. `plexo-main-ui`, `plexo-caro-game-ui`.
6. Kiểm tra toàn luồng ở local; cập nhật tài liệu; ghi *Lịch sử* spec 0007 / 0008 (đã triển khai), đối chiếu prototype với UI thật.

## 8. Kết quả duyệt lần 2

| # | Điểm | Kết quả |
|---|---|---|
| 1 | Cấu trúc bảng giftcode | Duyệt; làm rõ **phần quà = phần của một service** (payload chứa nhiều item), kết quả ghi theo phần quà → đổi tên `gift_code_parts`, `gift_redemption_parts` |
| 2 | Khóa handler mã hóa trong database, handler mặc định seed từ config | Duyệt |
| 3 | Phần quà lỗi khi phần khác đã trao: tự gọi lại mỗi phút, tối đa 24 giờ | Duyệt |
| 4 | Menu avatar | **Đổi**: đăng xuất đưa vào menu avatar (bỏ nút riêng trên header `plexo-main-ui`) |

Bổ sung sau khi duyệt (người dùng xem prototype, 2026-12-16): trang ví có hai thẻ **Số dư khả dụng** → *Lịch sử giao dịch* / **Số tiền hệ thống đang giữ** → *Các khoản hệ thống đang giữ*; menu avatar / bảng cài đặt mở ngay dưới nút bấm; lịch sử **không ghi tên đối thủ**; thêm **chi tiết giao dịch** (`details` jsonb, hộp thoại chi tiết) — spec 0007, mục 3 và 4 ở trên.

Vé điểm Caro: thêm thành **M6** cuối Phase 2 (có thể chuyển sang Phase 3) — `Phase 2.md` mục 2.7.
