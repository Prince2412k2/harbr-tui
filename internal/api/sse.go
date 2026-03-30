package api

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/harbr/tui/internal/models"
)

type sseStatusKey struct{}

type SSEStatus struct {
	Connected bool
	Backoff   time.Duration
	Err       error
}

type SSEStatusFn func(SSEStatus)

// WithSSEStatus attaches a status callback used by Connect.
func WithSSEStatus(ctx context.Context, fn SSEStatusFn) context.Context {
	if fn == nil {
		return ctx
	}
	return context.WithValue(ctx, sseStatusKey{}, fn)
}

func statusFn(ctx context.Context) SSEStatusFn {
	fn, _ := ctx.Value(sseStatusKey{}).(SSEStatusFn)
	return fn
}

// Connect opens an SSE connection to the log stream endpoint.
// It reads events until ctx is cancelled, sending each parsed LogLine to out.
// On disconnect, it sleeps backoff duration and reconnects.
func Connect(ctx context.Context, url, token string, out chan<- models.LogLine) error {
	backoff := 1 * time.Second
	fn := statusFn(ctx)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := connectOnce(ctx, url, token, out)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if fn != nil {
				fn(SSEStatus{Connected: false, Backoff: backoff, Err: err})
			}
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
			continue
		}
		backoff = 1 * time.Second
	}
}

func connectOnce(ctx context.Context, url, token string, out chan<- models.LogLine) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("Accept", "text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	hc := &http.Client{Timeout: 0}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(resp.Status)
	}
	if fn := statusFn(ctx); fn != nil {
		fn(SSEStatus{Connected: true})
	}

	s := bufio.NewScanner(resp.Body)
	// Allow longer lines for logs.
	buf := make([]byte, 0, 64*1024)
	s.Buffer(buf, 2*1024*1024)

	for s.Scan() {
		line := s.Text()
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" {
			continue
		}
		var ll models.LogLine
		if err := json.Unmarshal([]byte(payload), &ll); err != nil {
			continue
		}
		select {
		case out <- ll:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := s.Err(); err != nil {
		return err
	}
	return errors.New("sse disconnected")
}
