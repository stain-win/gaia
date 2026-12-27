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

	"github.com/stain-win/gaia/libs/go/client"
)

const (
	namespace  = "production"
	secretID   = "database_url"
	listenAddr = ":8080"
)

func main() {
	secret, err := loadSecret()
	if err != nil {
		fail(err)
	}
	fmt.Printf("go-service: read %s/%s over mTLS (%d characters)\n", namespace, secretID, len(secret))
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

// loadSecret connects with the client bundle named by the four GAIA_* variables
// and reads the secret once. An empty value is an error.
func loadSecret() (string, error) {
	env := map[string]string{}
	for _, k := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		if env[k] = os.Getenv(k); env[k] == "" {
			return "", fmt.Errorf("%s is not set", k)
		}
	}
	c, err := client.NewClient(client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	})
	if err != nil {
		return "", err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	value, err := c.GetSecret(ctx, namespace, secretID)
	if err != nil {
		return "", err
	}
	if value == "" {
		return "", fmt.Errorf("%s/%s is empty", namespace, secretID)
	}
	return value, nil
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
		fmt.Fprintf(w, "secret loaded (%d characters)\n", len(s.secret))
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
