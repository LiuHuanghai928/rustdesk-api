# 管理端菜单集成：策略同步

把策略配置页挂进 RustDesk API 后台的左侧菜单（系统设置 → 策略同步），不用记单独地址。

上游前端源码：<https://github.com/lejianwen/rustdesk-api-web>（MIT）。本目录只放补丁，不搬整套前端代码。

## 改了什么

1. `src/router/index.js`：`asyncRoutes` 里 `/user`（系统设置）分组内、`PeerManage` 之后追加：

```js
{
  path: '/strategy',
  name: 'Strategy',
  meta: { title: 'StrategySync', icon: 'Lock' },
  component: () => import('@/views/strategy/index.vue'),
},
```

2. `src/views/strategy/index.vue`：新增页面，内容区用同源 iframe 载入 `/_admin/strategy.html?embed=1&token=<access_token>`。
3. `src/utils/i18n/{zh_CN,zh_TW,en}.json`：新增 `StrategySync` 文案（策略同步 / Strategy Sync）。

完整 diff 见 `web.patch`。菜单由路由表按 `route_names` 过滤生成，admin（`route_names` 含 `*`）自动可见；非 admin 账号想看到，需要在后台给对应账号的可见路由里加上 `Strategy`。

## 构建

```bash
git clone https://github.com/lejianwen/rustdesk-api-web.git
cd rustdesk-api-web
git apply /path/to/deploy/admin-frontend/web.patch
mkdir -p src/views/strategy
cp /path/to/deploy/admin-frontend/views/strategy/index.vue src/views/strategy/index.vue
npm i
NODE_ENV=production npm run build      # 产出 dist/
```

`web.patch` 只含已跟踪文件的改动，**新增的 index.vue 必须单独拷贝**（patch 里没有）。

## 打包

```bash
cd dist && tar czf admin-frontend.tgz .      # 打 dist 里的内容，不要多一层 dist/
```

## 部署

```bash
cd /opt/rustdesk-api/resources
/opt/rustdesk-api-kit/install-admin-frontend.sh /root/admin-frontend.tgz
# 或：./install-admin-frontend.sh /root/admin-frontend.tgz
```

脚本行为：校验包内 `index.html` → 备份现有 `admin` 目录为 `admin.bak-<时间戳>` → 用新产物替换 → **把旧 `static` 里新包没有的文件补进去**（浏览器缓存旧 `index.html` 也不会白屏）→ 保留 `strategy.html`。

## 回滚

```bash
cd /opt/rustdesk-api/resources && ./rollback-admin-frontend.sh
```

## 注意

- iframe 同源，token 通过后台 SPA 的 `localStorage.access_token` 传入，打开即用，无需二次登录。
- 单独地址 `/_admin/strategy.html` 仍然可用，带 `embed=1` 时自动收起自身头部。
- 上游前端大版本升级后，重新 `git apply` 本补丁再构建，避免入口 chunk 哈希变化导致页面 404。
