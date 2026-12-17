# plexo-caro-game-ui

**FE (Next.js)** · route `plexo.thanhldt.site/games/caro` (`basePath`) · local `http://localhost:3001/games/caro` (mở qua `localhost:3000/games/caro`)

Quy ước chung: [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs). Giao thức realtime: [Caro: vào trận](../specs/0004-caro-matchmaking.md#2-kết-nối-realtime), [diễn biến trận đấu](../specs/0005-caro-gameplay.md#5-message).

## Mục đích

Giao diện game Caro: chơi với bot, chơi online, xem lịch sử và xem lại trận. Ứng dụng mở rộng của Plexo — đăng nhập qua `plexo-main-ui`, dùng chung cookie phiên (cùng origin).

## Trang và tính năng

Đường dẫn đã gồm `basePath` `/games/caro`.

| Route | Mô tả |
|---|---|
| `/games/caro` | Sảnh: chơi với máy, chơi online (tìm trận ngẫu nhiên, tạo phòng / vào phòng bằng mã), tiếp tục trận đang dở, thống kê cá nhân |
| `/games/caro/play/[matchUuid]` | Màn chơi: bàn cờ, đồng hồ lượt, đầu hàng, hộp thoại kết quả (ván mới / xem lại / về sảnh) |
| `/games/caro/history` | Lịch sử trận (lọc theo chế độ, phân trang) |
| `/games/caro/history/[matchUuid]` | Xem lại trận từng nước (về đầu / lùi / tiến / tới cuối / thanh trượt) |

| Feature | Nội dung |
|---|---|
| `session` | `getMe()` (Server Component, `GET /me` — tạo Player lần đầu), đăng xuất, kết nối realtime theo phiên, thanh điều hướng |
| `lobby` | `useBotMatch`, `useMatchmaking` (hàng chờ, phòng; hộp thoại chờ có mã phòng + thời gian còn lại; form mã phòng), `useActiveMatch` |
| `match` | `useMatch` — trạng thái trận qua WebSocket (đồng bộ khi mở / kết nối lại, nước đi, kết thúc, đối thủ mất kết nối), màn chơi, hộp thoại kết quả |
| `history` | Danh sách trận, chi tiết + xem lại (`useReplay`) |
| `wallet` | Số dư Plexo Coin trên header, chỉ xem (trang ví ở plexo-main-ui) |
| `preferences` | Ngôn ngữ / giao diện (dùng chung cookie với plexo-main-ui) |

## Luồng vận hành

Nghiệp vụ: [Caro: vào trận](../specs/0004-caro-matchmaking.md), [diễn biến trận đấu](../specs/0005-caro-gameplay.md), [lịch sử và thống kê](../specs/0006-caro-history-and-stats.md).


- **Đăng nhập**: chưa có cookie → `middleware.ts` chuyển sang `{NEXT_PUBLIC_PLEXO_UI_URL}/login?returnTo=/games/caro/...`. Phiên hết hạn khi đang chơi (REST 401 hoặc WebSocket đóng mã `4401`) → chuyển sang đăng nhập.
- **Realtime**: một kết nối WebSocket mỗi tab (`RealtimeProvider` trong `(game)/layout.tsx`); mất kết nối → tự kết nối lại (1s, 2s, 4s… tối đa 10s) rồi `match.sync`.
- Link nội bộ dùng `next/link` / router (tự gắn `basePath`); link sang plexo-main-ui dùng thẻ `<a>` (`src/lib/plexo-urls.ts`).

## Cấu hình (`.env`)

| Biến | Ý nghĩa |
|---|---|
| `NEXT_PUBLIC_CARO_GAME_API_URL`, `NEXT_PUBLIC_CARO_GAME_WS_URL` | REST / WebSocket của `plexo-caro-game-service` (gắn lúc build) |
| `NEXT_PUBLIC_ADMIN_API_URL` | Đăng xuất qua `plexo-admin-service` |
| `NEXT_PUBLIC_WALLET_API_URL` | Số dư trên header (`plexo-wallet-service`) |
| `NEXT_PUBLIC_PLEXO_UI_URL` | Trang đăng nhập / trang chủ Plexo |
| `CARO_GAME_API_INTERNAL_URL` | URL nội bộ cho Server Component trên server |
| `SESSION_COOKIE_NAME` | Tên cookie phiên của môi trường (đọc lúc chạy, trong `middleware.ts`) |
