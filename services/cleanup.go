//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type WinSxSInfo struct {
	ActualSize  string `json:"actualSize"`
	Reclaimable string `json:"reclaimable"`
	Recommended bool   `json:"recommended"`
	RawSummary  string `json:"rawSummary"`
	Error       string `json:"error,omitempty"`
}

var sizeLineRe = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?\s*(?:GB|MB|KB|B))`)

func AnalyzeWinSxS() string {
	cmd := exec.Command("dism.exe", "/English", "/Online", "/Cleanup-Image", "/AnalyzeComponentStore")
	utils.HideWindow(cmd)
	outBytes, err := cmd.CombinedOutput()
	out := string(outBytes)
	info := WinSxSInfo{}
	if err != nil {
		info.Error = fmt.Sprintf("DISM analyze failed: %v", err)
		b, _ := json.Marshal(info)
		return string(b)
	}

	lines := strings.Split(out, "\n")
	var summaryLines []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		low := strings.ToLower(t)
		if strings.Contains(low, "actual size of component store") {
			if m := sizeLineRe.FindStringSubmatch(t); len(m) > 1 {
				info.ActualSize = m[1]
			}
			summaryLines = append(summaryLines, t)
		} else if strings.Contains(low, "number of reclaimable packages") {
			parts := strings.SplitN(t, ":", 2)
			if len(parts) == 2 {
				info.Reclaimable = strings.TrimSpace(parts[1])
			}
			summaryLines = append(summaryLines, t)
		} else if strings.Contains(low, "component store cleanup recommended") {
			info.Recommended = strings.Contains(low, "yes")
			summaryLines = append(summaryLines, t)
		}
	}
	info.RawSummary = strings.Join(summaryLines, "\n")
	b, _ := json.Marshal(info)
	return string(b)
}

func CleanWinSxS() string {
	cmd := exec.Command("dism.exe", "/English", "/Online", "/Cleanup-Image", "/StartComponentCleanup")
	utils.HideWindow(cmd)
	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		utils.Logf("[cleanup] DISM StartComponentCleanup 失败: %v | %s", err, string(outBytes))
		return "err:" + err.Error()
	}
	return "ok"
}
