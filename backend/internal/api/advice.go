package api

import (
	"context"
	"math"
	"net/http"
	"strings"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/store"
)

type adviceMethodology struct {
	QualityWeight   int      `json:"qualityWeight"`
	RiskWeight      int      `json:"riskWeight"`
	StabilityWeight int      `json:"stabilityWeight"`
	Rules           []string `json:"rules"`
}

type portfolioAdvice struct {
	ID             string                   `json:"id"`
	Name           string                   `json:"name"`
	MarketValue    float64                  `json:"marketValue"`
	Items          []analytics.FundAdvice   `json:"items"`
	AllocationPlan analytics.AllocationPlan `json:"allocationPlan"`
}

type advicePayload struct {
	GeneratedAt   time.Time              `json:"generatedAt"`
	MethodVersion string                 `json:"methodVersion"`
	RiskProfile   string                 `json:"riskProfile"`
	Disclaimer    string                 `json:"disclaimer"`
	Opportunities []analytics.FundAdvice `json:"opportunities"`
	Portfolio     *portfolioAdvice       `json:"portfolio,omitempty"`
	Methodology   adviceMethodology      `json:"methodology"`
	Coverage      adviceCoverage         `json:"coverage"`
}

type adviceCoverage struct {
	UniverseCount int `json:"universeCount"`
	AnalyzedCount int `json:"analyzedCount"`
}

func (s *Server) investmentAdvice(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	user := currentUser(r)
	payload, err := s.buildInvestmentAdvicePayload(r.Context(), user.ID, strings.TrimSpace(r.URL.Query().Get("portfolioId")), user.RiskProfile, now)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload, &meta{Source: "rules", DataAsOf: now.Format("2006-01-02"), Coverage: "public_data_and_simulated_portfolio"})
}

func (s *Server) buildInvestmentAdvicePayload(ctx context.Context, userID, portfolioID, riskProfile string, now time.Time) (advicePayload, error) {
	if !domain.ValidRiskProfile(riskProfile) {
		riskProfile = domain.RiskBalanced
	}
	page, err := s.store.SearchFunds(ctx, userID, store.FundFilter{Sort: "score_desc", Page: 1, PageSize: 100})
	if err != nil {
		return advicePayload{}, err
	}

	opportunities := make([]analytics.FundAdvice, 0, 12)
	analyzedCount := 0
	seenFamily := map[string]bool{}
	categoryCount := map[string]int{}
	for _, fund := range page.Items {
		if fund.Analysis != nil {
			analyzedCount++
		}
		family := strings.TrimSpace(fund.FamilyKey)
		if family == "" {
			family = fund.Code
		}
		if seenFamily[family] || categoryCount[fund.Category] >= 3 {
			continue
		}
		item := analytics.EvaluateFund(fund, nil, now)
		if item.Action != "consider_buy" && item.Action != "watch" {
			continue
		}
		seenFamily[family] = true
		categoryCount[fund.Category]++
		opportunities = append(opportunities, item)
		if len(opportunities) == 12 {
			break
		}
	}
	analytics.SortAdvice(opportunities)

	payload := advicePayload{
		GeneratedAt: now, MethodVersion: analytics.AdviceMethodVersion,
		RiskProfile:   riskProfile,
		Disclaimer:    "研究建议基于历史净值、公开披露与模拟持仓生成，不构成收益承诺或自动交易指令。",
		Opportunities: opportunities,
		Methodology: adviceMethodology{
			QualityWeight: 60, RiskWeight: 20, StabilityWeight: 20,
			Rules: []string{"同类基金分别比较", "数据超过10天或观察不足时否决积极建议", "单基金与同类别上限随风险档位调整", "高相关或持仓重合时单基金上限压到8%", "同基金不同份额类别仅展示一个候选"},
		},
		Coverage: adviceCoverage{UniverseCount: page.Total, AnalyzedCount: analyzedCount},
	}

	if portfolioID != "" {
		portfolio, err := s.buildPortfolioAdvice(ctx, userID, portfolioID, riskProfile, opportunities, now)
		if err != nil {
			return advicePayload{}, err
		}
		payload.Portfolio = portfolio
	}
	return payload, nil
}

func (s *Server) buildPortfolioAdvice(ctx context.Context, userID, portfolioID, riskProfile string, opportunities []analytics.FundAdvice, now time.Time) (*portfolioAdvice, error) {
	detail, err := s.store.PortfolioDetail(ctx, userID, portfolioID)
	if err != nil {
		return nil, err
	}
	portfolioMap, _ := detail["portfolio"]
	positions, _ := detail["positions"].([]map[string]any)
	summary, _ := detail["summary"].(map[string]any)
	marketValue := numberValue(summary["marketValue"])

	maxCorrelation := map[string]float64{}
	if rows, ok := detail["correlations"].([]map[string]any); ok {
		for _, row := range rows {
			left, _ := row["left"].(string)
			right, _ := row["right"].(string)
			value, valid := optionalNumber(row["correlation"])
			if !valid {
				continue
			}
			value = math.Abs(value)
			if value > maxCorrelation[left] {
				maxCorrelation[left] = value
			}
			if value > maxCorrelation[right] {
				maxCorrelation[right] = value
			}
		}
	}

	codes := make([]string, 0, len(positions))
	for _, position := range positions {
		if code, ok := position["fundCode"].(string); ok {
			codes = append(codes, code)
		}
	}
	maxOverlap := map[string]float64{}
	if len(codes) >= 2 {
		if overlaps, overlapErr := s.store.HoldingsOverlap(ctx, userID, codes); overlapErr == nil {
			for _, row := range overlaps {
				left, _ := row["left"].(string)
				right, _ := row["right"].(string)
				value := numberValue(row["weightOverlap"])
				if value > maxOverlap[left] {
					maxOverlap[left] = value
				}
				if value > maxOverlap[right] {
					maxOverlap[right] = value
				}
			}
		}
	}

	items := make([]analytics.FundAdvice, 0, len(positions))
	allocationInputs := make([]analytics.AllocationFundInput, 0, len(positions)+len(opportunities))
	existingFamilies := map[string]bool{}
	existingCodes := map[string]bool{}
	for _, position := range positions {
		code, _ := position["fundCode"].(string)
		fund, fundErr := s.store.GetFund(ctx, userID, code)
		if fundErr != nil {
			continue
		}
		existingCodes[code] = true
		family := strings.TrimSpace(fund.FamilyKey)
		if family == "" {
			family = code
		}
		existingFamilies[family] = true
		context := &analytics.PositionContext{
			CurrentWeight: numberValue(position["weight"]), MarketValue: numberValue(position["marketValue"]), PortfolioValue: marketValue,
		}
		if value, ok := optionalNumber(position["riskContribution"]); ok {
			context.RiskContribution = &value
		}
		if value, ok := maxCorrelation[code]; ok {
			context.MaxCorrelation = &value
		}
		if value, ok := maxOverlap[code]; ok {
			context.MaxHoldingOverlap = &value
		}
		item := analytics.EvaluateFund(fund, context, now)
		analytics.ApplyRiskProfile(&item, context, riskProfile)
		items = append(items, item)
		allocationInputs = append(allocationInputs, analytics.AllocationFundInput{
			Advice: item, CurrentWeight: context.CurrentWeight, Existing: true,
			MaxCorrelation: context.MaxCorrelation, MaxHoldingOverlap: context.MaxHoldingOverlap,
		})
	}
	analytics.SortAdvice(items)

	policy := analytics.PolicyForRiskProfile(riskProfile)
	candidateCodes := make([]string, 0, policy.MaxNewCandidates)
	candidateAdvice := make([]analytics.FundAdvice, 0, policy.MaxNewCandidates)
	for _, opportunity := range opportunities {
		if opportunity.Action != "consider_buy" || existingCodes[opportunity.FundCode] || len(candidateAdvice) >= policy.MaxNewCandidates {
			continue
		}
		fund, fundErr := s.store.GetFund(ctx, userID, opportunity.FundCode)
		if fundErr != nil {
			continue
		}
		family := strings.TrimSpace(fund.FamilyKey)
		if family == "" {
			family = fund.Code
		}
		if existingFamilies[family] {
			continue
		}
		existingFamilies[family] = true
		candidateCodes = append(candidateCodes, opportunity.FundCode)
		candidateAdvice = append(candidateAdvice, opportunity)
	}
	constraintCodes := append(append([]string{}, codes...), candidateCodes...)
	allCorrelations, allOverlaps := s.calculateAllocationConstraints(ctx, userID, constraintCodes)
	for index := range allocationInputs {
		if !allocationInputs[index].Existing {
			continue
		}
		code := allocationInputs[index].Advice.FundCode
		if value, ok := allCorrelations[code]; ok {
			correlation := value
			allocationInputs[index].MaxCorrelation = &correlation
		}
		if value, ok := allOverlaps[code]; ok {
			overlap := value
			allocationInputs[index].MaxHoldingOverlap = &overlap
		}
	}
	for index, candidate := range candidateAdvice {
		code := candidateCodes[index]
		var correlation, overlap *float64
		if value, ok := allCorrelations[code]; ok {
			correlation = &value
		}
		if value, ok := allOverlaps[code]; ok {
			overlap = &value
		}
		allocationInputs = append(allocationInputs, analytics.AllocationFundInput{
			Advice: candidate, Existing: false, MaxCorrelation: correlation, MaxHoldingOverlap: overlap,
		})
	}

	result := &portfolioAdvice{
		ID: portfolioID, MarketValue: marketValue, Items: items,
		AllocationPlan: analytics.BuildAllocationPlan(riskProfile, marketValue, allocationInputs),
	}
	if p, ok := portfolioMap.(domain.Portfolio); ok {
		result.Name = p.Name
	} else if p, ok := portfolioMap.(map[string]any); ok {
		result.Name, _ = p["name"].(string)
	} else {
		result.Name = "模拟组合"
	}
	return result, nil
}

func (s *Server) calculateAllocationConstraints(ctx context.Context, userID string, codes []string) (map[string]float64, map[string]float64) {
	correlations := map[string]float64{}
	overlaps := map[string]float64{}
	if len(codes) < 2 {
		return correlations, overlaps
	}
	navByCode := map[string][]domain.NavPoint{}
	for _, code := range codes {
		fundID, err := s.store.FundIDByCode(ctx, code)
		if err != nil {
			continue
		}
		points, err := s.store.GetNav(ctx, fundID, nil)
		if err == nil {
			navByCode[code] = points
		}
	}
	for leftIndex := 0; leftIndex < len(codes); leftIndex++ {
		for rightIndex := leftIndex + 1; rightIndex < len(codes); rightIndex++ {
			left, right := codes[leftIndex], codes[rightIndex]
			stats := analytics.CompareBenchmark(navByCode[left], navByCode[right])
			if stats.Correlation == nil {
				continue
			}
			value := math.Abs(*stats.Correlation)
			if value > correlations[left] {
				correlations[left] = value
			}
			if value > correlations[right] {
				correlations[right] = value
			}
		}
	}
	if rows, err := s.store.HoldingsOverlap(ctx, userID, codes); err == nil {
		for _, row := range rows {
			left, _ := row["left"].(string)
			right, _ := row["right"].(string)
			value := numberValue(row["weightOverlap"])
			if value > overlaps[left] {
				overlaps[left] = value
			}
			if value > overlaps[right] {
				overlaps[right] = value
			}
		}
	}
	return correlations, overlaps
}

func numberValue(value any) float64 {
	number, _ := optionalNumber(value)
	return number
}

func optionalNumber(value any) (float64, bool) {
	switch item := value.(type) {
	case float64:
		return item, true
	case *float64:
		if item != nil {
			return *item, true
		}
	}
	return 0, false
}
