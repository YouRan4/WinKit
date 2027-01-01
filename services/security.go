//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

// realtimeScanPolicyPath Defender 实时保护组策略键路径
const realtimeScanPolicyPath = `SOFTWARE\Policies\Microsoft\Windows Defender\Real-Time Protection`

// defenderPolicyPath Defender 主策略键（DisableAntiSpyware 触发"由管理员管理"横幅）
const defenderPolicyPath = `SOFTWARE\Policies\Microsoft\Windows Defender`

// realtimeProtectionValues 实时保护全部组策略开关（1=禁用）
var realtimeProtectionValues = []string{
	"DisableRealtimeMonitoring",        // 实时监控
	"DisableBehaviorMonitoring",        // 行为监控
	"DisableOnAccessProtection",        // 访问时保护
	"DisableIOAVProtection",            // 下载/附件扫描
	"DisableScanOnRealtimeEnable",      // 实时保护启用时扫描
	"DisableIntrusionPreventionSystem", // 入侵防护系统
}

// setRealtimeProtection 禁用/恢复实时保护（写/删全部组策略键 + DisableAntiSpyware + Set-MpPreference 即时生效）
// DisableAntiSpyware 触发"由管理员管理"横幅；必须在 TP 关闭后执行，TP 开启时引擎会忽略策略
func setRealtimeProtection(disable bool) bool {
	path := defenderPolicyPath
	vals := realtimeProtectionValues
	if disable {
		if err := utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "DisableAntiSpyware", 1); err != nil {
			return reportErr("DisableCoreServices(DisableAntiSpyware)", err)
		}
		for _, n := range vals {
			if err := utils.RegSetDWordE(registry.LOCAL_MACHINE, realtimeScanPolicyPath, n, 1); err != nil {
				return reportErr("DisableCoreServices("+n+")", err)
			}
		}
		setMpRealtimeMonitoring(true)
		invalidateMpStatusCache()
		return true
	}
	if err := utils.RegDeleteValueE(registry.LOCAL_MACHINE, path, "DisableAntiSpyware"); err != nil {
		return reportErr("EnableCoreServices(DisableAntiSpyware)", err)
	}
	for _, n := range vals {
		if err := utils.RegDeleteValueE(registry.LOCAL_MACHINE, realtimeScanPolicyPath, n); err != nil {
			return reportErr("EnableCoreServices("+n+")", err)
		}
	}
	setMpRealtimeMonitoring(false)
	invalidateMpStatusCache()
	return true
}

// setMpRealtimeMonitoring 辅助调用 Set-MpPreference 让实时保护开关即时生效（新版 Win10/11 仅写策略可能延迟）
// 忽略错误以免精简版/无 Defender 系统误报失败
func setMpRealtimeMonitoring(disable bool) {
	val := "$false"
	if disable {
		val = "$true"
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		"-Command", "Set-MpPreference -DisableRealtimeMonitoring "+val)
	utils.HideWindow(cmd)
	_ = cmd.Run()
}

type mpStatusSnapshot struct {
	IsTamperProtected         bool `json:"IsTamperProtected"`
	RealTimeProtectionEnabled bool `json:"RealTimeProtectionEnabled"`
}

var (
	mpStatusMu    sync.Mutex
	mpStatusCache mpStatusSnapshot
	mpStatusAt    time.Time
)

func invalidateMpStatusCache() {
	mpStatusMu.Lock()
	mpStatusAt = time.Time{}
	mpStatusMu.Unlock()
}

// getMpStatusSnapshot 合并一次 PowerShell 调用获取 Defender 运行态，带短时缓存避免并发重复启动 PowerShell
func getMpStatusSnapshot() mpStatusSnapshot {
	mpStatusMu.Lock()
	defer mpStatusMu.Unlock()

	if time.Since(mpStatusAt) < 2*time.Second {
		return mpStatusCache
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		"-Command", "Get-MpComputerStatus | Select-Object IsTamperProtected,RealTimeProtectionEnabled | ConvertTo-Json -Compress")
	utils.HideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return mpStatusSnapshot{}
	}
	var snap mpStatusSnapshot
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &snap); err != nil {
		return mpStatusSnapshot{}
	}
	mpStatusCache = snap
	mpStatusAt = time.Now()
	return snap
}

// GetTamperProtectionStatus 篡改防护是否开启（开启时需先关闭才能禁实时保护）
func GetTamperProtectionStatus() bool {
	return getMpStatusSnapshot().IsTamperProtected
}

// GetRealtimeProtectionEnabled 实时保护是否运行中
func GetRealtimeProtectionEnabled() bool {
	return getMpStatusSnapshot().RealTimeProtectionEnabled
}

// OpenWindowsSecurity 打开安全中心篡改防护设置页
func OpenWindowsSecurity() bool {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler",
		"windowsdefender://threatsettings")
	utils.HideWindow(cmd)
	return cmd.Start() == nil
}

// GetCoreServicesDisabled 实时保护是否已禁用（兼容新版 Win11 自动清理 DisableAntiSpyware 的情况）
func GetCoreServicesDisabled() bool {
	if v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, defenderPolicyPath, "DisableAntiSpyware"); err == nil && v == 1 {
		return true
	}
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE, realtimeScanPolicyPath, "DisableRealtimeMonitoring")
	return err == nil && v == 1
}

// DisableCoreServices 禁用实时保护释放资源（不动服务，MsMpEng.exe 保留但停止扫描）
func DisableCoreServices() bool {
	return setRealtimeProtection(true)
}

// EnableCoreServices 恢复实时保护
func EnableCoreServices() bool {
	return setRealtimeProtection(false)
}

func GetUacStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`, "EnableLUA")
	return err == nil && v == 1
}

func EnableUac() bool {
	const path = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`
	err := errors.Join(
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "EnableLUA", 1),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "EnableVirtualization", 1),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "EnableInstallerDetection", 1),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "PromptOnSecureDesktop", 1),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "ConsentPromptBehaviorAdmin", 2),
	)
	return reportErr("EnableUac", err)
}

func DisableUac() bool {
	const path = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`
	err := errors.Join(
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "EnableLUA", 0),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, path, "ConsentPromptBehaviorAdmin", 0),
	)
	return reportErr("DisableUac", err)
}

func GetVbsStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SOFTWARE\Policies\Microsoft\Windows\DeviceGuard`, "EnableVirtualizationBasedSecurity")
	if err == nil && v == 1 {
		return true
	}
	v, err = utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SYSTEM\ControlSet001\Control\DeviceGuard`, "EnableVirtualizationBasedSecurity")
	return err == nil && v == 1
}

func EnableVbs() bool {
	err := errors.Join(
		utils.RegSetDWordE(registry.LOCAL_MACHINE, `SOFTWARE\Policies\Microsoft\Windows\DeviceGuard`, "EnableVirtualizationBasedSecurity", 1),
		utils.RegSetDWordE(registry.LOCAL_MACHINE, `SYSTEM\ControlSet001\Control\DeviceGuard`, "EnableVirtualizationBasedSecurity", 1),
	)
	return reportErr("EnableVbs", err)
}

func DisableVbs() bool {
	err := errors.Join(
		deleteIgnoringMissing(registry.LOCAL_MACHINE, `SOFTWARE\Policies\Microsoft\Windows\DeviceGuard`, "EnableVirtualizationBasedSecurity"),
		deleteIgnoringMissing(registry.LOCAL_MACHINE, `SYSTEM\ControlSet001\Control\DeviceGuard`, "EnableVirtualizationBasedSecurity"),
	)
	return reportErr("DisableVbs", err)
}

func GetMemoryIntegrityStatus() bool {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SYSTEM\ControlSet001\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled")
	return err == nil && v == 1
}

func EnableMemoryIntegrity() bool {
	err := utils.RegSetDWordE(registry.LOCAL_MACHINE,
		`SYSTEM\ControlSet001\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled", 1)
	return reportErr("EnableMemoryIntegrity", err)
}

func DisableMemoryIntegrity() bool {
	err := utils.RegSetDWordE(registry.LOCAL_MACHINE,
		`SYSTEM\ControlSet001\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled", 0)
	return reportErr("DisableMemoryIntegrity", err)
}

// -----IEFO
const ifeoPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options`

type ifeoEntry struct {
	Name       string `json:"name"`
	Debugger   string `json:"debugger"`
	GlobalFlag uint64 `json:"globalFlag"`
}

func ListIfeoEntries() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, ifeoPath, registry.READ)
	if err != nil {
		return "[]"
	}
	defer key.Close()

	subKeys, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return "[]"
	}

	entries := []ifeoEntry{}
	for _, name := range subKeys {
		subKey, err := registry.OpenKey(key, name, registry.READ)
		if err != nil {
			continue
		}

		debuger, _, _ := subKey.GetStringValue("Debugger")
		globalFlag, _, _ := subKey.GetIntegerValue("GlobalFlag")
		subKey.Close()

		if debuger == "" && globalFlag == 0 {
			continue
		}

		entries = append(entries, ifeoEntry{
			Name:       name,
			Debugger:   debuger,
			GlobalFlag: globalFlag,
		})
	}

	b, _ := json.Marshal(entries)
	return string(b)
}

func AddIfeoEntry(exeName, debugger string) bool {
	if !isValidIfeoExeName(exeName) {
		return reportErr("AddIfeoEntry", errors.New("非法进程名: "+exeName))
	}
	if !isValidDebuggerPath(debugger) {
		return reportErr("AddIfeoEntry", errors.New("非法调试器路径: "+debugger))
	}

	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, ifeoPath+`\`+exeName, registry.SET_VALUE)
	if err != nil {
		return reportErr("AddIfeoEntry("+exeName+")", err)
	}
	defer key.Close()

	if debugger != "" {
		err = key.SetStringValue("Debugger", debugger)
		return reportErr("AddIfeoEntry(Debugger)", err)
	}
	return true
}

func RemoveIfeoEntry(exeName string) bool {
	if exeName == "" {
		return false
	}

	parentKey, err := registry.OpenKey(registry.LOCAL_MACHINE, ifeoPath, registry.ALL_ACCESS)
	if err != nil {
		return reportErr("RemoveIfeoEntry(OpenKey)", err)
	}
	defer parentKey.Close()

	err = registry.DeleteKey(parentKey, exeName)
	// 条目本来就不存在 = 已经是目标状态，不算失败
	if errors.Is(err, registry.ErrNotExist) {
		return true
	}
	return reportErr("RemoveIfeoEntry("+exeName+")", err)
}

func GetRunningProcesses() string {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command",
		"Get-Process | Where-Object { $_.ProcessName -ne 'Idle' } | Select-Object -ExpandProperty ProcessName | Sort-Object -Unique | ConvertTo-Json -Compress")
	utils.HideWindow(cmd)
	output, err := cmd.Output()
	if err != nil {
		return "[]"
	}
	result := strings.TrimSpace(string(output))
	if result == "" || result == "null" {
		return "[]"
	}
	return result
}
