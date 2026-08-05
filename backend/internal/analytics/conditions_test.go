package analytics

import (
	"math"
	"reflect"
	"testing"
	"time"

	"fundanalysis/backend/internal/domain"
)

func observations(values ...float64) []Observation {
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	result := make([]Observation, 0, len(values))
	for index, value := range values {
		result = append(result, Observation{Date: start.AddDate(0, 0, index), Value: value})
	}
	return result
}

func TestConsecutiveDownEventsOnlyCountThresholdDay(t *testing.T) {
	items := observations(100, 99, 98, 101, 100, 99, 98, 97, 102)
	events := consecutiveDownEvents(items, []int{1, 2, 3})
	if !reflect.DeepEqual(events[1], []int{1, 4}) {
		t.Fatalf("unexpected one-day events: %v", events[1])
	}
	if !reflect.DeepEqual(events[2], []int{2, 5}) {
		t.Fatalf("unexpected two-day events: %v", events[2])
	}
	if !reflect.DeepEqual(events[3], []int{6}) {
		t.Fatalf("unexpected three-day events: %v", events[3])
	}
}

func TestFirstDrawdownEventsResetOnlyAtNewHigh(t *testing.T) {
	items := observations(100, 98, 94, 97, 93, 100, 90, 92)
	events := firstDrawdownEvents(items, []float64{.01, .05, .10})
	if !reflect.DeepEqual(events[.01], []int{1, 6}) {
		t.Fatalf("unexpected 1%% drawdown events: %v", events[.01])
	}
	if !reflect.DeepEqual(events[.05], []int{2, 6}) {
		t.Fatalf("unexpected 5%% drawdown events: %v", events[.05])
	}
	if !reflect.DeepEqual(events[.10], []int{6}) {
		t.Fatalf("unexpected 10%% drawdown events: %v", events[.10])
	}
}

func TestCalculateConditionalOutcomes(t *testing.T) {
	items := observations(100, 90, 110, 80, 120)
	outcomes := calculateConditionalOutcomes(items, []int{0, 1, 2}, []int{1, 2})
	if outcomes[0].SampleCount != 3 || outcomes[0].UpCount != 2 {
		t.Fatalf("unexpected one-day outcome: %+v", outcomes[0])
	}
	if outcomes[0].UpProbability == nil || math.Abs(*outcomes[0].UpProbability-2.0/3.0) > 1e-9 {
		t.Fatalf("unexpected one-day probability: %+v", outcomes[0].UpProbability)
	}
	if outcomes[1].SampleCount != 1 || outcomes[1].UpCount != 0 {
		t.Fatalf("unexpected two-day outcome: %+v", outcomes[1])
	}
}

func TestConditionalOutcomesDoNotCountOverlappingWindows(t *testing.T) {
	events := deoverlapEvents([]int{0, 1, 4, 5, 9, 10}, 5)
	if !reflect.DeepEqual(events, []int{0, 5, 10}) {
		t.Fatalf("unexpected independent events: %v", events)
	}
}

func TestConditionalOutcomesEnterOnNextNAVDay(t *testing.T) {
	items := observations(100, 90, 99)
	outcome := calculateConditionalOutcomes(items, []int{0}, []int{1})[0]
	if outcome.AverageReturn == nil || math.Abs(*outcome.AverageReturn-.10) > 1e-9 {
		t.Fatalf("expected next-day entry return of 10%%, got %+v", outcome.AverageReturn)
	}
}

func TestCostScenariosRecalculateProfitability(t *testing.T) {
	items := observations(100, 100, 101)
	outcome := calculateConditionalOutcomes(items, []int{0}, []int{1})[0]
	if len(outcome.CostScenarios) != 3 || outcome.CostScenarios[0].UpCount != 1 || outcome.CostScenarios[2].UpCount != 0 {
		t.Fatalf("unexpected cost scenarios: %+v", outcome.CostScenarios)
	}
}

func TestWilsonIntervalCommunicatesSamplingUncertainty(t *testing.T) {
	low, high := wilsonInterval(43, 64)
	if low > .551 || low < .549 || high > .775 || high < .773 {
		t.Fatalf("unexpected Wilson interval: %.4f - %.4f", low, high)
	}
}

func TestCalculateConditionalAnalysisReportsCurrentState(t *testing.T) {
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	values := []float64{100, 105, 104, 100, 95}
	points := makeNavPoints(start, values)
	result := CalculateConditionalAnalysis(points)
	if result.ObservationCount != len(values) || result.AsOf != "2025-01-06" {
		t.Fatalf("unexpected coverage: %+v", result)
	}
	if result.CurrentConsecutiveDownDays != 3 {
		t.Fatalf("expected a three-day decline, got %d", result.CurrentConsecutiveDownDays)
	}
	if result.CurrentDrawdown == nil || math.Abs(*result.CurrentDrawdown-(-10.0/105.0)) > 1e-9 {
		t.Fatalf("unexpected current drawdown: %v", result.CurrentDrawdown)
	}
	if !result.ConsecutiveDown[2].CurrentMatched || !result.Drawdowns[2].CurrentMatched {
		t.Fatalf("expected current conditions to match: %+v %+v", result.ConsecutiveDown[2], result.Drawdowns[2])
	}
	if result.EntryLagDays != 1 || result.CurrentStreakReturn == nil || *result.CurrentStreakReturn >= 0 {
		t.Fatalf("expected executable entry metadata: %+v", result)
	}

	next := CalculateConditionalAnalysis(makeNavPoints(start, append(values, 94)))
	if next.ConsecutiveDown[2].CurrentMatched || next.Drawdowns[2].CurrentMatched {
		t.Fatalf("conditions must only be current on their trigger day: %+v %+v", next.ConsecutiveDown[2], next.Drawdowns[2])
	}
}

func TestSimilarRegimesAreBoundedAndDeoverlapped(t *testing.T) {
	values := make([]float64, 0, 180)
	for index := 0; index < 180; index++ {
		values = append(values, 100+float64(index)*.03+math.Sin(float64(index)/5)*2)
	}
	events := similarRegimeEvents(observations(values...))
	if len(events) == 0 || len(events) > maxSimilarRegimes {
		t.Fatalf("unexpected similar regime count: %d", len(events))
	}
	for index := 1; index < len(events); index++ {
		if events[index]-events[index-1] < 5 {
			t.Fatalf("similar regimes overlap too closely: %v", events)
		}
	}
}

func makeNavPoints(start time.Time, values []float64) []domain.NavPoint {
	result := make([]domain.NavPoint, 0, len(values))
	for index, value := range values {
		valueCopy := value
		result = append(result, domain.NavPoint{Date: start.AddDate(0, 0, index), AccumNAV: &valueCopy, Source: "test"})
	}
	return result
}
