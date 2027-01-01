# WinKit

<p align="center">
  <img src="frontend/src/assets/logo.png" width="128" height="128" alt="WinKit Logo">
</p>

<p align="center">
  轻量、现代、遵循 <strong>Material Design 3</strong> 规范的 Windows 10 / 11 系统调优与管理工具箱
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="https://github.com/the-shop/mitnc">MITNC-1.0 License</a>
</p>

---

## 核心特性

- **原生 Material Design 3 界面**：基于 `@material/web` 与按需内联 Material Symbols Rounded 矢量图标，支持自动跟随系统明暗主题、**Material You 动态主题色切换**（跟随 Windows 强调色或内置 4 套配色）与中英文双语切换。
- **全局命令面板**：支持 `Ctrl + K` 快速检索并定位设置项，或直接输入英文快捷命令（如 `flush dns`、`restart explorer`、`theme green`）一键执行。
- **轻量单文件运行**：基于 Go + Wails v2 构建，直接调用系统注册表、Win32 API 与原生命令行工具，无后台常驻服务。

---

## 界面预览

| 主页 | 安全与隐私 |
| :---: | :---: |
| ![主页](docs/主页.png) | ![安全](docs/安全.png) |

| 性能与游戏 | 个性化 |
| :---: | :---: |
| ![性能](docs/性能.png) | ![个性化](docs/个性化.png) |

| 实用工具 | Windows 更新 |
| :---: | :---: |
| ![实用工具](docs/实用工具.png) | ![更新](docs/更新.png) |

---

## 功能一览

### 🏠 主页与系统概览
- 查看操作系统版本、内部版本号、CPU、内存、IPv4 / IPv6（一键复制）与系统代理状态
- 界面语言切换（中文 / English）、明暗主题切换、一键打开日志目录与自动检查更新

### 🛡️ 安全与隐私
- **Windows Defender 实时保护控制**：基于组策略与 `Set-MpPreference` 安全禁用/恢复，内置篡改防护检测与安全中心快捷跳转
- **UAC（用户账户控制）**：开关 UAC，并在 UAC 开启时支持**关闭提权屏幕变暗**（保留安全提示但避免黑屏闪烁）
- **VBS 与内存完整性（内核隔离）**：一键开关基于虚拟化的安全与内存完整性
- **系统遥测与推广拦截**：通过 IFEO 阻止常见遥测与推广进程
- **禁用 Windows Copilot 与 Recall**：通过系统策略关闭内置 AI 侧边栏与快照分析
- **IFEO 镜像劫持管理**：可视化查看、搜索、添加与删除 IFEO 劫持条目

### ⚡ 性能与游戏
- **电源与调度**：卓越性能电源计划、CPU C-State 节能开关、禁用自动睡眠与息屏、禁用后台电源节流（Power Throttling）
- **内存与存储**：Superfetch / SysMain、内存压缩、禁用 UWP 后台应用、一键清理系统临时文件、开启长路径支持（`LongPathsEnabled`）
- **显示与操控**：全屏优化、窗口化游戏优化、MPO（多平面叠加）、硬件加速 GPU 计划（HAGS）、清理着色器缓存、**关闭鼠标加速度**（Win32 API 立即生效）、禁用粘滞键弹窗
- **Xbox Game Bar**：支持卸载与重新安装
- **实验性功能**：关闭 AMD ULPS（仅在检测到 AMD 显卡驱动包含 `EnableUlps` 时自动显示）

### 🎨 个性化
- **桌面与通知**：系统通知模式切换、经典气泡通知、屏幕边缘滑动手势、禁用小组件、**桌面显示「此电脑」图标**、**关闭锁屏界面与锁屏广告**
- **资源管理器与开始菜单**：Windows 11 新版/经典右键菜单、新版/旧版任务管理器、主页与图库开关、**默认打开「此电脑」**、显示文件扩展名、显示隐藏文件、**隐藏侧边栏 OneDrive**、**禁用开始菜单 Bing 网页搜索**、**禁止静默自动安装推广应用**
- **任务栏与外观**：任务栏图标居左对齐、精简任务栏按钮（隐藏搜索框与任务视图）、去除快捷方式箭头 / 文字 / UAC 盾牌图标

### 🔧 实用工具
- **电源管理**：休眠开关、快速启动开关
- **应用组件**：启用经典 Windows 照片查看器、卸载/安装 Microsoft Edge、查看并安装/升级 WebView2
- **启动选项（2×2 卡片面板）**：实时显示当前 BCD 启动模式，支持安全模式、网络安全模式、正常启动模式（可选「仅应用设置」或「立即重启」）、一键重启进入 UEFI BIOS
- **网络与系统维护**：刷新 DNS 缓存、重置 Winsock 网络栈、重建图标与缩略图缓存、开启 UTC 硬件时钟（双系统时间同步）
- **系统快捷入口**：一键打开 Hosts 文件、设备管理器、系统服务、本地组策略、注册表编辑器、高级系统属性

### 🔄 Windows 更新
- 一键更新根证书与 KGL 游戏列表数据
- 暂停 Windows 更新、隐藏设置中的更新页面、控制驱动程序更新
- 未暂停更新时支持：**关闭更新传递优化（P2P 上传）**、**禁止登录状态下强制自动重启**、切换 Windows Insider 更新通道

### 📦 Appx 应用管理
- 自动过滤底层框架依赖包（`IsFramework`），保护系统核心不可移除组件（`NonRemovable`）
- 按「用户应用」与「系统应用」分组展示，支持关键词实时搜索自动展开与一键卸载

---

## 技术栈

- **后端**：Go + [Wails v2](https://wails.io/) + `golang.org/x/sys/windows`
- **前端**：Vue 3 + TypeScript + Vite + [`@material/web`](https://github.com/material-components/material-web) + Material Symbols Rounded（按需内联 SVG）

---

## 从源码部署与编译

### 1. 环境要求
- **Windows 10 / 11**（已安装系统自带的 WebView2 Runtime）
- **Git**
- **Go 1.25+**
- **Node.js 20+**（含 `npm` / `npx`）
- **Wails CLI v2**（可选，仅在需要重新生成绑定或使用 `wails build` 时需要）

### 2. 拉取源码
```powershell
git clone https://github.com/YouRan4/WinKit.git
cd WinKit
```

### 3. 初始化依赖
```powershell
# （可选，国内网络建议配置 Go 代理）
go env -w GOPROXY=https://goproxy.cn,direct

# 下载 Go 模块依赖
go mod download

# 安装前端依赖
cd frontend
npm install
cd ..
```

### 4. 编译前端资源
Go 后端通过 `//go:embed all:frontend/dist` 嵌入前端产物，编译 `WinKit.exe` 前必须先构建前端：
```powershell
cd frontend
npx vue-tsc --noEmit -p tsconfig.app.json
npm run build
cd ..
```

### 5. 编译出 WinKit.exe

**方式一：直接使用 `go build`（无需安装 Wails CLI）**
```powershell
New-Item -ItemType Directory -Force -Path build/bin | Out-Null
go build -tags desktop,production -ldflags="-H windowsgui -s -w" -o build/bin/WinKit.exe .
```

**方式二：使用 Wails CLI（自动嵌入图标与清单）**
```powershell
# 安装 Wails CLI（仅首次需要）
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 完整打包
wails build
```

编译完成后，可执行文件位于 `build/bin/WinKit.exe`，直接双击运行即可（建议以管理员身份运行以使用全部系统调优功能）。

### 日常开发常用命令
```powershell
# 前端本地开发预览
cd frontend && npm run dev

# 重新生成 Wails 前后端绑定
wails generate module

# Go 编译检查
go build ./...
```

---

## 许可证

本项目基于 **[MIT + NO CLAUDE License (MITNC-1.0)](https://github.com/the-shop/mitnc)** 开源。
