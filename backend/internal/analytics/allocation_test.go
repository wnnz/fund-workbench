package analytics

import (
	"math"
	"testing"

	"fundanalysis/backend/internal/domain"
)

func TestBuildAllocationPlanRiskConstraints(t *testing.T) {
	profiles := []string{domain.RiskCautious, domain.RiskSteady, domain.RiskBalanced, domain.RiskGrowth, domain.RiskAggressive}
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			inputs := []AllocationFundInput{}
			for index := 0; index < 7; index++ {
				inputs = append(inputs, AllocationFundInput{Advice: FundAdvice{FundCode: string(rune('A' + index)), FundName: "候选", Category: string(rune('X' + index%3)), Action: "consider_buy", Score: 90 - float64(index), Reasons: []string{}, CounterEvidence: []string{}, Vetoes: []string{}}})
			}
			plan := BuildAllocationPlan(profile, 100000, inputs)
			policy := PolicyForRiskProfile(profile)
			if len(plan.Items) != policy.MaxNewCandidates {
				t.Fatalf("candidate count=%d want=%d", len(plan.Items), policy.MaxNewCandidates)
			}
			if math.Abs(plan.TotalWeight-1) > 1e-9 {
				t.Fatalf("total=%f", plan.TotalWeight)
			}
			if plan.UnallocatedWeight+1e-8 < policy.MinimumUnallocated {
				t.Fatalf("unallocated=%f minimum=%f", plan.UnallocatedWeight, policy.MinimumUnallocated)
			}
			categories := map[string]float64{}
			weightSum := plan.UnallocatedWeight
			for _, item := range plan.Items {
				if item.TargetWeight > policy.FundCap+1e-8 {
					t.Fatalf("fund cap exceeded: %#v", item)
				}
				categories[item.Category] += item.TargetWeight
				weightSum += item.TargetWeight
			}
			if math.Abs(weightSum-1) > 1e-8 {
				t.Fatalf("item weights plus unallocated=%f", weightSum)
			}
			for category, weight := range categories {
				if weight > policy.CategoryCap+1e-8 {
					t.Fatalf("category %s=%f cap=%f", category, weight, policy.CategoryCap)
				}
			}
		})
	}
}

func TestBuildAllocationPlanFreezesInsufficientData(t *testing.T) {
	plan := BuildAllocationPlan(domain.RiskCautious, 200000, []AllocationFundInput{
		{Existing: true, CurrentWeight: .4, Advice: FundAdvice{FundCode: "FROZEN", FundName: "冻结基金", Category: "股票", Action: "data_insufficient", Score: 0, Vetoes: []string{"数据过期"}, Reasons: []string{}, CounterEvidence: []string{}}},
		{Existing: false, Advice: FundAdvice{FundCode: "NEW", FundName: "候选", Category: "债券", Action: "consider_buy", Score: 85, Vetoes: []string{}, Reasons: []string{"评分较高"}, CounterEvidence: []string{}}},
	})
	if len(plan.Items) != 2 || !plan.Items[0].Frozen || plan.Items[0].TargetWeight != .4 {
		t.Fatalf("frozen position changed: %#v", plan.Items)
	}
	if math.Abs(plan.TotalWeight-1) > 1e-9 {
		t.Fatalf("total=%f", plan.TotalWeight)
	}
}

func TestRiskAdjustedTargetBandCorrelationCap(t *testing.T) {
	correlation := .91
	for _, profile := range []string{domain.RiskCautious, domain.RiskBalanced, domain.RiskAggressive} {
		minTarget, maxTarget := RiskAdjustedTargetBand(90, profile, &correlation, nil)
		if maxTarget > .08 || minTarget > maxTarget {
			t.Fatalf("profile=%s band=%f-%f", profile, minTarget, maxTarget)
		}
	}
}
