# PHASE 2 — Tổng kết

> Kết quả thực hiện [`Phase 2.md`](Phase%202.md) theo thiết kế [Checkpoint 1](Phase%202%20-%20Checkpoint%201.md) (M1), [Checkpoint 2](Phase%202%20-%20Checkpoint%202.md) (API theo tài nguyên, guard xác thực) và spec / prototype của từng mốc. Hoàn thành **2026-12-22**.
> Căn cứ: [Phase 2 - Kiểm thử](Phase%202%20-%20Kiểm%20thử.md) — kiểm thử **toàn hệ thống** trên dev (bù Phase 1 + Phase 2). Nghiệp vụ hiện hành: [`docs/specs/`](../../docs/specs/README.md); kiến trúc và quy ước: [`docs/architecture.md`](../../docs/architecture.md).

## 1. Definition of Done

`Phase 2.md` không có mục DoD riêng; tiêu chí dưới đây lấy từ mục tiêu (mục 0), các mốc (mục 3) và quy trình bắt buộc của `CLAUDE.md` mục 4.

| Tiêu chí | Trạng thái | Căn cứ |
|---|---|---|
| **Plexo Coin** — ví, số dư trên header mọi UI, lịch sử giao dịch, giữ / chia / hủy cược qua API nội bộ | ✅ | Kiểm thử nhóm I (9/9), K (7/7); đối chiếu DB chỉ đọc (N08): tổng giao dịch = số dư, không âm, số ván cược = số trận cược. |
| **Giftcode** — handler trong database, giftcode nhiều phần quà, nhập code ở `plexo-main-ui`, mỗi người nhập một lần, ghi đủ lượt nhập; handler `wallet.coin`, `caro.ticket` | ✅ | Nhóm J (18/18): đồng thời, chống dò, hết hạn / hết lượt, handler lỗi tạm / lỗi 4xx và phục hồi (J18), nhập lại báo đã nhập (sau lỗi #9). |
| **Caro — phòng chờ** (phòng *Đấu* tự ghép, phòng tự tạo bằng mã, sẵn sàng, tách đôi, giữ phòng khi mất kết nối 30 giây) | ✅ | Nhóm E (26/26), F (14/14), G (12/12). |
| **Caro — cược PXC** (một mức / khoảng cược, chặn mức lớn hơn số dư, hòa trả lại cược) | ✅ | Nhóm K (7/7), E06 / E26 / K04; hòa bàn kín 225 nước có cược (G12, K03). |
| **Caro — điểm xếp hạng theo mùa**, bảng xếp hạng, ghép theo điểm, mùa do quản trị tạo | ✅ | Nhóm L (14/14): công thức điểm + hệ số đối đầu, nghỉ giữa mùa, ghép theo điểm nới ngưỡng theo thời gian chờ (L10). |
| **Caro — layout riêng** (phương án C · Đấu trường) | ✅ | Prototype 0002, 0004–0006 đã chốt; UI kiểm ở các ca `UI` nhóm B, D–H, L, M. |
| **Caro — vé điểm** (−50% / −100% / +50% / +100%), chỉ trừ khi có tác dụng | ✅ | Nhóm M (10/10). |
| Kiểm thử trên dev đạt toàn bộ | ✅ | **176 / 176 ✅** — 0 ❌, 0 ⚠️, 0 ⏭ (lần chạy đầu 164 ✅ · 4 ❌ · 4 ⚠️ · 4 ⏭; 9 lỗi đã sửa và test lại, 4 ca bỏ qua đã chạy bổ sung). |
| Bảo mật / vận hành: API nội bộ không ra Internet, admin key tách theo service, cookie phiên, CORS, API doc có security scheme | ✅ | Nhóm N (8/8). |
| Build / lint / test sạch ở mọi repo đổi | ✅ | CI mỗi lần push `develop`; BE `go build / vet / test` + `golangci-lint`, FE `typecheck / lint / format:check / build` (`architecture.md` mục 13, 14). |
| 2 repo mới tạo theo quy trình (`plexo-wallet-service`, `plexo-gift-service`): bảng repo, `architecture.md`, `docs/repositories/`, hạ tầng, `setup-stack.sh` | ✅ | `CLAUDE.md` mục 2; `docs/repositories/plexo-wallet-service.md`, `plexo-gift-service.md`. |
| Nghiệp vụ chốt ghi vào spec, giao diện chốt bằng prototype trước khi code | ✅ | Spec mới 0007–0011, sửa 0002–0006; prototype 0002, 0004–0008, 0010 (cược, vé vẽ trong prototype phòng chờ / màn chơi của 0004, 0005). |
| Đã lên dev | ✅ | Phiên bản cuối trên dev (`develop`): admin `3557266`, wallet `7a05272`, gift `d3ee30f`, caro `662161a`, main-ui `f7ddb20`, caro-ui `bb77b64`; `plexo-common-go` `v0.1.3` (4 service BE của phase; `plexo-notification-service` chưa có nghiệp vụ, vẫn `v0.1.0`). |
| Lên prod | — | Không thuộc Phase 2: chưa deploy prod cho tới khi có game Cờ tỷ phú (quyết định của chủ dự án). |

## 2. Điểm khác so với yêu cầu / thiết kế ban đầu

Đều đã thống nhất trong lúc làm; chi tiết và ngày quyết định ở đoạn của từng mốc trong `Phase 2.md`.

| Nội dung | Ban đầu | Kết quả |
|---|---|---|
| Phạm vi phase | Có game Cờ tỷ phú | Lùi tới sau Phase 3; Phase 3 dọn tồn đọng kỹ thuật trong [Backlog](Backlog.md). |
| Liên kết User trong DB | Mỗi service tự đặt khóa | `uuid` riêng + `user_uuid` unique ở mọi service (như `players` của caro). |
| Cấu hình dùng chung service – UI | Mỗi bên tự khai báo | Server là nguồn duy nhất, gửi cho FE trong `session.ready.rules` (bàn cờ, thời gian, `stake_levels`, ngưỡng ghép theo điểm). |
| Mùa xếp hạng | Mùa 90 ngày từ mốc trong config | Mùa do quản trị tạo / sửa / xóa qua API (`app_settings` cho cấu hình cứng); có nghỉ giữa mùa. |
| Tìm trận | Hộp thoại *Tìm trận* chọn cược / vé trước khi vào hàng chờ | Phòng *Đấu*: vào phòng một mình, chọn cược (một mức / khoảng) và vé trong phòng, *Tìm trận* → *Hủy* → *Sẵn sàng*; tách đôi khi đối thủ rời / quá hạn sẵn sàng. |
| Thời gian | Server và FE cùng dùng giờ máy | Quy ước thời gian (`architecture.md` mục 8): server chỉ xử lý mốc tuyệt đối, message WebSocket có `sent_at`, FE đếm ngược theo giờ server, hiển thị theo múi giờ người xem. |
| API nội bộ của handler giftcode | Một đường dẫn chung | Mỗi handler một API `…/internal/v1/gift-parts/<loại>`. |
| Phân quyền API | Đường dẫn riêng theo người gọi (`/manage`, `/admin/...`) | Một tài nguyên một đường dẫn, quyền do middleware (`auth.Guard`: phiên / admin key / phiên hoặc admin key / khóa nội bộ) — Checkpoint 2; API thống kê caro cho cả quản trị. |
| Giftcode nhập lại khi quà chưa trao đủ | Spec 0008 cho nhập lại → báo đã phát và gọi tiếp phần thiếu | Đúng yêu cầu gốc *mỗi người nhập một lần*: nhập lại → `GIFT_CODE_ALREADY_REDEEMED`; phần thiếu do job tự gọi lại / quản trị xử lý (lỗi #9). |
| Màn xem lại trận | Spec 0006 có thanh trượt theo nước | Bỏ khỏi spec cho khớp prototype đã chốt (lỗi #7). |
| Quy trình phase | Không có tài liệu kiểm thử | Mỗi phase có `Phase <n> - Kiểm thử.md` trước tổng kết (`CLAUDE.md` mục 1, 4). |

## 3. Lỗi phát hiện khi kiểm thử (đã sửa)

Trong lúc làm các mốc: các điểm phát hiện khi test local / dev đã ghi và sửa ngay trong đoạn của mốc (`Phase 2.md`, mục *Sửa sau test dev*). Kiểm thử toàn hệ thống cuối phase tìm thêm 9 lỗi, đã sửa hết và test lại đạt trên dev ([Kiểm thử mục 4](Phase%202%20-%20Kiểm%20thử.md#4-lỗi-phát-hiện)):

| # | Repo | Lỗi | Mức |
|---|---|---|---|
| 1 | admin-service | Username có khoảng trắng đầu / cuối bị từ chối | Nhẹ |
| 2 | admin-service | Tên hiển thị toàn khoảng trắng lưu thành chuỗi rỗng | Trung bình |
| 3 | admin-service | Đăng xuất khi phiên đã hết hạn trả 401, không xóa cookie | Nhẹ |
| 4 | caro-game-service | Chọn vé ở phòng tự tạo trả `TICKET_NOT_AVAILABLE` thay vì `TICKET_NOT_ALLOWED` | Nhẹ |
| 5 | caro-game-ui | Chữ lỗi *Không tìm thấy trận đấu* khi đầu hàng đúng lúc hết giờ | Nhẹ |
| 6 | caro-game-ui | Thông báo hết vé còn sau khi phòng tách đôi | Nhẹ |
| 7 | docs | Spec 0006 lệch prototype (thanh trượt) | Tài liệu |
| 8 | caro-game-ui | Lối tắt phòng trên rail bị cắt chữ | Nhẹ |
| 9 | gift-service, spec 0008 | Nhập lại giftcode khi quà chưa trao đủ vẫn báo đã phát và gọi tiếp — lệch yêu cầu *mỗi người nhập một lần* | Nghiệp vụ |

Thêm unit test cho nhánh chưa có test nào chạy qua: *nước cuối lấp kín bàn → hòa* (`TestLastMoveFillingBoardEndsDraw`).

## 4. Tồn đọng và đề xuất

- [Backlog](Backlog.md) giữ nguyên các mục tồn đọng kỹ thuật (Phase 2 không nhận mục nào) — **Phase 3 xử lý** (quyết định 2026-12-22). Thêm mới từ đợt kiểm thử: dữ liệu test không dọn được trên dev (tài khoản tên rỗng do lỗi #2, mùa TEST đã bắt đầu không xóa được).
- Ngoài phạm vi, để phase sau ([`Phase 2.md` mục 5](Phase%202.md#5-ngoài-phạm-vi-phase-2)): nạp tiền, Marketplace, màn hình quản trị, thưởng cuối mùa, hòm thư.

## 5. Việc của chủ dự án

- Push repo `plexo` (tài liệu tổng kết) — không có thay đổi cấu hình, không cần chạy gì trên server.
- Dữ liệu test của Claude trên dev (tài khoản `claude_*`, giftcode / handler / mùa tiền tố `TEST`, đã tắt / kết thúc): danh sách ở file ghi chú môi trường test (không commit); giữ lại để test các phase sau.
