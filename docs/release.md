# Quy trình phát hành

Phát hành một **bộ phiên bản** gồm nhiều repo lên prod: chuẩn bị → tag → deploy theo thứ tự → kiểm tra → ghi lại. Lệnh build / deploy từng repo: [`deployment.md` → *Phát hành*](deployment.md#phát-hành). Quy tắc đánh version: [`architecture.md` mục 10](architecture.md#10-github-và-cicd).

> Chưa có stack prod (prod chỉ lên sau game Cờ tỷ phú). Tài liệu này áp dụng từ lần phát hành prod đầu tiên; ở dev, push `develop` là tự deploy, không cần quy trình này.

---

## 1. Bộ phiên bản

Repo phụ thuộc nhau, nên một lần phát hành là **một bộ tag** đi cùng nhau, không phải từng repo riêng lẻ.

- **Prod ghim đúng tag của từng ứng dụng** trong `service/.env.prod.example` / `ui/.env.prod.example` (`PLEXO_<REPO>_IMAGE_TAG=v1.2.0`), không dùng `latest`. Mỗi lần phát hành sửa các dòng này trong cùng commit với ghi chú phát hành (mục 4) → **bộ phiên bản = một commit của repo `plexo`**; `setup-stack.sh` sinh `.env` đúng bộ đó (không còn chuyện ghim tay bị ghi đè).
- Repo không đổi trong lần phát hành giữ nguyên tag cũ — không tạo tag chỉ để "đồng bộ số".
- `plexo-common-go` không chạy trên server: phiên bản nằm trong `go.mod` của từng BE, đã cố định từ lúc tag BE.
- **Rollback cả bộ** = quay lại commit trước của repo `plexo` (hoặc sửa tag về bản trước) → `setup-stack.sh prod` → `docker compose up -d` lại tầng đổi. Rollback chỉ an toàn khi migration tuân mục 3.

## 2. Phụ thuộc và thứ tự deploy

```
plexo-common-go ──(go.mod)──▶ mọi BE
plexo-admin-service ◀──verify── caro-game, wallet, gift          (REST công khai, Bearer token)
plexo-wallet-service ◀──nội bộ── caro-game (cược), gift (wallet.coin)
plexo-caro-game-service ◀──nội bộ── gift (caro.ticket)
BE ◀── plexo-main-ui, plexo-caro-game-ui                         (REST / WebSocket)
```

**Bên được gọi deploy trước bên gọi**; FE sau BE. Thứ tự mặc định:

| # | Bước | Ghi chú |
|---|---|---|
| 1 | Repo `plexo`: cấu hình / hạ tầng (`git pull` → `setup-stack.sh prod` → hai `setup.sh` → `up -d` tầng `infrastructure` nếu đổi) | Chỉ khi file mẫu, compose, placeholder đổi ([`CLAUDE.md` mục 7](../.claude/CLAUDE.md#7-báo-cáo-khi-hoàn-thành)) |
| 2 | `plexo-admin-service` | Mọi service verify qua admin |
| 3 | `plexo-wallet-service` | Được caro, gift gọi |
| 4 | `plexo-caro-game-service` | Gọi wallet; được gift gọi |
| 5 | `plexo-gift-service` | Gọi wallet, caro |
| 6 | `plexo-notification-service` | Chưa có phụ thuộc |
| 7 | `plexo-main-ui` → `plexo-caro-game-ui` | FE gọi BE đã có API mới |

Deploy từng service: `docker compose pull <tên> && docker compose up -d <tên>` trong `service/` / `ui/` (tên compose = tên repo).

**Đổi contract giữa các service** (API nội bộ, DTO trong `plexo-common-go/services/*`, REST / WebSocket mà FE dùng) — luôn qua hai lần phát hành để không có lúc nào hai bên lệch nhau:

1. **Mở rộng**: bên được gọi nhận **cả** dạng cũ lẫn mới (thêm trường tùy chọn, thêm endpoint mới, giữ endpoint cũ) → phát hành bên được gọi → bên gọi chuyển sang dạng mới → phát hành bên gọi.
2. **Thu hẹp**: khi không còn bên gọi nào dùng dạng cũ → bỏ dạng cũ ở lần phát hành sau.

Ngoại lệ: **đổi đường dẫn handler giftcode** — handler sai đường dẫn trả 4xx, lượt nhập thành *lỗi* (không tự gọi lại). Deploy service đích và gift **liền nhau**, rồi kiểm tra lượt nhập lỗi theo [vận hành nghiệp vụ](operations.md#gọi-lại-lượt-nhập-lỗi).

## 3. Migration an toàn

Migration tự chạy khi service khởi động (chỉ `up`); **rollback image không chạy `.down.sql`** — database giữ cấu trúc mới, image cũ phải chạy được trên đó.

| Được trong cùng lần phát hành | Phải tách hai lần phát hành |
|---|---|
| Thêm bảng, index | Đổi tên cột / bảng: thêm cột mới + ghi cả hai → lần sau bỏ cột cũ |
| Thêm cột cho phép `NULL` hoặc có `DEFAULT` | Bỏ cột / bảng: code thôi dùng → lần sau mới `DROP` |
| Thêm giá trị vào enum / `CHECK` mà code cũ không gặp | Thêm `NOT NULL` cho cột đã có: điền dữ liệu + code luôn ghi → lần sau mới thêm ràng buộc |
| Thêm dữ liệu mặc định (`INSERT … ON CONFLICT DO NOTHING`) | Đổi kiểu / ý nghĩa dữ liệu của cột đang dùng |

- Migration phải chạy được trên dữ liệu prod thật (không giả định bảng rỗng); bảng lớn tránh khóa lâu (thêm index lớn: `CREATE INDEX CONCURRENTLY` trong migration riêng).
- `.down.sql` vẫn viết đủ (dùng ở local / dev khi làm lại migration) nhưng **không chạy trên prod** — muốn bỏ thay đổi thì viết migration `up` mới.
- Review migration là một dòng trong checklist (mục 5): đọc file `.up.sql` mới của mọi repo trong bộ, đối chiếu bảng trên.

## 4. Ghi chú phát hành

Mỗi lần phát hành prod một file [`docs/releases/<YYYY-MM-DD>-<tên>.md`](releases/README.md) (mẫu trong README thư mục đó): bộ tag, thay đổi người dùng thấy, thay đổi kỹ thuật / contract, migration, việc trên server, thứ tự deploy thực tế, kết quả kiểm tra, cách rollback. Commit cùng thay đổi tag trong `*.env.prod.example` (mục 1).

Không viết changelog riêng trong từng repo: lịch sử nghiệp vụ đã ở dòng *Lịch sử* của spec, lịch sử quyết định ở [`Quyết định.md`](../.claude/Task%20phases/Quy%E1%BA%BFt%20%C4%91%E1%BB%8Bnh.md); ghi chú phát hành link tới đó.

## 5. Checklist

**Trước khi tag**

- [ ] Mọi repo trong bộ đã lên dev (`develop`), CI xanh; kiểm thử trên dev xong (cuối phase: `Phase <n> - Kiểm thử.md`).
- [ ] [Bộ hồi quy](../tests/regression/README.md) 25/25 trên dev với đúng bộ commit sẽ phát hành.
- [ ] Liệt kê repo đổi và version mới của từng repo (PATCH / MINOR / MAJOR — [`architecture.md` mục 10](architecture.md#10-github-và-cicd)); BE nâng `plexo-common-go` thì tag thư viện trước, BE đã `go get` bản đó.
- [ ] Review migration mới (mục 3); contract đổi theo kiểu mở rộng / thu hẹp (mục 2).
- [ ] Việc trên server: file mẫu / placeholder / compose đổi → lệnh theo [`CLAUDE.md` mục 7](../.claude/CLAUDE.md#7-báo-cáo-khi-hoàn-thành); secret `input` mới đã có giá trị cho prod.
- [ ] Soạn ghi chú phát hành (mục 4), sửa tag trong `service/.env.prod.example` / `ui/.env.prod.example`.

**Phát hành**

- [ ] Mỗi repo: PR `develop` → `main`, merge, tag trên `main` ([`deployment.md` bước 2–3](deployment.md#phát-hành)); chờ Telegram báo image sẵn sàng.
- [ ] Commit + push ghi chú phát hành và tag mới của repo `plexo`.
- [ ] Server prod: `git pull` → `bash scripts/setup-stack.sh prod` → (đổi hạ tầng: hai `setup.sh`, `up -d` tầng `infrastructure`) → deploy từng service theo thứ tự mục 2.

**Sau khi deploy**

- [ ] `/<service>/health` từng BE; trang chủ, đăng nhập, mở Caro trên `plexo.thanhldt.site`.
- [ ] Log vài phút đầu không có lỗi lạ (`docker compose logs --since 10m <tên>`); service không khởi động lại liên tục (`docker compose ps`).
- [ ] Thao tác nghiệp vụ của phần vừa đổi bằng tài khoản thật (bộ hồi quy **không** chạy trên prod — chặn sẵn).
- [ ] Ghi kết quả vào ghi chú phát hành. Lỗi → rollback (mục 1), ghi lại sự cố.

## 6. Phát hành `plexo-common-go`

Thư viện phát hành độc lập, không deploy:

1. Commit trên `main`, CI xanh → `git tag v0.x.y && git push origin v0.x.y` (phá vỡ API → tăng MINOR khi còn `v0`).
2. Mỗi BE cần bản mới: `go get github.com/thanhldt-plexo/plexo-common-go@v0.x.y && go mod tidy` trên `develop`, build / test, push → dev.
3. BE không cần bản mới thì để nguyên — các BE được phép ở phiên bản thư viện khác nhau, miễn DTO dùng chung giữa hai bên gọi nhau tương thích (mục 2).
