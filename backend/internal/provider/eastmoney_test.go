package provider

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestFamilyKey(t *testing.T) {
	cases := map[string]string{"中海可转债债券A": "中海可转债债券", "中海可转债债券C": "中海可转债债券", "华夏成长混合": "华夏成长混合", "某基金(A)": "某基金"}
	for input, want := range cases {
		if got := FamilyKey(input); got != want {
			t.Errorf("FamilyKey(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestEastmoneyCalendarDateUsesChinaCalendarDay(t *testing.T) {
	timestamp := time.Date(2026, time.August, 3, 16, 0, 0, 0, time.UTC).UnixMilli()
	got := eastmoneyCalendarDate(timestamp)
	if formatted := got.Format("2006-01-02"); formatted != "2026-08-04" {
		t.Fatalf("eastmoneyCalendarDate()=%s, want 2026-08-04", formatted)
	}
}

func TestEastmoneyLiveContracts(t *testing.T) {
	if os.Getenv("LIVE_DATA_TEST") == "" {
		t.Skip("set LIVE_DATA_TEST=1 to check public endpoints")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p := NewEastmoney()
	funds, err := p.ListFunds(ctx)
	if err != nil || len(funds) < 1000 {
		t.Fatalf("fund list: len=%d err=%v", len(funds), err)
	}
	nav, err := p.NAV(ctx, "000001")
	if err != nil || len(nav) < 500 {
		t.Fatalf("NAV: len=%d err=%v", len(nav), err)
	}
	profile, err := p.Profile(ctx, "000001")
	if err != nil || profile.Name == "" {
		t.Fatalf("profile: %+v err=%v", profile, err)
	}
	rankings, err := p.Rankings(ctx)
	if err != nil || len(rankings) < 1000 {
		t.Fatalf("rankings: len=%d err=%v", len(rankings), err)
	}
	holdings, err := p.Holdings(ctx, "000001", time.Now().Year())
	if err != nil || len(holdings) == 0 {
		t.Fatalf("holdings: len=%d err=%v", len(holdings), err)
	}
	industries, err := p.Industries(ctx, "000001", time.Now().Year())
	if err != nil || len(industries) == 0 {
		t.Fatalf("industries: len=%d err=%v", len(industries), err)
	}
}
