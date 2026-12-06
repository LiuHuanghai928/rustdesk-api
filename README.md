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
| 发布包 | **1.1.16-strategy9** | [Release v1.1.16-strategy9](https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9)；11 个资产，清单与选型见 4.1 |
| 数据库 | SQLite（`gorm.type: sqlite`） | 也可切 MySQL，见上游配置说明 |

---

## 二、快速链接

**运行中的实例**

- 后台首页：<http://www.mycloudserver.top:21114/_admin/#/>
- 策略同步页（菜单入口）：后台左侧「系统设置 → 策略同步」，即 `#/strategy`
- 策略同步页（独立地址）：<http://www.mycloudserver.top:21114/_admin/strategy.html>
- 服务端 ID / Relay：`rustdesk.mycloudserver.top:21116` / `rustdesk.mycloudserver.top:21117`

**下载与发布**

- 发布页（11 个资产）：<https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9>
- 全部发布历史：<https://github.com/LiuHuanghai928/rustdesk-api/releases>
- 资产说明与选型：本文 **4.1**

**本仓文档与脚本**

- 方案说明：[`docs/strategy-sync.md`](docs/strategy-sync.md)
- 服务端部署：[`deploy/strategy-sync/README.txt`](deploy/strategy-sync/README.txt)、`install.sh`、`rollback.sh`
- 页面源文件：[`deploy/strategy-sync/strategy.html`](deploy/strategy-sync/strategy.html)
- 菜单集成：[`deploy/admin-frontend/README.md`](deploy/admin-frontend/README.md)、`web.patch`

**上游与官方**

- 上游 API 仓：<https://github.com/lejianwen/rustdesk-api>（[WIKI](https://github.com/lejianwen/rustdesk-api/wiki) / [Releases](https://github.com/lejianwen/rustdesk-api/releases) / [原版 README](https://github.com/lejianwen/rustdesk-api/blob/master/README.md)）
- 配套服务端 fork：<https://github.com/lejianwen/rustdesk-server>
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

先分清两个场景，它们是**互斥的两条路径**，不是“先装再升”：

| 服务器现状 | 走哪节 | 做什么 |
| --- | --- | --- |
| `/opt/rustdesk-api/apimain` 不存在 | **4.2 全新安装** | 建目录、写配置、首启拿初始密码、装前端、接 hbbs |
| 已有 apimain 在跑 | **4.3 升级** | 只换二进制（可选换前端），数据库与账号不动 |

> 顺序不要搞反：4.3 的 `install.sh` 会备份并替换已有 `apimain`，目录里没有旧文件时它只是把新文件放进去，拿不到初始管理员密码，也没建 systemd 单元。首次部署必须先走 4.2。

### 4.1 获取安装包（Release 现在挂 11 个资产）

发布页：<https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9>

资产分四类，**先看清再拿**，别抓错：

| 类别 | 文件 | 内容与适用场景 |
| --- | --- | --- |
| 完整包（推荐） | `rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz`（14.5 MB） | apimain + `install.sh` + `rollback.sh` + `install-admin-frontend.sh` + `rollback-admin-frontend.sh` + `strategy.html` + `strategy-sync.md` + `README.txt`。**x86_64 服务器安装/升级就用这个** |
| 完整包（deb/rpm） | `rustdesk-api_1.1.16_amd64.deb`（21 MB）<br>`rustdesk-api-1.1.16-1.x86_64.rpm`（21 MB） | fpm 打的系统包，安装到 `/opt/rustdesk-api`，适合用 apt/yum 统一管理的主机 |
| 多架构原生包（CI 出） | `linux-amd64.tar.gz`（21.4 MB）、`linux-arm64.tar.gz`（20.6 MB）、`linux-armv7l.tar.gz`（20.7 MB）、`windows-amd64.zip`（21.5 MB） | 上游打包结构（apimain + resources + conf + docs）。**前端是上游原版，没有「策略同步」菜单**；适合 ARM、Windows 或只要后端能力的场景 |
| 多架构 deb（CI 出） | `rustdesk-api-server_1.1.16-strategy9_amd64.deb`<br>`rustdesk-api-server_1.1.16-strategy9_arm64.deb`<br>`rustdesk-api-server_1.1.16-strategy9_armhf.deb` | debian 包名体系，同样带的是上游原版前端 |
| 校验 | `SHA256SUMS`（325 B） | 含 tar.gz / deb / rpm 三个完整包的 sha256 |

**怎么选**

1. x86_64 Linux 服务器、要后台「策略同步」菜单 → 第一行的完整包 tar.gz
2. ARM（arm64 / armv7l）或 Windows → 多架构包，再按 4.2 第 6 步补 `strategy.html` 与前端补丁
3. 习惯 apt/yum → 对应的 deb / rpm；装完仍需按 4.2 第 6 步补前端才能看到菜单

**下载与校验**

```bash
curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
```

预期值（完整包）：`47847fb6bd87f05dba84d42b5f78f478afe1390e6ebb00fb9eced5e4e55c8b94`

**其他取包方式**

- CI Artifacts：Actions → 对应 Run → 页面底部 Artifacts（需登录，保留 90 天）
- 现网服务器：`scp root@<你的服务器>:/root/rd-strategy9/* .`
- 源码编译：见第五节

> 前端产物 `admin-frontend.tgz` **不在任何发布包里**（约 5 MB，需 Node 22 构建）。所以完整包能直接给你「后端 + 策略页」，但左侧菜单需要按 4.2 第 6 步装一次前端。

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
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
cd rustdesk-api-strategy
cp -f apimain /opt/rustdesk-api/apimain && chmod 755 /opt/rustdesk-api/apimain
cp -f strategy.html /opt/rustdesk-api/resources/admin/strategy.html
```

（用 deb/rpm 可跳过前两句：`dpkg -i rustdesk-api_1.1.16_amd64.deb` / `rpm -ivh rustdesk-api-1.1.16-1.x86_64.rpm`，自动装到 `/opt/rustdesk-api`；`strategy.html` 仍需手动拷进 `resources/admin/`。）

**4. 首次启动，拿初始管理员密码**

```bash
cd /opt/rustdesk-api && ./apimain -c conf/config.yaml 2>&1 | grep -m1 "Admin Password"
# Admin Password Is: xxxxxxxx；忘了用 ./apimain reset-admin-pwd <new-pwd>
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

**6. 装管理端前端（左侧菜单「策略同步」的来源）**

发布包里没有前端产物，三选一：

- **A. 自己构建**（Node 22）

```bash
git clone https://github.com/LiuHuanghai928/rustdesk-api.git /root/rd-api-src
git clone https://github.com/lejianwen/rustdesk-api-web.git /root/rd-web && cd /root/rd-web
git apply /root/rd-api-src/deploy/admin-frontend/web.patch
mkdir -p src/views/strategy
cp /root/rd-api-src/deploy/admin-frontend/views/strategy/index.vue src/views/strategy/index.vue
npm i && NODE_ENV=production npm run build && cd dist && tar czf /root/admin-frontend.tgz .
```

- **B. 从已装好的机器上取**

```bash
cd /opt/rustdesk-api/resources/admin && tar czf /root/admin-frontend.tgz .
```

- **C. 已有 `admin-frontend.tgz`**：直接下一步。

装前端（脚本会自动备份旧 `admin` 为 `admin.bak-<时间戳>`）：

```bash
cd /root/rustdesk-api-strategy
./install-admin-frontend.sh /root/admin-frontend.tgz
```

装完 `resources/admin/` 是新前端，`strategy.html` 在其中，打开后台即可看到「系统设置 → 策略同步」。

**7. 接服务端 hbbs/hbbr**

```ini
# /etc/rustdesk-server/server.conf
MUST_LOGIN=Y                          # 强制客户端登录后才能发起连接
RELAY=rustdesk.mycloudserver.top:21117
```

或使用 `lejianwen/rustdesk-server-s6` 镜像，环境变量同样传 `MUST_LOGIN=Y`。

**8. 去 4.4 验证**

### 4.3 升级（已有部署）

目标：只换程序，**不动 `/opt/rustdesk-api/data`**。

```bash
# 1. 备份
cp -a /opt/rustdesk-api/apimain /opt/rustdesk-api/apimain.bak.$(date +%Y%m%d-%H%M%S)
cp -a /opt/rustdesk-api/data/rustdeskapi.db /root/rustdeskapi.db.bak.$(date +%Y%m%d-%H%M%S)

# 2. 解包并升级
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
cd rustdesk-api-strategy
DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain

# 3. 前端（菜单/页面无变化可跳过）
./install-admin-frontend.sh /root/admin-frontend.tgz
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

静态编译（与 Release 产物一致）：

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
cd dist && tar czf admin-frontend.tgz .   # 打 dist 里的内容
```

### 5.1 两个工作流，各管什么

| 工作流 | 触发 | 产出 | 形态 |
| --- | --- | --- | --- |
| `.github/workflows/build-deb-rpm.yml` | 推 `v*` tag / 手动 | 完整包 tar.gz、`rustdesk-api_*.deb`、`*.rpm`、`SHA256SUMS`（4 个） | 带脚本、页面、文档，**推荐** |
| `.github/workflows/build.yml`（上游自带） | 推 `v*.*.*` tag / 手动 | `linux-amd64/arm64/armv7l.tar.gz`、`windows-amd64.zip`、三个 deb（7 个） | 上游打包结构，前端为原版 |

两者都在同一个 tag 上触发，所以同一个 Release 会同时挂两边产物，共 11 个资产。

**权限坑（已修）**

- 仓库必须开 **Settings → Actions → General → Workflow permissions = Read and write permissions**，否则 `softprops/action-gh-release` 报 `Resource not accessible by integration`（403），表现为“编译全成功、只有最后上传 Release 那步红”
- `build.yml` 现在文件顶部显式声明 `permissions: contents: write`，且上传 Release 的步骤加了 `if: startsWith(github.ref, 'refs/tags/')`，手动非 tag 运行不会再报错
- `build.yml` 的 Docker 推送需要 `DOCKER_USERNAME` / `DOCKER_ACCESS_TOKEN` secrets；本仓没有，已在 job 上加 `if: vars.ENABLE_DOCKER == 'true'` 默认跳过（需要时到 Settings → Variables 建 `ENABLE_DOCKER=true`）。所以 **Build 工作流里 docker 三个 job 显示 skipped 是预期行为**，不代表构建失败

### 5.2 发新版本

1. 提交代码到 master
2. Releases → Draft a new release → 新建标签，例如 `v1.1.16-strategy10`（**不要用 `strategy.10` 这种「点 + 数字」写法，GitHub 网页会报 Invalid tag name**）
3. Publish，两个工作流自动跑，约 6 分钟后 Release 上挂 11 个资产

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
.github/workflows/build-deb-rpm.yml          CI：出完整包 tar.gz / deb / rpm，打 tag 自动发 Release
.github/workflows/build.yml                  上游 CI：多架构 tar.gz / zip / deb（已补 permissions）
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
- 标签名不能带 `strategy.9` 这种「点 + 字母」组合（GitHub UI 报 Invalid tag name），统一用 `strategy9`
- 前端产物不入包，见 4.2 第 6 步；不装前端只有 `/_admin/strategy.html` 独立页可用
- CI 里 `linux-*.tar.gz`、`rustdesk-api-server_*.deb`、`windows-amd64.zip` 带的是上游原版前端，**没有策略菜单**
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
