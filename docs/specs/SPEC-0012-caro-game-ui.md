# SPEC-0012 — Caro: giao diện kiểu game

| | |
|---|---|
| **Vấn đề** | Làm lại giao diện `plexo-caro-game-ui` cho ra chất **trò chơi** thay vì bố cục website ba cột hiện nay (phương án *Đấu trường*, D-023). Mọi màn nằm trong một **khung ngang 16:9**: sảnh là màn hình game có thanh trên, thanh vé và các chế độ chơi; lịch sử, xếp hạng, cài đặt mở thành bảng phủ; bàn cờ vẽ bằng engine game. **Giữ nguyên mọi tính năng và nghiệp vụ hiện có.** |
| **Trạng thái** | Đã duyệt |
| **Tạo** | 2027-01-01 · REQ-0001 |
| **Duyệt** | 2027-01-01 · REQ-0001 — chủ dự án duyệt giao diện Caro kiểu game (giữ Next.js) và prototype |
| **Cập nhật** | 2027-01-01 · REQ-0001 — Sửa theo góp ý duyệt: ẩn thanh cuộn kèm mờ mép, lối tắt trạng thái phòng phủ cả Cài đặt |
| **Triển khai ở** | — |
| **Repo** | `plexo-caro-game-ui` |
| **Liên quan** | Prototype: [Sảnh](../prototypes/SPEC-0012-caro-game-ui/home.html) · [Phòng chờ](../prototypes/SPEC-0012-caro-game-ui/room.html) · [Màn chơi](../prototypes/SPEC-0012-caro-game-ui/play.html) · [Lịch sử, xem lại](../prototypes/SPEC-0012-caro-game-ui/history.html) · [Xếp hạng](../prototypes/SPEC-0012-caro-game-ui/ranking.html) · [Cài đặt](../prototypes/SPEC-0012-caro-game-ui/settings.html) · Nghiệp vụ giữ nguyên: [0004](SPEC-0004-caro-matchmaking.md), [0005](SPEC-0005-caro-gameplay.md), [0006](SPEC-0006-caro-history-and-stats.md), [0009](SPEC-0009-caro-betting.md), [0010](SPEC-0010-caro-ranking.md), [0011](SPEC-0011-caro-tickets.md), [0002](SPEC-0002-user-preferences.md) · Vào game: [SPEC-0013](SPEC-0013-caro-game-entry.md) · Kỹ thuật: [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md) |

## Bối cảnh

Điều kiện: đã đăng nhập ([0001](SPEC-0001-account-and-session.md)); đã qua màn khởi động ([SPEC-0013](SPEC-0013-caro-game-entry.md)).

- **Hiện trạng:** Next.js 15 + React 19 + Tailwind, bố cục web: rail trái (menu), cột phải (thẻ mùa, vé, thống kê, trận gần đây), giữa là nội dung theo menu; bàn cờ là lưới nút DOM. Chi tiết: [`plexo-caro-game-ui`](../repositories/plexo-caro-game-ui.md).
- **Không đổi:** nghiệp vụ, chữ trên giao diện, trạng thái màn hình của các spec Caro hiện hành, API / event của `plexo-caro-game-service` và các service khác. Spec này chỉ quy định **bố cục, chỗ đặt, kiểu dáng, hiệu ứng** và công nghệ dựng giao diện.
- **Dựng lại repo:** chủ dự án chấp nhận bỏ source Next.js cũ để dựng source mới. Phần không phụ thuộc giao diện (client API, kết nối realtime và đo giờ server, i18n, hook nghiệp vụ phòng / trận / xếp hạng / vé) được dùng lại nếu hợp; giữ hay viết lại do `implementer` đề xuất ở checkpoint.

### Công nghệ

Theo D-058, đổi công nghệ chốt ở spec. Chủ dự án giao `orchestrator` chọn; lựa chọn dưới đây trình duyệt cùng spec này:

| Phần | Công nghệ | Lý do |
|---|---|---|
| Khung ứng dụng, route, đăng nhập, i18n | Giữ **Next.js** (App Router) như `plexo-main-ui` | Đồng nhất hệ thống (D-058); dùng lại middleware đăng nhập, `basePath`, `next-intl`, client API, `RealtimeProvider` |
| Bàn cờ: màn chơi và xem lại trận | **Phaser 4** (canvas / WebGL), một cảnh bàn cờ dùng chung | Vẽ quân, ô trỏ, nước cuối, chuỗi thắng, hiệu ứng mượt; nhập chuột / chạm của engine |
| Sảnh, thanh trên, phòng chờ, lịch sử, xếp hạng, cài đặt, hộp thoại, hộp kết quả, thẻ người chơi, đồng hồ lượt | **React (DOM) + Tailwind**, kiểu dáng game | Bảng, form nhập mã, chữ hai ngôn ngữ, trợ năng là thế mạnh của DOM, thế yếu của engine game |
| Co giãn khung ngang, toàn màn hình, khóa hướng | Một khung 16:9 chung cho cả canvas và lớp DOM; Fullscreen API + Screen Orientation API của trình duyệt | Canvas và DOM cùng tọa độ, không lệch khi co giãn |

- Không dựng toàn bộ bằng Phaser (menu, bảng, i18n, nhập liệu phải tự làm); không chọn PixiJS (phải tự viết scene, âm thanh, co giãn).
- Phiên bản Phaser cụ thể, cách gắn Phaser vào React (component bọc, nạp phía client), chỗ đặt mã Phaser trong cấu trúc thư mục: `implementer` kiểm và chốt ở checkpoint đầu của mốc, rồi ghi quy ước vào `doc:architecture` (mục Frontend) và `doc:repositories` [D-058].

## Thuật ngữ

- **Khung ngang**: khung hiển thị tỉ lệ 16:9 chứa mọi màn của Caro, co giãn đều vừa màn hình.
- **Thanh trên**: dải trên cùng của khung — người chơi, số dư PXC, icon Lịch sử / Xếp hạng / Cài đặt.
- **Thanh vé**: dải nhỏ dưới thanh trên ở sảnh, hiện số vé điểm từng loại.
- **Bảng phủ**: màn phụ (lịch sử, xem lại, xếp hạng) hiện thành bảng lớn trên nền sảnh làm mờ.
- **Thông báo xoay ngang**: lớp phủ toàn màn hình khi thiết bị cảm ứng đang toàn màn hình nhưng cầm dọc.
- **Toàn màn hình**: chế độ fullscreen của trình duyệt; **bắt buộc** ở mọi màn của Caro.
- **Màn chắn toàn màn hình**: lớp phủ chặn mọi thao tác khi trang chưa ở chế độ toàn màn hình, có nút *Bật toàn màn hình* (Safari iPhone: hướng dẫn thêm vào Màn hình chính).
- **Thêm vào Màn hình chính**: tạo biểu tượng Cờ Caro trên màn hình chính của điện thoại, mở ra dạng ứng dụng không có thanh trình duyệt; được coi như toàn màn hình.

## Quy tắc nghiệp vụ

### Nguyên tắc chung

- Giữ đủ **mọi tính năng** hiện có (danh sách và chỗ đặt mới ở [Chỗ đặt các phần hiện có](#chỗ-đặt-các-phần-hiện-có)). Chữ dùng lại `messages/vi.json`, `en.json` hiện tại; chữ mới chỉ gồm các chữ ghi trong spec này.
- **Route giữ nguyên** (đã gồm `basePath`): `/games/caro`, `/room`, `/play/<match_uuid>`, `/history`, `/history/<match_uuid>`, `/ranking`. Đường dẫn từ nơi khác vẫn mở đúng màn: link xem lại trận trong chi tiết giao dịch ví ([0009](SPEC-0009-caro-betting.md#chi-tiết-giao-dịch-trong-ví)), mở game từ trang chủ Plexo ([0003](SPEC-0003-extension-apps.md)), `returnTo` sau đăng nhập.
- Điều hướng tự động như hiện tại ([0004](SPEC-0004-caro-matchmaking.md#từ-lúc-vào-trận)): có trận chưa kết thúc → mọi route chuyển về màn chơi; ghép được / đối thủ vào phòng → về phòng chờ; phòng đóng khi đang ở phòng chờ → về sảnh kèm thông báo.
- Luật, thời lượng lấy từ `session.ready.rules` (D-026); "bây giờ" theo giờ server (D-034) — kể cả phần vẽ bằng Phaser.
- Giao diện vừa đủ đơn giản: nền, nút, bảng phong cách game bằng CSS; không cần ảnh nhân vật, bản đồ, cảnh động.
- Mỗi màn có đủ trạng thái đang tải / rỗng / lỗi như hiện tại.

### Khung ngang

- Mọi màn vẽ trong **một khung ngang 16:9** có hệ tọa độ logic cố định (prototype dùng 960 × 540). Khung co giãn đều cho vừa vùng hiển thị, giữ tỉ lệ; phần thừa là viền nền. Không có bố cục dọc, không cuộn cả trang; nội dung dài (danh sách trận, bảng xếp hạng, nước đi) cuộn bên trong bảng của nó.
- **Danh sách cuộn** (mọi chỗ cuộn trong khung: danh sách lịch sử, bảng xếp hạng, danh sách nước đi, hộp thoại dài…): **không hiện thanh cuộn**; vẫn cuộn bằng con lăn chuột, bàn di chuột hay kéo chạm. Còn nội dung phía trên / dưới chưa thấy thì mép đó **mờ dần** (khoảng 28 px logic) để người dùng biết còn cuộn được; cuộn tới đầu / cuối thì mép đó hết mờ.
- Khung nằm trong vùng an toàn của màn hình (tai thỏ, thanh cử chỉ).
- Chữ nhỏ nhất vẫn đọc được khi khung co về điện thoại ngang (cạnh ngắn khoảng 360 px): tối thiểu 11 px thật. Cỡ chữ logic cụ thể chốt ở checkpoint.
- **Máy tính:** luôn là khung ngang, luôn toàn màn hình ([Toàn màn hình bắt buộc](#toàn-màn-hình-bắt-buộc)).
- **Máy tính bảng, điện thoại:** như nhau — toàn màn hình, khung ngang.
- **Thông báo xoay ngang** — khi đã toàn màn hình mà thiết bị cảm ứng vẫn cầm dọc (cao > rộng, con trỏ thô; ví dụ trình duyệt không khóa được hướng): phủ toàn màn hình, chặn mọi thao tác bên dưới — biểu tượng điện thoại xoay, *Xoay ngang điện thoại để chơi*, *Cờ Caro chỉ hiển thị ở khung ngang. Xoay thiết bị (và tắt khóa xoay nếu đang bật) để tiếp tục.* Xoay ngang thì thông báo tắt ngay, màn bên dưới giữ nguyên trạng thái.
- Màn chắn và thông báo xoay **không** dừng gì phía server: đang trong trận thì đồng hồ lượt vẫn chạy ([0005](SPEC-0005-caro-gameplay.md#mất-kết-nối-kết-nối-lại-restart)).

### Toàn màn hình bắt buộc

- **Ở mọi màn** của Caro (kể cả màn khởi động và màn lỗi của [SPEC-0013](SPEC-0013-caro-game-entry.md)), trên **mọi thiết bị**: trang chưa ở chế độ toàn màn hình thì hiện **màn chắn toàn màn hình** phủ khung, chặn mọi thao tác bên dưới:
  - tiêu đề *Bật toàn màn hình để chơi*; dòng *Cờ Caro chơi ở chế độ toàn màn hình. Bấm nút bên dưới để tiếp tục.* (thiết bị cảm ứng: *Cờ Caro chơi ở chế độ toàn màn hình, khung ngang. Bấm nút bên dưới rồi cầm ngang điện thoại.*);
  - nút chính **Bật toàn màn hình**; lối phụ *Về trang chủ Plexo*;
  - đang trong trận thêm dòng *Bạn vừa thoát toàn màn hình. Trận vẫn tiếp tục và đồng hồ lượt vẫn chạy.*
- Màn chắn hiện khi: vừa mở game (từ trang chủ Plexo hay đường dẫn), người dùng thoát toàn màn hình (Esc, cử chỉ hệ thống, chuyển ứng dụng), điện thoại xoay dọc hay để ngang mà chưa toàn màn hình. Bật được thì màn chắn tắt ngay, màn bên dưới giữ nguyên trạng thái.
- **Không tự bật, không tự xoay:** game không tự vào toàn màn hình hay tự xoay ngang, kể cả khi vừa từ Plexo chuyển sang; luôn là màn chắn bắt buộc người dùng bấm *Bật toàn màn hình* (trình duyệt cũng chỉ cho bật toàn màn hình từ một cú bấm ngay trên trang game). Các bước tải (màn khởi động) vẫn chạy bên dưới màn chắn.
- Bấm *Bật toàn màn hình*: vào toàn màn hình rồi, nếu trình duyệt hỗ trợ (ví dụ Chrome trên Android), khóa hướng ngang. Khóa hướng lỗi thì vẫn giữ toàn màn hình; cầm dọc thì hiện thông báo xoay ngang.
- Không có tùy chọn bật / tắt toàn màn hình trong Cài đặt.
- **iPhone** (Safari trên iPhone không có toàn màn hình cho trang web, chỉ cho video):
  - Mở Caro từ biểu tượng **Thêm vào Màn hình chính** (chạy dạng ứng dụng, không có thanh trình duyệt) được **coi như toàn màn hình**: không hiện màn chắn. Quy tắc này áp dụng cho mọi thiết bị mở Caro ở dạng ứng dụng như vậy.
  - Mở bằng Safari thường: màn chắn không có nút *Bật toàn màn hình* mà hướng dẫn — tiêu đề *Thêm Cờ Caro vào Màn hình chính để chơi*; dòng *Safari trên iPhone không bật được toàn màn hình cho trang web. Mở Cờ Caro từ Màn hình chính để chơi toàn màn hình.*; các bước *1. Bấm nút Chia sẻ của Safari*, *2. Chọn "Thêm vào MH chính"*, *3. Mở Cờ Caro từ biểu tượng trên màn hình chính*; lối phụ *Về trang chủ Plexo*.
  - Dạng ứng dụng trên iPhone không khóa được hướng: cầm dọc thì hiện thông báo xoay ngang như thường.
  - Để thêm được vào Màn hình chính ở dạng ứng dụng, `plexo-caro-game-ui` khai báo thông tin ứng dụng web (tên *Cờ Caro*, biểu tượng, trang mở đầu `/games/caro`, chế độ hiển thị dạng ứng dụng, hướng ngang). Phạm vi ứng dụng phải gồm cả trang đăng nhập của `plexo-main-ui` (cùng origin) để đăng nhập ngay trong ứng dụng. Trên iPhone, ứng dụng ở Màn hình chính giữ phiên đăng nhập riêng với Safari, nên lần đầu mở từ biểu tượng phải đăng nhập lại. Chi tiết `implementer` kiểm và chốt ở checkpoint.

### Thanh trên

- **Trái:** avatar (chữ cái đầu tên, như hiện tại) + tên hiển thị + `@username`. Chỉ để xem (không còn menu tài khoản; *Đăng xuất* chuyển vào [Cài đặt](#cài-đặt)).
- **Phải:** số dư PXC (chỉ xem — D-021; không đọc được ví thì ẩn như hiện tại; cập nhật khi trận bắt đầu / chia tiền — [0009](SPEC-0009-caro-betting.md#hiển-thị-trong-caro)), rồi ba icon **Lịch sử**, **Xếp hạng**, **Cài đặt** (có nhãn khi trỏ / đọc màn hình; icon của bảng đang mở được tô sáng).
- **Lối tắt trạng thái phòng** ([0004](SPEC-0004-caro-matchmaking.md#trong-lúc-chờ-chưa-vào-trận)): đang ở phòng chờ mà mở bất kỳ bảng phủ hay hộp nào trên thanh trên — lịch sử, xem lại, xếp hạng, **cài đặt** — → chip cạnh tên trên thanh trên với đúng nhãn hiện tại (*Phòng chờ · chưa tìm*, *Đang tìm trận · m:ss*, *Chờ đối thủ* + mã, *Phòng chờ · 2/2*) và *Về phòng chờ*. Ở sảnh, lối tắt là thẻ phòng chờ thay nút *Đấu* ([Sảnh](#sảnh-màn-chính)); mở Cài đặt từ sảnh thì thẻ đó bị nền mờ che, nên chip cũng hiện trên thanh trên. Mở Cài đặt ngay trong phòng chờ thì không có chip. Bấm chip khi Cài đặt đang mở → đóng Cài đặt, về phòng chờ.
- **Màn chơi:** thanh trên gọn — trái là chip thông tin trận (chế độ, mức cược, thời gian mỗi lượt; tên đã ở thẻ người chơi), phải là số dư và ba icon; Lịch sử / Xếp hạng bị vô hiệu, trỏ / chạm hiện *Đang trong trận, không thể thao tác!*; Cài đặt vẫn dùng được.
- **Thanh vé** (chỉ ở sảnh, ngay dưới thanh trên): *Vé điểm* + đủ 4 loại kèm số (*−50% ×2*, *−100% ×1*, *+50% ×0*, *+100% ×3*; loại 0 vé mờ, kể cả khi chưa có vé nào); trỏ / chạm hiện ghi chú *Chọn vé trong phòng Đấu. Vé chỉ bị dùng khi có tác dụng.*; cập nhật sau trận ([0011](SPEC-0011-caro-tickets.md#hiển-thị)).

### Sảnh (màn chính)

- Tên game *✕ CỜ CARO ◯*, dòng *Chọn chế độ chơi để bắt đầu.*, ba chế độ như hiện tại:
  - **Đấu** — nút lớn nhất, mô tả như hiện tại (*… tính điểm xếp hạng mùa và cược* / lúc không có mùa đang diễn ra *… chỉ tính cược …*); bấm → `room.open` với cược / vé chọn lần trước rồi vào phòng chờ ([0004](SPEC-0004-caro-matchmaking.md#phòng-tự-ghép-đấu)).
  - **Chơi với máy** — bấm là bắt đầu trận ngay.
  - **Chơi với bạn bè** — mở hộp *Chơi với bạn bè*: nút *Tạo phòng*; ô *Mã phòng* + *Vào phòng*. Lỗi nhập liệu (*Mã phòng gồm 6 ký tự chữ hoặc số*) và lỗi API (`ROOM_NOT_FOUND`, `ROOM_BANNED`, `ROOM_FULL`, `ROOM_SELF_JOIN`) hiện trong hộp.
- **Đang ở phòng chờ:** thẻ phòng chờ thay nút *Đấu* (*Bạn đang ở phòng chờ* + trạng thái: chưa tìm / đang tìm `m:ss` / chờ đối thủ + mã / đủ người, nút *Về phòng chờ*, *Rời phòng chờ để chọn cách chơi khác.*); *Chơi với máy*, *Chơi với bạn bè* bị vô hiệu, trỏ / chạm hiện *Bạn đang ở phòng chờ — rời phòng để chọn cách chơi khác*.
- **Phòng đóng** (`kicked`, `host_left`, `disconnected`): thông báo nổi dưới thanh trên, có nút đóng, chữ như hiện tại.
- **Huy hiệu mùa** — nhỏ, ở góc dưới trái; nội dung và các trạng thái như thẻ mùa hiện tại ([0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro)); bấm mở *Xếp hạng*.
- *Thống kê của bạn* và *Trận gần đây* không ở sảnh mà nằm trong bảng *Lịch sử*.

### Bảng phủ: Lịch sử, Xem lại trận, Xếp hạng

- Mở bằng icon trên thanh trên hoặc đường dẫn; hiện thành bảng lớn trên nền màn trước làm mờ, thanh trên vẫn hiện. Nút đóng (✕) về màn đã mở nó (sảnh hoặc phòng chờ); mở thẳng bằng đường dẫn thì đóng về sảnh.
- **Lịch sử** (`/history`): cột trái *Thống kê của bạn* (số trận, tỉ lệ thắng, thắng / thua / hòa — [0006](SPEC-0006-caro-history-and-stats.md#thống-kê-cá-nhân)); cột phải bộ lọc *Tất cả / Online / Với máy*, danh sách trận (nhãn kết quả, số PXC / điểm, đối thủ, quân, chế độ, lý do, số nước, thời gian) nằm trong một khung, cuộn bên trong khung; **phân trang nằm gọn ở chân khung danh sách**. Bấm một trận → xem lại. Trạng thái: có trận, đang tải, rỗng (thống kê *—*), lỗi + *Thử lại*.
- **Xem lại trận** (`/history/<match_uuid>`): bàn cờ bên trái (cùng cảnh Phaser với màn chơi, chỉ xem), bên phải kết quả, lý do, đối thủ, chế độ / loại phòng, mức cược và PXC, điểm (kèm mùa, điểm sau trận, vé đã dùng), thời gian — **luôn hiện ở mọi nước đang xem**, kể cả giữa trận; điều khiển *Về đầu / Nước trước / Nước sau / Tới cuối* kèm *Nước k / n*; tới cuối tô chuỗi thắng ([0006](SPEC-0006-caro-history-and-stats.md#xem-lại-trận)). Nút quay lại danh sách. Không tìm thấy trận → *Không tìm thấy trận đấu.*
- **Xếp hạng** (`/ranking`): tiêu đề, chọn mùa, thời gian mùa; thẻ *Hạng của bạn* bên trái; bảng top 100 bên phải, **vừa trong khung** (danh sách cuộn bên trong bảng, kể cả khi có thẻ *Đang nghỉ giữa mùa* phía trên), dòng của mình ghim dưới khi không thấy trong phần đang hiện; các trạng thái chưa có hạng (nút *Đấu*), nghỉ giữa mùa, chưa có mùa, đang tải, lỗi ([0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro)).

### Phòng chờ

- Cảnh riêng chiếm cả khung (dưới thanh trên): hàng đầu *Rời phòng*, nhãn loại phòng (*Đấu* / *Phòng của bạn* / *Phòng bạn bè*), luật (*15×15 · 5 quân liên tiếp · 30 giây mỗi lượt*), phòng tự tạo của chủ phòng có *Mã phòng* + *Sao chép mã*; giữa là **hai ghế đối diện** (mình trái, đối thủ phải) với dấu **VS**; dưới là thanh cược và thanh vé (phòng *Đấu*) đặt cạnh nhau; một dòng thông báo; **nút chính lớn** (*Tìm trận* / *Hủy* / *Sẵn sàng* / *Bỏ sẵn sàng*).
- Hộp thoại *Đổi cược* (Một mức / Khoảng), *Chọn vé điểm*, *Đổi mức cược* (chủ phòng tự tạo), xác nhận *Mời ra*; ô *Trận trước* (kết quả, PXC / điểm, *Xem lại*).
- **Đếm ngược 3 giây**: số lớn phủ giữa khung, có hiệu ứng, kèm *Bỏ sẵn sàng*.
- Đủ mọi trạng thái, chữ và quy tắc khóa / vô hiệu + tooltip của [0004](SPEC-0004-caro-matchmaking.md), [0009](SPEC-0009-caro-betting.md#hiển-thị-trong-caro), [0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro), [0011](SPEC-0011-caro-tickets.md#hiển-thị).

### Màn chơi

- **Bố cục:** thanh trên gọn ([Thanh trên](#thanh-trên)); **cột trái** thẻ đối thủ (trên) và thẻ mình (dưới): avatar, tên, quân, **đồng hồ lượt** của người đang tới lượt, nhãn *Mất kết nối* / *Đang kết nối lại…* cạnh tên (D-047), ô giải thích khi đối thủ mất kết nối; **giữa** bàn cờ; **cột phải** danh sách nước đi, *Đầu hàng*, *Thoát trận* (chơi với máy: chỉ *Đầu hàng*) và ghi chú hai nút. Nhãn và thông báo không làm bàn cờ dịch chỗ.
- **Bàn cờ (Phaser):** kích thước bàn theo `rules`; ô, quân X / O theo bản sắc Caro (bàn gỗ, X xanh đậm, O đỏ); máy tính: ô đang trỏ hiện quân mờ của mình; **chạm / bấm một ô trống là đi** (như hiện tại). Nước cuối được tô; chuỗi thắng được tô khi trận kết thúc. Quân hiện theo xác nhận của server (`match.moved`), như hiện tại. Bàn cờ khóa khi không tới lượt, đang mất kết nối, trận đã kết thúc.
- **Đồng hồ lượt:** đếm theo `turn_deadline` và giờ server; còn ≤ 5 giây thì chuyển đỏ và nhấp nháy.
- **Hộp kết quả** phủ giữa bàn cờ: tiêu đề lớn *CHIẾN THẮNG* / *THẤT BẠI* / *HÒA*, lý do, PXC, phần điểm xếp hạng (các phần, vé, chuỗi, *Đang tính điểm…*), ghi chú phòng / đối thủ, nút theo [0005](SPEC-0005-caro-gameplay.md#kết-thúc) (*Về phòng chờ*, *Xem lại trận*, *Về sảnh*, *Chơi trận mới*).
- Hộp xác nhận *Đầu hàng?* / *Thoát trận?*; trạng thái *Đang kết nối…*, trận đã kết thúc đọc qua REST, *Trận đấu không còn diễn ra* — như [0005](SPEC-0005-caro-gameplay.md#mất-kết-nối-kết-nối-lại-restart).

### Phần vẽ bằng Phaser và phần vẽ bằng DOM

| Phaser (canvas) | React (DOM) |
|---|---|
| Bàn cờ, quân, ô trỏ, nước cuối, chuỗi thắng, hiệu ứng trên bàn (màn chơi, xem lại trận) | Mọi thứ còn lại: thanh trên, thanh vé, sảnh, phòng chờ, bảng phủ, cài đặt, hộp thoại, hộp kết quả, thẻ người chơi, đồng hồ lượt, danh sách nước đi, màn chắn toàn màn hình, thông báo xoay ngang |

- Trạng thái trận vẫn ở tầng nghiệp vụ React (hook trận / phòng hiện có); cảnh Phaser chỉ nhận trạng thái bàn để vẽ và báo lại ô được chọn — không tự gửi message, không giữ luật chơi.

### Cài đặt

- Hộp thoại giữa khung, mở từ icon Cài đặt ở **mọi màn**, kể cả trong trận. Màn bên dưới làm mờ nhưng **thanh trên vẫn hiện rõ** như với bảng phủ (icon Cài đặt tô sáng; có lối tắt trạng thái phòng khi đang ở phòng chờ — [Thanh trên](#thanh-trên)). Nút đóng (✕) về màn đã mở nó. Nội dung:
  - **Ngôn ngữ** (*Tiếng Việt / English*, cookie dùng chung — [0002](SPEC-0002-user-preferences.md)).
  - **Về trang chủ Plexo** — thay mục *Plexo Games* của rail cũ; trong trận bị vô hiệu, trỏ / chạm hiện *Đang trong trận, không thể thao tác!* (như hiện tại).
  - **Đăng xuất** — chuyển từ menu tài khoản cũ sang; đang xử lý thì nút quay vòng; xong thì sang trang đăng nhập như hiện tại.
- **Không có chủ đề Sáng / Tối:** Caro chỉ có một giao diện game (nền tối); bỏ qua cookie chủ đề của [0002](SPEC-0002-user-preferences.md) (`plexo-main-ui` vẫn dùng như cũ).
- **Không có tùy chọn toàn màn hình:** toàn màn hình là bắt buộc ([Toàn màn hình bắt buộc](#toàn-màn-hình-bắt-buộc)).

### Hiệu ứng và âm thanh

- Hiệu ứng hình (ngắn, không chặn thao tác, không làm chậm gửi nước đi): nút nhấn lún khi bấm, bảng / hộp thoại hiện mượt, quân đặt xuống, tô nước cuối, tô chuỗi thắng, đếm ngược 3–2–1, đồng hồ lượt sắp hết giờ.
- Không có âm thanh ở spec này (để Backlog).

### Thao tác

- Máy tính bấm chuột, điện thoại / máy tính bảng chạm tay — cho mọi thao tác, kể cả đi quân trên bàn cờ, như Caro hiện tại.
- Không làm điều khiển bằng bàn phím hay hỗ trợ trình đọc màn hình cho bàn cờ canvas.

### Chỗ đặt các phần hiện có

Spec này thay các câu về **chỗ đặt** trong các spec dưới đây; nghiệp vụ, chữ và trạng thái của chúng giữ nguyên. Khi spec này được duyệt, phần chỗ đặt ở cột trái không còn áp dụng. Chữ trong các spec đó chưa sửa ngay; lúc tổng kết phase, `spec-writer` sửa phần vị trí trên màn hình của SPEC-0004, 0006, 0010, 0011 (và 0002 về chủ đề cho Caro) cho khớp và trỏ về spec này.

| Hiện tại | Spec gốc | Giao diện mới |
|---|---|---|
| Rail / top bar / tab bar: *Chơi*, *Lịch sử*, *Xếp hạng*, *Cài đặt*, *Plexo Games* | [0004](SPEC-0004-caro-matchmaking.md#từ-lúc-vào-trận), [0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro) | Icon Lịch sử / Xếp hạng / Cài đặt trên thanh trên; *Chơi* = sảnh; *Về trang chủ Plexo* trong Cài đặt |
| Menu tài khoản (đăng xuất) ở rail / top bar | — (UI) | *Đăng xuất* trong Cài đặt; avatar trên thanh trên chỉ để xem |
| Số dư PXC trên rail / header | [0009](SPEC-0009-caro-betting.md#hiển-thị-trong-caro) | Thanh trên |
| Lối tắt trạng thái phòng trên rail / top bar | [0004](SPEC-0004-caro-matchmaking.md#trong-lúc-chờ-chưa-vào-trận) | Thẻ phòng chờ ở sảnh; chip trên thanh trên ở bảng phủ |
| Khóa điều hướng trong trận (rail / tab bar vô hiệu, *Cài đặt* vẫn dùng) | [0004](SPEC-0004-caro-matchmaking.md#từ-lúc-vào-trận) | Icon Lịch sử / Xếp hạng vô hiệu; *Về trang chủ Plexo* trong Cài đặt vô hiệu; Cài đặt vẫn dùng |
| Thẻ *Vé điểm* ở sảnh | [0011](SPEC-0011-caro-tickets.md#hiển-thị) | Thanh vé dưới thanh trên |
| Thẻ mùa ở sảnh | [0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro) | Huy hiệu mùa nhỏ góc dưới trái sảnh |
| Thẻ *Thống kê của bạn* ở sảnh | [0006](SPEC-0006-caro-history-and-stats.md#thống-kê-cá-nhân) | Cột trái bảng *Lịch sử* |
| *Trận gần đây* ở sảnh (+ *Xem tất cả*) | [0006](SPEC-0006-caro-history-and-stats.md), [0009](SPEC-0009-caro-betting.md#hiển-thị-trong-caro), [0010](SPEC-0010-caro-ranking.md#hiển-thị-trong-caro) | Danh sách trận của bảng *Lịch sử* |
| Hộp *Chơi với bạn bè* nằm trên thẻ ở sảnh (ô mã + *Vào phòng*, *Tạo phòng*) | [0004](SPEC-0004-caro-matchmaking.md#phòng-tự-tạo-tạo-phòng-mời-bạn) | Hộp thoại mở từ nút *Chơi với bạn bè* |
| Thông báo phòng đóng ở sảnh | [0004](SPEC-0004-caro-matchmaking.md) | Thông báo nổi dưới thanh trên |
| Hộp thoại Cài đặt: chủ đề, ngôn ngữ | [0002](SPEC-0002-user-preferences.md) | Hộp Cài đặt mới: ngôn ngữ, *Về trang chủ Plexo*, *Đăng xuất*; bỏ chủ đề |
| Bàn cờ DOM, thẻ thông tin trận (chế độ, mức cược) | [0005](SPEC-0005-caro-gameplay.md), [0009](SPEC-0009-caro-betting.md#hiển-thị-trong-caro) | Bàn cờ Phaser; chip thông tin trận trên thanh trên màn chơi |

## Luồng

Không thêm hay đổi API / event. Giao diện dùng đúng các endpoint / event hiện hành ở [`plexo-caro-game-service`](../contracts/plexo-caro-game-service.md) (`GET /me`, `GET /tickets`, `GET /matches`, `GET /matches/{uuid}`, `GET /ranking/seasons`, `GET /ranking/seasons/{uuid}`, WebSocket `session.ready`, `room.*`, `match.*`, `opponent.*`) và [`plexo-wallet-service`](../contracts/plexo-wallet-service.md) (`GET /wallet/v1/me`).

```mermaid
flowchart LR
  P[Trang chủ Plexo] -->|mở Caro| F[Màn chắn toàn màn hình<br/>phủ lên mọi màn khi chưa toàn màn hình]
  F -->|Bật toàn màn hình| B[Màn khởi động<br/>SPEC-0013]
  B --> S[Sảnh]
  S -->|Đấu / Tạo phòng / Vào phòng| R[Phòng chờ]
  S -->|Chơi với máy| G[Màn chơi]
  R -->|hết đếm ngược| G
  G -->|Về phòng chờ| R
  G -->|Về sảnh| S
  S & R -->|icon| H[Bảng Lịch sử / Xem lại / Xếp hạng]
  H -->|đóng| S
  S & R & G & H -->|icon| C[Cài đặt]
  C -->|Về trang chủ Plexo| P
```

## Ngoài phạm vi

- Đổi nghiệp vụ, chữ, API / event, backend; tính năng mới (chat, xin hòa, người xem, nhiều mức máy…).
- Bố cục dọc cho điện thoại; chế độ ngoại tuyến, thông báo đẩy và các tính năng ứng dụng web khác ngoài việc thêm vào Màn hình chính.
- Điều khiển bằng bàn phím, hỗ trợ trình đọc màn hình cho bàn cờ.
- Âm thanh (hiệu ứng âm thanh, nhạc nền); ảnh / hoạt cảnh nhân vật.
- Chủ đề sáng / tối cho Caro.
- Giao diện `plexo-main-ui` (giữ nguyên); package UI dùng chung (D-013).
- Kiểm tra ví khi vào game, tạo ví / người chơi qua message queue (Backlog, phase sau).

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | REQ-0001 | Bản đầu | |
| 2027-01-01 | REQ-0001 | Sửa theo góp ý duyệt: toàn màn hình bắt buộc, bỏ chủ đề và âm thanh, đăng xuất trong Cài đặt, huy hiệu mùa nhỏ, phân trang và bảng xếp hạng vừa khung | |
| 2027-01-01 | REQ-0001 | Chốt iPhone (Thêm vào Màn hình chính), không tự bật toàn màn hình, chỉ chuột / chạm, sửa chỗ đặt ở spec cũ lúc tổng kết phase | |
| 2027-01-01 | REQ-0001 | Sửa theo góp ý duyệt: ẩn thanh cuộn kèm mờ mép, lối tắt trạng thái phòng phủ cả Cài đặt | 2027-01-01 |
