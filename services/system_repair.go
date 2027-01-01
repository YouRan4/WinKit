//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

type simpleActionResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// ResetWindowsUpdateCache 停止更新相关服务 -> 清理 SoftwareDistribution / catroot2 缓存 -> 重启服务
func ResetWindowsUpdateCache() string {
	svcs := []string{"wuauserv", "bits", "cryptsvc", "msiserver"}
	for _, s := range svcs {
		_ = utils.RunHide("net.exe", "stop", s, "/y")
	}

	winDir := os.Getenv("SystemRoot")
	if winDir == "" {
		winDir = `C:\Windows`
	}
	clearDirContents := func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
	clearDirContents(filepath.Join(winDir, "SoftwareDistribution", "Download"))
	clearDirContents(filepath.Join(winDir, "SoftwareDistribution", "DataStore"))
	clearDirContents(filepath.Join(winDir, "System32", "catroot2"))

	for _, s := range []string{"cryptsvc", "bits", "wuauserv"} {
		_ = utils.RunHide("net.exe", "start", s)
	}

	b, _ := json.Marshal(simpleActionResult{OK: true})
	return string(b)
}

// ResetStoreCache 重置 Microsoft Store 缓存（wsreset.exe）
func ResetStoreCache() bool {
	cmd := exec.Command("wsreset.exe")
	utils.HideWindow(cmd)
	return reportErr("ResetStoreCache", cmd.Start())
}

var envVarRe = regexp.MustCompile(`%([^%]+)%`)

func expandWinEnv(s string) string {
	return envVarRe.ReplaceAllStringFunc(s, func(m string) string {
		key := m[1 : len(m)-1]
		if v := os.Getenv(key); v != "" {
			return v
		}
		return m
	})
}

// extractExecutablePath 从命令行或路径字符串中提取实际存在的文件/目录路径
func extractExecutablePath(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// 去除常见 rundll32 / cmd / schtasks 包裹前的多余空白
	s = expandWinEnv(s)

	// 1. 先检查整体是否就是存在的路径（去除首尾引号）
	unquoted := strings.Trim(s, `"`)
	if _, err := os.Stat(unquoted); err == nil {
		return unquoted
	}

	// 2. 带双引号的第一个 token："C:\Program Files\Foo\bar.exe" --arg
	if strings.HasPrefix(s, `"`) {
		if idx := strings.Index(s[1:], `"`); idx > 0 {
			cand := s[1 : 1+idx]
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}

	// 3. 按常见可执行后缀截断（兼容无引号但路径带空格的情况）
	lower := strings.ToLower(s)
	for _, ext := range []string{".exe", ".dll", ".lnk", ".bat", ".cmd", ".ps1", ".vbs", ".msc"} {
		if idx := strings.Index(lower, ext); idx > 0 {
			cand := strings.TrimSpace(strings.Trim(s[:idx+len(ext)], `"`))
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}

	// 4. 取第一个空格前 token
	if fields := strings.Fields(s); len(fields) > 0 {
		cand := strings.Trim(fields[0], `"`)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}

	return ""
}

// OpenTargetLocation 在资源管理器中定位文件或打开目录
func OpenTargetLocation(rawPath string) bool {
	target := extractExecutablePath(rawPath)
	if target == "" {
		return false
	}
	info, err := os.Stat(target)
	if err != nil {
		return false
	}
	if info.IsDir() {
		cmd := exec.Command("explorer.exe", target)
		return cmd.Start() == nil
	}
	// Windows explorer /select,<path> 需要将参数拼在一起避免引号转义失效
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: `explorer.exe /select,"` + target + `"`,
	}
	return cmd.Start() == nil
}
