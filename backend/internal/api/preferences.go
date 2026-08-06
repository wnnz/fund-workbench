package api

import (
	"net/http"
	"strings"

	"fundanalysis/backend/internal/domain"
)

func (s *Server) getMyPreferences(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	writeJSON(w, http.StatusOK, map[string]string{"riskProfile": user.RiskProfile}, nil)
}

func (s *Server) updateMyPreferences(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RiskProfile string `json:"riskProfile"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_preferences", "个人设置参数无效")
		return
	}
	input.RiskProfile = strings.TrimSpace(input.RiskProfile)
	if !domain.ValidRiskProfile(input.RiskProfile) {
		writeError(w, http.StatusBadRequest, "invalid_risk_profile", "请选择有效的风险偏好")
		return
	}
	user, err := s.store.UpdateRiskProfile(r.Context(), currentUser(r).ID, input.RiskProfile)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &user.ID, "user.preferences.update", "user", user.ID, map[string]any{"riskProfile": user.RiskProfile})
	writeJSON(w, http.StatusOK, map[string]string{"riskProfile": user.RiskProfile}, nil)
}
