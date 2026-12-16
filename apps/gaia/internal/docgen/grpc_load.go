package docgen

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// checkProtoName rejects proto file names that could reach outside the proto
// directory: only clean, relative, slash-separated names are accepted.
func checkProtoName(name string) error {
	switch {
	case name == "" || name == ".":
		return errors.New("proto file name is empty")
	case strings.ContainsAny(name, "\\\x00"):
		return fmt.Errorf("proto file %q: name contains a backslash or NUL byte", name)
	case path.IsAbs(name) || path.Clean(name) != name:
		return fmt.Errorf("proto file %q: the name must be a clean relative path inside the proto directory", name)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == ".." {
			return fmt.Errorf("proto file %q: the name must stay inside the proto directory", name)
		}
	}
	return nil
}

// loadProtoFile compiles one .proto file from protoDir, with source info so
// comments are available, into a descriptor. Each call is its own compiler
// run: gaia.proto and gaia-client.proto both declare package gaia and both
// declare GaiaClient, so they must never share a registry. Imports of the
// standard google/protobuf files resolve from the compiler's built-ins.
//
// Errors name the proto file and never contain protoDir: the directory is
// machine-specific and must not reach generated output or CI logs.
func loadProtoFile(protoDir, name string) (protoreflect.FileDescriptor, error) {
	if err := checkProtoName(name); err != nil {
		return nil, err
	}
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
			Accessor: func(p string) (io.ReadCloser, error) {
				if err := checkProtoName(p); err != nil {
					return nil, err
				}
				f, err := os.Open(filepath.Join(protoDir, filepath.FromSlash(p)))
				if err != nil {
					if errors.Is(err, fs.ErrNotExist) {
						return nil, fs.ErrNotExist
					}
					return nil, errors.New("cannot be opened")
				}
				return f, nil
			},
		}),
		SourceInfoMode: protocompile.SourceInfoStandard,
	}
	files, err := compiler.Compile(context.Background(), name)
	if err != nil {
		return nil, fmt.Errorf("compile proto file %q: %w", name, err)
	}
	if len(files) != 1 {
		return nil, fmt.Errorf("compile proto file %q: got %d files, want 1", name, len(files))
	}
	return files[0], nil
}

// docComment returns the authored comment of d: the leading comment, or the
// trailing one when there is no leading comment. protoc keeps the single space
// after each "//"; it is removed, trailing blanks are trimmed, and blank lines
// at either end are dropped. Paragraph breaks and line breaks inside the
// comment are kept. A comment that is only blank lines counts as no comment.
func docComment(fd protoreflect.FileDescriptor, d protoreflect.Descriptor) string {
	loc := fd.SourceLocations().ByDescriptor(d)
	if text := cleanComment(loc.LeadingComments); text != "" {
		return text
	}
	return cleanComment(loc.TrailingComments)
}

func cleanComment(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(strings.TrimPrefix(l, " "), " \t")
	}
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}
