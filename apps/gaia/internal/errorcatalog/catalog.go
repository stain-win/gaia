// Package errorcatalog holds the one hand-written table of the error messages a
// user can meet, with the cause and the fix of each (D-12, D-13).
package errorcatalog

// Entry is one row of the table.
type Entry struct {
	ID       string   `yaml:"id"`
	Surfaces []string `yaml:"surfaces"`
	Message  string   `yaml:"message"`
	Cause    string   `yaml:"cause"`
	Fix      []string `yaml:"fix"`
	Docs     string   `yaml:"docs,omitempty"`
}

// Load returns the entries of the table. Stub: the behaviour follows the tests.
func Load() ([]Entry, error) { return nil, nil }

func parse([]byte) ([]Entry, error) { return nil, nil }
