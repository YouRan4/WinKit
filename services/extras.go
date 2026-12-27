//go:build windows

package services

import (
	"WinKit/utils"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

// --- 安全与隐私：Copilot & Recall ---

const (
	copilotPolicyPath = `Software\Policies\Microsoft\Windows\WindowsCopilot`
	aiDataPolicyPath  = `Software\Policies\Microsoft\Windows\WindowsAI`
)

func GetCopilotDisabledStatus() bool {
	if v, err := utils.RegReadDWord(registry.CURRENT_USER, copilotPolicyPath, "TurnOffWindowsCopilot"); err == nil && v == 1 {
		return true
	}
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, copilotPolicyPath, "TurnOffWindowsCopilot")
	return err == nil && v == 1
}

func SetCopilotDisabled(disable bool) bool {
	if disable {
		ok1 := utils.RegSetDWordE(registry.CURRENT_USER, copilotPolicyPath, "TurnOffWindowsCopilot", 1) == nil
		ok2 := utils.RegSetDWordE(registry.LOCAL_MACHINE, copilotPolicyPath, "TurnOffWindowsCopilot", 1) == nil
		_ = utils.RegSetDWordE(registry.CURRENT_USER, aiDataPolicyPath, "DisableAIDataAnalysis", 1)
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, aiDataPolicyPath, "DisableAIDataAnalysis", 1)
		return ok1 || ok2
	}
	_ = utils.RegDeleteValueE(registry.CURRENT_USER, copilotPolicyPath, "TurnOffWindowsCopilot")
	_ = utils.RegDeleteValueE(registry.LOCAL_MACHINE, copilotPolicyPath, "TurnOffWindowsCopilot")
	_ = utils.RegDeleteValueE(registry.CURRENT_USER, aiDataPolicyPath, "DisableAIDataAnalysis")
	_ = utils.RegDeleteValueE(registry.LOCAL_MACHINE, aiDataPolicyPath, "DisableAIDataAnalysis")
	return true
}

// --- 性能：UWP 后台应用 / HAGS / 系统临时文件清理 ---

const (
	bgAppsUserPath   = `Software\Microsoft\Windows\CurrentVersion\BackgroundAccessApplications`
	bgAppsPolicyPath = `SOFTWARE\Policies\Microsoft\Windows\AppPrivacy`
	hagsRegPath      = `SYSTEM\CurrentControlSet\Control\GraphicsDrivers`
)

func GetBackgroundAppsDisabledStatus() bool {
	if v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, bgAppsPolicyPath, "LetAppsRunInBackground"); err == nil && v == 2 {
		return true
	}
	v, err := utils.RegReadDWord(registry.CURRENT_USER, bgAppsUserPath, "GlobalUserDisabled")
	return err == nil && v == 1
}

func SetBackgroundAppsDisabled(disable bool) bool {
	if disable {
		ok1 := utils.RegSetDWordE(registry.CURRENT_USER, bgAppsUserPath, "GlobalUserDisabled", 1) == nil
		ok2 := utils.RegSetDWordE(registry.LOCAL_MACHINE, bgAppsPolicyPath, "LetAppsRunInBackground", 2) == nil
		return ok1 || ok2
	}
	_ = utils.RegDeleteValueE(registry.LOCAL_MACHINE, bgAppsPolicyPath, "LetAppsRunInBackground")
	return utils.RegSetDWordE(registry.CURRENT_USER, bgAppsUserPath, "GlobalUserDisabled", 0) == nil
}

func GetHagsStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, hagsRegPath, "HwSchMode")
	return err == nil && v == 2
}

func SetHags(enable bool) bool {
	var val uint32 = 1
	if enable {
		val = 2
	}
	return utils.RegSetDWordE(registry.LOCAL_MACHINE, hagsRegPath, "HwSchMode", val) == nil
}

func ClearTempFiles() string {
	dirs := []string{os.TempDir(), `C:\Windows\Temp`}
	var filesRemoved int64
	var bytesFreed int64

	for _, root := range dirs {
		if root == "" {
			continue
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			fullPath := filepath.Join(root, entry.Name())
			if entry.IsDir() {
				var dirSize int64
				_ = filepath.WalkDir(fullPath, func(_ string, d os.DirEntry, err error) error {
					if err == nil && !d.IsDir() {
						if info, e := d.Info(); e == nil {
							dirSize += info.Size()
						}
					}
					return nil
				})
				if os.RemoveAll(fullPath) == nil {
					filesRemoved++
					bytesFreed += dirSize
				}
			} else {
				var size int64
				if info, e := entry.Info(); e == nil {
					size = info.Size()
				}
				if os.Remove(fullPath) == nil {
					filesRemoved++
					bytesFreed += size
				}
			}
		}
	}

	mb := float64(bytesFreed) / (1024 * 1024)
	return fmt.Sprintf("已清理 %d 项，释放 %.1f MB", filesRemoved, mb)
}

// --- 个性化：Bing 搜索 / 文件扩展名 / 隐藏文件 / 任务栏 ---

const (
	explorerAdvPath    = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	explorerPolicyPath = `Software\Policies\Microsoft\Windows\Explorer`
	searchUserPath     = `Software\Microsoft\Windows\CurrentVersion\Search`
)

func GetBingSearchDisabledStatus() bool {
	if v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerPolicyPath, "DisableSearchBoxSuggestions"); err == nil && v == 1 {
		return true
	}
	v, err := utils.RegReadDWord(registry.CURRENT_USER, searchUserPath, "BingSearchEnabled")
	return err == nil && v == 0
}

func SetBingSearchDisabled(disable bool) bool {
	if disable {
		ok1 := utils.RegSetDWordE(registry.CURRENT_USER, explorerPolicyPath, "DisableSearchBoxSuggestions", 1) == nil
		ok2 := utils.RegSetDWordE(registry.CURRENT_USER, searchUserPath, "BingSearchEnabled", 0) == nil
		return ok1 || ok2
	}
	_ = utils.RegDeleteValueE(registry.CURRENT_USER, explorerPolicyPath, "DisableSearchBoxSuggestions")
	_ = utils.RegDeleteValueE(registry.CURRENT_USER, searchUserPath, "BingSearchEnabled")
	return true
}

func GetShowFileExtStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "HideFileExt")
	return err == nil && v == 0
}

func SetShowFileExt(show bool) bool {
	var val uint32 = 1
	if show {
		val = 0
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "HideFileExt", val) == nil
}

func GetShowHiddenFilesStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "Hidden")
	return err == nil && v == 1
}

func SetShowHiddenFiles(show bool) bool {
	var val uint32 = 2
	if show {
		val = 1
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "Hidden", val) == nil
}

func GetTaskbarAlignLeftStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "TaskbarAl")
	return err == nil && v == 0
}

func SetTaskbarAlignLeft(left bool) bool {
	var val uint32 = 1
	if left {
		val = 0
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "TaskbarAl", val) == nil
}

func GetTaskbarCleanStatus() bool {
	s, err1 := utils.RegReadDWord(registry.CURRENT_USER, searchUserPath, "SearchboxTaskbarMode")
	t, err2 := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "ShowTaskViewButton")
	return err1 == nil && s == 0 && err2 == nil && t == 0
}

func SetTaskbarClean(clean bool) bool {
	if clean {
		ok1 := utils.RegSetDWordE(registry.CURRENT_USER, searchUserPath, "SearchboxTaskbarMode", 0) == nil
		ok2 := utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "ShowTaskViewButton", 0) == nil
		return ok1 && ok2
	}
	ok1 := utils.RegSetDWordE(registry.CURRENT_USER, searchUserPath, "SearchboxTaskbarMode", 1) == nil
	ok2 := utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "ShowTaskViewButton", 1) == nil
	return ok1 && ok2
}

// --- 实用工具：网络修复 & 系统快捷入口 ---

func FlushDnsCache() bool {
	return utils.RunHide("ipconfig", "/flushdns")
}

func ResetWinsock() bool {
	return utils.RunHide("netsh", "winsock", "reset")
}

func OpenSystemTool(tool string) bool {
	var cmd *exec.Cmd
	switch tool {
	case "hosts":
		cmd = exec.Command("notepad.exe", `C:\Windows\System32\drivers\etc\hosts`)
	case "devmgmt":
		cmd = exec.Command("mmc.exe", "devmgmt.msc")
	case "services":
		cmd = exec.Command("mmc.exe", "services.msc")
	case "gpedit":
		cmd = exec.Command("mmc.exe", "gpedit.msc")
	case "regedit":
		cmd = exec.Command("regedit.exe")
	case "sysdm":
		cmd = exec.Command("control.exe", "sysdm.cpl")
	default:
		return false
	}
	return cmd.Start() == nil
}

// --- 新增个性化与性能单点功能 ---

const (
	lockScreenPolicyPath = `SOFTWARE\Policies\Microsoft\Windows\Personalization`
	contentDeliveryPath  = `Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
	mouseRegPath         = `Control Panel\Mouse`
	winkitStatePath      = `Software\WinKit`
)

func GetOpenThisPcStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "LaunchTo")
	return err == nil && v == 1
}

func SetOpenThisPc(enable bool) bool {
	var val uint32 = 2
	if enable {
		val = 1
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "LaunchTo", val) == nil
}

func GetDisableLockScreenStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen")
	return err == nil && v == 1
}

func SetDisableLockScreen(disable bool) bool {
	if disable {
		ok := utils.RegSetDWordE(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen", 1) == nil
		_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "RotatingLockScreenEnabled", 0)
		_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "SubscribedContent-338387Enabled", 0)
		return ok
	}
	ok := utils.RegDeleteValueE(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen") == nil
	_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "RotatingLockScreenEnabled", 1)
	_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "SubscribedContent-338387Enabled", 1)
	return ok
}

func GetDisableMouseAccelStatus() bool {
	v, _, err := utils.RegReadString(registry.CURRENT_USER, mouseRegPath, "MouseSpeed")
	return err == nil && v == "0"
}

func SetDisableMouseAccel(disable bool) bool {
	const (
		spiSetMouse       = 0x0004
		spifUpdateIniFile = 0x01
		spifSendChange    = 0x02
	)
	params := [3]int32{6, 10, 1}
	if disable {
		params = [3]int32{0, 0, 0}
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("SystemParametersInfoW")
	ret, _, _ := proc.Call(
		uintptr(spiSetMouse),
		0,
		uintptr(unsafe.Pointer(&params[0])),
		uintptr(spifUpdateIniFile|spifSendChange),
	)
	return ret != 0
}

func GetPreventSleepStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, winkitStatePath, "PreventSleep")
	return err == nil && v == 1
}

func SetPreventSleep(prevent bool) bool {
	if prevent {
		ok1 := utils.RunHide("powercfg", "/change", "standby-timeout-ac", "0")
		ok2 := utils.RunHide("powercfg", "/change", "monitor-timeout-ac", "0")
		if ok1 || ok2 {
			_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, "PreventSleep", 1)
			return true
		}
		return false
	}
	ok1 := utils.RunHide("powercfg", "/change", "standby-timeout-ac", "30")
	ok2 := utils.RunHide("powercfg", "/change", "monitor-timeout-ac", "15")
	if ok1 || ok2 {
		_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, "PreventSleep", 0)
		return true
	}
	return false
}

// --- 粘滞键 / 长路径 / 重建图标缓存 ---

const (
	stickyKeysRegPath = `Control Panel\Accessibility\StickyKeys`
	fileSystemRegPath = `SYSTEM\CurrentControlSet\Control\FileSystem`
)

func GetDisableStickyKeysStatus() bool {
	v, _, err := utils.RegReadString(registry.CURRENT_USER, stickyKeysRegPath, "Flags")
	return err == nil && v == "506"
}

func SetDisableStickyKeys(disable bool) bool {
	val := "510"
	if disable {
		val = "506"
	}
	return utils.RegWriteStringE(registry.CURRENT_USER, stickyKeysRegPath, "Flags", val) == nil
}

func GetLongPathsStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, fileSystemRegPath, "LongPathsEnabled")
	return err == nil && v == 1
}

func SetLongPaths(enable bool) bool {
	var val uint32 = 0
	if enable {
		val = 1
	}
	return utils.RegSetDWordE(registry.LOCAL_MACHINE, fileSystemRegPath, "LongPathsEnabled", val) == nil
}

func RebuildIconCache() bool {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
Stop-Process -Name explorer -Force
Start-Sleep -Milliseconds 600
$local = $env:LOCALAPPDATA
Remove-Item -Force "$local\IconCache.db"
Remove-Item -Force "$local\Microsoft\Windows\Explorer\iconcache_*.db"
Remove-Item -Force "$local\Microsoft\Windows\Explorer\thumbcache_*.db"
Start-Process explorer.exe
`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps)
	utils.HideWindow(cmd)
	return cmd.Run() == nil
}

// --- 桌面此电脑 / 隐藏 OneDrive 侧边栏 / UTC 硬件时钟 ---

const (
	desktopIconsPath = `Software\Microsoft\Windows\CurrentVersion\Explorer\HideDesktopIcons\NewStartPanel`
	thisPcClsid      = `{20D04FE0-3AEA-1069-A2D8-08002B30309D}`
	oneDriveClsid    = `Software\Classes\CLSID\{018D5C66-4533-4307-9B53-224DE2ED1FE6}`
	timeZoneRegPath  = `SYSTEM\CurrentControlSet\Control\TimeZoneInformation`
)

func GetDesktopThisPcStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, desktopIconsPath, thisPcClsid)
	return err == nil && v == 0
}

func SetDesktopThisPc(show bool) bool {
	var val uint32 = 1
	if show {
		val = 0
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, desktopIconsPath, thisPcClsid, val) == nil
}

func GetHideOneDriveNavStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, oneDriveClsid, "System.IsPinnedToNameSpaceTree")
	return err == nil && v == 0
}

func SetHideOneDriveNav(hide bool) bool {
	var val uint32 = 1
	if hide {
		val = 0
	}
	return utils.RegSetDWordE(registry.CURRENT_USER, oneDriveClsid, "System.IsPinnedToNameSpaceTree", val) == nil
}

func GetUtcTimeStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, timeZoneRegPath, "RealTimeIsUniversal")
	return err == nil && v == 1
}

func SetUtcTime(enable bool) bool {
	var val uint32 = 0
	if enable {
		val = 1
	}
	return utils.RegSetDWordE(registry.LOCAL_MACHINE, timeZoneRegPath, "RealTimeIsUniversal", val) == nil
}

// --- 社区高频痛点：静默推广应用 / 传递优化 / UAC 不变暗 / 更新防重启 / 电源节流 ---

const (
	deliveryOptPolicyPath = `SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`
	uacSystemPolicyPath   = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`
	wuAuPolicyPath        = `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`
	powerThrottlingPath   = `SYSTEM\CurrentControlSet\Control\Power\PowerThrottling`
)

func GetDisableSilentAppsStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, contentDeliveryPath, "SilentInstalledAppsEnabled")
	return err == nil && v == 0
}

func SetDisableSilentApps(disable bool) bool {
	var val uint32 = 1
	if disable {
		val = 0
	}
	ok1 := utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "SilentInstalledAppsEnabled", val) == nil
	_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "ContentDeliveryAllowed", val)
	_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "OemPreInstalledAppsEnabled", val)
	_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "PreInstalledAppsEnabled", val)
	return ok1
}

func GetDisableDeliveryOptStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, deliveryOptPolicyPath, "DODownloadMode")
	return err == nil && v == 0
}

func SetDisableDeliveryOpt(disable bool) bool {
	if disable {
		return utils.RegSetDWordE(registry.LOCAL_MACHINE, deliveryOptPolicyPath, "DODownloadMode", 0) == nil
	}
	return utils.RegDeleteValueE(registry.LOCAL_MACHINE, deliveryOptPolicyPath, "DODownloadMode") == nil
}

func GetUacNoDimStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, uacSystemPolicyPath, "PromptOnSecureDesktop")
	return err == nil && v == 0
}

func SetUacNoDim(noDim bool) bool {
	var val uint32 = 1
	if noDim {
		val = 0
	}
	return utils.RegSetDWordE(registry.LOCAL_MACHINE, uacSystemPolicyPath, "PromptOnSecureDesktop", val) == nil
}

func GetNoAutoRebootStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers")
	return err == nil && v == 1
}

func SetNoAutoReboot(enable bool) bool {
	if enable {
		return utils.RegSetDWordE(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers", 1) == nil
	}
	return utils.RegDeleteValueE(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers") == nil
}

func GetDisablePowerThrottlingStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff")
	return err == nil && v == 1
}

func SetDisablePowerThrottling(disable bool) bool {
	if disable {
		return utils.RegSetDWordE(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff", 1) == nil
	}
	return utils.RegDeleteValueE(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff") == nil
}

// --- 实验性功能：关闭 AMD ULPS ---

const displayClassRegPath = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`

func findAmdUlpsSubkeys() []string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, displayClassRegPath, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()

	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	var matched []string
	for _, name := range names {
		subPath := displayClassRegPath + `\` + name
		if _, err := utils.RegReadDWord(registry.LOCAL_MACHINE, subPath, "EnableUlps"); err == nil {
			matched = append(matched, subPath)
		}
	}
	return matched
}

func HasAmdGpu() bool {
	return len(findAmdUlpsSubkeys()) > 0
}

func GetDisableAmdUlpsStatus() bool {
	keys := findAmdUlpsSubkeys()
	if len(keys) == 0 {
		return false
	}
	for _, subPath := range keys {
		v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, subPath, "EnableUlps")
		if err != nil || v != 0 {
			return false
		}
	}
	return true
}

func SetDisableAmdUlps(disable bool) bool {
	keys := findAmdUlpsSubkeys()
	if len(keys) == 0 {
		utils.Logf("[services] SetDisableAmdUlps: 未检测到包含 EnableUlps 的 AMD 显卡驱动注册表项")
		return false
	}
	var val uint32 = 1
	strVal := "1"
	if disable {
		val = 0
		strVal = "0"
	}
	ok := true
	for _, subPath := range keys {
		if utils.RegSetDWordE(registry.LOCAL_MACHINE, subPath, "EnableUlps", val) != nil {
			ok = false
		}
		if _, _, err := utils.RegReadString(registry.LOCAL_MACHINE, subPath, "EnableUlps_NA"); err == nil {
			_ = utils.RegWriteStringE(registry.LOCAL_MACHINE, subPath, "EnableUlps_NA", strVal)
		}
	}
	return ok
}
