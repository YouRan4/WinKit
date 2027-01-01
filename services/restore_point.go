//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	restorePointRegPath      = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\SystemRestore`
	restorePointFreqValue    = "SystemRestorePointCreationFrequency"
	initialRestoreFlagValue  = "InitialRestorePointDone"
	defaultInitialRestoreTag = "WinKit 初始还原点"
	defaultManualRestoreTag  = "WinKit 手动还原点"
)

type RestorePointItem struct {
	SequenceNumber int    `json:"sequenceNumber"`
	Description    string `json:"description"`
	CreationTime   string `json:"creationTime"`
	Type           int    `json:"type"`
	IsWinKit       bool   `json:"isWinKit"`
}

type restorePointActionResult struct {
	OK          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
	Error       string `json:"error,omitempty"`
}

type initialRestoreResult struct {
	Status      string `json:"status"` // created | exists | skipped | failed
	Description string `json:"description,omitempty"`
	Error       string `json:"error,omitempty"`
}

var (
	initialRestoreMu   sync.Mutex
	initialRestoreDone bool
)

// sanitizeRestoreDescription 清理还原点名称，避免 PowerShell 单引号或控制字符注入
func sanitizeRestoreDescription(desc, fallback string) string {
	desc = strings.TrimSpace(desc)
	desc = strings.ReplaceAll(desc, "'", "")
	desc = strings.ReplaceAll(desc, "`", "")
	desc = strings.ReplaceAll(desc, "\r", " ")
	desc = strings.ReplaceAll(desc, "\n", " ")
	if desc == "" {
		return fallback
	}
	if len([]rune(desc)) > 64 {
		desc = string([]rune(desc)[:64])
	}
	return desc
}

// withRestoreFrequencyBypass 临时解除 Windows 24 小时仅允许创建一个还原点的频率限制，执行完恢复原值
func withRestoreFrequencyBypass(fn func() error) error {
	hadPrev := false
	var prevVal uint32
	if v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, restorePointRegPath, restorePointFreqValue); err == nil {
		hadPrev = true
		prevVal = uint32(v)
	}

	_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, restorePointRegPath, restorePointFreqValue, 0)
	defer func() {
		if hadPrev {
			_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, restorePointRegPath, restorePointFreqValue, prevVal)
		} else {
			_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, restorePointRegPath, restorePointFreqValue)
		}
	}()

	return fn()
}

func createRestorePointInternal(description string) error {
	ps := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
$sysDrive = $env:SystemDrive + '\'
try {
    Enable-ComputerRestore -Drive $sysDrive -ErrorAction SilentlyContinue
} catch {}
Checkpoint-Computer -Description '%s' -RestorePointType 'MODIFY_SETTINGS'
`, description)

	return withRestoreFrequencyBypass(func() error {
		encoded := encodePSCommand(ps)
		var stderr strings.Builder
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encoded)
		utils.HideWindow(cmd)
		cmd.Stderr = &stderr
		cmd.WaitDelay = 5 * time.Second

		done := make(chan error, 1)
		go func() {
			done <- cmd.Run()
		}()
		select {
		case err := <-done:
			if err != nil {
				msg := strings.TrimSpace(stderr.String())
				if msg == "" {
					msg = err.Error()
				}
				return errors.New(msg)
			}
			return nil
		case <-time.After(90 * time.Second):
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			return errors.New("创建系统还原点超时")
		}
	})
}

func listRestorePointsInternal() []RestorePointItem {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
$points = @(Get-ComputerRestorePoint | Sort-Object -Property SequenceNumber -Descending)
$result = foreach ($p in $points) {
    $t = ''
    try {
        $dt = [System.Management.ManagementDateTimeConverter]::ToDateTime($p.CreationTime)
        $t = $dt.ToString('yyyy-MM-dd HH:mm')
    } catch {
        $t = [string]$p.CreationTime
    }
    [PSCustomObject]@{
        sequenceNumber = [int]$p.SequenceNumber
        description    = [string]$p.Description
        creationTime   = $t
        type           = [int]$p.RestorePointType
        isWinKit       = ([string]$p.Description).StartsWith('WinKit')
    }
}
if ($null -eq $result) {
    '[]'
} else {
    @($result) | ConvertTo-Json -Depth 3 -Compress
}
`
	out := runPSOutput(ps, 15*time.Second)
	if out == "" {
		return []RestorePointItem{}
	}
	var items []RestorePointItem
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		// 单个对象兜底
		var single RestorePointItem
		if err2 := json.Unmarshal([]byte(out), &single); err2 == nil && single.SequenceNumber > 0 {
			return []RestorePointItem{single}
		}
		return []RestorePointItem{}
	}
	return items
}

// EnsureInitialRestorePoint 首次启动 WinKit 时自动创建一个初始系统还原点（已创建则跳过）
func EnsureInitialRestorePoint() string {
	initialRestoreMu.Lock()
	defer initialRestoreMu.Unlock()

	if initialRestoreDone {
		b, _ := json.Marshal(initialRestoreResult{Status: "skipped"})
		return string(b)
	}

	if v, err := utils.RegReadDWord(registry.CURRENT_USER, winkitStatePath, initialRestoreFlagValue); err == nil && v == 1 {
		initialRestoreDone = true
		b, _ := json.Marshal(initialRestoreResult{Status: "skipped"})
		return string(b)
	}

	// 检查系统里是否已经存在 WinKit 创建的还原点，避免换路径/重装 WinKit 重复创建
	for _, pt := range listRestorePointsInternal() {
		if pt.IsWinKit {
			_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, initialRestoreFlagValue, 1)
			initialRestoreDone = true
			b, _ := json.Marshal(initialRestoreResult{Status: "exists", Description: pt.Description})
			return string(b)
		}
	}

	utils.Logf("[restore] 首次启动，正在创建初始系统还原点: %s", defaultInitialRestoreTag)
	if err := createRestorePointInternal(defaultInitialRestoreTag); err != nil {
		utils.Logf("[restore] 创建初始系统还原点失败: %v", err)
		b, _ := json.Marshal(initialRestoreResult{Status: "failed", Error: err.Error()})
		return string(b)
	}

	_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, initialRestoreFlagValue, 1)
	initialRestoreDone = true
	utils.Logf("[restore] 初始系统还原点创建成功")
	b, _ := json.Marshal(initialRestoreResult{Status: "created", Description: defaultInitialRestoreTag})
	return string(b)
}

// ListRestorePoints 列出当前系统已有的还原点
func ListRestorePoints() string {
	items := listRestorePointsInternal()
	b, _ := json.Marshal(items)
	return string(b)
}

// CreateRestorePoint 手动创建一个新的系统还原点
func CreateRestorePoint(description string) string {
	desc := sanitizeRestoreDescription(description, defaultManualRestoreTag)
	if err := createRestorePointInternal(desc); err != nil {
		utils.Logf("[restore] 手动创建系统还原点失败: %v", err)
		utils.SetLastError(err.Error())
		b, _ := json.Marshal(restorePointActionResult{OK: false, Error: err.Error()})
		return string(b)
	}
	// 手动创建成功后同样标记初始还原点已完成，避免下次启动重复补建
	_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, initialRestoreFlagValue, 1)
	initialRestoreMu.Lock()
	initialRestoreDone = true
	initialRestoreMu.Unlock()

	b, _ := json.Marshal(restorePointActionResult{OK: true, Description: desc})
	return string(b)
}

// OpenSystemRestoreUI 打开 Windows 原生系统还原向导 (rstrui.exe)
func OpenSystemRestoreUI() bool {
	cmd := exec.Command("rstrui.exe")
	return reportErr("OpenSystemRestoreUI", cmd.Start())
}
