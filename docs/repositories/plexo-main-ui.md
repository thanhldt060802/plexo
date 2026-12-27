# plexo-main-ui

**FE (Next.js)** · route `plexo.thanhldt.site/` (root) · local `http://localhost:3000`

Quy ước chung (Atomic Design, API client, i18n…): [`architecture.md` → Frontend](../architecture.md#14-frontend-nextjs).

Ứng dụng chính của hệ sinh thái và **cửa đăng nhập duy nhất**: đăng nhập / đăng ký / đăng xuất, rồi đưa người dùng tới các ứng dụng mở rộng (game…). Các ứng dụng mở rộng không có trang đăng nhập riêng mà chuyển về đây kèm `returnTo`.

## Cấu trúc

### Trang và tính năng

| Route | Group | Mô tả |
|---|---|---|
| `/login` | `(public)` | Đăng nhập; nhận `?returnTo=` (chỉ đường dẫn tương đối, chống open redirect). Đã đăng nhập → chuyển thẳng tới `returnTo` |
| `/register` | `(public)` | Đăng ký, xong tự đăng nhập |
| `/` | `(dashboard)` | Danh sách ứng dụng mở rộng (từ `plexo-admin-service`). Chưa đăng nhập → `/login` |
| `/wallet` | `(dashboard)` | Ví Plexo Coin: thẻ *Số dư khả dụng* / *Số tiền hệ thống đang giữ*, lịch sử giao dịch (phân trang 20) hoặc các khoản đang giữ, hộp thoại chi tiết |

| Feature | Nội dung |
|---|---|
| `auth` | Đăng nhập / đăng ký / đăng xuất (react-query mutation), form Formik + yup, `getCurrentUser()` cho Server Component (`server.ts`) |
| `extension-apps` | Danh sách ứng dụng mở rộng (`GET /extension-apps?page_size=100` — tối đa của API, một lần gọi), trạng thái loading / empty / error |
| `wallet` | Số dư trên header (`HeaderBalance`, bấm mở `/wallet`), trang ví, chi tiết giao dịch (`useWalletFormat`: số / thời gian / tên loại / tên ứng dụng theo ngôn ngữ). Query key `["wallet", …]` |
| `giftcode` | Hộp thoại nhập giftcode (mở từ menu avatar); thành công → làm mới `["wallet"]` |
| `preferences` | Múi giờ hiển thị tự lấy theo trình duyệt (`TimeZoneSync` ghi cookie `plexo_tz` — [`architecture.md` mục 8](../architecture.md#8-chung)); ngôn ngữ (server action ghi cookie `NEXT_LOCALE`) và chủ đề sáng / tối / theo hệ thống — dùng chung với các ứng dụng khác. Sau đăng nhập: hộp thoại *Cài đặt* (`SettingsDialog`) mở từ menu avatar; trang công khai: nút trên header (`PreferencesControls`, màn hẹp gom vào một nút) — [spec 0002](../specs/SPEC-0002-user-preferences.md) |

### Luồng vận hành

Nghiệp vụ: [Tài khoản và phiên](../specs/SPEC-0001-account-and-session.md), [Danh sách ứng dụng mở rộng](../specs/SPEC-0003-extension-apps.md), [Ngôn ngữ và giao diện](../specs/SPEC-0002-user-preferences.md), [Plexo Coin và ví](../specs/SPEC-0007-plexo-coin-wallet.md), [Giftcode](../specs/SPEC-0008-giftcode.md).


- Phiên là cookie `httpOnly` do `plexo-admin-service` đặt. Trình duyệt gọi API với `credentials: "include"`; Server Component đọc cookie (`SESSION_COOKIE_NAME`) rồi gửi `Authorization: Bearer`.
- Gặp `401` khi đang dùng (phiên hết hạn) → `/login?returnTo=<trang hiện tại>` (`src/lib/query-client.ts`).
- Mở ứng dụng mở rộng bằng thẻ `<a>` theo `path` của `extension_apps` (app Next.js khác, cùng origin).
- **Local**: `CARO_GAME_UI_DEV_URL` bật `rewrites` chuyển tiếp `/games/caro` sang `plexo-caro-game-ui` (port 3001) để cùng origin như production; trên server để trống, Traefik định tuyến.

## Biến môi trường

| Biến | Ý nghĩa |
|---|---|
| `NEXT_PUBLIC_ADMIN_API_URL` | URL API `plexo-admin-service` (gắn vào bundle lúc build — CI lấy từ `DEV_` / `PROD_` variables) |
| `NEXT_PUBLIC_WALLET_API_URL` | URL API công khai `plexo-wallet-service` (số dư, trang ví; gắn lúc build) |
| `NEXT_PUBLIC_GIFT_API_URL` | URL API công khai `plexo-gift-service` (nhập giftcode; gắn lúc build) |
| `ADMIN_API_INTERNAL_URL` | URL nội bộ cho Server Component trên server (`http://plexo-admin-service:8000/admin/v1`) |
| `SESSION_COOKIE_NAME` | Tên cookie phiên của môi trường (đọc lúc chạy) |
| `CARO_GAME_UI_DEV_URL` | Chỉ local |

## Quy ước code

Theo quy ước chung ở [`architecture.md` mục 14](../architecture.md#14-frontend-nextjs); repo không có quy ước riêng.
