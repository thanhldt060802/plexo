# REQ-0001 — Làm lại giao diện Caro theo kiểu game

| | |
|---|---|
| **Trạng thái** | Đã phủ đủ |
| **Tạo** | 2026-12-31 · chủ dự án |
| **Duyệt** | 2027-01-01 · REQ-0001 — chủ dự án duyệt đối chiếu cùng SPEC-0012 |
| **Cập nhật** | 2027-01-01 · REQ-0001 — Đã phủ đủ: chốt iPhone, không tự bật toàn màn hình, chỉ chuột / chạm, sửa chỗ đặt ở spec cũ lúc tổng kết phase |
| **Spec** | [SPEC-0012](../specs/SPEC-0012-caro-game-ui.md) |
| **Liên quan** | [REQ-0002](REQ-0002-game-entry-initialization.md) (màn khởi động của giao diện mới) |

## Nguyên văn yêu cầu

"Tôi chốt, Phase 4 này ta sẽ làm lại UI của game Caro, bạn quyết định giúp tôi về framework/công nghệ tối ưu để dùng làm game 2D cho Caro vì theo tôi nghĩ game Caro chỉ cần giao diện vừa đủ đơn giản là được, tôi sẽ mô tả bằng lời về hiện trạng là bố cục game Caro có trang chủ hiện tại cột bên trái là menu, cột bên phải là thông tin mùa, số vé, thống kê trận đấu và ở giữa là phần hiển thị ứng với menu thì giờ có thể xây bố cục lại sao cho mang bản sắc của "trò chơi" không phải bố cục "website" thông thường như hiện tại, ví dụ ở màn hình chính của game sẽ có icon click vào xem lịch sử, icon xem xếp hạng, icon setting (mục quay lại trang chủ Plexo cũng nên đưa vào setting), hiện các chế độ chơi như hiện tại, thanh trên cùng hiện avatar + tên, số dư PXC, thêm thanh nhỏ bên dưới hiện các số lượng các vé, click vào chế độ chơi ví dụ "Đấu" sẽ mở một giao diện phòng chờ để chọn PXC và vé dùng, ... nói chung tất cả tính năng như hiện tại nhưng chỉ là thay mới giao diện cho nó mang bản sắc của "game" hơn với có một điều quan trọng là do bố cục được thay đổi dùng công nghệ game thật nên đối với người chơi trên web sẽ luôn là bố cục giao diện màn hình ngang còn đối với người chơi trên điện thoại thì khi click vào game sẽ tự động xoay ngang và bật chế độ toàn màn hình (chắc ăn hơn nên hiện thông báo yêu cầu người dùng xoay điện thoại mới cho chơi và kèm một nút bật toàn màn hình ở setting), chấp nhận đập source nextjs caro-game-ui cũ để build source caro-game-ui mới nhưng có vẻ là dùng các framework đặc thù cho game 2D/3D thì không thể vẽ prototype được nhỉ?"

## Bổ sung 2027-01-01

"Đồng ý nhưng Huy hiệu cho nhỏ lại một chút, nếu bạn thấy nhỏ lại làm bố cục giao diện không cân xứng thì có thể đề xuất tôi giữ như hiện tại."

"Đồng ý, và tôi muốn rằng khi từ màn hình tranh chủ Plexo mà click vào game là sẽ yêu cầu người dùng bật toàn màn hình ngay chỉ bật toàn màn hình mới cho tiếp tục chơi, cố tình thoát toàn màn hình hay đối với điện thoại xoay dọc hoặc để ngang nhưng chưa vào chế độ toàn màn hình cũng hiện yêu cầu toàn màn hình, tôi chốt bỏ luôn option bật/tắt toàn màn hinh ở setting vì đây là bắt buộc mọi lúc, ở trang nào cũng phải toàn màn hình."

"Đồng ý, nhưng tuân theo Q2 là luôn toàn màn hình."

"Đồng ý vì đây là UI game hẳn hoi rồi thường thì chẳng có game nào có chủ đề sáng/tối hết."

Ghi chú (spec-writer): bốn đoạn trên lần lượt trả lời câu hỏi Q1 (thẻ mùa, thống kê, trận gần đây), Q2 (nút toàn màn hình trên thông báo xoay), Q3 (máy tính bảng, cửa sổ dọc), Q4 (chủ đề sáng / tối) khi duyệt SPEC-0012. Q5 (không làm âm thanh) và Q6 (Đăng xuất trong Cài đặt) được trả lời "Đồng ý." với phương án gợi ý.

"Bỏ đi bạn :)), suy nghĩ xa quá rồi cứ xem như người dùng trong hệ thống đề bình thường, không xét tới trường hợp khiếm thị, ... nhé. Trên máy tình thì click chuột, điện thoại thì tick cảm ứng bằng tay nhưng bình thường mà game Caro hiện tại vẫn hoạt động."

"Tôi chọn (a)."

"Tôi chọn (a). Với cả đính chính lại là chúng ta không tự động bật xoay ngang toàn màn hình mà hiện màn chắn yêu cầu bắt buộc người dùng tick vào để bật xoay ngang toàn màn hình."

Ghi chú (spec-writer): ba đoạn trên lần lượt trả lời Q7 (bàn phím / trình đọc màn hình cho bàn cờ: không làm, chỉ chuột và chạm), Q8 (phương án (a): sửa phần vị trí trên màn hình trong SPEC-0004, 0006, 0010, 0011 lúc tổng kết phase) và câu hỏi về iPhone (phương án (a): mở từ "Thêm vào Màn hình chính" coi như toàn màn hình), kèm đính chính ý "tự động xoay ngang và bật chế độ toàn màn hình" của nguyên văn.

## Đối chiếu

| Ý trong yêu cầu | Spec / mục | Trạng thái |
|---|---|---|
| Làm lại UI game Caro ở Phase 4 | SPEC-0012 (toàn bộ); đưa vào Phase 4: `planner` | Đã tách spec |
| Chọn framework / công nghệ tối ưu cho game 2D | SPEC-0012 §Bối cảnh — Công nghệ (Phaser 4 cho bàn cờ + React DOM, giữ Next.js) | Đã tách spec |
| Giao diện vừa đủ đơn giản | SPEC-0012 §Nguyên tắc chung | Đã tách spec |
| Bố cục mang bản sắc trò chơi, không phải website (bỏ menu trái / cột phải) | SPEC-0012 §Khung ngang, §Sảnh, §Chỗ đặt các phần hiện có | Đã tách spec |
| Màn chính có icon Lịch sử, Xếp hạng, Cài đặt | SPEC-0012 §Thanh trên, §Bảng phủ | Đã tách spec |
| Mục quay lại trang chủ Plexo đưa vào Cài đặt | SPEC-0012 §Cài đặt | Đã tách spec |
| Hiện các chế độ chơi như hiện tại | SPEC-0012 §Sảnh | Đã tách spec |
| Thanh trên cùng: avatar + tên, số dư PXC | SPEC-0012 §Thanh trên | Đã tách spec |
| Thanh nhỏ bên dưới hiện số lượng các vé | SPEC-0012 §Thanh trên (Thanh vé) | Đã tách spec |
| Bấm *Đấu* mở phòng chờ để chọn PXC và vé | SPEC-0012 §Phòng chờ (nghiệp vụ: SPEC-0004, 0009, 0011) | Đã tách spec |
| Tất cả tính năng như hiện tại, chỉ thay giao diện | SPEC-0012 §Nguyên tắc chung, §Chỗ đặt các phần hiện có (thẻ mùa → huy hiệu ở sảnh; thống kê, trận gần đây → bảng Lịch sử) | Đã tách spec |
| Web luôn là bố cục màn hình ngang | SPEC-0012 §Khung ngang | Đã tách spec |
| Điện thoại: tự xoay ngang + bật toàn màn hình; hiện thông báo yêu cầu xoay mới cho chơi; nút bật toàn màn hình ở Cài đặt | SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc | Đổi theo Bổ sung 2027-01-01 |
| *(Bổ sung 2027-01-01)* Huy hiệu mùa nhỏ lại | SPEC-0012 §Sảnh | Đã tách spec |
| *(Bổ sung 2027-01-01)* Mở game từ Plexo phải bật toàn màn hình mới cho chơi; thoát toàn màn hình, điện thoại dọc / ngang mà chưa toàn màn hình cũng hiện yêu cầu; bắt buộc mọi lúc, mọi trang | SPEC-0012 §Toàn màn hình bắt buộc | Đã tách spec |
| *(Bổ sung 2027-01-01)* Không tự động bật toàn màn hình / xoay ngang; màn chắn bắt buộc người dùng bấm để bật toàn màn hình, xoay ngang | SPEC-0012 §Toàn màn hình bắt buộc | Đã tách spec |
| *(Bổ sung 2027-01-01)* iPhone: mở từ "Thêm vào Màn hình chính" coi như toàn màn hình | SPEC-0012 §Toàn màn hình bắt buộc (iPhone) | Đã tách spec |
| *(Bổ sung 2027-01-01)* Chỉ chuột và chạm như hiện tại; không xét bàn phím, trình đọc màn hình | SPEC-0012 §Thao tác, §Ngoài phạm vi | Đã tách spec |
| *(Bổ sung 2027-01-01)* Sửa phần vị trí trên màn hình trong các spec cũ lúc tổng kết phase | SPEC-0012 §Chỗ đặt các phần hiện có; làm lúc tổng kết phase: `spec-writer` | Đã tách spec |
| *(Bổ sung 2027-01-01)* Bỏ tùy chọn bật / tắt toàn màn hình ở Cài đặt | SPEC-0012 §Cài đặt | Đã tách spec |
| *(Bổ sung 2027-01-01)* Máy tính bảng, cửa sổ dọc cũng luôn toàn màn hình | SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc | Đã tách spec |
| *(Bổ sung 2027-01-01)* Không có chủ đề sáng / tối | SPEC-0012 §Cài đặt | Đã tách spec |
| Chấp nhận đập source Next.js cũ, dựng source mới | SPEC-0012 §Bối cảnh | Đã tách spec |
| Framework game có vẽ prototype được không | Có: prototype HTML khung ngang, bàn cờ SVG giữ chỗ cho canvas Phaser — `docs/prototypes/SPEC-0012-caro-game-ui/` | Đã tách spec |

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | REQ-0001 | Bản đầu, tách SPEC-0012 | |
| 2027-01-01 | REQ-0001 | Bổ sung 2027-01-01: toàn màn hình bắt buộc, bỏ chủ đề, huy hiệu mùa nhỏ | |
| 2027-01-01 | REQ-0001 | Đã phủ đủ: chốt iPhone, không tự bật toàn màn hình, chỉ chuột / chạm, sửa chỗ đặt ở spec cũ lúc tổng kết phase | 2027-01-01 |
