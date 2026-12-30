package view

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/games/cricket"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

func viewCricket(cx *core.Scope, st *state.State) core.Node {
	battle := cricket.New(uint64(cx.Now().UnixNano()))
	ver := core.NewSignal(cx, 0)
	status := core.NewSignal(cx, "回合 1 · 选择你的行动")

	sync := func() {
		ver.Set(ver.Get() + 1)
	}

	act := func(action int) {
		if battle.Over {
			return
		}
		battle.Act(action)
		if battle.Over {
			if battle.Winner == "player" {
				status.Set("胜利！对手倒下了 🎉")
				st.IncrementGame("cricket_wins")
			} else {
				status.Set("战败……点「重开」再战一局")
			}
		} else {
			status.Set(fmt.Sprintf("回合 %d · 选择你的行动", battle.Turn+1))
		}
		sync()
	}

	restart := func() {
		battle = cricket.New(uint64(cx.Now().UnixNano()) + uint64(ver.Get()+1)*131)
		status.Set("新对局开始 · 回合 1 · 选择你的行动")
		sync()
	}

	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			icon(lucide.Bug, 18, colAcc2(), ""),
			txt("赛博蛐蛐 · 霓虹竞技场", fsBase, core.FontWeightSemibold, colInk()),
			chip("回合制自动斗虫", colMuted, colMuted.Faded(0.1)),
			core.Spacer(),
			core.Text{TestID: "cricket-record", ContentFunc: func() string {
				return fmt.Sprintf("%d 胜", st.CricketWins.Get())
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
		),
		core.Text{TestID: "cricket-status", ContentFunc: status.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	fighterPanel := func(f *cricket.Fighter, title string, tone core.Color, hpTestID, enTestID string) core.Node {
		hpFrac := float32(0)
		if f.MaxHP > 0 {
			hpFrac = float32(f.HP) / float32(f.MaxHP)
		}
		enFrac := float32(f.Energy) / 100
		return core.VStack(core.Style{
			FlexGrow: 1, FlexBasis: core.Pt(240), MinWidth: core.Pt(220),
			Background: colBG2(), BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12, Padding: core.All(sp3), Gap: sp2,
		},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				chip(title, tone, tone.Faded(0.16)),
				core.Text{Content: f.Name, MaxLines: 1, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
			),
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				txt("生命", fsXs, core.FontWeightNormal, colMuted),
				core.Spacer(),
				core.Text{TestID: hpTestID, Content: fmt.Sprintf("%d / %d", f.HP, f.MaxHP), Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colText}},
			),
			progressBar(hpFrac, tone),
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
				txt("能量", fsXs, core.FontWeightNormal, colMuted),
				core.Spacer(),
				core.Text{TestID: enTestID, Content: fmt.Sprintf("%d / 100", f.Energy), Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colText}},
			),
			progressBar(enFrac, colGold()),
			core.HStack(core.Style{Gap: sp3, Wrap: core.Wrap, AlignItems: core.AlignCenter},
				chip(fmt.Sprintf("攻击 %d", f.ATK), colMuted, colMuted.Faded(0.1)),
				chip(fmt.Sprintf("防御 %d", f.DEF), colMuted, colMuted.Faded(0.1)),
				chip(fmt.Sprintf("速度 %d", f.SPD), colMuted, colMuted.Faded(0.1)),
			),
		)
	}

	arena := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = ver.Get()
		return core.View{
			Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3, AlignItems: core.AlignStart},
			Children: []core.Node{
				fighterPanel(&battle.Player, "我方", colAccent, "cricket-player-hp", "cricket-player-energy"),
				fighterPanel(&battle.Enemy, "对手", colDanger, "cricket-enemy-hp", "cricket-enemy-energy"),
			},
		}
	})

	actions := core.Dynamic(func(cx *core.Scope) core.Node {
		_ = ver.Get()
		return core.VStack(core.Style{Gap: sp3},
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter},
				Children: []core.Node{
					ui.Button{Text: "撕咬（+25 能量）", Icon: lucide.Swords, Size: ui.SizeSmall, TestID: "cricket-bite", OnPress: func() { act(cricket.ActionBite) }},
					ui.Button{Text: "超频冲撞（50 能量）", Icon: lucide.Cpu, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "cricket-dash", OnPress: func() { act(cricket.ActionDash) }},
					ui.Button{Text: "散热回复", Icon: lucide.Activity, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "cricket-cool", OnPress: func() { act(cricket.ActionCool) }},
					ui.Button{Text: "重开", Icon: lucide.RotateCcw, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "cricket-restart", OnPress: restart},
				}},
			// 对战日志（显示最近 8 条）
			func() core.Node {
				start := 0
				if len(battle.Log) > 8 {
					start = len(battle.Log) - 8
				}
				lines := append([]string(nil), battle.Log[start:]...)
				rows := make([]core.Node, 0, len(lines))
				for _, ln := range lines {
					rows = append(rows, core.Text{Content: ln, Style: core.Style{FontSize: fsSm, Color: colText}})
				}
				return core.VStack(core.Style{
					Background: colBG2(), BorderWidth: 1, BorderColor: colBorder, CornerRadius: 10,
					Padding: core.All(sp3), Gap: 3,
				}, rows...)
			}(),
		)
	})

	_ = strings.TrimSpace
	return core.VStack(core.Style{Width: core.Pct(100), Gap: sp4}, header, arena, actions)
}
