<!-- Sinh bởi charter-kit v0.1.2 — không sửa tay, chạy `charter index` -->
# Phase

Chưa có phase.

## Vấn đề chưa đóng

Không có.

## Ràng buộc đang hiệu lực

| Mã | Loại | Quyết định | Nguồn |
|---|---|---|---|
| D-006 | Quy trình | Local chạy từng thành phần (hạ tầng bằng docker compose, BE `go run`, FE `pnpm dev`), không gom một lệnh *(bổ sung: Phase 3 mục 18 thêm script một lệnh cho stack)* | [P1 Checkpoint 1 §0](legacy/ph-01/checkpoint-1.md#0-tóm-tắt-quyết-định--điểm-lệch-so-với-phase-1md), [`development.md`](../docs/development.md) |
| D-025 | Phạm vi | Chỉ deploy prod sau khi có game Cờ tỷ phú; trước đó chỉ dev | [`Phase 2.md` §5](legacy/ph-02/plan.md#5-ngoài-phạm-vi-phase-2) |
| D-045 | Quy trình | Bộ kiểm thử hồi quy thu gọn khoảng 25 ca luồng chính (tiền, bảo mật, một trận Caro đầy đủ); phần vừa đổi vẫn test kỹ mỗi phase | [P3 Checkpoint 1](legacy/ph-03/checkpoint-1.md#kết-quả-duyệt), [`Phase 3.md`](legacy/ph-03/plan.md) mục 14 |
| D-052 | Phạm vi | Hoãn M5 (giám sát và cảnh báo) khỏi Phase 3: làm khi nâng cấp hạ tầng (mỗi dự án một VM), bằng Grafana giám sát tập trung dev / prod của mọi dự án; không dựng công cụ tạm | [`Phase 3.md` M5](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 2](legacy/ph-03/checkpoint-2.md) |
| D-053 | Phạm vi | Hoãn M6 (sao lưu và thử khôi phục, đổi secret, dựng lại dev kèm dữ liệu mẫu) khỏi Phase 3: phần vận hành hạ tầng nói chung, làm khi mở rộng server cùng đợt giám sát | [`Phase 3.md` M6](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint), [Checkpoint 3](legacy/ph-03/checkpoint-3.md) |
| D-054 | Quy trình | Phát hành prod theo **bộ phiên bản**: prod ghim đúng tag từng ứng dụng trong `service/.env.prod.example` / `ui/.env.prod.example` (thay `latest`, áp dụng từ lần phát hành prod đầu tiên) — bộ phiên bản = một commit repo `plexo`; ghi chú phát hành mỗi lần trong `docs/releases/`; đổi contract qua hai lần phát hành (mở rộng → thu hẹp); migration tương thích ngược, không chạy `.down.sql` trên prod | [`release.md`](../docs/release.md), [`Phase 3.md` M7](legacy/ph-03/plan.md#3-thứ-tự-triển-khai--checkpoint) |
| D-057 | Quy trình | Áp dụng charter-kit (gắn ở `.charter/`, ghim tag) từ Phase 4: vai trò, nhánh, PR, mẫu tài liệu và kiểm thử theo kit; tài liệu Phase 1–3 giữ nguyên văn ở [`legacy/`](legacy/README.md) | [`legacy/agent-rules.md`](legacy/agent-rules.md) (quy trình cũ) |
| D-058 | Quy trình | Tiêu chuẩn code riêng của Plexo (mở rộng được theo pattern đã có, đồng nhất toàn hệ thống, sửa đúng gốc không vá tạm, đổi công nghệ chỉ khi có yêu cầu đặc thù) ghi ở `architecture.md` phần B | [`architecture.md` §8](../docs/architecture.md#8-chung) |
| D-059 | Quy trình | Báo cáo / PR của mốc chạm cấu hình hạ tầng luôn ghi việc trên server theo thứ tự: push `plexo` → `git pull` trong `/srv/plexo/<env>` → `scripts/setup-stack.sh <env>` → `infrastructure/*/setup.sh <env>` → `docker compose up -d` tầng có file đổi → rồi mới merge code service | [`deployment.md`](../docs/deployment.md) |
| D-061 | Phạm vi | Phase 2 và Phase 3 đã hoàn thành: các quyết định phạm vi / kiểm thử chỉ dành cho hai phase đó (D-032, D-041, D-042, D-056) không còn là ràng buộc cho phase sau | [`legacy/`](legacy/README.md) |

## Góp ý cho quy trình

Không có.
