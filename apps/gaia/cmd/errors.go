package cmd

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
)

// Error codes for categorized error handling
const (
	ErrCodeUnknown         = "UNKNOWN"
	ErrCodeConfigLoad      = "CONFIG_LOAD"
	ErrCodeConfigParse     = "CONFIG_PARSE"
	ErrCodeDatabaseInit    = "DB_INIT"
	ErrCodeDatabaseOpen    = "DB_OPEN"
	ErrCodeDatabaseLocked  = "DB_LOCKED"
	ErrCodeCertNotFound    = "CERT_NOT_FOUND"
	ErrCodeCertGenerate    = "CERT_GENERATE"
	ErrCodeCertExpired     = "CERT_EXPIRED"
	ErrCodeCAExists        = "CA_EXISTS"
	ErrCodeCertInvalid     = "CERT_INVALID"
	ErrCodeDaemonConnect   = "DAEMON_CONNECT"
	ErrCodeDaemonOffline   = "DAEMON_OFFLINE"
	ErrCodeDaemonLocked    = "DAEMON_LOCKED"
	ErrCodeAuthFailed      = "AUTH_FAILED"
	ErrCodePermission      = "PERMISSION"
	ErrCodeDirectoryCreate = "DIR_CREATE"
	ErrCodeSecretNotFound  = "SECRET_NOT_FOUND"
	ErrCodeClientNotFound  = "CLIENT_NOT_FOUND"
	ErrCodePassphrase      = "PASSPHRASE"
	ErrCodeNetwork         = "NETWORK"
	ErrCodeTimeout         = "TIMEOUT"
)

// GaiaError is an enhanced error type with actionable hints
type GaiaError struct {
	Code    string
	Message string
	Cause   error
	Hints   []string
	DocsURL string
}

// NewGaiaError creates a new GaiaError
func NewGaiaError(code, message string, cause error) *GaiaError {
	return &GaiaError{
		Code:    code,
		Message: message,
		Cause:   cause,
		Hints:   []string{},
	}
}

// WithHint adds a hint to the error
func (e *GaiaError) WithHint(hint string) *GaiaError {
	e.Hints = append(e.Hints, hint)
	return e
}

// WithDocs adds a documentation URL
func (e *GaiaError) WithDocs(url string) *GaiaError {
	e.DocsURL = url
	return e
}

// withRowHints adds the fix of a row of the error table as hints (D-13). A row
// that cannot be read adds none, so the message still prints.
func (e *GaiaError) withRowHints(id string, values map[string]string) *GaiaError {
	hints, err := rowHints(id, values)
	if err != nil {
		return e
	}
	e.Hints = append(e.Hints, hints...)
	return e
}

// Error implements the error interface
func (e *GaiaError) Error() string {
	return terminalText(e.Message)
}

// Unwrap returns the underlying error
func (e *GaiaError) Unwrap() error {
	return e.Cause
}

// terminalText shows each character of s that a terminal would act on as its
// escape. The text of an error comes from files and the network too. Line breaks
// and tabs stay.
func terminalText(s string) string {
	var b strings.Builder
	for _, r := range strings.ReplaceAll(s, "\r\n", "\n") {
		if r == '\n' || r == '\t' {
			b.WriteRune(r)
			continue
		}
		b.WriteString(errorcatalog.Printable(string(r)))
	}
	return b.String()
}

// Styles for error display
var (
	errTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#EF4444"))

	errCodeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280")).
			Italic(true)

	errMessageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F87171"))

	errHintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#60A5FA"))

	errCauseStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF")).
			Italic(true)

	errDocsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#34D399")).
			Underline(true)

	errBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#EF4444")).
			Padding(1, 2).
			MarginTop(1)
)

// FormatError formats a GaiaError for display
func FormatError(err error) string {
	gaiaErr, ok := err.(*GaiaError)
	if !ok {
		// Another error is shown with its own text and nothing added.
		gaiaErr = &GaiaError{Message: err.Error()}
	}

	var sb strings.Builder

	// Error title and code
	sb.WriteString(errTitleStyle.Render("❌ Error"))
	if gaiaErr.Code != "" && gaiaErr.Code != ErrCodeUnknown {
		sb.WriteString(" ")
		sb.WriteString(errCodeStyle.Render(fmt.Sprintf("[%s]", gaiaErr.Code)))
	}
	sb.WriteString("\n\n")

	// Main message
	sb.WriteString(errMessageStyle.Render(terminalText(gaiaErr.Message)))
	sb.WriteString("\n")

	// Original cause (if different from message)
	if gaiaErr.Cause != nil && gaiaErr.Cause.Error() != gaiaErr.Message {
		sb.WriteString("\n")
		sb.WriteString(errCauseStyle.Render("Cause: " + terminalText(gaiaErr.Cause.Error())))
		sb.WriteString("\n")
	}

	// Hints
	if len(gaiaErr.Hints) > 0 {
		sb.WriteString("\n")
		sb.WriteString(errHintStyle.Render("💡 To fix this:\n"))
		for i, hint := range gaiaErr.Hints {
			fmt.Fprintf(&sb, "   %d. %s\n", i+1, terminalText(hint))
		}
	}

	// Documentation link
	if gaiaErr.DocsURL != "" {
		sb.WriteString("\n")
		sb.WriteString(errDocsStyle.Render("📚 See: " + terminalText(gaiaErr.DocsURL)))
		sb.WriteString("\n")
	}

	return errBoxStyle.Render(sb.String())
}

// PrintError prints a formatted error to stdout
func PrintError(err error) {
	fmt.Println(FormatError(err))
}

// wrapSetupError creates an error for the setup wizard. A step that names its
// own fix keeps it, and its cause: only the message of a wrapped error prints,
// so both are carried up.
func wrapSetupError(step string, err error) error {
	wrapped := NewGaiaError(
		ErrCodeUnknown,
		fmt.Sprintf("Setup failed during %s", step),
		err,
	)
	var inner *GaiaError
	if !errors.As(err, &inner) || len(inner.Hints) == 0 {
		return wrapped.withRowHints("cli-setup-failed", nil)
	}
	if inner.Cause != nil {
		wrapped.Cause = fmt.Errorf("%w: %w", err, inner.Cause)
	}
	wrapped.Hints = slices.Clone(inner.Hints)
	return wrapped
}

// rowHints reads the fix of a row of the error table. A test replaces it.
var rowHints = errorcatalog.Hints

// Common error constructors for use throughout the codebase

// ErrDaemonOffline creates a daemon offline error
func ErrDaemonOffline() *GaiaError {
	return NewGaiaError(
		ErrCodeDaemonOffline,
		"Cannot connect to Gaia daemon - it appears to be offline",
		nil,
	).withRowHints("cli-daemon-offline", nil)
}

// ErrDaemonLocked creates a daemon locked error
func ErrDaemonLocked() *GaiaError {
	return NewGaiaError(
		ErrCodeDaemonLocked,
		"Gaia daemon is locked - secrets are not accessible",
		nil,
	).withRowHints("cli-daemon-locked", nil)
}
