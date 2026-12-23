package regression

import "testing"

// File đặt tên z_ để chạy sau mọi ca khác (go test chạy theo thứ tự file, các ca không song song).

// R08 — Sổ ví cuối lượt (xem checkLedger).
func TestR08_so_vi_cuoi_luot(t *testing.T) { checkLedger(t) }
