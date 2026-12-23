package regression

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// R15 — Kết nối, chơi với máy (spec 0004, 0005; nguồn D03, D05, D07).
func TestR15_choi_voi_may(t *testing.T) {
	u := player(t, "p1")
	ws, ready := connect(t, u)
	rules, _ := ready["rules"].(map[string]any)
	if num(rules["board_size"]) != 15 || num(rules["win_length"]) != 5 || num(rules["turn_timeout_seconds"]) <= 0 {
		t.Fatalf("rules = %s", jsonString(rules))
	}
	if ready["active_match_uuid"] != nil || ready["room"] != nil {
		t.Fatalf("tài khoản test không rảnh: active_match_uuid=%v room=%v", ready["active_match_uuid"], ready["room"])
	}
	send(t, ws, "bot.start", map[string]string{"level": "normal"})
	st := waitType(t, ws, "match.started")
	players, _ := st["players"].(map[string]any)
	if st["you"] != "X" || players["o"] != nil || st["mode"] != "bot" {
		t.Fatalf("match.started you=%v mode=%v players.o=%v", st["you"], st["mode"], players["o"])
	}
	id, _ := st["match_uuid"].(string)
	send(t, ws, "match.move", map[string]any{"match_uuid": id, "seq": 1, "x": 7, "y": 7})
	m1, m2 := waitType(t, ws, "match.moved"), waitType(t, ws, "match.moved")
	if m1["symbol"] != "X" || num(m1["seq"]) != 1 || m2["symbol"] != "O" || num(m2["seq"]) != 2 {
		t.Fatalf("hai nước: %s / %s", jsonString(m1), jsonString(m2))
	}
	send(t, ws, "match.resign", map[string]string{"match_uuid": id})
	if e := waitType(t, ws, "match.ended"); e["reason"] != "resign" || e["result"] != "o_win" {
		t.Fatalf("đầu hàng: %s", jsonString(e))
	}
	t.Logf("rules board 15 / win 5 / lượt %ds; bot.start → you=X, players.o=null; seq1 X → seq2 O (%v,%v)",
		num(rules["turn_timeout_seconds"]), m2["x"], m2["y"])
}

// R16 — Phòng Đấu: hai người tìm với khoảng cược giao nhau → ghép, mức cược = min(stake_max)
// (spec 0004, 0009; nguồn E07, E11, E13).
func TestR16_ghep_phong_dau(t *testing.T) {
	a, b := player(t, "p1"), player(t, "p2")
	fund(t, a, 60)
	fund(t, b, 50)
	wa, _ := connect(t, a)
	wb, _ := connect(t, b)
	A, B := &side{u: a, ws: wa}, &side{u: b, ws: wb}
	defer leaveRoom(t, A)
	defer leaveRoom(t, B)

	send(t, wa, "room.open", map[string]any{"stake_min": 30, "stake_max": 60, "ticket": nil})
	waitRoom(t, wa, "idle")
	send(t, wa, "room.find", nil)
	if st := waitRoom(t, wa, "searching"); num(st["stake_min"]) != 30 || num(st["stake_max"]) != 60 {
		t.Fatalf("phòng A đang tìm: %s", jsonString(st))
	}
	send(t, wb, "room.open", map[string]any{"stake_min": 20, "stake_max": 50, "ticket": nil})
	waitRoom(t, wb, "idle")
	send(t, wb, "room.find", nil)
	sa, sb := waitRoom(t, wa, "ready_check"), waitRoom(t, wb, "ready_check")
	if num(sa["stake"]) != 50 || num(sb["stake"]) != 50 {
		t.Fatalf("mức cược phòng: A=%v B=%v, muốn 50", sa["stake"], sb["stake"])
	}
	seats, _ := sa["seats"].([]any)
	if len(seats) != 2 || seatUser(seats[1]) != b.UUID {
		t.Fatalf("A ghép nhầm đối thủ (dev có người khác đang tìm?): %s", jsonString(seats))
	}
	t.Log("A 30–60 đang tìm, B 20–50 → ghép, stake=50 ở cả hai phía")
}

// R17 — Phòng tự tạo: tạo, vào bằng mã chữ thường có khoảng trắng (spec 0004; nguồn F01, F02).
func TestR17_phong_tu_tao(t *testing.T) {
	a, b := player(t, "p1"), player(t, "p2")
	wa, _ := connect(t, a)
	wb, _ := connect(t, b)
	A, B := &side{u: a, ws: wa}, &side{u: b, ws: wb}
	defer leaveRoom(t, B)
	defer leaveRoom(t, A)

	send(t, wa, "room.create", map[string]int{"stake": 0})
	st := waitRoom(t, wa, "waiting")
	code, _ := st["code"].(string)
	if len(code) != 6 || strings.ContainsAny(code, "0O1IL") || st["kind"] != "custom" || st["host_user_uuid"] != a.UUID {
		t.Fatalf("phòng tự tạo: %s", jsonString(st))
	}
	typed := " " + strings.ToLower(code) + " "
	send(t, wb, "room.join", map[string]string{"code": typed})
	sb := waitRoom(t, wb, "ready_check")
	waitRoom(t, wa, "ready_check")
	if seats, _ := sb["seats"].([]any); len(seats) != 2 || seatUser(seats[0]) != b.UUID || seatUser(seats[1]) != a.UUID {
		t.Fatalf("ghế phía B: %s", jsonString(sb["seats"]))
	}
	t.Logf("room.create → waiting, mã %s; join %q → ready_check, 2 ghế", code, typed)
}

// R18 — Trận có cược tới khi thắng 5 quân: giữ tiền lúc bắt đầu, chia lúc kết thúc, phòng về chờ
// sẵn sàng (spec 0004, 0005, 0009; nguồn G01, G03, K01, K02).
func TestR18_tran_co_cuoc(t *testing.T) {
	const stake = 10
	a, b := player(t, "p1"), player(t, "p2")
	fund(t, a, stake)
	fund(t, b, stake)
	wa, _ := connect(t, a)
	wb, _ := connect(t, b)
	A, B := &side{u: a, ws: wa}, &side{u: b, ws: wb}
	defer leaveRoom(t, B)
	defer leaveRoom(t, A)

	customRoom(t, A, B, stake)
	before := map[string]walletMe{a.UUID: wallet(t, a), b.UUID: wallet(t, b)}
	x, o, id := startPair(t, A, B)
	for _, s := range []*side{x, o} {
		w := wallet(t, s.u)
		if w.Held != before[s.u.UUID].Held+stake || w.Balance != before[s.u.UUID].Balance-stake {
			t.Fatalf("%s lúc bắt đầu: %+v → %+v, muốn giữ %d", s.u.Username, before[s.u.UUID], w, stake)
		}
	}
	ex, eo := playXWins(t, x, o, id)
	for _, e := range []map[string]any{ex, eo} {
		if e["result"] != "x_win" || e["reason"] != "five_in_row" || num(e["stake"]) != stake {
			t.Fatalf("match.ended: %s", jsonString(e))
		}
	}
	if line, _ := ex["winning_line"].([]any); len(line) != 5 {
		t.Fatalf("winning_line: %v", ex["winning_line"])
	}
	bx, bo := before[x.u.UUID], before[o.u.UUID]
	waitWallet(t, x.u, func(w walletMe) bool { return w.Held == bx.Held && w.Balance == bx.Balance+stake }, "người thắng nhận 2 × cược")
	waitWallet(t, o.u, func(w walletMe) bool { return w.Held == bo.Held && w.Balance == bo.Balance-stake }, "người thua mất cược")
	waitRoomAfter(t, x.ws, id)
	waitRoomAfter(t, o.ws, id)
	t.Logf("trận %s cược %d: bắt đầu giữ %d mỗi người; X thắng five_in_row → X +%d, O −%d; phòng về ready_check", id[:8], stake, stake, stake, stake)
}

// R19 — Đầu hàng; thoát trận (spec 0005; nguồn G06, G07).
func TestR19_dau_hang_thoat_tran(t *testing.T) {
	a, b := player(t, "p1"), player(t, "p2")
	wa, _ := connect(t, a)
	wb, _ := connect(t, b)
	A, B := &side{u: a, ws: wa}, &side{u: b, ws: wb} // A chủ phòng
	defer leaveRoom(t, A)
	defer leaveRoom(t, B)
	customRoom(t, A, B, 0)

	// Đầu hàng: người cầm O đầu hàng ngay khi X chưa đi → X thắng, phòng về ready_check.
	x, o, id := startPair(t, A, B)
	send(t, o.ws, "match.resign", map[string]string{"match_uuid": id})
	for _, s := range []*side{x, o} {
		if e := waitType(t, s.ws, "match.ended"); e["reason"] != "resign" || e["result"] != "x_win" {
			t.Fatalf("đầu hàng (%s): %s", s.u.Username, jsonString(e))
		}
		waitRoomAfter(t, s.ws, id)
	}

	// Thoát trận: khách (B) thoát → B thua, B nhận room.closed left; phòng của chủ (A) về waiting.
	x, o, id = startPair(t, A, B)
	send(t, B.ws, "match.leave", map[string]string{"match_uuid": id})
	want := "x_win"
	if B.sym == "X" {
		want = "o_win"
	}
	for _, s := range []*side{A, B} {
		if e := waitType(t, s.ws, "match.ended"); e["reason"] != "left" || e["result"] != want {
			t.Fatalf("thoát trận (%s): %s", s.u.Username, jsonString(e))
		}
	}
	if c := waitType(t, B.ws, "room.closed"); c["reason"] != "left" {
		t.Fatalf("người thoát nhận room.closed %v", c["reason"])
	}
	waitRoom(t, A.ws, "waiting")
	t.Logf("O đầu hàng → resign x_win, về ready_check; khách thoát trận → left %s, khách room.closed left, chủ phòng về waiting", want)
}

// R20 — Mất kết nối giữa trận, kết nối lại (spec 0005; nguồn D09).
func TestR20_ket_noi_lai(t *testing.T) {
	u := player(t, "p1")
	ws, _ := connect(t, u)
	send(t, ws, "bot.start", map[string]string{"level": "normal"})
	id, _ := waitType(t, ws, "match.started")["match_uuid"].(string)
	send(t, ws, "match.move", map[string]any{"match_uuid": id, "seq": 1, "x": 7, "y": 7})
	waitType(t, ws, "match.moved")
	waitType(t, ws, "match.moved")
	ws.Close()

	ws2, ready := connect(t, u)
	if ready["active_match_uuid"] != id {
		t.Fatalf("session.ready.active_match_uuid = %v, muốn %s", ready["active_match_uuid"], id)
	}
	send(t, ws2, "match.sync", map[string]string{"match_uuid": id})
	st := waitType(t, ws2, "match.state")
	if moves, _ := st["moves"].([]any); len(moves) != 2 || st["status"] != "playing" {
		t.Fatalf("match.state: status=%v moves=%d", st["status"], len(moves))
	}
	send(t, ws2, "match.resign", map[string]string{"match_uuid": id})
	waitType(t, ws2, "match.ended")
	t.Log("đóng WS giữa trận; mở lại: active_match_uuid khớp; match.sync → match.state 2 nước, playing")
}

// R21 — Trận vừa chơi có trong lịch sử, chi tiết, thống kê (spec 0006; nguồn H01, H03, H04).
func TestR21_lich_su_thong_ke(t *testing.T) {
	u, other := player(t, "p1"), player(t, "p2")
	totalBefore := meStats(t, u)
	ws, _ := connect(t, u)
	send(t, ws, "bot.start", map[string]string{"level": "normal"})
	id, _ := waitType(t, ws, "match.started")["match_uuid"].(string)
	send(t, ws, "match.move", map[string]any{"match_uuid": id, "seq": 1, "x": 7, "y": 7})
	waitType(t, ws, "match.moved")
	waitType(t, ws, "match.moved")
	send(t, ws, "match.resign", map[string]string{"match_uuid": id})
	waitType(t, ws, "match.ended")

	var found bool
	for i := 0; i < 20 && !found; i++ { // lưu trận chạy ngay sau khi kết thúc
		r := call(t, http.MethodGet, cfg.Services.Caro+"/v1/matches?page=1&page_size=5&mode=bot", u.Auth(), nil)
		expectStatus(t, r, http.StatusOK, "lịch sử")
		var p struct {
			Items []struct {
				UUID      string `json:"uuid"`
				Outcome   string `json:"outcome"`
				EndReason string `json:"end_reason"`
			} `json:"items"`
		}
		if err := r.JSON(&p); err != nil {
			t.Fatal(err)
		}
		for _, m := range p.Items {
			if m.UUID == id {
				if m.Outcome != "loss" || m.EndReason != "resign" {
					t.Fatalf("lịch sử: outcome=%s end_reason=%s", m.Outcome, m.EndReason)
				}
				found = true
			}
		}
		if !found {
			sleep(500)
		}
	}
	if !found {
		t.Fatalf("trận %s không có trong lịch sử", id)
	}
	r := call(t, http.MethodGet, cfg.Services.Caro+"/v1/matches/"+id, u.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "chi tiết trận")
	if moves, _ := r.Map()["moves"].([]any); len(moves) != 2 {
		t.Fatalf("chi tiết trận có %d nước, muốn 2", len(moves))
	}
	expectError(t, call(t, http.MethodGet, cfg.Services.Caro+"/v1/matches/"+id, other.Auth(), nil),
		http.StatusNotFound, "MATCH_NOT_FOUND", "người không tham gia xem chi tiết")
	if after := meStats(t, u); after != totalBefore+1 {
		t.Fatalf("/me stats.total %d → %d, muốn +1", totalBefore, after)
	}
	t.Logf("trận %s: có trong lịch sử (loss, resign); chi tiết 2 nước; người khác 404; /me total +1", id[:8])
}

func meStats(t *testing.T, u *User) int64 {
	t.Helper()
	r := call(t, http.MethodGet, cfg.Services.Caro+"/v1/me", u.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "/me")
	stats, _ := r.Map()["stats"].(map[string]any)
	return num(stats["total"])
}

func seatUser(v any) string {
	m, _ := v.(map[string]any)
	s, _ := m["user_uuid"].(string)
	return s
}

// R22 — Điểm và vé sau trận Đấu: đang có mùa → điểm cộng / trừ đúng, vé cộng thêm của người thắng bị
// trừ; nghỉ giữa mùa → rating = null, vé không bị trừ (spec 0010, 0011; nguồn L08, L11, M06, M07).
func TestR22_diem_va_ve(t *testing.T) {
	a, b := player(t, "p1"), player(t, "p2")
	for _, u := range []*User{a, b} {
		if tickets(t, u)["plus_100"] == 0 {
			giveTickets(t, u, map[string]int{"plus_100": 1})
		}
	}
	tk := map[string]map[string]int{a.UUID: tickets(t, a), b.UUID: tickets(t, b)}
	r := call(t, http.MethodGet, cfg.Services.Caro+"/v1/me", a.Auth(), nil)
	expectStatus(t, r, http.StatusOK, "/me")
	inSeason := r.Map()["ranking"] != nil

	wa, _ := connect(t, a)
	wb, _ := connect(t, b)
	A, B := &side{u: a, ws: wa}, &side{u: b, ws: wb}
	defer leaveRoom(t, A)
	defer leaveRoom(t, B)
	open := map[string]any{"stake_min": 0, "stake_max": 0, "ticket": "plus_100"}
	send(t, wa, "room.open", open)
	waitRoom(t, wa, "idle")
	send(t, wa, "room.find", nil)
	waitRoom(t, wa, "searching")
	send(t, wb, "room.open", open)
	waitRoom(t, wb, "idle")
	send(t, wb, "room.find", nil)
	sa := waitRoom(t, wa, "ready_check")
	waitRoom(t, wb, "ready_check")
	if seats, _ := sa["seats"].([]any); len(seats) != 2 || seatUser(seats[1]) != b.UUID {
		t.Fatalf("A ghép nhầm đối thủ: %s", jsonString(sa["seats"]))
	}
	x, o, id := startPair(t, A, B)
	ex, eo := playXWins(t, x, o, id)
	sleep(1000) // trừ vé cùng giao dịch lưu trận
	tx, to := tickets(t, x.u), tickets(t, o.u)
	if !inSeason {
		if ex["rating"] != nil || eo["rating"] != nil {
			t.Fatalf("nghỉ giữa mùa mà có rating: %v / %v", ex["rating"], eo["rating"])
		}
		if tx["plus_100"] != tk[x.u.UUID]["plus_100"] || to["plus_100"] != tk[o.u.UUID]["plus_100"] {
			t.Fatalf("nghỉ giữa mùa mà vé bị trừ: %v → %v / %v → %v", tk[x.u.UUID], tx, tk[o.u.UUID], to)
		}
		t.Logf("không có mùa đang diễn ra: rating = null cả hai; vé plus_100 không bị trừ")
		return
	}
	rx, _ := ex["rating"].(map[string]any)
	ro, _ := eo["rating"].(map[string]any)
	if rx == nil || ro == nil {
		t.Fatalf("đang có mùa mà thiếu rating: %v / %v", ex["rating"], eo["rating"])
	}
	parts, _ := rx["parts"].(map[string]any)
	delta, adjust := num(rx["delta"]), num(parts["adjust"])
	if rx["ticket"] != "plus_100" || delta <= 0 || adjust*2 != delta {
		t.Fatalf("người thắng: %s — muốn ticket plus_100, adjust = delta/2", jsonString(rx))
	}
	if tx["plus_100"] != tk[x.u.UUID]["plus_100"]-1 {
		t.Fatalf("vé người thắng %v → %v, muốn −1 plus_100", tk[x.u.UUID], tx)
	}
	if to["plus_100"] != tk[o.u.UUID]["plus_100"] || ro["ticket"] != nil {
		t.Fatalf("người thua (vé cộng thêm không có tác dụng): vé %v → %v, rating %s", tk[o.u.UUID], to, jsonString(ro))
	}
	t.Logf("mùa %v: X +%d (adjust %d, plus_100 bị trừ), O %d (vé không bị trừ)", rx["season"], delta, adjust, num(ro["delta"]))
}

func sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }
