# plexo-gift-service

**BE (Go)** · module `plexo-gift-service` · route `api-plexo.thanhldt.site/gift` (local `http://localhost:8005/gift`) · OpenAPI `/gift/docs`

Quy ước chung: [`architecture.md` → B](../architecture.md#b-quy-ước). Tài liệu này chỉ nêu phần riêng của repo.

## Mục đích

Giftcode dùng chung toàn hệ thống: quản trị tạo code gồm nhiều phần quà, người dùng nhập code, service gọi **handler** của từng phần quà (API nội bộ của service sở hữu quà, ví dụ `wallet.coin` → `plexo-wallet-service`). Không tự giữ quà, chỉ điều phối và ghi lại. Nghiệp vụ: [Giftcode](../specs/0008-giftcode.md).

## API

Mọi đường dẫn dưới `/gift/v1`. Người dùng cần đăng nhập (cookie phiên hoặc Bearer, verify qua `plexo-admin-service`); quản trị dùng header `X-Admin-Key` (`auth.admin_api_key`, để trống = tắt).

| Method | Path | Auth | Mô tả |
|---|---|---|---|
| POST | `/redemptions` | Session | Nhập code `{code}` (bỏ khoảng trắng, `-`, hoa thường) → `200 {status: succeeded, code, title}` hoặc `202 {status: processing, code, title}` (`GIFT_REDEMPTION_IN_PROGRESS`); cả hai FE hiện `<code> - <title> đã được phát đến bạn!`. Lỗi: spec 0008 mục 5 |
| GET / POST | `/handlers` | AdminKey | Danh sách (phân trang) / tạo handler `{code, service, url, api_key, timeout_ms?, payload_schema, name, description, is_active?}` |
| GET / PATCH | `/handlers/{uuid}` | AdminKey | Xem / sửa (chỉ field được gửi; gửi `api_key` để đổi khóa). Response **không bao giờ** có `api_key` |
| GET / POST | `/codes` | AdminKey | Danh sách (mới nhất trước) / tạo `{code?, quantity?, title, parts: [{handler, payload, description}], max_redemptions?, expires_at?, is_active?}` → `{items}` (một hoặc `quantity` code sinh ngẫu nhiên) |
| GET / PATCH | `/codes/{uuid}` | AdminKey | Xem (kèm `redeemed_count`, `parts`) / sửa `title`, `max_redemptions` (`clear_max_redemptions`), `expires_at` (`clear_expires_at`), `is_active`; phần quà không sửa |
| GET | `/codes/{uuid}/redemptions` | AdminKey | Lượt nhập của code (phân trang) kèm từng phần quà: `status`, `attempts`, `last_error`, `result`, `next_attempt_at`, `succeeded_at` |
| POST | `/redemptions/{uuid}/retry` | AdminKey | Gọi lại phần quà chưa trao của lượt nhập `failed` / `processing` (đặt lại hạn tự gọi lại 24 giờ); lượt đã đủ quà → 409 `GIFT_REDEMPTION_NOT_RETRYABLE` |

**Hợp đồng handler** (service sở hữu quà triển khai, `plexo-common-go/services/gift/dto`): `POST <url>` + `X-Internal-Key`, body `giftdto.HandlerRequest {redemption_uuid, part_uuid, user_uuid, code, payload}` → `2xx giftdto.HandlerResponse {result}`. 4xx (trừ 408 / 429) = từ chối, không gọi lại; lỗi khác / quá `timeout` = gọi lại. `part_uuid` là uuid phần quà của giftcode (giống nhau ở mọi lượt nhập) — handler chống trao hai lần theo (`part_uuid`, `user_uuid`).

## Luồng vận hành

- **Nhập code** (`RedemptionService.Redeem`): kiểm tra giới hạn nhập sai → code tồn tại, đang bật → lượt nhập sẵn có của User → `ALREADY_REDEEMED` (không gọi handler), trừ khi lượt nhập đang được trao — `processing` mà chưa phần nào được gọi (vừa tạo) hoặc đang giữ khóa `gift:lock:redemption:<uuid>` → 202 như lần nhập đầu → mọi handler đang bật → hạn → transaction: giữ lượt (`UPDATE gift_codes SET redeemed_count = redeemed_count + 1 WHERE … còn lượt`) + tạo lượt nhập `processing` và phần quà `pending` → gọi lần lượt các handler ngoài transaction, ghi kết quả từng phần ngay sau mỗi lần gọi.
- **Kết quả**: đủ quà → `succeeded`. Có phần bị từ chối (4xx) → `failed` (log ERROR, quản trị xử lý). Còn phần lỗi tạm thời: chưa phần nào trao được (ở lần nhập đầu) → xóa lượt nhập, trả lại lượt, 503 `GIFT_HANDLER_UNAVAILABLE`; đã có phần trao được → giữ `processing`, `next_attempt_at = now + gift.retry_interval`.
- **Không gọi đồng thời**: khóa Redis `gift:lock:redemption:<uuid>` (TTL = tổng timeout handler + 30s) quanh mỗi lần xử lý một lượt nhập; không giữ được khóa → trả 202. Nhập đồng thời của cùng User gặp unique `(code_uuid, user_uuid)` (hoặc hết lượt do chính lượt kia giữ) → đọc lại lượt đã có. Request nhập không bị hủy khi người dùng ngắt kết nối.
- **Job gọi lại** (`Retrier`, chạy cùng HTTP server trong `runner.Run`): mỗi `gift.retry_interval` lấy tối đa 100 lượt `processing` có phần `pending` tới hạn → gọi lại; quá `retry_until` (`gift.retry_window` từ lúc nhập) vẫn còn phần chưa trao → `failed`.
- **Chống dò code**: Redis `gift:attempts:<user_uuid>` — `INCR` khi gặp `GIFT_CODE_NOT_FOUND` / `EXPIRED` / `EXHAUSTED` / `ALREADY_REDEEMED`, TTL 10 phút đặt ở lần sai đầu (`EXPIRE NX`); đủ 10 → 429 `GIFT_TOO_MANY_ATTEMPTS` tới khi hết khung.
- **Khóa handler**: `api_key` lưu mã hóa AES-256-GCM (khóa = SHA-256 của `security.handler_key_secret`, dạng base64(nonce ‖ ciphertext)); đổi `handler_key_secret` → không giải mã được khóa cũ, phải gửi lại `api_key` (seed tự ghi lại khi khởi động).
- **Seed handler** (`seed.handlers`, mỗi lần khởi động): handler chưa có → tạo (đang bật); đã có → ghi lại `url`, `api_key`, `timeout` theo config, phần khác giữ như quản trị đã sửa. `payload_schema` trong config là **chuỗi JSON** (viper đổi key thành chữ thường).
- **`payload_schema`**: JSON Schema `type: object`, kiểm tra bằng validator của Huma lúc tạo / sửa handler và lúc tạo giftcode (không hỗ trợ `$ref`).

### Tổ chức handler (nguyên tắc)

- **Một handler = một loại quà = một API nội bộ** ở service sở hữu quà: mã `<service>.<loại>` → `POST /<base path service>/internal/v1/gift-parts/<loại>` (`wallet.coin` → `/wallet/internal/v1/gift-parts/coin`, `caro.ticket` → `/caro-game/internal/v1/gift-parts/ticket`). Cách trao quà đặc thù mới → **thêm handler mới + API mới**, không mở rộng handler cũ sang loại quà khác; API theo hợp đồng chung `giftdto.HandlerRequest` / `HandlerResponse` ([spec 0008 mục 4](../specs/0008-giftcode.md#4-hợp-đồng-handler-mức-luồng)), tự kiểm tra `payload`, chống trao hai lần theo (`part_uuid`, `user_uuid`), payload sai → 4xx.
- **Handler gắn với service của Plexo khai báo trong `seed.handlers`** (file mẫu config gift theo môi trường): URL / khóa / timeout luôn đúng môi trường, đổi bằng `setup-stack.sh` + khởi động lại gift. Handler tạo bằng API quản trị (ngoài seed) chỉ dùng tạm / thử nghiệm; đổi URL / khóa của nó bằng `PATCH /handlers/{uuid}`.
- **Seed không đụng phần nghiệp vụ** của handler đã có (`payload_schema`, `name`, `description`, `is_active`, `service`): sửa trong file mẫu không có tác dụng với handler đã có → `PATCH /handlers/{uuid}`. Bỏ handler khỏi seed không xóa / tắt nó → tắt bằng API quản trị.
- **Dữ liệu handler không đổi bằng migration** (URL khác nhau theo môi trường; migration chỉ đổi cấu trúc DB). Phần quà, lượt nhập chỉ giữ `handler_uuid`; mỗi lần trao quà đọc `url` hiện tại của handler → giftcode cũ tự theo URL mới.
- **Khi URL sai / service đích đổi đường dẫn**: handler trả 4xx (404…) → phần quà `failed`, lượt nhập *lỗi*, **giữ lượt của code**, không tự gọi lại. Xử lý: sửa URL (seed hoặc `PATCH`) → `GET /codes/{uuid}/redemptions` tìm lượt `failed` → `POST /redemptions/{uuid}/retry` (chỉ trao phần còn thiếu). Deploy đổi đường dẫn handler: deploy service đích và gift cùng lúc, tránh nhập code trong lúc chờ CD.

## Dữ liệu

Postgres `plexo_gift` (user `user_plexo_gift`); Redis prefix `gift:` (user `user_plexo` dùng chung).

| Bảng | Cột chính |
|---|---|
| `gift_handlers` | `uuid`, `code` (unique), `service`, `url`, `api_key_encrypted`, `timeout_ms`, `payload_schema` jsonb, `name` / `description` jsonb (`vi`, `en`), `is_active`, thời gian |
| `gift_codes` | `uuid`, `code` (unique, chữ hoa), `title` jsonb (`vi`, `en`), `max_redemptions` (null = không giới hạn), `redeemed_count`, `expires_at`, `is_active`, thời gian |
| `gift_code_parts` | `uuid`, `code_uuid`, `handler_uuid`, `payload` jsonb, `description` jsonb (`vi`, `en`), `sort_order` — unique `(code_uuid, handler_uuid)` |
| `gift_redemptions` | `uuid`, `code_uuid`, `user_uuid`, `status` (`processing` / `succeeded` / `failed`), `retry_until`, `created_at`, `updated_at`, `completed_at` — unique `(code_uuid, user_uuid)` |
| `gift_redemption_parts` | PK `(redemption_uuid, code_part_uuid)`, `handler_uuid`, `payload` (chụp lúc nhập), `sort_order`, `status` (`pending` / `succeeded` / `failed`), `attempts`, `last_error`, `result` jsonb, `next_attempt_at`, `succeeded_at` — index phần `pending` theo `next_attempt_at` |

## Cấu hình chính (`config.json`)

| Khóa | Ý nghĩa |
|---|---|
| `http.*` | Local 8005, container 8000, `base_path` `/gift` |
| `database.*`, `redis.*` | Postgres bằng user riêng; Redis user `user_plexo` |
| `auth.cookie_name`, `auth.admin_api_key` | Cookie phiên; khóa API quản trị (placeholder `private.service.plexo-gift-service.auth.admin_api_key`) |
| `security.handler_key_secret` | Khóa chủ mã hóa `api_key` handler (placeholder `private.service.plexo-gift-service.security.handler_key_secret`); trống → service không khởi động |
| `services.admin.*` | Verify phiên qua `plexo-admin-service` |
| `gift.retry_interval`, `gift.retry_window` | Chu kỳ job gọi lại (1m), thời gian tự gọi lại tối đa (24h) |
| `seed.handlers` | Handler mặc định: Phase 2 `wallet.coin` → `http://plexo-wallet-service:8080/wallet/internal/v1/gift-parts/coin` (local `http://localhost:8104/…`), `api_key` = khóa nội bộ `shared.service.internal.gift.wallet.api_key`; M6 `caro.ticket` → `http://plexo-caro-game-service:8080/caro-game/internal/v1/gift-parts/ticket` (local `http://localhost:8103/…`), khóa `shared.service.internal.gift.caro.api_key`, schema `{minus_50, minus_100, plus_50, plus_100}` mỗi khóa nguyên 1–100, ít nhất một khóa, không khóa lạ |

## Cấu trúc riêng

```
internal/model/            handler.go, code.go (code + phần quà), redemption.go (lượt nhập + phần quà, trạng thái)
internal/dto/              handler.go, code.go, redemption.go
internal/service/          handler (CRUD + seed), code (tạo / sinh code, kiểm tra phần quà), redemption (nhập, gọi handler, gọi lại),
                           crypto.go (AES-GCM), schema.go (payload_schema), retrier.go (job), errors.go + test với store giả (fake_test.go)
internal/repository/       istore (Store + RunInTx), ihandler, icode, iredemption, iattempt (giới hạn nhập sai, khóa), ihandler_caller
                           · db/ (Postgres) · redis/ (attempts, lock) · http/ (gọi handler)
internal/api/v1/           redemption.go (nhập code, gọi lại), admin.go (handler, giftcode, lượt nhập)
```
