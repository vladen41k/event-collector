package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vladen41k/event-collector/config"
	grpcadapter "github.com/vladen41k/event-collector/internal/adapters/grpc"
	"github.com/vladen41k/event-collector/internal/adapters/kafka"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func Start(cfg *config.Config) error {
	log := setupLogger(cfg.Env)
	log.Info("Start Event Collector", slog.String("env", cfg.Env))
	log.Debug("debug messages are enabled")

	kafkaProducer := kafka.NewProducer(&cfg.KafkaProducer)
	defer func() {
		if err := kafkaProducer.Close(); err != nil {
			log.Error("Сlose kafka error", "err", err)
		}
	}()

	grpcClient, err := grpcadapter.NewClient(&cfg.GRPCClient)
	if err != nil {
		return fmt.Errorf("grpcadapter.NewClient: %w", err)
	}
	defer func() {
		if err := grpcClient.Close(); err != nil {
			log.Error("close grpc client error", "err", err)
		}
	}()

	server := NewHTTPServer(cfg, log, kafkaProducer, grpcClient)
	serverErr := make(chan error, 1)

	go server.RunHTTPServer(serverErr)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-done:
		log.Info("shutdown signal received", slog.String("signal", sig.String()))
	case err := <-serverErr:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTPServer.Timeout)
	defer cancel()

	return server.Shutdown(ctx)
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
