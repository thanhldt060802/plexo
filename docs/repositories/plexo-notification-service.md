# plexo-notification-service

**BE (Go)** · module `plexo-notification-service` · route `api-plexo.thanhldt.site/notification` (local `http://localhost:8001/notification`) · OpenAPI `/notification/docs`

Quy ước chung: [`architecture.md` → B](../architecture.md#b-quy-ước).

Dành cho các tính năng liên quan đến thông báo của hệ sinh thái. **Chưa có nghiệp vụ**: hiện chỉ có HTTP server, `/notification/health`, `/notification/docs`; không dùng database / Redis.

## Quy ước code

### Khi bắt đầu thêm nghiệp vụ

- Đề xuất tính năng và thiết kế (API, dữ liệu) trước, qua REQ / SPEC theo quy trình của kit (`AGENTS.md`).
- Cần lưu trữ: thêm khối `database` (`plexo_notification` / `user_plexo_notification`) và `redis` (`user_plexo`, prefix riêng, ví dụ `notification:`) vào `config.json.example` của repo và `plexo/service/plexo-notification-service/config/config.json.<env>.example`, thêm user / database vào `plexo/infrastructure/postgres/*.sql.example`, rồi chạy lại `scripts/setup-stack.sh` và các `infrastructure/*/setup.sh` — xem [`deployment.md`](../deployment.md) (*Thêm service mới*).
- Theo đúng cấu trúc tầng (`model / dto / service / repository / api/v1`) như các service khác.
