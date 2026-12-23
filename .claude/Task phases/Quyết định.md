# Quyết định

Mục lục các quyết định đã chốt — trả lời câu hỏi *"vì sao hệ thống như hiện nay"*. Mỗi dòng một câu tóm tắt và link tới **nơi ghi chi tiết** (lý do, phương án khác); file này không chép lại nội dung.

- Thêm dòng trong **cùng thay đổi** với lúc ghi quyết định (`*(Quyết định <ngày>)*` trong `Phase <n>.md`, checkpoint, quy ước trong `architecture.md`, phạm vi phase) — [`CLAUDE.md`](../CLAUDE.md) mục 4.
- Quyết định bị thay thế: giữ dòng cũ, cột *Hiệu lực* ghi `↪ #<số>` của dòng mới.
- Khi tài liệu hiện hành (`docs/`) và nơi ghi gốc (file phase lưu trữ) khác nhau, `docs/` thắng.
- *Loại*: **Phạm vi** (làm gì, khi nào) · **Kiến trúc** · **Hạ tầng** · **Nghiệp vụ** · **Giao diện** · **Quy trình**.

Lập 2026-12-23 (Phase 3 M1) từ các file trong `Task phases/` và lịch sử repo `plexo`; quyết định trước đó có thể có chi tiết ngày gần đúng theo ngày duyệt tài liệu chứa nó.

## Cách ghi một dòng

Ví dụ (dòng #9 bên dưới — quyết định đã bị thay thế):

| # | Ngày | Loại | Quyết định | Ghi tại | Hiệu lực |
|---|---|---|---|---|---|
| 9 | 2026-11-20 | Giao diện | Chấp nhận component trùng giữa hai FE | [P1 Checkpoint 1 §10](Phase%201%20-%20Checkpoint%201.md#10-trạng-thái-duyệt) | ↪ #13 |

| Cột | Ghi gì |
|---|---|
| **#** | Số thứ tự tăng dần toàn file, không đánh lại, không dùng lại số đã có (kể cả khi dòng bị thay thế) |
| **Ngày** | Ngày người dùng chốt, dạng `YYYY-MM-DD` |
| **Loại** | Một trong sáu loại ở trên; quyết định chạm nhiều mảng thì chọn mảng chính |
| **Quyết định** | Một câu nêu **kết quả đã chốt** (chọn gì, giá trị nào) — không ghi lý do, phương án bị loại hay quá trình bàn |
| **Ghi tại** | Link tới nơi ghi chi tiết: nơi ghi gốc (`Phase <n>.md`, checkpoint, tổng kết) và tài liệu hiện hành nếu có (`docs/architecture.md`, spec, `CLAUDE.md`); link có anchor tới đúng mục |
| **Hiệu lực** | `✅` còn hiệu lực · `↪ #<số>` đã bị dòng đó thay thế · `✅ (…)` còn hiệu lực nhưng có điều chỉnh / bổ sung, ghi ngắn trong ngoặc |

## Phase 1

| # | Ngày | Loại | Quyết định | Ghi tại | Hiệu lực |
|---|---|---|---|---|---|
| 1 | 2026-11-20 | Kiến trúc | BE cấu hình bằng `config/config.json` (+ file mẫu `.example`); FE dùng `.env` | [P1 Checkpoint 1 §0](Phase%201%20-%20Checkpoint%201.md#0-tóm-tắt-quyết-định--điểm-lệch-so-với-phase-1md), [`architecture.md` §8](../../docs/architecture.md#8-chung) | ✅ |
| 2 | 2026-11-20 | Kiến trúc | Hai FE **cùng origin**, cookie phiên `httpOnly` dùng chung — không cần mã đăng nhập một lần | [P1 Checkpoint 1 §0](Phase%201%20-%20Checkpoint%201.md#0-tóm-tắt-quyết-định--điểm-lệch-so-với-phase-1md), [`architecture.md` §4](../../docs/architecture.md#4-xác-thực-và-đăng-nhập-liên-ứng-dụng) | ✅ |
| 3 | 2026-11-20 | Kiến trúc | API kiểu REST, có phiên bản `/v1`; JSON field và cột DB dùng `snake_case`; ID là UUID v7 sinh trong Go | [P1 Checkpoint 1 §10](Phase%201%20-%20Checkpoint%201.md#10-trạng-thái-duyệt), [`architecture.md` §13](../../docs/architecture.md#13-backend-go) | ✅ |
| 4 | 2026-11-20 | Kiến trúc | Redis: phiên đăng nhập, trận đang chơi, phòng; Postgres chỉ lưu trận đã kết thúc. Phiên là token opaque trong Redis (`session_idle_ttl` 7 ngày + `session_max_age` 30 ngày) | [`architecture.md` §5](../../docs/architecture.md#5-dữ-liệu), [spec 0001](../../docs/specs/0001-account-and-session.md) | ✅ |
| 5 | 2026-11-20 | Kiến trúc | BE chia theo tầng (`model / dto / service / repository / api/v1`) + repository generic dùng chung | [P1 Tổng kết §2](Phase%201%20-%20Tổng%20kết.md#2-điểm-khác-so-với-spec--thiết-kế-ban-đầu-đã-thống-nhất-trong-quá-trình-làm), [`architecture.md` §13](../../docs/architecture.md#13-backend-go) | ✅ |
| 6 | 2026-11-20 | Quy trình | Local chạy từng thành phần (hạ tầng bằng docker compose, BE `go run`, FE `pnpm dev`), không gom một lệnh | [P1 Checkpoint 1 §0](Phase%201%20-%20Checkpoint%201.md#0-tóm-tắt-quyết-định--điểm-lệch-so-với-phase-1md), [`development.md`](../../docs/development.md) | ✅ (Phase 3 mục 18 thêm script một lệnh cho stack) |
| 7 | 2026-11-20 | Nghiệp vụ | Caro 15×15, ≥ 5 liên tiếp thắng, không chặn hai đầu, hòa khi kín bàn; bot một mức; 30 giây / lượt | [P1 Checkpoint 1 §8](Phase%201%20-%20Checkpoint%201.md#8-câu-hỏi-mở-mục-9-của-spec--phương-án-chốt), [spec 0005](../../docs/specs/0005-caro-gameplay.md) | ✅ |
| 8 | 2026-11-20 | Nghiệp vụ | Ứng dụng mở rộng là resource `extension-apps` trong `plexo-admin-service` | [spec 0003](../../docs/specs/0003-extension-apps.md) | ✅ |
| 9 | 2026-11-20 | Giao diện | Chấp nhận component trùng giữa hai FE | [P1 Checkpoint 1 §10](Phase%201%20-%20Checkpoint%201.md#10-trạng-thái-duyệt) | ↪ #13 |
| 10 | 2026-11-23 | Hạ tầng | Toàn bộ BE lên Go 1.26, thư viện bản mới nhất | [P1 Tổng kết §4](Phase%201%20-%20Tổng%20kết.md#4-tồn-đọng-và-đề-xuất), [`architecture.md` §13](../../docs/architecture.md#13-backend-go) | ✅ |
| 11 | 2026-11-25 | Hạ tầng | `NEXT_PUBLIC_*` truyền qua build-arg; Variables đặt ở từng repo với tiền tố `DEV_` / `PROD_` (không dùng GitHub Environments) | [`architecture.md` §10](../../docs/architecture.md#10-github-và-cicd) | ✅ |
| 12 | 2026-12-07 | Kiến trúc | Tách `common/` thành repo `plexo-common-go`, phát hành bằng tag; quy ước đánh version ứng dụng và thư viện | [`plexo-common-go.md`](../../docs/repositories/plexo-common-go.md), [`architecture.md` §10](../../docs/architecture.md#10-github-và-cicd) | ✅ |
| 13 | 2026-12-07 | Giao diện | Không làm package UI chung — mỗi UI một bản sắc riêng | [`architecture.md` §14](../../docs/architecture.md#14-frontend-nextjs) | ✅ |
| 14 | 2026-12-10 | Hạ tầng | `scripts/setup-stack.sh` là script trung tâm của dự án; báo cáo luôn có dòng **Server** | [`CLAUDE.md`](../CLAUDE.md) mục 5, 7 | ✅ |
| 15 | 2026-12-14 | Hạ tầng | Secret khai báo trong `scripts/placeholders.reqvar` (`gen` / `input`), file lưu `scripts/.secrets/<env>.env` là nguồn duy nhất; mỗi lần chạy `setup-stack.sh` như lần đầu (tạo lại mọi file từ mẫu) | [`architecture.md` §11](../../docs/architecture.md#11-dữ-liệu), [`deployment.md`](../../docs/deployment.md) | ✅ |
| 16 | 2026-12-14 | Quy trình | Nghiệp vụ chốt ghi ở `docs/specs/`; giao diện chốt bằng prototype `docs/prototypes/` trước khi code FE | [`CLAUDE.md`](../CLAUDE.md) mục 1, 4 | ✅ |

## Phase 2

| # | Ngày | Loại | Quyết định | Ghi tại | Hiệu lực |
|---|---|---|---|---|---|
| 17 | 2026-12-16 | Kiến trúc | API nội bộ giữa service: HTTP server thứ hai port 8080, không qua Traefik, khóa theo cặp service | [P2 Checkpoint 1](Phase%202%20-%20Checkpoint%201.md#kết-quả-duyệt-lần-1), [`architecture.md` §12](../../docs/architecture.md#12-xác-thực) | ✅ |
| 18 | 2026-12-16 | Kiến trúc | Handler giftcode quản lý trong database của gift-service (khóa mã hóa), handler mặc định seed từ config | [P2 Checkpoint 1](Phase%202%20-%20Checkpoint%201.md#8-kết-quả-duyệt-lần-2), [spec 0008](../../docs/specs/0008-giftcode.md) | ✅ |
| 19 | 2026-12-16 | Nghiệp vụ | Giftcode nhiều phần quà, mỗi phần một handler; phần lỗi tạm tự gọi lại mỗi phút trong 24 giờ; chống dò 10 lần sai / 10 phút | [P2 Checkpoint 1](Phase%202%20-%20Checkpoint%201.md#8-kết-quả-duyệt-lần-2), [spec 0008](../../docs/specs/0008-giftcode.md) | ✅ |
| 20 | 2026-12-16 | Nghiệp vụ | Ván cược giữ quá 24 giờ thì ví tự hoàn tiền | [P2 Checkpoint 1](Phase%202%20-%20Checkpoint%201.md#kết-quả-duyệt-lần-1), [spec 0007](../../docs/specs/0007-plexo-coin-wallet.md) | ✅ |
| 21 | 2026-12-16 | Giao diện | Nhập giftcode và đăng xuất nằm trong menu avatar; màn hẹp gom ngôn ngữ / chủ đề vào nút cài đặt; số dư trên header game chỉ để xem | [P2 Checkpoint 1](Phase%202%20-%20Checkpoint%201.md#8-kết-quả-duyệt-lần-2), [spec 0007](../../docs/specs/0007-plexo-coin-wallet.md) | ✅ |
| 22 | 2026-12-17 | Kiến trúc | Liên kết User trong DB: bảng liên kết có `uuid` riêng + `user_uuid` unique (không khóa ngoại khác database) | [`Phase 2.md` M1](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [`architecture.md` §11](../../docs/architecture.md#11-dữ-liệu) | ✅ |
| 23 | 2026-12-17 | Giao diện | Layout riêng cho Caro: phương án **C · Đấu trường** | [`Phase 2.md` M2](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [`docs/prototypes/`](../../docs/prototypes/README.md) | ✅ |
| 24 | 2026-12-17 | Nghiệp vụ | Phòng chờ Caro: mất kết nối giữ phòng 30 giây; đang ở phòng chờ thì không chơi với máy / vào phòng khác | [`Phase 2.md` M3](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0004](../../docs/specs/0004-caro-matchmaking.md) | ✅ |
| 25 | 2026-12-17 | Phạm vi | Chỉ deploy prod sau khi có game Cờ tỷ phú; trước đó chỉ dev | [`Phase 2.md` §5](Phase%202.md#5-ngoài-phạm-vi-phase-2) | ✅ |
| 26 | 2026-12-18 | Kiến trúc | Server là nguồn duy nhất của cấu hình game, gửi FE qua `session.ready.rules`; FE không gửi thông số xuống | [`Phase 2.md` M3](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0004](../../docs/specs/0004-caro-matchmaking.md) | ✅ |
| 27 | 2026-12-18 | Nghiệp vụ | Server chặn mức cược lớn hơn số dư khi thao tác (API nội bộ đọc số dư); FE không khóa mức theo số dư | [`Phase 2.md` M4](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0009](../../docs/specs/0009-caro-betting.md) | ✅ |
| 28 | 2026-12-18 | Kiến trúc | Bảng `matches` thêm `stake`, `room_kind`, `bet_status`; job định kỳ chia lại tiền trận chia lỗi | [`Phase 2.md` M4](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0009](../../docs/specs/0009-caro-betting.md) | ✅ |
| 29 | 2026-12-18 | Giao diện | Nhãn *Chế độ* trong giao dịch: *Online · Tự ghép* / *Online · Phòng riêng* | [`Phase 2.md` M4](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0009](../../docs/specs/0009-caro-betting.md) | ✅ |
| 30 | 2026-12-19 | Kiến trúc | Cấu hình "cứng" (đổi sẽ lệch dữ liệu) lưu bảng `app_settings`, không đặt trong `config.json` | [`Phase 2.md` M5](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [`architecture.md` §11](../../docs/architecture.md#11-dữ-liệu) | ✅ (mùa xếp hạng ↪ #31) |
| 31 | 2026-12-20 | Nghiệp vụ | Mùa xếp hạng do quản trị tạo / sửa / xóa qua API (bảng `seasons`), có nghỉ giữa mùa | [spec 0010](../../docs/specs/0010-caro-ranking.md) | ✅ |
| 32 | 2026-12-20 | Phạm vi | Vé điểm Caro thành mốc M6 của Phase 2 | [`Phase 2.md` M6](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0011](../../docs/specs/0011-caro-tickets.md) | ✅ |
| 33 | 2026-12-21 | Quy trình | Quy ước duyệt trong phase: nhỏ ghi tại chỗ, lớn có file checkpoint; tiêu chuẩn code (mở rộng được, đồng nhất, không vá tạm) | [`CLAUDE.md`](../CLAUDE.md) mục 4, 5 | ✅ |
| 34 | 2026-12-21 | Kiến trúc | Quy ước thời gian: server chỉ xử lý mốc tuyệt đối, FE hiển thị theo múi giờ người xem, đếm ngược theo giờ server (`sent_at`) | [`Phase 2.md`](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [`architecture.md` §8](../../docs/architecture.md#8-chung) | ✅ |
| 35 | 2026-12-21 | Kiến trúc | Mỗi handler giftcode một API nội bộ `…/internal/v1/gift-parts/<loại>` | [`architecture.md` §12](../../docs/architecture.md#12-xác-thực), [spec 0008](../../docs/specs/0008-giftcode.md) | ✅ |
| 36 | 2026-12-22 | Kiến trúc | Một tài nguyên một đường dẫn; quyền do middleware (`auth.Guard`: phiên / admin key / phiên hoặc admin key / khóa nội bộ) | [P2 Checkpoint 2](Phase%202%20-%20Checkpoint%202.md), [`architecture.md` §12](../../docs/architecture.md#12-xác-thực) | ✅ |
| 37 | 2026-12-22 | Nghiệp vụ | Phòng *Đấu*: vào phòng một mình, chọn cược / vé trong phòng, *Tìm trận* → *Hủy* → *Sẵn sàng*; tách đôi khi đối thủ rời / quá hạn | [`Phase 2.md`](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0004](../../docs/specs/0004-caro-matchmaking.md) | ✅ |
| 38 | 2026-12-22 | Quy trình | Mỗi phase kiểm thử toàn bộ trên dev và ghi `Phase <n> - Kiểm thử.md` trước tổng kết | [`CLAUDE.md`](../CLAUDE.md) mục 4 | ✅ |
| 39 | 2026-12-22 | Nghiệp vụ | Bỏ thanh trượt theo nước khỏi màn xem lại (khớp prototype) | [P2 Kiểm thử §4](Phase%202%20-%20Kiểm%20thử.md#4-lỗi-phát-hiện), [spec 0006](../../docs/specs/0006-caro-history-and-stats.md) | ✅ |
| 40 | 2026-12-22 | Nghiệp vụ | Giftcode mỗi người nhập một lần: đã có lượt nhập → `GIFT_CODE_ALREADY_REDEEMED`, không gọi handler; phần quà thiếu do job / quản trị xử lý | [`Phase 2.md`](Phase%202.md#3-thứ-tự-triển-khai--checkpoint), [spec 0008](../../docs/specs/0008-giftcode.md) | ✅ |
| 41 | 2026-12-22 | Phạm vi | Cờ tỷ phú lùi tới sau Phase 3; Phase 3 trả nợ kỹ thuật, không thêm yêu cầu | [Backlog](Backlog.md), [`Phase 3.md`](Phase%203.md) | ✅ |

## Phase 3

| # | Ngày | Loại | Quyết định | Ghi tại | Hiệu lực |
|---|---|---|---|---|---|
| 42 | 2026-12-22 | Phạm vi | Phạm vi Phase 3: 17 mục từ Backlog + script `start` / `stop` / `down` stack; tính năng mới cho người dùng thật để trước prod | [`Phase 3.md`](Phase%203.md) | ✅ |
| 43 | 2026-12-23 | Quy trình | Mẫu tài liệu phase (DoD đo được từ đầu), bảng *Đối chiếu yêu cầu* khi duyệt spec, mục lục quyết định này, bảng thuật ngữ | [`Mẫu tài liệu phase.md`](Mẫu%20tài%20liệu%20phase.md), [`CLAUDE.md`](../CLAUDE.md) mục 4, [`docs/glossary.md`](../../docs/glossary.md) | ✅ |
| 44 | 2026-12-23 | Giao diện | Thống nhất từ: *trận* (không dùng *ván* cho trận; *ván* chỉ trong *ván cược*), *Point ticket*, *giftcode* — sửa UI, spec 0004 / 0005 / 0009, prototype | [`Phase 3.md` M1](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [`docs/glossary.md`](../../docs/glossary.md) | ✅ |
| 45 | 2026-12-23 | Quy trình | Bộ kiểm thử hồi quy thu gọn khoảng 25 ca luồng chính (tiền, bảo mật, một trận Caro đầy đủ); phần vừa đổi vẫn test kỹ mỗi phase | [P3 Checkpoint 1](Phase%203%20-%20Checkpoint%201.md#kết-quả-duyệt), [`Phase 3.md`](Phase%203.md) mục 14 | ✅ |
| 46 | 2026-12-23 | Hạ tầng | Bộ hồi quy đặt ở `tests/regression/` trong repo `plexo`, Go module riêng chạy bằng `go test`; key đọc từ `config.<env>.json` gitignore, chặn prod | [P3 Checkpoint 1](Phase%203%20-%20Checkpoint%201.md#2-thiết-kế) | ✅ |
| 47 | 2026-12-23 | Nghiệp vụ | Caro: báo đối thủ mất kết nối sau 5 giây, `opponent_online` trong `match.state`; nhãn kết nối cạnh tên người chơi (không đẩy bàn cờ); màn chơi trận đã kết thúc đọc chi tiết trận qua REST (không đổi `match.sync`) | [Spec 0005](../../docs/specs/0005-caro-gameplay.md#3-mất-kết-nối-kết-nối-lại-restart), [`Phase 3.md` M3](Phase%203.md#3-thứ-tự-triển-khai--checkpoint) | ✅ |
| 48 | 2026-12-23 | Nghiệp vụ | Caro: lưu trận lỗi → thử lại mỗi phút; lưu được muộn thì gửi `match.rated` để hộp kết quả và ghế phòng chờ có điểm; thêm `ranked` vào `match.started` / `match.state` / `match.ended` để FE biết trận đang chờ tính điểm | [Spec 0005](../../docs/specs/0005-caro-gameplay.md#3-mất-kết-nối-kết-nối-lại-restart) | ✅ |
| 49 | 2026-12-23 | Hạ tầng | File log BE xoay vòng theo ngày / giờ (`log.rotate`) và chia phần theo dung lượng (`log.max_size_mb`), tự viết trong `plexo-common-go/logger`; service không xóa log — dọn bằng `scripts/clean-logs.sh` (mặc định giữ 14 ngày, cron hằng tuần); log container giới hạn 10 MB × 3 | [`Phase 3.md` M4](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [`deployment.md`](../../docs/deployment.md#vận-hành) | ✅ |
| 50 | 2026-12-23 | Hạ tầng | Script stack `start-stack.sh` / `stop-stack.sh` / `down-stack.sh <env>`: `down` không xóa dữ liệu; `start` mặc định không pull (cờ `--pull`); `down` prod phải có `--yes`; local chỉ Postgres / Redis | [`Phase 3.md` M4](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [`deployment.md`](../../docs/deployment.md#vận-hành) | ✅ |
| 51 | 2026-12-23 | Hạ tầng | Bước gửi Telegram trong workflow: `continue-on-error` + `curl --retry` ở cả 8 repo có Telegram (7 repo source code + `plexo-common-go`) | [`Phase 3.md` M4](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [`architecture.md`](../../docs/architecture.md) mục 10 | ✅ |
| 52 | 2026-12-23 | Phạm vi | Hoãn M5 (giám sát và cảnh báo) khỏi Phase 3: làm khi nâng cấp hạ tầng (mỗi dự án một VM), bằng Grafana giám sát tập trung dev / prod của mọi dự án; không dựng công cụ tạm | [`Phase 3.md` M5](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 2](Phase%203%20-%20Checkpoint%202.md) | ✅ |
| 53 | 2026-12-23 | Phạm vi | Hoãn M6 (sao lưu và thử khôi phục, đổi secret, dựng lại dev kèm dữ liệu mẫu) khỏi Phase 3: phần vận hành hạ tầng nói chung, làm khi mở rộng server cùng đợt giám sát | [`Phase 3.md` M6](Phase%203.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 3](Phase%203%20-%20Checkpoint%203.md) | ✅ |
| 54 | 2026-12-23 | Quy trình | Phát hành prod theo **bộ phiên bản**: prod ghim đúng tag từng ứng dụng trong `service/.env.prod.example` / `ui/.env.prod.example` (thay `latest`, áp dụng từ lần phát hành prod đầu tiên) — bộ phiên bản = một commit repo `plexo`; ghi chú phát hành mỗi lần trong `docs/releases/`; đổi contract qua hai lần phát hành (mở rộng → thu hẹp); migration tương thích ngược, không chạy `.down.sql` trên prod | [`release.md`](../../docs/release.md), [`Phase 3.md` M7](Phase%203.md#3-thứ-tự-triển-khai--checkpoint) | ✅ |
| 55 | 2026-12-23 | Hạ tầng | Mọi cron của Plexo trên server đặt trong crontab của **root** (`sudo crontab -e`) để quản lý một chỗ; output ghi `/var/log/plexo-<env>-<việc>.log`, không ghi vào bản clone; mục *Cron* riêng trong `deployment.md` liệt kê mọi cron | [`deployment.md`](../../docs/deployment.md#cron), [`Phase 3.md` M4](Phase%203.md#3-thứ-tự-triển-khai--checkpoint) | ✅ |
| 56 | 2026-12-24 | Quy trình | Kiểm thử Phase 3: D3 (khóa trận trong bộ nhớ `plexo-caro-game-service`) chấp nhận bằng test 200 trận ở local — khóa không có chỉ số / API để đếm trên dev; trên dev chỉ kiểm trạng thái trận trong Redis | [`Phase 3 - Kiểm thử.md`](Phase%203%20-%20Ki%E1%BB%83m%20th%E1%BB%AD.md#3-ca-kiểm-thử) (P3-02) | ✅ |
