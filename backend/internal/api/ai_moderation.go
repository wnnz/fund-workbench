package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxAIBlockedTerms     = 1000
	maxAIBlockedTermRunes = 80
	minAIBlockedTermRunes = 2
)

type aiBlockedTermsInput struct {
	Terms []string `json:"terms"`
}

func (s *Server) listAIBlockedTerms(w http.ResponseWriter, r *http.Request) {
	terms, err := s.store.ListAIBlockedTerms(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, aiBlockedTermsResponse(terms), nil)
}

func (s *Server) updateAIBlockedTerms(w http.ResponseWriter, r *http.Request) {
	var input aiBlockedTermsInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_blocked_terms", "屏蔽词列表格式无效")
		return
	}
	terms, err := normalizeAIBlockedTerms(input.Terms)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_blocked_terms", err.Error())
		return
	}
	if err := s.store.ReplaceAIBlockedTerms(r.Context(), terms); err != nil {
		mapStoreError(w, err)
		return
	}
	actor := currentUser(r).ID
	_ = s.store.AddAudit(r.Context(), &actor, "ai.blocked_terms.update", "ai_blocked_terms", "", map[string]any{"count": len(terms)})
	writeJSON(w, http.StatusOK, aiBlockedTermsResponse(terms), nil)
}

func aiBlockedTermsResponse(terms []string) map[string]any {
	return map[string]any{
		"terms":         terms,
		"maxTerms":      maxAIBlockedTerms,
		"maxTermLength": maxAIBlockedTermRunes,
		"minTermLength": minAIBlockedTermRunes,
	}
}

func normalizeAIBlockedTerms(input []string) ([]string, error) {
	if len(input) > maxAIBlockedTerms {
		return nil, fmt.Errorf("屏蔽词最多可设置 %d 项", maxAIBlockedTerms)
	}
	result := make([]string, 0, len(input))
	seen := make(map[string]struct{}, len(input))
	for _, value := range input {
		term := strings.TrimSpace(value)
		if utf8.RuneCountInString(term) > maxAIBlockedTermRunes {
			return nil, errors.New("每个屏蔽词不能超过 80 个字符")
		}
		normalized := normalizeAIBlockedText(term)
		if utf8.RuneCountInString(normalized) < minAIBlockedTermRunes {
			return nil, errors.New("每个屏蔽词至少需要 2 个有效文字或数字")
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, term)
	}
	return result, nil
}

func normalizeAIBlockedText(value string) string {
	var normalized strings.Builder
	for _, char := range value {
		if char >= '\uFF01' && char <= '\uFF5E' {
			char -= 0xFEE0
		}
		char = unicode.ToLower(char)
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			normalized.WriteRune(char)
		}
	}
	return normalized.String()
}

func matchedAIBlockedTerm(content string, terms []string) bool {
	normalizedContent := normalizeAIBlockedText(content)
	for _, term := range terms {
		normalizedTerm := normalizeAIBlockedText(term)
		if normalizedTerm != "" && strings.Contains(normalizedContent, normalizedTerm) {
			return true
		}
	}
	return false
}
