package cmd

import (
	"encoding/json"
	"io"
)

// emitJSON is the shared single-shot JSON writer used by commands that emit a
// single flat struct as machine-readable output (register, doctor, config
// paths). It is intentionally not a streaming encoder — see export_stream.go
// for that pattern, which is unnecessary for these single-object payloads.
func emitJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
