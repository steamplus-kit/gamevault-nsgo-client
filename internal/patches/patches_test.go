package patches

import "testing"

func TestParseAndStats(t *testing.T) {
	lines := `{"appid":"12","name":"龙腾世纪审判","r18":false,"patches":[{"id":"a","name":"汉化补丁","type":"archive","category":"language","url":"https://example.com/a","enabled":true,"manual":true},{"id":"b","name":"宽屏修复","type":"installer","category":"other","url":"https://example.com/b","enabled":true}]}
{"appid":"99","name":"私享游戏","r18":true,"patches":[{"id":"c","name":"r18 patch","type":"archive","category":"r18","url":"https://example.com/c","enabled":true}]}
not-json
{"appid":"","name":"bad"}
`
	games, bad := ParseIndex([]byte(lines))
	if len(games) != 2 || bad != 2 {
		t.Fatalf("games=%d bad=%d", len(games), bad)
	}
	stats := StatsFrom(games)
	if stats[0].Total != 2 || stats[0].Zh != 1 || stats[0].Lang != 1 || stats[0].Other != 1 {
		t.Fatalf("stat0 = %+v", stats[0])
	}
	if got := FilterStats(stats, Filter{}); len(got) != 1 || got[0].AppID != "12" {
		t.Fatalf("default filter should hide r18 games: %+v", got)
	}
	if got := FilterStats(stats, Filter{ShowAdult: true}); len(got) != 2 {
		t.Fatalf("show adult: %+v", got)
	}
	if got := FilterStats(stats, Filter{Query: "龙腾", ZhOnly: true, ShowAdult: true}); len(got) != 1 || got[0].AppID != "12" {
		t.Fatalf("zh filter: %+v", got)
	}
	if vis := VisiblePatches(stats[0], false); len(vis) != 2 {
		t.Fatalf("visible=%d", len(vis))
	}
	if !IsZh("官方中文补丁") || IsZh("宽屏补丁") {
		t.Fatal("IsZh rule broken")
	}
	if CategoryLabel("language") != "语言/汉化" || TypeLabel("archive") != "压缩包" || CertLabel("official") != "官方" {
		t.Fatal("labels broken")
	}
}
