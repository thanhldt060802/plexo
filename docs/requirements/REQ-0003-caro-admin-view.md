# REQ-0003 — Quản trị xem bảng xếp hạng và chi tiết trận Caro

| | |
|---|---|
| **Trạng thái** | Đã phủ đủ |
| **Tạo** | 2027-01-01 · chủ dự án |
| **Duyệt** | 2027-01-01 · REQ-0003 — chủ dự án duyệt đối chiếu cùng SPEC-0006 và SPEC-0010 |
| **Cập nhật** | 2027-01-01 · REQ-0003 — Bổ sung 2027-01-01: chốt Q1–Q5 theo gợi ý, Đã phủ đủ |
| **Spec** | [SPEC-0006](../specs/SPEC-0006-caro-history-and-stats.md), [SPEC-0010](../specs/SPEC-0010-caro-ranking.md) |
| **Liên quan** | Backlog 9 (đưa vào Phase 4, phần B9c), [Phase 2 Checkpoint 2](../../task-phases/legacy/ph-02/checkpoint-2.md#thay-đổi-khi-triển-khai-2026-12-22) |

## Nguyên văn yêu cầu

"Chọn cách A"

Ghi chú (spec-writer): câu trên là lời chủ dự án trả lời câu hỏi của `orchestrator` khi lập kế hoạch Phase 4. Cách A: `spec-writer` cập nhật SPEC-0006 và SPEC-0010 (quyền quản trị, format góc nhìn quản trị, *Contract đề xuất*), chủ dự án duyệt trước khi mốc M4 bắt đầu.

Nội dung cần làm lấy từ Backlog 9 (chép lại khi đưa vào Phase 4): "*Kỹ thuật (tồn đọng từ Phase 1)* · **Quản trị xem bảng xếp hạng / chi tiết trận caro** — `plexo-admin-service`, `plexo-caro-game-service`, `plexo-common-go`. Bỏ khỏi Phase 2 Checkpoint 2 (`task-phases/legacy/ph-02/checkpoint-2.md` mục *Thay đổi khi triển khai*): caro tra tên User bằng cách dùng lại token phiên của người xem (`GET /admin/v1/users`), quản trị không có token; chi tiết trận đang theo góc nhìn "của mình". Hướng: API nội bộ tra User của admin-service (`X-Internal-Key`, thay luôn việc dùng lại token người chơi giữa các service) + format chi tiết trận cho quản trị; cần checkpoint riêng."

## Bổ sung 2027-01-01

"Đồng ý cả 5"

Ghi chú (spec-writer): câu trên trả lời 5 câu hỏi khi viết spec, chọn đúng phương án gợi ý: Q1 quản trị xem mọi trận đã kết thúc (cả với máy), không xem trận đang diễn ra; Q2 các trường "của mình" để `null`, thêm `ratings {x, o}` chỉ khi quản trị gọi, người chơi vẫn chỉ thấy điểm của mình; Q3 bảng xếp hạng cho quản trị như người dùng (top 100, `me` = `null`), xem đủ bảng / phân trang / tra hạng một User để Backlog; Q4 danh sách trận / lịch sử của một User cho quản trị để Backlog; Q5 chỉ API, không có giao diện quản trị.

## Đối chiếu

| Ý trong yêu cầu | Spec / mục | Trạng thái |
|---|---|---|
| Quản trị (`X-Admin-Key`) xem chi tiết trận Caro | SPEC-0006 §Xem lại trận — quản trị | Đã tách spec |
| Format chi tiết trận cho quản trị (không theo góc nhìn "của mình") | SPEC-0006 §Xem lại trận — quản trị, §Contract đề xuất | Đã tách spec |
| Quản trị xem bảng xếp hạng một mùa | SPEC-0010 §Bảng xếp hạng — quản trị, §Contract đề xuất | Đã tách spec |
| *(Bổ sung 2027-01-01)* Quản trị không xem trận đang diễn ra; điểm hai bên chỉ quản trị thấy | SPEC-0006 §Quản trị xem chi tiết trận, SPEC-0010 §Quản trị xem bảng xếp hạng và điểm trong trận | Đã tách spec |
| *(Bổ sung 2027-01-01)* Bảng xếp hạng cho quản trị như người dùng; xem đủ bảng, tra hạng User, danh sách trận của User để Backlog | SPEC-0010 §Quản trị xem bảng xếp hạng và điểm trong trận, §Ngoài phạm vi; SPEC-0006 §Ngoài phạm vi | Đã tách spec |
| *(Bổ sung 2027-01-01)* Chỉ API, không có giao diện quản trị | SPEC-0006, SPEC-0010 (mục quản trị) | Đã tách spec |
| API nội bộ tra User của admin-service, thay việc dùng lại token người chơi giữa các service | Kỹ thuật nội bộ, không đổi nghiệp vụ (Phase 4 M1–M3); SPEC-0006 §Lịch sử trận ghi tên vẫn lấy tại thời điểm xem | Đã tách spec |

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | REQ-0003 | Bản đầu, sửa SPEC-0006 và SPEC-0010 | |
| 2027-01-01 | REQ-0003 | Bổ sung 2027-01-01: chốt Q1–Q5 theo gợi ý, Đã phủ đủ | 2027-01-01 |
