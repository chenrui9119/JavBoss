# 定制说明（相对上游 Solr159/JavBoss）

本 fork 的定制集中在 **`javboss-custom` 分支**（基于上游 #528 之后，合并同步至上游 #537，
其后以 cherry-pick 方式跟进上游 #544–#549 并在其上继续定制；历史曾统一改写措辞，提交号以 `git log` 为准）。
`main` 分支保持与上游一致，仅多出本文件。

## 功能改动一览

| # | 功能 | 说明 |
|---|------|------|
| 1 | **羁押** | 番号级标记：被羁押的番号在普通列表/搜索/随机中隐藏；侧栏「羁押」入口集中查看（顶部提示条可返回）；卡片法槌按钮一键标记/解除；URL 支持 `?custody=1`。后端 `jav.custody` 列 + `GET /jav?custody=exclude\|only\|all` + `PUT /jav/items/:id {"custody":bool}` |
| 2 | **随机栏目 + 冷启动直达** | 侧栏「随机」按钮每次点击生成全新 seed 进入随机列表；裸地址打开（无任何 URL 参数）自动落入 JAV 随机栏目并生成新 seed；刷新不换 seed，分享链接/回退不受影响 |
| 3 | **JAV 按钮回默认顺序** | 点侧栏「JAV」退出随机/羁押态，恢复默认"加入时间：近→远"排序 |
| 4 | **移动端适配** | ≤768px：侧边栏收进抽屉（汉堡按钮）、顶栏控件紧凑换行、搜索框独占一行 |
| 5 | **刮削兜底链** | javbus → javdb → **javdatabase** →（无码组再 + avsox）；javdb 取第一个命中（原"恰好 1 个"逻辑误判 not_found）；javdb 请求间隔 500ms → 3500ms 防 429 |
| 6 | **目录扫描修复** | WalkDir 跳过 `.` 开头目录（避免 `.@__thumb/` 缩略图被当正片） |
| 7 | **随机模式分页** | 随机模式下 total 用全库数、瀑布流可继续翻页（原 hasMore 恒假） |
| 8 | **ipv6_listen 配置** | 服务监听 IPv6 通配地址（`[::]:8655`），双栈（同时接受 IPv4 映射连接），配置项进 `config.toml` / 设置 API |
| 9 | **登录页品牌** | 登录页标题改为中性办公风格名称（去敏感化），移除密码找回区块 |
| 10 | **公网暴露基线加固** | Host 白名单中间件（防 DNS rebinding，回环/本机网卡地址自动放行，`allowed_hosts` 配置可加域名，支持 `*.suffix` 通配）；登录失败锁定改递增退避（30s 起翻倍，上限 15 分钟）；全站安全响应头（nosniff / X-Frame-Options: DENY / Referrer-Policy）；LAN 开关切换保持地址族；ffmpeg ≥8 不再认 `-vsync`，截图参数按版本自适应（`-fps_mode passthrough`） |
| 11 | **TLS 域名访问** | Caddy 反代 `<your-domain>`（AAAA-only）→ `127.0.0.1:8655`；Let's Encrypt 证书走 TLS-ALPN-01（443）自动签发续期；域名已加入 `allowed_hosts`；HTTP 自动 308 跳 HTTPS，会话 cookie 自动获得 `Secure` |
| 12 | **回环绑定 + 自启** | `loopback_listen=true` 时只绑 `[::1]:8655`（公网入口收敛到 Caddy 的 80/443，GUA:8655 关闭）；javboss 与 caddy 各有一个 LaunchAgent（`com.javboss.server` / `com.caddy.server`），开机自启、异常退出自动拉起；托盘「退出程序」则保持停止 |
| 13 | **侧栏注销入口** | 侧栏底部（设置之下、分隔线区隔）新增「注销」按钮：调用 `POST /auth/logout` 吊销会话后回到登录页；移动端抽屉内同样可见 |
| 14 | **译名演员名转换** | 标题翻译提示词改为：假名/外文演员名转写为中文常用写法（汉字表记或通行译名），上游默认提示词为「人名保持原样不改动」 |
| 15 | **有码状态三态化** | `is_uncensored` 枚举化：0 有码 / 1 无码 / 2 破解（NULL 未知）；列表与详情页徽标三态（破解=琥珀色「破解」）；片商作品类型筛选与编辑/刮削设置下拉增「破解」；目录级批量归属规则（Demask→破解、MASK→有码）；API 线协议兼容旧 true/false |
| 16 | **数字前缀厂牌码解析** | `016dht-0282-C` 一类文件名不再丢失数字前缀：候选 `016DHT-282` 优先、旧写法兜底，修复大批文件无法关联条目 |
| 17 | **缩略图自愈** | 启动时全库扫描，screenshot 目录缺失/为空即重新入队（`POST /videos/thumbnails/rebuild` 亦可用）；目录扫描对"文件未变但缩略图缺失"的老视频补入队。修复后台队列内存态丢任务、重扫不补的灰卡片问题 |
| 18 | **演员中文名兜底与结算策略** | AVWiki/javdatabase/javmodel 三源都给不出中文名时分级结算：汉字名经内置简体化直接落库；假名名交已配置翻译模型转写（提示词要求假名必须转汉字、不得原样返回）；同值结果也写库以终止每轮空转重试。兜底仅在库内 `chinese_name` 确为空时触发；缺名名单放宽为「chinese_name 为空即入列」，不再被 solo 可见性内连接过滤挡住 | 
| 20 | **内网直连白名单** | manual 代理模式下私网/回环地址直连不绕代理：NAS 调本机 llama.cpp 翻译不再经 Clash 7890 中转，Clash 离线不影响翻译；外网目标行为不变 |
| 19 | **写锁竞争修复** | SQLite 连接池由不限连接改为单连接串行（`SetMaxOpenConns(1)`），扫描/补全/缩略图/保存不再跨连接抢写锁；保存类接口另加 `database is locked` 重试退避兜底 |

## 提交列表（`git log ee68278..javboss-custom`）

1. `feat: ipv6_listen 配置项,服务可仅监听 IPv6([::1])`
2. `fix: 刮削兜底链加 javdatabase/avsox;javdb 取首个命中并放宽请求间隔;目录扫描跳过隐藏目录`
3. `fix: 随机模式分页与 total 语义,瀑布流随机可翻页`
4. `feat: 羁押功能——番号级标记,普通浏览隐藏,侧栏集中查看,卡片一键标记/解除`
5. `feat: 体验改进——登录页品牌、移动端抽屉与顶栏紧凑、羁押/随机侧栏入口、冷启动直达随机、JAV 按钮回默认顺序`
6. `merge: 同步上游 main(#532-#535),保留 custody 参数序列化`
7. `feat: 公网暴露基线加固——Host 白名单防 rebinding、双栈监听、递增登录锁定、安全响应头、ffmpeg9 截图兼容`
8. `feat: TLS 域名访问——Caddy 反代 <your-domain>,TLS-ALPN-01 签证,allowed_hosts 加域名`
9. `feat: loopback_listen 只绑 [::1];javboss/caddy LaunchAgent 自启(launchd 监管)`
10. `feat: 侧栏底部注销入口——清会话回登录门`
11. `fix: 标题翻译演员名——假名/外文名转写中文常用写法（上游默认提示词为人名原样保留）`
12. `feat: 有码状态三态化——is_uncensored 枚举化 + 列表/详情三态徽标、筛选与下拉`
13. `fix: 存量测试失败与迁移类型偏差对齐——schema 期望、'..' 前缀目录扫描、provider 期望、javdb 歧义回退`
14. `merge: 同步上游 #536 刮削任务可视化与 #537 任务管线重构（迁移改号避让 custody）`
15. `fix: 列表页徽标按状态区分无码/破解`
16. `fix: 随机模式瀑布流可下拉（hasMore 去 random 闸门、offset 随页递增、total 用全库数）`
17. `fix: 刮削任务展开白屏（Details 补回上游 TaskResult/TaskSteps 重构）`
18. `fix: 随机模式"加载更多"失效（loadMore 的 random 短路移除）`
19. `feat: 缩略图自愈——启动全库补漏 + 扫描补入队 + rebuild 接口`
20. `feat: 演员中文名 LLM 兜底翻译`
21. `fix: 演员保存偶发 database is locked 加重试退避`
22. `fix: db 连接池单连接串行消除写锁竞争（含 schema 测试嵌套 rows 死锁修复）`
23. `perf: 演员名 LLM 兜底仅在库内中文名确实为空时调用，消除每轮重复翻译`
24. `feat: 内网地址直连不走 manual 代理（llama 翻译等 LAN 目标不再绕 7890）`
25. `fix: 缺名演员补全名单放宽——chinese_name 为空即入列，不再被 solo 可见性过滤挡住`
26. `perf: 演员名结算策略——汉字名直接简体化、假名名走 LLM、同值写库终止空转重试`
27. `feat: 演员名转写提示词要求假名必须转汉字；存量 29 个假名名批量转写落库`

## 公网暴露基线（IPv6 直连场景）

- 监听（当前部署）：`loopback_listen=true` → 只绑 `[::1]:8655`；公网唯一入口是 Caddy 的
  `*:80`/`*:443`。GUA:8655 与 127.0.0.1:8655 均不通（设计如此）。
  备用模式：`loopback_listen=false` + `ipv6_listen=true` → `[::]:8655` 双栈直连。
- Host 白名单：请求 Host（或反代 `X-Forwarded-Host`）必须是回环名、本机网卡地址（含 GUA，30s 自动刷新）或 `allowed_hosts` 配置项；否则 403。浏览器扩展请求与 Bearer 令牌请求不受此限。
- 添加域名/反代/Tailscale 主机名：设置 `allowed_hosts`（逗号分隔，支持 `*.example.com` 通配、`*` 全放行），改后需重启。
  ```bash
  sqlite3 data/javboss.db "INSERT INTO config(key,value,updated_at,created_at) VALUES('allowed_hosts','jav.example.com,*.ts.net',datetime('now'),datetime('now')) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=datetime('now');"
  ```
- 登录防爆破：同一客户端 5 次失败锁 30s，此后每次再触发锁定时长翻倍（60s→2m→…→15m 封顶），成功登录即清零。
-  TLS（2026-12-15 已落地）：Caddy 反代 `https://<your-domain>` → `[::1]:8655`，
  配置文件 `/opt/homebrew/etc/Caddyfile`（透传 `Host`/`X-Forwarded-Host`/`X-Forwarded-Proto`）。
  证书为 Let's Encrypt，经 **TLS-ALPN-01（443 端口）** 签发（校园网 80 未必可达，Caddy 自动选择），
  到期自动续期。DNS 由 `~/duckdns/update.sh`（launchd `com.workbuddy.duckdns`，每 5 分钟）
  维护 AAAA 记录。

- QNAP NAS 自启（2026-12-21 起）：`/etc/init.d/javboss-suite`（root，起 javboss+caddy+watchdog）+ 持久配置分区
  `/tmp/config/autorun.sh`（= mmcblk0p6，init_nas.sh 开机检测执行，Misc Autorun=TRUE）开机拉起套件；
  `/etc` 为重启即还原的 tmpfs，故脚本本体在 `/share/Web/javboss/javboss-suite.sh`；watchdog 每 30s 巡检补活。
- 自启（LaunchAgent，macOS 备用通道——**2026-12-22 已随本地部署整体删除**，plist 原在 `~/Library/LaunchAgents/`；NAS 为唯一部署）：
  - `com.javboss.server`：跑 `~/Applications/JavBoss/javboss`，带 `JAVBOSS_SERVICE=1`
    （该环境变量让二进制跳过"再 fork 一个脱离终端的子进程"，使 launchd 能直接监管）。
  - `com.caddy.server`：跑 `caddy run --config /opt/homebrew/etc/Caddyfile`。
  - 语义：开机自启；崩溃/被 kill → 自动重启；托盘「退出程序」（exit 0）→ 保持停止。
  ```bash
  # 查看状态
  launchctl print gui/$(id -u)/com.javboss.server | head -5
  # 停止并移出（不会再自动拉起）
  launchctl bootout gui/$(id -u)/com.javboss.server
  # 重新加载
  launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/com.javboss.server.plist
  # 立即重启
  launchctl kickstart -k gui/$(id -u)/com.javboss.server
  ```

## 本地构建/部署备注（macOS 个人环境）

```bash
# 后端(需 GOTOOLCHAIN=auto + 代理;codesign 防止 macOS Killed:9)
go build -ldflags "-s -w -X main.buildMode=release -X javboss/internal/common.Version=v2.2.0" -o /tmp/javboss-new ./cmd/server
codesign --force --sign - /tmp/javboss-new

# 前端
cd web && npm install && npm run build
# 产物部署到 ~/Applications/JavBoss/web/dist
```

注意：**release 的 ldflags 决定默认端口 8655**（不带则按 dev 用 17654）。


## QNAP NAS 部署备注（2026-12 起的主部署位）

- 部署目录 `/share/Web/javboss/`：`javboss`（linux/amd64 交叉编译，zig cc）+ `caddy` + `web/dist` + `data/javboss.db` + `Caddyfile`；
  `/etc/init.d/javboss-suite`（root 起 80/443）管理 javboss 与 caddy。
- 出网代理：NAS 直连境外站不通，配置表 `proxy_mode=manual / proxy_host=<Mac LAN IP> / proxy_port=7890`
  借 Mac 的 Clash 出网；**Mac 的 LAN IP 变化需同步改配置并重启**。
- 重启纪律：`kill -9` 后残留的 `-wal/-shm` 会让下一次启动报 `open database: enable WAL: SQL logic error` 静默退出；
  流程 = kill -9 → `rm -f data/javboss.db-wal data/javboss.db-shm` → suite start。
- 真实日志在 `logs/javboss.log`（lumberjack 轮转）；同目录外层 `javboss.log` 只是 init 脚本的 stdout 重定向。
- 密码/配置热改工具 `cmd/dbpatch`（随仓库）：`dbpatch <db> key=value...`、`!password_hash=<hash>`、`show-password-hash`；
  改 hash 后需重启进程才生效（auth 缓存）。

## 本地配置与隐私

ThePornDB 需要自行设置环境变量 `JAVBOSS_THEPORNDB_TOKEN`，重启后生效。未配置时该来源会提示缺少令牌，其他来源无需设置。请勿将令牌提交到 Git 或分享完整的 Compose 展开结果。

`compose.local.yaml` 默认将项目下的 `media/` 只读挂到 `/host`。已有用户请先设置 `JAVBOSS_MEDIA_DIR` 指向媒体目录，并将容器内的媒体路径调整为相对于 `/host` 的路径。需要整理或写入文件时，可显式设置 `JAVBOSS_MEDIA_READ_ONLY=false`。本地 Compose 仍使用主机网络。
