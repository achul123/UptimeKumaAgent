package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"sync"
	"time"

	"github.com/achul123/uptime-kuma-agent/internal/config"
	"github.com/achul123/uptime-kuma-agent/internal/pusher"
)

// Monitor handles the push loop for a single Uptime Kuma monitor
type Monitor struct {
	cfg     config.Monitor
	pusher  *pusher.Pusher
	logger  *slog.Logger
	stats   Stats
	statsMu sync.RWMutex
}

// Stats tracks monitor statistics
type Stats struct {
	TotalPushes    int64
	SuccessCount   int64
	FailureCount   int64
	LastPushTime   time.Time
	LastSuccess    time.Time
	LastError      error
	LastLatency    time.Duration
	AverageLatency time.Duration
}

// New creates a new Monitor
func New(cfg config.Monitor, logger *slog.Logger) *Monitor {
	return &Monitor{
		cfg:    cfg,
		pusher: pusher.New(cfg.Timeout),
		logger: logger.With("monitor", cfg.Name),
	}
}

// Run starts the push loop and blocks until context is cancelled
func (m *Monitor) Run(ctx context.Context) {
	m.logger.Info("starting monitor",
		"interval", m.cfg.Interval,
		"timeout", m.cfg.Timeout,
	)

	// Initial push immediately
	m.push(ctx)

	ticker := time.NewTicker(m.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			m.logger.Info("monitor stopped")
			return
		case <-ticker.C:
			m.push(ctx)
		}
	}
}

// push performs a single push and updates stats
func (m *Monitor) push(ctx context.Context) {
	// Build URL with ping parameter
	pushURL := m.buildPushURL()

	result := m.pusher.PushWithRetry(ctx, pushURL, 2)

	m.statsMu.Lock()
	m.stats.TotalPushes++
	m.stats.LastPushTime = time.Now()
	m.stats.LastLatency = result.Latency

	// Update average latency (simple moving average)
	if m.stats.AverageLatency == 0 {
		m.stats.AverageLatency = result.Latency
	} else {
		m.stats.AverageLatency = (m.stats.AverageLatency + result.Latency) / 2
	}

	if result.Success {
		m.stats.SuccessCount++
		m.stats.LastSuccess = time.Now()
		m.stats.LastError = nil
		m.statsMu.Unlock()

		m.logger.Debug("push successful",
			"latency", result.Latency,
			"status", result.StatusCode,
		)
	} else {
		m.stats.FailureCount++
		m.stats.LastError = result.Error
		m.statsMu.Unlock()

		m.logger.Warn("push failed",
			"error", result.Error,
			"latency", result.Latency,
		)
	}
}

// buildPushURL adds the ping parameter to the push URL
func (m *Monitor) buildPushURL() string {
	// The ping parameter is added when we have a successful push
	// Uptime Kuma expects: /api/push/TOKEN?status=up&msg=OK&ping=123
	u, err := url.Parse(m.cfg.PushURL)
	if err != nil {
		return m.cfg.PushURL
	}

	q := u.Query()
	if q.Get("status") == "" {
		q.Set("status", "up")
	}
	if q.Get("msg") == "" {
		q.Set("msg", "OK")
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// GetStats returns a copy of the current stats
func (m *Monitor) GetStats() Stats {
	m.statsMu.RLock()
	defer m.statsMu.RUnlock()
	return m.stats
}

// Manager orchestrates multiple monitors
type Manager struct {
	monitors []*Monitor
	logger   *slog.Logger
}

// NewManager creates a new Manager
func NewManager(cfg *config.Config, logger *slog.Logger) *Manager {
	monitors := make([]*Monitor, len(cfg.Monitors))
	for i, mcfg := range cfg.Monitors {
		monitors[i] = New(mcfg, logger)
	}

	return &Manager{
		monitors: monitors,
		logger:   logger,
	}
}

// Run starts all monitors and blocks until context is cancelled
func (m *Manager) Run(ctx context.Context) {
	m.logger.Info("starting monitor manager", "count", len(m.monitors))

	var wg sync.WaitGroup

	for _, mon := range m.monitors {
		wg.Add(1)
		go func(mon *Monitor) {
			defer wg.Done()
			mon.Run(ctx)
		}(mon)
	}

	wg.Wait()
	m.logger.Info("all monitors stopped")
}

// GetAllStats returns stats for all monitors
func (m *Manager) GetAllStats() map[string]Stats {
	stats := make(map[string]Stats, len(m.monitors))
	for _, mon := range m.monitors {
		stats[mon.cfg.Name] = mon.GetStats()
	}
	return stats
}

// PrintStats logs current stats for all monitors
func (m *Manager) PrintStats() {
	for _, mon := range m.monitors {
		stats := mon.GetStats()
		m.logger.Info("monitor stats",
			"name", mon.cfg.Name,
			"total", stats.TotalPushes,
			"success", stats.SuccessCount,
			"failures", stats.FailureCount,
			"avg_latency", stats.AverageLatency,
		)
	}
}

// FormatStats returns a formatted string of all stats
func (m *Manager) FormatStats() string {
	var result string
	for _, mon := range m.monitors {
		stats := mon.GetStats()
		successRate := float64(0)
		if stats.TotalPushes > 0 {
			successRate = float64(stats.SuccessCount) / float64(stats.TotalPushes) * 100
		}
		result += fmt.Sprintf("[%s] Total: %d, Success: %d (%.1f%%), Avg Latency: %s\n",
			mon.cfg.Name,
			stats.TotalPushes,
			stats.SuccessCount,
			successRate,
			stats.AverageLatency,
		)
	}
	return result
}
