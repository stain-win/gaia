package cmd

import (
	"bytes"
	"fmt"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

const (
	// sigstoreBundleAssetName is the release asset holding the Sigstore bundle
	// for checksums.txt (certificate + signature + transparency-log proof).
	sigstoreBundleAssetName = "checksums.txt.sigstore.json"

	// Release signatures must come from this repository's release workflow,
	// authenticated through GitHub's OIDC issuer.
	sigstoreExpectedIssuer   = "https://token.actions.githubusercontent.com"
	sigstoreExpectedWorkflow = "https://github.com/stain-win/gaia/.github/workflows/release.yml"
)

// sigstoreExpectedSAN is the certificate identity of a release: the release
// workflow, run for exactly this tag. A bundle signed by another repository,
// another workflow, a branch or another release does not match.
func sigstoreExpectedSAN(tag string) string {
	return sigstoreExpectedWorkflow + "@refs/tags/" + tag
}

// findSignatureBundleAsset locates the Sigstore bundle for checksums.txt in a
// release. Only releases published before signing was introduced lack one.
func findSignatureBundleAsset(release *GitHubRelease) (GitHubAsset, bool) {
	for _, asset := range release.Assets {
		if asset.Name == sigstoreBundleAssetName {
			return asset, true
		}
	}
	return GitHubAsset{}, false
}

// verifyChecksumSignature authenticates the checksums.txt content against its
// Sigstore bundle. It verifies, using the public Sigstore trust root (fetched
// via TUF and cached locally):
//   - the signature over the artifact matches the certificate's public key,
//   - the certificate chains to Fulcio and was logged in the Rekor
//     transparency log while valid (observer timestamp from the log entry),
//   - the certificate identity is this repository's release workflow at tag.
//
// Only after this returns nil should the checksums be trusted to validate the
// downloaded archive.
func verifyChecksumSignature(bundlePath string, artifact []byte, tag string) error {
	b, err := bundle.LoadJSONFromPath(bundlePath)
	if err != nil {
		return fmt.Errorf("failed to parse signature bundle: %w", err)
	}

	trustedRoot, err := root.FetchTrustedRoot()
	if err != nil {
		return fmt.Errorf("failed to fetch Sigstore trust root (TUF): %w", err)
	}

	verifier, err := verify.NewVerifier(
		trustedRoot,
		verify.WithTransparencyLog(1),
		verify.WithObserverTimestamps(1),
	)
	if err != nil {
		return fmt.Errorf("failed to construct signature verifier: %w", err)
	}

	identity, err := verify.NewShortCertificateIdentity(
		sigstoreExpectedIssuer, "", sigstoreExpectedSAN(tag), "",
	)
	if err != nil {
		return fmt.Errorf("failed to build expected certificate identity: %w", err)
	}

	_, err = verifier.Verify(b, verify.NewPolicy(
		verify.WithArtifact(bytes.NewReader(artifact)),
		verify.WithCertificateIdentity(identity),
	))
	if err != nil {
		return fmt.Errorf("signature verification failed: %w", err)
	}

	return nil
}
