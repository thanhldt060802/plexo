# PHASE 3 — Kiểm thử

Kiểm thử cuối [Phase 3](Phase%203.md) trên **dev**, làm căn cứ cho [Phase 3 - Tổng kết](Phase%203%20-%20T%E1%BB%95ng%20k%E1%BA%BFt.md). Phase 3 không thêm tính năng: kiểm thử gồm bộ hồi quy (luồng chính toàn hệ thống) và các phần đã đổi trong phase (M3 Caro, M4 log / script stack / CI, M7 tài liệu vận hành). Ngày chạy: 2026-12-24.

## 1. Phạm vi và cách test

- **Môi trường**: dev — UI `https://plexo-dev.thanhldt.site`, API `https://api-plexo-dev.thanhldt.site`.
- **Phiên bản** (nhánh `develop` đã deploy, CD xong 2026-12-24 ~00:10): admin `0574edb`, caro `b446120`, wallet `e5a9c4f`, gift `a9235d0`, notification `feaae89`, main-ui `3673fa4`, caro-ui `516a143`; `plexo-common-go` `v0.1.4` (`8a1ee97`); bản clone `/srv/plexo/dev` ở `224c9d0` (người dùng đã chạy `setup-stack.sh dev` + `start-stack.sh dev`).
- **Tài khoản / dữ liệu test**: tạo qua API, tên bắt đầu bằng `claude_`; dữ liệu test tiền tố `TEST` / `test.`; danh sách ở mục 5, mật khẩu chỉ ở file ghi chú môi trường test (không commit).
- **Cách test** (cột *Cách*): `Unit` — test Go trong repo service, chạy local; `REG` — bộ hồi quy `tests/regression`; `WS` — kịch bản WebSocket tạm viết bằng helper của bộ hồi quy (build tag riêng, chạy xong xóa, không commit); `UI` — trình duyệt built-in của Claude (`claude_dev`) với đối thủ là script (`claude_dev_2`); `API` — `curl` theo đúng lệnh trong `docs/operations.md`; `SSH` — xem server qua SSH (chỉ đọc, trừ ca D2 người dùng cho phép dừng / bật Postgres dev).
- **Ký hiệu**: ✅ đạt · ❌ lệch spec (ghi ở mục 4) · ⚠️ đạt nhưng có điểm cần lưu ý · ⏭ chưa chạy (ghi lý do).

### Bộ hồi quy

```bash
cd tests/regression
go test -count=1 -json . -args -env dev | go run ./internal/report
```

`tests/regression` ở commit `0b369df`. Lượt `r1224001637`, 25/25 ✅ (khoảng 45 giây). Dev không có mùa đang diễn ra lúc chạy → R22 kiểm nhánh nghỉ giữa mùa. Chạy lần 2 (lượt `r1224003621`) trong mùa test `TEST Claude D2 Phase 3`: 25/25 ✅, R22 nhánh có mùa — X +40 (adjust 20, vé `plus_100` bị trừ), O 0 (vé không bị trừ). Lượt 3 `r1224010116` sau khi người dùng chạy `stop` / `down` / `start` stack (P4-06): 25/25 ✅.

| Nhóm | Spec | Số ca | ✅ | ❌ | ⏭ |
|---|---|---|---|---|---|
| Tài khoản | 0001 | 4 | 4 | 0 | 0 |
| Ứng dụng mở rộng | 0003 | 1 | 1 | 0 | 0 |
| Ví | 0007 | 3 | 3 | 0 | 0 |
| Giftcode | 0008, 0011 | 6 | 6 | 0 | 0 |
| Caro | 0004–0006, 0009–0011 | 8 | 8 | 0 | 0 |
| Bảo mật | architecture | 3 | 3 | 0 | 0 |
| **Tổng** | | **25** | **25** | **0** | **0** |

| ID | Nhóm | Ca | Kết quả | Bằng chứng |
|---|---|---|---|---|
| R01 | Tài khoản | Đăng ký, đăng nhập, cookie phiên | ✅ | 201 đăng ký; đăng nhập chữ hoa → 200; cookie HttpOnly, Secure |
| R02 | Tài khoản | Sai thông tin đăng nhập | ✅ | cả hai 401 `AUTH_INVALID_CREDENTIALS` |
| R03 | Tài khoản | Đăng xuất chỉ hủy phiên hiện tại | ✅ | logout 204; phiên 1 → 401, phiên 2 → 200 |
| R04 | Tài khoản | WebSocket đóng khi phiên đăng xuất | ✅ | lỗi `AUTH_UNAUTHENTICATED`, đóng mã 4401 |
| R05 | Ứng dụng mở rộng | Danh sách ứng dụng có Caro | ✅ | 1 ứng dụng; `caro` → `/games/caro` |
| R06 | Ví | Ví tài khoản mới, chưa đăng nhập | ✅ | balance 0, held 0; chưa đăng nhập → 401 |
| R07 | Ví | Không xem giao dịch của người khác | ✅ | chủ ví 200; người khác 404 `WALLET_TRANSACTION_NOT_FOUND` |
| R08 | Ví | Sổ ví cuối lượt | ✅ | 4 tài khoản: số dư = tổng giao dịch, không âm, held 0 |
| R09 | Giftcode | Nhập giftcode | ✅ | nhập có khoảng trắng / chữ thường → 200 succeeded, +25 |
| R10 | Giftcode | Nhập lại giftcode | ✅ | lần 2 → 409 `GIFT_CODE_ALREADY_REDEEMED`, số dư không đổi |
| R11 | Giftcode | Nhập đồng thời | ✅ | 1×200, 2×202, 2×409; `redeemed_count` 1; +11 một lần |
| R12 | Giftcode | Code không có / tắt / hết hạn / hết lượt | ✅ | 404 / 404 / 410 / 409 đúng mã |
| R13 | Giftcode | Quà nhiều phần (PXC + vé) | ✅ | +13 PXC; vé `minus_50` +1, `plus_100` +2 |
| R14 | Giftcode | Handler lỗi tạm, quản trị gọi lại | ✅ | 202 processing; nhập lại 409; sửa handler + gọi lại → succeeded |
| R15 | Caro | Chơi với máy | ✅ | rules 15 / 5 / lượt 30s; bot đi sau nước 1 |
| R16 | Caro | Ghép phòng Đấu, mức cược | ✅ | 30–60 và 20–50 → stake 50 cả hai phía |
| R17 | Caro | Phòng tự tạo, vào bằng mã | ✅ | mã 6 ký tự; vào bằng mã chữ thường có khoảng trắng |
| R18 | Caro | Trận có cược: giữ / chia tiền | ✅ | cược 10: giữ 10 mỗi người; X thắng +10, O −10 |
| R19 | Caro | Đầu hàng, thoát trận | ✅ | resign / left đúng kết quả, phòng đúng trạng thái |
| R20 | Caro | Kết nối lại giữa trận | ✅ | `active_match_uuid` khớp; `match.sync` → 2 nước, playing |
| R21 | Caro | Lịch sử, chi tiết, thống kê | ✅ | trận có trong lịch sử; người khác 404; `/me` +1 |
| R22 | Caro | Điểm xếp hạng và vé | ✅ | nghỉ giữa mùa: rating null, vé không bị trừ |
| R23 | Bảo mật | Health, API nội bộ không ra ngoài | ✅ | 4 health 200; API nội bộ qua địa chỉ công khai 404 |
| R24 | Bảo mật | Admin key sai / của service khác | ✅ | 403 `AUTH_INVALID_ADMIN_KEY`; API người dùng chỉ với admin key → 401 |
| R25 | Bảo mật | CORS | ✅ | origin lạ không có ACAO; origin dev khớp, credentials true |

## 2. Tổng hợp

| Nhóm | Tiêu chí | Số ca | ✅ | ❌ | ⚠️ | ⏭ |
|---|---|---|---|---|---|---|
| Bộ hồi quy | D14 | 25 | 25 | 0 | 0 | 0 |
| P3. Nợ kỹ thuật Caro (M3) | D2–D5 | 11 | 11 | 0 | 0 | 0 |
| P4. CI, log, script stack (M4) | D6, D7, D16, D17 | 7 | 7 | 0 | 0 | 0 |
| P7. Tài liệu vận hành (M7) | D13 | 9 | 9 | 0 | 0 | 0 |
| **Tổng** | | **52** | **52** | **0** | **0** | **0** |

## 3. Ca kiểm thử

### P3. Nợ kỹ thuật Caro — M3 ([spec 0005](../../docs/specs/0005-caro-gameplay.md) mục 3, 5, 8)

| ID | Trường hợp | Cách | Hành động | Mong đợi (spec) | Kết quả | Bằng chứng / ghi chú |
|---|---|---|---|---|---|---|
| P3-01 | Lưu trận vào Postgres lỗi → tự thử lại, không khởi động lại service (D2) | WS, SSH | Mùa test đang diễn ra; hai tài khoản `claude_r1224003405_p1/p2` ghép phòng *Đấu* không cược → trận xếp hạng `01a2a3f7`; Claude dừng `plexo-dev-postgres` 10 giây rồi bật lại (người dùng cho phép); trận kết thúc do hết giờ ngay sau khi Postgres chạy lại | Lưu lỗi → service giữ trận, thử lưu lại mỗi phút; lưu được thì trận vào lịch sử, có điểm xếp hạng | ✅ | Log caro: 00:34:41 `persist match failed` (`57P01` — kết nối cũ trong pool sau khi Postgres khởi động lại) → 00:35:13 `pending matches persisted count=1`; service không khởi động lại (container *Up 24 minutes*). DB (chỉ đọc): trận có trong `matches` (`o_win`, `timeout`, mùa test) và 2 dòng `match_ratings` (+20 / −20). `match.rated` không quan sát được trên dev vì client test đã đóng kết nối — đã kiểm ở local (M3). Lần thử chặn đúng một bảng bằng trigger không chạy (thao tác trực tiếp lên DB, ngoài phạm vi được cho phép) — không cần vì ca đã đạt |
| P3-02 | Khóa trận trong bộ nhớ được dọn sau khi trận kết thúc — số khóa không tăng sau N trận (D3) | Unit (local) | Test tạm trong `plexo-caro-game-service` (`internal/service`, chạy với `-race`): 200 trận liên tiếp qua service thật (fake DB / Redis) — 40 thắng 5 quân, 40 đầu hàng, 40 thoát trận, 40 hết giờ, 40 với máy; mỗi trận pvp có hai nước gửi đồng thời cùng `seq`; đếm số khóa sau từng trận | Không còn khóa nào sau mỗi trận | ✅ | Số khóa lớn nhất sau mỗi trận 0, cuối cùng 0; hai unit test có sẵn (`TestMatchLocksAreReleased`, `TestKeyedMutexSerializesAndCleansUp`) đạt. Kiểm ngược: tạm bỏ dòng xóa khóa → test báo đỏ (199 / 200 khóa) — test bắt được lỗi. Khóa là `sync.Mutex` trong bộ nhớ service (không nằm trong Redis) nên trên dev không đếm trực tiếp được. Bổ sung trên dev (Redis chỉ đọc, sau 110 trận): trạng thái trận đã kết thúc được dọn hết — `caro:match:*` 0 key, `caro:user_match:*` 0, `caro:matches:active` không còn, `caro:room:*` 0 |
| P3-03 | Đối thủ tải lại nhanh (2 giây) → mình không thấy *mất kết nối* (D4) | WS | Trận phòng tự tạo; X đóng WS 2 giây rồi mở lại, `match.sync` | Không gửi `opponent.disconnected` (dưới 5 giây); X thấy `opponent_online = true` | ✅ | O không nhận `opponent.disconnected` trong 7 giây; `match.state` của X: `opponent_online = true`, `ranked = false` |
| P3-04 | Đối thủ mất kết nối thật (D4) | WS | X đóng WS, đo thời gian tới khi O nhận báo | `opponent.disconnected` sau 5 giây (`game.opponent_offline_grace`) | ✅ | O nhận sau 5,0 giây |
| P3-05 | Mình tải lại khi đối thủ đang mất kết nối; đối thủ quay lại (D4) | WS | Tiếp P3-04: O đóng rồi mở lại WS, `match.sync`; sau đó X mở lại | O thấy `opponent_online = false` ngay; X quay lại → O nhận `opponent.reconnected` | ✅ | `opponent_online = false`; `opponent.reconnected` đến O; X thấy `opponent_online = true` |
| P3-06 | Nhãn *Mất kết nối* cạnh tên đối thủ trên màn chơi (D4) | UI | `claude_dev` (trình duyệt) vào phòng của `claude_dev_2` (script); script đóng WS 2 giây, rồi đóng 12 giây | Tải lại nhanh: không có nhãn; mất kết nối > 5 giây: nhãn cạnh tên đối thủ, ô trạng thái giải thích đồng hồ vẫn chạy; bàn cờ không dịch | ✅ | Ảnh lúc đối thủ đóng WS 2 giây: không nhãn; 5 giây sau khi đóng lần 2: nhãn *Mất kết nối* cạnh *Claude Dev 2*, ô trạng thái "Đối thủ mất kết nối…"; vị trí bàn cờ giữ nguyên |
| P3-07 | Nhãn *Đang kết nối lại…* cạnh tên mình (D4) | UI | Trận với máy; đóng WebSocket của trang bằng script trong trang | Nhãn cạnh tên mình, bàn cờ khóa, không dịch; kết nối lại thì nhãn mất | ✅ | Nhãn xuất hiện sau 0,1 giây trong hàng "Claude Dev ✕ Bạn Đang kết nối lại… 0:27", mất sau 1,3 giây (kết nối lại); `top` của bàn cờ không đổi (122px) |
| P3-08 | Trận kết thúc trước khi trang kịp đồng bộ — giao thức (D5) | WS | O đầu hàng ngay khi trận bắt đầu; X gửi `match.sync` sau 2 giây; đọc chi tiết trận | `match.sync` → `MATCH_NOT_FOUND`; `GET /matches/{uuid}` có kết quả | ✅ | `MATCH_NOT_FOUND`; chi tiết trận 200 `x_win`, `resign`, `outcome = win` |
| P3-09 | Đối thủ đầu hàng ngay khi trận bắt đầu — màn chơi (D5) | UI | Script đầu hàng ngay khi nhận `match.started` (trận `01a2a3ee`) | Trang chơi hiện hộp kết quả đúng | ✅ | Hộp *Chiến thắng — Đối thủ đầu hàng.*, 0 nước; console không lỗi |
| P3-10 | Mở lại đường dẫn `/play` của trận đã kết thúc (D5) | UI | Mở `/games/caro/play/01a2a3ec-…` (trận đã lưu) | Hộp kết quả như lúc trận vừa kết thúc, không hiện *Trận đấu không còn diễn ra* | ✅ | Hộp *Chiến thắng*, nút *Về sảnh* (không còn ở phòng). Trận này thắng do đối thủ hết giờ — câu *Đối thủ đầu hàng.* đúng spec 0005 mục 4 (bảng lý do kết thúc) |
| P3-11 | `ranked` và điểm khi có mùa | REG, WS | Bộ hồi quy lần 2 trong mùa test; trận P3-01 | Trận *Đấu* trong mùa có điểm; ngoài mùa `ranked = false`, `rating = null` | ✅ | R22 lần 2: X +40, O 0; P3-03: `ranked = false` ngoài mùa / phòng tự tạo |

### P4. CI, log và script stack — M4

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Bằng chứng / ghi chú |
|---|---|---|---|---|---|---|
| P4-01 | Mọi thay đổi đã lên dev (D17) | SSH, API | So `develop` trên GitHub với bản local; xem container / file log trên server; `/health` 5 BE | 7 repo đã push và CD xong, service chạy bản mới | ✅ | `develop` remote = local ở cả 7 repo; container BE / FE tạo lại 2026-12-24 ~00:10; `/health` 5 BE 200. Kết quả từng job trên GitHub Actions không xem được (máy không đăng nhập `gh`) — người dùng xác nhận CD xong |
| P4-02 | Lỗi gửi Telegram không làm job báo đỏ (D6) | Đọc workflow | Rà `.github/workflows` của 8 repo | Mọi bước gửi Telegram có `continue-on-error: true` + `curl --retry` | ✅ | 7 repo source code: `notification.yaml` + `release.yaml`; `plexo-common-go`: 1 file — đều có. Không giả lập lỗi Telegram thật trên CI |
| P4-03 | File log BE xoay vòng, giới hạn dung lượng (D7) | SSH | Đọc khối `log` trong config của 5 service; liệt kê `service/*/tmp` | `rotate: daily`, `max_size_mb: 100`; file `console-<ngày>.log` | ✅ | 5 service đúng cấu hình; mỗi service ghi `console-2026-12-24.log`. File `console.log` cũ (trước M4) không còn ghi — `clean-logs.sh` xóa sau 14 ngày |
| P4-04 | Log container giới hạn (D7) | SSH | `docker inspect` (chỉ đọc) mọi container `plexo-dev-*` | `json-file`, `max-size 10m`, `max-file 3` | ✅ | 11/11 container đúng |
| P4-05 | `setup-stack.sh dev` + `start-stack.sh dev` trên server (D16) | Người dùng | Người dùng chạy sau khi pull `plexo` (2026-12-23 23:22) | Sinh lại cấu hình, stack chạy | ✅ | Người dùng báo ổn; script mới có trên server, cấu hình log mới có hiệu lực (P4-03) |
| P4-06 | `stop-stack.sh` / `down-stack.sh` → `start-stack.sh` trên dev, không mất dữ liệu (D16) | Người dùng, API, SSH | Claude ghi số liệu trước (`stats/overview`); người dùng chạy cả ba script trên server (2026-12-24); Claude so lại, kiểm `/health`, đăng nhập tài khoản cũ, chạy bộ hồi quy | Stack chạy lại đủ, dữ liệu giữ nguyên | ✅ | Người dùng báo ba script chạy tốt. Trước / sau: 30 người chơi, 110 trận (82 online, 28 với máy) — khớp; 11 container `plexo-dev-*` tạo lại (*Up 3 minutes*); `/health` 5 BE 200, main-ui 200; `claude_dev` đăng nhập 200, ví 1.000 PXC, 9 trận trong lịch sử như trước; bộ hồi quy lượt `r1224010116` 25/25 ✅ |
| P4-07 | Cron dọn log trên server | SSH / người dùng | Người dùng đặt dòng cron trong crontab của root theo [`deployment.md` → Cron](../../docs/deployment.md#cron) | Có đúng dòng `clean-logs.sh dev`, log ra `/var/log/plexo-dev-clean-logs.log` | ✅ | `crontab -l` của root (người dùng dán): đúng dòng trong tài liệu. Chưa tới lần chạy đầu (Chủ nhật 3:00) |

### P7. Tài liệu vận hành nghiệp vụ — M7 ([`operations.md`](../../docs/operations.md))

Chạy đúng lệnh trong tài liệu (đổi giá trị mẫu sang dữ liệu test), admin key đọc vào biến shell, không in ra.

| ID | Mục | Hành động | Kết quả | Bằng chứng |
|---|---|---|---|---|
| P7-01 | 2.1 Tạo code PXC | Code `TESTOPS12240025` (5 PXC, 5 lượt, có hạn) | ✅ | 201, đúng `max_redemptions`, `expires_at` |
| P7-02 | 2.1 Code vé điểm, tạo hàng loạt | Code vé `minus_100 ×2, plus_50 ×1`; `quantity: 3` | ✅ | Code vé tạo được, nhập → succeeded; 3 code sinh ngẫu nhiên |
| P7-03 | 2.1 Tìm và xem code | Lọc danh sách theo `code`, xem chi tiết; nhập code rồi xem lại | ✅ | `redeemed_count` 0 → 1 |
| P7-04 | 2.1 Sửa code | Gia hạn + thêm lượt; bỏ hạn / bỏ giới hạn; tắt | ✅ | `expires_at`, `max_redemptions` đổi đúng, về `null`; `is_active = false` |
| P7-05 | 2.2 Lượt nhập, gọi lại lượt đã đủ quà | Xem lượt nhập; `retry` lượt `succeeded` | ✅ | Lượt có `parts[]`; `409 GIFT_REDEMPTION_NOT_RETRYABLE` |
| P7-06 | 2.2 + 2.3 Handler lỗi → gọi lại hàng loạt | Handler `test.ops12240025` URL sai → nhập code → sửa URL → vòng gọi lại hàng loạt | ✅ | Lượt `failed`, `last_error` 404 → sau khi sửa: `succeeded`; ví tài khoản test 7 PXC (5 + 2) |
| P7-07 | 2.3 Tắt handler | `PATCH is_active: false` | ✅ | `is_active = false` |
| P7-08 | 2.4 Mùa, 2.5 ứng dụng mở rộng | Tạo / đổi tên / đổi lịch / xóa mùa (năm 2030); thêm / sửa / xóa ứng dụng `test-ops12240025` | ✅ | Mùa `upcoming` → đổi đúng → DELETE 204; ứng dụng tạo tắt sẵn → sửa → DELETE 204 |
| P7-09 | 2.6 Tra cứu | User theo UUID; thống kê tổng; số trận theo ngày | ✅ | Đúng tài khoản test; `total_players 25`, `total_matches 100`; 5 ngày theo `Asia/Ho_Chi_Minh` |

## 4. Lỗi phát hiện

| # | Ca | Repo | Lỗi | Mức | Xử lý |
|---|---|---|---|---|---|
| 1 | P3-01 | `plexo-caro-game-service` | Sau một lần kiểm tra lại phiên lỗi tạm (admin-service không phản hồi lúc Postgres dừng), vòng `keepAlive` của kết nối WebSocket thoát → kết nối đó không còn ping, không kiểm tra lại phiên tới khi đóng. Có từ Phase 1, không thuộc thay đổi của Phase 3 | Thấp (chỉ xảy ra khi admin-service lỗi; ảnh hưởng một kết nối) | Ghi vào [Backlog](Backlog.md) |
| 2 | P3-01 | `plexo-common-go`, mọi BE | Kết nối cũ trong pool lỗi `57P01` sau khi Postgres khởi động lại: wallet / gift `/health` 503 vài giây, caro lưu trận lỗi lần đầu | Đã biết (Backlog từ M4) | Thêm bằng chứng dev vào mục Backlog có sẵn |

Không có lỗi ở phần Phase 3 thay đổi. Ghi nhận thêm: dừng hẳn Postgres làm cả hệ thống ngừng (admin-service không xác thực được phiên) — đúng thiết kế, không phải cách giả lập D2 (D2 chỉ cần caro lưu lỗi).

## 5. Dữ liệu test đã tạo trên dev

- Bộ hồi quy: lượt `r1224001637`, `r1224003621`, `r1224010116` — mỗi lượt 4 tài khoản `claude_<lượt>_{auth,wnew,p1,p2}`, giftcode `TESTR<lượt><số>` (đã tắt), handler `test.claude_down` (dùng lại, đã tắt).
- Kịch bản WS M3: `claude_r1224001955_p1/p2` (3 trận phòng tự tạo không cược); D2: `claude_r1224003405_p1/p2` (trận xếp hạng `01a2a3f7`).
- Trình duyệt: `claude_dev` với `claude_dev_2` — 3 trận phòng tự tạo không cược (`01a2a3ec`, `01a2a3ed`, `01a2a3ee`); `claude_dev` 2 trận với máy (`01a2a3fb`, `01a2a3fc`).
- `operations.md`: tài khoản `claude_ops12240025` (ví 7 PXC, vé `minus_100` ×2, `plus_50` ×1); giftcode `TESTOPS12240025`, `TESTOPST12240025`, `TESTOPSH12240025` + 3 code sinh ngẫu nhiên — đã tắt hết; handler `test.ops12240025` (đã tắt); mùa `TEST ops mùa` và ứng dụng `test-ops12240025` (đã xóa).
- Mùa `TEST Claude D2 Phase 3` (2026-12-23 17:33:40 – 17:37:15 UTC, đã kết thúc sớm; mùa đã bắt đầu không xóa được — hiện trong danh sách mùa).
- Postgres dev bị dừng / bật một lần (2026-12-24 00:34:12 – 00:34:22, người dùng cho phép); không sửa dữ liệu trực tiếp trên DB.

## 6. Đối chiếu Definition of Done

| # | Tiêu chí | Kết quả | Căn cứ |
|---|---|---|---|
| D1 | 14 mục ở mục 2 đã làm; 13 mục từ Backlog đã xóa | ✅ | `Backlog.md` không còn mục `[Phase 3]` (chỉ còn dòng chú thích ký hiệu); mục hoãn M5 / M6 đã chuyển lại Backlog không gắn nhãn |
| D2 | Trận lưu lỗi được thử lại định kỳ, không khởi động lại service | ✅ | P3-01 |
| D3 | Khóa trận được dọn sau khi trận kết thúc | ✅ | P3-02 — unit test + 200 trận, số khóa luôn 0 (local; trên dev không đếm được) |
| D4 | Tải lại khi đối thủ offline thấy đúng; tải lại không làm đối thủ thấy chớp *mất kết nối* | ✅ | P3-03 – P3-07 |
| D5 | Đối thủ đầu hàng trước khi `/play` đồng bộ xong → vẫn thấy kết quả đúng | ✅ | P3-08 – P3-10 |
| D6 | Lỗi gửi Telegram không làm job báo đỏ | ✅ | P4-02 (cấu hình 8 repo) |
| D7 | Log file BE và log container có giới hạn | ✅ | P4-03, P4-04 |
| D8–D11 | Giám sát, sao lưu, đổi secret, dựng lại dev | — | Hoãn (M5, M6), không tính vào Phase 3 |
| D12 | Quy trình phát hành nhiều repo | ✅ | [`release.md`](../../docs/release.md), [`releases/`](../../docs/releases/README.md) (M7, đã duyệt) |
| D13 | Tài liệu vận hành nghiệp vụ, mỗi thao tác đã chạy trên dev | ✅ | P7-01 – P7-09 |
| D14 | Bộ hồi quy có commit, một lệnh, đạt toàn bộ trên dev | ✅ | Mục 1 — 25/25 ở cả ba lượt |
| D15 | Mẫu phase, đối chiếu spec – yêu cầu gốc, mục lục quyết định, thuật ngữ | ✅ | [`Mẫu tài liệu phase.md`](M%E1%BA%ABu%20t%C3%A0i%20li%E1%BB%87u%20phase.md), [`Quyết định.md`](Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md), [`glossary.md`](../../docs/glossary.md); bảng *Đối chiếu yêu cầu* dùng ở M3, M4, M7 |
| D16 | Một lệnh chạy / tắt / gỡ stack; gỡ không mất dữ liệu | ✅ | Local (M4); dev: P4-05, P4-06 |
| D17 | Build / lint / test sạch ở repo đổi; mọi thay đổi đã lên dev | ✅ | P4-01; build / vet / test / lint local ở M3, M4 |
