package analytics

import (
	"math"
	"sort"
	"strings"

	"fundanalysis/backend/internal/domain"
)

type RiskPolicy struct {
	RiskProfile        string  `json:"riskProfile"`
	Label              string  `json:"label"`
	BandMultiplier     float64 `json:"bandMultiplier"`
	MinimumUnallocated float64 `json:"minimumUnallocated"`
	FundCap            float64 `json:"fundCap"`
	CategoryCap        float64 `json:"categoryCap"`
	MaxNewCandidates   int     `json:"maxNewCandidates"`
}

func PolicyForRiskProfile(profile string) RiskPolicy {
	switch profile {
	case domain.RiskCautious:
		return RiskPolicy{profile, "谨慎", .70, .30, .10, .30, 1}
	case domain.RiskSteady:
		return RiskPolicy{profile, "稳健", .85, .20, .12, .35, 2}
	case domain.RiskGrowth:
		return RiskPolicy{profile, "成长", 1.20, .05, .20, .55, 4}
	case domain.RiskAggressive:
		return RiskPolicy{profile, "进取", 1.40, 0, .25, .65, 5}
	default:
		return RiskPolicy{domain.RiskBalanced, "平衡", 1, .10, .15, .45, 3}
	}
}

func RiskAdjustedTargetBand(score float64, profile string, maxCorrelation, maxOverlap *float64) (float64, float64) {
	policy := PolicyForRiskProfile(profile)
	minTarget, maxTarget := targetBand(score)
	minTarget *= policy.BandMultiplier
	maxTarget *= policy.BandMultiplier
	maxTarget = math.Min(maxTarget, policy.FundCap)
	if (maxCorrelation != nil && *maxCorrelation >= .85) || (maxOverlap != nil && *maxOverlap >= .50) {
		maxTarget = math.Min(maxTarget, .08)
	}
	minTarget = math.Min(minTarget, maxTarget)
	return roundWeight(minTarget), roundWeight(maxTarget)
}

func ApplyRiskProfile(item *FundAdvice, position *PositionContext, profile string) {
	if item == nil || position == nil {
		return
	}
	if item.Action == "data_insufficient" {
		current := clamp(position.CurrentWeight, 0, 1)
		item.CurrentWeight = &current
		item.TargetWeightMin = &current
		item.TargetWeightMax = &current
		return
	}
	minTarget, maxTarget := RiskAdjustedTargetBand(item.Score, profile, position.MaxCorrelation, position.MaxHoldingOverlap)
	item.TargetWeightMin, item.TargetWeightMax = &minTarget, &maxTarget
	current := position.CurrentWeight
	switch {
	case current > maxTarget+1e-9:
		item.Action = "reduce"
		item.Reasons = appendUnique(item.Reasons, "当前仓位高于该风险档位的规则上限")
	case item.Score >= 75 && current < minTarget-1e-9 && (position.MaxCorrelation == nil || *position.MaxCorrelation < .85):
		item.Action = "add"
		item.Reasons = appendUnique(item.Reasons, "当前仓位低于该风险档位的规则下限")
	case item.Action != "reduce":
		item.Action = "hold"
	}
	if item.Action == "add" || item.Action == "reduce" {
		amount := position.PortfolioValue*(minTarget+maxTarget)/2 - position.MarketValue
		item.SuggestedAmount = &amount
	} else {
		item.SuggestedAmount = nil
	}
}

type AllocationFundInput struct {
	Advice            FundAdvice
	CurrentWeight     float64
	Existing          bool
	MaxCorrelation    *float64
	MaxHoldingOverlap *float64
}

type AllocationItem struct {
	FundCode            string   `json:"fundCode"`
	FundName            string   `json:"fundName"`
	Category            string   `json:"category"`
	Existing            bool     `json:"existing"`
	Frozen              bool     `json:"frozen"`
	CurrentWeight       float64  `json:"currentWeight"`
	RuleWeightMin       float64  `json:"ruleWeightMin"`
	RuleWeightMax       float64  `json:"ruleWeightMax"`
	TargetWeight        float64  `json:"targetWeight"`
	ChangeAmount        float64  `json:"changeAmount"`
	Score               float64  `json:"score"`
	Action              string   `json:"action"`
	Evidence            []string `json:"evidence"`
	CounterEvidence     []string `json:"counterEvidence"`
	Vetoes              []string `json:"vetoes"`
	ConstraintConflicts []string `json:"constraintConflicts"`
	DataAsOf            string   `json:"dataAsOf,omitempty"`
}

type AllocationPlan struct {
	RiskProfile       string           `json:"riskProfile"`
	Policy            RiskPolicy       `json:"policy"`
	MarketValue       float64          `json:"marketValue"`
	Items             []AllocationItem `json:"items"`
	UnallocatedWeight float64          `json:"unallocatedWeight"`
	UnallocatedAmount float64          `json:"unallocatedAmount"`
	TotalWeight       float64          `json:"totalWeight"`
	Conflicts         []string         `json:"conflicts"`
}

func BuildAllocationPlan(profile string, marketValue float64, inputs []AllocationFundInput) AllocationPlan {
	policy := PolicyForRiskProfile(profile)
	plan := AllocationPlan{RiskProfile: policy.RiskProfile, Policy: policy, MarketValue: marketValue, Items: []AllocationItem{}, Conflicts: []string{}}
	existing := make([]AllocationFundInput, 0, len(inputs))
	candidates := make([]AllocationFundInput, 0, len(inputs))
	for _, input := range inputs {
		if input.Existing {
			existing = append(existing, input)
		} else if input.Advice.Action == "consider_buy" && len(input.Advice.Vetoes) == 0 {
			candidates = append(candidates, input)
		}
	}
	sortAllocationInputs(existing)
	sortAllocationInputs(candidates)
	if len(candidates) > policy.MaxNewCandidates {
		candidates = candidates[:policy.MaxNewCandidates]
	}
	selected := append(existing, candidates...)

	for _, input := range selected {
		advice := input.Advice
		item := AllocationItem{
			FundCode: advice.FundCode, FundName: advice.FundName, Category: advice.Category,
			Existing: input.Existing, CurrentWeight: clamp(input.CurrentWeight, 0, 1), Score: advice.Score,
			Action: advice.Action, Evidence: cloneStrings(advice.Reasons), CounterEvidence: cloneStrings(advice.CounterEvidence),
			Vetoes: cloneStrings(advice.Vetoes), ConstraintConflicts: []string{}, DataAsOf: advice.DataAsOf,
		}
		if input.Existing && advice.Action == "data_insufficient" {
			item.Frozen = true
			item.RuleWeightMin = item.CurrentWeight
			item.RuleWeightMax = item.CurrentWeight
			item.TargetWeight = item.CurrentWeight
			item.ConstraintConflicts = append(item.ConstraintConflicts, "证据不足，按当前权重冻结，不参与再分配")
		} else {
			item.RuleWeightMin, item.RuleWeightMax = RiskAdjustedTargetBand(advice.Score, policy.RiskProfile, input.MaxCorrelation, input.MaxHoldingOverlap)
		}
		plan.Items = append(plan.Items, item)
	}

	fundBudget := 1 - policy.MinimumUnallocated
	categoryTotals := map[string]float64{}
	allocated := 0.0
	for index := range plan.Items {
		item := &plan.Items[index]
		if !item.Frozen {
			continue
		}
		allocated += item.TargetWeight
		categoryTotals[item.Category] += item.TargetWeight
		if item.TargetWeight > policy.FundCap+1e-9 {
			item.ConstraintConflicts = append(item.ConstraintConflicts, "冻结权重超过当前风险档位的单基金上限")
		}
		if categoryTotals[item.Category] > policy.CategoryCap+1e-9 {
			item.ConstraintConflicts = append(item.ConstraintConflicts, "冻结权重导致类别上限冲突")
		}
	}
	if allocated > fundBudget+1e-9 {
		plan.Conflicts = append(plan.Conflicts, "冻结持仓占比高于风险档位允许配置比例，最低待配置资金无法满足")
		fundBudget = 1
	}

	for index := range plan.Items {
		item := &plan.Items[index]
		if item.Frozen {
			continue
		}
		categoryRoom := math.Max(0, policy.CategoryCap-categoryTotals[item.Category])
		budgetRoom := math.Max(0, fundBudget-allocated)
		assigned := math.Min(item.RuleWeightMin, math.Min(categoryRoom, budgetRoom))
		item.TargetWeight = assigned
		allocated += assigned
		categoryTotals[item.Category] += assigned
		if assigned+1e-9 < item.RuleWeightMin {
			item.ConstraintConflicts = append(item.ConstraintConflicts, "受总配置比例或类别上限约束，未能满足规则下限")
		}
	}

	for iteration := 0; iteration < 64 && fundBudget-allocated > 1e-10; iteration++ {
		remaining := fundBudget - allocated
		weightSum := 0.0
		eligible := []int{}
		for index := range plan.Items {
			item := &plan.Items[index]
			if item.Frozen || item.TargetWeight >= item.RuleWeightMax-1e-10 || categoryTotals[item.Category] >= policy.CategoryCap-1e-10 {
				continue
			}
			eligible = append(eligible, index)
			weightSum += math.Max(item.Score, 1)
		}
		if len(eligible) == 0 || weightSum == 0 {
			break
		}
		progress := 0.0
		for _, index := range eligible {
			item := &plan.Items[index]
			share := remaining * math.Max(item.Score, 1) / weightSum
			fundRoom := item.RuleWeightMax - item.TargetWeight
			categoryRoom := policy.CategoryCap - categoryTotals[item.Category]
			amount := math.Min(share, math.Min(fundRoom, categoryRoom))
			if amount <= 0 {
				continue
			}
			item.TargetWeight += amount
			categoryTotals[item.Category] += amount
			allocated += amount
			progress += amount
		}
		if progress < 1e-12 {
			break
		}
	}

	for index := range plan.Items {
		item := &plan.Items[index]
		item.RuleWeightMin = roundWeight(item.RuleWeightMin)
		item.RuleWeightMax = roundWeight(item.RuleWeightMax)
		item.TargetWeight = roundWeight(item.TargetWeight)
		item.ChangeAmount = roundMoney((item.TargetWeight - item.CurrentWeight) * marketValue)
	}
	allocated = 0
	for _, item := range plan.Items {
		allocated += item.TargetWeight
	}
	if allocated > 1 {
		excess := allocated - 1
		for index := len(plan.Items) - 1; index >= 0 && excess > 0; index-- {
			item := &plan.Items[index]
			if item.Frozen || item.TargetWeight <= 0 {
				continue
			}
			reduction := math.Min(excess, item.TargetWeight)
			item.TargetWeight = roundWeight(item.TargetWeight - reduction)
			item.ChangeAmount = roundMoney((item.TargetWeight - item.CurrentWeight) * marketValue)
			excess -= reduction
		}
		allocated = 0
		for _, item := range plan.Items {
			allocated += item.TargetWeight
		}
	}
	plan.UnallocatedWeight = roundWeight(math.Max(0, 1-allocated))
	plan.UnallocatedAmount = roundMoney(plan.UnallocatedWeight * marketValue)
	plan.TotalWeight = roundWeight(allocated + plan.UnallocatedWeight)
	if plan.TotalWeight != 1 {
		plan.UnallocatedWeight = roundWeight(math.Max(0, plan.UnallocatedWeight+(1-plan.TotalWeight)))
		plan.UnallocatedAmount = roundMoney(plan.UnallocatedWeight * marketValue)
		plan.TotalWeight = 1
	}
	if plan.UnallocatedWeight > policy.MinimumUnallocated+1e-8 {
		plan.Conflicts = append(plan.Conflicts, "基金或类别上限限制了安全分配，剩余资金保留为待配置资金")
	}
	return plan
}

func sortAllocationInputs(items []AllocationFundInput) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Advice.Score == items[j].Advice.Score {
			return strings.Compare(items[i].Advice.FundCode, items[j].Advice.FundCode) < 0
		}
		return items[i].Advice.Score > items[j].Advice.Score
	})
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func cloneStrings(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	return append([]string(nil), items...)
}

func roundWeight(value float64) float64 { return math.Round(value*1e8) / 1e8 }
func roundMoney(value float64) float64  { return math.Round(value*100) / 100 }
