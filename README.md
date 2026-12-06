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
| 本仓 API | master（基线 upstream `c5687e1` 之上追加提交） | 本仓；Go **1.22** / gin 1.9.0 / gorm 1.25.7 |
| 管理端前端 | `rustdesk-api-web` **v1.2.0**（`3998c2a`，2025-08-31） | [lejianwen/rustdesk-api-web](https://github.com/lejianwen/rustdesk-api-web)；构建用 Node **22** |
| 部署包 | `strategy.9`（tar.gz / deb / rpm） | [Releases](https://github.com/LiuHuanghai928/rustdesk-api/releases) 或 CI Artifacts，见 4.1 |
| 数据库 | SQLite（`gorm.type: sqlite`） | 也可切 MySQL，见上游配置说明 |

---

## 二、快速链接

**运行中的实例**

- 后台首页：<http://www.mycloudserver.top:21114/_admin/#/>
- 策略同步页（菜单入口）：后台左侧「系统设置 → 策略同步」，即 `#/strategy`
- 策略同步页（独立地址）：<http://www.mycloudserver.top:21114/_admin/strategy.html>
- 服务端 ID / Relay：`rustdesk.mycloudserver.top:21116` / `rustdesk.mycloudserver.top:21117`

**本仓文档与脚本**

- 方案说明：[`docs/strategy-sync.md`](docs/strategy-sync.md)
- 服务端部署：[`deploy/strategy-sync/README.txt`](deploy/strategy-sync/README.txt)、`install.sh`、`rollback.sh`
- 页面源文件：[`deploy/strategy-sync/strategy.html`](deploy/strategy-sync/strategy.html)
- 菜单集成：[`deploy/admin-frontend/README.md`](deploy/admin-frontend/README.md)、`web.patch`
- CI 构建：[`build-deb-rpm.yml`](.github/workflows/build-deb-rpm.yml)

**上游与官方**

- 上游 API 仓：<https://github.com/lejianwen/rustdesk-api>（[WIKI](https://github.com/lejianwen/rustdesk-api/wiki) / [Releases](https://github.com/lejianwen/rustdesk-api/releases) / [原版 README](https://github.com/lejianwen/rustdesk-api/blob/master/README.md)）
- 配套服务端 fork：<https://github.com/lejianwen/rustdesk-server>（解决链接超时、可强制登录、支持 WS）
- 管理端前端：<https://github.com/lejianwen/rustdesk-api-web>
- 官方服务端：[rustdesk/rustdesk-server](https://github.com/rustdesk/rustdesk-server/releases)
- 官方客户端：<https://github.com/rustdesk/rustdesk/releases>

---

## 三、本仓新增能力

### 3.1 安全策略同步

- 策略模板 CRUD（`strategies.config_options` 存 JSON），支持勾选「全局默认」
- 四层合并：`global-default → user → device_group → peer`，同层按 `priority asc` 后写覆盖
- 心跳 `POST /api/heartbeat` 响应带 `strategy`，`enforce` 模式每次心跳都下发；`lazy` 仅版本变更后下发一次
- 26 个核心键全量声明、扩展键白名单、客户端硬拦截黑名单永不下发

### 3.2 设备级访问控制

- 每设备一条规则：`allow_all` + 允许的账号 ID + 允许的 RustDesk ID
- 保存后自动合入 `id-whitelist`，客户端连接阶段强制校验，拒绝时回 `Your ID is blocked by the peer`
- 被拒记录按 `kind=10` 入库，后台「告警」页可筛；补了 `POST /api/audit/alarm`

### 3.3 接口一览（13 个）

`GET /api/admin/strategy/config`、`POST setConfig`、`GET list`、`POST create` / `update` / `delete`、`POST link` / `unlink`、`GET preview/:id`、`GET /api/admin/access/rule/:id`、`POST /api/admin/access/save`、`GET /api/admin/access/alarms`。详细字段见 [`docs/strategy-sync.md`](docs/strategy-sync.md)。

### 3.4 界面

- 菜单入口：`/_admin/#/` → 系统设置 → 策略同步（同源 iframe，复用后台登录态）
- 独立页 `/_admin/strategy.html`，账号密码或 api-token 任选；`?embed=1` 时自动收起头部
- 「插入配置键…」下拉按 6 类分组并带中文含义，另可展开 33 键完整对照表

---

## 四、安装与升级

先分清两个场景，它们是**互斥的两条路径**，不是“先装再升”的先后关系：

| 服务器现状 | 走哪节 | 做什么 |
| --- | --- | --- |
| `/opt/rustdesk-api/apimain` 不存在 | **4.2 全新安装** | 建目录、写配置、首启拿初始密码、装前端、接 hbbs |
| 已有 apimain 在跑 | **4.3 升级** | 只换二进制（可选换前端），数据库与账号不动 |

已装好的机器不要走安装流程（会多出一套配置/库），空机器也不要直接走升级（缺 `conf/config.yaml` 起不来）。

### 4.1 获取安装包（四种方式）

**A. 从 GitHub Release 直接下载（推荐，下载即用）**

<https://github.com/LiuHuanghai928/rustdesk-api/releases>

推送 `v*` 标签后，[`.github/workflows/build-deb-rpm.yml`](.github/workflows/build-deb-rpm.yml) 会自动编译静态 `apimain` 并上传四个产物到 Release：

```
rustdesk-api-strategy-<版本>-linux-amd64.tar.gz   apimain + install.sh/rollback.sh + strategy.html + 文档
rustdesk-api_<版本>_amd64.deb                      deb 包，前缀 /opt/rustdesk-api
rustdesk-api-<版本>.x86_64.rpm                     rpm 包，同上
SHA256SUMS                                         校验值
```

下载后先校验，再解包：

```bash
sha256sum -c SHA256SUMS
```

> 还没发过 release 时，列表是空的：任选其一触发一次即可——
> ① 网页 Actions → Build deb rpm release → **Run workflow**（产物在 Artifacts，需登录下载）；
> ② 网页 Releases → **Draft a new release** → 新建标签如 `v1.1.16-strategy.9` → Publish，CI 跑完产物自动挂上去。

**B. 从 CI Artifacts 取**

Actions → 对应那次 Run → 页面底部 **Artifacts** → 下载 `rustdesk-api-strategy-<版本>.zip`。需要 GitHub 登录，适合内网或临时验证。

**C. 从现网服务器直接拿（已经部署过的那台）**

```bash
# 在你的电脑上拉下来
scp root@120.55.88.185:/root/rd-strategy.9/* .
```

**D. 源码编译**：见 [第五节](#五从源码构建)。

### 4.2 全新安装（首次部署）

**1. 建目录**

```bash
mkdir -p /opt/rustdesk-api/{conf,data,resources}
```

**2. 写配置** `/opt/rustdesk-api/conf/config.yaml`

```yaml
gin:
  api-addr: 0.0.0.0:21114
  resources-path: /opt/rustdesk-api/resources
  trust-proxy: ""          # 写成空数组会 panic，必须空字符串
app:
  token-expire: 168h        # 漏了这行，登录后 token 立即过期，接口全 403
  captcha-threshold: 3
  register: false
gorm:
  type: sqlite
rustdesk:
  id-server: rustdesk.mycloudserver.top:21116
  relay-server: rustdesk.mycloudserver.top:21117
  api-server: http://www.mycloudserver.top:21114
```

**3. 放二进制**

```bash
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy.9-linux-amd64.tar.gz
cd rustdesk-api-strategy
cp -f apimain /opt/rustdesk-api/apimain && chmod 755 /opt/rustdesk-api/apimain
```

（用 deb/rpm 的话跳过这步：`dpkg -i rustdesk-api_*_amd64.deb` 或 `rpm -ivh rustdesk-api-*.rpm`，包会自动放到 `/opt/rustdesk-api`。）

**4. 首次启动，拿初始管理员密码**

```bash
cd /opt/rustdesk-api && ./apimain -c conf/config.yaml 2>&1 | grep -m1 "Admin Password"
# Admin Password Is: xxxxxxxx —— 登录后立即改；忘了用 ./apimain reset-admin-pwd <new-pwd>
```

**5. systemd 单元**

```ini
# /etc/systemd/system/rustdesk-api.service
[Unit]
Description=RustDesk API
After=network.target

[Service]
WorkingDirectory=/opt/rustdesk-api
ExecStart=/opt/rustdesk-api/apimain -c /opt/rustdesk-api/conf/config.yaml
Restart=always
RestartSec=3
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload && systemctl enable --now rustdesk-api
```

**6. 装管理端（含策略菜单 + 策略页）**

```bash
git clone https://github.com/LiuHuanghai928/rustdesk-api.git /root/rd-api-src
/root/rd-api-src/deploy/admin-frontend/install-admin-frontend.sh /root/admin-frontend.tgz
cp -f /root/rd-api-src/deploy/strategy-sync/strategy.html /opt/rustdesk-api/resources/admin/strategy.html
```

**7. 接服务端 hbbs/hbbr**

```ini
# /etc/rustdesk-server/server.conf
MUST_LOGIN=Y                          # 强制客户端登录后才能发起连接
RELAY=rustdesk.mycloudserver.top:21117
```

或使用 `lejianwen/rustdesk-server-s6` 镜像，环境变量同样传 `MUST_LOGIN=Y`。

**8. 去 4.4 验证**

### 4.3 升级（已有部署）

目标：只换程序，**不动 `/opt/rustdesk-api/data`**，不重建账号与设备。

```bash
# 1. 备份
cp -a /opt/rustdesk-api/apimain /opt/rustdesk-api/apimain.bak.$(date +%Y%m%d-%H%M%S)
cp -a /opt/rustdesk-api/data/rustdeskapi.db /root/rustdeskapi.db.bak.$(date +%Y%m%d-%H%M%S)

# 2. 解包并升级
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy.9-linux-amd64.tar.gz
cd rustdesk-api-strategy
DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain

# 3. 前端（菜单/页面无变化可跳过）
/root/rd-api-src/deploy/admin-frontend/install-admin-frontend.sh /root/admin-frontend.tgz
```

`install.sh` 只做四件事：备份旧 `apimain` 与数据库 → 替换二进制 → 把 `strategy.html` 装进 `resources/admin/` → 重启并打一次自检。**不改 `conf/config.yaml`，不清 data。**

### 4.4 验证

```bash
systemctl status rustdesk-api --no-pager | head -5
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/strategy.html
curl -s http://127.0.0.1:21114/api/version
```

三个 200 即正常；再打开后台「系统设置 → 策略同步」，应能看到设备数 > 0。

### 4.5 回滚

```bash
cd /opt/rustdesk-api && ./rollback.sh                              # 服务端二进制 + 数据库
cd /opt/rustdesk-api/resources && ./rollback-admin-frontend.sh     # 管理端前端
```

### 4.6 现有环境参考布局

```
/usr/bin/hbbs, /usr/bin/hbbr          1.1.16
/etc/rustdesk-server/server.conf      MUST_LOGIN=Y, RELAY=rustdesk.mycloudserver.top:21117
/opt/rustdesk-api/apimain             本仓编译产物（旧版 apimain.bak.orig）
/opt/rustdesk-api/conf/config.yaml    api-addr 0.0.0.0:21114, gorm sqlite, token-expire 168h
/opt/rustdesk-api/data/rustdeskapi.db SQLite 数据
/opt/rustdesk-api/resources/admin     管理端前端（含「策略同步」菜单）
/opt/rustdesk-api/resources/admin/strategy.html  策略页
```

---

## 五、从源码构建

**后端**（Go 1.22+）

```bash
git clone https://github.com/LiuHuanghai928/rustdesk-api.git
cd rustdesk-api
go mod download && go mod tidy
go build -trimpath -ldflags "-s -w" -o release/apimain cmd/apimain.go   # Windows：build.bat
```

静态编译（部署到无 glibc 的环境时用）：

```bash
CGO_ENABLED=1 CC=musl-gcc CGO_LDFLAGS="-static" GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o release/apimain cmd/apimain.go
```

**前端**（Node 22，含策略菜单）

```bash
git clone https://github.com/lejianwen/rustdesk-api-web.git
cd rustdesk-api-web
git apply /path/to/deploy/admin-frontend/web.patch
mkdir -p src/views/strategy
cp /path/to/deploy/admin-frontend/views/strategy/index.vue src/views/strategy/index.vue
npm i && NODE_ENV=production npm run build
cd dist && tar czf admin-frontend.tgz .   # 打 dist 里的内容，不要多一层
```

**本地打包**（与 CI 产物同名同结构）

```bash
mkdir -p pkg/rustdesk-api-strategy
cp release/apimain deploy/strategy-sync/{install.sh,rollback.sh,strategy.html,README.txt} \
   deploy/admin-frontend/{install-admin-frontend.sh,rollback-admin-frontend.sh} \
   docs/strategy-sync.md pkg/rustdesk-api-strategy/
tar czf rustdesk-api-strategy-1.1.16-strategy.9-linux-amd64.tar.gz -C pkg rustdesk-api-strategy
sha256sum *.tar.gz > SHA256SUMS
```

---

## 六、目录结构（本仓新增部分）

```
docs/strategy-sync.md                        方案说明
deploy/strategy-sync/
  README.txt  install.sh  rollback.sh         说明 / 安装 / 回滚
  strategy.html                              策略配置页（单文件）
deploy/admin-frontend/
  README.md  web.patch                       菜单集成说明 / 前端补丁
  views/strategy/index.vue                   新增页面组件
  install-admin-frontend.sh  rollback-admin-frontend.sh
.github/workflows/build-deb-rpm.yml          CI：出 tar.gz / deb / rpm，打 tag 自动发 Release
model/strategy.go                            4 张表模型
service/strategy.go                          26 键声明、四层合并、ACL → id-whitelist
http/controller/admin/strategy.go            13 个管理接口
http/controller/api/index.go                 心跳下发 strategy
http/controller/api/audit.go                 /audit/alarm 落库
http/router/admin.go                         只追加路由，未改动上游绑定
```

---

## 七、已知边界

- 策略不锁客户端设置 UI，只能靠重复下发强制；断网自行修改仍可短期生效
- `id-whitelist` 超过 200 个 ID 时本轮放弃下发
- 服务器地址、`key`、`ice-servers`、TLS/WS 系列、`2fa`、`bot`、`preset-*`、`enable-trusted-devices` 属客户端硬拦截，写了也不生效
- 管理端前端是上游编译产物，上游升版后需重新 `git apply` 补丁再构建
- Pro 仍独有：原生分组下发 UI、告警推送、锁屏级强制

---

## 八、上游原版说明

其余功能（用户/地址簿/分组/Oauth/LDAP/日志/Web Client/Swagger）与上游一致：

- [上游 README（中文）](https://github.com/lejianwen/rustdesk-api/blob/master/README.md)
- [README_EN.md](README_EN.md)
- [配置文件 conf/config.yaml](conf/config.yaml)

---

## 九、授权

上游为 MIT，本仓二次开发部分同样遵循 MIT，版权归原作者。
