package docgen

import "github.com/stain-win/gaia/apps/gaia/daemon"

// troubleshootingDir is the directory the troubleshooting section owns,
// relative to DocsDir. It is served at /troubleshooting.
const troubleshootingDir = "content/troubleshooting"

// troubleshootingSection renders the pages `gaia doctor` links to.
type troubleshootingSection struct {
	catalog func() []daemon.CheckInfo
}

func (troubleshootingSection) Name() string   { return "troubleshooting" }
func (troubleshootingSection) Owns() []string { return []string{troubleshootingDir} }

func (troubleshootingSection) Render(Inputs) ([]File, error) { return nil, nil }
