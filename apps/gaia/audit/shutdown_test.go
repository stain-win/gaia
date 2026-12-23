package audit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

type discardBackend struct{}

func (discardBackend) Type() string                      { return "discard" }
func (discardBackend) Log(context.Context, *Entry) error { return nil }
func (discardBackend) Close() error                      { return nil }

// Requests still in flight at shutdown keep logging while Close runs. That must
// neither panic nor race.
func TestLogger_LogDuringClose(t *testing.T) {
	for range 300 {
		l := NewLogger(LoggerConfig{Enabled: true, LogRequest: true, LogResponse: true, BufferSize: 64}, discardBackend{})
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				<-start
				for range 50 {
					l.Log(NewRequestEntry("id", "/gaia.GaiaClient/GetSecret", "127.0.0.1:1", Auth{}))
				}
			})
		}
		close(start)
		if err := l.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		wg.Wait()
	}
}

func TestWebhookBackend_DoesNotFollowRedirects(t *testing.T) {
	var reached atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		if key := r.Header.Get("X-API-Key"); key != "" {
			t.Errorf("the redirect target received X-API-Key %q", key)
		}
	}))
	defer target.Close()
	endpoint := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer endpoint.Close()

	b, err := NewWebhookBackend(BackendConfig{Path: endpoint.URL, Options: BackendOptions{Headers: `{"X-API-Key":"made-up"}`}})
	if err != nil {
		t.Fatalf("NewWebhookBackend: %v", err)
	}
	if err := b.Log(context.Background(), NewRequestEntry("id", "op", "127.0.0.1:1", Auth{})); err == nil {
		t.Error("Log succeeded, want an error naming the redirect status")
	}
	if n := reached.Load(); n != 0 {
		t.Errorf("the redirect target was called %d times, want 0", n)
	}
}
