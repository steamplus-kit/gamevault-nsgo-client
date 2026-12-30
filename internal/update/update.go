// Package update 实现 Android APK 的应用内更新清单/下载/校验（与 gamevault 更新服务
// 的移动端清单格式一致），桌面端更新由 NSGo updater 负责（见 view/updates.go）。
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	urlpkg "net/url"
	"os"
	"strings"
	"time"
)

const (
	// AppVersion 与 nsgo.yaml 的 version 保持一致。
	AppVersion = "0.1.0"
	// AppBuildCode 与 nsgo.yaml 的 build_number 保持一致（Android versionCode）。
	AppBuildCode = 1
	// DefaultBase 是 NSGo 客户端的专属移动端清单前缀（stable=latest.json / unstable=unstable.json）。
	// ★ 不复用旧 Capacitor 的 /gamevault/mobile：那边是 com.gamevault.mobile 的旧 APK，
	//   与本客户端（com.gamevault.client）包名不同，不能当成本 App 的更新包。
	//   发布 NSGo APK 清单到该前缀（或在「应用更新」里自定义清单前缀）后即可自动更新。
	DefaultBase = "https://hub.leansoftx.com/gamevault/nsgo/mobile"
)

// ErrNotPublished 表示该通道还没有发布清单（503/404）——「还没发布」不是故障。
var ErrNotPublished = errors.New("该通道还没有发布清单")

// Manifest 是移动端更新清单（与旧 apps/mobile/src/lib/appUpdate.ts 同格式）。
type Manifest struct {
	Version     string `json:"version"`
	VersionCode int    `json:"versionCode"`
	Notes       string `json:"notes"`
	PubDate     string `json:"pub_date"`
	MinSdk      int    `json:"minSdk"`
	APK         struct {
		File   string `json:"file"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
		URL    string `json:"url"`
	} `json:"apk"`
}

// DefaultChannel 预发布号（带 "-" 后缀）默认跟 unstable —— 与桌面端同口径。
func DefaultChannel(version string) string {
	if strings.Contains(version, "-") {
		return "unstable"
	}
	return "stable"
}

// FeedURL 返回通道清单地址。
func FeedURL(base, channel string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = DefaultBase
	}
	if channel == "unstable" {
		return base + "/unstable.json"
	}
	return base + "/latest.json"
}

// IsNewer 只比 Android 的权威版本号 versionCode，不比字符串。
func IsNewer(m *Manifest, currentCode int) bool {
	return m != nil && m.VersionCode > currentCode
}

// Fetch 拉取并校验清单。
func Fetch(ctx context.Context, base, channel string) (*Manifest, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, FeedURL(base, channel), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-store")
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("请求超时或被取消：%w", err)
		}
		return nil, fmt.Errorf("网络请求失败：%w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusNotFound {
		return nil, ErrNotPublished
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("更新服务返回 %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("更新清单不是合法 JSON：%w", err)
	}
	if m.VersionCode <= 0 || strings.TrimSpace(m.APK.URL) == "" {
		return nil, errors.New("更新清单格式不对（缺 versionCode 或 apk.url）")
	}
	return &m, nil
}

// DownloadAndVerify 下载 APK 到 dest 并校验大小与 sha256；失败不留下半截文件。
func DownloadAndVerify(ctx context.Context, url, dest, wantSHA string, wantSize int64, progress func(loaded, total int64)) error {
	if strings.TrimSpace(url) == "" {
		return errors.New("APK 下载地址为空")
	}
	if u, perr := urlpkg.Parse(url); perr != nil || u.Scheme != "https" {
		// 允许回环 http（本地测试/开发）；其余一律必须 https
		loopback := perr == nil && u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1")
		if !loopback {
			return errors.New("更新包必须走 https")
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载失败：%w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("下载失败：HTTP %d", res.StatusCode)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	cleanup := func() {
		_ = f.Close()
		_ = os.Remove(tmp)
	}
	total := res.ContentLength
	if total <= 0 {
		total = wantSize
	}
	h := sha256.New()
	buf := make([]byte, 64*1024)
	var loaded int64
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				cleanup()
				return werr
			}
			h.Write(buf[:n])
			loaded += int64(n)
			if progress != nil {
				progress(loaded, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			cleanup()
			return fmt.Errorf("下载中断：%w", rerr)
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if wantSize > 0 && res.ContentLength <= 0 && loaded != wantSize {
		_ = os.Remove(tmp)
		return fmt.Errorf("更新包大小不符：得到 %d 字节，清单声明 %d", loaded, wantSize)
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(strings.TrimSpace(wantSHA), got) {
		_ = os.Remove(tmp)
		return fmt.Errorf("更新包 sha256 校验失败（期望 %s…，实际 %s…）", prefix(wantSHA), prefix(got))
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func prefix(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
