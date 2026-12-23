package daemon

import (
	"context"
	"errors"
	"strings"

	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	gaialog "github.com/stain-win/gaia/apps/gaia/log"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// clientServicePrefix is the fully-qualified gRPC method prefix for the
// application-facing GaiaClient service.
const clientServicePrefix = "/gaia.GaiaClient/"

// checkPeerRevocation rejects GaiaClient calls from certificates whose Common
// Name is not an active registered client. The transport only proves that the
// Gaia CA signed the certificate. A certificate made with 'gaia certs
// create-client', one from before the database was created again, and one of a
// revoked client all pass the mTLS handshake, so the registration is checked
// here, before any handler runs.
//
// Admin certificates pass: 'gaia exec' lists the common secrets with one, and an
// admin can read every secret through GaiaAdmin anyway.
func (d *Daemon) checkPeerRevocation(ctx context.Context, fullMethod string) error {
	if !strings.HasPrefix(fullMethod, clientServicePrefix) {
		return nil
	}

	clientName, err := getClientIdentity(ctx)
	if err != nil {
		return status.Error(codes.Unauthenticated, "a client certificate is required")
	}

	d.dbLock.RLock()
	defer d.dbLock.RUnlock()

	// While locked there is no database to consult; handlers report the locked
	// state with FailedPrecondition, which does not leak secret material.
	if d.isLocked || d.db == nil {
		return nil
	}

	var client *Client
	viewErr := d.db.View(func(tx *bbolt.Tx) error {
		found, _, err := d.findClientByName(tx, clientName)
		if errors.Is(err, gaiaerrors.ErrClientNotFound) {
			return nil
		}
		client = found
		return err
	})
	if viewErr != nil {
		return status.Error(codes.Internal, "failed to verify client status")
	}

	if client == nil {
		if d.isAdminPeer(ctx) {
			return nil
		}
		gaialog.Get().Warn("request rejected: client is not registered",
			"method", fullMethod,
			"client_name", clientName)
		return status.Error(codes.PermissionDenied, "client is not registered")
	}

	if client.Status != ClientStatusActive {
		gaialog.Get().Warn("request rejected: client is revoked",
			"method", fullMethod,
			"client_name", clientName)
		return status.Error(codes.PermissionDenied, "client has been revoked")
	}

	return nil
}
