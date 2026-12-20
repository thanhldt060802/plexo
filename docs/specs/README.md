# Đặc tả nghiệp vụ

Nghiệp vụ **đã chốt và đang đúng với code**: quy tắc, luồng, trạng thái, điều kiện kết thúc, lỗi, contract giữa FE và BE (REST / WebSocket ở mức luồng). Đọc spec để biết hệ thống *làm gì*; màn hình trông thế nào ở [`docs/prototypes/`](../prototypes/README.md); chi tiết kỹ thuật (bảng API đầy đủ, dữ liệu, cấu hình, cấu trúc code) ở [`docs/repositories/`](../repositories/), kiến trúc và quy ước ở [`architecture.md`](../architecture.md).

### Nền tảng

| # | Spec | Nội dung |
|---|---|---|
| 0001 | [Tài khoản và phiên đăng nhập dùng chung](0001-account-and-session.md) | Đăng ký, đăng nhập, đăng xuất, thời hạn phiên, đăng nhập một lần cho mọi ứng dụng |
| 0002 | [Ngôn ngữ và giao diện dùng chung](0002-user-preferences.md) | Tiếng Việt / tiếng Anh, sáng / tối, dùng chung giữa các ứng dụng |
| 0003 | [Danh sách ứng dụng mở rộng](0003-extension-apps.md) | Trang chủ plexo-main-ui, quản trị danh sách ứng dụng |
| 0007 | [Plexo Coin và ví](0007-plexo-coin-wallet.md) | Số dư, giao dịch, giữ / chia tiền cược (Phase 2, chưa triển khai) |
| 0008 | [Giftcode](0008-giftcode.md) | Handler, giftcode nhiều phần quà, nhập code (Phase 2, chưa triển khai) |

### Caro

| # | Spec | Nội dung |
|---|---|---|
| 0004 | [Caro: vào trận và phòng chờ](0004-caro-matchmaking.md) | Chơi với máy, phòng chờ (tự ghép / tự tạo có mã), sẵn sàng, kick, kết nối realtime |
| 0005 | [Caro: diễn biến trận đấu](0005-caro-gameplay.md) | Luật, lượt đi, hết giờ, đầu hàng, kết thúc, mất kết nối |
| 0006 | [Caro: lịch sử và thống kê](0006-caro-history-and-stats.md) | Lịch sử, xem lại trận, thống kê cá nhân và tổng quan |
| 0009 | [Caro: cược Plexo Coin](0009-caro-betting.md) | Mức cược khi tìm trận / tạo phòng, kiểm tra số dư, giữ / chia tiền cược (Phase 2 M4, chưa triển khai) |
| 0010 | [Caro: điểm xếp hạng theo mùa](0010-caro-ranking.md) | Mùa giải do admin quản lý (có thể nghỉ giữa mùa), điểm theo chuỗi và hệ số hai người, bảng xếp hạng, ghép trận theo điểm (Phase 2 M5) |
| 0011 | [Caro: vé điểm](0011-caro-tickets.md) | Vé −50% / −100% / +50% / +100% điểm xếp hạng một trận, nhận qua giftcode `caro.ticket`, chọn khi tìm trận (Phase 2 M6) |

## Quy ước

- Mỗi spec một file `NNNN-<tên>.md`: `NNNN` là số thứ tự 4 chữ số, **tăng dần theo thứ tự tạo** (spec mới lấy số lớn nhất + 1); `<tên>` kebab-case tiếng Anh theo cụm nghiệp vụ (`<ứng dụng>-<chủ đề>` khi thuộc một ứng dụng); tiêu đề trong file tiếng Việt mô tả rõ nội dung.
- Số và tên file **cố định** sau khi tạo (link trỏ tới): đổi chủ đề chỉ sửa tiêu đề; không đánh lại số, không dùng lại số. Spec bị bỏ / thay thế: giữ file, ghi ở đầu file *Đã thay bằng `NNNN-<tên>.md`* (kèm link) (hoặc *Đã bỏ*) và đánh dấu trong bảng trên.
- Bảng trên gom theo nhóm (nền tảng, từng ứng dụng); spec mới thêm vào nhóm của nó.
- Khung: bảng đầu file (repo liên quan, chi tiết kỹ thuật, *Giao diện* — link prototype nếu có UI) → Thuật ngữ → Quy tắc → Luồng (mermaid) → Message / API ở mức luồng → Lỗi → Ngoài phạm vi / chưa làm → Lịch sử. Bỏ mục không cần.
- Đổi nghiệp vụ thì sửa spec **trong cùng thay đổi** với code, ghi một dòng ở *Lịch sử* (phase / thay đổi nào). Nghiệp vụ mới → thêm file và thêm dòng vào bảng trên.
- Spec mô tả trạng thái hiện tại, không ghi quá trình: quá trình làm, phương án cân nhắc, checkpoint nằm ở `.claude/Task phases/`.
- Không lặp lại nội dung giữa các tài liệu: bảng message WebSocket nằm ở spec; tài liệu repo dẫn link.
