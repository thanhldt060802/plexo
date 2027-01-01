# PH-04/M5 — `plexo-caro-game-ui` nền mới: khung ngang, toàn màn hình, cổng vào game, thanh trên, sảnh, Cài đặt

| | |
|---|---|
| **Trạng thái** | Chờ PR |
| **Spec / DoD** | [Mốc M5](phase.md#mốc) — SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc, §Thanh trên, §Sảnh, §Cài đặt, §Hiệu ứng · SPEC-0013 §Cổng vào game · D7, D8, D10 (phần M5), D12 (phần M5), D13 (phần nền) |
| **Nhánh** | `phase-04/m5-caro-ui-shell-and-entry` (repo `plexo`, `plexo-caro-game-ui`) |
| **PR** | [plexo-caro-game-ui#2](https://github.com/thanhldt-plexo/plexo-caro-game-ui/pull/2) (→ `develop`) · [plexo#8](https://github.com/thanhldt060802/plexo/pull/8) (tài liệu, merge sau) |
| **Checkpoint** | [CP-04-2](cp-04-2-caro-ui-foundation.md) — Đã duyệt 2027-01-01 (D-068, D-069, D-070) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M5 — Review sạch, đã mở PR; mốc → Chờ PR |

<!-- File mốc là nhật ký: không chép kế hoạch, link về mốc trong phase.md. Mỗi vai trò chỉ ghi thêm vào mục của mình [WF-10a], [DC-5a].
     Trạng thái [WF-2f]: Chưa làm → Đang làm ⇄ Chờ làm rõ → Chờ PR → Đã merge → Đã kiểm trên dev | Hoãn.
     Bảng đầu do implementer cập nhật, trừ Đã kiểm trên dev do tester đặt [WF-10b]. Mục không phát sinh thì không ghi [DC-10b]. -->

## Triển khai

- 2027-01-01: tạo nhánh mốc ở repo `plexo` (từ `main`) và `plexo-caro-game-ui` (từ `develop`). Mở [CP-04-2](cp-04-2-caro-ui-foundation.md) cho các lựa chọn kỹ thuật SPEC-0012 / SPEC-0013 để ngỏ [WF-11a], [AR-2a]; **chưa code** — chờ duyệt.
- Khảo sát (scratchpad, không commit): `pnpm view phaser versions` — `latest` 4.3.0; bản sao repo cài `phaser@4.3.0` + client component nạp `import("phaser")` trong `useEffect`: `pnpm typecheck`, `pnpm build` đạt, Phaser tách chunk riêng (1,55 MB, ≈ 400 KB gzip) chỉ tải ở trang có bàn cờ. Tính cỡ chữ: khung 960 × 540 ở 640 × 360 có `k = 0,667` → chữ 11 px logic của prototype còn 7,3 px thật (chi tiết ý 4 của CP-04-2).
- 2027-01-01: CP-04-2 đã duyệt theo đề xuất (D-068, D-069, D-070). Code `plexo-caro-game-ui` `a5070f8`:
  - **Dựng lại tại chỗ** (D-068): xóa `src/components/**` cũ và component giao diện cũ của các feature; giữ api / queries / hooks / realtime / `RoomProvider`. Atomic Design mới: atoms `GameButton`, `IconButton`, `Avatar`, `ProgressBar`, `Tooltip`; molecules `ScrollArea`, `FloatingNotice`, `SegmentedControl`, `ProfileChip`, `WalletChip`, `RoomChip`, `GameTitle`; organisms `Modal`, `TopBarLayout`, `FullscreenGatePanel`, `RotateNoticePanel`; template `StageTemplate`.
  - **Khung / chữ** (D-069): khung 960 × 540, `transform: scale(k)` trong vùng an toàn; thang `fontSize` thay hẳn (nhỏ nhất 17 px logic); Nunito (`next/font`); bỏ `next-themes`; ẩn thanh cuộn, `ScrollArea` mờ mép 28 px.
  - **Toàn màn hình** (`features/stage`): Fullscreen API trên cả trang + `screen.orientation.lock("landscape")`; dạng ứng dụng (`display-mode`, `navigator.standalone`) không chắn; không có Fullscreen API → màn hướng dẫn thêm vào Màn hình chính; cảm ứng + cầm dọc → thông báo xoay ngang; có trận dở → dòng nhắc trong màn chắn.
  - **Cổng vào game** (D-070): `GameEntry` — `GET /me` qua react-query (`timeoutMs` 10 s trong `apiRequest`, quá giờ = `NETWORK_ERROR`, không tự thử lại), WebSocket chỉ mở sau khi có `/me`, chờ `session.ready` (và `/play/<uuid>` khi có trận dở) 10 s, *Thử lại* = `GameSocket.reconnectNow()` (mới). Bỏ `getMe` phía server (`session/server.ts`) và `serverEnv` / `CARO_GAME_API_INTERNAL_URL`; `router.refresh()` để đọc lại `/me` đổi thành `invalidateQueries(meKeys.me)`.
  - **Màn**: thanh trên (chip phòng chờ, khóa icon trong trận, thanh gọn ở màn chơi), thanh vé, sảnh (thẻ phòng chờ, hộp *Chơi với bạn bè*, thông báo phòng đóng, huy hiệu mùa), Cài đặt; `/room`, `/play/[uuid]`, `/history*`, `/ranking` là màn tạm (`ScreenPending`, ý 8a'; có *Rời phòng* để không kẹt phòng chờ trước M6). ESLint chặn import `phaser` ngoài `src/features/board/`. Phaser chưa cài (M6).
  - Quyết định nhỏ: thêm khóa i18n `entry.*`, `fullscreen.*`, `common.screen_pending`, `nav.plexo_home`, `ranking.badge_*_hint`; bỏ `theme`, `session.menu`, `nav.main/play/plexo_games`. Hộp thoại / tooltip nằm trong khung (không portal). Cỡ một số thẻ sảnh chỉnh so với prototype để huy hiệu mùa không đè thẻ *Đấu* ở chữ 17 px.
- Tài liệu cập nhật: [`architecture.md` §14](../../docs/architecture.md#14-frontend-nextjs) (ngoại lệ `next-themes`, phần *Caro: giao diện kiểu game*), [`repositories/plexo-caro-game-ui.md`](../../docs/repositories/plexo-caro-game-ui.md) (cấu trúc, route, cổng vào game, bỏ `CARO_GAME_API_INTERNAL_URL`), `ui/docker-compose.yaml` (bỏ dòng `CARO_GAME_API_INTERNAL_URL`). `development.md` / `deployment.md` không nhắc biến này — không đổi.
- **Ảnh hưởng server** (D-059): không bắt buộc thao tác trước merge — image mới không đọc `CARO_GAME_API_INTERNAL_URL`, compose cũ còn dòng này cũng vô hại. Sau merge: CI build / deploy image như thường; dòng compose được gỡ ở lần `git pull` trong thư mục stack dev + `docker compose up -d` của tầng `ui` tiếp theo. Không đổi biến GitHub, không đổi `.env` server.
- 2027-01-01, sửa theo review lần 1 (`plexo-caro-game-ui` `37c55d5`):
  - (1) Huy hiệu mùa: mỗi dòng nằm trên một hàng (`truncate`); rộng theo nội dung, tối đa 600 px logic. Huy hiệu cao cố định ≈ 86 px, đỉnh ở y = 442, nên luôn nằm dưới thẻ chế độ (đáy y = 420) ở mọi trạng thái mùa, cả `vi` và `en`.
  - (2) Thẻ *Chơi với máy* / *Chơi với bạn bè* rộng 360 px (cụm thẻ x 130 – 830), tiêu đề `text-lg` một dòng, mô tả tối đa 2 dòng. Thẻ *Đấu*: icon 64 px, mô tả tối đa 3 dòng.
  - (3) `GameSocket.reconnectNow(force)`; cổng vào game gọi `reconnectNow(true)`, nên đóng và mở kết nối mới cả khi socket `OPEN` mà chưa có `session.ready`.
  - (4) `FullscreenGate`: trước khi mount, phủ một lớp nền trơn (cùng màu nền màn chắn) thay vì không hiện gì. Với code cũ, không tái hiện được khung hình lộ màn khởi động: đã đo từng khung hình, cả `pnpm dev` lẫn bản build. Vẫn giữ lớp phủ để không phụ thuộc vào thứ tự chạy effect của React.
  - (5) Sửa chú thích `middleware.ts`; bỏ tùy chọn `token` không dùng của `apiRequest`.

## Kiểm thử local

Tầng 1, stack local (infra `scripts/start-stack.sh local`; admin / wallet / caro service `go run`; `plexo-caro-game-ui` `pnpm dev` :3001, mở thẳng :3001 vì :3000 bận việc khác); trình duyệt Chrome headless qua Playwright, người chơi dev `player1` / `player2`.

| Ca | Kết quả |
|---|---|
| `pnpm format:check`, `pnpm typecheck`, `pnpm lint`, `pnpm build` | Đạt (repo không có unit test) |
| Desktop: màn chắn → *Bật toàn màn hình* → `document.fullscreenElement` có, vào sảnh | Đạt |
| Sảnh: bố cục, thanh vé, huy hiệu mùa (*Chưa xếp hạng · còn N ngày*) | Đạt |
| *Chơi với bạn bè*: `k7q` → lỗi định dạng; `ZZZZ99` → *Không tìm thấy phòng…* trong hộp | Đạt |
| *Đấu* → `/room` (màn tạm); mở Lịch sử → chip *Phòng chờ · chưa tìm* + *Về phòng chờ* → về `/room` | Đạt |
| Sảnh khi ở phòng chờ: thẻ phòng chờ thay *Đấu* (chưa tìm / chờ đối thủ + mã), hai chế độ khác vô hiệu + tooltip; Cài đặt mở từ sảnh có chip, bấm chip đóng Cài đặt và về `/room` | Đạt |
| Đổi ngôn ngữ Tiếng Việt ⇄ English trong Cài đặt, vẫn toàn màn hình | Đạt |
| *Chơi với máy* → `/play/<uuid>`: thanh gọn, Lịch sử / Xếp hạng khóa + tooltip *Đang trong trận…*; Cài đặt: *Về trang chủ Plexo* khóa | Đạt |
| Có trận dở, mở `/games/caro` → vào thẳng `/play/<uuid>`, không chớp qua sảnh (MutationObserver từ lúc tải trang) | Đạt |
| Có trận dở, chưa toàn màn hình → màn chắn kèm dòng nhắc trận | Đạt |
| `/me` 500 → *Không vào được game* + chữ lỗi máy chủ, đúng 2 nút, không tự gọi lại, không mở WebSocket; *Thử lại* → vào đúng `/history/<uuid>` ban đầu | Đạt |
| `/me` lỗi mạng → chữ lỗi mạng; `/me` treo → chữ lỗi mạng sau ≈ 10–11 s; đang thử lại → *Đang vào game…*, *Thử lại* vô hiệu | Đạt |
| `/me` 401 → `localhost:3000/login?returnTo=/games/caro/history/<uuid>`; không cookie → middleware chuyển đăng nhập kèm `returnTo` | Đạt |
| WebSocket bị chặn → *Đang kết nối…* rồi chữ lỗi mạng sau ≈ 11 s; mở chặn + *Thử lại* → kết nối ngay, vào sảnh; có trận dở → vào thẳng màn chơi | Đạt |
| 640 × 360 cảm ứng: màn chắn mô tả cho điện thoại; chữ nhỏ nhất ở sảnh / Cài đặt / *Chơi với bạn bè* = 17 px logic → 11,33 px thật (`k` 0,667) | Đạt |
| Cầm dọc sau khi bật toàn màn hình → thông báo xoay ngang; xoay lại → màn cũ giữ nguyên | Đạt |
| Giả lập iPhone (không có Fullscreen API) → màn hướng dẫn thêm vào Màn hình chính, không có nút bật; dạng ứng dụng (`display-mode: standalone` / `navigator.standalone`) → không chắn, cầm dọc vẫn có thông báo xoay ngang | Đạt (giả lập bằng init script — Chrome headless không giả lập được `display-mode`) |
| Phòng đóng: `player2` tạo phòng, `player1` vào bằng mã (chữ thường) → chủ phòng tự về `/room`; chủ phòng *Rời phòng* → `player1` về sảnh + thông báo *Chủ phòng đã rời…*, đóng được | Đạt |
| *Đăng xuất* → `localhost:3000/login?returnTo=/games/caro` | Đạt |
| Review lần 1: sảnh 1280 × 720, `vi` và `en` × 6 trạng thái huy hiệu mùa. Đang diễn ra: chưa xếp hạng; hạng #1.234, 12.345 điểm, chuỗi 12. Chưa có lịch. Sắp bắt đầu. Nghỉ giữa mùa: chưa có lịch / có mùa sắp tới. Giả lập `/me`, `/ranking/seasons`, tên mùa dài. Đo hộp trong khung: huy hiệu không giao thẻ nào, không chữ nào ra ngoài thẻ / huy hiệu | Đạt 12/12 (huy hiệu y 442 – 528, rộng 339 – 574; đáy thẻ y 420) |
| Review lần 1: thẻ phòng chờ ở sảnh `en` | Đạt |
| Review lần 1: WebSocket mở nhưng không gửi `session.ready` → lỗi mạng sau ≈ 11 s; *Thử lại* → mở kết nối mới ngay, vào sảnh | Đạt |
| Review lần 1: đo từng khung hình lúc tải trang (3 lần mỗi bản `pnpm dev` và `next start`), đếm khung có khung game hiện mà không có lớp phủ màn chắn | 0 khung |
| Review lần 1, chạy lại: format / typecheck / lint / build. E2E: sảnh / Cài đặt / *Chơi với bạn bè* / phòng chờ / đổi ngôn ngữ; cổng vào game (`/me` 500 / lỗi mạng / quá giờ / 401 / không cookie; `session.ready` quá giờ; có trận dở + Thử lại → màn chơi); 640 × 360 / xoay / iPhone / dạng ứng dụng; phòng đóng; đăng xuất | Đạt |

Chưa kiểm ở tầng 1: thiết bị thật (Android Chrome, iPhone Safari / Màn hình chính, khóa hướng ngang thật) — để tầng 2 trên dev; `ScrollArea` mờ mép chưa có màn M5 nào dùng (danh sách ở M7).

## Kết quả review

**Lần 1 — 2027-01-01** · `plexo-caro-game-ui` `develop..phase-04/m5-caro-ui-shell-and-entry` (`a5070f8`, 116 file) · repo `plexo` `6ad180f`, `4eb056d`, `42e0a62`.

Đối chiếu:

- **Cổng vào game** (SPEC-0013 §Cổng vào game, D7, CP-04-2 ý 6a / 7a, D-070): `GameEntry` chỉ dựng `SessionRealtimeProvider` (mở WebSocket) khi `useMeQuery().data` đã có; `retry: false`, không gọi lại khi quay lại tab / có mạng lại; 401 → `QueryCache.onError` → `redirectToLogin` (`pathname + search`, gồm `basePath`); `apiRequest` `timeoutMs` 10 s, `TimeoutError` → `NETWORK_ERROR`, `AbortError` của bên gọi ném lại; màn lỗi đúng chữ hai loại, đúng hai nút; *Thử lại* = `refetch()` thật, lúc chờ hiện *Đang vào game…* + nút vô hiệu. Bước (2): đếm 10 s từ lúc `RealtimeGate` mount (sau `/me`), có trận dở chờ tới `/play/<uuid>`, kết nối được lúc nào vào lúc đó; thanh trên nằm trong cổng nên không hiện trước khi xong. Bỏ `session/server.ts`, `serverEnv`, `CARO_GAME_API_INTERNAL_URL` sạch (code, `.env.example`, `ui/docker-compose.yaml`; không còn ở `scripts/`, `infrastructure/`, `deployment.md`). `router.refresh()` đọc lại `/me` → `invalidateQueries(meKeys.me)` ở `RoomProvider`, `useSeasonBoundary`.
- **Khung / toàn màn hình** (SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc, D8, D-069): `StageTemplate` 960 × 540 `scale(k)` trong `env(safe-area-inset-*)`; `FullscreenGate` đặt ngoài cổng nên phủ cả màn khởi động / lỗi; Fullscreen API trên `documentElement` + `orientation.lock("landscape")` (bị từ chối thì bỏ qua); dạng ứng dụng (`display-mode` standalone / fullscreen, `navigator.standalone`) không chắn; không có Fullscreen API → màn hướng dẫn, không đọc UA (5a); thông báo xoay chỉ khi đã toàn màn hình + con trỏ thô + dọc; dòng nhắc trận qua `InMatchProvider`. Chữ khớp spec (vi / en).
- **Chữ ≥ 17 px logic:** `tailwind.config.ts` thay hẳn thang `fontSize` (nhỏ nhất `xs` 17); không còn `text-[<n>px]` / `fontSize` tự đặt trong `src/`. Đo lại ở 640 × 360: chữ nhỏ nhất 17 px logic = 11,33 px thật ở màn chắn, sảnh, hộp *Chơi với bạn bè*.
- **`next-themes`:** không còn trong `package.json`, `pnpm-lock.yaml`, `src/` (`ThemeProvider`, `darkMode`, `dark:` đều không còn). `architecture.md` §14 ghi ngoại lệ.
- **i18n:** `vi.json` / `en.json` cùng tập khóa (không thiếu / thừa giữa hai bên); mọi khóa tĩnh dùng trong code đều có; khóa đã bỏ (`theme.*`, `session.menu`, `nav.main/play/plexo_games`) không còn ai dùng. Khóa mới lấy đúng chữ spec / prototype (`entry.*`, `fullscreen.*`, `lobby.or_enter_code`, `wallet.unit`, `ranking.badge_*_hint`); `common.screen_pending` theo 8a'. Khóa chưa dùng còn lại là của màn M6 / M7 — đúng 8a.
- **Xóa code cũ:** `typecheck` / `lint` / `build` đạt nên không còn import chết; file không ai import chỉ còn hook nghiệp vụ giữ cho M6 / M7 (`useMatch`, `useReplay`, `useMatchLabels`, `useCountdown`) và file cấu hình next-intl — đúng D-068.
- **ESLint chặn `phaser`:** `PHASER_PATTERN` có trong luật Atomic Design của `components/**` và khối riêng cho `src/**` trừ `components/**`, `features/board/**`; Phaser chưa cài (M6) — đúng.
- **Quyền:** mỗi commit chỉ đổi file của `implementer` [WF-10a], [GP-4b]: code `src/`, checkpoint, `doc:architecture`, `doc:repositories`, `ui/` (`[owners]`), mục của implementer trong file mốc, dòng D-068 – D-070 (nguồn CP-04-2) trong `doc:decisions`; `task-phases/README.md` do `charter index` sinh. Không chạm `.charter/` [AS-5a].
- **Tài liệu** [DC-1a]: `architecture.md` §14 (*Caro: giao diện kiểu game*), `repositories/plexo-caro-game-ui.md` (cấu trúc, route, cổng vào game, biến môi trường) khớp code. *Cập nhật* khớp dòng cuối *Lịch sử* ở file mốc và CP-04-2 [DC-4b]. Không có secret [AS-2a] (`.env` local bị `.gitignore`).
- ***Ảnh hưởng server*** (D-059): đúng — image mới không đọc biến, compose cũ còn dòng vẫn vô hại, không có bước bắt buộc trước merge; dòng compose gỡ ở lần `git pull` + `docker compose up -d` tầng `ui` kế tiếp.
- **Kiểm thử local** [WF-3b]: đủ ca D7, D8 (trừ thiết bị thật — để tầng 2), D12 phần M5. Thiếu ca D10 cho sảnh ở tiếng Anh và các trạng thái huy hiệu mùa ngoài *mùa đang diễn ra* — chính là chỗ lỗi 1, 2 dưới đây.

Kiểm lại (máy local, 2027-01-01):

| Lệnh / ca | Kết quả |
|---|---|
| `pnpm install --frozen-lockfile && pnpm format:check && pnpm typecheck && pnpm lint && pnpm build` trong `src/plexo-caro-game-ui` | ✅ |
| `pnpm dev` + Playwright, giả lập API / WebSocket: `/me` 500 → màn lỗi, 1 lần gọi `/me`, 0 WebSocket sau 3,5 s; đúng 2 nút; bật toàn màn hình → *Thử lại* → `/me` gọi lần 2, mở WebSocket, vào đúng `/history/abc` | ✅ |
| `/me` 401 → `localhost:3000/login?returnTo=%2Fgames%2Fcaro%2Fhistory%2Fabc%3Fx%3D1` | ✅ |
| `/me` treo → chữ lỗi mạng sau 12,5 s tính từ lúc mở trang (gồm thời gian tải trang `pnpm dev`), 0 WebSocket | ✅ |
| WebSocket đóng ngay → *Đang kết nối…* rồi lỗi sau ≈ 10,9 s, không có thanh trên; *Thử lại* → mở kết nối mới, vào sảnh sau ≈ 120 ms | ✅ |
| Sảnh 1280 × 720, `vi` / `en` × huy hiệu mùa (đang diễn ra / mùa sắp bắt đầu / chưa có lịch) | ❌ lỗi 1, 2 |
| `charter index`, `charter check` | ✅ sạch |

Phải sửa:

1. **Trung bình** — `src/features/ranking/components/SeasonBadge.tsx:80` đè thẻ *Đấu* (`src/features/lobby/components/LobbyView.tsx:107`, `:117`): huy hiệu `absolute bottom-3`, cao theo nội dung; thẻ *Đấu* chiếm y 188 – 420 (logic), x 155 – 475. Ở trạng thái **không có mùa đang diễn ra** (*Chưa có thông tin mùa giải mới*, *Mùa … bắt đầu sau N ngày*, nghỉ giữa mùa) dòng chính xuống 2 dòng và dòng phụ 2 dòng → đỉnh huy hiệu ở y ≈ 392 (`vi`), 371 (`en`) — đè 28 – 49 px lên phần dưới thẻ *Đấu*, che chữ mô tả *… chỉ tính cược (chưa có mùa giải đang diễn ra)* và một phần vùng bấm. Lệch SPEC-0012 §Sảnh (*huy hiệu mùa — nhỏ, ở góc dưới trái*) và prototype `home.html` (trạng thái `break` / chưa có lịch), D10. Chỉ trạng thái *mùa đang diễn ra* (ảnh `10-lobby.png` của implementer) là không đè. Đề xuất: giới hạn chiều cao huy hiệu (dòng chính `truncate` / `line-clamp-1`, dòng phụ `line-clamp-1` hoặc rộng hơn), hoặc nâng / thu thẻ chế độ, và kiểm cả ba trạng thái ở hai ngôn ngữ.
2. **Trung bình** — `src/features/lobby/components/LobbyView.tsx:42-43` (`sideCard` `h-[110px]` cố định) với `en`: *Play vs computer* / *Play with friends* xuống 2 dòng + mô tả 3 dòng → chữ tràn ra ngoài thẻ (dòng *first.*, *code.* nằm dưới mép thẻ, tiêu đề sát / vượt mép trên). Lệch D10 (mọi màn khớp spec, đổi ngôn ngữ trong Cài đặt là tính năng M5). Đề xuất: thu cỡ / độ dài chữ trong khuôn (ví dụ tiêu đề `text-lg` khi dài, `line-clamp`), hoặc nới rộng thẻ bên phải; kiểm ở cả `vi` và `en`.

Nhận xét không chặn:

3. **Thấp** — `src/lib/realtime/socket.ts:63`: `reconnectNow()` không làm gì khi socket đang `OPEN`. Trường hợp kết nối đã mở nhưng chưa nhận `session.ready` (thử bằng WebSocket giả không gửi gì), *Thử lại* chỉ đếm lại 10 s, không kết nối lại — khác câu *Thử lại (kết nối lại ngay)* của SPEC-0013. Bình thường server gửi `session.ready` ngay khi mở nên hiếm gặp. Đề xuất: khi gọi từ cổng vào game thì đóng và mở lại cả khi đang `OPEN` (ví dụ tham số `force`).
4. **Thấp** — `src/features/stage/components/FullscreenGate.tsx:24` ẩn màn chắn tới khi `useMounted` (effect) chạy, còn `StageTemplate` hiện ngay sau layout effect đo `k` → có thể lộ màn khởi động một khung hình trước khi màn chắn phủ. Đề xuất: dùng `useSyncExternalStore` (như `useFullscreen`) thay `useMounted`, hoặc ẩn khung tới khi biết trạng thái toàn màn hình.
5. **Thấp** — chú thích / mã thừa sau khi bỏ `getMe` phía server: `src/middleware.ts:7` còn ghi "*(game)/layout.tsx kiểm tra (gọi /me)*" (nay là `GameEntry` phía trình duyệt); `src/lib/api-client.ts:24-25` tùy chọn `token` ("*dùng khi gọi từ server*") không còn ai dùng. Sửa cùng lần sửa 1, 2.

**Kết luận: chưa sạch** — sửa 1, 2 (và nên sửa 3 – 5 cùng lúc), bổ sung vào *Kiểm thử local* ca sảnh ở `en` và đủ trạng thái huy hiệu mùa, rồi review lại.

**Lần 2 — 2027-01-01** · chỉ phần sửa theo lần 1: `plexo-caro-game-ui` `37c55d5` (7 file), repo `plexo` `a20021e` (file mốc).

- **(1) Huy hiệu mùa** (`SeasonBadge.tsx:80`, `:101-102`): mỗi dòng `truncate`, `max-w-[600px]` → huy hiệu cao cố định, đỉnh y = 442 > đáy thẻ chế độ (420) ở mọi trạng thái. Đo lại 6 trạng thái × `vi` / `en` (đang diễn ra có hạng / chưa xếp hạng; nghỉ giữa mùa có / không có mùa sắp tới; mùa đầu sắp bắt đầu; chưa có lịch — mock `/ranking/seasons` đúng dạng `{items}`): không giao thẻ nào, **không dòng nào bị cắt** (rộng nhất 574 px logic, `en` *From …, Duel games add or remove ranking points.*). Đủ nội dung SPEC-0012 §Sảnh / SPEC-0010 (tên mùa, điểm, hạng, chuỗi, còn bao lâu; nghỉ giữa mùa / chưa có mùa). Chỉ khi tên mùa dài bất thường (thử 40 ký tự) dòng chính mới bị cắt đuôi (*… starts in 2 …*); ngày bắt đầu vẫn còn ở dòng phụ, bấm mở *Xếp hạng* xem đủ; prototype `home.html` cũng `truncate` tiêu đề — chấp nhận được.
- **(2) Thẻ chế độ** (`LobbyView.tsx:42-43`, `:114-193`): thẻ phụ 360 px, tiêu đề một dòng `text-lg`, mô tả `line-clamp-2`; *Đấu* `line-clamp-3`. Ở `vi` / `en` tiêu đề và mô tả đều nằm gọn trong thẻ, không dòng nào bị cắt (đo hộp chữ; ảnh `en` *Play vs computer* / *Play with friends* vừa 1 dòng, mô tả 2 dòng). Cụm thẻ x 130 – 830 vẫn cân giữa khung như prototype.
- **(3) `reconnectNow(force)`** (`socket.ts:63`, `GameEntry.tsx:96`): WebSocket giả mở nhưng im → lỗi sau ≈ 10 s → *Thử lại* mở kết nối mới (2 → 3) và vào sảnh. Các chỗ khác không truyền `force` nên hành vi cũ giữ nguyên.
- **(4) `FullscreenGate.tsx:25-26`:** trước mount phủ nền trơn `z-[9100]` cùng màu màn chắn, `aria-hidden`; sau mount thay bằng màn chắn / không gì — đúng.
- **(5) Bỏ `token` / `Authorization: Bearer` trong `apiRequest`:** không có lời gọi nào truyền `token` (mọi `apiRequest` ở `ticket`, `session`, `history`, `ranking`, `wallet` chỉ truyền `method` / `timeoutMs`); `send` luôn `credentials: "include"` → cookie phiên đi kèm như trước. Không còn Server Component / server action nào gọi API (`preferences/api.ts` chỉ ghi cookie ngôn ngữ) — khớp `architecture.md` §14 *Không có Server Component gọi API*. Chú thích `middleware.ts:7` đúng hành vi mới.
- **Quyền / tài liệu:** `37c55d5` chỉ `src/`; `a20021e` chỉ bảng đầu, *Triển khai*, *Kiểm thử local*, *Lịch sử* — mục của `implementer` [WF-10a], [GP-4b]. *Cập nhật* khớp dòng cuối *Lịch sử* [DC-4b]. Thay đổi không ảnh hưởng `architecture.md` / repo doc. *Kiểm thử local* đã bổ sung ca sảnh `en` và đủ trạng thái huy hiệu mùa [WF-3b].

Kiểm lại (máy local, 2027-01-01):

| Lệnh / ca | Kết quả |
|---|---|
| `pnpm install --frozen-lockfile && pnpm format:check && pnpm typecheck && pnpm lint && pnpm build` | ✅ |
| `pnpm dev` + Playwright: sảnh 1280 × 720, 6 trạng thái huy hiệu × `vi` / `en` — giao nhau, chữ tràn / cắt | ✅ 12/12 không giao, không tràn, không cắt |
| Tên mùa 40 ký tự (`en` sắp bắt đầu, `vi` đang diễn ra hạng #1.234) | ✅ không đè; `en` dòng chính cắt đuôi, dòng phụ đủ ngày |
| WebSocket mở nhưng không gửi `session.ready` → *Thử lại* | ✅ kết nối mới, vào sảnh |
| `charter index`, `charter check` | ✅ sạch |

**Kết luận: sạch** — 5 ý của lần 1 đã xử lý; có thể mở PR (`plexo-caro-game-ui` vào `develop`, repo `plexo` vào `main`). PR ghi *Ảnh hưởng server* như mục *Triển khai* (D-059); kiểm thiết bị thật ở tầng 2.

## Lịch sử

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M5 | Bắt đầu mốc; CP-04-2 chờ duyệt |
| 2027-01-01 | PH-04/M5 | CP-04-2 đã duyệt, bắt đầu code |
| 2027-01-01 | PH-04/M5 | Code xong, tầng 1 đạt, chờ review |
| 2027-01-01 | PH-04/M5 | Sửa theo review lần 1, tầng 1 đạt |
| 2027-01-01 | PH-04/M5 | Review sạch, đã mở PR; mốc → Chờ PR |
