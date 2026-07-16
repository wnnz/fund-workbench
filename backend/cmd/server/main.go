package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fundanalysis/backend/internal/api"
	"fundanalysis/backend/internal/config"
	"fundanalysis/backend/internal/database"
	"fundanalysis/backend/internal/provider"
	"fundanalysis/backend/internal/service"
	"fundanalysis/backend/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err)
		os.Exit(1)
	}
	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err = database.Migrate(ctx, db); err != nil {
		slog.Error("migrations", "error", err)
		os.Exit(1)
	}
	st := store.New(db)
	eastmoney := provider.NewEastmoney()
	var dataProvider provider.Provider = eastmoney
	if cfg.DataProvider == "tushare" && cfg.TushareToken != "" {
		dataProvider = provider.Fallback{Primary: provider.NewTushare(cfg.TushareToken), Fallback: eastmoney}
	}
	fundService := &service.FundService{Store: st, Provider: dataProvider}
	jobs := service.NewJobManager(st, fundService)
	scheduler, err := service.StartScheduler(cfg.SyncTimezone, jobs, st)
	if err != nil {
		slog.Error("scheduler", "error", err)
		os.Exit(1)
	}
	defer scheduler.Stop()
	handler := api.NewServer(cfg, db, st, fundService, jobs).Router()
	server := &http.Server{Addr: cfg.Address(), Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 90 * time.Second}
	go func() {
		slog.Info("fund analysis server started", "address", "http://"+cfg.Address(), "provider", dataProvider.Name())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server", "error", err)
			os.Exit(1)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
