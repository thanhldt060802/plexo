// Package env đọc cấu hình môi trường chạy bộ hồi quy (config.<env>.json, không commit).
package env

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config là nội dung config.<env>.json — mẫu ở config.example.json.
type Config struct {
	Env      string `json:"env"`
	Services struct {
		Admin  string `json:"admin"`
		Wallet string `json:"wallet"`
		Gift   string `json:"gift"`
		Caro   string `json:"caro"`
	} `json:"services"`
	WSURL      string `json:"ws_url"`
	Origin     string `json:"origin"`
	CookieName string `json:"cookie_name"`
	AdminKeys  struct {
		Admin string `json:"admin"`
		Gift  string `json:"gift"`
		Caro  string `json:"caro"`
	} `json:"admin_keys"`
	// GiftWalletKey là khóa nội bộ gift → wallet, chỉ dùng ở R14 để "sửa" handler test (tùy chọn).
	GiftWalletKey string `json:"gift_wallet_key"`
}

// prodHosts: domain của môi trường prod — bộ test không bao giờ gọi tới.
var prodHosts = []string{"//api-plexo.thanhldt.site", "//plexo.thanhldt.site"}

// Load đọc config.<name>.json trong dir và kiểm tra không trỏ tới prod.
func Load(dir, name string) (*Config, error) {
	if name != "local" && name != "dev" {
		return nil, fmt.Errorf("env %q không hợp lệ: chỉ chạy local hoặc dev", name)
	}
	path := fmt.Sprintf("%s/config.%s.json", dir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("đọc %s (tạo từ config.example.json): %w", path, err)
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if c.Env != name {
		return nil, fmt.Errorf("%s có env=%q, khác %q", path, c.Env, name)
	}
	urls := []string{c.Services.Admin, c.Services.Wallet, c.Services.Gift, c.Services.Caro, c.WSURL, c.Origin}
	for _, u := range urls {
		if u == "" {
			return nil, fmt.Errorf("%s thiếu URL (services.*, ws_url, origin)", path)
		}
		for _, p := range prodHosts {
			if strings.Contains(u, p) {
				return nil, fmt.Errorf("URL %s là prod — bộ hồi quy không chạy trên prod", u)
			}
		}
	}
	if c.AdminKeys.Admin == "" || c.AdminKeys.Gift == "" || c.AdminKeys.Caro == "" {
		return nil, fmt.Errorf("%s thiếu admin_keys.admin / gift / caro", path)
	}
	if c.CookieName == "" {
		return nil, fmt.Errorf("%s thiếu cookie_name", path)
	}
	return &c, nil
}
