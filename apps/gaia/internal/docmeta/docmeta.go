// Package docmeta holds the annotation keys that the cmd package and the docs
// generator (internal/docgen) share. It is a leaf package on purpose: cmd
// marks its dev-only surfaces with these keys and must never import the
// generator, while the generator reads the same keys to decide what to flag.
package docmeta

// AnnotationDevOnly marks a Cobra command, or a flag through
// pflag's SetAnnotation, as local-development-only. The value is "true". The
// docs generator renders the local-development marker on the page of every
// command that carries it or has a flag that does.
const AnnotationDevOnly = "gaia.docs/dev-only"
