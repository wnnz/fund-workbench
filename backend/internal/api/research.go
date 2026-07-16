package api

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
)

func (s *Server) savedScreens(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListSavedScreens(r.Context(), currentUser(r).ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, items, nil)
}
func (s *Server) saveScreen(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string         `json:"name"`
		Filters map[string]any `json:"filters"`
	}
	if decodeJSON(r, &input) != nil || strings.TrimSpace(input.Name) == "" {
		writeError(w, 400, "invalid_screen", "请输入筛选方案名称")
		return
	}
	item, err := s.store.SaveScreen(r.Context(), currentUser(r).ID, strings.TrimSpace(input.Name), input.Filters)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 201, item, nil)
}
func (s *Server) deleteScreen(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteSavedScreen(r.Context(), currentUser(r).ID, chi.URLParam(r, "id")); err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"deleted": true}, nil)
}

func (s *Server) alertRules(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListAlertRules(r.Context(), currentUser(r).ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, items, nil)
}
func (s *Server) createAlertRule(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FundCode  string  `json:"fundCode"`
		Name      string  `json:"name"`
		Metric    string  `json:"metric"`
		Operator  string  `json:"operator"`
		Threshold float64 `json:"threshold"`
	}
	if decodeJSON(r, &input) != nil {
		writeError(w, 400, "invalid_alert", "提醒参数无效")
		return
	}
	metrics := map[string]bool{"dailyReturn": true, "return1y": true, "researchScore": true, "maxDrawdown": true, "sharpe": true}
	operators := map[string]bool{"gt": true, "gte": true, "lt": true, "lte": true}
	if !metrics[input.Metric] || !operators[input.Operator] || strings.TrimSpace(input.Name) == "" {
		writeError(w, 400, "invalid_alert", "指标、条件或名称无效")
		return
	}
	item, err := s.store.CreateAlertRule(r.Context(), currentUser(r).ID, strings.TrimSpace(input.FundCode), domain.AlertRule{Name: strings.TrimSpace(input.Name), Metric: input.Metric, Operator: input.Operator, Threshold: input.Threshold})
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 201, item, nil)
}
func (s *Server) deleteAlertRule(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteAlertRule(r.Context(), currentUser(r).ID, chi.URLParam(r, "id")); err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"deleted": true}, nil)
}

func (s *Server) fundInsights(w http.ResponseWriter, r *http.Request) {
	fund, err := s.store.GetFund(r.Context(), currentUser(r).ID, chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	changes, _ := s.store.HoldingsChanges(r.Context(), fund.ID)
	models, _ := s.store.ModelHistory(r.Context(), fund.ID, 30)
	writeJSON(w, 200, map[string]any{"holdingChanges": changes, "modelHistory": models}, &meta{Source: "cached", Coverage: "research_history"})
}
func (s *Server) holdingsOverlap(w http.ResponseWriter, r *http.Request) {
	codes := cleanCodes(r.URL.Query().Get("codes"))
	if len(codes) < 2 || len(codes) > 8 {
		writeError(w, 400, "invalid_codes", "请选择2至8只基金")
		return
	}
	items, err := s.store.HoldingsOverlap(r.Context(), currentUser(r).ID, codes)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, items, &meta{Source: "cached", Coverage: "disclosed_holdings"})
}
func cleanCodes(value string) []string {
	raw := strings.Split(value, ",")
	result := []string{}
	seen := map[string]bool{}
	for _, item := range raw {
		code := strings.TrimSpace(item)
		if code != "" && !seen[code] {
			seen[code] = true
			result = append(result, code)
		}
	}
	return result
}

func (s *Server) dataQuality(w http.ResponseWriter, r *http.Request) {
	result, err := s.store.DataQuality(r.Context())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, result, nil)
}

func (s *Server) portfolios(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListPortfolios(r.Context(), currentUser(r).ID)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, items, nil)
}
func (s *Server) createPortfolio(w http.ResponseWriter, r *http.Request) {
	var input domain.Portfolio
	if decodeJSON(r, &input) != nil || strings.TrimSpace(input.Name) == "" {
		writeError(w, 400, "invalid_portfolio", "请输入组合名称")
		return
	}
	item, err := s.store.CreatePortfolio(r.Context(), currentUser(r).ID, input)
	if err != nil {
		writeError(w, 409, "portfolio_conflict", "组合名称已存在")
		return
	}
	writeJSON(w, 201, item, nil)
}
func (s *Server) portfolioDetail(w http.ResponseWriter, r *http.Request) {
	item, err := s.store.PortfolioDetail(r.Context(), currentUser(r).ID, chi.URLParam(r, "id"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, item, nil)
}
func (s *Server) deletePortfolio(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeletePortfolio(r.Context(), currentUser(r).ID, chi.URLParam(r, "id")); err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"deleted": true}, nil)
}
func (s *Server) addPortfolioTransaction(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FundCode        string  `json:"fundCode"`
		TransactionType string  `json:"transactionType"`
		TransactionDate string  `json:"transactionDate"`
		Units           float64 `json:"units"`
		Amount          float64 `json:"amount"`
		Fee             float64 `json:"fee"`
		Note            string  `json:"note"`
	}
	if decodeJSON(r, &input) != nil {
		writeError(w, 400, "invalid_transaction", "交易参数无效")
		return
	}
	date, err := time.Parse("2006-01-02", input.TransactionDate)
	allowed := map[string]bool{"buy": true, "sell": true, "dividend": true, "fee": true}
	if err != nil || !allowed[input.TransactionType] || input.FundCode == "" {
		writeError(w, 400, "invalid_transaction", "基金、日期或类型无效")
		return
	}
	item, err := s.store.AddPortfolioTransaction(r.Context(), currentUser(r).ID, chi.URLParam(r, "id"), domain.PortfolioTransaction{FundCode: input.FundCode, TransactionType: input.TransactionType, TransactionDate: date, Units: input.Units, Amount: input.Amount, Fee: input.Fee, Note: input.Note})
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 201, item, nil)
}

func (s *Server) exportWatchlist(w http.ResponseWriter, r *http.Request) {
	page, err := s.store.SearchFunds(r.Context(), currentUser(r).ID, structToWatchlistFilter())
	if err != nil {
		mapStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=fund-watchlist.csv")
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"基金代码", "基金名称", "类型", "近1年收益", "近3年收益", "分组", "标签", "评级", "研究状态", "备注"})
	for _, fund := range page.Items {
		row := []string{fund.Code, fund.Name, fund.Category, "", "", "", "", "", "", ""}
		if fund.Ranking != nil {
			if fund.Ranking.Return1Y != nil {
				row[3] = strconv.FormatFloat(*fund.Ranking.Return1Y, 'f', 6, 64)
			}
			if fund.Ranking.Return3Y != nil {
				row[4] = strconv.FormatFloat(*fund.Ranking.Return3Y, 'f', 6, 64)
			}
		}
		if fund.Watchlist != nil {
			row[5] = fund.Watchlist.GroupName
			row[6] = strings.Join(fund.Watchlist.Tags, "|")
			if fund.Watchlist.Rating != nil {
				row[7] = strconv.Itoa(*fund.Watchlist.Rating)
			}
			row[8] = fund.Watchlist.ResearchStatus
			row[9] = fund.Watchlist.Note
		}
		_ = writer.Write(row)
	}
	writer.Flush()
}

func structToWatchlistFilter() store.FundFilter {
	return store.FundFilter{WatchlistOnly: true, Page: 1, PageSize: 100}
}
