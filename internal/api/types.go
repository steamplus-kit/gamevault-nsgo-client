// Package api 是 GameVault localapi（gv-core 的 HTTP 只读接口）的 Go 客户端。
//
// 契约真源：core/crates/gv-core/src/contracts.rs（camelCase JSON）。
// 所有「拿不到」的字段在这里保持 nil —— 未知 ≠ 0 / false。
package api

import "encoding/json"

// CoreInfo 对应 /v1/core。
type CoreInfo struct {
	Version string `json:"version"`
	Stage   string `json:"stage"`
}

// RootMarkers 是 Steam 根探测的打分依据。
type RootMarkers struct {
	Score   uint32   `json:"score"`
	Markers []string `json:"markers"`
}

// SteamRoot 对应 /v1/steam/root。
type SteamRoot struct {
	Path    string      `json:"path"`
	Source  string      `json:"source"` // manual / env / platform / host
	Markers RootMarkers `json:"markers"`
}

// GameEntry 对应 /v1/steam/library 的条目。
type GameEntry struct {
	AppID           uint32  `json:"appid"`
	Name            *string `json:"name"`
	NameZh          *string `json:"nameZh"`
	PlaytimeMinutes *uint64 `json:"playtimeMinutes"`
	LastPlayedAt    *string `json:"lastPlayedAt"`
	Installed       *bool   `json:"installed"`
	CoverURL        *string `json:"coverUrl"`
	SteamOwned      *bool   `json:"steamOwned"`
	AppType         *string `json:"appType"`
	InstallDir      *string `json:"installDir"`
	SizeOnDisk      *uint64 `json:"sizeOnDisk"`
}

// Collection 对应 /v1/steam/collections 的条目。
type Collection struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Native     bool            `json:"native"`
	Dynamic    bool            `json:"dynamic"`
	AppIDs     []uint64        `json:"appids"`
	Removed    int             `json:"removed"`
	UpdatedAt  uint64          `json:"updatedAt"`
	FilterSpec json.RawMessage `json:"filterSpec"`
}

// PlatformEntry 对应 /v1/platforms 的条目。
type PlatformEntry struct {
	MediaKey        string  `json:"mediaKey"`
	Source          string  `json:"source"`
	SourceID        string  `json:"sourceId"`
	Title           string  `json:"title"`
	Owned           *bool   `json:"owned"`
	PlaytimeMinutes *uint64 `json:"playtimeMinutes"`
	CoverURL        *string `json:"coverUrl"`
	SteamOwned      *bool   `json:"steamOwned"`
	SteamAppID      *uint32 `json:"steamAppId"`
	SteamMatchName  *string `json:"steamMatchName"`
}

// AchievementItem 是一条成就定义 + 本机解锁进度（unlocked 三态）。
type AchievementItem struct {
	APIName     string  `json:"apiName"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Locale      string  `json:"locale"`
	Hidden      bool    `json:"hidden"`
	IconURL     *string `json:"iconUrl"`
	IconGrayURL *string `json:"iconGrayUrl"`
	Group       uint32  `json:"group"`
	Bit         uint32  `json:"bit"`
	Unlocked    *bool   `json:"unlocked"`
	UnlockTS    *uint64 `json:"unlockTs"`
}

// GameAchievements 对应 /v1/steam/achievements?appid=。
type GameAchievements struct {
	AppID             uint32            `json:"appid"`
	Available         bool              `json:"available"`
	Total             uint32            `json:"total"`
	Unlocked          *uint32           `json:"unlocked"`
	ProgressAvailable bool              `json:"progressAvailable"`
	AccountID         *uint32           `json:"accountId"`
	Items             []AchievementItem `json:"items"`
	Note              *string           `json:"note"`
}

// AchievementSummary 对应 /v1/steam/achievements/summary?ids=。
type AchievementSummary struct {
	AppID             uint32  `json:"appid"`
	Available         bool    `json:"available"`
	Total             uint32  `json:"total"`
	Unlocked          *uint32 `json:"unlocked"`
	ProgressAvailable bool    `json:"progressAvailable"`
	Note              *string `json:"note"`
}

// AchievementWallItem 是成就墙里的一条已解锁成就。
type AchievementWallItem struct {
	APIName  string  `json:"apiName"`
	Name     string  `json:"name"`
	Locale   string  `json:"locale"`
	Hidden   bool    `json:"hidden"`
	IconURL  *string `json:"iconUrl"`
	Group    uint32  `json:"group"`
	Bit      uint32  `json:"bit"`
	UnlockTS *uint64 `json:"unlockTs"`
}

// AchievementWallGame 对应 /v1/steam/achievements/wall?ids=。
type AchievementWallGame struct {
	AppID             uint32                `json:"appid"`
	Available         bool                  `json:"available"`
	Total             uint32                `json:"total"`
	Unlocked          *uint32               `json:"unlocked"`
	ProgressAvailable bool                  `json:"progressAvailable"`
	Items             []AchievementWallItem `json:"items"`
	Note              *string               `json:"note"`
}

// PriceInfo 对应 /v1/steam/price?appid=。两种币种分开标注，绝不混算。
type PriceInfo struct {
	AppID                 uint32  `json:"appid"`
	CurrentCents          *uint64 `json:"currentCents"`
	CurrentCurrency       *string `json:"currentCurrency"`
	DiscountPercent       *uint32 `json:"discountPercent"`
	HistoricalLowCents    *uint64 `json:"historicalLowCents"`
	HistoricalLowCurrency *string `json:"historicalLowCurrency"`
	HistoricalLowAt       *uint64 `json:"historicalLowAt"`
	Note                  *string `json:"note"`
}

// GameBadges 对应 /v1/steam/badges?appid=。
type GameBadges struct {
	AppID             uint32   `json:"appid"`
	HasCards          *bool    `json:"hasCards"`
	HasAchievements   *bool    `json:"hasAchievements"`
	AchievementsTotal *uint32  `json:"achievementsTotal"`
	Categories        []string `json:"categories"`
	CardsURL          string   `json:"cardsUrl"`
	AchievementsURL   string   `json:"achievementsUrl"`
	Note              *string  `json:"note"`
}

// Error 是 localapi 的稳定错误形状（code 可分支，detail 给人看）。
type Error struct {
	Code   string
	Detail string
	Status int
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}

// AsError 取出 *Error（没有则返回 nil）。
func AsError(err error) *Error {
	if e, ok := err.(*Error); ok {
		return e
	}
	return nil
}
