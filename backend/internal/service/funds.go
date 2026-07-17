package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/provider"
	"fundanalysis/backend/internal/store"
)

type FundService struct {
	Store    *store.Store
	Provider provider.Provider
}

func (s *FundService) SyncUniverse(ctx context.Context, progress func(int, string)) error {
	progress(5, "正在获取场外基金列表")
	funds, err := s.Provider.ListFunds(ctx)
	if err != nil {
		return err
	}
	progress(35, fmt.Sprintf("获取到 %d 只基金，正在写入", len(funds)))
	count, err := s.Store.UpsertFunds(ctx, funds)
	if err != nil {
		return err
	}
	progress(100, fmt.Sprintf("已同步 %d 只基金", count))
	return nil
}

func (s *FundService) SyncRankings(ctx context.Context, progress func(int, string)) error {
	progress(5, "正在获取开放式基金排行")
	rows, err := s.Provider.Rankings(ctx)
	if err != nil {
		return err
	}
	funds := make([]domain.Fund, 0, len(rows))
	rankingInputs := make([]store.RankingInput, 0, len(rows))
	for _, row := range rows {
		funds = append(funds, row.Fund)
		rankingInputs = append(rankingInputs, store.RankingInput{Code: row.Fund.Code, Ranking: row.Ranking, Source: row.Fund.Source})
	}
	if _, err = s.Store.UpsertFunds(ctx, funds); err != nil {
		return err
	}
	progress(55, fmt.Sprintf("正在写入 %d 条排行", len(rows)))
	if err = s.Store.UpsertRankings(ctx, rankingInputs); err != nil {
		return err
	}
	progress(100, fmt.Sprintf("已同步 %d 条排行", len(rows)))
	return nil
}

func (s *FundService) RefreshFund(ctx context.Context, code string, progress func(int, string)) error {
	_, err := s.refreshFund(ctx, code, progress, true)
	return err
}

func (s *FundService) refreshFund(ctx context.Context, code string, progress func(int, string), recalculateScore bool) (string, error) {
	id, err := s.Store.FundIDByCode(ctx, code)
	if errors.Is(err, store.ErrNotFound) {
		progress(5, "基金尚未入库，正在同步基金全集")
		if err = s.SyncUniverse(ctx, func(int, string) {}); err != nil {
			return "", err
		}
		id, err = s.Store.FundIDByCode(ctx, code)
	}
	if err != nil {
		return "", err
	}
	progress(12, "正在更新基金资料")
	category := "其他"
	if profile, profileErr := s.Provider.Profile(ctx, code); profileErr == nil {
		category = profile.Category
		fund := domain.Fund{Code: code, Name: profile.Name, FamilyKey: provider.FamilyKey(profile.Name), Category: profile.Category, FundCompany: profile.FundCompany, Manager: profile.Manager, EstablishedOn: profile.EstablishedOn, LatestSize: profile.LatestSize, Benchmark: profile.Benchmark, Fees: profile.Fees, Source: s.Provider.Name()}
		if _, err = s.Store.UpsertFunds(ctx, []domain.Fund{fund}); err != nil {
			return category, err
		}
	}
	progress(28, "正在更新历史净值")
	points, err := s.Provider.NAV(ctx, code)
	if err != nil {
		return category, err
	}
	if err = s.Store.UpsertNav(ctx, id, points); err != nil {
		return category, err
	}
	progress(64, "正在更新季度持仓")
	for _, year := range []int{time.Now().Year(), time.Now().Year() - 1} {
		if holdings, holdingErr := s.Provider.Holdings(ctx, code, year); holdingErr == nil {
			_ = s.Store.UpsertHoldings(ctx, id, holdings)
		}
		if industries, industryErr := s.Provider.Industries(ctx, code, year); industryErr == nil {
			_ = s.Store.UpsertIndustries(ctx, id, industries)
		}
	}
	progress(78, "正在计算风险指标与实验模型")
	analysis := domain.AnalysisSnapshot{AsOf: points[len(points)-1].Date, Metrics: analytics.CalculateMetrics(points), Coverage: "deep", Source: s.Provider.Name(), ScoreComponents: map[string]float64{}}
	model := analytics.Predict20Day(points, time.Now())
	if err = s.Store.SaveAnalysis(ctx, id, analysis, model); err != nil {
		return category, err
	}
	if recalculateScore {
		_ = s.RecalculateCategoryScores(ctx, category)
	}
	progress(100, "基金分析已更新")
	return category, nil
}

func (s *FundService) RecalculateCategoryScores(ctx context.Context, category string) error {
	if category == "" || category == "其他" {
		return nil
	}
	rows, err := s.Store.LatestAnalysesByCategory(ctx, category)
	if err != nil {
		return err
	}
	peers := make([]analytics.PeerMetric, 0, len(rows))
	for _, row := range rows {
		peers = append(peers, analytics.PeerMetric{ID: row.FundID, Metrics: row.Metrics})
	}
	scores := analytics.ComputePeerScores(peers)
	for id, score := range scores {
		_ = s.Store.UpdateResearchScore(ctx, id, score)
	}
	return nil
}

func (s *FundService) RefreshWatchlist(ctx context.Context, progress func(int, string)) error {
	codes, err := s.Store.ListWatchlistFundCodes(ctx)
	if err != nil {
		return err
	}
	if len(codes) == 0 {
		progress(100, "自选列表为空")
		return nil
	}
	for i, code := range codes {
		_ = s.RefreshFund(ctx, code, func(int, string) {})
		progress(int(float64(i+1)/float64(len(codes))*100), fmt.Sprintf("已更新 %s", code))
	}
	return nil
}

func (s *FundService) RefreshAdviceCandidates(ctx context.Context, progress func(int, string)) error {
	codes, err := s.Store.ListAnalysisCandidateCodes(ctx, 5)
	if err != nil {
		return err
	}
	if len(codes) == 0 {
		progress(100, "近期候选均已分析或排行数据尚未就绪")
		return nil
	}
	succeeded := 0
	for index, code := range codes {
		if err := s.RefreshFund(ctx, code, func(int, string) {}); err == nil {
			succeeded++
		}
		progress(int(float64(index+1)/float64(len(codes))*100), fmt.Sprintf("已分析 %d/%d 只候选基金", index+1, len(codes)))
	}
	if succeeded == 0 {
		return fmt.Errorf("候选基金分析全部失败")
	}
	return nil
}

func (s *FundService) RefreshAllFunds(ctx context.Context, progress func(int, string)) error {
	codes, err := s.Store.ListFundCodesForDeepAnalysis(ctx, 7)
	if err != nil {
		return err
	}
	if len(codes) == 0 {
		progress(100, "所有基金均已在7天内完成深度分析")
		return nil
	}
	succeeded, failed := 0, 0
	dirtyCategories := map[string]bool{}
	for index, code := range codes {
		category, refreshErr := s.refreshFund(ctx, code, func(int, string) {}, false)
		if refreshErr != nil {
			failed++
		} else {
			succeeded++
			if category != "" && category != "其他" {
				dirtyCategories[category] = true
			}
		}
		if succeeded > 0 && succeeded%25 == 0 {
			s.recalculateCategories(ctx, dirtyCategories)
			dirtyCategories = map[string]bool{}
		}
		if index%5 == 0 || index == len(codes)-1 {
			progress(int(float64(index+1)/float64(len(codes))*100), fmt.Sprintf("已处理 %d/%d，成功 %d，失败 %d", index+1, len(codes), succeeded, failed))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	s.recalculateCategories(ctx, dirtyCategories)
	if succeeded == 0 {
		return fmt.Errorf("全部 %d 只基金分析失败", failed)
	}
	progress(100, fmt.Sprintf("全量分析完成，成功 %d，失败 %d；再次运行可重试失败基金", succeeded, failed))
	return nil
}

func (s *FundService) recalculateCategories(ctx context.Context, categories map[string]bool) {
	for category := range categories {
		_ = s.RecalculateCategoryScores(ctx, category)
	}
}
