package view

import (
	"fmt"
	"sort"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func dashboardPage(cx *core.Scope, st *state.State, nav *base.Nav[route]) base.NavPage {
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node { return dashboardBody(cx, st, nav) }),
		},
	}
	return navPage(cx, "概览", "page-dashboard", nil, nil, body)
}

func dashboardBody(cx *core.Scope, st *state.State, nav *base.Nav[route]) core.Node {
	lib, libOK := st.Library.Get()
	libErr := st.Library.Err()
	if libErr != nil {
		libOK = false // 错误优先于 Resource 保留的旧值
	}
	libLoading := st.Library.Loading()

	coreInfo, coreOK := st.Core.Get()
	coreErr := st.Core.Err()
	if coreErr != nil {
		coreOK = false
	}
	root, rootOK := st.Root.Get()
	rootErr := st.Root.Err()
	if rootErr != nil {
		rootOK = false
	}

	// ── 概览 KPI（全部来自真实数据；未知不补 0）──
	totalVal, totalSub := "…", ""
	if libOK {
		var installed, installedUnknown, knownMin, unknownMin int
		var totalMin uint64
		for _, g := range lib {
			if g.Installed != nil {
				if *g.Installed {
					installed++
				}
			} else {
				installedUnknown++
			}
			if g.PlaytimeMinutes != nil {
				totalMin += *g.PlaytimeMinutes
				knownMin++
			} else {
				unknownMin++
			}
		}
		totalVal = fmt.Sprintf("%d", len(lib))
		totalSub = fmt.Sprintf("已安装 %d", installed)
		if installedUnknown > 0 {
			totalSub += fmt.Sprintf(" · 安装状态未知 %d", installedUnknown)
		}
		_ = knownMin
		_ = unknownMin
		_ = totalMin
	} else if libErr != nil {
		totalVal, totalSub = "读取失败", "localapi 未返回游戏库"
	}

	playVal := "…"
	if libOK {
		var sum uint64
		known := 0
		for _, g := range lib {
			if g.PlaytimeMinutes != nil {
				sum += *g.PlaytimeMinutes
				known++
			}
		}
		if known == 0 {
			playVal = unknownText
		} else {
			playVal = Playtime(&sum)
		}
	} else if libErr != nil {
		playVal = "读取失败"
	}

	colsVal, colsSub := "…", ""
	if cols, ok := st.Collections.Get(); ok && st.Collections.Err() == nil {
		colsVal = fmt.Sprintf("%d", len(cols))
		colsSub = "Steam 分类夹 / 动态分类"
	} else if st.Collections.Err() != nil {
		colsVal = "读取失败"
	}

	platVal, platSub := "…", ""
	if plats, ok := st.Platforms.Get(); ok && st.Platforms.Err() == nil {
		platVal = fmt.Sprintf("%d", len(plats))
		matched := 0
		for _, p := range plats {
			if p.SteamOwned != nil && *p.SteamOwned {
				matched++
			}
		}
		platSub = fmt.Sprintf("也在 Steam 库 %d", matched)
	} else if st.Platforms.Err() != nil {
		platVal = "读取失败"
	}

	// ── 头部横幅 ──
	heroChildren := []core.Node{
		core.Text{Content: "游戏珍藏馆", Style: core.Style{FontSize: fs3xl, FontWeight: core.FontWeightBold, Color: colInk()}},
		txt("本机 Steam 库 + 多平台聚合 · 数据只存本机，不登录、不上传", fsSm, core.FontWeightNormal, colMuted),
	}
	badges := []core.Node{chip("Windows / macOS / Android · Go + NSGo", colAccent, colAccSoft())}
	if coreOK {
		badges = append(badges,
			chip("core "+coreInfo.Version, colAccent, colAccSoft()),
			chip("阶段 "+coreInfo.Stage, colGold(), colGold().Faded(0.14)),
		)
	}
	if rootOK {
		badges = append(badges, chip("Steam 根："+root.Path, colSuccess, colSuccess.Faded(0.12)))
	} else if rootErr != nil {
		code, _, _ := errorText(rootErr)
		badges = append(badges, chip("Steam 根："+code, colWarn(), colWarn().Faded(0.14)))
	}
	heroChildren = append(heroChildren, core.View{
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
		Children: badges,
	})
	heroChildren = append(heroChildren, core.View{
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
		Children: []core.Node{
			ui.Button{Text: "游戏大厅", Icon: lucide.Gamepad2, Variant: ui.ButtonSecondary, TestID: "dash-games-hero",
				OnPress: func() { nav.Push(route{Name: "games"}) }},
			ui.Button{Text: "分类夹", Icon: lucide.Boxes, Variant: ui.ButtonSecondary, TestID: "dash-collections",
				OnPress: func() { nav.Push(route{Name: "collections"}) }},
			ui.Button{Text: "数据分析", Icon: lucide.ChartColumn, Variant: ui.ButtonSecondary, TestID: "dash-analytics",
				OnPress: func() { nav.Push(route{Name: "analytics"}) }},
			ui.Button{Text: "刷新全部", Icon: lucide.RefreshCw, Variant: ui.ButtonSecondary, TestID: "dash-refresh",
				OnPress: func() { st.RefreshAll() }},
		},
	})
	hero := core.View{
		Style: core.Style{
			Background:  colSurface,
			BorderWidth: 1, BorderColor: colBorder, CornerRadius: 16,
			Padding: core.All(sp6),
			Gap:     sp3,
			Gradients: []core.Gradient{
				core.LinearGradient(135, colAccent.Faded(0.16), colAcc2().Faded(0.10), core.Transparent),
			},
		},
		Children: heroChildren,
	}

	// ── KPI 栅格 ──
	kpis := core.View{
		Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3},
		Children: []core.Node{
			kpiTile("kpi-total", "本机游戏", totalVal, totalSub, lucide.Library, colAccent),
			kpiTile("kpi-playtime", "累计时长", playVal, "未知时长的游戏不计入", lucide.Clock, colAcc2()),
			kpiTile("kpi-collections", "分类夹", colsVal, colsSub, lucide.Boxes, colGold()),
			kpiTile("kpi-platforms", "多平台条目", platVal, platSub, lucide.Compass, colOK()),
		},
	}

	children := []core.Node{hero}
	if coreErr != nil {
		children = append(children, errorCard(coreErr, st.RefreshAll))
	}
	children = append(children, kpis, gamesDashSection(cx, st, nav), moreFeaturesSection(cx, st, nav))

	// ── 库数据区域 ──
	if libErr != nil {
		children = append(children, errorCard(libErr, func() { st.Library.Refetch(); st.Root.Refetch() }))
	} else if libLoading && !libOK {
		children = append(children, loadingCard("读取本机游戏库…"))
	} else if libOK {
		children = append(children, recentPlayedCard(cx, lib, nav), topPlaytimeCard(cx, lib, nav))
	}

	// ── 已连接提示 ──
	footer := []core.Node{
		icon(lucide.Monitor, 14, colFaint(), ""),
		txt("localapi："+st.Config.Get().BaseURL, fs2xs, core.FontWeightNormal, colFaint()),
	}
	if rootOK {
		footer = append(footer, txt(" · Steam 根："+root.Path, fs2xs, core.FontWeightNormal, colFaint()))
	}
	children = append(children, core.HStack(core.Style{Gap: sp1, Wrap: core.Wrap, AlignItems: core.AlignCenter}, footer...))

	return core.View{
		Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.VStack(core.Style{
				Width:    core.Pct(100),
				MaxWidth: core.Pt(1280),
				Padding:  core.All(pagePad(cx)),
				Gap:      sp5,
			}, children...),
		},
	}
}

func recentPlayedCard(cx *core.Scope, lib []api.GameEntry, nav *base.Nav[route]) core.Node {
	type item struct {
		g  api.GameEntry
		at string
	}
	var recent []api.GameEntry
	for _, g := range lib {
		if !LastPlayedTime(g.LastPlayedAt).IsZero() {
			recent = append(recent, g)
		}
	}
	sort.SliceStable(recent, func(i, j int) bool {
		return LastPlayedTime(recent[i].LastPlayedAt).After(LastPlayedTime(recent[j].LastPlayedAt))
	})
	if len(recent) > 5 {
		recent = recent[:5]
	}
	if len(recent) == 0 {
		return sectionCard("最近游玩", nil, muted("库里没有 lastPlayedAt 记录（未知 ≠ 0）。"))
	}
	rows := make([]core.Node, 0, len(recent))
	for _, g := range recent {
		game := g
		url := ptrStr(game.CoverURL)
		rows = append(rows, pressableCard(
			fmt.Sprintf("recent-%d", game.AppID),
			"打开 "+DisplayName(game),
			func() { nav.Push(route{Name: "game", AppID: game.AppID}) },
			core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3,
				Padding: core.All(sp2), CornerRadius: 10, Background: colBG2(),
				BorderWidth: 1, BorderColor: colBorder.Faded(0.6),
			},
			coverImage(url, DisplayName(game)+" 封面", core.Style{Width: core.Pt(40), Height: core.Pt(56), CornerRadius: 6}),
			core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1)},
				core.Text{Content: DisplayName(game), MaxLines: 1, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightMedium, Color: colInk()}},
				txt(fmt.Sprintf("AppID %d · 时长 %s", game.AppID, Playtime(game.PlaytimeMinutes)), fsXs, core.FontWeightNormal, colMuted),
			),
			txt(LastPlayed(game.LastPlayedAt), fsXs, core.FontWeightMedium, colAccent),
		))
	}
	return sectionCard("最近游玩", nil, rows...)
}

func topPlaytimeCard(cx *core.Scope, lib []api.GameEntry, nav *base.Nav[route]) core.Node {
	var ranked []api.GameEntry
	for _, g := range lib {
		if g.PlaytimeMinutes != nil && *g.PlaytimeMinutes > 0 {
			ranked = append(ranked, g)
		}
	}
	if len(ranked) == 0 {
		return sectionCard("游玩时长 Top 5", nil, muted("库里没有游玩时长记录（未知 ≠ 0）。"))
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		return *ranked[i].PlaytimeMinutes > *ranked[j].PlaytimeMinutes
	})
	if len(ranked) > 5 {
		ranked = ranked[:5]
	}
	maxMin := *ranked[0].PlaytimeMinutes
	rows := make([]core.Node, 0, len(ranked))
	for i, g := range ranked {
		game := g
		ratio := Percent(*game.PlaytimeMinutes, maxMin)
		rows = append(rows, pressableCard(
			fmt.Sprintf("top-%d", game.AppID),
			"打开 "+DisplayName(game),
			func() { nav.Push(route{Name: "game", AppID: game.AppID}) },
			core.Style{Gap: 4, Padding: core.Symmetric(sp1, sp2), CornerRadius: 8},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				txt(fmt.Sprintf("%d", i+1), fsSm, core.FontWeightBold, colAccent),
				core.Text{Content: DisplayName(game), MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsBase, Color: colInk()}},
				txt(Playtime(game.PlaytimeMinutes), fsSm, core.FontWeightMedium, colMuted),
			),
			progressBar(ratio, colChart(i)),
		))
	}
	return sectionCard("游玩时长 Top 5", nil, rows...)
}
