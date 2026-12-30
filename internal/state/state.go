// Package state 持有客户端的响应式状态与 localapi 资源。
//
// 数据口径（AGENTS.md §3.1）：拿不到就是 nil（UI 显示「未知」），绝不补 0；
// 没有数据就显示错误或空态，不返回 mock。
package state

import (
	"context"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/update"
)

// 持久化键（与设置页输入一一对应）。
const (
	KeyBaseURL = "gv.baseUrl"
	KeyToken   = "gv.token"
	KeyGog     = "gv.gog"
	KeyTheme   = "gv.theme"
	KeyLibView = "gv.libView"
)

// 分页步长（避免一次渲染上千张卡片，AGENTS.md §3.4c.31）。
const (
	LibraryPageSize     = 60
	PlatformPageSize    = 40
	AchievementPageSize = 60
)

// Config 是 localapi 连接配置（所有字段可比较，直接作 Resource 的 source 键）。
type Config struct {
	BaseURL string
	Token   string
	Gog     string
}

// Valid 判断配置是否能发起请求。
func (c Config) Valid() bool { return strings.TrimSpace(c.BaseURL) != "" }

// State 是整个应用的响应式状态（全部挂在 root scope 上）。
type State struct {
	Cx *core.Scope

	Config *core.Signal[Config]
	Theme  *core.Signal[string]

	// 游戏库页
	LibView      *core.Signal[string] // wall / list
	Search       *core.Signal[string]
	Filter       *core.Signal[string] // all / installed / not-installed
	LibraryLimit *core.Signal[int]

	// 多平台页
	PlatformSearch *core.Signal[string]
	PlatformSource *core.Signal[string] // all / epic / xbox / gog / ea / ubisoft / other
	PlatformLimit  *core.Signal[int]

	// 成就中心
	AchievementQuery *core.Signal[string]
	AchievementLimit *core.Signal[int]

	// 当前激活的顶部 Tab（0..4）
	Tab *core.Signal[int]

	// RefreshTick 在「刷新全部」时递增，供依赖其他资源的派生资源当作 source 键。
	RefreshTick *core.Signal[uint64]

	// 休闲游戏记录（持久化到本机存储，不上传）
	Best2048     *core.Signal[int]
	BestSnake    *core.Signal[int]
	BestBubbles  *core.Signal[int]
	SudokuSolved *core.Signal[int]
	GomokuWins   *core.Signal[int]
	GomokuLosses *core.Signal[int]
	// 其余四个游戏的本机记录
	XiangqiWins   *core.Signal[int]
	XiangqiLosses *core.Signal[int]
	CricketWins   *core.Signal[int]
	BestAircraft  *core.Signal[int]
	BestFishing   *core.Signal[int]

	// 应用更新（Android 自研移动端清单；桌面端走 NSGo updater）
	UpdateChannel  *core.Signal[string]
	UpdateManifest *core.Signal[*update.Manifest]

	Core        *core.Resource[api.CoreInfo]
	Root        *core.Resource[api.SteamRoot]
	Library     *core.Resource[[]api.GameEntry]
	Collections *core.Resource[[]api.Collection]
	Platforms   *core.Resource[[]api.PlatformEntry]
}

func loadItem(cx *core.Scope, key, def string) string {
	if v, ok := cx.Storage().GetItem(key); ok {
		return v
	}
	return def
}

func loadItemNonEmpty(cx *core.Scope, key, def string) string {
	if v, ok := cx.Storage().GetItem(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return def
}

// New 在 root scope 上创建状态并启动资源加载。
func New(cx *core.Scope) *State {
	cfg := core.NewSignal(cx, Config{
		BaseURL: loadItemNonEmpty(cx, KeyBaseURL, api.DefaultBaseURL),
		Token:   loadItem(cx, KeyToken, api.DefaultToken),
		Gog:     loadItem(cx, KeyGog, ""),
	})
	libView := loadItemNonEmpty(cx, KeyLibView, "wall")
	if libView != "wall" && libView != "list" {
		libView = "wall"
	}
	themeMode := loadItemNonEmpty(cx, KeyTheme, "dark")

	s := &State{
		Cx:               cx,
		Config:           cfg,
		Theme:            core.NewSignal(cx, themeMode),
		LibView:          core.NewSignal(cx, libView),
		Search:           core.NewSignal(cx, ""),
		Filter:           core.NewSignal(cx, "all"),
		LibraryLimit:     core.NewSignal(cx, LibraryPageSize),
		PlatformSearch:   core.NewSignal(cx, ""),
		PlatformSource:   core.NewSignal(cx, "all"),
		PlatformLimit:    core.NewSignal(cx, PlatformPageSize),
		AchievementQuery: core.NewSignal(cx, ""),
		AchievementLimit: core.NewSignal(cx, AchievementPageSize),
		Tab:              core.NewSignal(cx, 0),
		RefreshTick:      core.NewSignal(cx, uint64(0)),
		Best2048:         core.NewSignal(cx, loadInt(cx, KeyBest2048)),
		BestSnake:        core.NewSignal(cx, loadInt(cx, KeyBestSnake)),
		BestBubbles:      core.NewSignal(cx, loadInt(cx, KeyBestBubbles)),
		SudokuSolved:     core.NewSignal(cx, loadInt(cx, KeySudokuSolved)),
		GomokuWins:       core.NewSignal(cx, loadInt(cx, KeyGomokuWins)),
		GomokuLosses:     core.NewSignal(cx, loadInt(cx, KeyGomokuLosses)),
		XiangqiWins:      core.NewSignal(cx, loadInt(cx, KeyXiangqiWins)),
		XiangqiLosses:    core.NewSignal(cx, loadInt(cx, KeyXiangqiLosses)),
		CricketWins:      core.NewSignal(cx, loadInt(cx, KeyCricketWins)),
		BestAircraft:     core.NewSignal(cx, loadInt(cx, KeyBestAircraft)),
		BestFishing:      core.NewSignal(cx, loadInt(cx, KeyBestFishing)),
		UpdateChannel:    core.NewSignal(cx, updateChannel(cx)),
		UpdateManifest:   core.NewSignal[*update.Manifest](cx, nil),
	}

	clientFor := func(c Config) *api.Client { return api.New(c.BaseURL, c.Token) }

	s.Core = core.NewResource(cx,
		func() (Config, bool) { c := cfg.Get(); return c, c.Valid() },
		func(ctx context.Context, c Config, _ core.ResourceInfo) (api.CoreInfo, error) {
			return clientFor(c).CoreInfo(ctx)
		})
	s.Root = core.NewResource(cx,
		func() (Config, bool) { c := cfg.Get(); return c, c.Valid() },
		func(ctx context.Context, c Config, _ core.ResourceInfo) (api.SteamRoot, error) {
			return clientFor(c).SteamRoot(ctx)
		})
	s.Library = core.NewResource(cx,
		func() (Config, bool) { c := cfg.Get(); return c, c.Valid() },
		func(ctx context.Context, c Config, _ core.ResourceInfo) ([]api.GameEntry, error) {
			return clientFor(c).Library(ctx)
		})
	s.Collections = core.NewResource(cx,
		func() (Config, bool) { c := cfg.Get(); return c, c.Valid() },
		func(ctx context.Context, c Config, _ core.ResourceInfo) ([]api.Collection, error) {
			return clientFor(c).Collections(ctx)
		})
	s.Platforms = core.NewResource(cx,
		func() (Config, bool) { c := cfg.Get(); return c, c.Valid() },
		func(ctx context.Context, c Config, _ core.ResourceInfo) ([]api.PlatformEntry, error) {
			return clientFor(c).Platforms(ctx, c.Gog)
		})
	return s
}

// SaveConfig 持久化连接配置并触发资源重新加载。
func (s *State) SaveConfig(c Config) error {
	c.BaseURL = strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	c.Token = strings.TrimSpace(c.Token)
	c.Gog = strings.TrimSpace(c.Gog)
	st := s.Cx.Storage()
	var first error
	for k, v := range map[string]string{KeyBaseURL: c.BaseURL, KeyToken: c.Token, KeyGog: c.Gog} {
		if err := st.SetItem(k, v); err != nil && first == nil {
			first = err
		}
	}
	s.Config.Set(c)
	s.LibraryLimit.Set(LibraryPageSize)
	s.PlatformLimit.Set(PlatformPageSize)
	s.AchievementLimit.Set(AchievementPageSize)
	return first
}

// SaveTheme 持久化主题选择。
func (s *State) SaveTheme(mode string) {
	_ = s.Cx.Storage().SetItem(KeyTheme, mode)
	s.Theme.Set(mode)
}

// SaveLibView 持久化库页视图偏好。
func (s *State) SaveLibView(v string) {
	if v != "wall" && v != "list" {
		v = "wall"
	}
	_ = s.Cx.Storage().SetItem(KeyLibView, v)
	s.LibView.Set(v)
}

// RefreshAll 重新拉取全部资源（重新读 agent.json 的替代：清掉并重发请求）。
func (s *State) RefreshAll() {
	s.RefreshTick.Update(func(n uint64) uint64 { return n + 1 })
	s.Core.Refetch()
	s.Root.Refetch()
	s.Library.Refetch()
	s.Collections.Refetch()
	s.Platforms.Refetch()
}
