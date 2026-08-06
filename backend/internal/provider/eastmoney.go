package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
	"golang.org/x/net/html"
)

const eastmoneyBase = "https://fund.eastmoney.com"

type Eastmoney struct {
	client *http.Client
}

func NewEastmoney() *Eastmoney {
	return &Eastmoney{client: &http.Client{Timeout: 40 * time.Second, Transport: &http.Transport{ForceAttemptHTTP2: false}}}
}

func (e *Eastmoney) Name() string { return "eastmoney" }

func (e *Eastmoney) get(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Referer", eastmoneyBase+"/")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("eastmoney returned HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 25<<20))
}

func (e *Eastmoney) ListFunds(ctx context.Context) ([]domain.Fund, error) {
	body, err := e.get(ctx, eastmoneyBase+"/js/fundcode_search.js")
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(body), "\ufeff")
	start, end := strings.Index(text, "["), strings.LastIndex(text, "]")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("unexpected fund list response")
	}
	var rows [][]string
	if err := json.Unmarshal([]byte(text[start:end+1]), &rows); err != nil {
		return nil, fmt.Errorf("decode fund list: %w", err)
	}
	result := make([]domain.Fund, 0, len(rows))
	for _, row := range rows {
		if len(row) < 5 || row[0] == "" || row[2] == "" {
			continue
		}
		result = append(result, domain.Fund{Code: row[0], Pinyin: row[1], Name: row[2], FamilyKey: FamilyKey(row[2]), Category: normalizeCategory(row[3]), Source: e.Name()})
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("fund list contained no records")
	}
	return result, nil
}

func (e *Eastmoney) Profile(ctx context.Context, code string) (FundProfile, error) {
	endpoint := "https://fundmobapi.eastmoney.com/FundMNewApi/FundMNDetailInformation?" + url.Values{
		"FCODE": {code}, "deviceid": {"fundanalysis"}, "plat": {"Iphone"}, "product": {"EFund"}, "version": {"6.4.6"},
	}.Encode()
	body, err := e.get(ctx, endpoint)
	if err != nil {
		return FundProfile{}, err
	}
	var response struct {
		Datas *struct {
			Code          string `json:"FCODE"`
			Name          string `json:"SHORTNAME"`
			Category      string `json:"FTYPE"`
			Established   string `json:"ESTABDATE"`
			Size          string `json:"ENDNAV"`
			SizeDate      string `json:"FEGMRQ"`
			Company       string `json:"JJGS"`
			Manager       string `json:"JJJL"`
			Benchmark     string `json:"PERFCMP"`
			ManagementFee string `json:"MGREXP"`
			CustodianFee  string `json:"TRUSTEXP"`
			SalesFee      string `json:"SALESEXP"`
		} `json:"Datas"`
		Success bool `json:"Success"`
	}
	if err := json.Unmarshal(body, &response); err != nil || response.Datas == nil {
		return e.profileFromHTML(ctx, code)
	}
	d := response.Datas
	profile := FundProfile{Code: d.Code, Name: d.Name, Category: normalizeCategory(d.Category), FundCompany: d.Company, Manager: d.Manager, Benchmark: cleanPlaceholder(d.Benchmark), Fees: map[string]any{"management": cleanPlaceholder(d.ManagementFee), "custodian": cleanPlaceholder(d.CustodianFee), "sales": cleanPlaceholder(d.SalesFee)}}
	if parsed, err := time.Parse("2006-01-02", d.Established); err == nil {
		profile.EstablishedOn = &parsed
	}
	if size, err := strconv.ParseFloat(d.Size, 64); err == nil {
		size /= 100000000
		profile.LatestSize = &size
	}
	return profile, nil
}

func (e *Eastmoney) profileFromHTML(ctx context.Context, code string) (FundProfile, error) {
	body, err := e.get(ctx, fmt.Sprintf("https://fundf10.eastmoney.com/jbgk_%s.html", url.PathEscape(code)))
	if err != nil {
		return FundProfile{}, err
	}
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return FundProfile{}, err
	}
	values := map[string]string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			var cells []*html.Node
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				if child.Type == html.ElementNode && (child.Data == "th" || child.Data == "td") {
					cells = append(cells, child)
				}
			}
			for i := 0; i+1 < len(cells); i += 2 {
				key, value := strings.TrimSpace(nodeText(cells[i])), strings.TrimSpace(nodeText(cells[i+1]))
				if key != "" {
					values[key] = value
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	name := values["基金简称"]
	if name == "" {
		return FundProfile{}, fmt.Errorf("profile page contained no fund name")
	}
	profile := FundProfile{Code: code, Name: name, Category: normalizeCategory(values["基金类型"]), FundCompany: values["基金管理人"], Manager: values["基金经理人"], Benchmark: values["业绩比较基准"], Fees: map[string]any{"management": values["管理费率"], "custodian": values["托管费率"], "sales": values["销售服务费率"]}}
	if match := regexp.MustCompile(`(\d{4})年(\d{2})月(\d{2})日`).FindStringSubmatch(values["成立日期/规模"]); len(match) == 4 {
		if parsed, err := time.Parse("2006-01-02", fmt.Sprintf("%s-%s-%s", match[1], match[2], match[3])); err == nil {
			profile.EstablishedOn = &parsed
		}
	}
	if match := regexp.MustCompile(`([\d.]+)亿元`).FindStringSubmatch(values["净资产规模"]); len(match) == 2 {
		profile.LatestSize = parseFloat(match[1])
	}
	return profile, nil
}

var rankDataPattern = regexp.MustCompile(`(?s)datas:(\[.*?\]),allRecords:`)

func (e *Eastmoney) Rankings(ctx context.Context) ([]RankingRow, error) {
	end := time.Now().Format("2006-01-02")
	start := time.Now().AddDate(-1, 0, 0).Format("2006-01-02")
	params := url.Values{"op": {"ph"}, "dt": {"kf"}, "ft": {"all"}, "rs": {""}, "gs": {"0"}, "sc": {"6yzf"}, "st": {"desc"}, "sd": {start}, "ed": {end}, "qdii": {""}, "tabSubtype": {",,,, ,"}, "pi": {"1"}, "pn": {"30000"}, "dx": {"1"}, "v": {"1.0"}}
	body, err := e.get(ctx, eastmoneyBase+"/data/rankhandler.aspx?"+params.Encode())
	if err != nil {
		return nil, err
	}
	match := rankDataPattern.FindSubmatch(body)
	if len(match) != 2 {
		return nil, fmt.Errorf("unexpected ranking response")
	}
	var records []string
	if err := json.Unmarshal(match[1], &records); err != nil {
		return nil, fmt.Errorf("decode rankings: %w", err)
	}
	result := make([]RankingRow, 0, len(records))
	for _, record := range records {
		fields := strings.Split(record, ",")
		if len(fields) < 21 {
			continue
		}
		asOf, err := time.Parse("2006-01-02", fields[3])
		if err != nil {
			continue
		}
		row := RankingRow{Fund: domain.Fund{Code: fields[0], Name: fields[1], Pinyin: fields[2], FamilyKey: FamilyKey(fields[1]), Category: "其他", Source: e.Name()}, Ranking: domain.RankingSnapshot{AsOf: asOf, UnitNAV: parseFloat(fields[4]), DailyReturn: percent(fields[6]), Return1W: percent(fields[7]), Return1M: percent(fields[8]), Return3M: percent(fields[9]), Return6M: percent(fields[10]), Return1Y: percent(fields[11]), Return2Y: percent(fields[12]), Return3Y: percent(fields[13]), ReturnYTD: percent(fields[14]), ReturnSince: percent(fields[15]), FeeText: fields[20]}}
		result = append(result, row)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("ranking response contained no records")
	}
	return result, nil
}

func (e *Eastmoney) NAV(ctx context.Context, code string) ([]domain.NavPoint, error) {
	endpoint := "https://api.fund.eastmoney.com/f10/lsjz?" + url.Values{"fundCode": {code}, "pageIndex": {"1"}, "pageSize": {"10000"}}.Encode()
	body, err := e.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	var response struct {
		Data *struct {
			List []struct {
				Date  string `json:"FSRQ"`
				Unit  string `json:"DWJZ"`
				Accum string `json:"LJJZ"`
				Daily string `json:"JZZZL"`
			} `json:"LSJZList"`
		} `json:"Data"`
		ErrCode int `json:"ErrCode"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode nav: %w", err)
	}
	if response.ErrCode != 0 || response.Data == nil {
		return e.navFromDetailScript(ctx, code)
	}
	result := make([]domain.NavPoint, 0, len(response.Data.List))
	for _, row := range response.Data.List {
		date, err := time.Parse("2006-01-02", row.Date)
		if err != nil {
			continue
		}
		result = append(result, domain.NavPoint{Date: date, UnitNAV: parseFloat(row.Unit), AccumNAV: parseFloat(row.Accum), DailyReturn: percent(row.Daily), Source: e.Name()})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Date.Before(result[j].Date) })
	if len(result) == 0 {
		return nil, fmt.Errorf("NAV response contained no records")
	}
	return result, nil
}

var netWorthPattern = regexp.MustCompile(`(?s)Data_netWorthTrend\s*=\s*(\[.*?\]);`)
var accumWorthPattern = regexp.MustCompile(`(?s)Data_ACWorthTrend\s*=\s*(\[.*?\]);`)
var chinaStandardTime = time.FixedZone("Asia/Shanghai", 8*60*60)

func eastmoneyCalendarDate(timestamp int64) time.Time {
	local := time.UnixMilli(timestamp).In(chinaStandardTime)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func (e *Eastmoney) navFromDetailScript(ctx context.Context, code string) ([]domain.NavPoint, error) {
	endpoint := fmt.Sprintf("%s/pingzhongdata/%s.js?v=%d", eastmoneyBase, url.PathEscape(code), time.Now().UnixMilli())
	body, err := e.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	netMatch, accumMatch := netWorthPattern.FindSubmatch(body), accumWorthPattern.FindSubmatch(body)
	if len(netMatch) != 2 {
		return nil, fmt.Errorf("detail script contained no NAV data")
	}
	var netRows []struct {
		Timestamp int64   `json:"x"`
		Value     float64 `json:"y"`
		Daily     float64 `json:"equityReturn"`
	}
	if err := json.Unmarshal(netMatch[1], &netRows); err != nil {
		return nil, fmt.Errorf("decode detail NAV: %w", err)
	}
	accum := make(map[int64]float64)
	if len(accumMatch) == 2 {
		var rows [][]float64
		if json.Unmarshal(accumMatch[1], &rows) == nil {
			for _, row := range rows {
				if len(row) >= 2 {
					accum[int64(row[0])] = row[1]
				}
			}
		}
	}
	result := make([]domain.NavPoint, 0, len(netRows))
	for _, row := range netRows {
		unit, daily := row.Value, row.Daily/100
		point := domain.NavPoint{Date: eastmoneyCalendarDate(row.Timestamp), UnitNAV: &unit, DailyReturn: &daily, Source: e.Name()}
		if value, ok := accum[row.Timestamp]; ok {
			point.AccumNAV = &value
		}
		result = append(result, point)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("detail script contained no valid NAV rows")
	}
	return result, nil
}

var contentPattern = regexp.MustCompile(`(?s)content:"(.*)",arryear:`)

func (e *Eastmoney) Holdings(ctx context.Context, code string, year int) ([]domain.Holding, error) {
	endpoint := fmt.Sprintf("https://fundf10.eastmoney.com/FundArchivesDatas.aspx?type=jjcc&code=%s&topline=10&year=%d&month=", url.QueryEscape(code), year)
	body, err := e.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	match := contentPattern.FindSubmatch(body)
	if len(match) != 2 {
		return nil, fmt.Errorf("holdings unavailable")
	}
	unescaped, err := strconv.Unquote(`"` + strings.ReplaceAll(string(match[1]), `"`, `\"`) + `"`)
	if err != nil {
		unescaped = string(match[1])
	}
	doc, err := html.Parse(strings.NewReader(unescaped))
	if err != nil {
		return nil, err
	}
	var result []domain.Holding
	period := ""
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "h4" {
			text := strings.TrimSpace(nodeText(n))
			if idx := strings.Index(text, "季度股票投资明细"); idx > 0 {
				start := strings.LastIndex(text[:idx], "202")
				if start >= 0 {
					period = strings.TrimSpace(text[start : idx+len("季度")])
				}
			}
		}
		if n.Type == html.ElementNode && n.Data == "tr" {
			cells := tableCells(n)
			if len(cells) >= 9 {
				rank, rankErr := strconv.Atoi(cells[0])
				if rankErr == nil && regexp.MustCompile(`^\d{6}$`).MatchString(cells[1]) {
					result = append(result, domain.Holding{ReportPeriod: period, SecurityCode: cells[1], SecurityName: cells[2], PositionRank: rank, Weight: percent(strings.TrimSuffix(cells[6], "%")), Shares: parseFloat(strings.ReplaceAll(cells[7], ",", "")), MarketValue: parseFloat(strings.ReplaceAll(cells[8], ",", "")), Source: e.Name()})
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	if len(result) == 0 {
		return nil, fmt.Errorf("holdings response contained no records")
	}
	return result, nil
}

func (e *Eastmoney) Industries(ctx context.Context, code string, year int) ([]domain.IndustryAllocation, error) {
	endpoint := fmt.Sprintf("https://api.fund.eastmoney.com/f10/HYPZ/?fundCode=%s&year=%d", url.QueryEscape(code), year)
	body, err := e.get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	var response struct {
		ErrCode int `json:"ErrCode"`
		Data    *struct {
			QuarterInfos []struct {
				Date  string `json:"JZRQ"`
				Items []struct {
					Name        string  `json:"HYMC"`
					MarketValue float64 `json:"SZ"`
					Weight      string  `json:"ZJZBL"`
				} `json:"HYPZInfo"`
			} `json:"QuarterInfos"`
		} `json:"Data"`
	}
	if err = json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode industry allocation: %w", err)
	}
	if response.ErrCode != 0 || response.Data == nil {
		return nil, fmt.Errorf("industry allocation unavailable")
	}
	var result []domain.IndustryAllocation
	for _, quarter := range response.Data.QuarterInfos {
		asOf, parseErr := time.Parse("2006-01-02", quarter.Date)
		if parseErr != nil {
			continue
		}
		for _, item := range quarter.Items {
			weight := percent(item.Weight)
			marketValue := item.MarketValue
			result = append(result, domain.IndustryAllocation{AsOf: asOf, Industry: item.Name, Weight: weight, MarketValue: &marketValue, Source: e.Name()})
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("industry allocation contained no records")
	}
	return result, nil
}

func tableCells(row *html.Node) []string {
	var cells []string
	for n := row.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode && (n.Data == "td" || n.Data == "th") {
			cells = append(cells, strings.TrimSpace(nodeText(n)))
		}
	}
	return cells
}
func nodeText(node *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return strings.Join(strings.Fields(b.String()), "")
}

func parseFloat(value string) *float64 {
	value = strings.TrimSpace(value)
	if value == "" || value == "--" {
		return nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}
	return &parsed
}
func percent(value string) *float64 {
	parsed := parseFloat(strings.TrimSuffix(strings.TrimSpace(value), "%"))
	if parsed == nil {
		return nil
	}
	v := *parsed / 100
	return &v
}
func cleanPlaceholder(value string) string {
	value = strings.TrimSpace(value)
	if value == "--" {
		return ""
	}
	return value
}
func normalizeCategory(value string) string {
	value = strings.TrimSpace(value)
	switch {
	case strings.Contains(value, "股票"):
		return "股票型"
	case strings.Contains(value, "混合"):
		return "混合型"
	case strings.Contains(value, "债券") || strings.Contains(value, "定开债"):
		return "债券型"
	case strings.Contains(value, "指数") || strings.Contains(strings.ToUpper(value), "ETF"):
		return "指数型"
	case strings.Contains(strings.ToUpper(value), "QDII"):
		return "QDII"
	case strings.Contains(strings.ToUpper(value), "FOF") || strings.Contains(value, "养老"):
		return "FOF"
	case strings.Contains(value, "货币") || strings.Contains(value, "理财"):
		return "货币型"
	default:
		if value == "" {
			return "其他"
		}
		return value
	}
}

var familySuffix = regexp.MustCompile(`(?i)(?:[（(]?[A-Z][）)]?|[A-Z]类|[A-Z]份额|人民币)$`)

func FamilyKey(name string) string {
	return strings.TrimSpace(familySuffix.ReplaceAllString(strings.TrimSpace(name), ""))
}
