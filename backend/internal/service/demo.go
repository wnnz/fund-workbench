package service

import (
	"context"
	"math"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/provider"
	"fundanalysis/backend/internal/store"
)

func SeedDemo(ctx context.Context, st *store.Store) error {
	now := time.Now().UTC().Truncate(24 * time.Hour)
	definitions := []struct {
		code, name, category, company, manager string
		phase                                  float64
	}{
		{"990001", "演示成长混合", "混合型", "演示基金公司", "示例经理", 0},
		{"990002", "演示宽基指数联接A", "指数型", "演示基金公司", "示例经理", .8},
		{"990003", "演示消费主题指数A", "指数型", "演示基金公司", "示例经理", 1.7},
		{"990004", "演示科技主题指数A", "指数型", "演示基金公司", "示例经理", 2.5},
	}
	for index, definition := range definitions {
		start := now.AddDate(0, 0, -1099)
		established := start.AddDate(-3, 0, 0)
		fund := domain.Fund{Code: definition.code, Name: definition.name, FamilyKey: provider.FamilyKey(definition.name), Category: definition.category, FundCompany: definition.company, Manager: definition.manager, EstablishedOn: &established, Source: "demo", DataAsOf: &now, Fees: map[string]any{"management": "演示数据"}}
		if _, err := st.UpsertFunds(ctx, []domain.Fund{fund}); err != nil {
			return err
		}
		id, err := st.FundIDByCode(ctx, definition.code)
		if err != nil {
			return err
		}
		points := make([]domain.NavPoint, 0, 1100)
		value := 1 + float64(index)*.08
		previous := value
		for i := 0; i < 1100; i++ {
			phase := (i/90 + index) % 2
			daily := .0022
			if phase == 1 {
				daily = -.0015
			}
			daily += math.Sin(float64(i)*.17+definition.phase) * .00035
			value *= 1 + daily
			unit, accum := value, value
			dailyReturn := value/previous - 1
			if i == 0 {
				dailyReturn = 0
			}
			date := start.AddDate(0, 0, i)
			points = append(points, domain.NavPoint{Date: date, UnitNAV: &unit, AccumNAV: &accum, DailyReturn: &dailyReturn, Source: "demo"})
			previous = value
		}
		if err = st.UpsertNav(ctx, id, points); err != nil {
			return err
		}
		metrics := analytics.CalculateMetrics(points)
		score := float64(58 + index*8)
		analysis := domain.AnalysisSnapshot{AsOf: now, Metrics: metrics, ResearchScore: &score, ScoreComponents: map[string]float64{"demo": score}, Coverage: "deep", Source: "demo"}
		model := analytics.Predict20Day(points, now)
		if err = st.SaveAnalysis(ctx, id, analysis, model); err != nil {
			return err
		}
		ranking := domain.RankingSnapshot{AsOf: now, UnitNAV: points[len(points)-1].UnitNAV, DailyReturn: points[len(points)-1].DailyReturn, Return1M: metrics.Return1M, Return3M: metrics.Return3M, Return6M: metrics.Return6M, Return1Y: metrics.Return1Y, Return3Y: metrics.Return3Y, FeeText: "演示"}
		if err = st.UpsertRanking(ctx, id, ranking, "demo"); err != nil {
			return err
		}
		holdings := []domain.Holding{{ReportPeriod: "2026年1季度", SecurityCode: "600519", SecurityName: "贵州茅台", PositionRank: 1, Weight: demoFloat(.082 - float64(index)*.004), MarketValue: demoFloat(18500), Source: "demo"}, {ReportPeriod: "2026年1季度", SecurityCode: "300750", SecurityName: "宁德时代", PositionRank: 2, Weight: demoFloat(.071), MarketValue: demoFloat(16200), Source: "demo"}, {ReportPeriod: "2026年1季度", SecurityCode: "300308", SecurityName: "中际旭创", PositionRank: 3, Weight: demoFloat(.058 + float64(index)*.003), MarketValue: demoFloat(13100), Source: "demo"}}
		if err = st.UpsertHoldings(ctx, id, holdings); err != nil {
			return err
		}
		industries := []domain.IndustryAllocation{{AsOf: now, Industry: "制造业", Weight: demoFloat(.54), MarketValue: demoFloat(121000), Source: "demo"}, {AsOf: now, Industry: "信息技术服务业", Weight: demoFloat(.16), MarketValue: demoFloat(35800), Source: "demo"}, {AsOf: now, Industry: "金融业", Weight: demoFloat(.09), MarketValue: demoFloat(20200), Source: "demo"}}
		if err = st.UpsertIndustries(ctx, id, industries); err != nil {
			return err
		}
	}
	return nil
}

func demoFloat(value float64) *float64 { return &value }
