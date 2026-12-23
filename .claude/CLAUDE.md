# CLAUDE.md — Plexo Workspace

Phạm vi, quy trình và bản đồ tài liệu cho mọi session Claude Code trong workspace Plexo. Thư mục gốc workspace chính là repo `plexo` (file này: `.claude/CLAUDE.md`). **Đọc toàn bộ trước khi thực hiện bất kỳ thay đổi nào.**

Plexo là dự án cá nhân, đang ở giai đoạn đầu; phạm vi gồm **Backend (BE), Frontend (FE) và DevOps**. Các repository source code nằm trong `src/` của repo `plexo` (thư mục bị ignore, mỗi repo một git riêng): `src/plexo-common-go/`, `src/plexo-admin-service/`, `src/plexo-caro-game-service/`, `src/plexo-notification-service/`, `src/plexo-wallet-service/`, `src/plexo-gift-service/`, `src/plexo-main-ui/`, `src/plexo-caro-game-ui/`.

---

## 1. Bản đồ tài liệu (nguồn sự thật)

Mọi kiến thức về dự án nằm trong repo `plexo` — **đọc tài liệu liên quan trước khi làm**, không suy đoán từ trí nhớ.

| Khi cần | Đọc |
|---|---|
| Kiến trúc tổng thể, routing, môi trường, xác thực, dữ liệu | [`docs/architecture.md`](../docs/architecture.md) — phần A |
| **Quy ước code / hạ tầng** (BE Go, FE Next.js, CI/CD, đặt tên…) | [`docs/architecture.md`](../docs/architecture.md) — phần B (**nguồn duy nhất của quy ước**) |
| **Nghiệp vụ đã chốt** (quy tắc, luồng, trạng thái, lỗi, contract REST / WebSocket) — mỗi cụm nghiệp vụ một file | [`docs/specs/`](../docs/specs/README.md) |
| **Prototype giao diện** (HTML tĩnh, mỗi spec có UI một thư mục; chốt trước khi code FE) | [`docs/prototypes/`](../docs/prototypes/README.md) |
| Làm việc với một repo cụ thể (mục đích, API, dữ liệu, cấu hình) | [`docs/repositories/<repo>.md`](../docs/repositories/) |
| Chạy local | [`docs/development.md`](../docs/development.md) |
| Server, Cloudflare, GitHub, runner, phát hành, vận hành, cron | [`docs/deployment.md`](../docs/deployment.md) |
| Phát hành nhiều repo lên prod (bộ phiên bản, thứ tự deploy, migration an toàn, checklist, ghi chú phát hành) | [`docs/release.md`](../docs/release.md), [`docs/releases/`](../docs/releases/README.md) |
| Thao tác quản trị qua API (giftcode, lượt nhập lỗi, mùa, ứng dụng mở rộng), xử lý sự cố nghiệp vụ | [`docs/operations.md`](../docs/operations.md) |
| Tồn đọng kỹ thuật, cải tiến, việc vận hành chưa làm (thêm / xóa mục trong cùng thay đổi) | [`Task phases/Backlog.md`](Task%20phases/Backlog.md) |
| Task từng phase: yêu cầu, quá trình làm, quyết định / thay đổi trong lúc làm, đầu ra | [`Task phases/`](Task%20phases/) (`Phase <n>.md`, checkpoint, kiểm thử, tổng kết, `Backlog.md`) — khung: [`Mẫu tài liệu phase.md`](Task%20phases/M%E1%BA%ABu%20t%C3%A0i%20li%E1%BB%87u%20phase.md) |
| Vì sao hệ thống như hiện nay — mục lục mọi quyết định đã chốt (ngày, nội dung, link tới nơi ghi) | [`Task phases/Quyết định.md`](Task%20phases/Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md) |
| Thuật ngữ vi / en, mã dùng trong API / DB (dùng thống nhất trong spec, UI, i18n) | [`docs/glossary.md`](../docs/glossary.md) |
| Bộ kiểm thử hồi quy (25 ca luồng chính, chạy một lệnh trên local / dev) | [`tests/regression/`](../tests/regression/README.md) |
| Kết quả kiểm thử của phase (ca test, hành động, mong đợi, đạt / lỗi, lỗi phát hiện) | `Task phases/Phase <n> - Kiểm thử.md` |
| Giới thiệu dự án | [`README.md`](../README.md) |

Đọc tối thiểu theo loại việc:

- **BE**: `architecture.md` (A + mục 8–13) → spec nghiệp vụ liên quan trong `docs/specs/` → `docs/repositories/<repo>.md` → code liên quan.
- **FE**: `architecture.md` (A + mục 8, 14) → spec nghiệp vụ liên quan trong `docs/specs/` → prototype của spec trong `docs/prototypes/` → `docs/repositories/<repo>.md` (cả repo BE mà nó gọi) → code liên quan.
- **DevOps**: `architecture.md` (mục 3, 9–11) → `deployment.md` → file trong `infrastructure|service|ui|scripts`.
- **Phase mới**: yêu cầu của phase trong `Task phases/` → tổng kết phase trước → spec nghiệp vụ bị ảnh hưởng trong `docs/specs/` → các tài liệu trên. Nghiệp vụ chốt trong phase được ghi vào `docs/specs/` (thêm / sửa file, dòng *Lịch sử*); phase có UI mới / đổi UI: vẽ prototype trong `docs/prototypes/` và **chốt với người dùng trước khi code FE**; file trong `Task phases/` chỉ dẫn link, không chép lại.

---

## 2. Phạm vi repository

| Repository | Loại | Trạng thái | Vai trò |
|---|---|---|---|
| `plexo` | Tài liệu / DevOps | Đang dùng | Tài liệu dự án, `.claude/`; docker-compose hạ tầng (Traefik, Cloudflare Tunnel, Postgres, Redis), cấu hình deploy BE / FE, `scripts/setup-stack.sh` và script chạy / tắt / gỡ stack, dọn log; bộ kiểm thử hồi quy `tests/regression/`. |
| `plexo-common-go` | Thư viện Go | Đang dùng | Code hạ tầng dùng chung cho mọi repo BE (module `github.com/thanhldt-plexo/plexo-common-go`, phát hành bằng tag). |
| `plexo-notification-service` | BE (Go) | Đã khởi tạo, chưa có nghiệp vụ | Các tính năng liên quan đến thông báo. |
| `plexo-admin-service` | BE (Go) | Hoàn thành Phase 3 | User dùng chung, xác thực tập trung (login / logout / verify), resource dùng chung (`extension-apps`). |
| `plexo-caro-game-service` | BE (Go) | Hoàn thành Phase 3 | Game Caro: tham chiếu User, trận đấu, bot, phòng chờ (Đấu / phòng tự tạo), cược PXC, điểm xếp hạng theo mùa, vé điểm, realtime, lịch sử, API thống kê. |
| `plexo-wallet-service` | BE (Go) | Hoàn thành Phase 3 | Ví Plexo Coin (PXC): số dư, giao dịch, giữ / chia / hủy cược; API nội bộ cho service khác. |
| `plexo-gift-service` | BE (Go) | Hoàn thành Phase 3 | Giftcode: handler trao quà, giftcode nhiều phần quà, nhập code (mỗi người một lần), tự gọi lại phần quà lỗi. |
| `plexo-main-ui` | FE (Next.js) | Hoàn thành Phase 3 | Ứng dụng chính: đăng nhập, đăng ký, đăng xuất, danh sách ứng dụng mở rộng, ví Plexo Coin, nhập giftcode. |
| `plexo-caro-game-ui` | FE (Next.js) | Hoàn thành Phase 3 | Giao diện game Caro (layout Đấu trường): chơi với bot, phòng chờ, chơi online, cược, xếp hạng, vé điểm, lịch sử / xem lại trận. |

- **Không đọc, không sửa** repository nào ngoài bảng trên khi chưa được hỏi ý kiến.
- `plexo` public (tài khoản cá nhân `thanhldt060802`) — **không đưa secret, mật khẩu, token, dữ liệu cá nhân vào bất kỳ file nào của repo này**, kể cả `.claude/`. Các repo còn lại private trong organization `thanhldt-plexo`.
- Nhánh: repo source code làm việc trên `develop` (push là tự deploy lên dev); `main` chỉ nhận merge từ `develop` và tag `v*`. `plexo-common-go` làm việc trên `main`, phát hành bằng tag `v*`. Repo `plexo` làm việc trực tiếp trên `main` (server clone từ `main`). User tự commit / push, trừ khi được yêu cầu.

---

## 3. Tạo repository mới

Không tự ý tạo repository / service mới. Quy trình:

1. **Đề xuất** — lý do, vai trò, loại (BE / FE / DevOps / …), tên và vị trí trong kiến trúc.
2. **Chờ xác nhận** về kiến trúc và tên.
3. **Tạo repo** theo đúng nội dung đã xác nhận.
4. **Cập nhật**: bảng ở **mục 2** file này; `docs/architecture.md` (thành phần, routing, dữ liệu); thêm `docs/repositories/<repo>.md`; hạ tầng nếu cần (`service/` hoặc `ui/` compose, `config.json.<env>.example` có khối `database` / `redis`, khai báo placeholder secret trong `scripts/placeholders.reqvar`, thêm user / database vào `infrastructure/postgres/*.sql.example`, rồi chạy lại `scripts/setup-stack.sh` và `infrastructure/*/setup.sh` — xem `deployment.md`).

---

## 4. Quy trình làm việc bắt buộc

Thực hiện theo thứ tự. **Không bắt đầu code trước khi hoàn thành bước 1–3.**

1. **Nắm yêu cầu** — diễn đạt lại bằng lời của mình. Mơ hồ hoặc nhiều cách hiểu → hỏi trước.
2. **Xác định phạm vi** — repository, module, file bị ảnh hưởng; thuộc mảng nào (BE / FE / DevOps).
3. **Review hiện trạng** — đọc tài liệu theo **mục 1** và code liên quan. Repo mới chưa có code: đối chiếu quy ước ở `docs/architecture.md` phần B.
4. **Đề xuất kế hoạch** — ngắn gọn: thay đổi gì, ở đâu, theo pattern nào. Chờ xác nhận với thay đổi lớn hoặc khó hoàn tác.
5. **Triển khai** — đúng kế hoạch đã thống nhất.
6. **Tự kiểm tra** — chạy build / lint / test hiện có (lệnh trong `architecture.md` mục 13, 14); review lại diff; **cập nhật tài liệu bị ảnh hưởng trong cùng thay đổi** — đổi nghiệp vụ (quy tắc, luồng, lỗi, message) thì sửa spec trong `docs/specs/`; đổi màn hình thì sửa prototype trong `docs/prototypes/`; đổi luồng có trong [bộ hồi quy](../tests/regression/README.md) thì sửa ca tương ứng. Thay đổi BE đã lên dev → chạy bộ hồi quy.

### Duyệt trong một phase (checkpoint)

File phase viết theo [`Mẫu tài liệu phase.md`](Task%20phases/M%E1%BA%ABu%20t%C3%A0i%20li%E1%BB%87u%20phase.md): `Phase <n>.md` có **Definition of Done đo được ngay khi chốt yêu cầu**; kiểm thử và tổng kết đối chiếu đúng bảng đó.

Mỗi mốc mặc định duyệt bằng **spec + prototype** (`Phase <n>.md` mục *Thứ tự triển khai*): người dùng chốt spec / prototype là duyệt, kết quả ghi vào đoạn của mốc trong `Phase <n>.md`. **Khi đưa spec ra duyệt, kèm bảng *Đối chiếu yêu cầu*** (yêu cầu gốc trong `Phase <n>.md` → điều trong spec; đánh dấu chỗ spec thêm / khác / thiếu — mẫu trong file mẫu); chỗ thêm / khác chỉ giữ khi người dùng chấp nhận rõ ràng. Thuật ngữ mới → thêm vào [`docs/glossary.md`](../docs/glossary.md). Việc phát sinh trong lúc làm:

- **Nhỏ** (một quyết định lẻ: cách lưu một trường, thêm mã lỗi…) → hỏi, rồi ghi `*(Quyết định <ngày>)*` vào đoạn của mốc trong `Phase <n>.md`; không tạo file.
- **Lớn** — cần thiết kế kỹ thuật riêng, nhiều điểm duyệt cùng lúc (repo / service mới, hạ tầng mới, cách các service gọi / xác thực nhau, nhiều phương án phải chọn — xem mục 6) → tạo `Phase <n> - Checkpoint <k>.md`, đánh số theo thứ tự xuất hiện trong phase, tiêu đề ghi mốc (ví dụ *Checkpoint 2: thiết kế M3*); một checkpoint có thể gộp nhiều mốc, một mốc lớn có thể có nhiều checkpoint. File chỉ ghi phần kỹ thuật (quy tắc nghiệp vụ ở spec), có trạng thái và kết quả duyệt; **không code phần đó trước khi duyệt**.
- **Ngoài phạm vi phase** → hỏi người dùng: thêm vào phase (sửa yêu cầu trong `Phase <n>.md`, thêm mốc nếu cần, thiết kế lớn thì có checkpoint như trên) hoặc để sau (`Backlog.md` / phase sau).

Mọi quyết định đã chốt (nhỏ, checkpoint, phạm vi) → thêm một dòng vào [`Quyết định.md`](Task%20phases/Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md) trong cùng thay đổi.

Kết thúc phase: chạy bộ hồi quy và kiểm thử phần đã đổi trên dev, ghi `Phase <n> - Kiểm thử.md` (bảng kết quả bộ hồi quy; mỗi ca: trường hợp, cách test, hành động, mong đợi theo spec, kết quả ✅ / ❌ / ⚠️ / ⏭ kèm bằng chứng; bảng tổng hợp; lỗi phát hiện và cách xử lý; dữ liệu test đã tạo — không ghi mật khẩu / key) → `Phase <n> - Tổng kết.md` (đối chiếu Definition of Done của `Phase <n>.md` với kết quả kiểm thử, điểm khác so với thiết kế ban đầu) và cập nhật trạng thái repo ở **mục 2**.

---

## 5. Tiêu chuẩn code

Mục tiêu: code **gọn gàng, đồng nhất, dễ maintain**, không chỉ chạy được.

> **Chạy được chỉ là một phần.** Mọi thay đổi — tính năng mới hay sửa lỗi — phải đạt đồng thời:
>
> - **Kiến trúc có khả năng mở rộng**: thêm tính năng / loại dữ liệu / service mới bằng cách thêm vào theo pattern đã có (ví dụ thêm handler giftcode mới kèm API mới), không phải sửa chắp vá phần cũ; tách trách nhiệm rõ giữa các tầng / service.
> - **Đúng format, đồng nhất toàn hệ thống** — nhất là các service Go: cùng cấu trúc tầng, cách đặt tên, xử lý lỗi, logging, cấu hình, test như các service đang có (`architecture.md` mục 13); code mới đọc như cùng một người viết. FE theo **Atomic Design** (`architecture.md` mục 14).
> - **Sửa lỗi đúng gốc, không dùng trick**: không vá tạm (hardcode giá trị, `setTimeout` chờ cho qua, bắt lỗi rồi bỏ qua, nhánh đặc biệt cho một trường hợp, tắt lint / kiểm tra kiểu…). Tìm nguyên nhân, sửa ở đúng tầng theo format đã đề ra; cần thay đổi lớn hơn phạm vi thì đề xuất và hỏi.
> - **Đổi công nghệ / kiến trúc chỉ khi có yêu cầu đặc thù**: ứng dụng / service sau này cần công nghệ hay kiến trúc khác phù hợp hơn (ví dụ cách render UI khác cho game đặc thù) thì đề xuất, chốt trong lúc chốt spec / checkpoint (mục 4), ghi quy ước mới vào `architecture.md` phần B — không tự ý đổi trong lúc code.

- **Tuân theo pattern và quy ước đã có** (`architecture.md` phần B). Không tự đưa vào thư viện, framework hay kiến trúc mới khi chưa được đồng ý.
- **Quy ước mới phải được xác nhận** (stack, cấu trúc thư mục, format API, xử lý lỗi, logging, đặt tên…); sau khi chốt thì ghi vào `docs/architecture.md` phần B — không ghi quy ước vào file này.
- **Tái sử dụng** thay vì viết trùng lặp.
- **Thay đổi tối thiểu**: chỉ sửa những gì cần cho yêu cầu. Thấy chỗ nên refactor → ghi chú và đề xuất riêng.
- **Không hardcode** cấu hình (host, port, credential, đường dẫn) — dùng config / env.
- **Không commit secret** (key, token, mật khẩu, file `.env` / `config.json` thật). Chỉ commit file mẫu `*.example`.

### Lưu ý riêng cho DevOps

Thay đổi hạ tầng thường khó hoàn tác, nên thận trọng hơn:

- **Luôn hỏi trước** khi chạy lệnh có thể làm thay đổi hoặc mất dữ liệu: xóa resource, `docker system prune`, drop / reset database, đổi user / quyền, deploy, thay đổi DNS, firewall, quyền truy cập.
- Ưu tiên chạy dạng xem trước (dry-run, `plan`, `diff`) và trình bày kết quả trước khi áp dụng.
- Nêu rõ môi trường bị tác động (local / dev / prod).
- **`scripts/setup-stack.sh` là trái tim của dự án** (cùng `infrastructure/*/setup.sh`, `scripts/lib/`): sinh mọi cấu hình và file tài khoản hạ tầng, rồi `setup.sh` tạo tài khoản; khởi động service sau đó chỉ là gõ lệnh start. Mọi thay đổi về file mẫu cấu hình, file mẫu tài khoản hạ tầng (`*.sql.example`, `users.acl.example`), placeholder / secret, service / database / user Redis mới hay hạ tầng → kiểm tra các script có cần sửa theo không. Khi sửa: đọc kỹ toàn bộ script trước; giữ nguyên tắc lần nào chạy cũng như lần đầu (đọc `scripts/placeholders.reqvar` → cập nhật file lưu `scripts/.secrets/<env>.env`, nguồn duy nhất của secret — giữ khóa đã có, sinh / tạo rỗng khóa mới, bỏ khóa không còn khai báo, in khóa thêm / bỏ → xóa rồi tạo lại mọi file từ file mẫu, placeholder có trong file lưu thì điền, còn lại giữ nguyên; tài khoản chỉ tạo khi thiếu, không sửa tài khoản đã có), không hỏi tương tác (input rỗng thì cảnh báo nhập vào file lưu), chạy được trên bản clone mới, output báo rõ đã tạo gì; test lại trên stack local từ đầu (cách reset: `deployment.md`).

---

## 6. Khi nào phải dừng lại và hỏi

- Yêu cầu mơ hồ hoặc mâu thuẫn với tài liệu / code hiện tại.
- Cần tạo repository / service mới (mục 3).
- Cần chọn stack, thư viện hoặc thiết lập quy ước mới.
- Thay đổi schema DB, contract API, hoặc format message giữa các service.
- Thao tác DevOps có nguy cơ khó hoàn tác (mục 5).

---

## 7. Báo cáo khi hoàn thành

- Tóm tắt thay đổi theo từng repository; liệt kê file đã sửa / thêm.
- Ảnh hưởng tới service khác (nếu có) và các bước khi chạy / deploy (migration, biến môi trường mới, lệnh cần chạy trên server, restart…).
- **Server** — luôn có dòng này: thay đổi không ảnh hưởng cấu hình → "CI/CD bình thường, không cần làm gì trên server". Có ảnh hưởng (file mẫu `config.json.<env>.example` / `<tầng>/.env.<env>.example`, file mẫu tài khoản hạ tầng `infrastructure/**/*.example`, `scripts/placeholders.reqvar`, compose, service / database / user Redis mới) → liệt kê lệnh theo từng môi trường, đúng thứ tự: push repo `plexo` → trên server `git pull` trong `/srv/plexo/<env>` → `bash scripts/setup-stack.sh <env>` (tự sinh lại file; đang ghim tag / sửa tay thì nhắc sao lưu `.bk` trước và chỉnh lại sau) → `bash infrastructure/postgres/setup.sh <env> && bash infrastructure/redis/setup.sh <env>` → `docker compose up -d` lại tầng có file đổi → rồi mới push code service (`develop` tự CD, prod tạo tag) để CI/CD không lỗi.
- Tài liệu đã cập nhật (`docs/…`, file này).
- Điểm tồn đọng hoặc đề xuất cải tiến (việc chưa làm ngay → ghi vào `.claude/Task phases/Backlog.md`).
