package docgen

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// grpcDir is the directory the grpc section owns, relative to DocsDir. Pages
// are served at /reference/grpc/<service-slug> (D-05/D-06).
const grpcDir = "content/reference/grpc"

// grpcService names one service to document: the proto file in the proto
// directory that declares it, and the service name.
type grpcService struct{ File, Name string }

// liveGRPCServices is what the site documents. GaiaClient comes from
// gaia-client.proto, the file client libraries compile; the GaiaClient
// declaration inside gaia.proto is held identical to it by checkServiceParity.
var liveGRPCServices = []grpcService{
	{File: "gaia.proto", Name: "GaiaAdmin"},
	{File: "gaia-client.proto", Name: "GaiaClient"},
}

func init() { Register(grpcSection{}) }

// grpcSection renders one markdown page per gRPC service plus an index, all
// from the .proto files (D-14).
type grpcSection struct{}

func (grpcSection) Name() string   { return "grpc" }
func (grpcSection) Owns() []string { return []string{grpcDir} }

func (grpcSection) Render(in Inputs) ([]File, error) {
	if in.ProtoDir == "" {
		return nil, errors.New("Inputs.ProtoDir is required")
	}
	files, infos, err := renderGRPCServices(in.ProtoDir, liveGRPCServices)
	if err != nil {
		return nil, err
	}
	if err := checkServiceParity(in.ProtoDir, "gaia.proto", "gaia-client.proto", "GaiaClient"); err != nil {
		return nil, err
	}
	index, err := renderGRPCIndex(infos)
	if err != nil {
		return nil, err
	}
	files = append(files, index)
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// grpcServiceInfo is what the index page needs to know about a rendered
// service.
type grpcServiceInfo struct {
	Name    string
	File    string
	Slug    string
	Summary string
}

// grpcSlug is the kebab-case of a service name: GaiaAdmin is gaia-admin.
func grpcSlug(name string) string {
	runes := []rune(name)
	var b strings.Builder
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				b.WriteByte('-')
			}
		}
		if r == '_' {
			r = '-'
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// renderGRPCServices loads each proto file once, requires every RPC, message,
// field, enum and enum value in it to carry a comment, and renders one page
// per service. It returns the pages and the facts the index page needs.
func renderGRPCServices(protoDir string, services []grpcService) ([]File, []grpcServiceInfo, error) {
	loaded := map[string]protoreflect.FileDescriptor{}
	bySlug := map[string]string{}
	var files []File
	var infos []grpcServiceInfo
	for _, s := range services {
		fd, ok := loaded[s.File]
		if !ok {
			var err error
			if fd, err = loadProtoFile(protoDir, s.File); err != nil {
				return nil, nil, err
			}
			if err := checkProtoComments(s.File, fd); err != nil {
				return nil, nil, err
			}
			loaded[s.File] = fd
		}
		sd := fd.Services().ByName(protoreflect.Name(s.Name))
		if sd == nil {
			return nil, nil, fmt.Errorf("proto file %s declares no service %s", s.File, s.Name)
		}
		slug := grpcSlug(s.Name)
		if slug == "index" {
			return nil, nil, fmt.Errorf("service %s has page slug %q, which is the section index", s.Name, slug)
		}
		if prev, dup := bySlug[slug]; dup {
			return nil, nil, fmt.Errorf("services %s and %s both map to page slug %q", prev, s.Name, slug)
		}
		bySlug[slug] = s.Name

		page, summary, err := renderGRPCPage(s.File, fd, sd)
		if err != nil {
			return nil, nil, fmt.Errorf("service %s: %w", s.Name, err)
		}
		files = append(files, File{Path: grpcDir + "/" + slug + ".md", Content: []byte(page)})
		infos = append(infos, grpcServiceInfo{Name: s.Name, File: s.File, Slug: slug, Summary: summary})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	sort.Slice(infos, func(i, j int) bool { return infos[i].Name < infos[j].Name })
	return files, infos, nil
}

// checkProtoComments fails, naming every fully-qualified element, when a
// service, RPC, message, field, enum or enum value in fd has no comment. The
// reference is generated from these comments: an undocumented element would
// publish as an empty description.
func checkProtoComments(file string, fd protoreflect.FileDescriptor) error {
	var missing []string
	need := func(d protoreflect.Descriptor) {
		if docComment(fd, d) == "" {
			missing = append(missing, string(d.FullName()))
		}
	}
	walkEnum := func(e protoreflect.EnumDescriptor) {
		need(e)
		for i := 0; i < e.Values().Len(); i++ {
			need(e.Values().Get(i))
		}
	}
	var walkMessage func(m protoreflect.MessageDescriptor)
	walkMessage = func(m protoreflect.MessageDescriptor) {
		if m.IsMapEntry() {
			return
		}
		need(m)
		for i := 0; i < m.Fields().Len(); i++ {
			need(m.Fields().Get(i))
		}
		for i := 0; i < m.Enums().Len(); i++ {
			walkEnum(m.Enums().Get(i))
		}
		for i := 0; i < m.Messages().Len(); i++ {
			walkMessage(m.Messages().Get(i))
		}
	}
	for i := 0; i < fd.Services().Len(); i++ {
		s := fd.Services().Get(i)
		need(s)
		for j := 0; j < s.Methods().Len(); j++ {
			need(s.Methods().Get(j))
		}
	}
	for i := 0; i < fd.Messages().Len(); i++ {
		walkMessage(fd.Messages().Get(i))
	}
	for i := 0; i < fd.Enums().Len(); i++ {
		walkEnum(fd.Enums().Get(i))
	}
	if len(missing) == 0 {
		return nil
	}
	shown := missing
	more := ""
	if len(shown) > 10 {
		more = fmt.Sprintf(" and %d more", len(shown)-10)
		shown = shown[:10]
	}
	return fmt.Errorf("proto file %s: no comment on %s%s (every service, RPC, message, field, enum and enum value must say what it does)",
		file, strings.Join(shown, ", "), more)
}

// isWellKnown reports whether d is declared by one of protobuf's own files
// (google.protobuf.Empty, Timestamp, ...). They render as a code span, not as
// a section.
func isWellKnown(d protoreflect.Descriptor) bool {
	return strings.HasPrefix(string(d.FullName()), "google.protobuf.")
}

// reachable is the set of messages and enums a service page documents.
type reachable struct {
	messages map[string]protoreflect.MessageDescriptor // keyed by package-relative name
	enums    map[string]protoreflect.EnumDescriptor
}

// collectReachable walks the messages reachable from sd's RPCs through field
// types, in the service's own file. Synthetic map-entry messages are not
// documented; their value type is followed. A reachable type that is neither
// well known nor declared in the same file is an error: the page would
// otherwise silently omit it.
func collectReachable(fd protoreflect.FileDescriptor, sd protoreflect.ServiceDescriptor) (reachable, error) {
	pkg := string(fd.Package()) + "."
	r := reachable{
		messages: map[string]protoreflect.MessageDescriptor{},
		enums:    map[string]protoreflect.EnumDescriptor{},
	}
	local := func(d protoreflect.Descriptor) (bool, error) {
		if isWellKnown(d) {
			return false, nil
		}
		if d.ParentFile().Path() != fd.Path() {
			return false, fmt.Errorf("%s is declared in %s, which this generator does not document", d.FullName(), d.ParentFile().Path())
		}
		return true, nil
	}
	var visit func(m protoreflect.MessageDescriptor) error
	visit = func(m protoreflect.MessageDescriptor) error {
		ok, err := local(m)
		if err != nil || !ok {
			return err
		}
		if !m.IsMapEntry() {
			name := strings.TrimPrefix(string(m.FullName()), pkg)
			if _, seen := r.messages[name]; seen {
				return nil
			}
			r.messages[name] = m
		}
		for i := 0; i < m.Fields().Len(); i++ {
			f := m.Fields().Get(i)
			target := f
			if f.IsMap() {
				target = f.MapValue()
			}
			switch {
			case target.Message() != nil:
				if err := visit(target.Message()); err != nil {
					return err
				}
			case target.Enum() != nil:
				e := target.Enum()
				ok, err := local(e)
				if err != nil {
					return err
				}
				if ok {
					r.enums[strings.TrimPrefix(string(e.FullName()), pkg)] = e
				}
			}
		}
		return nil
	}
	for i := 0; i < sd.Methods().Len(); i++ {
		md := sd.Methods().Get(i)
		if err := visit(md.Input()); err != nil {
			return reachable{}, fmt.Errorf("rpc %s: %w", md.Name(), err)
		}
		if err := visit(md.Output()); err != nil {
			return reachable{}, fmt.Errorf("rpc %s: %w", md.Name(), err)
		}
	}
	return r, nil
}

// relName is the name of d relative to its package for local types, and the
// full name for well-known types.
func relName(d protoreflect.Descriptor, pkg string) string {
	return strings.TrimPrefix(string(d.FullName()), pkg+".")
}

// scalarOrRef is the type name of a singular field or map key/value.
func scalarOrRef(f protoreflect.FieldDescriptor, pkg string) string {
	switch {
	case f.Message() != nil:
		return relName(f.Message(), pkg)
	case f.Enum() != nil:
		return relName(f.Enum(), pkg)
	default:
		return f.Kind().String()
	}
}

// fieldType is the Type cell of a field: the type name with its label
// (repeated, optional) or the map<K, V> form. Oneof membership is added by
// the caller.
func fieldType(f protoreflect.FieldDescriptor, pkg string) string {
	switch {
	case f.IsMap():
		return "map<" + scalarOrRef(f.MapKey(), pkg) + ", " + scalarOrRef(f.MapValue(), pkg) + ">"
	case f.IsList():
		return "repeated " + scalarOrRef(f, pkg)
	case f.HasOptionalKeyword():
		return "optional " + scalarOrRef(f, pkg)
	default:
		return scalarOrRef(f, pkg)
	}
}

// paragraphs splits comment text on blank lines; the lines of each paragraph
// are joined with single spaces.
func paragraphs(text string) []string {
	var out []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

var orderedListStart = regexp.MustCompile(`^(\d+)([.)])`)

// blockText renders comment text as markdown paragraphs. Everything goes
// through EscapeInline, and a paragraph that would otherwise open a list, a
// fence or a thematic break gets its first character escaped.
func blockText(text string) string {
	var out []string
	for _, p := range paragraphs(text) {
		p = EscapeInline(p)
		switch {
		case strings.HasPrefix(p, "-"), strings.HasPrefix(p, "+"), strings.HasPrefix(p, "~"), strings.HasPrefix(p, "="):
			p = `\` + p
		default:
			if m := orderedListStart.FindStringSubmatchIndex(p); m != nil {
				p = p[:m[4]] + `\` + p[m[4]:]
			}
		}
		out = append(out, p)
	}
	return strings.Join(out, "\n\n")
}

// cellText renders comment text for a table cell: one line, escaped.
func cellText(text string) string {
	return EscapeInline(strings.Join(strings.Fields(text), " "))
}

// firstSentence returns the first sentence of the first paragraph of text, on
// one line and unescaped: up to and including the first period that is
// followed by white space, or the whole paragraph when there is none.
func firstSentence(text string) string {
	ps := paragraphs(text)
	if len(ps) == 0 {
		return ""
	}
	p := strings.Join(strings.Fields(ps[0]), " ")
	for i := 0; i < len(p); i++ {
		if p[i] == '.' && (i+1 == len(p) || p[i+1] == ' ') {
			return p[:i+1]
		}
	}
	return p
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// renderGRPCPage renders the page of one service and returns it with the first
// sentence of the service comment.
func renderGRPCPage(file string, fd protoreflect.FileDescriptor, sd protoreflect.ServiceDescriptor) (string, string, error) {
	pkg := string(fd.Package())
	comment := docComment(fd, sd)
	summary := firstSentence(comment)
	fm, err := Frontmatter(string(sd.Name()), summary)
	if err != nil {
		return "", "", err
	}
	reach, err := collectReachable(fd, sd)
	if err != nil {
		return "", "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# " + EscapeInline(string(sd.Name())) + "\n\n")
	b.WriteString(blockText(comment) + "\n\n")
	b.WriteString("Package: " + CodeSpan(pkg) + "\n\n")
	b.WriteString("Source: " + CodeSpan("proto/"+file) + "\n")

	// RPCs: summary table, then one section each. Sorted by name.
	methods := make([]protoreflect.MethodDescriptor, 0, sd.Methods().Len())
	for i := 0; i < sd.Methods().Len(); i++ {
		methods = append(methods, sd.Methods().Get(i))
	}
	sort.Slice(methods, func(i, j int) bool { return methods[i].Name() < methods[j].Name() })
	if len(methods) > 0 {
		reqType := func(m protoreflect.MethodDescriptor) string {
			t := relName(m.Input(), pkg)
			if m.IsStreamingClient() {
				t = "stream " + t
			}
			return t
		}
		respType := func(m protoreflect.MethodDescriptor) string {
			t := relName(m.Output(), pkg)
			if m.IsStreamingServer() {
				t = "stream " + t
			}
			return t
		}
		b.WriteString("\n## RPCs\n\n")
		b.WriteString(TableRow("RPC", "Request", "Response", "Description"))
		b.WriteString(TableRow("---", "---", "---", "---"))
		for _, m := range methods {
			b.WriteString(TableRow(CodeSpanCell(string(m.Name())), CodeSpanCell(reqType(m)), CodeSpanCell(respType(m)),
				EscapeInline(firstSentence(docComment(fd, m)))))
		}
		for _, m := range methods {
			b.WriteString("\n### " + EscapeInline(string(m.Name())) + "\n\n")
			b.WriteString(blockText(docComment(fd, m)) + "\n\n")
			b.WriteString("- Request: " + CodeSpan(relName(m.Input(), pkg)) + "\n")
			b.WriteString("- Response: " + CodeSpan(relName(m.Output(), pkg)) + "\n")
			b.WriteString("- Client streaming: " + yesNo(m.IsStreamingClient()) + "\n")
			b.WriteString("- Server streaming: " + yesNo(m.IsStreamingServer()) + "\n")
		}
	}

	if len(reach.messages) > 0 {
		b.WriteString("\n## Messages\n")
		names := make([]string, 0, len(reach.messages))
		for n := range reach.messages {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			m := reach.messages[n]
			b.WriteString("\n### " + EscapeInline(n) + "\n\n")
			b.WriteString(blockText(docComment(fd, m)) + "\n")
			fields := make([]protoreflect.FieldDescriptor, 0, m.Fields().Len())
			for i := 0; i < m.Fields().Len(); i++ {
				fields = append(fields, m.Fields().Get(i))
			}
			sort.Slice(fields, func(i, j int) bool { return fields[i].Number() < fields[j].Number() })
			if len(fields) == 0 {
				b.WriteString("\nThis message has no fields.\n")
				continue
			}
			b.WriteString("\n")
			b.WriteString(TableRow("Field", "Number", "Type", "Description"))
			b.WriteString(TableRow("---", "---", "---", "---"))
			for _, f := range fields {
				typ := CodeSpanCell(fieldType(f, pkg))
				if oo := f.ContainingOneof(); oo != nil && !oo.IsSynthetic() {
					typ += " (oneof " + CodeSpanCell(string(oo.Name())) + ")"
				}
				b.WriteString(TableRow(CodeSpanCell(string(f.Name())), strconv.Itoa(int(f.Number())), typ,
					cellText(docComment(fd, f))))
			}
			for i := 0; i < m.Oneofs().Len(); i++ {
				oo := m.Oneofs().Get(i)
				if oo.IsSynthetic() {
					continue
				}
				if text := docComment(fd, oo); text != "" {
					b.WriteString("\nOneof " + CodeSpan(string(oo.Name())) + ": " + cellText(text) + "\n")
				}
			}
		}
	}

	if len(reach.enums) > 0 {
		b.WriteString("\n## Enums\n")
		names := make([]string, 0, len(reach.enums))
		for n := range reach.enums {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			e := reach.enums[n]
			b.WriteString("\n### " + EscapeInline(n) + "\n\n")
			b.WriteString(blockText(docComment(fd, e)) + "\n\n")
			values := make([]protoreflect.EnumValueDescriptor, 0, e.Values().Len())
			for i := 0; i < e.Values().Len(); i++ {
				values = append(values, e.Values().Get(i))
			}
			sort.SliceStable(values, func(i, j int) bool { return values[i].Number() < values[j].Number() })
			b.WriteString(TableRow("Value", "Number", "Description"))
			b.WriteString(TableRow("---", "---", "---"))
			for _, v := range values {
				b.WriteString(TableRow(CodeSpanCell(string(v.Name())), strconv.Itoa(int(v.Number())), cellText(docComment(fd, v))))
			}
		}
	}
	return b.String(), summary, nil
}

// renderGRPCIndex renders /reference/grpc: what the services are, where their
// protos live, and links to the service pages.
func renderGRPCIndex(infos []grpcServiceInfo) (File, error) {
	fm, err := Frontmatter("gRPC reference", "Reference for the gRPC services the Gaia daemon exposes, generated from the proto files.")
	if err != nil {
		return File{}, err
	}
	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# gRPC reference\n\n")
	b.WriteString("The Gaia daemon exposes its API as the gRPC services below. Every call uses mutual TLS (mTLS): the caller presents a client certificate issued by the daemon's built-in CA. `GaiaAdmin` additionally requires an admin identity; its page states the exact rule.\n")

	b.WriteString("\n## Services\n\n")
	b.WriteString(TableRow("Service", "Proto file", "Description"))
	b.WriteString(TableRow("---", "---", "---"))
	for _, s := range infos {
		b.WriteString(TableRow(
			"["+CodeSpanCell(s.Name)+"](/reference/grpc/"+s.Slug+")",
			CodeSpanCell("proto/"+s.File),
			EscapeInline(s.Summary)))
	}

	b.WriteString("\n## Proto files and client library copies\n\n")
	b.WriteString("The client libraries compile `proto/gaia-client.proto`, which declares `GaiaClient`. The generated Go bindings are in `libs/go/proto`, and copies of the file are in `libs/js/proto` and `libs/rust/proto`. `proto/gaia.proto` declares `GaiaAdmin` and also a `GaiaClient`; a test fails if the two `GaiaClient` declarations differ in their RPCs or message shapes.\n")
	return File{Path: grpcDir + "/index.md", Content: []byte(b.String())}, nil
}

// checkServiceParity fails when service is declared differently in fileA and
// fileB: a missing RPC, a streaming flag that differs, or a request/response
// message whose fields differ in name, number, type or label (compared
// recursively). Each file is compiled on its own, since both declare the same
// package and service name. The error names the RPC and the field.
func checkServiceParity(protoDir, fileA, fileB, service string) error {
	a, err := loadProtoFile(protoDir, fileA)
	if err != nil {
		return err
	}
	b, err := loadProtoFile(protoDir, fileB)
	if err != nil {
		return err
	}
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s parity between %s and %s: %s", service, fileA, fileB, fmt.Sprintf(format, args...))
	}
	sa := a.Services().ByName(protoreflect.Name(service))
	if sa == nil {
		return fail("service %s is not declared in %s", service, fileA)
	}
	sb := b.Services().ByName(protoreflect.Name(service))
	if sb == nil {
		return fail("service %s is not declared in %s", service, fileB)
	}

	byName := func(sd protoreflect.ServiceDescriptor) map[string]protoreflect.MethodDescriptor {
		out := map[string]protoreflect.MethodDescriptor{}
		for i := 0; i < sd.Methods().Len(); i++ {
			out[string(sd.Methods().Get(i).Name())] = sd.Methods().Get(i)
		}
		return out
	}
	ma, mb := byName(sa), byName(sb)
	names := map[string]bool{}
	for n := range ma {
		names[n] = true
	}
	for n := range mb {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)

	for _, n := range sorted {
		x, y := ma[n], mb[n]
		switch {
		case x == nil:
			return fail("rpc %s is declared in %s but not in %s", n, fileB, fileA)
		case y == nil:
			return fail("rpc %s is declared in %s but not in %s", n, fileA, fileB)
		case x.IsStreamingClient() != y.IsStreamingClient():
			return fail("rpc %s: client streaming is %s in %s and %s in %s", n, yesNo(x.IsStreamingClient()), fileA, yesNo(y.IsStreamingClient()), fileB)
		case x.IsStreamingServer() != y.IsStreamingServer():
			return fail("rpc %s: server streaming is %s in %s and %s in %s", n, yesNo(x.IsStreamingServer()), fileA, yesNo(y.IsStreamingServer()), fileB)
		}
		seen := map[[2]protoreflect.FullName]bool{}
		if err := compareMessages(x.Input(), y.Input(), fileA, fileB, seen); err != nil {
			return fail("rpc %s, request: %v", n, err)
		}
		if err := compareMessages(x.Output(), y.Output(), fileA, fileB, seen); err != nil {
			return fail("rpc %s, response: %v", n, err)
		}
	}
	return nil
}

// compareMessages compares two message descriptors field by field, following
// message-typed fields. seen stops recursion through self-referential types.
func compareMessages(x, y protoreflect.MessageDescriptor, fileA, fileB string, seen map[[2]protoreflect.FullName]bool) error {
	if x.FullName() != y.FullName() {
		return fmt.Errorf("message %s in %s but %s in %s", x.FullName(), fileA, y.FullName(), fileB)
	}
	key := [2]protoreflect.FullName{x.FullName(), y.FullName()}
	if seen[key] {
		return nil
	}
	seen[key] = true

	byNumber := func(m protoreflect.MessageDescriptor) map[protoreflect.FieldNumber]protoreflect.FieldDescriptor {
		out := map[protoreflect.FieldNumber]protoreflect.FieldDescriptor{}
		for i := 0; i < m.Fields().Len(); i++ {
			out[m.Fields().Get(i).Number()] = m.Fields().Get(i)
		}
		return out
	}
	fa, fb := byNumber(x), byNumber(y)
	numbers := map[protoreflect.FieldNumber]bool{}
	for n := range fa {
		numbers[n] = true
	}
	for n := range fb {
		numbers[n] = true
	}
	sorted := make([]int, 0, len(numbers))
	for n := range numbers {
		sorted = append(sorted, int(n))
	}
	sort.Ints(sorted)

	for _, num := range sorted {
		n := protoreflect.FieldNumber(num)
		p, q := fa[n], fb[n]
		switch {
		case p == nil:
			return fmt.Errorf("message %s: field %q (number %d) is in %s but not in %s", x.FullName(), q.Name(), n, fileB, fileA)
		case q == nil:
			return fmt.Errorf("message %s: field %q (number %d) is in %s but not in %s", x.FullName(), p.Name(), n, fileA, fileB)
		case p.Name() != q.Name():
			return fmt.Errorf("message %s: field number %d is %q in %s and %q in %s", x.FullName(), n, p.Name(), fileA, q.Name(), fileB)
		}
		where := fmt.Sprintf("message %s: field %q (number %d)", x.FullName(), p.Name(), n)
		if p.Cardinality() != q.Cardinality() || p.IsList() != q.IsList() || p.IsMap() != q.IsMap() || p.HasOptionalKeyword() != q.HasOptionalKeyword() {
			return fmt.Errorf("%s: label is %s in %s and %s in %s", where, p.Cardinality(), fileA, q.Cardinality(), fileB)
		}
		if fieldType(p, "") != fieldType(q, "") {
			return fmt.Errorf("%s: type is %s in %s and %s in %s", where, fieldType(p, ""), fileA, fieldType(q, ""), fileB)
		}
		po, qo := p.ContainingOneof(), q.ContainingOneof()
		if (po == nil) != (qo == nil) || (po != nil && po.Name() != qo.Name()) {
			return fmt.Errorf("%s: oneof membership differs between %s and %s", where, fileA, fileB)
		}
		pt, qt := p, q
		if p.IsMap() {
			pt, qt = p.MapValue(), q.MapValue()
		}
		switch {
		case pt.Message() != nil:
			if err := compareMessages(pt.Message(), qt.Message(), fileA, fileB, seen); err != nil {
				return err
			}
		case pt.Enum() != nil:
			if err := compareEnums(pt.Enum(), qt.Enum(), where, fileA, fileB); err != nil {
				return err
			}
		}
	}
	return nil
}

// compareEnums fails when two enums differ in their values' names or numbers.
func compareEnums(x, y protoreflect.EnumDescriptor, where, fileA, fileB string) error {
	values := func(e protoreflect.EnumDescriptor) map[string]protoreflect.EnumNumber {
		out := map[string]protoreflect.EnumNumber{}
		for i := 0; i < e.Values().Len(); i++ {
			out[string(e.Values().Get(i).Name())] = e.Values().Get(i).Number()
		}
		return out
	}
	vx, vy := values(x), values(y)
	names := map[string]bool{}
	for n := range vx {
		names[n] = true
	}
	for n := range vy {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	for _, n := range sorted {
		a, aok := vx[n]
		b, bok := vy[n]
		if !aok || !bok || a != b {
			return fmt.Errorf("%s: enum %s value %s differs between %s and %s", where, x.FullName(), n, fileA, fileB)
		}
	}
	return nil
}
