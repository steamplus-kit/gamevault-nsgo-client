package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/state"
)

// gameMeta 描述游戏大厅里的一个休闲游戏（来自旧 Android 客户端的游戏模块，
// 用 Go + NSGo 原生视图 + nsgo-game 的 gameloop / undo / random 重新实现）。
type gameMeta struct {
	ID    string
	Title string
	Desc  string
	Tag   string
	Icon  func() *core.SVG
	Tone  func() core.Color
}

func toneAccent() core.Color { return colAccent }

var gameMetas = []gameMeta{
	{ID: state.Game2048, Title: "2048", Desc: "滑动合并数字方块，支持撤销", Tag: "益智", Icon: lucide.LayoutGrid, Tone: colGold},
	{ID: state.GameGomoku, Title: "五子棋", Desc: "15 路棋盘，启发式 AI 对战", Tag: "棋类", Icon: lucide.Grid3x3, Tone: toneAccent},
	{ID: state.GameSnake, Title: "贪吃蛇", Desc: "固定步长循环驱动的街机经典", Tag: "街机", Icon: lucide.Activity, Tone: colOK},
	{ID: state.GameSudoku, Title: "数独", Desc: "唯一解生成 + 冲突检测 + 提示", Tag: "益智", Icon: lucide.Hash, Tone: colAcc2},
	{ID: state.GameBubbles, Title: "解压泡泡", Desc: "30 秒限时点爆泡泡", Tag: "解压", Icon: lucide.Circle, Tone: colAmber},
	{ID: state.GameXiangqi, Title: "象棋大战", Desc: "完整走子规则 + alpha-beta AI", Tag: "棋类", Icon: lucide.Swords, Tone: func() core.Color { return colDanger }},
	{ID: state.GameCricket, Title: "赛博蛐蛐", Desc: "回合制机甲斗虫：能量与技能", Tag: "对战", Icon: lucide.Bug, Tone: colAcc2},
	{ID: state.GameAircraft, Title: "飞机大战", Desc: "60Hz 固定步长街机射击", Tag: "街机", Icon: lucide.Plane, Tone: toneAccent},
	{ID: state.GameFishing, Title: "钓鱼游戏", Desc: "抛竿看漂，卡鱼讯窗口提竿", Tag: "休闲", Icon: lucide.Fish, Tone: colOK},
}

func gameMetaByID(id string) (gameMeta, bool) {
	for _, m := range gameMetas {
		if m.ID == id {
			return m, true
		}
	}
	return gameMeta{}, false
}

// gameRecordText 返回某项记录的可读文案（0 = 暂无记录）。
func gameRecordText(st *state.State, m gameMeta) func() string {
	return func() string {
		switch m.ID {
		case state.Game2048:
			if v := st.Best2048.Get(); v > 0 {
				return fmt.Sprintf("最高 %d 分", v)
			}
		case state.GameGomoku:
			w, l := st.GomokuWins.Get(), st.GomokuLosses.Get()
			if w+l > 0 {
				return fmt.Sprintf("%d 胜 %d 负", w, l)
			}
		case state.GameSnake:
			if v := st.BestSnake.Get(); v > 0 {
				return fmt.Sprintf("最高 %d 分", v)
			}
		case state.GameSudoku:
			if v := st.SudokuSolved.Get(); v > 0 {
				return fmt.Sprintf("已通关 %d 局", v)
			}
		case state.GameBubbles:
			if v := st.BestBubbles.Get(); v > 0 {
				return fmt.Sprintf("最高 %d 连爆", v)
			}
		case state.GameXiangqi:
			w, l := st.XiangqiWins.Get(), st.XiangqiLosses.Get()
			if w+l > 0 {
				return fmt.Sprintf("%d 胜 %d 负", w, l)
			}
		case state.GameCricket:
			if v := st.CricketWins.Get(); v > 0 {
				return fmt.Sprintf("%d 胜", v)
			}
		case state.GameAircraft:
			if v := st.BestAircraft.Get(); v > 0 {
				return fmt.Sprintf("最高 %d 分", v)
			}
		case state.GameFishing:
			if v := st.BestFishing.Get(); v > 0 {
				return fmt.Sprintf("最高 %d 金币", v)
			}
		}
		return "暂无记录"
	}
}

func gameIconNode(m gameMeta, size core.Points) core.Node {
	return core.Icon{SVG: m.Icon(), Style: core.Style{FontSize: size, Color: m.Tone()}, Label: ""}
}

func gameCardNode(cx *core.Scope, st *state.State, m gameMeta, nav *base.Nav[route], compact bool) core.Node {
	desc := m.Desc
	if compact {
		desc = ""
	}
	children := []core.Node{
		core.View{Style: core.Style{
			Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 10,
			Background: m.Tone().Faded(0.16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
		}, Children: []core.Node{gameIconNode(m, 18)}},
		core.VStack(core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1)},
			core.Text{Content: m.Title, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
			core.Text{ContentFunc: gameRecordText(st, m), Style: core.Style{FontSize: fsXs, Color: colMuted}},
		),
		chip(m.Tag, m.Tone(), m.Tone().Faded(0.12)),
	}
	if desc != "" {
		children = append(children, core.Text{Content: desc, Style: core.Style{FontSize: fsXs, Color: colMuted}})
	}
	return pressableCard(
		"hub-game-"+m.ID,
		"打开游戏 "+m.Title,
		func() { nav.Push(route{Name: "play", GameID: m.ID}) },
		core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: sp3, Wrap: core.Wrap,
			Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
			Padding: core.All(sp3), FlexGrow: 1, FlexBasis: core.Pt(230), MinWidth: core.Pt(220),
		},
		children...,
	)
}

func gamesHubPage(cx *core.Scope, st *state.State, nav *base.Nav[route], back func()) base.NavPage {
	pad := pagePad(cx)
	cards := make([]core.Node, 0, len(gameMetas))
	for _, m := range gameMetas {
		cards = append(cards, gameCardNode(cx, st, m, nav, false))
	}
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1000), Padding: core.All(pad), Gap: sp4},
					core.VStack(core.Style{
						Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 16, Padding: core.All(sp5), Gap: sp2,
						Gradients: []core.Gradient{core.LinearGradient(135, colAccent.Faded(0.15), colAcc2().Faded(0.08), core.Transparent)},
					},
						core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
							icon(lucide.Gamepad2, 20, colAccent, ""),
							txt("游戏大厅", fsXl, core.FontWeightBold, colInk()),
							chip("Go + NSGo + nsgo-game", colAccent, colAccSoft()),
						),
						muted("旧 Android 客户端的休闲游戏模块用 Go 重写：棋盘用 NSGo 原生视图，贪吃蛇与泡泡计时用 nsgo-game/gameloop 固定步长循环，2048 用 nsgo-game/undo 悔棋栈，随机数用 nsgo-game/random。"),
					),
					core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3}, Children: cards},
					core.VStack(cardStyle(),
						core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
							icon(lucide.Layers, 16, colMuted, ""),
							txt("尚未接入（里程碑 4）", fsBase, core.FontWeightSemibold, colInk()),
						),
						muted("旧版九个休闲游戏已全部迁移到 Go 版本（2048 / 五子棋 / 贪吃蛇 / 数独 / 解压泡泡 / 象棋大战 / 赛博蛐蛐 / 飞机大战 / 钓鱼游戏）。仍未接入：成就商店、赛季与游戏工具静态数据页——如实标注，不显示假入口。"),
					),
					core.HStack(core.Style{Gap: sp2, Wrap: core.Wrap, AlignItems: core.AlignCenter},
						secondaryButton("清空本机游戏记录", "games-reset-records", func() {
							st.ResetGameRecords()
						}),
					),
				),
			),
		},
	}
	return navPage(cx, "游戏大厅", "page-games", back, nil, body)
}

func miniGamePage(cx *core.Scope, st *state.State, gameID string, nav *base.Nav[route], back func()) base.NavPage {
	meta, ok := gameMetaByID(gameID)
	if !ok {
		body := core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.VStack(core.Style{Padding: core.All(pagePad(cx))},
				emptyCard(lucide.Gamepad2, "未找到游戏", "返回游戏大厅重新选择。")),
		}}
		return navPage(cx, "游戏", "page-play", back, nil, body)
	}
	var content core.Node
	switch gameID {
	case state.Game2048:
		content = view2048(cx, st)
	case state.GameGomoku:
		content = viewGomoku(cx, st)
	case state.GameSnake:
		content = viewSnake(cx, st)
	case state.GameSudoku:
		content = viewSudoku(cx, st)
	case state.GameBubbles:
		content = viewBubbles(cx, st)
	case state.GameXiangqi:
		content = viewXiangqi(cx, st)
	case state.GameCricket:
		content = viewCricket(cx, st)
	case state.GameAircraft:
		content = viewAircraft(cx, st)
	case state.GameFishing:
		content = viewFishing(cx, st)
	default:
		content = emptyCard(lucide.Gamepad2, "未接入", "该游戏尚未迁移。")
	}
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				core.VStack(core.Style{
					Width: core.Pct(100), MaxWidth: core.Pt(760), Padding: core.All(pagePad(cx)), Gap: sp4,
					AlignItems: core.AlignCenter,
				}, content),
			),
		},
	}
	return navPage(cx, meta.Title, "page-play-"+gameID, back, nil, body)
}

// moreFeaturesSection 是概览页的「更多功能」入口（旧桌面端/移动端页面在 NSGo 客户端的入口）。
func moreFeaturesSection(cx *core.Scope, st *state.State, nav *base.Nav[route]) core.Node {
	type item struct {
		text, testID, route string
		icon                func() *core.SVG
	}
	items := []item{
		{"掌机模式", "dash-handheld", "handheld", lucide.Gamepad2},
		{"系列收藏", "dash-series", "series", lucide.Layers},
		{"绝版游戏", "dash-delisted", "delisted", lucide.Ban},
		{"消费分析", "dash-spending", "spending", lucide.Coins},
		{"游戏补丁", "dash-patches", "patches", lucide.Package},
		{"AI 对话", "dash-chat", "chat", lucide.Bot},
	}
	btns := make([]core.Node, 0, len(items))
	for _, it := range items {
		entry := it
		btns = append(btns, ui.Button{
			Text: entry.text, Icon: entry.icon, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			TestID:  entry.testID,
			OnPress: func() { nav.Push(route{Name: entry.route}) },
		})
	}
	notice := core.Dynamic(func(cx *core.Scope) core.Node {
		if m := st.UpdateManifest.Get(); m != nil {
			return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				chip("发现新版本 "+m.Version, colAccent, colAccSoft()),
				txt("到「设置 → 应用更新」下载并安装", fsXs, core.FontWeightNormal, colMuted),
			)
		}
		return core.Spacer()
	})
	return sectionCard("更多功能",
		[]core.Node{ui.Button{Text: "检查更新", Icon: lucide.RefreshCw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "dash-update",
			OnPress: func() { nav.Push(route{Name: "update"}) }}},
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: btns},
		notice,
	)
}

// gamesDashSection 是概览页的「休闲游戏」入口卡片（移动端也可一键进入）。
func gamesDashSection(cx *core.Scope, st *state.State, nav *base.Nav[route]) core.Node {
	rows := make([]core.Node, 0, len(gameMetas))
	for _, m := range gameMetas {
		meta := m
		rows = append(rows, ui.Button{
			Text: meta.Title, Icon: meta.Icon, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			TestID:  "dash-play-" + meta.ID,
			OnPress: func() { nav.Push(route{Name: "play", GameID: meta.ID}) },
		})
	}
	return sectionCard("休闲游戏（Go + nsgo-game）",
		[]core.Node{ui.Button{Text: "游戏大厅", Icon: lucide.Gamepad2, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "dash-games",
			OnPress: func() { nav.Push(route{Name: "games"}) }}},
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: rows},
	)
}
