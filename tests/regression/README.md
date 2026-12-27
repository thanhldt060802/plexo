# Bộ kiểm thử hồi quy

25 ca kiểm **luồng chính đi qua mọi service** — tài khoản, ví, giftcode, một trận Caro đầy đủ có cược, bảo mật — để biết một thay đổi có làm hỏng phần cũ không. Bộ test là client bên ngoài (REST + WebSocket), kiểm đúng contract trong [`docs/contracts/`](../../docs/contracts/) (nghiệp vụ ở [`docs/specs/`](../../docs/specs/README.md)); không import code của repo service.

Không thay cho kiểm thử phần vừa đổi: phase nào đổi chỗ nào vẫn test kỹ chỗ đó (cả giao diện) trong `test.md` của phase (`task-phases/phase-<NN>/test.md`). Thiết kế và lý do: [Phase 3 - Checkpoint 1](../../task-phases/legacy/ph-03/checkpoint-1.md).

## Khi nào chạy

- Sau mỗi thay đổi BE đã lên dev (hoặc trên local trước khi push).
- Cuối mỗi phase — kết quả dán vào `test.md` của phase.
- Trước khi phát hành prod (chạy trên dev với đúng các phiên bản sắp phát hành).

## Chạy

Cần Go 1.26+. Trong thư mục này:

```bash
go run ./internal/genconfig local             # lần đầu / khi secret đổi: sinh config.local.json
go test -count=1 . -args -env local           # cả bộ (local khoảng 15 giây, dev khoảng 45 giây)
go test -count=1 -run 'TestR18' . -args -env local   # một ca
go test -count=1 -json . -args -env dev | go run ./internal/report   # bảng markdown kết quả
```

- `-env local | dev` chọn `config.<env>.json`. **Không có prod**: `-env prod` bị từ chối, URL chứa domain prod → dừng trước request đầu tiên.
- Local: chạy đủ hạ tầng và 4 BE (admin, wallet, gift, caro) như [`development.md`](../../docs/development.md); FE không cần.

## Cấu hình (`config.<env>.json`, gitignore)

Cùng cách `setup-stack.sh` sinh cấu hình service — mỗi môi trường một **file mẫu có placeholder** (commit), lệnh sinh ra file thật (không commit):

| Môi trường | File mẫu | File sinh ra | Secret lấy từ |
|---|---|---|---|
| local | `config.json.local.example` | `config.local.json` | `scripts/.secrets/local.env` (có sẵn sau `setup-stack.sh local`) |
| dev | `config.json.dev.example` | `config.dev.json` | `scripts/.secrets/dev.env` — chép từ server `/srv/plexo/dev/scripts/.secrets/dev.env` về đúng đường dẫn này |

```bash
go run ./internal/genconfig local|dev
```

- Chuỗi `"{<tên>}"` có trong file lưu secret được thay bằng giá trị; không có → giữ nguyên và báo *THIẾU*. Lệnh chỉ đọc file lưu secret (không sinh / sửa secret), không in giá trị, tạo lại file từ đầu mỗi lần (quyền `600`), không có prod.
- Đổi URL / cookie → sửa file mẫu; secret đổi → chạy lại lệnh. Tên placeholder theo `scripts/placeholders.reqvar`.

| Khóa | Ý nghĩa |
|---|---|
| `services.*` | URL công khai từng BE (local mỗi service một cổng, dev chung domain API) |
| `ws_url`, `origin` | WebSocket Caro và `Origin` của FE được phép |
| `cookie_name` | Tên cookie phiên (`plexo_session` local, `plexo_<env>_session` server) |
| `admin_keys.admin / gift / caro` | Admin key từng service (`private.service.<repo>.auth.admin_api_key`) |
| `gift_wallet_key` | Khóa nội bộ gift → wallet (`shared.service.internal.gift.wallet.api_key`), chỉ R14 dùng để "sửa" handler test; để trống thì R14 bỏ phần phục hồi |

Không cần key nội bộ khác, mật khẩu DB hay SSH.

## Dữ liệu test

Mỗi lượt có **mã lượt** `r<MMDDHHmmss>` trong tên dữ liệu — không phụ thuộc lượt trước, không đụng dữ liệu người dùng. Mọi thay đổi qua API.

| Dữ liệu | Quy ước | Sau khi chạy |
|---|---|---|
| Tài khoản (4 / lượt) | `claude_<mã lượt>_<vai>`: `auth`, `p1`, `p2` dùng chung giữa các ca, `wnew` riêng cho R06 (mỗi ca trả người chơi về trạng thái rảnh) | Để lại — chưa có API xóa User |
| Giftcode | `TEST<MÃ LƯỢT><số>` | Tắt |
| Handler `test.claude_down` (R14) | Tạo nếu chưa có; mỗi lần chạy đặt lại về URL lỗi rồi sửa | Tắt |
| Mùa xếp hạng | **Không tạo** (mùa đã bắt đầu không xóa được); R22 kiểm theo mùa đang có | — |

R16, R22 ghép phòng *Đấu*: nếu trên dev đang có người khác tìm trận cùng lúc, ca báo *ghép nhầm đối thủ* — chạy lại.

## Danh sách ca

*Nguồn* = ca trong [`Phase 2 - Kiểm thử.md`](../../task-phases/legacy/ph-02/test.md) được gộp vào.

| ID | Nhóm | File | Kiểm gì | Nguồn |
|---|---|---|---|---|
| R01 | Tài khoản | `r01_account_test.go` | Đăng ký; đăng nhập bằng username viết hoa; cookie phiên `HttpOnly`, `SameSite` (dev thêm `Secure`) | A01, A07, N07 |
| R02 | Tài khoản | | Sai mật khẩu / username không có → cùng 401 `AUTH_INVALID_CREDENTIALS` | A08 |
| R03 | Tài khoản | | Đăng xuất phiên 1 → phiên 1 401, phiên 2 vẫn 200 | A11 |
| R04 | Tài khoản | | WebSocket của phiên đã đăng xuất: đi nước → `AUTH_UNAUTHENTICATED`, đóng 4401 | A18 |
| R05 | Ứng dụng mở rộng | | Danh sách ứng dụng mở rộng có Caro, chỉ ứng dụng đang bật | C01 |
| R06 | Ví | `r06_wallet_test.go` | Ví tài khoản mới 0 / 0; chưa đăng nhập 401 | I01, I02 |
| R07 | Ví | | Người khác xem giao dịch → 404 `WALLET_TRANSACTION_NOT_FOUND` | I04 |
| R08 | Ví | `z_ledger_test.go` | Cuối lượt, mọi tài khoản của lượt: số dư = tổng giao dịch, không âm, không còn khoản giữ | N08 |
| R09 | Giftcode | `r09_giftcode_test.go` | Nhập code dạng `" test-…"` → 200 `succeeded`, số dư tăng | J01, J04 |
| R10 | Giftcode | | Nhập lại → 409 `GIFT_CODE_ALREADY_REDEEMED`, số dư không đổi | J05 |
| R11 | Giftcode | | 5 request song song → đúng một 200, còn lại 202 / 409, quà trao một lần | J11 |
| R12 | Giftcode | | Không có / tắt → 404; hết hạn → 410; hết lượt → 409 | J06–J08 |
| R13 | Giftcode | | Code 2 phần PXC + vé điểm | J10, M01 |
| R14 | Giftcode | | Phần quà gặp handler lỗi tạm → 202 `processing`, nhập lại 409; sửa handler, quản trị gọi lại → đủ quà, mỗi phần một lần | J18 |
| R15 | Caro | `r15_caro_test.go` | `session.ready.rules`; chơi với máy: mình cầm X, máy đi ngay sau | D03, D05, D07 |
| R16 | Caro | | Phòng *Đấu*: 30–60 gặp 20–50 → ghép, mức cược 50 | E07, E11, E13 |
| R17 | Caro | | Phòng tự tạo: mã 6 ký tự không có ký tự dễ nhầm; vào bằng mã chữ thường có khoảng trắng | F01, F02 |
| R18 | Caro | | Trận cược 10 tới khi thắng 5 quân: giữ tiền lúc bắt đầu, người thắng +10 / người thua −10, phòng về `ready_check` | G01, G03, K01, K02 |
| R19 | Caro | | Đầu hàng → bên kia thắng, về phòng chờ; khách thoát trận → thua, khách rời phòng, chủ phòng về `waiting` | G06, G07 |
| R20 | Caro | | Mất kết nối giữa trận, kết nối lại: `active_match_uuid`, `match.sync` đủ nước | D09 |
| R21 | Caro | | Trận vừa chơi có trong lịch sử, chi tiết đủ nước, người khác 404, `/me` tăng số trận | H01, H03, H04 |
| R22 | Caro | | Trận *Đấu* cả hai dùng vé `plus_100`: đang có mùa → người thắng được gấp đôi, vé bị trừ; người thua không bị trừ vé. Nghỉ giữa mùa → `rating = null`, vé không bị trừ | L08, L11, M06, M07 |
| R23 | Bảo mật | `r23_security_test.go` | `/health` mọi BE; API nội bộ qua địa chỉ công khai → 404 | N01, N03, I09 |
| R24 | Bảo mật | | Admin key sai / của service khác → 403; `/me`, `/tickets` chỉ với admin key → 401 | J16, N04, N05 |
| R25 | Bảo mật | | CORS: origin lạ không có `Access-Control-Allow-Origin`; FE có, kèm credentials | N06 |

## Thêm / sửa ca

- **Đổi nghiệp vụ / contract ở luồng có trong bảng trên → sửa ca trong cùng thay đổi** (như spec, prototype).
- Tên hàm `TestR<NN>_<mô_tả>`; comment đầu hàm ghi spec và ca nguồn; bằng chứng ghi bằng `t.Log` (dòng cuối là tóm tắt kết quả); cập nhật bảng trên và `internal/report/groups.go` (nhóm, tên ca trong báo cáo).
- Ca phải trả tài khoản dùng chung về trạng thái rảnh (rời phòng, không để trận dở) — dùng `defer leaveRoom`.
- Không thêm ca phải chờ theo luật dài (hết lượt 30 giây, hạn phòng 60 giây, job chạy mỗi phút): các ca đó thuộc kiểm thử phần vừa đổi.
