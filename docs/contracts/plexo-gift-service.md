# plexo-gift-service — Contract

<!-- Nơi duy nhất định nghĩa chi tiết endpoint / event của service: request, response, trường, mã lỗi [RS-6a].
     Cột Dùng ở liệt kê các SPEC dùng endpoint / event; đọc trước khi sửa [RS-6b]. Không có trạng thái, chỉ nội dung đã chốt [DC-1a].
     Mục API chuyển từ docs/repositories/; mục SPEC-<NNNN> tách nguyên văn từ spec khi chuyển sang kit (D-060).
     Ở mục SPEC-<NNNN>, cột Dùng ở ghi spec gốc; spec mở rộng message / trường ghi ở mục của spec đó. -->

## API

Mọi đường dẫn dưới `/gift/v1`. Người dùng cần đăng nhập (cookie phiên hoặc Bearer, verify qua `plexo-admin-service`); quản trị dùng header `X-Admin-Key` (`auth.admin_api_key`, để trống = tắt).

| Endpoint | Auth | Mô tả | Dùng ở |
|---|---|---|---|
| `POST /redemptions` | Session | Nhập code `{code}` (bỏ khoảng trắng, `-`, hoa thường) → `200 {status: succeeded, code, title}` hoặc `202 {status: processing, code, title}` (`GIFT_REDEMPTION_IN_PROGRESS`); cả hai FE hiện `<code> - <title> đã được phát đến bạn!`. Lỗi: spec 0008 mục 5 | SPEC-0008 |
| `GET / POST /handlers` | AdminKey | Danh sách (phân trang) / tạo handler `{code, service, url, api_key, timeout_ms?, payload_schema, name, description, is_active?}` | SPEC-0008 |
| `GET / PATCH /handlers/{uuid}` | AdminKey | Xem / sửa (chỉ field được gửi; gửi `api_key` để đổi khóa). Response **không bao giờ** có `api_key` | SPEC-0008 |
| `GET / POST /codes` | AdminKey | Danh sách (mới nhất trước) / tạo `{code?, quantity?, title, parts: [{handler, payload, description}], max_redemptions?, expires_at?, is_active?}` → `{items}` (một hoặc `quantity` code sinh ngẫu nhiên) | SPEC-0008 |
| `GET / PATCH /codes/{uuid}` | AdminKey | Xem (kèm `redeemed_count`, `parts`) / sửa `title`, `max_redemptions` (`clear_max_redemptions`), `expires_at` (`clear_expires_at`), `is_active`; phần quà không sửa | SPEC-0008 |
| `GET /codes/{uuid}/redemptions` | AdminKey | Lượt nhập của code (phân trang) kèm từng phần quà: `status`, `attempts`, `last_error`, `result`, `next_attempt_at`, `succeeded_at` | SPEC-0008 |
| `POST /redemptions/{uuid}/retry` | AdminKey | Gọi lại phần quà chưa trao của lượt nhập `failed` / `processing` (đặt lại hạn tự gọi lại 24 giờ); lượt đã đủ quà → 409 `GIFT_REDEMPTION_NOT_RETRYABLE` | SPEC-0008 |

**Hợp đồng handler** (service sở hữu quà triển khai, `plexo-common-go/services/gift/dto`): `POST <url>` + `X-Internal-Key`, body `giftdto.HandlerRequest {redemption_uuid, part_uuid, user_uuid, code, payload}` → `2xx giftdto.HandlerResponse {result}`. 4xx (trừ 408 / 429) = từ chối, không gọi lại; lỗi khác / quá `timeout` = gọi lại. `part_uuid` là uuid phần quà của giftcode (giống nhau ở mọi lượt nhập) — handler chống trao hai lần theo (`part_uuid`, `user_uuid`).

## SPEC-0008

Tách từ [SPEC-0008](../specs/SPEC-0008-giftcode.md) khi chuyển sang kit (D-060).

### Hợp đồng handler (mức luồng)

- `plexo-gift-service` gọi `url` của handler (API nội bộ, kèm `X-Internal-Key`) với: mã lượt nhập, mã phần quà, User, mã giftcode, dữ liệu quà.
- Handler trả **thành công** (kèm kết quả JSON tùy ý, chỉ để ghi log), **lỗi dữ liệu** (4xx, không gọi lại) hoặc lỗi khác (sẽ được gọi lại).
- **Mỗi handler một API nội bộ** ở service sở hữu quà: handler `<service>.<loại>` → `POST /<base path>/internal/v1/gift-parts/<loại>` (ví dụ `wallet.coin` → `/wallet/internal/v1/gift-parts/coin`, `caro.ticket` → `/caro-game/internal/v1/gift-parts/ticket`). Cách trao quà đặc thù mới → thêm handler mới kèm API mới, không mở rộng handler cũ sang loại quà khác.
- Handler xử lý **cả phần quà trong một lần** (mọi item trong dữ liệu quà, tất cả hoặc không) và **phải** chống xử lý hai lần theo (mã lượt nhập, mã phần quà).

| Ai gọi | Thao tác | Dùng ở |
|---|---|---|
| Người dùng | Nhập giftcode → `code` + `title` (trạng thái đã trao đủ / đang trao quà) | SPEC-0008 |
| Quản trị (`X-Admin-Key`) | Handler: tạo, sửa, xem · Giftcode: tạo (một / hàng loạt), sửa, xem · Lượt nhập: xem, gọi lại | SPEC-0008 |
| `plexo-gift-service` → handler | Trao một phần quà | SPEC-0008 |

Đường dẫn, request / response cụ thể: tài liệu repo `plexo-gift-service`.

### Lỗi

| Mã | Khi nào | Dùng ở |
|---|---|---|
| `GIFT_CODE_NOT_FOUND` (404) | Code không tồn tại, đang tắt, hoặc có handler đang tắt | SPEC-0008 |
| `GIFT_CODE_EXPIRED` (410) | Quá `expires_at` | SPEC-0008 |
| `GIFT_CODE_EXHAUSTED` (409) | Hết lượt | SPEC-0008 |
| `GIFT_CODE_ALREADY_REDEEMED` (409) | Người này đã nhập code này (kể cả khi còn phần quà đang chờ tự gọi lại / chờ quản trị) | SPEC-0008 |
| `GIFT_REDEMPTION_IN_PROGRESS` (202) | Lượt nhập đang chờ trao nốt phần quà hoặc chờ quản trị (không phải lỗi: response `status = processing` kèm `code`, `title`; UI hiện cùng thông báo như khi thành công) | SPEC-0008 |
| `GIFT_TOO_MANY_ATTEMPTS` (429) | Quá 10 lần nhập sai trong 10 phút | SPEC-0008 |
| `GIFT_HANDLER_UNAVAILABLE` (503) | Chưa phần quà nào trao được (service lỗi / không phản hồi) | SPEC-0008 |
| `GIFT_CODE_TAKEN` (409) | Quản trị tạo code trùng | SPEC-0008 |
| `GIFT_HANDLER_NOT_FOUND` (404) | Quản trị dùng handler không tồn tại | SPEC-0008 |
| `GIFT_HANDLER_CODE_TAKEN` (409) | Quản trị tạo handler trùng mã | SPEC-0008 |
| `GIFT_INVALID_PAYLOAD` (422) | Dữ liệu quà sai định dạng của handler; trùng handler trong một code | SPEC-0008 |
| `GIFT_REDEMPTION_NOT_FOUND` (404) | Quản trị gọi lại lượt nhập không tồn tại | SPEC-0008 |
| `GIFT_REDEMPTION_NOT_RETRYABLE` (409) | Quản trị gọi lại lượt nhập đã nhận đủ quà | SPEC-0008 |
| `AUTH_UNAUTHENTICATED` (401) | Nhập code khi chưa đăng nhập | SPEC-0008 |
| `AUTH_INVALID_ADMIN_KEY` (403) | API quản trị sai / thiếu `X-Admin-Key` | SPEC-0008 |
| `VALIDATION_FAILED` (422) | Sai định dạng | SPEC-0008 |

Lỗi đếm vào giới hạn chống dò: `GIFT_CODE_NOT_FOUND`, `GIFT_CODE_EXPIRED`, `GIFT_CODE_EXHAUSTED`, `GIFT_CODE_ALREADY_REDEEMED`.
