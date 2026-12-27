# Ghi chú phát hành

Mỗi lần phát hành prod một file `<YYYY-MM-DD>-<tên>.md` (ví dụ `2027-06-01-v1.md`), theo [quy trình phát hành](../release.md). Chưa có lần phát hành prod nào.

| Ngày | Tên | Tóm tắt |
|---|---|---|
| — | — | — |

## Mẫu

```markdown
# Phát hành <YYYY-MM-DD> — <tên>

> Commit repo `plexo`: <sha> (bộ tag trong `service/.env.prod.example`, `ui/.env.prod.example`). Phase: <link task-phases/phase-<NN>/summary.md>.

## Bộ phiên bản

| Repo | Trước | Sau | Loại |
|---|---|---|---|
| plexo-admin-service | v1.0.0 | v1.1.0 | MINOR |
| plexo-common-go (go.mod của BE) | v0.1.4 | v0.1.5 | — |
| … | | | |

## Thay đổi

- Người dùng thấy: … (link spec, dòng *Lịch sử*)
- Kỹ thuật / contract giữa service: … (mở rộng / thu hẹp — `release.md` mục 2)
- Migration: <file> — <loại theo `release.md` mục 3>

## Việc trên server

<lệnh theo D-059 trong `task-phases/decisions.md`, hoặc "Không có">

## Deploy

| Thời điểm | Bước | Kết quả |
|---|---|---|

## Kiểm tra sau deploy

<health, đăng nhập, thao tác phần vừa đổi, log>

## Rollback

<tag trước của từng repo đổi; migration nào không rollback được>
```
