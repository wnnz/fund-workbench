package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
)

func (s *Server) listFunds(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	filter := store.FundFilter{Query: r.URL.Query().Get("query"), Category: r.URL.Query().Get("category"), WatchlistOnly: r.URL.Query().Get("watchlist") == "true", Manager: r.URL.Query().Get("manager"), Company: r.URL.Query().Get("company"), Sort: r.URL.Query().Get("sort"), Page: page, PageSize: pageSize}
	filter.MinReturn1Y = queryFloat(r, "minReturn1y")
	filter.MaxDrawdown = queryFloat(r, "maxDrawdown")
	filter.MinSharpe = queryFloat(r, "minSharpe")
	filter.MinScore = queryFloat(r, "minScore")
	filter.MinSize = queryFloat(r, "minSize")
	filter.MaxSize = queryFloat(r, "maxSize")
	if value, err := strconv.Atoi(r.URL.Query().Get("minAgeYears")); err == nil && value > 0 {
		filter.MinAgeYears = &value
	}
	result, err := s.store.SearchFunds(r.Context(), currentUser(r).ID, filter)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, result, &meta{Source: "cached", Coverage: "universe"})
}

func queryFloat(r *http.Request, key string) *float64 {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}
	return &parsed
}
func (s *Server) rankings(w http.ResponseWriter, r *http.Request) {
	page, err := s.store.SearchFunds(r.Context(), currentUser(r).ID, store.FundFilter{Category: r.URL.Query().Get("category"), Page: 1, PageSize: 100})
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, page, &meta{Source: "cached", Coverage: "ranking"})
}
func (s *Server) getFund(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, fund, &meta{Source: fund.Source, DataAsOf: formatTime(fund.DataAsOf), Freshness: freshness(fund.DataAsOf), Coverage: "profile"})
}
func (s *Server) getNav(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	var from *time.Time
	if value := r.URL.Query().Get("from"); value != "" {
		if parsed, parseErr := time.Parse("2006-01-02", value); parseErr == nil {
			from = &parsed
		}
	}
	points, err := s.store.GetNav(r.Context(), fund.ID, from)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	points = analytics.WithDrawdown(points)
	var asOf *time.Time
	if len(points) > 0 {
		asOf = &points[len(points)-1].Date
	}
	writeJSON(w, 200, points, &meta{Source: fund.Source, DataAsOf: formatTime(asOf), Freshness: freshness(asOf), Coverage: "history"})
}
func (s *Server) getConditionalAnalysis(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	points, err := s.store.GetNav(r.Context(), fund.ID, nil)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	result := analytics.CalculateConditionalAnalysis(points)
	result.BenchmarkName = fund.Benchmark
	if strings.TrimSpace(fund.Benchmark) != "" {
		result.BenchmarkHistoryStatus = "unavailable"
	}
	var asOf *time.Time
	if len(points) > 0 {
		asOf = &points[len(points)-1].Date
	}
	writeJSON(w, 200, result, &meta{Source: fund.Source, DataAsOf: formatTime(asOf), Freshness: freshness(asOf), Coverage: "conditional_history"})
}
func (s *Server) getHoldings(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	holdings, err := s.store.GetHoldings(r.Context(), fund.ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	industries, _ := s.store.GetIndustries(r.Context(), fund.ID)
	writeJSON(w, 200, map[string]any{"holdings": holdings, "industries": industries}, &meta{Source: fund.Source, Coverage: "disclosed_holdings"})
}
func (s *Server) getAnalysis(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	analysis, analysisErr := s.store.GetLatestAnalysis(r.Context(), fund.ID)
	model, modelErr := s.store.GetLatestModel(r.Context(), fund.ID)
	if analysisErr != nil && modelErr != nil {
		writeJSON(w, 200, map[string]any{"status": "not_analyzed"}, &meta{Source: fund.Source, Coverage: "none", ModelStatus: "not_analyzed"})
		return
	}
	if points, navErr := s.store.GetNav(r.Context(), fund.ID, nil); navErr == nil && len(points) > 1 {
		analysis.Metrics = analytics.CalculateMetrics(points)
	}
	writeJSON(w, 200, map[string]any{"analysis": analysis, "model": model}, &meta{Source: analysis.Source, DataAsOf: analysis.AsOf.Format("2006-01-02"), Freshness: freshness(&analysis.AsOf), Coverage: analysis.Coverage, ModelStatus: model.Status})
}
func (s *Server) refreshFund(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	job, err := s.jobs.Enqueue(r.Context(), "refresh_fund", map[string]any{"code": chi.URLParam(r, "code")}, &user.ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 202, job, nil)
}
func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	codes := strings.Split(r.URL.Query().Get("codes"), ",")
	if len(codes) < 2 || len(codes) > 4 {
		writeError(w, 400, "invalid_codes", "请选择2至4只基金")
		return
	}
	items := make([]map[string]any, 0, len(codes))
	for _, code := range codes {
		fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, strings.TrimSpace(code))
		if err != nil {
			continue
		}
		points, _ := s.store.GetNav(r.Context(), fund.ID, nil)
		analysis, _ := s.store.GetLatestAnalysis(r.Context(), fund.ID)
		items = append(items, map[string]any{"fund": fund, "nav": points, "analysis": analysis})
	}
	writeJSON(w, 200, items, &meta{Source: "cached", Coverage: "comparison"})
}
func (s *Server) benchmarkStats(w http.ResponseWriter, r *http.Request) {
	codes := cleanCodes(r.URL.Query().Get("codes"))
	benchmarkCode := strings.TrimSpace(r.URL.Query().Get("benchmark"))
	if len(codes) < 1 || benchmarkCode == "" {
		writeError(w, 400, "invalid_codes", "请选择比较基金和基准")
		return
	}
	benchmark, err := s.store.GetFund(r.Context(), currentUser(r).ID, benchmarkCode)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	benchmarkPoints, _ := s.store.GetNav(r.Context(), benchmark.ID, nil)
	result := map[string]analytics.BenchmarkStats{}
	for _, code := range codes {
		fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, code)
		if err != nil {
			continue
		}
		points, _ := s.store.GetNav(r.Context(), fund.ID, nil)
		result[code] = analytics.CompareBenchmark(points, benchmarkPoints)
	}
	writeJSON(w, 200, result, &meta{Source: "cached", Coverage: "benchmark_analysis"})
}
func formatTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}
