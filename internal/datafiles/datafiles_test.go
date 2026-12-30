package datafiles_test

import (
	"testing"

	"github.com/SmallRob/gamevault-go-client/internal/datafiles"
	"github.com/SmallRob/gamevault-go-client/internal/delisted"
	"github.com/SmallRob/gamevault-go-client/internal/patches"
	"github.com/SmallRob/gamevault-go-client/internal/series"
)

// 校验内嵌离线索引可被对应解析器正常解析且内容规模合理。
// 数据同步源：GameVault 主仓 millennium-plugins/GameVault/assets/ 下的同名文件；
// 更新索引时替换 internal/datafiles/ 中文件并保证本测试通过。
func TestEmbeddedIndexesValid(t *testing.T) {
	idx, err := delisted.Parse(datafiles.DelistedIndex)
	if err != nil {
		t.Fatalf("delisted index invalid: %v", err)
	}
	if len(idx.Map) < 100 || idx.Bad != 0 {
		t.Fatalf("delisted index: entries=%d bad=%d", len(idx.Map), idx.Bad)
	}

	m, err := series.BuildAliases(datafiles.SeriesAliases)
	if err != nil {
		t.Fatalf("series aliases invalid: %v", err)
	}
	if m.Match("Persona 5 Royal") == "" {
		t.Fatal("series aliases should match Persona 5 Royal")
	}
	if _, err := series.BuildCurated(datafiles.GameDB); err != nil {
		t.Fatalf("game-db invalid: %v", err)
	}

	games, bad := patches.ParseIndex(datafiles.PatchDB)
	if bad != 0 {
		t.Fatalf("patch index has %d bad lines", bad)
	}
	if len(games) < 2000 {
		t.Fatalf("patch index only %d games", len(games))
	}
	stats := patches.StatsFrom(games)
	if len(stats) != len(games) {
		t.Fatalf("stats len %d != games %d", len(stats), len(games))
	}
}
