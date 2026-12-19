package certs

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// CAFiles reports which CA files exist in a certificates directory. It is what
// every caller of GenerateCA checks before writing, so that a CA is never
// replaced silently.
type CAFiles struct {
	// Present lists the CA file names (cfg.TLS.CACert, then ca.key) that exist in
	// the certificates directory.
	Present []string
	// StatPath and StatErr name the first CA path that could not be inspected (an
	// error other than "does not exist"). When StatErr is set the caller cannot
	// tell whether a CA exists.
	StatPath string
	StatErr  error
}

// Blocks reports whether a caller about to write a CA must stop: a CA file
// exists, or the directory could not be inspected.
func (c CAFiles) Blocks() bool {
	return len(c.Present) > 0 || c.StatErr != nil
}

// InspectCAFiles looks, without writing anything, at the two files GenerateCA
// writes in cfg.TLS.CertsDirectory.
func InspectCAFiles(cfg *config.Config) CAFiles {
	var r CAFiles
	for _, name := range []string{cfg.TLS.CACert, CAKeyFile} {
		path := filepath.Join(cfg.TLS.CertsDirectory, name)
		if _, err := os.Stat(path); err == nil {
			r.Present = append(r.Present, name)
		} else if !errors.Is(err, os.ErrNotExist) && r.StatErr == nil {
			r.StatPath, r.StatErr = path, err
		}
	}
	return r
}
