package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
)

type FundFilter struct {
	Query         string
	Category      string
	WatchlistOnly bool
	Manager       string
	Company       string
	MinReturn1Y   *float64
	MaxDrawdown   *float64
	MinSharpe     *float64
	MinScore      *float64
	MinSize       *float64
	MaxSize       *float64
	MinAgeYears   *int
	Sort          string
	Page          int
	PageSize      int
}

type FundPage struct {
	Items    []domain.Fund `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

func (s *Store) UpsertFunds(ctx context.Context, funds []domain.Fund) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	count := 0
	for _, fund := range funds {
		fees, _ := json.Marshal(fund.Fees)
		_, err := tx.ExecContext(ctx, `
			INSERT INTO funds(code,name,family_key,category,pinyin,fund_company,manager,established_on,latest_size,benchmark,fees,source,data_as_of)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
			ON CONFLICT(code) DO UPDATE SET
			name=CASE WHEN EXCLUDED.name IN ('','--','---') THEN funds.name ELSE EXCLUDED.name END,
			family_key=CASE WHEN EXCLUDED.family_key IN ('','--','---') THEN funds.family_key ELSE EXCLUDED.family_key END,
			category=CASE WHEN EXCLUDED.category IN ('','其他','--','---') THEN funds.category ELSE EXCLUDED.category END,
			pinyin=COALESCE(NULLIF(EXCLUDED.pinyin,''),funds.pinyin),
			fund_company=CASE WHEN EXCLUDED.fund_company IN ('','--','---') THEN funds.fund_company ELSE EXCLUDED.fund_company END,
			manager=CASE WHEN EXCLUDED.manager IN ('','--','---') THEN funds.manager ELSE EXCLUDED.manager END,
			established_on=COALESCE(EXCLUDED.established_on,funds.established_on),
			latest_size=COALESCE(EXCLUDED.latest_size,funds.latest_size),
			benchmark=COALESCE(NULLIF(EXCLUDED.benchmark,''),funds.benchmark),
			fees=CASE WHEN EXCLUDED.fees='{}'::jsonb THEN funds.fees ELSE EXCLUDED.fees END,
			source=EXCLUDED.source, data_as_of=COALESCE(EXCLUDED.data_as_of,funds.data_as_of), updated_at=NOW()`,
			fund.Code, fund.Name, fund.FamilyKey, fund.Category, fund.Pinyin, nullableString(fund.FundCompany), nullableString(fund.Manager),
			fund.EstablishedOn, fund.LatestSize, nullableString(fund.Benchmark), fees, fund.Source, fund.DataAsOf)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, tx.Commit()
}

func (s *Store) SearchFunds(ctx context.Context, userID string, filter FundFilter) (FundPage, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 25
	}
	query := strings.TrimSpace(filter.Query)
	pattern := "%" + query + "%"
	managerPattern := "%" + strings.TrimSpace(filter.Manager) + "%"
	companyPattern := "%" + strings.TrimSpace(filter.Company) + "%"
	where := ` WHERE ($2='' OR f.code ILIKE $3 OR f.name ILIKE $3 OR COALESCE(f.pinyin,'') ILIKE $3)
		AND ($4='' OR f.category=$4) AND (NOT $5 OR w.user_id IS NOT NULL)
		AND ($6='' OR COALESCE(f.manager,'') ILIKE $7) AND ($8='' OR COALESCE(f.fund_company,'') ILIKE $9)
		AND ($10::float8 IS NULL OR r.return_1y >= $10) AND ($11::float8 IS NULL OR (a.metrics->>'maxDrawdown')::float8 >= $11)
		AND ($12::float8 IS NULL OR (a.metrics->>'sharpe')::float8 >= $12) AND ($13::float8 IS NULL OR a.research_score >= $13)
		AND ($14::float8 IS NULL OR f.latest_size >= $14) AND ($15::float8 IS NULL OR f.latest_size <= $15)
		AND ($16::int IS NULL OR f.established_on <= CURRENT_DATE - ($16 * INTERVAL '1 year'))`
	args := []any{userID, query, pattern, filter.Category, filter.WatchlistOnly, filter.Manager, managerPattern, filter.Company, companyPattern, filter.MinReturn1Y, filter.MaxDrawdown, filter.MinSharpe, filter.MinScore, filter.MinSize, filter.MaxSize, filter.MinAgeYears}
	var total int
	countSQL := `SELECT COUNT(*) FROM funds f
		LEFT JOIN LATERAL (SELECT * FROM ranking_snapshots rr WHERE rr.fund_id=f.id ORDER BY rr.as_of DESC LIMIT 1) r ON TRUE
		LEFT JOIN LATERAL (SELECT * FROM analysis_snapshots aa WHERE aa.fund_id=f.id ORDER BY aa.as_of DESC LIMIT 1) a ON TRUE
		LEFT JOIN watchlist_items w ON w.fund_id=f.id AND w.user_id=$1` + where
	err := s.db.QueryRowContext(ctx, countSQL, args...).Scan(&total)
	if err != nil {
		return FundPage{}, err
	}

	order := map[string]string{"return1y_asc": "r.return_1y ASC NULLS LAST", "drawdown_desc": "(a.metrics->>'maxDrawdown')::float8 DESC NULLS LAST", "sharpe_desc": "(a.metrics->>'sharpe')::float8 DESC NULLS LAST", "score_desc": "a.research_score DESC NULLS LAST", "size_desc": "f.latest_size DESC NULLS LAST", "size_asc": "f.latest_size ASC NULLS LAST"}[filter.Sort]
	if order == "" {
		order = "r.return_1y DESC NULLS LAST"
	}
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := s.db.QueryContext(ctx, fundSelectSQL+where+" ORDER BY "+order+", f.code LIMIT $17 OFFSET $18", args...)
	if err != nil {
		return FundPage{}, err
	}
	defer rows.Close()
	items, err := scanFunds(rows)
	return FundPage{Items: items, Total: total, Page: filter.Page, PageSize: filter.PageSize}, err
}

func (s *Store) GetFund(ctx context.Context, userID, code string) (domain.Fund, error) {
	row := s.db.QueryRowContext(ctx, fundSelectSQL+` WHERE f.code=$2`, userID, code)
	fund, err := scanFund(row)
	if errors.Is(err, sql.ErrNoRows) {
		return fund, ErrNotFound
	}
	if err != nil {
		return fund, err
	}
	analysis, _ := s.GetLatestAnalysis(ctx, fund.ID)
	if analysis.AsOf.IsZero() == false {
		fund.Analysis = &analysis
	}
	return fund, nil
}

const fundSelectSQL = `
	SELECT f.id,f.code,f.name,f.family_key,f.category,COALESCE(f.pinyin,''),COALESCE(f.fund_company,''),COALESCE(f.manager,''),
	       f.established_on,f.latest_size,COALESCE(f.benchmark,''),f.fees,f.source,f.data_as_of,
	       r.as_of,r.unit_nav,r.daily_return,r.return_1w,r.return_1m,r.return_3m,r.return_6m,r.return_1y,r.return_2y,r.return_3y,r.return_ytd,r.return_since,COALESCE(r.fee_text,''),
	       w.alipay_confirmed_at,COALESCE(w.note,''),COALESCE(w.group_name,''),COALESCE(w.tags,'[]'::jsonb),w.rating,COALESCE(w.research_status,''),
	       a.as_of,a.metrics,a.research_score,a.score_components,COALESCE(a.coverage,''),COALESCE(a.source,'')
	FROM funds f
	LEFT JOIN LATERAL (SELECT * FROM ranking_snapshots rr WHERE rr.fund_id=f.id ORDER BY rr.as_of DESC LIMIT 1) r ON TRUE
	LEFT JOIN LATERAL (SELECT * FROM analysis_snapshots aa WHERE aa.fund_id=f.id ORDER BY aa.as_of DESC LIMIT 1) a ON TRUE
	LEFT JOIN watchlist_items w ON w.fund_id=f.id AND w.user_id=$1`

type scanner interface {
	Scan(dest ...any) error
}

func scanFund(row scanner) (domain.Fund, error) {
	var fund domain.Fund
	var established, dataAsOf, rankingAsOf, alipay, analysisAsOf sql.NullTime
	var latestSize, unitNAV, dailyReturn, r1w, r1m, r3m, r6m, r1y, r2y, r3y, ytd, since, researchScore sql.NullFloat64
	var fees, tags, analysisMetrics, scoreComponents []byte
	var feeText, note, groupName, researchStatus, analysisCoverage, analysisSource string
	var rating sql.NullInt64
	err := row.Scan(
		&fund.ID, &fund.Code, &fund.Name, &fund.FamilyKey, &fund.Category, &fund.Pinyin, &fund.FundCompany, &fund.Manager,
		&established, &latestSize, &fund.Benchmark, &fees, &fund.Source, &dataAsOf,
		&rankingAsOf, &unitNAV, &dailyReturn, &r1w, &r1m, &r3m, &r6m, &r1y, &r2y, &r3y, &ytd, &since, &feeText,
		&alipay, &note, &groupName, &tags, &rating, &researchStatus,
		&analysisAsOf, &analysisMetrics, &researchScore, &scoreComponents, &analysisCoverage, &analysisSource)
	if err != nil {
		return fund, err
	}
	if established.Valid {
		fund.EstablishedOn = &established.Time
	}
	if dataAsOf.Valid {
		fund.DataAsOf = &dataAsOf.Time
	}
	if latestSize.Valid {
		fund.LatestSize = floatPtr(latestSize.Float64)
	}
	_ = json.Unmarshal(fees, &fund.Fees)
	if rankingAsOf.Valid {
		fund.Ranking = &domain.RankingSnapshot{AsOf: rankingAsOf.Time, UnitNAV: nullFloat(unitNAV), DailyReturn: nullFloat(dailyReturn), Return1W: nullFloat(r1w), Return1M: nullFloat(r1m), Return3M: nullFloat(r3m), Return6M: nullFloat(r6m), Return1Y: nullFloat(r1y), Return2Y: nullFloat(r2y), Return3Y: nullFloat(r3y), ReturnYTD: nullFloat(ytd), ReturnSince: nullFloat(since), FeeText: feeText}
	}
	if alipay.Valid || note != "" || groupName != "" {
		fund.Watchlist = &domain.WatchlistMetadata{Note: note, GroupName: groupName, ResearchStatus: researchStatus}
		_ = json.Unmarshal(tags, &fund.Watchlist.Tags)
		if rating.Valid {
			value := int(rating.Int64)
			fund.Watchlist.Rating = &value
		}
		if alipay.Valid {
			fund.Watchlist.AlipayConfirmedAt = &alipay.Time
		}
	}
	if analysisAsOf.Valid {
		analysis := domain.AnalysisSnapshot{AsOf: analysisAsOf.Time, Coverage: analysisCoverage, Source: analysisSource}
		_ = json.Unmarshal(analysisMetrics, &analysis.Metrics)
		_ = json.Unmarshal(scoreComponents, &analysis.ScoreComponents)
		analysis.ResearchScore = nullFloat(researchScore)
		fund.Analysis = &analysis
	}
	return fund, nil
}

func scanFunds(rows *sql.Rows) ([]domain.Fund, error) {
	result := make([]domain.Fund, 0)
	for rows.Next() {
		fund, err := scanFund(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, fund)
	}
	return result, rows.Err()
}

func (s *Store) UpsertNav(ctx context.Context, fundID int64, points []domain.NavPoint) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if len(points) > 0 {
		if _, err = tx.ExecContext(ctx, `DELETE FROM fund_nav WHERE fund_id=$1`, fundID); err != nil {
			return err
		}
	}
	var latest time.Time
	for _, point := range points {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO fund_nav(fund_id,nav_date,unit_nav,accum_nav,daily_return,source)
			VALUES($1,$2,$3,$4,$5,$6)
			ON CONFLICT(fund_id,nav_date) DO UPDATE SET unit_nav=EXCLUDED.unit_nav,accum_nav=EXCLUDED.accum_nav,daily_return=EXCLUDED.daily_return,source=EXCLUDED.source,fetched_at=NOW()`,
			fundID, point.Date, point.UnitNAV, point.AccumNAV, point.DailyReturn, point.Source)
		if err != nil {
			return err
		}
		if point.Date.After(latest) {
			latest = point.Date
		}
	}
	if !latest.IsZero() {
		if _, err = tx.ExecContext(ctx, `
			UPDATE funds SET data_as_of=CASE WHEN data_as_of IS NULL OR data_as_of<$2 THEN $2 ELSE data_as_of END,updated_at=NOW()
			WHERE id=$1`, fundID, latest); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetNav(ctx context.Context, fundID int64, from *time.Time) ([]domain.NavPoint, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT nav_date,unit_nav,accum_nav,daily_return,source FROM fund_nav
		WHERE fund_id=$1 AND ($2::date IS NULL OR nav_date >= $2) ORDER BY nav_date`, fundID, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.NavPoint
	for rows.Next() {
		var p domain.NavPoint
		var unit, accum, daily sql.NullFloat64
		if err := rows.Scan(&p.Date, &unit, &accum, &daily, &p.Source); err != nil {
			return nil, err
		}
		p.UnitNAV, p.AccumNAV, p.DailyReturn = nullFloat(unit), nullFloat(accum), nullFloat(daily)
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) UpsertRanking(ctx context.Context, fundID int64, r domain.RankingSnapshot, source string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO ranking_snapshots(fund_id,as_of,unit_nav,daily_return,return_1w,return_1m,return_3m,return_6m,return_1y,return_2y,return_3y,return_ytd,return_since,fee_text,source)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		ON CONFLICT(fund_id,as_of) DO UPDATE SET unit_nav=EXCLUDED.unit_nav,daily_return=EXCLUDED.daily_return,return_1w=EXCLUDED.return_1w,return_1m=EXCLUDED.return_1m,return_3m=EXCLUDED.return_3m,return_6m=EXCLUDED.return_6m,return_1y=EXCLUDED.return_1y,return_2y=EXCLUDED.return_2y,return_3y=EXCLUDED.return_3y,return_ytd=EXCLUDED.return_ytd,return_since=EXCLUDED.return_since,fee_text=EXCLUDED.fee_text,source=EXCLUDED.source,fetched_at=NOW()`,
		fundID, r.AsOf, r.UnitNAV, r.DailyReturn, r.Return1W, r.Return1M, r.Return3M, r.Return6M, r.Return1Y, r.Return2Y, r.Return3Y, r.ReturnYTD, r.ReturnSince, r.FeeText, source)
	return err
}

type RankingInput struct {
	Code    string
	Ranking domain.RankingSnapshot
	Source  string
}

func (s *Store) UpsertRankings(ctx context.Context, rows []RankingInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statement, err := tx.PrepareContext(ctx, `
		INSERT INTO ranking_snapshots(fund_id,as_of,unit_nav,daily_return,return_1w,return_1m,return_3m,return_6m,return_1y,return_2y,return_3y,return_ytd,return_since,fee_text,source)
		SELECT id,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15 FROM funds WHERE code=$1
		ON CONFLICT(fund_id,as_of) DO UPDATE SET unit_nav=EXCLUDED.unit_nav,daily_return=EXCLUDED.daily_return,return_1w=EXCLUDED.return_1w,return_1m=EXCLUDED.return_1m,return_3m=EXCLUDED.return_3m,return_6m=EXCLUDED.return_6m,return_1y=EXCLUDED.return_1y,return_2y=EXCLUDED.return_2y,return_3y=EXCLUDED.return_3y,return_ytd=EXCLUDED.return_ytd,return_since=EXCLUDED.return_since,fee_text=EXCLUDED.fee_text,source=EXCLUDED.source,fetched_at=NOW()`)
	if err != nil {
		return err
	}
	defer statement.Close()
	navStatement, err := tx.PrepareContext(ctx, `
		WITH target AS (
			UPDATE funds SET data_as_of=CASE WHEN data_as_of IS NULL OR data_as_of<$2 THEN $2 ELSE data_as_of END,updated_at=NOW()
			WHERE code=$1 RETURNING id
		)
		INSERT INTO fund_nav(fund_id,nav_date,unit_nav,daily_return,source)
		SELECT id,$2,$3,$4,$5 FROM target
		ON CONFLICT(fund_id,nav_date) DO UPDATE SET unit_nav=COALESCE(EXCLUDED.unit_nav,fund_nav.unit_nav),daily_return=COALESCE(EXCLUDED.daily_return,fund_nav.daily_return),source=EXCLUDED.source,fetched_at=NOW()`)
	if err != nil {
		return err
	}
	defer navStatement.Close()
	for _, row := range rows {
		r := row.Ranking
		if _, err = statement.ExecContext(ctx, row.Code, r.AsOf, r.UnitNAV, r.DailyReturn, r.Return1W, r.Return1M, r.Return3M, r.Return6M, r.Return1Y, r.Return2Y, r.Return3Y, r.ReturnYTD, r.ReturnSince, r.FeeText, row.Source); err != nil {
			return err
		}
		if r.UnitNAV != nil || r.DailyReturn != nil {
			if _, err = navStatement.ExecContext(ctx, row.Code, r.AsOf, r.UnitNAV, r.DailyReturn, row.Source); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) SaveAnalysis(ctx context.Context, fundID int64, analysis domain.AnalysisSnapshot, model domain.ModelResult) error {
	metrics, _ := json.Marshal(analysis.Metrics)
	components, _ := json.Marshal(analysis.ScoreComponents)
	contributions, _ := json.Marshal(model.FeatureContributions)
	calibration, _ := json.Marshal(model.Calibration)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO analysis_snapshots(fund_id,as_of,metrics,research_score,score_components,coverage,source)
		VALUES($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT(fund_id,as_of) DO UPDATE SET metrics=EXCLUDED.metrics,research_score=EXCLUDED.research_score,score_components=EXCLUDED.score_components,coverage=EXCLUDED.coverage,source=EXCLUDED.source,created_at=NOW()`,
		fundID, analysis.AsOf, metrics, analysis.ResearchScore, components, analysis.Coverage, analysis.Source)
	if err != nil {
		return err
	}
	trained, parseErr := time.Parse("2006-01-02", model.TrainedThrough)
	if parseErr != nil {
		trained = analysis.AsOf
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO model_runs(fund_id,trained_through,status,reason,sample_count,auc,brier,baseline_brier,probability_up,return_p10,return_p50,return_p90,feature_contributions,model_version,calibration)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		fundID, trained, model.Status, model.Reason, model.SampleCount, model.AUC, model.Brier, model.BaselineBrier, model.ProbabilityUp, model.ReturnP10, model.ReturnP50, model.ReturnP90, contributions, model.ModelVersion, calibration)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetLatestAnalysis(ctx context.Context, fundID int64) (domain.AnalysisSnapshot, error) {
	var result domain.AnalysisSnapshot
	var metrics, components []byte
	var score sql.NullFloat64
	err := s.db.QueryRowContext(ctx, `
		SELECT as_of,metrics,research_score,score_components,coverage,source
		FROM analysis_snapshots WHERE fund_id=$1 ORDER BY as_of DESC LIMIT 1`, fundID).Scan(&result.AsOf, &metrics, &score, &components, &result.Coverage, &result.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrNotFound
	}
	if err != nil {
		return result, err
	}
	_ = json.Unmarshal(metrics, &result.Metrics)
	_ = json.Unmarshal(components, &result.ScoreComponents)
	if score.Valid {
		result.ResearchScore = floatPtr(score.Float64)
	}
	return result, nil
}

func (s *Store) GetLatestModel(ctx context.Context, fundID int64) (domain.ModelResult, error) {
	var result domain.ModelResult
	var trained time.Time
	var auc, brier, base, prob, p10, p50, p90 sql.NullFloat64
	var contributions, calibration []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT trained_through,status,COALESCE(reason,''),sample_count,auc,brier,baseline_brier,probability_up,return_p10,return_p50,return_p90,feature_contributions,model_version,calibration
		FROM model_runs WHERE fund_id=$1 ORDER BY created_at DESC LIMIT 1`, fundID).Scan(&trained, &result.Status, &result.Reason, &result.SampleCount, &auc, &brier, &base, &prob, &p10, &p50, &p90, &contributions, &result.ModelVersion, &calibration)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrNotFound
	}
	if err != nil {
		return result, err
	}
	result.TrainedThrough = trained.Format("2006-01-02")
	result.AUC, result.Brier, result.BaselineBrier, result.ProbabilityUp = nullFloat(auc), nullFloat(brier), nullFloat(base), nullFloat(prob)
	result.ReturnP10, result.ReturnP50, result.ReturnP90 = nullFloat(p10), nullFloat(p50), nullFloat(p90)
	_ = json.Unmarshal(contributions, &result.FeatureContributions)
	_ = json.Unmarshal(calibration, &result.Calibration)
	return result, nil
}

func (s *Store) SetWatchlist(ctx context.Context, userID string, fundID int64, confirmed bool, note string) error {
	var confirmedAt any
	if confirmed {
		confirmedAt = time.Now()
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO watchlist_items(user_id,fund_id,alipay_confirmed_at,note)
		VALUES($1,$2,$3,$4)
		ON CONFLICT(user_id,fund_id) DO UPDATE SET alipay_confirmed_at=$3,note=$4,updated_at=NOW()`, userID, fundID, confirmedAt, strings.TrimSpace(note))
	return err
}

func (s *Store) UpdateWatchlist(ctx context.Context, userID string, fundID int64, confirmed bool, meta domain.WatchlistMetadata) error {
	var confirmedAt any
	if confirmed {
		confirmedAt = time.Now()
	}
	tags, _ := json.Marshal(meta.Tags)
	if meta.GroupName == "" {
		meta.GroupName = "重点观察"
	}
	if meta.ResearchStatus == "" {
		meta.ResearchStatus = "watching"
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO watchlist_items(user_id,fund_id,alipay_confirmed_at,note,group_name,tags,rating,research_status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(user_id,fund_id) DO UPDATE SET
		alipay_confirmed_at=COALESCE($3,watchlist_items.alipay_confirmed_at),note=$4,group_name=$5,tags=$6,rating=$7,research_status=$8,updated_at=NOW()`,
		userID, fundID, confirmedAt, strings.TrimSpace(meta.Note), strings.TrimSpace(meta.GroupName), tags, meta.Rating, meta.ResearchStatus)
	return err
}

func (s *Store) RemoveWatchlist(ctx context.Context, userID string, fundID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM watchlist_items WHERE user_id=$1 AND fund_id=$2`, userID, fundID)
	return err
}

func (s *Store) FundIDByCode(ctx context.Context, code string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM funds WHERE code=$1`, code).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
func floatPtr(value float64) *float64 { return &value }
func nullFloat(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return floatPtr(value.Float64)
}

func (s *Store) GetHoldings(ctx context.Context, fundID int64) ([]domain.Holding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT report_period,security_code,security_name,COALESCE(position_rank,0),weight,shares,market_value,source FROM fund_holdings WHERE fund_id=$1 ORDER BY report_period DESC,position_rank LIMIT 50`, fundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.Holding
	for rows.Next() {
		var h domain.Holding
		var w, sh, mv sql.NullFloat64
		if err := rows.Scan(&h.ReportPeriod, &h.SecurityCode, &h.SecurityName, &h.PositionRank, &w, &sh, &mv, &h.Source); err != nil {
			return nil, err
		}
		h.Weight, h.Shares, h.MarketValue = nullFloat(w), nullFloat(sh), nullFloat(mv)
		result = append(result, h)
	}
	return result, rows.Err()
}

func (s *Store) GetIndustries(ctx context.Context, fundID int64) ([]domain.IndustryAllocation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT as_of,industry,weight,market_value,source FROM industry_allocations WHERE fund_id=$1 ORDER BY as_of DESC,weight DESC LIMIT 30`, fundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.IndustryAllocation
	for rows.Next() {
		var a domain.IndustryAllocation
		var w, mv sql.NullFloat64
		if err := rows.Scan(&a.AsOf, &a.Industry, &w, &mv, &a.Source); err != nil {
			return nil, err
		}
		a.Weight, a.MarketValue = nullFloat(w), nullFloat(mv)
		result = append(result, a)
	}
	return result, rows.Err()
}

func (s *Store) UpsertHoldings(ctx context.Context, fundID int64, holdings []domain.Holding) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, h := range holdings {
		_, err = tx.ExecContext(ctx, `INSERT INTO fund_holdings(fund_id,report_period,security_code,security_name,position_rank,weight,shares,market_value,source) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(fund_id,report_period,security_code) DO UPDATE SET security_name=EXCLUDED.security_name,position_rank=EXCLUDED.position_rank,weight=EXCLUDED.weight,shares=EXCLUDED.shares,market_value=EXCLUDED.market_value,source=EXCLUDED.source,fetched_at=NOW()`, fundID, h.ReportPeriod, h.SecurityCode, h.SecurityName, h.PositionRank, h.Weight, h.Shares, h.MarketValue, h.Source)
		if err != nil {
			return fmt.Errorf("upsert holding: %w", err)
		}
	}
	return tx.Commit()
}

func (s *Store) UpsertIndustries(ctx context.Context, fundID int64, items []domain.IndustryAllocation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range items {
		_, err = tx.ExecContext(ctx, `INSERT INTO industry_allocations(fund_id,as_of,industry,weight,market_value,source) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(fund_id,as_of,industry) DO UPDATE SET weight=EXCLUDED.weight,market_value=EXCLUDED.market_value,source=EXCLUDED.source,fetched_at=NOW()`, fundID, item.AsOf, item.Industry, item.Weight, item.MarketValue, item.Source)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListWatchlistFundCodes(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT f.code FROM watchlist_items w JOIN funds f ON f.id=w.fund_id ORDER BY f.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		result = append(result, code)
	}
	return result, rows.Err()
}

func (s *Store) ListResearchFundCodes(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT f.code
		FROM funds f
		WHERE EXISTS (SELECT 1 FROM analysis_snapshots a WHERE a.fund_id=f.id)
		   OR EXISTS (SELECT 1 FROM watchlist_items w WHERE w.fund_id=f.id)
		ORDER BY f.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		result = append(result, code)
	}
	return result, rows.Err()
}

func (s *Store) LatestAnalysesByCategory(ctx context.Context, category string) ([]PeerMetricRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT f.id,a.metrics FROM funds f JOIN LATERAL(SELECT metrics FROM analysis_snapshots aa WHERE aa.fund_id=f.id ORDER BY as_of DESC LIMIT 1)a ON TRUE WHERE f.category=$1`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []PeerMetricRow
	for rows.Next() {
		var row PeerMetricRow
		var body []byte
		if err := rows.Scan(&row.FundID, &body); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &row.Metrics); err == nil {
			result = append(result, row)
		}
	}
	return result, rows.Err()
}

type PeerMetricRow struct {
	FundID  int64
	Metrics domain.Metrics
}

func (s *Store) UpdateResearchScore(ctx context.Context, fundID int64, score float64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE analysis_snapshots SET research_score=$2 WHERE id=(SELECT id FROM analysis_snapshots WHERE fund_id=$1 ORDER BY as_of DESC LIMIT 1)`, fundID, score)
	return err
}
