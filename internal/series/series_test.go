package series

import "testing"

func TestNormalizeAndTitleMatch(t *testing.T) {
	if got := Normalize("  Persona™ 5® "); got != "persona 5" {
		t.Fatalf("Normalize = %q", got)
	}
	if !TitleMatch(Normalize("Persona 5 Royal"), Normalize("Persona")) {
		t.Fatal("Persona 5 Royal should match Persona")
	}
	// 短别名守卫：portal 后面必须是数字 / 罗马数字 / with rtx，"Portal Knights" 不算同系列
	if !TitleMatch(Normalize("Portal 2"), Normalize("portal")) {
		t.Fatal("Portal 2 should match portal alias")
	}
	if TitleMatch(Normalize("Portal Knights"), Normalize("portal")) {
		t.Fatal("Portal Knights must not match portal alias")
	}
}

func TestAliasesAndCuratedGroups(t *testing.T) {
	aliases := []byte(`{"aliases":{"女神异闻录":["Persona"],"生化危机":["Resident Evil"]},"umbrellas":["Persona"]}`)
	// 注意：umbrellas 含 Persona 时 Persona 别名被排除（伞形品牌不算系列）
	m, err := BuildAliases(aliases)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Match("Persona 5 Royal"); got != "" {
		t.Fatalf("umbrella should not match, got %q", got)
	}
	aliases2 := []byte(`{"aliases":{"女神异闻录":["Persona"],"生化危机":["Resident Evil"]},"umbrellas":["EA Play"]}`)
	m, _ = BuildAliases(aliases2)
	if got := m.Match("Persona 5 Royal"); got != "女神异闻录" {
		t.Fatalf("match = %q", got)
	}
	if got := m.Match("生化危机4 重制版"); got != "生化危机" {
		t.Fatalf("CJK match = %q", got)
	}
	curated, err := BuildCurated([]byte(`{"_meta":{"x":1},"卡普空":{"生化危机系列":[{"id":220,"name":"HL"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if refs := curated.SeriesOf(220); len(refs) != 1 || refs[0].Series != "生化危机系列" {
		t.Fatalf("curated refs = %+v", refs)
	}
	groups := BuildGroups([]Game{
		{AppID: 1, Name: "Persona 5 Royal", Names: []string{"女神异闻录5 皇家版"}},
		{AppID: 220, Name: "Half-Life 2"},
	}, m, curated)
	if len(groups) != 2 {
		t.Fatalf("groups = %+v", groups)
	}
	// Persona 5 Royal 命中别名优先
	if groups[0].Name != "女神异闻录" || groups[1].Name != "生化危机系列" {
		t.Fatalf("group order/names: %+v", groups)
	}
}
