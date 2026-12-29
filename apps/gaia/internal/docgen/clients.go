package docgen

// clientsDir is the directory the clients section owns, relative to DocsDir.
const clientsDir = "content/reference/clients"

// clientLanguage is one client library with a page.
type clientLanguage struct {
	Slug  string // page address and prose file name
	Title string // name in the navigation
	Dir   string // folder below LibsDir that holds api.json
	Fence string // info string of the signature blocks
}

// liveClientLanguages is what the site documents, in navigation order.
var liveClientLanguages = []clientLanguage{
	{Slug: "go", Title: "Go", Dir: "go", Fence: "go"},
}

// clientSymbol is one public item of a library, as its api.json records it.
type clientSymbol struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Parent    string `json:"parent"`
	Signature string `json:"signature"`
	Doc       string `json:"doc"`
}

// key names a symbol on its page and in the prose file.
func (s clientSymbol) key() string { return "" }

type clientSnapshot struct {
	Library string         `json:"library"`
	Package string         `json:"package"`
	Symbols []clientSymbol `json:"symbols"`
}

// clientsSection renders one page per client library plus an index.
type clientsSection struct{ languages []clientLanguage }

func (clientsSection) Name() string   { return "clients" }
func (clientsSection) Owns() []string { return []string{clientsDir} }

func (s clientsSection) Render(in Inputs) ([]File, error) {
	return nil, nil
}
