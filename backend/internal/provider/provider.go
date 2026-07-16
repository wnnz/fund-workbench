package provider

import (
	"context"
	"errors"
	"time"

	"fundanalysis/backend/internal/domain"
)

var ErrUnsupported = errors.New("provider operation is not supported")

type FundProfile struct {
	Code          string
	Name          string
	Category      string
	FundCompany   string
	Manager       string
	EstablishedOn *time.Time
	LatestSize    *float64
	Benchmark     string
	Fees          map[string]any
}

type RankingRow struct {
	Fund    domain.Fund
	Ranking domain.RankingSnapshot
}

type Provider interface {
	Name() string
	ListFunds(ctx context.Context) ([]domain.Fund, error)
	Profile(ctx context.Context, code string) (FundProfile, error)
	Rankings(ctx context.Context) ([]RankingRow, error)
	NAV(ctx context.Context, code string) ([]domain.NavPoint, error)
	Holdings(ctx context.Context, code string, year int) ([]domain.Holding, error)
	Industries(ctx context.Context, code string, year int) ([]domain.IndustryAllocation, error)
}

type Fallback struct {
	Primary  Provider
	Fallback Provider
}

func (f Fallback) Name() string { return f.Primary.Name() }

func (f Fallback) ListFunds(ctx context.Context) ([]domain.Fund, error) {
	value, err := f.Primary.ListFunds(ctx)
	if err == nil {
		return value, nil
	}
	return f.Fallback.ListFunds(ctx)
}

func (f Fallback) Profile(ctx context.Context, code string) (FundProfile, error) {
	value, err := f.Primary.Profile(ctx, code)
	if err == nil {
		return value, nil
	}
	return f.Fallback.Profile(ctx, code)
}

func (f Fallback) Rankings(ctx context.Context) ([]RankingRow, error) {
	value, err := f.Primary.Rankings(ctx)
	if err == nil {
		return value, nil
	}
	return f.Fallback.Rankings(ctx)
}

func (f Fallback) NAV(ctx context.Context, code string) ([]domain.NavPoint, error) {
	value, err := f.Primary.NAV(ctx, code)
	if err == nil {
		return value, nil
	}
	return f.Fallback.NAV(ctx, code)
}

func (f Fallback) Holdings(ctx context.Context, code string, year int) ([]domain.Holding, error) {
	value, err := f.Primary.Holdings(ctx, code, year)
	if err == nil {
		return value, nil
	}
	return f.Fallback.Holdings(ctx, code, year)
}

func (f Fallback) Industries(ctx context.Context, code string, year int) ([]domain.IndustryAllocation, error) {
	value, err := f.Primary.Industries(ctx, code, year)
	if err == nil {
		return value, nil
	}
	return f.Fallback.Industries(ctx, code, year)
}
