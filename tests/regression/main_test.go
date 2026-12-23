// Bộ kiểm thử hồi quy Plexo — 25 ca luồng chính chạy trên local / dev.
// Danh sách ca và quy ước: README.md. Thiết kế: .claude/Task phases/Phase 3 - Checkpoint 1.md.
package regression

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"plexo-regression-test/internal/api"
	"plexo-regression-test/internal/env"
)

var (
	envFlag = flag.String("env", "local", "môi trường: local | dev (đọc config.<env>.json)")

	cfg   *env.Config
	runID string // mã lượt chạy: r + MMDDHHmmss — nằm trong tên mọi dữ liệu test tạo ra

	cleanupMu sync.Mutex
	cleanups  []func() // dọn dữ liệu sau cả lượt (tắt giftcode…)

	usersMu sync.Mutex
	users   []*User // mọi tài khoản tạo trong lượt (R08 kiểm sổ ví)
)

func TestMain(m *testing.M) {
	flag.Parse()
	var err error
	if cfg, err = env.Load(".", *envFlag); err != nil {
		fmt.Fprintln(os.Stderr, "regression:", err)
		os.Exit(2)
	}
	runID = "r" + time.Now().Format("0102150405")
	fmt.Printf("regression: env=%s run=%s\n", cfg.Env, runID)
	code := m.Run()
	cleanupMu.Lock()
	for i := len(cleanups) - 1; i >= 0; i-- {
		cleanups[i]()
	}
	cleanupMu.Unlock()
	os.Exit(code)
}

func addCleanup(f func()) {
	cleanupMu.Lock()
	cleanups = append(cleanups, f)
	cleanupMu.Unlock()
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	return c
}

// call gửi request REST; lỗi mạng làm ca thất bại ngay.
func call(t *testing.T, method, url string, auth api.Auth, body any) *api.Resp {
	t.Helper()
	r, err := api.Do(ctx(t), method, url, auth, body, nil)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return r
}

// expectStatus dừng ca nếu status khác want.
func expectStatus(t *testing.T, r *api.Resp, want int, what string) {
	t.Helper()
	if r.Status != want {
		t.Fatalf("%s: muốn %d, nhận %s", what, want, r)
	}
}

// expectError dừng ca nếu không phải lỗi status + code.
func expectError(t *testing.T, r *api.Resp, status int, code, what string) {
	t.Helper()
	if r.Status != status || r.Code() != code {
		t.Fatalf("%s: muốn %d %s, nhận %s", what, status, code, r)
	}
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------- Tài khoản ----------

// User là một tài khoản test của lượt chạy.
type User struct {
	UUID, Username, DisplayName, Password, Token string
}

func (u *User) Auth() api.Auth { return api.Auth{Token: u.Token} }

// newUser đăng ký tài khoản claude_<run>_<role> rồi đăng nhập.
func newUser(t *testing.T, role string) *User {
	t.Helper()
	u := &User{
		Username:    fmt.Sprintf("claude_%s_%s", runID, role),
		DisplayName: "Claude " + role,
		Password:    randHex(12),
	}
	r := call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/register", api.Auth{},
		map[string]string{"username": u.Username, "display_name": u.DisplayName, "password": u.Password})
	expectStatus(t, r, http.StatusCreated, "đăng ký "+u.Username)
	u.UUID, _ = r.Map()["uuid"].(string)
	u.Token = login(t, strings.ToUpper(u.Username), u.Password)
	usersMu.Lock()
	users = append(users, u)
	usersMu.Unlock()
	return u
}

// login trả token phiên lấy từ cookie (dừng ca nếu không đăng nhập được).
func login(t *testing.T, username, password string) string {
	t.Helper()
	r := call(t, http.MethodPost, cfg.Services.Admin+"/v1/auth/login", api.Auth{},
		map[string]string{"username": username, "password": password})
	expectStatus(t, r, http.StatusOK, "đăng nhập "+username)
	tok := sessionCookie(r)
	if tok == "" {
		t.Fatalf("đăng nhập %s: không có cookie %s", username, cfg.CookieName)
	}
	return tok
}

func sessionCookie(r *api.Resp) string {
	for _, c := range (&http.Response{Header: r.Header}).Cookies() {
		if c.Name == cfg.CookieName {
			return c.Value
		}
	}
	return ""
}

var (
	poolMu sync.Mutex
	pool   = map[string]*User{}
)

// player trả tài khoản dùng chung trong lượt theo vai (tạo lần đầu cần) — các ca Caro / ví / giftcode
// dùng chung để lượt chạy không tạo quá nhiều tài khoản. Mỗi ca phải trả tài khoản về trạng thái rảnh
// (không ở phòng, không có trận dở).
func player(t *testing.T, role string) *User {
	t.Helper()
	poolMu.Lock()
	defer poolMu.Unlock()
	if u, ok := pool[role]; ok {
		return u
	}
	u := newUser(t, role)
	pool[role] = u
	return u
}
