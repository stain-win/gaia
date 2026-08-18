package certs

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"runtime"
	"time"
)

// expiringSoonWindow is the threshold under which a still-valid certificate
// is reported as ExpiringSoon. Matches the historical threshold that lived
// inline in cmd/setup.go's runSecurityAudit before this helper replaced it.
const expiringSoonWindow = 30 * 24 * time.Hour

// CertificateInfo reports what InspectCertificate observed about a single
// certificate file on disk: whether it exists, whether it parses as a valid
// X.509 certificate, its validity-window status, and the file's mode plus
// whether the operating system actually enforces that mode.
type CertificateInfo struct {
	Exists       bool
	Parsed       bool
	NotAfter     time.Time
	Expired      bool
	ExpiringSoon bool
	Mode         os.FileMode
	ModeEnforced bool
}

// FileMetadata reports what InspectFileMetadata observed about a single
// file on disk using stat alone: whether it exists, and its permission
// mode. It performs no read, no PEM decode, and no X.509 parse — see
// InspectFileMetadata's doc comment for why that distinction matters
// (T-04-01).
type FileMetadata struct {
	Exists       bool
	Mode         os.FileMode
	ModeEnforced bool
}

// InspectFileMetadata reports whether path exists and, if so, its
// permission mode — using os.Stat only. It never opens the file for
// reading. This is the correct function for a caller that only needs
// Exists/Mode, most importantly `daemon.checkCertPermissions`: the file it
// inspects there is a private key, and reading key bytes into an unwiped
// heap buffer merely to discard everything but Mode was T-04-01 (Information
// Disclosure). Removing the read is strictly stronger than wiping a buffer
// after the fact, since no sensitive buffer is ever allocated on this path.
//
// A missing file is reported as data (Exists=false, no error) rather than a
// failure, matching InspectCertificate's convention — callers must be able
// to tell "not there" apart from "there but broken" without treating either
// case as an inspection failure.
func InspectFileMetadata(path string) (FileMetadata, error) {
	meta := FileMetadata{}

	stat, statErr := os.Stat(path)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return meta, nil
		}
		return meta, fmt.Errorf("failed to stat %q: %w", path, statErr)
	}
	meta.Exists = true
	meta.Mode = stat.Mode().Perm()
	// golang/go#70524: os.Chmod is a partial no-op on Windows — it cannot
	// express owner-only permissions there. Callers must not claim a mode
	// was enforced on a platform that never enforced it (D-10 precedent).
	meta.ModeEnforced = runtime.GOOS != "windows"

	return meta, nil
}

// InspectCertificate reads and parses the PEM certificate at path, reporting
// presence, parse success, validity-window status, and file mode. A missing
// file is reported as data (Exists=false, no error) rather than a failure —
// callers such as `gaia doctor` and `cmd/setup.go`'s runSecurityAudit must be
// able to tell "not there" apart from "there but broken" without treating
// either case as an inspection failure.
//
// InspectCertificate reads the file it is given, in full, into memory. A
// caller that needs only Exists/Mode — never Parsed, NotAfter, Expired, or
// ExpiringSoon — must call InspectFileMetadata instead. Do not point this
// function at private key material: unlike a metadata-only stat, this
// function's os.ReadFile call is exactly the private-key-disclosure path
// T-04-01 closed (see InspectFileMetadata's doc comment).
func InspectCertificate(path string) (CertificateInfo, error) {
	info := CertificateInfo{}

	meta, statErr := InspectFileMetadata(path)
	if statErr != nil {
		// InspectFileMetadata's own error already names the path and
		// wraps the underlying os.Stat error — re-wrapping it here would
		// just duplicate that context.
		return info, statErr
	}
	if !meta.Exists {
		return info, nil
	}
	info.Exists = meta.Exists
	info.Mode = meta.Mode
	info.ModeEnforced = meta.ModeEnforced

	certPEM, err := os.ReadFile(path)
	if err != nil {
		return info, fmt.Errorf("failed to read certificate %q: %w", path, err)
	}

	block, _ := pem.Decode(certPEM)
	if block == nil {
		return info, fmt.Errorf("failed to decode PEM block in certificate %q", path)
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return info, fmt.Errorf("failed to parse certificate %q: %w", path, err)
	}

	info.Parsed = true
	info.NotAfter = cert.NotAfter
	now := time.Now()
	info.Expired = now.After(cert.NotAfter)
	info.ExpiringSoon = !info.Expired && time.Until(cert.NotAfter) < expiringSoonWindow

	return info, nil
}
