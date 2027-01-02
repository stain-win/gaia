package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// pemLike holds everything a one-line field would change.
const pemLike = "-----BEGIN KEY-----\nab\tcd\n\n  indented \n-----END KEY-----\n"

type savedRecord struct{ client, namespace, key, value string }

// editorWith opens the record list on one secret and records what it saves.
func editorWith(t *testing.T, value string) (*model, *[]savedRecord) {
	t.Helper()
	m := newTestModel(t, 100, 40)
	m.activeScreen = listRecords
	saved := &[]savedRecord{}
	m.inspector.saveRecord = func(client, namespace, key, value string) tea.Cmd {
		*saved = append(*saved, savedRecord{client, namespace, key, value})
		return nil
	}
	m.inspector.loading = false
	m.inspector.allSecrets = []secretItem{{client: "svc", namespace: "prod", id: "tls-key", value: value}}
	m.inspector.refreshSecretItems()
	return m, saved
}

// deliver passes on msgs and everything that follows from them.
func deliver(m *model, msgs ...tea.Msg) {
	for len(msgs) > 0 {
		next, cmd := m.Update(msgs[0])
		*m = *next.(*model)
		msgs = append(cmdMsgs(cmd), msgs[1:]...)
	}
}

func paste(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s), Paste: true} }

func TestRecordEditor_UnchangedValueIsNotSaved(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"plain", pemLike, "nul\x00 esc\x1b cr\r\n"} {
		m, saved := editorWith(t, value)
		deliver(m, keyEnter)
		if !m.inspector.editing {
			t.Fatalf("%q: the editor did not open", value)
		}
		deliver(m, keyEnter)
		if m.inspector.editing {
			t.Fatalf("%q: the editor did not close", value)
		}
		if len(*saved) != 0 {
			t.Errorf("%q: saved without a change: %+v", value, *saved)
		}
		if got := m.inspector.allSecrets[0].value; got != value {
			t.Errorf("shown value changed to %q", got)
		}
	}
}

func TestRecordEditor_KeepsTheRestOfTheValue(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"plain", pemLike, "nul\x00 esc\x1b cr\r\n"} {
		m, saved := editorWith(t, value)
		deliver(m, keyEnter, runeKey("X"), keyEnter)
		want := savedRecord{"svc", "prod", "tls-key", value + "X"}
		if len(*saved) != 1 || (*saved)[0] != want {
			t.Errorf("saved %+v, want %+v", *saved, want)
		}
	}
}

// A value that the field cannot hold exactly is not opened at all.
func TestRecordEditor_RefusesWhatItCannotHold(t *testing.T) {
	t.Parallel()
	for name, value := range map[string]string{
		"a sign the editor uses itself": "a␉b",
		"a control character of C1":     "a\u0085b",
		"more lines than the field has": strings.Repeat("x\n", 20000),
	} {
		t.Run(name, func(t *testing.T) {
			m, saved := editorWith(t, value)
			deliver(m, keyEnter)
			if m.inspector.editing || len(*saved) != 0 {
				t.Fatalf("editing=%v saved=%v", m.inspector.editing, *saved)
			}
			if m.statusMessageType != msgWarning || !strings.Contains(m.statusMessage, "gaia secrets import") {
				t.Errorf("message = %q", m.statusMessage)
			}
		})
	}
}

// What the daemon answers has to reach the message bar: a refused change is
// taken back in the list, and the user must know.
func TestRecordList_ShowsWhatHappened(t *testing.T) {
	m, _ := editorWith(t, "v")
	m.Update(recordAddedMsg{err: errors.New("disk full")})
	if m.statusMessageType != msgError || !strings.Contains(m.statusMessage, "disk full") {
		t.Errorf("after a failed save: %q", m.statusMessage)
	}
	m.Update(recordAddedMsg{})
	if m.statusMessageType != msgSuccess {
		t.Errorf("after a save: %q", m.statusMessage)
	}
	m.Update(recordDeletedMsg{id: "tls-key", err: errors.New("disk full")})
	if m.statusMessageType != msgError || !strings.Contains(m.statusMessage, "disk full") {
		t.Errorf("after a failed delete: %q", m.statusMessage)
	}
}

// A stored value must not act on the terminal.
func TestRecordDetail_ShowsControlCharactersAsSigns(t *testing.T) {
	m, _ := editorWith(t, "a\x1b]0;title\x07b\x00c\u009bd\rE")
	content := m.inspector.viewport.View()
	for _, c := range []string{"\x1b]", "\x07", "\x00", "\u009b", "\r"} {
		if strings.Contains(content, c) {
			t.Errorf("the value reaches the terminal with %q in it", c)
		}
	}
	if !strings.Contains(content, "a␛]0;title␇b␀c") {
		t.Errorf("signs missing: %q", content)
	}
}

func TestAddRecord_KeepsThePastedValue(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ pasted, want string }{
		"several lines":                        {pemLike, pemLike},
		"line ends as terminals send them":     {strings.ReplaceAll(pemLike, "\n", "\r"), pemLike},
		"spaces around it":                     {"  a b ", "  a b "},
		"one line without its last line break": {"hunter2\r", "hunter2"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := newTestModel(t, 100, 40)
			m.activeScreen = dataManagement
			deliver(m, clientsLoadedMsg{clients: []*pb.Client{{Name: "svc"}}})
			var got *AddRecordMsg
			for _, msg := range []tea.Msg{keyEnter, runeKey("prod"), keyEnter, runeKey("tls-key"), keyEnter, paste(tc.pasted), keyEnter} {
				queue := []tea.Msg{msg}
				for len(queue) > 0 {
					if r, ok := queue[0].(AddRecordMsg); ok {
						got = &r
						break
					}
					next, cmd := m.Update(queue[0])
					m = next.(*model)
					queue = append(cmdMsgs(cmd), queue[1:]...)
				}
			}
			if got == nil {
				t.Fatal("the form was not submitted")
			}
			if want := (AddRecordMsg{"svc", "prod", "tls-key", tc.want}); *got != want {
				t.Errorf("got %+q, want %+q", *got, want)
			}
		})
	}
}

// What the field would change must not get into it: the value would be stored
// wrong without a word.
func TestValueField_RefusesAPasteItWouldChange(t *testing.T) {
	t.Parallel()
	for name, pasted := range map[string]string{
		"a sign that stands for a tab": "a\u2409b",
		"a control beyond ASCII":       "a\u0085b",
		"a replacement character":      "a\ufffdb",
		"more lines than fit":          strings.Repeat("a\n", 10_006),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := newTestModel(t, 100, 40)
			m.activeScreen = dataManagement
			deliver(m, clientsLoadedMsg{clients: []*pb.Client{{Name: "svc"}}})
			deliver(m, keyEnter, runeKey("prod"), keyEnter, runeKey("tls-key"), keyEnter, runeKey("x"), paste(pasted))
			if got := m.addRecordFormModel.form.GetFocusedField().GetValue(); got != "x" {
				t.Errorf("the field holds %.40q", got)
			}
			if m.statusMessageType != msgWarning || !strings.Contains(m.statusMessage, "gaia secrets import") {
				t.Errorf("message = %q", m.statusMessage)
			}
		})
	}
}
