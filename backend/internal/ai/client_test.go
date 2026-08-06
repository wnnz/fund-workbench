package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fundanalysis/backend/internal/domain"
)

func TestClientStreamsSupportedProtocols(t *testing.T) {
	tests := []struct {
		name      string
		protocol  string
		path      string
		response  string
		checkAuth func(*testing.T, http.Header)
		checkBody func(*testing.T, map[string]any)
	}{
		{
			name: "OpenAI Chat Completions", protocol: domain.AIProtocolOpenAIChat, path: "/v1/chat/completions",
			response: "data: {\"choices\":[{\"delta\":{\"content\":\"你\"},\"finish_reason\":null}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"好\"},\"finish_reason\":\"stop\"}]}\n\n",
			checkAuth: func(t *testing.T, header http.Header) {
				if header.Get("Authorization") != "Bearer test-key" {
					t.Fatal("missing bearer auth")
				}
			},
			checkBody: func(t *testing.T, body map[string]any) {
				if body["stream"] != true || body["max_completion_tokens"].(float64) != 128 {
					t.Fatalf("unexpected body: %#v", body)
				}
				if body["reasoning_effort"] != "high" {
					t.Fatalf("reasoning effort missing: %#v", body)
				}
				if _, deprecated := body["max_tokens"]; deprecated {
					t.Fatalf("deprecated max_tokens was sent: %#v", body)
				}
			},
		},
		{
			name: "OpenAI Responses", protocol: domain.AIProtocolOpenAIResponses, path: "/v1/responses",
			response: "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"你\"}\n\nevent: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"好\"}\n\nevent: response.completed\ndata: {\"type\":\"response.completed\"}\n\n",
			checkAuth: func(t *testing.T, header http.Header) {
				if header.Get("Authorization") != "Bearer test-key" {
					t.Fatal("missing bearer auth")
				}
			},
			checkBody: func(t *testing.T, body map[string]any) {
				if body["stream"] != true || body["max_output_tokens"].(float64) != 128 {
					t.Fatalf("unexpected body: %#v", body)
				}
				reasoning, _ := body["reasoning"].(map[string]any)
				if reasoning["effort"] != "high" {
					t.Fatalf("reasoning effort missing: %#v", body)
				}
			},
		},
		{
			name: "Claude Messages", protocol: domain.AIProtocolAnthropic, path: "/v1/messages",
			response: "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"你\"}}\n\nevent: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"好\"}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n",
			checkAuth: func(t *testing.T, header http.Header) {
				if header.Get("x-api-key") != "test-key" || header.Get("anthropic-version") != "2023-06-01" {
					t.Fatal("missing anthropic auth")
				}
			},
			checkBody: func(t *testing.T, body map[string]any) {
				if body["stream"] != true || body["max_tokens"].(float64) != 128 || !strings.Contains(body["system"].(string), "system") {
					t.Fatalf("unexpected body: %#v", body)
				}
				outputConfig, _ := body["output_config"].(map[string]any)
				if outputConfig["effort"] != "high" {
					t.Fatalf("reasoning effort missing: %#v", body)
				}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != test.path {
					t.Errorf("path = %s", r.URL.Path)
				}
				test.checkAuth(t, r.Header)
				bodyBytes, _ := io.ReadAll(r.Body)
				var body map[string]any
				if err := json.Unmarshal(bodyBytes, &body); err != nil {
					t.Error(err)
				}
				test.checkBody(t, body)
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, test.response)
			}))
			defer server.Close()
			provider := domain.AIProvider{Protocol: test.protocol, BaseURL: server.URL, Model: "test-model", ReasoningEffort: "high", MaxOutputTokens: 128}
			var content strings.Builder
			done := false
			err := NewClient().Stream(context.Background(), provider, "test-key", []Message{{Role: "system", Content: "system"}, {Role: "user", Content: "hello"}}, func(event Event) error {
				content.WriteString(event.Delta)
				done = done || event.Type == "done"
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if content.String() != "你好" || !done {
				t.Fatalf("content=%q done=%v", content.String(), done)
			}
		})
	}
}

func TestProviderRequestBodyOmitsEmptyReasoningEffort(t *testing.T) {
	protocols := []string{domain.AIProtocolOpenAIChat, domain.AIProtocolOpenAIResponses, domain.AIProtocolAnthropic}
	for _, protocol := range protocols {
		body, err := providerRequestBody(domain.AIProvider{Protocol: protocol, Model: "test", MaxOutputTokens: 128}, []Message{{Role: "user", Content: "hello"}})
		if err != nil {
			t.Fatal(err)
		}
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		if _, exists := payload["reasoning_effort"]; exists {
			t.Fatalf("empty reasoning effort was sent for %s: %#v", protocol, payload)
		}
		if _, exists := payload["reasoning"]; exists {
			t.Fatalf("empty reasoning config was sent for %s: %#v", protocol, payload)
		}
		if _, exists := payload["output_config"]; exists {
			t.Fatalf("empty output config was sent for %s: %#v", protocol, payload)
		}
	}
}

func TestClientProviderErrorTimeoutAndRedirect(t *testing.T) {
	t.Run("provider error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":{"message":"bad key"}}`)
		}))
		defer server.Close()
		err := NewClient().Stream(context.Background(), domain.AIProvider{Protocol: domain.AIProtocolOpenAIChat, BaseURL: server.URL, Model: "x", MaxOutputTokens: 64}, "bad", []Message{{Role: "user", Content: "x"}}, func(Event) error { return nil })
		var providerErr *ProviderError
		if !errors.As(err, &providerErr) || providerErr.StatusCode != http.StatusUnauthorized || !strings.Contains(err.Error(), "bad key") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(200 * time.Millisecond):
			}
		}))
		defer server.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		err := NewClient().Stream(ctx, domain.AIProvider{Protocol: domain.AIProtocolOpenAIChat, BaseURL: server.URL, Model: "x", MaxOutputTokens: 64}, "key", []Message{{Role: "user", Content: "x"}}, func(Event) error { return nil })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected timeout, got %v", err)
		}
	})
	t.Run("cross host redirect", func(t *testing.T) {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Error("cross-host redirect must not reach target")
			w.WriteHeader(200)
		}))
		defer target.Close()
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
		}))
		defer origin.Close()
		err := NewClient().Stream(context.Background(), domain.AIProvider{Protocol: domain.AIProtocolOpenAIChat, BaseURL: origin.URL, Model: "x", MaxOutputTokens: 64}, "secret", []Message{{Role: "user", Content: "x"}}, func(Event) error { return nil })
		if !errors.Is(err, ErrCrossHostRedirect) {
			t.Fatalf("expected redirect protection, got %v", err)
		}
	})
	t.Run("stream ends before done", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"},\"finish_reason\":null}]}\n\n")
		}))
		defer server.Close()
		err := NewClient().Stream(context.Background(), domain.AIProvider{Protocol: domain.AIProtocolOpenAIChat, BaseURL: server.URL, Model: "x", MaxOutputTokens: 64}, "key", []Message{{Role: "user", Content: "x"}}, func(Event) error { return nil })
		if !errors.Is(err, ErrIncompleteProviderStream) {
			t.Fatalf("expected incomplete stream error, got %v", err)
		}
	})
}

func TestNormalizeBaseURL(t *testing.T) {
	valid, err := NormalizeBaseURL("https://example.com/proxy/")
	if err != nil || valid != "https://example.com/proxy" {
		t.Fatalf("valid=%q err=%v", valid, err)
	}
	for _, value := range []string{"example.com", "ftp://example.com", "https://user@example.com", "https://example.com?q=1", "https://example.com?", "https://example.com/#x", "https://example.com#"} {
		if _, err := NormalizeBaseURL(value); err == nil {
			t.Fatalf("expected invalid URL: %s", value)
		}
	}
}

func TestBoundedReaderRejectsOversizedResponse(t *testing.T) {
	reader := &boundedReader{reader: strings.NewReader(strings.Repeat("x", 9)), remaining: 8}
	content, err := io.ReadAll(reader)
	if !errors.Is(err, ErrProviderResponseTooLarge) || len(content) != 8 {
		t.Fatalf("len=%d err=%v", len(content), err)
	}
}
