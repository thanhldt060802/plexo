# Prototype giao diện

Bản vẽ giao diện bằng HTML tĩnh, dùng để **chốt UI trước khi code FE**. Mỗi prototype đi kèm một spec nghiệp vụ trong [`docs/specs/`](../specs/README.md): spec nói hệ thống *làm gì*, prototype cho thấy màn hình *trông thế nào* ở từng trạng thái.

Mở thẳng file `.html` bằng trình duyệt (cần mạng để tải Tailwind CDN). Thanh công cụ góc dưới trái: chọn trạng thái màn hình, đổi sáng / tối, ẩn thanh (phím `` ` `` để hiện lại). Trạng thái cũng nằm trên URL (`play.html#result-win`) để gửi link thẳng tới một trạng thái.

### Nền tảng — `plexo-main-ui`

| Spec | Prototype | Trạng thái màn hình |
|---|---|---|
| [0001](../specs/SPEC-0001-account-and-session.md) | [Đăng nhập](SPEC-0001-account-and-session/login.html) · [Đăng ký](SPEC-0001-account-and-session/register.html) | mặc định, lỗi nhập liệu, lỗi từ API |
| [0002](../specs/SPEC-0002-user-preferences.md) | [Cài đặt](SPEC-0002-user-preferences/settings.html) · trang công khai: nút trên header của [0001](SPEC-0001-account-and-session/login.html) | menu tài khoản có *Cài đặt*, hộp thoại Cài đặt (chủ đề, ngôn ngữ) |
| [0003](../specs/SPEC-0003-extension-apps.md) | [Trang chủ](SPEC-0003-extension-apps/home.html) | có ứng dụng, đang tải, rỗng, lỗi |
| [0007](../specs/SPEC-0007-plexo-coin-wallet.md) | [Ví Plexo Coin](SPEC-0007-plexo-coin-wallet/wallet.html) | hai thẻ số dư khả dụng / số tiền đang giữ (lịch sử giao dịch, các khoản đang giữ, không có khoản nào), chi tiết giao dịch (nhận tiền cược khi thắng / hòa, đặt cược, giftcode, khoản đang giữ), tài khoản mới, đang tải, lỗi; số dư trên header trang chủ |
| [0008](../specs/SPEC-0008-giftcode.md) | [Nhập giftcode](SPEC-0008-giftcode/redeem.html) | menu tài khoản (nhập giftcode, cài đặt, đăng xuất), mở hộp thoại, lỗi nhập liệu, đang xử lý, thành công (`<code> - <title> đã được phát đến bạn!`, dùng chung cho đang trao quà), 6 lỗi từ API |

### Caro — `plexo-caro-game-ui`

| Spec | Prototype | Trạng thái màn hình |
|---|---|---|
| [0004](../specs/SPEC-0004-caro-matchmaking.md) | [Sảnh](SPEC-0004-caro-matchmaking/lobby.html) · [Phòng chờ](SPEC-0004-caro-matchmaking/room.html) | sảnh: mặc định (nút *Đấu*), đang ở phòng chờ (lối tắt: chưa tìm / đang tìm / phòng tự tạo), nút bị vô hiệu + tooltip, lỗi vào phòng (mã sai, bị kick, đủ người), phòng đóng (3 lý do), cài đặt · phòng chờ *Đấu*: chưa tìm (một mức / khoảng, hộp thoại *Đổi cược*, số dư không đủ, tách đôi khi đối thủ rời / quá hạn), đang tìm (nút *Hủy*), đã ghép (hạn 60 giây), mình sẵn sàng, đếm ngược, sau trận, đối thủ mất kết nối, phòng tự tạo (chờ đối thủ, chủ phòng, xác nhận kick, khách) |
| [0005](../specs/SPEC-0005-caro-gameplay.md) | [Màn chơi](SPEC-0005-caro-gameplay/play.html) | tới lượt / chờ đối thủ, sắp hết giờ, đối thủ mất kết nối, mình mất kết nối, chơi với máy, kết quả thắng (5 quân / đối thủ đầu hàng / đối thủ thoát trận) / thua (đối thủ đủ 5 quân / đầu hàng / hết giờ), xác nhận đầu hàng / thoát trận, mục điều hướng bị vô hiệu + tooltip, đã kết thúc, đang kết nối, trận không còn diễn ra |
| [0006](../specs/SPEC-0006-caro-history-and-stats.md) | [Lịch sử](SPEC-0006-caro-history-and-stats/history.html) · [Xem lại trận](SPEC-0006-caro-history-and-stats/replay.html) · thống kê ở [Sảnh](SPEC-0004-caro-matchmaking/lobby.html) | có trận, đang tải, rỗng, lỗi; xem lại cuối trận / giữa trận |
| [0009](../specs/SPEC-0009-caro-betting.md) | Trên các màn 0004–0006 (không có màn riêng) | sảnh: số PXC ở trận gần đây · phòng chờ: hộp thoại *Đổi cược* (một mức / khoảng) và số dư không đủ ở phòng *Đấu*, thanh mức cược (mọi trạng thái), đổi mức cược, chủ phòng đã sẵn sàng (không đổi được), khách: chủ phòng vừa đổi mức / số dư không đủ, giữ tiền lỗi do ví · màn chơi: mức cược ở thẻ thông tin, số PXC ở hộp kết quả, hòa · lịch sử / xem lại: số PXC được / mất |
| [0010](../specs/SPEC-0010-caro-ranking.md) | [Bảng xếp hạng](SPEC-0010-caro-ranking/leaderboard.html) · phần điểm trên các màn 0004–0006 | bảng xếp hạng: mùa hiện tại (dòng của mình ghim dưới), mình trong top, mùa trước, nghỉ giữa mùa (có / chưa có lịch mùa sau), chưa có hạng, chưa có mùa (có / chưa có lịch), đang tải, lỗi · sảnh: thẻ mùa (có hạng / chưa có hạng / chưa có mùa / nghỉ giữa mùa / chưa có lịch), số điểm ở trận gần đây · phòng chờ: điểm hai người, khoảng điểm đang tìm, chờ quá 60 giây, đang tìm lúc nghỉ giữa mùa · màn chơi: điểm được / mất, các phần cộng lại, chuỗi ở hộp kết quả · lịch sử / xem lại: số điểm · mục *Xếp hạng* trên rail / tab bar mọi màn Caro |

> Các prototype 0001–0003 là **bản ghi lại UI hiện tại** (Phase 1), dựng từ DOM của UI thật chạy local ngày 2026-12-14 với dữ liệu giả. Khi lệch nhau, **UI thật là nguồn sự thật**; sửa prototype khi đổi màn hình đó.
>
> Phần cược (M4, spec 0009) trên 0004–0006 đã chốt (2026-12-18) và đã code.
>
> Phần xếp hạng (M5, spec 0010): bảng xếp hạng và phần điểm trên 0004–0006 — **đã chốt** (2026-12-19), đã code. Mùa do admin quản lý (2026-12-20): tên mùa, nghỉ giữa mùa, chưa có lịch — **đã chốt** (2026-12-20), đã code.
> Vé điểm (M6, spec 0011): thẻ *Vé điểm* (sảnh), thanh vé / đổi vé / hết vé khi sẵn sàng (phòng chờ), phần vé ở hộp kết quả (màn chơi) — đã chốt 2026-12-20.
>
> Sau test dev (2026-12-22) — **đã chốt** (2026-12-22), đã code: phòng *Đấu* (sảnh nút *Đấu*; phòng chờ chưa tìm / *Tìm trận* / *Hủy*, chọn cược và vé trong phòng, tách đôi), thẻ mùa luôn hiện, thời gian còn lại theo ngày / giờ / phút, kho vé luôn đủ 4 loại, thẻ thống kê có tỉ lệ thắng, sửa nút *Vào phòng* bị tràn (0004 sảnh / phòng chờ, 0010 bảng xếp hạng).
>
> 0004–0006 là layout riêng của Caro (phương án *Đấu trường*, chốt 2026-12-17 ở mốc M2; bản sắc trong [`_shared/caro-theme.js`](_shared/caro-theme.js)), thêm phòng chờ, thoát trận, nhãn kết quả (M3) và cược (M4) — đã code; khi lệch nhau, UI thật là nguồn sự thật.

### Caro — giao diện kiểu game (Phase 4, `plexo-caro-game-ui` dựng lại)

| Spec | Prototype | Trạng thái màn hình |
|---|---|---|
| [0012](../specs/SPEC-0012-caro-game-ui.md) | [Sảnh](SPEC-0012-caro-game-ui/home.html) · [Phòng chờ](SPEC-0012-caro-game-ui/room.html) · [Màn chơi](SPEC-0012-caro-game-ui/play.html) · [Lịch sử, xem lại](SPEC-0012-caro-game-ui/history.html) · [Xếp hạng](SPEC-0012-caro-game-ui/ranking.html) · [Cài đặt](SPEC-0012-caro-game-ui/settings.html) | sảnh: mặc định, nghỉ giữa mùa, chưa có mùa, chưa có vé, hộp *Chơi với bạn bè* (lỗi nhập liệu, lỗi API), đang ở phòng chờ (chưa tìm / đang tìm / chờ đối thủ, tooltip), phòng đóng (3 lý do), ví lỗi, màn chắn toàn màn hình (máy tính / điện thoại / iPhone Safari: hướng dẫn Thêm vào Màn hình chính) · phòng chờ: *Đấu* chưa tìm / đổi cược / chọn vé / số dư không đủ / hết vé / đang tìm (cả lúc nghỉ giữa mùa) / đã ghép / sẵn sàng / đếm ngược / đối thủ mất kết nối / sau trận / tách đôi (2 lý do) / giữ tiền lỗi, phòng tự tạo (chờ, đủ người, mời ra, khách thấy đổi mức cược) · màn chơi: tới lượt, chờ, sắp hết giờ, đối thủ mất kết nối, mình mất kết nối, với máy, khóa điều hướng, xác nhận, kết quả (thắng xếp hạng, đang tính điểm, thua, hòa, đối thủ thoát trận, phòng đóng, với máy), đang kết nối, trận không còn, thoát toàn màn hình giữa trận · lịch sử: có trận, đang ở phòng chờ (lối tắt), đang tải, rỗng, lỗi, xem lại cuối / giữa trận, không tìm thấy · xếp hạng: hiện tại, đang ở phòng chờ (lối tắt), chưa có hạng, nghỉ giữa mùa, chưa có mùa, đang tải, lỗi · cài đặt: mặc định, đang ở phòng chờ (thanh trên + lối tắt), đang đăng xuất, trong trận · mọi màn: thông báo xoay ngang; danh sách cuộn ẩn thanh cuộn, mờ mép khi còn nội dung |
| [0013](../specs/SPEC-0013-caro-game-entry.md) | [Màn khởi động](SPEC-0013-caro-game-entry/boot.html) | đang vào game, đang kết nối realtime, không kết nối được realtime, màn chắn toàn màn hình phủ trên, không vào được game (lỗi server / lỗi mạng), đang thử lại |

> 0012–0013 là **bản nháp** (chờ duyệt cùng spec). Khung ngang 16:9 và bàn cờ giữ chỗ dùng [`_shared/caro-stage.js`](_shared/caro-stage.js) (nạp sau `proto.js`, `caro-theme.js`); bàn cờ thật vẽ bằng canvas Phaser nên prototype chỉ chốt bố cục và trạng thái. Khi 0012 được triển khai, các prototype Caro 0004–0006, 0010 thành bản ghi giao diện cũ.

### Ý tưởng để dành

[`_ideas/`](_ideas/): giao diện đã vẽ nhưng chưa dùng, giữ lại cho game sau. Không phải prototype của spec nào.

| Ý tưởng | Nguồn gốc | Hợp với |
|---|---|---|
| [Arcade neon](_ideas/arcade-neon.html) | Phương án B khi chọn layout Caro (Phase 2 · M2) | Game hành động / nhịp nhanh: gradient tím – hồng, neon, nút khối nổi, HUD người chơi + *VS* |

## Quy ước

- Thư mục theo spec: `NNNN-<tên spec>/<màn hình>.html` (cùng số và tên với file trong `docs/specs/`); một file cho một màn hình (route), mỗi trạng thái của màn hình là một `<template data-state="<key>" data-label="<mô tả>">` trong file. Trạng thái đầu tiên là mặc định.
- Dùng chung [`_shared/proto.js`](_shared/proto.js): theme (cùng biến màu `globals.css` + `tailwind.config.ts` của các repo FE), thanh công cụ, dựng bàn cờ Caro từ `data-board`. Đổi theme ở FE thì sửa cả file này. Bản sắc riêng của một UI (nếu có) đặt trong `_shared/` (VD: [`caro-theme.js`](_shared/caro-theme.js), nạp sau `proto.js`) hoặc ngay trong file của nó.
- Viết bằng **đúng class Tailwind và icon (lucide, SVG inline) mà FE sẽ dùng**, bám component có sẵn (`atoms/`, `molecules/`…) để chuyển sang code thẳng. Text tiếng Việt như trong `messages/vi.json`; dữ liệu giả (tên, mã phòng…), không dùng dữ liệu thật.
- Đủ trạng thái: mặc định, loading, rỗng, lỗi, các trạng thái nghiệp vụ trong spec (lượt, kết quả, mất kết nối…); kiểm tra ở mobile và desktop, sáng và tối.
- Không có logic thật: chỉ chuyển trạng thái bằng thanh công cụ, link giữa các màn hình trỏ tới prototype tương ứng.
- Comment đầu file ghi spec và tình trạng: *Bản nháp* → *Đã chốt — Phase N* (khi chốt, FE mới bắt đầu code). Sau khi code xong, UI thật là nguồn sự thật; đổi màn hình thì cập nhật prototype trong cùng thay đổi.
- Spec dẫn link tới prototype ở dòng *Giao diện* của bảng đầu file.
