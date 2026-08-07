package api

import (
	"testing"

	"fundanalysis/backend/internal/store"
)

func TestValidateAIRateLimitSettings(t *testing.T) {
	valid := []store.AIRateLimitSettings{
		{WindowMinutes: 60, MaxMessages: 30, MaxTokens: 200000},
		{WindowMinutes: 1, MaxMessages: 0, MaxTokens: 0},
		{WindowMinutes: maxAIRateLimitWindowMinutes, MaxMessages: maxAIRateLimitMessages, MaxTokens: maxAIRateLimitTokens},
	}
	for _, item := range valid {
		if err := validateAIRateLimitSettings(item); err != nil {
			t.Fatalf("valid settings rejected: %#v: %v", item, err)
		}
	}
	invalid := []store.AIRateLimitSettings{
		{WindowMinutes: 0, MaxMessages: 1},
		{WindowMinutes: maxAIRateLimitWindowMinutes + 1, MaxMessages: 1},
		{WindowMinutes: 1, MaxMessages: -1},
		{WindowMinutes: 1, MaxTokens: -1},
	}
	for _, item := range invalid {
		if err := validateAIRateLimitSettings(item); err == nil {
			t.Fatalf("invalid settings accepted: %#v", item)
		}
	}
}
