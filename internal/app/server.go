package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/vladen41k/event-collector/config"
	grpcadapter "github.com/vladen41k/event-collector/internal/adapters/grpc"
	"github.com/vladen41k/event-collector/internal/adapters/kafka"
	"github.com/vladen41k/event-collector/internal/api/http/v1"
)

type Server struct {
	srv *http.Server
	log *slog.Logger
}

func NewHTTPServer(cfg *config.Config, log *slog.Logger, producer *kafka.Producer, grpcClient *grpcadapter.Client) *Server {
	handlerServer := v1.NewHandlerServer(log, producer, grpcClient, cfg.AppName)
	router := chi.NewRouter()
	handler := v1.NewStrictHandler(handlerServer, nil)
	v1.HandlerFromMux(handler, router)

	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	return &Server{srv: srv, log: log}
}

func (s *Server) RunHTTPServer(errCh chan error) {
	s.log.Info("http server started", slog.String("addr", s.srv.Addr))
	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		errCh <- err
	}
	close(errCh)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
