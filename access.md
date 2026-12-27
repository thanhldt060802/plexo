# Quyền truy cập

<!-- Chủ dự án làm chủ; agent chỉ đề xuất [AS-3b]. Có commit: không ghi giá trị bí mật, giá trị ở access.local.md.
     Vai trò nào được sửa đường dẫn ngoài tài liệu (ví dụ infrastructure/, scripts/): dự án tự khai báo ở [owners] trong charter.toml [GP-4b]. -->

## Ma trận quyền

<!-- Mỗi ô: Được / Phải hỏi / Cấm. Hành động không có trong ma trận thì mặc định Phải hỏi [AS-1]. -->

Chưa có prod cho người dùng thật: chỉ deploy prod sau khi có game Cờ tỷ phú (D-025). Trên server, Postgres cổng 5432 là **prod**.

| Hành động | local | dev | prod |
|---|---|---|---|
| Chạy, dừng, dựng lại stack và dữ liệu trong phạm vi Plexo (`scripts/*-stack.sh`, `docker compose`) | Được | Phải hỏi (chủ dự án chạy trên server) | Cấm |
| Đọc DB / Redis | Được | Được, chỉ xem | Cấm |
| Ghi / xóa DB / Redis trực tiếp | Được | Cấm (qua luồng app / API) | Cấm |
| Tạo / sửa / xóa dữ liệu qua app, API, API quản trị | Được | Được | Cấm |
| Dùng secret, key của môi trường (`access.local.md`, `scripts/.secrets/<env>.env`, `tests/regression/config.<env>.json`) | Được | Được | Cấm |
| Chạy bộ hồi quy `tests/regression/` | Được | Được | Cấm (bộ hồi quy tự chặn prod) |
| SSH server | — | Được, chỉ đọc, chỉ trong phạm vi Plexo dev (`/srv/plexo/dev`, container, log dev) | Cấm |
| `setup-stack.sh`, `infrastructure/*/setup.sh`, `git pull` trên server | — | Phải hỏi (chủ dự án chạy) | Cấm |
| Dừng / khởi động container | Được | Phải hỏi | Cấm |
| Deploy | — | Qua CI/CD: merge PR vào `develop` | Cấm (D-025) |
| Xóa resource, `docker system prune`, drop / reset database, đổi user / quyền hạ tầng | Được trong phạm vi Plexo | Phải hỏi | Cấm |
| DNS, Cloudflare Tunnel, firewall, runner GitHub | — | Phải hỏi | Cấm |
| Tạo repo / service mới [RP-2a] | Phải hỏi | Phải hỏi | Phải hỏi |
| Đọc, sửa repo ngoài danh sách `[[repos]]` của `charter.toml` | Phải hỏi | Phải hỏi | Phải hỏi |

## Tài khoản agent

- Chế độ `personal` (`charter.toml`): agent dùng tài khoản GitHub và khóa SSH của chủ dự án, qua remote `origin` (host SSH `personal-github`).
- Agent commit và push lên nhánh làm việc, mở PR theo kit. **Không merge**: chủ dự án merge mọi PR [AS-6a].
- Repo `plexo` (repo tài liệu) public; các repo code private trong organization `thanhldt-plexo`.

## Host và tài khoản

| Host / tài khoản | Dùng cho | Giá trị ở |
|---|---|---|
| Server homelab (runner `homelab-server-01`), `/srv/plexo/dev`, `/srv/plexo/prod` | Dev và prod chạy chung một server; agent chỉ SSH vào phạm vi dev, chỉ đọc | `access.local.md` |
| Tài khoản test local / dev (người chơi, admin key, key nội bộ) | Kiểm thử local và dev qua app / API | `access.local.md`, `tests/regression/config.<env>.json` |
| Secret hạ tầng (mật khẩu DB, Redis ACL, tunnel token…) | `setup-stack.sh` sinh và lưu | `scripts/.secrets/<env>.env` (gitignore) |
