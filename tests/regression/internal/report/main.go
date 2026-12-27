// Command report đổi output `go test -json` của bộ hồi quy thành bảng markdown
// để dán vào `test.md` của phase (task-phases/phase-<NN>/test.md):
//
//	go test -json ./... -env dev | go run ./internal/report
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

type event struct {
	Action  string  `json:"Action"`
	Test    string  `json:"Test"`
	Output  string  `json:"Output"`
	Elapsed float64 `json:"Elapsed"`
}

type result struct {
	id, name, status string
	logs             []string
	elapsed          float64
}

var (
	testName = regexp.MustCompile(`^TestR(\d{2})_(.+)$`)
	logLine  = regexp.MustCompile(`^\s+\S+_test\.go:\d+: (.*)$`)
)

func main() {
	results := map[string]*result{}
	var header []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		if e.Test == "" {
			if strings.HasPrefix(e.Output, "regression:") {
				header = append(header, strings.TrimSpace(e.Output))
			}
			continue
		}
		m := testName.FindStringSubmatch(strings.SplitN(e.Test, "/", 2)[0])
		if m == nil {
			continue
		}
		id := "R" + m[1]
		r := results[id]
		if r == nil {
			r = &result{id: id, name: strings.ReplaceAll(m[2], "_", " ")}
			results[id] = r
		}
		switch e.Action {
		case "output":
			if l := logLine.FindStringSubmatch(strings.TrimRight(e.Output, "\n")); l != nil {
				r.logs = append(r.logs, l[1])
			}
		case "pass", "fail", "skip":
			r.status, r.elapsed = e.Action, e.Elapsed
		}
	}

	ids := make([]string, 0, len(results))
	for id := range results {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	mark := map[string]string{"pass": "✅", "fail": "❌", "skip": "⏭", "": "⬜"}
	count := map[string]int{}
	for _, h := range header {
		fmt.Println(h + "  ")
	}
	fmt.Println()
	fmt.Println("| Nhóm | Spec | Số ca | ✅ | ❌ | ⏭ |")
	fmt.Println("|---|---|---|---|---|---|")
	for _, g := range groups {
		c := map[string]int{}
		n := 0
		for _, id := range g.ids {
			if r := results[id]; r != nil {
				c[r.status]++
				n++
			}
		}
		if n > 0 {
			fmt.Printf("| %s | %s | %d | %d | %d | %d |\n", g.name, g.spec, n, c["pass"], c["fail"], c["skip"])
		}
	}
	for _, id := range ids {
		count[results[id].status]++
	}
	fmt.Printf("| **Tổng** | | **%d** | **%d** | **%d** | **%d** |\n", len(ids), count["pass"], count["fail"], count["skip"])
	fmt.Println()
	fmt.Println("| ID | Nhóm | Ca | Kết quả | Thời gian | Bằng chứng |")
	fmt.Println("|---|---|---|---|---|---|")
	for _, id := range ids {
		r := results[id]
		fmt.Printf("| %s | %s | %s | %s | %.1fs | %s |\n", r.id, groupOf(r.id), title(r), mark[r.status], r.elapsed, escape(strings.Join(r.logs, " · ")))
	}
	if count["fail"] > 0 {
		os.Exit(1)
	}
}

func title(r *result) string {
	if t, ok := titles[r.id]; ok {
		return t
	}
	return r.name
}

func escape(s string) string { return strings.ReplaceAll(s, "|", "\\|") }
