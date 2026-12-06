# 策略同步与设备级访问控制（纯 OSS 方案）

目标：在不购买 Pro、不修改客户端的前提下，用官方客户端已有的策略通道补齐两项能力。

## 1. 能力来源

客户端（1.5.x 派生版）内置 `src/hbbs_http/sync.rs`：

- 每 15s 向 `{api}/api/heartbeat` 发 `{id, uuid, ver, conns?, modified_at}`，`modified_at` 取本地 `strategy_timestamp`。
- 响应可含 `sysinfo` / `disconnect` / `strategy` / `modified_at`。
- **仅当响应存在 `strategy` 字段**时，才调用 `handle_config_options` 把 `strategy.config_options` 写入本地配置；若某键下发空串且该键内置默认也为空，则删除该键（回落默认）。
- 服务端因此只能“持续正确下发”，无法依赖一次性推送。

设备级访问控制复用客户端 `src/server/connection.rs` 的 `check_id_whitelist()`：连接建立阶段校验 `id-whitelist`，不通过时回 `Your ID is blocked by the peer` 并上报 `AlarmAuditType::IdWhitelist(10)` 到 `POST /api/audit/alarm`。

## 2. 下发键

`service/strategy.go` 中 `corePolicyKeys`（26 个）为服务端全量声明子集，策略未覆盖的键统一下发 `""`，客户端回落内置默认：

`access-mode`、`enable-keyboard/clipboard/file-transfer/audio/terminal/tunnel/camera/remote-printer/remote-restart/record-session/block-input/privacy-mode/lan-discovery`、`approve-mode`、`verification-method`、`temporary-password-length`、`allow-remote-config-modification`、`allow-only-conn-window-open`、`allow-auto-disconnect`、`auto-disconnect-timeout`、`allow-remove-wallpaper`、`allow-scope-violation-close`、`allow-scope-violation-alarm`、`whitelist`、`id-whitelist`。

扩展键（`allowedPolicyKeys`）：`allow-numeric-one-time-password`、`allow-hide-cm`、`direct-server`、`direct-access-port`、`disable-udp`、`hide-recording-button`、`allow-auto-record-incoming`、`allow-auto-record-outgoing`。

黑名单（永不下发，客户端硬拦截）：服务器地址/key、`ice-servers`、各类 TLS/WS 开关、`2fa`、`bot`、`preset-*`、`enable-trusted-devices`、`trusted-device-expiration-days`、`windows-service-video-save-directory`、`stop-service`、`reg_recovery`。

## 3. 合并顺序

`global-default(is_default=1)` → `user` → `device_group` → `peer` → ACL 覆盖 `id-whitelist`。同层多策略按 `priority asc, row_id asc` 后写覆盖。

## 4. 数据表（首次启动自动建）

| 表 | 作用 |
| --- | --- |
| `strategies` | 策略模板 + `config_options`(JSON) |
| `strategy_links` | 策略 ↔ user / device_group / peer 绑定 |
| `access_rules` | 每台设备一行允许来源 |
| `sys_settings` | `policy_version`、`strategy_mode` |
| `audit_alarms` | 客户端告警（kind=10 白名单拦截） |

## 5. 版本号与下发节奏

任何策略/ACL 变更调用 `BumpVersion()` 单调递增 `policy_version`。

- `enforce`（默认）：每次心跳都带 `strategy`，本地改动 15s 被回弹。
- `lazy`：仅当 `policy_version > 心跳里的 modified_at` 时下发一次，省流量但可被用户本地覆盖。

## 6. 验证用例

1. 建默认策略 `{"enable-file-transfer":"N"}` → `preview/{peerId}` 应看到该键为 `N` 且其余 25 键为 `""`。
2. 客户端 15s 内文件传输入口变灰；手动改回后被回弹。
3. `access/save` 设 `allow_all=0, allow_user_ids=[他人账号]` → 自己账号的设备连接目标设备被拒，提示 `Your ID is blocked by the peer`，`access/alarms` 出现 kind=10 记录。
4. `setConfig` 切 `lazy` → 策略改一次只下发一次。
5. 删除所有策略（`policy_version` 置 0）→ 心跳返回 `{}`，行为回到升级前。

## 7. 已知边界

- 策略不锁客户端设置 UI，仅靠重复下发强制。
- `id-whitelist` 超 200 个 ID 时本轮放弃下发。
- 未登录设备（MUST_LOGIN=N）也会收到全局默认策略，但不入库 peers。
- 管理端仅 JSON 接口，无前端页面；可后续接 API 做 Vue 页面。
- Pro 仍独有的能力：设备分组下发 UI、审计告警告警推送、策略模板市场、客户端 lock 级强制。
