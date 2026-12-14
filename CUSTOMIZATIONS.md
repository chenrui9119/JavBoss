# 定制说明（相对上游 Solr159/JavBoss）

本 fork 的定制集中在 **`javboss-custom` 分支**（基于上游 `ee68278` / #528，并已合并同步上游 to `57f2542` / #535）。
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
| 8 | **ipv6_listen 配置** | 服务可仅监听 IPv6（`[::1]:8655`），配置项进 `config.toml` / 设置 API |
| 9 | **登录页品牌** | 登录页标题改为「考勤系统」，移除密码找回区块 |

## 提交列表（`git log ee68278..javboss-custom`）

1. `feat: ipv6_listen 配置项,服务可仅监听 IPv6([::1])`
2. `fix: 刮削兜底链加 javdatabase/avsox;javdb 取首个命中并放宽请求间隔;目录扫描跳过隐藏目录`
3. `fix: 随机模式分页与 total 语义,瀑布流随机可翻页`
4. `feat: 羁押功能——番号级标记,普通浏览隐藏,侧栏集中查看,卡片一键标记/解除`
5. `feat: 体验改进——登录页品牌、移动端抽屉与顶栏紧凑、羁押/随机侧栏入口、冷启动直达随机、JAV 按钮回默认顺序`
6. `merge: 同步上游 main(#532-#535),保留 custody 参数序列化`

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