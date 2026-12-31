# CP-04-2 — Nền kỹ thuật của giao diện Caro mới (Phaser, khung ngang, toàn màn hình, cổng vào game)

| | |
|---|---|
| **Mục tiêu** | Chốt các lựa chọn kỹ thuật SPEC-0012 / SPEC-0013 để ngỏ cho `implementer`: phiên bản Phaser, cách gắn Phaser vào React / Next, cách co giãn khung ngang, cỡ chữ logic, toàn màn hình / khóa hướng / nhận biết dạng ứng dụng, cách chạy cổng vào game và thời gian chờ, chiến lược dựng lại source, cấu trúc thư mục, bỏ `next-themes`, phông chữ |
| **Cho mốc** | PH-04/M5 (nền); dùng tiếp ở PH-04/M6, M7, M8 |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2027-01-01 · PH-04/M5 |
| **Duyệt** | 2027-01-01 · CP-04-2 — chủ dự án duyệt theo đề xuất 1a · 2a · 3a · 4a · 5a · 6a · 7a · 8a + 8a' · 9 · 10a · 11a |
| **Cập nhật** | 2027-01-01 · CP-04-2 — Đã duyệt 1a · 2a · 3a · 4a · 5a · 6a · 7a · 8a + 8a' · 9 · 10a · 11a |
| **Quyết định sinh ra** | D-068, D-069, D-070 |

<!-- Chỉ dùng để chọn phương án kỹ thuật cho một mốc khi nghiệp vụ không đổi [WF-11a].
     Trạng thái: Nháp → Chờ duyệt → Đã duyệt | Từ chối | Hoãn (kèm lý do) | Thay bởi CP-<…>.
     Sau duyệt không sửa thiết kế; điều chỉnh nhỏ ghi ở "Điều chỉnh sau duyệt" [DC-5a]. -->

## Bối cảnh

- [SPEC-0012](../../docs/specs/SPEC-0012-caro-game-ui.md#công-nghệ) (D-063) đã chốt công nghệ: giữ Next.js, bàn cờ Phaser 4, phần còn lại React DOM + Tailwind, một khung 16:9 chung cho canvas và DOM. Spec để `implementer` chốt ở checkpoint đầu: phiên bản Phaser, cách gắn vào React, chỗ đặt mã Phaser, cỡ chữ logic, chi tiết thêm vào Màn hình chính; [SPEC-0013](../../docs/specs/SPEC-0013-caro-game-entry.md#cổng-vào-game) để ngỏ thời gian chờ `session.ready`. Kế hoạch: [mốc M5](phase.md#mốc).
- Source hiện tại (`plexo-caro-game-ui`, nhánh `develop`, 4.276 dòng trong `features/`): layout `(game)/layout.tsx` gọi `GET /me` **phía server** (`getMe`), lỗi khác 401 rơi vào `app/error.tsx` (*Đã có lỗi xảy ra*, *Thử lại* chỉ dựng lại phía trình duyệt); `GameShell` là khung web (rail / top bar / tab bar); `next-themes` cho sáng / tối. Phần không phụ thuộc giao diện tách sạch: `lib/` (client API, `GameSocket` + `RealtimeProvider`, `server-clock`, i18n, URL Plexo), `hooks/` (`useCountdown`, `useServerNow`…), `features/*/api.ts`, `queries.ts`, `types.ts`, `schemas.ts`, hook nghiệp vụ (`RoomProvider` / `useRoom`, `useMatch`, `useReplay`, `useTickets`, `useSeasonBoundary`, các hook định dạng).
- Prototype ([`docs/prototypes/_shared/caro-stage.js`](../../docs/prototypes/_shared/caro-stage.js)) dựng khung logic 960 × 540, co giãn bằng `transform: scale(k)`, chữ nhỏ nhất 10–11 px logic.
- Khảo sát trong scratchpad (2027-01-01, không commit): `pnpm view phaser` — bản `latest` là **4.3.0** (phát hành 2026-12-10), trước đó 4.2.1 (2026-07-09), 4.0.0 (2026-04-10). Cài `phaser@4.3.0` vào bản sao repo, thêm một client component nạp Phaser bằng `import("phaser")` trong `useEffect`: `pnpm typecheck` và `pnpm build` đạt; Phaser thành chunk riêng 1,55 MB (≈ 400 KB gzip), trang không dùng bàn cờ không tải chunk này (First Load của trang thử 103 KB).

Nghiệp vụ, chữ, route, API / event không đổi; checkpoint chỉ chọn cách làm.

## Phương án

### 1. Phiên bản Phaser

| | a. `phaser@^4.3.0` (khóa 4.3.0 trong lockfile) | b. `phaser@^4.2.1` |
|---|---|---|
| Ưu | Bản mới nhất; 4.3 sửa đúng hai chỗ Caro cần: **tọa độ chuột / chạm đúng khi canvas hoặc phần tử cha có CSS `transform`** (khung ngang co giãn bằng `scale` — ý 3) và `lockOrientation` dùng Screen Orientation API | Đã phát hành lâu hơn |
| Nhược | Mới 3 tuần (đã qua `minimumReleaseAge` mặc định của pnpm) | Tọa độ con trỏ sai khi khung có `transform` → phải tự đổi tọa độ, trái D-058 (vá tạm) |

### 2. Cách gắn Phaser vào React / Next

- **a. Component bọc nạp Phaser trong `useEffect`** (`BoardCanvas`, client component): render một `div` giữ chỗ (SSR được), effect `import("phaser")` + module cảnh, tạo `new Phaser.Game({ parent: div, scene })`; unmount → `game.destroy(true)`; cờ `cancelled` để React Strict Mode (dev mount hai lần) không tạo hai game. **Mỗi lần màn có bàn cờ mở là một game**, đóng màn là hủy.
  - React → cảnh: component truyền **trạng thái bàn** (kích thước, quân, nước cuối, chuỗi thắng, quân của mình, có được đi không) qua một cầu nối có kiểu (`BoardBridge.setState`); cảnh chỉ vẽ lại theo trạng thái đó.
  - Cảnh → React: một callback `onCellSelect(x, y)`; cảnh không gửi message, không giữ luật chơi (đúng SPEC-0012 §*Phần vẽ bằng Phaser*).
- b. Như (a) nhưng nạp bằng `next/dynamic(() => import(...), { ssr: false })`: cùng kết quả; thêm một lớp component nạp động, không lợi gì hơn vì Phaser vốn đã chỉ chạm `window` trong effect.
- c. Một `Phaser.Game` sống suốt ứng dụng (đặt trong khung), đổi cảnh khi vào màn chơi / xem lại: không tạo lại WebGL context, nhưng canvas phải đi theo vị trí bàn cờ của từng màn, sảnh / bảng phủ vẫn giữ game chạy nền, vòng đời khó theo React.

Độ nét: Phaser 4 không còn tùy chọn `resolution`. Canvas đặt kích thước CSS bằng ô bàn cờ (đơn vị logic), kích thước game = ô đó × `k` × `devicePixelRatio` (giới hạn 3), cảnh vẽ theo tọa độ logic qua `camera.zoom`; đổi cỡ khung thì cập nhật lại. Chi tiết làm ở M6.

### 3. Co giãn khung ngang

Hệ tọa độ logic **960 × 540** như prototype (mọi class Tailwind của prototype dùng lại được); `k = min(rộng / 960, cao / 540)` tính trên vùng an toàn (`env(safe-area-inset-*)`), phần thừa là viền nền.

| | a. `transform: scale(k)` cho khung (như prototype) | b. CSS `zoom: k` | c. Đổi `font-size` gốc theo `k`, mọi kích thước viết bằng `rem` |
|---|---|---|---|
| Ưu | Giống prototype từng pixel; Phaser 4.3 xử lý đúng con trỏ; một chỗ tính `k` | Trình duyệt dàn chữ ở cỡ thật | Không có transform |
| Nhược | `getBoundingClientRect` trả số đã nhân `k` (chỗ nào tự tính vị trí phải chia `k`); tooltip / hộp thoại phải nằm trong khung (không portal ra `body`) | Hành vi `zoom` với tọa độ sự kiện mới thống nhất gần đây, Phaser chưa ghi hỗ trợ — rủi ro lệch con trỏ | Phải đổi mọi giá trị px của prototype sang `rem`; viền / bóng px không co theo; khó giữ khớp prototype |

### 4. Cỡ chữ logic

D8 đo ở khung 640 × 360 → `k = 0,667`. Chữ 11 px logic của prototype chỉ còn **7,3 px thật** (trượt D8); để ≥ 11 px thật, chữ nhỏ nhất phải **≥ 16,5 px logic**. Tỉ lệ này không phụ thuộc cỡ khung logic (chọn khung 640 × 360 thì toàn bộ bố cục phải thu nhỏ theo, chữ vẫn chiếm cùng tỉ lệ).

- **a. Thang chữ cố định, nhỏ nhất 17 px logic** (≈ 11,3 px thật ở cạnh ngắn 360, ≈ 12,3 px ở iPhone ngang cạnh 390): thay thang `fontSize` mặc định của Tailwind bằng thang của Caro (đề xuất: `xs` 17 — ghi chú, nhãn phụ · `sm` 18 · `base` 20 · `lg` 22 · `xl` 26 · `2xl` 30 · `3xl` 36 · `4xl` 44 · `5xl` 52), chữ 10–13 px của prototype → `xs`, 14–15 → `sm`, 17 → `lg`; không dùng `text-[<n>px]` nhỏ hơn 17. Vị trí, khối của prototype giữ nguyên; chỗ chữ dày (thanh vé, huy hiệu mùa, dòng lịch sử / xếp hạng) nới rộng / cao khối cho vừa. Một bố cục cho mọi thiết bị.
- b. Giữ cỡ chữ prototype (11 px logic): trượt D8 trên điện thoại — chỉ chọn được nếu sửa spec.
- c. Cỡ chữ có sàn theo `k`: `font-size: max(<cỡ prototype>, 11px / k)` — máy tính giữ đúng prototype, điện thoại chữ to dần tới 1,5 lần trong cùng khối. Bố cục mỗi cỡ màn hình khác nhau, dễ tràn chữ, phải kiểm nhiều cỡ.

### 5. Toàn màn hình, khóa hướng, nhận biết dạng ứng dụng / iPhone

Không dùng fullscreen của Phaser (chỉ đưa canvas lên toàn màn hình); dùng thẳng API trình duyệt trên **`document.documentElement`** để cả lớp DOM và canvas cùng toàn màn hình.

- **Đang toàn màn hình** = `document.fullscreenElement` (cả `webkitFullscreenElement` cho Safari iPad cũ), theo dõi `fullscreenchange`.
- **Dạng ứng dụng** (coi như toàn màn hình, không hiện màn chắn) = `matchMedia("(display-mode: standalone)")` hoặc `"(display-mode: fullscreen)"` hoặc `navigator.standalone === true` (iOS).
- **Không bật được toàn màn hình** (iPhone — mọi trình duyệt trên iPhone đều dùng WebKit, không có Fullscreen API cho phần tử) → màn chắn dạng hướng dẫn *Thêm Cờ Caro vào Màn hình chính*:
  - a. **Nhận biết theo khả năng**: `!document.fullscreenEnabled && !document.webkitFullscreenEnabled` (không đọc User-Agent). Gồm cả Chrome / Firefox trên iPhone (cũng thêm vào Màn hình chính được) — chữ của spec nhắc *Safari* nhưng các bước vẫn đúng.
  - b. Đọc User-Agent (`iPhone`): đúng chữ hơn cho Safari, nhưng dễ sai khi UA đổi và bỏ sót trình duyệt không có Fullscreen API khác.
- **Bấm *Bật toàn màn hình*** → `requestFullscreen({ navigationUI: "hide" })` ngay trong sự kiện bấm → xong thì `screen.orientation.lock("landscape")` nếu có. Khóa hướng bị từ chối (máy tính, iPad, Firefox Android) là kết quả có xử lý: không báo lỗi, thông báo xoay ngang lo phần cầm dọc. `requestFullscreen` bị từ chối → màn chắn vẫn hiện, bấm lại được.
- **Thiết bị cảm ứng** = `matchMedia("(pointer: coarse)")` — chọn dòng phụ *…khung ngang. Bấm nút bên dưới rồi cầm ngang điện thoại.* và điều kiện thông báo xoay (`(orientation: portrait)` + con trỏ thô, chỉ khi đã toàn màn hình / dạng ứng dụng; màn chắn ưu tiên hơn).
- Màn chắn, thông báo xoay đặt ở layout gốc của game, **ngoài** cổng vào game, nên phủ cả màn khởi động / màn lỗi và các bước tải vẫn chạy bên dưới; đang có trận (`useRoom`) thì thêm dòng *Bạn vừa thoát toàn màn hình…*.

### 6. Cổng vào game (SPEC-0013)

- **a. Cổng chạy phía trình duyệt**: `(game)/layout.tsx` không gọi `getMe` nữa mà dựng client component `GameEntry`:
  1. `useMe()` (react-query `["me"]`, `GET /me` qua `apiRequest` với cookie, có thời gian chờ ý 7) → đang chờ: màn khởi động *Đang vào game…*; 401 → `redirectToLogin` kèm `returnTo` là đường dẫn hiện tại; lỗi khác → màn *Không vào được game* (chữ theo `status === 0` / `NETWORK_ERROR` hay lỗi server), *Thử lại* = `refetch()` thật, nút vô hiệu và màn hiện *Đang vào game…* trong lúc chờ; không tự thử lại (`retry: false`).
  2. `GET /me` thành công mới dựng `SessionRealtimeProvider` + `RoomProvider` (mở WebSocket) → chờ `useRoom().ready` (*Đang kết nối…*); có `active_match_uuid` thì chờ tới khi đã ở `/play/<uuid>` mới bỏ màn khởi động (không chớp qua sảnh).
  3. Xong cả hai → dựng màn đích; sau đó mất kết nối / lỗi API khác không quay về màn khởi động.
  - Màn cần dữ liệu `/me` (thanh trên, sảnh, xếp hạng) đọc `useMe()` thay cho `getMe()` phía server; chỗ đang `router.refresh()` để đọc lại `/me` (`RoomProvider` sau trận, `useSeasonBoundary`) đổi thành `invalidateQueries(["me"])`. `features/session/server.ts` và biến `CARO_GAME_API_INTERNAL_URL` không còn dùng → bỏ. `middleware.ts` giữ (chưa có cookie → đăng nhập trước khi tải trang).
- b. Giữ `getMe` phía server, lỗi thì layout dựng màn *Không vào được game*, *Thử lại* = `router.refresh()`, màn khởi động là `loading.tsx`: ít đổi hơn nhưng lỗi mạng của trình duyệt và lỗi server ↔ caro trong Docker không phân biệt được (sai chữ SPEC-0013), không đặt được thời gian chờ phía người dùng, `loading.tsx` chỉ hiện khi Next stream được, bước (2) vẫn phải làm phía trình duyệt — cổng chia hai nơi.

### 7. Thời gian chờ

- **`session.ready`** — đếm từ lúc mở kết nối lần đầu (sau khi `GET /me` thành công), các lần tự kết nối lại 1 s, 2 s, 4 s… vẫn chạy:
  - a. **10 giây** (≈ 4 lần thử: 0, 1, 3, 7 s);
  - b. 5 giây (2–3 lần thử; mạng điện thoại chậm dễ báo lỗi oan);
  - c. 20 giây (người dùng chờ lâu trước khi thấy lý do).
  - *Thử lại* = kết nối lại ngay (thêm `GameSocket.reconnectNow()`: bỏ hẹn giờ, đặt lại bộ đếm lùi) và đếm lại từ đầu; kết nối được lúc nào thì vào màn đích lúc đó (kể cả khi đang hiện thông báo).
- **`GET /me`** (SPEC-0013 *quá thời gian chờ*): đề xuất **10 giây** (`AbortSignal.timeout`). Quá giờ dùng chữ *Không kết nối được tới máy chủ. Kiểm tra kết nối mạng và thử lại.* (thường do mạng yếu; server lỗi thật thì trả 5xx nhanh) — hoặc chữ lỗi server nếu chủ dự án muốn gộp quá giờ với 5xx như cách viết của D7.

### 8. Chiến lược dựng lại source

- **a. Dựng lại ngay trong repo, trên nhánh mốc**: giữ nguyên `lib/`, `hooks/`, `types/`, `messages/`, `middleware.ts`, phần dữ liệu / nghiệp vụ của từng feature (`api.ts`, `queries.ts`, `types.ts`, `schemas.ts`, hook nghiệp vụ, `RoomProvider`) — chỉ sửa chỗ nối với giao diện cũ (ý 6). **Xóa toàn bộ lớp giao diện cũ** (`components/**`, `GameShell`, `*View.tsx`, `SettingsDialog`, `TicketCard`, `SeasonCard`…), dựng lại theo prototype. Lịch sử git, CI, Dockerfile, cấu hình giữ nguyên.
- b. Tạo bộ khung Next mới (create-next-app) rồi chép dần phần dùng lại: không lợi gì so với (a), mất lịch sử, phải dựng lại cấu hình lint / CI / Docker.

Màn của M6 / M7 (`/room`, `/play/<uuid>`, `/history`, `/history/<uuid>`, `/ranking`) trong khoảng giữa M5 và lúc M6 / M7 merge (chỉ dev, chưa có người dùng — D-062):

- **a'. Màn tạm** trong khung (thanh trên vẫn có): một dòng chữ tạm (khóa i18n `common.screen_pending`, xóa khi màn thật xong) + nút *Về sảnh*; route và điều hướng tự động vẫn chạy đúng (có trận dở → `/play/<uuid>`, ghép được → `/room`), nên D7 / D12 phần nền kiểm được. Trong khoảng này không chơi được bằng giao diện trên dev.
- b'. Giữ tạm các màn cũ đặt trong khung mới: còn chơi được trên dev, nhưng phải giữ lại toàn bộ component cũ, màu theo biến sáng / tối và bố cục web trong khung 960 × 540 (hiển thị vỡ), rồi xóa ở M6 / M7 — công làm thêm để bỏ đi.

### 9. Cấu trúc thư mục (Atomic Design, mục 14)

```
src/
  app/(game)/layout.tsx          # FullscreenGate + RotateNotice + Stage + GameEntry; page.tsx mỏng
  components/
    atoms/                       # GameButton, IconButton, Chip, Avatar, Spinner, ProgressBar, Tooltip…
    molecules/                   # ScrollArea (ẩn thanh cuộn + mờ mép 28 px), Notice, SegmentedControl, Pagination…
    organisms/                   # Dialog / Overlay (bảng phủ), Modal giữa khung…
    templates/                   # StageTemplate (khung 960×540 + nền), ScreenTemplate (thanh trên + nội dung)
  features/
    stage/                       # (mới) useStageScale, useFullscreen, useDisplayMode, FullscreenGate, RotateNotice
    session/                     # GameEntry, BootScreen, EntryError, useMe, TopBar, đăng xuất, SessionRealtimeProvider
    board/                       # (M6) BoardCanvas.tsx (bọc Phaser), scene/BoardScene.ts, bridge.ts, types.ts
    lobby/ room/ match/ history/ ranking/ ticket/ wallet/ preferences/   # như hiện tại, component mới theo prototype
  lib/ hooks/ types/             # giữ
```

- **Mã Phaser chỉ nằm trong `features/board/`**; `match` và `history` dùng chung cảnh qua `BoardCanvas` (feature dùng feature như `ranking` / `ticket` hiện nay). ESLint thêm `no-restricted-imports` cấm import `phaser` ngoài `src/features/board/**`.
- Màn chắn / thông báo xoay / khung là feature `stage` (cần đọc trạng thái trình duyệt, `useRoom`); phần hiển thị thuần (`StageTemplate`, hộp màn chắn) vẫn là component chỉ nhận props.

### 10. `next-themes`

- **a. Bỏ hẳn**: gỡ dependency, `ThemeProvider`, `darkMode: "class"` và bộ biến màu sáng / tối; màu theo bản sắc game (nền xanh đậm, gỗ, X xanh / O đỏ) khai báo một lần trong `tailwind.config.ts` / `globals.css`; cookie chủ đề của `plexo-main-ui` bị bỏ qua (SPEC-0012 §*Cài đặt*). `docs/architecture.md` §14 ghi Caro là ngoại lệ không dùng `next-themes`.
- b. Giữ provider với `forcedTheme="dark"`: không có tác dụng gì ngoài giữ một dependency chết.

### 11. Phông chữ

Prototype dùng `ui-rounded, 'Nunito', 'Segoe UI', system-ui` — Nunito chỉ hiện khi máy đã cài, nên mỗi thiết bị một kiểu chữ.

- **a. `next/font/google` Nunito** (có sẵn trong Next, không thêm thư viện; tự lưu tệp phông trong bản build, không gọi Google lúc chạy; tập con `latin` + `vietnamese`, đậm 400–900): mọi thiết bị cùng một kiểu chữ tròn như prototype. Lúc build cần mạng để tải phông (CI / Docker build hiện đã có mạng).
- b. Giữ chồng phông hệ thống như prototype: không tải gì thêm, nhưng chữ khác nhau giữa Windows / Android / iOS và độ rộng chữ khác nhau (ảnh hưởng chỗ chữ dày ở ý 4).

## Đề xuất

**1a · 2a · 3a · 4a · 5a · 6a · 7a (`session.ready` 10 s; `GET /me` 10 s, quá giờ dùng chữ lỗi mạng) · 8a + 8a' · 9 như sơ đồ · 10a · 11a.**

Tóm tắt cho chủ dự án:

1. Dùng Phaser **4.3.0** — bản mới nhất, sửa đúng lỗi con trỏ lệch khi khung bị co giãn.
2. Bàn cờ là một component tự nạp Phaser khi màn chơi / xem lại mở, hủy khi đóng; React giữ trạng thái trận, Phaser chỉ vẽ và báo ô được bấm.
3. Khung logic 960 × 540, co giãn bằng `scale` như prototype.
4. Chữ nhỏ nhất **17 px logic** (≈ 11 px thật trên điện thoại ngang 360 px); chữ prototype nhỏ hơn được nâng lên, vị trí giữ nguyên.
5. Toàn màn hình cho cả trang; nhận biết iPhone / dạng ứng dụng theo khả năng của trình duyệt, không đọc tên máy.
6. Cổng vào game chạy ở trình duyệt để phân biệt đúng lỗi mạng / lỗi server và *Thử lại* gọi lại `/me` thật.
7. Chờ `session.ready` tối đa **10 giây**, `GET /me` tối đa **10 giây**.
8. Viết lại lớp giao diện ngay trong repo, giữ phần dữ liệu / realtime / i18n; các màn của M6 / M7 tạm hiện màn chờ trên dev.
9. Mã Phaser chỉ ở `features/board/`.
10. Bỏ `next-themes`.
11. Dùng phông Nunito qua `next/font`.

## Thiết kế chi tiết

Theo đề xuất; điều chỉnh theo kết quả duyệt.

- `package.json`: thêm `phaser@^4.3.0` (M6 — mốc đầu dùng tới; M5 chưa cần), bỏ `next-themes`. Không thêm thư viện khác.
- `GameSocket`: thêm `reconnectNow()`; giữ nguyên cơ chế tự kết nối lại và đo giờ server.
- `apiRequest`: lỗi quá giờ (`TimeoutError` của `AbortSignal.timeout`) → `ApiError` mã `NETWORK_ERROR` (status 0), như lỗi mạng; `AbortError` do hủy vẫn ném lại như cũ.
- Thang chữ, màu, bóng của bản sắc game khai báo trong `tailwind.config.ts`; class của prototype dùng lại, cỡ chữ đổi theo ý 4.
- `ScrollArea`: ẩn thanh cuộn (`scrollbar-width: none` + `::-webkit-scrollbar`), mờ mép bằng `mask-image` 28 px logic theo vị trí cuộn, như `caro-stage.js`.
- Quy ước ghi vào `docs/architecture.md` §14 (Caro: Phaser, khung ngang, thang chữ, không `next-themes`) và `docs/repositories/plexo-caro-game-ui.md` (cấu trúc mới, cổng vào game, bỏ `CARO_GAME_API_INTERNAL_URL`) trong M5; phần bàn cờ ghi ở M6, manifest ở M8.

## Ảnh hưởng

- **Repo:** `plexo-caro-game-ui` (dựng lại lớp giao diện; M5 → M8). Không đổi API / event, không đổi service khác.
- **Repo `plexo`:** `docs/architecture.md` §14, `docs/repositories/plexo-caro-game-ui.md`; bỏ dòng `CARO_GAME_API_INTERNAL_URL` của `plexo-caro-game-ui` trong `ui/docker-compose.yaml` (ý 6a). Repo code: bỏ biến khỏi `.env.example`, `src/lib/env.ts`.
- **Server:** không bắt buộc thao tác trước merge: biến thừa trong container không gây lỗi (ứng dụng không đọc nữa). Dòng bỏ khỏi `ui/docker-compose.yaml` có hiệu lực ở lần `git pull` + `docker compose up -d` tầng `ui` kế tiếp trên dev (D-059 ghi ở PR của M5).
- **Kiểm thử:** D8 đo cỡ chữ thật = cỡ logic × `k` (DevTools hiện cỡ logic; đo bằng chiều cao hộp chữ hoặc `getBoundingClientRect`).

## Kết quả duyệt

2027-01-01, chủ dự án duyệt trong chat ("CP-04-2 tôi duyệt") khi được hỏi duyệt theo đề xuất hay đổi ở cỡ chữ (4), màn tạm trên dev (8a') hoặc thời gian chờ (7) → chốt đúng đề xuất **1a · 2a · 3a · 4a · 5a · 6a · 7a · 8a + 8a' · 9 · 10a · 11a**: Phaser `^4.3.0`, chữ nhỏ nhất 17 px logic, màn tạm cho `/room`, `/play/<uuid>`, `/history`, `/history/<uuid>`, `/ranking` tới khi M6 / M7 xong, `session.ready` và `GET /me` chờ tối đa 10 giây, quá giờ hiện chữ lỗi mạng (D-068, D-069, D-070).

## Điều chỉnh sau duyệt

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | CP-04-2 | Bản đầu | |
| 2027-01-01 | CP-04-2 | Đã duyệt 1a · 2a · 3a · 4a · 5a · 6a · 7a · 8a + 8a' · 9 · 10a · 11a | 2027-01-01 |
