//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const defaultHostsGroup = "Default"

type HostEntry struct {
	ID      int    `json:"id"`
	Group   string `json:"group"`
	IP      string `json:"ip"`
	Domain  string `json:"domain"`
	Comment string `json:"comment"`
	Enabled bool   `json:"enabled"`
}

type HostsData struct {
	Entries []HostEntry `json:"entries"`
	Groups  []string    `json:"groups"`
	Error   string      `json:"error,omitempty"`
}

func hostsFilePath() string {
	winDir := os.Getenv("SystemRoot")
	if winDir == "" {
		winDir = `C:\Windows`
	}
	return filepath.Join(winDir, "System32", "drivers", "etc", "hosts")
}

// parseHostLine 尝试解析一条 hosts 记录（支持启用或注释停用的记录）
func parseHostLine(line string) (ip, domain, comment string, enabled, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}
	enabled = true
	body := trimmed
	if strings.HasPrefix(trimmed, "#") {
		enabled = false
		body = strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
		if body == "" {
			return
		}
	}
	// 拆分行尾注释
	if idx := strings.Index(body, "#"); idx >= 0 {
		comment = strings.TrimSpace(body[idx+1:])
		body = strings.TrimSpace(body[:idx])
	}
	fields := strings.Fields(body)
	if len(fields) < 2 {
		return
	}
	if net.ParseIP(fields[0]) == nil {
		return
	}
	ip = fields[0]
	domain = strings.Join(fields[1:], " ")
	ok = true
	return
}

func parseHostsFile(content string) (headerLines []string, entries []HostEntry) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	curGroup := defaultHostsGroup
	seenEntry := false
	nextID := 1

	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "# ===") && strings.HasSuffix(trimmed, "===") {
			g := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(trimmed, "# ==="), "==="))
			if g != "" {
				curGroup = g
				seenEntry = true
				continue
			}
		}
		if ip, domain, comment, enabled, ok := parseHostLine(raw); ok {
			seenEntry = true
			entries = append(entries, HostEntry{
				ID:      nextID,
				Group:   curGroup,
				IP:      ip,
				Domain:  domain,
				Comment: comment,
				Enabled: enabled,
			})
			nextID++
			continue
		}
		if !seenEntry {
			headerLines = append(headerLines, raw)
		}
	}
	return headerLines, entries
}

func GetHostsData() string {
	raw, err := os.ReadFile(hostsFilePath())
	if err != nil {
		b, _ := json.Marshal(HostsData{Entries: []HostEntry{}, Groups: []string{}, Error: err.Error()})
		return string(b)
	}
	_, entries := parseHostsFile(string(raw))
	if entries == nil {
		entries = []HostEntry{}
	}
	groupSet := make(map[string]bool)
	var groups []string
	for _, e := range entries {
		if !groupSet[e.Group] {
			groupSet[e.Group] = true
			groups = append(groups, e.Group)
		}
	}
	b, _ := json.Marshal(HostsData{Entries: entries, Groups: groups})
	return string(b)
}

func SaveHostsEntries(entriesJSON string) string {
	var entries []HostEntry
	if err := json.Unmarshal([]byte(entriesJSON), &entries); err != nil {
		b, _ := json.Marshal(simpleActionResult{OK: false, Error: "参数解析失败: " + err.Error()})
		return string(b)
	}

	// 保留原始 hosts 头部说明注释
	var headerLines []string
	if oldRaw, err := os.ReadFile(hostsFilePath()); err == nil {
		headerLines, _ = parseHostsFile(string(oldRaw))
	}

	var out strings.Builder
	for _, h := range headerLines {
		out.WriteString(strings.TrimRight(h, "\r"))
		out.WriteString("\r\n")
	}
	// 确保头部与内容之间有空行
	if len(headerLines) > 0 && strings.TrimSpace(headerLines[len(headerLines)-1]) != "" {
		out.WriteString("\r\n")
	}

	// 按分组归类（Default 排在最前，其他按出现顺序）
	groupOrder := []string{}
	grouped := make(map[string][]HostEntry)
	for _, e := range entries {
		ip := strings.TrimSpace(e.IP)
		domain := strings.TrimSpace(e.Domain)
		if ip == "" || domain == "" || net.ParseIP(ip) == nil {
			continue
		}
		g := strings.TrimSpace(e.Group)
		if g == "" {
			g = defaultHostsGroup
		}
		if _, exists := grouped[g]; !exists {
			groupOrder = append(groupOrder, g)
		}
		grouped[g] = append(grouped[g], HostEntry{
			Group:   g,
			IP:      ip,
			Domain:  domain,
			Comment: strings.TrimSpace(e.Comment),
			Enabled: e.Enabled,
		})
	}
	sort.SliceStable(groupOrder, func(i, j int) bool {
		if groupOrder[i] == defaultHostsGroup {
			return true
		}
		if groupOrder[j] == defaultHostsGroup {
			return false
		}
		return false
	})

	for idx, g := range groupOrder {
		if idx > 0 {
			out.WriteString("\r\n")
		}
		if g != defaultHostsGroup || len(groupOrder) > 1 {
			out.WriteString(fmt.Sprintf("# === %s ===\r\n", g))
		}
		for _, e := range grouped[g] {
			prefix := ""
			if !e.Enabled {
				prefix = "# "
			}
			line := fmt.Sprintf("%s%s\t%s", prefix, e.IP, e.Domain)
			if e.Comment != "" {
				line += " # " + e.Comment
			}
			out.WriteString(line + "\r\n")
		}
	}

	if err := os.WriteFile(hostsFilePath(), []byte(out.String()), 0644); err != nil {
		utils.Logf("[hosts] 写入 hosts 失败: %v", err)
		b, _ := json.Marshal(simpleActionResult{OK: false, Error: err.Error()})
		return string(b)
	}

	// 保存成功后自动刷新 DNS 缓存
	_ = FlushDnsCache()

	b, _ := json.Marshal(simpleActionResult{OK: true})
	return string(b)
}
