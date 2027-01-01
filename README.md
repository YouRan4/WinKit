# WinKit

<p align="center">
  <img src="frontend/src/assets/logo.png" width="128" height="128" alt="WinKit Logo">
</p>

<p align="center">
  A lightweight, modern <strong>Material Design 3</strong> Windows 10 / 11 system tuning and management toolkit.
</p>

<p align="center">
  <a href="README_ZH.md">简体中文</a> · <a href="https://github.com/the-shop/mitnc">MITNC-1.0 License</a>
</p>

---

## Highlights

- **Native Material Design 3 UI**: Built with `@material/web` and on-demand inline Material Symbols Rounded SVGs, featuring light/dark mode, **Material You dynamic accent colors** (Windows system accent + 4 presets), and Chinese/English localization.
- **Global Command Palette**: Press `Ctrl + K` to jump to any setting or run English quick commands (e.g. `flush dns`, `restart explorer`, `theme green`) directly.
- **Lightweight Single Binary**: Powered by Go + Wails v2 with direct registry, Win32 API, and native Windows tool integration—no background daemons.

---

## Screenshots

| Home | Security & Privacy |
| :---: | :---: |
| ![Home](docs/home.png) | ![Security](docs/security.png) |

| Performance & Gaming | Personalization |
| :---: | :---: |
| ![Performance](docs/performance.png) | ![Personalization](docs/personalization.png) |

| Utilities | Windows Updates |
| :---: | :---: |
| ![Utilities](docs/utilities.png) | ![Updates](docs/updates.png) |

---

## Features

### 🏠 Home & System Info
- View OS version, build number, CPU, memory, IPv4 / IPv6 (one-click copy), and system proxy status
- Switch UI language (Chinese / English), toggle light/dark mode, open log folder, and check for updates

### 🛡️ Security & Privacy
- **Windows Defender Real-Time Protection**: Policy + `Set-MpPreference` toggle with Tamper Protection check and quick Windows Security jump
- **UAC**: Toggle UAC, plus **Disable UAC Screen Dimming** (shown when UAC is enabled)
- **VBS & Memory Integrity**: Toggle Virtualization-Based Security and Core Isolation
- **Telemetry & Sponsored Process Blocking**: Block common telemetry processes via IFEO
- **Disable Windows Copilot & Recall**: Turn off built-in AI sidebar and Recall analysis via policy
- **IFEO Manager**: Browse, search, add, and remove Image File Execution Options entries

### ⚡ Performance & Gaming
- **Power & Scheduling**: Ultimate Performance plan, CPU C-State toggle, Prevent Auto Sleep & Screen Off, Disable Power Throttling
- **Memory & Storage**: Superfetch / SysMain, Memory Compression, Disable UWP Background Apps, System Temp File Cleanup, Enable Long Paths (`LongPathsEnabled`)
- **Display & Input**: Fullscreen Optimizations, Windowed Game Optimizations, MPO, Hardware-Accelerated GPU Scheduling (HAGS), Shader Cache Cleanup, **Disable Mouse Acceleration** (immediate via Win32 API), Disable Sticky Keys Popup
- **Xbox Game Bar**: Uninstall or reinstall Game Bar
- **Experimental**: Disable AMD ULPS (automatically shown only when an AMD GPU with `EnableUlps` is detected)

### 🎨 Personalization
- **Desktop & Notifications**: Notification modes, legacy balloons, edge swipe, Widgets toggle, **Show This PC on Desktop**, **Disable Lock Screen & Ads**
- **Explorer & Start Menu**: Classic/modern context menu, Task Manager version, Explorer Home & Gallery, **Open Explorer to This PC**, Show File Extensions, Show Hidden Files, **Hide OneDrive in Sidebar**, **Disable Start Menu Bing Web Search**, **Block Silent Sponsored App Installs**
- **Taskbar & Appearance**: Align taskbar left, declutter taskbar (hide search box & task view), remove shortcut arrow / text / UAC shield

### 🔧 Utilities
- **Power Management**: Hibernate and Fast Startup toggles
- **Apps & Runtime**: Classic Windows Photo Viewer, Uninstall/Install Microsoft Edge, WebView2 version & installer
- **Boot Options (2×2 Card Grid)**: Displays current BCD boot mode; supports Safe Mode, Safe Mode with Networking, Normal Boot (choose "Apply Only" or "Apply & Reboot Now"), and Reboot to UEFI BIOS
- **Network & Maintenance**: Flush DNS cache, Reset Winsock catalog, Rebuild Icon & Thumbnail Cache, Use UTC Hardware Clock (dual-boot time sync)
- **System Shortcuts**: Quick launch for Hosts file, Device Manager, Services, Group Policy, Registry Editor, and System Properties

### 🔄 Windows Updates
- Update root certificates and KGL data
- Pause Windows Updates, hide Updates page, toggle driver updates
- Shown when updates are not paused: **Disable Delivery Optimization (P2P Upload)**, **Prevent Auto-Reboot While Logged On**, switch Windows Insider channel

### 📦 Appx App Manager
- Automatically filters framework dependency packages (`IsFramework`) and protects `NonRemovable` core packages
- Grouped into User Apps and System Apps with live search auto-expand and one-click uninstall

---

## Tech Stack

- **Backend**: Go + [Wails v2](https://wails.io/) + `golang.org/x/sys/windows`
- **Frontend**: Vue 3 + TypeScript + Vite + [`@material/web`](https://github.com/material-components/material-web) + Material Symbols Rounded (inline SVG)

---

## Build from Source

### 1. Prerequisites
- **Windows 10 / 11** (with WebView2 Runtime)
- **Git**
- **Go 1.25+**
- **Node.js 20+** (with `npm` / `npx`)
- **Wails CLI v2** (optional, only required for `wails build` or regenerating bindings)

### 2. Clone the Repository
```powershell
git clone https://github.com/YouRan4/WinKit.git
cd WinKit
```

### 3. Install Dependencies
```powershell
# (Optional) Configure Go proxy if needed
# go env -w GOPROXY=https://goproxy.cn,direct

# Download Go modules
go mod download

# Install frontend dependencies
cd frontend
npm install
cd ..
```

### 4. Build Frontend Assets
The Go binary embeds `frontend/dist` via `//go:embed`, so build the frontend first:
```powershell
cd frontend
npx vue-tsc --noEmit -p tsconfig.app.json
npm run build
cd ..
```

### 5. Build `WinKit.exe`

**Option A: Plain `go build` (no Wails CLI required)**
```powershell
New-Item -ItemType Directory -Force -Path build/bin | Out-Null
go build -tags desktop,production -ldflags="-H windowsgui -s -w" -o build/bin/WinKit.exe .
```

**Option B: Using Wails CLI (embeds app icon & manifest automatically)**
```powershell
# Install Wails CLI (first time only)
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Build production executable
wails build
```

The output executable will be at `build/bin/WinKit.exe`.

### Development Commands
```powershell
# Frontend dev server
cd frontend && npm run dev

# Regenerate Wails bindings
wails generate module

# Go build check
go build ./...
```

---

## License

Licensed under the **[MIT + NO CLAUDE License (MITNC-1.0)](https://github.com/the-shop/mitnc)**.
