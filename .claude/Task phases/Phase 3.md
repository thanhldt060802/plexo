# PHASE 3 — Trả nợ kỹ thuật, vận hành và tài liệu

> Đặc tả task cho Claude Code. Đọc kèm `.claude/CLAUDE.md`. Khi hai tài liệu mâu thuẫn, **dừng lại và hỏi**.
> Phạm vi lấy từ [Backlog](Backlog.md) (rà sau Phase 2, chốt 2026-12-22). Mục làm xong thì xóa khỏi Backlog trong cùng thay đổi.

Trạng thái: **đang làm** — M1 xong, đã duyệt (2026-12-23); M2 (bộ kiểm thử hồi quy) xong (2026-12-23); M3 (nợ kỹ thuật Caro) xong trên local (2026-12-23); M4 (CI, log, script stack) xong trên local (2026-12-23), chờ người dùng xem; M5 (giám sát) **hoãn** tới khi nâng cấp hạ tầng (2026-12-23); M6 (dữ liệu) **hoãn** tới khi mở rộng server (2026-12-23); M7 (phát hành, vận hành nghiệp vụ) xong, đã duyệt (2026-12-23); tiếp theo kiểm thử trên dev.

---

## 0. Mục tiêu

Trả nợ tích lũy qua Phase 1–2 trước khi làm ứng dụng mới (game Cờ tỷ phú — sau Phase 3):

1. **Nợ kỹ thuật** — các lỗi / thiếu sót đã biết của Caro.
2. **Nợ vận hành** — hệ thống tự báo khi có sự cố, không tự đầy ổ đĩa, dữ liệu sao lưu được và khôi phục được. *(2026-12-23: giám sát, sao lưu, đổi secret, dựng lại dev hoãn tới khi mở rộng server — M5, M6; Phase 3 còn giới hạn log và script stack.)*
3. **Nợ tài liệu và quy trình** — phát hành, vận hành nghiệp vụ, kiểm thử lặp lại được, quy trình phase chặt hơn.
4. **Thao tác stack bằng một lệnh** — chạy / tắt / gỡ môi trường (thêm theo yêu cầu người dùng).

**Không thêm yêu cầu / tính năng mới.** Hành vi người dùng thấy chỉ đổi ở chỗ sửa lỗi (mục 2.1); spec chỉ sửa khi mục đó đụng tới contract (ghi rõ ở mốc).

---

## 1. Definition of Done

Phase hoàn thành khi **mọi dòng dưới đây đạt**, kiểm chứng trong `Phase 3 - Kiểm thử.md`:

| # | Tiêu chí | Cách kiểm chứng |
|---|---|---|
| D1 | 14 mục ở mục 2 đã làm xong (mục 7 hoãn — M5; mục 8, 9, 11 hoãn — M6); 13 mục lấy từ Backlog đã xóa khỏi `Backlog.md` | Đối chiếu Backlog |
| D2 | Trận lưu Postgres lỗi được thử lại định kỳ, không cần khởi động lại service | Làm Postgres dev / local không ghi được rồi phục hồi → trận vào lịch sử |
| D3 | Khóa trận trong bộ nhớ được dọn sau khi trận kết thúc | Unit test + số khóa không tăng sau N trận |
| D4 | Tải lại trang khi đối thủ offline thấy đúng thông báo; tải lại trang không làm đối thủ thấy chớp *mất kết nối* | Test hai trình duyệt trên dev |
| D5 | Đối thủ đầu hàng trước khi trang `/play` đồng bộ xong → vẫn thấy kết quả trận đúng | Test trên dev |
| D6 | Lỗi gửi Telegram không làm job CI báo đỏ | Workflow của 5 repo source code |
| D7 | Log file BE và log container có giới hạn dung lượng | Cấu hình trong compose / service; kiểm tra trên dev |
| D8 | ~~Service chết / lỗi 5xx tăng / ổ đĩa đầy → có cảnh báo Telegram~~ — *hoãn (M5)*, không tính vào Phase 3 | — |
| D9 | ~~Sao lưu tự động hằng ngày ra ngoài server; khôi phục thử thành công lên một stack trống~~ — *hoãn (M6)*, không tính vào Phase 3 | — |
| D10 | ~~Có quy trình đổi secret; đã đổi thử một secret trên dev không gián đoạn ngoài dự kiến~~ — *hoãn (M6)*, không tính vào Phase 3 | — |
| D11 | ~~Dựng lại được dev sạch kèm dữ liệu mẫu bằng lệnh có tài liệu~~ — *hoãn (M6)*, không tính vào Phase 3 | — |
| D12 | Có quy trình phát hành nhiều repo (checklist, changelog, bộ version, thứ tự deploy, quy tắc migration) | `deployment.md` / tài liệu mới |
| D13 | Có tài liệu vận hành nghiệp vụ, mỗi thao tác đã chạy thử trên dev | Tài liệu mới trong `docs/` |
| D14 | Bộ kiểm thử hồi quy (khoảng 25 ca luồng chính — [Checkpoint 1](Phase%203%20-%20Checkpoint%201.md)) có commit, chạy một lệnh, đạt toàn bộ trên dev | Kết quả chạy trong tài liệu kiểm thử |
| D15 | Mẫu `Phase <n>.md`, bước đối chiếu spec – yêu cầu gốc, mục lục quyết định, bảng thuật ngữ đã có và được dùng | `CLAUDE.md` mục 4, file mới |
| D16 | Một lệnh để chạy / tắt / gỡ một stack (`start-stack.sh`, `stop-stack.sh`, `down-stack.sh`); gỡ stack **không mất dữ liệu** | Chạy cả ba trên local (từ đầu) và dev; `deployment.md`, `development.md` |
| D17 | Build / lint / test sạch ở mọi repo đổi; mọi thay đổi đã lên dev | CI |

---

## 2. Phạm vi

Chi tiết lý do của từng mục: [Backlog](Backlog.md).

### 2.1. Nợ kỹ thuật (`plexo-caro-game-service`, `plexo-caro-game-ui`)

1. Job thử lại định kỳ khi lưu trận vào Postgres lỗi.
2. Dọn khóa theo trận trong bộ nhớ sau khi trận kết thúc.
3. `match.state` mang trạng thái kết nối của đối thủ — **đổi contract WebSocket**, sửa [spec 0005](../../docs/specs/0005-caro-gameplay.md) và duyệt trước khi code.
4. Màn chơi hiện kết quả đúng khi trận kết thúc trước lúc trang `/play` kịp đồng bộ — có thể kèm `match.sync` trả trận vừa kết thúc (đổi contract → như mục 3).

### 2.2. Nợ vận hành

5. Bước gửi Telegram trong workflow: `continue-on-error` + retry (5 repo source code).
6. Xoay vòng log: file log BE (`/app/tmp`) và log container Docker.
7. ~~Giám sát và cảnh báo về Telegram: uptime, lỗi 5xx, ổ đĩa / RAM.~~ *(Hoãn 2026-12-23 — M5.)*
8. ~~Sao lưu định kỳ và thử khôi phục.~~ *(Hoãn 2026-12-23 — M6.)*
9. ~~Quy trình đổi secret định kỳ / khi lộ.~~ *(Hoãn 2026-12-23 — M6.)*
10. Thêm swap cho server — người dùng làm, Claude soạn hướng dẫn.
11. ~~Dựng lại dev sạch kèm dữ liệu mẫu (seed). Phần xóa tài khoản test tên rỗng **không làm** (cần API xóa User — mục 4).~~ *(Hoãn 2026-12-23 — M6.)*
18. *(Thêm 2026-12-22, người dùng yêu cầu)* Script thao tác stack bằng một lệnh, cùng cấp `scripts/setup-stack.sh`, nhận `<env>` như `setup-stack.sh`:
    - `start-stack.sh` — chạy stack: `infrastructure` → `infrastructure/postgres/setup.sh`, `infrastructure/redis/setup.sh` → `service` → `ui` (đúng các bước *Tiếp theo* mà `setup-stack.sh` đang in).
    - `stop-stack.sh` — tắt stack: `ui` → `service` → `infrastructure` (dừng container, giữ nguyên).
    - `down-stack.sh` — gỡ stack: `ui` → `service` → `infrastructure` (`docker compose down`, kèm `--profile server` ở dev / prod).
    - Cần chốt khi làm: gỡ stack **chỉ gỡ container / network, không xóa dữ liệu** (`infrastructure/*/data`, file lưu secret) — xóa dữ liệu vẫn theo cách reset trong `deployment.md`; `start-stack.sh` có `pull` image không (dev / prod); ở **local** service / UI chạy bằng `go run` / `pnpm dev` nên script chỉ thao tác `infrastructure`; có hỏi xác nhận khi `down` ở prod không.

### 2.3. Nợ tài liệu và quy trình

12. Quy trình phát hành nhiều repo.
13. Tài liệu vận hành nghiệp vụ (thao tác quản trị qua API, xử lý sự cố thường gặp).
14. Bộ kiểm thử hồi quy có commit (không chứa secret) — *(Quyết định 2026-12-23)* thu gọn khoảng 25 ca luồng chính (tiền, bảo mật, một trận Caro đầy đủ), không chuyển toàn bộ ca Phase 2.
15. Mẫu `Phase <n>.md` có Definition of Done từ đầu (file này là bản đầu tiên theo mẫu).
16. Đối chiếu spec với yêu cầu gốc khi duyệt mốc; mục lục quyết định.
17. Bảng thuật ngữ vi / en.

---

## 3. Thứ tự triển khai & checkpoint

Mốc có điểm cần chọn (công cụ, nơi lưu, repo mới) → **Checkpoint** trình phương án trước khi làm (`CLAUDE.md` mục 4). Không deploy prod (chưa có stack prod); việc vận hành làm và kiểm trên **dev**, tài liệu viết cho cả hai môi trường.

| Mốc | Nội dung | Mục | Cần chốt trước |
|---|---|---|---|
| M1 | Quy trình và tài liệu nền | 15, 16, 17 | — (duyệt bằng tài liệu) |
| M2 | Bộ kiểm thử hồi quy — làm sớm để các mốc sau chạy hồi quy | 14 | **Checkpoint**: đặt ở đâu (repo `plexo` / repo mới — repo mới theo `CLAUDE.md` mục 3), công cụ, cách đọc key |
| M3 | Nợ kỹ thuật Caro | 1, 2, 3, 4 | Sửa spec 0005 cho mục 3, 4 |
| M4 | CI, log và script stack | 5, 6, 10, 18 | Các điểm cần chốt ở mục 18 (hỏi khi làm) |
| M5 | ~~Giám sát và cảnh báo~~ — **hoãn** | 7 | [Checkpoint 2](Phase%203%20-%20Checkpoint%202.md) (không triển khai) |
| M6 | ~~Dữ liệu: sao lưu, đổi secret, dựng lại dev~~ — **hoãn** | 8, 9, 11 | [Checkpoint 3](Phase%203%20-%20Checkpoint%203.md) (không triển khai) |
| M7 | Phát hành và vận hành nghiệp vụ | 12, 13 | — (duyệt bằng tài liệu) |
| — | Kiểm thử trên dev (`Phase 3 - Kiểm thử.md`) → `Phase 3 - Tổng kết.md` | — | — |

**M1 — quy trình và tài liệu nền** (2026-12-23, đã duyệt):

- Mục 15: [`Mẫu tài liệu phase.md`](Mẫu%20tài%20liệu%20phase.md) — khung `Phase <n>.md` (Definition of Done đo được từ đầu), checkpoint, kiểm thử (thêm mục *Đối chiếu Definition of Done*), tổng kết; `CLAUDE.md` mục 4 dẫn tới.
- Mục 16: bảng *Đối chiếu yêu cầu* bắt buộc khi đưa spec ra duyệt (mẫu trong file mẫu; `CLAUDE.md` mục 4). [Quyết định](Quyết%20định.md) — mục lục 44 quyết định Phase 1–3 (ngày, loại, tóm tắt, link nơi ghi, hiệu lực); quy tắc thêm dòng trong cùng thay đổi ghi ở `CLAUDE.md` mục 4.
- Mục 17: [`docs/glossary.md`](../../docs/glossary.md) — tra cứu vi / en / mã theo nhóm, link mục *Thuật ngữ* của spec. Phát hiện 3 chỗ chưa thống nhất (*Points ticket*, *gift code*, *ván* / *trận*) — *(Quyết định 2026-12-23)* sửa theo đề xuất: *Point ticket*, *giftcode*, chỉ dùng *trận* (*ván* dành cho *ván cược*) — i18n `plexo-main-ui` / `plexo-caro-game-ui`, spec 0004 / 0005 / 0009 (dòng *Lịch sử*), prototype phòng chờ / màn chơi.
- Cập nhật: `CLAUDE.md` mục 1, 4; `README.md`; xóa 4 mục khỏi Backlog.

**M2 — bộ kiểm thử hồi quy** (2026-12-23, xong): thiết kế ở [Checkpoint 1](Phase%203%20-%20Checkpoint%201.md) — duyệt 2026-12-23: 25 ca, `tests/regression/` trong repo `plexo`, Go + `go test`.

- Mục 14: [`tests/regression/`](../../tests/regression/README.md) — 25 ca R01–R25, một lệnh `go test -count=1 . -args -env local|dev`, báo cáo markdown bằng `go run ./internal/report`; cấu hình `config.<env>.json` gitignore, sinh bằng `go run ./internal/genconfig local|dev` từ file mẫu `config.json.<env>.example` (placeholder) + file lưu secret `scripts/.secrets/<env>.env`, chặn prod; báo cáo có tổng hợp theo nhóm.
- Chạy: local 25/25 ✅ (khoảng 15 giây, 3 lượt liên tiếp), dev 25/25 ✅ (khoảng 45 giây; dev không có mùa đang diễn ra nên R22 kiểm nhánh nghỉ giữa mùa — nhánh có mùa đã đạt trên local). Dọn dữ liệu đúng: giftcode của lượt và handler test đều tắt.
- Cập nhật: `CLAUDE.md` mục 1, 2, 4 (đổi luồng có trong bộ → sửa ca cùng thay đổi; thay đổi BE lên dev và cuối phase → chạy bộ); `Mẫu tài liệu phase.md` (mục *Bộ hồi quy* trong kiểm thử); `development.md` mục 4; `README.md`; `.gitignore`; xóa mục khỏi Backlog.


**M3 — nợ kỹ thuật Caro** (2026-12-23, người dùng duyệt spec và mọi dòng ➕ / ⚠️, kèm 2 điều chỉnh: nhãn kết nối cạnh tên, `match.rated`): sửa [spec 0005](../../docs/specs/0005-caro-gameplay.md) mục 3, 5, 8.

*Thay đổi khi triển khai:* *(Quyết định 2026-12-23)* thêm `ranked` vào `match.started` / `match.state` / `match.ended` — FE cần biết trận có tính điểm để hiện *Đang tính điểm…* (trước đó không có trường nào cho biết). Sửa kèm lỗi có từ trước: mở màn chơi gửi `match.sync` hai lần, FE chỉ nhớ id lần sau nên trả lời `MATCH_NOT_FOUND` của lần đầu hiện thành lỗi đỏ — nay nhớ mọi id. Sửa thêm theo người dùng duyệt (2026-12-23): hàng tên người chơi giữ chiều cao cố định (bằng cột đồng hồ lượt), trước đó đồng hồ chuyển hàng khi đổi lượt làm bàn cờ dịch 8px — cùng loại lỗi gây đánh hụt; áp dụng cả prototype `play.html`, `replay.html`.

*Kết quả (local):* unit test caro service đạt (kể cả `-race`); bộ hồi quy 25/25; kịch bản WebSocket: kết nối lại sau 2s → đối thủ không nhận gì, mất kết nối → `opponent.disconnected` sau 5,0s, tải lại khi đối thủ offline → `opponent_online = false`, quay lại → `opponent.reconnected`; chặn ghi bảng `matches` bằng trigger → `match.ended` `ranked = true, rating = null`, gỡ trigger → `match.rated` cho cả hai trong vòng 1 phút, điểm trên ghế phòng chờ cập nhật, chi tiết trận có điểm. Trình duyệt: nhãn *Mất kết nối* / *Đang kết nối lại…* cạnh tên, bàn cờ không dịch; hộp kết quả *Đang tính điểm…* (cả sau khi tải lại) rồi tự điền điểm; mở lại `/play` của trận đã lưu hiện hộp kết quả có điểm. Kiểm thử trên dev làm cùng kiểm thử cuối phase.

| Yêu cầu gốc (mục 2.1) | Spec / cách làm | |
|---|---|---|
| 1. Job thử lại định kỳ khi lưu trận lỗi | Spec 0005 mục 3: thử lưu lại mỗi phút (`game.persist_retry_interval`) và khi khởi động; job riêng như `BetSettler` | ✅ |
| | *(Người dùng yêu cầu)* Lưu được muộn → gửi `match.rated`; hộp kết quả hiện *Đang tính điểm…* rồi điền điểm, điểm trên ghế phòng chờ cập nhật | ✅ |
| 2. Dọn khóa theo trận trong bộ nhớ | Không đổi spec: khóa đếm số người giữ, hết người giữ thì xóa; unit test | ✅ |
| 3. `match.state` mang trạng thái kết nối của đối thủ — tải lại trang khi đối thủ offline không thấy thông báo | `match.started` / `match.state` thêm `opponent_online` (`null` với trận máy) | ✅ |
| 3. (cùng mục) tải lại trang làm đối thủ thấy chớp *mất kết nối* | Mất kết nối quá 5 giây (`game.opponent_offline_grace`) mới gửi `opponent.disconnected` | ✅ |
| | *(Người dùng yêu cầu)* Nhãn *Mất kết nối* chỉ cạnh tên đối thủ, bỏ thông báo trên bàn cờ (bàn cờ bị đẩy xuống → đánh hụt) | ✅ |
| | *Đang kết nối lại…* cũng thành nhãn cạnh tên mình | ➕ đã duyệt |
| 4. Màn chơi hiện kết quả đúng khi trận kết thúc trước lúc `/play` kịp đồng bộ — *có thể kèm `match.sync` trả trận vừa kết thúc* | **Không đổi `match.sync`**: gặp `MATCH_NOT_FOUND` thì FE đọc chi tiết trận (REST, đã có `rating`, `stake`) và hiện hộp kết quả | ⚠️ đã duyệt |
| | Áp dụng cả khi mở lại đường dẫn `/play` của trận cũ (trước đây: *Trận đấu không còn diễn ra*) | ➕ đã duyệt |

**M4 — CI, log và script stack** (2026-12-23, người dùng duyệt kế hoạch kèm 2 điều chỉnh: file log BE xoay vòng theo ngày / giờ **và** theo dung lượng, dọn log là việc của hạ tầng; server đã có swap 2 GB).

| Yêu cầu gốc | Cách làm | |
|---|---|---|
| 5. Bước gửi Telegram: `continue-on-error` + retry (5 repo) | `continue-on-error: true` + `curl --retry 3 --retry-all-errors --retry-delay 5 --max-time 30` ở mọi bước Telegram (`notification.yaml`, `release.yaml`) | ✅ |
| | Áp dụng **8 repo** (7 repo source code + `plexo-common-go`) — Backlog ghi 5 là thiếu | ⚠️ đã duyệt |
| 6. Xoay vòng file log BE (`/app/tmp`) | `plexo-common-go/logger`: `log.rotate` (`daily` / `hourly` → `console-2026-12-23.log` / `console-2026-12-23-15.log`) + `log.max_size_mb` (vượt thì sang `console-2026-12-23.1.log`…; khởi động lại trong kỳ ghi tiếp phần cuối); tự viết, không thêm thư viện; dev / prod: `daily`, 100 MB | ✅ |
| | *(Người dùng yêu cầu)* Service không xóa log; `scripts/clean-logs.sh <env> [--days N]` (mặc định 14, xóa trong container vì file thuộc root) + dòng cron hằng tuần trong `deployment.md`. *(Quyết định 2026-12-23)* Mọi cron của Plexo đặt trong crontab của **root**, output ra `/var/log/plexo-<env>-<việc>.log` (không ghi vào bản clone), liệt kê ở mục [*Cron*](../../docs/deployment.md#cron); dev đã cài | ✅ |
| 6. Log container Docker | Khối `x-logging` (json-file, 10 MB × 3) cho mọi container trong 3 file compose | ✅ |
| 10. Swap cho server | Server đã có `/swapfile` 2 GB (kiểm tra 2026-12-23); chỉ thêm hướng dẫn cho server mới vào `deployment.md` | ✅ |
| 18. `start-stack.sh` / `stop-stack.sh` / `down-stack.sh <env>` | Đúng thứ tự Phase 3; hàm chung trong `scripts/lib/stack.sh`; kiểm tra `STACK_NAME` mọi tầng; không hỏi tương tác | ✅ |
| 18. Chốt: `down` không xóa dữ liệu | `docker compose down` không `-v`; dữ liệu là thư mục bind mount | ✅ |
| 18. Chốt: `start` có pull không | Mặc định không; cờ `--pull` cho image service / ui | ➕ đã duyệt |
| 18. Chốt: local | Chỉ Postgres / Redis (BE / FE chạy tay bằng `go run` / `pnpm dev`) | ✅ |
| 18. Chốt: `down` prod có xác nhận không | Cờ `--yes` bắt buộc (không hỏi tương tác) | ➕ đã duyệt |

*Kết quả (local):* unit test logger (đổi kỳ, theo giờ, chia theo dung lượng, khởi động lại ghi tiếp phần cuối / mở phần mới khi đầy, không xoay vòng giữ một file) đạt, kể cả `-race`; `golangci-lint` sạch; 5 service build / vet đạt với `go.work`; `plexo-notification-service` chạy thật ghi `console-2026-12-23-15.log` (`hourly`). Script trên stack local: `stop` → `down` → `start` — dữ liệu còn nguyên (70 User). Bản sao stack dev chạy trên máy local (bỏ token tunnel): `start --pull` lên đủ 3 tầng (4 / 5 / 2 container), `/health` 4 BE đạt; `stop` → `start`, `down` (0 container còn lại) → `start`, dữ liệu giữ nguyên; `clean-logs --days 14` xóa đúng file cũ, giữ file mới; `down prod` thiếu `--yes`, `--days 0`, `clean-logs local` đều bị chặn. Log container `max-size 10m, max-file 3`. 8 repo: YAML hợp lệ, mọi bước Telegram có `continue-on-error`. Bộ hồi quy 25/25. Chạy trên dev làm cùng kiểm thử cuối phase. Phát hành `plexo-common-go` `v0.1.4`; 5 BE nâng lên `v0.1.4` (`plexo-notification-service` từ `v0.1.0`), build / vet / test / lint đạt khi tắt `go.work`.

*Phát hiện:* Postgres khởi động lại khi service đang chạy → mỗi kết nối cũ trong pool trả lỗi 500 (`57P01`) ở lần dùng đầu — có từ trước, ghi vào [Backlog](Backlog.md).

**M5 — giám sát và cảnh báo** (2026-12-23, **hoãn**): Claude soạn nháp [Checkpoint 2](Phase%203%20-%20Checkpoint%202.md) (Gatus + script + GitHub Actions; người dùng chưa đọc, chưa duyệt). *(Quyết định 2026-12-23)* Người dùng hoãn: đích là **Grafana giám sát tập trung** cho dev và prod của nhiều dự án; hạ tầng hiện tại hạn chế (2 nhân, RAM 1,9 GB), dự kiến năm sau nâng cấp hạ tầng, mỗi dự án một VM (một VM cho Plexo) — làm giám sát khi đó. Không dựng công cụ tạm. Mục chuyển lại [Backlog](Backlog.md); tiêu chí D8 không tính vào Phase 3.

**M6 — sao lưu, đổi secret, dựng lại dev** (2026-12-23, **hoãn**): Claude soạn nháp [Checkpoint 3](Phase%203%20-%20Checkpoint%203.md) (sao lưu mã hóa ra R2 / B2, thử khôi phục tự động, `rotate-secret.sh`, `reset-stack.sh` + dữ liệu mẫu qua API; người dùng chỉ xem tóm tắt trong chat, chưa đọc file, chưa duyệt). *(Quyết định 2026-12-23)* Người dùng hoãn: đây là phần vận hành hạ tầng nói chung, làm khi mở rộng server (cùng đợt với giám sát — M5). Các mục chuyển lại [Backlog](Backlog.md); tiêu chí D9, D10, D11 không tính vào Phase 3.

**M7 — phát hành và vận hành nghiệp vụ** (2026-12-23, người dùng duyệt tài liệu và mọi dòng ➕): [`docs/release.md`](../../docs/release.md) + [`docs/releases/`](../../docs/releases/README.md) (mục 12), [`docs/operations.md`](../../docs/operations.md) (mục 13).

| Yêu cầu gốc ([Backlog](Backlog.md)) | Cách làm | |
|---|---|---|
| 12. Checklist phát hành | `release.md` mục 5: trước khi tag / phát hành / sau khi deploy | ✅ |
| 12. Ghi chú phát hành / changelog mỗi version | Một file mỗi lần phát hành prod trong `docs/releases/` (mẫu trong README); không changelog riêng từng repo — lịch sử nghiệp vụ ở dòng *Lịch sử* của spec | ✅ |
| 12. Bộ version đi cùng nhau giữa các repo phụ thuộc | `release.md` mục 1: prod **ghim đúng tag** trong `service/.env.prod.example` / `ui/.env.prod.example` thay cho `latest` → bộ phiên bản = một commit repo `plexo`; rollback cả bộ = quay commit đó | ➕ đã duyệt (đổi cách deploy prod: trước đây `latest`; file mẫu đổi ở lần phát hành prod đầu tiên) |
| 12. Thứ tự deploy khi đổi contract nội bộ | `release.md` mục 2: sơ đồ phụ thuộc, bên được gọi trước bên gọi, FE sau BE; đổi contract qua hai lần phát hành (mở rộng → thu hẹp); ngoại lệ đường dẫn handler giftcode | ✅ |
| 12. Quy tắc migration an toàn; khi nào dùng `.down.sql` | `release.md` mục 3: bảng được / phải tách hai lần phát hành; `.down.sql` chỉ dùng local / dev, không chạy trên prod | ✅ |
| | `release.md` mục 6: phát hành `plexo-common-go` | ➕ đã duyệt |
| 13. Tài liệu "việc → lệnh → kiểm tra": tạo giftcode / mùa, xử lý lượt nhập lỗi, gọi lại phần quà, tắt handler… | `operations.md` mục 1 (lấy admin key, biến shell không lộ key), mục 2: giftcode, lượt nhập + gọi lại (cả gọi lại hàng loạt), handler, mùa, ứng dụng mở rộng, tra cứu | ✅ |
| 13. Xử lý sự cố thường gặp (wallet chết thì giftcode / cược ra sao, gift retry hết hạn…) | `operations.md` mục 3: bảng 14 trường hợp sự cố — triệu chứng, hệ thống tự làm gì, xử lý | ✅ |

*Kết quả (local):* chạy từng lệnh của `operations.md` mục 2 trên stack local, đạt: tạo code PXC + vé, tạo hàng loạt, tìm / xem / sửa / tắt code; nhập code → xem lượt nhập; handler sai đường dẫn → lượt nhập `failed` (`last_error` 404) → sửa URL → vòng gọi lại hàng loạt → `succeeded`; gọi lại lượt đã đủ quà → `409 GIFT_REDEMPTION_NOT_RETRYABLE`; tạo / đổi tên / đổi lịch / xóa mùa; thêm / sửa / xóa ứng dụng mở rộng; tra User, thống kê. Dữ liệu test có tiền tố `TESTOPS` / `test.ops` (đã tắt). Sửa khi chạy thử: bảng xếp hạng của mùa chỉ cho người dùng đăng nhập (không nhận admin key) — bỏ lệnh đó khỏi tài liệu. Chạy trên dev (D13) làm cùng kiểm thử cuối phase.

---

## 4. Ngoài phạm vi Phase 3

Vẫn nằm trong [Backlog](Backlog.md):

- **Yêu cầu / tính năng mới** (cần chốt nghiệp vụ): đổi / quên mật khẩu, xóa tài khoản; giới hạn đăng nhập sai; chính sách quyền riêng tư, điều khoản; quản trị xem bảng xếp hạng / chi tiết trận; phân quyền, quản lý API key. Các mục này phải xong **trước khi lên prod**.
- **Cải tiến kiến trúc lớn**, chưa cần ở quy mô hiện tại: nhiều instance `plexo-caro-game-service`; sự kiện `user.registered` qua message queue.
- Game Cờ tỷ phú (sau Phase 3); deploy prod (sau Cờ tỷ phú).
- Giám sát và cảnh báo (mục 7, hoãn từ M5): làm khi nâng cấp hạ tầng, bằng Grafana tập trung.
- Sao lưu và thử khôi phục, đổi secret, dựng lại dev kèm dữ liệu mẫu (mục 8, 9, 11, hoãn từ M6): làm khi mở rộng server.
