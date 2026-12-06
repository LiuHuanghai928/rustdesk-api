RustDesk API Server —— 策略同步 / 访问控制补丁包
=================================================
版本：1.1.16-strategy.1（基于 apimain 1.1.16 源码 + 本仓 feature/strategy-sync）
平台：linux/amd64
仓库：https://github.com/LiuHuanghai928/rustdesk-api/tree/feature/strategy-sync
上游：lejianwen/rustdesk-api（MIT）

一、这个包解决什么
------------------
不买 Pro 的前提下，用纯 OSS 服务端补上两项能力：
1) 安全策略同步：管理员在服务端定策略（审批方式、剪贴板/文件传输/终端/隧道开关、
   默认访问模式、临时密码长度、越权告警……），客户端 15 秒内自动落盘并持续被校正。
2) 设备级访问控制：按“谁能连这台机器”下发 id-whitelist，非法连接在握手阶段被拒，
   同时把客户端告警（白名单拦截/爆破/越权）回传到服务端可查。

原理（客户端 1.5.x 原生支持，无需改客户端）：
- 客户端每 15s POST /api/heartbeat，请求体带 modified_at（本地 strategy_timestamp）。
- 服务端在响应里带 strategy.config_options，客户端才写本地配置；不带则完全不动。
- id-whitelist 由客户端 connection.rs check_id_whitelist 在连接阶段强制执行。

二、包内容
----------
apimain            已编译二进制（linux/amd64，含补丁）
install.sh         升级脚本（备份二进制+db → 停服 → 替换 → 起服 → 自检）
rollback.sh        回滚到最近一次备份
strategy-sync.md   表结构、接口清单、可下发键、启用步骤、告警对照、回滚
SHA256SUMS         校验值

三、在你服务器上怎么用（120.55.88.185）
---------------------------------------
1) 上传并在临时目录解压：
   tar -xzf rustdesk-api-strategy-1.1.16-strategy.1-linux-amd64.tar.gz -C /root/rdpkg
   cd /root/rdpkg && sha256sum -c SHA256SUMS

2) 升级（会自动备份 /opt/rustdesk-api/apimain 与 data/rustdeskapi.db）：
   sudo ./install.sh
   # 只想先换文件不重启： sudo ./install.sh --no-restart

3) 此时策略是关闭状态：policy_version=0，/api/heartbeat 返回 {}，对现网零影响。
   验证：curl -s -X POST http://127.0.0.1:21114/api/heartbeat -H 'Content-Type: application/json' -d '{}'

4) 启用策略（管理接口要 header: api-token）：
   TOKEN=<网页后台登录后的 access_token>
   curl -s -X POST http://127.0.0.1:21114/api/admin/strategy/create \
     -H "api-token: $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"安全基线","is_default":1,"priority":10,
          "config_options":{"approve-mode":"password","enable-file-transfer":"N","enable-clipboard":"Y","access-mode":"full"}}'
   curl -s http://127.0.0.1:21114/api/admin/strategy/preview/1 -H "api-token: $TOKEN"   # 预览某台设备会收到什么

5) 访问控制（例：让设备 2 只允许 111111111 连）：
   curl -s -X POST http://127.0.0.1:21114/api/admin/strategy/saveRule \
     -H "api-token: $TOKEN" -H 'Content-Type: application/json' \
     -d '{"target_peer_id":2,"allow_all":0,"allow_peer_ids":["111111111"],"allow_user_ids":[]}'

6) 告警查看：
   curl -s "http://127.0.0.1:21114/api/admin/strategy/alarms?kind=10" -H "api-token: $TOKEN"

四、回滚
--------
   sudo ./rollback.sh
新版只新增 5 张空表（strategies / strategy_links / access_rules / sys_settings / audit_alarms），
旧二进制不认这些表也没有副作用，无需回滚数据库。

五、两点注意
------------
1) 现网 hbbs 是 --must-login N（/etc/rustdesk-server/server.conf 里 MUST_LOGIN=N），
   任何拿到公钥的客户端都能直接上线、绕过账号体系。要让“按账号控权”真正成立，需改成：
     sed -i 's/^MUST_LOGIN=.*/MUST_LOGIN=Y/' /etc/rustdesk-server/server.conf && systemctl restart hbbs
   注意这会把当前所有未登录客户端踢下线，属于变更操作，请自行安排窗口。
2) enforce 模式下策略每次心跳都下发，用户本地改设置 15 秒内会被改回；
   若想省配置写盘可切 lazy（POST /api/admin/strategy/setConfig {"mode":"lazy"}），
   代价是策略变更前用户可以临时绕过。

六、本包做过的验证（本机 127.0.0.1 临时实例 + 独立 sqlite）
----------------------------------------------------------
- 未配置策略时 heartbeat 返回 {}，5 张表首次使用时自动创建（无需改启动迁移代码）。
- 建默认策略后 heartbeat 返回 strategy.config_options + modified_at。
- 访问规则生效：下发 id-whitelist = 自身 + 允许集合；无规则且 user_id=0 时不下发。
- enforce 模式同版本号仍重复下发；lazy 模式同版本号返回 {}、版本变化才下发。
- POST /api/audit/alarm 落库成功，kind=10 → id_whitelist，可在 /api/admin/strategy/alarms 查到。
- 策略 update 只传部分字段不会清空其他字段。
- install.sh / rollback.sh 在伪部署目录跑通（备份、替换、回滚）。
