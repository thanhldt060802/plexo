# plexo-caro-game-ui

**FE (Next.js)** · route `plexo.thanhldt.site/games/caro` (`basePath`) · local `http://localhost:3001/games/caro` (mở qua `localhost:3000/games/caro`)

Quy ước chung: [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs). Giao thức realtime: [Caro: vào trận](../specs/SPEC-0004-caro-matchmaking.md#kết-nối-realtime), [diễn biến trận đấu](../contracts/plexo-caro-game-service.md#spec-0005).

Giao diện game Caro kiểu game (khung ngang 16:9, toàn màn hình): chơi với bot, chơi online, xem lịch sử và xem lại trận. Ứng dụng mở rộng của Plexo — đăng nhập qua `plexo-main-ui`, dùng chung cookie phiên (cùng origin).

## Cấu trúc

Giao diện kiểu game ([SPEC-0012](../specs/SPEC-0012-caro-game-ui.md), D-063): mọi màn trong một khung ngang 16:9, toàn màn hình bắt buộc, vào game qua cổng [SPEC-0013](../specs/SPEC-0013-caro-game-entry.md). Source dựng lại từ PH-04/M5 theo [CP-04-2](../../task-phases/phase-04/cp-04-2-caro-ui-foundation.md) (D-068 – D-070); quy ước riêng: [`architecture.md` §14 → *Caro: giao diện kiểu game*](../architecture.md#14-frontend-nextjs).

```
src/
  app/(game)/layout.tsx     # GameRoot: khung ngang → cổng vào game → màn + thanh trên; màn chắn toàn màn hình phủ trên
  app/(game)/**/page.tsx    # mỏng, chỉ dựng view của feature
  components/atoms|molecules|organisms|templates   # UI kiểu game, chỉ nhận props (StageTemplate = khung 960 × 540)
  features/stage/           # useFullscreen, FullscreenGate (màn chắn + thông báo xoay ngang), InMatchProvider
  features/session/         # GameRoot, GameEntry (cổng vào game), BootScreen / EntryDialog, TopBar, useMeQuery / useMe, đăng xuất, SessionRealtimeProvider
  features/<lobby|room|match|history|ranking|ticket|wallet|preferences>/   # api.ts, queries.ts, types.ts, hooks/, components/
  features/board/           # (M6) bàn cờ Phaser — nơi duy nhất import phaser
  lib/                      # apiRequest (có timeoutMs), realtime/ (GameSocket + reconnectNow, RealtimeProvider, server-clock), i18n, constants
  hooks/                    # useStageScale / useFitScale, useMediaQuery, useCountdown, useElapsed, useServerNow…
```

### Trang và tính năng

Đường dẫn đã gồm `basePath` `/games/caro`. Mọi route đi qua cổng vào game và nằm trong khung ngang.

| Route | Mô tả |
|---|---|
| `/games/caro` | Sảnh (SPEC-0012 §Sảnh): tên game; *Đấu* (`room.open` với cược / vé chọn lần trước — `localStorage` `caro.find_stake`, `caro.find_ticket`, vé đã hết thì *Không dùng vé* — rồi vào phòng chờ; mô tả *chỉ tính cược* khi không có mùa đang diễn ra), *Chơi với máy* (`bot.start`), *Chơi với bạn bè* (hộp thoại: *Tạo phòng*; mã phòng + *Vào phòng*; lỗi định dạng và `ROOM_NOT_FOUND` / `ROOM_BANNED` / `ROOM_FULL` / `ROOM_SELF_JOIN` hiện trong hộp); đang ở phòng chờ: thẻ phòng chờ thay nút *Đấu* (chưa tìm / đang tìm `m:ss` / chờ đối thủ + mã / đủ người, *Về phòng chờ*), hai chế độ kia vô hiệu kèm tooltip; phòng đóng (`kicked`, `host_left`, `disconnected`) → thông báo nổi dưới thanh trên; thanh vé (`TicketSummaryBar`, đủ 4 loại, loại 0 vé mờ); huy hiệu mùa góc dưới trái (`SeasonBadge`, trạng thái như thẻ mùa cũ — `ranking`, `next_season` của `/me` và `GET /ranking/seasons`; tới mốc mùa `useSeasonBoundary` đọc lại `/me` + danh sách mùa), bấm mở *Xếp hạng* |
| `/games/caro/room` | Phòng chờ — **màn tạm** tới M6 (CP-04-2 ý 8a'): *Về sảnh*, *Rời phòng* (`room.leave`) |
| `/games/caro/play/[matchUuid]` | Màn chơi — **màn tạm** tới M6; thanh trên gọn, Lịch sử / Xếp hạng khóa trong trận |
| `/games/caro/history`, `/games/caro/history/[matchUuid]`, `/games/caro/ranking` | Bảng phủ Lịch sử / Xem lại / Xếp hạng — **màn tạm** tới M7; thanh trên tô sáng icon, chip trạng thái phòng khi đang ở phòng chờ |

**Thanh trên** (`TopBar`, mọi màn sau cổng vào game): người chơi (avatar chữ cái đầu, tên, `@username` — chỉ xem), số dư PXC (`useWallet`, lỗi thì ẩn), icon Lịch sử / Xếp hạng / Cài đặt (icon của bảng / hộp đang mở tô sáng). Đang ở phòng chờ mà mở bảng phủ hoặc Cài đặt (ngoài màn phòng chờ) → chip trạng thái phòng (*Phòng chờ · chưa tìm*, *Đang tìm trận · m:ss*, *Chờ đối thủ* + mã, *Phòng chờ · 2/2*) + *Về phòng chờ* (bấm khi Cài đặt mở thì đóng Cài đặt). Có trận dở: Lịch sử / Xếp hạng vô hiệu, trỏ / chạm hiện *Đang trong trận, không thể thao tác!*; màn chơi dùng thanh gọn.

**Cài đặt** (`SettingsDialog`, hộp giữa khung, nền mờ dưới thanh trên): ngôn ngữ (cookie `NEXT_LOCALE` dùng chung, server action `setLocale` + `router.refresh()`), *Về trang chủ Plexo* (khóa trong trận), *Đăng xuất* (`POST /auth/logout` → trang đăng nhập). Không có chủ đề, không có tùy chọn toàn màn hình.

| Feature | Nội dung |
|---|---|
| `stage` | Khung và thiết bị: `useFullscreen` (toàn màn hình qua Fullscreen API trên cả trang, dạng ứng dụng coi như toàn màn hình, không có Fullscreen API → hướng dẫn thêm vào Màn hình chính; bật xong xin khóa hướng ngang), `FullscreenGate` (màn chắn — thêm dòng nhắc khi có trận dở qua `InMatchProvider` — và thông báo xoay ngang khi cảm ứng + cầm dọc) |
| `session` | `GameRoot`, `GameEntry` (cổng vào game), `BootScreen` / `EntryDialog`, `useMeQuery` / `useMe` (`GET /me` từ trình duyệt — tạo Player lần đầu), `TopBar`, đăng xuất, `SessionRealtimeProvider` (kết nối realtime theo phiên; `server-clock.ts` đo độ lệch đồng hồ máy từ `sent_at`), `ScreenPending` (màn tạm tới M6 / M7) |
| `room` | `RoomProvider` / `useRoom` — một nguồn trạng thái phòng chờ và trận hiện tại (`session.ready`, `room.state`, `room.closed`, `room.notice`, `match.started` / `ended` / `rated`), thao tác `room.*` (bỏ qua `ROOM_INVALID_STATE`), lỗi giữ cược khi hết đếm ngược, đọc lại số dư / vé / xếp hạng / `/me` khi trận bắt đầu / kết thúc, điều hướng tự động; `useMatchPrefs`, `useStakeFormat` (giao diện phòng chờ dựng ở M6) |
| `lobby` | `LobbyView`, `FriendsDialog`, `useBotMatch`, schema mã phòng |
| `match` | `useMatch`, `useResultText`, kiểu dữ liệu trận (giao diện màn chơi dựng ở M6) |
| `history` | API / query lịch sử, `useReplay`, `useMatchLabels` (giao diện ở M7) |
| `ranking` | API / query mùa và bảng xếp hạng, `SeasonBadge` (sảnh), `useSeasonBoundary`, `useRankingFormat` (bảng phủ Xếp hạng ở M7) |
| `ticket` | `useTickets` (`GET /tickets`; đọc lại khi `match.ended` có `rating` và khi gặp `TICKET_NOT_AVAILABLE`), `TicketSummaryBar` (sảnh), `useTicketLabels` |
| `wallet` | Số dư Plexo Coin trên thanh trên, chỉ xem (trang ví ở plexo-main-ui) |
| `preferences` | `SettingsDialog`, `setLocale`; múi giờ hiển thị tự lấy theo trình duyệt (`TimeZoneSync`, cookie `plexo_tz` — [`architecture.md` mục 8](../architecture.md#8-chung)) |

### Luồng vận hành

Nghiệp vụ: [Caro: vào trận](../specs/SPEC-0004-caro-matchmaking.md), [diễn biến trận đấu](../specs/SPEC-0005-caro-gameplay.md), [lịch sử và thống kê](../specs/SPEC-0006-caro-history-and-stats.md), [vào game](../specs/SPEC-0013-caro-game-entry.md).

- **Đăng nhập**: chưa có cookie → `middleware.ts` chuyển sang `{NEXT_PUBLIC_PLEXO_UI_URL}/login?returnTo=/games/caro/...`. Phiên hết hạn (`GET /me` / REST 401 — `QueryCache` chuyển sang đăng nhập kèm đường dẫn hiện tại — hoặc WebSocket đóng mã `4401`) → đăng nhập.
- **Cổng vào game** (`GameEntry`, SPEC-0013): (1) `GET /me` (chờ tối đa `ME_TIMEOUT_MS` = 10 s, không tự thử lại) — chờ: *Đang vào game…*; 5xx → *Không vào được game* + *Chưa tải được dữ liệu người chơi…*; lỗi mạng / quá giờ → chữ `errors.NETWORK_ERROR`; chỉ hai nút *Về trang chủ Plexo*, *Thử lại* (gọi lại `GET /me`, nút vô hiệu và hiện *Đang vào game…* trong lúc chờ; thành công thì vào đúng đường dẫn ban đầu). (2) Chỉ khi (1) xong mới mở WebSocket; chờ `session.ready` (*Đang kết nối…*), có trận dở thì chờ tới khi đã ở `/play/<uuid>`; quá `SESSION_READY_TIMEOUT_MS` = 10 s → *Đang kết nối…* + chữ lỗi mạng, *Thử lại* = `GameSocket.reconnectNow()`; kết nối được lúc nào vào lúc đó. Đã vào game rồi thì mất kết nối / lỗi API không quay về màn khởi động.
- **Toàn màn hình**: màn chắn phủ mọi màn (kể cả màn khởi động / lỗi) khi chưa toàn màn hình và không ở dạng ứng dụng; không tự bật; màn bên dưới giữ nguyên trạng thái.
- **Realtime**: một kết nối WebSocket mỗi tab (`RealtimeProvider` trong `GameEntry`); mất kết nối → tự kết nối lại (1s, 2s, 4s… tối đa 10s) rồi `match.sync`.
- **Điều hướng tự động** (`RoomProvider`): có trận chưa kết thúc → mọi trang chuyển sang màn chơi; vừa mở phòng *Đấu* / tạo / vào phòng hoặc ghép được đối thủ → phòng chờ; phòng đóng khi đang ở phòng chờ → sảnh (kèm thông báo lý do; ở màn chơi thì hộp kết quả đã báo nên không báo lại).
- Luật chơi / thời lượng lấy từ `session.ready.rules` (`useRoom().rules`), không hard code.
- Link nội bộ dùng `next/link` / router (tự gắn `basePath`); link sang plexo-main-ui dùng thẻ `<a>` (`src/lib/plexo-urls.ts`).

## Biến môi trường

| Biến | Ý nghĩa |
|---|---|
| `NEXT_PUBLIC_CARO_GAME_API_URL`, `NEXT_PUBLIC_CARO_GAME_WS_URL` | REST / WebSocket của `plexo-caro-game-service` (gắn lúc build) |
| `NEXT_PUBLIC_ADMIN_API_URL` | Đăng xuất qua `plexo-admin-service` |
| `NEXT_PUBLIC_WALLET_API_URL` | Số dư trên thanh trên (`plexo-wallet-service`) |
| `NEXT_PUBLIC_PLEXO_UI_URL` | Trang đăng nhập / trang chủ Plexo |
| `SESSION_COOKIE_NAME` | Tên cookie phiên của môi trường (đọc lúc chạy, trong `middleware.ts`) |

## Quy ước code

Theo [`architecture.md` mục 14](../architecture.md#14-frontend-nextjs), kèm phần riêng *Caro: giao diện kiểu game* (khung 960 × 540, thang chữ nhỏ nhất 17 px logic, không `next-themes`, cổng vào game phía trình duyệt, Phaser chỉ ở `features/board`).
