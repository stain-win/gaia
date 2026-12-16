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
			{setupCmd, "unsafe"},
			{rotatePasswordCmd, "unsafe"},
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
