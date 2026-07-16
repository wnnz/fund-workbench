package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"fundanalysis/backend/internal/analytics"
	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

func (s *Store) ListSavedScreens(ctx context.Context, userID string) ([]domain.SavedScreen, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,filters,created_at FROM saved_screens WHERE user_id=$1 ORDER BY name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.SavedScreen{}
	for rows.Next() {
		var item domain.SavedScreen
		var filters []byte
		if err := rows.Scan(&item.ID, &item.Name, &filters, &item.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(filters, &item.Filters)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) SaveScreen(ctx context.Context, userID, name string, filters map[string]any) (domain.SavedScreen, error) {
	body, _ := json.Marshal(filters)
	item := domain.SavedScreen{ID: uuid.NewString(), Name: name, Filters: filters}
	err := s.db.QueryRowContext(ctx, `INSERT INTO saved_screens(id,user_id,name,filters) VALUES($1,$2,$3,$4)
		ON CONFLICT(user_id,name) DO UPDATE SET filters=EXCLUDED.filters,updated_at=NOW()
		RETURNING id,created_at`, item.ID, userID, name, body).Scan(&item.ID, &item.CreatedAt)
	return item, err
}

func (s *Store) DeleteSavedScreen(ctx context.Context, userID, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM saved_screens WHERE id=$1 AND user_id=$2`, id, userID)
	return err
}

func (s *Store) ListAlertRules(ctx context.Context, userID string) ([]domain.AlertRule, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ar.id,COALESCE(f.code,''),COALESCE(f.name,''),ar.name,ar.metric,ar.operator,ar.threshold,ar.enabled,ar.created_at,
		CASE ar.metric WHEN 'dailyReturn' THEN r.daily_return WHEN 'return1y' THEN r.return_1y WHEN 'researchScore' THEN a.research_score
		WHEN 'maxDrawdown' THEN (a.metrics->>'maxDrawdown')::float8 WHEN 'sharpe' THEN (a.metrics->>'sharpe')::float8 END
		FROM alert_rules ar LEFT JOIN funds f ON f.id=ar.fund_id
		LEFT JOIN LATERAL (SELECT * FROM ranking_snapshots rr WHERE rr.fund_id=f.id ORDER BY as_of DESC LIMIT 1) r ON TRUE
		LEFT JOIN LATERAL (SELECT * FROM analysis_snapshots aa WHERE aa.fund_id=f.id ORDER BY as_of DESC LIMIT 1) a ON TRUE
		WHERE ar.user_id=$1 ORDER BY ar.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.AlertRule{}
	for rows.Next() {
		var item domain.AlertRule
		var value sql.NullFloat64
		if err := rows.Scan(&item.ID, &item.FundCode, &item.FundName, &item.Name, &item.Metric, &item.Operator, &item.Threshold, &item.Enabled, &item.CreatedAt, &value); err != nil {
			return nil, err
		}
		item.Value = nullFloat(value)
		if item.Enabled && item.Value != nil {
			item.Triggered = compareValue(*item.Value, item.Operator, item.Threshold)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func compareValue(value float64, operator string, threshold float64) bool {
	switch operator {
	case "gt":
		return value > threshold
	case "gte":
		return value >= threshold
	case "lt":
		return value < threshold
	case "lte":
		return value <= threshold
	}
	return false
}

func (s *Store) CreateAlertRule(ctx context.Context, userID, code string, item domain.AlertRule) (domain.AlertRule, error) {
	item.ID = uuid.NewString()
	var fundID any
	if code != "" {
		id, err := s.FundIDByCode(ctx, code)
		if err != nil {
			return item, err
		}
		fundID = id
		item.FundCode = code
	}
	err := s.db.QueryRowContext(ctx, `INSERT INTO alert_rules(id,user_id,fund_id,name,metric,operator,threshold,enabled)
		VALUES($1,$2,$3,$4,$5,$6,$7,true) RETURNING created_at`, item.ID, userID, fundID, item.Name, item.Metric, item.Operator, item.Threshold).Scan(&item.CreatedAt)
	item.Enabled = true
	return item, err
}

func (s *Store) DeleteAlertRule(ctx context.Context, userID, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM alert_rules WHERE id=$1 AND user_id=$2`, id, userID)
	return err
}

func (s *Store) HoldingsChanges(ctx context.Context, fundID int64) (map[string]any, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT report_period,security_code,security_name,weight FROM fund_holdings WHERE fund_id=$1 ORDER BY report_period DESC,position_rank`, fundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	periods := []string{}
	byPeriod := map[string]map[string]map[string]any{}
	for rows.Next() {
		var period, code, name string
		var weight sql.NullFloat64
		if err := rows.Scan(&period, &code, &name, &weight); err != nil {
			return nil, err
		}
		if _, ok := byPeriod[period]; !ok {
			byPeriod[period] = map[string]map[string]any{}
			periods = append(periods, period)
		}
		byPeriod[period][code] = map[string]any{"code": code, "name": name, "weight": nullFloat(weight)}
	}
	if len(periods) < 2 {
		return map[string]any{"periods": periods, "changes": []any{}}, nil
	}
	latest, previous := byPeriod[periods[0]], byPeriod[periods[1]]
	changes := []map[string]any{}
	for code, current := range latest {
		old, existed := previous[code]
		status := "unchanged"
		delta := numeric(current["weight"]) - numeric(old["weight"])
		if !existed {
			status = "new"
		} else if delta > .001 {
			status = "increased"
		} else if delta < -.001 {
			status = "decreased"
		}
		changes = append(changes, map[string]any{"code": code, "name": current["name"], "status": status, "weight": current["weight"], "previousWeight": old["weight"], "delta": delta})
	}
	for code, old := range previous {
		if _, ok := latest[code]; !ok {
			changes = append(changes, map[string]any{"code": code, "name": old["name"], "status": "exited", "previousWeight": old["weight"], "delta": -numeric(old["weight"])})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		return math.Abs(changes[i]["delta"].(float64)) > math.Abs(changes[j]["delta"].(float64))
	})
	return map[string]any{"periods": periods[:2], "changes": changes}, nil
}

func numeric(value any) float64 {
	if p, ok := value.(*float64); ok && p != nil {
		return *p
	}
	if v, ok := value.(float64); ok {
		return v
	}
	return 0
}

func (s *Store) HoldingsOverlap(ctx context.Context, userID string, codes []string) ([]map[string]any, error) {
	type holdingSet map[string]float64
	sets := map[string]holdingSet{}
	for _, code := range codes {
		id, err := s.FundIDByCode(ctx, code)
		if err != nil {
			continue
		}
		rows, err := s.db.QueryContext(ctx, `SELECT security_code,COALESCE(weight,0) FROM fund_holdings WHERE fund_id=$1 AND report_period=(SELECT MAX(report_period) FROM fund_holdings WHERE fund_id=$1)`, id)
		if err != nil {
			return nil, err
		}
		set := holdingSet{}
		for rows.Next() {
			var security string
			var weight float64
			if err := rows.Scan(&security, &weight); err != nil {
				rows.Close()
				return nil, err
			}
			set[security] = weight
		}
		rows.Close()
		sets[code] = set
	}
	result := []map[string]any{}
	for i := 0; i < len(codes); i++ {
		for j := i + 1; j < len(codes); j++ {
			a, b := sets[codes[i]], sets[codes[j]]
			common := 0
			overlap := 0.0
			union := map[string]bool{}
			for k, w := range a {
				union[k] = true
				if bw, ok := b[k]; ok {
					common++
					overlap += math.Min(w, bw)
				}
			}
			for k := range b {
				union[k] = true
			}
			result = append(result, map[string]any{"left": codes[i], "right": codes[j], "commonCount": common, "unionCount": len(union), "weightOverlap": overlap})
		}
	}
	return result, nil
}

func (s *Store) ModelHistory(ctx context.Context, fundID int64, limit int) ([]domain.ModelResult, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, err := s.db.QueryContext(ctx, `SELECT trained_through,status,COALESCE(reason,''),sample_count,auc,brier,baseline_brier,probability_up,return_p10,return_p50,return_p90,feature_contributions,model_version,calibration FROM model_runs WHERE fund_id=$1 ORDER BY created_at DESC LIMIT $2`, fundID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.ModelResult{}
	for rows.Next() {
		var item domain.ModelResult
		var trained time.Time
		var auc, brier, base, prob, p10, p50, p90 sql.NullFloat64
		var contributions, calibration []byte
		if err := rows.Scan(&trained, &item.Status, &item.Reason, &item.SampleCount, &auc, &brier, &base, &prob, &p10, &p50, &p90, &contributions, &item.ModelVersion, &calibration); err != nil {
			return nil, err
		}
		item.TrainedThrough = trained.Format("2006-01-02")
		item.AUC, item.Brier, item.BaselineBrier, item.ProbabilityUp = nullFloat(auc), nullFloat(brier), nullFloat(base), nullFloat(prob)
		item.ReturnP10, item.ReturnP50, item.ReturnP90 = nullFloat(p10), nullFloat(p50), nullFloat(p90)
		_ = json.Unmarshal(contributions, &item.FeatureContributions)
		_ = json.Unmarshal(calibration, &item.Calibration)
		result = append(result, item)
	}
	if err:=rows.Err();err!=nil{return nil,err}
	points,_:=s.GetNav(ctx,fundID,nil);observations:=analytics.CleanNAV(points)
	for index:=range result{trained,err:=time.Parse("2006-01-02",result[index].TrainedThrough);if err!=nil{continue};position:=sort.Search(len(observations),func(i int)bool{return !observations[i].Date.Before(trained)});if position<len(observations)&&position+20<len(observations){value:=observations[position+20].Value/observations[position].Value-1;up:=value>0;result[index].RealizedReturn=&value;result[index].RealizedUp=&up}}
	return result,nil
}

func (s *Store) DataQuality(ctx context.Context) (map[string]any, error) {
	result := map[string]any{}
	queries := map[string]string{
		"fundCount": "SELECT COUNT(*) FROM funds", "staleFunds": "SELECT COUNT(*) FROM funds WHERE data_as_of IS NULL OR data_as_of<CURRENT_DATE-10", "missingProfile": "SELECT COUNT(*) FROM funds WHERE manager IS NULL OR benchmark IS NULL OR latest_size IS NULL", "analyzedFunds": "SELECT COUNT(DISTINCT fund_id) FROM analysis_snapshots", "holdingFunds": "SELECT COUNT(DISTINCT fund_id) FROM fund_holdings", "failedJobs": "SELECT COUNT(*) FROM sync_jobs WHERE status='failed' AND created_at>NOW()-INTERVAL '30 days'"}
	for key, q := range queries {
		var value int
		if err := s.db.QueryRowContext(ctx, q).Scan(&value); err != nil {
			return nil, err
		}
		result[key] = value
	}
	rows, err := s.db.QueryContext(ctx, `SELECT source,COUNT(*),MAX(data_as_of) FROM funds GROUP BY source ORDER BY COUNT(*) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := []map[string]any{}
	for rows.Next() {
		var source string
		var count int
		var latest sql.NullTime
		if err := rows.Scan(&source, &count, &latest); err != nil {
			return nil, err
		}
		sources = append(sources, map[string]any{"source": source, "count": count, "latest": func() any {
			if latest.Valid {
				return latest.Time
			}
			return nil
		}()})
	}
	result["sources"] = sources
	return result, rows.Err()
}

func (s *Store) ListPortfolios(ctx context.Context, userID string) ([]domain.Portfolio, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,description,benchmark_code,created_at FROM portfolios WHERE user_id=$1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Portfolio{}
	for rows.Next() {
		var p domain.Portfolio
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.BenchmarkCode, &p.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) CreatePortfolio(ctx context.Context, userID string, p domain.Portfolio) (domain.Portfolio, error) {
	p.ID = uuid.NewString()
	err := s.db.QueryRowContext(ctx, `INSERT INTO portfolios(id,user_id,name,description,benchmark_code) VALUES($1,$2,$3,$4,$5) RETURNING created_at`, p.ID, userID, p.Name, p.Description, p.BenchmarkCode).Scan(&p.CreatedAt)
	return p, err
}

func (s *Store) AddPortfolioTransaction(ctx context.Context, userID, portfolioID string, t domain.PortfolioTransaction) (domain.PortfolioTransaction, error) {
	var owned bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM portfolios WHERE id=$1 AND user_id=$2)`, portfolioID, userID).Scan(&owned); err != nil || !owned {
		if err == nil {
			err = ErrNotFound
		}
		return t, err
	}
	fundID, err := s.FundIDByCode(ctx, t.FundCode)
	if err != nil {
		return t, err
	}
	t.ID = uuid.NewString()
	t.PortfolioID = portfolioID
	_, err = s.db.ExecContext(ctx, `INSERT INTO portfolio_transactions(id,portfolio_id,fund_id,transaction_type,transaction_date,units,amount,fee,note) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, t.ID, portfolioID, fundID, t.TransactionType, t.TransactionDate, t.Units, t.Amount, t.Fee, t.Note)
	return t, err
}

func (s *Store) PortfolioDetail(ctx context.Context, userID, portfolioID string) (map[string]any, error) {
	var p domain.Portfolio
	if err := s.db.QueryRowContext(ctx, `SELECT id,name,description,benchmark_code,created_at FROM portfolios WHERE id=$1 AND user_id=$2`, portfolioID, userID).Scan(&p.ID, &p.Name, &p.Description, &p.BenchmarkCode, &p.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT pt.id,f.id,f.code,f.name,f.category,pt.transaction_type,pt.transaction_date,pt.units,pt.amount,pt.fee,pt.note,COALESCE(r.unit_nav,n.unit_nav,0)
		FROM portfolio_transactions pt JOIN funds f ON f.id=pt.fund_id LEFT JOIN LATERAL(SELECT unit_nav FROM ranking_snapshots WHERE fund_id=f.id ORDER BY as_of DESC LIMIT 1)r ON TRUE LEFT JOIN LATERAL(SELECT unit_nav FROM fund_nav WHERE fund_id=f.id ORDER BY nav_date DESC LIMIT 1)n ON TRUE WHERE pt.portfolio_id=$1 ORDER BY transaction_date DESC`, portfolioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	transactions := []domain.PortfolioTransaction{}
	positions := map[string]map[string]any{}
	cashFlow := 0.0
	xirrFlows := []datedCashFlow{}
	for rows.Next() {
		var t domain.PortfolioTransaction
		var fundID int64
		var category string
		var nav float64
		if err := rows.Scan(&t.ID, &fundID, &t.FundCode, &t.FundName, &category, &t.TransactionType, &t.TransactionDate, &t.Units, &t.Amount, &t.Fee, &t.Note, &nav); err != nil {
			return nil, err
		}
		t.PortfolioID = portfolioID
		transactions = append(transactions, t)
		pos := positions[t.FundCode]
		if pos == nil {
			pos = map[string]any{"fundId": fundID, "fundCode": t.FundCode, "fundName": t.FundName, "category": category, "units": 0.0, "cost": 0.0, "nav": nav}
			positions[t.FundCode] = pos
		}
		units := pos["units"].(float64)
		cost := pos["cost"].(float64)
		switch t.TransactionType {
		case "buy":
			units += t.Units
			cost += t.Amount + t.Fee
			cashFlow += t.Amount + t.Fee
			xirrFlows = append(xirrFlows, datedCashFlow{t.TransactionDate, -(t.Amount + t.Fee)})
		case "sell":
			units -= t.Units
			cost -= t.Amount - t.Fee
			cashFlow -= t.Amount - t.Fee
			xirrFlows = append(xirrFlows, datedCashFlow{t.TransactionDate, t.Amount - t.Fee})
		case "dividend":
			cashFlow -= t.Amount
			xirrFlows = append(xirrFlows, datedCashFlow{t.TransactionDate, t.Amount})
		case "fee":
			cashFlow += t.Amount
			xirrFlows = append(xirrFlows, datedCashFlow{t.TransactionDate, -t.Amount})
		}
		pos["units"], pos["cost"] = units, cost
	}
	positionList := []map[string]any{}
	marketValue := 0.0
	categoryValues := map[string]float64{}
	for _, pos := range positions {
		value := pos["units"].(float64) * pos["nav"].(float64)
		pos["marketValue"] = value
		pos["profit"] = value - pos["cost"].(float64)
		marketValue += value
		categoryValues[pos["category"].(string)] += value
		if analysis, err := s.GetLatestAnalysis(ctx, pos["fundId"].(int64)); err == nil && analysis.Metrics.AnnualizedVolatility != nil {
			pos["volatility"] = *analysis.Metrics.AnnualizedVolatility
		}
		positionList = append(positionList, pos)
	}
	categoryAllocation := []map[string]any{}
	concentration := 0.0
	riskTotal := 0.0
	for _, pos := range positionList {
		weight := 0.0
		if marketValue > 0 {
			weight = pos["marketValue"].(float64) / marketValue
		}
		pos["weight"] = weight
		concentration += weight * weight
		if vol, ok := pos["volatility"].(float64); ok {
			risk := weight * vol
			pos["riskContribution"] = risk
			riskTotal += risk
		}
	}
	for _, pos := range positionList {
		if risk, ok := pos["riskContribution"].(float64); ok && riskTotal > 0 {
			pos["riskContribution"] = risk / riskTotal
		}
	}
	for category, value := range categoryValues {
		weight := 0.0
		if marketValue > 0 {
			weight = value / marketValue
		}
		categoryAllocation = append(categoryAllocation, map[string]any{"category": category, "value": value, "weight": weight})
	}
	correlations := []map[string]any{}
	for i := 0; i < len(positionList); i++ {
		for j := i + 1; j < len(positionList); j++ {
			left, right := positionList[i], positionList[j]
			leftNav, _ := s.GetNav(ctx, left["fundId"].(int64), nil)
			rightNav, _ := s.GetNav(ctx, right["fundId"].(int64), nil)
			stats := analytics.CompareBenchmark(leftNav, rightNav)
			correlations = append(correlations, map[string]any{"left": left["fundCode"], "right": right["fundCode"], "correlation": stats.Correlation})
		}
	}
	if marketValue > 0 {
		xirrFlows = append(xirrFlows, datedCashFlow{time.Now(), marketValue})
	}
	return map[string]any{"portfolio": p, "transactions": transactions, "positions": positionList, "categoryAllocation": categoryAllocation, "correlations": correlations, "summary": map[string]any{"netInvested": cashFlow, "marketValue": marketValue, "profit": marketValue - cashFlow, "xirr": calculateXIRR(xirrFlows), "concentration": concentration, "return": func() float64 {
		if cashFlow == 0 {
			return 0
		}
		return marketValue/cashFlow - 1
	}()}}, nil
}

type datedCashFlow struct {
	Date   time.Time
	Amount float64
}

func calculateXIRR(flows []datedCashFlow) *float64 {
	if len(flows) < 2 {
		return nil
	}
	sort.Slice(flows, func(i, j int) bool { return flows[i].Date.Before(flows[j].Date) })
	hasPositive, hasNegative := false, false
	for _, flow := range flows {
		hasPositive = hasPositive || flow.Amount > 0
		hasNegative = hasNegative || flow.Amount < 0
	}
	if !hasPositive || !hasNegative {
		return nil
	}
	rate := 0.1
	for iteration := 0; iteration < 100; iteration++ {
		value, derivative := 0.0, 0.0
		for _, flow := range flows {
			years := flow.Date.Sub(flows[0].Date).Hours() / 24 / 365
			denom := math.Pow(1+rate, years)
			value += flow.Amount / denom
			if years > 0 {
				derivative -= years * flow.Amount / math.Pow(1+rate, years+1)
			}
		}
		if math.Abs(derivative) < 1e-12 {
			break
		}
		next := rate - value/derivative
		if next <= -0.999 || math.IsNaN(next) || math.IsInf(next, 0) {
			break
		}
		if math.Abs(next-rate) < 1e-8 {
			return &next
		}
		rate = next
	}
	return nil
}

func (s *Store) DeletePortfolio(ctx context.Context, userID, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM portfolios WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: portfolio", ErrNotFound)
	}
	return nil
}
