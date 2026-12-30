package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL 与 core/examples/serve 的默认监听一致。
	DefaultBaseURL = "http://127.0.0.1:8787"
	// DefaultToken 与浏览器调试模式（apps/desktop）的默认 token 一致。
	DefaultToken = "gv-dev-token"

	defaultTimeout = 15 * time.Second
	maxBodyBytes   = 12 << 20 // 与出网白名单的体积上限同口径
)

// Client 是 localapi 的只读 HTTP 客户端。
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
	Timeout time.Duration
}

// New 构造客户端（BaseURL 末尾斜杠会去掉）。
func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Token:   token,
	}
}

func (c *Client) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return defaultTimeout
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	if c.BaseURL == "" {
		return &Error{Code: "channel_unavailable", Detail: "未配置 core 地址（HTTP 通道需要 baseUrl）"}
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return &Error{Code: "invalid", Detail: err.Error()}
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.httpClient().Do(req)
	if err != nil {
		code := "network_error"
		if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
			code = "timeout"
		}
		if errors.Is(err, context.Canceled) {
			code = "canceled"
		}
		return &Error{Code: code, Detail: err.Error()}
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxBodyBytes+1))
	if err != nil {
		return &Error{Code: "network_error", Detail: err.Error()}
	}
	if len(body) > maxBodyBytes {
		return &Error{Code: "invalid_response", Detail: "响应体超过 12MB 上限"}
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var e struct {
			Error  string `json:"error"`
			Detail string `json:"detail"`
		}
		if json.Unmarshal(body, &e) == nil && e.Error != "" {
			return &Error{Code: e.Error, Detail: e.Detail, Status: res.StatusCode}
		}
		return &Error{
			Code:   fmt.Sprintf("http_%d", res.StatusCode),
			Detail: fmt.Sprintf("HTTP %d", res.StatusCode),
			Status: res.StatusCode,
		}
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return &Error{Code: "invalid_response", Detail: "响应不是合法 JSON"}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &Error{Code: "invalid_response", Detail: "响应不是合法 JSON：" + err.Error()}
	}
	return nil
}

// CoreInfo 调用 GET /v1/core。
func (c *Client) CoreInfo(ctx context.Context) (CoreInfo, error) {
	var v CoreInfo
	return v, c.get(ctx, "/v1/core", &v)
}

// SteamRoot 调用 GET /v1/steam/root。
func (c *Client) SteamRoot(ctx context.Context) (SteamRoot, error) {
	var v SteamRoot
	return v, c.get(ctx, "/v1/steam/root", &v)
}

// Library 调用 GET /v1/steam/library。
func (c *Client) Library(ctx context.Context) ([]GameEntry, error) {
	var v []GameEntry
	err := c.get(ctx, "/v1/steam/library", &v)
	if v == nil {
		v = []GameEntry{}
	}
	return v, err
}

// Collections 调用 GET /v1/steam/collections。
func (c *Client) Collections(ctx context.Context) ([]Collection, error) {
	var v []Collection
	err := c.get(ctx, "/v1/steam/collections", &v)
	if v == nil {
		v = []Collection{}
	}
	return v, err
}

// Platforms 调用 GET /v1/platforms（可选 GOG 用户名）。
func (c *Client) Platforms(ctx context.Context, gog string) ([]PlatformEntry, error) {
	path := "/v1/platforms"
	if strings.TrimSpace(gog) != "" {
		path += "?gog=" + url.QueryEscape(strings.TrimSpace(gog))
	}
	var v []PlatformEntry
	err := c.get(ctx, path, &v)
	if v == nil {
		v = []PlatformEntry{}
	}
	return v, err
}

func joinIDs(ids []uint32) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			parts = append(parts, strconv.FormatUint(uint64(id), 10))
		}
	}
	return strings.Join(parts, ",")
}

// SteamNames 调用 GET /v1/steam/names?ids=。
func (c *Client) SteamNames(ctx context.Context, ids []uint32) (map[string]string, error) {
	v := map[string]string{}
	if len(ids) == 0 {
		return v, nil
	}
	err := c.get(ctx, "/v1/steam/names?ids="+joinIDs(ids), &v)
	return v, err
}

// Achievements 调用 GET /v1/steam/achievements?appid=。
func (c *Client) Achievements(ctx context.Context, appid uint32) (GameAchievements, error) {
	var v GameAchievements
	return v, c.get(ctx, "/v1/steam/achievements?appid="+strconv.FormatUint(uint64(appid), 10), &v)
}

// AchievementSummaries 调用 GET /v1/steam/achievements/summary?ids=。
func (c *Client) AchievementSummaries(ctx context.Context, ids []uint32) ([]AchievementSummary, error) {
	if len(ids) == 0 {
		return []AchievementSummary{}, nil
	}
	var v []AchievementSummary
	err := c.get(ctx, "/v1/steam/achievements/summary?ids="+joinIDs(ids), &v)
	if v == nil {
		v = []AchievementSummary{}
	}
	return v, err
}

// AchievementWall 调用 GET /v1/steam/achievements/wall?ids=。
func (c *Client) AchievementWall(ctx context.Context, ids []uint32) ([]AchievementWallGame, error) {
	if len(ids) == 0 {
		return []AchievementWallGame{}, nil
	}
	var v []AchievementWallGame
	err := c.get(ctx, "/v1/steam/achievements/wall?ids="+joinIDs(ids), &v)
	if v == nil {
		v = []AchievementWallGame{}
	}
	return v, err
}

// PriceInfo 调用 GET /v1/steam/price?appid=。
func (c *Client) PriceInfo(ctx context.Context, appid uint32) (PriceInfo, error) {
	var v PriceInfo
	return v, c.get(ctx, "/v1/steam/price?appid="+strconv.FormatUint(uint64(appid), 10), &v)
}

// Badges 调用 GET /v1/steam/badges?appid=。
func (c *Client) Badges(ctx context.Context, appid uint32) (GameBadges, error) {
	var v GameBadges
	return v, c.get(ctx, "/v1/steam/badges?appid="+strconv.FormatUint(uint64(appid), 10), &v)
}
