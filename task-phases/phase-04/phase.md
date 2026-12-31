# PH-04 — Caro kiểu game và trả nợ kỹ thuật

| | |
|---|---|
| **Mục tiêu** | Caro chuyển sang giao diện kiểu game (khung ngang 16:9, toàn màn hình, bàn cờ Phaser) với cổng vào game chặt; sửa ba nợ kỹ thuật BE (pool Postgres, ping WebSocket, tra User nội bộ) và cho quản trị xem xếp hạng / chi tiết trận |
| **Spec** | SPEC-0012, SPEC-0013, SPEC-0006, SPEC-0010 |
| **Trạng thái** | Đang làm |
| **Tạo** | 2027-01-01 · REQ-0001, REQ-0002 / Backlog |
| **Duyệt** | 2027-01-01 · PH-04 — chủ dự án duyệt kế hoạch Phase 4 (cùng SPEC-0006 / SPEC-0010 bản REQ-0003) |
| **Cập nhật** | 2027-01-01 · PH-04 — Chủ dự án duyệt; B9c theo SPEC-0006 / SPEC-0010 bản REQ-0003 (D-065), M4 cần merge PR #4; phase → Đang làm |
| **Kết quả** | — |

<!-- Trạng thái [WF-2a]: Nháp → Chờ duyệt → Đang làm → Kiểm thử → Hoàn thành | Hủy.
     phase.md là kế hoạch, không có cột trạng thái thực hiện [WF-2b]. -->

## Mục tiêu

1. **Caro kiểu game** ([SPEC-0012](../../docs/specs/SPEC-0012-caro-game-ui.md), D-063): dựng lại `plexo-caro-game-ui` (vẫn Next.js) — mọi màn trong một khung ngang 16:9, toàn màn hình bắt buộc qua màn chắn, iPhone qua *Thêm vào Màn hình chính*, bàn cờ vẽ bằng Phaser 4; giữ nguyên mọi tính năng, nghiệp vụ, route, API.
2. **Cổng vào game** ([SPEC-0013](../../docs/specs/SPEC-0013-caro-game-entry.md), D-064): chỉ vào game khi `GET /me` và `session.ready` đều thành công; lỗi thì màn *Không vào được game*; service có test cho khởi tạo Player.
3. **Nợ kỹ thuật BE** (từ Backlog): pool Postgres tự bỏ kết nối hỏng sau khi Postgres khởi động lại; WebSocket Caro không ngừng ping / kiểm tra phiên sau một lần xác thực lỗi tạm; Caro tra tên User qua API nội bộ của `plexo-admin-service` thay cho việc mượn token người chơi.
4. **Quản trị xem xếp hạng / chi tiết trận Caro** bằng `X-Admin-Key` (từ Backlog).

## Definition of Done

Kiểm ở tầng 3 (`test.md`) trên dev, trừ chỗ ghi rõ local.

| # | Tiêu chí | Cách kiểm |
|---|---|---|
| D1 | Postgres khởi động lại khi BE đang chạy → sau khi Postgres lên lại, không request nào trả 500 do kết nối cũ (`57P01` / lỗi mạng của kết nối đã chết); `/health` các BE dùng Postgres phục hồi không cần khởi động lại service; Caro lưu trận không lỗi `57P01` | Test tự động trong `plexo-common-go` (`database`); local và dev: dừng / bật Postgres khi `plexo-admin-service`, `plexo-wallet-service`, `plexo-gift-service`, `plexo-caro-game-service` đang chạy, gọi API đọc / ghi của từng BE ngay sau khi Postgres lên, rồi một trận Caro → không có 500, log không có `57P01` ở tầng HTTP |
| D2 | `plexo-common-go` phát hành tag mới chứa D1 và client tra User nội bộ; mọi BE dùng Postgres hoặc `clients/admin` nâng lên đúng tag đó | `go.mod` từng BE; build / vet / test / lint đạt khi tắt `go.work`; CI xanh |
| D3 | Kết nối WebSocket Caro gặp lỗi tạm khi kiểm tra phiên (admin-service không phản hồi) vẫn tiếp tục ping và kiểm tra lại phiên ở chu kỳ sau; chỉ đóng khi phiên thật sự hết hạn / bị thu hồi | Unit test `keepAlive` (lỗi tạm → vẫn ping, lần kiểm sau hợp lệ → giữ kết nối; phiên hết hạn → đóng); local: tắt admin-service khi WS đang mở rồi bật lại → kết nối vẫn nhận ping; đăng xuất → kết nối bị đóng trong một chu kỳ kiểm |
| D4 | `plexo-admin-service` có API nội bộ tra User (`X-Internal-Key`, không qua Traefik — D-017); `plexo-caro-game-service` tra tên User (đối thủ, lịch sử, xếp hạng, phòng chờ) qua API này, không còn chuyển token phiên của người xem sang service khác | Contract `plexo-admin-service.md` có endpoint nội bộ; test API (thiếu / sai key → 403 / 401 theo contract); rà code caro không còn gọi `GET /admin/v1/users` bằng token người dùng; dev: tên hiện đúng ở lịch sử, xếp hạng, phòng chờ, màn chơi |
| D5 | Quản trị (`X-Admin-Key`) gọi được `GET /caro-game/v1/ranking/seasons/{uuid}` và `GET /caro-game/v1/matches/{uuid}` với format quản trị theo spec đã duyệt; người chơi giữ nguyên hành vi cũ (người không tham gia vẫn `MATCH_NOT_FOUND`); key sai → 403 | Contract `plexo-caro-game-service.md` cập nhật (cột *Dùng ở*); gọi API trên dev bằng key đúng / sai / không key + phiên người tham gia / không tham gia; thao tác thêm vào `docs/operations.md` và chạy thử trên dev |
| D6 | Có test tự động phía `plexo-caro-game-service` cho đủ ba ca SPEC-0013 §Service: khởi tạo Player lỗi → `GET /me` trả lỗi, không có dữ liệu; WebSocket bị từ chối khi khởi tạo Player lỗi; khởi tạo đồng thời cùng User chỉ có một bản ghi | Tên test trong file mốc; CI chạy và đạt (kể cả `-race`) |
| D7 | Màn khởi động đúng SPEC-0013: không hiện sảnh / thanh trên / màn đích trước khi có cả `GET /me` và `session.ready`; không mở WebSocket trước khi `GET /me` thành công; 401 → đăng nhập kèm `returnTo`; 5xx / quá giờ và lỗi mạng → màn *Không vào được game* đúng chữ, chỉ hai nút, không tự thử lại; *Thử lại* gọi lại `GET /me` thật và vào đúng đường dẫn ban đầu; quá thời gian chờ `session.ready` → thông báo + *Thử lại* kết nối lại; có trận dở → vào thẳng màn chơi, không chớp qua sảnh | Dev (và local cho ca cần làm hỏng service): từng ca, kèm ảnh chụp và tab Network; mở link xem lại trận từ ví khi lỗi → *Thử lại* → đúng màn xem lại |
| D8 | Khung ngang và toàn màn hình đúng SPEC-0012: khung 16:9 co giãn giữ tỉ lệ, không cuộn trang, danh sách cuộn bên trong không hiện thanh cuộn và mờ mép đúng quy tắc; chữ nhỏ nhất ≥ 11 px thật khi cạnh ngắn khoảng 360 px; màn chắn toàn màn hình phủ mọi màn (kể cả màn khởi động / lỗi) khi chưa toàn màn hình, không tự bật; Android Chrome khóa hướng ngang; thông báo xoay ngang khi cầm dọc; trong trận thoát toàn màn hình → dòng nhắc trận vẫn chạy | Máy tính (Chrome, Firefox), Android Chrome, iPad hoặc máy tính bảng (nếu có): từng ca, kèm ảnh chụp; đo cỡ chữ bằng DevTools ở khung 640 × 360 |
| D9 | iPhone: Safari thường hiện màn hướng dẫn *Thêm Cờ Caro vào Màn hình chính* đúng chữ; thêm vào Màn hình chính được với tên *Cờ Caro*, biểu tượng, mở ở dạng ứng dụng, trang đầu `/games/caro`; mở từ biểu tượng không có màn chắn, đăng nhập được ngay trong ứng dụng rồi về Caro; cầm dọc hiện thông báo xoay ngang | iPhone thật trên dev, kèm ảnh chụp; kiểm manifest qua DevTools (Application) |
| D10 | Mọi màn của SPEC-0012 khớp spec và prototype, đủ trạng thái đang tải / rỗng / lỗi: thanh trên (kể cả chip lối tắt phòng chờ khi mở bảng phủ / Cài đặt, khóa icon trong trận), thanh vé, sảnh (thẻ phòng chờ, hộp *Chơi với bạn bè* kèm lỗi, thông báo phòng đóng, huy hiệu mùa), phòng chờ (mọi hộp thoại, đếm ngược), màn chơi (thẻ người chơi, đồng hồ lượt, hộp kết quả, xác nhận), Lịch sử, Xem lại, Xếp hạng, Cài đặt (ngôn ngữ, *Về trang chủ Plexo*, *Đăng xuất*; không có chủ đề) | Dev: đi qua từng dòng của bảng *Chỗ đặt các phần hiện có* và từng mục *Quy tắc nghiệp vụ* của SPEC-0012, đặt cạnh prototype; ghi bảng đối chiếu trong `test.md` |
| D11 | Bàn cờ Phaser dùng chung cho màn chơi và xem lại: đi quân bằng chuột / chạm, quân mờ ở ô trỏ (máy tính), tô nước cuối, tô chuỗi thắng, khóa khi không tới lượt / mất kết nối / đã kết thúc, quân hiện theo `match.moved`; chơi trọn một trận online hai trình duyệt (phòng *Đấu* có cược + vé, tính điểm) và một trận với máy, rồi xem lại đủ nước | Dev, hai trình duyệt (một máy tính, một điện thoại); số dư, vé, điểm sau trận khớp lịch sử / ví |
| D12 | Route giữ nguyên và mở đúng màn: `/games/caro`, `/room`, `/play/<uuid>`, `/history`, `/history/<uuid>`, `/ranking`; link xem lại từ chi tiết giao dịch ví, mở game từ trang chủ Plexo, `returnTo` sau đăng nhập; điều hướng tự động (có trận dở → màn chơi; ghép được → phòng chờ; phòng đóng → sảnh kèm thông báo) | Dev: mở từng đường dẫn khi đang / không có trận dở |
| D13 | Tài liệu sống cập nhật: `docs/architecture.md` §14 và `docs/repositories/plexo-caro-game-ui.md` ghi quy ước Phaser (phiên bản, cách gắn vào React, chỗ đặt mã), khung ngang, manifest; contract admin / caro theo D4, D5; `docs/operations.md` theo D5; cấu hình / secret mới (khóa nội bộ caro → admin) có trong `docs/deployment.md` và `scripts/placeholders.reqvar` | `reviewer` từng mốc; đối chiếu ở `test.md` |
| D14 | Bộ hồi quy (D-045, `tests/regression/`) đạt toàn bộ trên dev sau mốc cuối; ca bị ảnh hưởng bởi D4, D5 đã cập nhật; mọi repo đổi build / lint / test sạch và đã lên dev | Kết quả chạy bộ hồi quy trong `test.md`; CI |

## Phạm vi

**Spec:**

- [SPEC-0012](../../docs/specs/SPEC-0012-caro-game-ui.md) — Caro: giao diện kiểu game ([REQ-0001](../../docs/requirements/REQ-0001-caro-game-style-ui.md), D-063). Repo `plexo-caro-game-ui`. Backend không đổi.
- [SPEC-0013](../../docs/specs/SPEC-0013-caro-game-entry.md) — Caro: vào game và khởi tạo người chơi ([REQ-0002](../../docs/requirements/REQ-0002-game-entry-initialization.md), D-064). Repo `plexo-caro-game-ui`, `plexo-caro-game-service` (test).

**Từ Backlog** (dòng đã xóa khỏi [`backlog.md`](../backlog.md) khi lập phase này; nội dung giữ lại ở đây):

- **B5 — Kết nối Postgres cũ trong pool lỗi sau khi Postgres khởi động lại** — `plexo-common-go` (`database`), mọi BE dùng Postgres. Nguồn: PH-03/M4; gặp lại ở [kiểm thử PH-03](../legacy/ph-03/test.md) (2026-12-24: wallet / gift `/health` 503 vài giây, caro lưu trận lỗi `57P01`, job thử lại lưu được sau 30 giây). Postgres restart khi service đang chạy → mỗi kết nối cũ trả 500 `57P01 terminating connection due to administrator command` ở lần dùng đầu rồi mới bị bỏ khỏi pool. Hướng: coi `57P01` / lỗi mạng là kết nối hỏng (`driver.ErrBadConn`) để `database/sql` thử kết nối khác, hoặc kiểm tra kết nối khi lấy từ pool — chốt ở mốc.
- **B6 — WebSocket ngừng ping / kiểm tra lại phiên sau một lần xác thực lỗi tạm** — `plexo-caro-game-service` (`api/v1/realtime.go`, `keepAlive`). Nguồn: [kiểm thử PH-03](../legacy/ph-03/test.md) (2026-12-24). `closeUnauthenticated` giữ kết nối khi lỗi tạm nhưng `keepAlive` vẫn `return` ngay sau đó → kết nối không còn ping, không kiểm tra lại phiên tới khi đóng. Sửa: chỉ thoát vòng lặp khi phiên thật sự hết hạn. Làm sớm vì giao diện mới dùng lại luồng realtime.
- **B9 — Quản trị xem bảng xếp hạng / chi tiết trận Caro** — `plexo-admin-service`, `plexo-caro-game-service`, `plexo-common-go`. Nguồn: PH-02 ([checkpoint 2](../legacy/ph-02/checkpoint-2.md), mục *Thay đổi khi triển khai*). Caro tra tên User bằng cách dùng lại token phiên của người xem (`GET /admin/v1/users`), quản trị không có token; chi tiết trận đang theo góc nhìn "của mình". Gồm:
  - (a) API nội bộ tra User ở `plexo-admin-service` (`X-Internal-Key`) + hàm client trong `plexo-common-go/clients/admin`;
  - (b) Caro tra tên qua API nội bộ, bỏ việc mượn token người chơi giữa các service;
  - (c) `GET /ranking/seasons/{uuid}` và `GET /matches/{uuid}` nhận `X-Admin-Key` (`SessionOrAdminKeyGuard`, D-036) + format góc nhìn quản trị. Phần này đổi hành vi so với bản cũ của [SPEC-0006](../../docs/specs/SPEC-0006-caro-history-and-stats.md) (*chỉ người tham gia xem được* chi tiết trận) và [SPEC-0010](../../docs/specs/SPEC-0010-caro-ranking.md); `spec-writer` đã sửa hai spec (kèm *Contract đề xuất*) theo REQ-0003, D-065, chủ dự án duyệt 2027-01-01 (PR #4). M4 làm theo hai spec bản này [WF-6b].

**Ràng buộc áp dụng:** D-006 (local chạy từng thành phần), D-045 (hồi quy thu gọn), D-052 / D-053 (giám sát, sao lưu vẫn hoãn), D-054 (chỉ áp dụng khi phát hành prod — phase này không lên prod), D-057, D-058 (tiêu chuẩn code; đổi công nghệ UI đã chốt ở SPEC-0012), D-059 (M2, M3 thêm khóa nội bộ caro → admin: ghi việc trên server đúng thứ tự trước khi merge code service), D-062 (chưa deploy prod).

**Lúc tổng kết:** theo SPEC-0012 §*Chỗ đặt các phần hiện có*, `spec-writer` sửa phần vị trí trên màn hình của SPEC-0004, 0006, 0010, 0011 (và 0002 về chủ đề cho Caro) và trỏ về SPEC-0012 — liệt kê trong `summary.md`.

## Mốc

| Mốc | Nội dung | Spec / mục | DoD của mốc | File |
|---|---|---|---|---|
| M1 | `plexo-common-go`: `database` coi kết nối đã chết (`57P01`, lỗi mạng) là hỏng để pool bỏ và thử kết nối khác, có test; `clients/admin` thêm hàm tra User qua API nội bộ (+ DTO dùng chung, theo pattern `clients/wallet`); phát hành tag mới theo `doc:release` | — (Backlog B5, B9a) | D1 (phần thư viện: test tự động), D2 (tag); thiết kế API nội bộ tra User (đường dẫn, trường, giới hạn số UUID, cặp khóa) chốt ở checkpoint nếu cần [WF-11a] | m1-common-go-db-and-user-client.md |
| M2 | `plexo-admin-service`: API nội bộ tra User (`X-Internal-Key`, cặp khóa caro → admin), nâng common-go; `plexo-wallet-service`, `plexo-gift-service` nâng common-go; contract admin-service; cấu hình / secret khóa nội bộ mới ở `plexo` (D-059) | — (Backlog B5, B9a) | D1 (admin, wallet, gift trên local), D2, D4 (phía admin-service), D13 (contract admin, deployment) | m2-admin-internal-user-api.md |
| M3 | `plexo-caro-game-service`: sửa `keepAlive` (B6); tra tên User qua API nội bộ, bỏ chuyển token người xem (B9b); test SPEC-0013 §Service; nâng common-go | SPEC-0013 §Service · Backlog B6, B9b | D1 (caro), D2, D3, D4 (phía caro), D6 | m3-caro-service-realtime-and-user-lookup.md |
| M4 | `plexo-caro-game-service`: `GET /ranking/seasons/{uuid}`, `GET /matches/{uuid}` nhận `X-Admin-Key` + format góc nhìn quản trị; contract caro; thao tác quản trị trong `docs/operations.md`; ca hồi quy liên quan (báo `tester`) | SPEC-0006, SPEC-0010 (bản REQ-0003: quyền xem của quản trị, *Contract đề xuất*) · Backlog B9c | D5, D13 (contract caro, operations) | m4-caro-admin-view.md |
| M5 | `plexo-caro-game-ui` nền mới: dựng lại source (checkpoint đầu chốt: phiên bản Phaser, cách gắn Phaser vào React, phần dùng lại từ source cũ, cỡ chữ logic, thời gian chờ `session.ready`); khung ngang 16:9, cuộn ẩn + mờ mép; màn chắn toàn màn hình (gồm nhận biết iPhone Safari / dạng ứng dụng), khóa hướng, thông báo xoay ngang; màn khởi động + *Không vào được game*; thanh trên, thanh vé, sảnh (thẻ phòng chờ, hộp *Chơi với bạn bè*, thông báo phòng đóng, huy hiệu mùa); Cài đặt; điều hướng tự động và route | SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc, §Thanh trên, §Sảnh, §Cài đặt, §Hiệu ứng · SPEC-0013 §Cổng vào game | D7, D8, D10 (thanh trên, thanh vé, sảnh, Cài đặt), D12 (route đã có màn), D13 (architecture §14, repo doc — phần nền) | m5-caro-ui-shell-and-entry.md |
| M6 | `plexo-caro-game-ui`: cảnh bàn cờ Phaser dùng chung; phòng chờ (ghế, cược, vé, hộp thoại, đếm ngược 3 giây); màn chơi (thẻ người chơi, đồng hồ lượt, danh sách nước, *Đầu hàng* / *Thoát trận*, hộp kết quả, trạng thái kết nối) | SPEC-0012 §Phòng chờ, §Màn chơi, §Phần vẽ bằng Phaser và phần vẽ bằng DOM | D10 (phòng chờ, màn chơi), D11 (phần chơi), D12 (`/room`, `/play/<uuid>`), D13 (quy ước Phaser) | m6-caro-ui-room-and-play.md |
| M7 | `plexo-caro-game-ui`: bảng phủ Lịch sử (thống kê, lọc, phân trang), Xem lại trận (cảnh bàn cờ chỉ xem), Xếp hạng (chọn mùa, hạng của bạn, top 100 vừa khung, dòng của mình ghim dưới) | SPEC-0012 §Bảng phủ | D10 (Lịch sử, Xem lại, Xếp hạng), D11 (xem lại), D12 (`/history`, `/history/<uuid>`, `/ranking`, link từ ví) | m7-caro-ui-panels.md |
| M8 | `plexo-caro-game-ui`: khai báo ứng dụng web (manifest: tên *Cờ Caro*, biểu tượng, trang đầu `/games/caro`, dạng ứng dụng, hướng ngang, phạm vi gồm trang đăng nhập `plexo-main-ui`); kiểm trên iPhone thật | SPEC-0012 §Toàn màn hình bắt buộc (iPhone) | D9, D13 (manifest trong repo doc) | m8-caro-ui-home-screen-app.md |

**Thứ tự / phụ thuộc** (thư viện → service → giao diện / tài liệu [WF-8a]):

- **Trước M1:** PR #3 (REQ-0001, SPEC-0012, SPEC-0013 trên nhánh `req-0001-caro-game-ui`) đã merge — các mốc trỏ tới spec ở bản đã duyệt.
- **M1 → M2 → M3 → M4** (nhánh BE). M2, M3 cần tag common-go của M1. M3 gọi API nội bộ của M2: M2 merge và lên dev trước M3; việc trên server cho khóa nội bộ mới theo D-059 làm trước khi merge M2. M4 cần M3 (cùng phần tra tên) và **merge PR #4** (REQ-0003, SPEC-0006 / SPEC-0010 bản đã duyệt) trước khi M4 bắt đầu; PR #4 chưa merge thì M4 chờ, không chặn các mốc khác.
- **M5 → M6 → M7** (nhánh UI), chỉ dùng API / event hiện hành nên chạy song song với nhánh BE. M6 cần khung, màn khởi động, thanh trên của M5; M7 cần cảnh bàn cờ của M6. **M8** cần M5 (màn chắn nhận biết dạng ứng dụng), làm song song với M6 / M7.
- Kiểm trên dev ca *trận dở* / realtime của D7 nên làm sau khi M3 lên dev (B6 đã sửa).
- Mỗi mốc UI merge và kiểm trên dev riêng [WF-9c]. Source cũ bị thay ở M5, nên giữa M5 và M7 Caro trên dev chỉ có các màn đã dựng lại (chưa có người dùng thật — D-062); bộ hồi quy gọi API nên không bị ảnh hưởng.

## Ngoài phạm vi

- Game Lô tô (hoãn dịp Tết, phase sau); Cờ tỷ phú (chưa có lịch).
- Deploy prod: sau khi có game Lô tô (D-062); phase này chỉ dev.
- Ví Plexo Coin tạo qua message queue và kiểm tra ví khi vào game ([Backlog](../backlog.md), *Cải tiến kiến trúc*); SPEC-0012, SPEC-0013 *Ngoài phạm vi*.
- Âm thanh cho Caro ([Backlog](../backlog.md)); ảnh / hoạt cảnh nhân vật, bố cục dọc, chủ đề sáng / tối, điều khiển bàn phím và trình đọc màn hình cho bàn cờ (SPEC-0012 *Ngoài phạm vi*).
- Đổi API / event cho giao diện mới; giao diện `plexo-main-ui`.
- Quản trị xem bảng xếp hạng ngoài top 100, tra hạng một User, xem danh sách trận của một User (SPEC-0006 / SPEC-0010 *Ngoài phạm vi*, [Backlog](../backlog.md)).
- Phân quyền / quản lý API key, chạy nhiều instance `plexo-caro-game-service`, giám sát, sao lưu, đổi secret, dọn dữ liệu test, các việc *[Trước prod]* — vẫn ở [Backlog](../backlog.md).

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | PH-04 | Bản đầu | |
| 2027-01-01 | PH-04 | Chủ dự án duyệt; B9c theo SPEC-0006 / SPEC-0010 bản REQ-0003 (D-065), M4 cần merge PR #4; phase → Đang làm | 2027-01-01 |
