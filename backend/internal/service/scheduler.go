package service

import (
	"context"
	"log/slog"
	"time"

	"fundanalysis/backend/internal/store"
	"github.com/robfig/cron/v3"
)

func StartScheduler(locationName string, jobs *JobManager, store *store.Store) (*cron.Cron, error) {
	location, err := time.LoadLocation(locationName)
	if err != nil {
		return nil, err
	}
	scheduler := cron.New(cron.WithLocation(location))
	register := func(spec, jobType string) {
		_, _ = scheduler.AddFunc(spec, func() {
			if _, err := jobs.Enqueue(context.Background(), jobType, map[string]any{"scheduled": true}, nil); err != nil {
				slog.Error("schedule job", "type", jobType, "error", err)
			}
		})
	}
	register("0 9 * * 0", "sync_universe")
	register("30 22 * * 1-5", "sync_rankings")
	register("45 22 * * 1-5", "refresh_watchlist")
	_, _ = scheduler.AddFunc("15 3 * * *", func() { _ = store.CleanupExpiredSessions(context.Background()) })
	scheduler.Start()
	return scheduler, nil
}
