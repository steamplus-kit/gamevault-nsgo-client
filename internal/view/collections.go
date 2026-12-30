package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func collectionsPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	pad := pagePad(cx)
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				cols, ok := st.Collections.Get()
				if err := st.Collections.Err(); err != nil {
					return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Collections.Refetch(); st.Root.Refetch() }))
				}
				if st.Collections.Loading() && !ok {
					return loadingCard("读取 Steam 分类夹…")
				}
				if len(cols) == 0 {
					return core.VStack(core.Style{Padding: core.All(pad)},
						emptyCard(lucide.Boxes, "没有分类夹", "Steam 里还没有原生分类或动态分类；或本机没有 cloud-storage 缓存。"))
				}
				cards := make([]core.Node, 0, len(cols))
				for _, c := range cols {
					col := c
					chips := []core.Node{chip(fmt.Sprintf("%d 款", len(col.AppIDs)), colAccent, colAccSoft())}
					if col.Native {
						chips = append(chips, chip("原生分类", colMuted, colMuted.Faded(0.1)))
					} else {
						chips = append(chips, chip("标签夹", colGold(), colGold().Faded(0.14)))
					}
					if col.Dynamic {
						chips = append(chips, chip("动态分类", colAcc2(), colAcc2().Faded(0.14)))
					}
					if col.Removed > 0 {
						chips = append(chips, chip(fmt.Sprintf("已移除 %d", col.Removed), colFaint(), colFaint().Faded(0.1)))
					}
					cardChildren := []core.Node{
						core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
							icon(lucide.Boxes, 16, colAccent, ""),
							core.Text{Content: col.Name, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsLg, FontWeight: core.FontWeightSemibold, Color: colInk()}},
							txt("更新 "+MillisTime(col.UpdatedAt), fs2xs, core.FontWeightNormal, colFaint()),
						),
						core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: chips},
					}
					cards = append(cards, pressableCard(
						"collection-"+col.ID,
						"打开分类夹 "+col.Name,
						func() { nav.Push(route{Name: "collection", CollID: col.ID}) },
						core.Style{
							Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
							Padding: core.All(sp4), Gap: sp2, Margin: core.Edges{Bottom: sp2},
						},
						cardChildren...,
					))
				}
				return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
					core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp1}, cards...))
			}),
		},
	}
	return navPage(cx, "分类夹", "page-collections", back, nil, body)
}

func collectionDetailPage(cx *core.Scope, st *state.State, collID string, nav *base.Nav[route], back func()) base.NavPage {
	var col api.Collection
	found := false
	if cols, ok := st.Collections.Get(); ok {
		for _, c := range cols {
			if c.ID == collID {
				col, found = c, true
				break
			}
		}
	}
	title := "分类夹"
	if found {
		title = col.Name
	}
	limitSig := core.NewSignal(cx, 40)

	if !found {
		body := core.Scroll{
			Style: core.Style{FlexGrow: 1},
			Children: []core.Node{core.VStack(core.Style{Padding: core.All(pagePad(cx))},
				emptyCard(lucide.Boxes, "分类夹不存在", "它可能已被改名或删除："+collID))},
		}
		return navPage(cx, title, "page-collection", back, nil, body)
	}

	body := core.VStack(core.Style{FlexGrow: 1}, core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		lib, libOK := st.Library.Get()
		if err := st.Library.Err(); err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
		}
		if st.Library.Loading() && !libOK {
			return loadingCard("读取本机游戏库…")
		}
		byID := make(map[uint32]api.GameEntry, len(lib))
		for _, g := range lib {
			byID[g.AppID] = g
		}
		var games []api.GameEntry
		missing := 0
		seen := make(map[uint32]bool, len(col.AppIDs))
		for _, id64 := range col.AppIDs {
			if id64 == 0 || id64 > 0xffffffff {
				missing++
				continue
			}
			id := uint32(id64)
			if seen[id] {
				continue
			}
			seen[id] = true
			if g, ok := byID[id]; ok {
				games = append(games, g)
			} else {
				missing++
			}
		}
		chips := []core.Node{
			chip(fmt.Sprintf("共 %d 个 AppID", len(col.AppIDs)), colAccent, colAccSoft()),
			chip(fmt.Sprintf("库内匹配 %d", len(games)), colOK(), colOK().Faded(0.14)),
		}
		if missing > 0 {
			chips = append(chips, chip(fmt.Sprintf("不在本机库中 %d", missing), colWarn(), colWarn().Faded(0.14)))
		}
		if col.Dynamic {
			chips = append(chips, chip("动态分类", colAcc2(), colAcc2().Faded(0.14)))
		}
		header := core.VStack(core.Style{
			Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
			Padding: core.All(sp4), Gap: sp2, Margin: core.Edges{Left: pad, Right: pad, Top: sp3},
		},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				txt(col.Name, fsXl, core.FontWeightBold, colInk()),
				chip("ID "+col.ID, colMuted, colMuted.Faded(0.1)),
			),
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: chips},
		)
		if len(games) == 0 {
			return core.VStack(core.Style{FlexGrow: 1},
				header,
				core.VStack(core.Style{Padding: core.All(pad)},
					emptyCard(lucide.Library, "分类夹里没有本机库中的游戏", "这些 AppID 可能属于未安装/家庭共享条目。")),
			)
		}
		limit := limitSig.Get()
		if limit < 40 {
			limit = 40
		}
		shown := games
		if len(shown) > limit {
			shown = shown[:limit]
		}
		list := core.List{
			Count:         func() int { return len(shown) },
			Key:           func(i int) any { return shown[i].AppID },
			EstimatedSize: 76,
			Style:         core.Style{FlexGrow: 1, Padding: core.Edges{Left: pad, Right: pad, Top: sp3, Bottom: sp3}},
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				return core.Dynamic(func(cx *core.Scope) core.Node {
					i := row.Index()
					if i < 0 || i >= len(shown) {
						return core.Spacer()
					}
					g := shown[i]
					name := DisplayName(g)
					return pressableCard(
						fmt.Sprintf("collection-game-%d", g.AppID),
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
							txt(fmt.Sprintf("AppID %d · 时长 %s", g.AppID, Playtime(g.PlaytimeMinutes)), fsXs, core.FontWeightNormal, colMuted),
						),
						installedBadge(g.Installed),
					)
				})
			},
		}
		children := []core.Node{header, core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{list}}}
		if len(shown) < len(games) {
			children = append(children, core.VStack(core.Style{Padding: core.Symmetric(sp3, 0), AlignItems: core.AlignCenter},
				ui.Button{Text: fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(games)),
					Variant: ui.ButtonSecondary, TestID: "collection-more",
					OnPress: func() { limitSig.Set(limit + 40) }}))
		}
		return core.VStack(core.Style{FlexGrow: 1}, children...)
	}))
	return navPage(cx, title, "page-collection", back, nil, body)
}
