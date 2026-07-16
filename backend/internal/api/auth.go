package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/store"
)

type contextKey string

const userContextKey contextKey = "user"
const sessionContextKey contextKey = "session"

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "请输入用户名和密码")
		return
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	key := host + ":" + strings.ToLower(input.Username)
	if !s.limiter.Allow(key) {
		writeError(w, 429, "too_many_attempts", "登录失败次数过多，请15分钟后重试")
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), input.Username)
	if err != nil || !user.Active || !security.VerifyPassword(user.PasswordHash, input.Password) {
		s.limiter.Failure(key)
		writeError(w, 401, "invalid_credentials", "用户名或密码错误")
		return
	}
	s.limiter.Success(key)
	token, err := security.RandomToken(32)
	if err != nil {
		writeError(w, 500, "session_error", "无法创建会话")
		return
	}
	csrf, _ := security.RandomToken(24)
	expires := time.Now().Add(s.config.SessionTTL)
	if _, err = s.store.CreateSession(r.Context(), user.ID, security.TokenHash(token), security.TokenHash(csrf), expires); err != nil {
		writeError(w, 500, "session_error", "无法创建会话")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.config.SessionCookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.config.CookieSecure, Expires: expires})
	http.SetCookie(w, &http.Cookie{Name: "fund_csrf", Value: csrf, Path: "/", HttpOnly: false, SameSite: http.SameSiteLaxMode, Secure: s.config.CookieSecure, Expires: expires})
	writeJSON(w, 200, user.User, nil)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, currentUser(r), nil) }
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(s.config.SessionCookieName); err == nil {
		_ = s.store.RevokeSession(r.Context(), security.TokenHash(cookie.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: s.config.SessionCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "fund_csrf", Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, 200, map[string]bool{"loggedOut": true}, nil)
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
