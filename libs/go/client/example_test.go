package client_test

// The lines between the prose markers of each example are compared with the go
// blocks of apps/docs/data/clients/go.md, which the docs site shows, so the
// snippets an integrator copies always compile. The examples have no Output
// comment: they are compiled and vetted but never run, because running them
// would need a daemon.

import (
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/stain-win/gaia/libs/go/client"
	"github.com/stain-win/gaia/libs/go/gaiatest"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// gaiaClient stands in for the client the page builds with client.NewClient.
var gaiaClient *client.Client

// ExampleClient_GetSecret_errors is the snippet of "Namespaces and errors".
func ExampleClient_GetSecret_errors() {
	// prose:begin
	ctx := context.Background()

	secret, err := gaiaClient.GetSecret(ctx, "production", "database_url")
	switch status.Code(err) {
	case codes.OK:
		// Report the length, never the secret itself.
		fmt.Printf("database_url has %d characters\n", len(secret))
	case codes.PermissionDenied: // PERMISSION_DENIED: grant read on my-app/production/* in the policy
	case codes.NotFound: // NOT_FOUND: the secret id does not exist in that namespace
	case codes.FailedPrecondition: // FAILED_PRECONDITION: the daemon is locked, unlock it first
	}
	// prose:end
}

// ExampleClient_ListSecrets is the snippet of client.Client.ListSecrets.
func ExampleClient_ListSecrets() {
	// prose:begin
	ctx := context.Background()

	all, err := gaiaClient.ListSecrets(ctx)
	if err != nil {
		log.Fatalf("list secrets: %v", err)
	}
	for namespace, secrets := range all {
		// Report the count, never the values.
		fmt.Printf("%s: %d secrets\n", namespace, len(secrets))
	}

	production, err := gaiaClient.ListSecrets(ctx, "production")
	if err != nil {
		log.Fatalf("list the production secrets: %v", err)
	}
	fmt.Printf("production: %d secrets\n", len(production["production"]))
	// prose:end
}

// ExampleClient_LoadEnv is the snippet of client.Client.LoadEnv.
func ExampleClient_LoadEnv() {
	// prose:begin
	ctx := context.Background()

	// Sets DATABASE_URL from the secret database_url.
	if err := gaiaClient.LoadEnv(ctx); err != nil {
		log.Fatalf("load secrets: %v", err)
	}

	// Sets GAIA_PRODUCTION_DATABASE_URL from production/database_url.
	opts := client.LoadEnvOptions{Prefix: "GAIA", UseNamespace: true}
	if err := gaiaClient.LoadEnv(ctx, opts); err != nil {
		log.Fatalf("load secrets: %v", err)
	}
	// prose:end
}

// Reads from a temporary daemon in a test.
func ExampleNewClient_testServer() {
	var t *testing.T // the argument of your test
	// prose:begin
	srv := gaiatest.NewServer(t, gaiatest.WithSecrets(map[string]map[string]string{
		"app": {"db-password": "test"},
	}))
	gaiaClient, err := client.NewClient(srv.ClientConfig())
	// prose:end
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gaiaClient.Close() }()
}
