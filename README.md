> **个人定制 fork**：定制代码在 [`javboss-custom`](../../tree/javboss-custom) 分支；定制改动清单与提交记录见 [CUSTOMIZATIONS.md](./CUSTOMIZATIONS.md)。

<h1 align="center">JavBoss</h1>

<p align="center">本地 JAV/视频 管理一站式解决方案：自动扫描目录视频生成封面截图，识别 JAV 并抓取元数据，提供强大的视频和 JAV 检索功能，并通过内置 mpv 播放器快速播放。</p>

<p align="center">
  <a href="https://github.com/Solr159/JavBoss/releases"><img alt="Release" src="https://img.shields.io/github/v/release/Solr159/JavBoss?display_name=tag"></a>
  <a href="https://github.com/Solr159/JavBoss/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/Solr159/JavBoss?style=social"></a>
  <a href="https://github.com/Solr159/JavBoss/releases"><img alt="Platform" src="https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-1E88E5"></a>
  <a href="https://go.dev/"><img alt="Go" src="https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white"></a>
</p>

## 🛠️ 本 Fork 与上游的差异

个人定制 fork。定制代码在 [`javboss-custom`](../../tree/javboss-custom) 分支；`main` 保持与上游同步，本说明并列展示于此。完整清单与提交记录见 [CUSTOMIZATIONS.md](./CUSTOMIZATIONS.md)。

- **羁押**：番号级标记。被羁押番号在普通列表/搜索/随机中隐藏；侧栏「羁押」入口集中查看；卡片法槌按钮一键标记/解除。
- **随机入口 + 冷启动直达**：侧栏「随机」每次点击生成全新 seed；裸地址打开自动落入 JAV 随机栏目（刷新不换 seed，分享链接不受影响）。
- **JAV 按钮回默认顺序**：点侧栏「JAV」退出随机/羁押态，恢复默认"加入时间：近→远"。
- **移动端适配**：≤768px 侧边栏收进抽屉、顶栏控件紧凑化。
- **侧栏注销入口**：侧栏底部「注销」按钮，一键清会话回登录页（移动端抽屉内同样可用）。
- **刮削兜底链**：javbus → javdb → javdatabase →（无码组）avsox；javdb 取首个命中、请求间隔 3.5s；目录扫描跳过隐藏目录。
- **随机模式分页修复**：随机模式用全库 total，瀑布流可继续翻页。
- **监听模式可配**：`ipv6_listen` / `loopback_listen` 切换监听方式；当前部署只绑 `[::1]:8655`，公网唯一入口是 Caddy 反代的 HTTPS 域名（Let's Encrypt 证书，TLS-ALPN-01 自动签发与续期），HTTP 自动 308 跳转 HTTPS。
- **公网安全基线**：Host 白名单防 DNS rebinding（本机网卡地址自动放行，`allowed_hosts` 可扩展域名/通配）；登录失败锁定改递增退避（30s 起翻倍，封顶 15 分钟）；全站 `nosniff` / `X-Frame-Options: DENY` / `Referrer-Policy` 响应头。
- **自启与自愈**：macOS 为 javboss 与 Caddy 各挂 LaunchAgent；QNAP NAS 上为 `/etc/init.d/javboss-suite`（root）+ 持久分区 `/tmp/config/autorun.sh` 开机自启，内置 watchdog 每 30s 巡检、崩溃/被 kill 自动拉起（`/etc` 在 QNAP 上重启即还原，故启动脚本与钩子放在持久分区 `/share/Web/javboss/` 与配置分区）。
- **ffmpeg 9 兼容**：截图/预览参数按 ffmpeg 版本自适应（≥5.1 用 `-fps_mode passthrough`，替代已移除的 `-vsync`）。
- **登录页品牌**：标题改为中性办公风格名称（去敏感化），移除密码找回区块。
- **译名演员名转换**：标题翻译提示词将假名/外文演员名转写为中文常用写法（上游默认人名原样保留）。
- **有码状态三态化**：`is_uncensored` 枚举化（0 有码 / 1 无码 / 2 破解 / NULL 未知）；列表与详情页徽标三态（破解=琥珀色「破解」）；片商作品类型筛选与编辑/刮削设置下拉增「破解」；目录级批量归属（Demask→破解、MASK→有码）；API 兼容旧 true/false。
- **数字前缀厂牌码解析**：`016dht-0282-C` 一类文件名不再丢失数字前缀（`016DHT-282` 优先、旧写法兜底），修复大批文件无法关联条目。
- **缩略图自愈**：启动时全库补漏 + 目录扫描对缺缩略图的老视频重新入队（另提供 `POST /videos/thumbnails/rebuild`），后台队列丢任务不再留灰卡片。
- **演员中文名兜底**：第三方源给不出中文名时分级结算——汉字名直接简体化落库、假名名交本地 LLM 转写、同值结果也写库以终止空转重试；列表不再大面积显示日文。
- **内网直连白名单**：manual 代理模式下私网/回环地址（10/8、172.16/12、192.168/16、127/8、::1 等）直连、不绕代理；本机 llama 翻译等内网服务少一跳且不依赖 Clash 在线，外网目标照走代理。
- **写锁竞争修复**：SQLite 连接池单连接串行 + 保存接口重试退避，消除后台任务并发时的 `database is locked`。
- **上游同步**：已跟进上游 #544–#549（刮削任务流重构、前端性能与重构），冲突适配保留全部定制语义。

## 为什么选择 JavBoss？

- 零配置开箱即用，小白也能轻松上手。

- 横跨 Windows、MacOS、Linux 三大平台，也支持通过 Docker 部署在 NAS 中长期运行。

- 视频扫描、刮削、管理、播放等全链路完全自研，不被第三方软件卡脖子。

- 针对 JAV 场景进行深度定制，体验远超 `JAV刮削器` + `通用媒体库` 的常规组合。

- 可在 `视频` 和 `JAV` 两种运行模式之间自由切换，既是一个专业的 JAV 管理软件，也可作为通用视频管理软件使用。

- 深度集成 MPV 播放器，支持播放进度条预览，视频截图书签等高级功能。

- 接入 CloudDrive2 api，配合自带的 Chrome 扩展可实现任意网站点击磁力链接直接下载到本地。

- 零侵入式设计，运行数据单独存放，充分尊重用户视频目录，不做任何修改。

- 简单直观的 UI 设计，基本不需要任何使用文档，打开就知道怎么用。

> **作者比较懒，不喜欢写文档，实际上此软件还有批量删除视频、手动刮削、目录整理、导出 nfo 和封面等高级功能，请用户使用过程中自行挖掘。**

## 快速开始

### 1. 选择安装方式

#### 方式一：命令行一键安装

<dl>
<dd>

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/Solr159/JavBoss/main/scripts/install.ps1 | iex
```

Linux / macOS：

```bash
curl -fsSL https://raw.githubusercontent.com/Solr159/JavBoss/main/scripts/install.sh | bash
```

安装脚本会自动下载对应系统的最新版发布包，完成安装后启动 JavBoss。

以后每次打开：

- Windows：双击桌面的 `JavBoss` 快捷方式，或在开始菜单中搜索 `JavBoss`。
- Linux / macOS：打开终端运行 `javboss`。

<details>
<summary>点击查看默认安装位置</summary>

- Windows：`C:\Users\你的用户名\AppData\Local\JavBoss` （右键点击桌面快捷方式 -> 属性 -> 打开文件所在位置 即可快速定位）
- Linux：`~/.local/share/javboss`
- macOS：`~/Applications/JavBoss`

</details>

</dd>
</dl>

#### 方式二：手动下载

<dl>
<dd>

点击下载对应系统的最新版发布包并解压：

- [Windows](https://github.com/Solr159/JavBoss/releases/download/v2.2.1/javboss-v2.2.1-windows-x86_64.zip)
- [Linux](https://github.com/Solr159/JavBoss/releases/download/v2.2.1/javboss-v2.2.1-linux-x86_64.zip)
- [macOS-x86_64](https://github.com/Solr159/JavBoss/releases/download/v2.2.1/javboss-v2.2.1-macos-x86_64.zip)（适用于 Intel 芯片的 macOS）
- [macOS-arm64](https://github.com/Solr159/JavBoss/releases/download/v2.2.1/javboss-v2.2.1-macos-arm64.zip)（适用于 M 芯片的 macOS）

也可以前往 [Releases](https://github.com/Solr159/JavBoss/releases) 页面查看所有版本。

下载解压后启动程序：

- Windows：双击 `javboss.exe`。首次运行可能会被 SmartScreen 阻止，点击“更多信息” -> “仍要运行”。
- macOS：打开终端运行 `javboss.command`。
- Linux：打开终端运行 `javboss`。

</dd>
</dl>

#### 方式三：Docker 部署

<dl>
<dd>

docker-compose.yaml（建议放在单独的目录中）：

```yaml
services:
  javboss:
    image: ghcr.io/solr159/javboss:latest
    container_name: javboss
    network_mode: host
    command: ["./javboss", "-port", "8655"]
    environment:
      JAVBOSS_PROXY_HOST_GATEWAY: "0"
    volumes:
      - ./data:/app/data
      - ./media:/host:ro
    restart: unless-stopped
```
**v2.1.0 版本此 yaml 文件有所变化，老用户请即时更新**

启动：

```bash
docker compose up -d
```

示例仅将媒体目录只读挂载到 `/host`。请将 `./media` 替换为实际媒体目录，在容器中使用 `/host` 下的相对目录结构。仅对需要整理写入的目录移除 `:ro`。

以上镜像来自上游。自行构建本分支时，ThePornDB 需要单独配置令牌，参见 [本地配置与隐私](CUSTOMIZATIONS.md#本地配置与隐私)。

Docker 部署下默认只能使用网页播放器，如需使用 MPV 可参考[Client 模式](#client-模式)。


</dd>
</dl>

</br>

**浏览器访问地址：`http://localhost:8655`，登录密码为 `admin`，可在`设置`->`安全`中修改。</br>**
**Docker 部署默认支持局域网设备访问，其他部署方式可在`设置`->`网络与代理`中手动开启。</br>**
**Windows 启动后程序位于右下角系统托盘中，macOS 启动后程序位于顶部菜单栏。**

### 2. 添加本地目录

点击左下角`设置` -> `目录管理`，添加存放视频的本地文件夹。

视频扫描入库、封面截图生成、JAV 刮削会在后台持续运行，刷新页面或点击侧边栏视频、JAV 等选项查看当前进度。

**注意事项：**
  - 能够正常访问外网是获取 JAV 数据的前提。
  - JavBoss 只会读取不会主动修改目录里的任何内容，请放心添加。
  - 演员详情、厂商、系列等信息刚开始时缺失是正常现象，JavBoss 会在后台逐渐补齐（补齐速度：演员≈厂商>系列）。

## 目录扫描和 JAV 刮削说明

**Q：一次完整的目录扫描会做什么？**

A：遍历目录及其子目录，同步新增、变更和删除的视频文件记录，自动生成视频截图，下载缺失的 JAV 封面，未刮削的视频会尝试刮削，已刮削的视频会检查是否有信息缺失并尝试补全。

**Q：什么时候需要再次进行扫描？**

A：新增、删除、移动、重命名或修改视频文件后，需要再次扫描以同步视频库；部分视频如果刮削失败，也可以再次扫描重试。启用自动扫描后可等待下一轮扫描，或点击 `手动扫描` 立即同步。


## 如何升级版本

从 **v2.1.4** 起，可在应用内通过 `设置` → `检查更新` 直接升级到新版本（Docker 部署除外）。以下旧更新方式仍然可用：

<details>
<summary>旧版本及 Docker 更新说明（点击展开）</summary>

<br>

**一键安装用户**

先退出正在运行的 JavBoss，然后重新执行一键安装命令即可升级。

**手动下载用户**

下载并解压新版本后，将旧版本目录中的 `data/` 文件夹复制到新版本目录，然后启动新版本。

**Docker 用户**

进入 `docker-compose.yaml` 所在目录，拉取新镜像并重启：

```bash
docker compose pull
docker compose up -d
```

</details>

## Chrome 扩展说明

`JavBoss 助手` 是随程序包一起发布的可选 Chrome 扩展，目前支持以下功能：

- **手动刮削辅助回填**：手动刮削时可点击跳转外部网站，进入影片详情页后，点击页面右下角的“回填到 JavBoss”，即可自动提取影片信息，返回 JavBoss 检查并保存。
- **JavDB 辅助跳转**：在各个卡片中点击 JavDB 图标，可直接跳转到对应详情页。此功能默认开启，关闭后跳转到搜索页。
- **显示已拥有状态**：在外部网站的影片列表和详情页标记“已拥有”，此功能默认开启，可在扩展中关闭。
- **磁力下载**：开启扩展中的“启用磁力下载”后，在任意网页点击磁力链接，确认即可提交到 JavBoss 下载队列，通过 CloudDrive2 创建云端离线任务并下载到本地。使用前需在 JavBoss 的“下载”→“下载设置”中配置 CloudDrive2 和本地下载目录。

**连接设置：**`显示已拥有状态`和`磁力下载`需要先连接 JavBoss：

1. 在 JavBoss 的“全局设置”→“安全”→“浏览器扩展 API 令牌”中新建令牌并复制。
2. 点击浏览器工具栏中的“JavBoss 助手”，在“连接设置”中填写 JavBoss 访问地址和 API 令牌，点击“测试连接”确认可用。
3. 按需开启功能，设置修改后自动保存。

扩展不是必须的，有以上需要的可[点击此处](https://github.com/Solr159/JavBoss/releases/download/v2.2.0/javboss-browser-extension-v0.15.2.zip)下载。


## Client 模式

**备注：此模式的目的是让用户在远程访问 JavBoss 时，可以使用本地的 MPV 播放器（比如 JavBoss 通过 docker 部署在 NAS 中，在某个局域网 PC 里访问）。**

Client 模式可以让本机的 JavBoss 充当远程 JavBoss 的反向代理，浏览远程媒体库并使用本机 MPV 播放视频，同时支持本地播放器设置及截图自动同步。

使用此模式需要在本地安装 JavBoss，然后在程序目录的 `config.toml` 中设置远程 JavBoss Server 地址，之后正常启动 JavBoss 即可：

```toml
server_url = "http://192.168.1.100:8655"
```

也可以通过加上命令行临时参数 `--server-url http://192.168.1.100:8655` 启动。

## Q&A

- Q: 使用时要一直确保外网访问通畅吗？
- A: JavBoss 所有的信息读取来源于 `data/` 目录，已经看到的信息都是永远离线可用的。无法访问外网意味着 JavBoss 无法做后续的 JAV 信息的抓取和更新，已入库的信息不受影响。

<br>

- Q: 新下载的视频怎么入库？想删除一些视频怎么办？
- A: 直接在目录里面操作，然后需要重新触发一次扫描，参考上方的 `目录扫描和 JAV 刮削说明`。

<br>

- Q: 目录整理或者文件重命名之后重新扫描，会导致视频卡片的标签和播放次数等信息丢失吗？
- A: 不会，这些信息是绑定的视频文件唯一指纹，只要还是同一个文件就不会丢失。

<br>

- Q: 换电脑时怎么迁移？
- A: 在新电脑下载对应系统的 `javboss`，然后将旧电脑的`data/`目录复制到新电脑的 `javboss` 目录下即可。（如果视频目录路径也发生了变化，请在目录管理中点击编辑进行调整）

<br>

- Q: 怎么修改启动端口？
- A: 找到程序目录里的 `config.toml` 文件，修改其中 port 的值更换启动端口。

## 开发者文档

开发环境、常用命令及项目结构请参阅 [DEVELOPMENT.md](DEVELOPMENT.md)。

## 风险提示与免责声明

- 本项目是本人在学习 Go 语言期间开发的练手项目，仅供学习与交流。
- 使用本项目时，请遵守所在国家或地区的法律法规。
- 请勿将本项目用于任何商业用途。
- 用户应自行承担使用本项目产生的一切后果，开发者不对用户的任何使用行为承担法律责任。
