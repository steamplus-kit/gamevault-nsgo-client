# GameVault Go Client

用 **一套 Go 代码** 实现的 GameVault 桌面/手机客户端（Windows、macOS、Android）：
UI 由 [NSGo](https://github.com/nsgo-dev/nsgo) 原生视图绘制，组件与交互语义来自
[`nsgo-dev/nsgo-ui`](https://github.com/nsgo-dev/nsgo-ui)，小游戏使用
[`nsgo-dev/nsgo-game`](https://github.com/nsgo-dev/nsgo-game) 的轻量包。
数据全部来自 GameVault `gv-core` 的只读 HTTP `localapi`（Bearer token），不登录、不上传。

> 本仓库由 `SmallRob/gamevault` 的 `feat/nsgo-client-refactor` 分支拆分而来；
> 原分支已冻结，后续客户端开发只在本仓库进行。

## 为什么不是「换一套 React 组件库」

- `nsgo-ui` 是 **NSGo 的 Go headless UI 组件库**，依赖 `nsgo v0.8.0`，**要求 Go 1.27.5+**。
- NSGo 把逻辑/响应式/布局放在 Go，各平台用原生视图（Windows Direct2D、macOS AppKit、Android 原生），
  因此桌面与手机共享同一份页面代码与设计 token。

## 目录

```
.
├─ main.go              # Root：agent bridge、自适应、主题 Watch、Shell
├─ nsgo.yaml            # 应用 id / 图标 / 目标平台（windows_x64, macos_arm64, macos_x64, android_arm64）
├─ assets/icon.svg      # 应用图标（NSGo 纯 Go 光栅化）
├─ internal/
│  ├─ api/              # localapi 契约模型 + HTTP 客户端（camelCase、12MB 上限、15s 超时、错误码）
│  ├─ theme/            # tokens.css 四个皮肤 + system → core.Theme / Palette
│  ├─ state/            # 信号 + Resource + 本地持久化（连接/主题/AI/消费/游戏记录/更新通道）
│  ├─ view/             # 共享 UI：外壳、概览、游戏库、详情、成就、多平台、分类夹、分析、设置、游戏、AI、更新…
│  ├─ games/*           # 9 个休闲游戏纯逻辑（2048/五子棋/贪吃蛇/数独/解压泡泡/象棋/赛博蛐蛐/飞机大战/钓鱼）
│  ├─ series|delisted|patches|spending|ai|update/ # 功能纯逻辑
│  └─ datafiles/        # 内嵌离线索引（绝版/系列别名/game-db/补丁）
├─ app_test.go          # nsgotest 无头用例 + 真实窗口视觉截图用例
└─ .github/workflows/ci.yml
```

## 功能

- **外壳**：手机底部 Tab（Android 使用系统 `BottomNavigationView`）、≥640 侧边 Rail、≥1080 完整侧边栏；每个分区保留自己的导航栈。
- **游戏库**：搜索、安装筛选（未知不归入任何一侧）、自适应封面墙（虚拟化分页）、列表视图。
- **游戏详情**：元数据三态、成就（未知 ≠ 未解锁、隐藏成就不剧透）、价格（分币种不混算）、卡牌/徽章（账号级数据不猜测）、Steam 商店/社区外链、**启动游戏**（仅拼 `steam://rungameid/<appid>`，不 spawn 进程）。
- **成就中心 / 多平台 / 分类夹 / 数据分析**：三态口径完整，分页渲染。
- **掌机模式**：大磁贴、仅已安装切换、方向键/Enter/PgUp·PgDn/F/L 操作。
- **系列收藏 / 绝版游戏 / 消费分析 / 游戏补丁**：离线索引 + 导入解析；补丁只浏览与打开 https 来源页（不自动下载/解压覆盖）。
- **AI 对话**：OpenAI 兼容接口（DeepSeek/智谱/通义/Kimi/豆包/OpenAI/自定义网关），SSE 流式；注入本机游戏库快照；配置与对话只存本机。
- **自动更新**：Android 走移动端清单（versionCode → 下载 → sha256 → `mobile.InstallPackage`），清单前缀可改；桌面接入 NSGo updater（需发布侧配置 `nsgo.yaml updates.key/feed` 与签名 `nsgo-update.yaml`）。
- **游戏大厅（9 个）**：2048、五子棋、贪吃蛇、数独、解压泡泡、象棋大战、赛博蛐蛐、飞机大战、钓鱼游戏。
- **设计 token**：`dark` / `light` / `blue` / `purple` + 跟随系统。

内置离线索引在 `internal/datafiles/`，同步源为主仓 `millennium-plugins/GameVault/assets/` 的
`delisted-index.json`、`series-aliases.json`、`game-db.json`、`patch-db.jsonl`；
更新后替换文件并保证 `go tool nsgo test ./internal/datafiles/...` 通过。

## 运行与调试

```sh
# 终端 A：起 localapi（GameVault 主仓）
cd core && cargo run --example serve
# 默认 http://127.0.0.1:8787 · token gv-dev-token（GV_CORE_PORT / GV_CORE_TOKEN 可覆盖）

# 终端 B：起客户端（本仓库根目录）
go tool nsgo dev                # 本机目标
go tool nsgo dev -target web    # 浏览器里跑
```

手机连桌面端：`GV_CORE_BIND=0.0.0.0 cargo run --example serve`，手机设置页填
`http://<PC内网IP>:8787` + 同一个 token。⚠ `0.0.0.0` = 把本机数据开到局域网，必须配 token。

## 验证

```sh
go tool nsgo check                                   # vet + catalog
go tool nsgo test ./...                              # 64 项无头
go tool nsgo test -target windows -run TestVisual .  # 真实窗口视觉截图（.nsgo/test/screenshots/）
```

## 构建与产物

```sh
go tool nsgo build -target windows_x64
go tool nsgo build -target macos_arm64,macos_x64
go tool nsgo build -target android_arm64
# 或一次全出：go tool nsgo build -target windows_x64,macos_arm64,macos_x64,android_arm64
```

产物在 `dist/releases/`（`*-setup.exe`、`*.dmg`、`*.apk` 及 `.sha256`）。

- Windows 主机可构建 `windows_x64`、`macos_arm64`、`macos_x64`、`android_arm64`（`macos_universal` 需 macOS `lipo`）。
- macOS 包未签名；Android APK 为调试签名，正式分发需配置签名与 `versionCode` 策略。
- CI：`.github/workflows/ci.yml`（headless 门禁 + Windows / macOS+Android 构建并上传产物）。

## 已知边界

- 旧版成就商店 / 赛季 / 游戏工具静态页、Steam 个人资料仪表盘、桌面托盘/全局快捷键未迁移。
- 补丁仅索引浏览与打开来源页；不自动下载/解压/覆盖游戏文件。
- 桌面自动更新需发布侧配置签名密钥与 `nsgo-update.yaml`；Android 更新清单默认
  `https://hub.leansoftx.com/gamevault/nsgo/mobile/{latest,unstable}.json`（不复用旧 Capacitor 清单）。
- 本地存储键：`gv.ai.*`、`gv.spending.*`、`gv.update.*`、`gv.games.*`，仅存本机。

## 约束提醒

- 资源（Resource）出错时会保留旧值：UI 必须先判 `Err()` 再读 `Get()`。
- 拿不到的数据保持 `null`/`nil`（UI 显示「未知」），绝不补 0、绝不编造。
- 列表分页是硬要求；无数据就报错，不返回 mock。
- 改模块路径/新增包时保持 `go tool nsgo check` 与全部测试通过。
