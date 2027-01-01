# Vận hành nghiệp vụ

Thao tác quản trị thường gặp (chưa có màn quản trị — tất cả qua API với admin key) và cách xử lý sự cố. Mỗi việc: **lệnh → kiểm tra**. Quy tắc nghiệp vụ đầy đủ ở spec được link; vận hành hạ tầng (stack, log, deploy) ở [`deployment.md`](deployment.md); phát hành ở [`release.md`](release.md).

---

## 1. Chuẩn bị

**Admin key** — mỗi service một khóa, nằm trong file lưu secret trên server (`scripts/.secrets/<env>.env`), không chép ra ngoài:

| Service | Khóa trong file lưu | Dùng cho |
|---|---|---|
| `plexo-admin-service` | `private.service.plexo-admin-service.auth.admin_api_key` | Ứng dụng mở rộng, tra cứu User |
| `plexo-caro-game-service` | `private.service.plexo-caro-game-service.auth.admin_api_key` | Mùa xếp hạng, thống kê Caro |
| `plexo-gift-service` | `private.service.plexo-gift-service.auth.admin_api_key` | Handler, giftcode, lượt nhập |

`plexo-wallet-service` **không có API quản trị** — không cộng / trừ số dư trực tiếp được; cộng PXC cho người dùng bằng giftcode (mục 2.1).

**Biến shell** (gõ key bằng `read -rs` — không hiện ra màn hình, không lưu vào lịch sử lệnh). Ví dụ dev; prod bỏ `-dev`:

```bash
API=https://api-plexo-dev.thanhldt.site
read -rs ADMIN_KEY   # dán admin key của plexo-admin-service, Enter
read -rs CARO_KEY    # … của plexo-caro-game-service
read -rs GIFT_KEY    # … của plexo-gift-service
```

Lệnh dưới đây dùng `curl` + `jq`. Lỗi trả theo RFC 9457 (`{status, title, code, detail, errors}`) — `code` tra trong mục *Lỗi* của spec. Trên server có thể đọc key trực tiếp thay vì gõ: `GIFT_KEY=$(grep '^private.service.plexo-gift-service.auth.admin_api_key=' scripts/.secrets/dev.env | cut -d= -f2-)`.

---

## 2. Thao tác quản trị

### 2.1. Giftcode ([spec 0008](specs/SPEC-0008-giftcode.md))

**Tạo code PXC** (một code, ai cũng nhập được một lần; bỏ `max_redemptions` = không giới hạn lượt):

```bash
curl -sS -X POST "$API/gift/v1/codes" -H "X-Admin-Key: $GIFT_KEY" -H 'Content-Type: application/json' -d '{
  "code": "TET2027",
  "title": {"vi": "Quà Tết 2027", "en": "Tet 2027 gift"},
  "parts": [{"handler": "wallet.coin", "payload": {"amount": 1000},
             "description": {"vi": "1.000 PXC", "en": "1,000 PXC"}}],
  "max_redemptions": 500,
  "expires_at": "2027-02-15T00:00:00+07:00"
}' | jq '.items[] | {uuid, code, max_redemptions, expires_at, is_active}'
```

- **Code vé điểm Caro**: phần quà `{"handler": "caro.ticket", "payload": {"minus_100": 2, "plus_50": 1}, …}` — khóa `minus_50`, `minus_100`, `plus_50`, `plus_100`, mỗi khóa 1–100 ([spec 0011](specs/SPEC-0011-caro-tickets.md#nhận-vé)). Một code có thể gồm nhiều phần quà (tối đa 20).
- **Tạo hàng loạt** (mỗi code một người): bỏ `code`, thêm `"quantity": 100, "max_redemptions": 1` → response có 100 code sinh ngẫu nhiên.
- **Tặng riêng một người**: code tự đặt khó đoán + `"max_redemptions": 1`, gửi code cho người đó.
- Kiểm tra: `redeemed_count` khi xem code (dưới); người dùng nhập ở `plexo-main-ui` → avatar → *Nhập giftcode*.

**Tìm và xem code** (danh sách mới nhất trước, phân trang `page` / `page_size` ≤ 100):

```bash
curl -sS "$API/gift/v1/codes?page_size=100" -H "X-Admin-Key: $GIFT_KEY" \
  | jq '.items[] | select(.code == "TET2027") | {uuid, code, redeemed_count, max_redemptions, expires_at, is_active}'
CODE_UUID=<uuid ở trên>
curl -sS "$API/gift/v1/codes/$CODE_UUID" -H "X-Admin-Key: $GIFT_KEY" | jq
```

**Sửa code** — chỉ `title`, `max_redemptions` (`clear_max_redemptions`), `expires_at` (`clear_expires_at`), `is_active`; **phần quà không sửa được** (sai thì tắt code, tạo code mới). Không xóa code đã có lượt nhập — tắt:

```bash
curl -sS -X PATCH "$API/gift/v1/codes/$CODE_UUID" -H "X-Admin-Key: $GIFT_KEY" -H 'Content-Type: application/json' \
  -d '{"is_active": false}' | jq '{code, is_active}'
# gia hạn / thêm lượt:     -d '{"expires_at": "2027-03-01T00:00:00+07:00", "max_redemptions": 1000}'
# bỏ hạn / bỏ giới hạn:    -d '{"clear_expires_at": true, "clear_max_redemptions": true}'
```

Code tắt trả cho người dùng **cùng lỗi với code không tồn tại** (`GIFT_CODE_NOT_FOUND`).

### 2.2. Lượt nhập và gọi lại phần quà lỗi

**Xem lượt nhập của một code** (kèm từng phần quà: `status`, `attempts`, `last_error`, `next_attempt_at`):

```bash
curl -sS "$API/gift/v1/codes/$CODE_UUID/redemptions?page_size=100" -H "X-Admin-Key: $GIFT_KEY" \
  | jq '.items[] | {uuid, user_uuid, status, retry_until, parts: [.parts[] | {status, attempts, last_error}]}'
```

| Trạng thái lượt nhập | Nghĩa | Cần làm |
|---|---|---|
| `succeeded` | Đủ quà | — |
| `processing` | Có phần quà chưa trao, hệ thống **tự gọi lại mỗi phút tới `retry_until`** (24 giờ từ lúc nhập) | Chờ; service đích hỏng lâu thì sửa rồi gọi lại tay |
| `failed` | Phần quà bị từ chối (4xx: sai dữ liệu / khóa / đường dẫn) hoặc hết 24 giờ vẫn lỗi | Sửa nguyên nhân rồi gọi lại tay |

#### Gọi lại lượt nhập lỗi

1. Đọc `last_error` của phần lỗi → sửa nguyên nhân (service đích chết → chạy lại; handler sai URL / khóa → mục 2.3).
2. Gọi lại (chỉ trao phần còn thiếu, phần đã trao không trao lại; đặt lại hạn tự gọi lại 24 giờ):

   ```bash
   curl -sS -X POST "$API/gift/v1/redemptions/<uuid lượt nhập>/retry" -H "X-Admin-Key: $GIFT_KEY" | jq '{status, parts: [.parts[] | {status, last_error}]}'
   ```

3. Kiểm tra lượt nhập về `succeeded`. Lượt đã đủ quà → `409 GIFT_REDEMPTION_NOT_RETRYABLE`.

Nhiều lượt lỗi cùng lúc (ví dụ sau sự cố handler) — gọi lại hết lượt `failed` của một code:

```bash
curl -sS "$API/gift/v1/codes/$CODE_UUID/redemptions?page_size=100" -H "X-Admin-Key: $GIFT_KEY" \
  | jq -r '.items[] | select(.status == "failed") | .uuid' \
  | while read -r R; do curl -sS -X POST "$API/gift/v1/redemptions/$R/retry" -H "X-Admin-Key: $GIFT_KEY" | jq -c '{uuid, status}'; done
```

### 2.3. Handler giftcode

```bash
curl -sS "$API/gift/v1/handlers" -H "X-Admin-Key: $GIFT_KEY" | jq '.items[] | {uuid, code, url, is_active}'
```

- **Handler của Plexo** (`wallet.coin`, `caro.ticket`) khai báo trong `seed.handlers` của file mẫu config gift: URL / khóa / timeout **đổi bằng file mẫu** → `setup-stack.sh` → khởi động lại gift (seed ghi lại khi khởi động). Không `PATCH` các trường này — lần khởi động sau seed ghi đè.
- **Tắt / bật** một loại quà (mọi code có phần quà dùng handler đó tạm không nhập được — người dùng nhận `GIFT_CODE_NOT_FOUND` như code tắt):

  ```bash
  curl -sS -X PATCH "$API/gift/v1/handlers/<uuid>" -H "X-Admin-Key: $GIFT_KEY" -H 'Content-Type: application/json' -d '{"is_active": false}' | jq '{code, is_active}'
  ```

- Tên / mô tả / `payload_schema` của handler đã có: chỉ đổi bằng `PATCH` (seed không đụng). Handler tạo tay (ngoài seed) chỉ dùng thử nghiệm.

### 2.4. Mùa xếp hạng Caro ([spec 0010](specs/SPEC-0010-caro-ranking.md#mùa))

```bash
curl -sS "$API/caro-game/v1/ranking/seasons" -H "X-Admin-Key: $CARO_KEY" | jq '.items[] | {uuid, name, starts_at, ends_at, status}'
```

**Tạo mùa** — bắt đầu ở tương lai, không chồng mùa khác (nối liền hoặc có khoảng nghỉ đều được):

```bash
curl -sS -X POST "$API/caro-game/v1/ranking/seasons" -H "X-Admin-Key: $CARO_KEY" -H 'Content-Type: application/json' \
  -d '{"name": "Mùa Xuân 2027", "starts_at": "2027-02-01T00:00:00+07:00", "ends_at": "2027-05-01T00:00:00+07:00"}' | jq
```

**Sửa / xóa** (`SEASON_UUID` lấy từ danh sách):

| Muốn | Lệnh (`-X PATCH "$API/caro-game/v1/ranking/seasons/$SEASON_UUID"`) | Được khi |
|---|---|---|
| Đổi tên | `-d '{"name": "…"}'` | Mọi trạng thái |
| Đổi lịch mùa sắp tới | `-d '{"starts_at": "…", "ends_at": "…"}'` | Chưa bắt đầu |
| Kéo dài / kết thúc sớm | `-d '{"ends_at": "…"}'` (≥ hiện tại; trễ hiện tại ≤ 1 phút = kết thúc ngay) | Đang diễn ra |
| Xóa | `-X DELETE` | Chỉ chưa bắt đầu |

Kiểm tra: danh sách mùa (`status`), trang *Xếp hạng* trong Caro. Mùa đã bắt đầu **không xóa được** — mùa tạo nhầm thì kết thúc ngay và đổi tên.

Bảng xếp hạng của mùa (`GET /ranking/seasons/{uuid}`) chỉ cho người dùng đăng nhập — xem trên trang *Xếp hạng* của Caro.

### 2.5. Ứng dụng mở rộng ([spec 0003](specs/SPEC-0003-extension-apps.md))

```bash
curl -sS "$API/admin/v1/extension-apps?page_size=100" -H "X-Admin-Key: $ADMIN_KEY" | jq '.items[] | {uuid, code, path, sort_order, is_active}'
# thêm
curl -sS -X POST "$API/admin/v1/extension-apps" -H "X-Admin-Key: $ADMIN_KEY" -H 'Content-Type: application/json' -d '{
  "code": "new-game", "path": "/games/new-game", "sort_order": 20,
  "name": {"vi": "Game mới", "en": "New game"},
  "description": {"vi": "…", "en": "…"}, "is_active": false
}' | jq
# tắt / bật, đổi thứ tự, xóa icon
curl -sS -X PATCH "$API/admin/v1/extension-apps/<uuid>" -H "X-Admin-Key: $ADMIN_KEY" -H 'Content-Type: application/json' -d '{"is_active": true, "sort_order": 10}' | jq
# xóa hẳn (thường chỉ cần tắt)
curl -sS -X DELETE "$API/admin/v1/extension-apps/<uuid>" -H "X-Admin-Key: $ADMIN_KEY" -w '%{http_code}\n'
```

Kiểm tra: trang chủ `plexo-main-ui` (người dùng chỉ thấy ứng dụng đang bật). Thêm ứng dụng mới **sau** khi FE của nó đã deploy.

### 2.6. Tra cứu

| Việc | Lệnh |
|---|---|
| User theo UUID (một / nhiều, tối đa 100) | `curl -sS "$API/admin/v1/users?uuids=<a>,<b>" -H "X-Admin-Key: $ADMIN_KEY" \| jq` |
| Thống kê Caro: người chơi, số trận, trận đang chơi, số phòng đang tìm | `curl -sS "$API/caro-game/v1/stats/overview" -H "X-Admin-Key: $CARO_KEY" \| jq` |
| Số trận theo ngày (tối đa 90 ngày) | `curl -sS "$API/caro-game/v1/stats/matches/daily?from=2027-01-01&to=2027-01-31&tz=Asia/Ho_Chi_Minh" -H "X-Admin-Key: $CARO_KEY" \| jq` |

Chưa có API tìm User theo username, xem ví / lịch sử trận của người khác, đổi mật khẩu / xóa User (Backlog). Cần tra mà không có API → xem DB **chỉ đọc** (prod: chỉ khi thật cần, không sửa).

---

## 3. Sự cố thường gặp

Bắt đầu từ: `/<service>/health` của từng BE ([`deployment.md` → *Vận hành*](deployment.md#vận-hành)), `docker compose ps` (container khởi động lại liên tục?), `docker compose logs --since 30m <tên>` và file log `service/<repo>/tmp/console-<ngày>.log`.

| Triệu chứng | Nguyên nhân / hệ thống tự làm gì | Xử lý |
|---|---|---|
| **`plexo-wallet-service` chết** — Caro báo *ví không khả dụng* (`WALLET_UNAVAILABLE`) khi tìm trận / sẵn sàng có cược | Trận có cược **không bắt đầu** (không giữ được tiền), phòng về chờ sẵn sàng; trận không cược vẫn chơi. Trận đang chơi kết thúc bình thường, tiền chia sau: job `BetSettler` thử lại mỗi phút. Ví tự hoàn cược của ván giữ quá 24 giờ | Chạy lại wallet. Kiểm tra log caro hết lỗi gọi ví; người chơi thấy số dư đúng sau khi chia |
| (cùng sự cố) **nhập giftcode PXC lỗi** | Code chỉ có phần PXC → hủy lượt nhập, người dùng nhận `GIFT_HANDLER_UNAVAILABLE`, nhập lại sau. Code nhiều phần, phần khác đã trao → `processing`, tự gọi lại mỗi phút trong 24 giờ | Sau khi wallet chạy lại: lượt `processing` tự xong; lượt `failed` → [gọi lại](#gọi-lại-lượt-nhập-lỗi) |
| **`plexo-admin-service` chết** — không đăng nhập / đăng ký được, mọi API cần đăng nhập ở các service khác lỗi (503 `UPSTREAM_UNAVAILABLE`) | Mọi service verify phiên qua admin; Caro tra tên User (lịch sử, xếp hạng) qua API nội bộ của admin. WebSocket Caro đang mở **giữ kết nối**, vẫn ping và verify lại mỗi 60 giây (log `ws: verify session failed`); admin lên lại thì kết nối tiếp tục bình thường, chỉ đóng khi phiên thật sự hết hạn | Chạy lại admin; phiên đăng nhập còn nguyên (lưu Redis) |
| **Caro: lịch sử / xem lại / bảng xếp hạng lỗi 500**, log caro `lookup users: AUTH_INVALID_INTERNAL_KEY (403)` (hoặc 404 / 422) | Caro gọi API nội bộ tra User của admin sai khóa / sai địa chỉ: `services.admin.api_key` / `internal_base_url` của caro không khớp `internal.api_keys.caro` / `internal_http` của admin (thường sau đổi khóa nội bộ mà chưa khởi động lại đủ hai bên) | Sửa cấu hình (`setup-stack.sh <env>`, khóa `shared.service.internal.caro.admin.api_key`), khởi động lại admin + caro |
| **`plexo-caro-game-service` khởi động lại** (deploy, lỗi) | Trận đang chơi lưu trong Redis → khôi phục khi khởi động (đặt lại đồng hồ lượt), FE tự kết nối lại; phòng chờ giữ ghế một lúc cho người kết nối lại | Thường không cần làm gì. Tránh deploy caro lúc nhiều người đang chơi |
| **Trận đã kết thúc nhưng chưa vào lịch sử / chưa có điểm** (hộp kết quả *Đang tính điểm…*) | Lưu Postgres lỗi → trận giữ ở Redis, job thử lưu lại mỗi phút và khi khởi động; lưu được thì gửi điểm (`match.rated`) | Tìm lỗi lưu trong log caro (`MatchPersister`), sửa nguyên nhân (thường là Postgres); không cần khởi động lại caro |
| **Postgres khởi động lại** | Kết nối cũ trong pool của BE bị Postgres đóng (`57P01`); BE dùng `plexo-common-go` từ bản PH-04/M1 kiểm kết nối trước khi dùng lại, bỏ kết nối đã chết (log `WARN postgres connection is dead, dropping it from the pool`) và mở kết nối mới — request không lỗi (D-066). Chỉ request đang chạy đúng lúc Postgres dừng bị lỗi. BE còn bản cũ: mỗi kết nối cũ lỗi 500 ở lần dùng đầu | Không cần làm gì. Còn 500 `57P01` sau khi Postgres đã lên → kiểm tra BE đó đã nâng `plexo-common-go` chưa (`go.mod`) |
| **Redis khởi động lại** | Dữ liệu giữ nhờ AOF (phiên, trận đang chơi) | Không cần làm gì |
| **Lượt nhập giftcode `failed`, `last_error` có 404 / 401 / 403** | Handler sai đường dẫn / khóa (thường sau deploy đổi đường dẫn handler hoặc đổi khóa nội bộ chưa khởi động lại đủ hai bên) | Sửa cấu hình (mục 2.3), khởi động lại service đích + gift, rồi [gọi lại](#gọi-lại-lượt-nhập-lỗi) |
| **Lượt nhập `failed` sau 24 giờ** | Service đích lỗi kéo dài quá khung tự gọi lại | Sửa service đích → [gọi lại](#gọi-lại-lượt-nhập-lỗi) |
| **Người dùng báo bị chặn nhập giftcode** (`GIFT_TOO_MANY_ATTEMPTS`) | Nhập sai 10 lần trong 10 phút (chống dò code) | Chờ hết 10 phút — không có API gỡ chặn; không sửa Redis tay |
| **Người dùng báo tiền cược bị giữ** (ví *Đang giữ* không về) | Ván chưa chia (caro lỗi kéo dài) | Kiểm tra log caro (`BetSettler`); ví tự hoàn sau 24 giờ nếu không chia được |
| **Một service khởi động lại liên tục** | Thường do cấu hình (`config.json` thiếu / sai), không kết nối được Postgres / Redis, migration lỗi | `docker compose logs <tên>`; cấu hình đổi → `setup-stack.sh` + `up -d`; migration lỗi → rollback image ([`release.md` mục 1](release.md#1-bộ-phiên-bản)) và sửa migration |
| **Cả site không vào được** (Cloudflare báo lỗi 502 / 530) | cloudflared / Traefik dừng, hoặc server mất mạng | `docker compose -p <STACK_NAME>-infrastructure ps`; log `cloudflared`; tunnel trên Cloudflare phải **Healthy**; `bash scripts/start-stack.sh <env>` |
| **Ổ đĩa đầy** | Log file BE / image Docker cũ | `bash scripts/clean-logs.sh <env>`; `docker image prune` (hỏi trước khi chạy trên server dùng chung) |

Sau sự cố trên prod: ghi lại (thời điểm, triệu chứng, nguyên nhân, cách xử lý) — cách gì lặp lại được thì bổ sung vào bảng trên.
