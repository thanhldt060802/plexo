# Mẫu tài liệu phase

Khung cho các file trong `Task phases/` (quy trình: [`CLAUDE.md`](agent-rules.md) mục 4). Chép phần cần dùng, xóa dòng hướng dẫn (dòng bắt đầu bằng `>`). Bản đầu tiên theo mẫu: [Phase 3](ph-03/plan.md).

Nguyên tắc chung:

- Nghiệp vụ chốt ghi ở `docs/specs/`, giao diện ở `docs/prototypes/`, quy ước ở `docs/architecture.md` phần B — file phase **chỉ dẫn link**, không chép lại.
- Quyết định trong lúc làm ghi `*(Quyết định <ngày>)*` tại chỗ, và thêm một dòng vào [Quyết định](../decisions.md) trong cùng thay đổi.
- Không ghi mật khẩu / key / dữ liệu cá nhân (repo `plexo` public).

---

## `Phase <n>.md`

```markdown
# PHASE <n> — <tên phase>

> Đặc tả task cho Claude Code. Đọc kèm `.claude/CLAUDE.md`. Khi hai tài liệu mâu thuẫn, **dừng lại và hỏi**.

Trạng thái: **<nháp | đã chốt yêu cầu | đang làm M<k> | hoàn thành>** (<ngày>) — <một câu: đang ở đâu, tiếp theo là gì>.

---

## 0. Mục tiêu

> 2–5 ý, mỗi ý một câu: phase này mang lại gì cho người dùng / hệ thống. Ghi rõ điều KHÔNG làm nếu dễ hiểu nhầm.

## 1. Definition of Done

> Viết khi chốt yêu cầu, trước khi làm. Mỗi dòng đo được (đạt / không đạt), có cách kiểm chứng;
> `Phase <n> - Kiểm thử.md` và `Phase <n> - Tổng kết.md` đối chiếu đúng bảng này.

| # | Tiêu chí | Cách kiểm chứng |
|---|---|---|
| D1 | … | <ca kiểm thử / lệnh / tài liệu> |
| D… | Build / lint / test sạch ở mọi repo đổi; mọi thay đổi đã lên dev | CI |

## 2. Yêu cầu

> Đánh số 2.1, 2.2… để spec / kiểm thử dẫn tới. Đây là **yêu cầu gốc** — spec phải khớp (mục *Đối chiếu* ở mốc).
> Repository tạo mới (nếu có): bảng repo / loại / vai trò, theo `CLAUDE.md` mục 3.

## 3. Thứ tự triển khai & checkpoint

| Mốc | Nội dung | Yêu cầu | Duyệt bằng |
|---|---|---|---|
| M1 | … | 2.1 | spec + prototype / Checkpoint <k> / tài liệu |

> Dưới bảng: mỗi mốc một đoạn **M<k> — <tên>** (<ngày>) ghi thiết kế đã duyệt (link spec / prototype / checkpoint),
> bảng *Đối chiếu yêu cầu* (mẫu bên dưới), các `*(Quyết định <ngày>)*`, kết quả làm và test.

## 4. Ngoài phạm vi

> Việc liên quan nhưng không làm trong phase này, và để ở đâu (phase sau / Backlog).
```

### Bảng *Đối chiếu yêu cầu* (mỗi lần đưa spec ra duyệt)

Đặt trong đoạn của mốc, **trước khi người dùng duyệt spec**. Mỗi yêu cầu gốc một dòng; mọi điều spec thêm / khác so với yêu cầu đều phải có dòng riêng và được người dùng chấp nhận rõ ràng.

```markdown
| Yêu cầu gốc (`Phase <n>.md`) | Trong spec | Khớp |
|---|---|---|
| 2.2 — mỗi người nhập một code một lần | [0008 §3](../../.claude/Task%20phases/%E2%80%A6) — đã có lượt nhập → `GIFT_CODE_ALREADY_REDEEMED` | ✅ |
| — | [0008 §3](../../.claude/Task%20phases/%E2%80%A6) — nhập lại khi quà chưa trao đủ thì gọi tiếp phần thiếu | ➕ thêm — cần duyệt |
| 2.2 — … | … | ⚠️ khác: <khác ở đâu> — cần duyệt |
```

`✅` khớp · `➕` spec thêm điều yêu cầu không nói · `⚠️` spec khác yêu cầu · `❌` yêu cầu chưa có trong spec.

---

## `Phase <n> - Checkpoint <k>.md`

> Chỉ khi có thiết kế kỹ thuật lớn (`CLAUDE.md` mục 4). Chỉ ghi phần kỹ thuật; quy tắc nghiệp vụ ở spec.

```markdown
# PHASE <n> — Checkpoint <k>: <nội dung> (M<…>)

> Trạng thái: **<chờ duyệt | đã duyệt <ngày> | đã triển khai>**. Yêu cầu: `Phase <n>.md` mục <…>. Spec liên quan: <link>.

## Kết quả duyệt
| # | Điểm | Kết quả |

## 1. … (thiết kế)

## <cuối>. Điểm cần duyệt
| # | Điểm | Phương án đề xuất | Phương án khác |
```

---

## `Phase <n> - Kiểm thử.md`

> Kiểm thử trên dev khi kết thúc phase. Không bỏ qua ca nào chỉ vì "đã có unit test".

```markdown
# PHASE <n> — Kiểm thử

## 1. Phạm vi và cách test
> Môi trường, phiên bản đã deploy, công cụ (trình duyệt…), tài khoản test (không ghi mật khẩu).

### Bộ hồi quy
> Lệnh, commit của `tests/regression`, bảng kết quả từ `go run ./internal/report` (25 ca phải đạt hết; ca lỗi ghi vào mục 4).

## 2. Tổng hợp
| Nhóm | Spec | Số ca | ✅ | ❌ | ⚠️ | ⏭ |

## 3. Ca kiểm thử
| ID | Trường hợp | Cách test | Hành động | Mong đợi (theo spec) | Kết quả | Bằng chứng / ghi chú |

## 4. Lỗi phát hiện
| # | Ca | Repo | Lỗi | Mức | Xử lý |

## 5. Dữ liệu test đã tạo trên dev

## 6. Đối chiếu Definition of Done
| # | Tiêu chí | Kết quả | Căn cứ (ca / bằng chứng) |
```

`✅` đạt · `❌` lỗi · `⚠️` đạt nhưng có điểm cần lưu ý · `⏭` chưa chạy (ghi lý do; phải chạy bổ sung trước khi tổng kết).

---

## `Phase <n> - Tổng kết.md`

```markdown
# PHASE <n> — Tổng kết

> Kết quả thực hiện `Phase <n>.md`. Hoàn thành <ngày>. Căn cứ: `Phase <n> - Kiểm thử.md`.

## 1. Definition of Done
| # | Tiêu chí | Trạng thái | Căn cứ |

## 2. Điểm khác so với yêu cầu / thiết kế ban đầu
| Nội dung | Ban đầu | Kết quả |

## 3. Lỗi phát hiện khi kiểm thử

## 4. Tồn đọng và đề xuất
> Mục nào chuyển vào Backlog.

## 5. Việc của chủ dự án
```
