package pusher

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Pusher handles HTTP push requests to Uptime Kuma
type Pusher struct {
	client  *http.Client
	timeout time.Duration
}

// New creates a new Pusher with the specified timeout
func New(timeout time.Duration) *Pusher {
	return &Pusher{
		client: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// Result represents the outcome of a push attempt
type Result struct {
	Success    bool
	StatusCode int
	Latency    time.Duration
	Error      error
}

// Push sends a GET request to the Uptime Kuma push URL
// Returns the result including latency for the ping parameter
func (p *Pusher) Push(ctx context.Context, url string) Result {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{
			Success: false,
			Latency: time.Since(start),
			Error:   fmt.Errorf("failed to create request: %w", err),
		}
	}

	req.Header.Set("User-Agent", "uptime-kuma-agent/1.0")

	resp, err := p.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		return Result{
			Success: false,
			Latency: latency,
			Error:   fmt.Errorf("request failed: %w", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{
			Success:    false,
			StatusCode: resp.StatusCode,
			Latency:    latency,
			Error:      fmt.Errorf("unexpected status code: %d", resp.StatusCode),
		}
	}

	return Result{
		Success:    true,
		StatusCode: resp.StatusCode,
		Latency:    latency,
	}
}

// PushWithRetry attempts to push with retries on failure
func (p *Pusher) PushWithRetry(ctx context.Context, url string, maxRetries int) Result {
	var lastResult Result

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s...
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return Result{
					Success: false,
					Latency: lastResult.Latency,
					Error:   ctx.Err(),
				}
			case <-time.After(backoff):
			}
		}

		lastResult = p.Push(ctx, url)
		if lastResult.Success {
			return lastResult
		}
	}

	return lastResult
}
