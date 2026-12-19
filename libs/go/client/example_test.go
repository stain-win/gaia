package client_test

import (
	"context"
	"fmt"

	"github.com/stain-win/gaia/libs/go/client"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// gaiaClient stands in for the client the README builds with client.NewClient.
var gaiaClient *client.Client

// ExampleClient_GetSecret_errors holds the error-handling snippet from the
// "Namespaces and errors" section of libs/go/README.md. The lines between the
// two README markers are compared with that README block by
// TestReadmeErrorsExample, so the snippet an integrator copies always compiles.
// It has no Output comment: it is compiled and vetted but never run, because
// running it would need a daemon.
func ExampleClient_GetSecret_errors() {
	// README:begin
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
	// README:end
}
