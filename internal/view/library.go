package view

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

// filterGames 按搜索词与安装过滤筛选（未知状态不归入已安装/未安装任何一侧）。
func filterGames(lib []api.GameEntry, query, filter string) []api.GameEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]api.GameEntry, 0, len(lib))
	for _, g := range lib {
		if filter == "installed" && (g.Installed == nil || !*g.Installed) {
			continue
		}
		if filter == "not-installed" && (g.Installed == nil || *g.Installed) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(DisplayName(g) + " " + ptrStr(g.Name) + " " + ptrStr(g.NameZh) + " " + fmt.Sprintf("%d", g.AppID))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, g)
	}
	return out
}

func libraryPage(cx *core.Scope, st *state.State, nav *base.Nav[route]) base.NavPage {
	pad := pagePad(cx)
	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pad), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{
			Value:       st.Search.Get,
			OnChange:    st.Search.Set,
			Placeholder: "搜索游戏名 / AppID",
			TestID:      "library-search",
			Label:       "搜索游戏",
			Style:       core.Style{Width: core.Pct(100)},
		},
		core.View{
			Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3, AlignItems: core.AlignCenter},
			Children: []core.Node{
				ui.Tabs[string]{
					Options: []ui.Option[string]{
						{Value: "wall", Label: "封面墙"},
						{Value: "list", Label: "列表"},
					},
					Size:     ui.SizeSmall,
					Value:    st.LibView.Get,
					OnChange: st.SaveLibView,
					Label:    "库视图",
					TestID:   "library-view",
				},
				ui.Tabs[string]{
					Options: []ui.Option[string]{
						{Value: "all", Label: "全部"},
						{Value: "installed", Label: "已安装"},
						{Value: "not-installed", Label: "未安装"},
					},
					Size:     ui.SizeSmall,
					Value:    st.Filter.Get,
					OnChange: func(v string) { st.Filter.Set(v); st.LibraryLimit.Set(state.LibraryPageSize) },
					Label:    "安装状态筛选",
					TestID:   "library-filter",
				},
				core.Spacer(),
				core.Text{TestID: "library-count", ContentFunc: func() string {
					lib, ok := st.Library.Get()
					if !ok {
						return ""
					}
					n := len(filterGames(lib, st.Search.Get(), st.Filter.Get()))
					return fmt.Sprintf("共 %d 款 · 匹配 %d", len(lib), n)
				}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			},
		},
	)

	content := core.View{
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node { return libraryContent(cx, st, nav) }),
		},
	}
	body := core.VStack(core.Style{FlexGrow: 1}, toolbar, content)
	return navPage(cx, "游戏库", "page-library", nil, nil, body)
}

func libraryContent(cx *core.Scope, st *state.State, nav *base.Nav[route]) core.Node {
	lib, ok := st.Library.Get()
	err := st.Library.Err()
	if err != nil {
		return core.VStack(core.Style{Padding: core.All(pagePad(cx))},
			errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
	}
	if st.Library.Loading() && !ok {
		return loadingCard("读取本机游戏库…")
	}
	filtered := filterGames(lib, st.Search.Get(), st.Filter.Get())
	if len(filtered) == 0 {
		hint := "确认 Steam 根探测是否正确（概览页），或清空搜索 / 筛选条件。"
		if len(lib) == 0 {
			hint = "本机没有读到游戏条目。确认 Steam 根探测是否正确（概览页）。"
		}
		return core.VStack(core.Style{Padding: core.All(pagePad(cx))},
			emptyCard(lucide.Library, "没有可显示的游戏", hint))
	}
	limit := st.LibraryLimit.Get()
	if limit < state.LibraryPageSize {
		limit = state.LibraryPageSize
	}
	shown := filtered
	if len(shown) > limit {
		shown = shown[:limit]
	}
	more := func() core.Node {
		if len(shown) >= len(filtered) {
			return nil
		}
		return core.VStack(core.Style{Padding: core.Symmetric(sp4, 0), AlignItems: core.AlignCenter},
			ui.Button{
				Text:    fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(filtered)),
				Variant: ui.ButtonSecondary,
				TestID:  "library-more",
				OnPress: func() { st.LibraryLimit.Set(limit + state.LibraryPageSize) },
			})
	}
	if st.LibView.Get() == "list" {
		return core.VStack(core.Style{FlexGrow: 1},
			core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{gameList(cx, st, shown, nav)}},
			more(),
		)
	}
	return core.VStack(core.Style{FlexGrow: 1},
		core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{gameWall(cx, st, shown, nav)}},
		more(),
	)
}

func gameWall(cx *core.Scope, st *state.State, shown []api.GameEntry, nav *base.Nav[route]) core.Node {
	pad := pagePad(cx)
	width := core.NewSignal(cx, 1200)
	return core.View{
		Style: core.Style{FlexGrow: 1},
		OnLayout: func(bounds core.Bounds) {
			if w := int(bounds.Size.Width); w > 0 && w != width.GetUntracked() {
				width.Set(w)
			}
		},
		Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			// 读宽度信号决定列数（窗口尺寸变化时按新列宽重建，封面卡片按 appid 复用）
			ww, cc := posterCell(width.Get(), pad)
			lines := (len(shown) + cc - 1) / cc
			return core.List{
				Count:         func() int { return lines },
				Key:           func(i int) any { return i },
				EstimatedSize: 260,
				Style:         core.Style{FlexGrow: 1, Padding: core.Edges{Left: pad, Right: pad, Top: sp4, Bottom: sp4}},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return core.Dynamic(func(cx *core.Scope) core.Node {
						line := row.Index()
						items := make([]core.Node, 0, cc)
						for col := 0; col < cc; col++ {
							i := line*cc + col
							if i >= len(shown) {
								items = append(items, core.View{Style: core.Style{Width: core.Pt(ww)}})
								continue
							}
							g := shown[i]
							items = append(items, posterCard(g, ww, nav))
						}
						return core.HStack(core.Style{Gap: sp3, AlignItems: core.AlignStart}, items...)
					})
				},
			}
		})},
	}
}

// posterCell 按容器宽度算列数与单卡宽度（手机 2 列、桌面最多 8 列）。
func posterCell(width int, pad core.Points) (cellW core.Points, cols int) {
	usable := float64(width) - float64(pad)*2
	if usable < 200 {
		usable = 360 - float64(pad)*2
	}
	gap := 12.0
	minW := float64(posterMinWidth)
	if usable < 460 {
		minW = 128
	}
	cols = int((usable + gap) / (minW + gap))
	if cols < 2 {
		cols = 2
	}
	if cols > 8 {
		cols = 8
	}
	w := (usable - gap*float64(cols-1)) / float64(cols)
	if w < 80 {
		w = 80
	}
	return core.Points(w), cols
}

func posterCard(g api.GameEntry, width core.Points, nav *base.Nav[route]) core.Node {
	game := g
	name := DisplayName(game)
	url := ptrStr(game.CoverURL)
	meta := core.HStack(core.Style{Gap: sp1, AlignItems: core.AlignCenter},
		core.Text{Content: Playtime(game.PlaytimeMinutes), Style: core.Style{FontSize: fsXs, Color: PlaytimeColor(game.PlaytimeMinutes)}},
	)
	if game.Installed != nil && *game.Installed {
		meta.Children = append(meta.Children, core.Spacer(),
			txt("已安装", fs2xs, core.FontWeightMedium, colOK()))
	}
	return pressableCard(
		fmt.Sprintf("game-card-%d", game.AppID),
		"打开 "+name,
		func() { nav.Push(route{Name: "game", AppID: game.AppID}) },
		core.Style{Width: core.Pt(width), Gap: sp2, CornerRadius: 10, Padding: core.All(0)},
		coverImage(url, name+" 封面", core.Style{Width: core.Pct(100), AspectRatio: 2.0 / 3.0, CornerRadius: 10}),
		core.Text{Content: name, MaxLines: 2, Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colInk()}},
		meta,
	)
}

func gameList(cx *core.Scope, st *state.State, shown []api.GameEntry, nav *base.Nav[route]) core.Node {
	pad := pagePad(cx)
	return core.List{
		Count:         func() int { return len(shown) },
		Key:           func(i int) any { return shown[i].AppID },
		EstimatedSize: 76,
		Style:         core.Style{FlexGrow: 1, Padding: core.Edges{Left: pad, Right: pad, Top: sp3, Bottom: sp4}},
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				i := row.Index()
				if i < 0 || i >= len(shown) {
					return core.Spacer()
				}
				g := shown[i]
				name := DisplayName(g)
				return pressableCard(
					fmt.Sprintf("game-row-%d", g.AppID),
					"打开 "+name,
					func() { nav.Push(route{Name: "game", AppID: g.AppID}) },
					core.Style{
						Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3,
						Padding: core.All(sp2), CornerRadius: 10, Margin: core.Edges{Bottom: sp1},
						Background: colSurface, BorderWidth: 1, BorderColor: colBorder.Faded(0.6),
					},
					coverImage(ptrStr(g.CoverURL), name+" 封面", core.Style{Width: core.Pt(44), Height: core.Pt(64), CornerRadius: 6}),
					core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1)},
						core.Text{Content: name, MaxLines: 1, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: colInk()}},
						txt(fmt.Sprintf("AppID %d · %s", g.AppID, Playtime(g.PlaytimeMinutes)), fsXs, core.FontWeightNormal, colMuted),
						txt("最近游玩："+LastPlayed(g.LastPlayedAt), fsXs, core.FontWeightNormal, colFaint()),
					),
					installedBadge(g.Installed),
				)
			})
		},
	}
}

func installedBadge(v *bool) core.Node {
	switch {
	case v == nil:
		return chip("安装未知", colFaint(), colFaint().Faded(0.12))
	case *v:
		return chip("已安装", colOK(), colOK().Faded(0.14))
	default:
		return chip("未安装", colMuted, colMuted.Faded(0.12))
	}
}
