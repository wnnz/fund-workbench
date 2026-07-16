package api

import (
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
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	MarketValue float64                `json:"marketValue"`
	Items       []analytics.FundAdvice `json:"items"`
}

type advicePayload struct {
	GeneratedAt   time.Time              `json:"generatedAt"`
	MethodVersion string                 `json:"methodVersion"`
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
	userID := currentUser(r).ID
	page, err := s.store.SearchFunds(r.Context(), userID, store.FundFilter{Sort: "score_desc", Page: 1, PageSize: 100})
	if err != nil {
		mapStoreError(w, err)
		return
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
		Disclaimer:    "研究建议基于历史净值、公开披露与模拟持仓生成，不构成收益承诺或自动交易指令。",
		Opportunities: opportunities,
		Methodology: adviceMethodology{
			QualityWeight: 60, RiskWeight: 20, StabilityWeight: 20,
			Rules: []string{"同类基金分别比较", "数据超过10天或观察不足时否决积极建议", "单只基金仓位上限25%", "风险贡献超过35%时提示减仓", "同基金不同份额类别仅展示一个候选"},
		},
		Coverage: adviceCoverage{UniverseCount: page.Total, AnalyzedCount: analyzedCount},
	}

	portfolioID := strings.TrimSpace(r.URL.Query().Get("portfolioId"))
	if portfolioID != "" {
		portfolio, err := s.buildPortfolioAdvice(r, userID, portfolioID, now)
		if err != nil {
			mapStoreError(w, err)
			return
		}
		payload.Portfolio = portfolio
	}
	writeJSON(w, http.StatusOK, payload, &meta{Source: "rules", DataAsOf: now.Format("2006-01-02"), Coverage: "public_data_and_simulated_portfolio"})
}

func (s *Server) buildPortfolioAdvice(r *http.Request, userID, portfolioID string, now time.Time) (*portfolioAdvice, error) {
	detail, err := s.store.PortfolioDetail(r.Context(), userID, portfolioID)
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
		if overlaps, overlapErr := s.store.HoldingsOverlap(r.Context(), userID, codes); overlapErr == nil {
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
	for _, position := range positions {
		code, _ := position["fundCode"].(string)
		fund, fundErr := s.store.GetFund(r.Context(), userID, code)
		if fundErr != nil {
			continue
		}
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
		items = append(items, analytics.EvaluateFund(fund, context, now))
	}
	analytics.SortAdvice(items)

	result := &portfolioAdvice{ID: portfolioID, MarketValue: marketValue, Items: items}
	if p, ok := portfolioMap.(domain.Portfolio); ok {
		result.Name = p.Name
	} else if p, ok := portfolioMap.(map[string]any); ok {
		result.Name, _ = p["name"].(string)
	} else {
		result.Name = "模拟组合"
	}
	return result, nil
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
