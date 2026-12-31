# PH-04/M5 — `plexo-caro-game-ui` nền mới: khung ngang, toàn màn hình, cổng vào game, thanh trên, sảnh, Cài đặt

| | |
|---|---|
| **Trạng thái** | Đang làm |
| **Spec / DoD** | [Mốc M5](phase.md#mốc) — SPEC-0012 §Khung ngang, §Toàn màn hình bắt buộc, §Thanh trên, §Sảnh, §Cài đặt, §Hiệu ứng · SPEC-0013 §Cổng vào game · D7, D8, D10 (phần M5), D12 (phần M5), D13 (phần nền) |
| **Nhánh** | `phase-04/m5-caro-ui-shell-and-entry` (repo `plexo`, `plexo-caro-game-ui`) |
| **PR** | — |
| **Checkpoint** | [CP-04-2](cp-04-2-caro-ui-foundation.md) — Đã duyệt 2027-01-01 (D-068, D-069, D-070) |
| **Vấn đề** | — |
| **Cập nhật** | 2027-01-01 · PH-04/M5 — CP-04-2 đã duyệt, bắt đầu code |

<!-- File mốc là nhật ký: không chép kế hoạch, link về mốc trong phase.md. Mỗi vai trò chỉ ghi thêm vào mục của mình [WF-10a], [DC-5a].
     Trạng thái [WF-2f]: Chưa làm → Đang làm ⇄ Chờ làm rõ → Chờ PR → Đã merge → Đã kiểm trên dev | Hoãn.
     Bảng đầu do implementer cập nhật, trừ Đã kiểm trên dev do tester đặt [WF-10b]. Mục không phát sinh thì không ghi [DC-10b]. -->

## Triển khai

- 2027-01-01: tạo nhánh mốc ở repo `plexo` (từ `main`) và `plexo-caro-game-ui` (từ `develop`). Mở [CP-04-2](cp-04-2-caro-ui-foundation.md) cho các lựa chọn kỹ thuật SPEC-0012 / SPEC-0013 để ngỏ [WF-11a], [AR-2a]; **chưa code** — chờ duyệt.
- Khảo sát (scratchpad, không commit): `pnpm view phaser versions` — `latest` 4.3.0; bản sao repo cài `phaser@4.3.0` + client component nạp `import("phaser")` trong `useEffect`: `pnpm typecheck`, `pnpm build` đạt, Phaser tách chunk riêng (1,55 MB, ≈ 400 KB gzip) chỉ tải ở trang có bàn cờ. Tính cỡ chữ: khung 960 × 540 ở 640 × 360 có `k = 0,667` → chữ 11 px logic của prototype còn 7,3 px thật (chi tiết ý 4 của CP-04-2).

## Lịch sử

| Ngày | Nguồn | Thay đổi |
|---|---|---|
| 2027-01-01 | PH-04/M5 | Bắt đầu mốc; CP-04-2 chờ duyệt |
| 2027-01-01 | PH-04/M5 | CP-04-2 đã duyệt, bắt đầu code |
