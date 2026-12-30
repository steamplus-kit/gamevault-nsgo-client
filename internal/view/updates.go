package view

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"github.com/SmallRob/gamevault-go-client/internal/state"
	"github.com/SmallRob/gamevault-go-client/internal/update"
)

// StartAndroidUpdateCheck 在 Android 启动时静默检查一次更新（遵守 gv.update.auto=off）。
func StartAndroidUpdateCheck(cx *core.Scope, st *state.State) {
	if cx.Env().OS() != core.OSAndroid {
		return
	}
	if v, ok := cx.Storage().GetItem(state.KeyUpdateAuto); ok && strings.TrimSpace(v) == "off" {
		return
	}
	base := st.UpdateBase()
	channel := st.UpdateChannel.GetUntracked()
	parent := cx.Context()
	go func() {
		ctx, cancel := context.WithTimeout(parent, 15*time.Second)
		defer cancel()
		m, err := update.Fetch(ctx, base, channel)
		if err != nil || !update.IsNewer(m, update.AppBuildCode) {
			return
		}
		if cx.Disposed() {
			return
		}
		cx.Post(func() { st.UpdateManifest.Set(m) })
	}()
}

func updateCard(cx *core.Scope, st *state.State) core.Node {
	if cx.Env().OS() == core.OSAndroid {
		return androidUpdateCard(cx, st)
	}
	return desktopUpdateCard(cx, st)
}

// updatePage 是独立的「应用更新」页（概览页「检查更新」入口；移动端不依赖底部 Tab 即可到达）。
func updatePage(cx *core.Scope, st *state.State, back func()) base.NavPage {
	body := core.Scroll{
		Style: core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.VStack(core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				core.VStack(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(760), Padding: core.All(pagePad(cx)), Gap: sp4},
					updateCard(cx, st),
				)),
		},
	}
	return navPage(cx, "应用更新", "page-update", back, nil, body)
}

func desktopUpdateCard(cx *core.Scope, st *state.State) core.Node {
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		stt := updater.Status(cx)
		capb := updater.CapabilityOf(cx)
		children := []core.Node{
			core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
				icon(lucide.Download, 18, colAccent, ""),
				txt("应用更新", fsLg, core.FontWeightSemibold, colInk()),
				chip("NSGo updater", colAccent, colAccSoft()),
			),
			kvRow("当前版本", fmt.Sprintf("%s（build %d）", update.AppVersion, update.AppBuildCode), colText),
			kvRow("更新通道", func() string {
				if stt.Channel != "" {
					return stt.Channel
				}
				return "默认"
			}(), colText),
		}
		switch capb.Managed {
		case updater.ManagedUnavailable:
			children = append(children,
				muted("当前 NSGo 构建未配置更新源（nsgo.yaml 尚未设置 updates.key / feed，也尚未发布 nsgo-update.yaml）。已接入 NSGo updater：配置签名密钥与更新源后，这里的检查/下载/退出时安装会自动生效。"),
				chip("未配置更新源", colWarn(), colWarn().Faded(0.14)),
			)
			return core.VStack(cardStyle(), children...)
		case updater.ManagedDevelopment:
			children = append(children, chip("开发构建不参与更新", colMuted, colMuted.Faded(0.1)))
			return core.VStack(cardStyle(), children...)
		}
		phase := "空闲"
		switch stt.Phase {
		case core.UpdateDownloading:
			phase = "下载中…"
		case core.UpdateInstalling:
			phase = "安装中…"
		case core.UpdateReady:
			phase = "已就绪，退出或重启时安装"
		}
		children = append(children, kvRow("状态", phase, colText))
		if stt.Available.Version != "" {
			children = append(children, kvRow("可用版本", stt.Available.Version, colAccent))
		} else {
			children = append(children, kvRow("可用版本", "暂无（或未检查）", colMuted))
		}
		if stt.Total > 0 {
			children = append(children, progressBar(float32(stt.Fraction()), colAccent),
				txt(fmt.Sprintf("已下载 %d / %d 字节", stt.Loaded, stt.Total), fsXs, core.FontWeightNormal, colMuted))
		}
		children = append(children, core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
			ui.Button{Text: "检查更新", Icon: lucide.RefreshCw, Size: ui.SizeSmall, TestID: "desktop-update-check",
				OnPress: func() { updater.Check(cx) }},
			func() core.Node {
				if stt.Phase == core.UpdateReady {
					return ui.Button{Text: "立即安装并重启", Size: ui.SizeSmall, TestID: "desktop-update-install",
						OnPress: func() { updater.Install(cx, nil) }}
				}
				return core.Spacer()
			}(),
		))
		if !stt.LastCheck.IsZero() {
			children = append(children, txt("上次检查："+stt.LastCheck.Local().Format("2006-01-02 15:04"), fs2xs, core.FontWeightNormal, colFaint()))
		}
		return core.VStack(cardStyle(), children...)
	})
	return core.View{TestID: "update-card", Children: []core.Node{body}}
}

func androidUpdateCard(cx *core.Scope, st *state.State) core.Node {
	checking := core.NewSignal(cx, false)
	msg := core.NewSignal(cx, "")
	downloading := core.NewSignal(cx, false)
	loaded := core.NewSignal(cx, int64(0))
	total := core.NewSignal(cx, int64(0))
	baseSig := core.NewSignal(cx, st.UpdateBase())

	check := func() {
		if checking.GetUntracked() {
			return
		}
		checking.Set(true)
		msg.Set("")
		base := strings.TrimSpace(baseSig.GetUntracked())
		if base == "" {
			base = update.DefaultBase
		}
		channel := st.UpdateChannel.GetUntracked()
		parent := cx.Context()
		go func() {
			ctx, cancel := context.WithTimeout(parent, 20*time.Second)
			defer cancel()
			m, err := update.Fetch(ctx, base, channel)
			cx.Post(func() {
				checking.Set(false)
				switch {
				case errors.Is(err, update.ErrNotPublished):
					st.UpdateManifest.Set(nil)
					msg.Set(fmt.Sprintf("该通道（%s）还没有发布清单 —— 还没发布，不是故障", channelLabel(channel)))
				case err != nil:
					msg.Set("检查更新失败：" + err.Error())
				case !update.IsNewer(m, update.AppBuildCode):
					st.UpdateManifest.Set(nil)
					msg.Set(fmt.Sprintf("已是最新版本（v%s / build %d）", update.AppVersion, update.AppBuildCode))
				default:
					st.UpdateManifest.Set(m)
					msg.Set(fmt.Sprintf("发现新版本 %s（build %d）", m.Version, m.VersionCode))
				}
			})
		}()
	}

	install := func() {
		m := st.UpdateManifest.GetUntracked()
		if m == nil || downloading.GetUntracked() {
			return
		}
		downloading.Set(true)
		loaded.Set(0)
		total.Set(m.APK.Size)
		msg.Set("开始下载更新包…")
		dest := filepath.Join(cx.CacheDir(), "gamevault-update-"+strings.ReplaceAll(m.Version, "/", "_")+".apk")
		parent := cx.Context()
		go func() {
			ctx, cancel := context.WithTimeout(parent, 15*time.Minute)
			defer cancel()
			err := update.DownloadAndVerify(ctx, m.APK.URL, dest, m.APK.SHA256, m.APK.Size, func(l, t int64) {
				cx.Post(func() {
					loaded.Set(l)
					if t > 0 {
						total.Set(t)
					}
				})
			})
			cx.Post(func() {
				downloading.Set(false)
				if err != nil {
					msg.Set("下载失败：" + err.Error())
					return
				}
				msg.Set("sha256 校验通过，正在调起系统安装器…")
				mobile.InstallPackage(cx, dest, func(started bool, ierr error) {
					if ierr != nil {
						msg.Set("调起安装器失败：" + ierr.Error())
						return
					}
					if started {
						msg.Set("已调起系统安装器，请在系统弹窗里确认安装")
					} else {
						msg.Set("未能调起安装器（可能缺少安装权限）")
					}
				})
			})
		}()
	}

	openSettings := func() {
		mobile.OpenInstallSettings(cx, func(opened bool) {
			if opened {
				msg.Set("已打开系统「安装未知应用」授权页")
			} else {
				msg.Set("当前平台没有「安装未知应用」授权页")
			}
		})
	}

	return core.View{
		TestID: "update-card",
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				children := []core.Node{
					core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
						icon(lucide.Download, 18, colAccent, ""),
						txt("应用更新（Android APK）", fsLg, core.FontWeightSemibold, colInk()),
						chip("自研移动端清单 + sha256 + 系统安装器", colAccent, colAccSoft()),
					),
					kvRow("当前版本", fmt.Sprintf("v%s（build %d）", update.AppVersion, update.AppBuildCode), colText),
					ui.Tabs[string]{
						Options: []ui.Option[string]{
							{Value: "stable", Label: "稳定通道"},
							{Value: "unstable", Label: "预发布通道"},
						},
						Size: ui.SizeSmall, Value: st.UpdateChannel.Get,
						OnChange: func(v string) { st.SaveUpdateChannel(v); st.UpdateManifest.Set(nil); msg.Set("") },
						Label:    "更新通道", TestID: "update-channel",
					},
					core.Text{Content: "更新清单前缀（默认 NSGo 专属通道；可改为自建/镜像地址）", Style: core.Style{FontSize: fsSm, FontWeight: core.FontWeightMedium, Color: colMuted}},
					core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
						core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(240), MinWidth: core.Pt(200)}, Children: []core.Node{
							nsgoui.Input{Value: baseSig.Get, OnChange: baseSig.Set, Placeholder: update.DefaultBase, TestID: "update-base",
								Label: "更新清单前缀", NoAutoCorrect: true, Style: core.Style{Width: core.Pct(100)}},
						}},
						ui.Button{Text: "保存地址", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "update-base-save", OnPress: func() {
							_ = cx.Storage().SetItem(state.KeyUpdateBase, strings.TrimSpace(baseSig.GetUntracked()))
							msg.Set("已保存更新清单地址")
						}},
					),
					core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
						ui.Button{Text: "检查更新", Icon: lucide.RefreshCw, Size: ui.SizeSmall, TestID: "android-update-check",
							Busy: func() bool { return checking.Get() }, OnPress: check},
						ui.Button{Text: "去允许安装未知应用", Icon: lucide.ShieldAlert, Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "android-install-settings",
							OnPress: openSettings},
					),
					muted("更新链路：读清单 → 比 versionCode（Android 唯一权威版本号）→ 下载 APK → 校验 sha256 → 交给系统安装器（用户确认）。装的是预发布号时默认跟预发布通道；通道未发布（503/404）只提示、不报错。不复用旧 Capacitor 的 /gamevault/mobile 清单（包名 com.gamevault.mobile 不同，不能装到本 App 上）。"),
				}
				if m := st.UpdateManifest.Get(); m != nil {
					notes := strings.TrimSpace(m.Notes)
					if notes == "" {
						notes = "（清单未附更新说明）"
					}
					children = append(children,
						core.VStack(core.Style{
							Background: colAccSoft(), BorderWidth: 1, BorderColor: colAccLine(), CornerRadius: 10,
							Padding: core.All(sp3), Gap: sp1,
						},
							core.HStack(core.Style{Gap: sp2, AlignItems: core.AlignCenter, Wrap: core.Wrap},
								chip("发现新版本", colAccent, colAccent.Faded(0.16)),
								core.Text{TestID: "update-version", Content: fmt.Sprintf("%s（build %d）", m.Version, m.VersionCode),
									Style: core.Style{FontSize: fsBase, FontWeight: core.FontWeightSemibold, Color: colInk()}},
								func() core.Node {
									if m.PubDate != "" {
										return txt("发布 "+m.PubDate, fs2xs, core.FontWeightNormal, colFaint())
									}
									return core.Spacer()
								}(),
							),
							core.Text{Content: notes, Style: core.Style{FontSize: fsSm, Color: colText}},
							txt(fmt.Sprintf("APK：%s · %.2f MB", m.APK.File, float64(m.APK.Size)/1048576), fsXs, core.FontWeightNormal, colMuted),
						),
						ui.Button{Text: "下载并安装", Icon: lucide.Download, Size: ui.SizeSmall, TestID: "android-update-install",
							Busy: func() bool { return downloading.Get() }, OnPress: install},
					)
				}
				if downloading.Get() {
					t := total.Get()
					l := loaded.Get()
					frac := float32(0)
					if t > 0 {
						frac = float32(l) / float32(t)
					}
					children = append(children, progressBar(frac, colAccent),
						txt(fmt.Sprintf("下载中 %d / %d 字节（%.0f%%）", l, t, frac*100), fsXs, core.FontWeightNormal, colMuted))
				}
				if msg.Get() != "" {
					children = append(children, core.Text{TestID: "update-msg", ContentFunc: msg.Get, Style: core.Style{FontSize: fsSm, Color: colMuted}})
				}
				return core.VStack(cardStyle(), children...)
			}),
		},
	}
}

func channelLabel(ch string) string {
	if ch == "unstable" {
		return "预发布"
	}
	return "稳定"
}
