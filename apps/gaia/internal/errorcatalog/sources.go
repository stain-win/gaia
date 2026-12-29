package errorcatalog

// Defined is one error message a Go source defines.
type Defined struct {
	// Surface is the program that prints it: daemon or cli.
	Surface string
	// File is relative to the repository root, with slashes.
	File string
	Line int
	// Text is the message as the source writes it, Go verbs included.
	Text string
}

// DefinedErrors returns the defined errors of the sources under root.
func DefinedErrors(root string) ([]Defined, error) { return nil, nil }

// Unlisted returns the defined errors that no entry is the row of.
func Unlisted(root string, entries []Entry) ([]Defined, error) { return nil, nil }

// Dead returns the ids of the entries whose message is not in the source.
func Dead(root string, entries []Entry) ([]string, error) { return nil, nil }

// CheckSources holds the sources and the table against each other.
func CheckSources(root string, entries []Entry) error { return nil }
