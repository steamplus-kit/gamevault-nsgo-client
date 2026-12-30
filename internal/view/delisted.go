package view

import (
	"fmt"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/datafiles"
	"github.com/SmallRob/gamevault-go-client/internal/delisted"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var (
	delistedOnce sync.Once
	delistedIdx  *delisted.Index
	delistedErr  error
)

func loadDelisted() (*delisted.Index, error) {
	delistedOnce.Do(func() { delistedIdx, delistedErr = delisted.Parse(datafiles.DelistedIndex) })
	return delistedIdx, delistedErr
}

func delistedPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	query := core.NewSignal(cx, "")
	goneOnly := core.NewSignal(cx, true)

	type hit struct {
		g api.GameEntry
		e delisted.Entry
	}
	filtered := func() ([]hit, *delisted.Index, error) {
		idx, err := loadDelisted()
		if err != nil {
			return nil, nil, err
		}
		lib, _ := st.Library.Get()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		gone := goneOnly.Get()
		out := make([]hit, 0, 64)
		for _, g := range lib {
			e, ok := delisted.Lookup(idx, g.AppID)
			if !ok {
				continue
			}
			if gone && !e.IsGone() {
				continue
			}
			if q != "" {
				hay := strings.ToLower(DisplayName(g) + " " + fmt.Sprintf("%d", g.AppID) + " " + e.Badge())
				if !strings.Contains(hay, q) {
					continue
				}
			}
			out = append(out, hit{g: g, e: e})
		}
		return out, idx, nil
	}

	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pagePad(cx)), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{Value: query.Get, OnChange: query.Set, Placeholder: "搜索库内绝版游戏名 / AppID", TestID: "delisted-search",
			Label: "搜索绝版游戏", Style: core.Style{Width: core.Pct(100)}},
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			chipButton(cx, "商店已不可得", "delisted-filter-gone", func() bool { return goneOnly.Get() }, func() { goneOnly.Set(!goneOnly.GetUntracked()) }),
			chipButton(cx, "显示全部移除类别", "delisted-filter-all", func() bool { return !goneOnly.Get() }, func() { goneOnly.Set(false) }),
			core.Text{TestID: "delisted-count", ContentFunc: func() string {
				if st.Library.Err() != nil {
					return ""
				}
				if _, ok := st.Library.Get(); !ok {
					return ""
				}
				hits, idx, err := filtered()
				if err != nil || idx == nil {
					return ""
				}
				return fmt.Sprintf("索引 %d 条 · 库内命中 %d 款", len(idx.Map), len(hits))
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
		),
	)

	content := core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		_, ok := st.Library.Get()
		if err := st.Library.Err(); err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
		}
		if st.Library.Loading() && !ok {
			return loadingCard("读取本机游戏库…")
		}
		hits, idx, err := filtered()
		if err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, nil))
		}
		children := []core.Node{
			muted(fmt.Sprintf("口径：「已下架」仅指索引 cats[0]（Delisted）；不可购买/已封禁/免费不可用/未发售/仅实体版/预购独占/测试应用都不等于已下架；索引里没有的 appid = 未知，不当作在售。索引共 %d 条，%d 条非法行被丢弃。", len(idx.Map), idx.Bad)),
		}
		if len(hits) == 0 {
			children = append(children, emptyCard(lucide.Ban, "没有匹配的绝版游戏", "当前筛选下库内没有命中索引的条目；可切换「显示全部移除类别」或清空搜索。"))
			return core.VStack(core.Style{Padding: core.All(pad), Gap: sp3}, children...)
		}
		rows := make([]core.Node, 0, len(hits))
		for _, h := range hits {
			game := h.g
			entry := h.e
			name := DisplayName(game)
			tone := colWarn()
			if entry.IsGone() {
				tone = colDanger
			}
			rows = append(rows, pressableCard(
				fmt.Sprintf("delisted-row-%d", game.AppID),
				"打开 "+name,
				func() { nav.Push(route{Name: "game", AppID: game.AppID}) },
				core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3,
					Padding: core.All(sp2), CornerRadius: 10, Margin: core.Edges{Bottom: sp2},
					Background: colSurface, BorderWidth: 1, BorderColor: colBorder.Faded(0.6),
				},
				coverImage(ptrStr(game.CoverURL), name+" 封面", core.Style{Width: core.Pt(44), Height: core.Pt(64), CornerRadius: 6}),
				core.VStack(core.Style{Gap: 3, FlexGrow: 1, FlexShrink: core.Shrink(1)},
					core.Text{Content: name, MaxLines: 1, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: colInk()}},
					txt(fmt.Sprintf("AppID %d · 时长 %s", game.AppID, Playtime(game.PlaytimeMinutes)), fsXs, core.FontWeightNormal, colMuted),
					core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
						chip(entry.Detail(), tone, tone.Faded(0.14)),
						chip("类别："+entry.En, colMuted, colMuted.Faded(0.1)),
						installedBadge(game.Installed),
					),
				),
			))
		}
		children = append(children, rows...)
		return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
			core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(960), Padding: core.All(pad), Gap: sp2}, children...))
	})

	body := core.VStack(core.Style{FlexGrow: 1},
		toolbar,
		core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []core.Node{
			core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{content}},
		}},
	)
	return navPage(cx, "绝版游戏", "page-delisted", back, nil, body)
}

// chipButton 是筛选用的胶囊按钮（选中态用强调色）。
func chipButton(cx *core.Scope, text, testID string, selected func() bool, onPress func()) core.Node {
	return core.View{
		TestID:  testID,
		Label:   text,
		OnPress: func(core.PressEvent) { onPress() },
		StyleFunc: func() core.Style {
			s := core.Style{Padding: core.Symmetric(4, 10), CornerRadius: 999, BorderWidth: 1, BorderColor: colBorder, Background: colSurface}
			if selected() {
				s.Background = colAccSoft()
				s.BorderColor = colAccent
			}
			return s
		},
		Children: []core.Node{core.Text{Content: text, Style: core.Style{FontSize: fsXs, Color: colInk()}}},
	}
}
