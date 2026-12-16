package docgen

import (
	"github.com/spf13/cobra"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// configFile is the page the config section owns, relative to DocsDir. It is
// served at /reference/config.
const configFile = "content/reference/config.md"

// configInputs is everything the page is rendered from. Render fills it from
// the config package; tests fill it with synthetic data.
type configInputs struct {
	Root       *cobra.Command
	Fields     []config.FieldDoc
	Legacy     []config.LegacyKey
	Env        []config.EnvVar
	Precedence []config.PathSource
}

// configSection renders /reference/config from the config package's schema.
type configSection struct {
	schema func() ([]config.FieldDoc, error)
}

func (configSection) Name() string   { return "config" }
func (configSection) Owns() []string { return []string{configFile} }

func (configSection) Render(Inputs) ([]File, error) { return nil, nil }

// renderConfigPage renders the configuration reference page.
func renderConfigPage(in configInputs) (string, error) { return "", nil }
