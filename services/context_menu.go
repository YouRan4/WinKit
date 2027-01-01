//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	shlwapiDLL               = syscall.NewLazyDLL("shlwapi.dll")
	procSHLoadIndirectString = shlwapiDLL.NewProc("SHLoadIndirectString")
)

func resolveIndirectString(src string) string {
	src = strings.TrimSpace(src)
	if !strings.HasPrefix(src, "@") {
		return src
	}
	srcPtr, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return ""
	}
	buf := make([]uint16, 260)
	ret, _, _ := procSHLoadIndirectString.Call(
		uintptr(unsafe.Pointer(srcPtr)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0,
	)
	if ret == 0 {
		return syscall.UTF16ToString(buf)
	}
	return ""
}

type ContextMenuItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Scope    string `json:"scope"`    // file | directory | background | drive
	Kind     string `json:"kind"`     // shell | shellex
	RegPath  string `json:"regPath"`  // full path under HKCR
	Command  string `json:"command"`  // command string or CLSID
	Enabled  bool   `json:"enabled"`
	IsSystem bool   `json:"isSystem"`
}

const shellExtBlockedPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Shell Extensions\Blocked`

type cmScanTarget struct {
	scope   string
	kind    string
	subPath string
}

var cmScanTargets = []cmScanTarget{
	{scope: "file", kind: "shell", subPath: `*\shell`},
	{scope: "file", kind: "shellex", subPath: `*\shellex\ContextMenuHandlers`},
	{scope: "directory", kind: "shell", subPath: `Directory\shell`},
	{scope: "directory", kind: "shellex", subPath: `Directory\shellex\ContextMenuHandlers`},
	{scope: "background", kind: "shell", subPath: `Directory\Background\shell`},
	{scope: "background", kind: "shellex", subPath: `Directory\Background\shellex\ContextMenuHandlers`},
	{scope: "drive", kind: "shell", subPath: `Drive\shell`},
	{scope: "drive", kind: "shellex", subPath: `Drive\shellex\ContextMenuHandlers`},
}

var systemShellExNames = map[string]bool{
	"openwith": true, "open with": true, "sendto": true, "copyaspathmenu": true,
	"modernsharing": true, "sharing": true, "workfolders": true, "epp": true,
	"offline files": true, "pinto": true, "pintostartscreen": true,
	"new": true, "encryptionmenu": true,
}

func readBlockedCLSIDs() map[string]bool {
	blocked := make(map[string]bool)
	for _, hive := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		k, err := registry.OpenKey(hive, shellExtBlockedPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, err := k.ReadValueNames(-1)
		k.Close()
		if err != nil {
			continue
		}
		for _, n := range names {
			blocked[strings.ToLower(strings.TrimSpace(n))] = true
		}
	}
	return blocked
}

func ListContextMenuItems() string {
	blocked := readBlockedCLSIDs()
	var items []ContextMenuItem

	for _, t := range cmScanTargets {
		k, err := registry.OpenKey(registry.CLASSES_ROOT, t.subPath, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		subKeys, err := k.ReadSubKeyNames(-1)
		k.Close()
		if err != nil {
			continue
		}

		for _, sub := range subKeys {
			fullPath := t.subPath + `\` + sub
			sk, err := registry.OpenKey(registry.CLASSES_ROOT, fullPath, registry.QUERY_VALUE)
			if err != nil {
				continue
			}

			displayName := sub
			if mui, _, err := sk.GetStringValue("MUIVerb"); err == nil && mui != "" {
				if resolved := resolveIndirectString(mui); resolved != "" {
					displayName = resolved
				}
			} else if def, _, err := sk.GetStringValue(""); err == nil && def != "" && !strings.HasPrefix(def, "{") {
				if resolved := resolveIndirectString(def); resolved != "" {
					displayName = resolved
				}
			}

			item := ContextMenuItem{
				ID:      t.scope + "|" + t.kind + "|" + fullPath,
				Name:    strings.ReplaceAll(displayName, "&", ""),
				Scope:   t.scope,
				Kind:    t.kind,
				RegPath: `HKCR\` + fullPath,
				Enabled: true,
			}

			if t.kind == "shell" {
				// 检查 LegacyDisable
				if _, _, err := sk.GetStringValue("LegacyDisable"); err == nil {
					item.Enabled = false
				}
				// 读取 command 子键
				if ck, err := registry.OpenKey(registry.CLASSES_ROOT, fullPath+`\command`, registry.QUERY_VALUE); err == nil {
					if cmdStr, _, err := ck.GetStringValue(""); err == nil {
						item.Command = cmdStr
					}
					ck.Close()
				}
				lowerSub := strings.ToLower(sub)
				lowerCmd := strings.ToLower(item.Command)
				if lowerSub == "open" || lowerSub == "edit" || lowerSub == "print" || lowerSub == "find" ||
					lowerSub == "cmd" || lowerSub == "powershell" || lowerSub == "pintohome" ||
					strings.Contains(lowerCmd, `\windows\system32\`) {
					item.IsSystem = true
				}
			} else {
				// shellex: 默认值或键名本身是 CLSID
				clsid := ""
				if def, _, err := sk.GetStringValue(""); err == nil && strings.HasPrefix(strings.TrimSpace(def), "{") {
					clsid = strings.TrimSpace(def)
				} else if strings.HasPrefix(strings.TrimSpace(sub), "{") {
					clsid = strings.TrimSpace(sub)
				}
				item.Command = clsid
				if clsid != "" && blocked[strings.ToLower(clsid)] {
					item.Enabled = false
				}
				if systemShellExNames[strings.ToLower(sub)] {
					item.IsSystem = true
				}
				// 如果 CLSID 指向系统 DLL，也标记为系统项
				if clsid != "" && !item.IsSystem {
					if inproc, _, err := utils.RegReadString(registry.CLASSES_ROOT, `CLSID\`+clsid+`\InprocServer32`, ""); err == nil {
						low := strings.ToLower(inproc)
						if strings.Contains(low, `\windows\system32\`) || strings.Contains(low, `%systemroot%`) || strings.Contains(low, `shell32.dll`) {
							item.IsSystem = true
						}
					}
				}
			}

			sk.Close()
			items = append(items, item)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].IsSystem != items[j].IsSystem {
			return !items[i].IsSystem
		}
		if items[i].Scope != items[j].Scope {
			return items[i].Scope < items[j].Scope
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// SetContextMenuItemEnabled 通过原生无损方式启用/禁用右键菜单项：
// - shell 项：写入/删除 LegacyDisable 值
// - shellex 项：将其 CLSID 写入/移出 Shell Extensions\Blocked
func SetContextMenuItemEnabled(kind, regPath, clsid string, enable bool) bool {
	subPath := strings.TrimPrefix(regPath, `HKCR\`)
	if kind == "shell" {
		if enable {
			err := utils.RegDeleteValueE(registry.CLASSES_ROOT, subPath, "LegacyDisable")
			if err != nil && !errors.Is(err, registry.ErrNotExist) {
				utils.Logf("[context_menu] 启用 shell 失败 %s: %v", regPath, err)
				utils.SetLastError(err.Error())
				return false
			}
			return true
		}
		if err := utils.RegWriteStringE(registry.CLASSES_ROOT, subPath, "LegacyDisable", ""); err != nil {
			utils.Logf("[context_menu] 禁用 shell 失败 %s: %v", regPath, err)
			utils.SetLastError(err.Error())
			return false
		}
		return true
	}

	// shellex
	clsid = strings.TrimSpace(clsid)
	if !strings.HasPrefix(clsid, "{") {
		utils.SetLastError("该扩展项缺少有效 CLSID，无法通过 Blocked 列表安全禁用")
		return false
	}
	if enable {
		_ = utils.RegDeleteValueE(registry.LOCAL_MACHINE, shellExtBlockedPath, clsid)
		_ = utils.RegDeleteValueE(registry.CURRENT_USER, shellExtBlockedPath, clsid)
		return true
	}
	if err := utils.RegWriteStringE(registry.LOCAL_MACHINE, shellExtBlockedPath, clsid, "Disabled by WinKit"); err != nil {
		// 回退到 HKCU
		if err2 := utils.RegWriteStringE(registry.CURRENT_USER, shellExtBlockedPath, clsid, "Disabled by WinKit"); err2 != nil {
			utils.Logf("[context_menu] 禁用 shellex 失败 %s: %v", clsid, err2)
			utils.SetLastError(err2.Error())
			return false
		}
	}
	return true
}
