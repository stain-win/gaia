package daemon

import (
	"bytes"
	"fmt"
	"log"
	"log/slog"

	"github.com/stain-win/gaia/apps/gaia/encrypt"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	gaialog "github.com/stain-win/gaia/apps/gaia/log"
	"github.com/stain-win/gaia/apps/gaia/policy"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"go.etcd.io/bbolt"
)

// AddSecret stores an encrypted secret for a specific client and namespace.
func (d *Daemon) AddSecret(clientName, namespace, id, value string) error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()

	if d.isLocked || d.db == nil {
		return gaiaerrors.ErrDaemonLocked
	}

	return d.db.Update(func(tx *bbolt.Tx) error {
		client, _, err := d.findClientByName(tx, clientName)
		if err != nil {
			return err
		}

		key := constructDBKey(client.ID, namespace, id)

		encValue, err := encrypt.Encrypt(d.key, []byte(value))
		if err != nil {
			return fmt.Errorf("failed to encrypt secret: %w", err)
		}

		b := tx.Bucket([]byte(secretsBucket))
		if err := b.Put(key, []byte(encValue)); err != nil {
			return err
		}

		gaialog.Get().Info("secret added/updated",
			slog.String("client_name", clientName),
			slog.String("namespace", namespace),
			slog.String("id", id),
		)
		return nil
	})
}

// GetSecret retrieves and decrypts a secret, enforcing policy-based authorization.
func (d *Daemon) GetSecret(clientName, namespace, id string) (string, error) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()

	if d.isLocked {
		return "", gaiaerrors.ErrDaemonLocked
	}

	if d.db == nil {
		return "", fmt.Errorf("database not open")
	}

	// Read the policy before the transaction below opens. bbolt can deadlock when
	// one goroutine nests read transactions while another grows the database, as
	// an audit write can.
	clientPolicy := d.clientPolicy(clientName)

	var decryptedValue string
	err := d.db.View(func(tx *bbolt.Tx) error {
		// Verify client exists and is active
		requestingClient, _, err := d.findClientByName(tx, clientName)
		if err != nil {
			return fmt.Errorf("unauthorized: client '%s' not registered", clientName)
		}

		if requestingClient.Status != ClientStatusActive {
			return fmt.Errorf("unauthorized: client '%s' is not active", clientName)
		}

		// Determine which client owns the secret: the caller's own namespace
		// first, then common, then the legacy client-named namespace.
		ownerClientID, ownerClientName := d.resolveSecretOwner(tx, requestingClient, namespace)
		if ownerClientID == "" {
			return fmt.Errorf("internal error: common client not found")
		}

		// Check policy-based authorization before any key is read.
		// Build path: owner/namespace/key
		path := fmt.Sprintf("%s/%s/%s", ownerClientName, namespace, id)
		if !clientPolicy.Allows(path, policy.CapabilityRead) {
			return fmt.Errorf("%w: client %s cannot read %s", gaiaerrors.ErrPermissionDenied, clientName, path)
		}

		// Retrieve and decrypt the secret
		key := constructDBKey(ownerClientID, namespace, id)

		b := tx.Bucket([]byte(secretsBucket))
		if b == nil {
			return gaiaerrors.ErrBucketNotFound
		}
		encValue := b.Get(key)
		if encValue == nil {
			return fmt.Errorf("%w: %s/%s/%s", gaiaerrors.ErrSecretNotFound, ownerClientName, namespace, id)
		}

		decVal, err := encrypt.Decrypt(d.key, string(encValue))
		if err != nil {
			gaialog.Get().Error("secret failed to decrypt", "client", clientName, "namespace", namespace, "id", id)
			return fmt.Errorf("failed to decrypt secret: %w", err)
		}
		decryptedValue = string(decVal)

		gaialog.Get().Info("secret accessed",
			slog.String("client_name", clientName),
			slog.String("namespace", namespace),
			slog.String("id", id),
			slog.String("policy_path", path))
		return nil
	})

	return decryptedValue, err
}

// resolveSecretOwner decides which client's key space a GetSecret namespace
// refers to, in this order:
//
//  1. the caller itself, when the secrets bucket holds any key under
//     caller.ID + namespace (a client reads its own namespaces by name, and an
//     own namespace named "common" shadows the shared one for that caller);
//  2. the shared "common" client, when namespace is "common";
//  3. a registered client whose name equals namespace (the legacy rule);
//  4. the caller itself, when nothing else matches. The read will miss, but the
//     policy is checked on the caller's own path first so the status reflects
//     the caller's rights rather than leaking what exists.
//
// Resolution only selects which path the policy is checked against; it never
// skips the check. It returns empty strings only when the common client is
// missing from the database.
func (d *Daemon) resolveSecretOwner(tx *bbolt.Tx, caller *Client, namespace string) (ownerID, ownerName string) {
	if ownsNamespace(tx, caller.ID, namespace) {
		return caller.ID, caller.Name
	}

	if namespace == commonNamespace {
		commonClient, _, err := d.findClientByName(tx, commonNamespace)
		if err != nil {
			return "", ""
		}
		return commonClient.ID, commonNamespace
	}

	if ownerClient, _, err := d.findClientByName(tx, namespace); err == nil {
		return ownerClient.ID, ownerClient.Name
	}

	return caller.ID, caller.Name
}

// DeleteSecret removes a specific secret from the database.
func (d *Daemon) DeleteSecret(clientName, namespace, id string) error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()

	if d.isLocked || d.db == nil {
		return gaiaerrors.ErrDaemonLocked
	}

	return d.db.Update(func(tx *bbolt.Tx) error {
		client, _, err := d.findClientByName(tx, clientName)
		if err != nil {
			return err
		}

		key := constructDBKey(client.ID, namespace, id)

		b := tx.Bucket([]byte(secretsBucket))
		if b == nil {
			return nil
		}
		return b.Delete(key)
	})
}

// clientPolicy returns the stored policy of a client, or nil, which grants
// nothing. Callers hold dbLock.
func (d *Daemon) clientPolicy(clientName string) *policy.Policy {
	clientPolicy, err := d.policyStore.GetPolicy(clientName)
	if err != nil {
		return nil
	}
	return clientPolicy
}

// ListSecrets retrieves all namespaces and their secrets for a given client. It
// checks no policy: it serves GaiaAdmin.
func (d *Daemon) ListSecrets(clientName string) (map[string]map[string]string, error) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()

	if d.isLocked || d.db == nil {
		return nil, gaiaerrors.ErrDaemonLocked
	}

	var secrets map[string]map[string]string
	err := d.db.View(func(tx *bbolt.Tx) error {
		var err error
		secrets, err = d.secretsOf(tx, clientName, nil)
		return err
	})
	return secrets, err
}

// ListClientSecrets returns what clientName may list through GaiaClient: its own
// secrets plus the common ones, or one namespace of those when namespace is set.
// The response carries values, so the client's policy must grant both list and
// read on "<owner>/<namespace>/<id>"; a secret it does not grant is left out and
// counted in the daemon's log. A client without a policy gets an error. A policy
// that only grants read does not: the Go client library lists once to test its
// connection, and must go on working for a client that only calls GetSecret.
//
// A namespace the client owns hides the common namespace of the same name, as in
// resolveSecretOwner, whether or not the policy grants it.
func (d *Daemon) ListClientSecrets(clientName, namespace string) (map[string]map[string]string, error) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()

	if d.isLocked || d.db == nil {
		return nil, gaiaerrors.ErrDaemonLocked
	}

	clientPolicy := d.clientPolicy(clientName) // before the transaction, as in GetSecret

	withheld := 0
	allowed := func(owner string) func(ns, id string) bool {
		return func(ns, id string) bool {
			if namespace != "" && ns != namespace {
				return false
			}
			path := owner + "/" + ns + "/" + id
			if clientPolicy.Allows(path, policy.CapabilityList) && clientPolicy.Allows(path, policy.CapabilityRead) {
				return true
			}
			withheld++
			return false
		}
	}

	var secrets map[string]map[string]string
	err := d.db.View(func(tx *bbolt.Tx) error {
		client, _, err := d.findClientByName(tx, clientName)
		if err != nil {
			return err
		}
		if client.Status != ClientStatusActive {
			return fmt.Errorf("%w: client %s is not active", gaiaerrors.ErrPermissionDenied, clientName)
		}
		if clientPolicy == nil {
			return fmt.Errorf("%w: client %s has no policy", gaiaerrors.ErrPermissionDenied, clientName)
		}

		if secrets, err = d.secretsOf(tx, clientName, allowed(clientName)); err != nil {
			return err
		}
		if namespace != "" && namespace != commonNamespace {
			return nil
		}
		common, err := d.secretsOf(tx, commonNamespace, allowed(commonNamespace))
		if err != nil {
			return err
		}
		for ns, values := range common {
			if !ownsNamespace(tx, client.ID, ns) {
				secrets[ns] = values
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if withheld > 0 {
		gaialog.Get().Warn("secrets left out of a listing: the client's policy does not grant list and read on them",
			slog.String("client_name", clientName),
			slog.Int("count", withheld))
	}
	return secrets, nil
}

// listCommonSecrets returns the common secrets for a GaiaClient listing with an
// admin certificate, which has no policy of its own.
func (d *Daemon) listCommonSecrets(namespace string) (map[string]map[string]string, error) {
	if namespace != "" && namespace != commonNamespace {
		return nil, nil
	}
	secrets, err := d.ListSecrets(commonNamespace)
	if err != nil || namespace == "" {
		return secrets, err
	}
	only := map[string]map[string]string{}
	if values, ok := secrets[commonNamespace]; ok {
		only[commonNamespace] = values
	}
	return only, nil
}

// ownsNamespace reports whether the client holds any secret in namespace.
func ownsNamespace(tx *bbolt.Tx, clientID, namespace string) bool {
	b := tx.Bucket([]byte(secretsBucket))
	if b == nil {
		return false
	}
	prefix := constructDBKey(clientID, namespace, "")
	k, _ := b.Cursor().Seek(prefix)
	return k != nil && bytes.HasPrefix(k, prefix)
}

// secretsOf decrypts the secrets one client owns, by namespace and id. When
// allowed is set, a secret it refuses is skipped without being decrypted.
func (d *Daemon) secretsOf(tx *bbolt.Tx, clientName string, allowed func(namespace, id string) bool) (map[string]map[string]string, error) {
	allSecrets := make(map[string]map[string]string)
	client, _, err := d.findClientByName(tx, clientName)
	if err != nil {
		return nil, err
	}

	prefix := []byte(client.ID + "\x00")
	c := tx.Bucket([]byte(secretsBucket)).Cursor()

	for k, v := c.Seek(prefix); k != nil && bytes.HasPrefix(k, prefix); k, v = c.Next() {
		// Use bytes.SplitN instead of converting to string for better performance
		parts := bytes.SplitN(k, nullByte, 3)
		if len(parts) != 3 {
			continue
		}

		namespace := string(parts[1])
		secretKey := string(parts[2])
		if allowed != nil && !allowed(namespace, secretKey) {
			continue
		}

		decryptedValue, err := encrypt.Decrypt(d.key, string(v))
		if err != nil {
			gaialog.Get().Warn("failed to decrypt secret, skipping", "key", string(k), "error", err)
			continue
		}

		if _, ok := allSecrets[namespace]; !ok {
			allSecrets[namespace] = make(map[string]string)
		}
		allSecrets[namespace][secretKey] = string(decryptedValue)
	}
	return allSecrets, nil
}

// ListSecretsStream streams all secrets of a client, with their values exactly
// as stored. A secret that cannot be decrypted is logged and left out; with
// reportUnreadable it is also sent, by name and without a value.
func (d *Daemon) ListSecretsStream(clientName string, reportUnreadable bool, stream pb.GaiaAdmin_ListSecretsStreamServer) error {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()

	if d.isLocked {
		return gaiaerrors.ErrDaemonLocked
	}

	return d.db.View(func(tx *bbolt.Tx) error {
		client, _, err := d.findClientByName(tx, clientName)
		if err != nil {
			return err
		}

		prefix := []byte(client.ID + "\x00")
		c := tx.Bucket([]byte(secretsBucket)).Cursor()

		for k, v := c.Seek(prefix); k != nil && bytes.HasPrefix(k, prefix); k, v = c.Next() {
			namespace, secretKey, wellFormed := bytes.Cut(k[len(prefix):], nullByte)
			resp := &pb.ListSecretsStreamResponse{
				Namespace: string(namespace),
				Secret:    &pb.Secret{Id: string(secretKey)},
			}

			value, err := encrypt.Decrypt(d.key, string(v))
			if err != nil || !wellFormed {
				gaialog.Get().Warn("failed to read secret, skipping", "key", string(k), "error", err)
				if !reportUnreadable {
					continue
				}
				resp.Unreadable = true
			} else {
				resp.Secret.Value = string(value)
			}

			if err := stream.Send(resp); err != nil {
				return fmt.Errorf("failed to send secret to stream: %w", err)
			}
		}
		return nil
	})
}

// ImportSecrets performs a bulk, transactional import of secrets.
func (d *Daemon) ImportSecrets(secrets []*pb.ImportSecretItem, overwrite bool) (int, error) {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()

	if d.isLocked || d.db == nil {
		return 0, gaiaerrors.ErrDaemonLocked
	}

	var importedCount int
	err := d.db.Update(func(tx *bbolt.Tx) error {
		secretsB, err := tx.CreateBucketIfNotExists([]byte(secretsBucket))
		if err != nil {
			return fmt.Errorf("failed to get secrets bucket: %w", err)
		}

		for _, secret := range secrets {
			client, _, err := d.findClientByName(tx, secret.ClientName)
			if err != nil {
				return fmt.Errorf("client '%s' not found for import: %w", secret.ClientName, err)
			}

			key := constructDBKey(client.ID, secret.Namespace, secret.Id)

			if !overwrite && secretsB.Get(key) != nil {
				return fmt.Errorf("secret '%s' for client '%s' already exists. Use --overwrite to replace it", secret.Id, secret.ClientName)
			}

			encValue, err := encrypt.Encrypt(d.key, []byte(secret.Value))
			if err != nil {
				return fmt.Errorf("failed to encrypt secret %s: %w", secret.Id, err)
			}

			if err := secretsB.Put(key, []byte(encValue)); err != nil {
				return fmt.Errorf("failed to write secret %s to db: %w", secret.Id, err)
			}
			importedCount++
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	gaialog.Get().Info("bulk secrets imported", slog.Int("count", importedCount))
	log.Printf("Bulk secrets imported successfully, imported %d secrets", importedCount)
	return importedCount, nil
}
