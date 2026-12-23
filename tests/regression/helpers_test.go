package regression

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"plexo-regression-test/internal/api"
)

// ---------- Ví ----------

type walletMe struct {
	Balance int64 `json:"balance"`
	Held    int64 `json:"held"`
}

func wallet(t *testing.T, u *User) walletMe {
	t.Helper()
	r := call(t, http.MethodGet, cfg.Services.Wallet+"/v1/me", u.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "ví của "+u.Username)
	var w walletMe
	if err := r.JSON(&w); err != nil {
		t.Fatal(err)
	}
	return w
}

// waitWallet chờ ví thỏa điều kiện (chia cược chạy sau khi lưu trận).
func waitWallet(t *testing.T, u *User, ok func(walletMe) bool, what string) walletMe {
	t.Helper()
	var w walletMe
	for i := 0; i < 20; i++ {
		if w = wallet(t, u); ok(w) {
			return w
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("%s: ví %s = %+v", what, u.Username, w)
	return w
}

type transaction struct {
	UUID         string `json:"uuid"`
	App          string `json:"app"`
	Type         string `json:"type"`
	Amount       int64  `json:"amount"`
	BalanceAfter int64  `json:"balance_after"`
}

// transactions đọc toàn bộ lịch sử giao dịch (mới nhất trước).
func transactions(t *testing.T, u *User) []transaction {
	t.Helper()
	var all []transaction
	for page := 1; ; page++ {
		r := call(t, http.MethodGet, fmt.Sprintf("%s/v1/me/transactions?page=%d&page_size=100", cfg.Services.Wallet, page), u.Auth(), nil)
		expectStatus(t, r, http.StatusOK, "giao dịch của "+u.Username)
		var p struct {
			Items []transaction `json:"items"`
			Total int           `json:"total"`
		}
		if err := r.JSON(&p); err != nil {
			t.Fatal(err)
		}
		all = append(all, p.Items...)
		if len(p.Items) == 0 || len(all) >= p.Total {
			return all
		}
	}
}

// ---------- Giftcode ----------

var codeSeq atomic.Int32

type part struct {
	Handler     string            `json:"handler"`
	Payload     any               `json:"payload"`
	Description map[string]string `json:"description"`
}

func coinPart(amount int) part {
	return part{Handler: "wallet.coin", Payload: map[string]int{"amount": amount},
		Description: map[string]string{"vi": fmt.Sprintf("%d PXC", amount), "en": fmt.Sprintf("%d PXC", amount)}}
}

func ticketPart(tickets map[string]int) part {
	return part{Handler: "caro.ticket", Payload: tickets, Description: map[string]string{"vi": "Vé điểm", "en": "Point tickets"}}
}

type giftCode struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
}

// createCode tạo giftcode TEST<run><số>; tự tắt khi hết lượt chạy. extra: max_redemptions, expires_at…
func createCode(t *testing.T, parts []part, extra map[string]any) giftCode {
	t.Helper()
	code := fmt.Sprintf("TEST%s%02d", strings.ToUpper(runID), codeSeq.Add(1))
	body := map[string]any{
		"code":  code,
		"title": map[string]string{"vi": "Quà hồi quy " + runID, "en": "Regression gift " + runID},
		"parts": parts,
	}
	for k, v := range extra {
		body[k] = v
	}
	r := call(t, http.MethodPost, cfg.Services.Gift+"/v1/codes", api.Auth{AdminKey: cfg.AdminKeys.Gift}, body)
	expectStatus(t, r, http.StatusCreated, "tạo giftcode "+code)
	var out struct {
		Items []giftCode `json:"items"`
	}
	if err := r.JSON(&out); err != nil || len(out.Items) != 1 {
		t.Fatalf("tạo giftcode %s: %s", code, r)
	}
	gc := out.Items[0]
	addCleanup(func() { setCodeActive(gc.UUID, false) })
	return gc
}

func setCodeActive(uuid string, active bool) {
	r, err := api.Do(context.Background(), http.MethodPatch, cfg.Services.Gift+"/v1/codes/"+uuid, api.Auth{AdminKey: cfg.AdminKeys.Gift},
		map[string]any{"is_active": active}, nil)
	if err != nil || r.Status != http.StatusOK {
		fmt.Printf("regression: không tắt được giftcode %s: %v %v\n", uuid, err, r)
	}
}

func redeem(t *testing.T, u *User, code string) *api.Resp {
	t.Helper()
	return call(t, http.MethodPost, cfg.Services.Gift+"/v1/redemptions", u.Auth(), map[string]string{"code": code})
}

// fund nạp PXC cho u qua một giftcode test.
func fund(t *testing.T, u *User, amount int) {
	t.Helper()
	gc := createCode(t, []part{coinPart(amount)}, nil)
	expectStatus(t, redeem(t, u, gc.Code), http.StatusOK, "nạp PXC cho "+u.Username)
}

// giveTickets trao vé điểm cho u qua một giftcode test.
func giveTickets(t *testing.T, u *User, tickets map[string]int) {
	t.Helper()
	gc := createCode(t, []part{ticketPart(tickets)}, nil)
	expectStatus(t, redeem(t, u, gc.Code), http.StatusOK, "trao vé cho "+u.Username)
}

func tickets(t *testing.T, u *User) map[string]int {
	t.Helper()
	r := call(t, http.MethodGet, cfg.Services.Caro+"/v1/tickets", u.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "kho vé của "+u.Username)
	m := map[string]int{}
	if err := r.JSON(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

// ---------- Caro ----------

const wsWait = 10 * time.Second

// connect mở WebSocket của u và đọc session.ready.
func connect(t *testing.T, u *User) (*api.WS, map[string]any) {
	t.Helper()
	ws, err := api.Dial(cfg.WSURL, cfg.Origin, u.Token)
	if err != nil {
		t.Fatalf("%s: %v", u.Username, err)
	}
	t.Cleanup(ws.Close)
	m, err := ws.WaitType(wsWait, "session.ready")
	if err != nil {
		t.Fatalf("%s: %v", u.Username, err)
	}
	return ws, m.Map()
}

// send gửi message, dừng ca nếu lỗi ghi.
func send(t *testing.T, ws *api.WS, typ string, payload any) string {
	t.Helper()
	id, err := ws.Send(typ, payload)
	if err != nil {
		t.Fatalf("gửi %s: %v", typ, err)
	}
	return id
}

func waitType(t *testing.T, ws *api.WS, typ string) map[string]any {
	t.Helper()
	m, err := ws.WaitType(wsWait, typ)
	if err != nil {
		t.Fatal(err)
	}
	return m.Map()
}

// waitRoom chờ room.state có status mong muốn.
func waitRoom(t *testing.T, ws *api.WS, status string) map[string]any {
	t.Helper()
	m, err := ws.Wait(wsWait, func(m api.Msg) bool { return m.Type == "room.state" && m.Map()["status"] == status })
	if err != nil {
		t.Fatalf("chờ room.state %s: %v (đang có: %s)", status, err, ws.Pending())
	}
	return m.Map()
}

// waitRoomAfter chờ room.state ready_check sau trận matchUUID (last_match khớp) — bỏ qua room.state
// cũ còn trong hàng đợi (ví dụ lúc bấm sẵn sàng, phòng vẫn ready_check).
func waitRoomAfter(t *testing.T, ws *api.WS, matchUUID string) map[string]any {
	t.Helper()
	m, err := ws.Wait(wsWait, func(m api.Msg) bool {
		if m.Type != "room.state" {
			return false
		}
		p := m.Map()
		lm, _ := p["last_match"].(map[string]any)
		return p["status"] == "ready_check" && lm["match_uuid"] == matchUUID
	})
	if err != nil {
		t.Fatalf("chờ room.state ready_check sau trận %s: %v (đang có: %s)", matchUUID, err, ws.Pending())
	}
	return m.Map()
}

func expectWSError(t *testing.T, ws *api.WS, id, code string) {
	t.Helper()
	got, err := ws.WaitError(wsWait, id)
	if err != nil {
		t.Fatal(err)
	}
	if got != code {
		t.Fatalf("lỗi %s: muốn %s, nhận %s", id, code, got)
	}
}

// side là một người chơi trong trận: kết nối và quân của mình.
type side struct {
	u     *User
	ws    *api.WS
	sym   string
	moved int
}

// startPair cho hai người trong cùng phòng (đang ready_check) cùng sẵn sàng tới khi trận bắt đầu.
// Trả (bên X, bên O, match_uuid).
func startPair(t *testing.T, a, b *side) (*side, *side, string) {
	t.Helper()
	send(t, a.ws, "room.ready", map[string]bool{"ready": true})
	send(t, b.ws, "room.ready", map[string]bool{"ready": true})
	ma := waitType(t, a.ws, "match.started")
	mb := waitType(t, b.ws, "match.started")
	id, _ := ma["match_uuid"].(string)
	if id == "" || mb["match_uuid"] != id {
		t.Fatalf("match.started không khớp: %v / %v", ma["match_uuid"], mb["match_uuid"])
	}
	a.sym, _ = ma["you"].(string)
	b.sym, _ = mb["you"].(string)
	waitRoom(t, a.ws, "playing")
	waitRoom(t, b.ws, "playing")
	if a.sym == "X" {
		return a, b, id
	}
	return b, a, id
}

// playXWins: X đi hàng y=7 từ x=3, O đi hàng y=0 — X thắng ở nước thứ 9.
// Cả hai nhận match.ended; trả payload match.ended của X và O.
func playXWins(t *testing.T, x, o *side, matchUUID string) (map[string]any, map[string]any) {
	t.Helper()
	seq := 0
	for i := 0; i < 5; i++ {
		seq++
		send(t, x.ws, "match.move", map[string]any{"match_uuid": matchUUID, "seq": seq, "x": 3 + i, "y": 7})
		waitMoved(t, x, o, seq)
		if i == 4 {
			break
		}
		seq++
		send(t, o.ws, "match.move", map[string]any{"match_uuid": matchUUID, "seq": seq, "x": 3 + i, "y": 0})
		waitMoved(t, x, o, seq)
	}
	return waitType(t, x.ws, "match.ended"), waitType(t, o.ws, "match.ended")
}

func waitMoved(t *testing.T, x, o *side, seq int) {
	t.Helper()
	for _, s := range []*side{x, o} {
		_, err := s.ws.Wait(wsWait, func(m api.Msg) bool {
			if m.Type != "match.moved" {
				return false
			}
			n, _ := m.Map()["seq"].(float64)
			return int(n) == seq
		})
		if err != nil {
			t.Fatalf("%s chờ match.moved seq %d: %v (đang có: %s)", s.u.Username, seq, err, s.ws.Pending())
		}
	}
}

// customRoom: host tạo phòng tự tạo với mức cược, guest vào bằng mã. Cả hai ở ready_check.
func customRoom(t *testing.T, host, guest *side, stake int) string {
	t.Helper()
	send(t, host.ws, "room.create", map[string]int{"stake": stake})
	st := waitRoom(t, host.ws, "waiting")
	code, _ := st["code"].(string)
	if len(code) != 6 {
		t.Fatalf("mã phòng %q", code)
	}
	send(t, guest.ws, "room.join", map[string]string{"code": code})
	waitRoom(t, guest.ws, "ready_check")
	waitRoom(t, host.ws, "ready_check")
	return code
}

// leaveRoom đưa người chơi ra khỏi phòng (bỏ qua nếu không ở phòng nào).
func leaveRoom(t *testing.T, s *side) {
	t.Helper()
	send(t, s.ws, "room.leave", nil)
	_, _ = s.ws.Wait(wsWait, func(m api.Msg) bool {
		return m.Type == "room.closed" || (m.Type == "error" && m.Map()["code"] == "ROOM_NOT_FOUND")
	})
}

func num(v any) int64 {
	f, _ := v.(float64)
	return int64(f)
}

func jsonString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
