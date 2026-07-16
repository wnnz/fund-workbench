package analytics

import (
	"math"
	"sort"
	"time"

	"fundanalysis/backend/internal/domain"
)

const AdviceMethodVersion = "rules-v1"

type AdviceMetrics struct {
	ResearchScore    *float64 `json:"researchScore,omitempty"`
	Sharpe           *float64 `json:"sharpe,omitempty"`
	MaxDrawdown      *float64 `json:"maxDrawdown,omitempty"`
	Rolling1YMedian  *float64 `json:"rolling1yMedian,omitempty"`
	Positive90DRatio *float64 `json:"positive90dRatio,omitempty"`
}

type PositionContext struct {
	CurrentWeight     float64
	RiskContribution  *float64
	MarketValue       float64
	PortfolioValue    float64
	MaxCorrelation    *float64
	MaxHoldingOverlap *float64
}

type FundAdvice struct {
	FundCode          string        `json:"fundCode"`
	FundName          string        `json:"fundName"`
	Category          string        `json:"category"`
	Action            string        `json:"action"`
	Score             float64       `json:"score"`
	Confidence        int           `json:"confidence"`
	CurrentWeight     *float64      `json:"currentWeight,omitempty"`
	TargetWeightMin   *float64      `json:"targetWeightMin,omitempty"`
	TargetWeightMax   *float64      `json:"targetWeightMax,omitempty"`
	SuggestedAmount   *float64      `json:"suggestedAmount,omitempty"`
	Reasons           []string      `json:"reasons"`
	CounterEvidence   []string      `json:"counterEvidence"`
	Vetoes            []string      `json:"vetoes"`
	InvalidConditions []string      `json:"invalidConditions"`
	DataAsOf          string        `json:"dataAsOf,omitempty"`
	Metrics           AdviceMetrics `json:"metrics"`
}

func EvaluateFund(fund domain.Fund, position *PositionContext, now time.Time) FundAdvice {
	result := FundAdvice{
		FundCode: fund.Code, FundName: fund.Name, Category: fund.Category,
		Action: "data_insufficient", Score: 0, Confidence: 0,
		Reasons: []string{}, CounterEvidence: []string{}, Vetoes: []string{},
		InvalidConditions: []string{"基金经理或投资策略发生重大变化", "最新披露显示投资风格明显漂移", "净值或持仓数据超过10天未更新"},
	}
	if fund.Analysis == nil {
		result.Vetoes = append(result.Vetoes, "尚未生成基金分析")
		return result
	}

	m := fund.Analysis.Metrics
	result.Metrics = AdviceMetrics{ResearchScore: fund.Analysis.ResearchScore, Sharpe: m.Sharpe, MaxDrawdown: m.MaxDrawdown, Rolling1YMedian: m.Rolling1YMedian, Positive90DRatio: m.Positive90DRatio}
	result.DataAsOf = m.LastDate
	if result.DataAsOf == "" {
		result.DataAsOf = fund.Analysis.AsOf.Format("2006-01-02")
	}

	score, coveredWeight := ruleScore(fund)
	result.Score = math.Round(score*10) / 10
	confidence := 30
	if fund.Analysis.ResearchScore != nil {
		confidence += 20
	}
	for _, value := range []*float64{m.Sharpe, m.MaxDrawdown, m.Rolling1YMedian, m.Positive90DRatio} {
		if value != nil {
			confidence += 8
		}
	}
	if fund.Manager != "" {
		confidence += 3
	} else {
		result.CounterEvidence = append(result.CounterEvidence, "缺少基金经理资料")
	}
	if fund.Benchmark != "" {
		confidence += 3
	} else {
		result.CounterEvidence = append(result.CounterEvidence, "缺少明确的业绩比较基准")
	}
	if m.ObservationCount >= 500 {
		confidence += 5
	}
	if coveredWeight < .6 {
		result.Vetoes = append(result.Vetoes, "核心风险与稳定性指标覆盖不足")
	}
	if m.ObservationCount < 250 {
		result.Vetoes = append(result.Vetoes, "有效净值观察不足250个交易日")
	}
	if asOf, err := time.Parse("2006-01-02", result.DataAsOf); err != nil {
		result.Vetoes = append(result.Vetoes, "无法确认数据截止日期")
	} else if now.Sub(asOf) > 10*24*time.Hour {
		result.Vetoes = append(result.Vetoes, "分析数据已超过10天未更新")
		confidence -= 20
	}
	if fund.EstablishedOn != nil && now.Sub(*fund.EstablishedOn) < 365*24*time.Hour {
		result.Vetoes = append(result.Vetoes, "成立时间不足一年")
	}
	result.Confidence = clampInt(confidence, 0, 95)

	if fund.Analysis.ResearchScore != nil {
		result.Reasons = append(result.Reasons, scoreReason(*fund.Analysis.ResearchScore))
	}
	if m.Sharpe != nil {
		if *m.Sharpe >= 1 {
			result.Reasons = append(result.Reasons, "风险调整后收益处于较好水平")
		} else if *m.Sharpe < 0 {
			result.CounterEvidence = append(result.CounterEvidence, "风险调整后收益为负")
		}
	}
	if m.MaxDrawdown != nil {
		if *m.MaxDrawdown >= -.15 {
			result.Reasons = append(result.Reasons, "历史最大回撤相对可控")
		} else if *m.MaxDrawdown < -.3 {
			result.CounterEvidence = append(result.CounterEvidence, "历史最大回撤较深")
		}
	}
	if m.Rolling1YMedian != nil {
		if *m.Rolling1YMedian > 0 {
			result.Reasons = append(result.Reasons, "滚动一年收益中位数为正")
		} else {
			result.CounterEvidence = append(result.CounterEvidence, "滚动一年收益中位数未转正")
		}
	}
	if m.Rolling1YMin != nil && *m.Rolling1YMin < -.2 {
		result.CounterEvidence = append(result.CounterEvidence, "历史较差的一年期窗口跌幅超过20%")
	}
	if m.CurrentDrawdown != nil && *m.CurrentDrawdown < -.1 {
		result.CounterEvidence = append(result.CounterEvidence, "目前仍处于超过10%的回撤中")
	}

	if len(result.Vetoes) > 0 {
		result.Action = "data_insufficient"
		return result
	}
	if position == nil {
		switch {
		case result.Score >= 75 && result.Confidence >= 65:
			result.Action = "consider_buy"
		case result.Score >= 60:
			result.Action = "watch"
		default:
			result.Action = "avoid"
		}
		return result
	}

	current := position.CurrentWeight
	result.CurrentWeight = &current
	minTarget, maxTarget := targetBand(result.Score)
	if position.MaxCorrelation != nil && *position.MaxCorrelation >= .85 {
		result.CounterEvidence = append(result.CounterEvidence, "与组合内其他基金高度相关")
		maxTarget = math.Min(maxTarget, .08)
		minTarget = math.Min(minTarget, maxTarget)
	}
	if position.MaxHoldingOverlap != nil && *position.MaxHoldingOverlap >= .5 {
		result.CounterEvidence = append(result.CounterEvidence, "与组合内其他基金披露持仓重合较高")
		maxTarget = math.Min(maxTarget, .08)
		minTarget = math.Min(minTarget, maxTarget)
	}
	result.TargetWeightMin, result.TargetWeightMax = &minTarget, &maxTarget

	switch {
	case current > .25:
		result.Action = "reduce"
		result.Reasons = append(result.Reasons, "单只基金仓位超过25%的风险上限")
	case position.RiskContribution != nil && *position.RiskContribution > .35:
		result.Action = "reduce"
		result.Reasons = append(result.Reasons, "该基金贡献了超过35%的组合风险")
	case result.Score < 45 && current > maxTarget:
		result.Action = "reduce"
		result.Reasons = append(result.Reasons, "当前仓位高于低质量基金的建议上限")
	case result.Score >= 75 && current < minTarget && (position.MaxCorrelation == nil || *position.MaxCorrelation < .85):
		result.Action = "add"
		result.Reasons = append(result.Reasons, "基金质量通过且当前仓位低于建议下限")
	default:
		result.Action = "hold"
		result.Reasons = append(result.Reasons, "当前仓位仍在规则建议区间附近")
	}
	if result.Action == "add" || result.Action == "reduce" {
		amount := position.PortfolioValue*(minTarget+maxTarget)/2 - position.MarketValue
		result.SuggestedAmount = &amount
	}
	return result
}

func SortAdvice(items []FundAdvice) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Action == "data_insufficient" && items[j].Action != "data_insufficient" {
			return false
		}
		if items[j].Action == "data_insufficient" && items[i].Action != "data_insufficient" {
			return true
		}
		if items[i].Score == items[j].Score {
			return items[i].Confidence > items[j].Confidence
		}
		return items[i].Score > items[j].Score
	})
}

func ruleScore(fund domain.Fund) (float64, float64) {
	m := fund.Analysis.Metrics
	type component struct {
		value     *float64
		weight    float64
		normalize func(float64) float64
	}
	components := []component{
		{fund.Analysis.ResearchScore, .4, func(v float64) float64 { return clamp(v, 0, 100) }},
		{m.Sharpe, .2, func(v float64) float64 { return clamp((v+.5)/2*100, 0, 100) }},
		{m.MaxDrawdown, .2, func(v float64) float64 { return clamp((v+.6)/.6*100, 0, 100) }},
		{m.Positive90DRatio, .1, func(v float64) float64 { return clamp(v*100, 0, 100) }},
		{m.Rolling1YMedian, .1, func(v float64) float64 { return clamp((v+.2)/.5*100, 0, 100) }},
	}
	total, weight := 0.0, 0.0
	for _, item := range components {
		if item.value == nil {
			continue
		}
		total += item.normalize(*item.value) * item.weight
		weight += item.weight
	}
	if weight == 0 {
		return 0, 0
	}
	return total / weight, weight
}

func targetBand(score float64) (float64, float64) {
	switch {
	case score >= 75:
		return .08, .15
	case score >= 60:
		return .05, .10
	case score >= 45:
		return .02, .08
	default:
		return 0, .04
	}
}

func scoreReason(score float64) string {
	switch {
	case score >= 80:
		return "同类综合研究分位较高"
	case score >= 60:
		return "同类综合研究评分处于中上区间"
	default:
		return "同类综合研究评分优势不明显"
	}
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
