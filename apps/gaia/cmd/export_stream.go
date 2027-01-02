package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// StreamEncoder handles streaming output for secrets export.
type StreamEncoder interface {
	Start() error
	StartClient(name string) error
	StartNamespace(name string) error
	WriteSecret(key, value string) error
	EndNamespace() error
	EndClient() error
	End() error
}

// JSONStreamEncoder implements StreamEncoder for JSON output.
type JSONStreamEncoder struct {
	w              io.Writer
	enc            *json.Encoder
	firstClient    bool
	firstNamespace bool
	firstSecret    bool
}

func NewJSONStreamEncoder(w io.Writer) *JSONStreamEncoder {
	return &JSONStreamEncoder{
		w:           w,
		enc:         json.NewEncoder(w),
		firstClient: true,
	}
}

func (e *JSONStreamEncoder) Start() error {
	_, err := fmt.Fprint(e.w, "{\n")
	return err
}

func (e *JSONStreamEncoder) StartClient(name string) error {
	if !e.firstClient {
		if _, err := fmt.Fprint(e.w, ",\n"); err != nil {
			return err
		}
	}
	e.firstClient = false
	if _, err := fmt.Fprintf(e.w, "  %q: {\n", name); err != nil {
		return err
	}
	e.firstNamespace = true
	return nil
}

func (e *JSONStreamEncoder) StartNamespace(name string) error {
	if !e.firstNamespace {
		if _, err := fmt.Fprint(e.w, ",\n"); err != nil {
			return err
		}
	}
	e.firstNamespace = false
	if _, err := fmt.Fprintf(e.w, "    %q: {\n", name); err != nil {
		return err
	}
	e.firstSecret = true
	return nil
}

func (e *JSONStreamEncoder) WriteSecret(key, value string) error {
	if !e.firstSecret {
		if _, err := fmt.Fprint(e.w, ",\n"); err != nil {
			return err
		}
	}
	e.firstSecret = false
	// We construct a temporary map to marshal the key-value pair correctly with escaping
	// getting the escaping right manually is hard, but we can marshal just the value
	valBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	keyBytes, err := json.Marshal(key)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(e.w, "      %s: %s", string(keyBytes), string(valBytes))
	return err
}

func (e *JSONStreamEncoder) EndNamespace() error {
	_, err := fmt.Fprint(e.w, "\n    }")
	return err
}

func (e *JSONStreamEncoder) EndClient() error {
	_, err := fmt.Fprint(e.w, "\n  }")
	return err
}

func (e *JSONStreamEncoder) End() error {
	_, err := fmt.Fprint(e.w, "\n}\n")
	return err
}

// YAMLStreamEncoder implements StreamEncoder for YAML output.
type YAMLStreamEncoder struct {
	w io.Writer
}

func NewYAMLStreamEncoder(w io.Writer) *YAMLStreamEncoder {
	return &YAMLStreamEncoder{w: w}
}

func (e *YAMLStreamEncoder) Start() error { return nil }

func (e *YAMLStreamEncoder) StartClient(name string) error {
	_, err := fmt.Fprintf(e.w, "%s:\n", yamlName(name))
	return err
}

func (e *YAMLStreamEncoder) StartNamespace(name string) error {
	_, err := fmt.Fprintf(e.w, "  %s:\n", yamlName(name))
	return err
}

func (e *YAMLStreamEncoder) WriteSecret(key, value string) error {
	// Always quoted: without quotes YAML reads values such as true, 0123 or an
	// empty one as something else than text. The escapes of Go are valid in YAML.
	_, err := fmt.Fprintf(e.w, "    %s: %s\n", yamlName(key), strconv.Quote(value))
	return err
}

func (e *YAMLStreamEncoder) EndNamespace() error { return nil }
func (e *YAMLStreamEncoder) EndClient() error    { return nil }
func (e *YAMLStreamEncoder) End() error          { return nil }

// yamlWord matches a name that is text in every YAML version when it is written
// without quotes, once the words in yamlReserved are left out.
var yamlWord = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

var yamlReserved = map[string]bool{
	"null": true, "true": true, "false": true,
	"y": true, "n": true, "yes": true, "no": true, "on": true, "off": true,
}

// yamlName writes a client, namespace or secret name as a YAML key. It is quoted
// only when YAML would read it as something else than text.
func yamlName(name string) string {
	if yamlWord.MatchString(name) && !yamlReserved[strings.ToLower(name)] {
		return name
	}
	return strconv.Quote(name)
}
