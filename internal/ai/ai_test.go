package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatSSEStreaming(t *testing.T) {
	var gotAuth, gotModel string
	var gotStream bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var req struct {
			Model    string    `json:"model"`
			Stream   bool      `json:"stream"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotModel, gotStream = req.Model, req.Stream
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"，世界\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	cfg := Config{Provider: "custom", Model: "test-model", APIKey: "sk-test", APIURL: srv.URL}
	var deltas []string
	got, err := Chat(context.Background(), cfg, []Message{{Role: "user", Content: "hi"}}, func(s string) { deltas = append(deltas, s) })
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if got != "你好，世界" || len(deltas) != 2 {
		t.Fatalf("got=%q deltas=%v", got, deltas)
	}
	if gotAuth != "Bearer sk-test" || gotModel != "test-model" || !gotStream {
		t.Fatalf("auth=%q model=%q stream=%v", gotAuth, gotModel, gotStream)
	}
}

func TestChatNonStreamAndErrors(t *testing.T) {
	mode := "json"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "json":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[{"message":{"content":"非流式回复"}}]}`)
		case "err":
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":{"message":"Invalid API key"}}`)
		default:
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `not-json`)
		}
	}))
	defer srv.Close()
	cfg := Config{Provider: "deepseek", APIKey: "k", APIURL: srv.URL}
	got, err := Chat(context.Background(), cfg, []Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil || got != "非流式回复" {
		t.Fatalf("json mode: got=%q err=%v", got, err)
	}
	mode = "err"
	_, err = Chat(context.Background(), cfg, nil, nil)
	if apiErr, ok := err.(*APIError); !ok || apiErr.Status != 401 || !strings.Contains(apiErr.Message, "Invalid API key") {
		t.Fatalf("err mode: %#v", err)
	}
	mode = "bad"
	if _, err = Chat(context.Background(), cfg, nil, nil); err == nil {
		t.Fatal("non-JSON reply must fail")
	}
	if _, err = Chat(context.Background(), Config{Provider: "deepseek"}, nil, nil); err == nil {
		t.Fatal("missing key must fail")
	}
}

func TestProvidersAndPrompt(t *testing.T) {
	if ProviderByKey("unknown").Key != "deepseek" {
		t.Fatal("unknown provider must fall back to deepseek")
	}
	if Endpoint := (Config{Provider: "openai"}).Endpoint(); !strings.HasPrefix(Endpoint, "https://api.openai.com/") {
		t.Fatalf("endpoint=%q", Endpoint)
	}
	if m := (Config{Provider: "qwen"}).ModelOrDefault(); m == "" {
		t.Fatal("default model missing")
	}
	p := BuildSystemPrompt("共 3 款游戏")
	if !strings.Contains(p, "共 3 款游戏") || !strings.Contains(p, "不要当作 0") {
		t.Fatalf("prompt=%q", p)
	}
	_ = io.Discard
}
