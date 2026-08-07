package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

type contextKey string

const userContextKey contextKey = "user"
const sessionContextKey contextKey = "session"

var registrationUsername = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func (s *Server) registrationStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.store.UserCount(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	settings, err := s.store.GetSystemSettings(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"firstUser": count == 0, "registrationOpen": settings.RegistrationEnabled}, nil)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	settings, err := s.store.GetSystemSettings(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	if !settings.RegistrationEnabled {
		writeError(w, 403, "registration_disabled", "系统当前未开放用户注册")
		return
	}
	var input struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "注册信息无效")
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if !registrationUsername.MatchString(input.Username) {
		writeError(w, 400, "invalid_username", "用户名需为3至32位字母、数字或下划线")
		return
	}
	if len([]rune(input.DisplayName)) < 1 || len([]rune(input.DisplayName)) > 100 {
		writeError(w, 400, "invalid_display_name", "显示名称需为1至100个字符")
		return
	}
	hash, err := security.HashPassword(input.Password)
	if err != nil {
		writeError(w, 400, "weak_password", err.Error())
		return
	}
	user, err := s.store.RegisterUser(r.Context(), input.Username, input.DisplayName, hash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, 409, "user_conflict", "用户名已存在")
			return
		}
		mapStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &user.ID, "user.register", "user", user.ID, map[string]any{"role": user.Role})
	if err = s.startSession(w, r, user); err != nil {
		writeError(w, 500, "session_error", "账号已创建，但无法创建会话，请登录")
		return
	}
	writeJSON(w, 201, user, nil)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "请输入用户名和密码")
		return
	}
	host := requestClientAddress(r)
	key := host + ":" + strings.ToLower(input.Username)
	if !s.limiter.Allow(key) {
		_ = s.store.AddAudit(r.Context(), nil, "auth.login", "user", strings.TrimSpace(input.Username), map[string]any{
			"success": false, "reason": "rate_limited", "ipAddress": host,
		})
		writeError(w, 429, "too_many_attempts", "登录失败次数过多，请15分钟后重试")
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), input.Username)
	if err != nil || !user.Active || !security.VerifyPassword(user.PasswordHash, input.Password) {
		s.limiter.Failure(key)
		var actorID *string
		if user.ID != "" {
			actorID = &user.ID
		}
		_ = s.store.AddAudit(r.Context(), actorID, "auth.login", "user", strings.TrimSpace(input.Username), map[string]any{
			"success": false, "reason": "invalid_credentials", "ipAddress": host,
		})
		writeError(w, 401, "invalid_credentials", "用户名或密码错误")
		return
	}
	s.limiter.Success(key)
	if err = s.startSession(w, r, user.User); err != nil {
		_ = s.store.AddAudit(r.Context(), &user.ID, "auth.login", "user", user.ID, map[string]any{
			"success": false, "reason": "session_error", "ipAddress": host,
		})
		writeError(w, 500, "session_error", "无法创建会话")
		return
	}
	_ = s.store.AddAudit(r.Context(), &user.ID, "auth.login", "user", user.ID, map[string]any{
		"success": true, "ipAddress": host,
	})
	writeJSON(w, 200, user.User, nil)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user domain.User) error {
	token, err := security.RandomToken(32)
	if err != nil {
		return err
	}
	csrf, err := security.RandomToken(24)
	if err != nil {
		return err
	}
	expires := time.Now().Add(s.config.SessionTTL)
	if _, err = s.store.CreateSession(r.Context(), user.ID, security.TokenHash(token), security.TokenHash(csrf), expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: s.config.SessionCookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.config.CookieSecure, Expires: expires})
	http.SetCookie(w, &http.Cookie{Name: "fund_csrf", Value: csrf, Path: "/", HttpOnly: false, SameSite: http.SameSiteLaxMode, Secure: s.config.CookieSecure, Expires: expires})
	return nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, currentUser(r), nil) }
func (s *Server) changeMyPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "密码参数无效")
		return
	}
	current := currentUser(r)
	record, err := s.store.GetUserByUsername(r.Context(), current.Username)
	if err != nil || !security.VerifyPassword(record.PasswordHash, input.CurrentPassword) {
		writeError(w, 400, "invalid_current_password", "当前密码不正确")
		return
	}
	hash, err := security.HashPassword(input.NewPassword)
	if err != nil {
		writeError(w, 400, "weak_password", err.Error())
		return
	}
	if security.VerifyPassword(record.PasswordHash, input.NewPassword) {
		writeError(w, 400, "password_unchanged", "新密码不能与当前密码相同")
		return
	}
	if err = s.store.SetUserPassword(r.Context(), current.ID, hash, currentSession(r).ID); err != nil {
		mapStoreError(w, err)
		return
	}
	_ = s.store.AddAudit(r.Context(), &current.ID, "user.password.change", "user", current.ID, map[string]any{})
	writeJSON(w, 200, map[string]bool{"updated": true}, nil)
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if cookie, err := r.Cookie(s.config.SessionCookieName); err == nil {
		_ = s.store.RevokeSession(r.Context(), security.TokenHash(cookie.Value))
	}
	_ = s.store.AddAudit(r.Context(), &user.ID, "auth.logout", "user", user.ID, map[string]any{
		"success": true, "ipAddress": requestClientAddress(r),
	})
	http.SetCookie(w, &http.Cookie{Name: s.config.SessionCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "fund_csrf", Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, 200, map[string]bool{"loggedOut": true}, nil)
}

func requestClientAddress(r *http.Request) string {
	address := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(address); err == nil {
		return host
	}
	return address
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(s.config.SessionCookieName)
		if err != nil {
			writeError(w, 401, "unauthorized", "请先登录")
			return
		}
		session, user, err := s.store.GetSession(r.Context(), security.TokenHash(cookie.Value))
		if err != nil || !user.Active {
			writeError(w, 401, "unauthorized", "会话已失效，请重新登录")
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey, user)
		ctx = context.WithValue(ctx, sessionContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) verifyCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie("fund_csrf")
		header := r.Header.Get("X-CSRF-Token")
		session := currentSession(r)
		if err != nil || header == "" || session.ID == "" || subtle.ConstantTimeCompare([]byte(security.TokenHash(header)), []byte(session.CSRFHash)) != 1 || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
			writeError(w, 403, "csrf_failed", "请求安全校验失败，请刷新页面后重试")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != "admin" {
			writeError(w, 403, "forbidden", "需要管理员权限")
			return
		}
		next.ServeHTTP(w, r)
	})
}
func currentUser(r *http.Request) domain.User {
	user, _ := r.Context().Value(userContextKey).(domain.User)
	return user
}
func currentSession(r *http.Request) domain.Session {
	session, _ := r.Context().Value(sessionContextKey).(domain.Session)
	return session
}
func mapStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, 404, "not_found", "未找到请求的数据")
		return
	}
	writeError(w, 500, "internal_error", err.Error())
}
