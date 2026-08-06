package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	providerai "fundanalysis/backend/internal/ai"
	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type aiProviderInput struct {
	Name            string `json:"name"`
	Protocol        string `json:"protocol"`
	BaseURL         string `json:"baseUrl"`
	Model           string `json:"model"`
	APIKey          string `json:"apiKey"`
	ReasoningEffort string `json:"reasoningEffort"`
	MaxOutputTokens int    `json:"maxOutputTokens"`
	Enabled         *bool  `json:"enabled"`
}

func (s *Server) listAIProviders(w http.ResponseWriter, r *http.Request) {
	providers, err := s.store.ListAIProviders(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers": providers, "encryptionAvailable": s.aiKeys.Available(),
	}, nil)
}

func (s *Server) createAIProvider(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	var input aiProviderInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", "AI 配置参数无效")
		return
	}
	provider, err := normalizeAIProviderInput(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", err.Error())
		return
	}
	key := strings.TrimSpace(input.APIKey)
	if key == "" {
		writeError(w, http.StatusBadRequest, "api_key_required", "新建 AI 配置时必须填写 API Key")
		return
	}
	encrypted, err := s.aiKeys.Encrypt(key)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_encryption_unavailable", err.Error())
		return
	}
	actor := currentUser(r).ID
	created, err := s.store.CreateAIProvider(r.Context(), actor, provider, encrypted, keyHint(key))
	if err != nil {
		mapAIProviderStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.create", "ai_provider", created.ID, map[string]any{"name": created.Name, "protocol": created.Protocol, "model": created.Model, "reasoningEffort": created.ReasoningEffort, "enabled": created.Enabled, "isDefault": created.IsDefault})
	writeJSON(w, http.StatusCreated, created, nil)
}

func (s *Server) updateAIProvider(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	var input aiProviderInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", "AI 配置参数无效")
		return
	}
	provider, err := normalizeAIProviderInput(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", err.Error())
		return
	}
	key := strings.TrimSpace(input.APIKey)
	var encrypted []byte
	if key != "" {
		encrypted, err = s.aiKeys.Encrypt(key)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "ai_encryption_unavailable", err.Error())
			return
		}
	}
	actor := currentUser(r).ID
	updated, err := s.store.UpdateAIProvider(r.Context(), actor, chi.URLParam(r, "id"), provider, encrypted, keyHint(key), key != "")
	if err != nil {
		mapAIProviderStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.update", "ai_provider", updated.ID, map[string]any{"name": updated.Name, "protocol": updated.Protocol, "model": updated.Model, "reasoningEffort": updated.ReasoningEffort, "enabled": updated.Enabled, "keyChanged": key != ""})
	writeJSON(w, http.StatusOK, updated, nil)
}

func (s *Server) deleteAIProvider(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteAIProvider(r.Context(), id); err != nil {
		mapAIProviderStoreError(w, err)
		return
	}
	actor := currentUser(r).ID
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.delete", "ai_provider", id, map[string]any{})
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func (s *Server) setDefaultAIProvider(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	actor := currentUser(r).ID
	provider, err := s.store.SetDefaultAIProvider(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		mapAIProviderStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.default", "ai_provider", provider.ID, map[string]any{"name": provider.Name})
	writeJSON(w, http.StatusOK, provider, nil)
}

func (s *Server) testAIProvider(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	provider, err := s.store.GetAIProviderSecret(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		mapAIProviderStoreError(w, err)
		return
	}
	if !provider.KeyConfigured {
		writeError(w, http.StatusBadRequest, "api_key_missing", "该配置尚未保存 API Key")
		return
	}
	key, err := s.aiKeys.Decrypt(provider.EncryptedAPIKey)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_key_decryption_failed", "无法解密 API Key，请检查 AI_CONFIG_ENCRYPTION_KEY")
		return
	}
	preview, err := s.runAIProviderProbe(r.Context(), provider.AIProvider, key)
	actor := currentUser(r).ID
	if err != nil {
		_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.test", "ai_provider", provider.ID, map[string]any{"success": false})
		writeError(w, http.StatusBadGateway, "ai_provider_test_failed", safeProviderError(err))
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.test", "ai_provider", provider.ID, map[string]any{"success": true})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "连接测试成功（供应商可能产生少量费用）", "responsePreview": preview}, nil)
}

func (s *Server) testAIProviderInput(w http.ResponseWriter, r *http.Request) {
	if !s.requireAIEncryption(w) {
		return
	}
	var input aiProviderInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", "AI 配置参数无效")
		return
	}
	provider, err := normalizeAIProviderInput(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_provider", err.Error())
		return
	}
	key := strings.TrimSpace(input.APIKey)
	if key == "" {
		writeError(w, http.StatusBadRequest, "api_key_required", "测试新配置时必须填写 API Key")
		return
	}
	preview, err := s.runAIProviderProbe(r.Context(), provider, key)
	actor := currentUser(r).ID
	if err != nil {
		_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.test_input", "ai_provider", "", map[string]any{"success": false, "name": provider.Name, "protocol": provider.Protocol, "model": provider.Model})
		writeError(w, http.StatusBadGateway, "ai_provider_test_failed", safeProviderError(err))
		return
	}
	_ = s.store.AddAudit(r.Context(), &actor, "ai.provider.test_input", "ai_provider", "", map[string]any{"success": true, "name": provider.Name, "protocol": provider.Protocol, "model": provider.Model})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "连接测试成功，配置尚未保存", "responsePreview": preview}, nil)
}

func (s *Server) runAIProviderProbe(parent context.Context, provider domain.AIProvider, key string) (string, error) {
	provider.MaxOutputTokens = 16
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	var content strings.Builder
	err := s.aiClient.Stream(ctx, provider, key, []providerai.Message{
		{Role: "system", Content: "This is a connection test. Reply with OK only."},
		{Role: "user", Content: "OK"},
	}, func(event providerai.Event) error {
		if event.Type == "delta" && content.Len() < 200 {
			content.WriteString(event.Delta)
		}
		return nil
	})
	return strings.TrimSpace(content.String()), err
}

func (s *Server) aiStatus(w http.ResponseWriter, r *http.Request) {
	if !s.aiKeys.Available() {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "reason": "管理员尚未配置 AI 加密密钥"}, nil)
		return
	}
	provider, err := s.store.GetDefaultAIProviderSecret(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "reason": "管理员尚未启用默认 AI"}, nil)
		return
	}
	if err != nil {
		mapStoreError(w, err)
		return
	}
	if !provider.KeyConfigured {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "reason": "默认 AI 尚未配置 API Key", "providerName": provider.Name, "model": provider.Model}, nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"available": true, "providerName": provider.Name, "model": provider.Model, "protocol": provider.Protocol}, nil)
}

func normalizeAIProviderInput(input aiProviderInput) (domain.AIProvider, error) {
	name := strings.TrimSpace(input.Name)
	model := strings.TrimSpace(input.Model)
	reasoningEffort := strings.ToLower(strings.TrimSpace(input.ReasoningEffort))
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 {
		return domain.AIProvider{}, errors.New("名称需为 1 至 100 个字符")
	}
	if utf8.RuneCountInString(model) < 1 || utf8.RuneCountInString(model) > 120 {
		return domain.AIProvider{}, errors.New("模型名称需为 1 至 120 个字符")
	}
	if !domain.ValidAIProtocol(input.Protocol) {
		return domain.AIProvider{}, errors.New("请选择有效的 API 协议")
	}
	if len(reasoningEffort) > 32 {
		return domain.AIProvider{}, errors.New("思考深度不能超过 32 个字符")
	}
	for _, char := range reasoningEffort {
		if (char < '0' || char > '9') && (char < 'a' || char > 'z') && char != '-' && char != '_' && char != '.' {
			return domain.AIProvider{}, errors.New("思考深度只能包含小写字母、数字、点、横线或下划线")
		}
	}
	baseURL, err := providerai.NormalizeBaseURL(input.BaseURL)
	if err != nil {
		return domain.AIProvider{}, err
	}
	maxTokens := input.MaxOutputTokens
	if maxTokens == 0 {
		maxTokens = 1200
	}
	if maxTokens < 64 || maxTokens > 8192 {
		return domain.AIProvider{}, errors.New("最大输出 Token 必须在 64 至 8192 之间")
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	return domain.AIProvider{Name: name, Protocol: input.Protocol, BaseURL: baseURL, Model: model, ReasoningEffort: reasoningEffort, MaxOutputTokens: maxTokens, Enabled: enabled}, nil
}

func (s *Server) requireAIEncryption(w http.ResponseWriter) bool {
	if s.aiKeys.Available() {
		return true
	}
	writeError(w, http.StatusServiceUnavailable, "ai_encryption_unavailable", "AI_CONFIG_ENCRYPTION_KEY 未配置或无效，AI 配置写入暂不可用")
	return false
}

func keyHint(key string) string {
	if key == "" {
		return ""
	}
	runes := []rune(key)
	if len(runes) > 4 {
		runes = runes[len(runes)-4:]
	}
	return "••••" + string(runes)
}

func safeProviderError(err error) string {
	if errors.Is(err, security.ErrAIEncryptionUnavailable) {
		return "AI 加密密钥不可用"
	}
	message := strings.TrimSpace(err.Error())
	if len([]rune(message)) > 500 {
		message = string([]rune(message)[:500])
	}
	return message
}

func mapAIProviderStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "未找到 AI 配置")
	case errors.Is(err, store.ErrDefaultProviderProtected):
		writeError(w, http.StatusConflict, "default_provider_protected", "默认 AI 不能直接停用或删除，请先设置其他默认项")
	case errors.Is(err, store.ErrProviderDisabled):
		writeError(w, http.StatusConflict, "provider_disabled", "停用的 AI 不能设为默认")
	default:
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "provider_conflict", "AI 名称已存在或默认配置发生冲突")
			return
		}
		mapStoreError(w, err)
	}
}
