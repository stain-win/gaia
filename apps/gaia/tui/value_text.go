package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

// A secret's value may hold characters that a text field drops or replaces and
// that a terminal acts on. On screen each ASCII control character but the line
// break is therefore drawn as its sign from the Unicode block Control Pictures
// (a tab is ␉), and turned back when the value is saved.
const (
	controlSigns = '\u2400' // the sign of U+0000; the others follow in order
	deleteChar   = '\u007f'
	deleteSign   = '\u2421'
)

// showValue replaces the control characters of a value by their signs.
func showValue(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r < ' ':
			return controlSigns + r
		case r == deleteChar:
			return deleteSign
		}
		return r
	}, value)
}

// readValue is the reverse of showValue.
func readValue(shown string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= controlSigns && r < controlSigns+' ':
			return r - controlSigns
		case r == deleteSign:
			return deleteChar
		}
		return r
	}, shown)
}

// displayValue is showValue for text that is only looked at: the control
// characters beyond ASCII, which a terminal may act on as well, show as �.
func displayValue(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '\u0080' && r <= '\u009f' {
			return '\ufffd'
		}
		return r
	}, showValue(value))
}

// canEditValue reports whether a value comes out of the field exactly as it
// went in.
func canEditValue(value string) bool {
	field := textarea.New()
	field.SetValue(showValue(value))
	return readValue(field.Value()) == value
}

// newValueField is the field for a secret's value. Enter submits it, as in a
// one-line field. The external editor of the field is off, because it would
// write the value to a temporary file.
func newValueField(value *string) *huh.Text {
	return huh.NewText().
		Key("value").
		Lines(5).
		ExternalEditor(false).
		Value(value)
}

// pasteRefusedMsg says that the value field did not take a paste.
type pasteRefusedMsg struct{}

// forValueField prepares a message for a form whose focused field may be the
// value. Pasted line ends arrive as carriage returns from most terminals. The
// last line break of a single line is dropped: it comes along when a password
// is copied as a whole line. A paste that the field would change becomes a
// pasteRefusedMsg.
func forValueField(form *huh.Form, msg tea.Msg) tea.Msg {
	key, ok := msg.(tea.KeyMsg)
	if !ok || !key.Paste {
		return msg
	}
	field := form.GetFocusedField()
	if field == nil || field.GetKey() != "value" {
		return msg
	}
	text := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(key.Runes))
	if strings.Count(text, "\n") == 1 {
		text = strings.TrimSuffix(text, "\n")
	}
	// Together with what is there, because the field limits the number of lines.
	shown, _ := field.GetValue().(string)
	if !canEditValue(readValue(shown) + text) {
		return pasteRefusedMsg{}
	}
	key.Runes = []rune(showValue(text))
	return key
}
