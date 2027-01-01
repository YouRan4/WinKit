//go:build windows

package services

import (
	"WinKit/utils"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

type StartupItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Source      string `json:"source"`   // registry | folder | task | service | uwp | advanced
	Location    string `json:"location"` // 具体注册表路径/目录/任务路径/服务名
	Command     string `json:"command"`  // 执行命令或目标路径
	Enabled     bool   `json:"enabled"`
	IsSystem    bool   `json:"isSystem"`
	CanDisable  bool   `json:"canDisable"`
	CanDelete   bool   `json:"canDelete"`
	Hive        string `json:"hive,omitempty"`        // HKCU | HKLM
	RegSubPath  string `json:"regSubPath,omitempty"`  // 注册表子路径
	ApprovedKey string `json:"approvedKey,omitempty"` // StartupApproved 路径
	TaskPath    string `json:"taskPath,omitempty"`    // 计划任务路径
}

const startupBackupBase = `Software\WinKit\DisabledStartup`

func encodePSCommand(script string) string {
	fullScript := "$ProgressPreference = 'SilentlyContinue'\r\n" +
		"chcp 65001 >$null\r\n" +
		"[Console]::OutputEncoding = [System.Text.Encoding]::UTF8\r\n" +
		"$OutputEncoding = [System.Text.Encoding]::UTF8\r\n" +
		script
	u16 := utf16.Encode([]rune(fullScript))
	buf := make([]byte, len(u16)*2)
	for i, v := range u16 {
		binary.LittleEndian.PutUint16(buf[i*2:], v)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

func runPSOutput(script string, timeout time.Duration) string {
	encoded := encodePSCommand(script)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encoded)
	utils.HideWindow(cmd)
	cmd.WaitDelay = 5 * time.Second
	done := make(chan []byte, 1)
	go func() {
		b, _ := cmd.Output()
		done <- b
	}()
	select {
	case b := <-done:
		b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
		return strings.TrimSpace(string(b))
	case <-time.After(timeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return ""
	}
}

func runPSAction(label, script string, timeout time.Duration) bool {
	encoded := encodePSCommand(script)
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
			errMsg := strings.TrimSpace(stderr.String())
			utils.Logf("[startup] %s 失败: %v | %s", label, err, errMsg)
			if errMsg != "" {
				utils.SetLastError(errMsg)
			} else {
				utils.SetLastError(err.Error())
			}
			return false
		}
		return true
	case <-time.After(timeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		utils.SetLastError(label + " 超时")
		return false
	}
}

func psQuoteSingle(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func readApprovedDisabled(hive registry.Key, approvedPath string) map[string]bool {
	res := make(map[string]bool)
	k, err := registry.OpenKey(hive, approvedPath, registry.QUERY_VALUE)
	if err != nil {
		return res
	}
	defer k.Close()
	names, err := k.ReadValueNames(-1)
	if err != nil {
		return res
	}
	for _, n := range names {
		val, _, err := k.GetBinaryValue(n)
		if err == nil && len(val) > 0 {
			// Windows StartupApproved: 首字节偶数(0x02/0x06)为启用，奇数(0x03/0x07)为禁用
			if val[0]%2 == 1 {
				res[strings.ToLower(n)] = true
			}
		}
	}
	return res
}

func setApprovedState(hive registry.Key, approvedPath, name string, enable bool) error {
	k, _, err := registry.CreateKey(hive, approvedPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	buf := make([]byte, 12)
	if enable {
		buf[0] = 0x02
	} else {
		buf[0] = 0x03
	}
	return k.SetBinaryValue(name, buf)
}

func readRegStringAny(k registry.Key, name string) (string, bool) {
	val, _, err := k.GetStringValue(name)
	if err == nil {
		return val, true
	}
	return "", false
}

func scanRegistryStartups() []StartupItem {
	type target struct {
		hive        registry.Key
		hiveName    string
		subPath     string
		approvedKey string
		isRunOnce   bool
	}
	targets := []target{
		{registry.CURRENT_USER, "HKCU", `Software\Microsoft\Windows\CurrentVersion\Run`, `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`, false},
		{registry.LOCAL_MACHINE, "HKLM", `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`, `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`, false},
		{registry.LOCAL_MACHINE, "HKLM", `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`, `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run32`, false},
		{registry.CURRENT_USER, "HKCU", `Software\Microsoft\Windows\CurrentVersion\RunOnce`, "", true},
		{registry.LOCAL_MACHINE, "HKLM", `SOFTWARE\Microsoft\Windows\CurrentVersion\RunOnce`, "", true},
		{registry.LOCAL_MACHINE, "HKLM", `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\RunOnce`, "", true},
	}

	var items []StartupItem
	for _, t := range targets {
		disabledMap := map[string]bool{}
		if t.approvedKey != "" {
			disabledMap = readApprovedDisabled(t.hive, t.approvedKey)
		}
		k, err := registry.OpenKey(t.hive, t.subPath, registry.QUERY_VALUE)
		if err == nil {
			names, err := k.ReadValueNames(-1)
			if err == nil {
				for _, n := range names {
					val, ok := readRegStringAny(k, n)
					if !ok {
						continue
					}
					lowCmd := strings.ToLower(val)
					isSys := strings.Contains(lowCmd, `\windows\system32\`) || strings.Contains(lowCmd, `securityhealthsystray`)
					items = append(items, StartupItem{
						ID:          "reg|" + t.hiveName + "|" + t.subPath + "|" + n,
						Name:        n,
						Source:      "registry",
						Location:    t.hiveName + `\` + t.subPath,
						Command:     val,
						Enabled:     !disabledMap[strings.ToLower(n)],
						IsSystem:    isSys,
						CanDisable:  true,
						CanDelete:   true,
						Hive:        t.hiveName,
						RegSubPath:  t.subPath,
						ApprovedKey: t.approvedKey,
					})
				}
			}
			k.Close()
		}

		// 同时扫描 WinKit 备份的已禁用 RunOnce 项
		if t.isRunOnce {
			backupPath := startupBackupBase + `\` + t.subPath
			bk, err := registry.OpenKey(t.hive, backupPath, registry.QUERY_VALUE)
			if err == nil {
				names, err := bk.ReadValueNames(-1)
				if err == nil {
					for _, n := range names {
						val, ok := readRegStringAny(bk, n)
						if !ok {
							continue
						}
						items = append(items, StartupItem{
							ID:         "reg|" + t.hiveName + "|" + t.subPath + "|" + n,
							Name:       n,
							Source:     "registry",
							Location:   t.hiveName + `\` + t.subPath,
							Command:    val,
							Enabled:    false,
							IsSystem:   false,
							CanDisable: true,
							CanDelete:  true,
							Hive:       t.hiveName,
							RegSubPath: t.subPath,
						})
					}
				}
				bk.Close()
			}
		}
	}
	return items
}

func scanFolderStartups() []StartupItem {
	type folderTarget struct {
		dir         string
		hive        registry.Key
		hiveName    string
		approvedKey string
	}
	var targets []folderTarget
	if appData := os.Getenv("APPDATA"); appData != "" {
		targets = append(targets, folderTarget{
			dir:         filepath.Join(appData, `Microsoft\Windows\Start Menu\Programs\Startup`),
			hive:        registry.CURRENT_USER,
			hiveName:    "HKCU",
			approvedKey: `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\StartupFolder`,
		})
	}
	if progData := os.Getenv("ProgramData"); progData != "" {
		targets = append(targets, folderTarget{
			dir:         filepath.Join(progData, `Microsoft\Windows\Start Menu\Programs\StartUp`),
			hive:        registry.LOCAL_MACHINE,
			hiveName:    "HKLM",
			approvedKey: `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\StartupFolder`,
		})
	}

	var items []StartupItem
	for _, t := range targets {
		entries, err := os.ReadDir(t.dir)
		if err != nil {
			continue
		}
		disabledMap := readApprovedDisabled(t.hive, t.approvedKey)
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if strings.EqualFold(name, "desktop.ini") {
				continue
			}
			fullPath := filepath.Join(t.dir, name)
			enabled := !disabledMap[strings.ToLower(name)]
			items = append(items, StartupItem{
				ID:          "folder|" + fullPath,
				Name:        strings.TrimSuffix(name, filepath.Ext(name)),
				Source:      "folder",
				Location:    name,
				Command:     fullPath,
				Enabled:     enabled,
				IsSystem:    false,
				CanDisable:  true,
				CanDelete:   true,
				Hive:        t.hiveName,
				ApprovedKey: t.approvedKey,
			})
		}
	}
	return items
}

func scanUWPStartups() []StartupItem {
	const base = `Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\SystemAppData`
	root, err := registry.OpenKey(registry.CURRENT_USER, base, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer root.Close()
	pkgs, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}

	var items []StartupItem
	for _, pkg := range pkgs {
		pkgPath := base + `\` + pkg
		pk, err := registry.OpenKey(registry.CURRENT_USER, pkgPath, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		subKeys, _ := pk.ReadSubKeyNames(-1)
		pk.Close()
		for _, sub := range subKeys {
			taskPath := pkgPath + `\` + sub
			tk, err := registry.OpenKey(registry.CURRENT_USER, taskPath, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			state, _, err := tk.GetIntegerValue("State")
			tk.Close()
			if err != nil {
				continue
			}
			displayName := pkg
			if idx := strings.Index(pkg, "_"); idx > 0 {
				displayName = pkg[:idx]
			}
			isSys := strings.HasPrefix(strings.ToLower(pkg), "microsoft.windows.") ||
				strings.HasPrefix(strings.ToLower(pkg), "windows.")
			items = append(items, StartupItem{
				ID:         "uwp|" + taskPath,
				Name:       displayName,
				Source:     "uwp",
				Location:   sub,
				Command:    pkg,
				Enabled:    state == 2,
				IsSystem:   isSys,
				CanDisable: true,
				CanDelete:  false,
				Hive:       "HKCU",
				RegSubPath: taskPath,
			})
		}
	}
	return items
}

func scanScheduledTaskStartups() []StartupItem {
	ps := `
$tasks = @(Get-ScheduledTask -ErrorAction SilentlyContinue | Where-Object {
  $_.Triggers | Where-Object { $_.CimClass.CimClassName -in @('MSFT_TaskLogonTrigger','MSFT_TaskBootTrigger') }
} | ForEach-Object {
  $act = ($_.Actions | Select-Object -First 1)
  $cmd = if ($act -and $act.Execute) { "$($act.Execute) $($act.Arguments)".Trim() } else { "" }
  [PSCustomObject]@{
    Name = [string]$_.TaskName
    TaskPath = [string]$_.TaskPath
    State = [string]$_.State
    Command = [string]$cmd
  }
})
if ($tasks.Count -gt 0) { $tasks | ConvertTo-Json -Compress } else { "[]" }
`
	out := runPSOutput(ps, 15*time.Second)
	if out == "" {
		return nil
	}
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]"
	}
	var raw []struct {
		Name     string `json:"Name"`
		TaskPath string `json:"TaskPath"`
		State    string `json:"State"`
		Command  string `json:"Command"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil
	}
	var items []StartupItem
	for _, r := range raw {
		isSys := strings.HasPrefix(strings.ToLower(r.TaskPath), `\microsoft\windows\`)
		items = append(items, StartupItem{
			ID:         "task|" + r.TaskPath + r.Name,
			Name:       r.Name,
			Source:     "task",
			Location:   r.TaskPath,
			Command:    r.Command,
			Enabled:    !strings.EqualFold(r.State, "Disabled"),
			IsSystem:   isSys,
			CanDisable: true,
			CanDelete:  !isSys,
			TaskPath:   r.TaskPath,
		})
	}
	return items
}

func scanServiceStartups() []StartupItem {
	ps := `
$svcs = @(Get-CimInstance Win32_Service -ErrorAction SilentlyContinue | Where-Object {
  $_.StartMode -eq 'Auto'
} | ForEach-Object {
  [PSCustomObject]@{
    Name = [string]$_.Name
    DisplayName = [string]$_.DisplayName
    PathName = [string]$_.PathName
  }
})
if ($svcs.Count -gt 0) { $svcs | ConvertTo-Json -Compress } else { "[]" }
`
	out := runPSOutput(ps, 15*time.Second)
	if out == "" {
		return nil
	}
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]"
	}
	var raw []struct {
		Name        string `json:"Name"`
		DisplayName string `json:"DisplayName"`
		PathName    string `json:"PathName"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil
	}
	var items []StartupItem
	for _, r := range raw {
		lowPath := strings.ToLower(r.PathName)
		isSys := strings.Contains(lowPath, `\windows\system32\`) ||
			strings.Contains(lowPath, `\windows\syswow64\`) ||
			strings.Contains(lowPath, `svchost.exe`) ||
			strings.Contains(lowPath, `\windows defender\`)
		name := strings.TrimSpace(r.DisplayName)
		if name == "" {
			name = r.Name
		}
		items = append(items, StartupItem{
			ID:         "service|" + r.Name,
			Name:       name,
			Source:     "service",
			Location:   r.Name,
			Command:    r.PathName,
			Enabled:    true,
			IsSystem:   isSys,
			CanDisable: !isSys,
			CanDelete:  false,
		})
	}
	return items
}

func scanAdvancedStartups() []StartupItem {
	var items []StartupItem
	const winlogonPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon`
	for _, valName := range []string{"Shell", "Userinit"} {
		if val, _, err := utils.RegReadString(registry.LOCAL_MACHINE, winlogonPath, valName); err == nil && val != "" {
			items = append(items, StartupItem{
				ID:         "adv|winlogon|" + valName,
				Name:       "Winlogon · " + valName,
				Source:     "advanced",
				Location:   `HKLM\` + winlogonPath,
				Command:    val,
				Enabled:    true,
				IsSystem:   true,
				CanDisable: false,
				CanDelete:  false,
			})
		}
	}
	return items
}

func ListAllStartupItems() string {
	var all []StartupItem
	all = append(all, scanRegistryStartups()...)
	all = append(all, scanFolderStartups()...)
	all = append(all, scanUWPStartups()...)
	all = append(all, scanScheduledTaskStartups()...)
	all = append(all, scanServiceStartups()...)
	all = append(all, scanAdvancedStartups()...)

	sort.Slice(all, func(i, j int) bool {
		if all[i].IsSystem != all[j].IsSystem {
			return !all[i].IsSystem
		}
		if all[i].Source != all[j].Source {
			return all[i].Source < all[j].Source
		}
		return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
	})

	b, err := json.Marshal(all)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseHive(name string) registry.Key {
	if strings.EqualFold(name, "HKLM") {
		return registry.LOCAL_MACHINE
	}
	return registry.CURRENT_USER
}

func ToggleStartupItem(itemJSON string, enable bool) bool {
	var item StartupItem
	if err := json.Unmarshal([]byte(itemJSON), &item); err != nil {
		utils.SetLastError("无效的启动项数据")
		return false
	}
	if !item.CanDisable {
		utils.SetLastError("该系统核心项不支持禁用")
		return false
	}

	switch item.Source {
	case "registry":
		hive := parseHive(item.Hive)
		if item.ApprovedKey != "" {
			if err := setApprovedState(hive, item.ApprovedKey, item.Name, enable); err != nil {
				utils.Logf("[startup] 切换注册表启动项失败 %s: %v", item.Name, err)
				utils.SetLastError(err.Error())
				return false
			}
			return true
		}
		backupPath := startupBackupBase + `\` + item.RegSubPath
		if enable {
			if err := utils.RegWriteStringE(hive, item.RegSubPath, item.Name, item.Command); err != nil {
				utils.SetLastError(err.Error())
				return false
			}
			_ = utils.RegDeleteValueE(hive, backupPath, item.Name)
			return true
		}
		if err := utils.RegWriteStringE(hive, backupPath, item.Name, item.Command); err != nil {
			utils.SetLastError(err.Error())
			return false
		}
		if err := utils.RegDeleteValueE(hive, item.RegSubPath, item.Name); err != nil {
			utils.SetLastError(err.Error())
			return false
		}
		return true

	case "folder":
		hive := parseHive(item.Hive)
		// folder 的 Location 保存了带后缀的文件名（如 xxx.lnk）
		fileName := item.Location
		if fileName == "" {
			fileName = filepath.Base(item.Command)
		}
		if err := setApprovedState(hive, item.ApprovedKey, fileName, enable); err != nil {
			utils.Logf("[startup] 切换启动文件夹项失败 %s: %v", fileName, err)
			utils.SetLastError(err.Error())
			return false
		}
		return true

	case "uwp":
		k, err := registry.OpenKey(registry.CURRENT_USER, item.RegSubPath, registry.SET_VALUE)
		if err != nil {
			utils.SetLastError(err.Error())
			return false
		}
		defer k.Close()
		var state uint32 = 1
		if enable {
			state = 2
		}
		if err := k.SetDWordValue("State", state); err != nil {
			utils.SetLastError(err.Error())
			return false
		}
		return true

	case "task":
		cmdlet := "Disable-ScheduledTask"
		if enable {
			cmdlet = "Enable-ScheduledTask"
		}
		ps := cmdlet + " -TaskPath " + psQuoteSingle(item.TaskPath) + " -TaskName " + psQuoteSingle(item.Name) + " -ErrorAction Stop | Out-Null"
		return runPSAction(cmdlet, ps, 10*time.Second)

	case "service":
		startupType := "Manual"
		if enable {
			startupType = "Automatic"
		}
		ps := "Set-Service -Name " + psQuoteSingle(item.Location) + " -StartupType " + startupType + " -ErrorAction Stop"
		return runPSAction("Set-Service", ps, 10*time.Second)
	}

	utils.SetLastError("不支持的启动项类型")
	return false
}

func DeleteStartupItem(itemJSON string) bool {
	var item StartupItem
	if err := json.Unmarshal([]byte(itemJSON), &item); err != nil {
		utils.SetLastError("无效的启动项数据")
		return false
	}
	if !item.CanDelete {
		utils.SetLastError("该启动项不支持删除")
		return false
	}

	switch item.Source {
	case "registry":
		hive := parseHive(item.Hive)
		_ = utils.RegDeleteValueE(hive, item.RegSubPath, item.Name)
		_ = utils.RegDeleteValueE(hive, startupBackupBase+`\`+item.RegSubPath, item.Name)
		if item.ApprovedKey != "" {
			_ = utils.RegDeleteValueE(hive, item.ApprovedKey, item.Name)
		}
		return true

	case "folder":
		if err := os.Remove(item.Command); err != nil {
			utils.SetLastError(err.Error())
			return false
		}
		fileName := item.Location
		if fileName == "" {
			fileName = filepath.Base(item.Command)
		}
		if item.ApprovedKey != "" {
			_ = utils.RegDeleteValueE(parseHive(item.Hive), item.ApprovedKey, fileName)
		}
		return true

	case "task":
		ps := "Unregister-ScheduledTask -TaskPath " + psQuoteSingle(item.TaskPath) + " -TaskName " + psQuoteSingle(item.Name) + " -Confirm:$false -ErrorAction Stop"
		return runPSAction("Unregister-ScheduledTask", ps, 10*time.Second)
	}

	utils.SetLastError("不支持删除该类型启动项")
	return false
}
