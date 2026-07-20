package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/flyfy1/mcp-debate-hub/backend/internal/hub"
	"github.com/flyfy1/mcp-debate-hub/backend/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dbPath := env("DEBATE_DB_PATH", "./data/debate-hub.db")
	store, err := hub.NewStore(dbPath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	origins := strings.Split(env("APP_ORIGIN", "http://localhost:5173"), ",")
	addr := env("LISTEN_ADDR", ":8080")
	httpServer := &http.Server{Addr: addr, Handler: server.New(store, origins, logger), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 90 * time.Second}
	logger.Info("debate hub listening", "address", addr, "database", dbPath)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
