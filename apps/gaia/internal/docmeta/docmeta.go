// Package docmeta holds the annotation keys that the cmd package and the docs
// generator (internal/docgen) share. It is a leaf package on purpose: cmd
// marks its dev-only surfaces with these keys and must never import the
// generator, while the generator reads the same keys to decide what to flag.
package docmeta

import (
	"regexp"
	"strings"
)

// AnnotationDevOnly marks a Cobra command, or a flag through
// pflag's SetAnnotation, as local-development-only. The value is "true". The
// docs generator renders the local-development marker on the page of every
// command that carries it or has a flag that does.
const AnnotationDevOnly = "gaia.docs/dev-only"

// flagMention matches a long flag mention, capturing the name without its
// leading dashes.
var flagMention = regexp.MustCompile(`--([A-Za-z][A-Za-z0-9-]*)`)

// FlagMentions returns the names (without the leading dashes) of the long
// flags that text mentions, in order of appearance, duplicates kept; nil when
// there are none. It is the one scanner both the cmd help-text test and the
// docs generator use, so they cannot disagree about what counts as a mention.
//
// A mention is "--" followed by a letter and then letters, digits or dashes.
// The single exemption is the argument separator. On a line where a field
// exactly "gaia" comes before the first field exactly "--", everything after it
// is an argument for the program "gaia exec" runs, not a gaia flag, and is not
// scanned. A "--" with no "gaia" field before it (prose), or on another line,
// is not a separator, and a field that merely starts with "--" such as "---"
// never is one. There is no allow-list of exempt names.
func FlagMentions(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		seenGaia, seenDashes := false, false
		for _, field := range fields {
			if field == "--" && !seenDashes {
				// Only the first bare "--" on a line can be the separator.
				if seenGaia {
					break
				}
				seenDashes = true
			}
			if field == "gaia" {
				seenGaia = true
			}
			for _, m := range flagMention.FindAllStringSubmatch(field, -1) {
				out = append(out, m[1])
			}
		}
	}
	return out
}
