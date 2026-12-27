# PHASE 3 — Checkpoint 2: giám sát và cảnh báo (M5)

> Trạng thái: **không triển khai — hoãn** (2026-12-23). Yêu cầu: [`Phase 3.md`](plan.md) mục 7, tiêu chí D8. Nguồn: [Backlog](../../backlog.md) mục *Giám sát và cảnh báo*.
> File này chỉ ghi phần kỹ thuật; không đổi nghiệp vụ, không đổi spec.

## Kết quả duyệt

*(Quyết định 2026-12-23)* Người dùng **hoãn M5**, không duyệt các điểm ở mục 4: đích là **Grafana giám sát tập trung** cho dev và prod của nhiều dự án; hạ tầng hiện tại hạn chế, dự kiến năm sau nâng cấp hạ tầng (mỗi dự án một VM, một VM cho Plexo) rồi làm giám sát khi đó. Không dựng công cụ tạm. Mục chuyển lại [Backlog](../../backlog.md).

Người dùng **chưa đọc** nội dung bên dưới — đây là bản nháp của Claude, chưa được duyệt điểm nào. Giữ làm tài liệu tham khảo (hiện trạng, yêu cầu cần đáp ứng, các kiểm tra nên có) khi thiết kế lại với Grafana.

## 1. Hiện trạng

- Có `/<service>/health` ở 5 BE; Telegram chỉ báo CI. Không có gì báo khi service chết, lỗi 5xx tăng, ổ đĩa / RAM đầy.
- Server `homelab-server-01` (kiểm tra 2026-12-23): **2 nhân, RAM 1,9 GB** (còn trống khoảng 900 MB), swap 2 GB (dùng khoảng 260 MB), ổ `/` 19 GB (dùng 52%). Cùng máy còn chỗ cho stack prod sau này → công cụ phải **rất nhẹ**.
- Compose của `service` / `ui` chưa có `healthcheck`; Traefik chưa bật access log hay metrics.

## 2. Phương án công cụ

| | A. Prometheus + Grafana + Alertmanager (+ node-exporter, cAdvisor) | B. Netdata | C. Uptime Kuma + script | **D. Gatus + script (đề xuất)** |
|---|---|---|---|---|
| RAM thêm | 400–700 MB | 150–300 MB | khoảng 100–150 MB | **khoảng 20–40 MB** |
| Uptime (HTTP) | Có (blackbox-exporter) | Một phần | Có | Có |
| 5xx, ổ đĩa / RAM | Có | Có (ổ đĩa / RAM), 5xx phải cấu hình thêm | Script | Script, đẩy kết quả vào Gatus |
| Cấu hình | File, nhiều thành phần | File + giao diện | **Giao diện**, lưu SQLite → `setup-stack.sh` không sinh được | **Một file YAML** sinh từ file mẫu như mọi cấu hình khác |
| Cảnh báo Telegram, gửi khi hồi phục, chống gửi lặp | Có (Alertmanager) | Có | Có | Có (có sẵn) |

Không chọn A, B vì nặng so với RAM server. Không chọn C vì cấu hình nằm trong giao diện, không đi theo nguyên tắc `setup-stack.sh` sinh mọi cấu hình từ file mẫu (`CLAUDE.md` mục 5).

## 3. Thiết kế (phương án D)

```
                         ┌──────────── homelab-server-01, stack plexo-<env> ────────────┐
 GitHub Actions          │                                                              │
 (repo plexo, 5 phút) ───┼─HTTPS─▶ Cloudflare ─▶ cloudflared ─▶ Traefik ─▶ BE / FE      │
   lỗi → Telegram        │                                         ▲  metrics :8082     │
                         │  Gatus ──(mạng stack, 1 phút)──▶ /health │  (nội bộ)         │
                         │    ▲      BE, FE, Postgres, Redis,       │                    │
                         │    │      URL công khai qua Cloudflare   │                    │
                         │    │ đẩy kết quả                         │                    │
                         │  cron: scripts/monitor.sh <env> (1 phút) ┘                    │
                         │        ổ đĩa, RAM, số 5xx theo service                        │
                         │    Gatus ──▶ Telegram (lỗi / hồi phục)                        │
                         └──────────────────────────────────────────────────────────────┘
```

### 3.1. Gatus — kiểm tra uptime trong stack

- Container `${STACK_NAME}-gatus` ở tầng `infrastructure`, profile `server` (local không chạy — giống Traefik / cloudflared). Image ghim phiên bản (không `latest`), `logging: *logging`.
- Cấu hình `infrastructure/gatus/config.yaml.example` → `setup-stack.sh` sinh `config.yaml` (gitignore) như `users.acl`; token bot Telegram là placeholder.
- Mỗi phút kiểm tra:

| Nhóm | Đối tượng | Điều kiện đạt |
|---|---|---|
| `service` | `http://<repo>:8000/<service>/health` của 5 BE (mạng stack) | `200` trong 5 giây |
| `ui` | `http://<repo>:3000/` của 2 FE | `200` / `3xx` |
| `infrastructure` | Postgres `tcp://postgres:5432`, Redis `tcp://redis:6379` | Kết nối được |
| `public` | `https://api-plexo[-dev].thanhldt.site/admin/health`, `https://plexo[-dev].thanhldt.site/` (đi qua Cloudflare → tunnel → Traefik) | `200` — bắt được tunnel / Traefik hỏng mà các check trong stack không thấy |
| `host` (đẩy từ script, mục 3.2) | ổ đĩa, RAM, 5xx | Kết quả do script gửi |

- Cảnh báo: **3 lần lỗi liên tiếp** (khoảng 3 phút) → Telegram; **2 lần đạt liên tiếp** → báo hồi phục. Gatus tự không gửi lặp khi lỗi còn kéo dài. Mỗi tin có tên stack (`plexo-dev`) để phân biệt dev / prod.
- Trang trạng thái của Gatus chỉ mở `127.0.0.1:${GATUS_PORT}` (như Postgres / Redis) — xem qua SSH tunnel; **không** đưa ra Internet.
- Lịch sử kiểm tra lưu SQLite trong `infrastructure/gatus/data` (gitignore), giữ qua khởi động lại.

### 3.2. `scripts/monitor.sh <env>` — ổ đĩa, RAM, 5xx

Chạy bằng cron mỗi phút trên server (cạnh dòng cron `clean-logs`), không hỏi tương tác, chặn `local`. Mỗi lần chạy đo rồi **đẩy kết quả đạt / lỗi vào Gatus** (API *external endpoint* có token) — Gatus lo gửi Telegram, gửi khi hồi phục, chống gửi lặp; script không tự gửi Telegram, không giữ trạng thái cảnh báo.

| Kiểm tra | Cách đo | Lỗi khi (đề xuất, chỉnh trong `infrastructure/.env`) |
|---|---|---|
| Ổ đĩa | `df` thư mục stack | ≥ 85% |
| RAM | `/proc/meminfo` — `MemAvailable` và swap | RAM khả dụng < 10% **và** swap dùng > 50% |
| 5xx theo service | Traefik bật metrics Prometheus trên entrypoint nội bộ `:8082` (không qua tunnel); script đọc `traefik_service_requests_total{code="5xx"}`, so với lần trước (file trạng thái `infrastructure/gatus/data/5xx.state`) | ≥ 10 lỗi 5xx trong 5 phút ở một service |

- Bắt cả trường hợp Traefik trả `502` / `504` khi service chết hay treo.
- Ổ đĩa / RAM là của **cả server**: khi có cả dev và prod, chỉ một stack báo (`MONITOR_HOST=true` trong `.env` của stack đó; mặc định `true` ở prod, `false` ở dev khi prod đã chạy — hiện chưa có prod nên dev bật).

### 3.3. GitHub Actions — kiểm tra từ bên ngoài

Gatus nằm trên chính server nên **không báo được khi cả server / mạng nhà / Cloudflare tunnel chết**. Bổ sung workflow `.github/workflows/uptime.yaml` trong repo `plexo` (public → phút chạy miễn phí):

- `schedule` mỗi 5 phút (GitHub có thể chạy trễ 5–15 phút — chấp nhận cho kiểm tra dự phòng); gọi URL công khai của dev (prod thêm khi có): `/<service>/health` 5 BE, trang chủ FE.
- Chỉ gửi Telegram **khi đổi trạng thái** (lỗi → đạt, đạt → lỗi): so với kết quả lần chạy trước của chính workflow (`gh run list`), không cần lưu trạng thái riêng. Bước gửi Telegram theo cách M4 (`continue-on-error`, retry).
- Cần thêm secret `TELEGRAM_BOT_TOKEN` + variable `TELEGRAM_BOT_CHAT_ID` cho repo `plexo` (người dùng thêm trên GitHub).
- Lưu ý: GitHub tắt workflow `schedule` của repo public sau 60 ngày không có commit — ghi vào `deployment.md` cách bật lại.

### 3.4. Log tập trung

Backlog ghi *cân nhắc*. **Đề xuất không làm trong Phase 3**: Loki + Grafana tốn thêm khoảng 300 MB RAM; hiện đã có file log BE xoay vòng (M4) + `docker logs`, đủ để truy vết khi cảnh báo báo service nào lỗi. Ghi lại vào Backlog, làm khi có nhiều service hơn hoặc server lớn hơn.

### 3.5. Thay đổi dự kiến (repo `plexo`)

| File | Thay đổi |
|---|---|
| `infrastructure/docker-compose.yaml` | Thêm `gatus` (profile `server`); Traefik bật metrics trên entrypoint nội bộ `:8082` |
| `infrastructure/gatus/config.yaml.example` (mới) | Endpoint, external endpoint, cảnh báo Telegram, placeholder token |
| `infrastructure/.env.{dev,prod}.example` | `GATUS_PORT`, ngưỡng ổ đĩa / RAM / 5xx, `MONITOR_HOST`, token đẩy kết quả |
| `scripts/placeholders.reqvar` | `private.infrastructure.telegram.bot_token`, `private.infrastructure.telegram.chat_id` (`input`, dev / prod); `private.infrastructure.gatus.push_token` (`gen`) |
| `scripts/setup-stack.sh` | Sinh `infrastructure/gatus/config.yaml`; tạo `infrastructure/gatus/data` |
| `scripts/monitor.sh` (mới) | Mục 3.2 |
| `.github/workflows/uptime.yaml` (mới) | Mục 3.3 |
| `.gitignore` | `infrastructure/gatus/config.yaml`, `infrastructure/gatus/data` |
| Tài liệu | `deployment.md` (mục *Giám sát*: thành phần, cron, xem trang trạng thái qua SSH tunnel, thêm secret GitHub, bật lại workflow); `architecture.md` mục 3 / 9; `CLAUDE.md` mục 2; Backlog (bỏ mục, thêm log tập trung) |

Không đổi repo source code: mọi BE đã có `/health`.

### 3.6. Kiểm thử

- **Local**: chạy tầng `infrastructure` với profile `server` + stack service (bản sao như M4, bỏ token tunnel) → dừng một service → nhận Telegram sau khoảng 3 phút, bật lại → tin hồi phục; giả lập ổ đĩa / 5xx bằng ngưỡng thấp → nhận cảnh báo; chạy workflow `uptime.yaml` bằng `workflow_dispatch`. Tin nhắn test gửi vào chat người dùng chọn (điểm 4).
- **Dev** (kiểm thử cuối phase, cần người dùng cho phép vì quyền SSH chỉ đọc): `stop` một service dev → cảnh báo → `start` → hồi phục (D8).
- Tài nguyên: đo RAM thực của Gatus trên dev, ghi vào tài liệu kiểm thử.

## 4. Điểm cần duyệt

| # | Điểm | Phương án đề xuất | Phương án khác |
|---|---|---|---|
| 1 | Công cụ | **Gatus + `monitor.sh`** (mục 2, 3.1, 3.2) | Uptime Kuma (cấu hình trong giao diện); Prometheus / Netdata (nặng) |
| 2 | Kiểm tra từ bên ngoài | **GitHub Actions trong repo `plexo`** (mục 3.3) | Dịch vụ ngoài miễn phí (UptimeRobot, Healthchecks.io) — người dùng tạo tài khoản, cấu hình ngoài repo |
| 3 | Log tập trung | **Không làm Phase 3**, ghi Backlog (mục 3.4) | Loki + Grafana (khoảng 300 MB RAM) |
| 4 | Chat nhận cảnh báo | **Cùng bot với CI, chat riêng cho cảnh báo** (không lẫn tin commit) | Cùng chat với CI |
| 5 | Ngưỡng | Ổ đĩa ≥ 85%; RAM khả dụng < 10% và swap > 50%; ≥ 10 lỗi 5xx / 5 phút / service; 3 lần lỗi liên tiếp mới báo | Số khác |
| 6 | Trang trạng thái Gatus | **Chỉ `127.0.0.1`, xem qua SSH tunnel** | Mở ra Internet qua Traefik + Cloudflare Access |
