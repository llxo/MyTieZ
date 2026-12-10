# MyTieZ

简体中文 | [English](./README_EN.md)

基于 Go 与原生 UI 框架 [MyGo](https://github.com/egoist/mygo) 编写的轻量级桌面剪贴板管理工具，界面设计与核心交互参考自 [tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard)。

## 下载安装

- **Windows 安装包（x64，v0.2.0）**：[mytiez-setup-0.2.0-amd64.exe](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-setup-0.2.0-amd64.exe)
- **Windows 便携版（x64，v0.2.0）**：[mytiez-portable-0.2.0-amd64.zip](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-portable-0.2.0-amd64.zip)
- **macOS 安装包（arm64，v0.2.0）**：[mytiez-0.2.0-arm64.dmg](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-0.2.0-arm64.dmg)
- **全部版本**：[GitHub Releases](https://github.com/llxo/MyTieZ/releases/latest)

## 界面预览

<table>
  <tr>
    <th width="25%">主面板（浅色）</th>
    <th width="25%">主面板（深色）</th>
    <th width="25%">分类筛选</th>
    <th width="25%">界面设置</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/main-light.webp" alt="主面板浅色" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/main-dark.webp" alt="主面板深色" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/filter-images.webp" alt="分类筛选" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/settings.webp" alt="界面设置" width="200" /></td>
  </tr>
</table>

<details>
<summary>更多界面：宽屏双栏、多选顺序粘贴与宽屏设置</summary>
<br />
<table>
  <tr>
    <th width="50%">宽屏双栏预览（浅色）</th>
    <th width="50%">宽屏双栏预览（深色）</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/wide-preview-light.webp" alt="宽屏双栏预览浅色" width="420" /></td>
    <td align="center"><img src="./docs/screenshots/wide-preview-dark.webp" alt="宽屏双栏预览深色" width="420" /></td>
  </tr>
</table>
<table>
  <tr>
    <th width="34%">多选与顺序粘贴</th>
    <th width="66%">宽屏设置导航</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/multi-select-zoom.webp" alt="多选与顺序粘贴" width="240" /></td>
    <td align="center"><img src="./docs/screenshots/wide-settings.webp" alt="宽屏设置导航" width="460" /></td>
  </tr>
</table>
</details>

## 功能介绍

### 剪贴板采集与检索
- **全格式自动记录**：支持文本、富文本（HTML）、链接、代码、图片与文件列表，自动识别并展示来源应用图标与进程名，支持自动去重与保留上限设置（200 / 500 / 1000 / 不限）。
- **分类、排序与标签**：提供 6 种类型筛选、4 种排序方式（最近活动 / 首次复制 / 最近使用 / 使用次数）、记录置顶，以及自定义 `#标签` 管理与筛选。
- **拼音与无焦点检索**：支持关键字实时搜索与中文拼音匹配；在「不抢焦点」模式下也可直接键入搜索词并使用方向键切换和粘贴记录。

### 快捷呼出与粘贴工作流
- **灵活呼出与窗口控制**：支持接管系统 `Win+V` 或录制自定义全局快捷键，支持跟随鼠标位置呼出、贴边自动收纳、失焦隐藏、固定窗口与不抢焦点模式。
- **多样化粘贴方式**：支持数字键快捷粘贴（`Alt+1~9` 等）、全局纯文本去格式粘贴快捷键，以及多种粘贴方案（自动按目标应用适配 / `Shift+Insert` / `Ctrl+V` / 游戏模式逐字输入）。
- **多选与顺序粘贴队列**：可多选记录执行合并复制、批量删除或启动顺序粘贴队列；开启「顺序粘贴模式」后，新复制内容也会自动排队，按快捷键逐条输出。
- **拖拽与内容编辑**：支持将图片、文件、文本、链接直接从列表拖出到外部应用；支持面板内编辑文本内容，或用默认程序打开文本/代码后自动监听文件变更并回写同步。
- **卡片右键菜单**：按记录类型自动呈现对应操作——通用支持编辑标签、快捷标签子菜单勾选、置顶、进入多选与删除；文件支持在文件夹中显示、多文件逐个打开与复制路径；图片支持桌面贴图与另存为；文本/代码支持内容编辑，富文本支持粘贴为纯文本。

### 宽屏预览与桌面贴图
- **宽屏双栏布局**：拉宽窗口后自动展开左右分栏（支持拖拽调整宽度），右侧可预览高清大图、局部划选文本复制/粘贴，以及执行去格式粘贴等操作。
- **桌面贴图**：图片记录支持一键开启置顶悬浮贴图窗口，支持滚轮缩放（10%–800%）、`Ctrl+滚轮` 调节透明度、顺时针旋转 90°、水平翻转、双击关闭及快捷复制/另存为。

### 隐私保护与复制规则
- **敏感内容识别与脱敏**：内置手机号、身份证、邮箱、链接、密钥/Token、密码识别及自定义正则规则，自动标记 `#sensitive` 并按配置位数脱敏展示；Windows 下对敏感记录额外通过 DPAPI 加密存储。
- **应用黑名单与文本清洗**：可按来源应用设置「不记录」（内置常见密码管理器预设）或「清洗文本」，配合全局/应用专属正则替换规则在入库前自动清洗内容（如去除链接追踪参数）。
- **本地存储与加密备份**：基于本地 SQLite 存储（支持 `--portable` 或同级 `data/` 目录便携模式），支持将全部记录与图片导出为 ZIP 备份（可选 AES-256 密码加密）并随时导入恢复。

### 外观定制与日常体验
- **主题与个性化**：内置 10 套主题风格（默认、云母、亚克力、樱花、极光、赛博朋克、曜金、极简黑白、抹茶、终端），支持主题 JSON 导入/导出、浅色/深色/跟随系统、自定义强调色与取色盘、界面矢量缩放及字体选择。
- **列表与细节**：支持紧凑卡片模式、悬停显示卡片操作、按类型自定义默认打开程序、系统托盘与简体中文 / 繁體中文 / English 三语切换，支持应用内检查更新。

## 平台支持说明

- **Windows（主力支持）**：完整支持剪贴板监听、自动粘贴、`Win+V` 接管、来源应用识别、系统托盘与自动更新。
- **macOS（实验性支持）**：主要功能可用（包括剪贴板监听与读写、自动粘贴、来源应用识别、搜索、标签、托盘与自动更新等），仅存在部分平台细节边界待完善（例如密码输入框处于焦点时受系统安全输入机制影响无法通过快捷键呼出面板）。**注意：macOS 版本尚未经过严格测试，且安装包未经 Apple 开发者签名与公证**；下载 `.dmg` 并将 `MyTieZ.app` 拖入「应用程序」后，若系统提示“已损坏”或“无法验证开发者”，请在终端执行以下命令解除隔离后再打开：

  ```bash
  xattr -cr /Applications/MyTieZ.app
  ```

## 开发与测试

环境要求：Go `1.27+`（项目已通过 `go.mod` 锁定 [MyGo CLI](https://github.com/egoist/mygo) 版本，无需全局安装）：

```powershell
# 开发预览
go tool mygo dev

# 修改 locales/*.json 后重新生成多语言目录
go tool mygo generate

# 运行单元测试
go test -count=1 ./internal/...

# 静态检查
go tool mygo vet .

# 打包发布
go tool mygo build
```

## 目录结构

```text
├── main.go              # 应用入口与内嵌资源
├── mygo.json            # MyGo 应用与 i18n 配置
├── locales/             # 简体中文 / 繁體中文 / English 语言文件与生成代码
└── internal/
    ├── app/             # 主面板、设置页、交互与缓存
    ├── store/           # 本地存储、分类检索、隐私保护与加密
    └── sys/             # 平台原生能力桥接
```

## 致谢

- 界面设计与交互灵感源自 [jimuzhe/tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard)，感谢原作者的优秀设计。
- 感谢 [egoist/mygo](https://github.com/egoist/mygo) 提供的 Go 原生桌面 UI 与系统集成框架。

## License

[GPL-3.0](./LICENSE)
