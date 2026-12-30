package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestChannelAndNewer(t *testing.T) {
	if DefaultChannel("0.1.0") != "stable" || DefaultChannel("0.1.0-unstable.1") != "unstable" {
		t.Fatal("default channel rule broken")
	}
	if FeedURL("https://x.test/mobile/", "stable") != "https://x.test/mobile/latest.json" {
		t.Fatal("stable feed url")
	}
	if FeedURL("https://x.test/mobile", "unstable") != "https://x.test/mobile/unstable.json" {
		t.Fatal("unstable feed url")
	}
	if !IsNewer(&Manifest{VersionCode: 2}, 1) || IsNewer(&Manifest{VersionCode: 1}, 1) {
		t.Fatal("versionCode compare broken")
	}
}

func TestFetchAndNotPublished(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mobile/latest.json":
			_, _ = w.Write([]byte(`{"version":"0.2.0","versionCode":2,"notes":"新版本","apk":{"file":"gv.apk","size":3,"sha256":"abc","url":"https://example.com/gv.apk"}}`))
		case "/mobile/unstable.json":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	m, err := Fetch(context.Background(), srv.URL+"/mobile", "stable")
	if err != nil || m.Version != "0.2.0" || m.VersionCode != 2 || m.APK.URL == "" {
		t.Fatalf("Fetch: %+v err=%v", m, err)
	}
	if _, err := Fetch(context.Background(), srv.URL+"/mobile", "unstable"); !errors.Is(err, ErrNotPublished) {
		t.Fatalf("503 should be ErrNotPublished, got %v", err)
	}
	if _, err := Fetch(context.Background(), srv.URL+"/nope", "stable"); !errors.Is(err, ErrNotPublished) {
		t.Fatalf("404 should be ErrNotPublished, got %v", err)
	}
}

func TestDownloadAndVerify(t *testing.T) {
	payload := []byte("fake-apk-bytes")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			_, _ = w.Write([]byte("tampered"))
			return
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	dest := filepath.Join(dir, "gv.apk")
	var progressCalls int
	if err := DownloadAndVerify(context.Background(), srv.URL+"/gv.apk", dest, hexSum, int64(len(payload)), func(l, tot int64) { progressCalls++ }); err != nil {
		t.Fatalf("download: %v", err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != string(payload) || progressCalls == 0 {
		t.Fatalf("downloaded bytes mismatch or no progress (calls=%d)", progressCalls)
	}
	// sha 不匹配：失败且不留文件
	dest2 := filepath.Join(dir, "gv2.apk")
	if err := DownloadAndVerify(context.Background(), srv.URL+"/gv.apk", dest2, "deadbeef", 0, nil); err == nil {
		t.Fatal("sha mismatch must fail")
	}
	if _, err := os.Stat(dest2); !os.IsNotExist(err) {
		t.Fatal("failed download must not leave target file")
	}
	// http 拒绝
	if err := DownloadAndVerify(context.Background(), "http://example.com/a.apk", filepath.Join(dir, "x.apk"), hexSum, 0, nil); err == nil {
		t.Fatal("http url must be refused")
	}
}
