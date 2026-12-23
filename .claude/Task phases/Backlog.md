# Backlog

Việc đã biết nhưng chưa làm: tồn đọng kỹ thuật, cải tiến, việc vận hành chưa chốt. Không thuộc riêng phase nào: khi một phase nhận mục nào thì ghi trong `Phase <n>.md` của phase đó. Không chứa nghiệp vụ: nghiệp vụ đã chốt ở [`docs/specs/`](../../docs/specs/README.md).

- Thêm mục khi phát hiện việc cần làm mà chưa làm ngay; ghi rõ vùng ảnh hưởng và lý do.
- Làm xong → xóa mục khỏi file này trong cùng thay đổi; nếu là quyết định / quy ước mới thì ghi vào [`architecture.md`](../../docs/architecture.md).
- *(Quyết định 2026-12-22)* **Phase 3 xử lý các mục tồn đọng kỹ thuật trong file này**, chưa làm game mới.
- **[Phase 3]**: mục đã nhận vào [Phase 3](Phase%203.md) (chốt 2026-12-22). **[Trước prod]**: phải xong trước khi lên prod (người dùng thật), chưa nhận vào phase nào.

## Vận hành / DevOps

| Việc | Lý do / ghi chú |
|---|---|
| Dữ liệu test không dọn được trên dev | Kiểm thử Phase 2: 2 tài khoản `claude_blankname`, `claude_dn<số>` có tên hiển thị rỗng (tạo trước khi sửa lỗi #2, chưa có API đổi tên / xóa User — spec 0001 để ngoài phạm vi); mùa tiền tố `TEST` đã bắt đầu không xóa được (spec 0010), vẫn hiện trong danh sách mùa / trang *Xếp hạng*. Dọn khi có API tương ứng hoặc quyết định cho phép quản trị ẩn mùa test. Rộng hơn: chưa có cách đưa dev về trạng thái sạch kèm dữ liệu mẫu (seed) khi cần. *(Quyết định 2026-12-23, hoãn khỏi Phase 3 — M6)* Làm khi mở rộng server. Bản nháp tham khảo (chưa duyệt): [Phase 3 - Checkpoint 3](Phase%203%20-%20Checkpoint%203.md). |
| Giám sát và cảnh báo | Hiện chỉ có `/health` và Telegram báo CI; không có gì báo khi service chết, lỗi 5xx tăng, ổ đĩa / RAM đầy. Cần: kiểm tra uptime từ bên ngoài, cảnh báo về Telegram, xem log tập trung. *(Quyết định 2026-12-23, hoãn khỏi Phase 3)* Làm khi nâng cấp hạ tầng (dự kiến năm sau, mỗi dự án một VM): **Grafana giám sát tập trung** dev và prod của mọi dự án. Bản nháp tham khảo (chưa duyệt): [Phase 3 - Checkpoint 2](Phase%203%20-%20Checkpoint%202.md). |
| **[Phase 3]** Quy trình phát hành nhiều repo | `deployment.md` *Phát hành* chỉ hướng dẫn tag từng repo. Thiếu: checklist phát hành, ghi chú phát hành / changelog mỗi version, bộ version đi cùng nhau giữa 8 repo phụ thuộc nhau (gift → wallet, caro → wallet…), thứ tự deploy khi đổi contract nội bộ, quy tắc migration an toàn (thay đổi tương thích ngược để rollback image không vỡ DB; khi nào dùng `.down.sql`). |
| Sao lưu định kỳ và thử khôi phục | Hiện chỉ có `tar` thủ công khi chuyển server (phải dừng stack). Có PXC và tài khoản thật thì cần: sao lưu tự động hằng ngày (`pg_dump` từng database + Redis nếu cần + file secret), lưu ngoài server, chính sách giữ bản, định kỳ thử khôi phục; ghi vào `deployment.md`. *(Quyết định 2026-12-23, hoãn khỏi Phase 3 — M6)* Làm khi mở rộng server. Bản nháp tham khảo (chưa duyệt): [Phase 3 - Checkpoint 3](Phase%203%20-%20Checkpoint%203.md). |
| **[Phase 3]** Tài liệu vận hành nghiệp vụ (runbook) | Chưa có màn quản trị — tạo giftcode / mùa, xử lý lượt nhập lỗi, gọi lại phần quà, tắt handler… đều qua API với admin key, cách làm rải trong spec. Cần một tài liệu "việc → lệnh → kiểm tra" và xử lý sự cố thường gặp (wallet chết thì giftcode / cược ra sao, gift retry thất bại hết hạn…). |
| Đổi secret định kỳ / khi lộ | Chưa có quy trình đổi một secret (tunnel token, admin key, key nội bộ, mật khẩu DB) mà không làm gián đoạn: sửa file lưu → `setup-stack.sh` → cập nhật tài khoản hạ tầng → restart đúng thứ tự. *(Quyết định 2026-12-23, hoãn khỏi Phase 3 — M6)* Làm khi mở rộng server. Bản nháp tham khảo (chưa duyệt): [Phase 3 - Checkpoint 3](Phase%203%20-%20Checkpoint%203.md). |

## Kỹ thuật (tồn đọng từ Phase 1)

| Việc | Vùng | Lý do / ghi chú |
|---|---|---|
| Kết nối Postgres cũ trong pool lỗi sau khi Postgres khởi động lại | `plexo-common-go` (`database`), mọi BE | Phát hiện ở Phase 3 M4: Postgres restart khi service đang chạy (cập nhật image Postgres, `down` / `start` hạ tầng ở local khi BE đang chạy) → mỗi kết nối cũ trả lỗi 500 `57P01 terminating connection due to administrator command` ở lần dùng đầu rồi mới bị bỏ khỏi pool. Script stack tắt service trước hạ tầng nên không gặp. Hướng: coi `57P01` / lỗi mạng là kết nối hỏng (`driver.ErrBadConn`) để `database/sql` thử kết nối khác, hoặc kiểm tra kết nối khi lấy từ pool. |
| Chạy nhiều instance `plexo-caro-game-service` | `plexo-caro-game-service` | Khóa trận, hẹn giờ lượt, WebSocket nằm trong bộ nhớ instance. Hướng: khóa lạc quan theo `version` + pub/sub Redis. |
| Phân quyền / quản lý API key | `plexo-admin-service` | API quản trị dùng `X-Admin-Key` (mỗi service một khóa). Phase 2 Checkpoint 2 đã tách quyền theo middleware (`Guard`), khi có phân quyền chỉ thay middleware. |
| Quản trị xem bảng xếp hạng / chi tiết trận caro | `plexo-admin-service`, `plexo-caro-game-service`, `plexo-common-go` | Bỏ khỏi [Phase 2 Checkpoint 2](Phase%202%20-%20Checkpoint%202.md) mục *Thay đổi khi triển khai*: caro tra tên User bằng cách dùng lại token phiên của người xem (`GET /admin/v1/users`), quản trị không có token; chi tiết trận đang theo góc nhìn "của mình". Hướng: API nội bộ tra User của admin-service (`X-Internal-Key`, thay luôn việc dùng lại token người chơi giữa các service) + format chi tiết trận cho quản trị; cần checkpoint riêng. |

## Cải tiến kiến trúc

| Việc | Vùng | Lý do / ghi chú |
|---|---|---|
| Khi User đăng ký, phát sự kiện qua message queue để các service cần tài khoản liên kết tự tạo bất đồng bộ | `plexo-admin-service` (phát `user.registered`), `plexo-wallet-service` (ví), `plexo-caro-game-service` (Player), service sau này | Hiện mỗi service tự tạo bản ghi lần đầu dùng tới: ví tạo khi có tiền vào / ra (`GET /me` trả ví rỗng), Player Caro tạo ở `GET /me`. Queue giúp dữ liệu có sẵn từ đầu và bỏ logic "tạo nếu thiếu" rải rác. Cần chốt trước: chọn message queue (Redis Streams đã có sẵn / NATS / RabbitMQ…), consumer idempotent theo `user_uuid`, cách bù cho User đã có từ trước (backfill), giữ "tạo nếu thiếu" làm phương án dự phòng khi sự kiện đến trễ. |

## Quy trình làm việc

| Việc | Vùng | Lý do / ghi chú |
|---|---|---|

## Sẵn sàng cho người dùng thật

Nghiệp vụ của các mục dưới chưa chốt (spec 0001 mục 6 để ngoài phạm vi) — phase nhận mục nào thì chốt spec như thường lệ.

| Việc | Vùng | Lý do / ghi chú |
|---|---|---|
| **[Trước prod]** Đổi mật khẩu, quên mật khẩu, xóa tài khoản | `plexo-admin-service`, `plexo-main-ui` (+ service có dữ liệu theo User khi xóa) | Người dùng thật cần tự quản lý tài khoản; xóa tài khoản kéo theo dữ liệu ở wallet / caro / gift. |
| **[Trước prod]** Giới hạn đăng nhập sai | `plexo-admin-service` | Hiện có thể dò mật khẩu không giới hạn. |
| **[Trước prod]** Chính sách quyền riêng tư, điều khoản sử dụng | `plexo-main-ui` | Cần trước khi mở cho người dùng thật (thu thập tài khoản, tiền ảo). |
