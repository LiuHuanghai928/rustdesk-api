# 策略同步与访问控制（OSS 补丁说明）

本分支在官方 `lejianwen/rustdesk-api` 基础上补齐两项原 Pro 独有能力，**不需要 Pro、不需要改客户端**。

原理：官方客户端（1.5.x）每 15 秒 `POST {api-server}/api/heartbeat`，请求体含 `modified_at`（本地 `strategy_timestamp`）。服务端只要在响应里带上 `strategy.config_options`，客户端就会写入本地配置；不带则不动。`id-whitelist` 由客户端在连接建立阶段强制执行（`connection.rs check_id_whitelist`）。

## 一、新增内容

数据表（首次使用时 `AutoMigrate` 自动创建，无需改动启动迁移入口）：

| 表 | 用途 |
|---|---|
| `strategies` | 策略模板，`config_options` 为 JSON 键值 |
| `strategy_links` | 策略 ↔ user / device_group / peer 绑定 |
| `access_rules` | 设备级连接白名单（谁能连这台机器） |
| `sys_settings` | `policy_version`、`strategy_mode` |
| `audit_alarms` | 客户端告警流水（白名单拦截、爆破、越权） |

接口：

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/heartbeat` | 增加 `strategy` / `modified_at` 下发 |
| POST | `/api/audit/alarm` | 新增，接客户端告警（原来 404） |
| GET | `/api/admin/strategy/list` | 策略列表 |
| GET | `/api/admin/strategy/detail/:id` | 策略详情 |
| POST | `/api/admin/strategy/create` | 建策略 |
| POST | `/api/admin/strategy/update` | 改策略（未传字段保持原值） |
| POST | `/api/admin/strategy/delete` | 删策略 |
| POST | `/api/admin/strategy/link` | 绑定 `{strategy_id,target_type,target_ids[]}` |
| POST | `/api/admin/strategy/unlink` | 解绑 |
| GET | `/api/admin/strategy/preview/:peer_row_id` | 预览某设备最终下发内容 |
| GET | `/api/admin/strategy/config` | 读 `mode` / `policy_version` |
| POST | `/api/admin/strategy/setConfig` | 设 `mode`：`enforce`（默认）/ `lazy` |
| GET | `/api/admin/strategy/rule/:peer_row_id` | 读设备访问规则 |
| POST | `/api/admin/strategy/saveRule` | 存设备访问规则 |
| GET | `/api/admin/strategy/alarms` | 告警列表，支持 `?kind=10` |

管理接口都需要 header `api-token: <管理员登录返回的 access_token>`。

> 注意：`/api/admin/login` 需要验证码；脚本里可直接用网页端登录后从浏览器 localStorage 取 token，或临时从 `user_tokens` 表取值做验证。

## 二、启用步骤

1. 升级二进制（`deploy/strategy-sync/install.sh`），确认服务正常。此时 `policy_version=0`，心跳返回 `{}`，**对现网零影响**。
2. 先看预览，再建策略：
   ```bash
   # 拿 token（管理员登录后从浏览器 localStorage 取，或用自己的方式拿）
   TOKEN=<access_token>

   # 建一条全局基线
   curl -s -X POST http://127.0.0.1:21114/api/admin/strategy/create \
     -H "api-token: $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"安全基线","is_default":1,"priority":10,
          "config_options":{"approve-mode":"password","enable-file-transfer":"N"}}'

   # 预览某台设备会收到什么（peer_row_id 从 /api/admin/peer/list 取）
   curl -s http://127.0.0.1:21114/api/admin/strategy/preview/1 -H "api-token: $TOKEN"
   ```
3. 客户端 15 秒内生效，日志出现 `strategy updated`。

## 三、`strategy_mode` 两种模式

- `enforce`（默认）：每次心跳都下发。用户本地改设置，≤15 秒被改回。这是“强制”的实际实现方式（客户端设置的置灰只能靠自定义客户端内置配置，服务端策略本来就不锁 UI，Pro 亦然）。
- `lazy`：仅在 `policy_version` 变化后下发一次。省配置写盘，但用户可临时绕过。

## 四、可下发键

核心受管子集（服务端全量声明，未出现在策略里即下发空串 = 客户端删除该键、回落内置默认）：

`access-mode`、`enable-keyboard`、`enable-clipboard`、`enable-file-transfer`、`enable-audio`、`enable-terminal`、`enable-tunnel`、`enable-camera`、`enable-remote-printer`、`enable-remote-restart`、`enable-record-session`、`enable-block-input`、`enable-privacy-mode`、`enable-lan-discovery`、`approve-mode`、`verification-method`、`temporary-password-length`、`allow-remote-config-modification`、`allow-only-conn-window-open`、`allow-auto-disconnect`、`auto-disconnect-timeout`、`allow-remove-wallpaper`、`allow-scope-violation-close`、`allow-scope-violation-alarm`、`whitelist`、`id-whitelist`

取值：

- `access-mode`：`full` / `view` / 空（自定义，各开关单独控）
- `approve-mode`：`password` / `click` / `password-click`
- `verification-method`：`use-temporary-password` / `use-permanent-password` / `use-both-passwords`
- 布尔项：`Y` / `N`

**下发不生效的键**（客户端硬拦截）：服务器地址/`key`/`ice-servers`/TLS/WS、`2fa`、`bot`、`preset-*`（地址簿、设备名）、`enable-trusted-devices`、录制目录、`stop-service`、`reg_recovery`。

## 五、访问控制

`access_rules` 每台被控设备一行：

| 字段 | 说明 |
|---|---|
| `target_peer_id` | 被控设备的 `peers.row_id` |
| `allow_all` | 1 = 不限制 |
| `allow_user_ids` | JSON 数组，这些账号名下的所有设备都允许 |
| `allow_peer_ids` | JSON 数组，额外放行的设备 ID |

计算规则（`BuildIdWhitelist`）：

1. 有规则且 `allow_all=1` → 下发空 → 不限制。
2. 有规则 → 允许集合 = `allow_peer_ids` ∪ `allow_user_ids` 名下设备 ∪ 自身 ID。
3. 无规则 → 默认“同账号设备互连”，即启用前后行为不变（未绑定账号的设备 `user_id=0` 不受限）。
4. 集合超过 200 个 → 放弃下发并记 warn。

拦截效果：被控端拒绝连接（客户端日志 `Your ID is blocked by the peer`），同时 `/api/audit/alarm` 落一条 `kind=10 / id_whitelist`，含访问方 ID/IP/主机名。

注意：web client 若每次会话使用临时 ID，会被白名单挡住 → 这类设备改用 `allow_all=1` 或 IP 白名单。

另外，若服务端以 `--must-login N` 运行，任何拿到公钥的客户端都能上线、绕过账号体系，建议改 `MUST_LOGIN=Y` 后再依赖账号维度控权。

## 六、告警类型对照

| typ | 含义 |
|---|---|
| 0 | ip_whitelist（IP 白名单拦截） |
| 1 | exceed_30_attempts（超 30 次尝试验证码/密码） |
| 2 | six_attempts_1min（1 分钟内 6 次） |
| 6 | ipv6_prefix_attempts |
| 7 | terminal_login_backoff |
| 8 | terminal_login_concurrency |
| 9 | session_scope_violation（越权操作） |
| 10 | id_whitelist（ID 白名单拦截） |

## 七、回滚

```bash
sudo deploy/strategy-sync/rollback.sh
```

新版新建的 5 张空表对旧二进制无副作用，无需回滚数据库。
