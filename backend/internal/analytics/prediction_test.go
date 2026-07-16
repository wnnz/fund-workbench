package analytics

import (
	"math"
	"testing"
	"time"

	"fundanalysis/backend/internal/domain"
)

func TestPredict20DayRejectsShortHistory(t *testing.T) {
	now := time.Now()
	points := make([]domain.NavPoint, 0, 300)
	for i := 0; i < 300; i++ {
		value := 1 + float64(i)*.001
		points = append(points, navPoint(now.AddDate(0, 0, i-299), value))
	}
	result := Predict20Day(points, now)
	if result.Status != "insufficient_data" {
		t.Fatalf("expected insufficient_data, got %s", result.Status)
	}
	if result.ProbabilityUp != nil {
		t.Fatalf("probability must be hidden")
	}
}

func TestPredict20DayValidatesPredictableRegimes(t *testing.T) {
	now := time.Now()
	start := now.AddDate(0, 0, -1099)
	points := make([]domain.NavPoint, 0, 1100)
	value := 1.0
	for i := 0; i < 1100; i++ {
		phase := (i / 90) % 2
		daily := .0025
		if phase == 1 {
			daily = -.0018
		}
		daily += math.Sin(float64(i)*.17) * .00015
		value *= 1 + daily
		points = append(points, navPoint(start.AddDate(0, 0, i), value))
	}
	result := Predict20Day(points, now)
	if result.AUC == nil || result.Brier == nil || result.BaselineBrier == nil {
		t.Fatalf("expected validation metrics: %+v", result)
	}
	if result.Status != "validated" {
		t.Fatalf("expected deterministic regime to validate, got %s (%s), AUC=%v", result.Status, result.Reason, result.AUC)
	}
	if result.ProbabilityUp == nil {
		t.Fatalf("validated model must expose probability")
	}
	if result.SampleCount < 120 {
		t.Fatalf("unexpected sample count %d", result.SampleCount)
	}
}

func TestPredict20DayRejectsStaleData(t *testing.T) {
	today := time.Now()
	start := today.AddDate(0, 0, -900)
	points := make([]domain.NavPoint, 0, 800)
	for i := 0; i < 800; i++ {
		value := 1 + float64(i)*.001
		points = append(points, navPoint(start.AddDate(0, 0, i), value))
	}
	result := Predict20Day(points, today)
	if result.Status != "stale_data" {
		t.Fatalf("expected stale_data, got %s", result.Status)
	}
}
