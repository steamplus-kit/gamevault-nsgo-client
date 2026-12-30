// Package ai 实现 OpenAI 兼容的对话客户端（流式 SSE + 非流式兜底）与供应商预设。
// API Key 只存本机存储，绝不上传到 GameVault 服务器（请求只发往用户配置的接口）。
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Provider 是供应商预设（与旧移动端 providers.ts 同源）。
type Provider struct {
	Key          string
	Name         string
	APIURL       string
	DefaultModel string
	APIKeyURL    string
	Hint         string
}

// Providers 是设置页展示顺序。
var Providers = []Provider{
	{"deepseek", "DeepSeek", "https://api.deepseek.com/v1/chat/completions", "deepseek-chat", "https://platform.deepseek.com/api_keys", "在 platform.deepseek.com 创建 API Key"},
	{"glm", "智谱 GLM", "https://open.bigmodel.cn/api/paas/v4/chat/completions", "glm-4-flash", "https://open.bigmodel.cn/usercenter/apikeys", "在 open.bigmodel.cn 创建 API Key"},
	{"qwen", "通义千问", "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions", "qwen-plus", "https://dashscope.console.aliyun.com/apiKey", "在 dashscope.console.aliyun.com 创建 API Key"},
	{"moonshot", "Kimi", "https://api.moonshot.cn/v1/chat/completions", "kimi-k2", "https://platform.moonshot.cn/console/api-keys", "在 platform.moonshot.cn 创建 API Key"},
	{"doubao", "豆包", "https://ark.cn-beijing.volces.com/api/v3/chat/completions", "doubao-1-5-pro-32k", "https://console.volcengine.com/ark", "在 console.volcengine.com/ark 创建 API Key"},
	{"openai", "OpenAI", "https://api.openai.com/v1/chat/completions", "gpt-4o-mini", "https://platform.openai.com/api-keys", "在 platform.openai.com 创建 API Key"},
}

// ProviderByKey 返回预设（未知 key 回落 deepseek，不猜）。
func ProviderByKey(key string) Provider {
	for _, p := range Providers {
		if p.Key == key {
			return p
		}
	}
	return Providers[0]
}

// Config 是用户的 AI 配置（持久化在本机）。
type Config struct {
	Provider string
	Model    string
	APIKey   string
	APIURL   string // 可选覆盖完整 chat/completions 地址（自建网关 / 第三方兼容服务）
}

// Endpoint 返回实际请求地址（覆盖优先，其次预设）。
func (c Config) Endpoint() string {
	if u := strings.TrimSpace(c.APIURL); u != "" {
		return u
	}
	return ProviderByKey(c.Provider).APIURL
}

// ModelOrDefault 返回模型名（空则用预设默认）。
func (c Config) ModelOrDefault() string {
	if m := strings.TrimSpace(c.Model); m != "" {
		return m
	}
	return ProviderByKey(c.Provider).DefaultModel
}

// Configured 是否已填 API Key。
func (c Config) Configured() bool { return strings.TrimSpace(c.APIKey) != "" }

// Message 是对话消息。
type Message struct {
	Role    string `json:"role"` // system / user / assistant
	Content string `json:"content"`
}

// APIError 是接口错误（带 HTTP 状态）。
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	if e.Status > 0 {
		return fmt.Sprintf("HTTP %d：%s", e.Status, e.Message)
	}
	return e.Message
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// Chat 发送对话请求。支持 SSE 流式（每段增量回调 onDelta）与非流式 JSON 兜底。
// 返回完整助手回复文本。
func Chat(ctx context.Context, cfg Config, msgs []Message, onDelta func(string)) (string, error) {
	if !cfg.Configured() {
		return "", &APIError{Message: "未配置 API Key"}
	}
	body, err := json.Marshal(chatRequest{Model: cfg.ModelOrDefault(), Messages: msgs, Stream: true})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.Endpoint(), bytes.NewReader(body))
	if err != nil {
		return "", &APIError{Message: "接口地址无效：" + err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))

	client := &http.Client{Timeout: 120 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", &APIError{Message: "请求已取消或超时：" + err.Error()}
		}
		return "", &APIError{Message: "网络请求失败：" + err.Error()}
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		return "", &APIError{Status: res.StatusCode, Message: errorFromBody(raw, res.StatusCode)}
	}

	ctype := strings.ToLower(res.Header.Get("Content-Type"))
	if strings.Contains(ctype, "text/event-stream") {
		return readSSE(res.Body, onDelta)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return "", &APIError{Message: "读取响应失败：" + err.Error()}
	}
	trimmed := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trimmed, []byte("data:")) {
		// 有些网关不带 SSE Content-Type
		return readSSE(bytes.NewReader(raw), onDelta)
	}
	text, err := parseJSONReply(raw)
	if err != nil {
		return "", err
	}
	if onDelta != nil {
		onDelta(text)
	}
	return text, nil
}

func errorFromBody(raw []byte, status int) string {
	var e struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(raw, &e) == nil {
		if len(e.Error) > 0 {
			var obj struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			}
			if json.Unmarshal(e.Error, &obj) == nil && obj.Message != "" {
				return obj.Message
			}
			var s string
			if json.Unmarshal(e.Error, &s) == nil && s != "" {
				return s
			}
		}
		if e.Message != "" {
			return e.Message
		}
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > 200 {
		text = text[:200]
	}
	if text == "" {
		text = "接口返回错误"
	}
	return text
}

func parseJSONReply(raw []byte) (string, error) {
	var doc struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		text := strings.TrimSpace(string(raw))
		if len(text) > 160 {
			text = text[:160]
		}
		return "", &APIError{Message: "接口返回非 JSON：" + text}
	}
	if doc.Error != nil && doc.Error.Message != "" {
		return "", &APIError{Message: doc.Error.Message}
	}
	if len(doc.Choices) == 0 {
		return "", &APIError{Message: "接口响应缺少 choices"}
	}
	return doc.Choices[0].Message.Content, nil
}

func readSSE(r io.Reader, onDelta func(string)) (string, error) {
	var full strings.Builder
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	sawData := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		sawData = true
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" {
			continue
		}
		if payload == "[DONE]" {
			break
		}
		var ev struct {
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			continue // 跳过心跳/注释等非 JSON 行
		}
		if ev.Error != nil && ev.Error.Message != "" {
			return full.String(), &APIError{Message: ev.Error.Message}
		}
		for _, ch := range ev.Choices {
			chunk := ch.Delta.Content
			if chunk == "" {
				chunk = ch.Message.Content
			}
			if chunk == "" {
				continue
			}
			full.WriteString(chunk)
			if onDelta != nil {
				onDelta(chunk)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return full.String(), &APIError{Message: "读取流式响应失败：" + err.Error()}
	}
	if !sawData {
		return "", &APIError{Message: "接口没有返回流式数据"}
	}
	return full.String(), nil
}

// BuildSystemPrompt 生成注入了本机游戏库摘要的系统提示词。
func BuildSystemPrompt(libSummary string) string {
	var b strings.Builder
	b.WriteString("你是 GameVault 游戏珍藏馆内置的 AI 助手。用简洁、诚实的中文回答；不确定的事情不要编造。\n")
	b.WriteString("涉及用户游戏库时，只能依据下面提供的本机快照回答；快照里标为「未知」的字段表示拿不到数据，不要当作 0。\n")
	if strings.TrimSpace(libSummary) != "" {
		b.WriteString("\n【本机游戏库快照】\n")
		b.WriteString(libSummary)
	} else {
		b.WriteString("\n【本机游戏库快照】\n游戏库尚未读取（或 localapi 未连接），无法回答具体库内数据。\n")
	}
	return b.String()
}
