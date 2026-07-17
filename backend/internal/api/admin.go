package api

import (
	"errors"
	"net/http"
	"strings"

	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Server) getSystemSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.store.GetSystemSettings(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, settings, nil)
}
func (s *Server) updateSystemSettings(w http.ResponseWriter, r *http.Request) {
	var input store.SystemSettings
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_settings", "系统参数无效")
		return
	}
	user := currentUser(r)
	if err := s.store.UpdateSystemSettings(r.Context(), user.ID, input); err != nil {
		mapStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &user.ID, "settings.update", "system", "registration", map[string]any{"registrationEnabled": input.RegistrationEnabled})
	writeJSON(w, 200, input, nil)
}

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
		Username    *string `json:"username"`
		DisplayName *string `json:"displayName"`
		Password    *string `json:"password"`
		Active      *bool   `json:"active"`
	}
	if err := decodeJSON(r, &input); err != nil || (input.Active == nil && input.Username == nil && input.DisplayName == nil && input.Password == nil) {
		writeError(w, 400, "invalid_request", "没有需要修改的账号信息")
		return
	}
	id := chi.URLParam(r, "id")
	if input.Active != nil && id == currentUser(r).ID && !*input.Active {
		writeError(w, 400, "self_disable", "不能停用当前管理员账号")
		return
	}
	user, err := s.store.GetUserByID(r.Context(), id)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	if input.Username != nil || input.DisplayName != nil {
		username, displayName := user.Username, user.DisplayName
		if input.Username != nil {
			username = strings.TrimSpace(*input.Username)
		}
		if input.DisplayName != nil {
			displayName = strings.TrimSpace(*input.DisplayName)
		}
		if !registrationUsername.MatchString(username) {
			writeError(w, 400, "invalid_username", "用户名需为3至32位字母、数字或下划线")
			return
		}
		user, err = s.store.UpdateUserProfile(r.Context(), id, username, displayName)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeError(w, 409, "user_conflict", "用户名已存在")
				return
			}
			mapStoreError(w, err)
			return
		}
	}
	if input.Password != nil {
		hash, hashErr := security.HashPassword(*input.Password)
		if hashErr != nil {
			writeError(w, 400, "weak_password", hashErr.Error())
			return
		}
		if err = s.store.SetUserPassword(r.Context(), id, hash, ""); err != nil {
			mapStoreError(w, err)
			return
		}
	}
	if input.Active != nil {
		if err = s.store.SetUserActive(r.Context(), id, *input.Active); err != nil {
			mapStoreError(w, err)
			return
		}
		user.Active = *input.Active
	}
	actor := currentUser(r).ID
	_ = s.store.AddAudit(r.Context(), &actor, "user.update", "user", id, map[string]any{"username": user.Username, "profileChanged": input.Username != nil || input.DisplayName != nil, "passwordReset": input.Password != nil, "active": input.Active})
	if refreshed, refreshErr := s.store.GetUserByID(r.Context(), id); refreshErr == nil {
		user = refreshed
	}
	writeJSON(w, 200, user, nil)
}
func (s *Server) startSync(w http.ResponseWriter, r *http.Request) {
	jobType := strings.ReplaceAll(chi.URLParam(r, "type"), "-", "_")
	allowed := map[string]bool{"sync_universe": true, "sync_rankings": true, "refresh_watchlist": true, "refresh_advice_candidates": true, "refresh_all_funds": true}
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
