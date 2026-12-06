RustDesk API 策略同步 + 设备级访问控制（OSS 方案）
======================================================

适用：hbbs/hbbr 1.1.16 + 本仓 apimain（不买 Pro，不改客户端）

一、文件说明
  apimain          改造后的可执行文件（linux/amd64）
  strategy.html    策略/访问控制的 Web 配置页面（装到 resources/admin 下）
  install.sh       安装（自动备份二进制+数据库，失败自动回滚）
  rollback.sh      回滚
  strategy-sync.md 接口与配置说明

二、Web 配置页面
  安装脚本会把 strategy.html 放到 /opt/rustdesk-api/resources/admin/strategy.html，
  浏览器打开 http://<服务器地址>:21114/_admin/strategy.html
  首次进入填管理端 api-token（就是调用 /api/admin 接口用的那个），会存在浏览器本地。
  页面能力：策略增删改、绑定账号/设备分组/设备、设备访问控制（白名单）、告警列表、enforce/lazy 切换。

三、安装
  DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain
  自检：curl -s http://127.0.0.1:21114/api/version

四、管理接口（header 用 api-token: <管理token>）
  GET  /api/admin/strategy/config         读取 mode / policy_version
  POST /api/admin/strategy/setConfig      {"mode":"enforce|enforce|lazy"}
  GET  /api/admin/strategy/list?page=1&page_size=20
  POST /api/admin/strategy/create
       {"name":"默认安全策略","is_default":1,"priority":0,
        "config_options":{"access-mode":"full","enable-file-transfer":"N"}}
  POST /api/admin/strategy/update         局部更新，未传字段保留原值
  POST /api/admin/strategy/link           {"strategy_id":1,"target_type":"user|device_group|peer","target_ids":[2]}
  POST /api/admin/strategy/unlink
  GET  /api/admin/strategy/preview/7      预览设备 7 最终下发的 config_options
  GET  /api/admin/access/rule/7           设备访问规则
  POST /api/admin/access/save             {"target_peer_id":7,"allow_all":0,"allow_user_ids":[2],"allow_peer_ids":["123456789"]}
  GET  /api/admin/access/alarms           告警列表（kind=10 即 id 白名单拦截）

五、生效机制
  客户端每 15s POST /api/heartbeat，服务端在响应中带 strategy+modified_at；
  客户端只在响应含 strategy 时落盘，策略里的键即最终值，缺失键回落内置默认。
  enforce 模式（默认）每次心跳都下发，用户本地改配置 15s 内被回弹。

六、回滚
  ./rollback.sh                回滚到最近一次备份
  ./rollback.sh /path/to/.backup-YYYYmmdd-HHMMSS   指定备份

七、注意
  1. 首次启动自动建 5 张表（strategies / strategy_links / access_rules / sys_settings / audit_alarms），不动旧表。
  2. 从未创建策略（policy_version=0）时心跳响应为空，行为与升级前一致。
  3. id-whitelist 最多下发 200 个 ID，超出则本轮不下发。
  4. 设备无访问规则且 user_id=0 时不做限制；user_id>0 时默认只允许同账号设备互连。
