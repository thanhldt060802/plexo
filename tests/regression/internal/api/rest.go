// Package api là client REST / WebSocket tối giản dùng trong bộ hồi quy.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Auth là cách xác thực của một request.
type Auth struct {
	Token    string // Bearer token phiên
	AdminKey string // header X-Admin-Key
}

// Resp là response đã đọc hết body.
type Resp struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSON giải mã body vào v.
func (r *Resp) JSON(v any) error {
	if err := json.Unmarshal(r.Body, v); err != nil {
		return fmt.Errorf("parse body %q: %w", truncate(r.Body), err)
	}
	return nil
}

// Map giải mã body thành map (body không phải object → map rỗng).
func (r *Resp) Map() map[string]any {
	m := map[string]any{}
	_ = json.Unmarshal(r.Body, &m)
	return m
}

// Code là field `code` của lỗi RFC 9457 (rỗng nếu không có).
func (r *Resp) Code() string {
	s, _ := r.Map()["code"].(string)
	return s
}

// String tóm tắt response cho log / thông báo lỗi.
func (r *Resp) String() string {
	return fmt.Sprintf("%d %s", r.Status, truncate(r.Body))
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

// Do gửi request JSON (body nil = không có body).
func Do(ctx context.Context, method, url string, auth Auth, body any, header http.Header) (*Resp, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return nil, err
	}
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth.Token != "" {
		req.Header.Set("Authorization", "Bearer "+auth.Token)
	}
	if auth.AdminKey != "" {
		req.Header.Set("X-Admin-Key", auth.AdminKey)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, url, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return &Resp{Status: res.StatusCode, Header: res.Header, Body: raw}, nil
}

func truncate(b []byte) string {
	const max = 300
	if len(b) > max {
		return string(b[:max]) + "…"
	}
	return string(b)
}
