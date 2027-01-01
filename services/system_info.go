//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

type systemInfo struct {
	OS            string `json:"os"`
	Build         string `json:"build"`
	CPU           string `json:"cpu"`
	GPU           string `json:"gpu"`
	RAM           string `json:"ram"`
	UptimeSeconds uint64 `json:"uptimeSeconds"`
	SecureBoot    string `json:"secureBoot"` // on | off | unsupported
	TpmVersion    string `json:"tpmVersion"` // "2.0" | "1.2" | ""
	IPv4          string `json:"ipv4"`
	IPv6          string `json:"ipv6"`
}

type memoryStatusEx struct {
	dwLength           uint32
	dwMemoryLoad       uint32
	ullTotalPhys       uint64
	ullAvailPhys       uint64
	ullTotalPageFile   uint64
	ullAvailPageFile   uint64
	ullTotalVirtual    uint64
	ullAvailVirtual    uint64
	ullExtendedVirtual uint64
}

type tpmDeviceInfo struct {
	structVersion    uint32
	tpmVersion       uint32
	tpmInterfaceType uint32
	tpmImpRevision   uint32
}

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemory  = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetTickCount64 = kernel32.NewProc("GetTickCount64")
	tbsDLL            = syscall.NewLazyDLL("tbs.dll")
	procTbsGetDevInfo = tbsDLL.NewProc("Tbsi_GetDeviceInfo")
)

func GetSystemInfo() string {
	info := systemInfo{
		OS:            getOS(),
		Build:         getBuild(),
		CPU:           getCPU(),
		GPU:           getGPU(),
		RAM:           getRAM(),
		UptimeSeconds: getUptimeSeconds(),
		SecureBoot:    getSecureBootStatus(),
		TpmVersion:    getTpmVersion(),
		IPv4:          getIPv4(),
		IPv6:          getIPv6(),
	}
	result, err := json.Marshal(info)
	if err != nil {
		return "{}"
	}
	return string(result)
}

func getOS() string {
	name, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "ProductName")
	ver, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "DisplayVersion")
	build, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "CurrentBuild")

	// Windows 11 开始 build >= 22000，但 ProductName 依然写 "Windows 10"
	if n, err := strconv.Atoi(build); err == nil && n >= 22000 {
		name = strings.Replace(name, "Windows 10", "Windows 11", 1)
	}

	if name != "" && ver != "" {
		return name + " " + ver
	}
	return name
}

func getBuild() string {
	b, _, _ := utils.RegReadString(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "CurrentBuild")
	ubr, _ := utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "UBR")
	if ubr > 0 {
		return fmt.Sprintf("%s.%d", b, ubr)
	}
	return b
}

func getCPU() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	name, _, _ := k.GetStringValue("ProcessorNameString")
	return strings.TrimSpace(name)
}

func getGPU() string {
	const classPath = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return ""
	}
	defer k.Close()

	subKeys, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return ""
	}
	seen := make(map[string]bool)
	var realGpus, fallbackGpus []string
	for _, sub := range subKeys {
		if len(sub) != 4 {
			continue
		}
		desc, _, err := utils.RegReadString(registry.LOCAL_MACHINE, classPath+`\`+sub, "DriverDesc")
		desc = strings.TrimSpace(desc)
		if err != nil || desc == "" || seen[desc] {
			continue
		}
		seen[desc] = true
		low := strings.ToLower(desc)
		if strings.Contains(low, "microsoft basic") || strings.Contains(low, "virtual") || strings.Contains(low, "oray") || strings.Contains(low, "parsec") {
			fallbackGpus = append(fallbackGpus, desc)
		} else {
			realGpus = append(realGpus, desc)
		}
	}
	if len(realGpus) > 0 {
		return strings.Join(realGpus, " / ")
	}
	return strings.Join(fallbackGpus, " / ")
}

func getRAM() string {
	var state memoryStatusEx
	state.dwLength = uint32(unsafe.Sizeof(state))
	ret, _, _ := procGlobalMemory.Call(uintptr(unsafe.Pointer(&state)))
	if ret != 0 {
		gb := float64(state.ullTotalPhys) / (1024 * 1024 * 1024)
		return fmt.Sprintf("%.0f GB", math.Ceil(gb))
	}
	return ""
}

func getUptimeSeconds() uint64 {
	r1, _, _ := procGetTickCount64.Call()
	return uint64(r1) / 1000
}

func getSecureBootStatus() string {
	v, err := utils.RegReadDWord(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled")
	if err != nil {
		return "unsupported"
	}
	if v == 1 {
		return "on"
	}
	return "off"
}

func getTpmVersion() string {
	if err := tbsDLL.Load(); err == nil {
		var dev tpmDeviceInfo
		ret, _, _ := procTbsGetDevInfo.Call(
			uintptr(unsafe.Sizeof(dev)),
			uintptr(unsafe.Pointer(&dev)),
		)
		if ret == 0 {
			switch dev.tpmVersion {
			case 2:
				return "2.0"
			case 1:
				return "1.2"
			}
		}
	}
	return ""
}

func getIPv4() string {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		if ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return ""
}

func getIPv6() string {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		if ipv6 := ipnet.IP.To16(); ipv6 != nil && ipnet.IP.To4() == nil {
			return ipv6.String()
		}
	}
	return ""
}
