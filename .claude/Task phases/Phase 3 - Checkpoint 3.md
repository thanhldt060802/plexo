# PHASE 3 — Checkpoint 3: sao lưu, đổi secret, dựng lại dev (M6)

> Trạng thái: **không triển khai — hoãn** (2026-12-23). Yêu cầu: [`Phase 3.md`](Phase%203.md) mục 8, 9, 11, tiêu chí D9, D10, D11. Nguồn: [Backlog](Backlog.md) các mục *Sao lưu định kỳ và thử khôi phục*, *Đổi secret định kỳ / khi lộ*, *Dữ liệu test không dọn được trên dev*.
> File này chỉ ghi phần kỹ thuật; không đổi nghiệp vụ, không đổi spec.

## Kết quả duyệt

*(Quyết định 2026-12-23)* Người dùng **hoãn M6**, không duyệt các điểm ở mục 7: đây là phần vận hành hạ tầng nói chung, làm khi mở rộng server (cùng đợt với giám sát — [Checkpoint 2](Phase%203%20-%20Checkpoint%202.md)). Mục chuyển lại [Backlog](Backlog.md).

Người dùng chỉ xem tóm tắt trong chat, **chưa đọc** nội dung bên dưới — đây là bản nháp của Claude, chưa được duyệt điểm nào. Giữ làm tài liệu tham khảo khi làm lại; số liệu hiện trạng (dung lượng dữ liệu, công cụ trên server) là của ngày 2026-12-23.

## 1. Hiện trạng

- **Sao lưu**: chỉ có `tar` thủ công khi chuyển server (`deployment.md` *Chuyển sang server mới*), phải dừng stack. Trạng thái của một stack gồm `infrastructure/postgres/data`, `infrastructure/redis/data`, `scripts/.secrets/<env>.env`; mọi file khác sinh lại được.
- **Dữ liệu dev** (đo 2026-12-23): 4 database, mỗi cái khoảng 8 MB trên đĩa — bản `pg_dump` nén chỉ cỡ vài trăm KB đến vài MB. Postgres 18.
- **Server**: có `gpg`, `zstd`; chưa có công cụ chép ra ngoài (`rclone`…); chưa có cron nào của Plexo.
- **Đổi secret**: `deployment.md` chỉ ghi đổi token tunnel. Đổi mật khẩu trong file lưu **không** đổi mật khẩu của tài khoản đã có trong Postgres (`setup.sh` chỉ tạo tài khoản thiếu); Redis thì đổi được vì `redis/setup.sh` nạp lại `users.acl` mỗi lần chạy. Khóa nội bộ: bên nhận chỉ nhận **một** khóa cho mỗi bên gọi.
- **Dựng lại dev**: có cách reset (xóa file lưu + thư mục dữ liệu rồi chạy lại từ `setup-stack.sh`) nhưng phải gõ tay, thư mục dữ liệu thuộc root, và dữ liệu mẫu chỉ có `player1`, `player2` (seed của admin) + app `caro` + handler giftcode.

## 2. Sao lưu và khôi phục (mục 8, D9)

### 2.1. Nội dung một bản sao lưu

| Thành phần | Cách lấy | Ghi chú |
|---|---|---|
| 4 database (`plexo_admin`, `plexo_caro_game`, `plexo_wallet`, `plexo_gift`) | `pg_dump -Fc` từng database, chạy **trong container Postgres** khi stack đang chạy (không dừng stack; bản chụp nhất quán theo từng database) | Có cả bảng migration → service khởi động trên dữ liệu khôi phục không chạy lại migration cũ |
| Tài khoản Postgres | `pg_dumpall --globals-only` | Tham khảo; khi khôi phục tài khoản vẫn do `postgres/setup.sh` tạo từ file lưu secret |
| `scripts/.secrets/<env>.env` | Chép nguyên | Thiếu file này thì mật khẩu sinh mới không khớp tài khoản trong dữ liệu |
| Redis | **Không sao lưu** (điểm 3) | Chỉ có phiên đăng nhập, trận đang chơi, khóa chống dò code — mất thì người dùng đăng nhập lại; trận đang chơi đằng nào cũng mất khi server chết |

Đóng gói `plexo-<env>-<YYYYMMDD-HHMM>.tar.zst` rồi **mã hóa** `gpg --symmetric --cipher-algo AES256` (điểm 2) → `….tar.zst.gpg`. Bản sao lưu chứa dữ liệu người dùng và mọi secret nên **không bao giờ** rời server khi chưa mã hóa.

### 2.2. Script

| Script | Việc |
|---|---|
| `scripts/backup-stack.sh <env>` | Đọc `STACK_NAME` (kiểm tra như các script stack) → dump → đóng gói → mã hóa vào `backups/` của bản clone (gitignore, quyền `600`) → chép ra ngoài server (mục 2.3) → xóa bản cũ theo chính sách giữ → in tên file, dung lượng, nơi đã chép. Lỗi bất kỳ bước nào → exit khác 0 (và báo Telegram — điểm 5). Không hỏi tương tác. Local chạy được (không chép ra ngoài) để test. |
| `scripts/verify-backup.sh <file>` | Thử khôi phục **tự động** mà không đụng stack: giải mã → chạy một container `postgres:18-alpine` tạm (không port, không volume) → `pg_restore` 4 database → đếm số dòng các bảng chính (User, trận, giao dịch, giftcode) và in ra → xóa container. Dùng cho cron hằng tuần (*định kỳ thử khôi phục*) và trước khi khôi phục thật. |
| `scripts/restore-stack.sh <env> <file> [--yes]` | Khôi phục lên stack **trống** (D9) hoặc chính stack đó: giải mã → đặt `scripts/.secrets/<env>.env` nếu chưa có (có rồi mà khác → dừng, in hướng dẫn) → `setup-stack.sh` → bật `infrastructure` + 2 `setup.sh` → dừng `service` → `pg_restore --clean --if-exists` từng database → `start-stack.sh`. Database đã có dữ liệu → bắt buộc `--yes` (ghi đè); prod luôn bắt buộc `--yes`. |

Mật khẩu giải mã (`private.infrastructure.backup.passphrase`, loại `input`) nằm trong file lưu secret để cron chạy được; **người dùng lưu thêm một bản trong trình quản lý mật khẩu** — khi server chết, file lưu nằm trong chính bản sao lưu đã mã hóa, nên chỉ mở được bằng bản người dùng giữ. `restore-stack.sh` / `verify-backup.sh` nhận mật khẩu qua `--passphrase-file` khi chưa có file lưu (không qua tham số dòng lệnh, không in ra).

### 2.3. Nơi lưu ngoài server (điểm 1)

Đề xuất **Cloudflare R2** (đã dùng Cloudflare cho domain / tunnel; miễn phí 10 GB, không tính phí tải về; API S3) chép bằng **`rclone`** (một file chạy, `apt install rclone`):

- Bucket riêng (ví dụ `plexo-backup`), mỗi stack một thư mục `<STACK_NAME>/daily/`, `<STACK_NAME>/monthly/`.
- API token R2 **chỉ có quyền đọc / ghi bucket đó**. Access key / secret / endpoint là secret `input` (`private.infrastructure.backup.r2_*`) trong file lưu; `rclone` cấu hình bằng biến môi trường trong script — không có file `rclone.conf` riêng.
- Secret còn rỗng → `backup-stack.sh` vẫn tạo bản trên server, cảnh báo *chưa chép ra ngoài* và exit khác 0 (để không âm thầm thiếu bản ngoài server).
- Lưu ý: bật R2 trên Cloudflare **yêu cầu thêm phương thức thanh toán** dù dùng trong hạn mức miễn phí; không muốn thì Backblaze B2 (10 GB miễn phí, không cần thẻ khi đăng ký) — script giống hệt, chỉ khác cấu hình `rclone`.
- Việc người dùng làm (Claude không tạo tài khoản / token): bật R2, tạo bucket, tạo API token, điền vào file lưu; `sudo apt install rclone` trên server.

### 2.4. Lịch và số bản giữ (điểm 4)

| | Lịch (cron của user chạy stack, cạnh dòng `clean-logs`) | Giữ |
|---|---|---|
| Sao lưu | Hằng ngày 02:30 | Trên server: 7 bản gần nhất. R2: `daily/` 30 ngày; bản ngày 1 mỗi tháng chép thêm vào `monthly/`, giữ 12 tháng |
| Thử khôi phục | Chủ nhật 04:00: `verify-backup.sh` bản mới nhất | — |

Với dung lượng hiện tại, toàn bộ bản giữ trên R2 chưa tới 100 MB. Áp dụng cho dev ngay (D9); prod dùng y hệt khi có stack prod.

### 2.5. Báo lỗi (điểm 5)

M5 (giám sát) đã hoãn, nên cron lỗi sẽ **không ai biết**. Đề xuất phần tối thiểu: `backup-stack.sh` / `verify-backup.sh` lỗi → gửi **một** tin Telegram (`curl` như bước Telegram của CI, retry, lỗi gửi không làm hỏng thêm gì); bot token / chat id là secret `input` (`private.infrastructure.telegram.*`), để trống thì chỉ ghi log. Thành công thì không gửi. Đây không phải giám sát — khi làm Grafana (Backlog) thì bỏ hoặc giữ tùy lúc đó.

## 3. Đổi secret (mục 9, D10)

### 3.1. Script `scripts/rotate-secret.sh <env> <tên secret> [--yes]`

Chỉ cho secret loại `gen` / `gen:<n>` (secret `input` do người dùng tự lấy giá trị mới — mục 3.2). Các bước:

1. Sao lưu file lưu (`scripts/.secrets/<env>.env.bak-<thời gian>`), bỏ khóa đó → chạy `setup-stack.sh` → khóa được sinh giá trị mới, mọi file cấu hình sinh lại.
2. Áp giá trị mới vào chỗ đã lưu giá trị cũ:
   - Mật khẩu Postgres (`*.database.<user>.password`, `private.infrastructure.postgres.password`) → `ALTER ROLE … PASSWORD` trong container (mật khẩu qua stdin, không lên dòng lệnh / log).
   - Mật khẩu Redis → `redis/setup.sh` (nạp lại `users.acl`).
3. Khởi động lại **đúng các service dùng secret đó** — tìm bằng chuỗi `{<tên>}` trong file mẫu của môi trường — theo thứ tự bên nhận trước bên gọi (khóa nội bộ: wallet / caro trước gift / caro).
4. Kiểm tra `/health` các service vừa khởi động lại; in tóm tắt.

Gián đoạn dự kiến (ghi vào `deployment.md`): vài giây mỗi service khởi động lại; với khóa nội bộ, các lời gọi gift → wallet trong khoảng giữa hai lần khởi động bị 403 — lượt nhập giftcode lỗi được gift tự gọi lại (đã có). Prod bắt buộc `--yes`.

Trường hợp đặc biệt (script cảnh báo, tài liệu hướng dẫn):

- `handler_key_secret` của gift: khóa của handler lưu mã hóa bằng secret này → handler trong `seed.handlers` được ghi lại khi khởi động; handler tạo tay phải `PATCH` gửi lại `api_key`.
- Mật khẩu seed `dev_users`: seed không đổi mật khẩu User đã có → chỉ có tác dụng khi dựng lại dev (mục 4).

### 3.2. Tài liệu `deployment.md` mục *Đổi secret*

Bảng mọi secret → đổi bằng gì → ảnh hưởng: secret `gen` (script), token tunnel (tạo token mới trên Cloudflare → file lưu → `setup-stack.sh` → `docker compose --profile server up -d cloudflared`), secret R2 / Telegram / mật khẩu sao lưu (*đổi mật khẩu sao lưu không mở lại được bản cũ bằng mật khẩu mới* — giữ mật khẩu cũ tới khi bản cũ hết hạn giữ), secret GitHub (Docker Hub token, Telegram — trên GitHub, ở mọi repo dùng). Kèm quy trình **khi lộ**: đổi ngay secret bị lộ, kiểm tra log truy cập liên quan, ghi lại sự cố.

## 4. Dựng lại dev sạch kèm dữ liệu mẫu (mục 11, D11)

### 4.1. Script `scripts/reset-stack.sh <env> --yes`

Chặn `prod`. Các bước: `backup-stack.sh` (bản sao lưu cuối trước khi xóa) → `down-stack.sh` → xóa `infrastructure/postgres/data`, `infrastructure/redis/data` (thuộc root → xóa trong container tạm như cách đã dùng ở M4) → **giữ file lưu secret** (giữ token tunnel, admin key, mật khẩu — key trong ghi chú test vẫn dùng được) → `start-stack.sh` → migration + seed có sẵn tạo `player1`, `player2`, app `caro`, handler giftcode.

### 4.2. Dữ liệu mẫu (điểm 7)

Chạy **qua API** (đúng luồng vận hành, không ghi thẳng DB) bằng chương trình Go trong bộ hồi quy, dùng lại client và cấu hình của bộ (`config.<env>.json` có URL và admin key): `go run ./internal/seed -env local|dev` — chạy từ máy developer như bộ hồi quy, chặn prod, chạy lại nhiều lần không tạo trùng.

| Dữ liệu | Cách tạo |
|---|---|
| `player1`, `player2` | Có sẵn từ seed của admin |
| `player3`, `player4` | Đăng ký qua API (mật khẩu = mật khẩu seed `player1`, in ra là *xem file lưu*) |
| 1.000 PXC cho mỗi tài khoản trên | Giftcode `SEEDPXC` (handler `wallet.coin`), mỗi tài khoản nhập một lần |
| 2 vé điểm Caro cho mỗi tài khoản | Giftcode `SEEDTICKET` (handler `caro.ticket`) |
| Một mùa xếp hạng đang diễn ra (30 ngày) | `POST /ranking/seasons` |

Mật khẩu `player3`, `player4`: dùng chung mật khẩu seed sẵn có để không thêm secret.

## 5. Thay đổi dự kiến

| Repo / file | Thay đổi |
|---|---|
| `plexo/scripts/` | Mới: `backup-stack.sh`, `verify-backup.sh`, `restore-stack.sh`, `rotate-secret.sh`, `reset-stack.sh`; hàm chung thêm vào `lib/stack.sh` (đọc file lưu, gửi Telegram) |
| `plexo/scripts/placeholders.reqvar` | `input` dev / prod: `private.infrastructure.backup.passphrase`, `private.infrastructure.backup.r2_{endpoint,access_key_id,secret_access_key,bucket}`, `private.infrastructure.telegram.{bot_token,chat_id}` |
| `plexo/.gitignore` | `backups/` |
| `plexo/tests/regression/internal/seed/` | Chương trình dữ liệu mẫu (mục 4.2) |
| Tài liệu | `deployment.md`: mục *Sao lưu và khôi phục* (cài rclone, R2, cron, khôi phục lên server mới — thay bước `tar` ở *Chuyển sang server mới*), *Đổi secret*, *Dựng lại dev*; `development.md` (reset local + seed); `tests/regression/README.md`; `CLAUDE.md` mục 2; Backlog (bỏ 3 mục) |

Không đổi repo source code.

## 6. Kiểm thử

- **Local** (từ đầu, như M4): `backup-stack.sh local` → `verify-backup.sh` (số dòng khớp DB đang chạy) → `restore-stack.sh` lên **bản sao stack trống** ở thư mục scratch (không có file lưu, chỉ có `--passphrase-file`) → service chạy, đăng nhập tài khoản cũ được, số dư / lịch sử trận đúng; bộ hồi quy 25/25 trên stack khôi phục. `rotate-secret.sh` lần lượt một mật khẩu Postgres, mật khẩu Redis, một khóa nội bộ, một admin key → service khỏe, bộ hồi quy 25/25. `reset-stack.sh local` + seed → dữ liệu mẫu đúng bảng mục 4.2, chạy seed lần hai không trùng. Chép ra R2 thử bằng bucket thật khi người dùng đã tạo (điểm 1).
- **Dev** (kiểm thử cuối phase; cần người dùng cho phép vì quyền SSH chỉ đọc, hoặc người dùng chạy): cài cron, một bản sao lưu thật lên R2, `verify-backup.sh`; khôi phục bản dev lên stack trống ở máy local (D9); đổi thử một secret (D10). Dựng lại dev (D11): thời điểm người dùng chọn.

## 7. Điểm cần duyệt

| # | Điểm | Phương án đề xuất | Phương án khác |
|---|---|---|---|
| 1 | Nơi lưu ngoài server | **Cloudflare R2 + `rclone`** (mục 2.3) | Backblaze B2 (10 GB miễn phí); Google Drive qua `rclone` (cấp quyền OAuth rườm rà hơn); một máy khác trong nhà (không chống được sự cố tại chỗ) |
| 2 | Mã hóa | **`gpg` đối xứng, mật khẩu `input` trong file lưu + người dùng giữ một bản** | `gpg` khóa công khai: server chỉ mã hóa, không tự giải mã được (an toàn hơn khi server bị chiếm, nhưng `verify-backup.sh` tự động không chạy được trên server) |
| 3 | Redis | **Không sao lưu** (dữ liệu tạm) | Sao lưu kèm file RDB |
| 4 | Lịch / số bản giữ | **Hằng ngày 02:30; server 7 bản; R2 30 ngày + bản đầu tháng 12 tháng; thử khôi phục tự động chủ nhật 04:00** | Số khác |
| 5 | Báo lỗi sao lưu | **Telegram khi lỗi** (mục 2.5) | Chỉ ghi log (không ai biết khi lỗi) |
| 6 | Đổi secret | **Script cho secret `gen` + tài liệu cho phần còn lại** (mục 3) | Chỉ tài liệu, làm tay |
| 7 | Dữ liệu mẫu | **Bảng mục 4.2, chạy qua API bằng Go trong `tests/regression`** | Ít / nhiều dữ liệu hơn; script riêng ngoài bộ hồi quy |
