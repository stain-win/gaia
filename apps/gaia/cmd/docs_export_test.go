package cmd

import (
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
)

// devOnlyFlagNames are flag names that are dev-only wherever they appear.
var devOnlyFlagNames = map[string]bool{"unsafe": true, "ephemeral": true}

// hasDevOnlyAnnotation reports whether a flag carries the dev-only
// annotation with the value "true".
func hasDevOnlyAnnotation(f *pflag.Flag) bool {
	v := f.Annotations[docmeta.AnnotationDevOnly]
	return len(v) == 1 && v[0] == "true"
}

// devOnlyViolations walks the tree under root and returns one line for every
// dev-only surface that lacks the dev-only annotation: any flag named
// unsafe or ephemeral on any command, the dir flag on start, and the dev
// command itself. The result is sorted so a failure message is stable.
func devOnlyViolations(root *cobra.Command) []string {
	var out []string
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Name() == "dev" && c.Parent() == root && c.Annotations[docmeta.AnnotationDevOnly] != "true" {
			out = append(out, c.CommandPath()+" (command)")
		}
		seen := map[string]bool{}
		check := func(f *pflag.Flag) {
			if seen[f.Name] {
				return
			}
			seen[f.Name] = true
			devOnly := devOnlyFlagNames[f.Name] || (f.Name == "dir" && c.Name() == "start")
			if devOnly && !hasDevOnlyAnnotation(f) {
				out = append(out, c.CommandPath()+" --"+f.Name)
			}
		}
		c.Flags().VisitAll(check)
		c.PersistentFlags().VisitAll(check)
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(root)
	sort.Strings(out)
	return out
}

// TestDevOnlyAnnotations fails when a dev-only surface is not marked at its
// definition, so the generated reference cannot present dev mode as
// production guidance (T-02-10).
func TestDevOnlyAnnotations(t *testing.T) {
	t.Run("live tree has no unannotated dev-only surface", func(t *testing.T) {
		if got := devOnlyViolations(RootCommand()); len(got) > 0 {
			t.Errorf("dev-only surfaces without %q:\n  %s", docmeta.AnnotationDevOnly, strings.Join(got, "\n  "))
		}
	})

	t.Run("live tree marks every expected surface", func(t *testing.T) {
		wantFlags := []struct {
			cmd  *cobra.Command
			flag string
		}{
			{startCmd, "unsafe"},
			{startCmd, "ephemeral"},
			{startCmd, "dir"},
			{initCmd, "unsafe"},
			{initCmd, "dir"},
			{setupCmd, "unsafe"},
			{setupCmd, "dir"},
			{rotatePasswordCmd, "unsafe"},
			{rotatePasswordCmd, "dir"},
		}
		for _, w := range wantFlags {
			f := w.cmd.Flags().Lookup(w.flag)
			if f == nil {
				t.Errorf("%s has no --%s flag", w.cmd.CommandPath(), w.flag)
				continue
			}
			if !hasDevOnlyAnnotation(f) {
				t.Errorf("%s --%s lacks %q=true", w.cmd.CommandPath(), w.flag, docmeta.AnnotationDevOnly)
			}
		}
		if devCmd.Annotations[docmeta.AnnotationDevOnly] != "true" {
			t.Errorf("devCmd lacks %q=true", docmeta.AnnotationDevOnly)
		}
	})

	tests := []struct {
		name  string
		build func() *cobra.Command
		want  []string
	}{
		{
			name: "unannotated unsafe flag is reported",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				c := &cobra.Command{Use: "thing"}
				c.Flags().Bool("unsafe", false, "x")
				root.AddCommand(c)
				return root
			},
			want: []string{"gaia thing --unsafe"},
		},
		{
			name: "unannotated ephemeral flag is reported",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				c := &cobra.Command{Use: "thing"}
				c.Flags().Bool("ephemeral", false, "x")
				root.AddCommand(c)
				return root
			},
			want: []string{"gaia thing --ephemeral"},
		},
		{
			name: "annotated unsafe flag passes",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				c := &cobra.Command{Use: "thing"}
				c.Flags().Bool("unsafe", false, "x")
				if err := c.Flags().SetAnnotation("unsafe", docmeta.AnnotationDevOnly, []string{"true"}); err != nil {
					panic(err)
				}
				root.AddCommand(c)
				return root
			},
			want: nil,
		},
		{
			name: "annotation with the wrong value is reported",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				c := &cobra.Command{Use: "thing"}
				c.Flags().Bool("unsafe", false, "x")
				if err := c.Flags().SetAnnotation("unsafe", docmeta.AnnotationDevOnly, []string{"false"}); err != nil {
					panic(err)
				}
				root.AddCommand(c)
				return root
			},
			want: []string{"gaia thing --unsafe"},
		},
		{
			name: "dir flag is dev-only on start only",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				start := &cobra.Command{Use: "start"}
				start.Flags().String("dir", "", "x")
				other := &cobra.Command{Use: "other"}
				other.Flags().String("dir", "", "x")
				root.AddCommand(start, other)
				return root
			},
			want: []string{"gaia start --dir"},
		},
		{
			name: "unannotated dev command is reported",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				root.AddCommand(&cobra.Command{Use: "dev"})
				return root
			},
			want: []string{"gaia dev (command)"},
		},
		{
			name: "annotated dev command passes",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				root.AddCommand(&cobra.Command{Use: "dev", Annotations: map[string]string{docmeta.AnnotationDevOnly: "true"}})
				return root
			},
			want: nil,
		},
		{
			name: "persistent unsafe flag on a nested command is reported",
			build: func() *cobra.Command {
				root := &cobra.Command{Use: "gaia"}
				group := &cobra.Command{Use: "group"}
				leaf := &cobra.Command{Use: "leaf"}
				leaf.PersistentFlags().Bool("unsafe", false, "x")
				group.AddCommand(leaf)
				root.AddCommand(group)
				return root
			},
			want: []string{"gaia group leaf --unsafe"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := devOnlyViolations(tt.build())
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("devOnlyViolations = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestHelpTextFlagMentions fails when any Short, Long or flag usage text in the
// live tree mentions a --flag that no command defines (T-02-12), so the
// published reference cannot cite a flag the binary lacks. Mentions are found
// only through docmeta.FlagMentions, the same function the docs generator
// uses, so the two checks apply one rule.
func TestHelpTextFlagMentions(t *testing.T) {
	root := RootCommand()

	// known holds the long name of every flag defined anywhere in the tree,
	// plus Cobra's own help flag.
	known := map[string]bool{"help": true}
	var collect func(c *cobra.Command)
	collect = func(c *cobra.Command) {
		add := func(f *pflag.Flag) { known[f.Name] = true }
		c.Flags().VisitAll(add)
		c.PersistentFlags().VisitAll(add)
		for _, child := range c.Commands() {
			collect(child)
		}
	}
	collect(root)

	// unknownMentions returns one line per mention of a flag not in known, for
	// the text in the named field of the command at path.
	unknownMentions := func(path, field, text string) []string {
		var out []string
		for _, name := range docmeta.FlagMentions(text) {
			if !known[name] {
				out = append(out, path+" "+field+": --"+name)
			}
		}
		return out
	}
	var scan func(c *cobra.Command) []string
	scan = func(c *cobra.Command) []string {
		path := c.CommandPath()
		out := unknownMentions(path, "Short", c.Short)
		out = append(out, unknownMentions(path, "Long", c.Long)...)
		visit := func(f *pflag.Flag) {
			out = append(out, unknownMentions(path, "flag --"+f.Name+" usage", f.Usage)...)
		}
		c.Flags().VisitAll(visit)
		c.PersistentFlags().VisitAll(visit)
		for _, child := range c.Commands() {
			out = append(out, scan(child)...)
		}
		return out
	}

	t.Run("live tree cites only flags that exist", func(t *testing.T) {
		got := scan(root)
		sort.Strings(got)
		if len(got) > 0 {
			t.Errorf("help text mentions flags no command defines:\n  %s", strings.Join(got, "\n  "))
		}
	})

	t.Run("the scanner reports an invented flag", func(t *testing.T) {
		got := unknownMentions("gaia thing", "Long", "run gaia thing --not-a-real-flag now")
		want := []string{"gaia thing Long: --not-a-real-flag"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("unknownMentions = %q, want %q", got, want)
		}
	})

	t.Run("the exec child-program example still passes", func(t *testing.T) {
		if !strings.Contains(execCmd.Long, "gaia exec -n production -- ./my-binary --flag value") {
			t.Fatal("execCmd.Long lost its child-program example; the separator rule is what exempts it")
		}
		if got := unknownMentions("gaia exec", "Long", execCmd.Long); len(got) > 0 {
			t.Errorf("exec help flagged: %q", got)
		}
	})
}
