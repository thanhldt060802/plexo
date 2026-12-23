// Command genconfig sinh config.<env>.json của bộ hồi quy từ file mẫu config.json.<env>.example,
// cùng cách scripts/setup-stack.sh sinh cấu hình service: chuỗi "{<tên>}" có trong file lưu secret
// scripts/.secrets/<env>.env (nguồn duy nhất của secret) được thay bằng giá trị; chuỗi "{…}" khác giữ nguyên
// và được cảnh báo. Mỗi lần chạy tạo lại file từ đầu (sửa tay sẽ mất).
//
// Chạy trong tests/regression:
//
//	go run ./internal/genconfig local
//	go run ./internal/genconfig dev     # cần scripts/.secrets/dev.env (chép từ server /srv/plexo/dev)
//
// Chỉ đọc file lưu secret, không sinh / sửa secret; không in giá trị; không có prod.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const usage = "Cách dùng: go run ./internal/genconfig local|dev"

var placeholder = regexp.MustCompile(`\{([a-z0-9_.\-]+)\}`)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "local" && os.Args[1] != "dev") {
		fmt.Fprintln(os.Stderr, usage+" (bộ hồi quy không chạy trên prod)")
		os.Exit(1)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "genconfig:", err)
		os.Exit(1)
	}
}

func run(env string) error {
	tmpl := "config.json." + env + ".example"
	out := "config." + env + ".json"
	secrets := filepath.Join("..", "..", "scripts", ".secrets", env+".env")

	raw, err := os.ReadFile(tmpl)
	if err != nil {
		return fmt.Errorf("đọc file mẫu (chạy trong tests/regression): %w", err)
	}
	kv, err := readEnvFile(secrets)
	if err != nil {
		hint := "chạy bash scripts/setup-stack.sh local trước"
		if env == "dev" {
			hint = "chép /srv/plexo/dev/scripts/.secrets/dev.env từ server về đúng đường dẫn này"
		}
		return fmt.Errorf("đọc file lưu secret %s: %w — %s", secrets, err, hint)
	}

	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("parse %s: %w", tmpl, err)
	}
	filled, missing := map[string]bool{}, map[string]bool{}
	doc = fill(doc, kv, filled, missing) // thay trong giá trị JSON để ký tự đặc biệt vẫn đúng cú pháp

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	_ = os.Remove(out)
	if err := os.WriteFile(out, buf.Bytes(), 0o600); err != nil {
		return err
	}
	fmt.Printf("genconfig: %s → %s (secret từ %s)\n", tmpl, out, secrets)
	for _, name := range sorted(filled) {
		fmt.Printf("  điền  {%s}\n", name)
	}
	for _, name := range sorted(missing) {
		fmt.Printf("  THIẾU {%s} — không có trong file lưu secret, giữ nguyên\n", name)
	}
	if len(missing) > 0 {
		fmt.Println("  cảnh báo: admin key thiếu thì bộ test không chạy; gift_wallet_key thiếu thì R14 bỏ phần phục hồi")
	}
	return nil
}

func fill(node any, kv map[string]string, filled, missing map[string]bool) any {
	switch v := node.(type) {
	case map[string]any:
		for k, x := range v {
			v[k] = fill(x, kv, filled, missing)
		}
	case []any:
		for i, x := range v {
			v[i] = fill(x, kv, filled, missing)
		}
	case string:
		return placeholder.ReplaceAllStringFunc(v, func(m string) string {
			name := m[1 : len(m)-1]
			if val, ok := kv[name]; ok && val != "" {
				filled[name] = true
				return val
			}
			missing[name] = true
			return m
		})
	}
	return node
}

// readEnvFile đọc file lưu secret dạng <tên>=<giá trị> (bỏ dòng trống, comment #).
func readEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	kv := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			kv[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return kv, sc.Err()
}

func sorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
