# AGENTS.md — gamevault-go-client

GameVault 的 Go + NSGo 跨端客户端（Windows / macOS / Android）。独立仓库，后续客户端开发都在此进行；
主仓 `SmallRob/gamevault` 的 `feat/nsgo-client-refactor` 已冻结。

## 硬约束

1. **工具链**：Go 1.27.5+；`go tool nsgo`（模块内 pin nsgo v0.8.0）；nsgo-ui / nsgo-game 版本见 `go.mod`。
2. **数据口径**：拿不到 = `null`/`nil` → UI「未知」，绝不补 0 / 编造；无数据报错，不返回 mock。
3. **错误优先**：NSGo `Resource` 出错时 `Get()` 仍返回旧值 → UI 必须先判 `Err()` 再读 `Get()`。
4. **分页**：列表（游戏库/多平台/成就/分类夹）必须分页渲染。
5. **启动游戏**：只拼 `steam://rungameid/<appid>` 交系统协议，不 spawn 进程、不执行 shell。
6. **外链**：只允许 `https`；经 `cx.OpenURL`。
7. **补丁**：只浏览索引与打开来源页，不自动下载/解压/覆盖游戏文件。
8. **离线索引**：`internal/datafiles/` 同步自主仓 `millennium-plugins/GameVault/assets/` 同名文件，
   更新后跑 `go tool nsgo test ./internal/datafiles/...`。
9. **AI Key**：只存本机存储，不入库、不上日志；请求只发往用户配置的接口。
10. **Android 更新**：只认 NSGo 专属清单前缀 `/gamevault/nsgo/mobile`（可改）；不复用旧 Capacitor `/gamevault/mobile`。
11. **桌面更新**：走 NSGo updater；不提交任何签名私钥；未配置 `nsgo.yaml updates.key/feed` 时如实显示未配置。

## 验证

```sh
go tool nsgo check
go tool nsgo test ./...                              # 64 项无头
go tool nsgo test -target windows -run TestVisual .  # 真实窗口视觉截图
go tool nsgo build -target windows_x64,macos_arm64,macos_x64,android_arm64
```
