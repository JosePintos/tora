package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
)

type Server struct {
	Config *config.Config
	Server *http.Server
}

func New(cfg *config.Config, resolver *resolvers.Resolver, logger *slog.Logger) *Server {
	router := NewRouter(resolver, logger, RouterOptions{
		Introspection: cfg.IsDevelopment(),
		OriginSecret:  cfg.Server.OriginSecret,
	})
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
		// Without these, a client that sends or reads very slowly holds a
		// connection (and a goroutine) open forever.
		ReadHeaderTimeout: 5 * time.Second,   // slow headers (Slowloris)
		ReadTimeout:       10 * time.Second,  // slow body, counted from the start of the request
		WriteTimeout:      30 * time.Second,  // whole request until the response is written
		IdleTimeout:       120 * time.Second, // keep-alive connections waiting for the next request
		// net/http reports panics outside GraphQL here. By default it writes plain
		// text, which the CloudWatch alarm on level ERROR would miss.
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	return &Server{
		Config: cfg,
		Server: server,
	}
}

func (s *Server) Run() error {
	return s.Server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
