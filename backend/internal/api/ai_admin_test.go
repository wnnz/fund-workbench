package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	providerai "fundanalysis/backend/internal/ai"
	"fundanalysis/backend/internal/domain"
)

func TestRunAIProviderProbeUsesEnteredProviderWithoutPersistence(t *testing.T) {
	var received map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" {
			t.Fatalf("unexpected provider path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer entered-key" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode provider request: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"OK\"}\n\nevent: response.completed\ndata: {\"type\":\"response.completed\"}\n\n"))
	}))
	defer upstream.Close()

	server := &Server{aiClient: providerai.NewClient()}
	preview, err := server.runAIProviderProbe(context.Background(), domain.AIProvider{
		Name: "Entered AI", Protocol: domain.AIProtocolOpenAIResponses, BaseURL: upstream.URL,
		Model: "entered-model", ReasoningEffort: "medium", MaxOutputTokens: 1200, Enabled: true,
	}, "entered-key")
	if err != nil {
		t.Fatalf("run probe: %v", err)
	}
	if preview != "OK" {
		t.Fatalf("unexpected preview: %q", preview)
	}
	if received["model"] != "entered-model" || received["max_output_tokens"] != float64(16) {
		t.Fatalf("unexpected provider payload: %#v", received)
	}
	reasoning, _ := received["reasoning"].(map[string]any)
	if reasoning["effort"] != "medium" {
		t.Fatalf("reasoning effort missing from probe: %#v", received)
	}
}

func TestNormalizeAIProviderInputReasoningEffort(t *testing.T) {
	enabled := true
	provider, err := normalizeAIProviderInput(aiProviderInput{Name: "test", Protocol: domain.AIProtocolOpenAIResponses, BaseURL: "https://example.com", Model: "model", ReasoningEffort: " HIGH ", MaxOutputTokens: 128, Enabled: &enabled})
	if err != nil || provider.ReasoningEffort != "high" {
		t.Fatalf("provider=%#v err=%v", provider, err)
	}
	if _, err := normalizeAIProviderInput(aiProviderInput{Name: "test", Protocol: domain.AIProtocolOpenAIResponses, BaseURL: "https://example.com", Model: "model", ReasoningEffort: "high;drop", MaxOutputTokens: 128, Enabled: &enabled}); err == nil {
		t.Fatal("invalid reasoning effort was accepted")
	}
}
