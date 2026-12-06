# 策略同步与设备级访问控制（纯 OSS 方案）

本仓在自建 RustDesk 服务端的基础上，用客户端已有的心跳策略通道补齐两项能力，不需要购买 Pro，也不需要改客户端。

适用范围：本仓 **1.1.16-strategy9** 及之后的构建；配套 RustDesk 服务端（hbbs/hbbr）**1.1.16**、客户端 **1.5.x**。

发布包：<https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9>
（完整包 `rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz` 内已带本文档、安装脚本与 `strategy.html`；其余包的差别见 `README.md` 4.1）

## 1. 能力来源

能力不靠新增客户端代码，只靠客户端已有的两条逻辑：

**（1）心跳策略通道**（客户端 `src/hbbs_http/sync.rs`）：

- 每 15s 向 `{api}/api/heartbeat` 发 `{id, uuid, ver, conns?, modified_at}`，`modified_at` 取本地 `strategy_timestamp`。
- 响应可含 `sysinfo` / `disconnect` / `strategy` / `modified_at`。
- **仅当响应存在 `strategy` 字段**时，才调用 `handle_config_options` 把 `strategy.config_options` 写入本地配置；若某键下发空串且该键内置默认也为空，则删除该键（回落默认）。
- 服务端因此只能“持续正确下发”，无法依赖一次性推送。

**（2）连接阶段白名单**（客户端 `src/server/connection.rs` 的 `check_id_whitelist()`）：连接建立阶段校验 `id-whitelist`，不通过时回 `Your ID is blocked by the peer` 并上报 `AlarmAuditType::IdWhitelist(10)` 到 `POST /api/audit/alarm`。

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

任何入口（含首个请求即为 create）都会先 `EnsureTables()`，`sync.Once` 保证幂等，不会出现 `no such table: strategies`。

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

## 7. 界面

两种入口，同一套页面、同一套接口：

1. **后台菜单（推荐）**：`/_admin/#/` → 左侧「系统设置」→「策略同步」，路由 `#/strategy`，内容区同源 iframe 加载页面，自动复用后台登录态（`localStorage.access_token`），不需要二次登录。
2. **独立页**：`/_admin/strategy.html`，直接打开可用（账号密码登录换 token，或粘贴 api-token）；带 `?embed=1` 时自动收起自身头部，用于菜单内嵌。

页面能力：策略增删改（常用键下拉带中文含义、JSON 格式化/清空）、策略绑定（账号 / 设备分组 / 单设备，设备表可一键填入 row_id）、访问控制（allow_all + 允许账号 ID + 允许设备 ID，保存后回显生效 `id-whitelist`）、告警列表（按 kind 过滤）、enforce/lazy 全局切换、单设备策略预览。

菜单入口需要对管理端前端做一次集成，见 `deploy/admin-frontend/`。

## 8. 交付物与部署清单

```
deploy/
  strategy-sync/            服务端侧：安装脚本 + 页面 + 说明
    install.sh              替换 apimain、备份 DB、装 strategy.html
    rollback.sh             回滚二进制与数据
    README.txt              包内说明
    strategy.html           策略配置页（单文件，原生 JS）
  admin-frontend/           管理端前端菜单集成
    README.md               补丁说明 + 构建步骤
    web.patch               前端补丁（diff）
    views/strategy/index.vue 新增页面（web.patch 不含新文件）
    install-admin-frontend.sh / rollback-admin-frontend.sh
```

部署顺序：

1. 取包（完整包，带脚本与页面）：

```bash
curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
sha256sum rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz   # 47847fb6…e55c8b94
```

2. 服务端：`tar xzf rustdesk-api-strategy-*.tar.gz && cd rustdesk-api-strategy && DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain`
3. 管理端菜单：构建前端产物 `admin-frontend.tgz` 后，在本目录执行 `./install-admin-frontend.sh /path/admin-frontend.tgz`（包内不含该 tgz）
4. 校验：`curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:21114/_admin/` 与 `/_admin/strategy.html` 均为 200；后台打开「系统设置 → 策略同步」能列出设备。
5. 回滚：`./rollback-admin-frontend.sh`（前端）、`./rollback.sh`（服务端）

## 9. 已知边界

- 策略不锁客户端设置 UI，仅靠重复下发强制。
- `id-whitelist` 超 200 个 ID 时本轮放弃下发。
- 未登录设备（`MUST_LOGIN=N`）也会收到全局默认策略，但不会入库 `peers`。
- 管理端前端构建于基线 v1.2.0，基线升级后需重新应用本仓 `deploy/admin-frontend/web.patch` 再构建。
- 多架构包与 `rustdesk-api-server_*.deb` 带的是基础版前端，**没有策略菜单**，需自行补 `strategy.html` 与前端补丁。
- RustDesk 付费版仍独有的能力：分组下发 UI 的原生实现、告警推送、模板市场、客户端 lock 级强制。
