<!-- Sinh bởi charter-kit v0.1.2 — không sửa tay, chạy `charter index` -->
# Phase

| Phase | Tên | Trạng thái |
|---|---|---|
| [PH-04](phase-04/phase.md) | Caro kiểu game và trả nợ kỹ thuật | Đang làm |

## PH-04 — Caro kiểu game và trả nợ kỹ thuật

| Mốc | Nội dung | Trạng thái | File |
|---|---|---|---|
| M1 | `plexo-common-go`: `database` coi kết nối đã chết (`57P01`, lỗi mạng) là hỏng để pool bỏ và thử kết nối khác, có test; `clients/admin` thêm hàm tra User qua API nội bộ (+ DTO dùng chung, theo pattern `clients/wallet`); phát hành tag mới theo `doc:release` | Đã merge | [m1-common-go-db-and-user-client.md](phase-04/m1-common-go-db-and-user-client.md) |
| M2 | `plexo-admin-service`: API nội bộ tra User (`X-Internal-Key`, cặp khóa caro → admin), nâng common-go; `plexo-wallet-service`, `plexo-gift-service` nâng common-go; contract admin-service; cấu hình / secret khóa nội bộ mới ở `plexo` (D-059) | Chưa làm | m2-admin-internal-user-api.md |
| M3 | `plexo-caro-game-service`: sửa `keepAlive` (B6); tra tên User qua API nội bộ, bỏ chuyển token người xem (B9b); test SPEC-0013 §Service; nâng common-go | Đang làm | [m3-caro-service-realtime-and-user-lookup.md](phase-04/m3-caro-service-realtime-and-user-lookup.md) |
| M4 | `plexo-caro-game-service`: `GET /ranking/seasons/{uuid}`, `GET /matches/{uuid}` nhận `X-Admin-Key` + format góc nhìn quản trị; contract caro; thao tác quản trị trong `docs/operations.md`; ca hồi quy liên quan (báo `tester`) | Chưa làm | m4-caro-admin-view.md |
| M5 | `plexo-caro-game-ui` nền mới: dựng lại source (checkpoint đầu chốt: phiên bản Phaser, cách gắn Phaser vào React, phần dùng lại từ source cũ, cỡ chữ logic, thời gian chờ `session.ready`); khung ngang 16:9, cuộn ẩn + mờ mép; màn chắn toàn màn hình (gồm nhận biết iPhone Safari / dạng ứng dụng), khóa hướng, thông báo xoay ngang; màn khởi động + *Không vào được game*; thanh trên, thanh vé, sảnh (thẻ phòng chờ, hộp *Chơi với bạn bè*, thông báo phòng đóng, huy hiệu mùa); Cài đặt; điều hướng tự động và route | Chưa làm | m5-caro-ui-shell-and-entry.md |
| M6 | `plexo-caro-game-ui`: cảnh bàn cờ Phaser dùng chung; phòng chờ (ghế, cược, vé, hộp thoại, đếm ngược 3 giây); màn chơi (thẻ người chơi, đồng hồ lượt, danh sách nước, *Đầu hàng* / *Thoát trận*, hộp kết quả, trạng thái kết nối) | Chưa làm | m6-caro-ui-room-and-play.md |
| M7 | `plexo-caro-game-ui`: bảng phủ Lịch sử (thống kê, lọc, phân trang), Xem lại trận (cảnh bàn cờ chỉ xem), Xếp hạng (chọn mùa, hạng của bạn, top 100 vừa khung, dòng của mình ghim dưới) | Chưa làm | m7-caro-ui-panels.md |
| M8 | `plexo-caro-game-ui`: khai báo ứng dụng web (manifest: tên *Cờ Caro*, biểu tượng, trang đầu `/games/caro`, dạng ứng dụng, hướng ngang, phạm vi gồm trang đăng nhập `plexo-main-ui`); kiểm trên iPhone thật | Chưa làm | m8-caro-ui-home-screen-app.md |

## Vấn đề chưa đóng

Không có.

## Ràng buộc đang hiệu lực

| Mã | Loại | Quyết định | Nguồn |
|---|---|---|---|
| D-006 | Quy trình | Local chạy từng thành phần (hạ tầng bằng docker compose, BE `go run`, FE `pnpm dev`), không gom một lệnh *(bổ sung: Phase 3 mục 18 thêm script một lệnh cho stack)* | [P1 Checkpoint 1 §0](legacy/ph-01/checkpoint-1.md#0-tóm-tắt-quyết-định--điểm-lệch-so-với-phase-1md), [`development.md`](../docs/development.md) |
| D-045 | Quy trình | Bộ kiểm thử hồi quy thu gọn khoảng 25 ca luồng chính (tiền, bảo mật, một trận Caro đầy đủ); phần vừa đổi vẫn test kỹ mỗi phase | [P3 Checkpoint 1](legacy/ph-03/checkpoint-1.md#kết-quả-duyệt), [`Phase 3.md`](legacy/ph-03/plan.md) mục 14 |
| D-052 | Phạm vi | Hoãn M5 (giám sát và cảnh báo) khỏi Phase 3: làm khi nâng cấp hạ tầng (mỗi dự án một VM), bằng Grafana giám sát tập trung dev / prod của mọi dự án; không dựng công cụ tạm | [`Phase 3.md` M5](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 2](legacy/ph-03/checkpoint-2.md) |
| D-053 | Phạm vi | Hoãn M6 (sao lưu và thử khôi phục, đổi secret, dựng lại dev kèm dữ liệu mẫu) khỏi Phase 3: phần vận hành hạ tầng nói chung, làm khi mở rộng server cùng đợt giám sát | [`Phase 3.md` M6](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 3](legacy/ph-03/checkpoint-3.md) |
| D-054 | Quy trình | Phát hành prod theo **bộ phiên bản**: prod ghim đúng tag từng ứng dụng trong `service/.env.prod.example` / `ui/.env.prod.example` (thay `latest`, áp dụng từ lần phát hành prod đầu tiên) — bộ phiên bản = một commit repo `plexo`; ghi chú phát hành mỗi lần trong `docs/releases/`; đổi contract qua hai lần phát hành (mở rộng → thu hẹp); migration tương thích ngược, không chạy `.down.sql` trên prod | [`release.md`](../docs/release.md), [`Phase 3.md` M7](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint) |
| D-057 | Quy trình | Áp dụng charter-kit (gắn ở `.charter/`, ghim tag) từ Phase 4: vai trò, nhánh, PR, mẫu tài liệu và kiểm thử theo kit; tài liệu Phase 1–3 giữ nguyên văn ở [`legacy/`](legacy/README.md) | [`legacy/agent-rules.md`](legacy/agent-rules.md) (quy trình cũ) |
| D-058 | Quy trình | Tiêu chuẩn code riêng của Plexo (mở rộng được theo pattern đã có, đồng nhất toàn hệ thống, sửa đúng gốc không vá tạm, đổi công nghệ chỉ khi có yêu cầu đặc thù) ghi ở `architecture.md` phần B | [`architecture.md` §8](../docs/architecture.md#8-chung) |
| D-059 | Quy trình | Báo cáo / PR của mốc chạm cấu hình hạ tầng luôn ghi việc trên server theo thứ tự: push `plexo` → `git pull` trong `/srv/plexo/<env>` → `scripts/setup-stack.sh <env>` → `infrastructure/*/setup.sh <env>` → `docker compose up -d` tầng có file đổi → rồi mới merge code service | [`deployment.md`](../docs/deployment.md) |
| D-061 | Phạm vi | Phase 2 và Phase 3 đã hoàn thành: các quyết định phạm vi / kiểm thử chỉ dành cho hai phase đó (D-032, D-041, D-042, D-056) không còn là ràng buộc cho phase sau | [`legacy/`](legacy/README.md) |
| D-062 | Phạm vi | Deploy prod sau khi có game Lô tô; trước đó chỉ dev. Cờ tỷ phú chưa có lịch | [PH-04 *Ngoài phạm vi*](phase-04/phase.md#ngoài-phạm-vi) |

## Góp ý cho quy trình

Không có.
