//go:build windows

package services

import (
	"WinKit/utils"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

type BsodRecord struct {
	ID            string   `json:"id"`
	Source        string   `json:"source"` // minidump | eventlog
	FilePath      string   `json:"filePath,omitempty"`
	FileName      string   `json:"fileName,omitempty"`
	FileSize      string   `json:"fileSize,omitempty"`
	Timestamp     string   `json:"timestamp"`
	BugCheckCode  string   `json:"bugCheckCode"`
	BugCheckName  string   `json:"bugCheckName"`
	FaultModule   string   `json:"faultModule"`
	Parameters    []string `json:"parameters,omitempty"`
	LoadedDrivers []string `json:"loadedDrivers,omitempty"`
	RawMessage    string   `json:"rawMessage,omitempty"`
}

var bugCheckNames = map[uint32]string{
	0x0000000A: "IRQL_NOT_LESS_OR_EQUAL",
	0x0000001A: "MEMORY_MANAGEMENT",
	0x0000001E: "KMODE_EXCEPTION_NOT_HANDLED",
	0x00000024: "NTFS_FILE_SYSTEM",
	0x0000003B: "SYSTEM_SERVICE_EXCEPTION",
	0x00000050: "PAGE_FAULT_IN_NONPAGED_AREA",
	0x0000007A: "KERNEL_DATA_INPAGE_ERROR",
	0x0000007E: "SYSTEM_THREAD_EXCEPTION_NOT_HANDLED",
	0x0000007F: "UNEXPECTED_KERNEL_MODE_TRAP",
	0x0000009F: "DRIVER_POWER_STATE_FAILURE",
	0x000000D1: "DRIVER_IRQL_NOT_LESS_OR_EQUAL",
	0x000000EF: "CRITICAL_PROCESS_DIED",
	0x000000F4: "CRITICAL_OBJECT_TERMINATION",
	0x00000109: "CRITICAL_STRUCTURE_CORRUPTION",
	0x00000116: "VIDEO_TDR_FAILURE",
	0x00000119: "VIDEO_SCHEDULER_INTERNAL_ERROR",
	0x00000124: "WHEA_UNCORRECTABLE_ERROR",
	0x00000133: "DPC_WATCHDOG_VIOLATION",
	0x00000139: "KERNEL_SECURITY_CHECK_FAILURE",
	0x00000154: "UNEXPECTED_STORE_EXCEPTION",
	0x0000019C: "WIN32K_POWER_WATCHDOG_TIMEOUT",
	0xC000021A: "WINLOGON_FATAL_ERROR",
}

func formatBytes(sz int64) string {
	if sz < 1024 {
		return fmt.Sprintf("%d B", sz)
	}
	if sz < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(sz)/1024)
	}
	return fmt.Sprintf("%.2f MB", float64(sz)/(1024*1024))
}

func readMinidumpString(f *os.File, rva uint32) string {
	if rva == 0 {
		return ""
	}
	var byteLen uint32
	if _, err := f.Seek(int64(rva), io.SeekStart); err != nil {
		return ""
	}
	if err := binary.Read(f, binary.LittleEndian, &byteLen); err != nil || byteLen == 0 || byteLen > 1024 {
		return ""
	}
	buf := make([]byte, byteLen)
	if _, err := io.ReadFull(f, buf); err != nil {
		return ""
	}
	u16 := make([]uint16, len(buf)/2)
	for i := range u16 {
		u16[i] = binary.LittleEndian.Uint16(buf[i*2:])
	}
	return strings.TrimRight(string(utf16.Decode(u16)), "\x00")
}

func parseMinidumpFile(path string, info os.FileInfo) (BsodRecord, bool) {
	f, err := os.Open(path)
	if err != nil {
		return BsodRecord{}, false
	}
	defer f.Close()

	// MINIDUMP_HEADER: Signature(4) Version(4) NumberOfStreams(4) StreamDirectoryRva(4) CheckSum(4) TimeDateStamp(4) Flags(8)
	var header struct {
		Signature          uint32
		Version            uint32
		NumberOfStreams    uint32
		StreamDirectoryRva uint32
		CheckSum           uint32
		TimeDateStamp      uint32
		Flags              uint64
	}
	if err := binary.Read(f, binary.LittleEndian, &header); err != nil {
		return BsodRecord{}, false
	}
	if header.Signature != 0x504D444D { // "MDMP"
		return BsodRecord{}, false
	}

	ts := time.Unix(int64(header.TimeDateStamp), 0).Local().Format("2006-01-02 15:04:05")
	if header.TimeDateStamp == 0 {
		ts = info.ModTime().Local().Format("2006-01-02 15:04:05")
	}

	rec := BsodRecord{
		ID:        info.Name(),
		Source:    "minidump",
		FilePath:  path,
		FileName:  info.Name(),
		FileSize:  formatBytes(info.Size()),
		Timestamp: ts,
	}

	if header.NumberOfStreams > 64 {
		header.NumberOfStreams = 64
	}
	if _, err := f.Seek(int64(header.StreamDirectoryRva), io.SeekStart); err != nil {
		return rec, true
	}

	type dirEntry struct {
		StreamType uint32
		DataSize   uint32
		Rva        uint32
	}
	dirs := make([]dirEntry, header.NumberOfStreams)
	if err := binary.Read(f, binary.LittleEndian, &dirs); err != nil {
		return rec, true
	}

	var excRva, modRva uint32
	for _, d := range dirs {
		switch d.StreamType {
		case 6: // ExceptionStream
			excRva = d.Rva
		case 4: // ModuleListStream
			modRva = d.Rva
		}
	}

	var excAddr uint64
	if excRva != 0 {
		// MINIDUMP_EXCEPTION_STREAM: ThreadId(4) __alignment(4) + MINIDUMP_EXCEPTION
		if _, err := f.Seek(int64(excRva)+8, io.SeekStart); err == nil {
			var exc struct {
				ExceptionCode        uint32
				ExceptionFlags       uint32
				ExceptionRecord      uint64
				ExceptionAddress     uint64
				NumberParameters     uint32
				UnusedAlignment      uint32
				ExceptionInformation [15]uint64
			}
			if err := binary.Read(f, binary.LittleEndian, &exc); err == nil {
				excAddr = exc.ExceptionAddress
				rec.BugCheckCode = fmt.Sprintf("0x%08X", exc.ExceptionCode)
				if name, ok := bugCheckNames[exc.ExceptionCode]; ok {
					rec.BugCheckName = name
				}
				n := int(exc.NumberParameters)
				if n > 4 {
					n = 4
				}
				for i := 0; i < n; i++ {
					rec.Parameters = append(rec.Parameters, fmt.Sprintf("0x%X", exc.ExceptionInformation[i]))
				}
			}
		}
	}

	if modRva != 0 {
		if _, err := f.Seek(int64(modRva), io.SeekStart); err == nil {
			var numMods uint32
			if err := binary.Read(f, binary.LittleEndian, &numMods); err == nil && numMods > 0 && numMods < 1024 {
				// MINIDUMP_MODULE 结构体固定 108 字节
				const modSize = 108
				type modRange struct {
					base uint64
					end  uint64
					name string
				}
				var mods []modRange
				for i := uint32(0); i < numMods; i++ {
					off := int64(modRva) + 4 + int64(i)*modSize
					if _, err := f.Seek(off, io.SeekStart); err != nil {
						break
					}
					var base uint64
					var size uint32
					var skip1 uint32
					var skip2 uint32
					var nameRva uint32
					_ = binary.Read(f, binary.LittleEndian, &base)
					_ = binary.Read(f, binary.LittleEndian, &size)
					_ = binary.Read(f, binary.LittleEndian, &skip1)
					_ = binary.Read(f, binary.LittleEndian, &skip2)
					_ = binary.Read(f, binary.LittleEndian, &nameRva)
					mods = append(mods, modRange{base: base, end: base + uint64(size), name: ""})
					_ = nameRva
				}
				// 第二遍读取模块名（避免 Seek 破坏循环顺序）
				for i := range mods {
					off := int64(modRva) + 4 + int64(i)*modSize + 20
					if _, err := f.Seek(off, io.SeekStart); err == nil {
						var nameRva uint32
						if err := binary.Read(f, binary.LittleEndian, &nameRva); err == nil {
							fullName := readMinidumpString(f, nameRva)
							mods[i].name = filepath.Base(fullName)
						}
					}
				}
				for _, m := range mods {
					if m.name == "" {
						continue
					}
					if excAddr != 0 && excAddr >= m.base && excAddr < m.end {
						rec.FaultModule = m.name
					}
					if len(rec.LoadedDrivers) < 12 && strings.HasSuffix(strings.ToLower(m.name), ".sys") {
						rec.LoadedDrivers = append(rec.LoadedDrivers, m.name)
					}
				}
			}
		}
	}

	return rec, true
}

func queryBugCheckEventLogs() []BsodRecord {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
$evts = @(Get-WinEvent -FilterHashtable @{LogName='System'; Id=1001} -MaxEvents 10 | Where-Object { $_.ProviderName -match 'BugCheck|WER-SystemErrorReporting' })
$out = foreach ($e in $evts) {
    $msg = [string]$e.Message
    $code = ''
    if ($msg -match '(0x[0-9a-fA-F]{6,8})') { $code = $Matches[1].ToUpper() }
    [PSCustomObject]@{
        id           = [string]$e.RecordId
        source       = 'eventlog'
        timestamp    = $e.TimeCreated.ToString('yyyy-MM-dd HH:mm:ss')
        bugCheckCode = $code
        rawMessage   = $msg.Trim()
    }
}
if ($null -eq $out) { '[]' } else { @($out) | ConvertTo-Json -Depth 3 -Compress }
`
	out := runPSOutput(ps, 10*time.Second)
	if out == "" {
		return nil
	}
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]"
	}
	var list []BsodRecord
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil
	}
	return list
}

// AnalyzeBsodLogs 扫描 C:\Windows\Minidump\*.dmp 并解析关键蓝屏信息，无 dmp 时回退读取事件日志 BugCheck 1001
func AnalyzeBsodLogs() string {
	winDir := os.Getenv("SystemRoot")
	if winDir == "" {
		winDir = `C:\Windows`
	}
	dumpDir := filepath.Join(winDir, "Minidump")
	entries, err := os.ReadDir(dumpDir)
	var records []BsodRecord

	if err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".dmp") {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			fullPath := filepath.Join(dumpDir, e.Name())
			if rec, ok := parseMinidumpFile(fullPath, info); ok {
				records = append(records, rec)
			}
		}
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Timestamp > records[j].Timestamp
	})
	if len(records) > 20 {
		records = records[:20]
	}

	if len(records) == 0 {
		records = queryBugCheckEventLogs()
	}
	if records == nil {
		records = []BsodRecord{}
	}

	b, err := json.Marshal(records)
	if err != nil {
		utils.Logf("[bsod] 序列化失败: %v", err)
		return "[]"
	}
	return string(b)
}
