package view

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/SmallRob/gamevault-go-client/internal/api"
)

const unknownText = "未知"

// DisplayName 优先中文名，其次英文名；都没有时显示 AppID（绝不编造名字）。
func DisplayName(g api.GameEntry) string {
	if g.NameZh != nil && strings.TrimSpace(*g.NameZh) != "" {
		return *g.NameZh
	}
	if g.Name != nil && strings.TrimSpace(*g.Name) != "" {
		return *g.Name
	}
	return fmt.Sprintf("AppID %d", g.AppID)
}

// DisplayNameFrom 供平台成就等其他只拿到 appid 的地方复用。
func DisplayNameFrom(appid uint32, zh, en *string) string {
	if zh != nil && strings.TrimSpace(*zh) != "" {
		return *zh
	}
	if en != nil && strings.TrimSpace(*en) != "" {
		return *en
	}
	return fmt.Sprintf("AppID %d", appid)
}

// Playtime 把分钟数的三态渲染成人话：nil = 未知（不是 0）。
func Playtime(min *uint64) string {
	if min == nil {
		return unknownText
	}
	m := *min
	if m < 60 {
		return fmt.Sprintf("%d 分钟", m)
	}
	h := float64(m) / 60
	if h >= 100 {
		return fmt.Sprintf("%.0f 小时", h)
	}
	return fmt.Sprintf("%.1f 小时", h)
}

// LastPlayed 把 ISO8601 渲染成日期；nil = 未知。
func LastPlayed(iso *string) string {
	if iso == nil || strings.TrimSpace(*iso) == "" {
		return unknownText
	}
	t, err := time.Parse(time.RFC3339, *iso)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", *iso)
		if err != nil {
			return *iso
		}
	}
	return t.Local().Format("2006-01-02")
}

// LastPlayedTime 解析时间用于排序（失败/缺省返回零值）。
func LastPlayedTime(iso *string) time.Time {
	if iso == nil || strings.TrimSpace(*iso) == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, *iso)
	if err != nil {
		return time.Time{}
	}
	return t
}

// SizeOnDisk 字节数 → 可读大小；nil = 未知。
func SizeOnDisk(b *uint64) string {
	if b == nil {
		return unknownText
	}
	f := float64(*b)
	switch {
	case f >= 1<<30:
		return fmt.Sprintf("%.1f GB", f/float64(1<<30))
	case f >= 1<<20:
		return fmt.Sprintf("%.1f MB", f/float64(1<<20))
	case f >= 1<<10:
		return fmt.Sprintf("%.1f KB", f/float64(1<<10))
	default:
		return fmt.Sprintf("%.0f B", f)
	}
}

// BoolTri 渲染三态布尔。
func BoolTri(v *bool, yes, no string) string {
	if v == nil {
		return unknownText
	}
	if *v {
		return yes
	}
	return no
}

// InstalledLabel 安装状态三态。
func InstalledLabel(v *bool) string {
	return BoolTri(v, "已安装", "未安装")
}

// PlaytimeColor 给已安装/已玩时长上色用。
func PlaytimeColor(min *uint64) core.Color {
	if min == nil {
		return colFaint()
	}
	if *min > 0 {
		return colAccent
	}
	return colMuted
}

// PlatformSourceLabel 把平台 source 转成展示名。
func PlatformSourceLabel(src string) string {
	switch strings.ToLower(src) {
	case "epic":
		return "Epic"
	case "xbox":
		return "Xbox"
	case "gog":
		return "GOG"
	case "ea":
		return "EA"
	case "ubisoft":
		return "Ubisoft"
	case "steam":
		return "Steam"
	case "":
		return unknownText
	default:
		return src
	}
}

// PlatformSourceColor 给平台徽标上色。
func PlatformSourceColor(src string) core.Color {
	switch strings.ToLower(src) {
	case "epic":
		return core.RGB(0xd97706)
	case "xbox":
		return core.RGB(0x4ade80)
	case "gog":
		return core.RGB(0xa78bfa)
	case "ea":
		return core.RGB(0xf87171)
	case "ubisoft":
		return core.RGB(0x60a5fa)
	default:
		return colAccent
	}
}

// Money 分 → 带币种的金额（币种缺省时只显示数字并标未知币种）。
func Money(cents *uint64, currency *string) string {
	if cents == nil {
		return unknownText
	}
	cur := unknownText
	if currency != nil && *currency != "" {
		cur = *currency
	}
	amount := float64(*cents) / 100
	switch cur {
	case "CNY":
		return fmt.Sprintf("¥%.2f", amount)
	case "USD":
		return fmt.Sprintf("$%.2f", amount)
	case "EUR":
		return fmt.Sprintf("€%.2f", amount)
	default:
		return fmt.Sprintf("%.2f %s", amount, cur)
	}
}

// UnixTime 秒级时间戳 → 日期；nil = 未知。
func UnixTime(ts *uint64) string {
	if ts == nil || *ts == 0 {
		return unknownText
	}
	return time.Unix(int64(*ts), 0).Local().Format("2006-01-02")
}

// MillisTime 毫秒时间戳 → 日期。
func MillisTime(ms uint64) string {
	if ms == 0 {
		return unknownText
	}
	return time.UnixMilli(int64(ms)).Local().Format("2006-01-02")
}

// Percent 返回 0..1 的比例（total 为 0 时返回 0）。
func Percent(done, total uint64) float32 {
	if total == 0 {
		return 0
	}
	p := float64(done) / float64(total)
	if math.IsNaN(p) || math.IsInf(p, 0) {
		return 0
	}
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return float32(p)
}

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
