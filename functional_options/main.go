package main

import (
	s "functional_options/server"
	"log/slog"
	"os"
)

func main() {

	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	jsonHandler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(jsonHandler)

	slog.SetDefault(logger)

	srv := s.NewServer(
		s.WithPort(8082),
		s.WithTLS(),
		s.WithLogger(logger),
	)

	if err := srv.Run(); err != nil {
		logger.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
