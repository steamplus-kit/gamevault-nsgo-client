package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

const testToken = "test-token"

// fakeLocalAPI 是一个与 gv-core localapi 契约一致的假服务器（仅测试用，不进入产品代码）。
func fakeLocalAPI(t *testing.T) *httptest.Server {
	t.Helper()
	jsonResp := func(w http.ResponseWriter, body string) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			w.WriteHeader(http.StatusUnauthorized)
			jsonResp(w, `{"error":"unauthorized","detail":"缺少或错误的 Bearer token"}`)
			return
		}
		switch {
		case r.URL.Path == "/v1/core":
			jsonResp(w, `{"version":"9.9.9","stage":"S-TEST"}`)
		case r.URL.Path == "/v1/steam/root":
			jsonResp(w, `{"path":"C:\\FakeSteam","source":"platform","markers":{"score":10,"markers":["steamapps","userdata"]}}`)
		case r.URL.Path == "/v1/steam/library":
			jsonResp(w, `[
				{"appid":730,"name":"Counter-Strike 2","nameZh":"反恐精英 2","playtimeMinutes":600,"lastPlayedAt":"2026-12-20T10:00:00Z","installed":true,"coverUrl":"","steamOwned":true,"appType":"Game","installDir":"cs2","sizeOnDisk":1073741824},
				{"appid":220,"name":"Half-Life 2","nameZh":"半条命 2","playtimeMinutes":null,"lastPlayedAt":null,"installed":false,"coverUrl":null,"steamOwned":true,"appType":"Game","installDir":null,"sizeOnDisk":null},
				{"appid":440,"name":"Team Fortress 2","nameZh":null,"playtimeMinutes":120,"lastPlayedAt":"2026-11-05T08:00:00Z","installed":null,"coverUrl":null,"steamOwned":true,"appType":"Game","installDir":"tf","sizeOnDisk":null}
			]`)
		case r.URL.Path == "/v1/steam/collections":
			jsonResp(w, `[{"id":"uc-1","name":"常玩","native":true,"dynamic":false,"appids":[730,220,999],"removed":1,"updatedAt":1735000000000,"filterSpec":null}]`)
		case r.URL.Path == "/v1/platforms":
			jsonResp(w, `[
				{"mediaKey":"epic|1","source":"epic","sourceId":"1","title":"Control","owned":true,"playtimeMinutes":null,"coverUrl":null,"steamOwned":null,"steamAppId":null,"steamMatchName":null},
				{"mediaKey":"xbox|2","source":"xbox","sourceId":"2","title":"Halo Infinite","owned":null,"playtimeMinutes":120,"coverUrl":null,"steamOwned":true,"steamAppId":730,"steamMatchName":"Counter-Strike 2"},
				{"mediaKey":"gog|3","source":"gog","sourceId":"3","title":"The Witcher 3","owned":true,"playtimeMinutes":3000,"coverUrl":null,"steamOwned":false,"steamAppId":null,"steamMatchName":null}
			]`)
		case r.URL.Path == "/v1/steam/achievements":
			appid := r.URL.Query().Get("appid")
			if appid == "730" {
				jsonResp(w, `{"appid":730,"available":true,"total":2,"unlocked":1,"progressAvailable":true,"accountId":123,"note":null,"items":[
					{"apiName":"ACH_WIN","name":"首胜","description":"赢下一局","locale":"schinese","hidden":false,"iconUrl":null,"iconGrayUrl":null,"group":0,"bit":0,"unlocked":true,"unlockTs":1700000000},
					{"apiName":"ACH_SECRET","name":"隐藏剧透","description":"剧透描述","locale":"schinese","hidden":true,"iconUrl":null,"iconGrayUrl":null,"group":0,"bit":1,"unlocked":false,"unlockTs":null}
				]}`)
				return
			}
			jsonResp(w, `{"appid":220,"available":false,"total":0,"unlocked":null,"progressAvailable":false,"accountId":null,"items":[],"note":"本机尚未落盘成就缓存"}`)
		case r.URL.Path == "/v1/steam/achievements/summary":
			jsonResp(w, `[
				{"appid":730,"available":true,"total":2,"unlocked":1,"progressAvailable":true,"note":null},
				{"appid":220,"available":false,"total":0,"unlocked":null,"progressAvailable":false,"note":null},
				{"appid":440,"available":true,"total":5,"unlocked":null,"progressAvailable":false,"note":"缺进度缓存"}
			]`)
		case r.URL.Path == "/v1/steam/price":
			jsonResp(w, `{"appid":730,"currentCents":0,"currentCurrency":"CNY","discountPercent":null,"historicalLowCents":null,"historicalLowCurrency":null,"historicalLowAt":null,"note":"当前免费"} `)
		case r.URL.Path == "/v1/steam/badges":
			jsonResp(w, `{"appid":730,"hasCards":true,"hasAchievements":true,"achievementsTotal":2,"categories":["Steam 成就","Steam 集换式卡牌"],"cardsUrl":"https://steamcommunity.com/app/730/cards","achievementsUrl":"https://steamcommunity.com/app/730/achievements","note":null}`)
		case r.URL.Path == "/v1/steam/names":
			jsonResp(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			jsonResp(w, `{"error":"not_found","detail":"没有这个路由：`+r.URL.Path+`"}`)
		}
	}))
}

func fixtureOpts(baseURL string) []nsgotest.Option {
	return []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl": baseURL,
			"gv.token":   testToken,
			"gv.theme":   "dark",
			"gv.libView": "wall",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}),
		nsgotest.Size(1280, 860),
	}
}

func waitText(t *testing.T, app *nsgotest.App, sel, want string) {
	t.Helper()
	app.WaitFor(sel, 5*time.Second)
	if got := app.Find(sel).Text; got != want {
		t.Fatalf("%s = %q, want %q", sel, got, want)
	}
}

func TestDashboardShowsRealCounts(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)

	waitText(t, app, "id:kpi-total", "3")
	waitText(t, app, "id:kpi-playtime", "12.0 小时")
	waitText(t, app, "id:kpi-collections", "1")
	waitText(t, app, "id:kpi-platforms", "3")

	dump := app.Dump()
	for _, want := range []string{"游戏珍藏馆", "core 9.9.9", "已安装 1", "安装状态未知 1", "也在 Steam 库 1"} {
		if !strings.Contains(dump, want) {
			t.Fatalf("dashboard missing %q", want)
		}
	}
}

func TestLibrarySearchAndOpenGameDetail(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)

	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	waitText(t, app, "id:library-count", "共 3 款 · 匹配 3")

	app.Type("id:library-search", "半条命")
	app.WaitFor("text:共 3 款 · 匹配 1", 5*time.Second)

	app.Clear("id:library-search")
	app.WaitFor("text:共 3 款 · 匹配 3", 5*time.Second)

	app.Press("id:game-card-220")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "半条命 2")
	app.WaitFor("text:本机尚无成就缓存", 5*time.Second)
	if app.Exists("id:ach-summary") {
		t.Fatal("unavailable achievements must not show an unlocked summary (未知 ≠ 0)")
	}

	app.Press("label:返回")
	app.WaitFor("id:page-library", 5*time.Second)
}

func TestGameDetailTriStateAndMasking(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	app.Press("id:game-card-730")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "反恐精英 2")
	waitText(t, app, "id:ach-summary", "已解锁 1 / 2")

	app.WaitFor("text:首胜", 5*time.Second)
	dump := app.Dump()
	if !strings.Contains(dump, "隐藏成就") {
		t.Fatal("locked hidden achievement should be masked as 隐藏成就")
	}
	if strings.Contains(dump, "隐藏剧透") || strings.Contains(dump, "剧透描述") {
		t.Fatal("locked hidden achievement leaked its name/description")
	}
	for _, want := range []string{"¥0.00", "当前免费", "集换式卡牌", "支持"} {
		if !strings.Contains(dump, want) {
			t.Fatalf("detail missing %q", want)
		}
	}
}

func TestAchievementsPlatformsCollections(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)

	// 成就中心
	app.Press("id:tab-achievements")
	app.WaitFor("id:page-achievements", 5*time.Second)
	app.WaitFor("id:ach-row-730", 5*time.Second)
	waitText(t, app, "id:achievements-count", "已扫描 3 款 · 本机有成就定义 2 款")
	dump := app.Dump()
	if !strings.Contains(dump, "已解锁 1 / 2") || !strings.Contains(dump, "进度未知") || !strings.Contains(dump, "本机无成就缓存") {
		t.Fatal("achievement center should show unlocked / unknown-progress / no-cache states distinctly")
	}

	// 多平台
	app.Press("id:tab-platforms")
	app.WaitFor("id:page-platforms", 5*time.Second)
	waitText(t, app, "id:platform-count", "共 3 条 · 匹配 3")
	dump = app.Dump()
	for _, want := range []string{
		"平台侧已拥有",
		"平台拥有态未知（不等于已拥有）",
		"Steam 归属未知（标题未匹配 ≠ 未拥有）",
		"不在 Steam 库里（按 appid 判定）",
		"也在 Steam 库里：Counter-Strike 2 (#730)",
	} {
		if !strings.Contains(dump, want) {
			t.Fatalf("platforms missing %q", want)
		}
	}
	app.Press("id:platform-xbox-2")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "反恐精英 2")
	app.Press("label:返回")
	app.WaitFor("id:page-platforms", 5*time.Second)

	// 分类夹（从概览进入）
	app.Press("id:tab-dashboard")
	app.WaitFor("id:dash-collections", 5*time.Second)
	app.Press("id:dash-collections")
	app.WaitFor("id:page-collections", 5*time.Second)
	app.Press("id:collection-uc-1")
	app.WaitFor("id:page-collection", 5*time.Second)
	app.WaitFor("id:collection-game-220", 5*time.Second)
	dump = app.Dump()
	for _, want := range []string{"共 3 个 AppID", "库内匹配 2", "不在本机库中 1"} {
		if !strings.Contains(dump, want) {
			t.Fatalf("collection detail missing %q", want)
		}
	}
	app.Press("id:collection-game-220")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "半条命 2")
}

func TestSettingsConnectionRecovery(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)

	app.Press("id:tab-settings")
	app.WaitFor("id:page-settings", 5*time.Second)
	app.WaitFor("text:已连接", 5*time.Second)

	// 错 token → 保存后应显示 unauthorized（不静默、不显示成空库）
	app.Clear("id:settings-token")
	app.Type("id:settings-token", "wrong-token")
	app.Press("id:settings-save")
	app.WaitFor("text:未连接 unauthorized", 5*time.Second)

	// 重要：localapi 报错时游戏库页应给出错误卡片，而不是显示成 0 款
	app.Press("id:tab-library")
	app.WaitFor("id:error-card", 5*time.Second)
	if app.Exists("id:kpi-total") {
		t.Fatal("unexpected dashboard state")
	}

	// 恢复默认 token 后重新连上
	app.Press("id:tab-settings")
	app.WaitFor("id:page-settings", 5*time.Second)
	app.Clear("id:settings-token")
	app.Type("id:settings-token", testToken)
	app.Press("id:settings-save")
	app.WaitFor("text:已连接", 5*time.Second)
	app.Press("id:theme-blue")
	app.WaitFor("id:theme-blue", 5*time.Second)

	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	waitText(t, app, "id:library-count", "共 3 款 · 匹配 3")
}

func TestMobilePhoneLayout(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	// 用桌面 OS + phone idiom：TabShell 会画「自绘底部 Tab 栏」（真实 Android 用系统 BottomNavigationView，
	// 在无头测试里不可见；自绘栏的交互与视觉由这条用例覆盖）。
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl": srv.URL,
			"gv.token":   testToken,
			"gv.theme":   "blue",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	waitText(t, app, "id:kpi-total", "3")
	for _, tab := range []string{"tab-dashboard", "tab-library", "tab-achievements", "tab-platforms", "tab-settings"} {
		if !app.Exists("id:" + tab) {
			t.Fatalf("mobile bottom tab missing %s", tab)
		}
	}
	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	app.WaitFor("id:game-card-730", 5*time.Second)
	app.Press("id:game-card-730")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "反恐精英 2")
}

func TestAndroidEnvironmentSmoke(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl":     srv.URL,
			"gv.token":       testToken,
			"gv.theme":       "purple",
			"gv.update.auto": "off",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	waitText(t, app, "id:kpi-total", "3")
	if !app.Exists("id:section-dashboard") {
		t.Fatal("android environment should render dashboard section")
	}
	if !strings.Contains(app.Dump(), "tab-bar") {
		t.Fatal("android environment should mount the system tab bar slot")
	}
}

func saveShot(t *testing.T, app *nsgotest.App, name string) {
	t.Helper()
	data := app.CapturePNG()
	if len(data) == 0 {
		t.Fatalf("empty capture for %s", name)
	}
	p := filepath.Join(".nsgo", "test", "screenshots", name+".png")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatalf("write screenshot: %v", err)
	}
}

func openMiniGame(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	if !app.Exists("id:page-games") {
		if !app.Exists("id:page-dashboard") {
			app.Press("id:tab-dashboard")
		}
		app.WaitFor("id:kpi-total", 5*time.Second)
		app.Press("id:dash-games")
		app.WaitFor("id:page-games", 5*time.Second)
	}
	for _, hid := range []string{"game2048", "gomoku", "snake", "sudoku", "bubbles", "chess", "cyber_cricket", "aircraft_battle", "fishing"} {
		if !app.Exists("id:hub-game-" + hid) {
			t.Fatalf("games hub missing card %s", hid)
		}
	}
	app.Press("id:hub-game-" + id)
	app.WaitFor("id:page-play-"+id, 5*time.Second)
}

func TestGamesHubAnd2048(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	// 概览页也有直接入口
	if !app.Exists("id:dash-play-game2048") {
		t.Fatal("dashboard should expose quick game entry")
	}
	openMiniGame(t, app, "game2048")
	waitText(t, app, "id:g2048-score", "0")
	if !app.Exists("id:g2048-tile-0") || !app.Exists("id:g2048-tile-15") {
		t.Fatal("2048 board should have 16 tiles")
	}
	for _, b := range []string{"g2048-up", "g2048-left", "g2048-down", "g2048-right"} {
		app.Press("id:" + b)
	}
	// 任一方向必然产生过有效移动 → nsgo-game/undo 悔棋可用
	app.Press("id:g2048-undo")
	app.WaitFor("text:已撤销一步", 5*time.Second)
	app.Press("id:g2048-restart")
	waitText(t, app, "id:g2048-score", "0")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)
}

func TestGomokuAIAndUndo(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	openMiniGame(t, app, "gomoku")
	waitText(t, app, "id:gomoku-status", "轮到你落子（黑棋）")
	app.Press("id:gomoku-cell-7-7")
	// 落子后电脑（白棋）应立即回一手，状态回到玩家回合
	waitText(t, app, "id:gomoku-status", "轮到你落子（黑棋）")
	if !app.Exists("id:gomoku-cell-7-7") || !app.Exists("id:gomoku-cell-14-14") {
		t.Fatal("gomoku board should expose corner/center cells")
	}
	if n := strings.Count(app.Dump(), "id=gomoku-cell-"); n != 15*15 {
		t.Fatalf("gomoku board cells = %d, want 225", n)
	}
	app.Press("id:gomoku-undo")
	waitText(t, app, "id:gomoku-status", "已悔棋 · 轮到你落子（黑棋）")
	app.Press("id:gomoku-restart")
	waitText(t, app, "id:gomoku-status", "轮到你落子（黑棋）")
}

func TestSnakeLoopControls(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	openMiniGame(t, app, "snake")
	if !app.Exists("id:snake-canvas") {
		t.Fatal("snake canvas missing")
	}
	waitText(t, app, "id:snake-score", "0")
	app.Press("id:snake-start")
	app.WaitFor("text:游戏中 · 吃到橙色果实得分", 5*time.Second)
	app.Press("id:snake-pause")
	app.WaitFor("text:已暂停", 5*time.Second)
	app.Press("id:snake-up")
	app.Press("id:snake-left")
	app.Press("id:snake-restart")
	app.WaitFor("text:新的一局开始", 5*time.Second)
	waitText(t, app, "id:snake-score", "0")
}

func TestSudokuHintAndNewGame(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	openMiniGame(t, app, "sudoku")
	app.WaitFor("id:sudoku-progress", 5*time.Second)
	before := app.Find("id:sudoku-progress").Text
	if !strings.Contains(before, "/ 81") {
		t.Fatalf("unexpected sudoku progress text %q", before)
	}
	app.Press("id:sudoku-hint")
	app.WaitUntil(5*time.Second, func() bool {
		return app.Find("id:sudoku-progress").Text != before
	})
	if app.Find("id:sudoku-progress").Text == before {
		t.Fatal("hint should fill one more cell")
	}
	app.Press("id:sudoku-new")
	app.WaitFor("text:选一个空格，再点 1–9 填入", 5*time.Second)
}

func TestBubblesTimerAndPop(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	openMiniGame(t, app, "bubbles")
	app.Press("id:bubble-0")
	app.WaitFor("text:先点「开始挑战」，或在时间到后重新开始", 5*time.Second)
	app.Press("id:bubbles-start")
	app.WaitFor("text:计时中 · 点爆泡泡！", 5*time.Second)
	app.Press("id:bubble-0")
	waitText(t, app, "id:bubbles-score", "1")
	app.Press("id:bubble-1")
	waitText(t, app, "id:bubbles-score", "2")
}

func TestGameRecordsPersist(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	openMiniGame(t, app, "bubbles")
	app.Press("id:bubbles-start")
	app.Press("id:bubble-0")
	waitText(t, app, "id:bubbles-best", "1")
	// 返回大厅：记录来自持久化信号，卡片显示「最高 1 连爆」
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)
	app.WaitFor("text:最高 1 连爆", 5*time.Second)
	app.Press("id:games-reset-records")
	app.WaitUntil(5*time.Second, func() bool {
		// 5 张游戏卡片全部回到「暂无记录」
		return strings.Count(app.Dump(), "暂无记录") >= 5
	})
}

func TestVisualScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	saveShot(t, app, "desktop/dashboard")
	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	saveShot(t, app, "desktop/library")
	app.Press("id:game-card-730")
	app.WaitFor("id:page-game", 5*time.Second)
	app.WaitFor("id:ach-summary", 5*time.Second)
	saveShot(t, app, "desktop/game")
	app.Press("id:tab-platforms")
	app.WaitFor("id:page-platforms", 5*time.Second)
	app.WaitFor("id:platform-count", 5*time.Second)
	saveShot(t, app, "desktop/platforms")
	app.Press("id:tab-settings")
	app.WaitFor("id:page-settings", 5*time.Second)
	saveShot(t, app, "desktop/settings")
	app.Press("id:theme-purple")
	app.WaitFor("id:theme-purple", 5*time.Second)
	saveShot(t, app, "desktop/settings-purple")
	app.Press("id:tab-library")
	// 每个 Tab 保留自己的导航栈：游戏库 Tab 之前停在游戏详情，需要先返回库页。
	app.WaitFor("id:page-game", 5*time.Second)
	saveShot(t, app, "desktop/game-purple")
	app.Press("label:返回")
	app.WaitFor("id:page-library", 5*time.Second)
	saveShot(t, app, "desktop/library-purple")
}

func fixtureOptsWith(extra map[string]string) []nsgotest.Option {
	storage := map[string]string{
		"gv.theme":   "dark",
		"gv.libView": "wall",
	}
	for k, v := range extra {
		storage[k] = v
	}
	return []nsgotest.Option{
		nsgotest.Storage(storage),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}),
		nsgotest.Size(1280, 860),
	}
}

func TestRemainingFourGames(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)

	// ── 象棋大战 ──
	openMiniGame(t, app, "chess")
	app.WaitFor("id:xiangqi-status", 5*time.Second)
	if n := strings.Count(app.Dump(), "id=xiangqi-cell-"); n != 90 {
		t.Fatalf("xiangqi cells = %d, want 90", n)
	}
	app.Press("id:xiangqi-cell-9-1") // 红马
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:xiangqi-status").Text, "已选中") })
	app.Press("id:xiangqi-cell-7-0") // 落点
	app.WaitFor("text:轮到你走棋（红方）。", 8*time.Second)
	app.Press("id:xiangqi-undo")
	app.WaitFor("text:已悔棋 · 轮到你走棋（红方）。", 5*time.Second)
	app.Press("id:xiangqi-restart")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:xiangqi-status").Text, "新对局开始") })
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	// ── 赛博蛐蛐 ──
	app.Press("id:hub-game-cyber_cricket")
	app.WaitFor("id:page-play-cyber_cricket", 5*time.Second)
	app.WaitFor("id:cricket-status", 5*time.Second)
	waitText(t, app, "id:cricket-enemy-hp", "115 / 115")
	app.Press("id:cricket-bite")
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:cricket-enemy-hp").Text != "115 / 115" })
	app.Press("id:cricket-dash") // 能量不足退化蓄力，不应崩溃
	app.Press("id:cricket-cool")
	app.Press("id:cricket-restart")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:cricket-status").Text, "新对局开始") })
	waitText(t, app, "id:cricket-enemy-hp", "115 / 115")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	// ── 飞机大战 ──
	app.Press("id:hub-game-aircraft_battle")
	app.WaitFor("id:page-play-aircraft_battle", 5*time.Second)
	if !app.Exists("id:plane-canvas") {
		t.Fatal("aircraft canvas missing")
	}
	waitText(t, app, "id:plane-score", "0")
	waitText(t, app, "id:plane-lives", "♥ 3")
	app.Press("id:plane-start")
	app.WaitFor("text:游戏中 · 自动开火，左右移动躲避敌机", 5*time.Second)
	app.Press("id:plane-left")
	app.Press("id:plane-right")
	app.Press("id:plane-pause")
	app.WaitFor("text:已暂停", 5*time.Second)
	app.Press("id:plane-restart")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:plane-status").Text, "新的一局开始") })
	waitText(t, app, "id:plane-score", "0")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	// ── 钓鱼游戏 ──
	app.Press("id:hub-game-fishing")
	app.WaitFor("id:page-play-fishing", 5*time.Second)
	app.WaitFor("id:fishing-result", 5*time.Second)
	app.Press("id:fishing-catch")
	app.WaitFor("text:先抛竿再提竿。", 5*time.Second)
	app.Press("id:fishing-cast")
	app.WaitFor("text:抛竿成功：有鱼咬钩了！在绿色鱼讯窗口内提竿。", 5*time.Second)
	app.Press("id:fishing-catch")
	app.WaitFor("text:时机不对，鱼跑掉了……", 5*time.Second)
}

func TestVisualFourGamesScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualFourGamesScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.Press("id:dash-games")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-chess")
	app.WaitFor("id:page-play-chess", 5*time.Second)
	app.Press("id:xiangqi-cell-9-1")
	app.Press("id:xiangqi-cell-7-0")
	app.WaitFor("text:轮到你走棋（红方）。", 8*time.Second)
	saveShot(t, app, "desktop/game-xiangqi")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-cyber_cricket")
	app.WaitFor("id:page-play-cyber_cricket", 5*time.Second)
	app.Press("id:cricket-bite")
	saveShot(t, app, "desktop/game-cricket")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-aircraft_battle")
	app.WaitFor("id:page-play-aircraft_battle", 5*time.Second)
	app.Press("id:plane-start")
	app.WaitFor("text:游戏中 · 自动开火，左右移动躲避敌机", 5*time.Second)
	saveShot(t, app, "desktop/game-aircraft")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-fishing")
	app.WaitFor("id:page-play-fishing", 5*time.Second)
	app.Press("id:fishing-cast")
	saveShot(t, app, "desktop/game-fishing")
}

func TestHandheldSeriesDelistedPatchesPages(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	for _, id := range []string{"dash-handheld", "dash-series", "dash-delisted", "dash-spending", "dash-patches", "dash-chat"} {
		if !app.Exists("id:" + id) {
			t.Fatalf("dashboard missing feature entry %s", id)
		}
	}
	// 掌机模式：默认仅已安装（夹具里只有 730 已安装）
	app.Press("id:dash-handheld")
	app.WaitFor("id:page-handheld", 5*time.Second)
	app.WaitFor("id:handheld-tile-730", 5*time.Second)
	if app.Exists("id:handheld-tile-220") {
		t.Fatal("installed-only handheld should hide non-installed game")
	}
	app.Press("id:handheld-filter")
	app.WaitFor("id:handheld-tile-220", 5*time.Second)
	app.Press("id:handheld-tile-220")
	app.WaitFor("id:page-game", 5*time.Second)
	waitText(t, app, "id:game-title", "半条命 2")
	app.Press("label:返回")
	app.WaitFor("id:page-handheld", 5*time.Second)
	app.Press("label:返回")
	app.WaitFor("id:page-dashboard", 5*time.Second)

	// 启动游戏按钮（桌面端）
	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	app.Press("id:game-card-730")
	app.WaitFor("id:page-game", 5*time.Second)
	if !app.Exists("id:launch-game") {
		t.Fatal("desktop game detail should expose steam launch button")
	}
	app.Press("label:返回")
	app.WaitFor("id:page-library", 5*time.Second)

	// 系列收藏 + 绝版 + 补丁（概览 Tab 保留自己的导航栈）
	app.Press("id:tab-dashboard")
	app.WaitFor("id:dash-series", 5*time.Second)
	app.Press("id:dash-series")
	app.WaitFor("id:page-series", 5*time.Second)
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:series-count").Text, "库内 3 款") })
	app.Press("label:返回")
	app.WaitFor("id:dash-delisted", 5*time.Second)

	app.Press("id:dash-delisted")
	app.WaitFor("id:page-delisted", 5*time.Second)
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:delisted-count").Text, "索引") })
	app.WaitFor("text:没有匹配的绝版游戏", 5*time.Second)
	app.Press("label:返回")
	app.WaitFor("id:dash-patches", 5*time.Second)

	app.Press("id:dash-patches")
	app.WaitFor("id:page-patches", 5*time.Second)
	app.WaitFor("id:patch-game-12", 5*time.Second)
	app.Type("id:patches-search", "龙腾")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(app.Find("id:patches-count").Text, "匹配 2 款") })
}

func TestSpendingPageFromLocalRecords(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	records := `[{"date":"2026-01-05","title":"赛博朋克 2077","amount":298,"currency":"CNY","type":"购买","kind":"purchase"},{"date":"2026-02-10","title":"退款游戏","amount":50,"currency":"CNY","type":"退款","kind":"refund"},{"date":"2026-02-12","title":"钱包充值","amount":100,"currency":"CNY","type":"钱包/充值","kind":"wallet"}]`
	opts := fixtureOptsWith(map[string]string{
		"gv.baseUrl":          srv.URL,
		"gv.token":            testToken,
		"gv.spending.records": records,
		"gv.spending.source":  "test.csv",
	})
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.Press("id:dash-spending")
	app.WaitFor("id:page-spending", 5*time.Second)
	waitText(t, app, "id:spend-net-CNY", "¥248.00")
	if !app.Exists("text:赛博朋克 2077") {
		t.Fatal("spending page should show top item")
	}
	app.Press("id:spending-clear")
	app.WaitFor("text:尚未导入消费记录", 5*time.Second)
}

func TestChatWithMockOpenAI(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	var gotAuth, gotModel, gotSystem string
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var req struct {
			Model    string `json:"model"`
			Stream   bool   `json:"stream"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotModel = req.Model
		for _, m := range req.Messages {
			if m.Role == "system" {
				gotSystem = m.Content
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"你好，\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"我是 GameVault 助手\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer aiSrv.Close()
	cfg := fmt.Sprintf(`{"provider":"deepseek","model":"test-model","apiKey":"sk-test","apiURL":%q}`, aiSrv.URL)
	opts := fixtureOptsWith(map[string]string{
		"gv.baseUrl":   srv.URL,
		"gv.token":     testToken,
		"gv.ai.config": cfg,
	})
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.Press("id:dash-chat")
	app.WaitFor("id:page-chat", 5*time.Second)
	app.WaitFor("id:chat-input", 5*time.Second)
	app.Type("id:chat-input", "推荐玩什么")
	app.Press("id:chat-send")
	app.WaitFor("text:你好，我是 GameVault 助手", 8*time.Second)
	if gotAuth != "Bearer sk-test" || gotModel != "test-model" {
		t.Fatalf("AI request auth=%q model=%q", gotAuth, gotModel)
	}
	if !strings.Contains(gotSystem, "本机游戏库") || !strings.Contains(gotSystem, "本机游戏共 3 款") {
		t.Fatalf("system prompt should include library snapshot: %q", gotSystem)
	}
	app.Press("id:chat-clear")
	app.WaitFor("id:chat-suggest-0", 5*time.Second)
}

func TestAndroidUpdateCheckFlow(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	updateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mobile/latest.json" {
			fmt.Fprint(w, `{"version":"9.9.9","versionCode":9,"notes":"测试更新说明","pub_date":"2026-12-30","apk":{"file":"gamevault-9.9.9.apk","size":1048576,"sha256":"abc","url":"https://example.com/gamevault-9.9.9.apk"}}`)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer updateSrv.Close()
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl":        srv.URL,
			"gv.token":          testToken,
			"gv.theme":          "dark",
			"gv.update.auto":    "off",
			"gv.update.base":    updateSrv.URL + "/mobile",
			"gv.update.channel": "stable",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	waitText(t, app, "id:kpi-total", "3")
	// Android 环境用系统底部栏（无头测试不可见），从概览页「检查更新」入口进入更新页
	app.Press("id:dash-update")
	app.WaitFor("id:page-update", 5*time.Second)
	app.WaitFor("id:update-card", 5*time.Second)
	app.Press("id:android-update-check")
	app.WaitFor("id:update-version", 5*time.Second)
	waitText(t, app, "id:update-version", "9.9.9（build 9）")
	app.WaitFor("text:测试更新说明", 5*time.Second)
	if !app.Exists("id:android-update-install") {
		t.Fatal("available update should offer download+install")
	}
	// 切到未发布通道 → 503 应提示「还没发布」而不是红字故障
	app.Press("text:预发布通道")
	app.WaitFor("id:android-update-check", 5*time.Second)
	app.Press("id:android-update-check")
	app.WaitFor("text:该通道（预发布）还没有发布清单 —— 还没发布，不是故障", 5*time.Second)
	// 入口：概览页在发现更新后显示提示
	if !app.Exists("id:update-card") {
		t.Fatal("update card disappeared")
	}
}

func TestDesktopUpdateCardPresent(t *testing.T) {
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.Press("id:tab-settings")
	app.WaitFor("id:page-settings", 5*time.Second)
	app.WaitFor("id:update-card", 5*time.Second)
	app.WaitFor("text:应用更新", 5*time.Second)
}

func TestVisualFeaturesScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualFeaturesScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	records := `[{"date":"2026-01-05","title":"赛博朋克 2077","amount":298,"currency":"CNY","type":"购买","kind":"purchase"},{"date":"2026-02-10","title":"退款游戏","amount":50,"currency":"CNY","type":"退款","kind":"refund"}]`
	opts := fixtureOptsWith(map[string]string{
		"gv.baseUrl": srv.URL, "gv.token": testToken, "gv.spending.records": records, "gv.spending.source": "steam.csv",
	})
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)

	app.Press("id:dash-handheld")
	app.WaitFor("id:page-handheld", 5*time.Second)
	app.WaitFor("id:handheld-tile-730", 5*time.Second)
	app.Press("id:handheld-filter")
	saveShot(t, app, "desktop/handheld")
	app.Press("label:返回")
	app.WaitFor("id:dash-patches", 5*time.Second)

	app.Press("id:dash-patches")
	app.WaitFor("id:page-patches", 5*time.Second)
	app.WaitFor("id:patch-game-12", 5*time.Second)
	saveShot(t, app, "desktop/patches")
	app.Press("label:返回")
	app.WaitFor("id:dash-spending", 5*time.Second)

	app.Press("id:dash-spending")
	app.WaitFor("id:page-spending", 5*time.Second)
	app.WaitFor("id:spend-net-CNY", 5*time.Second)
	saveShot(t, app, "desktop/spending")
	app.Press("label:返回")
	app.WaitFor("id:dash-chat", 5*time.Second)

	app.Press("id:dash-chat")
	app.WaitFor("id:page-chat", 5*time.Second)
	saveShot(t, app, "desktop/chat")
	app.Press("label:返回")
	app.WaitFor("id:dash-update", 5*time.Second)

	app.Press("id:dash-update")
	app.WaitFor("id:page-update", 5*time.Second)
	saveShot(t, app, "desktop/update")
}

func TestVisualFeaturesMobileScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualFeaturesMobileScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl": srv.URL, "gv.token": testToken, "gv.theme": "dark",
			"gv.update.auto": "off",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.Press("id:dash-handheld")
	app.WaitFor("id:page-handheld", 5*time.Second)
	app.Press("id:handheld-filter")
	saveShot(t, app, "phone/handheld")
	app.Press("label:返回")
	app.WaitFor("id:dash-chat", 5*time.Second)
	app.Press("id:dash-chat")
	app.WaitFor("id:page-chat", 5*time.Second)
	saveShot(t, app, "phone/chat")
}

func TestVisualGamesScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualGamesScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	app := nsgotest.Start(t, Root, fixtureOpts(srv.URL)...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.WaitFor("id:dash-games", 5*time.Second)
	app.Press("id:dash-games")
	app.WaitFor("id:page-games", 5*time.Second)
	saveShot(t, app, "desktop/games-hub")

	app.Press("id:hub-game-game2048")
	app.WaitFor("id:page-play-game2048", 5*time.Second)
	app.Press("id:g2048-left")
	saveShot(t, app, "desktop/game-2048")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-gomoku")
	app.WaitFor("id:page-play-gomoku", 5*time.Second)
	app.Press("id:gomoku-cell-7-7")
	app.WaitFor("id:gomoku-status", 5*time.Second)
	saveShot(t, app, "desktop/game-gomoku")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-snake")
	app.WaitFor("id:page-play-snake", 5*time.Second)
	app.Press("id:snake-start")
	app.WaitFor("text:游戏中 · 吃到橙色果实得分", 5*time.Second)
	saveShot(t, app, "desktop/game-snake")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-sudoku")
	app.WaitFor("id:page-play-sudoku", 5*time.Second)
	app.Press("id:sudoku-hint")
	saveShot(t, app, "desktop/game-sudoku")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)

	app.Press("id:hub-game-bubbles")
	app.WaitFor("id:page-play-bubbles", 5*time.Second)
	app.Press("id:bubbles-start")
	app.Press("id:bubble-0")
	saveShot(t, app, "desktop/game-bubbles")
}

func TestVisualGamesMobileScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualGamesMobileScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl": srv.URL,
			"gv.token":   testToken,
			"gv.theme":   "dark",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	app.Press("id:dash-games")
	app.WaitFor("id:page-games", 5*time.Second)
	saveShot(t, app, "phone/games-hub")
	app.Press("id:hub-game-gomoku")
	app.WaitFor("id:page-play-gomoku", 5*time.Second)
	app.Press("id:gomoku-cell-7-7")
	saveShot(t, app, "phone/game-gomoku")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)
	app.Press("id:hub-game-sudoku")
	app.WaitFor("id:page-play-sudoku", 5*time.Second)
	app.Press("id:sudoku-hint")
	saveShot(t, app, "phone/game-sudoku")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)
	app.Press("id:hub-game-snake")
	app.WaitFor("id:page-play-snake", 5*time.Second)
	app.Press("id:snake-start")
	saveShot(t, app, "phone/game-snake")
	app.Press("label:返回")
	app.WaitFor("id:page-games", 5*time.Second)
	app.Press("id:hub-game-game2048")
	app.WaitFor("id:page-play-game2048", 5*time.Second)
	saveShot(t, app, "phone/game-2048")
}

func TestVisualMobileScreenshots(t *testing.T) {
	if nsgotest.Target() == "headless" {
		t.Skip("视觉截图用例在真实目标窗口运行：nsgo test -target windows -run TestVisualMobileScreenshots .")
	}
	srv := fakeLocalAPI(t)
	defer srv.Close()
	opts := []nsgotest.Option{
		nsgotest.Storage(map[string]string{
			"gv.baseUrl": srv.URL,
			"gv.token":   testToken,
			"gv.theme":   "dark",
		}),
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomPhone}),
		nsgotest.Size(390, 844),
	}
	app := nsgotest.Start(t, Root, opts...)
	app.WaitFor("id:kpi-total", 5*time.Second)
	saveShot(t, app, "phone/dashboard")
	app.Press("id:tab-library")
	app.WaitFor("id:page-library", 5*time.Second)
	saveShot(t, app, "phone/library")
	app.Press("id:game-card-730")
	app.WaitFor("id:page-game", 5*time.Second)
	app.WaitFor("id:ach-summary", 5*time.Second)
	saveShot(t, app, "phone/game")
	app.Press("id:tab-settings")
	app.WaitFor("id:page-settings", 5*time.Second)
	saveShot(t, app, "phone/settings")
}
