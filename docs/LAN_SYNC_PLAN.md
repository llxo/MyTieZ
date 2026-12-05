# MyTieZ 局域网同步方案与演进计划

---

## 1. 当前原型状态（分支 `feat/lan-sync-prototype`）

原型已实现核心同步链路与设置入口（暂未启用加密）：

- **传输层（`internal/lansync`）**：
  - 基于 Go 标准库 `net/http` 提供 `GET /health` 与 `POST /sync/push` 接口，默认监听端口 `19847`，单条载荷上限 `16 MiB`。
  - 支持文本（`text`）、富文本（`rich_text`）、链接（`link`）、图片（`image`，base64 PNG）同步。
  - 提供 `ParsePeers`、`NormalizePeerAddr`、`LocalIPv4Addrs`、`CheckPeer`。
- **防回环机制**：
  - `Payload` 携带 `origin_device_id`，本机收到自身 ID 直接忽略（`204 No Content`）。
  - 接收端入库并写入系统剪贴板前，通过 `lanSync.markReceived` + `clipWatch.markSelfCopyHash` + `captureIgnoreSeq` 屏蔽本机二次捕获与重广播。
- **配置与界面（`internal/store`、`internal/app`、`locales`）**：
  - 持久化字段：`lan_sync_enabled`、`lan_sync_device_id`、`lan_sync_port`、`lan_sync_peers`。
  - 设置页「剪贴板 → 局域网同步（原型）」提供开关、本机局域网地址展示、端口配置、对端地址输入与「测试连通」按钮。

---

## 2. 分阶段演进计划

### Phase 1：原型验证（已完成）
- [x] `internal/lansync` 服务端/客户端与防回环逻辑
- [x] `clipApp` 事件钩子（`onItemSaved` 推送、`onLanSyncReceive` 入库并写剪贴板）
- [x] 设置页原型 UI 与三语（`zh-Hans` / `zh-Hant` / `en`）
- [x] 单元测试与双实例集成测试

### Phase 2：安全配对与传输加密
- **配对方式**：支持用户输入共享口令或生成 6 位临时配对码，两端确认后交换/派生共享密钥（如 `HKDF-SHA256`）。
- **载荷加密**：使用 `AES-256-GCM` 加密同步正文与图片数据，请求头附带时间戳与随机 Nonce 防重放。
- **鉴权过滤**：未携带合法签名或不在信任设备列表中的请求直接返回 `401 Unauthorized`。

### Phase 3：自动发现与断线补齐
- **局域网自动发现**：基于 UDP 广播 / mDNS（如 `_mytiez._tcp`）自动发现同网段在线设备，保留手动 `IP:Port` 列表作为禁用广播内网的兜底。
- **上线增量补齐（非轮询）**：
  - 新增 `GET /sync/since?ts=<unix_ms>&limit=20` 接口。
  - 仅在服务启动、网络恢复或对端首次上线握手时拉取一次增量差集，不做周期性定时器轮询。

### Phase 4：设备管理与体验打磨
- **设备列表管理**：设置页展示已发现/已配对设备（设备名、IP、最近在线时间、一键添加/移除）。
- **可选文件同步**：增加大文件/多文件传输开关与大小阈值限制，采用流式分片传输而非 base64 内存缓冲。
- **状态反馈与筛选**：卡片来源标记远端设备名称；提供“仅同步文本 / 包含图片”精细开关。

---

## 3. 工程约束

1. **禁止常驻轮询**：所有同步、发现与状态刷新均采用事件驱动或用户主动触发，不使用 `time.NewTicker` / 死循环轮询。
2. **数据兼容**：新增设置字段均需在 `store.LoadSettings()` 提供安全默认值与边界归一化，避免影响既有用户配置。
3. **多语言与测试**：每次新增可见文本需同步更新 `locales/*.json` 并执行 `go tool mygo generate`；核心同步逻辑需配套无真实网卡依赖的本地回环测试与 `go tool mygo vet .` 检查。
