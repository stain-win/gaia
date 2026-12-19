package grpcclient

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// ClientOptions contains optional parameters for creating a gRPC client connection.
type ClientOptions struct {
	// UserAgent is the user agent string to send with gRPC requests.
	// If empty, no user agent will be set.
	UserAgent string

	// ServerName is the expected server name in the certificate.
	// Defaults to "localhost" if empty.
	ServerName string
}

// pathPresent reports whether path exists. A path that cannot be inspected
// counts as present: the remedies below that replace a CA are only offered when
// the CA files are known to be absent.
func pathPresent(path string) bool {
	_, err := os.Stat(path)
	return err == nil || !errors.Is(err, fs.ErrNotExist)
}

// missingCertsRemedy returns the "To fix this" text for the state found in the
// certificates directory. Replacing a CA invalidates every certificate issued
// from it, so `gaia certs generate` is offered only where no CA file exists
// (first setup), or with --force when only ca.key survives. The message holds
// file paths and command names only.
func missingCertsRemedy(cfg *config.Config, caCertFile string) string {
	caKeyFile := filepath.Join(cfg.TLS.CertsDirectory, certs.CAKeyFile)
	caCertPresent, caKeyPresent := pathPresent(caCertFile), pathPresent(caKeyFile)

	switch {
	case !caCertPresent && !caKeyPresent:
		return "\nTo fix this (first setup: no CA exists in this directory):\n" +
			"  1. Run: gaia setup (recommended)\n" +
			"  2. Or run: gaia certs generate\n"
	case caCertPresent && caKeyPresent:
		cert, key := cfg.GaiaClientCertFile, cfg.GaiaClientKeyFile
		if name, ok := strings.CutSuffix(cert, ".crt"); ok && name != "" && key == name+".key" && !strings.ContainsAny(name, `/\`) {
			return fmt.Sprintf("\nTo fix this: the CA exists, so issue the admin client certificate from it:\n"+
				"  gaia certs create-client %s --admin\n"+
				"Do not replace the CA: that invalidates every certificate issued from it.\n", name)
		}
		return fmt.Sprintf("\nTo fix this: the CA exists, so issue the admin client certificate from it:\n"+
			"  gaia certs create-client <client-name> --admin\n"+
			"It writes <client-name>.crt and <client-name>.key; set gaia_client_cert_file to %q and gaia_client_key_file to %q in the config, or issue the certificate under a name that makes them match.\n"+
			"Do not replace the CA: that invalidates every certificate issued from it.\n", cert, key)
	case caKeyPresent:
		return "\nTo fix this: ca.key is here but ca.crt is not: restore ca.crt from a backup.\n" +
			"Only if no backup exists: `gaia certs generate --force` replaces the CA, and that invalidates every certificate issued from it.\n"
	default:
		return "\nTo fix this: ca.crt is here but ca.key is not, so a new admin certificate cannot be issued here;\n" +
			"copy the admin certificate and key (" + cfg.GaiaClientCertFile + " and " + cfg.GaiaClientKeyFile + ") from the host that holds ca.key.\n"
	}
}

// NewAdminConnection establishes a secure gRPC connection to the Gaia daemon
// using the admin/gaia client certificate.
//
// This function handles mTLS setup using:
// - CA certificate for server verification
// - Client certificate and key for client authentication
//
// The connection uses the daemon address and TLS configuration from the provided config.
func NewAdminConnection(cfg *config.Config, opts *ClientOptions) (*grpc.ClientConn, error) {
	if opts == nil {
		opts = &ClientOptions{}
	}

	// Build paths to certificates
	caCertFile := filepath.Join(cfg.TLS.CertsDirectory, cfg.TLS.CACert)
	clientCertFile := filepath.Join(cfg.TLS.CertsDirectory, cfg.GaiaClientCertFile)
	clientKeyFile := filepath.Join(cfg.TLS.CertsDirectory, cfg.GaiaClientKeyFile)

	// Check individual certificate files exist to give precise error messages
	missingFiles := make([]string, 0, 3)
	for _, f := range []string{caCertFile, clientCertFile, clientKeyFile} {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			missingFiles = append(missingFiles, f)
		}
	}
	if len(missingFiles) > 0 {
		msg := "required certificate file(s) not found:\n"
		for _, f := range missingFiles {
			msg += fmt.Sprintf("  - %s\n", f)
		}
		msg += missingCertsRemedy(cfg, caCertFile)
		msg += fmt.Sprintf("\nLooking in directory: %s", cfg.TLS.CertsDirectory)
		return nil, fmt.Errorf("%s", msg)
	}

	// Load client certificate and key
	clientCert, err := tls.LoadX509KeyPair(clientCertFile, clientKeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load client certificate from '%s' and '%s': %w", clientCertFile, clientKeyFile, err)
	}

	// Load CA certificate
	caCert, err := os.ReadFile(caCertFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read CA certificate from '%s': %w", caCertFile, err)
	}

	// Create certificate pool with CA
	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to append CA certificate to pool")
	}

	// Set server name (default to localhost)
	serverName := opts.ServerName
	if serverName == "" {
		serverName = "localhost"
	}

	// Configure TLS credentials
	tlsConfig := &tls.Config{
		ServerName:   serverName,
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      certPool,
		// Match the daemon, which requires TLS 1.3.
		MinVersion: tls.VersionTLS13,
	}
	creds := credentials.NewTLS(tlsConfig)

	// Build gRPC dial options
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
	}

	// Add user agent if provided
	if opts.UserAgent != "" {
		dialOpts = append(dialOpts, grpc.WithUserAgent(opts.UserAgent))
	}

	// Create connection
	conn, err := grpc.NewClient(cfg.Daemon.ListenAddr, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	return conn, nil
}

// NewConnection is a convenience function that creates a connection with default options.
func NewConnection(cfg *config.Config) (*grpc.ClientConn, error) {
	return NewAdminConnection(cfg, nil)
}
