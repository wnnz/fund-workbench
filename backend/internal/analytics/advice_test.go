package analytics

import (
	"testing"
	"time"

	"fundanalysis/backend/internal/domain"
)

func TestEvaluateFundUsesVetoForStaleData(t *testing.T) {
	now := time.Date(2026, 7, 16, 0, 0, 0, 0, time.UTC)
	fund := adviceTestFund(now.AddDate(0, 0, -20))
	result := EvaluateFund(fund, nil, now)
	if result.Action != "data_insufficient" {
		t.Fatalf("action = %s", result.Action)
	}
	if len(result.Vetoes) == 0 {
		t.Fatal("expected a stale-data veto")
	}
}

func TestEvaluateFundSuggestsAddBelowTarget(t *testing.T) {
	now := time.Date(2026, 7, 16, 0, 0, 0, 0, time.UTC)
	fund := adviceTestFund(now)
	risk := .1
	result := EvaluateFund(fund, &PositionContext{CurrentWeight: .03, RiskContribution: &risk, MarketValue: 3000, PortfolioValue: 100000}, now)
	if result.Action != "add" {
		t.Fatalf("action = %s, score = %.1f, vetoes = %v", result.Action, result.Score, result.Vetoes)
	}
	if result.SuggestedAmount == nil || *result.SuggestedAmount <= 0 {
		t.Fatalf("suggested amount = %v", result.SuggestedAmount)
	}
}

func TestEvaluateFundReducesConcentratedPosition(t *testing.T) {
	now := time.Date(2026, 7, 16, 0, 0, 0, 0, time.UTC)
	fund := adviceTestFund(now)
	result := EvaluateFund(fund, &PositionContext{CurrentWeight: .4, MarketValue: 40000, PortfolioValue: 100000}, now)
	if result.Action != "reduce" {
		t.Fatalf("action = %s", result.Action)
	}
}

func adviceTestFund(asOf time.Time) domain.Fund {
	score, sharpe, drawdown, rolling, positive := 88.0, 1.4, -.12, .16, .72
	return domain.Fund{Code: "000001", Name: "测试基金", Category: "混合型", Manager: "测试经理", Benchmark: "测试基准", Analysis: &domain.AnalysisSnapshot{
		AsOf: asOf, ResearchScore: &score,
		Metrics: domain.Metrics{Sharpe: &sharpe, MaxDrawdown: &drawdown, Rolling1YMedian: &rolling, Positive90DRatio: &positive, ObservationCount: 800, LastDate: asOf.Format("2006-01-02")},
	}}
}
