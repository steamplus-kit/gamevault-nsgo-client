package view

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/datafiles"
	"github.com/SmallRob/gamevault-go-client/internal/patches"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

var (
	patchesOnce  sync.Once
	patchesStats []patches.Stat
	patchesBad   int
)

func loadPatches() ([]patches.Stat, int) {
	patchesOnce.Do(func() {
		games, bad := patches.ParseIndex(datafiles.PatchDB)
		patchesStats = patches.StatsFrom(games)
		patchesBad = bad
	})
	return patchesStats, patchesBad
}

func patchesPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	query := core.NewSignal(cx, "")
	category := core.NewSignal(cx, "all")
	zhOnly := core.NewSignal(cx, false)
	showAdult := core.NewSignal(cx, false)
	limit := core.NewSignal(cx, 30)
	msg := core.NewSignal(cx, "")

	all, bad := loadPatches()
	totalPatches := 0
	for _, s := range all {
		totalPatches += s.Total
	}

	filterNow := func() []patches.Stat {
		return patches.FilterStats(all, patches.Filter{
			Query: query.Get(), Category: category.Get(), ZhOnly: zhOnly.Get(), ShowAdult: showAdult.Get(),
		})
	}

	openURL := func(u string) {
		parsed, err := url.Parse(strings.TrimSpace(u))
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			msg.Set("来源地址不是合法 https 链接，已拒绝打开")
			return
		}
		cx.OpenURL(parsed.String(), func(opened bool) {
			if opened {
				msg.Set("已交给系统浏览器打开来源页")
			} else {
				msg.Set("无法打开链接")
			}
		})
	}

	toolbar := core.VStack(core.Style{
		Padding: core.Symmetric(sp3, pagePad(cx)), Gap: sp2,
		Borders: core.Edges{Bottom: 1}, BorderColor: colBorder, Background: colBG2(),
	},
		nsgoui.Input{Value: query.Get, OnChange: func(v string) { query.Set(v); limit.Set(30) },
			Placeholder: "搜索游戏名 / AppID", TestID: "patches-search", Label: "搜索补丁",
			Style: core.Style{Width: core.Pct(100)}},
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
			Children: []core.Node{
				ui.Tabs[string]{
					Options: []ui.Option[string]{
						{Value: "all", Label: "全部"},
						{Value: "language", Label: "语言/汉化"},
						{Value: "other", Label: "其他"},
						{Value: "r18", Label: "私享内容"},
					},
					Size: ui.SizeSmall, Value: category.Get,
					OnChange: func(v string) { category.Set(v); limit.Set(30) },
					Label:    "补丁分类", TestID: "patches-category",
				},
				chipButton(cx, "仅汉化", "patches-zh-only", func() bool { return zhOnly.Get() }, func() {
					zhOnly.Set(!zhOnly.GetUntracked())
					limit.Set(30)
				}),
				chipButton(cx, "显示 R18 内容", "patches-adult", func() bool { return showAdult.Get() }, func() {
					showAdult.Set(!showAdult.GetUntracked())
					limit.Set(30)
				}),
				core.Spacer(),
				core.Text{TestID: "patches-count", ContentFunc: func() string {
					return fmt.Sprintf("索引 %d 款 / %d 条（坏行 %d）· 匹配 %d 款", len(all), totalPatches, bad, len(filterNow()))
				}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			},
		},
	)

	content := core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		rows := filterNow()
		children := []core.Node{
			muted("补丁索引来自插件内置的 patch-db.jsonl（上游 steampatchlibrary，随包离线）。本客户端只提供浏览与打开来源页；不自动下载/解压/覆盖游戏文件。私享内容（R18）默认隐藏，需显式开启。"),
		}
		if msg.Get() != "" {
			children = append(children, core.Text{ContentFunc: msg.Get, Style: core.Style{FontSize: fsSm, Color: colAccent}})
		}
		if len(rows) == 0 {
			children = append(children, emptyCard(lucide.Package, "没有匹配的补丁条目", "换一个搜索词或分类条件。"))
			return core.VStack(core.Style{Padding: core.All(pad), Gap: sp2}, children...)
		}
		lim := limit.Get()
		if lim < 30 {
			lim = 30
		}
		shown := rows
		if len(shown) > lim {
			shown = shown[:lim]
		}
		for _, s := range shown {
			stat := s
			chips := []core.Node{chip(fmt.Sprintf("%d 条补丁", stat.Total), colAccent, colAccSoft())}
			if stat.Zh > 0 {
				chips = append(chips, chip(fmt.Sprintf("汉化 %d", stat.Zh), colOK(), colOK().Faded(0.14)))
			}
			if stat.Other > 0 {
				chips = append(chips, chip(fmt.Sprintf("其他 %d", stat.Other), colMuted, colMuted.Faded(0.1)))
			}
			if stat.Adult > 0 {
				chips = append(chips, chip(fmt.Sprintf("私享 %d", stat.Adult), colWarn(), colWarn().Faded(0.14)))
			}
			patchRows := make([]core.Node, 0, 4)
			for _, p := range patches.VisiblePatches(stat, showAdult.Get()) {
				patch := p
				rowChips := []core.Node{
					chip(patches.TypeLabel(patch.Type), colMuted, colMuted.Faded(0.1)),
					chip(patches.CategoryLabel(patch.Category), colAccent, colAccSoft()),
				}
				if patches.IsZh(patch.Name) {
					rowChips = append(rowChips, chip("汉化", colOK(), colOK().Faded(0.14)))
				}
				if cert := patches.CertLabel(patch.Cert); cert != "" {
					rowChips = append(rowChips, chip(cert, colGold(), colGold().Faded(0.14)))
				}
				if patch.Manual {
					rowChips = append(rowChips, chip("手动源", colWarn(), colWarn().Faded(0.14)))
				}
				if patch.NeedsProxy {
					rowChips = append(rowChips, chip("需代理", colWarn(), colWarn().Faded(0.14)))
				}
				right := []core.Node{}
				parsed, perr := url.Parse(strings.TrimSpace(patch.URL))
				if perr == nil && parsed.Scheme == "https" && parsed.Host != "" {
					u := parsed.String()
					right = append(right, ui.Button{Text: "打开来源", Icon: lucide.ArrowUpRight, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						TestID: "patch-open-" + patch.ID, OnPress: func() { openURL(u) }})
				} else {
					right = append(right, chip("无可用链接", colFaint(), colFaint().Faded(0.1)))
				}
				patchRows = append(patchRows, core.HStack(core.Style{
					Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap, Padding: core.Symmetric(4, 0),
					Borders: core.Edges{Top: 1}, BorderColor: colBorder.Faded(0.4),
				},
					core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(220)},
						core.Text{Content: patch.Name, MaxLines: 2, Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colInk()}},
						core.HStack(core.Style{Gap: sp1, AlignItems: core.AlignCenter, Wrap: core.Wrap},
							func() []core.Node {
								nodes := append([]core.Node{}, rowChips...)
								if patch.SourceLabel != "" {
									nodes = append(nodes, txt("来源："+patch.SourceLabel, fs2xs, core.FontWeightNormal, colFaint()))
								}
								if patch.Version != "" {
									nodes = append(nodes, txt("版本 "+patch.Version, fs2xs, core.FontWeightNormal, colFaint()))
								}
								return nodes
							}()...,
						),
					),
					core.HStack(core.Style{Gap: sp1, AlignItems: core.AlignCenter}, right...),
				))
			}
			children = append(children, core.VStack(core.Style{
				Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
				Padding: core.All(sp3), Gap: sp2, Margin: core.Edges{Bottom: sp2},
			},
				core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
					icon(lucide.Package, 16, colAccent, ""),
					core.Text{TestID: "patch-game-" + stat.AppID, Content: stat.Name, MaxLines: 1,
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
					txt("AppID "+stat.AppID, fs2xs, core.FontWeightNormal, colFaint()),
				),
				core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: chips},
				core.VStack(core.Style{Gap: 0}, patchRows...),
			))
		}
		if len(shown) < len(rows) {
			children = append(children, core.HStack(core.Style{AlignItems: core.AlignCenter},
				ui.Button{Text: fmt.Sprintf("加载更多（已显示 %d / %d）", len(shown), len(rows)),
					Variant: ui.ButtonSecondary, TestID: "patches-more",
					OnPress: func() { limit.Set(lim + 30) }}))
		}
		return core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
			core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp2}, children...))
	})

	body := core.VStack(core.Style{FlexGrow: 1},
		toolbar,
		core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []core.Node{
			core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{content}},
		}},
	)
	return navPage(cx, "游戏补丁", "page-patches", back, nil, body)
}
