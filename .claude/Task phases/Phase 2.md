# PHASE 2 — Plexo Coin, giftcode và cải tiến game Caro

> Đặc tả task cho Claude Code. Đọc kèm `.claude/CLAUDE.md`. Khi hai tài liệu mâu thuẫn, **dừng lại và hỏi**.
> Nghiệp vụ sau khi chốt được ghi vào `docs/specs/` (file này chỉ dẫn link), giao diện chốt bằng prototype trong `docs/prototypes/` trước khi code FE.

Trạng thái: **hoàn thành** (2026-12-22) — M1–M6 đã lên dev, kiểm thử toàn hệ thống 176 / 176 ca đạt ([Kiểm thử](Phase%202%20-%20Kiểm%20thử.md)), [Tổng kết](Phase%202%20-%20Tổng%20kết.md). Không nhận mục Backlog nào (Phase 3 xử lý).

---

## 0. Mục tiêu

1. **Plexo Coin** — tiền tệ ảo dùng chung trong hệ sinh thái (cược trong game, sau này mua item ở Marketplace). Chưa có nạp tiền (cần giấy phép kinh doanh, làm sau).
2. **Giftcode** — tạo và nhập giftcode; hiện tại có một loại: tặng Plexo Coin.
3. **Caro**: phòng chờ cho chơi online, cược Plexo Coin, điểm xếp hạng theo mùa + bảng xếp hạng, ghép trận theo điểm và mức cược, layout giao diện riêng của game; cuối phase: item đầu tiên — vé điểm.

Game **Cờ tỷ phú** chuyển sang Phase 3 (quyết định 2026-12-22: lùi tới sau Phase 3, Phase 3 dọn nợ kỹ thuật). [Backlog](Backlog.md) làm ở cuối phase nếu còn thời gian, không thì sang Phase 3.

---

## 1. Repository tạo mới

| Repository | Loại | Vai trò |
|---|---|---|
| `plexo-wallet-service` | BE (Go) | Ví Plexo Coin: số dư, sổ giao dịch, xử lý giftcode tặng coin, API nội bộ giữ / trả / chuyển tiền cược. |
| `plexo-gift-service` | BE (Go) | Giftcode: loại xử lý, tạo code, nhập code (gọi service xử lý tương ứng), ghi lại ai đã nhập. |

Tạo theo quy trình thêm repo ở `CLAUDE.md` mục 3 (bảng repo, `architecture.md`, `docs/repositories/`, hạ tầng: database / user Postgres, placeholder secret, `scripts/setup-stack.sh`, compose `service/`). Việc người dùng tự làm: tạo repo GitHub trong organization `thanhldt-plexo`, repo Docker Hub, chạy lại `setup-stack.sh` trên server.

Không có FE mới: trang ví và nhập giftcode ở `plexo-main-ui`; số dư hiện trên header mọi UI.

---

## 2. Yêu cầu đã chốt

### 2.1 Plexo Coin (`plexo-wallet-service`)

- Số dư không bao giờ âm. Mọi thay đổi số dư là một dòng trong **sổ giao dịch** (không sửa số dư trực tiếp); mỗi thao tác có khóa chống lặp (ví dụ `match_uuid`, `gift_code + user`) để gọi lại không cộng / trừ hai lần.
- Tài khoản mới **không** có sẵn coin; coin chỉ đến từ giftcode (mỗi tài khoản đã có được tặng một code coin khởi đầu).
- Tiền cược đi theo 3 bước: **giữ** tiền của các bên lúc trận bắt đầu → **chuyển** cho người thắng lúc kết thúc → **trả lại** khi hòa. Không thu phí.
- Giao dịch ghi **ứng dụng** phát sinh (`plexo`, `caro`, sau này `marketplace`…) và **loại** (danh sách mở: `gift_redeem`, `bet_*`, sau này mua / bán item, nạp tiền…).
- API cho người dùng: số dư, lịch sử giao dịch. API nội bộ (giữ / chuyển / trả, xử lý giftcode) chỉ cho service khác gọi.
- Số dư hiện trên header mọi FE, mỗi FE trình bày theo bản sắc riêng; **chỉ ở `plexo-main-ui`** bấm vào số dư mới mở trang ví `/wallet` (cùng layout trang chính hiện tại). Layout trang chính bàn lại sau khi xong Cờ tỷ phú.

Chi tiết: [spec 0007](../../docs/specs/0007-plexo-coin-wallet.md).

### 2.2 Giftcode (`plexo-gift-service`)

- Một giftcode gồm **một hoặc nhiều phần quà**, mỗi phần do một **handler** (API của một service) trao, dữ liệu quà của một phần có thể chứa nhiều item: ví dụ PXC (`plexo-wallet-service`), vé điểm Caro (`plexo-caro-game-service`), item game khác. Nhập code → gọi mọi handler liên quan. Phase 2 chỉ có handler tặng PXC nhưng thiết kế phải mở rộng được.
- Handler (địa chỉ gọi, khóa, định dạng dữ liệu quà…) **quản lý trong database**; dữ liệu quà là `jsonb`.
- Số lượt nhập tối đa và ngày hết hạn: tùy chọn. Mỗi người nhập một code **một lần**. Mã code tự sinh hoặc quản trị tự đặt.
- Tạo handler / giftcode: API quản trị dùng `X-Admin-Key`, chưa có màn hình quản trị.
- Nhập code chỉ ở `plexo-main-ui`: **bấm avatar → menu tài khoản → Nhập giftcode** (menu gồm *Nhập giftcode*, *Đăng xuất*; sau thêm tải ảnh đại diện). Nhập xong (kể cả đang trao quà, request khác tới trong lúc đang trao) hiện **`<code> - <title> đã được phát đến bạn!`**. Ghi đầy đủ mỗi lượt nhập (kể cả từng phần quà).
- *(Cập nhật 2026-12-17)* Giftcode có **`title`** (ví dụ *Quà Tết 2027*) thay cho mô tả; **mỗi phần quà có `description`** riêng.
- Chỉ phần quà PXC tạo giao dịch ví; item game / Marketplace không phải giao dịch ví.

Chi tiết: [spec 0008](../../docs/specs/0008-giftcode.md), thiết kế: [Checkpoint 1](Phase%202%20-%20Checkpoint%201.md).

### 2.3 Caro — phòng chờ

**Phòng tự ghép** (từ "Tìm trận"):
- Phòng 2 người: bên trái là mình, bên phải "Đang tìm đối thủ…"; ghép được thì hiện tên đối thủ.
- Cả hai bấm sẵn sàng → đếm ngược 3 giây → vào trận. Kết thúc trận → quay về phòng chờ, chờ sẵn sàng lại hoặc rời phòng.
- Không có chủ phòng, không có kick. Một người rời → người còn lại cũng rời, phòng tự hủy.
- 60 giây sau khi đủ 2 người mà chưa cùng sẵn sàng → phòng giải tán.

**Phòng tự tạo** (từ "Tạo phòng", có mã để chơi với bạn bè):
- Bên phải "Đang chờ đối thủ vào phòng…"; đối thủ vào thì hiện tên; sẵn sàng + đếm ngược 3 giây như trên. Không giới hạn thời gian chờ.
- Chủ phòng rời → phòng hủy; đối thủ rời → phòng vẫn còn.
- Chủ phòng kick được đối thủ; người bị kick vào **danh sách đen** của phòng, không nhập mã vào lại được.

**Trong lúc chờ** (chưa vào trận): dùng được các menu khác của sảnh (lịch sử…); có một **lối tắt nhỏ** cho biết trạng thái phòng (phòng tự ghép: đã tìm được bao lâu; phòng tự tạo: đang chờ đối thủ), bấm vào thì về phòng chờ. Tìm được đối thủ / đối thủ vào phòng → tự chuyển về phòng chờ.

**Từ lúc vào trận**:
- Không vào sảnh / menu khác được; tắt trang rồi mở lại Plexo → Caro thì tự chuyển về trận đang chơi.
- Đồng hồ lượt vẫn chạy khi mất kết nối hay tự thoát trang; hết giờ → thua.
- **Đầu hàng**: thua, quay về phòng chờ. **Thoát trận**: thua, rời phòng chờ về sảnh (áp dụng quy tắc rời phòng ở trên).

**Chơi với máy**: giữ như hiện tại (không phòng chờ, không cược, không điểm).

### 2.4 Caro — cược Plexo Coin

- **Tìm trận**: chọn một mức cược hoặc một phạm vi trong các mức 0, 10, 20, …, 100. Hai người ghép được khi phạm vi giao nhau; mức cược của trận = **mức lớn nhất cả hai chấp nhận** (30–60 gặp 40 → 40; 30–60 gặp 20–50 → 50).
- **Tạo phòng**: chủ phòng nhập mức cược bất kỳ (số nguyên không âm).
- Không chọn được mức cược / phạm vi có mức lớn hơn số dư (có cảnh báo).
- Vào phòng bằng mã khi số dư nhỏ hơn mức cược: **vào được nhưng không bấm sẵn sàng được** (có cảnh báo). Giữa các ván, số dư không còn đủ → cũng không bấm sẵn sàng được.
- Chủ phòng đổi được mức cược khi **chính mình chưa sẵn sàng** (kể cả khi đối thủ đã sẵn sàng); đổi xong thì đối thủ về lại chưa sẵn sàng. Chủ phòng đã bấm sẵn sàng thì không đổi được nữa.
- Hòa → trả lại tiền cược cho cả hai.

### 2.5 Caro — điểm xếp hạng

- Riêng cho Caro (mỗi game một hệ điểm riêng), độc lập với Plexo Coin.
- Chỉ áp dụng cho **phòng tự ghép** (tìm trận); phòng tự tạo chỉ có cược, chơi với máy không có cả hai.
- Mốc mặc định **20 điểm** một trận. Điểm không âm: điểm về 0 thì không trừ nữa (người thắng vẫn được cộng đủ).
- **Chuỗi thắng / thua**: chỉ tính các trận liên tiếp với **đối thủ khác nhau, chưa từng gặp trong mùa**; hiệu ứng chuỗi áp dụng **từ trận thứ 4** của chuỗi: trận thứ k (k ≥ 4) thắng `+20 × (1 + 0,1 × (k − 3))` → +22, +24, +26…, tối đa +40; thua trừ theo cùng công thức. Thắng / thua đối thủ đã gặp: chuỗi giữ nguyên (không tăng, không có hiệu ứng chuỗi, tính theo hệ số hai người). **Thua thì mất chuỗi thắng** (đếm lại từ đầu); tương tự thắng thì mất chuỗi thua.
- **Hệ số giữa hai người**: chưa gặp nhau thì chưa có. A thắng B → có hệ số của A đối với B; A tiếp tục thắng B thì A được cộng ít hơn, B bị trừ ít hơn, hệ số mạnh dần; **5 lần liên tiếp** thì không cộng / trừ nữa. B thắng lại → B được cộng nhiều hơn, A bị trừ nhiều hơn theo hệ số hiện có, rồi hệ số reset và đổi chiều (B đối với A). Công thức (A đã thắng B n lần liên tiếp): A thắng tiếp `A +20 × (1 − 0,2n)`, B trừ đúng chừng đó (n = 5 → 0); B thắng `B +20 × (1 + 0,2n)`, A trừ đúng chừng đó, rồi hệ số đổi chiều với n = 1. Tiền cược vẫn tính bình thường.
- **Theo mùa giải do admin quản lý** *(đổi 2026-12-20, trước là mùa 90 ngày nối tiếp)*: admin tạo mùa gồm tên, ngày bắt đầu / kết thúc; xóa được khi mùa chưa bắt đầu; kết thúc sớm bằng cách sửa ngày kết thúc (≥ hiện tại); giữa các mùa có thể nghỉ — lúc nghỉ trận chỉ tính cược, không tính điểm. Hết mùa: điểm, chuỗi và hệ số hai người về 0. Bảng xếp hạng của mùa: top 100 + hạng của mình; xem lại được các mùa trước.
- **Ghép trận theo cả điểm và mức cược**: chênh điểm cho phép bắt đầu ±100, nới thêm 50 mỗi 10 giây chờ; sau 60 giây bỏ điều kiện điểm (chỉ còn mức cược) để không phải chờ mãi.

### 2.6 Caro — layout riêng

Layout hiện tại giống trang chủ Plexo; mỗi game cần bản sắc giao diện riêng (`architecture.md` mục 14). Đề xuất 2–3 phương án bằng prototype để chọn, **trước** khi vẽ các màn phòng chờ / cược / xếp hạng.

### 2.7 Caro — vé điểm (M6, cuối phase)

- Item đầu tiên của Caro: vé **miễn trừ điểm**, **giảm trừ điểm**, **cộng thêm điểm**, tác động lên điểm xếp hạng (2.5).
- Nhận vé qua giftcode (handler `caro.ticket`, [spec 0008](../../docs/specs/0008-giftcode.md)); cần kho vé của người chơi và giao diện xem / dùng vé.
- Luật chi tiết (nhận từ đâu ngoài giftcode, dùng lúc nào, mấy vé một trận, cộng dồn, hết hạn / hết mùa) chốt khi bắt đầu M6. M5 thiết kế cách tính điểm có chỗ để vé điều chỉnh điểm, không phải sửa công thức sau này.
- Làm sau M5; nếu Phase 2 đã dài thì chuyển sang Phase 3.

---

## 3. Thứ tự triển khai & checkpoint

Mỗi mốc: spec (`docs/specs/`) → prototype (`docs/prototypes/`, nếu có UI) → **người dùng duyệt** → code → kiểm tra → cập nhật tài liệu.

| Mốc | Nội dung | Spec dự kiến |
|---|---|---|
| M1 | Plexo Coin + giftcode: 2 service mới, màn nhập giftcode, số dư trên header, lịch sử giao dịch | `0007` Plexo Coin và ví, `0008` Giftcode |
| M2 | Layout riêng cho Caro (chỉ prototype, chọn phương án) — **đã chọn phương án C · Đấu trường** (2026-12-17), prototype 0002, 0004–0006 đã chốt (2026-12-17) | — (prototype) |
| M3 | Phòng chờ Caro — thiết kế đã duyệt (2026-12-17); BE, FE caro-ui, hộp thoại Cài đặt plexo-main-ui xong (2026-12-18) — **xong** | sửa `0004`, `0005`, `0006` |
| M4 | Cược trong Caro — thiết kế đã duyệt (2026-12-18); BE, FE caro-ui xong, test local (2026-12-18) — **xong**, đã lên dev | [`0009`](../../docs/specs/0009-caro-betting.md), sửa `0007` |
| M5 | Điểm xếp hạng theo mùa, bảng xếp hạng, ghép trận theo điểm (chừa chỗ cho vé điều chỉnh điểm) — code xong (2026-12-19, local) — **xong**, đã lên dev | [`0010`](../../docs/specs/0010-caro-ranking.md) |
| M6 | Vé điểm Caro (−50% / −100% / +50% / +100%), handler giftcode `caro.ticket` — xong, test local (2026-12-20) — **xong**, đã lên dev cùng M4–M5 | [`0011`](../../docs/specs/0011-caro-tickets.md) |
| — | [Backlog](Backlog.md) — không làm mục nào trong Phase 2, chuyển sang Phase 3 | — |

**Checkpoint 1 — thiết kế M1** ([đã duyệt](Phase%202%20-%20Checkpoint%201.md) 2026-12-16): spec `0007`, `0008`; thiết kế 2 service (bảng dữ liệu, API công khai / nội bộ, cách service gọi nhau và xác thực nội bộ, khóa chống lặp); prototype màn nhập giftcode và số dư.

**M1 — tiến độ** (2026-12-17): BE `plexo-wallet-service`, `plexo-gift-service` (cùng `plexo-common-go` v0.1.1) và hạ tầng (compose, config mẫu, DB / secret) đã xong. FE: `plexo-main-ui` — số dư trên header, menu avatar (*Nhập giftcode*, *Đăng xuất*; màn hẹp gom ngôn ngữ / giao diện vào nút cài đặt), hộp thoại nhập giftcode, trang `/wallet`; `plexo-caro-game-ui` — số dư trên header (chỉ xem). Biến FE mới: `NEXT_PUBLIC_WALLET_API_URL` (2 UI), `NEXT_PUBLIC_GIFT_API_URL` (main-ui) — GitHub Variables `DEV_` / `PROD_`.
- *(Quyết định 2026-12-17)* Thống nhất cách liên kết User trong DB: `accounts` của wallet đổi sang `uuid` riêng + `user_uuid` unique như `players` của caro; `transactions` / `bet_entries` tham chiếu `account_uuid` (sửa thẳng migration khởi tạo vì wallet chưa deploy); kết quả chia tiền chuyển từ `bets.payouts` (jsonb theo `user_uuid`) sang cột `bet_entries.payout`. Quy ước ghi ở [`architecture.md` mục 11](../../docs/architecture.md#11-dữ-liệu).

**M2 — kết quả** (2026-12-17): vẽ 3 phương án (A · Vở ô ly, B · Arcade neon, C · Đấu trường), mỗi phương án 4 màn, đủ sáng / tối và mobile.
- *(Quyết định 2026-12-17)* Chọn **C · Đấu trường**. Lý do: caro là game tư duy, người chơi nhìn bàn cờ lâu nên bàn cờ phải dễ đọc và ít thứ tranh chú ý; ô bấm trên mobile rộng; bố cục (rail trái, thanh người chơi + đồng hồ kẹp trên / dưới bàn cờ, cột phải) có sẵn chỗ cho phòng chờ, cược, xếp hạng (M3–M5); công code thấp nhất. B (Arcade neon) không hợp game tư duy nhưng được giữ ở [`docs/prototypes/_ideas/`](../../docs/prototypes/_ideas/arcade-neon.html) cho một game hành động sau này.
- Áp C vào prototype [0004 sảnh](../../docs/prototypes/0004-caro-matchmaking/lobby.html), [0005 màn chơi](../../docs/prototypes/0005-caro-gameplay/play.html), [0006 lịch sử / xem lại](../../docs/prototypes/0006-caro-history-and-stats/history.html), giữ đủ trạng thái của Phase 1; bản sắc (màu, bàn gỗ, quân) ở `docs/prototypes/_shared/caro-theme.js`. Thành phần mới so với UI hiện tại, cần kiểm tra dữ liệu khi code: **bảng nước đi** (ký hiệu cột A–O, hàng 1–15) ở màn chơi và xem lại; **xem trước bàn cờ** của trận dở và **trận gần đây** ở sảnh; ngôn ngữ / giao diện, số dư, tài khoản chuyển xuống cuối rail (màn hẹp: nút cài đặt trên top bar).
- *(Góp ý 2026-12-17)* Rail Caro: tên người dùng và số dư lên đầu rail; cuối rail là *Cài đặt* rồi *Plexo Games* (thay *Plexo*). *Cài đặt* mở hộp thoại (*Chủ đề*, *Ngôn ngữ*; sau này *Âm thanh*…). Màn chơi: bảng nước đi chiều cao cố định, cuộn dọc, luôn thấy nước mới nhất; bàn cờ có trục cột A–O, hàng 1–15. `plexo-main-ui`: menu avatar thêm *Cài đặt* mở cùng hộp thoại, bỏ nút ngôn ngữ / giao diện khỏi header sau đăng nhập ([spec 0002](../../docs/specs/0002-user-preferences.md), [prototype 0002](../../docs/prototypes/0002-user-preferences/settings.html); prototype 0007 / 0008 sửa header theo).
- *(Duyệt 2026-12-17)* Chốt prototype 0002, 0004–0006 (cùng header 0007 / 0008). Trang công khai (đăng nhập, đăng ký) giữ nút ngôn ngữ / chủ đề trên header vì chưa có avatar. FE (`plexo-caro-game-ui` layout mới, `plexo-main-ui` hộp thoại Cài đặt) code cùng M3.

**M3 — thiết kế** (2026-12-17): [spec 0004](../../docs/specs/0004-caro-matchmaking.md) viết lại thành *vào trận và phòng chờ*, [spec 0005](../../docs/specs/0005-caro-gameplay.md) thêm thoát trận; prototype [phòng chờ](../../docs/prototypes/0004-caro-matchmaking/room.html), sảnh (lối tắt, lỗi vào phòng, thông báo phòng đóng), màn chơi (khóa điều hướng, đầu hàng / thoát trận, về phòng chờ).
- *(Quyết định 2026-12-17)* Mất kết nối khi đang ở phòng chờ: giữ phòng **30 giây** rồi tự rời. Hạn 60 giây của phòng tự ghép áp lại **sau mỗi trận**. Đang ở phòng chờ thì **không chơi với máy** được (phải rời phòng; cũng không tìm / tạo / vào phòng khác — `PLAYER_IN_ROOM`). Hết trận: hộp kết quả có **Về phòng chờ**.
- *(Góp ý 2026-12-17)* Nút / mục điều hướng không dùng được (đang ở phòng chờ, đang trong trận): vô hiệu + tooltip khi hover, không hiện biểu tượng khóa. Lịch sử và hộp kết quả: *Chiến thắng*, *Thất bại (thoát trận)* cho người thoát, *Thất bại* cho các trường hợp thua khác, *Hòa* — nên thoát trận cần lý do kết thúc riêng `left` (thêm vào ràng buộc `end_reason`, migration mới — **đã đồng ý** 2026-12-17). Hộp kết quả cũng *Chiến thắng / Thất bại*; lý do theo góc nhìn: thắng *Có 5 quân liên tiếp.* / *Đối thủ đầu hàng.* (cả khi đối thủ hết giờ, mất kết nối) / *Đối thủ đã thoát trận.*; thua *Đối thủ đã đủ 5 quân liên tiếp.* / *Bạn đã đầu hàng.*
- *(Đề xuất trong lúc làm, đã đồng ý)* Có trận chưa kết thúc (kể cả với máy) thì FE tự chuyển về màn chơi, nên bỏ thẻ *trận dở* ở sảnh. Đang ở phòng chờ cũng không tìm / tạo / vào phòng khác. Phòng chờ chỉ ở Redis; bỏ `game.room_ttl`, thêm `ready_timeout` (60s), `ready_countdown` (3s), `room_disconnect_grace` (30s).

- **M3 — BE** (2026-12-17, `plexo-caro-game-service`): thay hàng chờ / phòng mã bằng `RoomService` (phòng chờ trong Redis, hẹn giờ sẵn sàng 60s / đếm ngược 3s / giữ ghế 30s), message `room.find|create|join|ready|kick|leave|sync`, `room.state`, `room.closed`, `match.leave`; `session.ready` thêm `room`. Migration `20261217000001_add_end_reason_left`. Config `game`: bỏ `room_ttl`, thêm `ready_timeout`, `ready_countdown`, `room_disconnect_grace`. Test: unit (`room_test.go`) + E2E WebSocket trên stack local với 2 tài khoản test (ghép, sẵn sàng, đếm ngược, đầu hàng, thoát trận, tạo / vào / kick / chặn, mất kết nối 30s).
- **M3 — FE caro-ui** (2026-12-18, `plexo-caro-game-ui`): layout Đấu trường (theme Caro, rail / top bar / tab bar, menu tài khoản, hộp thoại Cài đặt thay nút trên header, Plexo Games), `RoomProvider` (trạng thái phòng / trận, tự điều hướng, khóa điều hướng khi trong trận), màn `/room`, sảnh mới (thẻ phòng chờ, nút khóa có tooltip, lỗi vào phòng dưới ô mã, thông báo phòng đóng, trận gần đây), màn chơi (bàn gỗ có trục, danh sách nước, xác nhận đầu hàng / thoát trận, hộp kết quả phủ bàn cờ), lịch sử / xem lại theo nhãn mới. Test trên stack local: trình duyệt (`an_nguyen_m1`) + client WebSocket tự động (`m1_tester`): tìm trận, sẵn sàng, đếm ngược, thua 5 quân, về phòng chờ, thoát trận, đối thủ thoát trận, phòng tự tạo + mời ra + chặn vào lại, mã sai, chơi với máy trên mobile, chủ đề sáng.
  - *(Điều chỉnh 2026-12-18)* Nhãn lối tắt trên rail khi phòng tự tạo chờ đối thủ: "Chờ đối thủ" (bản "Đang chờ đối thủ" bị cắt cạnh mã phòng); prototype sảnh sửa theo. Rời phòng chờ vì phòng đóng khi đang ở màn chơi: chỉ hộp kết quả báo, sảnh không báo lại.
  - *(Quyết định 2026-12-18)* Cấu hình kéo theo giữa service và UI: server là nguồn duy nhất — `session.ready` thêm `rules` (board_size, win_length, turn / ready / disconnect-grace tính bằng giây), ghế `room.state` thêm `offline_since`; FE bỏ hằng số thời lượng, chữ nhận tham số. Không cho FE gửi thông số xuống BE (client sửa được message, hai người có thể gửi khác nhau, hẹn giờ phải chạy khi không có FE). Cấu hình chỉ service dùng (`block_both_ends`, `state_ttl`, `ready_countdown`) vẫn ở config.
- **M3 — FE main-ui** (2026-12-18, `plexo-main-ui`): menu avatar thêm *Cài đặt* mở hộp thoại Cài đặt (*Chủ đề*, *Ngôn ngữ*, áp dụng ngay) theo [prototype 0002](../../docs/prototypes/0002-user-preferences/settings.html); header sau đăng nhập bỏ nút ngôn ngữ / chủ đề (trang công khai giữ); nhãn *Giao diện* → *Chủ đề*. Test trên stack local (trình duyệt, `an_nguyen_m1`): mở từ menu, đổi Sáng + English áp dụng ngay và Caro đọc cùng lựa chọn, Esc / nút đóng, màn hẹp.

**M4 — thiết kế** (2026-12-18): [spec 0009](../../docs/specs/0009-caro-betting.md) — mức cược của phòng, khoảng cược khi tìm trận (`stake_levels` gửi trong `rules`), `room.stake` cho chủ phòng, kiểm tra số dư khi tìm trận / sẵn sàng, giữ tiền lúc hết đếm ngược (lỗi → phòng về chờ sẵn sàng), chia tiền lúc kết thúc, hiển thị số PXC được / mất.
- *(Quyết định 2026-12-18)* Server tự chặn mức cược lớn hơn số dư: `plexo-wallet-service` thêm **API nội bộ đọc số dư** nhiều User; Caro kiểm tra **chỉ khi thao tác** — bấm tìm trận (`stake_max`) và bấm sẵn sàng (mức cược của phòng). FE không khóa mức theo số dư; chọn mức / tạo phòng / đổi mức không so số dư, server từ chối thì báo *Số dư không đủ*.
- *(Quyết định 2026-12-18)* Trường *Chế độ* trong chi tiết giao dịch: *Online · Tự ghép* / *Online · Phòng riêng* (`en`: *Online · Auto match* / *Online · Private room*).
- *(Quyết định 2026-12-18)* Bảng `matches` thêm `stake`, `room_kind` (`matched` / `custom`, M5 dùng để chỉ tính điểm phòng tự ghép), `bet_status` (`none` / `held` / `settled` / `cancelled`); job định kỳ chia lại tiền cho trận đã kết thúc mà chia lỗi (migration mới).
- *(Đồng ý 2026-12-18)* Mức cược của phòng giữ qua các ván; muốn đổi khoảng khi đang tìm thì rời phòng tìm lại; FE nhớ khoảng cược lần trước; chi tiết giao dịch ví không có trường kết quả theo từng người (chi tiết dùng chung cả ván) — xem qua link trận.
- Prototype (2026-12-18, **đã duyệt** cùng spec): phần cược vẽ trên màn có sẵn — [sảnh](../../docs/prototypes/0004-caro-matchmaking/lobby.html) (hộp thoại *Tìm trận*), [phòng chờ](../../docs/prototypes/0004-caro-matchmaking/room.html), [màn chơi](../../docs/prototypes/0005-caro-gameplay/play.html), [lịch sử](../../docs/prototypes/0006-caro-history-and-stats/history.html) / [xem lại](../../docs/prototypes/0006-caro-history-and-stats/replay.html); danh sách trạng thái ở `docs/prototypes/README.md`.
- Hạ tầng khi code: khóa nội bộ Caro → ví (placeholder mới trong `scripts/placeholders.reqvar`, `internal.api_keys` của ví, cấu hình `wallet` của Caro) → cần chạy lại `setup-stack.sh` trên server trước khi push.
- *(Góp ý 2026-12-18)* Bỏ trạng thái prototype "hết đếm ngược nhưng số dư không đủ" vì số dư đã kiểm tra khi sẵn sàng; spec giữ trường hợp này làm chốt chặn phòng hờ.

- **M4 — code** (2026-12-18):
  - `plexo-common-go` (chưa tag, cần **v0.1.2**): `walletdto.BalancesRequest` / `BalancesResponse`, `clients/wallet.Client.Balances`.
  - `plexo-wallet-service`: `POST /wallet/internal/v1/balances` (User chưa có ví → 0, không tạo ví).
  - `plexo-caro-game-service`: mức cược trong phòng (`room.find {stake_min, stake_max}`, `room.create {stake}`, `room.stake`), ghép theo khoảng giao nhau (`OldestSearching` nhận điều kiện — M5 thêm điểm), kiểm tra số dư khi tìm / sẵn sàng, giữ cược khi hết đếm ngược (lỗi → về `ready_check` + `error` không `reply_to` cho người thiếu tiền / cả hai khi ví lỗi; giữ xong mà tạo trận lỗi → hủy cược), chia cược khi kết thúc (trước khi báo `match.ended`), job `BetSettler` chia lại. Migration `20261218000001_add_match_bets` (`stake`, `room_kind`, `bet_status`, index một phần cho `held`). Config: `services.wallet`, `game.stake_levels`, `game.bet_settle_interval`.
  - `plexo-caro-game-ui`: hộp thoại *Tìm trận* (một mức / khoảng, nhớ lựa chọn), thanh mức cược + hộp *Đổi mức cược* ở phòng chờ, báo số dư không đủ / giữ tiền lỗi / chủ phòng đổi mức, thẻ thông tin + hộp kết quả ở màn chơi, số PXC ở trận gần đây / lịch sử / xem lại, đọc lại số dư khi trận bắt đầu / kết thúc.
  - Hạ tầng: placeholder `shared.service.internal.caro.wallet.api_key`, `internal.api_keys.caro` (wallet), `services.wallet` (caro) trong file mẫu dev / prod / local.
  - Test: unit (`bet_test.go` — khoảng cược, số dư, đổi mức, giữ / chia / hòa, giữ lỗi, hủy khi tạo trận lỗi, job chia lại; wallet `TestWalletTransactions` thêm Balances) + E2E WebSocket trên stack local (`an_nguyen_m1`, `m1_tester`, `m1_browser`): tự ghép 20–50 gặp 30–40 → cược 40, giữ / chia đúng số dư; phòng tự tạo (tạo không kiểm tra số dư, khách thiếu tiền không sẵn sàng được, đổi mức → khách về chưa sẵn sàng, `ROOM_NOT_HOST`, `ROOM_HOST_READY`); tìm trận vượt số dư; ví tắt lúc giữ → cả hai `WALLET_UNAVAILABLE`, phòng về chờ sẵn sàng; ví tắt lúc chia → `held`, bật lại thì job chia xong (`settled`); chi tiết giao dịch ví (chế độ, link trận). Trình duyệt: hộp thoại Tìm trận, phòng chờ, số dư header giảm khi bắt đầu / tăng khi thắng, hộp kết quả +50 PXC, lịch sử, xem lại, đổi mức cược (kiểm tra số không hợp lệ), sẵn sàng khi thiếu tiền.

**M5 — thiết kế** (2026-12-19, đã duyệt "Duyệt, code đi"): [spec 0010](../../docs/specs/0010-caro-ranking.md) — mùa 90 ngày từ `ranking.season_start`, chuỗi thắng / thua, hệ số hai người, công thức điểm (cộng phần hai người và phần chuỗi, tối đa 40, bước điều chỉnh cho vé M6, không âm), ghép theo điểm (ngưỡng nới theo thời gian chờ, thử ghép định kỳ), bảng xếp hạng (top 100 + hạng của mình, các mùa trước); prototype [bảng xếp hạng](../../docs/prototypes/0010-caro-ranking/leaderboard.html) và phần điểm trên sảnh / phòng chờ / màn chơi / lịch sử / xem lại, mục *Xếp hạng* trên rail.
- *(Chốt luật 2026-12-19)* Chuỗi W/L và hệ số hai người là **hai tiêu chí độc lập**. Thắng → mất chuỗi thua, thua → mất chuỗi thắng (mọi trận, kể cả trận 0 điểm). Chuỗi thắng chỉ tăng khi thắng người **chưa gặp trong mùa** hoặc người **đang dẫn mình** (≥ 1 trận); chuỗi thua chỉ tăng khi thua người chưa gặp hoặc thua người **mình đang dẫn**; còn lại chuỗi giữ nguyên. Phần chuỗi `0,1 × (k − 3)` chỉ áp khi chuỗi **vừa tăng** lên k ≥ 4. Thắng ngược: phần hai người `+0,2n` **cộng** với phần chuỗi (không nhân). Phía người thua đối xứng với phía người thắng. Hòa: 0 điểm, không đổi chuỗi / hệ số, vẫn tính là đã gặp. Trận tính vào mùa lúc bắt đầu. Bằng điểm → ai đạt điểm đó trước đứng trên; bảng chỉ gồm người đã chơi ≥ 1 trận xếp hạng trong mùa.
- Thiết kế dữ liệu (`plexo-caro-game-service`, migration mới — đã duyệt):
  - `matches.season` (số mùa chốt lúc trận bắt đầu; `null` = không xếp hạng: phòng tự tạo, máy, trước khi có mùa).
  - `season_players` (`season`, `player_uuid`, `points`, `win_streak`, `loss_streak`, `wins`, `losses`, `draws`, `points_changed_at`) — khóa (`season`, `player_uuid`), index (`season`, `points` giảm dần, `points_changed_at`) cho bảng xếp hạng / hạng của mình.
  - `season_pairs` (`season`, `player_a_uuid` < `player_b_uuid`, `leader_uuid` (null = chưa ai dẫn), `lead` 0–5) — có dòng = đã gặp.
  - `match_ratings` (`match_uuid`, `player_uuid`, `season`, `delta`, `points_after`, `base`, `pair`, `streak`, `adjust`, `floor`, `win_streak_after`, `loss_streak_after`) — hiển thị ở hộp kết quả / lịch sử / xem lại; `adjust` để M6 ghi phần vé.
  - Tính điểm trong **cùng giao dịch DB** với lúc lưu kết quả trận (khóa 2 dòng `season_players` + dòng `season_pairs` theo thứ tự cố định) → không cộng hai lần, không lệch khi service restart.
  - Ghép theo điểm: ghế phòng đang tìm lưu điểm lúc bấm tìm; job thử ghép định kỳ (`ranking.match_sweep_interval`, đề xuất 2 giây) dùng lại `OldestSearching` với điều kiện mới.
  - Config mới `ranking`: ~~`season_start`, `season_length`~~ (sau chuyển sang `app_settings`, xem *M5 — code*), `window_start` (100), `window_step` (50), `window_step_interval` (10s), `window_open_after` (60s), `match_sweep_interval` (2s). Không có secret / placeholder mới.
  - REST mới `GET /ranking/seasons`, `GET /ranking/seasons/{number}`; `/me`, `/matches`, `match.ended`, `room.state`, `session.ready.rules` thêm trường (spec mục 4). Không đổi service khác.

- **M5 — code** (2026-12-19):
  - `plexo-caro-game-service`: gói `internal/ranking` (luật thuần: `Win` tính điểm / chuỗi / hệ số, `Seasons`, `Window`); migration `20261219000001_add_ranking` (`matches.season`, `season_players`, `season_pairs`, `match_ratings`); tính điểm trong transaction lưu trận (callback `RateFunc` qua `CreateWithMoves`, khóa `season_players` theo thứ tự + `season_pairs`); `match.ended.rating` theo từng người; ghép theo điểm khi `room.find` + job `RoomMatcher` (gộp hai phòng đang tìm); REST `/ranking/seasons[/{number}]`, `/me.ranking`, `rating` ở `/matches`. Config `ranking.*`.
  - Thay đổi lúc code (đã ghi vào spec): `rating.parts` thêm `cap` (phần cắt để không quá 40 — để các phần luôn cộng lại bằng `delta`); `rules.ranking.season_start` (FE đếm ngược *Mùa 1 bắt đầu sau …*, vì `/me.ranking` là `null` trước khi có mùa). Bỏ ý "ghế lưu điểm lúc bấm tìm": điểm đọc từ DB lúc tìm / lúc job ghép, ghế chỉ mang `points` để hiển thị.
  - `plexo-caro-game-ui`: trang `/ranking` (chọn mùa, thẻ của mình, top 100, dòng của mình ghim dưới, chưa có hạng / chưa có mùa, tải, lỗi), mục *Xếp hạng* trên rail / tab bar, thẻ mùa ở sảnh, điểm hai người + khoảng điểm đang tìm ở phòng chờ, `RatingBreakdown` ở hộp kết quả, số điểm ở trận gần đây / lịch sử / xem lại; i18n vi / en. Nhãn xem lại đổi thành *+22 điểm (Mùa 1 · 342 điểm sau trận)* (prototype ghi "còn 342 điểm" dễ hiểu nhầm); đã sửa prototype.
  - Hạ tầng: khối `ranking` (ngưỡng ghép, chu kỳ job) trong `config.json.{dev,prod}.example` của caro; không có placeholder / secret mới.
  - *(Quyết định 2026-12-19)* Mốc / độ dài mùa bỏ khỏi config (đổi sau khi có mùa sẽ lệch số mùa của dữ liệu) → bảng **`app_settings`** (key–value jsonb, dành cho mọi cấu hình "cứng" về sau; quy ước ghi ở `architecture.md` mục 11). Migration `20261219000002_add_app_settings` ghi `ranking.seasons` = mùa 1 bắt đầu 00:00 giờ Việt Nam ngày chạy migration, 90 ngày → dev có mùa từ lúc deploy dev, prod từ lúc deploy prod.
  - Test (bản đầu, trước khi đổi sang mùa do admin quản lý): unit `internal/ranking` (8 ca `Win`, điều chỉnh, mùa, ngưỡng), service (`rating_test.go`: thắng liên tiếp +20/+16/+12, thắng ngược +32/−32, mốc không âm, trận phòng tự tạo không tính, mùa chốt lúc bắt đầu, hòa giữ chuỗi; `room_test.go`: ngưỡng 100 → 150 sau 10 giây, bỏ điều kiện sau 60 giây, job ghép gộp phòng không gửi `room.closed`, khoảng cược không giao). E2E WebSocket trên stack local: 4 trận `m1_tester` – `m1_browser` cho đúng điểm / các phần / chuỗi, `/me.ranking`, `/ranking/seasons`, bảng xếp hạng + `me`, mùa 9 → `SEASON_NOT_FOUND`, `rating` ở lịch sử / chi tiết; chênh 484 điểm → ghép sau ~60 giây qua job. FE: typecheck / lint / format / build; SSR sảnh hiện thẻ mùa. Chưa xem trực quan trên trình duyệt (cần đăng nhập trong pane).
- **M5 — mùa giải do admin quản lý** (2026-12-20, đã duyệt "Duyệt, làm đi"): mùa 90 ngày nối tiếp khó kiểm soát việc phát quà / hoạt động theo mùa → admin tạo mùa (tên, bắt đầu, kết thúc), có thể nghỉ giữa mùa. Luật: [spec 0010](../../docs/specs/0010-caro-ranking.md) mục *Mùa*.
  - Luật: không hai mùa trùng thời gian (nối liền / có khoảng nghỉ đều được); tạo với lúc bắt đầu ở tương lai; chưa bắt đầu → sửa mọi field, xóa được; đang diễn ra → sửa tên và lúc kết thúc ≥ hiện tại (kết thúc sớm / kéo dài; trễ ≤ 1 phút = kết thúc ngay); đã kết thúc → chỉ tên. Trận thuộc mùa đang diễn ra lúc bắt đầu; nghỉ giữa mùa → chỉ tính cược, không ghép theo điểm, phòng chờ không hiện điểm. Danh sách mùa xem được chỉ lấy từ bảng `seasons`, mùa đã bắt đầu.
  - `plexo-caro-game-service`: bảng `seasons` (`uuid` v7, `name`, `starts_at`, `ends_at`, ràng buộc `EXCLUDE … tstzrange &&`); `season int` → `season_uuid` ở `matches`, `season_players`, `season_pairs`, `match_ratings`. **Migration**: chưa lên môi trường nào (M4–M6 deploy cùng lúc sau M6) nên sửa thẳng `20261219000001_add_ranking`, **xóa** `20261219000002_add_app_settings` và code `app_settings` (quy ước *cấu hình cứng* vẫn giữ ở `architecture.md`, hiện chưa dùng); `20261218000001_add_match_bets` (M4) giữ nguyên. `SeasonService` giữ danh sách mùa trong bộ nhớ (đọc lúc khởi động, sau mỗi lần ghi); API quản trị `GET/POST /ranking/admin/seasons`, `PATCH/DELETE /ranking/admin/seasons/{uuid}` (`X-Admin-Key`); player: `GET /ranking/seasons/{uuid}`, `/me.next_season`, `rating.season {uuid, name}`, ghế `points` không có lúc nghỉ; bỏ `rules.ranking.season_start`, `ranking.Seasons`. Lỗi mới `SEASON_OVERLAP`, `SEASON_STARTED`, `SEASON_ENDED`, `SEASON_START_IN_PAST`, `SEASON_END_IN_PAST`, `SEASON_INVALID_RANGE`, `SEASON_NAME_INVALID`.
  - Hạ tầng: placeholder mới `private.service.plexo-caro-game-service.auth.admin_api_key` (`gen`) + `auth.admin_api_key` trong file mẫu caro dev / prod / local → khi deploy dev phải chạy lại `setup-stack.sh dev`. Sửa thụt lề khối `game` trong file mẫu.
  - Prototype (đã chốt 2026-12-20, "Chốt, làm FE"): tên mùa thay số mùa (sảnh, hộp kết quả, xem lại, bảng xếp hạng); bảng xếp hạng thêm *nghỉ giữa mùa* (có / chưa có lịch mùa sau) và *chưa có mùa · chưa có lịch*; sảnh thêm thẻ *nghỉ giữa mùa* / *chưa có lịch*; phòng chờ thêm *đang tìm lúc nghỉ* (không hiện điểm). Sửa luôn dữ liệu giả bảng *mùa trước* (điểm đang tăng dần).
  - Test: unit `season_test.go` (tạo: quá khứ / sai thứ tự / trùng / tên trống / nối liền / có nghỉ; `At` / `Next` / `Started` / `All`; đang diễn ra: đổi bắt đầu, kết thúc quá khứ, kết thúc ngay, đã kết thúc chỉ đổi tên; kéo dài chạm mùa sau; xóa), `rating_test.go` (mùa theo uuid + tên, trận lúc nghỉ không tính), `room_test.go` (lúc nghỉ ghép không xét điểm), `dto` (ghế không điểm). E2E trên stack local (đã rollback 2 migration M5 cũ rồi chạy migration mới): API quản trị 403 khi thiếu khóa, tạo / trùng / quá khứ / sai thứ tự / tên trống, ràng buộc DB chặn chèn trùng; trận khi mùa vừa bắt đầu → `rating` mang tên mùa, lịch sử có tên mùa; đổi tên mùa đã kết thúc → mọi nơi hiện tên mới; kết thúc ngay → `/me.ranking` null, `next_season`, danh sách mùa có mùa vừa xong, trận lúc nghỉ `rating` null và ghế không có điểm; xóa mùa sắp tới; xóa / đổi ngày mùa đã bắt đầu bị chặn. 
  - `plexo-caro-game-ui`: kiểu `Season {uuid, name, starts_at, ends_at, current}`, `Rating.season {uuid, name}`, `MyRanking.season`, `Me.next_season`; bỏ `rules.ranking.season_start`. Trang `/ranking` (server lấy `next_season` từ `/me`): chọn mùa theo tên / uuid, thẻ *Đang nghỉ giữa mùa* (có / chưa có lịch) khi không có mùa nào đang diễn ra, chưa có mùa → đếm ngược mùa đầu / *Chưa có mùa giải*. Sảnh: `SeasonCard` tên mùa; không có mùa đang diễn ra → đọc `GET /ranking/seasons` để phân biệt nghỉ giữa mùa (thẻ link *Xếp hạng · nghỉ giữa mùa*) với chưa có mùa nào. Phòng chờ: hiện điểm / khoảng điểm khi ghế có `points`, lúc nghỉ *Đang nghỉ giữa mùa · trận không tính điểm*. Hộp kết quả / xem lại dùng tên mùa. i18n vi / en. Typecheck / lint / format / build qua.

**M6 — vé điểm** (2026-12-20, prototype đã chốt "Chốt, code đi"): [spec 0011](../../docs/specs/0011-caro-tickets.md).
  - Luật chốt với người dùng: 4 loại vé −50%, −100% (thua), +50%, +100% (thắng); chọn trước khi tìm trận (hộp thoại *Tìm trận*, đổi được trong phòng chờ khi chưa sẵn sàng); 1 vé / trận; chỉ trừ vé khi có tác dụng (tính điểm có / không vé, khác nhau mới trừ); không hết hạn; sau trận về phòng chờ giữ vé đã chọn, mỗi lần sẵn sàng kiểm tra lại kho (`TICKET_NOT_AVAILABLE`).
  - Kho vé là bảng riêng của Caro (`player_tickets`, `ticket_grants`); kho đồ chung chỉ làm khi có game cần inventory thật sự (ý người dùng).
  - Hạ tầng: API nội bộ caro (`internal_http`, local 8103), khóa `shared.service.internal.gift.caro.api_key`, handler `caro.ticket` trong `seed.handlers` của gift-service.
  - Prototype (đã chốt): sảnh (`tickets-empty`, `find-ticket`, `find-ticket-empty`), phòng chờ (thanh vé ở mọi trạng thái tự ghép, `ticket-unavailable`, `ticket-picker`), màn chơi (`result-loss-ticket`, `result-win-ticket`).
  - `plexo-caro-game-service`: migration `20261220000001_add_tickets` (`player_tickets`, `ticket_grants` unique `part_uuid`+`user_uuid`, `match_ratings.ticket`); server API nội bộ `internal_http` (8080 / local 8103) `POST /caro-game/internal/v1/gift-parts/ticket` (`X-Internal-Key`, bên gọi `gift`): kiểm tra payload (0–100, tổng > 0, không khóa lạ → 422), tạo Player nếu thiếu, cộng vé idempotent; `GET /tickets`; WebSocket `room.find.ticket`, `room.ticket`, `room.state.ticket` (chỉ chính chủ, phòng tự ghép); kiểm tra kho khi tìm / đổi / mỗi lần sẵn sàng; tính điểm hai lần (không vé / có vé qua `Adjuster`), khác nhau mới trừ vé trong cùng transaction, `rating.ticket`. Lỗi mới `TICKET_INVALID` (422), `TICKET_NOT_AVAILABLE`, `TICKET_NOT_ALLOWED`, `ROOM_SELF_READY` (409). `EXPOSE 8000 8080`.
  - `plexo-gift-service`: seed handler `caro.ticket` trong file mẫu config (local / dev / prod), schema mỗi loại 1–100.
  - Hạ tầng: placeholder mới `shared.service.internal.gift.caro.api_key` (`gen`); file mẫu caro dev / prod thêm `internal_http`, `internal.api_keys.gift` → khi deploy dev phải chạy lại `setup-stack.sh dev`.
  - Test: unit `rating_test.go` (vé chỉ trừ khi có tác dụng: thắng với +50% → +30, trừ vé; thua với −50% → −14, trừ vé; thua khi đang 0 điểm với −100% (sàn điểm đã chặn) và thắng với −100% → không trừ; kho hết vé lúc ghi → như không vé; `ticketAdjuster`: từng loại, vé sai vai không tác dụng), `room_test.go` (giữ vé qua các trận, kiểm tra khi sẵn sàng, đổi vé khi đã sẵn sàng → `ROOM_SELF_READY`, phòng tự tạo → `TICKET_NOT_ALLOWED`), `dto` (vé chỉ gửi cho chính chủ). E2E local: giftcode `caro.ticket` + `wallet.coin` → kho đúng, nhập lại 409, gọi lại nội bộ cùng phần quà không cộng thêm, payload sai bị chặn (schema gift / 422 caro), thiếu khóa nội bộ 403; trận xếp hạng với +50% thắng → +30 (dòng *Vé Cộng thêm 50% +10*), kho 3 → 2, xem lại hiện vé; −100% mà thắng → không trừ, `ticket` null; đổi vé trong phòng chờ; đặt kho về 0 rồi bấm sẵn sàng → báo hết vé, thanh vé *còn 0*.
  - `plexo-caro-game-ui`: feature `ticket` (`useTickets`, `TicketCard`, `TicketPicker`, `TicketBar` / `TicketDialog`, `useTicketLabels`), hộp thoại *Tìm trận* chọn vé (`localStorage` `caro.find_ticket`), `room.ticket`, báo `TICKET_NOT_AVAILABLE`, `RatingBreakdown` dòng *Vé {tên}*, xem lại *· vé {tên}*; i18n vi / en. Typecheck / lint / format / build qua.


**Sửa sau test dev** (2026-12-21):
  - *(Phát hiện 2026-12-21)* Máy chạy nhanh ~2 phút so với giờ chuẩn: đồng hồ lượt vừa tới đã hiện 0:00, đếm ngược 3 giây chỉ hiện 1 giây (server vẫn tính đúng — lỗi hiển thị: FE lấy mốc ISO của server trừ đồng hồ máy). Mọi ngày giờ hiển thị theo giờ Việt Nam cho mọi người (container FE `TZ=Asia/Ho_Chi_Minh`, next-intl không đặt `timeZone`).
  - *(Quyết định 2026-12-21)* Thêm vào Phase 2: quy ước thời gian ([`architecture.md` mục 8](../../docs/architecture.md#8-chung)) — server chỉ xử lý mốc tuyệt đối, FE hiển thị theo múi giờ người xem; đếm ngược theo giờ server. Sửa: message WebSocket của caro thêm `sent_at` (spec 0004), FE tính độ lệch đồng hồ; cookie `plexo_tz` cho caro-ui và main-ui.
  - Kết quả: `plexo-caro-game-service` — `dto.Envelope.SentAt` (UTC, mili giây), đặt khi tạo message (`realtime_hub.go`). `plexo-caro-game-ui` — `lib/realtime/server-clock.ts`: độ lệch = lớn nhất của (`sent_at` − giờ máy lúc nhận) trong 60 giây gần nhất (tuổi mẫu theo `performance.now()`, máy chỉnh giờ giữa chừng tự đúng lại), đo lại khi kết nối lại; `useCountdown` / `useElapsed` dùng `serverNow()`. Hai UI: `TimeZoneSync` + `timeZone` trong `getRequestConfig`. Không đổi DB / cấu hình server. Rà BE: mọi cột thời gian `timestamptz`, chỉ thống kê theo ngày dùng múi giờ (tham số `tz` tường minh).
  - Test local: giả lập máy nhanh 2 phút (ghi đè `Date.now`) → đồng hồ lượt trận với máy hiện 0:28 sau 3 giây (trước: 0:00); trang xếp hạng với cookie `Pacific/Kiritimati` (UTC+14) hiện mùa 21/12 – 23/12 thay vì 20/12 – 22/12, tải lại thì cookie tự về múi giờ thật của trình duyệt; trang ví main-ui hiện giờ theo múi giờ trình duyệt. Build / lint / test BE, typecheck / lint / format / build hai UI qua.
  - *(Quyết định 2026-12-21)* Mỗi handler giftcode một API nội bộ `…/internal/v1/gift-parts/<loại>` (quy ước ở [`architecture.md` mục 12](../../docs/architecture.md#12-xác-thực), [spec 0008](../../docs/specs/0008-giftcode.md#4-hợp-đồng-handler-mức-luồng)): `wallet.coin` → `/wallet/internal/v1/gift-parts/coin`, `caro.ticket` → `/caro-game/internal/v1/gift-parts/ticket`; sửa code wallet / caro, URL trong file mẫu config gift (local / dev / prod) → deploy dev phải chạy lại `setup-stack.sh dev`.
  - *(Phát hiện 2026-12-22)* Máy nhanh ~2 phút: thẻ mùa ở sảnh hiện "bắt đầu sau 5 phút" khi thực tế còn 7 phút — `SeasonCard` / `RankingView` vẫn dùng `useNow` của next-intl, `daysUntil` dùng `Date.now()` (sót khi sửa đồng hồ lệch). Điểm / vé không ảnh hưởng (server quyết định).
  - Kết quả: `plexo-caro-game-ui` — hook `useServerNow` (giờ server, cập nhật mỗi phút và ngay khi độ lệch đổi — `onServerClockChange` trong `server-clock.ts`); `SeasonCard`, `RankingView` (`OnBreak`, `NoSeason`, `Period`) dùng hook này, `daysUntil` bắt buộc nhận mốc giờ server. Quy ước "bây giờ trên FE là giờ server" ghi rõ ở `architecture.md` mục 8. main-ui không có chỗ nào dùng "bây giờ". Test local: trang xếp hạng, ghi đè `Date.now` +23 giờ → chưa đo lại thì "còn 0 ngày", socket kết nối lại → "còn 1 ngày" ngay (máy vẫn lệch). Typecheck / lint / format / build qua.
  - *(Phát hiện 2026-12-22)* API quản trị mùa nằm ở đường dẫn riêng theo người gọi (`/ranking/admin/seasons`, tương tự `/extension-apps/manage` của admin-service). *(Quyết định 2026-12-22)* Thêm vào Phase 2: một tài nguyên một đường dẫn, quyền do middleware tách riêng (`AllowAdminKey` rồi `RequireSession` cho API người dùng hoặc quản trị), rà mọi service — thiết kế: [Checkpoint 2](Phase%202%20-%20Checkpoint%202.md) (đã duyệt 2026-12-22).
  - Kết quả: `plexo-common-go` — `auth.AllowAdminKey`, `IsAdmin`, `RequireSession` bỏ qua khi đã là quản trị, `RequireAdminKey` đánh dấu quản trị; `auth.Guard` (`SessionGuard` / `AdminKeyGuard` / `SessionOrAdminKeyGuard` / `InternalKeyGuard`, `Protect(op)`) + security scheme OpenAPI (`httpserver`); tag `v0.1.3`, admin / caro / wallet / gift đã nâng lên (build / test / lint với `GOWORK=off` như CI qua). Mọi service bỏ kiểu `Middleware`, handler nhận guard. `plexo-admin-service`: `GET /extension-apps` gộp `/manage` (phân trang, người dùng chỉ thấy ứng dụng đang hoạt động), `/users…` thêm quản trị. `plexo-caro-game-service`: `SeasonHandler` (`/ranking/seasons` GET người dùng / quản trị, POST / PATCH / DELETE quản trị; bỏ `/ranking/admin/seasons`), format mùa `status` thay `current` ở mọi API, thống kê thêm quản trị, bỏ `SeasonService.Started`. Wallet / gift: chỉ đổi khai báo (gift bỏ tiền tố "Quản trị:" ở tóm tắt API — security scheme đã ghi). caro-ui: `Season.status`, `useSeasons` lọc mùa sắp tới; main-ui: `page_size=100`. *(Thay đổi khi triển khai)* bảng xếp hạng / chi tiết trận giữ chỉ người dùng (Checkpoint 2, Backlog).
  - Test: unit common-go (`SessionOrAdminKeyGuard`: phiên / khóa đúng / khóa đúng kèm phiên / khóa sai kèm phiên → 403 / không có gì → 401; cấu hình khóa rỗng → 403; security scheme trong OpenAPI). E2E local: 30 trường hợp theo bảng endpoint (đường dẫn cũ 404, khóa sai 403, khóa của service khác 403, API "của mình" với khóa quản trị 401, ứng dụng đang tắt chỉ quản trị thấy, CRUD mùa qua đường dẫn mới, OpenAPI đủ security mỗi operation); trang xếp hạng / sảnh caro, trang chủ main-ui. Build / vet / test / lint 5 repo Go, typecheck / lint / format / build hai UI qua.
  - *(Phát hiện 2026-12-22, người dùng test game Caro trên dev)* 7 điểm: (1) thẻ mùa ở sảnh bị ẩn khi chưa có mùa / lịch; (2) kho vé chỉ hiện dòng hướng dẫn khi chưa có vé; (3) thẻ thống kê khó đọc; (4) chọn cược / vé ở hộp thoại *Tìm trận* trước khi vào phòng, khác cách của phòng tự tạo; (5) nút *Vào phòng* tràn khỏi thẻ khi đang ở phòng chờ (wrapper tooltip co lại dưới độ rộng nút); (6) phòng chờ hiện 0 điểm sau trận (điểm trên ghế chỉ lấy lúc bấm tìm, không cập nhật khi trận tính điểm xong); (7) còn 7 phút hiện *còn 1 ngày* (làm tròn lên theo ngày).
  - *(Quyết định 2026-12-22)* Thêm vào Phase 2, duyệt bằng spec + prototype:
    - Thẻ mùa luôn hiện — *Chưa có thông tin mùa giải mới* ([0010](../../docs/specs/0010-caro-ranking.md#hiển-thị-trong-caro)); kho vé luôn đủ 4 loại, bỏ dòng hướng dẫn nhận vé ([0011](../../docs/specs/0011-caro-tickets.md#hiển-thị)); thẻ thống kê: *Số trận* + *Tỉ lệ thắng* (thắng / tổng, tính cả trận với máy) / *Thắng – Thua – Hòa* ([0006](../../docs/specs/0006-caro-history-and-stats.md#thống-kê-cá-nhân)).
    - Thời gian còn lại: từ 1 ngày → *N ngày*, dưới 1 ngày → *N giờ*, dưới 1 giờ → *N phút*, dưới 1 phút → *sắp kết thúc / sắp bắt đầu*; tự chuyển trạng thái khi tới mốc mùa ([0010](../../docs/specs/0010-caro-ranking.md#hiển-thị-trong-caro)).
    - Phòng *Đấu* ([0004](../../docs/specs/0004-caro-matchmaking.md#phòng-tự-ghép-đấu), [0009](../../docs/specs/0009-caro-betting.md#phòng-tự-ghép-đấu), [0011](../../docs/specs/0011-caro-tickets.md#chọn-vé)): nút sảnh *Tìm trận* → *Đấu*; vào phòng `idle` một mình, chọn cược (**giữ cả Một mức / Khoảng**, hộp thoại *Đổi cược*) và vé trong phòng; *Tìm trận* → *Hủy* → *Sẵn sàng*; khóa cược từ lúc tìm, vé đổi được tới khi sẵn sàng; nhớ cược / vé lần trước. Phòng hai người khi một người rời / quá hạn sẵn sàng → **tách đôi**: người ở lại về phòng mình `idle`, giữ cược / vé, không tự tìm lại (`room.notice`). Message: `room.open`, `room.find` (không payload), `room.cancel`, `room.stake` cho phòng *Đấu*; lỗi `ROOM_INVALID_STATE`, `ROOM_STAKE_LOCKED`; `room.closed` bỏ `opponent_left` / `ready_timeout`.
    - Điểm trên ghế cập nhật sau trận (BE); nút *Vào phòng* không tràn (wrapper tooltip không co).
  - Trạng thái: **đã duyệt 2026-12-22** — spec 0004 / 0006 / 0009 / 0010 / 0011 và prototype [sảnh](../../docs/prototypes/0004-caro-matchmaking/lobby.html), [phòng chờ](../../docs/prototypes/0004-caro-matchmaking/room.html), [bảng xếp hạng](../../docs/prototypes/0010-caro-ranking/leaderboard.html) đã sửa; **đã code** (caro-service, caro-ui), chờ deploy dev. Đổi contract WebSocket giữa caro-service và caro-ui → deploy hai repo cùng lúc.
  - *(Phát hiện 2026-12-22, lúc test local)* Hộp kết quả của người ở lại khi đối thủ thoát trận báo *phòng đã giải tán* + *Về sảnh* dù vẫn còn phòng (server bỏ `last_match` khi phòng về một người — lỗi có từ trước với phòng tự tạo). Sửa ở FE: còn ở phòng một mình sau trận `left` thì *Về phòng chờ* kèm ghi chú; các câu *giải tán* trong màn chơi viết lại theo tách đôi ([0005](../../docs/specs/0005-caro-gameplay.md#kết-thúc)).
  - Test: unit caro-service (mở / tìm / hủy / đổi khoảng cược, ghép xóa phòng chờ của người tìm, vé lúc mở phòng, tách đôi khi rời / mất kết nối / thoát trận / quá hạn sẵn sàng, điểm ghế sau trận, `stake` null tới khi ghép). E2E local (trình duyệt + client WebSocket thứ hai): sảnh (Đấu, thẻ mùa *còn 11 giờ* / *còn 2 phút*, tự chuyển sang nghỉ giữa mùa ở mốc mà không tải lại trang, kho vé 4 loại, tỉ lệ thắng, *Vào phòng* không tràn ở 1100 / 1280 px); phòng Đấu chưa tìm → Đổi cược khoảng 30–60 → chọn vé → Tìm trận (khóa cược + tooltip) → Hủy → tìm lại → ghép; đối thủ rời → tách đôi; trận thắng → điểm ghế 46 → 58; đối thủ thoát trận → tách đôi, hộp kết quả *Về phòng chờ*, điểm 66; quá 60 giây chưa sẵn sàng → tách đôi cả hai; số dư không đủ khi Tìm trận; nhớ cược / vé, bỏ vé đã hết; lỗi `STAKE_INVALID` / `ROOM_STAKE_LOCKED` / `ROOM_INVALID_STATE`. Build / vet / test / lint caro-service (cả `GOWORK=off`), typecheck / lint / format / build caro-ui qua.
**Kiểm thử toàn hệ thống** (2026-12-22): [Phase 2 - Kiểm thử](Phase%202%20-%20Kiểm%20thử.md) — 176 ca trên dev (bù Phase 1), 164 đạt, 4 lỗi, 4 lưu ý, 4 bỏ qua; quy ước mỗi phase một file kiểm thử ghi vào [`CLAUDE.md`](../CLAUDE.md) mục 1, 4.
  - *(Quyết định 2026-12-22)* Sửa hết 8 lỗi tìm được; #7 bỏ *thanh trượt theo nước* khỏi spec 0006.
  - Kết quả: `plexo-admin-service` — đăng ký kiểm tra username / tên hiển thị sau khi bỏ khoảng trắng đầu cuối (`pattern` cho phép khoảng trắng, `ErrInvalidDisplayName`), đăng xuất không yêu cầu phiên còn hiệu lực (luôn 204 + xóa cookie). `plexo-caro-game-service` — `SetTicket` báo `TICKET_NOT_ALLOWED` ở phòng tự tạo trước khi đọc kho vé. `plexo-caro-game-ui` — bỏ qua lỗi của lệnh tới sau khi trận kết thúc (`useMatch`), xóa lỗi thao tác phòng khi tách đôi (`RoomProvider`), nhãn lối tắt rail xuống dòng (`RoomShortcut`, prototype sảnh / màn chơi). Tài liệu: spec 0006, `docs/repositories/plexo-admin-service.md`.
  - Test: unit admin (tên hiển thị rỗng / toàn khoảng trắng / 65 / 64 ký tự kèm khoảng trắng), caro (`TestTicketNotAllowedInCustomRoom` thêm vé không có trong kho); local: API đăng ký / đăng xuất, WebSocket `room.ticket`, rail 1024 px. Test lại trên dev sau deploy (2026-12-22): cả 8 lỗi đạt — mục 7 của file kiểm thử; 4 ca từng bỏ qua (G12, K03, J18, L10) chạy bổ sung trên dev đều đạt, thêm unit test caro `TestLastMoveFillingBoardEndsDraw` — tổng kết kiểm thử 176 ✅ · 0 ❌ · 0 ⚠️ · 0 ⏭.
  - *(Phát hiện 2026-12-22, lúc rà J18)* Spec 0008 / Checkpoint 1 cho nhập lại khi lượt nhập còn phần quà chưa trao (chờ gọi lại / chờ quản trị) vẫn báo đã phát quà và gọi tiếp phần thiếu — lệch yêu cầu mục 2.2 *mỗi người nhập một code một lần*. *(Quyết định 2026-12-22)* Đã có lượt nhập → `GIFT_CODE_ALREADY_REDEEMED`, không gọi handler; chỉ request tới đúng lúc lượt nhập đang được trao (bấm hai lần, hai tab) nhận thông báo đã phát quà; phần quà còn thiếu do job tự gọi lại / quản trị xử lý.
  - Kết quả: `plexo-gift-service` — `RedemptionService.existing` thay `resume` (đang được trao = `processing` chưa gọi phần nào hoặc đang giữ khóa lượt nhập; `LockRepository.Held`); unit test `TestRedeemWhileGrantingShowsGranted`, sửa `TestRedeemPartialThenRetry`, `TestPermanentFailureAndAdminRetry`. `plexo-main-ui` không đổi (đã có câu `GIFT_CODE_ALREADY_REDEEMED`). Tài liệu: spec 0008, `docs/repositories/plexo-gift-service.md`, ghi chú đổi ở Checkpoint 1.

---

## 4. Quy ước hiển thị

- Plexo Coin viết tắt `PXC`, icon đồng xu.

---

## 5. Ngoài phạm vi Phase 2

- Game Cờ tỷ phú (sau Phase 3 — Phase 3 dọn nợ kỹ thuật trong `Backlog.md`, quyết định 2026-12-22).
- Nạp tiền, Marketplace.
- Màn hình quản trị (giftcode tạo qua API).
- Thưởng cuối mùa xếp hạng — dự kiến dùng `plexo-gift-service` phát quà theo mùa; chưa có spec.
- **Hòm thư** chung (`plexo-notification-service`): lời mời kết bạn, bản cập nhật, thông báo theo app, giftcode. Khi có: thông báo nhập code thành `<code> - <title> đã được phát đến bạn, vui lòng kiểm tra hòm thư`; mỗi phần quà trao xong gửi một thư (cùng `title`, kèm mô tả phần quà và app). Xem [spec 0008](../../docs/specs/0008-giftcode.md) mục 6.
