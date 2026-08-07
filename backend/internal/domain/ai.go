package domain

import (
	"encoding/json"
	"time"
)

const (
	RiskCautious   = "cautious"
	RiskSteady     = "steady"
	RiskBalanced   = "balanced"
	RiskGrowth     = "growth"
	RiskAggressive = "aggressive"
)

func ValidRiskProfile(value string) bool {
	switch value {
	case RiskCautious, RiskSteady, RiskBalanced, RiskGrowth, RiskAggressive:
		return true
	default:
		return false
	}
}

const (
	AIProtocolOpenAIChat      = "openai_chat"
	AIProtocolOpenAIResponses = "openai_responses"
	AIProtocolAnthropic       = "anthropic_messages"
)

func ValidAIProtocol(value string) bool {
	switch value {
	case AIProtocolOpenAIChat, AIProtocolOpenAIResponses, AIProtocolAnthropic:
		return true
	default:
		return false
	}
}

type AIProvider struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Protocol        string    `json:"protocol"`
	BaseURL         string    `json:"baseUrl"`
	Model           string    `json:"model"`
	ReasoningEffort string    `json:"reasoningEffort,omitempty"`
	MaxOutputTokens int       `json:"maxOutputTokens"`
	Enabled         bool      `json:"enabled"`
	IsDefault       bool      `json:"isDefault"`
	KeyConfigured   bool      `json:"keyConfigured"`
	KeyHint         string    `json:"keyHint,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type AIProviderSecret struct {
	AIProvider
	EncryptedAPIKey []byte `json:"-"`
}

type AIConversation struct {
	ID            string    `json:"id"`
	UserID        string    `json:"-"`
	ProviderID    *string   `json:"providerId,omitempty"`
	ProviderName  string    `json:"providerName"`
	Protocol      string    `json:"protocol"`
	BaseURL       string    `json:"-"`
	Model         string    `json:"model"`
	PortfolioID   *string   `json:"portfolioId,omitempty"`
	PortfolioName string    `json:"portfolioName,omitempty"`
	RiskProfile   string    `json:"riskProfile"`
	Title         string    `json:"title"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	LastMessageAt time.Time `json:"lastMessageAt"`
}

type AIMessage struct {
	ID                  string          `json:"id"`
	ConversationID      string          `json:"conversationId"`
	SequenceNumber      int64           `json:"sequenceNumber"`
	Role                string          `json:"role"`
	Content             string          `json:"content"`
	TargetSnapshot      json.RawMessage `json:"targetSnapshot,omitempty"`
	Status              string          `json:"status"`
	ProviderName        string          `json:"providerName,omitempty"`
	Model               string          `json:"model,omitempty"`
	ErrorCode           string          `json:"errorCode,omitempty"`
	InputTokens         int64           `json:"inputTokens,omitempty"`
	OutputTokens        int64           `json:"outputTokens,omitempty"`
	TotalTokens         int64           `json:"totalTokens,omitempty"`
	TokenUsageEstimated bool            `json:"tokenUsageEstimated,omitempty"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

type AITokenUsage struct {
	InputTokens  int64 `json:"inputTokens"`
	OutputTokens int64 `json:"outputTokens"`
	TotalTokens  int64 `json:"totalTokens"`
	Estimated    bool  `json:"estimated"`
}
