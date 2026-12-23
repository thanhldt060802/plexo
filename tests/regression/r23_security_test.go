package regression

import (
	"net/http"
	"testing"

	"plexo-regression-test/internal/api"
)

// R23 — /health mọi BE; API nội bộ không ra ngoài qua địa chỉ công khai (architecture §12; nguồn N01, N03, I09).
func TestR23_health_va_api_noi_bo(t *testing.T) {
	bases := map[string]string{"admin": cfg.Services.Admin, "wallet": cfg.Services.Wallet, "gift": cfg.Services.Gift, "caro": cfg.Services.Caro}
	for name, base := range bases {
		expectStatus(t, call(t, http.MethodGet, base+"/health", api.Auth{}, nil), http.StatusOK, "health "+name)
	}
	internal := map[string]string{
		"wallet": cfg.Services.Wallet + "/internal/v1/gift-parts/coin",
		"caro":   cfg.Services.Caro + "/internal/v1/gift-parts/ticket",
	}
	for name, url := range internal {
		r := call(t, http.MethodPost, url, api.Auth{}, map[string]any{})
		expectStatus(t, r, http.StatusNotFound, "API nội bộ "+name+" qua địa chỉ công khai")
	}
	t.Log("health admin / wallet / gift / caro → 200; API nội bộ wallet, caro qua địa chỉ công khai → 404")
}

// R24 — Admin key sai / của service khác → 403; API "của mình" gọi bằng admin key → 401
// (architecture §12; nguồn J16, N04, N05).
func TestR24_admin_key(t *testing.T) {
	expectError(t, call(t, http.MethodGet, cfg.Services.Gift+"/v1/codes", api.Auth{AdminKey: "wrong-" + randHex(8)}, nil),
		http.StatusForbidden, "AUTH_INVALID_ADMIN_KEY", "gift với khóa sai")
	expectError(t, call(t, http.MethodGet, cfg.Services.Gift+"/v1/codes", api.Auth{AdminKey: cfg.AdminKeys.Caro}, nil),
		http.StatusForbidden, "AUTH_INVALID_ADMIN_KEY", "gift với khóa của caro")
	expectError(t, call(t, http.MethodPost, cfg.Services.Caro+"/v1/ranking/seasons", api.Auth{AdminKey: cfg.AdminKeys.Gift},
		map[string]any{"name": "x"}), http.StatusForbidden, "AUTH_INVALID_ADMIN_KEY", "caro với khóa của gift")
	for name, url := range map[string]string{
		"wallet /me":   cfg.Services.Wallet + "/v1/me",
		"caro /me":     cfg.Services.Caro + "/v1/me",
		"caro tickets": cfg.Services.Caro + "/v1/tickets",
	} {
		key := cfg.AdminKeys.Caro
		r := call(t, http.MethodGet, url, api.Auth{AdminKey: key}, nil)
		if r.Status != http.StatusUnauthorized {
			t.Fatalf("%s chỉ với admin key: muốn 401, nhận %s", name, r)
		}
	}
	t.Log("khóa sai / khóa service khác → 403 AUTH_INVALID_ADMIN_KEY; /me, /tickets chỉ với admin key → 401")
}

// R25 — CORS: origin lạ không được phép, FE được phép kèm credentials (architecture §12; nguồn N06).
func TestR25_cors(t *testing.T) {
	preflight := func(origin string) *api.Resp {
		h := http.Header{}
		h.Set("Origin", origin)
		h.Set("Access-Control-Request-Method", http.MethodGet)
		r, err := api.Do(ctx(t), http.MethodOptions, cfg.Services.Admin+"/v1/auth/verify", api.Auth{}, nil, h)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if got := preflight("https://evil.example").Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("origin lạ được phép: Access-Control-Allow-Origin=%s", got)
	}
	r := preflight(cfg.Origin)
	if r.Header.Get("Access-Control-Allow-Origin") != cfg.Origin || r.Header.Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("FE %s: ACAO=%q ACAC=%q", cfg.Origin, r.Header.Get("Access-Control-Allow-Origin"), r.Header.Get("Access-Control-Allow-Credentials"))
	}
	t.Logf("origin lạ: không có ACAO; %s: ACAO khớp, credentials true", cfg.Origin)
}
