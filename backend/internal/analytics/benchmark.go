package analytics

import (
	"math"

	"fundanalysis/backend/internal/domain"
)

type BenchmarkStats struct {
	Beta             *float64 `json:"beta,omitempty"`
	Alpha            *float64 `json:"alpha,omitempty"`
	Correlation      *float64 `json:"correlation,omitempty"`
	TrackingError    *float64 `json:"trackingError,omitempty"`
	InformationRatio *float64 `json:"informationRatio,omitempty"`
	UpCapture        *float64 `json:"upCapture,omitempty"`
	DownCapture      *float64 `json:"downCapture,omitempty"`
	ObservationCount int      `json:"observationCount"`
}

func CompareBenchmark(fundPoints, benchmarkPoints []domain.NavPoint) BenchmarkStats {
	fund, benchmark := CleanNAV(fundPoints), CleanNAV(benchmarkPoints)
	fundByDate := make(map[string]float64, len(fund))
	for _, point := range fund {
		fundByDate[point.Date.Format("2006-01-02")] = point.Value
	}
	var fundReturns, benchmarkReturns []float64
	var previousFund, previousBenchmark float64
	for _, point := range benchmark {
		fundValue, ok := fundByDate[point.Date.Format("2006-01-02")]
		if !ok {
			continue
		}
		if previousFund > 0 && previousBenchmark > 0 {
			fundReturns = append(fundReturns, fundValue/previousFund-1)
			benchmarkReturns = append(benchmarkReturns, point.Value/previousBenchmark-1)
		}
		previousFund, previousBenchmark = fundValue, point.Value
	}
	result := BenchmarkStats{ObservationCount: len(fundReturns)}
	if len(fundReturns) < 20 {
		return result
	}
	meanFund, meanBench := average(fundReturns), average(benchmarkReturns)
	covariance, varianceFund, varianceBench := 0.0, 0.0, 0.0
	excess := make([]float64, len(fundReturns))
	upFund, upBench, downFund, downBench := 0.0, 0.0, 0.0, 0.0
	for i := range fundReturns {
		df, db := fundReturns[i]-meanFund, benchmarkReturns[i]-meanBench
		covariance += df * db
		varianceFund += df * df
		varianceBench += db * db
		excess[i] = fundReturns[i] - benchmarkReturns[i]
		if benchmarkReturns[i] > 0 {
			upFund += fundReturns[i]
			upBench += benchmarkReturns[i]
		} else if benchmarkReturns[i] < 0 {
			downFund += fundReturns[i]
			downBench += benchmarkReturns[i]
		}
	}
	denom := float64(len(fundReturns) - 1)
	covariance /= denom
	varianceFund /= denom
	varianceBench /= denom
	if varianceBench > 0 {
		beta := covariance / varianceBench
		alpha := (meanFund - beta*meanBench) * 252
		correlation := covariance / math.Sqrt(varianceFund*varianceBench)
		result.Beta = &beta
		result.Alpha = &alpha
		result.Correlation = &correlation
	}
	tracking := sampleStd(excess) * math.Sqrt(252)
	result.TrackingError = &tracking
	if tracking > 0 {
		ir := average(excess) * 252 / tracking
		result.InformationRatio = &ir
	}
	if upBench != 0 {
		value := upFund / upBench
		result.UpCapture = &value
	}
	if downBench != 0 {
		value := downFund / downBench
		result.DownCapture = &value
	}
	return result
}
