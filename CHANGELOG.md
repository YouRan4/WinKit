# Changelog

---

## v2.1.2

### 修复与优化
- **补全全局设置搜索索引**：保持「命令面板 + 全局设置搜索」结合，补齐 v2.0–v2.1 新增的全部设置项（含 UCPD、Copilot、HAGS、粘滞键、任务栏优化等），并移除已下线的旧 DNS 搜索项

---

## v2.1.1

### 优化与修复
- **UCPD 开关状态改为实时运行态**：[`GetUcpdStatus`] 通过 Windows SCM 查询 `UCPD` 驱动当前是否处于运行状态（运行即为开、未运行即为关），切换后弹窗提示需重启生效，并精简说明文案、解耦 Windows 小组件提示
- **精简任务栏按钮恢复完整搜索框**：关闭「精简任务栏按钮」时将 `SearchboxTaskbarMode` 恢复为 `2`（完整搜索框）
- **TrustedInstaller PowerShell 异常日志**：`SuperExecuteString` 改为通过临时 `.ps1` 文件（`-File`）配合 `try/catch` 执行，避开 `CreateProcessWithTokenW` 的 1024 字符命令行上限，并将 PowerShell 真实报错写入 `app.log` 与 `LastError`；`SetOldTaskManager` 结束 `Taskmgr.exe` 后增加短暂等待避免文件句柄未释放
- **文档调整**：将英文 README 设为仓库默认 `README.md`，中文 README 调整为 `README_ZH.md`

---

## v2.1.0

### 新增
- **UCPD 注册表保护检测与开关**：在「安全与隐私 → 系统保护」中自动检测 Windows 用户选择保护驱动（`UCPD.sys`），支持一键禁用/恢复 `UCPD` 驱动服务及 `UCPD velocity` 计划任务（需重启生效）
- **UCPD 拦截引导提示**：为受 UCPD 影响的「精简任务栏按钮」和「Windows 小组件」补充说明文案，并在写入被拦截时自动在失败弹窗中引导先禁用 UCPD 并重启

### 修复
- **旧版任务管理器切换失败**：修复 [`SetOldTaskManager`] 在任务管理器处于打开状态或已残留 `Windows.UI.TaskManager.bak` 目录时重命名失败的问题（重命名前自动结束 `Taskmgr.exe` 并清理旧备份目录），同时补充 `LastError` 提示上报

---

## v2.0.1

### 修复
- **禁用粘滞键弹窗立即生效**：改用 Win32 API `SystemParametersInfoW`（`SPI_GETSTICKYKEYS` / `SPI_SETSTICKYKEYS` + `SPIF_UPDATEINIFILE | SPIF_SENDCHANGE`）更新粘滞键快捷键标志位，解决仅写注册表在当前会话不生效及状态判断写死 `Flags == "506"` 的问题
- **补全错误日志与提示上报**：为 `services/extras.go` 中的「精简任务栏按钮」及其他新增开关/工具方法统一接入 `reportErr`，写入失败时同步记录到 `app.log` 并在前端提示具体错误信息；恢复/删除注册表值处改为忽略不存在的键避免误报

---

## v2.0.0

### 品牌与设计重塑
- **项目正式更名为 WinKit**：同步更新 Go 模块、应用标题、构建脚本、CI 工作流及全新透明背景 Google 风格扳手 Logo
- **全面迁移至 Material Design 3**：基于 `@material/web` 重构全部页面与控件，彻底移除 `naive-ui` 依赖并自研原生 M3 弹窗（`MdModal`）与通知（`MdToastContainer`）
- **图标按需内联 SVG**：将全量字体包与 `lucide-vue-next` 替换为按需提取的 Material Symbols Rounded 内联 SVG，前端产物体积大幅缩减约 5.7 MB
- **Material You 动态主题色切换**：首页新增主题色选择器，支持跟随 Windows 系统强调色及谷歌蓝 / 翡翠绿 / 薰衣草紫 / 琥珀橙 4 套配色实时换肤，并与明暗主题联动
- **许可证变更**：更换为 [MIT + NO CLAUDE License (MITNC-1.0)](https://github.com/the-shop/mitnc)

### 新增
- **全局英文命令面板（`Ctrl + K`）**：在原有设置项搜索基础上新增 19 条英文快捷命令（支持 `>` 前缀筛选与多语言描述），一键执行重启资源管理器、刷新 DNS、清理临时文件、打开系统工具及切换主题色
- **安全与隐私**：新增「禁用 Windows Copilot 与 Recall」；新增「关闭 UAC 提权时屏幕变暗」（仅在 UAC 开启时关联显示）；移除安全页冗余的 DNS 卡片
- **性能与游戏**：新增「禁用 UWP 后台应用」「硬件加速 GPU 计划（HAGS）」「清理系统临时文件」「关闭鼠标加速度（Win32 API 立即生效）」「禁用自动睡眠与息屏」「禁用粘滞键弹窗」「开启长路径支持」「禁用后台电源节流（Power Throttling）」；新增「实验性功能：关闭 AMD ULPS」（仅在检测到含 `EnableUlps` 的 AMD 显卡驱动时自动显示）
- **个性化**：新增「禁用开始菜单 Bing 网页搜索」「显示文件扩展名」「显示隐藏的文件和文件夹」「任务栏图标居左对齐」「精简任务栏按钮」「资源管理器默认打开此电脑」「关闭锁屏界面与锁屏广告」「桌面显示此电脑图标」「隐藏资源管理器侧边栏 OneDrive」「禁止静默自动安装推广应用」
- **实用工具**：重构「启动选项」为 2×2 M3 卡片面板，支持实时显示当前 BCD 启动模式、区分「仅应用设置（稍后重启）」与「立即重启」并补充 BitLocker / UEFI 提示；新增「刷新 DNS 缓存」「重置 Winsock 网络栈」「重建图标与缩略图缓存」「开启 UTC 硬件时钟」以及 6 个系统快捷入口（Hosts / 设备管理器 / 系统服务 / 组策略 / 注册表 / 高级系统属性）
- **Windows 更新**：在未暂停更新时关联新增「关闭更新传递优化（P2P 上传）」与「禁止登录状态下强制自动重启」

### 优化与修复
- **Windows Defender 实时保护**：写入组策略后补充调用 `Set-MpPreference` 促使其即时生效；状态检测兼容新版 Win11 自动清理 `DisableAntiSpyware` 的情况；合并 PowerShell 状态查询并增加短时缓存减少开销
- **Appx 应用管理**：过滤底层框架依赖包（`IsFramework`），对核心不可移除组件（`NonRemovable`）禁用卸载按钮；单包仅读取一次 manifest 显著提速；增加加载态显示与搜索时自动展开匹配分组
- **开关交互可靠性**：修复 `<md-switch>` 在后端写入失败时可能停留假状态的问题，并为首次页面状态加载加上防误点禁用保护
- **自动检查更新**：改为仅在应用启动时自动检查一次，切回首页不再重复触发

---

## v1.8.1

### 修复
- **资源管理器重启提示条误报「重启失败」**：提示条把错误状态对象直接当成 i18n 参数传入，Vue 序列化后显示成一串 `__v_isRef` / `_rawValue` 快照，点开关就会看到假报错；现在只在实际失败时显示错误，并真正进入「正在重启」文案

### 变更
- **PowerShell 执行日志可读**：`ExecuteString` / `ExecuteStringTimeout` 不再同时接管 stdout 与 stderr，避免 PowerShell 5.1 把输出转成 CLIXML XML（含进度记录），失败时日志里能看到真实的错误文本

---

## v1.8.0

### 新增
- **全局设置搜索**：标题栏搜索按钮或 `Ctrl+K` 唤起，按名称/描述/页面模糊匹配，跳转对应页面并高亮目标设置项
- **运行日志**：后端操作写入 `%LOCALAPPDATA%\OptiWin\app.log`，超过 1MB 自动滚动并只保留最近 5 份；首页新增「日志 → 打开目录」
- **失败原因可见**：新增 `LastError` 绑定，开关写入失败时提示弹窗带出具体原因（组策略/安全软件拦截等），不再静默失效；更新检查失败也会提示而不是什么都不发生

### 变更
- **资源管理器重启改为手动静默提示**：个性化设置写入后不再自动重启资源管理器，改为底部提示条，确认后才执行；先结束 explorer 进程再等系统拉起 shell，失败时给出可读原因
- **统一开关交互**：新增 `useBackendToggle`，性能/安全/个性化/工具/更新页的开关统一为「执行 → 重读真实状态 → 失败提示」，并在执行中显示 loading
- **应用数据统一到 `%LOCALAPPDATA%\OptiWin`**：WebView2 用户数据（界面语言、跳过版本等 Local Storage）不再落在 `%APPDATA%\<exe名>`，日志也收拢到同一目录根部的 `app.log`；旧位置的数据不迁移，首次启动后语言与跳过版本回到默认
- UI 文案补齐多语言：DNS 信息、Defender 说明、失败提示等原本硬编码的中文全部走 locale

### 修复
- **RestartExplorer 重写**：直接 TerminateProcess 并等待旧 explorer 完全退出后再判断任务栏，不再出现「点了没反应」或误判成功
- **UninstallEdge**：先请求 Edge 窗口正常关闭，再结束残留进程并轮询到全部退出；关闭失败时直接返回原因，不再带着被占用的文件继续删
- **UninstallAppx 精确结束进程**：按清单中的可执行名精确匹配，不再用包名子串误杀无关进程；预置包匹配同样改为精确前缀
- **Game Bar 卸载/恢复**：带超时执行（35 秒）并回读包状态，结果不再恒为成功；失败会如实提示
- **旧版任务管理器切换**：执行后轮询确认改名生效，超时且未生效时反向重命名回滚，避免留下半成品
- **SetSafeBoot**：写入后回读 bcdedit 确认，避免「以为设了实际没设」就重启
- **注册表写入全面改为 `*E` 错误传播**：UAC、VBS、内存完整性、通知模式、更新通道、驱动更新、超级预读、MPO、休眠、快速启动、照片查看器、小组件等，任一写入失败即返回 false，不再写失败也返回成功
- **IFEO**：移除已不存在的条目视为成功；进程黑名单改为大小写不敏感的精确匹配，不再把任意含 `lsass.exe` 子串的名字一并拦掉；遥测开关状态按实际条目推导（全部被劫持才算已禁用）
- 回复「由管理员管理」横幅：恢复防护时一并清除 `DisableAntiSpyware`
- 前端多个页面读取列表时空结果返回 `null` 导致 `.some`/`.filter` 崩溃，统一兜底为空数组
- Edge 卸载/恢复、休眠、电源计划等外部命令执行失败时记录输出，便于排查

### 移除
- 未使用的注册表便捷函数 `RegSetDWord` / `RegSetDWordBool` / `RegWriteString` / `RegDeleteValue`（与 `*E` 版本重复，失败会被吞掉）
- `security.go` 中重复的 IFEO 校验逻辑（统一到 `services/validate.go`）

### 其他
- CI 增加前端类型检查 `vue-tsc --noEmit` 步骤
- 新增 `scripts/gen-search-index.mjs` 生成全局搜索索引

---

## v1.7.1

### 修复
- **UninstallEdge 不再误杀工具箱自身 UI**：移除 `taskkill msedgewebview2.exe`——它是 WebView2 Runtime 进程，工具箱界面同样基于 WebView2，原命令会连同工具箱一起终止；Edge 浏览器本体为 `msedge.exe`，卸载仅需结束该进程

---

## v1.7.0

### 新增
- **Windows Defender 实时保护管理**：禁用后停止实时扫描释放资源（仅改组策略键，不动服务，可完全恢复）；操作前检测篡改防护与实时保护状态，未关闭时弹窗引导前往安全中心
- **Windows 小组件（Widgets）开关**：通过 `Dsh` 组策略键禁用/恢复任务栏小组件按钮与面板
- **Microsoft Edge 安装/恢复**：卸载 Edge 后可通过官方安装器一键重装，同时清除阻止复活策略
- **更新检查多源回退**：官方 GitHub API 失败时自动尝试 ghproxy 系国内镜像，解决中国大陆用户无法访问 GitHub 导致获取不到更新的问题

### 变更
- **许可证从 GPL v3 变更为 MIT**
- **README 新增"设计理念"章节**：确立"安全、可逆、克制"原则——所有修改可恢复、不做破坏性操作、不提供 Defender 完全禁用（避免破坏 WdBoot 导致生物识别失效）
- **HomePage 重构**：移除"基于 revision-tool 二次开发"表述，改为鸣谢列表（灵感来源），许可证展示更新为 MIT
- i18n 清理：移除未使用键，压缩冗余文案

### 修复
- 小组件开关状态检测语义反转（"打开不了也恢复不了"）
- security.go 方法嵌套与冗余注释压缩

---

## v1.6.0

### 移除
- **Windows 安全中心(Defender)禁用功能整体下线**：移除安全模式全自动禁用/恢复方案（`PrepareDefenderDisable` / `PrepareDefenderRestore` / `SafeModeApply`），该功能依赖文件备份且可靠性不足
- 删除 scriptmgr 内嵌脚本包及 disableDefender/restoreDefender PowerShell 脚本
- 清理前端安全中心开关卡片、wailsjs 绑定及对应多语言文案

### 修复
- **RestartExplorer 重写**：采用 Dism++ 同款消息驱动方案（`PostMessage WM_EXITEXPLORER` 优雅退出 → 等待进程结束 → ShellExecute 重启），彻底移除 `taskkill` 调用，避免被安全软件行为拦截
- **UninstallAppx 增强**：增加 `Remove-AppxPackage -AllUsers` 与 `Remove-AppxProvisionedPackage -Online`，系统预装应用可彻底移除且不再随更新恢复
- 个性化设置模块多项修复：Edge 滑动手势状态判断、通知模式降级、快捷方式图标/盾牌常量修正、TaskManager 轮询超时调整
- 注册表 API 增加 `*E` 变体（返回 error），供需要错误传播的场景使用

### 其他
- `build.sh` 改为本地构建脚本，不再纳入版本库管理

---

## v1.5.2

### 修复
- 修复移除快捷方式小箭头开关状态判断错误的问题

---

## v1.5.1

### 改进
- **TrustedInstaller 执行引擎重写**：移除外部 PowerRun.exe 依赖，改用原生 Go 实现，通过 SYSTEM 模拟（`ImpersonateLoggedOnUser`）获取 TI 令牌，全部使用文档化 Win32 API
- **脚本执行架构重构**：`Execute` / `SuperExecute` 改为写入临时文件 + `-File` 模式执行（解决 `-EncodedCommand` 在 TI 进程下命令行截断问题）
- 新增 `ExecuteString` / `SuperExecuteString`：支持 `-EncodedCommand` 模式执行短脚本字符串
- 临时文件安全处理：写入后设置**隐藏 + 只读**属性，执行完毕延迟 1 秒自动清理
- 脚本资源迁移：`ps1/` 目录脚本内嵌至 `scriptmgr/` 模块，通过 `GetScriptBytes` 按需加载
- Game Bar / Task Manager 脚本内联化：短脚本直接写入 Go 代码，消除外部文件依赖
- IFEO 输入校验增强：前端与后端同步验证 exe 名称格式、系统进程黑名单、调试器路径合法性（支持环境变量路径 `%windir%`、禁止 UNC 路径、路径穿越）
- 进程名匹配改为路径验证：`findSystemProcess` + `QueryFullProcessImageName` 防止同名进程欺骗
- `buildCommandLine` 使用 `syscall.EscapeArg` 正确处理命令行引号
- `GetExitCodeProcess` 退出码检查，脚本执行失败时返回明确错误
- 删除 PowerRun.exe 嵌入依赖，减小打包体积
- Vite 构建配置优化：target=chrome120、chunk 分割、cssCodeSplit=false

### 移除
- `ExecuteFile` / `SuperExecuteFile` 方法（功能合并至 `Execute` / `SuperExecute`）
- `utils/scripts.go` 全局脚本变量（替换为 `scriptmgr` 模块）
- `ps1/` 目录嵌入脚本（迁移至 `scriptmgr/scripts/`）
- 启动时临时目录创建/清理逻辑（改为单文件按需创建）

---

## v1.5.0

### 新增
- IFEO 镜像劫持管理：查看、添加、删除 IFEO 条目，支持系统进程黑名单
- APPX 应用管理：查看已安装应用、支持卸载、搜索过滤、用户/系统应用分类
- DNS 切换：一键切换 DNS 服务器，支持 ISP 默认、阿里、腾讯、百度、Google、Cloudflare、Quad9
- 当前 DNS 信息显示：网卡名称、主 DNS、副 DNS
- 系统遥测与推广阻止：一键阻止 Windows 遥测进程

### 移除
- PowerRun.exe 外部依赖（已完全替换为原生 Go 实现）
- DNS over HTTPS (DoH) 功能（已简化为基础 DNS 切换）
- 临时文件写入/删除逻辑（改为 `-EncodedCommand` 不落盘执行）
- 未使用的 i18n 键和前端静态资源

---

## v1.4.1

### 改进
- Game Bar 从开关改为独立的卸载/安装按钮，执行时弹出 WaitModal
- Defender 禁用/恢复重构为 PS1 脚本，减少 Go 冗余代码

---

## v1.4.0

### 新增
- Win11 任务管理器切换（一键恢复 Win10 风格）
- Game Bar 开关（独立于 Xbox）
- 全局图标支持（Lucide 图标库）

### 改进
- 优化了 UI 交互体验
