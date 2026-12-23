package regression

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"plexo-regression-test/internal/api"
)

// R09 — Tạo code PXC, nhập dạng chữ thường có `-` và khoảng trắng (spec 0008; nguồn J01, J04).
func TestR09_nhap_giftcode(t *testing.T) {
	u := player(t, "p1")
	before := wallet(t, u).Balance
	gc := createCode(t, []part{coinPart(25)}, nil)
	typed := " " + strings.ToLower(gc.Code[:4]) + "-" + strings.ToLower(gc.Code[4:]) + " "
	r := redeem(t, u, typed)
	expectStatus(t, r, http.StatusOK, "nhập "+typed)
	m := r.Map()
	if m["status"] != "succeeded" || m["code"] != gc.Code {
		t.Fatalf("response %s", r)
	}
	if after := wallet(t, u).Balance; after != before+25 {
		t.Fatalf("số dư %d → %d, muốn +25", before, after)
	}
	t.Logf("nhập %q → 200 succeeded code=%s; số dư +25", typed, gc.Code)
}

// R10 — Nhập lại → 409, số dư không đổi (spec 0008; nguồn J05).
func TestR10_nhap_lai(t *testing.T) {
	u := player(t, "p1")
	gc := createCode(t, []part{coinPart(7)}, nil)
	expectStatus(t, redeem(t, u, gc.Code), http.StatusOK, "nhập lần 1")
	before := wallet(t, u).Balance
	expectError(t, redeem(t, u, gc.Code), http.StatusConflict, "GIFT_CODE_ALREADY_REDEEMED", "nhập lần 2")
	if after := wallet(t, u).Balance; after != before {
		t.Fatalf("số dư đổi %d → %d sau khi nhập lại", before, after)
	}
	t.Log("lần 1 → 200; lần 2 → 409 GIFT_CODE_ALREADY_REDEEMED, số dư không đổi")
}

// R11 — 5 request song song cùng code: một lượt nhập, quà trao một lần (spec 0008; nguồn J11).
func TestR11_nhap_dong_thoi(t *testing.T) {
	u := player(t, "p1")
	gc := createCode(t, []part{coinPart(11)}, nil)
	before := wallet(t, u).Balance
	statuses := make([]int, 5)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := api.Do(ctx(t), http.MethodPost, cfg.Services.Gift+"/v1/redemptions", u.Auth(), map[string]string{"code": gc.Code}, nil)
			if err == nil {
				statuses[i] = r.Status
			}
		}()
	}
	wg.Wait()
	count := map[int]int{}
	for _, s := range statuses {
		count[s]++
	}
	if count[http.StatusOK] != 1 || count[http.StatusOK]+count[http.StatusAccepted]+count[http.StatusConflict] != 5 {
		t.Fatalf("status %v — muốn đúng một 200, còn lại 202 / 409", statuses)
	}
	if after := wallet(t, u).Balance; after != before+11 {
		t.Fatalf("số dư %d → %d, muốn +11 đúng một lần", before, after)
	}
	r := call(t, http.MethodGet, cfg.Services.Gift+"/v1/codes/"+gc.UUID, api.Auth{AdminKey: cfg.AdminKeys.Gift}, nil)
	if n := num(r.Map()["redeemed_count"]); n != 1 {
		t.Fatalf("redeemed_count = %d, muốn 1", n)
	}
	t.Logf("%d×200, %d×202, %d×409; redeemed_count 1; số dư +11 một lần", count[200], count[202], count[409])
}

// R12 — Code không có / tắt; hết hạn; hết lượt (spec 0008; nguồn J06–J08).
func TestR12_code_khong_hop_le(t *testing.T) {
	u, other := player(t, "p1"), player(t, "p2")
	expectError(t, redeem(t, u, "TESTNONE"+strings.ToUpper(randHex(4))), http.StatusNotFound, "GIFT_CODE_NOT_FOUND", "code không có")

	off := createCode(t, []part{coinPart(1)}, map[string]any{"is_active": false})
	expectError(t, redeem(t, u, off.Code), http.StatusNotFound, "GIFT_CODE_NOT_FOUND", "code tắt")

	exp := createCode(t, []part{coinPart(1)}, nil)
	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	expectStatus(t, call(t, http.MethodPatch, cfg.Services.Gift+"/v1/codes/"+exp.UUID, api.Auth{AdminKey: cfg.AdminKeys.Gift},
		map[string]any{"expires_at": past}), http.StatusOK, "đặt hạn ở quá khứ")
	expectError(t, redeem(t, u, exp.Code), http.StatusGone, "GIFT_CODE_EXPIRED", "code hết hạn")

	one := createCode(t, []part{coinPart(1)}, map[string]any{"max_redemptions": 1})
	expectStatus(t, redeem(t, other, one.Code), http.StatusOK, "người đầu nhập code 1 lượt")
	expectError(t, redeem(t, u, one.Code), http.StatusConflict, "GIFT_CODE_EXHAUSTED", "code hết lượt")
	t.Log("không có / tắt → 404 GIFT_CODE_NOT_FOUND; hết hạn → 410 GIFT_CODE_EXPIRED; hết lượt → 409 GIFT_CODE_EXHAUSTED")
}

// R13 — Code 2 phần PXC + vé điểm (spec 0008, 0011; nguồn J10, M01).
func TestR13_qua_nhieu_phan(t *testing.T) {
	u := player(t, "p1")
	wBefore, tBefore := wallet(t, u).Balance, tickets(t, u)
	gc := createCode(t, []part{coinPart(13), ticketPart(map[string]int{"minus_50": 1, "plus_100": 2})}, nil)
	expectStatus(t, redeem(t, u, gc.Code), http.StatusOK, "nhập code 2 phần")
	wAfter, tAfter := wallet(t, u).Balance, tickets(t, u)
	if wAfter != wBefore+13 || tAfter["minus_50"] != tBefore["minus_50"]+1 || tAfter["plus_100"] != tBefore["plus_100"]+2 {
		t.Fatalf("số dư %d → %d, vé %v → %v", wBefore, wAfter, tBefore, tAfter)
	}
	t.Logf("số dư +13; vé %v → %v", tBefore, tAfter)
}

// R14 — Phần quà gặp handler lỗi tạm: lượt nhập đang xử lý, nhập lại 409; sửa handler rồi quản trị
// gọi lại → phần thiếu được trao đúng một lần (spec 0008; nguồn J18 — nhánh lỗi tạm).
func TestR14_handler_loi_va_goi_lai(t *testing.T) {
	u := player(t, "p1")
	admin := api.Auth{AdminKey: cfg.AdminKeys.Gift}
	coin := findHandler(t, "wallet.coin")
	down := ensureDownHandler(t, coin)
	defer func() {
		_, _ = api.Do(ctx(t), http.MethodPatch, cfg.Services.Gift+"/v1/handlers/"+down, admin, map[string]any{"is_active": false}, nil)
	}()

	before := wallet(t, u).Balance
	gc := createCode(t, []part{coinPart(3), {Handler: downHandlerCode, Payload: map[string]int{"amount": 4},
		Description: map[string]string{"vi": "4 PXC", "en": "4 PXC"}}}, nil)
	r := redeem(t, u, gc.Code)
	expectStatus(t, r, http.StatusAccepted, "nhập code có phần lỗi tạm")
	if r.Map()["status"] != "processing" {
		t.Fatalf("response %s, muốn processing", r)
	}
	if got := wallet(t, u).Balance; got != before+3 {
		t.Fatalf("số dư %d → %d, muốn +3 (phần 1 đã trao)", before, got)
	}
	expectError(t, redeem(t, u, gc.Code), http.StatusConflict, "GIFT_CODE_ALREADY_REDEEMED", "nhập lại khi đang xử lý")

	red := redemptionOf(t, gc.UUID)
	if red.Status != "processing" {
		t.Fatalf("lượt nhập %s, muốn processing", red.Status)
	}
	if cfg.GiftWalletKey == "" {
		t.Logf("202 processing, +3; nhập lại 409; bỏ qua phần phục hồi (config thiếu gift_wallet_key)")
		return
	}
	// Sửa handler: trỏ về API ví thật → quản trị gọi lại.
	expectStatus(t, call(t, http.MethodPatch, cfg.Services.Gift+"/v1/handlers/"+down, admin,
		map[string]any{"url": coin.URL, "api_key": cfg.GiftWalletKey, "timeout_ms": 5000}), http.StatusOK, "sửa handler test")
	rr := call(t, http.MethodPost, cfg.Services.Gift+"/v1/redemptions/"+red.UUID+"/retry", admin, nil)
	if rr.Status >= 300 && rr.Code() != "GIFT_REDEMPTION_NOT_RETRYABLE" { // job tự gọi lại có thể đã chạy trước
		t.Fatalf("gọi lại: %s", rr)
	}
	for i := 0; i < 20 && red.Status != "succeeded"; i++ {
		time.Sleep(500 * time.Millisecond)
		red = redemptionOf(t, gc.UUID)
	}
	if red.Status != "succeeded" {
		t.Fatalf("lượt nhập sau gọi lại: %s", red.Status)
	}
	if got := wallet(t, u).Balance; got != before+7 {
		t.Fatalf("số dư %d → %d, muốn +7 (mỗi phần đúng một lần)", before, got)
	}
	t.Logf("202 processing, +3; nhập lại 409; sửa handler + gọi lại (%d) → succeeded, tổng +7", rr.Status)
}

const downHandlerCode = "test.claude_down"

type handler struct {
	UUID          string          `json:"uuid"`
	Code          string          `json:"code"`
	URL           string          `json:"url"`
	PayloadSchema json.RawMessage `json:"payload_schema"`
	IsActive      bool            `json:"is_active"`
}

func findHandler(t *testing.T, code string) *handler {
	t.Helper()
	r := call(t, http.MethodGet, cfg.Services.Gift+"/v1/handlers?page=1&page_size=100", api.Auth{AdminKey: cfg.AdminKeys.Gift}, nil)
	expectStatus(t, r, http.StatusOK, "danh sách handler")
	var p struct {
		Items []handler `json:"items"`
	}
	if err := r.JSON(&p); err != nil {
		t.Fatal(err)
	}
	for _, h := range p.Items {
		if h.Code == code {
			return &h
		}
	}
	return nil
}

// ensureDownHandler đưa handler test.claude_down về trạng thái "lỗi tạm" (host không tồn tại), đang bật;
// cùng payload_schema với wallet.coin để khi sửa URL thì trao PXC thật.
func ensureDownHandler(t *testing.T, coin *handler) string {
	t.Helper()
	if coin == nil {
		t.Fatal("không có handler wallet.coin")
	}
	broken := map[string]any{
		"url": "http://claude-down.invalid/gift-parts/coin", "api_key": "claude-down-" + randHex(4),
		"timeout_ms": 1000, "payload_schema": coin.PayloadSchema, "is_active": true,
	}
	admin := api.Auth{AdminKey: cfg.AdminKeys.Gift}
	if h := findHandler(t, downHandlerCode); h != nil {
		expectStatus(t, call(t, http.MethodPatch, cfg.Services.Gift+"/v1/handlers/"+h.UUID, admin, broken), http.StatusOK, "đặt lại handler test")
		return h.UUID
	}
	body := map[string]any{"code": downHandlerCode, "service": "claude-regression",
		"name":        map[string]string{"vi": "Handler test (lỗi tạm)", "en": "Test handler (temporary error)"},
		"description": map[string]string{"vi": "Bộ hồi quy — host không tồn tại", "en": "Regression suite — unknown host"}}
	for k, v := range broken {
		body[k] = v
	}
	r := call(t, http.MethodPost, cfg.Services.Gift+"/v1/handlers", admin, body)
	expectStatus(t, r, http.StatusCreated, "tạo handler test")
	id, _ := r.Map()["uuid"].(string)
	return id
}

type redemption struct {
	UUID   string `json:"uuid"`
	Status string `json:"status"`
}

func redemptionOf(t *testing.T, codeUUID string) redemption {
	t.Helper()
	r := call(t, http.MethodGet, fmt.Sprintf("%s/v1/codes/%s/redemptions?page=1&page_size=10", cfg.Services.Gift, codeUUID),
		api.Auth{AdminKey: cfg.AdminKeys.Gift}, nil)
	expectStatus(t, r, http.StatusOK, "lượt nhập của code")
	var p struct {
		Items []redemption `json:"items"`
	}
	if err := r.JSON(&p); err != nil || len(p.Items) != 1 {
		t.Fatalf("lượt nhập: %s", r)
	}
	return p.Items[0]
}
