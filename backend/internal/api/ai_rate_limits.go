package api

import (
	"fmt"
	"net/http"
	"time"

	"fundanalysis/backend/internal/store"
)

const (
	maxAIRateLimitWindowMinutes = 10080
	maxAIRateLimitMessages      = 10000
	maxAIRateLimitTokens        = int64(1000000000)
)

func (s *Server) getAIRateLimits(w http.ResponseWriter, r *http.Request) {
	settings, err := s.store.GetAIRateLimitSettings(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, settings, nil)
}

func (s *Server) updateAIRateLimits(w http.ResponseWriter, r *http.Request) {
	var input store.AIRateLimitSettings
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_rate_limits", "AI 限流参数无效")
		return
	}
	if err := validateAIRateLimitSettings(input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_rate_limits", err.Error())
		return
	}
	actor := currentUser(r).ID
	if err := s.store.UpdateAIRateLimitSettings(r.Context(), actor, input); err != nil {
		mapStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.rate_limits.update", "system", "ai_rate_limits", map[string]any{
		"windowMinutes": input.WindowMinutes, "maxMessages": input.MaxMessages, "maxTokens": input.MaxTokens,
	})
	writeJSON(w, http.StatusOK, input, nil)
}

func validateAIRateLimitSettings(settings store.AIRateLimitSettings) error {
	if settings.WindowMinutes < 1 || settings.WindowMinutes > maxAIRateLimitWindowMinutes {
		return fmt.Errorf("统计窗口必须在 1 至 %d 分钟之间", maxAIRateLimitWindowMinutes)
	}
	if settings.MaxMessages < 0 || settings.MaxMessages > maxAIRateLimitMessages {
		return fmt.Errorf("消息上限必须在 0 至 %d 之间", maxAIRateLimitMessages)
	}
	if settings.MaxTokens < 0 || settings.MaxTokens > maxAIRateLimitTokens {
		return fmt.Errorf("Token 上限必须在 0 至 %d 之间", maxAIRateLimitTokens)
	}
	return nil
}

func (s *Server) allowAIUsage(w http.ResponseWriter, r *http.Request, userID string, now time.Time) bool {
	settings, err := s.store.GetAIRateLimitSettings(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return false
	}
	usage, err := s.store.GetAIRateLimitUsage(r.Context(), userID, now.Add(-time.Duration(settings.WindowMinutes)*time.Minute))
	if err != nil {
		mapStoreError(w, err)
		return false
	}
	if settings.MaxMessages > 0 && usage.MessageCount >= int64(settings.MaxMessages) {
		writeError(w, http.StatusTooManyRequests, "ai_message_limit_exceeded",
			fmt.Sprintf("最近 %d 分钟已发送 %d 条 AI 消息，达到管理员设置的 %d 条上限", settings.WindowMinutes, usage.MessageCount, settings.MaxMessages))
		return false
	}
	if settings.MaxTokens > 0 && usage.TotalTokens >= settings.MaxTokens {
		writeError(w, http.StatusTooManyRequests, "ai_token_limit_exceeded",
			fmt.Sprintf("最近 %d 分钟已消耗 %d Token，达到管理员设置的 %d Token 上限", settings.WindowMinutes, usage.TotalTokens, settings.MaxTokens))
		return false
	}
	return true
}
