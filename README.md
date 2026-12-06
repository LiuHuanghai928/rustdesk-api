# RustDesk API · 自建增强版

基于 [lejianwen/rustdesk-api](https://github.com/lejianwen/rustdesk-api) 的二次开发分支。目标是在**不买 Pro、不改客户端**的前提下，用官方客户端已有的策略通道补齐 Pro 的两项能力：

- **安全策略同步**：后台下发 `config_options`，客户端 15s 内生效并被持续回弹
- **设备级访问控制**：按账号/设备白名单限制谁可以连某台设备，被拒连接入告警库

两者都已做成后台左侧菜单里的「系统设置 → 策略同步」，不用敲 curl。

---

## 一、版本一览

| 组件 | 版本 | 来源 / 说明 |
| --- | --- | --- |
| RustDesk Server（hbbs / hbbr） | **1.1.16** | [官方 releases](https://github.com/rustdesk/rustdesk-server/releases)；生产机实测 `/usr/bin/hbbs -V` = 1.1.16 |
| RustDesk 客户端 | **1.5.x**（实测 1.5.3 派生版） | [官方 releases](https://github.com/rustdesk/rustdesk/releases)；策略通道见客户端 `src/hbbs_http/sync.rs` |
| 本仓 API | master（基线 upstream `c5687e1` 之上追加 12 个提交） | 本仓；Go **1.22** / gin 1.9.0 / gorm 1.25.7 |
| 管理端前端 | `rustdesk-api-web` **v1.2.0**（`3998c2a`，2025-08-31） | [lejianwen/rustdesk-api-web](https://github.com/lejianwen/rustdesk-api-web)；构建用 Node **22** |
| 部署包 | `strategy.8`（tar.gz / deb） | 构建产物不进 git，见下文「二、快速链接」 |
| 数据库 | SQLite（`gorm.type: sqlite`） | 也可切 MySQL，见上游配置说明 |

---

## 二、快速链接

**运行中的实例**

- 后台首页：<http://www.mycloudserver.top:21114/_admin/#/>
- 策略同步页（菜单入口）：后台左侧「系统设置 → 策略同步」，即 `#/strategy`
- 策略同步页（独立地址）：<http://www.mycloudserver.top:21114/_admin/strategy.html>
- 服务端 ID / Relay：`rustdesk.mycloudserver.top:21116` / `rustdesk.mycloudserver.top:21117`

**本仓文档与脚本**

- 方案说明：[`docs/strategy-sync.md`](docs/strategy-sync.md)（能力来源、下发键、合并顺序、验证用例）
- 服务端部署：[`deploy/strategy-sync/README.txt`](deploy/strategy-sync/README.txt)、`install.sh`、`rollback.sh`
- 页面源文件：[`deploy/strategy-sync/strategy.html`](deploy/strategy-sync/strategy.html)
- 菜单集成：[`deploy/admin-frontend/README.md`](deploy/admin-frontend/README.md)、`web.patch`

**上游与官方**

- 上游 API 仓：<https://github.com/lejianwen/rustdesk-api>（[WIKI](https://github.com/lejianwen/rustdesk-api/wiki) / [Releases](https://github.com/lejianwen/rustdesk-api/releases) / [原版 README](https://github.com/lejianwen/rustdesk-api/blob/master/README.md)）
- 配套服务端 fork：<https://github.com/lejianwen/rustdesk-server>（解决链接超时、可强制登录、支持 WS）
- 管理端前端：<https://github.com/lejianwen/rustdesk-api-web>
- 官方服务端：<https://github.com/rustdesk/rustdesk-server>（[releases](https://github.com/rustdesk/rustdesk-server/releases)）
- 官方客户端：<https://github.com/rustdesk/rustdesk/releases>

---

## 三、本仓新增能力

### 3.1 安全策略同步

- 策略模板 CRUD（`strategies.config_options` 存 JSON），支持勾选「全局默认」
- 四层合并：`global-default → user → device_group → peer`，同层按 `priority asc` 后写覆盖
- 心跳 `POST /api/heartbeat` 响应带 `strategy`，`enforce` 模式每次心跳都下发；`lazy` 仅版本变更后下发一次
- 26 个核心键全量声明、扩展键白名单、客户端硬拦截黑名单永不下发
- 单设备「预览最终下发配置」，改前先看效果

### 3.2 设备级访问控制

- 每设备一条规则：`allow_all` + 允许的账号 ID + 允许的 RustDesk ID
- 保存后自动合入 `id-whitelist`，客户端连接阶段强制校验，拒绝时回 `Your ID is blocked by the peer`
- 被拒记录按 `kind=10` 入库，后台「告警」页可筛；补了 `POST /api/audit/alarm`（原 apimain 只有 `/audit/conn`、`/audit/file`，alarm 直接 404）

### 3.3 接口一览

`GET /api/admin/strategy/config`、`POST setConfig`、`GET list`、`POST create` / `update` / `delete`、`POST link` / `unlink`、`GET preview/:id`、`GET /api/admin/access/rule/:id`、`POST /api/admin/access/save`、`GET /api/admin/access/alarms`，共 13 个。详细字段见 [`docs/strategy-sync.md`](docs/strategy-sync.md)。

### 3.4 界面

- 后台菜单入口：`/_admin/#/` → 系统设置 → 策略同步（同源 iframe 加载，复用后台登录态，无需二次登录）
- 独立页 `/_admin/strategy.html` 也可直接用，账号密码或 api-token 任选；带 `?embed=1` 时自动收起头部
- 页面内「插入配置键…」下拉按 6 类分组、显示「键 —— 中文含义」，「键中文说明（对照表）」可展开 33 个键的完整说明

---

## 四、全新安装 / 升级 / 回滚

先分清两条路径，不要混：

| 场景 | 走哪节 | 要点 |
| --- | --- | --- |
| 新服务器，还没装过 rustdesk-api | **4.2 全新安装** | 建目录、写配置、初始化管理员密码、systemd |
| 已在跑旧版 apimain，只想添策略功能 | **4.3 升级** | 只换二进制 + 前端，`data/` 与 `conf/` 不动 |

> 升级不是“先装再升”：4.2 只在空机器上做一次，4.3 可反复做。从 4.2 装完就是最新版，不需要再跑一次 4.3。

### 4.1 服务器目录约定

```
/usr/bin/hbbs, /usr/bin/hbbr          1.1.16（官方包，不在本仓）
/etc/rustdesk-server/server.conf      MUST_LOGIN=Y, RELAY=rustdesk.mycloudserver.top:21117
/opt/rustdesk-api/apimain             本仓二进制
/opt/rustdesk-api/conf/config.yaml    api-addr 0.0.0.0:21114, gorm sqlite, token-expire 168h
/opt/rustdesk-api/data/rustdeskapi.db SQLite 数据（升级时严禁删）
/opt/rustdesk-api/resources/admin     管理端前端（含「策略同步」菜单）
/opt/rustdesk-api/resources/admin/strategy.html  策略页
```

### 4.2 全新安装（空机器，只做一次）

```bash
# 1. 目录
mkdir -p /opt/rustdesk-api/{conf,data,resources}

# 2. 解包
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy.8-linux-amd64.tar.gz
cd rustdesk-api-strategy && cp apimain /opt/rustdesk-api/

# 3. 配置文件（必须手写，包里不带现成配置）
#    /opt/rustdesk-api/conf/config.yaml 最少包含：
#    gin.api-addr: 0.0.0.0:21114 / gin.resources-path: /opt/rustdesk-api/resources
#    gin.trust-proxy: "" / gorm.type: sqlite
#    app.token-expire: 168h / app.captcha-threshold: 3
#    rustdesk.id-server: <域名>:21116 / rustdesk.relay-server: <域名>:21117
#    rustdesk.api-server: http://<域名>:21114 / app.register: false

# 4. 装页面
cp strategy.html /opt/rustdesk-api/resources/admin/
cp install.sh rollback.sh /opt/rustdesk-api/ && chmod +x /opt/rustdesk-api/*.sh

# 5. 装管理端（带菜单）
/root/rd-api-src/deploy/admin-frontend/install-admin-frontend.sh /root/admin-frontend.tgz

# 6. 先手动跑一次拿初始管理员密码（日志里的 Admin Password Is: xxxx）
cd /opt/rustdesk-api && ./apimain -c conf/config.yaml
#    确认能出密码、能监听后 Ctrl+C，再上 systemd
```

systemd 单元 `/etc/systemd/system/rustdesk-api.service`：

```ini
[Unit]
Description=RustDesk API
After=network.target

[Service]
WorkingDirectory=/opt/rustdesk-api
ExecStart=/opt/rustdesk-api/apimain -c /opt/rustdesk-api/conf/config.yaml
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload && systemctl enable --now rustdesk-api
```

### 4.3 升级（已在跑，只换程序）

```bash
# 1. 备份（install.sh 会自动做，但手动备一份更安心）
cd /opt/rustdesk-api
cp -a apimain apimain.bak.$(date +%Y%m%d-%H%M%S)
cp -a data/rustdeskapi.db data/rustdeskapi.db.bak.$(date +%Y%m%d-%H%M%S)

# 2. 解包 + 升级（不初始化数据、不动 conf）
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy.8-linux-amd64.tar.gz
cd rustdesk-api-strategy
DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain

# 3. 前端有变动时才做（纯后端升级可跳过）
/root/rd-api-src/deploy/admin-frontend/install-admin-frontend.sh /root/admin-frontend.tgz
```

升级后数据库表由程序自动 `EnsureTables()` 创建，不需要手工建表；`strategies`、`strategy_links`、`access_rules`、`audit_alarms` 首次访问即出现。

### 4.4 验证（安装和升级通用）

```bash
systemctl status rustdesk-api --no-pager
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/strategy.html
curl -s http://127.0.0.1:21114/api/version     # 确认进程已换新
```

三个 200 即正常；再打开后台「系统设置 → 策略同步」，应能看到设备数 > 0。

### 4.5 回滚

```bash
cd /opt/rustdesk-api && ./rollback.sh                              # 服务端二进制 + 数据库
cd /opt/rustdesk-api/resources && ./rollback-admin-frontend.sh     # 管理端前端
```

### 4.6 升级常见坑

- `gin.trust-proxy` 写成 `[]` 会 panic，必须写空字符串 `""`
- `app.token-expire` 漏配（默认 0）会导致 token 立即过期，后台报「请先登录」
- 换前端后如果浏览器缓存旧 `index.html`，入口 JS 404 白屏；`install-admin-frontend.sh` 已把旧 `static` 里新包没有的文件补回去
- 只换 `apimain` 不重启服务等于没升；`install.sh` 已带重启，手工换则 `systemctl restart rustdesk-api`

---

## 五、从源码构建

**后端**（Go 1.22，需先 `go mod download`）

```bash
git clone https://github.com/LiuHuanghai928/rustdesk-api.git
cd rustdesk-api
go mod download && go build -trimpath -ldflags "-s -w" -o release/apimain cmd/apimain.go
```

**前端**（Node 22，含策略菜单）

```bash
git clone https://github.com/lejianwen/rustdesk-api-web.git
cd rustdesk-api-web
git apply /path/to/deploy/admin-frontend/web.patch
mkdir -p src/views/strategy
cp /path/to/deploy/admin-frontend/views/strategy/index.vue src/views/strategy/index.vue
npm i && NODE_ENV=production npm run build
cd dist && tar czf admin-frontend.tgz .   # 注意打 dist 里的内容
```

`web.patch` 只含已跟踪文件改动，**新增的 `index.vue` 必须单独拷**。

---

## 六、目录结构（本仓新增部分）

```
docs/strategy-sync.md                        方案说明
deploy/strategy-sync/
  README.txt                                 装包说明
  install.sh / rollback.sh                   安装 / 回滚
  strategy.html                              策略配置页（单文件）
deploy/admin-frontend/
  README.md                                  菜单集成说明
  web.patch                                  对 rustdesk-api-web 的 diff
  views/strategy/index.vue                   新增页面组件
  install-admin-frontend.sh / rollback-admin-frontend.sh
model/strategy.go                            4 张表模型
service/strategy.go                          26 键声明、四层合并、ACL → id-whitelist
http/controller/admin/strategy.go            13 个管理接口
http/controller/api/index.go                 心跳下发 strategy
http/controller/api/audit.go                 /audit/alarm 落库
http/router/admin.go                         只追加路由，未改动上游绑定
```

---

## 七、已知边界

- 策略不锁客户端设置 UI，只能靠重复下发强制；用户断网自行修改仍可短期生效
- `id-whitelist` 超过 200 个 ID 时本轮放弃下发
- 服务器地址、`key`、`ice-servers`、TLS/WS 系列、`2fa`、`bot`、`preset-*`、`enable-trusted-devices` 属客户端硬拦截，写了也不生效
- 管理端前端是上游编译产物，上游升版后需重新 `git apply` 补丁再构建，否则入口 chunk 哈希变了会 404
- Pro 仍独有：原生分组下发 UI、告警推送、锁屏级强制

---

## 八、上游原版说明

本仓其余功能（用户/地址簿/分组/Oauth/LDAP/日志/Web Client/Swagger）与上游一致，配置项与环境变量请直接看上游文档：

- [上游 README（中文）](https://github.com/lejianwen/rustdesk-api/blob/master/README.md)
- [README_EN.md](README_EN.md)（本仓保留的上游英文说明）
- [配置文件 conf/config.yaml](conf/config.yaml)

---

## 九、授权

上游为 MIT，本仓二次开发部分同样遵循 MIT，版权归原作者。
