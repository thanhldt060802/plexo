package regression

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"plexo-regression-test/internal/api"
)

// R01 — Đăng ký, đăng nhập bằng username viết hoa; cookie phiên (spec 0001; nguồn A01, A07, N07).
func TestR01_dang_ky_dang_nhap(t *testing.T) {
	u := player(t, "auth")
	if u.UUID == "" {
		t.Fatal("đăng ký không trả uuid")
	}
	r := call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/login", api.Auth{},
		map[string]string{"username": strings.ToUpper(u.Username), "password": u.Password})
	expectStatus(t, r, http.StatusOK, "đăng nhập username viết hoa")
	if got := r.Map()["username"]; got != u.Username {
		t.Fatalf("username trả về %v, muốn %s (chữ thường)", got, u.Username)
	}
	cookie := ""
	for _, c := range r.Header.Values("Set-Cookie") {
		if strings.HasPrefix(c, cfg.CookieName+"=") {
			cookie = c
		}
	}
	if cookie == "" {
		t.Fatal("không có cookie phiên")
	}
	flags := []string{"HttpOnly", "SameSite="}
	if cfg.Env == "dev" {
		flags = append(flags, "Secure")
	}
	for _, f := range flags {
		if !strings.Contains(cookie, f) {
			t.Fatalf("cookie phiên thiếu %s", f)
		}
	}
	t.Logf("201 đăng ký; đăng nhập %s → 200 username=%s; cookie có %s", strings.ToUpper(u.Username), u.Username, strings.Join(flags, ", "))
}

// R02 — Sai mật khẩu / username không có → cùng 401 (spec 0001; nguồn A08).
func TestR02_sai_thong_tin_dang_nhap(t *testing.T) {
	u := player(t, "auth")
	for name, body := range map[string]map[string]string{
		"sai mật khẩu":      {"username": u.Username, "password": "wrong-" + randHex(4)},
		"username không có": {"username": "claude_none_" + randHex(4), "password": "whatever123"},
	} {
		r := call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/login", api.Auth{}, body)
		expectError(t, r, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", name)
	}
	t.Log("cả hai 401 AUTH_INVALID_CREDENTIALS")
}

// R03 — Hai phiên, đăng xuất phiên 1 chỉ hủy phiên 1 (spec 0001; nguồn A11).
func TestR03_dang_xuat_mot_phien(t *testing.T) {
	u := player(t, "auth")
	s1 := login(t, u.Username, u.Password)
	s2 := login(t, u.Username, u.Password)
	expectStatus(t, call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/logout", api.Auth{Token: s1}, nil), http.StatusNoContent, "đăng xuất phiên 1")
	expectError(t, call(t, http.MethodGet, cfg.Services.Admin+"/v1/auth/verify", api.Auth{Token: s1}, nil),
		http.StatusUnauthorized, "AUTH_UNAUTHENTICATED", "verify phiên 1")
	expectStatus(t, call(t, http.MethodGet, cfg.Services.Admin+"/v1/auth/verify", api.Auth{Token: s2}, nil), http.StatusOK, "verify phiên 2")
	t.Log("logout 204; phiên 1 → 401, phiên 2 → 200")
}

// R04 — WebSocket của phiên vừa đăng xuất bị đóng mã 4401 khi đi nước (spec 0004, 0005; nguồn A18).
func TestR04_ws_dong_khi_dang_xuat(t *testing.T) {
	u := player(t, "auth")
	tok := login(t, u.Username, u.Password)
	ws, err := api.Dial(cfg.WSURL, cfg.Origin, tok)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if _, err := ws.WaitType(wsWait, "session.ready"); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/logout", api.Auth{Token: tok}, nil), http.StatusNoContent, "đăng xuất")
	// Mỗi nước đi server kiểm tra lại phiên (không cần chờ chu kỳ kiểm tra 60 giây).
	if _, err := ws.Send("match.move", map[string]any{"match_uuid": "00000000-0000-0000-0000-000000000000", "seq": 1, "x": 0, "y": 0}); err != nil {
		t.Fatal(err)
	}
	code, err := ws.WaitError(wsWait, "")
	if err != nil {
		t.Fatal(err)
	}
	if code != "AUTH_UNAUTHENTICATED" {
		t.Fatalf("lỗi %s, muốn AUTH_UNAUTHENTICATED", code)
	}
	status, err := ws.WaitClose(5 * time.Second)
	if err != nil {
		t.Fatalf("kết nối không bị đóng: %v", err)
	}
	if status != 4401 {
		t.Fatalf("mã đóng %d, muốn 4401", status)
	}
	t.Log("error AUTH_UNAUTHENTICATED, đóng mã 4401")
}

// R05 — Danh sách ứng dụng mở rộng có Caro đang bật (spec 0003; nguồn C01).
func TestR05_danh_sach_ung_dung(t *testing.T) {
	u := player(t, "auth")
	r := call(t, http.MethodGet, cfg.Services.Admin+"/v1/extension-apps?page=1&page_size=100", u.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "danh sách ứng dụng")
	var p struct {
		Items []struct {
			Code     string `json:"code"`
			Path     string `json:"path"`
			IsActive bool   `json:"is_active"`
		} `json:"items"`
	}
	if err := r.JSON(&p); err != nil {
		t.Fatal(err)
	}
	for _, a := range p.Items {
		if !a.IsActive {
			t.Fatalf("người dùng thấy ứng dụng đang tắt: %s", a.Code)
		}
		if a.Path == "/games/caro" {
			t.Logf("%d ứng dụng; Caro: code=%s path=%s", len(p.Items), a.Code, a.Path)
			return
		}
	}
	t.Fatalf("không có Caro (/games/caro) trong %d ứng dụng", len(p.Items))
}
