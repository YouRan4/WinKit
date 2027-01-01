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

	"golang.org/x/sys/windows"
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
		err1 := utils.RegSetDWordE(registry.CURRENT_USER, copilotPolicyPath, "TurnOffWindowsCopilot", 1)
		err2 := utils.RegSetDWordE(registry.LOCAL_MACHINE, copilotPolicyPath, "TurnOffWindowsCopilot", 1)
		// Recall & Click to Do（Win11 24H2 / 25H2）
		_ = utils.RegSetDWordE(registry.CURRENT_USER, aiDataPolicyPath, "DisableAIDataAnalysis", 1)
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, aiDataPolicyPath, "DisableAIDataAnalysis", 1)
		_ = utils.RegSetDWordE(registry.CURRENT_USER, aiDataPolicyPath, "AllowRecallEnablement", 0)
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, aiDataPolicyPath, "AllowRecallEnablement", 0)
		_ = utils.RegSetDWordE(registry.CURRENT_USER, aiDataPolicyPath, "TurnOffSavingSnapshots", 1)
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, aiDataPolicyPath, "TurnOffSavingSnapshots", 1)
		_ = utils.RegSetDWordE(registry.CURRENT_USER, aiDataPolicyPath, "DisableClickToDo", 1)
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, aiDataPolicyPath, "DisableClickToDo", 1)
		if err1 != nil && err2 != nil {
			reportErr("SetCopilotDisabled(HKCU)", err1)
			return reportErr("SetCopilotDisabled(HKLM)", err2)
		}
		return true
	}
	_ = deleteIgnoringMissing(registry.CURRENT_USER, copilotPolicyPath, "TurnOffWindowsCopilot")
	_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, copilotPolicyPath, "TurnOffWindowsCopilot")
	for _, valName := range []string{"DisableAIDataAnalysis", "AllowRecallEnablement", "TurnOffSavingSnapshots", "DisableClickToDo"} {
		_ = deleteIgnoringMissing(registry.CURRENT_USER, aiDataPolicyPath, valName)
		_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, aiDataPolicyPath, valName)
	}
	return true
}

// --- 安全与隐私：遥测策略/服务（DiagTrack + AllowTelemetry）与系统广告/推荐 ---

const (
	dataCollectionPolicyPath    = `SOFTWARE\Policies\Microsoft\Windows\DataCollection`
	dataCollectionPolicyCurPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\DataCollection`
	diagTrackServicePath        = `SYSTEM\CurrentControlSet\Services\DiagTrack`
	dmwappushServicePath        = `SYSTEM\CurrentControlSet\Services\dmwappushservice`

	advertisingInfoPath       = `Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`
	privacyTailoredPath       = `Software\Microsoft\Windows\CurrentVersion\Privacy`
	userProfileEngagementPath = `Software\Microsoft\Windows\CurrentVersion\UserProfileEngagement`
	cloudContentPolicyPath    = `SOFTWARE\Policies\Microsoft\Windows\CloudContent`
)

func GetTelemetryPolicyDisabledStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, dataCollectionPolicyPath, "AllowTelemetry")
	if err != nil || v != 0 {
		return false
	}
	// 如果系统存在 DiagTrack 服务，检查是否已禁用（Start == 4）
	if st, err := utils.RegReadDWord(registry.LOCAL_MACHINE, diagTrackServicePath, "Start"); err == nil && st != 4 {
		return false
	}
	return true
}

func SetTelemetryPolicyDisabled(disable bool) bool {
	if disable {
		ok := reportErr("SetTelemetryPolicyDisabled", utils.RegSetDWordE(registry.LOCAL_MACHINE, dataCollectionPolicyPath, "AllowTelemetry", 0))
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, dataCollectionPolicyCurPath, "AllowTelemetry", 0)
		// 禁用并停止 DiagTrack 与 dmwappushservice（不存在时静默忽略）
		if _, err := utils.RegReadDWord(registry.LOCAL_MACHINE, diagTrackServicePath, "Start"); err == nil {
			_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, diagTrackServicePath, "Start", 4)
			_ = utils.RunHide("sc.exe", "stop", "DiagTrack")
		}
		if _, err := utils.RegReadDWord(registry.LOCAL_MACHINE, dmwappushServicePath, "Start"); err == nil {
			_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, dmwappushServicePath, "Start", 4)
			_ = utils.RunHide("sc.exe", "stop", "dmwappushservice")
		}
		return ok
	}

	ok := reportErr("SetTelemetryPolicyDisabled", deleteIgnoringMissing(registry.LOCAL_MACHINE, dataCollectionPolicyPath, "AllowTelemetry"))
	_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, dataCollectionPolicyCurPath, "AllowTelemetry")
	if _, err := utils.RegReadDWord(registry.LOCAL_MACHINE, diagTrackServicePath, "Start"); err == nil {
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, diagTrackServicePath, "Start", 2) // Automatic
		_ = utils.RunHide("sc.exe", "start", "DiagTrack")
	}
	if _, err := utils.RegReadDWord(registry.LOCAL_MACHINE, dmwappushServicePath, "Start"); err == nil {
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, dmwappushServicePath, "Start", 3) // Manual
	}
	return ok
}

var adsContentDeliveryKeys = []string{
	"SubscribedContent-338393Enabled", // 设置页建议
	"SubscribedContent-353694Enabled", // 设置页建议
	"SubscribedContent-353696Enabled", // 设置页建议
	"SubscribedContent-338388Enabled", // 开始菜单建议
	"SubscribedContent-338389Enabled", // 使用技巧和建议
	"SystemPaneSuggestionsEnabled",    // 开始菜单推广
	"SoftLandingEnabled",              // Windows 提示与技巧
}

func GetDisableAdsStatus() bool {
	adID, err1 := utils.RegReadDWord(registry.CURRENT_USER, advertisingInfoPath, "Enabled")
	scoobe, err2 := utils.RegReadDWord(registry.CURRENT_USER, userProfileEngagementPath, "ScoobeSystemSettingEnabled")
	return err1 == nil && adID == 0 && err2 == nil && scoobe == 0
}

func SetDisableAds(disable bool) bool {
	var val uint32 = 1
	if disable {
		val = 0
	}
	ok1 := reportErr("SetDisableAds(AdvertisingInfo)", utils.RegSetDWordE(registry.CURRENT_USER, advertisingInfoPath, "Enabled", val))
	ok2 := reportErr("SetDisableAds(Scoobe)", utils.RegSetDWordE(registry.CURRENT_USER, userProfileEngagementPath, "ScoobeSystemSettingEnabled", val))
	_ = utils.RegSetDWordE(registry.CURRENT_USER, privacyTailoredPath, "TailoredExperiencesWithDiagnosticDataEnabled", val)
	for _, name := range adsContentDeliveryKeys {
		_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, name, val)
	}
	if disable {
		_ = utils.RegSetDWordE(registry.LOCAL_MACHINE, cloudContentPolicyPath, "DisableWindowsConsumerFeatures", 1)
	} else {
		_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, cloudContentPolicyPath, "DisableWindowsConsumerFeatures")
	}
	return ok1 && ok2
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
		err1 := utils.RegSetDWordE(registry.CURRENT_USER, bgAppsUserPath, "GlobalUserDisabled", 1)
		err2 := utils.RegSetDWordE(registry.LOCAL_MACHINE, bgAppsPolicyPath, "LetAppsRunInBackground", 2)
		if err1 != nil && err2 != nil {
			reportErr("SetBackgroundAppsDisabled(HKCU)", err1)
			return reportErr("SetBackgroundAppsDisabled(HKLM)", err2)
		}
		return true
	}
	_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, bgAppsPolicyPath, "LetAppsRunInBackground")
	return reportErr("SetBackgroundAppsDisabled", utils.RegSetDWordE(registry.CURRENT_USER, bgAppsUserPath, "GlobalUserDisabled", 0))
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
	return reportErr("SetHags", utils.RegSetDWordE(registry.LOCAL_MACHINE, hagsRegPath, "HwSchMode", val))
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
		err1 := utils.RegSetDWordE(registry.CURRENT_USER, explorerPolicyPath, "DisableSearchBoxSuggestions", 1)
		err2 := utils.RegSetDWordE(registry.CURRENT_USER, searchUserPath, "BingSearchEnabled", 0)
		if err1 != nil && err2 != nil {
			reportErr("SetBingSearchDisabled(Policy)", err1)
			return reportErr("SetBingSearchDisabled(User)", err2)
		}
		return true
	}
	_ = deleteIgnoringMissing(registry.CURRENT_USER, explorerPolicyPath, "DisableSearchBoxSuggestions")
	_ = deleteIgnoringMissing(registry.CURRENT_USER, searchUserPath, "BingSearchEnabled")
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
	return reportErr("SetShowFileExt", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "HideFileExt", val))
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
	return reportErr("SetShowHiddenFiles", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "Hidden", val))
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
	return reportErr("SetTaskbarAlignLeft", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "TaskbarAl", val))
}

func GetTaskbarCleanStatus() bool {
	s, err1 := utils.RegReadDWord(registry.CURRENT_USER, searchUserPath, "SearchboxTaskbarMode")
	t, err2 := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "ShowTaskViewButton")
	return err1 == nil && s == 0 && err2 == nil && t == 0
}

func SetTaskbarClean(clean bool) bool {
	var searchVal uint32 = 2 // 完整搜索框
	var taskViewVal uint32 = 1
	if clean {
		searchVal = 0
		taskViewVal = 0
	}
	ok1 := reportUcpdErr("SetTaskbarClean(SearchboxTaskbarMode)", utils.RegSetDWordE(registry.CURRENT_USER, searchUserPath, "SearchboxTaskbarMode", searchVal))
	ok2 := reportErr("SetTaskbarClean(ShowTaskViewButton)", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "ShowTaskViewButton", taskViewVal))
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
		return reportErr("OpenSystemTool", fmt.Errorf("未知系统工具 %q", tool))
	}
	return reportErr("OpenSystemTool("+tool+")", cmd.Start())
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
	return reportErr("SetOpenThisPc", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "LaunchTo", val))
}

func GetDisableLockScreenStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen")
	return err == nil && v == 1
}

func SetDisableLockScreen(disable bool) bool {
	if disable {
		ok := reportErr("SetDisableLockScreen", utils.RegSetDWordE(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen", 1))
		_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "RotatingLockScreenEnabled", 0)
		_ = utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "SubscribedContent-338387Enabled", 0)
		return ok
	}
	ok := reportErr("SetDisableLockScreen", deleteIgnoringMissing(registry.LOCAL_MACHINE, lockScreenPolicyPath, "NoLockScreen"))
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
	ret, _, callErr := proc.Call(
		uintptr(spiSetMouse),
		0,
		uintptr(unsafe.Pointer(&params[0])),
		uintptr(spifUpdateIniFile|spifSendChange),
	)
	if ret == 0 {
		return reportErr("SetDisableMouseAccel", callErr)
	}
	return true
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
		return reportErr("SetPreventSleep(true)", fmt.Errorf("powercfg 执行失败"))
	}
	ok1 := utils.RunHide("powercfg", "/change", "standby-timeout-ac", "30")
	ok2 := utils.RunHide("powercfg", "/change", "monitor-timeout-ac", "15")
	if ok1 || ok2 {
		_ = utils.RegSetDWordE(registry.CURRENT_USER, winkitStatePath, "PreventSleep", 0)
		return true
	}
	return reportErr("SetPreventSleep(false)", fmt.Errorf("powercfg 执行失败"))
}

// --- 粘滞键 / 长路径 / 重建图标缓存 ---

const (
	stickyKeysRegPath = `Control Panel\Accessibility\StickyKeys`
	fileSystemRegPath = `SYSTEM\CurrentControlSet\Control\FileSystem`

	spiGetStickyKeys = 0x003A
	spiSetStickyKeys = 0x003B
	skfHotkeyActive  = 0x00000004
	skfConfirmHotkey = 0x00000008
)

type stickyKeys struct {
	cbSize  uint32
	dwFlags uint32
}

func getStickyKeysStruct() (stickyKeys, error) {
	sk := stickyKeys{cbSize: uint32(unsafe.Sizeof(stickyKeys{}))}
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("SystemParametersInfoW")
	ret, _, err := proc.Call(
		uintptr(spiGetStickyKeys),
		uintptr(sk.cbSize),
		uintptr(unsafe.Pointer(&sk)),
		0,
	)
	if ret == 0 {
		return sk, err
	}
	return sk, nil
}

func GetDisableStickyKeysStatus() bool {
	if sk, err := getStickyKeysStruct(); err == nil {
		return (sk.dwFlags & skfHotkeyActive) == 0
	}
	v, _, err := utils.RegReadString(registry.CURRENT_USER, stickyKeysRegPath, "Flags")
	return err == nil && v == "506"
}

func SetDisableStickyKeys(disable bool) bool {
	const (
		spifUpdateIniFile = 0x01
		spifSendChange    = 0x02
	)
	sk, err := getStickyKeysStruct()
	if err != nil {
		sk = stickyKeys{
			cbSize:  uint32(unsafe.Sizeof(stickyKeys{})),
			dwFlags: 510,
		}
	}
	if disable {
		sk.dwFlags &^= skfHotkeyActive | skfConfirmHotkey
	} else {
		sk.dwFlags |= skfHotkeyActive | skfConfirmHotkey
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("SystemParametersInfoW")
	ret, _, callErr := proc.Call(
		uintptr(spiSetStickyKeys),
		uintptr(sk.cbSize),
		uintptr(unsafe.Pointer(&sk)),
		uintptr(spifUpdateIniFile|spifSendChange),
	)
	if ret == 0 {
		return reportErr("SetDisableStickyKeys", callErr)
	}
	return true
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
	return reportErr("SetLongPaths", utils.RegSetDWordE(registry.LOCAL_MACHINE, fileSystemRegPath, "LongPathsEnabled", val))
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
	return reportErr("RebuildIconCache", cmd.Run())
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
	return reportErr("SetDesktopThisPc", utils.RegSetDWordE(registry.CURRENT_USER, desktopIconsPath, thisPcClsid, val))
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
	return reportErr("SetHideOneDriveNav", utils.RegSetDWordE(registry.CURRENT_USER, oneDriveClsid, "System.IsPinnedToNameSpaceTree", val))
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
	return reportErr("SetUtcTime", utils.RegSetDWordE(registry.LOCAL_MACHINE, timeZoneRegPath, "RealTimeIsUniversal", val))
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
	ok1 := reportErr("SetDisableSilentApps", utils.RegSetDWordE(registry.CURRENT_USER, contentDeliveryPath, "SilentInstalledAppsEnabled", val))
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
		return reportErr("SetDisableDeliveryOpt", utils.RegSetDWordE(registry.LOCAL_MACHINE, deliveryOptPolicyPath, "DODownloadMode", 0))
	}
	return reportErr("SetDisableDeliveryOpt", deleteIgnoringMissing(registry.LOCAL_MACHINE, deliveryOptPolicyPath, "DODownloadMode"))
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
	return reportErr("SetUacNoDim", utils.RegSetDWordE(registry.LOCAL_MACHINE, uacSystemPolicyPath, "PromptOnSecureDesktop", val))
}

func GetNoAutoRebootStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers")
	return err == nil && v == 1
}

func SetNoAutoReboot(enable bool) bool {
	if enable {
		return reportErr("SetNoAutoReboot", utils.RegSetDWordE(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers", 1))
	}
	return reportErr("SetNoAutoReboot", deleteIgnoringMissing(registry.LOCAL_MACHINE, wuAuPolicyPath, "NoAutoRebootWithLoggedOnUsers"))
}

func GetDisablePowerThrottlingStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff")
	return err == nil && v == 1
}

func SetDisablePowerThrottling(disable bool) bool {
	if disable {
		return reportErr("SetDisablePowerThrottling", utils.RegSetDWordE(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff", 1))
	}
	return reportErr("SetDisablePowerThrottling", deleteIgnoringMissing(registry.LOCAL_MACHINE, powerThrottlingPath, "PowerThrottlingOff"))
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
		return reportErr("SetDisableAmdUlps", fmt.Errorf("未检测到包含 EnableUlps 的 AMD 显卡驱动注册表项"))
	}
	var val uint32 = 1
	strVal := "1"
	if disable {
		val = 0
		strVal = "0"
	}
	ok := true
	for _, subPath := range keys {
		if !reportErr("SetDisableAmdUlps("+subPath+")", utils.RegSetDWordE(registry.LOCAL_MACHINE, subPath, "EnableUlps", val)) {
			ok = false
		}
		if _, _, err := utils.RegReadString(registry.LOCAL_MACHINE, subPath, "EnableUlps_NA"); err == nil {
			_ = utils.RegWriteStringE(registry.LOCAL_MACHINE, subPath, "EnableUlps_NA", strVal)
		}
	}
	return ok
}

// --- UCPD（User Choice Protection Driver）检测与禁用/恢复 ---

const (
	ucpdServiceRegPath = `SYSTEM\CurrentControlSet\Services\UCPD`
	ucpdVelocityTask   = `\Microsoft\Windows\AppxDeploymentClient\UCPD velocity`
)

func HasUcpdService() bool {
	_, err := utils.RegReadDWord(registry.LOCAL_MACHINE, ucpdServiceRegPath, "Start")
	return err == nil
}

// isUcpdRunning 通过 SCM 查询 UCPD 驱动当前是否处于运行状态
func isUcpdRunning() bool {
	hSCM, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(hSCM)

	name, _ := windows.UTF16PtrFromString("UCPD")
	hSvc, err := windows.OpenService(hSCM, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(hSvc)

	var status windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(hSvc, &status); err != nil {
		return false
	}
	return status.CurrentState == windows.SERVICE_RUNNING
}

func GetUcpdStatus() bool {
	return isUcpdRunning()
}

func SetUcpdEnabled(enable bool) bool {
	var startVal uint32 = 4 // SERVICE_DISABLED
	taskFlag := "/Disable"
	if enable {
		startVal = 1 // SERVICE_SYSTEM_START
		taskFlag = "/Enable"
	}
	if !reportErr("SetUcpdEnabled", utils.RegSetDWordE(registry.LOCAL_MACHINE, ucpdServiceRegPath, "Start", startVal)) {
		return false
	}
	// 同步启用或禁用 UCPD velocity 计划任务（任务不存在时静默忽略）
	_ = utils.RunHide("schtasks", "/Change", "/TN", ucpdVelocityTask, taskFlag)
	return true
}

// --- 社区高频痛点（第二批）：锁定系统大版本 / 任务栏结束任务 / 资源管理器广告与隐私 / 开机自启无延迟 / 任务栏秒数 ---

const (
	wuPolicyPath               = `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`
	taskbarDevSettingsPath     = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\TaskbarDeveloperSettings`
	explorerBasePath           = `Software\Microsoft\Windows\CurrentVersion\Explorer`
	explorerSerializePath      = `Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`
)

func GetLockFeatureUpdateStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, wuPolicyPath, "TargetReleaseVersion")
	return err == nil && v == 1
}

func SetLockFeatureUpdate(lock bool) bool {
	if lock {
		displayVer, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
			`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "DisplayVersion")
		if displayVer == "" {
			displayVer = "24H2"
		}
		buildStr, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
			`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "CurrentBuild")
		prodVer := "Windows 11"
		if len(buildStr) >= 5 && buildStr < "22000" {
			prodVer = "Windows 10"
		}
		ok1 := reportErr("SetLockFeatureUpdate(Flag)", utils.RegSetDWordE(registry.LOCAL_MACHINE, wuPolicyPath, "TargetReleaseVersion", 1))
		ok2 := reportErr("SetLockFeatureUpdate(Info)", utils.RegWriteStringE(registry.LOCAL_MACHINE, wuPolicyPath, "TargetReleaseVersionInfo", displayVer))
		_ = utils.RegWriteStringE(registry.LOCAL_MACHINE, wuPolicyPath, "ProductVersion", prodVer)
		return ok1 && ok2
	}
	ok1 := reportErr("SetLockFeatureUpdate(DelFlag)", deleteIgnoringMissing(registry.LOCAL_MACHINE, wuPolicyPath, "TargetReleaseVersion"))
	_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, wuPolicyPath, "TargetReleaseVersionInfo")
	_ = deleteIgnoringMissing(registry.LOCAL_MACHINE, wuPolicyPath, "ProductVersion")
	return ok1
}

func GetTaskbarEndTaskStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, taskbarDevSettingsPath, "TaskbarEndTask")
	return err == nil && v == 1
}

func SetTaskbarEndTask(enable bool) bool {
	var val uint32 = 0
	if enable {
		val = 1
	}
	return reportErr("SetTaskbarEndTask", utils.RegSetDWordE(registry.CURRENT_USER, taskbarDevSettingsPath, "TaskbarEndTask", val))
}

func GetDisableExplorerAdsStatus() bool {
	syncNotif, err1 := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "ShowSyncProviderNotifications")
	recent, err2 := utils.RegReadDWord(registry.CURRENT_USER, explorerBasePath, "ShowRecent")
	return err1 == nil && syncNotif == 0 && err2 == nil && recent == 0
}

func SetDisableExplorerAds(disable bool) bool {
	var val uint32 = 1
	if disable {
		val = 0
	}
	ok1 := reportErr("SetDisableExplorerAds(Sync)", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "ShowSyncProviderNotifications", val))
	ok2 := reportErr("SetDisableExplorerAds(Recent)", utils.RegSetDWordE(registry.CURRENT_USER, explorerBasePath, "ShowRecent", val))
	_ = utils.RegSetDWordE(registry.CURRENT_USER, explorerBasePath, "ShowFrequent", val)
	return ok1 && ok2
}

func GetDisableStartupDelayStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerSerializePath, "StartupDelayInMSec")
	return err == nil && v == 0
}

func SetDisableStartupDelay(disable bool) bool {
	if disable {
		return reportErr("SetDisableStartupDelay", utils.RegSetDWordE(registry.CURRENT_USER, explorerSerializePath, "StartupDelayInMSec", 0))
	}
	return reportErr("SetDisableStartupDelay", deleteIgnoringMissing(registry.CURRENT_USER, explorerSerializePath, "StartupDelayInMSec"))
}

func GetTaskbarSecondsStatus() bool {
	v, err := utils.RegReadDWord(registry.CURRENT_USER, explorerAdvPath, "ShowSecondsInSystemClock")
	return err == nil && v == 1
}

func SetTaskbarSeconds(show bool) bool {
	var val uint32 = 0
	if show {
		val = 1
	}
	return reportErr("SetTaskbarSeconds", utils.RegSetDWordE(registry.CURRENT_USER, explorerAdvPath, "ShowSecondsInSystemClock", val))
}
