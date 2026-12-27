# plexo-caro-game-ui

**FE (Next.js)** · route `plexo.thanhldt.site/games/caro` (`basePath`) · local `http://localhost:3001/games/caro` (mở qua `localhost:3000/games/caro`)

Quy ước chung: [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs). Giao thức realtime: [Caro: vào trận](../specs/SPEC-0004-caro-matchmaking.md#kết-nối-realtime), [diễn biến trận đấu](../contracts/plexo-caro-game-service.md#spec-0005).

Giao diện game Caro: chơi với bot, chơi online, xem lịch sử và xem lại trận. Ứng dụng mở rộng của Plexo — đăng nhập qua `plexo-main-ui`, dùng chung cookie phiên (cùng origin).

## Cấu trúc

### Trang và tính năng

Đường dẫn đã gồm `basePath` `/games/caro`.

| Route | Mô tả |
|---|---|
| `/games/caro` | Sảnh: nút *Đấu* (`room.open` với cược / vé chọn lần trước — `localStorage` `caro.find_stake`, `caro.find_ticket`, vé đã hết thì *Không dùng vé* — rồi vào phòng chờ; mô tả *chỉ tính cược* khi không có mùa đang diễn ra), chơi với máy, chơi với bạn bè (tạo phòng / vào phòng bằng mã); đang ở phòng chờ thì thay nút *Đấu* bằng thẻ phòng chờ (chưa tìm / đang tìm / chờ đối thủ / đủ người) và vô hiệu các cách chơi khác (tooltip); thông báo phòng đóng; thẻ mùa xếp hạng luôn hiện (tên mùa, điểm, hạng, chuỗi, còn bao lâu hết mùa; nghỉ giữa mùa: bắt đầu sau… / *Chưa có thông tin mùa giải mới*, bấm xem mùa trước; chưa có mùa nào: bắt đầu sau… / *Chưa có thông tin mùa giải mới* — dựa vào `ranking`, `next_season` của `/me` và `GET /ranking/seasons`; thời gian theo ngày / giờ / phút làm tròn xuống, `timeUntil`; tới mốc mùa thì `useSeasonBoundary` đọc lại `/me` + danh sách mùa), thẻ *Vé điểm* (luôn đủ 4 loại, loại hết vé ×0), thống kê (số trận, tỉ lệ thắng = thắng / tổng; thắng / thua / hòa), trận gần đây (kèm số PXC / điểm được / mất) |
| `/games/caro/room` | Phòng chờ: phòng *Đấu* — chưa tìm (`idle`): *Đổi cược* (`StakeRangeDialog`, một mức / khoảng, `room.stake {stake_min, stake_max}`) và chọn vé, *Tìm trận* (`room.find`, báo số dư không đủ / hết vé) → đang tìm: *Hủy* (`room.cancel`; cược khóa, tooltip) → ghép được: sẵn sàng; tách đôi (`room.notice` *opponent_left* / *ready_timeout*) hiện thông báo trong phòng; cược / vé đang dùng ghi lại vào `localStorage` cho lần bấm *Đấu* sau; thanh mức cược (chủ phòng tự tạo đổi được khi chưa sẵn sàng), báo số dư không đủ / giữ tiền lỗi / chủ phòng đổi mức cược, phòng tự ghép: thanh vé điểm + hộp thoại đổi vé (khi chưa sẵn sàng), báo hết vé khi bấm sẵn sàng; hai ghế, sẵn sàng / bỏ sẵn sàng, hạn sẵn sàng, đếm ngược vào trận, mã phòng + mời ra (chủ phòng tự tạo), kết quả ván trước; phòng tự ghép: điểm hai người, khoảng điểm đang tìm (tính từ `rules.ranking` và `searching_since`) — chỉ khi ghế có `points` (mùa đang diễn ra), lúc nghỉ giữa mùa hiện *Đang nghỉ giữa mùa · trận không tính điểm*; không ở phòng nào → về sảnh |
| `/games/caro/play/[matchUuid]` | Màn chơi: bàn cờ gỗ có trục tọa độ, đồng hồ lượt, danh sách nước đi, đầu hàng / thoát trận (có xác nhận), thẻ thông tin (chế độ, mức cược), hộp kết quả phủ bàn cờ (lý do, số PXC được / mất, điểm xếp hạng và các phần cộng lại theo phía mình, dòng *Vé {tên}* khi vé được dùng; online: về phòng chờ (cả khi đối thủ thoát trận và mình ở lại phòng — phòng *Đấu* tách đôi / phòng tự tạo còn mở) / về sảnh nếu không còn ở phòng; với máy: ván mới) |
| `/games/caro/history` | Lịch sử trận (lọc theo chế độ, phân trang; nhãn Chiến thắng / Thất bại / Thất bại (thoát trận) / Hòa, số PXC / điểm được / mất) |
| `/games/caro/history/[matchUuid]` | Xem lại trận từng nước (về đầu / lùi / tiến / tới cuối); loại phòng, số PXC được / mất và mức cược, số điểm và điểm sau trận (kèm vé đã dùng) |
| `/games/caro/ranking` | Bảng xếp hạng: chọn mùa theo tên (theo `uuid`), thời gian mùa, thẻ của mình (hạng, điểm, chuỗi, thắng / thua / hòa), top 100, dòng của mình ghim dưới khi ngoài top; chưa có hạng; nghỉ giữa mùa (thẻ đếm ngược trên bảng mùa vừa kết thúc, `next_season` từ `/me`); chưa có mùa (đếm ngược / *Chưa có mùa giải*) |

| Feature | Nội dung |
|---|---|
| `session` | `getMe()` (Server Component, `GET /me` — tạo Player lần đầu), đăng xuất, kết nối realtime theo phiên (`lib/realtime/socket.ts`; `server-clock.ts` đo độ lệch đồng hồ máy từ `sent_at`, `useCountdown` / `useElapsed` / `useServerNow` dùng `serverNow()`), `GameShell` (khung Đấu trường: rail / top bar / tab bar, menu tài khoản, lối tắt phòng chờ, khóa điều hướng khi đang trong trận) |
| `room` | `RoomProvider` / `useRoom` — một nguồn trạng thái phòng chờ và trận hiện tại (`session.ready`, `room.state`, `room.closed`, `room.notice`, `match.started` / `ended`), thao tác `room.*` (gồm `room.open` / `find` / `cancel`, `room.stake` một mức hoặc khoảng, `room.ticket`; bỏ qua `ROOM_INVALID_STATE` — thao tác tới đúng lúc phòng đổi trạng thái), lỗi giữ cược khi hết đếm ngược (`error` không có `reply_to`), đọc lại số dư khi trận bắt đầu / kết thúc; màn phòng chờ, `StakeBar` / `StakeDialog` / `StakeRangeDialog`, `useMatchPrefs` (cược / vé chọn lần trước), `useStakeFormat` (định dạng mức cược / ±PXC) |
| `lobby` | Sảnh, `useBotMatch`, form mã phòng |
| `match` | `useMatch` — trạng thái trận qua WebSocket (đồng bộ khi mở / kết nối lại, nước đi, kết thúc, `match.rated`, đối thủ mất kết nối theo `opponent_online` / `opponent.*`, đầu hàng, thoát trận; `match.sync` trả `MATCH_NOT_FOUND` → đọc chi tiết trận REST để hiện kết quả trận đã lưu), trạng thái kết nối là nhãn cạnh tên trong `PlayerRow` (không chèn gì trên bàn cờ), `useResultText` (tiêu đề / nhãn / lý do kết thúc theo phía mình), màn chơi, hộp kết quả |
| `history` | Danh sách trận, chi tiết + xem lại (`useReplay`) |
| `ranking` | Trang bảng xếp hạng (`useSeasons` — `GET /ranking/seasons` trả cả mùa sắp tới, hook lọc lấy mùa đã bắt đầu; mùa dùng `status` — `useLeaderboard`), `SeasonCard` (sảnh), `useSeasonBoundary` (tự chuyển trạng thái ở mốc mùa), `RatingBreakdown` (hộp kết quả: diễn giải `rating.parts`), `useRankingFormat`; `match.ended` có `rating` → đọc lại query xếp hạng và `router.refresh()` (thẻ mùa ở sảnh) |
| `ticket` | Vé điểm (spec 0011): `useTickets` (`GET /tickets`; đọc lại khi `match.ended` có `rating` và khi gặp `TICKET_NOT_AVAILABLE`), `TicketCard` (sảnh), `TicketPicker` (hộp thoại đổi vé), `TicketBar` / `TicketDialog` (phòng chờ), `useTicketLabels` |
| `wallet` | Số dư Plexo Coin trên rail / top bar, chỉ xem (trang ví ở plexo-main-ui) |
| `preferences` | Hộp thoại Cài đặt: chủ đề, ngôn ngữ (dùng chung cookie với plexo-main-ui); múi giờ hiển thị tự lấy theo trình duyệt (`TimeZoneSync`, cookie `plexo_tz` — [`architecture.md` mục 8](../architecture.md#8-chung)) |

### Luồng vận hành

Nghiệp vụ: [Caro: vào trận](../specs/SPEC-0004-caro-matchmaking.md), [diễn biến trận đấu](../specs/SPEC-0005-caro-gameplay.md), [lịch sử và thống kê](../specs/SPEC-0006-caro-history-and-stats.md).


- **Đăng nhập**: chưa có cookie → `middleware.ts` chuyển sang `{NEXT_PUBLIC_PLEXO_UI_URL}/login?returnTo=/games/caro/...`. Phiên hết hạn khi đang chơi (REST 401 hoặc WebSocket đóng mã `4401`) → chuyển sang đăng nhập.
- **Realtime**: một kết nối WebSocket mỗi tab (`RealtimeProvider` trong `(game)/layout.tsx`); mất kết nối → tự kết nối lại (1s, 2s, 4s… tối đa 10s) rồi `match.sync`.
- **Điều hướng tự động** (`RoomProvider`): có trận chưa kết thúc → mọi trang chuyển sang màn chơi (điều hướng bị khóa, tooltip "Đang trong trận, không thể thao tác!"); vừa mở phòng *Đấu* / tạo / vào phòng hoặc ghép được đối thủ → phòng chờ; phòng đóng khi đang ở phòng chờ → sảnh (kèm thông báo lý do; ở màn chơi thì hộp kết quả đã báo nên không báo lại).
- Luật chơi / thời lượng (kích thước bàn, số quân thắng, thời gian mỗi lượt, hạn sẵn sàng, thời gian giữ ghế) lấy từ `session.ready.rules` (`useRoom().rules`), không hard code; thời gian giữ ghế còn lại tính từ `seats[].offline_since`.
- Link nội bộ dùng `next/link` / router (tự gắn `basePath`); link sang plexo-main-ui dùng thẻ `<a>` (`src/lib/plexo-urls.ts`).

## Biến môi trường

| Biến | Ý nghĩa |
|---|---|
| `NEXT_PUBLIC_CARO_GAME_API_URL`, `NEXT_PUBLIC_CARO_GAME_WS_URL` | REST / WebSocket của `plexo-caro-game-service` (gắn lúc build) |
| `NEXT_PUBLIC_ADMIN_API_URL` | Đăng xuất qua `plexo-admin-service` |
| `NEXT_PUBLIC_WALLET_API_URL` | Số dư trên header (`plexo-wallet-service`) |
| `NEXT_PUBLIC_PLEXO_UI_URL` | Trang đăng nhập / trang chủ Plexo |
| `CARO_GAME_API_INTERNAL_URL` | URL nội bộ cho Server Component trên server |
| `SESSION_COOKIE_NAME` | Tên cookie phiên của môi trường (đọc lúc chạy, trong `middleware.ts`) |

## Quy ước code

Theo quy ước chung ở [`architecture.md` mục 14](../architecture.md#14-frontend-nextjs); repo không có quy ước riêng.
