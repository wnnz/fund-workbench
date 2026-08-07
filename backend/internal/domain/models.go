package domain

import "time"

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Role        string    `json:"role"`
	Active      bool      `json:"active"`
	RiskProfile string    `json:"riskProfile"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AdminUser struct {
	User
	LastLoginAt      *time.Time `json:"lastLoginAt,omitempty"`
	AIMessageCount   int64      `json:"aiMessageCount"`
	AITotalTokens    int64      `json:"aiTotalTokens"`
	AIUsageEstimated bool       `json:"aiUsageEstimated"`
}

type UserWithPassword struct {
	User
	PasswordHash string
}

type Session struct {
	ID        string
	UserID    string
	TokenHash string
	CSRFHash  string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type Fund struct {
	ID            int64              `json:"id"`
	Code          string             `json:"code"`
	Name          string             `json:"name"`
	FamilyKey     string             `json:"familyKey"`
	Category      string             `json:"category"`
	Pinyin        string             `json:"pinyin,omitempty"`
	FundCompany   string             `json:"fundCompany,omitempty"`
	Manager       string             `json:"manager,omitempty"`
	EstablishedOn *time.Time         `json:"establishedOn,omitempty"`
	LatestSize    *float64           `json:"latestSize,omitempty"`
	Benchmark     string             `json:"benchmark,omitempty"`
	Fees          map[string]any     `json:"fees,omitempty"`
	Source        string             `json:"source"`
	DataAsOf      *time.Time         `json:"dataAsOf,omitempty"`
	Ranking       *RankingSnapshot   `json:"ranking,omitempty"`
	Analysis      *AnalysisSnapshot  `json:"analysis,omitempty"`
	Watchlist     *WatchlistMetadata `json:"watchlist,omitempty"`
}

type NavPoint struct {
	Date        time.Time `json:"date"`
	UnitNAV     *float64  `json:"unitNav,omitempty"`
	AccumNAV    *float64  `json:"accumNav,omitempty"`
	DailyReturn *float64  `json:"dailyReturn,omitempty"`
	Drawdown    *float64  `json:"drawdown,omitempty"`
	Source      string    `json:"source"`
}

type RankingSnapshot struct {
	AsOf        time.Time `json:"asOf"`
	UnitNAV     *float64  `json:"unitNav,omitempty"`
	DailyReturn *float64  `json:"dailyReturn,omitempty"`
	Return1W    *float64  `json:"return1w,omitempty"`
	Return1M    *float64  `json:"return1m,omitempty"`
	Return3M    *float64  `json:"return3m,omitempty"`
	Return6M    *float64  `json:"return6m,omitempty"`
	Return1Y    *float64  `json:"return1y,omitempty"`
	Return2Y    *float64  `json:"return2y,omitempty"`
	Return3Y    *float64  `json:"return3y,omitempty"`
	ReturnYTD   *float64  `json:"returnYtd,omitempty"`
	ReturnSince *float64  `json:"returnSince,omitempty"`
	FeeText     string    `json:"feeText,omitempty"`
}

type Holding struct {
	ReportPeriod string   `json:"reportPeriod"`
	SecurityCode string   `json:"securityCode"`
	SecurityName string   `json:"securityName"`
	PositionRank int      `json:"positionRank"`
	Weight       *float64 `json:"weight,omitempty"`
	Shares       *float64 `json:"shares,omitempty"`
	MarketValue  *float64 `json:"marketValue,omitempty"`
	Source       string   `json:"source"`
}

type IndustryAllocation struct {
	AsOf        time.Time `json:"asOf"`
	Industry    string    `json:"industry"`
	Weight      *float64  `json:"weight,omitempty"`
	MarketValue *float64  `json:"marketValue,omitempty"`
	Source      string    `json:"source"`
}

type Metrics struct {
	Return1M             *float64 `json:"return1m,omitempty"`
	Return3M             *float64 `json:"return3m,omitempty"`
	Return6M             *float64 `json:"return6m,omitempty"`
	Return1Y             *float64 `json:"return1y,omitempty"`
	Return3Y             *float64 `json:"return3y,omitempty"`
	AnnualizedReturn     *float64 `json:"annualizedReturn,omitempty"`
	AnnualizedVolatility *float64 `json:"annualizedVolatility,omitempty"`
	MaxDrawdown          *float64 `json:"maxDrawdown,omitempty"`
	Sharpe               *float64 `json:"sharpe,omitempty"`
	Sortino              *float64 `json:"sortino,omitempty"`
	Calmar               *float64 `json:"calmar,omitempty"`
	Positive90DRatio     *float64 `json:"positive90dRatio,omitempty"`
	CurrentDrawdown      *float64 `json:"currentDrawdown,omitempty"`
	LongestDrawdownDays  int      `json:"longestDrawdownDays,omitempty"`
	Rolling1YMin         *float64 `json:"rolling1yMin,omitempty"`
	Rolling1YMedian      *float64 `json:"rolling1yMedian,omitempty"`
	Rolling1YMax         *float64 `json:"rolling1yMax,omitempty"`
	ObservationCount     int      `json:"observationCount"`
	FirstDate            string   `json:"firstDate,omitempty"`
	LastDate             string   `json:"lastDate,omitempty"`
}

type AnalysisSnapshot struct {
	AsOf            time.Time          `json:"asOf"`
	Metrics         Metrics            `json:"metrics"`
	ResearchScore   *float64           `json:"researchScore,omitempty"`
	ScoreComponents map[string]float64 `json:"scoreComponents,omitempty"`
	Coverage        string             `json:"coverage"`
	Source          string             `json:"source"`
}

type FeatureContribution struct {
	Feature      string  `json:"feature"`
	Label        string  `json:"label"`
	Contribution float64 `json:"contribution"`
}

type CalibrationBucket struct {
	From      float64 `json:"from"`
	To        float64 `json:"to"`
	Predicted float64 `json:"predicted"`
	Observed  float64 `json:"observed"`
	Count     int     `json:"count"`
}

type ModelResult struct {
	Status               string                `json:"status"`
	Reason               string                `json:"reason,omitempty"`
	TrainedThrough       string                `json:"trainedThrough,omitempty"`
	SampleCount          int                   `json:"sampleCount"`
	AUC                  *float64              `json:"auc,omitempty"`
	Brier                *float64              `json:"brier,omitempty"`
	BaselineBrier        *float64              `json:"baselineBrier,omitempty"`
	ProbabilityUp        *float64              `json:"probabilityUp,omitempty"`
	ReturnP10            *float64              `json:"returnP10,omitempty"`
	ReturnP50            *float64              `json:"returnP50,omitempty"`
	ReturnP90            *float64              `json:"returnP90,omitempty"`
	FeatureContributions []FeatureContribution `json:"featureContributions"`
	Calibration          []CalibrationBucket   `json:"calibration,omitempty"`
	RealizedReturn       *float64              `json:"realizedReturn,omitempty"`
	RealizedUp           *bool                 `json:"realizedUp,omitempty"`
	ModelVersion         string                `json:"modelVersion"`
}

type WatchlistMetadata struct {
	AlipayConfirmedAt *time.Time `json:"alipayConfirmedAt,omitempty"`
	Note              string     `json:"note,omitempty"`
	GroupName         string     `json:"groupName,omitempty"`
	Tags              []string   `json:"tags,omitempty"`
	Rating            *int       `json:"rating,omitempty"`
	ResearchStatus    string     `json:"researchStatus,omitempty"`
}

type SavedScreen struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Filters   map[string]any `json:"filters"`
	CreatedAt time.Time      `json:"createdAt"`
}

type AlertRule struct {
	ID        string    `json:"id"`
	FundCode  string    `json:"fundCode,omitempty"`
	FundName  string    `json:"fundName,omitempty"`
	Name      string    `json:"name"`
	Metric    string    `json:"metric"`
	Operator  string    `json:"operator"`
	Threshold float64   `json:"threshold"`
	Enabled   bool      `json:"enabled"`
	Triggered bool      `json:"triggered"`
	Value     *float64  `json:"value,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type Portfolio struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	BenchmarkCode string    `json:"benchmarkCode,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

type PortfolioTransaction struct {
	ID              string    `json:"id"`
	PortfolioID     string    `json:"portfolioId"`
	FundCode        string    `json:"fundCode"`
	FundName        string    `json:"fundName"`
	TransactionType string    `json:"transactionType"`
	TransactionDate time.Time `json:"transactionDate"`
	Units           float64   `json:"units"`
	Amount          float64   `json:"amount"`
	Fee             float64   `json:"fee"`
	Note            string    `json:"note,omitempty"`
}

type SyncJob struct {
	ID          string         `json:"id"`
	JobType     string         `json:"jobType"`
	Status      string         `json:"status"`
	Progress    int            `json:"progress"`
	Message     string         `json:"message,omitempty"`
	Payload     map[string]any `json:"payload,omitempty"`
	CreatedBy   *string        `json:"createdBy,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
	StartedAt   *time.Time     `json:"startedAt,omitempty"`
	CompletedAt *time.Time     `json:"completedAt,omitempty"`
}
