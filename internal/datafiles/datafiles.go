// Package datafiles 内嵌随客户端分发的离线索引（零网络）。
//
// 文件拷贝自 millennium-plugins/GameVault/assets/（单一事实源仍在插件侧；
// datafiles_test.go 会校验两份逐字节一致，防止漂移）：
//   - delisted-index.json  绝版/已移除应用索引
//   - series-aliases.json  系列别名表
//   - game-db.json         厂商 / 系列 → appid 清单
//   - patch-db.jsonl       游戏补丁索引（每行一款游戏）
package datafiles

import _ "embed"

//go:embed delisted-index.json
var DelistedIndex []byte

//go:embed series-aliases.json
var SeriesAliases []byte

//go:embed game-db.json
var GameDB []byte

//go:embed patch-db.jsonl
var PatchDB []byte
