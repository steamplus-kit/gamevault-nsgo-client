// Package series 实现「系列收藏」的纯逻辑：别名表标题匹配 + game-db 厂商系列映射。
// 口径对齐旧桌面端 lib/series.ts（标题别名一路；franchise 一路本机契约没有，不编造）。
package series

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Normalize 归一化标题：去 ™®、弯引号转直引号、小写、非字母数字折叠为空格。
func Normalize(v string) string {
	s := strings.ReplaceAll(v, "™", "")
	s = strings.ReplaceAll(s, "®", "")
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ToLower(s)
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace && b.Len() > 0 {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

type pair struct {
	alias  string
	series string
}

// Matcher 是归一化后的别名 → 系列名匹配器（长别名优先）。
type Matcher struct {
	pairs     []pair
	umbrellas map[string]bool
}

// BuildAliases 解析 series-aliases.json。
func BuildAliases(raw []byte) (*Matcher, error) {
	var doc struct {
		Aliases   map[string][]string `json:"aliases"`
		Umbrellas json.RawMessage     `json:"umbrellas"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("系列别名表解析失败：%w", err)
	}
	m := &Matcher{umbrellas: map[string]bool{}}
	for series, list := range doc.Aliases {
		if n := Normalize(series); n != "" {
			m.pairs = append(m.pairs, pair{n, series})
		}
		for _, a := range list {
			if n := Normalize(a); n != "" {
				m.pairs = append(m.pairs, pair{n, series})
			}
		}
	}
	if len(doc.Umbrellas) > 0 {
		var arr []string
		if json.Unmarshal(doc.Umbrellas, &arr) == nil {
			for _, u := range arr {
				if n := Normalize(u); n != "" {
					m.umbrellas[n] = true
				}
			}
		}
	}
	// 长的在前；同长按字典序，保证确定性。
	sort.SliceStable(m.pairs, func(i, j int) bool {
		if len(m.pairs[i].alias) != len(m.pairs[j].alias) {
			return len(m.pairs[i].alias) > len(m.pairs[j].alias)
		}
		return m.pairs[i].alias < m.pairs[j].alias
	})
	return m, nil
}

var shortGuard = map[string]bool{
	"portal": true, "hades": true, "文明": true, "杀手": true, "战神": true, "神界": true, "辐射": true,
}

// TitleMatch 判断归一化标题是否以别名开头且后缀合法（数字/罗马数字/空白）。
func TitleMatch(title, alias string) bool {
	if title == "" || alias == "" || !strings.HasPrefix(title, alias) {
		return false
	}
	tail := title[len(alias):]
	if tail == "" {
		return true
	}
	if shortGuard[alias] {
		t := strings.TrimSpace(tail)
		if t == "" {
			return true
		}
		r := []rune(t)
		if isDigit(r[0]) {
			return true
		}
		if isRomanPrefix(r) {
			return true
		}
		return alias == "portal" && t == "with rtx"
	}
	first := tail[0]
	if first == ' ' || (first >= '0' && first <= '9') {
		return true
	}
	if isRomanPrefix([]rune(tail)) {
		return true
	}
	return false
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isRomanPrefix(r []rune) bool {
	i := 0
	for i < len(r) && (r[i] == 'i' || r[i] == 'v' || r[i] == 'x') {
		i++
	}
	if i == 0 {
		return false
	}
	return i == len(r) || r[i] == ' '
}

// Match 用一组标题（中文名/英文名）匹配系列名；未命中返回 ""。
func (m *Matcher) Match(titles ...string) string {
	if m == nil {
		return ""
	}
	norms := make([]string, 0, len(titles))
	for _, t := range titles {
		if n := Normalize(t); n != "" {
			norms = append(norms, n)
		}
	}
	for _, p := range m.pairs {
		if m.umbrellas[p.alias] {
			continue
		}
		for _, n := range norms {
			if TitleMatch(n, p.alias) {
				return p.series
			}
		}
	}
	return ""
}

// Curated 是 game-db 里「厂商 → 系列 → appid」的映射。
type Curated struct {
	byApp map[uint32][]CuratedRef
	Names int
}

// CuratedRef 是某一款游戏在 game-db 中的归属。
type CuratedRef struct{ Vendor, Series string }

// BuildCurated 解析 game-db.json。
func BuildCurated(raw []byte) (*Curated, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("game-db 解析失败：%w", err)
	}
	c := &Curated{byApp: map[uint32][]CuratedRef{}}
	for vendor, rawVendor := range doc {
		if vendor == "_meta" {
			continue
		}
		var seriesMap map[string][]struct {
			ID any `json:"id"`
		}
		if json.Unmarshal(rawVendor, &seriesMap) != nil {
			continue
		}
		for seriesName, games := range seriesMap {
			if seriesName == "_meta" {
				continue
			}
			c.Names++
			for _, g := range games {
				var id uint32
				switch v := g.ID.(type) {
				case float64:
					id = uint32(v)
				case string:
					_, _ = fmt.Sscanf(v, "%d", &id)
				}
				if id == 0 {
					continue
				}
				c.byApp[id] = append(c.byApp[id], CuratedRef{Vendor: vendor, Series: seriesName})
			}
		}
	}
	return c, nil
}

// SeriesOf 返回 appid 在 game-db 里的系列归属。
func (c *Curated) SeriesOf(appid uint32) []CuratedRef {
	if c == nil {
		return nil
	}
	return c.byApp[appid]
}

// Game 是参与分组的库内游戏。
type Game struct {
	AppID uint32
	Name  string
	Names []string // 用于标题匹配的候选名（中文名/英文名）
	Cover string
}

// Group 是一个系列分组。
type Group struct {
	Name   string
	Source string // 别名 / game-db
	Games  []Game
}

// BuildGroups 把库内游戏按别名匹配 + game-db 归属聚成系列（同一游戏可同时进多个来源的组）。
func BuildGroups(games []Game, m *Matcher, curated *Curated) []Group {
	byName := map[string]*Group{}
	src := map[string]string{}
	add := func(series, source string, g Game) {
		if series == "" {
			return
		}
		grp := byName[series]
		if grp == nil {
			grp = &Group{Name: series}
			byName[series] = grp
			src[series] = source
		}
		for _, ex := range grp.Games {
			if ex.AppID == g.AppID {
				return
			}
		}
		grp.Games = append(grp.Games, g)
	}
	for _, g := range games {
		names := g.Names
		if g.Name != "" {
			names = append(names, g.Name)
		}
		if s := m.Match(names...); s != "" {
			add(s, "别名", g)
			continue
		}
		if curated != nil {
			refs := curated.SeriesOf(g.AppID)
			if len(refs) > 0 {
				add(refs[0].Series, "game-db", g)
			}
		}
	}
	out := make([]Group, 0, len(byName))
	for _, grp := range byName {
		grp.Source = src[grp.Name]
		sort.SliceStable(grp.Games, func(i, j int) bool { return grp.Games[i].Name < grp.Games[j].Name })
		out = append(out, *grp)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].Games) != len(out[j].Games) {
			return len(out[i].Games) > len(out[j].Games)
		}
		return out[i].Name < out[j].Name
	})
	return out
}
