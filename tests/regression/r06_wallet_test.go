package regression

import (
	"net/http"
	"testing"

	"plexo-regression-test/internal/api"
)

// R06 — Ví của tài khoản mới; chưa đăng nhập (spec 0007; nguồn I01, I02).
func TestR06_vi_tai_khoan_moi(t *testing.T) {
	u := newUser(t, "wnew")
	w := wallet(t, u)
	if w.Balance != 0 || w.Held != 0 {
		t.Fatalf("ví mới = %+v, muốn 0 / 0", w)
	}
	expectError(t, call(t, http.MethodGet, cfg.Services.Wallet+"/v1/me", api.Auth{}, nil),
		http.StatusUnauthorized, "AUTH_UNAUTHENTICATED", "ví khi chưa đăng nhập")
	t.Log("ví mới balance=0 held=0; chưa đăng nhập → 401")
}

// R07 — Không xem được giao dịch của người khác (spec 0007; nguồn I04).
func TestR07_giao_dich_nguoi_khac(t *testing.T) {
	a, b := player(t, "p1"), player(t, "p2")
	fund(t, a, 5)
	txs := transactions(t, a)
	if len(txs) == 0 {
		t.Fatal("không có giao dịch sau khi nạp")
	}
	expectStatus(t, call(t, http.MethodGet, cfg.Services.Wallet+"/v1/me/transactions/"+txs[0].UUID, a.Auth(), nil), http.StatusOK, "chủ ví xem giao dịch")
	expectError(t, call(t, http.MethodGet, cfg.Services.Wallet+"/v1/me/transactions/"+txs[0].UUID, b.Auth(), nil),
		http.StatusNotFound, "WALLET_TRANSACTION_NOT_FOUND", "người khác xem giao dịch")
	t.Log("chủ ví 200; người khác 404 WALLET_TRANSACTION_NOT_FOUND")
}

// R08 — Sổ ví cuối lượt: mọi tài khoản tạo trong lượt có số dư = tổng giao dịch, không âm,
// không còn khoản đang giữ (spec 0007; nguồn N08 — phần đọc qua API). Chạy sau cùng (file z_).
func checkLedger(t *testing.T) {
	usersMu.Lock()
	list := append([]*User(nil), users...)
	usersMu.Unlock()
	if len(list) == 0 {
		t.Skip("lượt chạy chưa tạo tài khoản nào")
	}
	checked := 0
	for _, u := range list {
		w := wallet(t, u)
		txs := transactions(t, u)
		var sum int64
		for _, tx := range txs {
			sum += tx.Amount
			if tx.BalanceAfter < 0 {
				t.Errorf("%s: giao dịch %s balance_after âm (%d)", u.Username, tx.UUID, tx.BalanceAfter)
			}
		}
		switch {
		case w.Held != 0:
			t.Errorf("%s: còn khoản đang giữ %d", u.Username, w.Held)
		case sum != w.Balance:
			t.Errorf("%s: tổng giao dịch %d ≠ số dư %d", u.Username, sum, w.Balance)
		case len(txs) > 0 && txs[0].BalanceAfter != w.Balance:
			t.Errorf("%s: balance_after mới nhất %d ≠ số dư %d", u.Username, txs[0].BalanceAfter, w.Balance)
		}
		checked++
	}
	t.Logf("%d tài khoản: số dư = tổng giao dịch, không âm, held = 0", checked)
}
