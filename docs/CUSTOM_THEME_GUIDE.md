# MyTieZ 自定义主题创建指南

MyTieZ 使用统一的 `theme.json` 清单格式管理内置与自定义主题，支持浅/深双模式配色、系统毛玻璃材质（Mica / Acrylic）、顶部控件（Chrome）、卡片（Card）渐变与内外阴影、控件样式微调（操作按钮、标签芯片、滚动条）以及零轮询声明式画布特效（Effects）。

> 最快的上手方式：在 MyTieZ 中打开 **设置 → 外观 → 主题 → 导出**，导出现有内置主题（如 `aurora`、`matcha`、`cyberpunk`）的 `theme.json` 作为起点修改后再导入。

---

## 1. 创建、导入与存放位置

### 推荐方式：界面导入 / 导出
1. 编写或修改一个 `.json` 文件（推荐命名为 `<theme-id>.theme.json` 或 `theme.json`）。
2. 打开 MyTieZ **设置 → 外观 → 主题**，点击右上角 **导入** 并选择该文件。
3. 校验通过后，主题会自动保存并立即生效；若 `id` 与内置主题重名，系统会自动重命名为 `<id>-custom`（或 `<id>-custom-2`），不会覆盖内置主题。
4. 悬停自定义主题卡片右上角可一键删除（内置主题不可删除）。

### 手动放置目录
MyTieZ 启动或重载时会扫描数据目录下的 `themes` 文件夹，支持两种布局（忽略 `.` 开头的文件/目录）：
- `<themesDir>/<id>/theme.json`（推荐）
- `<themesDir>/<id>.json`

各平台默认 `<themesDir>` 路径：
- **Windows**：`%LocalAppData%\MyTieZ\themes\`
- **macOS**：`~/Library/Application Support/MyTieZ/themes/`
- **便携模式**：可执行文件同级 `data\themes\`

内置主题保留 ID（自定义主题不可占用）：`default`、`mica`、`acrylic`、`sakura`、`aurora`、`cyberpunk`、`gold`、`mono`、`matcha`、`terminal`。

---

## 2. 顶层结构速查

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | `string` | 否 | 主题唯一标识，正则 `^[a-z0-9][a-z0-9-]{0,63}$`；省略时从文件名/目录名或 `name` 自动生成 |
| `name` | `string` | 是* | 主题显示名称（`name` 与 `id` 至少填一个） |
| `version` | `string` | 否 | 版本号，例如 `"1.0.0"` |
| `author` | `string` | 否 | 作者名 |
| `description` | `string` | 否 | 主题简介 |
| `scheme` | `string` | 否 | `"light"` 或 `"dark"`；仅用 `colors` 单色板且省略时，按 `bg` 相对亮度 `<= 0.179` 自动判断 |
| `light` / `dark` | `object` | 二选一* | 浅色 / 深色双模式调色板（推荐同时提供） |
| `colors` | `object` | 二选一* | 单模式调色板（兼容 MixMusic 风格清单）；`colors`、`light`、`dark` 至少提供一个 |
| `fonts` | `object` | 否 | `{ "body": "字体名", "display": "字体名" }`，支持逗号分隔字体栈，自动忽略 `system-ui`/`sans-serif` 等通用族名 |
| `radius` | `string` | 否 | 基准卡片圆角（如 `"18px"`、`"1rem"`，钳制到 `2..32px`），同时自动推导控件/分组/微圆角 |
| `pill_controls` | `bool` | 否 | 显式控制搜索框、筛选标签、按钮、开关、标签芯片是否采用胶囊圆角；省略时 `radius >= 20px` 默认为 `true` |
| `surface_opacity` | `number` | 否 | 表面不透明度 `0..1`（`> 0` 生效，下限 `0.05`），常用于透出背景特效 |
| `backdrop` | `string` | 否 | 系统原生半透明材质：`"mica"` 或 `"acrylic"` |
| `backdrop_options` | `object` | 否 | 材质透明度微调（**必须同时设置 `backdrop`**） |
| `chrome` | `object` | 否 | 顶部图标按钮、搜索栏、分类筛选标签样式 |
| `card` | `object` | 否 | 剪贴板卡片渐变、边框、内外阴影与悬停抬升 |
| `card_actions` | `object` | 否 | 卡片右上角操作按钮样式微调 |
| `tags` | `object` | 否 | 标签芯片样式微调 |
| `scrollbar` | `object` | 否 | 滚动条尺寸与色调微调 |
| `effects` | `object` | 否 | 静态、零轮询的背景/前景画布装饰特效 |

---

## 3. 配色表（`light` / `dark` / `colors`）

### 支持的颜色语法
- Hex：`#RGB`、`#RGBA`、`#RRGGBB`、`#RRGGBBAA`
- RGB / RGBA：`rgb(16, 28, 46)`、`rgba(16, 28, 46, 0.9)`、`rgb(16 28 46 / 90%)`
- 关键字：`transparent`

### 调色板键名

| 键名 | 必填 | 别名 / 默认推导规则 |
| --- | --- | --- |
| `bg` | **是** | 窗口底色（会转为不透明 RGB） |
| `surface` | **是** | 卡片与控件表面色 |
| `text` | **是** | 主文字色 |
| `accent` | **是** | 主题强调色 |
| `surface-hover` | 否 | 别名 `surface-2`；省略时按 `surface` 亮度自动提亮/压暗 |
| `surface-pressed` | 否 | 别名 `surface-3`；省略时自动派生 |
| `border` | 否 | 省略时浅色 `rgba(0,0,0,0.12)`，深色 `rgba(255,255,255,0.16)` |
| `text-muted` | 否 | 省略时由 `text` 与 `surface` 混色派生 |
| `accent-hover` | 否 | 省略时由 `accent` 自动派生 |
| `accent-pressed` | 否 | 省略时由 `accent` 自动派生 |
| `accent-text` | 否 | 省略时按 `accent` 亮度自动选白字或深色字 |
| `danger` | 否 | 省略时浅色 `#c42b1c`，深色 `#f87171` |

> 若只写了 `light` 未写 `dark`（或反之），缺失模式会回退到 `colors` 或另一模式。若希望主题完美适配「跟随系统浅/深色」，请同时填写 `light` 和 `dark`。

---

## 4. 材质、顶栏与卡片高级样式

### 4.1 语义色 Token（可在 `card`、`chrome`、`effects` 中引用）
在渐变、阴影或特效的颜色字段中，除了写具体色值外，还可以直接引用语义 Token，使主题在浅/深模式和用户自定义强调色下自动联动：
- **`card` / `chrome` 支持**：`transparent`、`accent`、`text`、`text-muted`、`border`、`bg`（或 `background`）、`surface`、`surface-hover`、`surface-pressed`
- **`effects.layers` 支持**：`transparent`、`accent`、`text`、`text-muted`、`border`、`bg`（或 `background`）、`surface`

### 4.2 通用渐变对象（`CardGradient`）与阴影对象（`CardShadow`）

**渐变对象**（用于 `card.gradient`、`card.border_gradient`、`chrome.border_gradient`）：
- `from`、`to`（必填，不能同时为 `transparent`）
- `alpha` / `alpha_dark`（`0..1`）：两端统一透明度
- `from_alpha` / `from_alpha_dark`、`to_alpha` / `to_alpha_dark`（`0..1`）：单端独立透明度（优先于 `alpha`）
- `angle`（角度，默认 `135`；`0` 表示向上，`90` 向右，`180` 向下）

**阴影对象**（用于 `card.shadow`、`card.inset_shadow`、`chrome.inset_shadow`、`chrome.active_glow`）：
- `x`、`y`（`-24..24`）、`blur`（`0..48`）、`spread`（`-12..24`）；若四者全为 `0`，默认 `y=4, blur=12`
- `color`（可选，默认 `#000000`）
- `alpha` / `alpha_dark`（`0..1`）：静息态透明度
- `hover_alpha` / `hover_alpha_dark`（`0..1`）：悬停/选中态透明度（外阴影与 `active_glow` 有效）

### 4.3 `chrome`（顶栏按钮、搜索栏、筛选标签）

| 字段 | 类型 / 范围 | 说明 |
| --- | --- | --- |
| `ghost_rest` | `bool` | 静息态透明底（仅悬停/激活显底色） |
| `rest_bg_mix` | `0..1` | 静息态背景混入 `accent` 的比例 |
| `rest_border_alpha` | `0..1` | 静息态边框透明度缩放 |
| `hover_bg_accent_mix` | `0..1` | 悬停态背景混入 `accent` 的比例 |
| `hover_border_mix` | `0..1` | 悬停态边框混入 `accent` 的比例 |
| `border_width` | `0..6` | 边框宽度（默认 `1`） |
| `border_gradient` | `CardGradient` | 边框线性渐变 |
| `inset_shadow` | `CardShadow` | 内阴影 / 顶部高光边（如 `y:1, blur:0, color:"#ffffff"`） |
| `active_glow` | `CardShadow` | 按钮/标签激活或搜索框聚焦时的外发光 |

### 4.4 `card`（剪贴板卡片）

| 字段 | 类型 / 范围 | 说明 |
| --- | --- | --- |
| `gradient` | `CardGradient` | 卡片表面渐变（常用 `from: "surface", to: "surface-hover"`） |
| `border_width` | `0..6` | 统一边框宽度（默认 `1`） |
| `border_widths` | `[top, right, bottom, left]`（各 `0..6`） | 四边独立宽度（如 `[1, 1, 1, 3]` 做出左侧色条，优先于 `border_width`） |
| `border_style` | `"solid"` / `"dashed"` | 实线或虚线边框 |
| `border_gradient` | `CardGradient` | 边框渐变（选中/拖拽经过时自动切回纯 `accent` 高亮） |
| `shadow` | `CardShadow` | 卡片外阴影 / 霓虹辉光 |
| `inset_shadow` | `CardShadow` | 卡片内阴影 / 玻璃高光边 |
| `hover_lift` | `-12..4` | 鼠标悬停时卡片纵向位移（负值向上浮起，如 `-2.5`；`0` 禁用） |

### 4.5 控件补丁与系统材质微调

**`backdrop_options`**（需配合 `"backdrop": "mica" | "acrylic"`）：
- `root_overlay_light` / `root_overlay_dark`（`0..0.95`）：窗口底层色调遮罩浓度
- `surface_light` / `surface_dark`（`0.05..1`）：卡片与控件半透明浓度
- `border_light` / `border_dark`（`0..1`）：半透明边框浓度

**`card_actions`**（卡片操作按钮）：
- `pill`（`bool`）、`radius`（`0..32`）、`ghost_rest`（`bool`）、`rest_bg_mix`（`0..1`）、`rest_border_alpha`（`0..1`）、`hover_bg_accent_mix`（`0..1`）、`hover_border_mix`（`0..1`）

**`tags`**（标签芯片）：
- `pill`（`bool`）、`radius`（`0..32`）、`saturation`（`0..1`，设 `0` 为极简黑白）、`accent_mix`（`0..1`，向主题色靠拢程度）、`border_width`（`0.5..4`）、`shadow_blur`（`0..24`，设 `0` 完全关闭标签阴影）

**`scrollbar`**（滚动条）：
- `thumb_width`（`2..16`）、`track_width`（`4..24`）、`radius`（`0..16`）、`square`（`bool`）、`flush`（`bool`，贴边）、`accent_mix`（`0..1`）、`track_alpha_light` / `track_alpha_dark`（`0..0.5`）

---

## 5. 声明式画布特效（`effects`）

所有特效均为静态绘制（零轮询），并受 **设置 → 关闭主题特效** 统一开关控制。

### 5.1 顶层开关与硬限制
- `ground`（可选）：复用内置背景预设，支持 `"none"`、`"cyberpunk"`、`"sakura"`、`"warm-vignette"`、`"gold"`、`"mochi-sparkles"`
- `scanlines`（可选 `bool`）：快速开启内置扫描线前景层
- `layers`（可选数组）：自定义静态图层，**最多 32 层**
- **透明度硬上限**：为防止遮挡文字，所有特效图层有效透明度不得超过 **`0.60`**；引用语义色 Token（如 `"accent"`）时必须显式提供正数 `alpha`（或对应模式的 `alpha_dark`）

### 5.2 图层通用定位与尺寸
- `stage`：`"ground"`（底层背景）或 `"overlay"`（前景叠加）；省略时仅 `scanlines` 默认 `overlay`，其余默认 `ground`
- `scheme`：`""`（双模式均绘制）、`"light"`（仅浅色）、`"dark"`（仅深色）
- `anchor`：坐标锚点，`"top-left"`（默认）、`"top-right"`、`"bottom-left"`、`"bottom-right"`
- `x`、`y`（`>= 0`）与 `w`、`h`（`> 0`）：支持数字 DIP（如 `16`）、CSS 长度字符串（`"16px"`、`"1rem"`，上限 `4096`）或容器百分比字符串（`"18%"`、`"55%"`，上限 `100%`）
- `rotate`：旋转角度（`-360..360`），适用于 `rect`、`bracket`、`petal`、`sparkle`

### 5.3 支持的 8 种图层 `type`

| `type` | 常用专属参数 | 用途示例 |
| --- | --- | --- |
| `gradient` | `from`, `to`, `angle`（默认 `180`）, `radius`, `w`, `h` | 顶部/底部氛围光带 |
| `radial` | `from`, `to`, `anchor`, `x`, `y`, `radius`（`0..2048`，`0` 为到最远角） | 角落极光、暖灯柔光晕 |
| `grid` | `color`, `step`（`2..512`，默认 `28`）, `thickness`（`0..64`，默认 `1`） | 赛博/蓝图网格线 |
| `scanlines` | `color`, `step`（`2..512`，默认 `4`）, `thickness`（`0..64`，默认 `1`） | CRT 终端扫描线 |
| `rect` | `color`, `x`, `y`, `w`, `h`, `radius`, `rotate` | 顶部强调细线、几何色块 |
| `bracket` | `color`, `anchor`, `x`, `y`, `arm`（`0..512`，默认 `16`）, `thickness`（默认 `1.5`）, `rotate` | HUD 边角取景框 |
| `petal` | `color`, `anchor`, `x`, `y`, `rx`, `ry`（或 `radius`）, `rotate` | 樱花花瓣、抹茶叶片 |
| `sparkle` | `color`, `anchor`, `x`, `y`, `radius`（`> 0`）, `rotate` | 四角星芒、冰晶点缀 |

---

## 6. 完整示例模板

### 模板 A：最小可用双模式主题
```json
{
  "id": "ocean-breeze",
  "name": "Ocean Breeze",
  "version": "1.0.0",
  "author": "YourName",
  "description": "Clean coastal blue light/dark theme.",
  "radius": "14px",
  "light": {
    "bg": "#f0f7fb",
    "surface": "#ffffff",
    "border": "#cfe3ee",
    "text": "#0f2533",
    "text-muted": "#4b6b7d",
    "accent": "#0284c7"
  },
  "dark": {
    "bg": "#08131b",
    "surface": "#10212e",
    "border": "#203b4f",
    "text": "#edf7fc",
    "text-muted": "#8eb0c4",
    "accent": "#38bdf8"
  }
}
```

### 模板 B：全特性高级主题（渐变卡片 + 径向光晕 + 控件微调）
```json
{
  "id": "midnight-iris",
  "name": "Midnight Iris",
  "version": "1.0.0",
  "author": "YourName",
  "description": "Deep indigo canvas with violet-cyan glow, glass cards, and custom tags.",
  "scheme": "dark",
  "radius": "18px",
  "pill_controls": true,
  "surface_opacity": 0.90,
  "light": {
    "bg": "#f3f2fb",
    "surface": "#ffffff",
    "surface-hover": "#f6f5fe",
    "surface-pressed": "#eae7fa",
    "border": "#d6d1f0",
    "text": "#1b1633",
    "text-muted": "#5a5378",
    "accent": "#6d28d9",
    "danger": "#dc2626"
  },
  "dark": {
    "bg": "#0b0a18",
    "surface": "#141229",
    "surface-hover": "#1c1938",
    "surface-pressed": "#25214a",
    "border": "#312c5e",
    "text": "#f1effd",
    "text-muted": "#a6a0cc",
    "accent": "#a78bfa",
    "danger": "#fb7185"
  },
  "chrome": {
    "ghost_rest": true,
    "rest_bg_mix": 0.04,
    "rest_border_alpha": 0.80,
    "hover_bg_accent_mix": 0.14,
    "hover_border_mix": 0.55,
    "border_gradient": { "from": "accent", "to": "#38bdf8", "alpha": 0.42, "alpha_dark": 0.60, "angle": 90 },
    "inset_shadow": { "x": 0, "y": 1, "blur": 0, "color": "#ffffff", "alpha": 0.40, "alpha_dark": 0.12 },
    "active_glow": { "x": 0, "y": 0, "blur": 10, "color": "accent", "alpha": 0.22, "alpha_dark": 0.38 }
  },
  "card": {
    "gradient": { "from": "surface", "to": "surface-hover", "angle": 140 },
    "border_widths": [1, 1, 1, 3],
    "border_gradient": { "from": "accent", "to": "#38bdf8", "alpha": 0.45, "alpha_dark": 0.65, "angle": 120 },
    "shadow": { "x": 0, "y": 4, "blur": 14, "color": "accent", "alpha": 0.08, "alpha_dark": 0.16, "hover_alpha": 0.20, "hover_alpha_dark": 0.32 },
    "inset_shadow": { "x": 0, "y": 1, "blur": 0, "color": "#ffffff", "alpha": 0.45, "alpha_dark": 0.12 },
    "hover_lift": -2.5
  },
  "card_actions": {
    "pill": true,
    "ghost_rest": true,
    "hover_bg_accent_mix": 0.16,
    "hover_border_mix": 0.55
  },
  "tags": {
    "pill": true,
    "saturation": 0.72,
    "accent_mix": 0.28,
    "border_width": 1.25,
    "shadow_blur": 8
  },
  "scrollbar": {
    "thumb_width": 5.5,
    "track_width": 11,
    "accent_mix": 0.35
  },
  "effects": {
    "layers": [
      { "type": "radial", "anchor": "top-right", "x": "16%", "y": "12%", "radius": 260, "from": "accent", "to": "transparent", "alpha": 0.11, "alpha_dark": 0.20 },
      { "type": "radial", "anchor": "bottom-left", "x": "18%", "y": "14%", "radius": 240, "from": "#38bdf8", "to": "transparent", "alpha": 0.09, "alpha_dark": 0.16 },
      { "type": "rect", "h": 1.5, "color": "accent", "alpha": 0.24, "alpha_dark": 0.36 },
      { "type": "sparkle", "anchor": "top-right", "x": 42, "y": 40, "radius": 7.5, "rotate": 15, "color": "accent", "alpha": 0.18, "alpha_dark": 0.26 },
      { "type": "sparkle", "anchor": "bottom-left", "x": 38, "y": 46, "radius": 6, "rotate": -20, "color": "#38bdf8", "alpha": 0.15, "alpha_dark": 0.22 }
    ]
  }
}
```

---

## 7. 设计与性能最佳实践

- **可读性对比度**：确保 `text` 在 `surface` 上对比度 `>= 4.5:1`，`text-muted` 至少 `>= 3:1`；若启用了 `surface_opacity`（如 `0.88–0.94`），请验证浅/深色背景下卡片文字依然清晰。
- **高效使用 `radial` 渐变**：尽量指定合理的 `radius`（如 `220–280`）并将 `to` 设为 `"transparent"`，渲染器会自动裁剪绘制包围盒并跳过高开销的 Oklab 着色器转换。
- **高效使用卡片渐变与内高光**：卡片背景渐变推荐使用同色系近色（如 `surface` → `surface-hover`），会自动走快速 sRGB 路径；顶部 1px 玻璃高光线将 `inset_shadow.blur` 设为 `0` 可跳过高斯模糊计算。
- **控制特效图层数量**：内置主题一般控制在 4–8 层即可营造很强的氛围感，避免堆叠过多大面积半透明层导致滚动/悬停重绘变重。
- **参考内置范本**：可直接查阅仓库中的内置主题清单，如 `internal/theme/builtin/themes/aurora/theme.json`、`matcha/theme.json`、`cyberpunk/theme.json`、`terminal/theme.json`。

---

## 8. 常见导入报错速查

| 报错关键词 | 原因与解决方法 |
| --- | --- |
| `invalid id ...` | `id` 仅允许小写字母、数字和短横线，且必须以字母或数字开头（最长 64 字符） |
| `light.bg is required`（或 `surface`/`text`/`accent`） | 每个色板必须包含这 4 个核心颜色键 |
| `backdrop_options requires backdrop to be "mica" or "acrylic"` | 使用 `backdrop_options` 前必须先声明 `"backdrop"` |
| `effects.layers[i].color (accent) requires positive alpha for ... mode` | 特效层引用语义色 Token 时必须设置 `> 0` 的 `alpha`（或对应 `alpha_dark`） |
| `effects.layers[i]... exceeds maximum 0.60` | 特效透明度超过 `0.60` 安全上限，请调低 `alpha` / `alpha_dark` |
| `effects.layers exceeds maximum of 32 layers` | 精简 `effects.layers` 数量至 32 层以内 |
