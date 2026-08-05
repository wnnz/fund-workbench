package analytics

import (
	"math"
	"sort"
	"time"

	"fundanalysis/backend/internal/domain"
)

const ModelVersion = "logistic-20d-v2"
const predictionHorizon = 20

var featureNames = []string{"ret_1", "ret_5", "ret_20", "ret_60", "ret_120", "down_ratio_20", "signed_streak", "ma_gap_20", "ma_gap_60", "vol_20", "vol_60", "vol_ratio_20_60", "drawdown_60", "drawdown_120", "trend_slope_60", "trend_r2_60"}
var featureLabels = map[string]string{"ret_1": "单日反转", "ret_5": "近5日动量", "ret_20": "近20日动量", "ret_60": "近60日动量", "ret_120": "近120日动量", "down_ratio_20": "20日下跌频率", "signed_streak": "连续涨跌", "ma_gap_20": "20日均线偏离", "ma_gap_60": "60日均线偏离", "vol_20": "20日波动", "vol_60": "60日波动", "vol_ratio_20_60": "波动状态变化", "drawdown_60": "60日回撤位置", "drawdown_120": "120日回撤位置", "trend_slope_60": "60日趋势斜率", "trend_r2_60": "趋势稳定度"}

type featureRow struct {
	Date      time.Time
	X         []float64
	Y         int
	Forward   float64
	HasTarget bool
}
type logisticModel struct {
	Means, Scales, Weights []float64
	Intercept              float64
}

func Predict20Day(points []domain.NavPoint, today time.Time) domain.ModelResult {
	result := domain.ModelResult{Status: "insufficient_data", Reason: "至少需要750个有效净值点", FeatureContributions: []domain.FeatureContribution{}, ModelVersion: ModelVersion}
	observations := CleanNAV(points)
	if len(observations) < 750 {
		return result
	}
	latest := observations[len(observations)-1]
	result.TrainedThrough = latest.Date.Format("2006-01-02")
	if today.Sub(latest.Date) > 10*24*time.Hour {
		result.Status = "stale_data"
		result.Reason = "最新净值距离当前时间超过10天"
		return result
	}
	if len(observations) > 1260 {
		observations = observations[len(observations)-1260:]
	}
	rows := buildFeatures(observations)
	if len(rows) < 150 {
		result.Reason = "有效特征样本不足"
		return result
	}
	current := rows[len(rows)-1]
	training := make([]featureRow, 0, len(rows))
	for _, row := range rows {
		if row.HasTarget {
			training = append(training, row)
		}
	}
	sampled := make([]featureRow, 0, len(training)/5+1)
	for i := 0; i < len(training); i += 5 {
		sampled = append(sampled, training[i])
	}
	result.SampleCount = len(sampled)
	if len(sampled) < 120 {
		result.Reason = "按5日去重后的训练样本不足"
		return result
	}

	predictions, labels, baselines := make([]float64, 0), make([]int, 0), make([]float64, 0)
	testSize := len(sampled) / 6
	gapRows := int(math.Ceil(float64(predictionHorizon) / 5.0))
	for fold := 0; fold < 5; fold++ {
		testStart := testSize * (fold + 1)
		testEnd := testStart + testSize
		if fold == 4 || testEnd > len(sampled) {
			testEnd = len(sampled)
		}
		trainEnd := testStart - gapRows
		if trainEnd < 50 || testEnd <= testStart {
			continue
		}
		model := trainLogistic(sampled[:trainEnd])
		base := labelMean(sampled[:trainEnd])
		for _, row := range sampled[testStart:testEnd] {
			predictions = append(predictions, model.predict(row.X))
			labels = append(labels, row.Y)
			baselines = append(baselines, base)
		}
	}
	if len(predictions) < 50 || singleClass(labels) {
		result.Reason = "时间序列验证样本不足或标签单一"
		return result
	}
	auc := rocAUC(labels, predictions)
	brier := brierScore(labels, predictions)
	baseline := brierScore(labels, baselines)
	result.AUC = &auc
	result.Brier = &brier
	result.BaselineBrier = &baseline
	result.Calibration = calibrationBuckets(labels, predictions)
	forward := make([]float64, 0, len(training))
	for _, row := range training {
		forward = append(forward, row.Forward)
	}
	sort.Float64s(forward)
	p10, p50, p90 := quantile(forward, .1), quantile(forward, .5), quantile(forward, .9)
	result.ReturnP10 = &p10
	result.ReturnP50 = &p50
	result.ReturnP90 = &p90
	if auc < .53 || brier >= baseline {
		result.Status = "validation_failed"
		result.Reason = "模型未达到AUC和Brier验证门槛"
		return result
	}
	model := trainLogistic(sampled)
	prob := model.predict(current.X)
	result.Status = "validated"
	result.Reason = "实验模型已通过历史时间序列验证"
	result.ProbabilityUp = &prob
	result.FeatureContributions = model.contributions(current.X)
	return result
}

func calibrationBuckets(labels []int, predictions []float64) []domain.CalibrationBucket {
	result := []domain.CalibrationBucket{}
	for bucket := 0; bucket < 5; bucket++ {
		from, to := float64(bucket)/5, float64(bucket+1)/5
		sumPrediction, sumObserved, count := 0.0, 0.0, 0
		for i, prediction := range predictions {
			if prediction >= from && (prediction < to || bucket == 4 && prediction <= to) {
				sumPrediction += prediction
				sumObserved += float64(labels[i])
				count++
			}
		}
		if count > 0 {
			result = append(result, domain.CalibrationBucket{From: from, To: to, Predicted: sumPrediction / float64(count), Observed: sumObserved / float64(count), Count: count})
		}
	}
	return result
}

func buildFeatures(obs []Observation) []featureRow {
	result := make([]featureRow, 0, len(obs))
	for i := 120; i < len(obs); i++ {
		vol20, vol60 := volatility(obs, i, 20), volatility(obs, i, 60)
		volRatio := 0.0
		if vol60 > 1e-9 {
			volRatio = vol20/vol60 - 1
		}
		x := []float64{ret(obs, i, 1), ret(obs, i, 5), ret(obs, i, 20), ret(obs, i, 60), ret(obs, i, 120), downDayRatio(obs, i, 20), signedStreak(obs, i), maGap(obs, i, 20), maGap(obs, i, 60), vol20, vol60, volRatio, drawdownAt(obs, i, 60), drawdownAt(obs, i, 120)}
		slope, r2 := trend(obs, i, 60)
		x = append(x, slope, r2)
		row := featureRow{Date: obs[i].Date, X: x}
		if i+predictionHorizon < len(obs) {
			row.HasTarget = true
			row.Forward = obs[i+predictionHorizon].Value/obs[i].Value - 1
			if row.Forward > 0 {
				row.Y = 1
			}
		}
		result = append(result, row)
	}
	return result
}
func ret(obs []Observation, i, n int) float64 { return obs[i].Value/obs[i-n].Value - 1 }
func downDayRatio(obs []Observation, i, n int) float64 {
	down := 0
	for j := i - n + 1; j <= i; j++ {
		if obs[j].Value < obs[j-1].Value {
			down++
		}
	}
	return float64(down) / float64(n)
}
func signedStreak(obs []Observation, i int) float64 {
	if i == 0 || obs[i].Value == obs[i-1].Value {
		return 0
	}
	direction := 1.0
	if obs[i].Value < obs[i-1].Value {
		direction = -1
	}
	length := 0
	for j := i; j > 0 && length < 10; j-- {
		change := obs[j].Value - obs[j-1].Value
		if change == 0 || change*direction <= 0 {
			break
		}
		length++
	}
	return direction * float64(length)
}
func maGap(obs []Observation, i, n int) float64 {
	sum := 0.0
	for j := i - n + 1; j <= i; j++ {
		sum += obs[j].Value
	}
	return obs[i].Value/(sum/float64(n)) - 1
}
func volatility(obs []Observation, i, n int) float64 {
	r := make([]float64, 0, n-1)
	for j := i - n + 2; j <= i; j++ {
		r = append(r, obs[j].Value/obs[j-1].Value-1)
	}
	return sampleStd(r) * math.Sqrt(252)
}
func drawdownAt(obs []Observation, i, n int) float64 {
	peak := obs[i-n+1].Value
	for j := i - n + 2; j <= i; j++ {
		if obs[j].Value > peak {
			peak = obs[j].Value
		}
	}
	return obs[i].Value/peak - 1
}
func trend(obs []Observation, i, n int) (float64, float64) {
	meanX := (float64(n) - 1) / 2
	meanY := 0.0
	for j := 0; j < n; j++ {
		meanY += math.Log(obs[i-n+1+j].Value)
	}
	meanY /= float64(n)
	cov, varX, varY := 0.0, 0.0, 0.0
	for j := 0; j < n; j++ {
		dx := float64(j) - meanX
		dy := math.Log(obs[i-n+1+j].Value) - meanY
		cov += dx * dy
		varX += dx * dx
		varY += dy * dy
	}
	slope := cov / varX
	r2 := 0.0
	if varY > 0 {
		r2 = cov * cov / (varX * varY)
	}
	return slope * 252, r2
}

func trainLogistic(rows []featureRow) logisticModel {
	d := len(rows[0].X)
	model := logisticModel{Means: make([]float64, d), Scales: make([]float64, d), Weights: make([]float64, d)}
	for _, row := range rows {
		for j, v := range row.X {
			model.Means[j] += v
		}
	}
	for j := range model.Means {
		model.Means[j] /= float64(len(rows))
	}
	for _, row := range rows {
		for j, v := range row.X {
			delta := v - model.Means[j]
			model.Scales[j] += delta * delta
		}
	}
	for j := range model.Scales {
		model.Scales[j] = math.Sqrt(model.Scales[j] / float64(len(rows)))
		if model.Scales[j] < 1e-9 {
			model.Scales[j] = 1
		}
	}
	learningRate := .08
	l2 := .01
	for iteration := 0; iteration < 1500; iteration++ {
		grad := make([]float64, d)
		gradIntercept := 0.0
		for _, row := range rows {
			z := model.Intercept
			scaled := make([]float64, d)
			for j, v := range row.X {
				scaled[j] = (v - model.Means[j]) / model.Scales[j]
				z += model.Weights[j] * scaled[j]
			}
			p := sigmoid(z)
			diff := p - float64(row.Y)
			gradIntercept += diff
			for j := range grad {
				grad[j] += diff * scaled[j]
			}
		}
		n := float64(len(rows))
		model.Intercept -= learningRate * gradIntercept / n
		for j := range model.Weights {
			model.Weights[j] -= learningRate * (grad[j]/n + l2*model.Weights[j])
		}
	}
	return model
}
func (m logisticModel) predict(x []float64) float64 {
	z := m.Intercept
	for j, v := range x {
		z += m.Weights[j] * (v - m.Means[j]) / m.Scales[j]
	}
	return sigmoid(z)
}
func (m logisticModel) contributions(x []float64) []domain.FeatureContribution {
	values := make([]domain.FeatureContribution, 0, len(x))
	for j, v := range x {
		values = append(values, domain.FeatureContribution{Feature: featureNames[j], Label: featureLabels[featureNames[j]], Contribution: m.Weights[j] * (v - m.Means[j]) / m.Scales[j]})
	}
	sort.Slice(values, func(i, j int) bool { return math.Abs(values[i].Contribution) > math.Abs(values[j].Contribution) })
	if len(values) > 6 {
		values = values[:6]
	}
	return values
}
func sigmoid(z float64) float64 {
	if z > 30 {
		return 1
	}
	if z < -30 {
		return 0
	}
	return 1 / (1 + math.Exp(-z))
}
func labelMean(rows []featureRow) float64 {
	sum := 0
	for _, row := range rows {
		sum += row.Y
	}
	return float64(sum) / float64(len(rows))
}
func brierScore(labels []int, predictions []float64) float64 {
	sum := 0.0
	for i, label := range labels {
		d := predictions[i] - float64(label)
		sum += d * d
	}
	return sum / float64(len(labels))
}
func singleClass(labels []int) bool {
	first := labels[0]
	for _, v := range labels[1:] {
		if v != first {
			return false
		}
	}
	return true
}
func rocAUC(labels []int, scores []float64) float64 {
	type pair struct {
		score float64
		label int
	}
	pairs := make([]pair, len(labels))
	positives, negatives := 0, 0
	for i := range labels {
		pairs[i] = pair{scores[i], labels[i]}
		if labels[i] == 1 {
			positives++
		} else {
			negatives++
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].score < pairs[j].score })
	rankSum := 0.0
	for i := 0; i < len(pairs); {
		j := i + 1
		for j < len(pairs) && pairs[j].score == pairs[i].score {
			j++
		}
		avgRank := (float64(i+1) + float64(j)) / 2
		for k := i; k < j; k++ {
			if pairs[k].label == 1 {
				rankSum += avgRank
			}
		}
		i = j
	}
	return (rankSum - float64(positives*(positives+1))/2) / float64(positives*negatives)
}
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}
