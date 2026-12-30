package view

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/SmallRob/gamevault-go-client/internal/api"
)

// navPage 是每个页面的统一外壳：桌面端由 ui 画 header，iOS/Android 交给系统 header。
func navPage(cx *core.Scope, title, testID string, onBack func(), trailing []core.Node, body core.Node) base.NavPage {
	header := ui.NavHeader{
		Title:     title,
		OnBack:    onBack,
		BackLabel: "返回",
		Trailing:  trailing,
		TestID:    testID + "-header",
	}
	return ui.NavPage(cx, base.NavPage{
		Title:    title,
		TestID:   testID,
		Children: []core.Node{body},
	}, header)
}

// errorText 给出错误码 / 详情 / 可操作提示（错误码可分支，不求只给自由文本）。
func errorText(err error) (code, detail, hint string) {
	if err == nil {
		return "", "", ""
	}
	if e := api.AsError(err); e != nil {
		code, detail = e.Code, e.Detail
	} else {
		code, detail = "error", err.Error()
	}
	switch code {
	case "channel_unavailable":
		hint = "还没配置 localapi 地址：到「设置」填写 http://127.0.0.1:8787（手机填 PC 的内网地址）。"
	case "unauthorized":
		hint = "Bearer token 不匹配：确认与启动 localapi 时的 GV_CORE_TOKEN 一致（默认 gv-dev-token）。"
	case "timeout":
		hint = "请求超时：确认电脑上的 localapi 已启动，且两台设备在同一局域网。"
	case "network_error":
		hint = "连不上 localapi：在 core 目录运行 cargo run --example serve；手机端需 GV_CORE_BIND=0.0.0.0 并填 PC 内网 IP。"
	case "steam_root_not_found":
		hint = "没有找到 Steam 根目录：确认本机已安装 Steam，或设置 STEAM_ROOT 环境变量后重启 localapi。"
	case "invalid_response":
		hint = "响应不是合法 JSON：确认地址指向的是 GameVault localapi（/v1/...）。"
	case "not_found":
		hint = "该接口不存在：确认 localapi 版本与客户端匹配。"
	default:
		hint = "检查「设置」里的连接配置，或稍后重试。"
	}
	return code, detail, hint
}

// errorCard 在页面内展示错误（绝不画成 0 或假数据）。
func errorCard(err error, onRetry func()) core.Node {
	code, detail, hint := errorText(err)
	if detail == "" {
		detail = code
	}
	children := []core.Node{
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			icon(lucide.CircleAlert, 16, colDanger, ""),
			txt("读取失败", fsLg, core.FontWeightSemibold, colDanger),
			chip(code, colDanger, colDanger.Faded(0.12)),
		),
		core.Text{Content: detail, Selectable: core.SelectableOn, Style: core.Style{FontSize: fsSm, Color: colText}},
	}
	if hint != "" {
		children = append(children, muted(hint))
	}
	if onRetry != nil {
		children = append(children, core.HStack(core.Style{Gap: sp2},
			secondaryButton("重试", "error-retry", onRetry),
		))
	}
	return core.View{
		TestID: "error-card",
		Style: core.Style{
			Background: colDanger.Faded(0.08), BorderWidth: 1, BorderColor: colDanger.Faded(0.45),
			CornerRadius: 12, Padding: core.All(sp4), Gap: sp2,
		},
		Children: children,
	}
}

func loadingCard(label string) core.Node {
	return core.View{
		TestID: "loading",
		Style:  core.Style{Direction: core.Row, Padding: core.All(sp6), Gap: sp3, AlignItems: core.AlignCenter},
		Children: []core.Node{
			ui.Spinner{Size: 20, Label: label},
			muted(label),
		},
	}
}

func emptyCard(ic func() *core.SVG, title, hint string) core.Node {
	return core.VStack(core.Style{
		Padding: core.All(sp6), Gap: sp2, AlignItems: core.AlignCenter,
		Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
	},
		icon(ic, 32, colFaint(), ""),
		txt(title, fsLg, core.FontWeightSemibold, colInk()),
		muted(hint),
	)
}

func sectionCard(title string, trailing []core.Node, children ...core.Node) core.Node {
	head := []core.Node{txt(title, fsLg, core.FontWeightSemibold, colInk())}
	if len(trailing) > 0 {
		head = append(head, core.Spacer())
		head = append(head, trailing...)
	}
	all := append([]core.Node{core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter}, head...)}, children...)
	return core.VStack(cardStyle(), all...)
}

func kpiTile(testID, label, value, sub string, ic func() *core.SVG, tone core.Color) core.Node {
	children := []core.Node{
		core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter},
			core.View{Style: core.Style{
				Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 8, Background: tone.Faded(0.16),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			}, Children: []core.Node{icon(ic, 16, tone, "")}},
			txt(label, fsSm, core.FontWeightMedium, colMuted),
		),
		core.Text{TestID: testID, Content: value, Style: core.Style{FontSize: fs2xl, FontWeight: core.FontWeightBold, Color: colInk()}},
	}
	if sub != "" {
		children = append(children, txt(sub, fsXs, core.FontWeightNormal, colMuted))
	}
	return core.VStack(core.Style{
		Background: colSurface, BorderWidth: 1, BorderColor: colBorder, CornerRadius: 12,
		Padding: core.All(sp4), Gap: sp2, FlexGrow: 1, FlexBasis: core.Pt(150), MinWidth: core.Pt(140),
	}, children...)
}

// coverImage 显示封面；URL 缺失时画占位（不编造图片）。
func coverImage(url, label string, style core.Style) core.Node {
	if strings.TrimSpace(url) != "" {
		return core.Image{Source: core.Src(strings.TrimSpace(url)), ResizeMode: core.Cover, Style: style, Label: label}
	}
	base := style
	base.Background = colPanel2()
	base.AlignItems = core.AlignCenter
	base.JustifyContent = core.JustifyCenter
	return core.View{Style: base, Children: []core.Node{icon(lucide.Gamepad2, 28, colFaint(), "")}}
}

// progressBar 画一条细进度条（ratio 0..1）。
func progressBar(ratio float32, tone core.Color) core.Node {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return core.View{
		Style: core.Style{Height: core.Pt(6), Background: colLine().Faded(0.7), CornerRadius: 999, Overflow: core.Hidden},
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pct(ratio * 100), Height: core.Pt(6), Background: tone, CornerRadius: 999}},
		},
	}
}

// kvRow 是一行「字段：值」。
func kvRow(label, value string, valueColor core.Color) core.Node {
	return core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignStart},
		core.Text{Content: label, Style: core.Style{FontSize: fsSm, Color: colMuted, Width: core.Pt(84)}},
		core.Text{Content: value, Style: core.Style{FontSize: fsSm, Color: valueColor, FlexGrow: 1, FlexShrink: core.Shrink(1)}},
	)
}
