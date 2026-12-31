# PH-04/M5 — `plexo-caro-game-ui` nền mới: khung ngang, toàn màn hình, cổng vào game, thanh trên, sảnh, Cài đặt

| | |
|---|---|
| **Trạng thái** | Đang làm |
| **Spec / DoD** | [Mốc M5](phase.md#mốc) — SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc, §Thanh trên, §Sảnh, §Cài đặt, §Hiệu ứng · SPEC-0013 §Cổng vào game · D7, D8, D10 (phần M5), D12 (phần M5), D13 (phần nền) |
| **Nhánh** | `phase-04/m5-caro-ui-shell-and-entry` (repo `plexo`, `plexo-caro-game-ui`) |
| **PR** | — |
| **Checkpoint** | [CP-04-2](cp-04-2-caro-ui-foundation.md) — Đã duyệt 2027-01-01 (D-068, D-069, D-070) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M5 — Code xong, tầng 1 đạt, chờ review |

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

Chưa kiểm ở tầng 1: thiết bị thật (Android Chrome, iPhone Safari / Màn hình chính, khóa hướng ngang thật) — để tầng 2 trên dev; `ScrollArea` mờ mép chưa có màn M5 nào dùng (danh sách ở M7).

## Lịch sử

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M5 | Bắt đầu mốc; CP-04-2 chờ duyệt |
| 2027-01-01 | PH-04/M5 | CP-04-2 đã duyệt, bắt đầu code |
| 2027-01-01 | PH-04/M5 | Code xong, tầng 1 đạt, chờ review |
