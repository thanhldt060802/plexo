package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Msg là message server → client: {"type", "reply_to", "sent_at", "payload"}.
type Msg struct {
	Type    string          `json:"type"`
	ReplyTo string          `json:"reply_to"`
	SentAt  string          `json:"sent_at"`
	Payload json.RawMessage `json:"payload"`
}

// Map giải mã payload thành map.
func (m Msg) Map() map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal(m.Payload, &out)
	return out
}

// Decode giải mã payload vào v.
func (m Msg) Decode(v any) error { return json.Unmarshal(m.Payload, v) }

// WS là một kết nối WebSocket tới caro-game-service. Message đọc được giữ trong hàng đợi,
// Wait lấy message đầu tiên khớp điều kiện và giữ nguyên các message khác cho lần Wait sau.
type WS struct {
	conn   *websocket.Conn
	cancel context.CancelFunc
	seq    int

	mu       sync.Mutex
	queue    []Msg
	notify   chan struct{}
	closeErr error
}

// DialStatus mở WebSocket; lỗi trước upgrade trả kèm HTTP status (0 nếu không có).
func DialStatus(url, origin, token string) (*WS, int, error) {
	h := http.Header{}
	if origin != "" {
		h.Set("Origin", origin)
	}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	dialCtx, cancelDial := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelDial()
	conn, res, err := websocket.Dial(dialCtx, url, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		status := 0
		if res != nil {
			status = res.StatusCode
		}
		return nil, status, err
	}
	conn.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(context.Background())
	w := &WS{conn: conn, cancel: cancel, notify: make(chan struct{}, 1)}
	go w.read(ctx)
	return w, http.StatusSwitchingProtocols, nil
}

// Dial mở WebSocket, lỗi nếu không upgrade được.
func Dial(url, origin, token string) (*WS, error) {
	w, status, err := DialStatus(url, origin, token)
	if err != nil {
		return nil, fmt.Errorf("dial ws (HTTP %d): %w", status, err)
	}
	return w, nil
}

func (w *WS) read(ctx context.Context) {
	for {
		_, raw, err := w.conn.Read(ctx)
		w.mu.Lock()
		if err != nil {
			w.closeErr = err
			w.mu.Unlock()
			w.wake()
			return
		}
		var m Msg
		if json.Unmarshal(raw, &m) == nil {
			w.queue = append(w.queue, m)
		}
		w.mu.Unlock()
		w.wake()
	}
}

func (w *WS) wake() {
	select {
	case w.notify <- struct{}{}:
	default:
	}
}

// Send gửi {"type", "id", "payload"}; trả id để đối chiếu reply_to.
func (w *WS) Send(typ string, payload any) (string, error) {
	w.seq++
	id := typ + "-" + strconv.Itoa(w.seq)
	env := map[string]any{"type": typ, "id": id}
	if payload != nil {
		env["payload"] = payload
	}
	raw, err := json.Marshal(env)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return id, w.conn.Write(ctx, websocket.MessageText, raw)
}

// SendRaw gửi nguyên văn một frame text (dùng cho JSON hỏng).
func (w *WS) SendRaw(s string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return w.conn.Write(ctx, websocket.MessageText, []byte(s))
}

// ErrTimeout: không có message khớp trong thời gian chờ.
var ErrTimeout = errors.New("hết thời gian chờ message")

// Wait chờ message đầu tiên thỏa match.
func (w *WS) Wait(timeout time.Duration, match func(Msg) bool) (Msg, error) {
	deadline := time.Now().Add(timeout)
	for {
		w.mu.Lock()
		for i, m := range w.queue {
			if match(m) {
				w.queue = append(w.queue[:i:i], w.queue[i+1:]...)
				w.mu.Unlock()
				return m, nil
			}
		}
		closed := w.closeErr
		w.mu.Unlock()
		if closed != nil {
			return Msg{}, fmt.Errorf("kết nối đã đóng: %w", closed)
		}
		left := time.Until(deadline)
		if left <= 0 {
			return Msg{}, ErrTimeout
		}
		select {
		case <-w.notify:
		case <-time.After(left):
		}
	}
}

// WaitType chờ message theo type.
func (w *WS) WaitType(timeout time.Duration, typ string) (Msg, error) {
	m, err := w.Wait(timeout, func(m Msg) bool { return m.Type == typ })
	if err != nil {
		return m, fmt.Errorf("chờ %s: %w (đang có: %s)", typ, err, w.Pending())
	}
	return m, nil
}

// WaitError chờ message `error` trả lời id (id rỗng = mọi lỗi), trả mã lỗi.
func (w *WS) WaitError(timeout time.Duration, id string) (string, error) {
	m, err := w.Wait(timeout, func(m Msg) bool { return m.Type == "error" && (id == "" || m.ReplyTo == id) })
	if err != nil {
		return "", fmt.Errorf("chờ error (reply_to %s): %w (đang có: %s)", id, err, w.Pending())
	}
	code, _ := m.Map()["code"].(string)
	return code, nil
}

// Drain bỏ mọi message đang chờ trong hàng đợi.
func (w *WS) Drain() {
	w.mu.Lock()
	w.queue = nil
	w.mu.Unlock()
}

// Pending liệt kê type các message còn trong hàng đợi (cho thông báo lỗi).
func (w *WS) Pending() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := "["
	for i, m := range w.queue {
		if i > 0 {
			s += " "
		}
		s += m.Type
	}
	return s + "]"
}

// WaitClose chờ server đóng kết nối, trả mã đóng (-1 nếu không phải close frame).
func (w *WS) WaitClose(timeout time.Duration) (websocket.StatusCode, error) {
	deadline := time.Now().Add(timeout)
	for {
		w.mu.Lock()
		err := w.closeErr
		w.mu.Unlock()
		if err != nil {
			return websocket.CloseStatus(err), nil
		}
		left := time.Until(deadline)
		if left <= 0 {
			return 0, ErrTimeout
		}
		select {
		case <-w.notify:
		case <-time.After(left):
		}
	}
}

// Close đóng kết nối phía client.
func (w *WS) Close() {
	_ = w.conn.Close(websocket.StatusNormalClosure, "")
	w.cancel()
}
