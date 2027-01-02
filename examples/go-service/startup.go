// Startup failures. Each one is reported as a single line that names the cause,
// the fix and the docs page. The order is fixed: variables first, then the
// bundle files (CA certificate, client certificate, client key), then the daemon.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/stain-win/gaia/libs/go/client"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	urlGuide       = "https://stain-win.github.io/integrations/go"
	urlCertValid   = "https://stain-win.github.io/troubleshooting/cert.valid"
	urlPermissions = "https://stain-win.github.io/troubleshooting/cert.permissions"
	urlLocked      = "https://stain-win.github.io/troubleshooting/database.unlocked"
	urlPolicy      = "https://stain-win.github.io/troubleshooting/policy.access"
	urlReachable   = "https://stain-win.github.io/troubleshooting/daemon.reachable"
)

// startupError says why the service cannot start, what to do and where to read more.
type startupError struct {
	cause, fix, url string
}

func (e *startupError) Error() string {
	// A wrapped error can span lines; the report is always one line.
	return fmt.Sprintf("cannot read %s/%s: %s. Fix: %s. See %s",
		namespace, secretID, strings.Join(strings.Fields(e.cause), " "), e.fix, e.url)
}

// checkBundle returns the client configuration once all four variables are set,
// each bundle file opens and the three load as a certificate bundle.
func checkBundle(getenv func(string) string) (client.Config, error) {
	names := []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"}
	env := map[string]string{}
	for _, name := range names {
		if env[name] = getenv(name); env[name] == "" {
			return client.Config{}, &startupError{
				cause: name + " is not set",
				fix:   "set the four GAIA_* variables, as compose.gaia.yaml does",
				url:   urlGuide,
			}
		}
	}
	for _, name := range names[1:] {
		f, err := os.Open(env[name])
		if err != nil {
			return client.Config{}, bundleError(name, err)
		}
		f.Close()
	}
	if err := parseBundle(env); err != nil {
		return client.Config{}, err
	}
	return client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	}, nil
}

// parseBundle loads the three files as the client will. The client reports a file
// that is not what it should be with an error that is neither a file error nor a
// gRPC status, which would read as a daemon that cannot be reached.
func parseBundle(env map[string]string) error {
	const fix = "use the three files that `gaia clients register go-service` wrote, all from the same registration"
	for _, name := range []string{"GAIA_CA_CERT", "GAIA_CLIENT_CERT"} {
		data, err := os.ReadFile(env[name])
		if err != nil {
			return bundleError(name, err)
		}
		if !x509.NewCertPool().AppendCertsFromPEM(data) {
			return &startupError{cause: name + " names " + env[name] + ", and that file is not a PEM certificate", fix: fix, url: urlCertValid}
		}
	}
	// The error says what is wrong with the pair and holds nothing of the key.
	if _, err := tls.LoadX509KeyPair(env["GAIA_CLIENT_CERT"], env["GAIA_CLIENT_KEY"]); err != nil {
		return &startupError{cause: "the client certificate and key do not load: " + err.Error(), fix: fix, url: urlCertValid}
	}
	return nil
}

// bundleError reports the bundle file that the variable name cannot open.
func bundleError(name string, err error) *startupError {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		e := explain(err)
		e.cause = name + " names " + e.cause
		return e
	}
	return &startupError{
		cause: name + " cannot be opened: " + err.Error(),
		fix:   "point the variable at a file of the bundle that `gaia clients register go-service` wrote",
		url:   urlCertValid,
	}
}

// explain maps an error from opening a bundle file, connecting or reading the
// secret to its cause, fix and docs page.
func explain(err error) *startupError {
	var path string
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		path = pathErr.Path
	}

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return &startupError{
			cause: path + ", and that file does not exist",
			fix:   "mount the bundle that `gaia clients register go-service` wrote and point the variable at it",
			url:   urlCertValid,
		}
	case errors.Is(err, fs.ErrPermission):
		return &startupError{
			cause: path + ", and this process cannot open it (permission denied)",
			fix:   "run the service as the user that registered the client; the key stays mode 0600, readable by that user only",
			url:   urlPermissions,
		}
	}

	switch status.Code(err) {
	case codes.FailedPrecondition:
		return &startupError{
			cause: "the Gaia daemon is locked",
			fix:   "unlock it (in the Docker Compose stack: docker compose restart daemon)",
			url:   urlLocked,
		}
	case codes.PermissionDenied:
		// The daemon uses this code for a revoked or unregistered client too, and
		// a policy changes neither. The client wraps the error, so look inside it.
		switch {
		case strings.Contains(err.Error(), "client has been revoked"):
			return &startupError{
				cause: "client has been revoked",
				fix:   "ask the operator, who may have revoked it on purpose; only with their agreement register a new client name, import the secret under it and mount its bundle",
				url:   urlCertValid,
			}
		case strings.Contains(err.Error(), "client is not registered"):
			return &startupError{
				cause: "client is not registered",
				fix:   "register it with `gaia clients register go-service`, import the secret and mount the bundle it wrote",
				url:   urlCertValid,
			}
		}
		return &startupError{
			cause: "the policy of this client does not allow it",
			fix:   "give go-service read and list on go-service/production/*",
			url:   urlPolicy,
		}
	case codes.NotFound:
		return &startupError{
			cause: "the daemon has no such secret for this client",
			fix:   "import production/database_url for the client go-service",
			url:   urlGuide,
		}
	}
	// Unavailable, a deadline, a TLS failure and anything else met on the way.
	return &startupError{
		cause: "cannot reach the Gaia daemon: " + err.Error(),
		fix:   "check that the daemon runs and that GAIA_ADDRESS is a name its server certificate carries",
		url:   urlReachable,
	}
}
