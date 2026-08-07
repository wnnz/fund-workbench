package api

import (
	"database/sql"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	providerai "fundanalysis/backend/internal/ai"
	"fundanalysis/backend/internal/config"
	"fundanalysis/backend/internal/security"
	"fundanalysis/backend/internal/service"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	config       config.Config
	db           *sql.DB
	store        *store.Store
	funds        *service.FundService
	jobs         *service.JobManager
	limiter      *security.LoginLimiter
	aiKeys       *security.AIKeyCipher
	aiClient     *providerai.Client
	aiGeneration *aiGenerationLimiter
}

func NewServer(cfg config.Config, db *sql.DB, st *store.Store, funds *service.FundService, jobs *service.JobManager) *Server {
	return &Server{
		config: cfg, db: db, store: st, funds: funds, jobs: jobs,
		limiter:      security.NewLoginLimiter(5, 15*time.Minute),
		aiKeys:       security.NewAIKeyCipher(cfg.AIConfigEncryptionKey),
		aiClient:     providerai.NewClient(),
		aiGeneration: newAIGenerationLimiter(),
	}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, s.securityHeaders, s.requestLog)
	r.Get("/api/health", s.health)
	r.Get("/api/auth/registration", s.registrationStatus)
	r.Post("/api/auth/register", s.register)
	r.Post("/api/auth/login", s.login)
	r.Group(func(protected chi.Router) {
		protected.Use(s.authenticate)
		protected.Use(s.verifyCSRF)
		protected.Get("/api/auth/me", s.me)
		protected.Post("/api/auth/logout", s.logout)
		protected.Put("/api/me/password", s.changeMyPassword)
		protected.Get("/api/me/preferences", s.getMyPreferences)
		protected.Put("/api/me/preferences", s.updateMyPreferences)
		protected.Get("/api/ai/status", s.aiStatus)
		protected.Get("/api/ai/conversations", s.listAIConversations)
		protected.Post("/api/ai/conversations", s.createAIConversation)
		protected.Get("/api/ai/conversations/{id}", s.getAIConversation)
		protected.Delete("/api/ai/conversations/{id}", s.deleteAIConversation)
		protected.Post("/api/ai/conversations/{id}/messages", s.sendAIMessage)
		protected.Get("/api/funds", s.listFunds)
		protected.Get("/api/funds/{code}", s.getFund)
		protected.Get("/api/funds/{code}/nav", s.getNav)
		protected.Get("/api/funds/{code}/conditional-analysis", s.getConditionalAnalysis)
		protected.Get("/api/funds/{code}/holdings", s.getHoldings)
		protected.Get("/api/funds/{code}/analysis", s.getAnalysis)
		protected.Post("/api/funds/{code}/refresh", s.refreshFund)
		protected.Get("/api/rankings", s.rankings)
		protected.Get("/api/compare", s.compare)
		protected.Get("/api/compare/holdings", s.holdingsOverlap)
		protected.Get("/api/compare/benchmark", s.benchmarkStats)
		protected.Get("/api/me/watchlist", s.watchlist)
		protected.Put("/api/me/watchlist/{code}", s.setWatchlist)
		protected.Delete("/api/me/watchlist/{code}", s.removeWatchlist)
		protected.Get("/api/me/screens", s.savedScreens)
		protected.Post("/api/me/screens", s.saveScreen)
		protected.Delete("/api/me/screens/{id}", s.deleteScreen)
		protected.Get("/api/me/alerts", s.alertRules)
		protected.Post("/api/me/alerts", s.createAlertRule)
		protected.Delete("/api/me/alerts/{id}", s.deleteAlertRule)
		protected.Get("/api/me/portfolios", s.portfolios)
		protected.Post("/api/me/portfolios", s.createPortfolio)
		protected.Get("/api/me/portfolios/{id}", s.portfolioDetail)
		protected.Delete("/api/me/portfolios/{id}", s.deletePortfolio)
		protected.Post("/api/me/portfolios/{id}/transactions", s.addPortfolioTransaction)
		protected.Get("/api/me/investment-advice", s.investmentAdvice)
		protected.Get("/api/me/reports/watchlist.csv", s.exportWatchlist)
		protected.Get("/api/funds/{code}/insights", s.fundInsights)
		protected.Get("/api/jobs/{id}", s.getJob)
		protected.Group(func(admin chi.Router) {
			admin.Use(requireAdmin)
			admin.Get("/api/admin/logs", s.listAdminLogs)
			admin.Get("/api/admin/users", s.listUsers)
			admin.Post("/api/admin/users", s.createUser)
			admin.Patch("/api/admin/users/{id}", s.updateUser)
			admin.Get("/api/admin/jobs", s.listJobs)
			admin.Post("/api/admin/sync/{type}", s.startSync)
			admin.Get("/api/admin/data-quality", s.dataQuality)
			admin.Get("/api/admin/settings", s.getSystemSettings)
			admin.Put("/api/admin/settings", s.updateSystemSettings)
			admin.Get("/api/admin/ai/providers", s.listAIProviders)
			admin.Post("/api/admin/ai/providers", s.createAIProvider)
			admin.Post("/api/admin/ai/providers/test", s.testAIProviderInput)
			admin.Put("/api/admin/ai/providers/{id}", s.updateAIProvider)
			admin.Delete("/api/admin/ai/providers/{id}", s.deleteAIProvider)
			admin.Post("/api/admin/ai/providers/{id}/default", s.setDefaultAIProvider)
			admin.Post("/api/admin/ai/providers/{id}/test", s.testAIProvider)
			admin.Get("/api/admin/ai/blocked-terms", s.listAIBlockedTerms)
			admin.Put("/api/admin/ai/blocked-terms", s.updateAIBlockedTerms)
			admin.Get("/api/admin/ai/rate-limits", s.getAIRateLimits)
			admin.Put("/api/admin/ai/rate-limits", s.updateAIRateLimits)
		})
	})
	r.Handle("/*", s.staticHandler())
	return r
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := s.db.PingContext(ctx); err != nil {
		writeError(w, 503, "database_unavailable", "数据库不可用")
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "time": time.Now()}, nil)
}
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'")
		next.ServeHTTP(w, r)
	})
}
func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
		}
	})
}

func (s *Server) staticHandler() http.Handler {
	root := s.config.FrontendDist
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		path := filepath.Join(root, cleanPath)
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			if contentType := mime.TypeByExtension(filepath.Ext(path)); contentType != "" {
				w.Header().Set("Content-Type", contentType)
			}
			http.ServeFile(w, r, path)
			return
		}
		index := filepath.Join(root, "index.html")
		if _, err := os.Stat(index); err != nil {
			writeError(w, 404, "frontend_not_built", "前端尚未构建")
			return
		}
		http.ServeFile(w, r, index)
	})
}
