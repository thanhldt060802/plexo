# REQ-0002 — Không vào được game khi khởi tạo dữ liệu thất bại

| | |
|---|---|
| **Trạng thái** | Đã phủ đủ |
| **Tạo** | 2026-12-31 · chủ dự án |
| **Duyệt** | 2027-01-01 · REQ-0002 — chủ dự án duyệt đối chiếu cùng SPEC-0013 |
| **Cập nhật** | 2027-01-01 · REQ-0002 — Đã phủ đủ: SPEC-0013 chốt cách thử lại và chờ session.ready |
| **Spec** | [SPEC-0013](../specs/SPEC-0013-caro-game-entry.md) |
| **Liên quan** | [REQ-0001](REQ-0001-caro-game-style-ui.md) · Backlog: message queue khi User đăng ký (kiểm tra ví khi vào game làm cùng mục này, phase sau) |

## Nguyên văn yêu cầu

"... hoặc thay bằng việc bạn rà soát lại luồng khi user tạo tài khoản, vào game lúc đó dữ liệu được khởi tạo lần đầu nếu khởi tạo thất bại phải đảm bảo không thể vào được game."

## Bổ sung 2026-12-31

"hmm nghĩ lại thì thấy nó hợp lý với các ứng dụng game nhưng chưa hợp lý với "ví"tôi nghĩ backlog 10 vẫn nên giữ lại, cập nhật lại thông tin cho backlog 10 là:
* bỏ luồng tạo ví lần đầu khi vào ví.
* cấp 1 API cho admin dùng để sync tất cả user qua wallet-service khởi tạo dữ liệu ví lần đầu nếu chưa có dùng message queue.
* đồng thời thêm luồng async user vừa tạo qua wallet-service để khởi tạo dữ liệu ví lần đầu."

"Để phase sau"

"à nhớ thêm vào 1 ý chỗ backlog 10 là kiểm tra khi vào game phải có dữ liệu user của game kèm với có ví nữa thì mới vào được"

Ghi chú (spec-writer): đoạn thứ hai trả lời câu hỏi đưa backlog 10 vào Phase 4 hay phase sau. Phần ví (tạo ví qua message queue, kiểm tra có ví khi vào game) thuộc backlog 10, phase sau; REQ này chỉ phủ dữ liệu người chơi của game ([SPEC-0013](../specs/SPEC-0013-caro-game-entry.md)).

## Lịch sử

| Ngày | Nguồn | Thay đổi | Duyệt |
|---|---|---|---|
| 2027-01-01 | REQ-0002 | Bản đầu, tách SPEC-0013 | |
| 2027-01-01 | REQ-0002 | Bổ sung 2026-12-31: thay bản tóm tắt bằng nguyên văn | |
| 2027-01-01 | REQ-0002 | Đã phủ đủ: SPEC-0013 chốt cách thử lại và chờ session.ready | 2027-01-01 |
