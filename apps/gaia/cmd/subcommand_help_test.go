package cmd

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// helpVerbs is the closed set of verbs a parent command's help may use to
// promise a subcommand. A sentence that talks about the command's
// subcommands and uses one of these words must be able to point at a real
// child: the word equals a child's name or starts one (create matches
// create-ca). Other words (manage, provide, ...) are prose, not promises.
var helpVerbs = []string{
	"add", "create", "delete", "export", "get", "import", "list", "register",
	"remove", "revoke", "rotate", "set", "show", "update",
}

var (
	sentenceSplitRe = regexp.MustCompile(`[.!?]\s+|\n\s*\n`)
	helpWordRe      = regexp.MustCompile(`[A-Za-z][A-Za-z-]*`)
)

// subcommandSentences returns the sentences of text that mention
// "subcommand" or "subcommands".
func subcommandSentences(text string) []string {
	var out []string
	for _, s := range sentenceSplitRe.Split(text, -1) {
		if strings.Contains(strings.ToLower(s), "subcommand") {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// verbPromised reports whether a child named like verb (or verb-...) exists.
func verbPromised(verb string, children []string) bool {
	for _, c := range children {
		if c == verb || strings.HasPrefix(c, verb+"-") {
			return true
		}
	}
	return false
}

// unpromisedVerbs returns the helpVerbs found as whole words in sentence that
// no child of the command satisfies.
func unpromisedVerbs(sentence string, children []string) []string {
	known := map[string]bool{}
	for _, v := range helpVerbs {
		known[v] = true
	}
	seen := map[string]bool{}
	var bad []string
	for _, w := range helpWordRe.FindAllString(strings.ToLower(sentence), -1) {
		if known[w] && !seen[w] && !verbPromised(w, children) {
			seen[w] = true
			bad = append(bad, w)
		}
	}
	sort.Strings(bad)
	return bad
}

// parentHelpProblems walks cmd's tree and reports every Short/Long sentence
// about subcommands that names a verb no child provides.
func parentHelpProblems(cmd *cobra.Command) []string {
	var problems []string
	var children []string
	for _, c := range cmd.Commands() {
		if c.Name() == "help" || c.Name() == "completion" {
			continue
		}
		children = append(children, c.Name())
	}
	if len(children) > 0 {
		for field, text := range map[string]string{"Short": cmd.Short, "Long": cmd.Long} {
			for _, s := range subcommandSentences(text) {
				for _, v := range unpromisedVerbs(s, children) {
					problems = append(problems, cmd.CommandPath()+" "+field+
						": names the verb \""+v+"\" but its subcommands are ["+
						strings.Join(children, ", ")+"]: "+s)
				}
			}
		}
	}
	for _, c := range cmd.Commands() {
		problems = append(problems, parentHelpProblems(c)...)
	}
	sort.Strings(problems)
	return problems
}

// TestParentHelpNamesOnlySubcommands fails when a parent command's help
// sentence about its subcommands names a verb that is not one of them. The
// generated CLI reference publishes these sentences, and an agent reading
// them looks for `gaia clients list` or `gaia secrets add` (WR-09).
func TestParentHelpNamesOnlySubcommands(t *testing.T) {
	for _, p := range parentHelpProblems(rootCmd) {
		t.Error(p)
	}
}

// TestParentHelpRuleCatchesStaleVerbs pins the rule itself, so the check
// cannot pass by matching nothing.
func TestParentHelpRuleCatchesStaleVerbs(t *testing.T) {
	children := []string{"create-ca", "import", "export"}
	tests := []struct {
		name     string
		sentence string
		want     []string
	}{
		{"missing verb", "The command provides subcommands to add, import, and manage secrets.", []string{"add"}},
		{"prefix of a child", "The command provides subcommands to create certificates.", nil},
		{"exact child", "Use the import and export subcommands.", nil},
		{"two missing", "Subcommands list and delete things.", []string{"delete", "list"}},
		{"prose only", "The command provides subcommands to manage things.", nil},
		{"verb inside a longer word", "Subcommands that address issues.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unpromisedVerbs(tt.sentence, children)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("unpromisedVerbs(%q) = %v, want %v", tt.sentence, got, tt.want)
			}
		})
	}
	if got := subcommandSentences("No promise here. Uses subcommands to list.\n\nOther text."); len(got) != 1 {
		t.Errorf("subcommandSentences found %d sentences, want 1: %v", len(got), got)
	}
}
