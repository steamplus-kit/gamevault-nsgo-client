package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T, token string, routes map[string]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized","detail":"缺少或错误的 Bearer token"}`))
			return
		}
		key := r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		body, ok := routes[key]
		if !ok {
			body, ok = routes[r.URL.Path]
		}
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not_found","detail":"没有这个路由"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func TestLibraryPreservesNullSemantics(t *testing.T) {
	srv := newTestServer(t, "tok", map[string]string{
		"/v1/steam/library": `[
			{"appid":730,"name":"Counter-Strike 2","nameZh":null,"playtimeMinutes":null,"lastPlayedAt":null,"installed":true,"coverUrl":null,"steamOwned":true,"appType":"Game","installDir":"cs2","sizeOnDisk":null},
			{"appid":220,"name":null,"nameZh":"半条命 2","playtimeMinutes":125,"lastPlayedAt":"2026-12-01T10:00:00Z","installed":false,"coverUrl":"https://cdn.example/220.jpg","steamOwned":null,"appType":null,"installDir":null,"sizeOnDisk":1048576}
		]`,
	})
	defer srv.Close()

	got, err := New(srv.URL+"/", "tok").Library(context.Background())
	if err != nil {
		t.Fatalf("Library: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	if got[0].PlaytimeMinutes != nil || got[0].Installed == nil || !*got[0].Installed || got[0].CoverURL != nil {
		t.Fatalf("entry 0 null semantics broken: %+v", got[0])
	}
	if got[1].Name != nil || got[1].NameZh == nil || *got[1].NameZh != "半条命 2" {
		t.Fatalf("entry 1 nameZh: %+v", got[1])
	}
	if got[1].PlaytimeMinutes == nil || *got[1].PlaytimeMinutes != 125 {
		t.Fatalf("entry 1 playtime: %+v", got[1])
	}
	if got[1].SteamOwned != nil {
		t.Fatalf("steamOwned must stay nil when unknown")
	}
}

func TestErrorMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized","detail":"缺少或错误的 Bearer token"}`))
			return
		}
		if r.URL.Path == "/v1/steam/root" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"steam_root_not_found","detail":"未找到 Steam 根目录"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		if r.URL.Path == "/v1/core" {
			_, _ = w.Write([]byte(`not-json`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := New(srv.URL, "tok")

	_, err := c.SteamRoot(context.Background())
	e := AsError(err)
	if e == nil || e.Code != "steam_root_not_found" || e.Status != 404 {
		t.Fatalf("want 404 steam_root_not_found, got %#v (%v)", e, err)
	}

	_, err = c.CoreInfo(context.Background())
	if e := AsError(err); e == nil || e.Code != "invalid_response" {
		t.Fatalf("want invalid_response, got %#v", e)
	}

	// 错误 token → 401 unauthorized
	_, err = New(srv.URL, "bad").CoreInfo(context.Background())
	if e := AsError(err); e == nil || e.Code != "unauthorized" || e.Status != 401 {
		t.Fatalf("want 401 unauthorized, got %#v", e)
	}

	// 空 baseUrl → channel_unavailable（不发请求）
	_, err = New("", "tok").CoreInfo(context.Background())
	if e := AsError(err); e == nil || e.Code != "channel_unavailable" {
		t.Fatalf("want channel_unavailable, got %#v", e)
	}
}

func TestListEndpointsAndQuery(t *testing.T) {
	srv := newTestServer(t, "", map[string]string{
		"/v1/steam/collections":                      `[{"id":"uc-1","name":"常玩","native":true,"dynamic":false,"appids":[730,440],"removed":1,"updatedAt":1735000000000,"filterSpec":null}]`,
		"/v1/platforms":                              `[{"mediaKey":"epic|1","source":"epic","sourceId":"1","title":"Control","owned":true,"playtimeMinutes":null,"coverUrl":null,"steamOwned":null,"steamAppId":null,"steamMatchName":null}]`,
		"/v1/platforms?gog=alice":                    `[{"mediaKey":"gog|2","source":"gog","sourceId":"2","title":"Witcher","owned":null,"playtimeMinutes":300,"coverUrl":null,"steamOwned":false,"steamAppId":null,"steamMatchName":null}]`,
		"/v1/steam/achievements/summary?ids=730,440": `[{"appid":730,"available":true,"total":10,"unlocked":4,"progressAvailable":true,"note":null},{"appid":440,"available":false,"total":0,"unlocked":null,"progressAvailable":false,"note":"缺缓存"}]`,
		"/v1/steam/achievements?appid=730":           `{"appid":730,"available":true,"total":1,"unlocked":1,"progressAvailable":true,"accountId":123,"items":[{"apiName":"A","name":"首胜","description":"赢一局","locale":"schinese","hidden":false,"iconUrl":null,"iconGrayUrl":null,"group":0,"bit":0,"unlocked":true,"unlockTs":1700000000}],"note":null}`,
		"/v1/steam/price?appid=730":                  `{"appid":730,"currentCents":0,"currentCurrency":"CNY","discountPercent":null,"historicalLowCents":null,"historicalLowCurrency":null,"historicalLowAt":null,"note":null}`,
		"/v1/steam/badges?appid=730":                 `{"appid":730,"hasCards":true,"hasAchievements":true,"achievementsTotal":10,"categories":["Steam 成就"],"cardsUrl":"https://steamcommunity.com/app/730/cards","achievementsUrl":"https://steamcommunity.com/app/730/achievements","note":null}`,
	})
	defer srv.Close()
	c := New(srv.URL, "")

	cols, err := c.Collections(context.Background())
	if err != nil || len(cols) != 1 || len(cols[0].AppIDs) != 2 || !cols[0].Native {
		t.Fatalf("collections: %+v err=%v", cols, err)
	}
	plats, err := c.Platforms(context.Background(), "")
	if err != nil || len(plats) != 1 || plats[0].SteamOwned != nil {
		t.Fatalf("platforms: %+v err=%v", plats, err)
	}
	gog, err := c.Platforms(context.Background(), "alice")
	if err != nil || len(gog) != 1 || gog[0].Owned != nil || gog[0].SteamOwned == nil || *gog[0].SteamOwned {
		t.Fatalf("platforms gog: %+v err=%v", gog, err)
	}
	sum, err := c.AchievementSummaries(context.Background(), []uint32{730, 440})
	if err != nil || len(sum) != 2 || sum[1].Unlocked != nil || sum[1].Available {
		t.Fatalf("summaries: %+v err=%v", sum, err)
	}
	ach, err := c.Achievements(context.Background(), 730)
	if err != nil || len(ach.Items) != 1 || ach.Items[0].Unlocked == nil || !*ach.Items[0].Unlocked {
		t.Fatalf("achievements: %+v err=%v", ach, err)
	}
	price, err := c.PriceInfo(context.Background(), 730)
	if err != nil || price.CurrentCents == nil || *price.CurrentCents != 0 || price.HistoricalLowCents != nil {
		t.Fatalf("price: %+v err=%v", price, err)
	}
	badges, err := c.Badges(context.Background(), 730)
	if err != nil || badges.HasCards == nil || !*badges.HasCards {
		t.Fatalf("badges: %+v err=%v", badges, err)
	}
	empty, err := c.AchievementSummaries(context.Background(), nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty summaries should not hit network: %+v err=%v", empty, err)
	}
}
