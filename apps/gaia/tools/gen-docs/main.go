// Command gen-docs regenerates the committed reference documentation under
// apps/docs from the code that defines it. It is what `make docs-generate`
// runs; CI regenerates and diffs to catch drift (D-16).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/stain-win/gaia/apps/gaia/cmd"
	"github.com/stain-win/gaia/apps/gaia/internal/docgen"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen-docs:", err)
		os.Exit(1)
	}
}

func run() error {
	docsDir := flag.String("docs-dir", "../docs", "directory generated files are written under (apps/docs)")
	protoDir := flag.String("proto-dir", "../../proto", "directory holding gaia.proto and gaia-client.proto")
	libsDir := flag.String("libs-dir", "../../libs", "directory holding the client libraries and their api.json")
	flag.Parse()

	absDocs, err := filepath.Abs(*docsDir)
	if err != nil {
		return fmt.Errorf("resolve --docs-dir: %w", err)
	}
	absProto, err := filepath.Abs(*protoDir)
	if err != nil {
		return fmt.Errorf("resolve --proto-dir: %w", err)
	}
	absLibs, err := filepath.Abs(*libsDir)
	if err != nil {
		return fmt.Errorf("resolve --libs-dir: %w", err)
	}

	return docgen.Generate(docgen.Inputs{
		Root:     cmd.RootCommand(),
		ProtoDir: absProto,
		DocsDir:  absDocs,
		LibsDir:  absLibs,
	})
}
