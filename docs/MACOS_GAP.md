# macOS 平台适配现状与缺失功能清单（0.1.9）

> **适用分支**：`feat/macos-0.1.9` · **基线版本**：MyTieZ `0.1.9` · **Framework**：`github.com/egoist/mygo v0.11.1`

本文档记录 `0.1.9` 版本在 macOS（`darwin`）上的已适配能力、当前已拦截的平台不兼容功能，以及仍处于跨平台空实现桩（`*_other.go`）状态的底层能力，作为后续阶段迭代的跟踪清单。

---

## 一、第一阶段策略

- **保留完整 UI，不隐藏设置项**：避免跨平台条件隐藏造成设置布局分叉。
- **不支持功能入口直接拦截**：由 [platform.go](../internal/app/platform.go) 统一控制能力开关；在 macOS 上触发不支持的操作时，保持原配置状态、不持久化，并通过原生 Toast 提示 `locales.StatusFeatureUnsupported()`（「当前平台暂不支持此功能」）。
- **优先保障基础链路可用**：先跑通后台驻留、热键唤起、剪贴板监听与来源识别、辅助功能授权及 `Cmd+V` 自动粘贴。

---

## 二、当前已拦截的不支持功能（5 项）

以下功能均为 Windows 专有机制，当前在 macOS 上保留界面展示并在触发入口拦截：

| 功能 | 能力开关 | 拦截位置 | 当前行为 | 后续方向 |
| :--- | :--- | :--- | :--- | :--- |
| **以管理员身份重启** | `supportsRestartAdmin()` | [settings_groups.go](../internal/app/settings_groups.go) `restartAsAdmin` | 点击直接拦截并提示 | macOS 无需 UAC 提权重启，长期保持拦截 |
| **管理员模式开机自启** | `sys.ElevatedAutoStartSupported()` | [autostart.go](../internal/app/autostart.go) `setAutoStartMode("admin")` | 「关闭 / 标准」正常生效；点击「管理员」拦截并提示 | macOS 无此模式，长期保持拦截 |
| **贴边自动隐藏（EdgeDocking）** | `supportsEdgeDocking()` | [app.go](../internal/app/app.go)、[settings_groups.go](../internal/app/settings_groups.go) | 启动跳过 `syncEdgeDocking`；切换开关回弹并提示 | 暂不计划支持；若后续需支持需补全局鼠标按键监听 |
| **接管 Win+V（OverrideWinV）** | `supportsWinVOverride()` | [tray.go](../internal/app/tray.go)、[app.go](../internal/app/app.go)、[settings_groups.go](../internal/app/settings_groups.go) | 启动不注册覆盖钩子；切换开关回弹并提示 | Windows Shell 专用，长期保持拦截 |
| **粘贴方式切换（PasteMethod）** | `supportsPasteMethodChoice()` | [settings_groups.go](../internal/app/settings_groups.go) `setPasteMethod` | macOS 默认 `ctrl_v`（底层映射 `Cmd+V`）；切换 `auto` / `shift_insert` / `game_mode` 时拦截并提示 | 待后续评估是否提供 macOS 专用选项（如纯文本粘贴 / 逐字输入） |

---

## 三、底层仍为兜底桩 / 待增强的能力

### 1. `internal/sys/` 平台模块状态

| 模块 | macOS 当前实现 | 缺失点 / 影响 |
| :--- | :--- | :--- |
| [paste_darwin.go](../internal/sys/paste_darwin.go) | 通过 CoreGraphics `CGEvent` 发送 `Cmd+V`，并在未授权辅助功能时触发系统弹窗与 Toast 提示 | `method` 参数未区分 `auto` / `game_mode`，`CancelGameModePaste()` 为空操作 |
| [foreground_darwin.go](../internal/sys/foreground_darwin.go) | `TrackForegroundWindow` / `RestoreForegroundWindow` 通过 `NSRunningApplication` 记录并恢复前台 App | `StartForegroundWatcher()` 为空桩，仅在呼出面板时采样一次前台应用；`IsLeftMouseButtonDown()` 固定返回 `false` |
| [source_darwin.go](../internal/sys/source_darwin.go) | 通过前台应用 PID/名称/Bundle 路径识别剪贴板来源 | 仅依赖当前前台应用，极端并发切换下可能存在归属偏差 |
| [clipboard_other.go](../internal/sys/clipboard_other.go) | `WriteClipboardImageFile` 返回 `ErrClipboardUnsupported`，`ClipboardSequenceNumber()` 返回 `0` | 大图写入回退至 `mygo.Clipboard.Write`，无文件直写优化与 OS 序列号去重 |
| [noactivate_darwin.go](../internal/sys/noactivate_darwin.go) | 通过 `setBecomesKeyOnlyIfNeeded:` 与 `NSEvent` 全局鼠标监听实现 macOS 无焦点模式与外部点击自动收起 | 尚未接入无焦点键盘路由（`keyrouter_other.go` 为空桩）；点击搜索/输入框时自动回退为面板接管键盘输入 |
| `memory_other.go`、`window_paint_other.go`、`keyrouter_other.go`、`globalhotkey_other.go`、`admin_other.go` | 跨平台空实现桩 | 无工作集修剪与 `DWMWA_CLOAK` 同步重绘（依赖 `mygo` 原生窗口生命周期） |

### 2. 已完成的 macOS 基础适配

- **后台驻留与托盘**：`mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)`、`OnWindowAllClosed` 保活、`LSUIElement: true`（[mygo.json](../mygo.json)）、标准开机自启（`mygo.App.SetOpenAtLogin`）。
- **热键与修饰键**：默认热键 `Cmd+Shift+V`（[settings.go](../internal/store/settings.go)）、修饰键展示 `Cmd`（[hotkey.go](../internal/app/hotkey.go)）。
- **无焦点模式与浮层置顶**：[noactivate_darwin.go](../internal/sys/noactivate_darwin.go) 实现无焦点 `NSPanel` 点击不抢 Key Window 与外部点击自动收起；[platform.go](../internal/app/platform.go) 保持面板处于浮层置顶级别避免被其他应用遮挡。
- **数据目录、字体与外部打开**：默认数据目录优先 `os.UserConfigDir()`（[store.go](../internal/store/store.go)）；非 Windows 下不硬编码 `Microsoft YaHei UI`（[presets.go](../internal/theme/presets.go)、[font_picker.go](../internal/app/font_picker.go)）；外部程序通过 `open -a` 启动并默认定位 `/Applications`（[open.go](../internal/app/open.go)）。

### 3. 待实机验证与工程化缺口

- **0.1.9 通用 UI/交互实机验收**：窗口透明/毛玻璃（`Vibrancy`）、图片贴图（Sticker）、宽屏双栏预览、原生拖出、外部编辑 `WatchFiles` 回写、备份导入导出在 macOS 上的实际表现，如发现不兼容项需继续纳入拦截或专项修复。
- **打包、签名与发布**：Windows 下交叉编译 `go tool mygo build -platform darwin/amd64` 会跳过 `.dmg` 镜像制作与更新包签名；正式分发需补充 macOS Runner / 本机签名与公证流程（见 [.github/workflows/release.yml](../.github/workflows/release.yml)）。
