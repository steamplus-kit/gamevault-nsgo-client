package view

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
	"github.com/SmallRob/gamevault-go-client/internal/theme"
)

// ApplyTheme 把主题模式应用到 root scope（语义色随之原地重绘）。
func ApplyTheme(cx *core.Scope, mode string) {
	th, appearance := theme.Resolve(mode)
	cx.SetAppearance(appearance)
	cx.SetTheme(th)
}

// Shell 返回自适应外壳：手机底部 Tab、平板/窄窗侧边 Rail、宽窗侧边栏。
// 五个顶级分区在三种形态间切换时保留各自的导航栈与状态。
func Shell(cx *core.Scope, st *state.State) core.Node {
	tabs := []ui.ShellTab{
		{
			Text: "概览", Icon: lucide.LayoutGrid, TestID: "tab-dashboard", SectionTestID: "section-dashboard",
			Content: func(cx *core.Scope) core.Node { return stack(cx, st, "dashboard") },
		},
		{
			Text: "游戏库", Icon: lucide.Library, TestID: "tab-library", SectionTestID: "section-library",
			Content: func(cx *core.Scope) core.Node { return stack(cx, st, "library") },
		},
		{
			Text: "成就", Icon: lucide.Trophy, TestID: "tab-achievements", SectionTestID: "section-achievements",
			Content: func(cx *core.Scope) core.Node { return stack(cx, st, "achievements") },
		},
		{
			Text: "多平台", Icon: lucide.Compass, TestID: "tab-platforms", SectionTestID: "section-platforms",
			Content: func(cx *core.Scope) core.Node { return stack(cx, st, "platforms") },
		},
		{
			Text: "设置", Icon: lucide.Settings, TestID: "tab-settings", SectionTestID: "section-settings",
			Content: func(cx *core.Scope) core.Node { return stack(cx, st, "settings") },
		},
	}
	return ui.TabShell{
		Tabs:     tabs,
		Selected: func() int { return st.Tab.Get() },
		OnChange: func(i int) { st.Tab.Set(i) },
		// 手机（默认）：底部 Tab；≥640：左侧导航 Rail；≥1080：完整侧边栏。
		Widths: []ui.TabShellWidth{
			{MinWidth: 640, Edge: mobile.TabBarLeading},
			{MinWidth: 1080, Form: ui.TabShellSidebar},
		},
		Label:         "主导航",
		TestID:        "shell",
		SidebarFooter: []core.Node{sidebarFooter(cx, st)},
	}
}

func sidebarFooter(cx *core.Scope, st *state.State) core.Node {
	status := core.Dynamic(func(cx *core.Scope) core.Node {
		// 错误优先：Resource 出错时 Get 仍可能返回旧值。
		if err := st.Core.Err(); err != nil {
			code := "error"
			if e := api.AsError(err); e != nil {
				code = e.Code
			}
			return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				core.View{Style: core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: 999, Background: colWarn()}},
				txt("未连接 · "+code, fs2xs, core.FontWeightMedium, colWarn()),
			)
		}
		if v, ok := st.Core.Get(); ok {
			return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				core.View{Style: core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: 999, Background: colOK()}},
				txt("core "+v.Version, fs2xs, core.FontWeightMedium, colMuted),
			)
		}
		return txt("连接中…", fs2xs, core.FontWeightNormal, colMuted)
	})
	return core.VStack(core.Style{Padding: core.All(sp4), Gap: sp1},
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.Sparkles, 16, colGold(), ""),
			txt("游戏珍藏馆", fsBase, core.FontWeightSemibold, colInk()),
		),
		txt("数据只存本机 · 不上传", fs2xs, core.FontWeightNormal, colFaint()),
		status,
	)
}

type route struct {
	Name   string
	AppID  uint32
	CollID string
	GameID string
}

func stack(cx *core.Scope, st *state.State, root string) core.Node {
	nav := base.NewNav(cx, route{Name: root})
	return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, r route, depth func() int) base.NavPage {
		back := func() { nav.Pop(1) }
		switch r.Name {
		case "dashboard":
			return dashboardPage(cx, st, nav)
		case "library":
			return libraryPage(cx, st, nav)
		case "achievements":
			return achievementsPage(cx, st, nav)
		case "platforms":
			return platformsPage(cx, st, nav)
		case "settings":
			return settingsPage(cx, st)
		case "game":
			return gamePage(cx, st, r.AppID, nav, back)
		case "collections":
			return collectionsPage(cx, st, nav, back)
		case "collection":
			return collectionDetailPage(cx, st, r.CollID, nav, back)
		case "analytics":
			return analyticsPage(cx, st, back)
		case "games":
			return gamesHubPage(cx, st, nav, back)
		case "play":
			return miniGamePage(cx, st, r.GameID, nav, back)
		case "handheld":
			return handheldPage(cx, st, nav, back)
		case "series":
			return seriesPage(cx, st, nav, back)
		case "delisted":
			return delistedPage(cx, st, nav, back)
		case "patches":
			return patchesPage(cx, st, nav, back)
		case "spending":
			return spendingPage(cx, st, back)
		case "chat":
			return chatPage(cx, st, back)
		case "update":
			return updatePage(cx, st, back)
		}
		return navPage(cx, "未知页面", "page-unknown", back, nil,
			core.VStack(core.Style{Padding: core.All(sp6)}, emptyCard(lucide.Compass, "页面不存在", "路由 "+r.Name+" 未注册")))
	})
}
