package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
)

const (
	maxProviderResponseBytes = 1 << 20
	maxProviderErrorBytes    = 16 << 10
)

var (
	ErrCrossHostRedirect        = errors.New("AI 供应商拒绝跨主机重定向")
	ErrProviderResponseTooLarge = errors.New("AI 供应商响应超过系统长度限制")
	ErrIncompleteProviderStream = errors.New("AI 供应商流在完成事件前中断")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Event struct {
	Type  string
	Delta string
	Usage *TokenUsage
}

type TokenUsage struct {
	InputTokens  int64
	OutputTokens int64
	TotalTokens  int64
}

type ProviderError struct {
	StatusCode int
	Message    string
}

func (e *ProviderError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("AI 供应商返回 %d：%s", e.StatusCode, e.Message)
	}
	return e.Message
}

type Client struct {
	HTTPClient *http.Client
}

func NewClient() *Client {
	return &Client{HTTPClient: &http.Client{Timeout: 90 * time.Second, CheckRedirect: sameOriginRedirect}}
}

func NormalizeBaseURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	parsed, err := url.Parse(value)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return "", fmt.Errorf("基础 URL 必须是绝对 http/https 地址")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("基础 URL 仅支持 http/https")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || strings.Contains(value, "#") {
		return "", fmt.Errorf("基础 URL 不能包含用户信息、查询参数或片段")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func ProviderEndpoint(baseURL, protocol string) (string, error) {
	baseURL, err := NormalizeBaseURL(baseURL)
	if err != nil {
		return "", err
	}
	path := ""
	switch protocol {
	case domain.AIProtocolOpenAIChat:
		path = "/v1/chat/completions"
	case domain.AIProtocolOpenAIResponses:
		path = "/v1/responses"
	case domain.AIProtocolAnthropic:
		path = "/v1/messages"
	default:
		return "", fmt.Errorf("不支持的 AI 协议")
	}
	return baseURL + path, nil
}

func sameOriginRedirect(req *http.Request, via []*http.Request) error {
	if len(via) == 0 {
		return nil
	}
	original := via[0].URL
	if !strings.EqualFold(req.URL.Scheme, original.Scheme) || !strings.EqualFold(req.URL.Host, original.Host) {
		return ErrCrossHostRedirect
	}
	if len(via) >= 5 {
		return fmt.Errorf("AI 供应商重定向次数过多")
	}
	return nil
}

func (c *Client) Stream(ctx context.Context, provider domain.AIProvider, apiKey string, messages []Message, onEvent func(Event) error) error {
	if c == nil || c.HTTPClient == nil {
		return fmt.Errorf("AI HTTP 客户端未初始化")
	}
	endpoint, err := ProviderEndpoint(provider.BaseURL, provider.Protocol)
	if err != nil {
		return err
	}
	body, err := providerRequestBody(provider, messages)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	switch provider.Protocol {
	case domain.AIProtocolOpenAIChat, domain.AIProtocolOpenAIResponses:
		req.Header.Set("Authorization", "Bearer "+apiKey)
	case domain.AIProtocolAnthropic:
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	response, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, maxProviderErrorBytes))
		return &ProviderError{StatusCode: response.StatusCode, Message: providerErrorMessage(message)}
	}
	doneSeen := false
	err = parseSSE(&boundedReader{reader: response.Body, remaining: maxProviderResponseBytes}, provider.Protocol, func(event Event) error {
		if event.Type == "done" {
			doneSeen = true
		}
		return onEvent(event)
	})
	if err != nil {
		return err
	}
	if !doneSeen {
		return ErrIncompleteProviderStream
	}
	return nil
}

func providerRequestBody(provider domain.AIProvider, messages []Message) ([]byte, error) {
	switch provider.Protocol {
	case domain.AIProtocolOpenAIChat:
		payload := map[string]any{
			"model": provider.Model, "messages": messages, "stream": true, "max_completion_tokens": provider.MaxOutputTokens,
			"stream_options": map[string]bool{"include_usage": true},
		}
		if provider.ReasoningEffort != "" {
			payload["reasoning_effort"] = provider.ReasoningEffort
		}
		return json.Marshal(payload)
	case domain.AIProtocolOpenAIResponses:
		payload := map[string]any{
			"model": provider.Model, "input": messages, "stream": true, "max_output_tokens": provider.MaxOutputTokens,
		}
		if provider.ReasoningEffort != "" {
			payload["reasoning"] = map[string]string{"effort": provider.ReasoningEffort}
		}
		return json.Marshal(payload)
	case domain.AIProtocolAnthropic:
		systemParts := []string{}
		conversation := make([]Message, 0, len(messages))
		for _, message := range messages {
			if message.Role == "system" {
				systemParts = append(systemParts, message.Content)
				continue
			}
			conversation = append(conversation, message)
		}
		payload := map[string]any{
			"model": provider.Model, "system": strings.Join(systemParts, "\n\n"), "messages": conversation,
			"stream": true, "max_tokens": provider.MaxOutputTokens,
		}
		if provider.ReasoningEffort != "" {
			payload["output_config"] = map[string]string{"effort": provider.ReasoningEffort}
		}
		return json.Marshal(payload)
	default:
		return nil, fmt.Errorf("不支持的 AI 协议")
	}
}

type boundedReader struct {
	reader    io.Reader
	remaining int64
}

func (r *boundedReader) Read(buffer []byte) (int, error) {
	if r.remaining <= 0 {
		var probe [1]byte
		count, err := r.reader.Read(probe[:])
		if count > 0 {
			return 0, ErrProviderResponseTooLarge
		}
		return 0, err
	}
	if int64(len(buffer)) > r.remaining {
		buffer = buffer[:r.remaining]
	}
	count, err := r.reader.Read(buffer)
	r.remaining -= int64(count)
	return count, err
}

func parseSSE(reader io.Reader, protocol string, onEvent func(Event) error) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 256<<10)
	eventName := ""
	dataLines := []string{}
	dispatch := func() error {
		if len(dataLines) == 0 {
			eventName = ""
			return nil
		}
		data := strings.Join(dataLines, "\n")
		dataLines = dataLines[:0]
		err := parseProviderEvent(protocol, eventName, data, onEvent)
		eventName = ""
		return err
	}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if err := dispatch(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return dispatch()
}

func parseProviderEvent(protocol, eventName, data string, onEvent func(Event) error) error {
	if data == "[DONE]" {
		return onEvent(Event{Type: "done"})
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(data), &payload); err != nil {
		return fmt.Errorf("AI 供应商返回了无效流事件: %w", err)
	}
	switch protocol {
	case domain.AIProtocolOpenAIChat:
		if usage := parseTokenUsage(payload["usage"], false); usage != nil {
			if err := onEvent(Event{Type: "usage", Usage: usage}); err != nil {
				return err
			}
		}
		choices, _ := payload["choices"].([]any)
		for _, choiceValue := range choices {
			choice, _ := choiceValue.(map[string]any)
			delta, _ := choice["delta"].(map[string]any)
			if text, _ := delta["content"].(string); text != "" {
				if err := onEvent(Event{Type: "delta", Delta: text}); err != nil {
					return err
				}
			}
			if finish, _ := choice["finish_reason"].(string); finish != "" {
				return onEvent(Event{Type: "done"})
			}
		}
	case domain.AIProtocolOpenAIResponses:
		typeName, _ := payload["type"].(string)
		if typeName == "" {
			typeName = eventName
		}
		switch typeName {
		case "response.output_text.delta":
			text, _ := payload["delta"].(string)
			if text != "" {
				return onEvent(Event{Type: "delta", Delta: text})
			}
		case "response.completed", "response.incomplete":
			response, _ := payload["response"].(map[string]any)
			if usage := parseTokenUsage(response["usage"], false); usage != nil {
				if err := onEvent(Event{Type: "usage", Usage: usage}); err != nil {
					return err
				}
			}
			return onEvent(Event{Type: "done"})
		case "error", "response.failed":
			return &ProviderError{Message: nestedErrorMessage(payload)}
		}
	case domain.AIProtocolAnthropic:
		typeName, _ := payload["type"].(string)
		if typeName == "" {
			typeName = eventName
		}
		switch typeName {
		case "message_start":
			message, _ := payload["message"].(map[string]any)
			if usage := parseTokenUsage(message["usage"], true); usage != nil {
				return onEvent(Event{Type: "usage", Usage: usage})
			}
		case "message_delta":
			if usage := parseTokenUsage(payload["usage"], true); usage != nil {
				return onEvent(Event{Type: "usage", Usage: usage})
			}
		case "content_block_delta":
			delta, _ := payload["delta"].(map[string]any)
			if deltaType, _ := delta["type"].(string); deltaType == "text_delta" {
				if text, _ := delta["text"].(string); text != "" {
					return onEvent(Event{Type: "delta", Delta: text})
				}
			}
		case "message_stop":
			return onEvent(Event{Type: "done"})
		case "error":
			return &ProviderError{Message: nestedErrorMessage(payload)}
		}
	}
	return nil
}

func parseTokenUsage(value any, includeAnthropicCacheTokens bool) *TokenUsage {
	payload, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	_, hasInput := payload["input_tokens"]
	_, hasPrompt := payload["prompt_tokens"]
	_, hasOutput := payload["output_tokens"]
	_, hasCompletion := payload["completion_tokens"]
	_, hasTotal := payload["total_tokens"]
	if !hasInput && !hasPrompt && !hasOutput && !hasCompletion && !hasTotal {
		return nil
	}
	usage := &TokenUsage{
		InputTokens:  tokenCount(payload["input_tokens"]),
		OutputTokens: tokenCount(payload["output_tokens"]),
		TotalTokens:  tokenCount(payload["total_tokens"]),
	}
	if !hasInput {
		usage.InputTokens = tokenCount(payload["prompt_tokens"])
	}
	if !hasOutput {
		usage.OutputTokens = tokenCount(payload["completion_tokens"])
	}
	if includeAnthropicCacheTokens {
		usage.InputTokens += tokenCount(payload["cache_creation_input_tokens"])
		usage.InputTokens += tokenCount(payload["cache_read_input_tokens"])
	}
	if !hasTotal {
		usage.TotalTokens = usage.InputTokens + usage.OutputTokens
	}
	return usage
}

func tokenCount(value any) int64 {
	switch typed := value.(type) {
	case float64:
		if typed > 0 {
			return int64(typed)
		}
	case json.Number:
		parsed, _ := typed.Int64()
		if parsed > 0 {
			return parsed
		}
	case int64:
		if typed > 0 {
			return typed
		}
	case int:
		if typed > 0 {
			return int64(typed)
		}
	}
	return 0
}

func providerErrorMessage(body []byte) string {
	var payload map[string]any
	if json.Unmarshal(body, &payload) == nil {
		if message := nestedErrorMessage(payload); message != "" {
			return message
		}
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 500 {
		text = text[:500]
	}
	if text == "" {
		return "供应商未返回错误详情"
	}
	return text
}

func nestedErrorMessage(payload map[string]any) string {
	if message, _ := payload["message"].(string); message != "" {
		return message
	}
	if nested, _ := payload["error"].(map[string]any); nested != nil {
		if message, _ := nested["message"].(string); message != "" {
			return message
		}
	}
	return "AI 供应商返回错误"
}
