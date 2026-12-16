package docgen

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// fixtureProtoDir is the directory holding the fixture proto the goldens are
// rendered from.
func fixtureProtoDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("testdata", "grpc", "src"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// liveProtoDir is the repository's proto directory (apps/gaia/internal/docgen
// is four levels below the repository root).
func liveProtoDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "proto"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "gaia.proto")); err != nil {
		t.Fatalf("live proto dir %s: %v", dir, err)
	}
	return dir
}

func writeProto(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

var widgetsServices = []grpcService{{File: "fixture.proto", Name: "Widgets"}}

// renderWidgetsPage renders the fixture service page found in protoDir.
func renderWidgetsPage(t *testing.T, protoDir string) string {
	t.Helper()
	files, _, err := renderGRPCServices(protoDir, widgetsServices)
	if err != nil {
		t.Fatalf("renderGRPCServices: %v", err)
	}
	if len(files) != 1 || files[0].Path != "content/reference/grpc/widgets.md" {
		t.Fatalf("want exactly content/reference/grpc/widgets.md, got %v", filePaths(files))
	}
	return string(files[0].Content)
}

func filePaths(files []File) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

// sectionBody returns the text under a "## heading" line up to the next "## "
// heading, or "" when the heading is absent.
func sectionBody(page, heading string) string {
	_, rest, found := strings.Cut(page, "\n"+heading+"\n")
	if !found {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// h3Names returns the "### name" headings in text, unescaped.
func h3Names(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if name, ok := strings.CutPrefix(line, "### "); ok {
			out = append(out, strings.ReplaceAll(name, `\_`, "_"))
		}
	}
	return out
}

func TestGRPCLoadComments(t *testing.T) {
	fd, err := loadProtoFile(fixtureProtoDir(t), "fixture.proto")
	if err != nil {
		t.Fatalf("loadProtoFile: %v", err)
	}
	method := fd.Services().ByName("Widgets").Methods().ByName("GetWidget")
	got := docComment(fd, method)
	want := "GetWidget returns one widget by id.\n\nThe <id> placeholder must name an existing widget. Failures: NOT_FOUND when\nit does not exist."
	if got != want {
		t.Errorf("RPC comment:\n got %q\nwant %q", got, want)
	}
	if got := docComment(fd, fd.Services().ByName("Widgets")); !strings.HasPrefix(got, "Widgets manages widgets <safely> & in bulk.\n\nA second paragraph") {
		t.Errorf("service comment = %q", got)
	}
	field := fd.Messages().ByName("Widget").Fields().ByName("id")
	if got := docComment(fd, field); got != "Id of the widget." {
		t.Errorf("field comment = %q", got)
	}
}

func TestGRPCTrailingCommentCounts(t *testing.T) {
	dir := t.TempDir()
	writeProto(t, dir, "t.proto", `syntax = "proto3";
package tc;
// Svc does things.
service Svc {
  // Do does a thing.
  rpc Do(Req) returns (Req);
}
// Req is a request.
message Req {
  string id = 1; // Id names the request.
}
`)
	fd, err := loadProtoFile(dir, "t.proto")
	if err != nil {
		t.Fatal(err)
	}
	if got := docComment(fd, fd.Messages().ByName("Req").Fields().ByName("id")); got != "Id names the request." {
		t.Errorf("trailing comment = %q", got)
	}
	if _, _, err := renderGRPCServices(dir, []grpcService{{File: "t.proto", Name: "Svc"}}); err != nil {
		t.Errorf("a trailing comment must satisfy the comment rule: %v", err)
	}
}

func TestGRPCLoadErrors(t *testing.T) {
	dir := t.TempDir()
	writeProto(t, dir, "bad.proto", "syntax = \"proto3\";\npackage bad;\nmessage {\n")
	tests := []struct {
		name    string
		file    string
		wantIn  string
		wantErr bool
	}{
		{name: "missing file", file: "nope.proto", wantIn: "nope.proto"},
		{name: "syntax error", file: "bad.proto", wantIn: "bad.proto"},
		{name: "parent traversal", file: "../escape.proto", wantIn: "escape.proto"},
		{name: "absolute path", file: "/etc/passwd", wantIn: "passwd"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadProtoFile(dir, tc.file)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), tc.wantIn) {
				t.Errorf("error %q does not name %q", err, tc.wantIn)
			}
			if strings.Contains(err.Error(), dir) {
				t.Errorf("error %q leaks the proto directory path", err)
			}
		})
	}
}

func TestGRPCServiceSlug(t *testing.T) {
	tests := map[string]string{
		"GaiaAdmin":  "gaia-admin",
		"GaiaClient": "gaia-client",
		"Widgets":    "widgets",
		"HTTPServer": "http-server",
		"V2Api":      "v2-api",
		"Admin2":     "admin2",
	}
	for in, want := range tests {
		if got := grpcSlug(in); got != want {
			t.Errorf("grpcSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

const commentedProto = `syntax = "proto3";
package fx;
// Svc does things.
service Svc {
  // Do does a thing.
  rpc Do(Req) returns (Resp);
}
// Req is a request.
message Req {
  // Id is the id.
  string id = 1;
}
// Resp is a response.
message Resp {
  // Color of it.
  Color color = 1;
}
// Color is a color.
enum Color {
  // UNSPECIFIED is zero.
  COLOR_UNSPECIFIED = 0;
  // RED is red.
  COLOR_RED = 1;
}
`

func TestGRPCMissingComments(t *testing.T) {
	svc := []grpcService{{File: "fx.proto", Name: "Svc"}}

	// The unmodified proto must render, or every case below proves nothing.
	base := t.TempDir()
	writeProto(t, base, "fx.proto", commentedProto)
	if _, _, err := renderGRPCServices(base, svc); err != nil {
		t.Fatalf("fully commented proto must render: %v", err)
	}

	tests := []struct {
		name    string
		remove  string
		wantErr string
	}{
		{"service", "// Svc does things.\n", "fx.Svc"},
		{"rpc", "  // Do does a thing.\n", "fx.Svc.Do"},
		{"message", "// Req is a request.\n", "fx.Req"},
		{"field", "  // Id is the id.\n", "fx.Req.id"},
		{"enum", "// Color is a color.\n", "fx.Color"},
		{"enum value", "  // RED is red.\n", "fx.COLOR_RED"},
		{"blank comment", "  // Id is the id.\n", "fx.Req.id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			replacement := ""
			if tc.name == "blank comment" {
				replacement = "  //\n"
			}
			src := strings.Replace(commentedProto, tc.remove, replacement, 1)
			if src == commentedProto {
				t.Fatalf("test bug: %q not found in the base proto", tc.remove)
			}
			writeProto(t, dir, "fx.proto", src)
			_, _, err := renderGRPCServices(dir, svc)
			if err == nil {
				t.Fatalf("generation must fail when %s has no comment", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q does not name %q", err, tc.wantErr)
			}
			if strings.Contains(err.Error(), dir) {
				t.Errorf("error %q leaks the proto directory path", err)
			}
		})
	}
}

func TestGRPCGolden(t *testing.T) {
	got := renderWidgetsPage(t, fixtureProtoDir(t))
	golden := filepath.Join("testdata", "grpc", "widgets.golden.md")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden (run with -update to create it): %v", err)
	}
	if got != string(want) {
		t.Errorf("widgets page differs from %s (run with -update after reviewing):\n--- got ---\n%s", golden, got)
	}
}

func TestGRPCFixturePageContent(t *testing.T) {
	page := renderWidgetsPage(t, fixtureProtoDir(t))

	for _, want := range []string{
		"# Widgets\n",
		"Package: `fixture`\n",
		"Source: `proto/fixture.proto`\n",
		"\n## RPCs\n",
		"\n## Messages\n",
		"\n## Enums\n",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}

	if got, want := h3Names(sectionBody(page, "## RPCs")), []string{"GetWidget", "Sync", "Upload", "WatchWidgets"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("RPC sections = %v, want %v (sorted by name)", got, want)
	}
	if got, want := h3Names(sectionBody(page, "## Messages")), []string{"GetWidgetRequest", "UploadSummary", "Widget", "Widget.Detail"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("message sections = %v, want %v (reachable only, sorted by name)", got, want)
	}
	if got, want := h3Names(sectionBody(page, "## Enums")), []string{"Color"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("enum sections = %v, want %v", got, want)
	}

	for _, want := range []string{
		"`repeated string`",
		"`map<string, string>`",
		"`map<string, Widget>`",
		"`optional string`",
		"(oneof `location`)",
		"`google.protobuf.Timestamp`",
		"`google.protobuf.Empty`",
		"`stream Widget`",
		"`Color`",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, unwanted := range []string{"### Orphan", "### Spare", "### google", "### Timestamp", "### Empty", "Orphan\n"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("page contains %q, which is not reachable from an RPC", unwanted)
		}
	}
	if strings.Contains(page, "### LabelsEntry") || strings.Contains(page, "LabelsEntry") {
		t.Error("synthetic map entry messages must not appear")
	}
	if strings.Contains(page, "\r") {
		t.Error("page contains a carriage return")
	}
}

// assertNoRawMarkup applies the same rule as TestGenerate_NoRawMarkup to one
// page: outside code and frontmatter every <, >, { and } is backslash-escaped.
func assertNoRawMarkup(t *testing.T, name, page string) {
	t.Helper()
	body := page
	if rest, ok := strings.CutPrefix(body, "---\n"); ok {
		if _, after, found := strings.Cut(rest, "\n---\n"); found {
			body = after
		}
	}
	body = stripCode(body)
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '<', '>', '{', '}':
			if body[i] == '>' && (i == 0 || body[i-1] == '\n') {
				continue
			}
			if i == 0 || body[i-1] != '\\' {
				t.Errorf("%s: unescaped %q outside code at %q", name, body[i], snippet(body, i))
			}
		}
	}
}

// TestGRPCEscaping is the T-02-14 check: free text from proto comments never
// reaches the page as markup, a table cell break or an MDX expression.
func TestGRPCEscaping(t *testing.T) {
	page := renderWidgetsPage(t, fixtureProtoDir(t))
	assertNoRawMarkup(t, "widgets.md", page)

	for _, want := range []string{
		`Widgets manages widgets \<safely\> \& in bulk.`,
		`a \| pipe`,
		`a \{brace\}`,
		`a \[bracket\]`,
		"mentions \\`code\\`,",
		`The \<id\> placeholder`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks escaped text %q", want)
		}
	}
	// Every table row must have the same number of cells as its header: a "|"
	// or newline that leaked from a comment would add one.
	cell := regexp.MustCompile(`(?:^|[^\\])\|`)
	for _, table := range tableBlocks(page) {
		want := len(cell.FindAllStringIndex(table[0], -1))
		for _, row := range table[1:] {
			if got := len(cell.FindAllStringIndex(row, -1)); got != want {
				t.Errorf("table row %q has %d cell separators, header has %d", row, got, want)
			}
		}
	}
	// The frontmatter description is one line and the title is the service.
	if !strings.HasPrefix(page, "---\ntitle: \"Widgets\"\ndescription: \"Widgets manages widgets <safely> & in bulk.\"\n---\n") {
		t.Errorf("unexpected frontmatter:\n%s", firstLines(page, 5))
	}
}

func firstLines(s string, n int) string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}

// tableBlocks returns each run of consecutive "| ..." lines in page.
func tableBlocks(page string) [][]string {
	var out [][]string
	var cur []string
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(line, "| ") {
			cur = append(cur, line)
			continue
		}
		if len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// TestGRPCSensitivity proves the page follows the proto: removing one RPC from
// a scratch copy of the fixture changes the page, and the page loses exactly
// that RPC (and the message only it reached).
func TestGRPCSensitivity(t *testing.T) {
	orig := renderWidgetsPage(t, fixtureProtoDir(t))

	src, err := os.ReadFile(filepath.Join(fixtureProtoDir(t), "fixture.proto"))
	if err != nil {
		t.Fatal(err)
	}
	rpc := regexp.MustCompile(`(?m)^  //.*\n  rpc GetWidget\(.*\n`)
	if !rpc.Match(src) {
		t.Fatal("test bug: GetWidget rpc not found in the fixture")
	}
	dir := t.TempDir()
	writeProto(t, dir, "fixture.proto", string(rpc.ReplaceAll(src, nil)))
	if _, err := os.Stat(filepath.Join(dir, "fixture.proto")); err != nil {
		t.Fatal(err)
	}
	edited := renderWidgetsPage(t, dir)

	if edited == orig {
		t.Fatal("removing an RPC from the proto did not change the generated page")
	}
	if !strings.Contains(orig, "### GetWidget\n") || strings.Contains(edited, "### GetWidget\n") {
		t.Error("the removed RPC must lose its section and only that RPC")
	}
	if !strings.Contains(orig, "### GetWidgetRequest\n") || strings.Contains(edited, "### GetWidgetRequest\n") {
		t.Error("a message reachable only from the removed RPC must disappear with it")
	}
	if !strings.Contains(edited, "### Upload\n") {
		t.Error("the other RPCs must remain")
	}
}

func TestGRPCRequiresProtoDir(t *testing.T) {
	_, err := grpcSection{}.Render(Inputs{DocsDir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "ProtoDir") {
		t.Errorf("Render without ProtoDir: err = %v, want a message naming ProtoDir", err)
	}
}

func TestGRPCRegistered(t *testing.T) {
	for _, s := range sections() {
		if s.Name() == "grpc" {
			if got := s.Owns(); len(got) != 1 || got[0] != "content/reference/grpc" {
				t.Errorf("grpc section owns %v, want [content/reference/grpc]", got)
			}
			return
		}
	}
	t.Error("the grpc section is not registered")
}

// liveGRPCPages renders the grpc section over the repository's protos.
func liveGRPCPages(t *testing.T) map[string]string {
	t.Helper()
	files, err := grpcSection{}.Render(Inputs{ProtoDir: liveProtoDir(t), DocsDir: t.TempDir()})
	if err != nil {
		t.Fatalf("grpc Render over the live protos: %v", err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Path] = string(f.Content)
	}
	return out
}

func TestGRPCLivePages(t *testing.T) {
	pages := liveGRPCPages(t)
	var got []string
	for p := range pages {
		got = append(got, p)
	}
	sort.Strings(got)
	want := []string{
		"content/reference/grpc/gaia-admin.md",
		"content/reference/grpc/gaia-client.md",
		"content/reference/grpc/index.md",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("pages = %v, want %v", got, want)
	}

	fd, err := loadProtoFile(liveProtoDir(t), "gaia.proto")
	if err != nil {
		t.Fatal(err)
	}
	admin := pages["content/reference/grpc/gaia-admin.md"]
	rpcs := h3Names(sectionBody(admin, "## RPCs"))
	methods := fd.Services().ByName("GaiaAdmin").Methods()
	if len(rpcs) != methods.Len() || methods.Len() < 18 {
		t.Errorf("gaia-admin.md has %d RPC sections for %d RPCs (want at least 18)", len(rpcs), methods.Len())
	}
	for i := 0; i < methods.Len(); i++ {
		name := string(methods.Get(i).Name())
		if !strings.Contains(admin, "### "+name+"\n") {
			t.Errorf("gaia-admin.md has no section for RPC %s", name)
		}
	}
	if !strings.Contains(admin, "Source: `proto/gaia.proto`\n") {
		t.Error("gaia-admin.md must name proto/gaia.proto as its source")
	}

	client := pages["content/reference/grpc/gaia-client.md"]
	if !strings.Contains(client, "Source: `proto/gaia-client.proto`\n") {
		t.Error("gaia-client.md must name proto/gaia-client.proto (the file client libraries compile)")
	}
	if got := h3Names(sectionBody(client, "## RPCs")); strings.Join(got, ",") != "GetSecret,ListSecrets" {
		t.Errorf("gaia-client.md RPC sections = %v", got)
	}

	index := pages["content/reference/grpc/index.md"]
	for _, want := range []string{
		"](/reference/grpc/gaia-admin)",
		"](/reference/grpc/gaia-client)",
		"proto/gaia.proto",
		"proto/gaia-client.proto",
		"libs/go/proto",
		"libs/js/proto",
		"libs/rust/proto",
		"mTLS",
		"admin",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("index.md lacks %q", want)
		}
	}
	for p, page := range pages {
		assertNoRawMarkup(t, p, page)
		if strings.Contains(page, os.TempDir()) {
			t.Errorf("%s contains a temp path", p)
		}
	}
}

// reachableFrom returns the package-relative names of the messages reachable
// from svc's RPCs, computed independently of the renderer: well-known types
// and synthetic map entries are not documented sections.
func reachableFrom(svc protoreflect.ServiceDescriptor) map[string]bool {
	pkg := string(svc.ParentFile().Package()) + "."
	out := map[string]bool{}
	var visit func(m protoreflect.MessageDescriptor)
	visit = func(m protoreflect.MessageDescriptor) {
		if strings.HasPrefix(string(m.FullName()), "google.protobuf.") {
			return
		}
		if !m.IsMapEntry() {
			name := strings.TrimPrefix(string(m.FullName()), pkg)
			if out[name] {
				return
			}
			out[name] = true
		}
		for i := 0; i < m.Fields().Len(); i++ {
			f := m.Fields().Get(i)
			switch {
			case f.IsMap():
				if v := f.MapValue().Message(); v != nil {
					visit(v)
				}
			case f.Message() != nil:
				visit(f.Message())
			}
		}
	}
	for i := 0; i < svc.Methods().Len(); i++ {
		visit(svc.Methods().Get(i).Input())
		visit(svc.Methods().Get(i).Output())
	}
	return out
}

func TestGRPCReachableMessages(t *testing.T) {
	pages := liveGRPCPages(t)
	for _, tc := range []struct{ file, service, page string }{
		{"gaia.proto", "GaiaAdmin", "content/reference/grpc/gaia-admin.md"},
		{"gaia-client.proto", "GaiaClient", "content/reference/grpc/gaia-client.md"},
	} {
		t.Run(tc.service, func(t *testing.T) {
			fd, err := loadProtoFile(liveProtoDir(t), tc.file)
			if err != nil {
				t.Fatal(err)
			}
			want := reachableFrom(fd.Services().ByName(protoreflect.Name(tc.service)))
			if len(want) == 0 {
				t.Fatal("test bug: no reachable messages")
			}
			seen := map[string]int{}
			for _, name := range h3Names(sectionBody(pages[tc.page], "## Messages")) {
				seen[name]++
			}
			for name := range want {
				if seen[name] != 1 {
					t.Errorf("message %s has %d sections on %s, want exactly 1", name, seen[name], tc.page)
				}
			}
			for name, n := range seen {
				if !want[name] {
					t.Errorf("%s has %d sections for %s, which no RPC reaches", tc.page, n, name)
				}
			}
			// The unreachable messages must really exist for this to prove
			// anything on gaia.proto, where GaiaClient shares the file.
			all := map[string]bool{}
			for i := 0; i < fd.Messages().Len(); i++ {
				all[string(fd.Messages().Get(i).Name())] = true
			}
			if tc.service == "GaiaAdmin" && len(all) <= len(want) {
				t.Errorf("expected gaia.proto to hold messages that GaiaAdmin does not reach (%d total, %d reachable)", len(all), len(want))
			}
		})
	}
}

// parityBase is the reference proto for the GaiaClient parity tests.
const parityBase = `syntax = "proto3";
package par;
// Reader reads.
service Reader {
  // Get gets.
  rpc Get(GetReq) returns (Item);
  // Watch watches.
  rpc Watch(GetReq) returns (stream Item);
}
// GetReq selects.
message GetReq {
  // Id.
  string id = 1;
  // Opts.
  repeated string opts = 2;
}
// Item is one.
message Item {
  // Inner.
  Inner inner = 1;
}
// Inner is nested.
message Inner {
  // Val.
  string val = 1;
}
`

func TestGaiaClientParity(t *testing.T) {
	dir := liveProtoDir(t)
	if err := checkServiceParity(dir, "gaia.proto", "gaia-client.proto", "GaiaClient"); err != nil {
		t.Fatalf("the live protos' GaiaClient services diverge: %v", err)
	}
}

func TestGaiaClientParityDivergence(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		wantAll []string
	}{
		{"field number", "string id = 1;", "string id = 3;", []string{"Get", "id"}},
		{"field renamed", "string id = 1;", "string key = 1;", []string{"Get", "id", "key"}},
		{"field type", "string id = 1;", "int32 id = 1;", []string{"Get", "id"}},
		{"field label", "repeated string opts = 2;", "string opts = 2;", []string{"Get", "opts"}},
		{"nested message field", "string val = 1;", "string val = 2;", []string{"Get", "val"}},
		{"response type", "rpc Get(GetReq) returns (Item);", "rpc Get(GetReq) returns (Inner);", []string{"Get"}},
		{"streaming flag", "returns (stream Item)", "returns (Item)", []string{"Watch"}},
		{"rpc removed", "  // Watch watches.\n  rpc Watch(GetReq) returns (stream Item);\n", "", []string{"Watch"}},
	}

	same := t.TempDir()
	writeProto(t, same, "a.proto", parityBase)
	writeProto(t, same, "b.proto", parityBase)
	if err := checkServiceParity(same, "a.proto", "b.proto", "Reader"); err != nil {
		t.Fatalf("identical protos must have parity: %v", err)
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			edited := strings.Replace(parityBase, tc.from, tc.to, 1)
			if edited == parityBase {
				t.Fatalf("test bug: %q not found", tc.from)
			}
			writeProto(t, dir, "a.proto", parityBase)
			writeProto(t, dir, "b.proto", edited)
			err := checkServiceParity(dir, "a.proto", "b.proto", "Reader")
			if err == nil {
				t.Fatal("a divergence must fail parity")
			}
			for _, want := range tc.wantAll {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
			if strings.Contains(err.Error(), dir) {
				t.Errorf("error %q leaks the proto directory path", err)
			}
		})
	}

	t.Run("service missing", func(t *testing.T) {
		dir := t.TempDir()
		writeProto(t, dir, "a.proto", parityBase)
		writeProto(t, dir, "b.proto", strings.Replace(parityBase, "service Reader", "service Other", 1))
		err := checkServiceParity(dir, "a.proto", "b.proto", "Reader")
		if err == nil || !strings.Contains(err.Error(), "Reader") {
			t.Errorf("err = %v, want one naming the missing service Reader", err)
		}
	})
}

func TestGRPCDeterministic(t *testing.T) {
	in := func(dir string) Inputs { return Inputs{ProtoDir: liveProtoDir(t), DocsDir: dir} }
	a, b := t.TempDir(), t.TempDir()
	if err := generate(in(a), []Section{grpcSection{}}); err != nil {
		t.Fatalf("generate(a): %v", err)
	}
	if err := generate(in(b), []Section{grpcSection{}}); err != nil {
		t.Fatalf("generate(b): %v", err)
	}
	ta, tb := readTree(t, a), readTree(t, b)
	if len(ta) != 3 {
		t.Fatalf("want 3 generated files, got %d", len(ta))
	}
	for p, ca := range ta {
		if !bytes.Equal(ca, tb[p]) {
			t.Errorf("%s differs between runs", p)
		}
	}
	if err := generate(in(a), []Section{grpcSection{}}); err != nil {
		t.Fatalf("generate(a, again): %v", err)
	}
	for p, ca := range readTree(t, a) {
		if !bytes.Equal(ca, tb[p]) {
			t.Errorf("%s changed on regeneration", p)
		}
	}
}

// TestGRPCSelfHealing is the REF-02 concurrency edge: after an interrupted run
// left a truncated page and an extra file in the owned directory, the next
// Generate restores exactly the expected set.
func TestGRPCSelfHealing(t *testing.T) {
	dir := t.TempDir()
	in := Inputs{ProtoDir: liveProtoDir(t), DocsDir: dir}
	if err := generate(in, []Section{grpcSection{}}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	want := readTree(t, dir)

	owned := filepath.Join(dir, "content", "reference", "grpc")
	full, err := os.ReadFile(filepath.Join(owned, "gaia-admin.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(owned, "gaia-admin.md"), full[:len(full)/3], 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(owned, "stale.md"), []byte("left behind\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(owned, "index.md")); err != nil {
		t.Fatal(err)
	}

	if err := generate(in, []Section{grpcSection{}}); err != nil {
		t.Fatalf("generate after interruption: %v", err)
	}
	got := readTree(t, dir)
	if len(got) != len(want) {
		t.Errorf("after healing there are %d files, want %d", len(got), len(want))
	}
	for p, c := range want {
		if !bytes.Equal(got[p], c) {
			t.Errorf("%s was not restored", p)
		}
	}
	if _, ok := got["content/reference/grpc/stale.md"]; ok {
		t.Error("stale.md survived regeneration")
	}
}
