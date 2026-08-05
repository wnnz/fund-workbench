package analytics

import (
	"math"
	"sort"

	"fundanalysis/backend/internal/domain"
)

var (
	conditionHorizons         = []int{1, 5, 20}
	consecutiveDownThresholds = []int{1, 2, 3, 4, 5}
	drawdownThresholds        = []float64{.01, .03, .05, .10, .15, .20}
	transactionCostRates      = []float64{0, .005, .015}
)

const (
	entryLagDays          = 1
	maxSimilarRegimes     = 40
	regimeDistanceLimit   = 2.0
	minimumRegimeLookback = 20
)

type CostAdjustedOutcome struct {
	CostRate        float64  `json:"costRate"`
	UpCount         int      `json:"upCount"`
	UpProbability   *float64 `json:"upProbability,omitempty"`
	ProbabilityLow  *float64 `json:"probabilityLow,omitempty"`
	ProbabilityHigh *float64 `json:"probabilityHigh,omitempty"`
	AverageReturn   *float64 `json:"averageReturn,omitempty"`
	MedianReturn    *float64 `json:"medianReturn,omitempty"`
	ReturnP10       *float64 `json:"returnP10,omitempty"`
	ReturnP90       *float64 `json:"returnP90,omitempty"`
}

type ConditionalOutcome struct {
	HorizonDays     int                   `json:"horizonDays"`
	SampleCount     int                   `json:"sampleCount"`
	UpCount         int                   `json:"upCount"`
	UpProbability   *float64              `json:"upProbability,omitempty"`
	ProbabilityLow  *float64              `json:"probabilityLow,omitempty"`
	ProbabilityHigh *float64              `json:"probabilityHigh,omitempty"`
	AverageReturn   *float64              `json:"averageReturn,omitempty"`
	MedianReturn    *float64              `json:"medianReturn,omitempty"`
	ReturnP10       *float64              `json:"returnP10,omitempty"`
	ReturnP90       *float64              `json:"returnP90,omitempty"`
	AverageGain     *float64              `json:"averageGain,omitempty"`
	AverageLoss     *float64              `json:"averageLoss,omitempty"`
	CostScenarios   []CostAdjustedOutcome `json:"costScenarios"`
}

type ConsecutiveDownCondition struct {
	Days           int                  `json:"days"`
	CurrentMatched bool                 `json:"currentMatched"`
	Outcomes       []ConditionalOutcome `json:"outcomes"`
}

type DrawdownCondition struct {
	Threshold      float64              `json:"threshold"`
	CurrentMatched bool                 `json:"currentMatched"`
	Outcomes       []ConditionalOutcome `json:"outcomes"`
}

type ConditionalAnalysis struct {
	AsOf                       string                     `json:"asOf,omitempty"`
	ObservationCount           int                        `json:"observationCount"`
	EntryLagDays               int                        `json:"entryLagDays"`
	CurrentConsecutiveDownDays int                        `json:"currentConsecutiveDownDays"`
	CurrentDrawdown            *float64                   `json:"currentDrawdown,omitempty"`
	CurrentReturn5D            *float64                   `json:"currentReturn5d,omitempty"`
	CurrentReturn20D           *float64                   `json:"currentReturn20d,omitempty"`
	CurrentVolatility20D       *float64                   `json:"currentVolatility20d,omitempty"`
	CurrentStreakReturn        *float64                   `json:"currentStreakReturn,omitempty"`
	Baseline                   []ConditionalOutcome       `json:"baseline"`
	SimilarRegimes             []ConditionalOutcome       `json:"similarRegimes"`
	ConsecutiveDown            []ConsecutiveDownCondition `json:"consecutiveDown"`
	Drawdowns                  []DrawdownCondition        `json:"drawdowns"`
	BenchmarkName              string                     `json:"benchmarkName,omitempty"`
	BenchmarkHistoryStatus     string                     `json:"benchmarkHistoryStatus"`
}

func CalculateConditionalAnalysis(points []domain.NavPoint) ConditionalAnalysis {
	observations := CleanNAV(points)
	result := ConditionalAnalysis{
		ObservationCount:       len(observations),
		EntryLagDays:           entryLagDays,
		Baseline:               []ConditionalOutcome{},
		SimilarRegimes:         []ConditionalOutcome{},
		ConsecutiveDown:        []ConsecutiveDownCondition{},
		Drawdowns:              []DrawdownCondition{},
		BenchmarkHistoryStatus: "not_configured",
	}
	if len(observations) == 0 {
		return result
	}

	result.AsOf = observations[len(observations)-1].Date.Format("2006-01-02")
	result.CurrentConsecutiveDownDays = currentConsecutiveDownDays(observations)
	currentDrawdown := latestDrawdown(observations)
	result.CurrentDrawdown = &currentDrawdown
	if len(observations) > 5 {
		value := observations[len(observations)-1].Value/observations[len(observations)-6].Value - 1
		result.CurrentReturn5D = &value
	}
	if len(observations) > minimumRegimeLookback {
		index := len(observations) - 1
		value := observations[index].Value/observations[index-minimumRegimeLookback].Value - 1
		vol := volatility(observations, index, minimumRegimeLookback)
		result.CurrentReturn20D = &value
		result.CurrentVolatility20D = &vol
	}
	if result.CurrentConsecutiveDownDays > 0 {
		start := len(observations) - 1 - result.CurrentConsecutiveDownDays
		value := observations[len(observations)-1].Value/observations[start].Value - 1
		result.CurrentStreakReturn = &value
	}

	allDates := make([]int, len(observations))
	for index := range observations {
		allDates[index] = index
	}
	result.Baseline = calculateConditionalOutcomes(observations, allDates, conditionHorizons)
	result.SimilarRegimes = calculateConditionalOutcomes(observations, similarRegimeEvents(observations), conditionHorizons)

	streakEvents := consecutiveDownEvents(observations, consecutiveDownThresholds)
	for _, days := range consecutiveDownThresholds {
		result.ConsecutiveDown = append(result.ConsecutiveDown, ConsecutiveDownCondition{
			Days:           days,
			CurrentMatched: result.CurrentConsecutiveDownDays == days,
			Outcomes:       calculateConditionalOutcomes(observations, streakEvents[days], conditionHorizons),
		})
	}

	drawdownEvents := firstDrawdownEvents(observations, drawdownThresholds)
	for _, threshold := range drawdownThresholds {
		events := drawdownEvents[threshold]
		triggeredNow := len(events) > 0 && events[len(events)-1] == len(observations)-1
		result.Drawdowns = append(result.Drawdowns, DrawdownCondition{
			Threshold:      threshold,
			CurrentMatched: triggeredNow,
			Outcomes:       calculateConditionalOutcomes(observations, events, conditionHorizons),
		})
	}
	return result
}

func consecutiveDownEvents(observations []Observation, thresholds []int) map[int][]int {
	events := make(map[int][]int, len(thresholds))
	streak := 0
	for index := 1; index < len(observations); index++ {
		if observations[index].Value < observations[index-1].Value {
			streak++
			for _, threshold := range thresholds {
				if streak == threshold {
					events[threshold] = append(events[threshold], index)
				}
			}
		} else {
			streak = 0
		}
	}
	return events
}

func firstDrawdownEvents(observations []Observation, thresholds []float64) map[float64][]int {
	events := make(map[float64][]int, len(thresholds))
	if len(observations) == 0 {
		return events
	}
	peak := observations[0].Value
	triggered := make(map[float64]bool, len(thresholds))
	for index := 1; index < len(observations); index++ {
		if observations[index].Value >= peak {
			peak = observations[index].Value
			clear(triggered)
			continue
		}
		drawdown := observations[index].Value/peak - 1
		for _, threshold := range thresholds {
			if !triggered[threshold] && reachesDrawdown(drawdown, threshold) {
				events[threshold] = append(events[threshold], index)
				triggered[threshold] = true
			}
		}
	}
	return events
}

func reachesDrawdown(drawdown, threshold float64) bool {
	return drawdown <= -threshold+1e-12
}

func currentConsecutiveDownDays(observations []Observation) int {
	streak := 0
	for index := len(observations) - 1; index > 0; index-- {
		if observations[index].Value >= observations[index-1].Value {
			break
		}
		streak++
	}
	return streak
}

func latestDrawdown(observations []Observation) float64 {
	peak := observations[0].Value
	for _, observation := range observations[1:] {
		peak = math.Max(peak, observation.Value)
	}
	return observations[len(observations)-1].Value/peak - 1
}

type regimeVector struct {
	return5, return20, volatility20, drawdown float64
}

type regimeCandidate struct {
	index    int
	distance float64
}

func regimeAt(observations []Observation, index int) (regimeVector, bool) {
	if index < minimumRegimeLookback || index >= len(observations) {
		return regimeVector{}, false
	}
	peak := observations[0].Value
	for cursor := 1; cursor <= index; cursor++ {
		peak = math.Max(peak, observations[cursor].Value)
	}
	return regimeVector{
		return5:      observations[index].Value/observations[index-5].Value - 1,
		return20:     observations[index].Value/observations[index-minimumRegimeLookback].Value - 1,
		volatility20: volatility(observations, index, minimumRegimeLookback),
		drawdown:     observations[index].Value/peak - 1,
	}, true
}

func similarRegimeEvents(observations []Observation) []int {
	if len(observations) <= minimumRegimeLookback+entryLagDays {
		return nil
	}
	current, ok := regimeAt(observations, len(observations)-1)
	if !ok {
		return nil
	}
	vectors := make([]regimeVector, 0, len(observations)-minimumRegimeLookback)
	for index := minimumRegimeLookback; index < len(observations)-entryLagDays; index++ {
		if vector, valid := regimeAt(observations, index); valid {
			vectors = append(vectors, vector)
		}
	}
	scales := regimeVectorScales(vectors)
	candidates := make([]regimeCandidate, 0, len(vectors))
	for index := minimumRegimeLookback; index < len(observations)-entryLagDays; index++ {
		vector, valid := regimeAt(observations, index)
		if !valid {
			continue
		}
		distance := regimeDistance(current, vector, scales)
		if distance <= regimeDistanceLimit {
			candidates = append(candidates, regimeCandidate{index: index, distance: distance})
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].distance < candidates[j].distance })
	selected := make([]int, 0, min(maxSimilarRegimes, len(candidates)))
	for _, candidate := range candidates {
		tooClose := false
		for _, index := range selected {
			if absInt(candidate.index-index) < 5 {
				tooClose = true
				break
			}
		}
		if tooClose {
			continue
		}
		selected = append(selected, candidate.index)
		if len(selected) == maxSimilarRegimes {
			break
		}
	}
	sort.Ints(selected)
	return selected
}

func regimeVectorScales(values []regimeVector) regimeVector {
	if len(values) == 0 {
		return regimeVector{return5: 1, return20: 1, volatility20: 1, drawdown: 1}
	}
	mean := regimeVector{}
	for _, value := range values {
		mean.return5 += value.return5
		mean.return20 += value.return20
		mean.volatility20 += value.volatility20
		mean.drawdown += value.drawdown
	}
	n := float64(len(values))
	mean.return5 /= n
	mean.return20 /= n
	mean.volatility20 /= n
	mean.drawdown /= n
	scales := regimeVector{}
	for _, value := range values {
		scales.return5 += math.Pow(value.return5-mean.return5, 2)
		scales.return20 += math.Pow(value.return20-mean.return20, 2)
		scales.volatility20 += math.Pow(value.volatility20-mean.volatility20, 2)
		scales.drawdown += math.Pow(value.drawdown-mean.drawdown, 2)
	}
	scales.return5 = nonZeroScale(math.Sqrt(scales.return5 / n))
	scales.return20 = nonZeroScale(math.Sqrt(scales.return20 / n))
	scales.volatility20 = nonZeroScale(math.Sqrt(scales.volatility20 / n))
	scales.drawdown = nonZeroScale(math.Sqrt(scales.drawdown / n))
	return scales
}

func nonZeroScale(value float64) float64 {
	if value < 1e-9 {
		return 1
	}
	return value
}

func regimeDistance(left, right, scales regimeVector) float64 {
	return math.Sqrt(
		math.Pow((left.return5-right.return5)/scales.return5, 2) +
			math.Pow((left.return20-right.return20)/scales.return20, 2) +
			math.Pow((left.volatility20-right.volatility20)/scales.volatility20, 2) +
			math.Pow((left.drawdown-right.drawdown)/scales.drawdown, 2),
	)
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func calculateConditionalOutcomes(observations []Observation, eventIndexes, horizons []int) []ConditionalOutcome {
	result := make([]ConditionalOutcome, 0, len(horizons))
	for _, horizon := range horizons {
		independentEvents := deoverlapEvents(eventIndexes, horizon)
		returns := make([]float64, 0, len(independentEvents))
		for _, index := range independentEvents {
			entry := index + entryLagDays
			future := entry + horizon
			if index < 0 || entry >= len(observations) || future >= len(observations) || observations[entry].Value <= 0 {
				continue
			}
			value := observations[future].Value/observations[entry].Value - 1
			if math.IsNaN(value) || math.IsInf(value, 0) {
				continue
			}
			returns = append(returns, value)
		}
		result = append(result, summarizeReturns(horizon, returns))
	}
	return result
}

func deoverlapEvents(eventIndexes []int, horizon int) []int {
	if len(eventIndexes) == 0 {
		return nil
	}
	ordered := append([]int(nil), eventIndexes...)
	sort.Ints(ordered)
	result := make([]int, 0, len(ordered))
	last := -horizon
	for _, index := range ordered {
		if len(result) > 0 && index-last < horizon {
			continue
		}
		result = append(result, index)
		last = index
	}
	return result
}

func summarizeReturns(horizon int, returns []float64) ConditionalOutcome {
	outcome := ConditionalOutcome{HorizonDays: horizon, SampleCount: len(returns), CostScenarios: []CostAdjustedOutcome{}}
	if len(returns) == 0 {
		return outcome
	}
	upCount, gains, losses := 0, make([]float64, 0, len(returns)), make([]float64, 0, len(returns))
	for _, value := range returns {
		if value > 0 {
			upCount++
			gains = append(gains, value)
		} else {
			losses = append(losses, value)
		}
	}
	sorted := append([]float64(nil), returns...)
	sort.Float64s(sorted)
	probability := float64(upCount) / float64(len(returns))
	low, high := wilsonInterval(upCount, len(returns))
	mean, median := average(returns), quantile(sorted, .5)
	p10, p90 := quantile(sorted, .1), quantile(sorted, .9)
	outcome.UpCount = upCount
	outcome.UpProbability = &probability
	outcome.ProbabilityLow = &low
	outcome.ProbabilityHigh = &high
	outcome.AverageReturn = &mean
	outcome.MedianReturn = &median
	outcome.ReturnP10 = &p10
	outcome.ReturnP90 = &p90
	if len(gains) > 0 {
		value := average(gains)
		outcome.AverageGain = &value
	}
	if len(losses) > 0 {
		value := average(losses)
		outcome.AverageLoss = &value
	}
	for _, costRate := range transactionCostRates {
		adjusted := make([]float64, len(returns))
		for index, value := range returns {
			adjusted[index] = (1+value)*(1-costRate) - 1
		}
		outcome.CostScenarios = append(outcome.CostScenarios, summarizeCostScenario(costRate, adjusted))
	}
	return outcome
}

func summarizeCostScenario(costRate float64, returns []float64) CostAdjustedOutcome {
	result := CostAdjustedOutcome{CostRate: costRate}
	if len(returns) == 0 {
		return result
	}
	upCount := 0
	for _, value := range returns {
		if value > 0 {
			upCount++
		}
	}
	sorted := append([]float64(nil), returns...)
	sort.Float64s(sorted)
	probability := float64(upCount) / float64(len(returns))
	low, high := wilsonInterval(upCount, len(returns))
	mean, median := average(returns), quantile(sorted, .5)
	p10, p90 := quantile(sorted, .1), quantile(sorted, .9)
	result.UpCount = upCount
	result.UpProbability = &probability
	result.ProbabilityLow = &low
	result.ProbabilityHigh = &high
	result.AverageReturn = &mean
	result.MedianReturn = &median
	result.ReturnP10 = &p10
	result.ReturnP90 = &p90
	return result
}

func wilsonInterval(successes, samples int) (float64, float64) {
	if samples == 0 {
		return 0, 0
	}
	const z = 1.959963984540054
	n := float64(samples)
	p := float64(successes) / n
	denominator := 1 + z*z/n
	center := (p + z*z/(2*n)) / denominator
	margin := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / denominator
	return math.Max(0, center-margin), math.Min(1, center+margin)
}
