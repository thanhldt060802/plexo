# plexo-wallet-service

**BE (Go)** · module `plexo-wallet-service` · route `api-plexo.thanhldt.site/wallet` (local `http://localhost:8004/wallet`) · OpenAPI `/wallet/docs` · API nội bộ port 8080 trong container (local `http://localhost:8104/wallet/internal`, OpenAPI `/wallet/internal/docs`)

Quy ước chung: [`architecture.md` → B](../architecture.md#b-quy-ước). Tài liệu này chỉ nêu phần riêng của repo.

Ví Plexo Coin (PXC) dùng chung toàn hệ thống: số dư, lịch sử giao dịch, giữ / chia / hủy tiền cược cho service game, trao phần quà PXC của giftcode. Nghiệp vụ: [Plexo Coin và ví](../specs/SPEC-0007-plexo-coin-wallet.md).

API, event, mã lỗi: [`contracts/plexo-wallet-service.md`](../contracts/plexo-wallet-service.md) [RP-3b].

## Cấu trúc

### Luồng vận hành

- **Một transaction Postgres mỗi thao tác đổi số dư**: tạo ví còn thiếu rồi khóa các ví `SELECT … FOR UPDATE` theo thứ tự `user_uuid` (tránh deadlock), kiểm tra, ghi `accounts` + `transactions` (+ `bets`). Ràng buộc `CHECK (balance >= 0 AND held >= 0)` chặn số dư âm ở tầng database.
- **Chống ghi hai lần**: unique `bets.reference` và `transactions (type, ref_type, ref_id, account_uuid)`; hai lệnh trùng chạy đồng thời → lệnh sau gặp unique, đọc lại và trả kết quả của lệnh trước.
- **Giao dịch**: `bet_hold` (−stake mỗi người), `bet_payout` (+payout, mỗi người nhận > 0 — thắng, hòa, chia theo hạng; người nhận 0 không có giao dịch vì số dư khả dụng không đổi), `bet_refund` (+stake khi hủy / quá hạn), `gift_redeem` (`app = plexo`). `ref_type` / `ref_id`: `bet` + uuid ván, `gift_part` + `part_uuid`.
- **Job hoàn cược quá hạn** (`BetExpirer`, chạy cùng hai HTTP server trong `runner.Run`): mỗi `wallet.expire_interval` tìm tối đa 100 ván `held` tạo trước `now − wallet.bet_ttl` → hoàn tiền, trạng thái `expired`.
- **Chi tiết giao dịch** (`details`): bắt buộc khi giữ cược (ít nhất một trường; giftcode ví tự ghi trường *Giftcode*), kiểm tra rồi lưu nguyên — tối đa 8 KB, 20 trường, 50 item; trường cần `key`, `label`, `value`; `href` chỉ là đường dẫn tương đối bắt đầu bằng `/`. `bet_payout` / `bet_refund` dùng chi tiết của ván (đã gộp chi tiết lúc chia).

```
internal/model/            account.go, transaction.go (app, loại, ref), bet.go (bet, entry, hold)
internal/dto/              wallet.go (API công khai), internal.go (input / output API nội bộ, body từ plexo-common-go)
internal/service/          wallet (xem ví), bet (giữ / chia / hủy / quá hạn), gift (handler wallet.coin), details.go (kiểm tra / gộp chi tiết),
                           expirer.go (job), errors.go + test với store giả (fake_test.go)
internal/repository/       istore (Store + RunInTx), iaccount, itransaction, ibet · db/ (store, account, transaction, bet)
internal/api/v1/           wallet.go (/me…)
internal/api/internalv1/   balance.go, bet.go, gift.go (API nội bộ, RequireInternalKey)
```

## Bảng dữ liệu

Postgres `plexo_wallet` (user `user_plexo_wallet`), không dùng Redis:

| Bảng | Cột chính |
|---|---|
| `accounts` | `uuid` (PK), `user_uuid` (unique — liên kết User), `balance`, `held`, `created_at`, `updated_at` |
| `transactions` | `uuid`, `account_uuid` → `accounts.uuid`, `app`, `type`, `amount` (có dấu), `balance_after`, `ref_type`, `ref_id`, `details` jsonb, `created_at` — index `(account_uuid, created_at DESC)`, unique `(type, ref_type, ref_id, account_uuid)` |
| `bets` | `uuid`, `reference` (unique), `app`, `stake`, `status` (`held` / `settled` / `cancelled` / `expired`), `details` jsonb, `created_at`, `closed_at` |
| `bet_entries` | `bet_uuid`, `account_uuid` → `accounts.uuid`, `stake` (tiền cược), `payout` (số nhận về khi chốt, `NULL` = chưa chốt, `>= 0`, có thể lớn hơn `stake`; tổng `payout` của ván = tổng `stake`) — PK `bet_uuid, account_uuid` |

`app` / `type` là text, kiểm tra theo danh sách trong code (`model.Apps`, hằng `Tx*`) — thêm ứng dụng / loại không cần migration.

## Cấu hình

| Khóa | Ý nghĩa |
|---|---|
| `http.*` | API công khai (local 8004, container 8000), `base_path` `/wallet` |
| `internal_http.*` | API nội bộ (local 8104, container 8080), `base_path` `/wallet/internal`, không có CORS |
| `database.*` | Postgres bằng user riêng của service |
| `auth.cookie_name` | Khớp cookie phiên của môi trường |
| `internal.api_keys` | `{tên bên gọi: khóa}` — Phase 2: `gift` (placeholder `shared.service.internal.gift.wallet.api_key`), `caro` (placeholder `shared.service.internal.caro.wallet.api_key`, M4) |
| `services.admin.*` | Verify phiên qua `plexo-admin-service` |
| `wallet.bet_ttl`, `wallet.expire_interval` | Ván giữ quá hạn (24h) và chu kỳ job (10m) |

## Quy ước code

Theo quy ước chung ở [`architecture.md` mục 13](../architecture.md#13-backend-go); repo không có quy ước riêng.
