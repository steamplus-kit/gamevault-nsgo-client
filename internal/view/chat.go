package view

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/ai"
	"github.com/SmallRob/gamevault-go-client/internal/state"
)

type chatMsg struct {
	Role  string `json:"role"` // user / assistant
	Text  string `json:"text"`
	Error bool   `json:"error,omitempty"`
	At    int64  `json:"at"`
}

func loadAIConfig(cx *core.Scope) ai.Config {
	cfg := ai.Config{Provider: "deepseek"}
	if raw, ok := cx.Storage().GetItem(state.KeyAIConfig); ok && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	cfg.Provider = ai.ProviderByKey(cfg.Provider).Key
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = ai.ProviderByKey(cfg.Provider).DefaultModel
	}
	return cfg
}

func loadChatMessages(cx *core.Scope) []chatMsg {
	raw, ok := cx.Storage().GetItem(state.KeyAIMessages)
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	var list []chatMsg
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	if len(list) > 40 {
		list = list[len(list)-40:]
	}
	return list
}

func saveChatMessages(cx *core.Scope, list []chatMsg) {
	if len(list) > 40 {
		list = list[len(list)-40:]
	}
	if blob, err := json.Marshal(list); err == nil {
		_ = cx.Storage().SetItem(state.KeyAIMessages, string(blob))
	}
}

func chatEqual(a, b []chatMsg) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// buildLibrarySnapshot 生成注入系统提示词的本机游戏库摘要（只读真实数据，未知不补 0）。
func buildLibrarySnapshot(st *state.State) string {
	var b strings.Builder
	if st.Core.Err() != nil {
		b.WriteString("localapi 当前不可用。\n")
	}
	if coreInfo, ok := st.Core.Get(); ok && st.Core.Err() == nil {
		fmt.Fprintf(&b, "core 版本：%s（阶段 %s）\n", coreInfo.Version, coreInfo.Stage)
	}
	lib, ok := st.Library.Get()
	if err := st.Library.Err(); err != nil || !ok {
		b.WriteString("游戏库尚未读取成功，无法提供具体库内数据。\n")
	} else {
		installed, installedUnknown, withTime, unknownTime := 0, 0, 0, 0
		var totalMin uint64
		for _, g := range lib {
			if g.Installed == nil {
				installedUnknown++
			} else if *g.Installed {
				installed++
			}
			if g.PlaytimeMinutes != nil {
				totalMin += *g.PlaytimeMinutes
				withTime++
			} else {
				unknownTime++
			}
		}
		fmt.Fprintf(&b, "本机游戏共 %d 款；已安装 %d 款，安装状态未知 %d 款；累计时长 %s（有时长记录 %d 款，未知 %d 款）。\n",
			len(lib), installed, installedUnknown, Playtime(&totalMin), withTime, unknownTime)
		ranked := make([]int, len(lib))
		for i := range ranked {
			ranked[i] = i
		}
		sort.SliceStable(ranked, func(i, j int) bool {
			a, c := lib[ranked[i]].PlaytimeMinutes, lib[ranked[j]].PlaytimeMinutes
			if a == nil && c == nil {
				return lib[ranked[i]].AppID < lib[ranked[j]].AppID
			}
			if a == nil {
				return false
			}
			if c == nil {
				return true
			}
			return *a > *c
		})
		b.WriteString("时长最高的前 15 款：\n")
		for i := 0; i < len(ranked) && i < 15; i++ {
			g := lib[ranked[i]]
			fmt.Fprintf(&b, "- %s（AppID %d，时长 %s，%s）\n", DisplayName(g), g.AppID, Playtime(g.PlaytimeMinutes), InstalledLabel(g.Installed))
		}
	}
	if cols, ok := st.Collections.Get(); ok && st.Collections.Err() == nil {
		fmt.Fprintf(&b, "Steam 分类夹 %d 个。\n", len(cols))
	}
	return strings.TrimSpace(b.String())
}

func chatPage(cx *core.Scope, st *state.State, back func()) base.NavPage {
	cfg := loadAIConfig(cx)
	provider := core.NewSignal(cx, cfg.Provider)
	model := core.NewSignal(cx, cfg.Model)
	apiKey := core.NewSignal(cx, cfg.APIKey)
	apiURL := core.NewSignal(cx, cfg.APIURL)
	showSettings := core.NewSignal(cx, !cfg.Configured())
	notice := core.NewSignal(cx, "")
	input := core.NewSignal(cx, "")
	sending := core.NewSignal(cx, false)
	messages := core.NewSignalFunc(cx, loadChatMessages(cx), chatEqual)
	scrollRef := &core.Ref{}

	currentCfg := func() ai.Config {
		p := ai.ProviderByKey(provider.GetUntracked())
		return ai.Config{
			Provider: p.Key,
			Model:    strings.TrimSpace(model.GetUntracked()),
			APIKey:   strings.TrimSpace(apiKey.GetUntracked()),
			APIURL:   strings.TrimSpace(apiURL.GetUntracked()),
		}
	}

	saveCfg := func() {
		c := currentCfg()
		if strings.TrimSpace(c.Model) == "" {
			c.Model = ai.ProviderByKey(c.Provider).DefaultModel
			model.Set(c.Model)
		}
		if blob, err := json.Marshal(c); err == nil {
			_ = cx.Storage().SetItem(state.KeyAIConfig, string(blob))
		}
		showSettings.Set(false)
		if c.Configured() {
			notice.Set("AI 配置已保存（仅存本机）")
		} else {
			notice.Set("还没填 API Key：填写后才能发送")
		}
	}

	clearChat := func() {
		messages.Set(nil)
		cx.Storage().RemoveItem(state.KeyAIMessages)
		notice.Set("已清空对话记录")
	}

	updateLast := func(fn func(*chatMsg)) {
		list := append([]chatMsg(nil), messages.GetUntracked()...)
		if len(list) == 0 {
			return
		}
		fn(&list[len(list)-1])
		messages.Set(list)
	}

	send := func() {
		if sending.GetUntracked() {
			return
		}
		text := strings.TrimSpace(input.GetUntracked())
		if text == "" {
			return
		}
		c := currentCfg()
		if !c.Configured() {
			showSettings.Set(true)
			notice.Set("请先填写并保存 API Key")
			return
		}
		now := cx.Now().UnixMilli()
		history := append([]chatMsg(nil), messages.GetUntracked()...)
		history = append(history, chatMsg{Role: "user", Text: text, At: now})
		history = append(history, chatMsg{Role: "assistant", Text: "", At: now + 1})
		messages.Set(history)
		saveChatMessages(cx, history)
		input.Set("")
		sending.Set(true)
		showSettings.Set(false)
		notice.Set("")
		scrollRef.ScrollToEnd(false)

		// 组装请求消息：系统提示词（注入本机游戏库摘要）+ 最近 20 条对话
		reqMsgs := []ai.Message{{Role: "system", Content: ai.BuildSystemPrompt(buildLibrarySnapshot(st))}}
		start := 0
		if len(history)-1 > 20 {
			start = len(history) - 1 - 20
		}
		for _, m := range history[start : len(history)-1] {
			role := m.Role
			if role != "assistant" {
				role = "user"
			}
			reqMsgs = append(reqMsgs, ai.Message{Role: role, Content: m.Text})
		}

		ctx := cx.Context()
		ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
		go func() {
			defer cancel()
			_, err := ai.Chat(ctx, c, reqMsgs, func(delta string) {
				cx.Post(func() {
					updateLast(func(m *chatMsg) { m.Text += delta })
					scrollRef.ScrollToEnd(false)
				})
			})
			cx.Post(func() {
				updateLast(func(m *chatMsg) {
					if err != nil {
						m.Error = true
						if strings.TrimSpace(m.Text) == "" {
							m.Text = "出错了：" + err.Error()
						} else {
							m.Text += "\n\n[输出中断] " + err.Error()
						}
					} else if strings.TrimSpace(m.Text) == "" {
						m.Text = "（接口返回了空内容）"
					}
				})
				sending.Set(false)
				saveChatMessages(cx, messages.GetUntracked())
				scrollRef.ScrollToEnd(false)
			})
		}()
	}

	cx.OnKeyWith("mod+enter", core.KeyOptions{When: core.KeyAlways}, send)

	// ── 顶部 ──
	header := core.VStack(cardStyle(),
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			icon(lucide.Bot, 18, colAccent, ""),
			txt("AI 对话", fsLg, core.FontWeightSemibold, colInk()),
			core.Text{TestID: "chat-status", ContentFunc: func() string {
				c := currentCfg()
				if !c.Configured() {
					return "未配置 API Key"
				}
				return fmt.Sprintf("%s · %s", ai.ProviderByKey(c.Provider).Name, c.ModelOrDefault())
			}, Style: core.Style{FontSize: fsXs, Color: colMuted}},
			core.Spacer(),
			ui.Button{Text: "AI 设置", Icon: lucide.Settings, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "chat-settings-toggle",
				OnPress: func() { showSettings.Set(!showSettings.GetUntracked()) }},
			ui.Button{Text: "清空对话", Icon: lucide.Trash, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "chat-clear",
				OnPress: clearChat},
		),
		muted("OpenAI 兼容接口（DeepSeek / 智谱 GLM / 通义千问 / Kimi / 豆包 / OpenAI 或自建网关）。请求只发往你配置的接口；API Key 与对话只存本机。发送时会注入本机游戏库摘要作为上下文（不包含任何账号凭据）。"),
		core.Show{When: func() bool { return notice.Get() != "" }, Then: func(*core.Scope) core.Node {
			return core.Text{TestID: "chat-notice", ContentFunc: notice.Get, Style: core.Style{FontSize: fsSm, Color: colAccent}}
		}},
	)

	// ── 设置面板 ──
	providerBtns := make([]core.Node, 0, len(ai.Providers))
	for _, p := range ai.Providers {
		prov := p
		providerBtns = append(providerBtns, core.View{
			TestID: "ai-provider-" + prov.Key,
			Label:  "选择供应商 " + prov.Name,
			OnPress: func(core.PressEvent) {
				provider.Set(prov.Key)
				model.Set(prov.DefaultModel)
			},
			StyleFunc: func() core.Style {
				s := core.Style{Padding: core.Symmetric(5, 10), CornerRadius: 8, BorderWidth: 1, BorderColor: colBorder, Background: colSurface}
				if provider.Get() == prov.Key {
					s.Background = colAccSoft()
					s.BorderColor = colAccent
				}
				return s
			},
			Children: []core.Node{txt(prov.Name, fsSm, core.FontWeightMedium, colInk())},
		})
	}
	settingsPanel := core.Show{When: showSettings.Get, Then: func(cx *core.Scope) core.Node {
		return core.VStack(cardStyle(),
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				txt("AI 设置", fsBase, core.FontWeightSemibold, colInk()),
				txt("API Key 只存本机存储，不入库、不上传", fsXs, core.FontWeightNormal, colFaint()),
			),
			core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2, AlignItems: core.AlignCenter}, Children: providerBtns},
			core.Text{Content: "模型 ID", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{Value: model.Get, OnChange: model.Set, Placeholder: "例如 deepseek-chat / glm-4-flash", TestID: "chat-model",
				Label: "模型 ID", NoAutoCorrect: true, Style: core.Style{Width: core.Pct(100)}},
			core.Text{Content: "API Key", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{Value: apiKey.Get, OnChange: apiKey.Set, Masked: true, Placeholder: "sk-…", TestID: "chat-apikey",
				Label: "API Key", NoAutoCorrect: true, Style: core.Style{Width: core.Pct(100)}},
			core.Text{Content: "接口地址（可选覆盖，留空用预设）", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
			nsgoui.Input{Value: apiURL.Get, OnChange: apiURL.Set, Placeholder: ai.ProviderByKey("deepseek").APIURL, TestID: "chat-apiurl",
				Label: "接口地址", NoAutoCorrect: true, Style: core.Style{Width: core.Pct(100)}},
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				ui.Button{Text: "保存配置", TestID: "chat-save", OnPress: saveCfg},
				ui.Button{Text: "取消", Variant: ui.ButtonSecondary, TestID: "chat-cancel", OnPress: func() { showSettings.Set(false) }},
			),
		)
	}}

	// ── 消息列表 ──
	messageList := core.Dynamic(func(cx *core.Scope) core.Node {
		list := messages.Get()
		if len(list) == 0 {
			suggestions := []string{
				"分析我的游戏库，推荐下一步玩什么",
				"我有哪些玩了很久但还没通关的游戏？",
				"根据我的已安装游戏，推荐一款适合周末的游戏",
			}
			btns := make([]core.Node, 0, len(suggestions))
			for i, s := range suggestions {
				text := s
				btns = append(btns, core.View{
					TestID:  fmt.Sprintf("chat-suggest-%d", i),
					Label:   text,
					OnPress: func(core.PressEvent) { input.Set(text) },
					Style: core.Style{
						Padding: core.Symmetric(8, 12), CornerRadius: 10, BorderWidth: 1, BorderColor: colBorder,
						Background: colSurface, Hover: &core.Style{BorderColor: colAccent},
					},
					Children: []core.Node{core.Text{Content: text, Style: core.Style{FontSize: fsSm, Color: colInk()}}},
				})
			}
			return core.VStack(core.Style{Gap: sp2, Padding: core.Edges{Top: sp2}},
				txt("还没有对话。可以试试：", fsSm, core.FontWeightNormal, colMuted),
				core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: sp2}, Children: btns},
			)
		}
		rows := make([]core.Node, 0, len(list))
		for _, m := range list {
			msg := m
			if msg.Role == "user" {
				rows = append(rows, core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignStart},
					core.Spacer(),
					core.View{Style: core.Style{
						MaxWidth: core.Pt(560), Background: colAccSoft(), BorderWidth: 1, BorderColor: colAccLine(),
						CornerRadius: 12, Padding: core.Symmetric(8, 12),
					}, Children: []core.Node{core.Text{Content: msg.Text, Selectable: core.SelectableOn, Style: core.Style{FontSize: fsBase, Color: colInk()}}}},
				))
				continue
			}
			text := msg.Text
			if text == "" {
				text = "正在思考…"
			}
			bg := colSurface
			border := colBorder
			fg := colInk()
			if msg.Error {
				bg = colDanger.Faded(0.1)
				border = colDanger.Faded(0.5)
				fg = colDanger
			}
			rows = append(rows, core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignStart},
				core.View{Style: core.Style{
					MaxWidth: core.Pt(560), Background: bg, BorderWidth: 1, BorderColor: border,
					CornerRadius: 12, Padding: core.Symmetric(8, 12),
				}, Children: []core.Node{core.Text{TestID: "chat-assistant-text", Content: text, Selectable: core.SelectableOn, Style: core.Style{FontSize: fsBase, Color: fg}}}},
				core.Spacer(),
			))
		}
		return core.VStack(core.Style{Gap: sp3, Padding: core.Edges{Top: sp2}}, rows...)
	})

	// ── 输入栏 ──
	inputBar := core.HStack(core.Style{
		Gap: sp2, AlignItems: core.AlignCenter, Padding: core.Edges{Top: sp2},
	},
		core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}, Children: []core.Node{
			nsgoui.Input{Value: input.Get, OnChange: input.Set, Placeholder: "问点什么…（Ctrl/Cmd+Enter 发送）", TestID: "chat-input",
				Label: "输入消息", Style: core.Style{Width: core.Pct(100)}},
		}},
		ui.Button{Text: "发送", Icon: lucide.Send, TestID: "chat-send", Busy: func() bool { return sending.Get() }, OnPress: send},
	)

	body := core.VStack(core.Style{
		Width: core.Pct(100), MaxWidth: core.Pt(900), FlexGrow: 1, Padding: core.All(pagePad(cx)), Gap: sp3,
	},
		header,
		settingsPanel,
		core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Background: colBG2(), CornerRadius: 12, BorderWidth: 1, BorderColor: colBorder, Overflow: core.Hidden},
			Children: []core.Node{
				core.Scroll{Ref: scrollRef, Style: core.Style{FlexGrow: 1, Padding: core.All(sp3)}, Children: []core.Node{messageList}},
			}},
		inputBar,
	)
	root := core.VStack(core.Style{FlexGrow: 1, AlignItems: core.AlignCenter}, body)
	return navPage(cx, "AI 对话", "page-chat", back, nil, root)
}
