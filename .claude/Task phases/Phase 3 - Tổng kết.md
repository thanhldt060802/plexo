# PHASE 3 — Tổng kết

> Kết quả thực hiện [`Phase 3.md`](Phase%203.md) — trả nợ kỹ thuật, vận hành và tài liệu. Hoàn thành **2026-12-24**.
> Căn cứ: [Phase 3 - Kiểm thử](Phase%203%20-%20Ki%E1%BB%83m%20th%E1%BB%AD.md) trên dev — **52 / 52 ✅** (bộ hồi quy 25 ca + 27 ca phần đổi trong phase), 0 ❌, 0 ⚠️, 0 ⏭. Thiết kế: [Checkpoint 1](Phase%203%20-%20Checkpoint%201.md) (bộ hồi quy); [Checkpoint 2](Phase%203%20-%20Checkpoint%202.md), [Checkpoint 3](Phase%203%20-%20Checkpoint%203.md) là bản nháp của hai mốc đã hoãn (không triển khai).

## 1. Definition of Done

| # | Tiêu chí | Trạng thái | Căn cứ |
|---|---|---|---|
| D1 | 14 mục ở mục 2 đã làm (mục 7 hoãn — M5; 8, 9, 11 hoãn — M6); 13 mục lấy từ Backlog đã xóa khỏi Backlog | ✅ | Backlog không còn mục `[Phase 3]`; 4 mục hoãn chuyển lại Backlog kèm ghi chú |
| D2 | Trận lưu Postgres lỗi được thử lại định kỳ, không cần khởi động lại service | ✅ | Kiểm thử P3-01: trên dev trận xếp hạng lưu lỗi `57P01` sau khi Postgres khởi động lại → job thử lại lưu được sau 32 giây, đủ điểm; `match.rated` kiểm ở local (M3) |
| D3 | Khóa trận trong bộ nhớ được dọn sau khi trận kết thúc | ✅ | P3-02: unit test + 200 trận (5 cách kết thúc, nước đi đồng thời) số khóa luôn 0, kiểm ngược bắt được lỗi — chạy ở local (khóa nằm trong bộ nhớ, chủ dự án chấp nhận kết quả local); trên dev trạng thái trận trong Redis được dọn hết |
| D4 | Tải lại trang khi đối thủ offline thấy đúng thông báo; tải lại không làm đối thủ thấy chớp *mất kết nối* | ✅ | P3-03 – P3-07 (WS + trình duyệt) |
| D5 | Đối thủ đầu hàng trước khi `/play` đồng bộ xong → vẫn thấy kết quả đúng | ✅ | P3-08 – P3-10 |
| D6 | Lỗi gửi Telegram không làm job CI báo đỏ | ✅ | P4-02 — 8 repo |
| D7 | Log file BE và log container có giới hạn dung lượng | ✅ | P4-03 (xoay vòng theo ngày, 100 MB), P4-04 (11/11 container 10 MB × 3), cron dọn log (P4-07) |
| D8–D11 | Giám sát; sao lưu; đổi secret; dựng lại dev | — | **Hoãn** (M5, M6) — không tính vào Phase 3 |
| D12 | Quy trình phát hành nhiều repo | ✅ | [`release.md`](../../docs/release.md), [`releases/`](../../docs/releases/README.md) |
| D13 | Tài liệu vận hành nghiệp vụ, mỗi thao tác đã chạy trên dev | ✅ | [`operations.md`](../../docs/operations.md); P7-01 – P7-09 |
| D14 | Bộ kiểm thử hồi quy có commit, một lệnh, đạt toàn bộ trên dev | ✅ | [`tests/regression/`](../../tests/regression/README.md); 25/25 ở ba lượt trên dev (ngoài mùa, trong mùa, sau khi gỡ / chạy lại stack) |
| D15 | Mẫu phase, đối chiếu spec – yêu cầu gốc, mục lục quyết định, bảng thuật ngữ | ✅ | [`Mẫu tài liệu phase.md`](M%E1%BA%ABu%20t%C3%A0i%20li%E1%BB%87u%20phase.md) (file `Phase 3.md` này là bản đầu tiên theo mẫu), bảng *Đối chiếu yêu cầu* ở M3 / M4 / M7, [`Quyết định.md`](Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md), [`glossary.md`](../../docs/glossary.md) |
| D16 | Một lệnh chạy / tắt / gỡ stack; gỡ không mất dữ liệu | ✅ | Local (M4); dev: chủ dự án chạy `setup` / `start` / `stop` / `down` (P4-05, P4-06) — số liệu trước / sau khớp, bộ hồi quy 25/25 |
| D17 | Build / lint / test sạch ở mọi repo đổi; mọi thay đổi đã lên dev | ✅ | P4-01 — CI (build / lint / test) chạy ở mỗi lần push `develop`, CD đã deploy cả 7 repo; BE còn chạy build / vet / test / `golangci-lint` ở local (M3, M4, kể cả khi tắt `go.work`) |

Phiên bản cuối trên dev (`develop`): admin `0574edb`, caro `b446120`, wallet `e5a9c4f`, gift `a9235d0`, notification `feaae89`, main-ui `3673fa4`, caro-ui `516a143`; `plexo-common-go` `v0.1.4` (cả 5 BE).

## 2. Điểm khác so với yêu cầu / thiết kế ban đầu

Đều đã thống nhất trong lúc làm; chi tiết và ngày quyết định ở đoạn của từng mốc trong `Phase 3.md` và [`Quyết định.md`](Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md) (#42–#55).

| Nội dung | Ban đầu | Kết quả |
|---|---|---|
| Phạm vi vận hành | Giám sát / cảnh báo (mục 7), sao lưu (8), đổi secret (9), dựng lại dev (11) | **Hoãn** (M5, M6): làm khi nâng cấp / mở rộng hạ tầng, giám sát bằng Grafana tập trung cho nhiều dự án. Checkpoint 2, 3 giữ làm bản nháp, chưa duyệt |
| Script stack (mục 18) | Không có trong Backlog | Thêm theo yêu cầu: `start` / `stop` / `down-stack.sh`; `start` mặc định không pull (cờ `--pull`); `down` prod bắt buộc `--yes`; local chỉ Postgres / Redis |
| Bộ hồi quy (mục 14) | Chuyển bộ kiểm thử Phase 2 | Thu gọn 25 ca luồng chính, Go `go test`, trong repo `plexo` |
| Trạng thái kết nối đối thủ (mục 3) | `match.state` mang trạng thái kết nối | `opponent_online` ở `match.started` / `match.state`; báo mất kết nối sau 5 giây; nhãn *Mất kết nối* / *Đang kết nối lại…* đặt cạnh tên (không đẩy bàn cờ) |
| Kết quả khi trận kết thúc trước lúc đồng bộ (mục 4) | Có thể đổi `match.sync` | Không đổi `match.sync`: FE đọc chi tiết trận qua REST; áp dụng cả khi mở lại `/play` của trận cũ |
| Lưu trận lỗi (mục 1) | Job thử lại | Thêm `match.rated` và `ranked` (FE hiện *Đang tính điểm…* rồi tự điền điểm) |
| Telegram trong CI (mục 5) | 5 repo | 8 repo (7 repo source code + `plexo-common-go`) |
| Log BE (mục 6) | Xoay vòng log | Xoay vòng theo ngày / giờ **và** theo dung lượng (tự viết trong `plexo-common-go/logger`, `v0.1.4`); service không xóa log — `clean-logs.sh` + cron; mọi cron đặt trong crontab của root (mục *Cron* trong `deployment.md`) |
| Phát hành prod (mục 12) | Quy trình nhiều repo | Prod ghim đúng tag thay cho `latest` (áp dụng từ lần phát hành prod đầu tiên); ghi chú phát hành mỗi lần trong `docs/releases/`; thêm mục phát hành `plexo-common-go` |
| Thuật ngữ (mục 17) | Bảng thuật ngữ | Kèm sửa 3 chỗ chưa thống nhất trong UI / spec / prototype: *Point ticket*, *giftcode*, *trận* |
| Ngoài kế hoạch | — | Git qua SSH host `personal-github` cho mọi repo (tài liệu `development.md`) |

## 3. Lỗi phát hiện khi kiểm thử

Không có lỗi ở phần Phase 3 thay đổi. Hai vấn đề có từ trước, ghi vào [Backlog](Backlog.md):

| # | Vấn đề | Xử lý |
|---|---|---|
| 1 | `plexo-caro-game-service`: sau một lần kiểm tra lại phiên lỗi tạm, WebSocket ngừng ping / kiểm tra lại phiên (`keepAlive` thoát vòng lặp) — có từ Phase 1 | Mục mới trong Backlog |
| 2 | Kết nối cũ trong pool lỗi `57P01` sau khi Postgres khởi động lại (vài lỗi 500 / 503 trong vài giây) — đã biết từ M4 | Bổ sung bằng chứng dev vào mục có sẵn |

## 4. Tồn đọng và đề xuất

- [Backlog](Backlog.md): giám sát và cảnh báo, sao lưu và thử khôi phục, đổi secret, dựng lại dev kèm dữ liệu mẫu (hoãn từ M5, M6); hai mục kỹ thuật ở mục 3; dữ liệu test không dọn được trên dev (thêm mùa `TEST Claude D2 Phase 3`).
- Các mục **[Trước prod]** (đổi / quên mật khẩu, xóa tài khoản, giới hạn đăng nhập sai, quyền riêng tư / điều khoản, quản trị xem bảng xếp hạng, phân quyền) vẫn phải xong trước khi có người dùng thật — [`Phase 3.md` mục 4](Phase%203.md#4-ngoài-phạm-vi-phase-3).
- Tiếp theo theo kế hoạch: game Cờ tỷ phú, rồi deploy prod.

## 5. Việc của chủ dự án

- Push repo `plexo` (tài liệu kiểm thử, tổng kết, Backlog) — không có thay đổi cấu hình, không cần chạy gì trên server.
- Dữ liệu test của Claude trên dev (tài khoản `claude_*`, giftcode / handler / mùa tiền tố `TEST` / `test.`, đã tắt / kết thúc / xóa): danh sách ở file ghi chú môi trường test (không commit); giữ lại để test các phase sau.
