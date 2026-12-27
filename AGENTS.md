<!-- Sinh bởi charter-kit v0.1.2 — không sửa tay, chạy `charter init` -->
# plexo — điểm vào cho agent

Dự án dùng charter-kit, gắn ở `.charter/` (submodule ghim tag). Luật đọc thẳng từ `.charter/rules/`; không sửa `.charter/` [AS-5a].

## Đọc ở đầu phiên

Theo [IX-1a]:

1. File này: bảng *Mã tài liệu*, danh sách vai trò.
2. `.charter/rules/00-index.md`.
3. Mục lục `doc:phases` (`README.md` của thư mục phase): phase đang chạy, trạng thái từng mốc, vấn đề ISS chưa đóng, ràng buộc còn *Hiệu lực* trong `doc:decisions`.
4. `phase.md` của phase đang chạy và các file mốc đang `Đang làm` / `Chờ làm rõ` / `Chờ PR`.

## Agent chính

Agent chính (phiên làm việc với chủ dự án) luôn đóng vai `orchestrator`, làm theo `.charter/agents/orchestrator.md` [WF-4a].

## Mã tài liệu

Luật trỏ tới tài liệu bằng `doc:<mã>`; đường dẫn thật ở bảng dưới [IX-2a]. Không đoán đường dẫn.

| Mã | Đường dẫn |
|---|---|
| `doc:requirements` | `docs/requirements/` |
| `doc:specs` | `docs/specs/` |
| `doc:prototypes` | `docs/prototypes/` |
| `doc:contracts` | `docs/contracts/` |
| `doc:architecture` | `docs/architecture.md` |
| `doc:repositories` | `docs/repositories/` |
| `doc:development` | `docs/development.md` |
| `doc:deployment` | `docs/deployment.md` |
| `doc:release` | `docs/release.md` |
| `doc:releases` | `docs/releases/` |
| `doc:operations` | `docs/operations.md` |
| `doc:glossary` | `docs/glossary.md` |
| `doc:phases` | `task-phases/` |
| `doc:backlog` | `task-phases/backlog.md` |
| `doc:decisions` | `task-phases/decisions.md` |
| `doc:tests` | `tests/` |
| `doc:access` | `access.md` |

## Vai trò

| Vai trò | Mô tả | File |
|---|---|---|
| `implementer` | Triển khai một mốc trong phase theo spec và kế hoạch đã duyệt | `.charter/agents/implementer.md` |
| `orchestrator` | Điều phối: nhận mọi đầu vào, phân loại và định tuyến vấn đề, giữ cổng duyệt, mở PR, báo cáo | `.charter/agents/orchestrator.md` |
| `planner` | Lập kế hoạch phase (DoD, mốc), sửa kế hoạch khi cần, tổng kết phase, giữ Backlog và quy trình phát hành | `.charter/agents/planner.md` |
| `reviewer` | Review diff của một mốc trước khi mở PR: đối chiếu spec, kế hoạch, quy ước, quyền sở hữu, kiểm thử local | `.charter/agents/reviewer.md` |
| `spec-writer` | Ghi yêu cầu (REQ) và viết spec (SPEC), prototype, thuật ngữ từ yêu cầu của chủ dự án | `.charter/agents/spec-writer.md` |
| `tester` | Kiểm mốc trên dev sau khi deploy (tầng 2) và kiểm thử cuối phase (tầng 3), giữ bộ hồi quy | `.charter/agents/tester.md` |

## Ràng buộc đang hiệu lực

Dòng loại *Phạm vi* / *Quy trình* còn *Hiệu lực* trong `doc:decisions`, gom ở mục lục `doc:phases` [IX-1c].
