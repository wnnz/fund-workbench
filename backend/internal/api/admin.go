package api

import (
	"net/http"
	"strings"

	"fundanalysis/backend/internal/security"
	"github.com/go-chi/chi/v5"
)

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, users, nil)
}
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
		Role        string `json:"role"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "账号参数无效")
		return
	}
	if input.Role == "" {
		input.Role = "member"
	}
	hash, err := security.HashPassword(input.Password)
	if err != nil {
		writeError(w, 400, "weak_password", err.Error())
		return
	}
	user, err := s.store.CreateUser(r.Context(), input.Username, input.DisplayName, hash, input.Role)
	if err != nil {
		writeError(w, 409, "user_conflict", "用户名已存在或参数无效")
		return
	}
	actor := currentUser(r).ID
	_ = s.store.AddAudit(r.Context(), &actor, "user.create", "user", user.ID, map[string]any{"username": user.Username, "role": user.Role})
	writeJSON(w, 201, user, nil)
}
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Active *bool `json:"active"`
	}
	if err := decodeJSON(r, &input); err != nil || input.Active == nil {
		writeError(w, 400, "invalid_request", "只支持修改账号状态")
		return
	}
	id := chi.URLParam(r, "id")
	if id == currentUser(r).ID && !*input.Active {
		writeError(w, 400, "self_disable", "不能停用当前管理员账号")
		return
	}
	if err := s.store.SetUserActive(r.Context(), id, *input.Active); err != nil {
		mapStoreError(w, err)
		return
	}
	actor := currentUser(r).ID
	_ = s.store.AddAudit(r.Context(), &actor, "user.active", "user", id, map[string]any{"active": *input.Active})
	writeJSON(w, 200, map[string]bool{"updated": true}, nil)
}
func (s *Server) startSync(w http.ResponseWriter, r *http.Request) {
	jobType := strings.ReplaceAll(chi.URLParam(r, "type"), "-", "_")
	allowed := map[string]bool{"sync_universe": true, "sync_rankings": true, "refresh_watchlist": true}
	if !allowed[jobType] {
		writeError(w, 400, "invalid_job", "不支持的同步任务")
		return
	}
	user := currentUser(r)
	job, err := s.jobs.Enqueue(r.Context(), jobType, map[string]any{"manual": true}, &user.ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 202, job, nil)
}
func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.store.GetJob(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, job, nil)
}
func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := s.store.ListJobs(r.Context(), 30)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, jobs, nil)
}
