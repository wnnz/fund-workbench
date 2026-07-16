package analytics

import (
	"math"
	"sort"
	"time"

	"fundanalysis/backend/internal/domain"
)

type Observation struct {
	Date  time.Time
	Value float64
}

func CleanNAV(points []domain.NavPoint) []Observation {
	byDate := make(map[string]Observation, len(points))
	for _, point := range points {
		value := point.AccumNAV
		if value == nil || *value <= 0 {
			value = point.UnitNAV
		}
		if value == nil || *value <= 0 || math.IsNaN(*value) || math.IsInf(*value, 0) {
			continue
		}
		key := point.Date.Format("2006-01-02")
		byDate[key] = Observation{Date: point.Date, Value: *value}
	}
	result := make([]Observation, 0, len(byDate))
	for _, observation := range byDate {
		result = append(result, observation)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Date.Before(result[j].Date) })
	return result
}

func WithDrawdown(points []domain.NavPoint) []domain.NavPoint {
	result := append([]domain.NavPoint(nil), points...)
	sort.Slice(result, func(i, j int) bool { return result[i].Date.Before(result[j].Date) })
	peak := 0.0
	for i := range result {
		value := result[i].AccumNAV
		if value == nil || *value <= 0 {
			value = result[i].UnitNAV
		}
		if value == nil || *value <= 0 {
			continue
		}
		if *value > peak {
			peak = *value
		}
		dd := *value/peak - 1
		result[i].Drawdown = &dd
	}
	return result
}

func CalculateMetrics(points []domain.NavPoint) domain.Metrics {
	observations := CleanNAV(points)
	metrics := domain.Metrics{ObservationCount: len(observations)}
	if len(observations) < 2 {
		return metrics
	}
	metrics.FirstDate = observations[0].Date.Format("2006-01-02")
	metrics.LastDate = observations[len(observations)-1].Date.Format("2006-01-02")
	latest := observations[len(observations)-1]
	metrics.Return1M = periodReturn(observations, latest.Date.AddDate(0, -1, 0))
	metrics.Return3M = periodReturn(observations, latest.Date.AddDate(0, -3, 0))
	metrics.Return6M = periodReturn(observations, latest.Date.AddDate(0, -6, 0))
	metrics.Return1Y = periodReturn(observations, latest.Date.AddDate(-1, 0, 0))
	metrics.Return3Y = periodReturn(observations, latest.Date.AddDate(-3, 0, 0))

	days := latest.Date.Sub(observations[0].Date).Hours() / 24
	if days >= 365 {
		value := math.Pow(latest.Value/observations[0].Value, 365/days) - 1
		metrics.AnnualizedReturn = &value
	}
	returns := dailyReturns(observations)
	if len(returns) > 1 {
		mean := average(returns)
		std := sampleStd(returns)
		vol := std * math.Sqrt(252)
		metrics.AnnualizedVolatility = &vol
		if std > 0 {
			sharpe := mean / std * math.Sqrt(252)
			metrics.Sharpe = &sharpe
		}
		neg := make([]float64, 0)
		for _, r := range returns {
			if r < 0 {
				neg = append(neg, r)
			}
		}
		if len(neg) > 1 {
			down := sampleStd(neg)
			if down > 0 {
				sortino := mean / down * math.Sqrt(252)
				metrics.Sortino = &sortino
			}
		}
	}
	maxDD := maximumDrawdown(observations)
	metrics.MaxDrawdown = &maxDD
	currentDD, longestDays := drawdownState(observations)
	metrics.CurrentDrawdown = &currentDD
	metrics.LongestDrawdownDays = longestDays
	rolling := rollingAnnualReturns(observations)
	if len(rolling) > 0 {
		sort.Float64s(rolling)
		minValue, medianValue, maxValue := rolling[0], quantile(rolling, .5), rolling[len(rolling)-1]
		metrics.Rolling1YMin = &minValue
		metrics.Rolling1YMedian = &medianValue
		metrics.Rolling1YMax = &maxValue
	}
	if metrics.AnnualizedReturn != nil && maxDD < 0 {
		calmar := *metrics.AnnualizedReturn / math.Abs(maxDD)
		metrics.Calmar = &calmar
	}
	if len(observations) > 63 {
		wins, total := 0, 0
		for i := 63; i < len(observations); i++ {
			total++
			if observations[i].Value/observations[i-63].Value-1 > 0 {
				wins++
			}
		}
		ratio := float64(wins) / float64(total)
		metrics.Positive90DRatio = &ratio
	}
	return metrics
}
func drawdownState(observations []Observation) (float64, int) {
	peak := observations[0].Value
	peakDate := observations[0].Date
	longest := 0
	for _, o := range observations {
		if o.Value >= peak {
			peak = o.Value
			peakDate = o.Date
		} else {
			days := int(o.Date.Sub(peakDate).Hours() / 24)
			if days > longest {
				longest = days
			}
		}
	}
	return observations[len(observations)-1].Value/peak - 1, longest
}
func rollingAnnualReturns(observations []Observation) []float64 {
	result := []float64{}
	for i := 0; i < len(observations); i += 5 {
		target := observations[i].Date.AddDate(-1, 0, 0)
		index := sort.Search(i+1, func(j int) bool { return !observations[j].Date.Before(target) })
		if index <= i && observations[i].Date.Sub(observations[index].Date) >= 330*24*time.Hour {
			result = append(result, observations[i].Value/observations[index].Value-1)
		}
	}
	return result
}

func periodReturn(observations []Observation, target time.Time) *float64 {
	index := sort.Search(len(observations), func(i int) bool { return !observations[i].Date.Before(target) })
	if index >= len(observations) {
		return nil
	}
	if index > 0 && observations[index].Date.After(target) {
		index--
	}
	if index < 0 || observations[index].Value <= 0 {
		return nil
	}
	value := observations[len(observations)-1].Value/observations[index].Value - 1
	return &value
}

func dailyReturns(observations []Observation) []float64 {
	result := make([]float64, 0, len(observations)-1)
	for i := 1; i < len(observations); i++ {
		if observations[i-1].Value > 0 {
			r := observations[i].Value/observations[i-1].Value - 1
			if !math.IsNaN(r) && !math.IsInf(r, 0) {
				result = append(result, r)
			}
		}
	}
	return result
}
func maximumDrawdown(observations []Observation) float64 {
	peak, maxDD := observations[0].Value, 0.0
	for _, o := range observations {
		if o.Value > peak {
			peak = o.Value
		}
		dd := o.Value/peak - 1
		if dd < maxDD {
			maxDD = dd
		}
	}
	return maxDD
}
func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
func sampleStd(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	mean := average(values)
	sum := 0.0
	for _, v := range values {
		d := v - mean
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(values)-1))
}

type PeerMetric struct {
	ID      int64
	Metrics domain.Metrics
}

func ComputePeerScores(peers []PeerMetric) map[int64]float64 {
	result := make(map[int64]float64)
	if len(peers) < 5 {
		return result
	}
	type component struct {
		weight  float64
		inverse bool
		value   func(domain.Metrics) *float64
	}
	components := []component{{.25, false, func(m domain.Metrics) *float64 { return m.Return1Y }}, {.15, false, func(m domain.Metrics) *float64 { return m.Return3Y }}, {.20, false, func(m domain.Metrics) *float64 { return m.Sharpe }}, {.20, true, func(m domain.Metrics) *float64 { return m.MaxDrawdown }}, {.10, true, func(m domain.Metrics) *float64 { return m.AnnualizedVolatility }}, {.10, false, func(m domain.Metrics) *float64 { return m.Positive90DRatio }}}
	for _, peer := range peers {
		score, total := 0.0, 0.0
		for _, c := range components {
			value := c.value(peer.Metrics)
			if value == nil {
				continue
			}
			valid := make([]float64, 0, len(peers))
			for _, other := range peers {
				if v := c.value(other.Metrics); v != nil {
					valid = append(valid, *v)
				}
			}
			if len(valid) < 5 {
				continue
			}
			sort.Float64s(valid)
			rank := sort.SearchFloat64s(valid, *value)
			percentile := float64(rank) / float64(len(valid)-1)
			if c.inverse {
				percentile = 1 - percentile
			}
			score += percentile * c.weight
			total += c.weight
		}
		if total >= .6 {
			result[peer.ID] = 100 * score / total
		}
	}
	return result
}
