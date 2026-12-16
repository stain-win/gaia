package docmeta

import (
	"reflect"
	"testing"
)

// TestFlagMentions pins the one flag-mention scanner. Every expected value is
// a literal list of flag names without their dashes.
func TestFlagMentions(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"plain mentions in order", "use --port and --db-file", []string{"port", "db-file"}},
		{"child-program flag after the separator", "gaia exec -n production -- ./my-binary --flag value", nil},
		{"gaia flag before the separator is reported", "gaia exec --dry-run -- echo hello", []string{"dry-run"}},
		{"invented flag before the separator is reported", "gaia exec --nope -- ./bin", []string{"nope"}},
		{"no separator on the line", "pass --nope to it", []string{"nope"}},
		{"separator without a gaia field before it", "run it -- then --nope", []string{"nope"}},
		{"exemption ends at the line break", "gaia exec --\n--nope", []string{"nope"}},
		{"only a field that is exactly -- is a separator", "gaia exec --- --nope", []string{"nope"}},
		{"name stops at the equals sign", "set --name=value", []string{"name"}},
		{"duplicates are kept", "--a then --a", []string{"a", "a"}},
		{"only the first bare -- decides", "run it -- gaia exec -- --nope", []string{"nope"}},
		{"no mentions", "nothing to see", nil},
		{"empty text", "", nil},
		{"a lone -- is not a mention", "gaia exec -- ./bin", nil},
		{"digits and dashes belong to the name", "--db-file2-x", []string{"db-file2-x"}},
		{"a dash then a digit is not a name", "--9", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FlagMentions(tt.text)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FlagMentions(%q) = %#v, want %#v", tt.text, got, tt.want)
			}
		})
	}
}
