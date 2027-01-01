//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

const bitlockerControlRegPath = `SYSTEM\CurrentControlSet\Control\BitLocker`

type BitLockerVolume struct {
	MountPoint        string `json:"mountPoint"`        // e.g. "C:"
	VolumeStatus      string `json:"volumeStatus"`      // FullyEncrypted | FullyDecrypted | EncryptionInProgress | DecryptionInProgress | Unknown
	ProtectionStatus  string `json:"protectionStatus"`  // On | Off
	EncryptionPercent int    `json:"encryptionPercent"` // 0..100
	Encrypted         bool   `json:"encrypted"`         // 是否已加密或正在加密
}

func GetPreventDeviceEncryptionStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, bitlockerControlRegPath, "PreventDeviceEncryption")
	return err == nil && v == 1
}

func SetPreventDeviceEncryption(prevent bool) bool {
	if prevent {
		return reportErr("SetPreventDeviceEncryption", utils.RegSetDWordE(registry.LOCAL_MACHINE, bitlockerControlRegPath, "PreventDeviceEncryption", 1))
	}
	return reportErr("SetPreventDeviceEncryption", deleteIgnoringMissing(registry.LOCAL_MACHINE, bitlockerControlRegPath, "PreventDeviceEncryption"))
}

// ListBitLockerVolumes 枚举本地磁盘 BitLocker 状态（兼容专业版 Get-BitLockerVolume 与家庭版 manage-bde）
func ListBitLockerVolumes() string {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
$items = @()
if (Get-Command Get-BitLockerVolume -ErrorAction SilentlyContinue) {
    $vols = @(Get-BitLockerVolume)
    foreach ($v in $vols) {
        $pct = [int]$v.EncryptionPercentage
        $st = [string]$v.VolumeStatus
        $prot = [string]$v.ProtectionStatus
        $enc = ($pct -gt 0) -or ($prot -eq 'On') -or ($st -match 'Encrypted|EncryptionInProgress')
        $items += [PSCustomObject]@{
            mountPoint        = [string]$v.MountPoint
            volumeStatus      = $st
            protectionStatus  = $prot
            encryptionPercent = $pct
            encrypted         = [bool]$enc
        }
    }
} else {
    $drives = @(Get-CimInstance Win32_LogicalDisk -Filter "DriveType=3" | Select-Object -ExpandProperty DeviceID)
    foreach ($d in $drives) {
        $raw = (manage-bde -status $d 2>$null) -join "` + "`n" + `"
        if (-not $raw) { continue }
        $pct = 0
        if ($raw -match '(\d+(?:\.\d+)?)\s*%') { $pct = [int][double]$Matches[1] }
        $prot = 'Off'
        if ($raw -match '(Protection On|保护打开|已启用保护)') { $prot = 'On' }
        $st = 'FullyDecrypted'
        if ($pct -ge 100) { $st = 'FullyEncrypted' }
        elseif ($pct -gt 0) { $st = 'EncryptionInProgress' }
        $items += [PSCustomObject]@{
            mountPoint        = [string]$d
            volumeStatus      = $st
            protectionStatus  = $prot
            encryptionPercent = $pct
            encrypted         = [bool](($pct -gt 0) -or ($prot -eq 'On'))
        }
    }
}
if ($items.Count -eq 0) { '[]' } else { @($items) | ConvertTo-Json -Depth 3 -Compress }
`
	out := runPSOutput(ps, 15*time.Second)
	if out == "" {
		return "[]"
	}
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]"
	}
	return out
}

var driveLetterRe = regexp.MustCompile(`^[A-Za-z]:$`)

// DisableBitLockerVolume 对指定盘符执行 manage-bde -off 开始解密
func DisableBitLockerVolume(mountPoint string) string {
	mp := strings.TrimSpace(mountPoint)
	if !driveLetterRe.MatchString(mp) {
		b, _ := json.Marshal(simpleActionResult{OK: false, Error: fmt.Sprintf("无效的盘符: %s", mountPoint)})
		return string(b)
	}
	cmd := exec.Command("manage-bde.exe", "-off", mp)
	utils.HideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		utils.Logf("[bitlocker] manage-bde -off %s 失败: %v | %s", mp, err, msg)
		b, _ := json.Marshal(simpleActionResult{OK: false, Error: msg})
		return string(b)
	}
	b, _ := json.Marshal(simpleActionResult{OK: true})
	return string(b)
}
