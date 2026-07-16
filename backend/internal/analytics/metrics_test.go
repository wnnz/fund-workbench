package analytics

import (
	"math"
	"testing"
	"time"

	"fundanalysis/backend/internal/domain"
)

func navPoint(date time.Time, value float64) domain.NavPoint {
	return domain.NavPoint{Date: date, AccumNAV: &value, Source: "test"}
}

func TestCalculateMetricsAndDrawdown(t *testing.T) {
	start := time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC)
	points := make([]domain.NavPoint, 0, 520)
	value := 1.0
	for i := 0; i < 520; i++ {
		if i == 260 {
			value *= .75
		} else {
			value *= 1.0008
		}
		points = append(points, navPoint(start.AddDate(0, 0, i), value))
	}
	metrics := CalculateMetrics(points)
	if metrics.ObservationCount != 520 {
		t.Fatalf("expected 520 observations, got %d", metrics.ObservationCount)
	}
	if metrics.MaxDrawdown == nil || *metrics.MaxDrawdown > -.20 {
		t.Fatalf("expected material drawdown, got %v", metrics.MaxDrawdown)
	}
	if metrics.AnnualizedVolatility == nil || *metrics.AnnualizedVolatility <= 0 {
		t.Fatalf("expected volatility")
	}
	withDD := WithDrawdown(points)
	if withDD[260].Drawdown == nil || *withDD[260].Drawdown > -.20 {
		t.Fatalf("drawdown series was not populated")
	}
}

func TestComputePeerScoresWithinCategory(t *testing.T) {
	peers := make([]PeerMetric, 0, 10)
	for i := 0; i < 10; i++ {
		ret := float64(i) / 100
		sharpe := float64(i) / 10
		drawdown := -.30 + float64(i)*.02
		vol := .30 - float64(i)*.015
		positive := .4 + float64(i)*.04
		peers = append(peers, PeerMetric{ID: int64(i + 1), Metrics: domain.Metrics{Return1Y: &ret, Sharpe: &sharpe, MaxDrawdown: &drawdown, AnnualizedVolatility: &vol, Positive90DRatio: &positive}})
	}
	scores := ComputePeerScores(peers)
	if len(scores) != 10 {
		t.Fatalf("expected all peer scores, got %d", len(scores))
	}
	if !(scores[10] > scores[1]) {
		t.Fatalf("expected stronger peer to rank higher: %v", scores)
	}
}

func TestMaximumDrawdown(t *testing.T) {
	obs := []Observation{{Value: 1}, {Value: 1.2}, {Value: .9}, {Value: 1.1}}
	got := maximumDrawdown(obs)
	if math.Abs(got-(-.25)) > 1e-9 {
		t.Fatalf("expected -0.25, got %.6f", got)
	}
}
