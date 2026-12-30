package view

import (
	"fmt"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

const handheldRows = 3

// handheldFilter 过滤掌机模式游戏：可选仅已安装；只保留 Game 类型（appType 为 nil 视为未知、保留）。
func handheldFilter(lib []api.GameEntry, onlyInstalled bool) []api.GameEntry {
	out := make([]api.GameEntry, 0, len(lib))
	for _, g := range lib {
		if onlyInstalled && (g.Installed == nil || !*g.Installed) {
			continue
		}
		if g.AppType != nil && *g.AppType != "" && !strings.EqualFold(*g.AppType, "Game") {
			continue
		}
		out = append(out, g)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].PlaytimeMinutes, out[j].PlaytimeMinutes
		switch {
		case a == nil && b == nil:
			return out[i].AppID < out[j].AppID
		case a == nil:
			return false
		case b == nil:
			return true
		case *a != *b:
			return *a > *b
		default:
			return out[i].AppID < out[j].AppID
		}
	})
	return out
}

// handheldCols 按可用宽度决定列数：手机 2 列、中窗 3 列、宽屏 4 列。
func handheldCols(width int) int {
	switch {
	case width < 560:
		return 2
	case width < 900:
		return 3
	default:
		return 4
	}
}

func handheldPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	onlyInstalled := core.NewSignal(cx, true)
	page := core.NewSignal(cx, 0)
	focus := core.NewSignal(cx, 0)
	width := core.NewSignal(cx, 1000)
	launchMsg := core.NewSignal(cx, "")

	cols := func() int { return handheldCols(width.GetUntracked()) }

	current := func() ([]api.GameEntry, int, int) {
		lib, _ := st.Library.Get()
		list := handheldFilter(lib, onlyInstalled.Get())
		pageSize := cols() * handheldRows
		pageCount := (len(list) + pageSize - 1) / pageSize
		if pageCount < 1 {
			pageCount = 1
		}
		p := page.GetUntracked()
		if p >= pageCount {
			p = pageCount - 1
		}
		if p < 0 {
			p = 0
		}
		start := p * pageSize
		end := start + pageSize
		if end > len(list) {
			end = len(list)
		}
		if start > len(list) {
			start = len(list)
		}
		return list[start:end], p, pageCount
	}

	openDetail := func(g api.GameEntry) { nav.Push(route{Name: "game", AppID: g.AppID}) }
	launch := func(g api.GameEntry) {
		if cx.Env().OS() == core.OSAndroid {
			launchMsg.Set("Android 端不支持直接启动 PC 游戏（仅查看）")
			return
		}
		if u, ok := steamRunURL(uint64(g.AppID)); ok {
			cx.OpenURL(u, func(opened bool) {
				if opened {
					launchMsg.Set("已交给系统 Steam 协议启动：" + DisplayName(g))
				} else {
					launchMsg.Set("无法启动（系统未注册 Steam 协议？）")
				}
			})
		} else {
			launchMsg.Set("AppID 非法，无法拼装启动地址")
		}
	}

	moveFocus := func(delta int) {
		pageCtx, _, _ := current()
		if len(pageCtx) == 0 {
			return
		}
		next := focus.GetUntracked() + delta
		if next < 0 {
			next = 0
		}
		if next >= len(pageCtx) {
			next = len(pageCtx) - 1
		}
		focus.Set(next)
	}
	setPage := func(delta int) {
		maxPage := 0
		if _, _, pc := current(); pc > 0 {
			maxPage = pc - 1
		}
		next := page.GetUntracked() + delta
		if next < 0 {
			next = 0
		}
		if next > maxPage {
			next = maxPage
		}
		page.Set(next)
		focus.Set(0)
	}
	toggleFilter := func() {
		onlyInstalled.Set(!onlyInstalled.GetUntracked())
		page.Set(0)
		focus.Set(0)
	}
	openFocused := func() {
		cur, _, _ := current()
		f := focus.GetUntracked()
		if f >= 0 && f < len(cur) {
			openDetail(cur[f])
		}
	}
	launchFocused := func() {
		cur, _, _ := current()
		f := focus.GetUntracked()
		if f >= 0 && f < len(cur) {
			launch(cur[f])
		}
	}

	// 键盘映射：方向键移动焦点 / Enter 打开详情 / PgUp PgDn 翻页 / F 切换筛选 / L 启动
	cx.OnKeyWith("arrowleft", core.KeyOptions{When: core.KeyAlways}, func() { moveFocus(-1) })
	cx.OnKeyWith("arrowright", core.KeyOptions{When: core.KeyAlways}, func() { moveFocus(1) })
	cx.OnKeyWith("arrowup", core.KeyOptions{When: core.KeyAlways}, func() { moveFocus(-cols()) })
	cx.OnKeyWith("arrowdown", core.KeyOptions{When: core.KeyAlways}, func() { moveFocus(cols()) })
	cx.OnKeyWith("enter", core.KeyOptions{When: core.KeyAlways}, openFocused)
	cx.OnKeyWith("pagedown", core.KeyOptions{When: core.KeyAlways}, func() { setPage(1) })
	cx.OnKeyWith("pageup", core.KeyOptions{When: core.KeyAlways}, func() { setPage(-1) })
	cx.OnKeyWith("f", core.KeyOptions{When: core.KeyAlways}, toggleFilter)
	cx.OnKeyWith("l", core.KeyOptions{When: core.KeyAlways}, launchFocused)

	header := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = width.Get() // 宽度变化会改变列数/每页数量
		lib, ok := st.Library.Get()
		_, p, pc := current()
		count := len(handheldFilter(lib, onlyInstalled.Get()))
		info := "读取中…"
		if ok {
			info = fmt.Sprintf("共 %d 款 · 第 %d / %d 页 · 焦点 %d", count, p+1, pc, focus.Get()+1)
		}
		filterLabel := "仅已安装"
		if !onlyInstalled.Get() {
			filterLabel = "显示全部"
		}
		return core.VStack(cardStyle(),
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				icon(lucide.Gamepad2, 18, colAccent, ""),
				txt("掌机模式", fsLg, core.FontWeightSemibold, colInk()),
				chip("大磁贴 · 远距离可读 · 方向键/手柄可逛", colMuted, colMuted.Faded(0.1)),
				core.Spacer(),
				core.Text{TestID: "handheld-info", Content: info, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			),
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				ui.Button{Text: filterLabel, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "handheld-filter", OnPress: toggleFilter},
				ui.Button{Text: "上一页", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "handheld-prev", OnPress: func() { setPage(-1) }},
				ui.Button{Text: "下一页", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "handheld-next", OnPress: func() { setPage(1) }},
				ui.Button{Text: "打开详情", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "handheld-detail", OnPress: openFocused},
				ui.Button{Text: "启动游戏", Icon: lucide.Play, Size: ui.SizeSmall, TestID: "handheld-launch", OnPress: launchFocused},
			),
			muted("键盘：方向键移动焦点 · Enter 打开详情 · PgUp/PgDn 翻页 · F 切换筛选 · L 启动。启动只交给系统 Steam 协议（steam://rungameid/<appid>），不 spawn 进程、不执行 shell。"),
			core.Show{When: func() bool { return launchMsg.Get() != "" }, Then: func(*core.Scope) core.Node {
				return core.Text{TestID: "handheld-msg", ContentFunc: launchMsg.Get, Style: core.Style{FontSize: fsSm, Color: colAccent}}
			}},
		)
	})

	body := core.Dynamic(func(cx *core.Scope) core.Node {
		pad := pagePad(cx)
		_, ok := st.Library.Get()
		w := int(width.Get())
		if err := st.Library.Err(); err != nil {
			return core.VStack(core.Style{Padding: core.All(pad)}, errorCard(err, func() { st.Library.Refetch(); st.Root.Refetch() }))
		}
		if st.Library.Loading() && !ok {
			return loadingCard("读取本机游戏库…")
		}
		cur, _, _ := current()
		if len(cur) == 0 {
			hint := "点「显示全部」查看未安装条目，或确认 Steam 库读取正常。"
			return emptyCard(lucide.Gamepad2, "没有可显示的游戏", hint)
		}
		if w < 300 {
			w = 390
		}
		cc := handheldCols(w)
		gap := 12.0
		usable := float64(w) - float64(pad)*2
		cellW := core.Points((usable - gap*float64(cc-1)) / float64(cc))
		if cellW < 60 {
			cellW = 60
		}
		f := focus.Get()
		rows := make([]core.Node, 0, handheldRows)
		for r := 0; r < handheldRows; r++ {
			cells := make([]core.Node, 0, cc)
			for c := 0; c < cc; c++ {
				i := r*cc + c
				if i >= len(cur) {
					cells = append(cells, core.View{Style: core.Style{Width: core.Pt(cellW)}})
					continue
				}
				g := cur[i]
				name := DisplayName(g)
				selected := i == f
				border := colBorder
				bw := core.Points(1)
				if selected {
					border = colAccent
					bw = 3
				}
				idx := i
				cells = append(cells, core.View{
					TestID:  fmt.Sprintf("handheld-tile-%d", g.AppID),
					Label:   "打开 " + name,
					OnPress: func(core.PressEvent) { focus.Set(idx); openDetail(g) },
					Style: core.Style{
						Width: core.Pt(cellW), Background: colSurface, CornerRadius: 14,
						BorderWidth: bw, BorderColor: border, Padding: core.All(sp2), Gap: sp2,
					},
					Children: []core.Node{
						coverImage(ptrStr(g.CoverURL), name+" 封面", core.Style{Width: core.Pct(100), AspectRatio: 2.0 / 3.0, CornerRadius: 10}),
						core.Text{Content: name, MaxLines: 2, Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightSemibold, Color: colInk()}},
						core.HStack(core.Style{Gap: sp1, AlignItems: core.AlignCenter},
							core.Text{Content: "时长 " + Playtime(g.PlaytimeMinutes), Style: core.Style{FontSize: fsXs, Color: colMuted}},
							core.Spacer(),
							func() core.Node {
								if g.Installed != nil && *g.Installed {
									return txt("已安装", fs2xs, core.FontWeightMedium, colOK())
								}
								return txt("未安装", fs2xs, core.FontWeightMedium, colWarn())
							}(),
						),
					},
				})
			}
			rows = append(rows, core.HStack(core.Style{Direction: core.Row, Gap: sp3, AlignItems: core.AlignStart, JustifyContent: core.JustifyCenter}, cells...))
		}
		return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4, AlignItems: core.AlignCenter},
			core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1180), Padding: core.Symmetric(0, pad)}, Children: []core.Node{header}},
			core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1180), Padding: core.Edges{Left: pad, Right: pad, Bottom: pad}, Gap: sp3, AlignItems: core.AlignCenter}, rows...),
		)
	})

	content := core.View{
		Style: core.Style{FlexGrow: 1},
		OnLayout: func(b core.Bounds) {
			if w := int(b.Size.Width); w > 0 && w != width.GetUntracked() {
				width.Set(w)
			}
		},
		Children: []core.Node{
			core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{body}},
		},
	}
	return navPage(cx, "掌机模式", "page-handheld", back, nil, content)
}
