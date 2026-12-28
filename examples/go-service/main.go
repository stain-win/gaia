// Reference Go service: reads one secret from Gaia over mTLS before it listens,
// keeps it in memory and serves HTTP. Nothing it prints or answers holds
// anything derived from the value except its length.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/stain-win/gaia/libs/go/client"
)

const (
	namespace  = "production"
	secretID   = "database_url"
	listenAddr = ":8080"
)

func main() {
	secret, err := loadSecret(os.Getenv, fetchSecret)
	if err != nil {
		fail(err)
	}
	fmt.Println(loadedLine(secret))
	if err := serve(secret); err != nil {
		fail(err)
	}
}

// fail prints one line and exits. There is no retry loop: restarting is left to
// whatever runs the service.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "go-service:", err)
	os.Exit(1)
}

// loadedLine is the one line printed once the secret is in memory.
func loadedLine(secret string) string {
	return fmt.Sprintf("go-service: read %s/%s over mTLS (%d characters)", namespace, secretID, utf8.RuneCountInString(secret))
}

// loadSecret reads the secret once, with the client bundle that getenv names.
// Every error it returns names its cause, fix and docs page; an empty value is
// one of them.
func loadSecret(getenv func(string) string, fetch func(client.Config) (string, error)) (string, error) {
	cfg, err := checkBundle(getenv)
	if err != nil {
		return "", err
	}
	value, err := fetch(cfg)
	if err != nil {
		return "", explain(err)
	}
	if value == "" {
		return "", &startupError{
			cause: namespace + "/" + secretID + " is empty",
			fix:   "import a value for the client go-service that is not empty",
			url:   urlGuide,
		}
	}
	return value, nil
}

// fetchSecret connects over mTLS and reads the secret.
func fetchSecret(cfg client.Config) (string, error) {
	c, err := client.NewClient(cfg)
	if err != nil {
		return "", err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return c.GetSecret(ctx, namespace, secretID)
}

// server holds what the routes need. Use secret to open your database or call
// your upstream; never write it to a response or a log.
type server struct {
	secret string
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "secret loaded (%d characters)\n", utf8.RuneCountInString(s.secret))
	})
	return mux
}

// serve listens until SIGINT or SIGTERM, then lets running requests finish.
func serve(secret string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           (&server{secret: secret}).routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
