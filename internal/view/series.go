package view

import (
	"fmt"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/datafiles"
	"github.com/SmallRob/gamevault-go-client/internal/series"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var (
	seriesOnce  sync.Once
	seriesMatch *series.Matcher
	seriesDB    *series.Curated
	seriesErr   error
)

func loadSeriesData() (*series.Matcher, *series.Curated, error) {
	seriesOnce.Do(func() {
		seriesMatch, seriesErr = series.BuildAliases(datafiles.SeriesAliases)
		if seriesErr == nil {
			seriesDB, seriesErr = series.BuildCurated(datafiles.GameDB)
		}
	})
	return seriesMatch, seriesDB, seriesErr
}

func seriesGroups(lib []api.GameEntry) ([]series.Group, error) {
	m, db, err := loadSeriesData()
	if err != nil {
		return nil, err
	}
	games := make([]series.Game, 0, len(lib))
	for _, g := range lib {
		names := make([]string, 0, 2)
		if g.Name != nil && *g.Name != "" {
			names = append(names, *g.Name)
		}
		if g.NameZh != nil && *g.NameZh != "" {
			names = append(names, *g.NameZh)
		}
		games = append(games, series.Game{
			AppID: g.AppID, Name: DisplayName(g), Names: names, Cover: ptrStr(g.CoverURL),
		})
	}
	return series.BuildGroups(games, m, db), nil
}

func seriesPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	query := core.NewSignal(cx, "")
	limit := core.NewSignal(cx, 15)

	filtered := func() ([]series.Group, error) {
		lib, _ := st.Library.Get()
		groups, err := seriesGroups(lib)
		if err != nil {
			return nil, err
		}
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return groups, nil
		}
		out := make([]series.Group, 0, len(groups))
		for _, g := range groups {
			hit := strings.Contains(strings.ToLower(g.Name), q)
			if !hit {
				for _, gm := range g.Games {
					if strings.Contains(strings.ToLower(gm.Name), q) {
						hit = true
						break
					}
				}
			}
			if hit {
				out = append(out, g)
			}
		}
		return out, nil
	}

	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pagePad(cx)), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{Value: query.Get, OnChange: func(v string) { query.Set(v); limit.Set(15) },
			Placeholder: "搜索系列名或游戏名", TestID: "series-search", Label: "搜索系列",
			Style: core.Style{Width: core.Pct(100)}},
		core.Text{TestID: "series-count", ContentFunc: func() string {
			if st.Library.Err() != nil {
				return ""
			}
			if _, ok := st.Library.Get(); !ok {
				return ""
			}
			groups, err := filtered()
			if err != nil {
				return ""
			}
			lib, _ := st.Library.Get()
			return fmt.Sprintf("库内 %d 款 · 命中 %d 个系列", len(lib), len(groups))
		}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
	)

	content := core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		lib, ok := st.Library.Get()
		if err := st.Library.Err(); err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
		}
		if st.Library.Loading() && !ok {
			return loadingCard("读取本机游戏库…")
		}
		if len(lib) == 0 {
			return core.VStack(core.Style{Padding: core.All(pad)}, emptyCard(lucide.Layers, "没有可归类的游戏", "先确认本机游戏库读取正常。"))
		}
		groups, err := filtered()
		if err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, nil))
		}
		if len(groups) == 0 {
			return core.VStack(core.Style{Padding: core.All(pad)}, emptyCard(lucide.Layers, "没有匹配的系列", "换一个搜索词试试。"))
		}
		lim := limit.Get()
		if lim < 15 {
			lim = 15
		}
		shown := groups
		if len(shown) > lim {
			shown = shown[:lim]
		}
		byID := make(map[uint32]api.GameEntry, len(lib))
		for _, g := range lib {
			byID[g.AppID] = g
		}
		cards := make([]core.Node, 0, len(shown))
		for _, grp := range shown {
			g := grp
			rows := make([]core.Node, 0, len(g.Games))
			for _, gm := range g.Games {
				game := gm
				entry := byID[game.AppID]
				rows = append(rows, pressableCard(
					fmt.Sprintf("series-game-%d", game.AppID),
					"打开 "+game.Name,
					func() { nav.Push(route{Name: "game", AppID: game.AppID}) },
					core.Style{
						Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp2,
						Padding: core.Symmetric(3, 4), CornerRadius: 8, Background: colBG2(),
					},
					coverImage(ptrStr(entry.CoverURL), game.Name+" 封面", core.Style{Width: core.Pt(28), Height: core.Pt(40), CornerRadius: 4}),
					core.Text{Content: game.Name, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsSm, Color: colInk()}},
					txt("时长 "+Playtime(entry.PlaytimeMinutes), fsXs, core.FontWeightNormal, colMuted),
				))
			}
			cardChildren := []core.Node{
				core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
					icon(lucide.Layers, 16, colAccent, ""),
					core.Text{Content: g.Name, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
					chip(fmt.Sprintf("%d 款", len(g.Games)), colAccent, colAccSoft()),
					chip(g.Source, colMuted, colMuted.Faded(0.1)),
				),
			}
			cardChildren = append(cardChildren, rows...)
			cards = append(cards, core.VStack(core.Style{
				Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
				Padding: core.All(sp3), Gap: sp2, FlexGrow: 1, FlexBasis: core.Pt(300), MinWidth: core.Pt(260),
			}, cardChildren...))
		}
		children := []core.Node{
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3, AlignItems: core.AlignStart}, Children: cards},
		}
		if len(shown) < len(groups) {
			children = append(children, core.HStack(core.Style{AlignItems: core.AlignCenter},
				ui.Button{Text: fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(groups)),
					Variant: ui.ButtonSecondary, TestID: "series-more",
					OnPress: func() { limit.Set(lim + 15) }}))
		}
		return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
			core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1100), Padding: core.All(pad), Gap: sp3},
				muted("系列来自内嵌别名表（标题前缀匹配）与 game-db 的厂商/系列归属；本机契约没有 franchises 字段，不编造。"),
				core.VStack(core.Style{Gap: sp3}, children...),
			))
	})

	body := core.VStack(core.Style{FlexGrow: 1},
		toolbar,
		core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []core.Node{
			core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{content}},
		}},
	)
	return navPage(cx, "系列收藏", "page-series", back, nil, body)
}
