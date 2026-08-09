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

// InspectCertificate reads and parses the PEM certificate at path, reporting
// presence, parse success, validity-window status, and file mode. A missing
// file is reported as data (Exists=false, no error) rather than a failure —
// callers such as `gaia doctor` and `cmd/setup.go`'s runSecurityAudit must be
// able to tell "not there" apart from "there but broken" without treating
// either case as an inspection failure.
//
// This is also used to inspect a certificate's private key file purely for
// its Mode/Exists fields (see daemon.checkCertPermissions); a key file will
// not parse as an X.509 certificate, so Parsed will be false and err non-nil
// in that case — expected, and safe to ignore when only Mode is needed.
func InspectCertificate(path string) (CertificateInfo, error) {
	info := CertificateInfo{}

	stat, statErr := os.Stat(path)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return info, nil
		}
		return info, fmt.Errorf("failed to stat certificate %q: %w", path, statErr)
	}
	info.Exists = true
	info.Mode = stat.Mode().Perm()
	// golang/go#70524: os.Chmod is a partial no-op on Windows — it cannot
	// express owner-only permissions there. Callers must not claim a mode
	// was enforced on a platform that never enforced it (D-10 precedent).
	info.ModeEnforced = runtime.GOOS != "windows"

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
