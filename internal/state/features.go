package state

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/SmallRob/gamevault-go-client/internal/update"
)

// 功能相关的本地存储键（AI Key 只存本机，不上传）。
const (
	KeyAIConfig      = "gv.ai.config"
	KeyAIMessages    = "gv.ai.messages"
	KeySpending      = "gv.spending.records"
	KeySpendingSrc   = "gv.spending.source"
	KeySpendingAt    = "gv.spending.importedAt"
	KeyUpdateBase    = "gv.update.base"
	KeyUpdateChannel = "gv.update.channel"
	KeyUpdateAuto    = "gv.update.auto"
)

func updateChannel(cx *core.Scope) string {
	if v, ok := cx.Storage().GetItem(KeyUpdateChannel); ok && (v == "stable" || v == "unstable") {
		return v
	}
	return update.DefaultChannel(update.AppVersion)
}

// SaveUpdateChannel 持久化更新通道（stable / unstable，未知值当 stable）。
func (s *State) SaveUpdateChannel(ch string) {
	if ch != "unstable" {
		ch = "stable"
	}
	_ = s.Cx.Storage().SetItem(KeyUpdateChannel, ch)
	s.UpdateChannel.Set(ch)
}

// UpdateBase 返回移动端更新清单前缀（默认现有 hub 服务；测试可经存储覆盖）。
func (s *State) UpdateBase() string {
	if v, ok := s.Cx.Storage().GetItem(KeyUpdateBase); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return update.DefaultBase
}
