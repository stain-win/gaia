package docgen

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/stain-win/gaia/apps/gaia/daemon"
)

const siteFile = "generated/site.json"

func init() { Register(siteSection{}) }

// siteSection writes generated/site.json, the build-time facts the docs site
// reads from Go. daemon.DefaultDocsHost is the single source of the default
// docs host (D-03); the DOCS_HOST override is applied on the Node side.
type siteSection struct{}

func (siteSection) Name() string   { return "site" }
func (siteSection) Owns() []string { return []string{siteFile} }

func (siteSection) Render(Inputs) ([]File, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	err := enc.Encode(struct {
		DefaultDocsHost string `json:"defaultDocsHost"`
	}{daemon.DefaultDocsHost})
	if err != nil {
		return nil, fmt.Errorf("encode site.json: %w", err)
	}
	return []File{{Path: siteFile, Content: buf.Bytes()}}, nil
}
