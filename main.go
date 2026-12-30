// GameVault 客户端（Go + NSGo 重构版）。
//
// 同一份 Go 代码同时构建 Windows、macOS 与 Android 客户端；
// 视觉语言与交互由 internal/view + internal/theme 统一（与 tokens.css 同口径），
// 数据全部来自 gv-core 的 localapi（只读 HTTP + Bearer token）。
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/state"
	"github.com/SmallRob/gamevault-go-client/internal/view"
)

func main() {
	nsgo.Run(Root,
		nsgo.WindowSize(1280, 860),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 360, MinHeight: 560}),
	)
}

// Root 是应用根组件（测试用 nsgotest.Start(t, Root) 直接启动）。
func Root(cx *core.Scope) core.Node {
	// nsgo-ui 的 agent bridge：控件按 label 暴露给辅助技术与自动化代理。
	_ = agent.New(cx, agent.Options{})

	// 触屏放大点击区、窄屏用 sheet 呈现弹层、Apple 平台用系统开关。
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})

	st := state.New(cx)
	view.StartAndroidUpdateCheck(cx, st)
	view.ApplyTheme(cx, st.Theme.Get())
	// 主题切换：语义色原地重绘（不重建页面，Tab 与导航栈保持）。
	core.Watch(cx, st.Theme.Get, func(mode string) {
		if !cx.Disposed() {
			view.ApplyTheme(cx, mode)
		}
	})
	return view.Shell(cx, st)
}
