package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hexbit-back/internal/config"
	"hexbit-back/internal/database"
	"hexbit-back/internal/httpapi"
	"hexbit-back/internal/provider/alibaba"
	"hexbit-back/internal/service"
	"hexbit-back/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	ctx := context.Background()
	db, err := database.Open(ctx, cfg)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if cfg.MigrateOnStart {
		if err := database.Migrate(ctx, db); err != nil {
			logger.Error("database migration failed", "error", err)
			os.Exit(1)
		}
		logger.Info("database migrations completed")
	}

	repository := store.New(db)
	appService := service.New(repository, cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL)
	shutdownSignal, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if cfg.Alibaba.Enabled {
		providerClient, providerErr := alibaba.New(cfg.Alibaba)
		if providerErr != nil {
			logger.Error("aliyun provider initialization failed", "error", providerErr)
			os.Exit(1)
		}
		appService.SetECSProvider(providerClient)
		networkClient, networkErr := alibaba.NewNetworkClient(cfg.Alibaba)
		if networkErr != nil {
			logger.Error("aliyun network provider initialization failed", "error", networkErr)
			os.Exit(1)
		}
		storageClient, storageErr := alibaba.NewStorageClient(cfg.Alibaba)
		if storageErr != nil {
			logger.Error("aliyun storage provider initialization failed", "error", storageErr)
			os.Exit(1)
		}
		appService.SetNetworkProvider(networkClient)
		appService.SetStorageProvider(storageClient)
		securityClient, securityErr := alibaba.NewSecurityClient(cfg.Alibaba)
		if securityErr != nil {
			logger.Error("aliyun security provider initialization failed", "error", securityErr)
			os.Exit(1)
		}
		appService.SetSecurityProvider(securityClient)
		appService.SetECSProviderOptions(service.ECSProviderOptions{
			RegionID: cfg.Alibaba.RegionID, DefaultInstanceType: cfg.Alibaba.DefaultInstanceType,
			DefaultImageID: cfg.Alibaba.DefaultImageID, DefaultVSwitchID: cfg.Alibaba.DefaultVSwitchID,
			DefaultSecurityGroupID: cfg.Alibaba.DefaultSecurityGroupID, InstanceTypeMap: cfg.Alibaba.InstanceTypeMap,
		})
		logger.Info("aliyun ecs provider enabled", "region", cfg.Alibaba.RegionID, "account_id", cfg.Alibaba.AccountID)
	}
	appService.StartProviderSyncScheduler(shutdownSignal)
	handler := httpapi.New(appService, repository, logger, cfg.CORSAllowedOrigins, cfg.EnableDemoTopUp)
	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("api listening", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()
	<-shutdownSignal.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("api stopped")
}
