package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/achul123/uptime-kuma-agent/internal/config"
	"github.com/achul123/uptime-kuma-agent/internal/monitor"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	// Parse flags
	configPath := flag.String("config", "", "Path to config file (default: /etc/uptime-kuma-agent/config.yaml)")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("uptime-kuma-agent %s (built %s)\n", version, buildTime)
		os.Exit(0)
	}

	// Default config path
	if *configPath == "" {
		// Check common locations
		paths := []string{
			"config.yaml",
			"/etc/uptime-kuma-agent/config.yaml",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				*configPath = p
				break
			}
		}
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nUsage:\n")
		fmt.Fprintf(os.Stderr, "  1. Create a config.yaml file (see config.example.yaml)\n")
		fmt.Fprintf(os.Stderr, "  2. Or set environment variables:\n")
		fmt.Fprintf(os.Stderr, "     UPTIME_KUMA_URL=https://your-uptime-kuma/api/push/TOKEN\n")
		fmt.Fprintf(os.Stderr, "     UPTIME_KUMA_INTERVAL=60s (optional, default: 60s)\n")
		os.Exit(1)
	}

	// Setup logger
	logLevel := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	logger.Info("uptime-kuma-agent starting",
		"version", version,
		"monitors", len(cfg.Monitors),
	)

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Info("received shutdown signal", "signal", sig)
		cancel()
	}()

	// Create and run monitor manager
	manager := monitor.NewManager(cfg, logger)
	manager.Run(ctx)

	logger.Info("uptime-kuma-agent stopped")
}
