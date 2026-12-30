package view

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
	"github.com/SmallRob/gamevault-go-client/internal/state"
	"github.com/SmallRob/gamevault-go-client/internal/theme"
)

func settingsPage(cx *core.Scope, st *state.State) base.NavPage {
	cfg := st.Config.Get()
	baseURL := core.NewSignal(cx, cfg.BaseURL)
	token := core.NewSignal(cx, cfg.Token)
	gog := core.NewSignal(cx, cfg.Gog)
	msg := core.NewSignal(cx, "")

	save := func(next state.Config, note string) {
		if err := st.SaveConfig(next); err != nil {
			msg.Set("保存失败：" + err.Error())
			return
		}
		st.RefreshAll()
		msg.Set(note)
	}

	pad := pagePad(cx)

	// ── 连接 ──
	statusLine := core.Dynamic(func(cx *core.Scope) core.Node {
		// 错误优先：Resource 出错时会保留旧值，不能把旧连接当当前状态。
		if err := st.Core.Err(); err != nil {
			code, detail, _ := errorText(err)
			return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				chip("未连接 "+code, colDanger, colDanger.Faded(0.12)),
				core.Text{Content: detail, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			)
		}
		if v, ok := st.Core.Get(); ok {
			return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				chip("已连接", colOK(), colOK().Faded(0.14)),
				txt(fmt.Sprintf("core %s · 阶段 %s", v.Version, v.Stage), fsSm, core.FontWeightMedium, colOK()),
			)
		}
		return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			ui.Spinner{Size: 14, Label: "连接中"},
			txt("连接中…", fsSm, core.FontWeightNormal, colMuted),
		)
	})

	connCard := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.Monitor, 18, colAccent, ""),
			txt("连接（localapi）", fsLg, core.FontWeightSemibold, colInk()),
		),
		core.View{Style: core.Style{Gap: sp2}, Children: []core.Node{
			core.Text{Content: "core 地址", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{
				Value: baseURL.Get, OnChange: baseURL.Set, TestID: "settings-baseurl", Label: "core 地址",
				Placeholder: api.DefaultBaseURL, NoAutoCorrect: true,
				Style: core.Style{Width: core.Pct(100)},
			},
			core.Text{Content: "Bearer token", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{
				Value: token.Get, OnChange: token.Set, Masked: true, TestID: "settings-token", Label: "Bearer token",
				Placeholder: api.DefaultToken, NoAutoCorrect: true,
				Style: core.Style{Width: core.Pct(100)},
			},
			core.Text{Content: "GOG 用户名（可选，用于 /v1/platforms?gog=）", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{
				Value: gog.Get, OnChange: gog.Set, TestID: "settings-gog", Label: "GOG 用户名",
				Placeholder: "留空则不查询", NoAutoCorrect: true,
				Style: core.Style{Width: core.Pct(100)},
			},
		}},
		muted("桌面端默认连本机 http://127.0.0.1:8787（token 默认 gv-dev-token）。手机端请填运行 localapi 的 PC 内网地址（如 http://192.168.1.10:8787）与同一 token；手机读不到 PC 的 Steam 文件，必须经 PC 的 localapi 拿数据。"),
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: []core.Node{
			ui.Button{Text: "保存并重连", TestID: "settings-save", OnPress: func() {
				save(state.Config{BaseURL: baseURL.Get(), Token: token.Get(), Gog: gog.Get()}, "已保存，正在按新配置重新加载…")
			}},
			ui.Button{Text: "立即刷新", Variant: ui.ButtonSecondary, TestID: "settings-refresh", OnPress: func() {
				st.RefreshAll()
				msg.Set("已重新发起全部请求（重读 localapi 最新数据）")
			}},
			ui.Button{Text: "恢复默认", Variant: ui.ButtonSecondary, TestID: "settings-reset", OnPress: func() {
				baseURL.Set(api.DefaultBaseURL)
				token.Set(api.DefaultToken)
				gog.Set("")
				save(state.Config{BaseURL: api.DefaultBaseURL, Token: api.DefaultToken, Gog: ""}, "已恢复默认连接配置")
			}},
		}},
		statusLine,
		core.Show{When: func() bool { return msg.Get() != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{TestID: "settings-msg", ContentFunc: msg.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}}
		}},
	)

	// ── 外观 ──
	themeOption := func(m theme.Mode) core.Node {
		id := m.ID
		c1, c2 := theme.Swatch(id)
		selected := func() bool { return st.Theme.Get() == id }
		return core.View{
			TestID:  "theme-" + id,
			Label:   "切换到主题：" + m.Label,
			OnPress: func(core.PressEvent) { st.SaveTheme(id) },
			StyleFunc: func() core.Style {
				s := core.Style{
					Width:      core.Pt(156),
					Background: colSurface, CornerRadius: 10, Padding: core.All(sp3), Gap: sp2,
					BorderWidth: 1, BorderColor: colBorder,
				}
				if selected() {
					s.BorderColor = colAccent
					s.BorderWidth = 2
					s.Background = colAccSoft()
				}
				return s
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Width: core.Pct(100), Height: core.Pt(24), CornerRadius: 6,
						Background: c1,
						Gradients:  []core.Gradient{core.LinearGradient(135, c1, c2)},
					},
				},
				core.Text{Content: m.Label, Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
				core.Text{Content: m.Hint, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			},
		}
	}
	var themeOptions []core.Node
	for _, m := range theme.Modes {
		themeOptions = append(themeOptions, themeOption(m))
	}
	themeCard := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.Sparkles, 18, colGold(), ""),
			txt("外观主题", fsLg, core.FontWeightSemibold, colInk()),
		),
		muted("4 套皮肤与 tokens.css 同口径（深色 / 浅色 / 典雅蓝 / 高贵紫），外加「跟随系统」。切换立即生效并持久化。"),
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp3}, Children: themeOptions},
	)

	// ── 库默认视图 ──
	viewCard := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.LayoutGrid, 18, colAccent, ""),
			txt("游戏库默认视图", fsLg, core.FontWeightSemibold, colInk()),
		),
		ui.Tabs[string]{
			Options: []ui.Option[string]{
				{Value: "wall", Label: "封面墙"},
				{Value: "list", Label: "列表"},
			},
			Value:    st.LibView.Get,
			OnChange: st.SaveLibView,
			Label:    "默认库视图",
			TestID:   "settings-libview",
		},
	)

	// ── 关于 ──
	aboutCard := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.Gamepad2, 18, colAccent, ""),
			txt("关于 GameVault 客户端", fsLg, core.FontWeightSemibold, colInk()),
		),
		kvRow("客户端", "GameVault 0.1.0 · Go + NSGo + nsgo-ui", colText),
		kvRow("平台", platformText(cx), colText),
		kvRow("数据通道", "localapi（GET /v1/...，Bearer token）", colText),
		core.Dynamic(func(cx *core.Scope) core.Node {
			rootVal := unknownText
			if err := st.Root.Err(); err != nil {
				rootVal = "未找到（" + err.Error() + "）"
			} else if r, ok := st.Root.Get(); ok {
				rootVal = fmt.Sprintf("%s（来源 %s，标志分 %d）", r.Path, r.Source, r.Markers.Score)
			}
			return core.VStack(core.Style{Gap: sp1},
				kvRow("Steam 根", rootVal, colText),
				kvRow("Steam 库", countText(st.Library.Err(), st.Library.Get, func(l []api.GameEntry) string {
					return fmt.Sprintf("%d 款", len(l))
				}), colText),
				kvRow("分类夹", countText(st.Collections.Err(), st.Collections.Get, func(l []api.Collection) string {
					return fmt.Sprintf("%d 个", len(l))
				}), colText),
				kvRow("多平台", countText(st.Platforms.Err(), st.Platforms.Get, func(l []api.PlatformEntry) string {
					return fmt.Sprintf("%d 条", len(l))
				}), colText),
			)
		}),
		muted("数据只存本机，不登录、不上传。localapi 默认只监听 127.0.0.1；手机连接时必须显式 GV_CORE_BIND=0.0.0.0 并配 Bearer token（等于把本机数据开到局域网，请自行确认网络可信）。"),
	)

	// ── 尚未接入（计划内状态，与「读取失败」区分）──
	plannedCard := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			icon(lucide.Layers, 18, colMuted, ""),
			txt("尚未接入（后续里程碑）", fsLg, core.FontWeightSemibold, colInk()),
		),
		muted("以下能力来自原 Tauri / Capacitor 客户端，需要 localapi 新接口或独立的 Go 实现；当前版本明确标为「未接入」，不显示假数据："),
		core.Text{Content: "· 移动端 Steam 个人资料仪表盘（需 Steam 登录态）\n· 旧版九个休闲游戏均已迁移；成就商店 / 赛季 / 游戏工具静态数据页仍未接入\n· 桌面托盘 / 全局快捷键 / 托盘菜单等 Tauri 独有集成\n· 补丁仅提供索引浏览与打来源页（不自动下载/解压覆盖游戏文件）", Style: core.Style{FontSize: fsSm, Color: colMuted}},
	)

	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(860), Padding: core.All(pad), Gap: sp4},
					connCard, themeCard, viewCard, updateCard(cx, st), aboutCard, plannedCard,
				)),
		},
	}
	return navPage(cx, "设置", "page-settings", nil, nil, body)
}

func countText[T any](err error, get func() ([]T, bool), format func([]T) string) string {
	if err != nil {
		return "读取失败"
	}
	if v, ok := get(); ok {
		return format(v)
	}
	return unknownText
}

func platformText(cx *core.Scope) string {
	env := cx.Env()
	osName := "未知系统"
	switch env.OS() {
	case core.OSWindows:
		osName = "Windows"
	case core.OSMacOS:
		osName = "macOS"
	case core.OSAndroid:
		osName = "Android"
	case core.OSIOS:
		osName = "iOS"
	case core.OSLinux:
		osName = "Linux"
	}
	idiom := "桌面"
	if env.Idiom() == core.IdiomPhone {
		idiom = "手机"
	} else if env.Idiom() == core.IdiomTablet {
		idiom = "平板"
	}
	return osName + " · " + idiom
}
