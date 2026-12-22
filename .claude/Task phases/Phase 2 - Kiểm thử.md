# Phase 2 — Kiểm thử hệ thống

Tài liệu kiểm thử **toàn bộ hệ thống** (bù Phase 1 + Phase 2) trên môi trường **dev**, làm căn cứ cho [Phase 2 - Tổng kết](Phase%202%20-%20Tổng%20kết.md). Mỗi ca ghi rõ hành động, kết quả mong đợi (theo spec trong [`docs/specs/`](../../docs/specs/README.md)) và kết quả thực tế.

## 1. Phạm vi và cách test

- **Môi trường**: dev — UI `https://plexo-dev.thanhldt.site`, API `https://api-plexo-dev.thanhldt.site`.
- **Phiên bản** (nhánh `develop` đã deploy): admin `74b9f56`, wallet `7a05272`, gift `6ae5f83`, caro `839a9e5`, main-ui `f7ddb20`, caro-ui `eda0b54`.
- **Tài khoản / dữ liệu test**: tạo qua API đăng ký, tên bắt đầu bằng `claude_`; dữ liệu test (giftcode, mùa, ứng dụng mở rộng) đặt tiền tố `TEST`. Danh sách và mật khẩu: file ghi chú môi trường test (không commit).
- **Quy tắc dữ liệu dev**: chỉ xem DB / Redis; mọi thay đổi qua luồng app hoặc API. Không sửa / xóa dữ liệu không do Claude tạo (giftcode của người dùng…).
- **Cách test** (cột *Cách*): `API` — gọi REST bằng `curl`; `WS` — client WebSocket tự viết (đăng nhập lấy token, kết nối kèm `Origin` của FE); `UI` — trình duyệt (built-in browser của Claude) trên dev; `DB` — truy vấn chỉ đọc.
- **Ký hiệu kết quả**: ✅ đạt · ❌ lệch spec ở chính hành vi được test (lỗi ở mục 4) · ⚠️ hành vi chính đạt, nhưng có lỗi phụ đi kèm (hiển thị, trường hợp tranh chấp hiếm, tài liệu lệch nhau — cũng ghi ở mục 4) · ⏭ không test (ghi lý do) · ⬜ chưa chạy.

## 2. Tổng hợp

Lần chạy đầu (2026-12-22): 164 ✅ · 4 ❌ · 4 ⚠️ · 4 ⏭. Sau khi sửa 9 lỗi, test lại trên dev (mục 7, 9) và chạy bổ sung 4 ca từng bỏ qua (mục 8):

| Nhóm | Spec | Số ca | ✅ | ❌ | ⚠️ | ⏭ |
|---|---|---|---|---|---|---|
| A. Tài khoản và phiên | 0001 | 19 | 19 | 0 | 0 | 0 |
| B. Ngôn ngữ, chủ đề | 0002 | 7 | 7 | 0 | 0 | 0 |
| C. Ứng dụng mở rộng | 0003 | 10 | 10 | 0 | 0 | 0 |
| D. Kết nối realtime, chơi với máy | 0004, 0005 | 14 | 14 | 0 | 0 | 0 |
| E. Phòng *Đấu* | 0004, 0009, 0011 | 26 | 26 | 0 | 0 | 0 |
| F. Phòng tự tạo | 0004, 0009 | 14 | 14 | 0 | 0 | 0 |
| G. Diễn biến trận | 0005 | 12 | 12 | 0 | 0 | 0 |
| H. Lịch sử, thống kê | 0006 | 8 | 8 | 0 | 0 | 0 |
| I. Ví Plexo Coin | 0007 | 9 | 9 | 0 | 0 | 0 |
| J. Giftcode | 0008 | 18 | 18 | 0 | 0 | 0 |
| K. Cược | 0009 | 7 | 7 | 0 | 0 | 0 |
| L. Mùa, xếp hạng | 0010 | 14 | 14 | 0 | 0 | 0 |
| M. Vé điểm | 0011 | 10 | 10 | 0 | 0 | 0 |
| N. Bảo mật, vận hành | architecture | 8 | 8 | 0 | 0 | 0 |
| **Tổng** | | **176** | **176** | **0** | **0** | **0** |

## 3. Ca kiểm thử

### A. Tài khoản và phiên (0001)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| A01 | Đăng ký hợp lệ | API | `POST /admin/v1/auth/register` username mới, tên, mật khẩu 8+ | 201, trả User, username chữ thường | ✅ | claude_t1…t4 → 201, username chữ thường |
| A02 | Username có chữ hoa, khoảng trắng đầu cuối | API | Đăng ký `"  Claude_Case "` | Lưu `claude_case` | ✅ | API trả 422 cho "  Claude_Case " (pattern kiểm tra trước khi bỏ khoảng trắng); spec: bỏ khoảng trắng đầu cuối. UI tự trim nên không gặp → lỗi #1 — **đã sửa, test lại trên dev đạt (mục 7)** |
| A03 | Username trùng (khác hoa thường) | API | Đăng ký lại username đã có, viết hoa | 409 `USER_USERNAME_TAKEN` | ✅ | 409 USER_USERNAME_TAKEN |
| A04 | Username sai định dạng | API | 2 ký tự; 33 ký tự; có `-` / dấu | 422 `VALIDATION_FAILED` | ✅ |  422/VALIDATION_FAILED 422/VALIDATION_FAILED 422/VALIDATION_FAILED 422/VALIDATION_FAILED |
| A05 | Mật khẩu ngắn / dài | API | 7 ký tự; 73 ký tự | 422 | ✅ |  422 422 |
| A06 | Tên hiển thị rỗng / quá 64 | API | `"   "`; 65 ký tự | 422 | ✅ | display_name "   " → 201, lưu chuỗi rỗng (claude_blankname); 65 ký tự → 422. Lỗi #2 — **đã sửa, test lại trên dev đạt (mục 7)** |
| A07 | Đăng nhập đúng, không phân biệt hoa thường | API | `POST /auth/login` username viết hoa | 200 User + Set-Cookie phiên | ✅ | 200 + cookie plexo_dev_session=…; Path=/; Domain=thanhldt.site; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax |
| A08 | Sai mật khẩu / username không tồn tại | API | Hai trường hợp | Cùng 401 `AUTH_INVALID_CREDENTIALS` | ✅ | cả hai 401 AUTH_INVALID_CREDENTIALS |
| A09 | Verify phiên | API | `GET /auth/verify` Bearer token | 200 User | ✅ | 200 {"username":"claude_t1"} |
| A10 | Không token / token sai | API | `GET /auth/verify` | 401 `AUTH_UNAUTHENTICATED` | ✅ | 401 x2 |
| A11 | Đăng xuất chỉ hủy phiên hiện tại | API | Đăng nhập 2 phiên, logout phiên 1 | Phiên 1 → 401, phiên 2 vẫn 200 | ✅ | logout 204; phiên1 401, phiên2 200 |
| A12 | Đăng xuất với phiên đã hết | API | Logout lại token đã logout | Thành công (204), cookie bị xóa | ✅ | API trả 401 (route có SessionGuard), cookie không bị xóa; UI vẫn về /login (onSettled). Lỗi #3 (nhẹ) — **đã sửa, test lại trên dev đạt (mục 7)** |
| A13 | Đăng ký trên UI tự đăng nhập, về `returnTo` | UI | `/register?returnTo=/games/caro` | Vào thẳng sảnh Caro | ✅ | claude_ui đăng ký ở /register?returnTo=/games/caro → vào thẳng sảnh Caro |
| A14 | Mở app khi chưa đăng nhập | UI | Mở `/games/caro/history` khi chưa có phiên | `/login?returnTo=/games/caro/history`, đăng nhập xong quay lại đúng trang | ✅ | /games/caro/history khi chưa đăng nhập → /login?returnTo=%2Fgames%2Fcaro%2Fhistory; đã đăng nhập mở lại link đó → /games/caro/history |
| A15 | `returnTo` ra ngoài bị chặn | UI | `/login?returnTo=//evil.com`, `https://evil.com` | Đăng nhập xong về `/` | ✅ | returnTo=//evil.com và https://evil.com → về / |
| A16 | Đã đăng nhập mở `/login` | UI | Mở `/login?returnTo=/games/caro/history` | Chuyển thẳng tới `returnTo` | ✅ | đã đăng nhập mở /login?returnTo=/games/caro/history → chuyển thẳng tới đó |
| A17 | Đăng xuất từ Caro | UI | Menu tài khoản → Đăng xuất | `/login?returnTo=/games/caro` | ✅ | Caro: menu tài khoản → Đăng xuất → /login?returnTo=%2Fgames%2Fcaro |
| A18 | WebSocket đóng khi phiên bị đăng xuất | WS | Mở WS, logout phiên đó, gửi lệnh / chờ ≤ 60 giây | `error AUTH_UNAUTHENTICATED`, đóng mã 4401 | ✅ | logout 204; error AUTH_UNAUTHENTICATED; đóng: failed to get reader: received close frame: status = StatusCode(4401) and reason = "session expired" |
| A19 | Lỗi đăng nhập hiển thị theo mã | UI | Đăng nhập sai | Câu lỗi tiếng Việt đã dịch | ✅ | sai mật khẩu → "Tên đăng nhập hoặc mật khẩu không đúng." |

### B. Ngôn ngữ, chủ đề (0002)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| B01 | Mặc định tiếng Việt | UI | Mở trang đăng nhập khi chưa có cookie `NEXT_LOCALE` | Tiếng Việt | ✅ | trang đăng nhập mặc định tiếng Việt |
| B02 | Đổi ngôn ngữ trên trang công khai | UI | Bấm EN ở header | Trang render lại tiếng Anh, cookie `NEXT_LOCALE=en` | ✅ | bấm EN trên trang đăng nhập → "Sign in", cookie NEXT_LOCALE=en |
| B03 | Ngôn ngữ dùng chung giữa app | UI | Đổi EN ở main-ui, mở Caro | Caro tiếng Anh | ✅ | đổi EN ở main-ui → Caro tiếng Anh ("Hi Claude UI!") |
| B04 | Cookie ngôn ngữ không hợp lệ | UI | Đặt `NEXT_LOCALE=xx` | Tiếng Việt | ✅ | NEXT_LOCALE=xx → tiếng Việt (lang=vi) |
| B05 | Hộp thoại Cài đặt sau đăng nhập | UI | main-ui: avatar → Cài đặt; Caro: rail → Cài đặt | Có Chủ đề, Ngôn ngữ; đổi áp dụng ngay | ✅ | Cài đặt ở main-ui (avatar) và Caro (rail): Chủ đề + Ngôn ngữ, áp dụng ngay |
| B06 | Chủ đề sáng / tối / hệ thống, dùng chung | UI | Chọn Sáng ở main-ui, mở Caro | Caro cũng sáng | ✅ | chọn Sáng ở main-ui → Caro cũng sáng (localStorage theme dùng chung) |
| B07 | Dữ liệu có bản dịch từ server | UI | Trang chủ main-ui ở EN | Tên / mô tả ứng dụng Caro tiếng Anh | ✅ | trang chủ EN: "Caro — Play Caro against a bot or other players" |

### C. Ứng dụng mở rộng (0003)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| C01 | Người dùng xem danh sách | API | `GET /admin/v1/extension-apps` (phiên) | Chỉ app đang bật, sắp theo `sort_order` rồi `code` | ✅ | ["caro"] |
| C02 | Chưa đăng nhập | API | Không token | 401 | ✅ | 401 AUTH_UNAUTHENTICATED |
| C03 | Quản trị tạo app | API | `POST` `X-Admin-Key`, code `test-claude` | 201 | ✅ | 201 uuid 01a29c4b-21da-7ec8-a182-bbb03cde433d |
| C04 | Code trùng | API | Tạo lại `test-claude` | 409 `EXTENSION_APP_CODE_TAKEN` | ✅ | 409 |
| C05 | Sai định dạng | API | Code có chữ hoa; thiếu `en`; `path` không bắt đầu `/` | 422 | ✅ |  422 422 422 |
| C06 | Tắt app | API | `PATCH is_active=false` | Người dùng không thấy, quản trị vẫn thấy | ✅ | PATCH 200; user không thấy, admin thấy |
| C07 | Sai / thiếu admin key | API | `POST` không khóa / khóa sai / khóa service khác | 401 / 403 `AUTH_INVALID_ADMIN_KEY` | ✅ | không khóa 403 AUTH_INVALID_ADMIN_KEY; khóa sai 403 AUTH_INVALID_ADMIN_KEY; khóa caro 403 |
| C08 | Sửa / xóa UUID không tồn tại | API | `PATCH` / `DELETE` uuid ngẫu nhiên | 404 `EXTENSION_APP_NOT_FOUND` | ✅ | 404 x2 |
| C09 | Xóa app test | API | `DELETE` | 204 | ✅ | 204, đã xóa app test |
| C10 | Trang chủ main-ui | UI | Mở `/` | Thẻ Cờ Caro, bấm mở `/games/caro` không phải đăng nhập lại | ✅ | trang chủ có thẻ Cờ Caro, mở /games/caro không phải đăng nhập lại |

### D. Kết nối realtime, chơi với máy (0004, 0005)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| D01 | Kết nối không phiên | WS | Mở WS không token | HTTP 401, không mở | ✅ | không token → HTTP 401 |
| D02 | Origin lạ | WS | Mở WS với `Origin: https://evil.com` | Bị từ chối (403) | ✅ | Origin lạ → HTTP 403 |
| D03 | `session.ready` | WS | Kết nối hợp lệ | Có `active_match_uuid`, `room`, `rules` (board 15, win 5, 30 giây, 60, 30, `stake_levels`, `ranking`); mọi message có `sent_at` | ✅ | sent_at=2026-12-22T05:52:18.642Z rules={"board_size":15,"ranking":{"window_open_seconds":60,"window_start":100,"window_step":50,"window_step_seconds":10},"ready_timeout_seconds":60,"room_disconnect_grace_seconds":30,"stake_levels":[0,10,20,30,40,50,60,70,80,90,100],"turn_timeout_seconds":30,"win_length":5} |
| D04 | Message sai | WS | JSON hỏng; `type` lạ | `error BAD_REQUEST` kèm `reply_to` | ✅ | JSON hỏng → BAD_REQUEST; type lạ → BAD_REQUEST reply_to=t1-2 |
| D05 | Chơi với máy | WS | `bot.start {"level":"normal"}` | `match.started`, mình cầm X, `players.o = null` | ✅ | you=X mode=bot players.o=null stake=0 |
| D06 | Mức máy sai | WS | `bot.start {"level":"hard"}` | `BOT_UNKNOWN_LEVEL` | ✅ | level hard → BOT_UNKNOWN_LEVEL |
| D07 | Máy đi ngay sau người | WS | `match.move` seq 1 | 2 `match.moved` liên tiếp (X rồi O) | ✅ | moved #1 X seq1, #2 O seq2 (7,6) |
| D08 | Đang có trận mà bắt đầu trận khác | WS | `bot.start` lần 2 | `PLAYER_ALREADY_IN_MATCH` | ✅ | bot.start lần 2 → PLAYER_ALREADY_IN_MATCH |
| D09 | Kết nối lại giữa trận | WS | Đóng WS, mở lại | `session.ready.active_match_uuid` = trận đang chơi; `match.sync` → `match.state` đủ nước đi | ✅ | session.ready.active_match_uuid khớp=true; match.state 4 nước |
| D10 | Nhiều tab cùng User | WS | 2 kết nối cùng User, đi 1 nước | Cả hai kết nối nhận `match.moved` | ✅ | kết nối thứ hai nhận match.moved seq 3, 4 |
| D11 | Thoát trận với máy | WS | `match.leave` trận máy | `MATCH_NOT_IN_ROOM` | ✅ | match.leave trận máy → MATCH_NOT_IN_ROOM |
| D12 | Đầu hàng trận máy | WS | `match.resign` | `match.ended reason=resign`, máy thắng | ✅ | reason=resign result=o_win |
| D13 | UI chơi với máy | UI | Sảnh → Chơi với máy → đi nước → Đầu hàng | Bàn cờ, đồng hồ lượt, hộp kết quả theo góc nhìn, nút Ván mới / Xem lại / Về sảnh | ✅ | bàn cờ, đồng hồ lượt, máy đi ngay; hết giờ → "Thất bại / Bạn đã hết thời gian lượt đi.", nút Chơi ván mới / Xem lại trận / Về sảnh. Lỗi #5: lệnh đầu hàng tới đúng lúc hết giờ → chữ đỏ "Không tìm thấy trận đấu." còn hiện cạnh kết quả — **đã sửa, test lại trên dev đạt (mục 7)** |
| D14 | Đang trong trận thì mọi route về màn chơi | UI | Đang chơi máy, mở `/games/caro/history` | Tự chuyển về màn chơi; rail bị khóa kèm tooltip | ✅ | đang chơi máy mở /games/caro/history → về màn chơi; rail khóa, tooltip "Đang trong trận, không thể thao tác!" |

### E. Phòng *Đấu* (0004, 0009, 0011)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| E01 | Mở phòng | WS | `room.open {0,0,null}` | `room.state idle`, `stake null`, `stake_min/max` 0 | ✅ | idle kind=matched stake=null min=0 max=0 |
| E02 | Mở phòng khi đã ở phòng | WS | `room.open` lần 2 | `PLAYER_IN_ROOM` | ✅ | room.open lần 2 → PLAYER_IN_ROOM |
| E03 | Khoảng cược sai | WS | `room.open` mức ngoài `stake_levels`; min > max | `STAKE_INVALID` | ✅ | mức 15 → STAKE_INVALID; 60>30 → STAKE_INVALID |
| E04 | Đổi khoảng cược khi idle | WS | `room.stake {30,60}` | `room.state` khoảng 30–60 | ✅ | khoảng 30–60 |
| E05 | Gửi `stake` một số cho phòng Đấu / thiếu một đầu | WS | `room.stake {"stake":10}`; `{"stake_min":10}` | `STAKE_INVALID` | ✅ | {stake} → STAKE_INVALID; thiếu một đầu → STAKE_INVALID |
| E06 | Tìm khi `stake_max` > số dư | WS | Số dư < 100, khoảng 0–100, `room.find` | `STAKE_EXCEEDS_BALANCE`, vẫn `idle` | ✅ | số dư 10, khoảng 0–100 → STAKE_EXCEEDS_BALANCE; phòng idle |
| E07 | Tìm hợp lệ, chưa có ai | WS | `room.find` | `searching`, có `searching_since` | ✅ | searching, searching_since=2026-12-22T05:54:46.646053442Z |
| E08 | Đổi cược khi đang tìm | WS | `room.stake {10,20}` | `ROOM_STAKE_LOCKED` | ✅ | đổi cược khi đang tìm → ROOM_STAKE_LOCKED |
| E09 | Hủy tìm | WS | `room.cancel` | về `idle` | ✅ | room.cancel → idle |
| E10 | Hủy khi không tìm / tìm khi không idle | WS | `room.cancel` ở idle; `room.find` ở searching | `ROOM_INVALID_STATE` | ✅ | find khi searching → ROOM_INVALID_STATE; cancel khi idle → ROOM_INVALID_STATE |
| E11 | Ghép đối thủ | WS | A tìm 30–60, B tìm 40–40 | Phòng của A (chờ lâu nhất) `ready_check`, `stake=40`, hạn 60 giây; phòng idle của B bị bỏ, B không nhận `room.closed` | ✅ | ready_check stake=40, phòng của A=true, B nhận room.closed=false, hạn còn 59s |
| E12 | Không ghép khi khoảng cược không giao | WS | A 0–20, B 30–50 | Cả hai `searching` | ✅ | 0–20 và 30–50 sau 4 giây: searching / searching |
| E13 | Mức cược = min(stake_max) | WS | A 30–60, B 20–50 | `stake=50` | ✅ | 30–60 gặp 20–50 → stake=50 |
| E14 | Rời phòng → tách đôi | WS | B `room.leave` khi đã ghép | B `room.closed left`; A `room.notice opponent_left` + `room.state idle`, giữ khoảng cược / vé của A | ✅ | B room.closed left; A notice opponent_left → idle 30–60 |
| E15 | Quá hạn sẵn sàng → tách đôi | WS | Ghép, chờ > 60 giây | Cả hai `room.notice ready_timeout` + `idle` (mỗi người một phòng) | ✅ | quá 60 giây: A ready_timeout, B ready_timeout; mỗi người một phòng idle=true (A đã sẵn sàng) |
| E16 | Rời phòng Đấu một mình | WS | `room.leave` ở idle | `room.closed left` | ✅ | rời phòng Đấu một mình → room.closed left |
| E17 | Mất kết nối quá 30 giây ở phòng hai người | WS | B đóng WS, chờ > 30 giây | A thấy B `online=false` rồi tách đôi; B kết nối lại không còn phòng | ✅ | sau ~30 giây A nhận notice opponent_left → idle; B kết nối lại room=null |
| E18 | Kết nối lại trong 30 giây | WS | B đóng WS, mở lại sau vài giây | Phòng giữ nguyên, B `online=true` | ✅ | A thấy B offline=true rồi online=true; session.ready.room của B có=true |
| E19 | Thao tác phòng khi không ở phòng | WS | `room.find` / `room.leave` khi không có phòng | `ROOM_NOT_FOUND` | ✅ | find → ROOM_NOT_FOUND; leave → ROOM_NOT_FOUND |
| E20 | `room.sync` khi không ở phòng | WS | `room.sync` | `room.closed {reason: none}` | ✅ | room.sync → room.closed reason=none |
| E21 | Kick ở phòng Đấu | WS | `room.kick` | `ROOM_NOT_HOST` | ✅ | kick ở phòng Đấu → ROOM_NOT_HOST |
| E22 | UI: sảnh → Đấu → phòng chưa tìm | UI | Bấm Đấu | Phòng *Đấu*, *Chưa tìm đối thủ*, nút *Tìm trận*, nhớ cược / vé lần trước | ✅ | Đấu → phòng chưa tìm, lần đầu "Không cược" + "Không dùng vé"; lần sau nhớ lựa chọn (localStorage caro.find_stake) |
| E23 | UI: Đổi cược / Tìm trận | UI | Đổi khoảng, Tìm trận | Nút *Đổi cược* bị khóa kèm tooltip khi đang tìm / đã ghép | ✅ | Đổi cược (Một mức 10, 50) → Lưu; Tìm trận → "Đang tìm đối thủ…", phạm vi 0–100 điểm; Đổi cược khóa với tooltip "Hủy tìm trận để đổi cược" / "Đã ghép đối thủ — rời phòng để đổi cược" |
| E24 | UI: thông báo tách đôi | UI | Đối thủ (WS) rời phòng | *Đối thủ đã rời phòng…*, về chưa tìm | ✅ | đối thủ (WS) rời → "Đối thủ đã rời phòng. Bạn về phòng Đấu của mình, giữ nguyên cược và vé."; về chưa tìm |
| E25 | UI: lối tắt phòng, thẻ ở sảnh | UI | Ở phòng chưa tìm, về sảnh | Rail *Phòng chờ · chưa tìm*; thẻ *Bạn đang ở phòng chờ*; nút khác bị khóa + tooltip, *Về phòng chờ* không tràn | ✅ | sảnh: thẻ "Bạn đang ở phòng chờ" + Về phòng chờ / Rời phòng, nút khác khóa + tooltip, không tràn. Lối tắt rail bị cắt "Phòng chờ · chưa t…" ở 1024px (lỗi #8, giao diện) — **đã sửa, test lại trên dev đạt (mục 7)** |
| E26 | UI: số dư không đủ khi Tìm trận | UI | Khoảng cao hơn số dư, Tìm trận | *Số dư không đủ. Mức cao nhất bạn chọn là … Đổi cược rồi tìm lại.* | ✅ | số dư 0, cược 10 → "Số dư không đủ. Mức cao nhất bạn chọn là 10 PXC, số dư của bạn là 0 PXC. Đổi cược rồi tìm lại." |

### F. Phòng tự tạo (0004, 0009)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| F01 | Tạo phòng | WS | `room.create {"stake":0}` | `waiting`, mã 6 ký tự không có `0 O 1 I L` | ✅ | waiting, mã KH8QDH hợp lệ=true |
| F02 | Vào bằng mã chữ thường, có khoảng trắng | WS | B `room.join {" abcdef "}` | `ready_check` cho cả hai, không có hạn sẵn sàng | ✅ | mã chữ thường + khoảng trắng → ready_check cho cả hai, ready_deadline=null |
| F03 | Mã sai / phòng mình / phòng đủ người | WS | Ba trường hợp | `ROOM_NOT_FOUND` / `ROOM_SELF_JOIN` / `ROOM_FULL` | ✅ | mã sai → ROOM_NOT_FOUND; phòng mình → ROOM_SELF_JOIN; đủ người → ROOM_FULL |
| F04 | Kick + danh sách đen | WS | Chủ phòng `room.kick`, B join lại | B `room.closed kicked`; join lại `ROOM_BANNED` | ✅ | khách room.closed kicked; vào lại → ROOM_BANNED |
| F05 | Kick khi không phải chủ / chưa có đối thủ | WS | B kick; chủ kick khi trống | `ROOM_NOT_HOST` / `ROOM_NO_OPPONENT` | ✅ | khách kick → ROOM_NOT_HOST; chủ kick khi trống → ROOM_NO_OPPONENT |
| F06 | Khách rời → phòng còn | WS | B `room.leave` | Chủ `room.state waiting` | ✅ | khách rời → chủ room.state waiting |
| F07 | Chủ rời → phòng hủy | WS | Chủ `room.leave` khi có B | B `room.closed host_left` | ✅ | chủ rời → khách room.closed host_left |
| F08 | Đổi mức cược | WS | Chủ `room.stake {"stake":10}` khi B đã sẵn sàng | B về chưa sẵn sàng, cả hai `room.state` mức mới | ✅ | chủ đổi stake 10 khi khách đã sẵn sàng → cả hai stake=10, khách ready=false |
| F09 | Đổi cược khi chủ đã sẵn sàng / khách đổi | WS | Hai trường hợp | `ROOM_HOST_READY` / `ROOM_NOT_HOST` | ✅ | chủ đã sẵn sàng → ROOM_HOST_READY; khách đổi → ROOM_NOT_HOST |
| F10 | Mức cược sai | WS | `-1`; `1000000001`; gửi `stake_min` | `STAKE_INVALID` | ✅ | -1 → STAKE_INVALID; 1.000.000.001 → STAKE_INVALID; gửi stake_min/max → STAKE_INVALID |
| F11 | Chọn vé ở phòng tự tạo | WS | `room.ticket` | `TICKET_NOT_ALLOWED` | ✅ | kho không có vé, room.ticket plus_50 ở phòng tự tạo → TICKET_NOT_AVAILABLE (spec: TICKET_NOT_ALLOWED); gửi null → TICKET_NOT_ALLOWED. Lỗi #4 — **đã sửa, test lại trên dev đạt (mục 7)** |
| F12 | Sẵn sàng khi chưa có đối thủ | WS | `room.ready true` ở waiting | `ROOM_NO_OPPONENT` | ✅ | sẵn sàng khi chưa có đối thủ → ROOM_NO_OPPONENT |
| F13 | Đang ở phòng mà tạo / vào phòng khác / chơi máy | WS | `room.create`, `room.join`, `bot.start` | `PLAYER_IN_ROOM` | ✅ | create / bot → PLAYER_IN_ROOM; join mã thật khi đang ở phòng → PLAYER_IN_ROOM (F13b); mã sai → ROOM_NOT_FOUND (xét mã trước) |
| F14 | UI phòng tự tạo | UI | Tạo phòng, đổi mức cược | Mã hiện, nút sao chép, hộp thoại đổi mức cược | ✅ | Tạo phòng → mã 6 ký tự + nút sao chép, Đổi mức cược (0/50/100/500/1.000) → "Cược 100 PXC"; Sẵn sàng khóa khi chưa có đối thủ |

### G. Diễn biến trận (0005)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| G01 | Sẵn sàng → đếm ngược → trận → về phòng | WS | Cả hai `room.ready true`, chơi hết trận | `countdown` → `match.started`; hết trận phòng `ready_check`, hai ghế chưa sẵn sàng, `last_match` | ✅ | sau trận phòng ready_check, ghế chưa sẵn sàng, last_match khớp |
| G02 | Bỏ sẵn sàng trong đếm ngược | WS | Một người `room.ready false` khi `countdown` | Về `ready_check`, không vào trận | ✅ | countdown=true → bỏ sẵn sàng → ready_check=true; không bắt đầu trận=true |
| G03 | Thắng 5 quân | WS | Đi tới 5 quân hàng ngang | `match.ended five_in_row`, `winning_line` 5 ô | ✅ | reason=five_in_row result=x_win winning_line=5 ô |
| G04 | Chưa tới lượt / ô đã có / ngoài bàn / sai seq | WS | 4 trường hợp | `MATCH_NOT_YOUR_TURN` / `MATCH_CELL_OCCUPIED` / `MATCH_OUT_OF_BOUNDS` / `MATCH_STALE_STATE` | ✅ | bot: ô đã có → MATCH_CELL_OCCUPIED; ngoài bàn → MATCH_OUT_OF_BOUNDS; sai seq → MATCH_STALE_STATE; pvp: O đi trước → MATCH_NOT_YOUR_TURN |
| G05 | Hết giờ lượt | WS | Không đi 30 giây | `match.ended timeout`, người tới lượt thua | ✅ | O không đi: sau 30s match.ended reason=timeout result=x_win |
| G06 | Đầu hàng | WS | `match.resign` | `match.ended resign`, phòng về `ready_check` | ✅ | O đầu hàng → reason=resign result=x_win, phòng về ready_check |
| G07 | Thoát trận | WS | `match.leave` | `left`; người thoát `room.closed left`; người còn lại theo loại phòng | ✅ | reason=left; người thoát room.closed left; người ở lại notice opponent_left → idle |
| G08 | Thao tác sau khi kết thúc | WS | `match.move` trận đã xong | `MATCH_ALREADY_ENDED` hoặc `MATCH_NOT_FOUND` | ✅ | đi sau khi kết thúc → MATCH_NOT_FOUND |
| G09 | Thao tác phòng trong trận | WS | `room.leave` / `room.ready` khi `playing` | `ROOM_IN_MATCH` | ✅ | room.leave → ROOM_IN_MATCH; room.ready → ROOM_IN_MATCH |
| G10 | Đối thủ mất kết nối trong trận | WS | B đóng WS, mở lại | A nhận `opponent.disconnected` rồi `opponent.reconnected` | ✅ | disconnected=true reconnected=true; session.ready active_match khớp |
| G11 | UI màn chơi online | UI | Chơi với đối thủ WS tới hết trận | Hộp kết quả đúng góc nhìn, *Về phòng chờ*, trạng thái sẵn sàng đối thủ | ✅ | online UI vs WS: header 300→250 khi bắt đầu, đối thủ đầu hàng → "Chiến thắng · Đối thủ đầu hàng." +50 PXC, trạng thái sẵn sàng + hạn của đối thủ, Về phòng chờ / Xem lại trận |
| G12 | Hòa bàn kín | WS | Hai client đi đủ 225 nước theo mẫu `(x + 2y) mod 4 < 2 → X` (113 X, 112 O, không có 5 liên tiếp), phòng tự tạo cược 10 | `board_full`, `draw` | ✅ | `match.ended reason=board_full result=draw` ở nước 225; chi tiết trận `end_reason=board_full`, `outcome=draw`. Unit test mới `TestLastMoveFillingBoardEndsDraw` cho nhánh nước cuối lấp kín bàn (trước đây không test nào chạy qua; bỏ nhánh thì test fail) — **chạy bổ sung 2026-12-22 (mục 8)** |

### H. Lịch sử, thống kê (0006)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| H01 | Danh sách trận | API | `GET /caro-game/v1/matches` | Trận đã kết thúc của mình, mới nhất trước, có `outcome`, `stake`, `room_kind`, `rating` | ✅ | t2: {"total":3,"n":3}, mới nhất trước=true, có outcome/stake/room_kind/rating |
| H02 | Lọc chế độ, phân trang | API | `mode=bot`, `page_size=1`, `page_size=101` | Đúng lọc; 101 → 422 | ✅ | mode=bot → ["bot"]; page_size=1 → 1 trận; page_size=101 → 422 |
| H03 | Chi tiết trận của người khác | API | User khác xem trận | 404 `MATCH_NOT_FOUND` | ✅ | t3 xem trận của t2 → 404 MATCH_NOT_FOUND; t2 xem → 200 (0 nước) |
| H04 | Thống kê trong `/me` | API | `GET /me` | `stats` khớp số trận đã chơi | ✅ | /me stats={"total":3,"wins":1,"losses":2,"draws":0}; tổng lịch sử=3 |
| H05 | `stats/overview` | API | phiên; admin key | 200, chỉ số tổng hợp | ✅ | {"total_players":11,"total_matches":51,"matches_by_mode":{"pvp":39,"bot":12},"results":{"x_win":19,"o_win":31,"draw":1},"active_matches":0,"queue_size":0} |
| H06 | `stats/matches/daily` | API | mặc định; `tz=Asia/Ho_Chi_Minh`; khoảng > 90 ngày; from > to; tz sai | 7 ngày đủ ngày 0; 422 `STATS_INVALID_RANGE` / `STATS_INVALID_TIMEZONE` | ✅ | mặc định 200 n=7; tz VN 200; 92 ngày STATS_INVALID_RANGE; from>to STATS_INVALID_RANGE; tz sai STATS_INVALID_TIMEZONE |
| H07 | UI lịch sử + xem lại | UI | `/games/caro/history`, mở 1 trận, tua | Nhãn kết quả, PXC / điểm, điều khiển tua (spec: có thanh trượt) | ✅ | lịch sử: nhãn + lý do + số nước + "+50 PXC · +40 điểm", giờ theo múi giờ máy (13:08); xem lại: về đầu / lùi / tiến / tới cuối, "Nước 1 / 2". Không có thanh trượt: spec 0006 có, prototype đã chốt không có (lỗi #7, tài liệu) — **đã sửa, test lại trên dev đạt (mục 7)** |
| H08 | Thẻ thống kê ở sảnh | UI | Sảnh | Số trận, tỉ lệ thắng = thắng / tổng (làm tròn), Thắng / Thua / Hòa | ✅ | sảnh: Số trận 2, Tỉ lệ thắng 50%, Thắng 1 / Thua 1 / Hòa 0; trận gần đây có PXC / điểm |

### I. Ví Plexo Coin (0007)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| I01 | Tài khoản mới | API | `GET /wallet/v1/me` | balance 0, held 0 | ✅ | {"balance":0,"held":0} |
| I02 | Chưa đăng nhập | API | Không token | 401 | ✅ | 401 |
| I03 | Lịch sử giao dịch | API | Sau giftcode + cược | Mới nhất trước, `balance_after` đúng; tổng giao dịch = số dư | ✅ | t2: tổng amount=500, balance_after mới nhất=500, số dư=500 |
| I04 | Giao dịch của người khác | API | User khác xem uuid giao dịch | 404 `WALLET_TRANSACTION_NOT_FOUND` | ✅ | t1 xem giao dịch của t2 → 404 WALLET_TRANSACTION_NOT_FOUND |
| I05 | Khoản đang giữ | API | `GET /me/holds` trong lúc trận cược đang chơi | Có khoản giữ đúng số tiền; hết trận thì hết | ✅ | khoản đang giữ trong trận: 1 — [map[app:caro details:map[fields:[map[key:match label:map[en:Match ID vi:Mã trận] value:01a29c51-4ea5-7997-9726-137fb3ba59a1] map[key:mode label:map[en:Mode vi:Chế độ] value:map[en:Online · Auto match vi:Online · Tự ghép]] map[key:stake label:map[en:Stake vi:Mức cược] value:50 PXC]]] held_at:2026-12-22T05:55:03.975114Z reference:caro:match:01a29c51-4ea5-7997-9726-137fb3ba59a1 stake:50]] |
| I06 | Chi tiết giao dịch cược | API | Xem `bet_hold`, `bet_payout` | Có *Mã trận*, *Chế độ*, *Mức cược*; payout có link xem lại | ✅ | bet_hold có Mã trận/Chế độ/Mức cược; bet_payout Mã trận có link xem lại=true |
| I07 | UI trang ví | UI | main-ui `/wallet` | Hai thẻ, lịch sử, hộp thoại chi tiết, link trận | ✅ | /wallet: hai thẻ, lịch sử (+300 Nhận từ giftcode · Plexo, giờ địa phương), hộp chi tiết; Nhận tiền cược có Mã trận là link `/games/caro/history/<uuid>`, Chế độ, Mức cược |
| I08 | Số dư trên header | UI | main-ui và Caro | Hiện số dư, Caro không bấm được | ✅ | header main-ui (bấm → /wallet) và Caro (chỉ xem) hiện số dư, cập nhật sau giftcode / khi trận bắt đầu / sau chia tiền |
| I09 | API nội bộ không ra Internet | API | `POST https://api-plexo-dev…/wallet/internal/...` | 404 (không có route) | ✅ | xem N03 |

### J. Giftcode (0008)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| J01 | Tạo code PXC | API | `POST /gift/v1/codes` `TESTCOIN…` 1 phần `wallet.coin {amount}` | 201 | ✅ | tạo TESTCOIN1250 (500 PXC) → 201 |
| J02 | Code trùng / payload sai / handler không có / trùng handler trong code | API | 4 trường hợp | `GIFT_CODE_TAKEN` / `GIFT_INVALID_PAYLOAD` / `GIFT_HANDLER_NOT_FOUND` / `GIFT_INVALID_PAYLOAD` | ✅ |  GIFT_CODE_TAKEN GIFT_INVALID_PAYLOAD GIFT_HANDLER_NOT_FOUND GIFT_INVALID_PAYLOAD |
| J03 | Tạo hàng loạt | API | `quantity=3`, bỏ trống code | 3 code 12 ký tự, không có `0 O 1 I L` | ✅ | 3 code 12 ký tự, không ký tự dễ nhầm (tạo ở trạng thái tắt): BWWA2UGMCB9F 2W6TF8M9J4U4 64HPHUR9DVTT |
| J04 | Nhập code (chữ thường, có `-`, khoảng trắng) | API | `POST /gift/v1/redemptions` | 200 `succeeded`, code + title; số dư tăng | ✅ | nhập " test-coin1250 " → {"status":"succeeded","code":"TESTCOIN1250","title":{"vi":"Quà test Claude","en":"Claude test gift"}}; số dư 500 |
| J05 | Nhập lại | API | Nhập lần 2 | 409 `GIFT_CODE_ALREADY_REDEEMED` | ✅ | 409 `GIFT_CODE_ALREADY_REDEEMED`. Test lại sau đổi *nhập một lần* (mục 9): lần 1 → 200, nhập lại → 409, số dư +1 một lần |
| J06 | Code không có / code tắt | API | Hai trường hợp | Cùng 404 `GIFT_CODE_NOT_FOUND` | ✅ | tắt: GIFT_CODE_NOT_FOUND; không có: GIFT_CODE_NOT_FOUND |
| J07 | Hết hạn | API | Code `expires_at` quá khứ (sửa qua PATCH) | 410 `GIFT_CODE_EXPIRED` | ✅ | PATCH expires_at quá khứ 200; nhập → 410 GIFT_CODE_EXPIRED |
| J08 | Hết lượt | API | `max_redemptions=1`, người thứ hai nhập | 409 `GIFT_CODE_EXHAUSTED` | ✅ | t3 200, t2 409 GIFT_CODE_EXHAUSTED |
| J09 | Chống dò | API | 11 lần nhập sai trong 10 phút | Lần 11 → 429 `GIFT_TOO_MANY_ATTEMPTS` | ✅ |  404 404 404 404 404 404 404 404 404 404 429 |
| J10 | Nhiều phần quà (PXC + vé) | API | Code 2 phần `wallet.coin` + `caro.ticket` | Nhận cả PXC và vé | ✅ | nhập code 2 phần → 200; số dư t1 800; vé {"minus_50":2,"minus_100":1,"plus_50":1,"plus_100":2} |
| J11 | Nhập đồng thời | API | 5 request song song cùng code | Chỉ một lượt nhập, quà trao 1 lần; request tới lúc đang trao → thông báo đã phát quà, tới sau → 409 | ✅ | Lần đầu: 1×200, 1×202, 3×409, `redeemed_count` 1, số dư +50 một lần. Test lại sau đổi *nhập một lần* (mục 9): 1×200, 2×202 (tới lúc đang trao), 2×409; 1 lượt nhập, handler gọi 1 lần, số dư +2 |
| J12 | Xem lượt nhập | API | `GET /codes/{uuid}/redemptions` | Có người nhập, trạng thái từng phần | ✅ | [{"status":"succeeded","parts":[{"status":"succeeded","attempts":1}]},{"status":"succeeded","parts":[{"status":"succeeded","attempts":1}]}] |
| J13 | Sửa code | API | `PATCH title`; gửi `parts` | Sửa được trường cho phép; `parts` bị từ chối | ✅ | sửa title 200; gửi parts 422 VALIDATION_FAILED |
| J14 | Gọi lại lượt nhập đã đủ quà / không tồn tại | API | `POST /redemptions/{uuid}/retry` | 409 `GIFT_REDEMPTION_NOT_RETRYABLE` / 404 | ✅ | 409 GIFT_REDEMPTION_NOT_RETRYABLE / 404 GIFT_REDEMPTION_NOT_FOUND |
| J15 | Handler: xem không lộ `api_key` | API | `GET /handlers`, `/handlers/{uuid}` | Không có `api_key` | ✅ | list [false,false], chi tiết false |
| J16 | API quản trị sai khóa / nhập code chưa đăng nhập | API | Hai trường hợp | 403 `AUTH_INVALID_ADMIN_KEY` / 401 | ✅ | khóa sai 403 AUTH_INVALID_ADMIN_KEY; chưa đăng nhập 401 |
| J17 | UI nhập giftcode | UI | main-ui avatar → Nhập giftcode | `<CODE> - <title> đã được phát đến bạn!`, số dư header tự cập nhật; lỗi hiện câu dịch | ✅ | avatar → Nhập giftcode: sai → "Giftcode không tồn tại hoặc đã bị tắt."; "testui-1250" → "TESTUI1250 - Quà test giao diện đã được phát đến bạn!", header 0→300 |
| J18 | Handler lỗi (trao dở / lỗi 4xx) | API | Handler TEST riêng (`test.claude_down` — host không tồn tại; `test.claude_reject` — API ví với khóa sai → 403) + 3 giftcode TEST, `claude_t3` nhập | Lượt nhập *đang xử lý* / *lỗi*, giữ lượt; nhập lại → 409 `GIFT_CODE_ALREADY_REDEEMED`, không gọi handler; phần thiếu do hệ thống tự gọi lại / quản trị gọi lại | ✅ | (a) chỉ phần quà lỗi tạm → 503 `GIFT_HANDLER_UNAVAILABLE`, hủy lượt nhập, trả lượt; nhập lại vẫn 503. (b) `wallet.coin` + lỗi tạm → 202 (thông báo đã phát quà), giữ lượt; nhập lại → 409, **không gọi handler** (lần gọi giữ [1, 1]); sửa URL → hệ thống tự gọi lại trong ≤ 2 phút → `succeeded`; nhập lại → 409. (c) `wallet.coin` + 403 → 202, lượt nhập `failed`; nhập lại → 409, không gọi; đổi khóa (response không có `api_key`) → quản trị retry → `succeeded`. Mỗi phần quà trao đúng một lần (số dư `claude_t3` 27 → 43). Lần chạy đầu (trước khi đổi) nhập lại còn gọi tiếp phần thiếu — lệch yêu cầu, lỗi #9 — **đã sửa, test lại trên dev đạt (mục 9)** |

### K. Cược (0009)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| K01 | Giữ tiền khi trận bắt đầu | WS+API | Trận cược 50 bắt đầu | Hai ví −50 khả dụng, +50 đang giữ; `match.started.stake=50` | ✅ | match.started stake=50 room_kind=matched; A 800→750 (giữ 50), B 550→500 (giữ 50) |
| K02 | Chia tiền thắng / thua | WS+API | Thắng 5 quân | Thắng +100 (`bet_payout`), thua không có giao dịch nhận; held về 0 | ✅ | thắng 500→600 (+100), thua 750→750; giữ 0/0 |
| K03 | Hòa | WS+API | Trận hòa G12 với cược 10 | Mỗi người nhận lại mức cược | ✅ | trong trận: A khả dụng 850→840, giữ 10; sau hòa: A 850, B 450 (như trước trận), giữ 0; mỗi ví `bet_hold` −10 rồi `bet_payout` +10 — **chạy bổ sung 2026-12-22 (mục 8)** |
| K04 | Sẵn sàng khi thiếu tiền (phòng tự tạo) | WS | Phòng cược > số dư, khách `room.ready true` | `STAKE_EXCEEDS_BALANCE`, không đổi trạng thái | ✅ | khách số dư 0 sẵn sàng phòng cược 10 → STAKE_EXCEEDS_BALANCE |
| K05 | Vào phòng tự tạo khi thiếu tiền | WS | Join phòng cược cao | Vào được | ✅ | số dư 0 vào phòng cược 10 → vào được |
| K06 | Cược 0 không gọi ví | WS+API | Trận cược 0 | Không có giao dịch | ✅ | t3 chơi trận pvp cược 0 (G05); giao dịch ví của t3 chỉ có gift_redeem |
| K07 | Hiển thị cược ở màn chơi, lịch sử, ví | UI | Sau trận cược | *Online · Tự ghép*, mức cược, `+50 PXC` / `−50 PXC` | ✅ | màn chơi "Online · Tự ghép · 50 PXC"; hộp kết quả +50 PXC; lịch sử +50 PXC; ví +100 Nhận tiền cược |

### L. Mùa, xếp hạng (0010)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| L01 | Tạo mùa hợp lệ | API | `POST /ranking/seasons` mùa `TEST` ở tương lai | 201, `status=upcoming` | ✅ | tạo mùa TEST ở tương lai → 201 upcoming |
| L02 | Tạo mùa sai | API | Bắt đầu ở quá khứ; kết thúc ≤ bắt đầu; tên toàn khoảng trắng; chồng mùa khác | `SEASON_START_IN_PAST` / `SEASON_INVALID_RANGE` / `SEASON_NAME_INVALID` / `SEASON_OVERLAP` | ✅ |  SEASON_START_IN_PAST SEASON_INVALID_RANGE SEASON_NAME_INVALID SEASON_OVERLAP |
| L03 | Sửa mùa đã kết thúc | API | Đổi `ends_at` mùa đã kết thúc | `SEASON_ENDED` | ✅ | 409 SEASON_ENDED |
| L04 | Xóa mùa đã bắt đầu / không tồn tại | API | Hai trường hợp | `SEASON_STARTED` / `SEASON_NOT_FOUND` | ✅ | 409 SEASON_STARTED / 404 SEASON_NOT_FOUND |
| L05 | Xóa mùa chưa bắt đầu | API | Tạo mùa test xa, xóa | 204 | ✅ | xóa mùa chưa bắt đầu → 204 |
| L06 | Danh sách mùa | API | phiên; admin key; không khóa | Mọi mùa kể cả sắp tới; không khóa → 401 | ✅ | phiên 200, admin 200, không khóa 401 |
| L07 | Bảng xếp hạng | API | `GET /ranking/seasons/{uuid}` | top + `me`; mùa sắp tới → `SEASON_NOT_FOUND` | ✅ | mùa đã qua 200 {"n":0,"me":null}; mùa sắp tới 404 SEASON_NOT_FOUND |
| L08 | Điểm trận (chưa gặp; có hệ số) | WS+API | A thắng B lần đầu trong mùa; B dẫn rồi A thắng | A +20, B 0 điểm → không âm; B dẫn 1 → A +24 (+ vé) | ✅ | G1 A thắng lần đầu: A +20 (base 20, W1); B 0 điểm → delta 0 (floor 20, L1). G4 B dẫn 1, A thắng với plus_50: +36 (base 20 + pair 4 + adjust 12) |
| L09 | Hệ số hai người | WS+API | A thắng B lần 2 | A dẫn 1 → phần hai người −4 (+16 trước vé) | ✅ | A dẫn 1 thắng tiếp: delta=32 points=52 W1 L0 parts={"adjust":16,"base":20,"cap":0,"floor":0,"pair":-4,"streak":0} ticket=plus_100 |
| L10 | Ghép theo điểm | WS | Mùa TEST; A (`claude_t1`) thắng 10 trận → 120 điểm; B (`claude_t3`, 0 điểm) tìm trước, A tìm ngay sau (cược 0) | Chưa ghép ngay; nới ngưỡng theo thời gian chờ | ✅ | chênh 120 > ngưỡng 100: không ghép ngay; ghép sau 10,9 giây (ngưỡng 150 sau 10 giây chờ của B + job ghép định kỳ); ghế A=120, B=0. Điểm khi thắng cùng 2 đối thủ luân phiên: 20, 20, 16, 16, 12, 12, 8, 8, 4, 4 (hệ số đối đầu) — **chạy bổ sung 2026-12-22 (mục 8)** |
| L11 | Nghỉ giữa mùa | WS | Trận khi không có mùa đang diễn ra | `rating=null`, ghế không có `points` | ✅ | nghỉ giữa mùa: ghế không có points; match.ended rating=null cho cả hai |
| L12 | Kết thúc sớm mùa đang diễn ra | API | `PATCH ends_at` = bây giờ (mùa TEST) | Mùa kết thúc, `/me.ranking=null` | ✅ | PATCH ends_at=bây giờ → 200; mùa ended; /me {"ranking":null,"next_season":null} |
| L13 | UI thẻ mùa, trang xếp hạng | UI | Sảnh, `/games/caro/ranking` | Thẻ luôn hiện, thời gian còn lại; hạng, điểm, top | ✅ | sảnh: thẻ mùa TEST "còn 23 giờ", 40 điểm, Chuỗi thắng 1, Hạng #2; /ranking: chọn mùa, hạng của bạn, top (T1 90, UI 40, T2 0) |
| L14 | UI điểm ở hộp kết quả / phòng chờ | UI | Sau trận xếp hạng | Phần điểm cộng lại; điểm ghế cập nhật | ✅ | hộp kết quả: +40 điểm · 40 (Cơ bản +20, Vé Cộng thêm 100% +20, Chuỗi thắng 1); điểm ghế 40/0 sau trận (WS: 74/4 → 90/0) |

### M. Vé điểm (0011)

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| M01 | Nhận vé qua giftcode | API | Code `caro.ticket` nhiều loại | `GET /tickets` đúng số | ✅ | GET /tickets = {"minus_50":2,"minus_100":1,"plus_50":1,"plus_100":2} |
| M02 | Payload vé sai | API | Tạo code `{"minus_50":0}`, khóa lạ, 101, `{}` | 422 `GIFT_INVALID_PAYLOAD` | ✅ |  422/GIFT_INVALID_PAYLOAD 422/GIFT_INVALID_PAYLOAD 422/GIFT_INVALID_PAYLOAD 422/GIFT_INVALID_PAYLOAD |
| M03 | Mở phòng với vé không có / loại sai | WS | `room.open ticket=plus_50` khi kho 0; `ticket=x` | `TICKET_NOT_AVAILABLE` / `TICKET_INVALID` | ✅ | vé không có → TICKET_NOT_AVAILABLE; loại sai → TICKET_INVALID |
| M04 | Đổi vé khi đã ghép | WS | `room.ticket` ở `ready_check` | Đổi được, đối thủ không thấy | ✅ | đổi vé plus_50 ở ready_check → room.state ticket=plus_50 chỉ gửi cho mình (đối thủ không thấy); đổi vé từng ván ở ready_check (G1–G4) |
| M05 | Đổi vé khi đã sẵn sàng | WS | `room.ticket` sau `room.ready true` | `ROOM_SELF_READY` | ✅ | đổi vé khi đã sẵn sàng → ROOM_SELF_READY |
| M06 | Vé cộng thêm khi thắng | WS+API | Thắng với `plus_100` | Điểm ×2, kho −1, `rating.ticket=plus_100` | ✅ | thắng với plus_100: delta=32 points=52 W1 L0 parts={"adjust":16,"base":20,"cap":0,"floor":0,"pair":-4,"streak":0} ticket=plus_100; kho 2→1 |
| M07 | Vé không có tác dụng không bị trừ | WS+API | Thắng với `minus_50` | Kho giữ nguyên, `rating.ticket=null` | ✅ | thắng với minus_50: kho 2→2, rating.ticket=null |
| M08 | Vé giảm trừ khi thua | WS+API | Thua với `minus_50` khi có điểm | Bị trừ một nửa, kho −1 | ✅ | A thua với minus_50: delta=-14 points=38 W0 L1 parts={"adjust":14,"base":-20,"cap":0,"floor":0,"pair":-8,"streak":0} ticket=minus_50; kho 2→1 / B: delta=28 points=28 W1 L0 parts={"adjust":0,"base":20,"cap":0,"floor":0,"pair":8,"streak":0} ticket=null |
| M09 | Sẵn sàng khi hết vé đã chọn | WS | Kho hết loại đã chọn, `room.ready true` | `TICKET_NOT_AVAILABLE` | ✅ | vé plus_50 đã dùng hết (kho 0), sẵn sàng → TICKET_NOT_AVAILABLE |
| M10 | UI vé | UI | Sảnh, phòng Đấu | Thẻ 4 loại; thanh vé, hộp thoại chọn vé, báo hết vé | ✅ | sảnh 4 loại vé (×0 mờ, cập nhật sau trận); thanh vé + hộp chọn vé; hết vé: "còn 0" viền đỏ, Sẵn sàng → "Bạn đã hết vé Cộng thêm 100%…". Thông báo này vẫn còn sau khi phòng tách đôi về chưa tìm (lỗi #6, giao diện) — **đã sửa, test lại trên dev đạt (mục 7)** |

### N. Bảo mật, vận hành

| ID | Trường hợp | Cách | Hành động | Mong đợi | Kết quả | Ghi chú |
|---|---|---|---|---|---|---|
| N01 | Health mọi BE | API | `GET /<service>/health` | 200 | ✅ |  admin=200 wallet=200 gift=200 caro-game=200 |
| N02 | API doc công khai | API | `/<service>/docs`, `openapi.json` | Có, mọi operation (trừ health / login / register) có security scheme | ✅ | docs: admin=200 wallet=200 gift=200 caro-game=200; operation thiếu security: không |
| N03 | API nội bộ không ra Internet | API | `/<service>/internal/…` qua domain công khai | 404 | ✅ |  /wallet/internal/v1/gift-parts/coin=404 /caro-game/internal/v1/gift-parts/ticket=404 /gift/internal/v1/x=404 /admin/internal/v1/x=404 |
| N04 | Admin key của service khác | API | Gọi API quản trị gift bằng khóa caro | 403 | ✅ | gift bằng khóa caro → 403 AUTH_INVALID_ADMIN_KEY |
| N05 | API "của mình" gọi bằng admin key | API | `GET /wallet/v1/me`, `/caro-game/v1/me`, `/tickets` chỉ với admin key | 401 | ✅ | wallet/me 401, caro/me 401, tickets 401 |
| N06 | CORS | API | Preflight từ origin lạ / FE | Không trả `Access-Control-Allow-Origin` cho origin lạ; FE có kèm credentials | ✅ | evil: không có ACAO; FE: access-control-allow-credentials: true access-control-allow-origin: https://plexo-dev.thanhldt.site  |
| N07 | Cookie phiên | API | Header `Set-Cookie` khi login | `HttpOnly`, `Secure`, `SameSite` | ✅ | HttpOnly; Secure; SameSite=Lax; Domain=thanhldt.site; Max-Age 30 ngày |
| N08 | Dữ liệu DB nhất quán (chỉ xem) | DB | SELECT đối chiếu ví / giao dịch / ván cược / lượt nhập / vé | Tổng giao dịch = số dư, không âm, số ván cược = số trận cược | ✅ | DB dev (chỉ đọc, SSH tunnel cổng dev 5433, read-only transaction): 12 ví — tổng giao dịch = số dư, balance_after cuối = số dư, không âm, held 0; 31 ván cược settled = 31 trận cược; 16 lượt nhập succeeded, redeemed_count khớp; vé âm: 0 |

## 4. Lỗi phát hiện

Mức độ: **Nghiệp vụ** — hành vi lệch yêu cầu đã chốt; **Trung bình** — sai dữ liệu / hành vi người dùng có thể gặp; **Nhẹ** — lệch spec ở đường ít gặp hoặc chỉ qua API (UI đã chặn), hiển thị. Không có lỗi chặn (mất tiền, sai điểm, lỗ hổng bảo mật). Cột *Kết quả* ở mục 3 giữ kết quả lúc phát hiện; lỗi đã sửa được test lại sau khi deploy dev (mục *Test lại*).

| # | Ca | Repo | Mô tả | Mức độ | Xử lý |
|---|---|---|---|---|---|
| 1 | A02 | admin-service | `POST /auth/register` với username có khoảng trắng đầu / cuối → 422: `pattern` của huma kiểm tra chuỗi gốc trước khi service bỏ khoảng trắng. Spec 0001: bỏ khoảng trắng đầu cuối. UI tự `trim` nên người dùng không gặp | Nhẹ | Đã sửa: `pattern` cho phép khoảng trắng đầu cuối, service bỏ khoảng trắng rồi lưu chữ thường. Test lại local: `"  Claude_Sp… "` → 201 `claude_sp…` |
| 2 | A06 | admin-service | `display_name` toàn khoảng trắng → 201, lưu **chuỗi rỗng** (`minLength` kiểm tra trước khi `TrimSpace`); tên dài 64 ký tự kèm khoảng trắng cũng bị từ chối nhầm. UI chặn bằng `trim().required()` nhưng API thì không | Trung bình | Đã sửa: service kiểm tra 1–64 ký tự **sau khi** bỏ khoảng trắng (`ErrInvalidDisplayName`, 422 `VALIDATION_FAILED`), bỏ `minLength` ở DTO; unit test rỗng / toàn khoảng trắng / 65 ký tự / 64 ký tự kèm khoảng trắng. Test lại local: `"   "` → 422 |
| 3 | A12 | admin-service | `POST /auth/logout` với phiên đã hết hạn → 401 (route bọc `SessionGuard`) và **không xóa cookie**. Spec 0001: vẫn coi như đăng xuất thành công, cookie bị xóa. UI vẫn chuyển về trang đăng nhập (`onSettled`) | Nhẹ | Đã sửa: route logout không bọc `SessionGuard` (security session không bắt buộc), middleware chỉ đọc token; có token thì hủy phiên, luôn 204 + xóa cookie. Test lại local: logout 2 lần cùng token / không token → 204 + `Max-Age=0`; verify sau đó 401 |
| 4 | F11 | caro-game-service | `room.ticket` ở phòng tự tạo với loại vé kho không có → `TICKET_NOT_AVAILABLE` thay vì `TICKET_NOT_ALLOWED`: `SetTicket` gọi `checkTicket` (kho) trước khi xét loại phòng. Gửi `null` thì đúng. UI không cho chọn vé ở phòng tự tạo | Nhẹ | Đã sửa: `SetTicket` đọc phòng trước khóa (như `Ready`), phòng tự tạo → `TICKET_NOT_ALLOWED` trước khi đọc kho vé; dưới khóa vẫn kiểm tra lại. Unit test thêm ca vé không có trong kho. Test lại local qua WebSocket: `TICKET_NOT_ALLOWED` |
| 5 | D13 | caro-game-ui | Bấm xác nhận đầu hàng đúng lúc trận vừa kết thúc vì hết giờ → server trả `MATCH_NOT_FOUND`, màn chơi hiện chữ đỏ *Không tìm thấy trận đấu.* cạnh kết quả | Nhẹ | Đã sửa: `useMatch` đánh dấu trận đã kết thúc (`match.ended` / `match.state` ended) → bỏ qua lỗi của lệnh gửi trước đó, xóa lỗi cũ khi có kết quả |
| 6 | M10 | caro-game-ui | Thông báo *Bạn đã hết vé … để sẵn sàng* vẫn hiện sau khi phòng tách đôi về *chưa tìm* (không còn nút Sẵn sàng) | Nhẹ | Đã sửa: `RoomProvider` xóa lỗi thao tác phòng khi nhận `room.notice` (tách đôi — lỗi của phòng cũ không còn đúng) |
| 7 | H07 | docs | Spec 0006 ghi điều khiển xem lại có *thanh trượt theo nước*; prototype đã chốt và UI không có | Tài liệu | Đã sửa (theo quyết định 2026-12-22): bỏ *thanh trượt theo nước* khỏi spec 0006 |
| 8 | E25 | caro-game-ui | Lối tắt trạng thái phòng trên rail bị cắt: *Phòng chờ · chưa t…* (rộng 1024 px) | Nhẹ | Đã sửa: nhãn lối tắt trên rail xuống dòng thay vì cắt (`RoomShortcut`, prototype sảnh / màn chơi). Test lại local 1024 px: hiện đủ *Phòng chờ · chưa tìm* trên 2 dòng |
| 9 | J18 | gift-service, spec 0008 | Nhập lại code khi lượt nhập còn phần quà chưa trao (chờ tự gọi lại / chờ quản trị) vẫn hiện *đã phát đến bạn* và gọi tiếp phần thiếu — spec 0008 / Checkpoint 1 viết rộng hơn yêu cầu [Phase 2 mục 2.2](Phase%202.md#22-giftcode-plexo-gift-service) *mỗi người nhập một code một lần* | Nghiệp vụ | Đã sửa (quyết định 2026-12-22): đã có lượt nhập → 409 `GIFT_CODE_ALREADY_REDEEMED`, không gọi handler; chỉ request tới đúng lúc lượt nhập đang được trao nhận thông báo đã phát quà. `RedemptionService.existing`, `LockRepository.Held`, unit test `TestRedeemWhileGrantingShowsGranted`; spec 0008. Test lại trên dev: mục 9 |

Ghi chú khác (không phải lỗi):

- `room.join` mã sai khi đang ở phòng trả `ROOM_NOT_FOUND` (xét mã trước, đúng mã mới `PLAYER_IN_ROOM`) — spec không quy định thứ tự.
- API quản trị không gửi `X-Admin-Key` trả 403 `AUTH_INVALID_ADMIN_KEY` (không phải 401).
- Trên server, Postgres cổng `5432` là **prod**, dev là `5433` (đã ghi vào file ghi chú môi trường test).

## 5. Dữ liệu test đã tạo trên dev

Danh sách đầy đủ ở file ghi chú môi trường test (không commit). Tóm tắt:

- Tài khoản `claude_t1`…`claude_t4`, `claude_ui`; `claude_blankname`, `claude_dn…` (tên rỗng — lỗi #2).
- Giftcode tiền tố `TEST` + 3 code sinh ngẫu nhiên — **đã tắt hết**.
- Mùa `TEST Claude kiểm thử` (đã kết thúc sớm; mùa đã bắt đầu không xóa được nên vẫn hiện trong danh sách mùa và trang Xếp hạng).
- Ứng dụng mở rộng `test-claude` — đã xóa.
- Chạy bổ sung (mục 8): handler `test.claude_down`, `test.claude_reject` và giftcode `TESTJA…` / `TESTJB…` / `TESTJC…` — đã tắt; mùa `TEST Claude ghép theo điểm` (07:29–07:37 UTC, đã kết thúc sớm; `claude_t1` 120 điểm); trận hòa 225 nước `claude_t1`–`claude_t2` cược 10 (số dư không đổi); `claude_t3` +16 PXC từ giftcode test.
- Test lại giftcode (mục 9): giftcode `TESTRE5…` / `TESTRE11…` / `TESTRA…` / `TESTRB…` / `TESTRC…` (đã tắt), bật tạm rồi tắt lại handler `test.claude_down` / `test.claude_reject`; `claude_t3` 43 PXC, `claude_t4` 2 PXC.
- Test lại (mục 7): tài khoản `claude_case2`, `claude_name64`; giftcode `TESTRT…` (1 vé +100% cho `claude_ui`) — đã tắt; mùa `TEST Claude test lại` (≈2 phút, đã kết thúc sớm; `claude_ui` 40 điểm, `claude_t2` 0 điểm).

## 6. Công cụ

- `curl` + `jq` cho REST; client WebSocket viết bằng Go (`github.com/coder/websocket`, cùng thư viện với service) chạy kịch bản nhiều người chơi có kiểm tra tự động — để ngoài repo (thư mục tạm của Claude).
- Built-in browser của Claude cho UI (viewport 1024 × 768).
- DB dev: chỉ đọc, qua SSH tunnel, transaction `read_only`.

*Chạy ngày 2026-12-22 trên dev.*

## 7. Test lại sau sửa lỗi

Chạy trên dev sau khi deploy bản sửa (mục 4). Đạt hết thì cột *Kết quả* của ca ở mục 3 đổi thành ✅ (ghi chú giữ lỗi đã gặp + "đã sửa, test lại đạt").

| Lỗi | Ca test lại | Cách | Hành động | Mong đợi | Kết quả |
|---|---|---|---|---|---|
| #1 | A02 | API | Đăng ký `"  Claude_Case2 "` | 201, lưu `claude_case2` | ✅ `"  Claude_Case2 "` → 201, username `claude_case2` |
| #2 | A06 | API | Đăng ký tên `"   "`; tên 65 ký tự; tên 64 ký tự kèm khoảng trắng hai đầu | 422 / 422 / 201 | ✅ `"   "` → 422; 65 ký tự → 422; 64 ký tự kèm khoảng trắng hai đầu → 201 |
| #3 | A12 | API | Logout; logout lại token đã logout; logout không token | 204, `Set-Cookie` xóa cookie | ✅ logout → 204; lại token đã logout → 204, cookie bị xóa (`Max-Age=0`); không token → 204, cookie bị xóa; verify sau đó → 401 |
| #4 | F11 | WS | Phòng tự tạo, `room.ticket` loại kho không có / có | Cả hai `TICKET_NOT_ALLOWED` | ✅ phòng tự tạo: vé kho không có (`plus_50`) → `TICKET_NOT_ALLOWED`; vé có trong kho (`minus_50`) → `TICKET_NOT_ALLOWED` |
| #5 | D13 | UI | Chơi với máy, xác nhận đầu hàng nhưng lệnh tới server sau khi hết giờ (giả lập mạng chậm trong trang) | Chỉ hộp kết quả, không có chữ lỗi đỏ | ✅ giả lập mạng chậm (giữ lệnh `match.resign` 35 giây trong trang): trận hết giờ trước, server trả `MATCH_NOT_FOUND` 35 giây sau khi bấm; màn chơi chỉ hiện *Thất bại · Bạn đã hết thời gian lượt đi.*, không có chữ lỗi |
| #6 | M10 | UI + WS | Hết vé đã chọn, bấm Sẵn sàng (báo hết vé), đối thủ rời phòng | Về *chưa tìm*, không còn thông báo hết vé | ✅ mùa TEST, thắng với vé +100% (vé bị dùng, +20 + 20 điểm) → bấm Sẵn sàng: *Bạn đã hết vé Cộng thêm 100%…*; đối thủ (WS) rời phòng → về *chưa tìm*, chỉ còn *Đối thủ đã rời phòng…*, thông báo hết vé đã mất |
| #7 | H07 | Tài liệu | Đối chiếu spec 0006 với màn xem lại | Khớp | ✅ spec đã sửa |
| #8 | E25 | UI | Ở phòng chưa tìm, về sảnh, rộng 1024 px (VI và EN) | Nhãn rail hiện đủ | ✅ 1024 px: *Phòng chờ · chưa tìm* và *Waiting room · not searching* hiện đủ trên 2 dòng |

## 8. Chạy bổ sung các ca từng bỏ qua

Lần chạy đầu bỏ qua G12, K03, J18, L10 với lý do "unit test đã phủ". Rà lại thì unit test chỉ chạy trong một service với ví / Redis / handler giả, và nhánh *nước cuối lấp kín bàn → hòa* không có test nào chạy qua — nên chạy thật trên dev (không đụng dữ liệu người khác) và thêm unit test còn thiếu.

| Ca | Cách dựng trên dev | Kết quả |
|---|---|---|
| G12 | Harness đi đủ 225 nước theo mẫu không có 5 liên tiếp | ✅ `board_full` / `draw` |
| K03 | Trận hòa G12 đặt cược 10 | ✅ hai ví nhận lại đúng mức cược |
| J18 | Handler TEST riêng lỗi tạm (host không tồn tại) / lỗi 4xx (khóa sai) | ✅ đủ 3 nhánh lỗi và 2 đường phục hồi (tự gọi lại, quản trị gọi lại) |
| L10 | Mùa TEST, dựng chênh 120 điểm | ✅ chưa ghép ngay, ghép sau 10,9 giây |

Unit test thêm: `plexo-caro-game-service` `TestLastMoveFillingBoardEndsDraw` (bàn 3×3).

## 9. Test lại giftcode sau khi đổi *nhập một lần*

Chạy trên dev sau khi deploy `plexo-gift-service` `d3ee30f` (lỗi #9).

| Ca | Hành động | Mong đợi | Kết quả |
|---|---|---|---|
| J05 | Nhập code 1 phần, nhập lại | 200 → 409 | ✅ 200 → 409 `GIFT_CODE_ALREADY_REDEEMED`, quà trao một lần |
| J11 | 5 request song song cùng code | Một lượt nhập, quà trao một lần; tới lúc đang trao → đã phát quà, tới sau → 409 | ✅ 1×200, 2×202, 2×409; handler gọi 1 lần |
| J18 | Lỗi tạm / lỗi 4xx, nhập lại, phục hồi | Nhập lại → 409, không gọi handler; tự gọi lại / quản trị gọi lại trao phần thiếu | ✅ đủ 3 nhánh; nhập lại không gọi handler; phục hồi đúng; mỗi phần trao đúng một lần |

