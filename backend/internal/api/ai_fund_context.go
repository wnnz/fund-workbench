package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/store"
)

const (
	maxAIFundContextBytes = 112 << 10
	maxAIFundNAVPoints    = 360
	recentAIFundNAVPoints = 120
)

type aiFundNAVContext struct {
	TotalRecords int               `json:"totalRecords"`
	FirstDate    string            `json:"firstDate,omitempty"`
	LastDate     string            `json:"lastDate,omitempty"`
	Sampling     string            `json:"sampling"`
	Points       []domain.NavPoint `json:"points"`
}

type aiFundDatabaseContext struct {
	GeneratedAt         time.Time                      `json:"generatedAt"`
	FundCode            string                         `json:"fundCode"`
	Fund                *domain.Fund                   `json:"fund,omitempty"`
	LatestAnalysis      *domain.AnalysisSnapshot       `json:"latestAnalysis,omitempty"`
	FullHistoryMetrics  *domain.Metrics                `json:"fullHistoryMetrics,omitempty"`
	DecisionSupport     *aiFundDecisionSupport         `json:"decisionSupport,omitempty"`
	ConditionalAnalysis *analytics.ConditionalAnalysis `json:"conditionalAnalysis,omitempty"`
	NAV                 aiFundNAVContext               `json:"nav"`
	Holdings            []domain.Holding               `json:"holdings"`
	Industries          []domain.IndustryAllocation    `json:"industries"`
	HoldingChanges      map[string]any                 `json:"holdingChanges,omitempty"`
	ModelHistory        []domain.ModelResult           `json:"modelHistory"`
	AlertRules          []domain.AlertRule             `json:"alertRules"`
	DataStatus          map[string]string              `json:"dataStatus"`
	ContextTruncated    bool                           `json:"contextTruncated"`
}

type aiFundDecisionSupport struct {
	MethodVersion     string               `json:"methodVersion"`
	ProductAssessment analytics.FundAdvice `json:"productAssessment"`
	RiskPolicy        analytics.RiskPolicy `json:"riskPolicy"`
}

func (s *Server) buildAIFundDatabaseContext(ctx context.Context, userID, riskProfile string, page *aiExplainContext) string {
	code := fundCodeFromAIContext(page)
	if code == "" {
		return ""
	}
	payload := aiFundDatabaseContext{
		GeneratedAt:  time.Now().UTC(),
		FundCode:     code,
		Holdings:     []domain.Holding{},
		Industries:   []domain.IndustryAllocation{},
		ModelHistory: []domain.ModelResult{},
		AlertRules:   []domain.AlertRule{},
		DataStatus:   map[string]string{},
		NAV:          aiFundNAVContext{Sampling: "unavailable", Points: []domain.NavPoint{}},
	}

	fund, err := s.store.GetFund(ctx, userID, code)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			payload.DataStatus["fund"] = "not_found"
		} else {
			payload.DataStatus["fund"] = "read_failed"
		}
		return boundedAIFundDatabaseContext(payload)
	}
	payload.DataStatus["fund"] = "available"
	if fund.Analysis != nil {
		analysis := *fund.Analysis
		payload.LatestAnalysis = &analysis
		fund.Analysis = nil
	}
	payload.Fund = &fund

	points, navErr := s.store.GetNav(ctx, fund.ID, nil)
	if navErr == nil {
		payload.NAV = buildAIFundNAVContext(points)
		payload.DataStatus["nav"] = "available"
		if len(points) > 1 {
			metrics := analytics.CalculateMetrics(points)
			payload.FullHistoryMetrics = &metrics
			conditional := analytics.CalculateConditionalAnalysis(points)
			conditional.BenchmarkName = fund.Benchmark
			if strings.TrimSpace(fund.Benchmark) != "" {
				conditional.BenchmarkHistoryStatus = "unavailable"
			}
			payload.ConditionalAnalysis = &conditional
			if payload.LatestAnalysis != nil {
				payload.LatestAnalysis.Metrics = metrics
			}
		}
	} else {
		payload.DataStatus["nav"] = "read_failed"
	}

	if holdings, holdingsErr := s.store.GetHoldings(ctx, fund.ID); holdingsErr == nil {
		payload.Holdings = holdings
		payload.DataStatus["holdings"] = "available"
	} else {
		payload.DataStatus["holdings"] = "read_failed"
	}
	if industries, industriesErr := s.store.GetIndustries(ctx, fund.ID); industriesErr == nil {
		payload.Industries = industries
		payload.DataStatus["industries"] = "available"
	} else {
		payload.DataStatus["industries"] = "read_failed"
	}
	if changes, changesErr := s.store.HoldingsChanges(ctx, fund.ID); changesErr == nil {
		payload.HoldingChanges = changes
		payload.DataStatus["holdingChanges"] = "available"
	} else {
		payload.DataStatus["holdingChanges"] = "read_failed"
	}
	if models, modelsErr := s.store.ModelHistory(ctx, fund.ID, 100); modelsErr == nil {
		payload.ModelHistory = models
		payload.DataStatus["modelHistory"] = "available"
	} else {
		payload.DataStatus["modelHistory"] = "read_failed"
	}
	if alerts, alertsErr := s.store.ListAlertRules(ctx, userID); alertsErr == nil {
		for _, alert := range alerts {
			if alert.FundCode == code {
				payload.AlertRules = append(payload.AlertRules, alert)
			}
		}
		payload.DataStatus["alertRules"] = "available"
	} else {
		payload.DataStatus["alertRules"] = "read_failed"
	}
	decisionFund := fund
	if payload.LatestAnalysis != nil {
		analysis := *payload.LatestAnalysis
		decisionFund.Analysis = &analysis
	} else if payload.FullHistoryMetrics != nil {
		asOf := payload.GeneratedAt
		if parsed, parseErr := time.Parse("2006-01-02", payload.FullHistoryMetrics.LastDate); parseErr == nil {
			asOf = parsed
		}
		decisionFund.Analysis = &domain.AnalysisSnapshot{AsOf: asOf, Metrics: *payload.FullHistoryMetrics, Coverage: "full_nav_history", Source: fund.Source}
	}
	decisionSupport := buildAIFundDecisionSupport(decisionFund, riskProfile, payload.GeneratedAt)
	payload.DecisionSupport = &decisionSupport
	return boundedAIFundDatabaseContext(payload)
}

func buildAIFundDecisionSupport(fund domain.Fund, riskProfile string, now time.Time) aiFundDecisionSupport {
	if !domain.ValidRiskProfile(riskProfile) {
		riskProfile = domain.RiskBalanced
	}
	return aiFundDecisionSupport{
		MethodVersion:     analytics.AdviceMethodVersion,
		ProductAssessment: analytics.EvaluateFund(fund, nil, now),
		RiskPolicy:        analytics.PolicyForRiskProfile(riskProfile),
	}
}

func fundCodeFromAIContext(value *aiExplainContext) string {
	if value == nil {
		return ""
	}
	parsed, err := url.Parse(strings.TrimSpace(value.Route))
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) != 2 || parts[0] != "funds" || len(parts[1]) == 0 || len(parts[1]) > 12 || parts[1] == "." || parts[1] == ".." {
		return ""
	}
	for _, char := range parts[1] {
		if (char < '0' || char > '9') && (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && char != '-' && char != '_' && char != '.' {
			return ""
		}
	}
	return parts[1]
}

func buildAIFundNAVContext(points []domain.NavPoint) aiFundNAVContext {
	ordered := analytics.WithDrawdown(points)
	result := aiFundNAVContext{TotalRecords: len(ordered), Sampling: "all_records", Points: ordered}
	if len(ordered) == 0 {
		return result
	}
	result.FirstDate = ordered[0].Date.Format("2006-01-02")
	result.LastDate = ordered[len(ordered)-1].Date.Format("2006-01-02")
	if len(ordered) <= maxAIFundNAVPoints {
		return result
	}

	recentStart := len(ordered) - recentAIFundNAVPoints
	monthEnds := make([]domain.NavPoint, 0, recentStart/20+1)
	for index := 0; index < recentStart; index++ {
		if index+1 == recentStart || ordered[index].Date.Year() != ordered[index+1].Date.Year() || ordered[index].Date.Month() != ordered[index+1].Date.Month() {
			monthEnds = append(monthEnds, ordered[index])
		}
	}
	monthEnds = evenlySampleNAV(monthEnds, maxAIFundNAVPoints-recentAIFundNAVPoints)
	result.Points = append(monthEnds, ordered[recentStart:]...)
	result.Sampling = "month_end_across_earlier_history_plus_latest_120_daily_records"
	return result
}

func evenlySampleNAV(points []domain.NavPoint, limit int) []domain.NavPoint {
	if limit <= 0 {
		return nil
	}
	if len(points) <= limit {
		return append([]domain.NavPoint(nil), points...)
	}
	if limit == 1 {
		return []domain.NavPoint{points[len(points)-1]}
	}
	result := make([]domain.NavPoint, 0, limit)
	for index := 0; index < limit; index++ {
		position := index * (len(points) - 1) / (limit - 1)
		result = append(result, points[position])
	}
	return result
}

func trimAIFundNAV(points []domain.NavPoint, limit int) []domain.NavPoint {
	if len(points) <= limit {
		return points
	}
	recent := min(60, limit/3)
	historical := evenlySampleNAV(points[:len(points)-recent], limit-recent)
	return append(historical, points[len(points)-recent:]...)
}

func boundedAIFundDatabaseContext(payload aiFundDatabaseContext) string {
	for {
		encoded, err := json.Marshal(payload)
		if err == nil && len(encoded) <= maxAIFundContextBytes {
			return string(encoded)
		}
		payload.ContextTruncated = true
		if !strings.Contains(payload.NAV.Sampling, "context_limit") {
			payload.NAV.Sampling += "; context_limit_applied"
		}
		switch {
		case len(payload.ModelHistory) > 12:
			payload.ModelHistory = payload.ModelHistory[:12]
		case len(payload.NAV.Points) > 240:
			payload.NAV.Points = trimAIFundNAV(payload.NAV.Points, 240)
		case len(payload.Holdings) > 30:
			payload.Holdings = payload.Holdings[:30]
		case len(payload.Industries) > 20:
			payload.Industries = payload.Industries[:20]
		case len(payload.ModelHistory) > 6:
			payload.ModelHistory = payload.ModelHistory[:6]
		case len(payload.NAV.Points) > 120:
			payload.NAV.Points = trimAIFundNAV(payload.NAV.Points, 120)
		case len(payload.Holdings) > 15:
			payload.Holdings = payload.Holdings[:15]
		case len(payload.Industries) > 10:
			payload.Industries = payload.Industries[:10]
		case len(payload.ModelHistory) > 1:
			payload.ModelHistory = payload.ModelHistory[:1]
		case len(payload.NAV.Points) > 30:
			payload.NAV.Points = trimAIFundNAV(payload.NAV.Points, 30)
		default:
			fallback := struct {
				GeneratedAt         time.Time                      `json:"generatedAt"`
				FundCode            string                         `json:"fundCode"`
				Fund                *domain.Fund                   `json:"fund,omitempty"`
				LatestAnalysis      *domain.AnalysisSnapshot       `json:"latestAnalysis,omitempty"`
				FullHistoryMetrics  *domain.Metrics                `json:"fullHistoryMetrics,omitempty"`
				DecisionSupport     *aiFundDecisionSupport         `json:"decisionSupport,omitempty"`
				ConditionalAnalysis *analytics.ConditionalAnalysis `json:"conditionalAnalysis,omitempty"`
				DataStatus          map[string]string              `json:"dataStatus"`
				ContextTruncated    bool                           `json:"contextTruncated"`
			}{
				GeneratedAt: payload.GeneratedAt, FundCode: payload.FundCode, Fund: payload.Fund,
				LatestAnalysis: payload.LatestAnalysis, FullHistoryMetrics: payload.FullHistoryMetrics,
				DecisionSupport: payload.DecisionSupport, ConditionalAnalysis: payload.ConditionalAnalysis,
				DataStatus: payload.DataStatus, ContextTruncated: true,
			}
			encoded, fallbackErr := json.Marshal(fallback)
			if fallbackErr == nil && len(encoded) <= maxAIFundContextBytes {
				return string(encoded)
			}
			return `{"contextTruncated":true,"unavailableReason":"基金数据库上下文超过系统安全上限"}`
		}
	}
}
