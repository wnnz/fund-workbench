package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
)

type Tushare struct {
	token  string
	client *http.Client
}

func NewTushare(token string) *Tushare {
	return &Tushare{token: token, client: &http.Client{Timeout: 40 * time.Second}}
}
func (t *Tushare) Name() string { return "tushare" }

type tushareResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data *struct {
		Fields []string `json:"fields"`
		Items  [][]any  `json:"items"`
	} `json:"data"`
}

func (t *Tushare) call(ctx context.Context, api string, params map[string]any, fields []string) ([]map[string]any, error) {
	if t.token == "" {
		return nil, fmt.Errorf("TUSHARE_TOKEN is not configured")
	}
	payload := map[string]any{"api_name": api, "token": t.token, "params": params, "fields": strings.Join(fields, ",")}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.tushare.pro", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, err
	}
	var decoded tushareResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	if decoded.Code != 0 || decoded.Data == nil {
		return nil, fmt.Errorf("tushare %s: %s", api, decoded.Msg)
	}
	result := make([]map[string]any, 0, len(decoded.Data.Items))
	for _, item := range decoded.Data.Items {
		row := map[string]any{}
		for i, field := range decoded.Data.Fields {
			if i < len(item) {
				row[field] = item[i]
			}
		}
		result = append(result, row)
	}
	return result, nil
}

func (t *Tushare) ListFunds(ctx context.Context) ([]domain.Fund, error) {
	rows, err := t.call(ctx, "fund_basic", map[string]any{"market": "O", "status": "L"}, []string{"ts_code", "name", "fund_type", "management", "custodian", "found_date"})
	if err != nil {
		return nil, err
	}
	result := make([]domain.Fund, 0, len(rows))
	for _, row := range rows {
		code := strings.TrimSuffix(stringValue(row["ts_code"]), ".OF")
		name := stringValue(row["name"])
		if code == "" || name == "" {
			continue
		}
		fund := domain.Fund{Code: code, Name: name, FamilyKey: FamilyKey(name), Category: normalizeCategory(stringValue(row["fund_type"])), FundCompany: stringValue(row["management"]), Source: t.Name(), Fees: map[string]any{"custodian": stringValue(row["custodian"])}}
		if date, err := time.Parse("20060102", stringValue(row["found_date"])); err == nil {
			fund.EstablishedOn = &date
		}
		result = append(result, fund)
	}
	return result, nil
}
func (t *Tushare) Profile(context.Context, string) (FundProfile, error) {
	return FundProfile{}, ErrUnsupported
}
func (t *Tushare) Rankings(context.Context) ([]RankingRow, error) { return nil, ErrUnsupported }
func (t *Tushare) NAV(ctx context.Context, code string) ([]domain.NavPoint, error) {
	rows, err := t.call(ctx, "fund_nav", map[string]any{"ts_code": code + ".OF"}, []string{"nav_date", "unit_nav", "accum_nav", "adj_nav"})
	if err != nil {
		return nil, err
	}
	result := make([]domain.NavPoint, 0, len(rows))
	for _, row := range rows {
		date, err := time.Parse("20060102", stringValue(row["nav_date"]))
		if err != nil {
			continue
		}
		result = append(result, domain.NavPoint{Date: date, UnitNAV: anyFloat(row["unit_nav"]), AccumNAV: anyFloat(row["accum_nav"]), Source: t.Name()})
	}
	return result, nil
}
func (t *Tushare) Holdings(ctx context.Context, code string, year int) ([]domain.Holding, error) {
	rows, err := t.call(ctx, "fund_portfolio", map[string]any{"ts_code": code + ".OF", "period": fmt.Sprintf("%d1231", year)}, []string{"ann_date", "period", "symbol", "mkv", "amount", "stk_mkv_ratio"})
	if err != nil {
		return nil, err
	}
	result := make([]domain.Holding, 0, len(rows))
	for i, row := range rows {
		result = append(result, domain.Holding{ReportPeriod: stringValue(row["period"]), SecurityCode: stringValue(row["symbol"]), SecurityName: stringValue(row["symbol"]), PositionRank: i + 1, Weight: anyPercent(row["stk_mkv_ratio"]), Shares: anyFloat(row["amount"]), MarketValue: anyFloat(row["mkv"]), Source: t.Name()})
	}
	return result, nil
}
func (t *Tushare) Industries(context.Context, string, int) ([]domain.IndustryAllocation, error) {
	return nil, ErrUnsupported
}
func stringValue(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
func anyFloat(value any) *float64 {
	if value == nil {
		return nil
	}
	return parseFloat(fmt.Sprint(value))
}
func anyPercent(value any) *float64 {
	if value == nil {
		return nil
	}
	return percent(fmt.Sprint(value))
}
