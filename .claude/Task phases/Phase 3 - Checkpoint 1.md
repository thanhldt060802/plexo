# PHASE 3 — Checkpoint 1: bộ kiểm thử hồi quy (M2)

> Trạng thái: **đã triển khai** (2026-12-23) — duyệt 2026-12-23. Bộ test: [`tests/regression/`](../../tests/regression/README.md). Yêu cầu: [`Phase 3.md`](Phase%203.md) mục 14, tiêu chí D14. Nguồn ca: [`Phase 2 - Kiểm thử.md`](Phase%202%20-%20Kiểm%20thử.md).
> File này chỉ ghi phần kỹ thuật; quy tắc nghiệp vụ ở spec.

## Kết quả duyệt

- *(Quyết định 2026-12-23)* Bộ hồi quy **thu gọn khoảng 25 ca** — các luồng chính đi qua mọi service, nhất là luồng tiền và bảo mật; không chuyển toàn bộ 143 ca API / WS của Phase 2 (tốn công giữ khớp spec, nhiều ca phải chờ dễ chập chờn).
- Duyệt cả 3 điểm ở mục 6 theo đề xuất, không đổi (2026-12-23): `tests/regression/` trong repo `plexo`, Go + `go test`, 25 ca ở mục 3.

### Thay đổi khi triển khai (2026-12-23)

- Mỗi ca là một hàm `TestR<NN>_<mô_tả>` (chạy một ca: `-run TestR18`) thay cho subtest `Test/R18`; các ca chạy **tuần tự** (không `t.Parallel`) — cả bộ chỉ khoảng 15 giây local / 45 giây dev nên không cần song song, tuần tự thì R08 (sổ ví cuối lượt, file `z_ledger_test.go`) chạy sau cùng và các ca không tranh nhau tài khoản.
- Tài khoản dùng chung trong lượt theo vai (`auth`, `p1`, `p2`) + 1 tài khoản mới cho R06 — 4 tài khoản / lượt.
- Danh sách ca sống ở `tests/regression/README.md` (bảng mục 3 dưới đây là bản lúc duyệt); báo cáo có cột *Nhóm* và bảng tổng hợp theo nhóm (người dùng yêu cầu).
- Module Go đặt tên `plexo-regression-test` (người dùng yêu cầu).
- *(Người dùng yêu cầu)* `config.<env>.json` **sinh từ file mẫu theo môi trường** thay vì điền tay (mục 2.2), cùng cách `setup-stack.sh`: `config.json.local.example` / `config.json.dev.example` chứa placeholder `{<tên secret>}`, `go run ./internal/genconfig local|dev` thay bằng giá trị trong `scripts/.secrets/<env>.env` (dev: chép file lưu secret từ server về đúng đường dẫn đó).

## 1. Vai trò

Bộ hồi quy là một trong ba lớp kiểm tra:

| Lớp | Chạy khi nào | Bắt được gì |
|---|---|---|
| Unit test trong từng service (đã có) | Mỗi lần push (CI) | Lỗi logic bên trong một service |
| **Bộ hồi quy** | Sau thay đổi BE đã lên dev; cuối mỗi phase; trước khi phát hành prod | Thay đổi chỗ này làm hỏng luồng chính chỗ khác, lỗi giữa các service |
| Kiểm thử phần vừa đổi | Lúc làm và cuối phase (`Phase <n> - Kiểm thử.md`) | Phần mới đúng spec (kỹ, cả giao diện) |

Bộ hồi quy **không** thay cho lớp thứ ba: phase nào đổi chỗ nào vẫn test kỹ chỗ đó như Phase 2.

## 2. Thiết kế

### 2.1. Vị trí, công cụ

Thư mục `tests/regression/` trong repo `plexo` (điểm 1), một Go module riêng chạy bằng `go test` (điểm 2), WebSocket dùng `github.com/coder/websocket` (thư viện các service đang dùng). Không import code của repo service: bộ test là client bên ngoài, kiểm đúng contract trong spec.

```
tests/regression/
├── go.mod
├── README.md               # cách chạy, danh sách ca, quy ước dữ liệu
├── config.json.<env>.example  # mẫu có placeholder (commit); config.<env>.json sinh ra bị gitignore
├── internal/               # client REST / WebSocket, tạo dữ liệu test, in báo cáo
└── r_*_test.go             # một file một nhóm ở mục 3
```

- Tên test = ID ca: `go test -run 'Test/R11'` chạy một ca.
- Mỗi ca kiểm cột *Mong đợi*; số liệu thực tế ghi bằng `t.Log` làm bằng chứng. `go test -json` → bảng markdown `ID | Kết quả | Bằng chứng` dán vào tài liệu kiểm thử.
- Cả bộ chạy vài phút: không ca nào chờ theo luật dài (hết lượt 30 giây, hạn phòng 60 giây, job chạy mỗi phút) — các ca đó thuộc lớp thứ ba khi phần liên quan thay đổi.

### 2.2. Cấu hình và key

- `config.<env>.json` (gitignore): URL từng service (local mỗi service một cổng, dev chung domain API), URL WebSocket, `Origin` của FE, **admin key** của admin / wallet / gift / caro. Chọn bằng `-env local|dev` (mặc định `local`).
- Key lấy từ `scripts/.secrets/local.env` (local) và ghi chú môi trường test (dev) — không commit. Không cần key nội bộ, mật khẩu DB.
- **Chặn prod**: không nhận `-env prod`; URL chứa domain prod → dừng trước request đầu tiên.

### 2.3. Dữ liệu test

Mỗi lượt chạy có mã lượt (`r` + `MMDDHHmm`) trong tên dữ liệu, nên không phụ thuộc lượt trước và không đụng dữ liệu người dùng:

| Dữ liệu | Quy ước | Sau khi chạy |
|---|---|---|
| Tài khoản (khoảng 6 / lượt) | `claude_<mã lượt>_<vai>`, mật khẩu ngẫu nhiên chỉ giữ trong bộ nhớ | Để lại — chưa có API xóa User (Backlog) |
| Giftcode | Tiền tố `TEST<mã lượt>` | Tắt |
| Handler lỗi (R14) | Dùng lại `test.claude_down` (tạo nếu chưa có) | Tắt |
| Mùa | **Không tạo** — mùa đã bắt đầu không xóa được (spec 0010), mỗi lượt sẽ để lại một mùa trên dev | — |

Mọi thay đổi qua API; không sửa / xóa dữ liệu không do bộ test tạo.

## 3. Danh sách ca (25)

*Nguồn* = ca Phase 2 được gộp vào.

| ID | Nhóm | Kiểm gì | Mong đợi chính | Nguồn |
|---|---|---|---|---|
| R01 | Tài khoản | Đăng ký, đăng nhập bằng username viết hoa | 201; 200 + cookie phiên `HttpOnly; Secure; SameSite` (cookie chỉ kiểm ở dev) | A01, A07, N07 |
| R02 | Tài khoản | Sai mật khẩu / username không có | Cùng 401 `AUTH_INVALID_CREDENTIALS` | A08 |
| R03 | Tài khoản | Hai phiên, đăng xuất phiên 1 | Phiên 1 → 401, phiên 2 vẫn 200 | A11 |
| R04 | Tài khoản | WebSocket của phiên vừa đăng xuất | `AUTH_UNAUTHENTICATED`, đóng mã 4401 | A18 |
| R05 | Ứng dụng mở rộng | Danh sách ứng dụng | Có Caro, đang bật | C01 |
| R06 | Ví | Tài khoản mới; chưa đăng nhập | Số dư 0; 401 | I01, I02 |
| R07 | Ví | Xem giao dịch của người khác | Bị từ chối | I04 |
| R08 | Ví | **Sổ ví cuối lượt**: mọi tài khoản của lượt | Số dư = tổng giao dịch, không âm, không còn khoản đang giữ | N08 (phần đọc qua API) |
| R09 | Giftcode | Tạo code PXC, nhập dạng `" test-…"` | 200 `succeeded`; số dư tăng đúng | J01, J04 |
| R10 | Giftcode | Nhập lại | 409 `GIFT_CODE_ALREADY_REDEEMED`, số dư không đổi | J05 |
| R11 | Giftcode | 5 request song song cùng code | Một lượt nhập; quà trao một lần; còn lại 202 / 409 | J11 |
| R12 | Giftcode | Code không có / tắt; hết hạn; hết lượt | 404 `GIFT_CODE_NOT_FOUND`; 410 `GIFT_CODE_EXPIRED`; 409 `GIFT_CODE_EXHAUSTED` | J06–J08 |
| R13 | Giftcode | Code 2 phần PXC + vé | Nhận cả PXC và vé điểm | J10, M01 |
| R14 | Giftcode | Phần quà gặp handler lỗi tạm, quản trị gọi lại sau khi sửa | Lượt nhập *đang xử lý*; nhập lại 409; gọi lại → phần thiếu được trao, đúng một lần | J18 (một nhánh) |
| R15 | Caro | Kết nối, chơi với máy | `session.ready` đủ `rules`; `match.started`; máy đi ngay sau người | D03, D05, D07 |
| R16 | Caro | Phòng *Đấu*: hai người tìm với khoảng cược giao nhau | Ghép; mức cược = `min(stake_max)` | E07, E11, E13 |
| R17 | Caro | Phòng tự tạo: tạo, vào bằng mã chữ thường có khoảng trắng | Vào được, hai ghế đủ | F01, F02 |
| R18 | Caro | Trận có cược tới khi thắng 5 quân | Bắt đầu: hai ví giữ tiền; kết thúc: người thắng nhận `2 × mức cược`; phòng về chờ sẵn sàng | G01, G03, K01, K02 |
| R19 | Caro | Đầu hàng; thoát trận | `resign` / `left` đúng người thắng; thoát trận rời phòng | G06, G07 |
| R20 | Caro | Mất kết nối giữa trận, kết nối lại | `active_match_uuid` đúng; `match.sync` đủ nước đi | D09 |
| R21 | Caro | Trận vừa chơi trong lịch sử, chi tiết, thống kê | Có trong danh sách; chi tiết đủ nước; `/me` tăng số trận | H01, H03, H04 |
| R22 | Caro | Điểm và vé sau trận *Đấu* | Đang có mùa: điểm cộng / trừ đúng, vé được tính; không có mùa: `rating = null`, vé không bị trừ | L08, L11, M06, M07 |
| R23 | Bảo mật | `/health` mọi BE; API nội bộ qua domain công khai (chỉ dev) | 200; 404 | N01, N03, I09 |
| R24 | Bảo mật | Admin key sai / của service khác; API "của mình" gọi bằng admin key | 403 `AUTH_INVALID_ADMIN_KEY`; 401 | J16, N04, N05 |
| R25 | Bảo mật | CORS từ origin lạ / từ FE | Không có `Access-Control-Allow-Origin` cho origin lạ; FE có kèm credentials | N06 |

Không có trong bộ (vẫn test tay khi phần liên quan đổi): giao diện (32 ca `UI`), ca phải chờ theo luật dài, ca kiểm từng mã lỗi phụ, quản trị mùa, ghép theo điểm.

## 4. Quy trình đi kèm

- **Đổi nghiệp vụ / contract ở luồng có trong bộ → sửa bộ test trong cùng thay đổi** (như spec, prototype) — thêm vào `CLAUDE.md` mục 4 bước 6.
- `Phase <n> - Kiểm thử.md`: mục *Phạm vi và cách test* ghi lần chạy bộ hồi quy (lệnh, commit bộ test, bảng kết quả); thêm vào [`Mẫu tài liệu phase.md`](Mẫu%20tài%20liệu%20phase.md).
- `docs/development.md`: mục *Chạy bộ kiểm thử hồi quy*; `README.md`: bảng tài liệu.

## 5. Ngoài phạm vi

- Tự động hóa giao diện (Playwright).
- Chạy trong CI: repo `plexo` public, không có runner, không đặt admin key dev trên GitHub. Chạy tay bằng một lệnh (Claude hoặc người dùng).

## 6. Điểm cần duyệt

| # | Điểm | Phương án đề xuất | Phương án khác |
|---|---|---|---|
| 1 | Vị trí | `tests/regression/` trong repo `plexo` — cạnh spec và tài liệu kiểm thử; không chứa secret, contract API vốn công khai qua `/docs` | Repo mới private trong org (`CLAUDE.md` mục 3) — chỉ đáng khi muốn chạy CI trên runner org |
| 2 | Công cụ | Go + `go test` | TypeScript (Vitest) |
| 3 | Danh sách 25 ca | Như mục 3 | Thêm / bớt ca |
