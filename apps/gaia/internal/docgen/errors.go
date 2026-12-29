package docgen

import "github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"

// Stubs: the behaviour follows the tests in errors_test.go.

func renderErrorsPage([]errorcatalog.Entry) (string, error) { return "", nil }

func renderErrorsJSON([]errorcatalog.Entry) ([]byte, error) { return nil, nil }
