//go:build windows

package services

import (
	"WinKit/utils"
	"bytes"
	"compress/zlib"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

var (
	pendingWinkitMu   sync.Mutex
	pendingWinkitPath string
)

// SetPendingWinkitFile 记录命令行启动时传入的 .winkit 文件路径
func SetPendingWinkitFile(path string) {
	pendingWinkitMu.Lock()
	pendingWinkitPath = path
	pendingWinkitMu.Unlock()
}

// TakePendingWinkitFile 取出并解码命令行启动待执行的 .winkit 文件内容（JSON 字符串）
func TakePendingWinkitFile() string {
	pendingWinkitMu.Lock()
	p := pendingWinkitPath
	pendingWinkitPath = ""
	pendingWinkitMu.Unlock()
	if p == "" {
		return ""
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		utils.Logf("[winkit-file] 读取文件失败 %s: %v", p, err)
		return ""
	}
	decoded, err := DecodeWinkitBytes(raw)
	if err != nil {
		utils.Logf("[winkit-file] 解码文件失败 %s: %v", p, err)
		return ""
	}
	return decoded
}

// ReadAndDecodeWinkitFile 从磁盘路径读取并解码 .winkit 文件
func ReadAndDecodeWinkitFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return DecodeWinkitBytes(raw)
}

//go:embed presets/*.winkit
var builtinPresetsFS embed.FS

// LoadBuiltinPreset 读取内嵌的 .winkit 预设文件并解码为 JSON
func LoadBuiltinPreset(id string) string {
	switch id {
	case "win10-feel", "competitive-gaming", "extreme-privacy":
		raw, err := builtinPresetsFS.ReadFile("presets/" + id + ".winkit")
		if err != nil {
			return ""
		}
		decoded, err := DecodeWinkitBytes(raw)
		if err != nil {
			return ""
		}
		return decoded
	default:
		return ""
	}
}

const (
	winkitMagic     = "WNKT"
	winkitFormatVer = byte(1)
)

// EncodeWinkitBytes 将任务编排 JSON 封装为 WinKit 专属二进制格式（WNKT + 0x01 + zlib）
func EncodeWinkitBytes(jsonPayload string) []byte {
	var buf bytes.Buffer
	buf.WriteString(winkitMagic)
	buf.WriteByte(winkitFormatVer)

	zw := zlib.NewWriter(&buf)
	_, _ = zw.Write([]byte(jsonPayload))
	_ = zw.Close()

	return buf.Bytes()
}

// EncodeWinkitData 将任务编排 JSON 封装为 WinKit 专属二进制格式并返回 Base64
func EncodeWinkitData(jsonPayload string) string {
	return base64.StdEncoding.EncodeToString(EncodeWinkitBytes(jsonPayload))
}

// DecodeWinkitBytes 严格校验 WNKT 魔数头并解压还原为 JSON 字符串
func DecodeWinkitBytes(raw []byte) (string, error) {
	if len(raw) < 6 || string(raw[:4]) != winkitMagic {
		return "", errors.New("非法的 .winkit 文件格式")
	}
	if raw[4] != winkitFormatVer {
		return "", fmt.Errorf("不支持的 .winkit 版本: %d", raw[4])
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw[5:]))
	if err != nil {
		return "", err
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// DecodeWinkitBase64 前端上传 .winkit 文件字节（Base64）后解码
func DecodeWinkitBase64(b64 string) string {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ""
	}
	decoded, err := DecodeWinkitBytes(raw)
	if err != nil {
		return ""
	}
	return decoded
}
