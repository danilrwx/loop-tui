package loop

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestQuitCommandIsRunInPlaceOfQuitting(t *testing.T) {
	t.Setenv("TUI_QUIT_COMMAND", "")

	if putAway() {
		t.Fatal("put away with no command to do it")
	}

	mark := filepath.Join(t.TempDir(), "ran")
	t.Setenv("TUI_QUIT_COMMAND", "touch '"+mark+"'")

	if !putAway() {
		t.Fatal("the command was not taken")
	}

	for range 100 {
		if _, err := os.Stat(mark); err == nil {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatal("the command did not run")
}

func TestCtrlCOnceIsAStepBackAndTwiceQuits(t *testing.T) {
	t.Setenv("TUI_QUIT_COMMAND", "")

	m := newApp(t.Context(), newDemoClient())
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}

	// At the very top Esc quits; one Ctrl+C does not.
	if cmd := m.key(ctrlC); cmd != nil || m.status != "Ctrl+C again to quit" {
		t.Fatalf("one Ctrl+C quit, or said nothing: %q", m.status)
	}

	// Another key in between, and it is one Ctrl+C again.
	m.key(tea.KeyMsg{Type: tea.KeyDown})

	if cmd := m.key(ctrlC); cmd != nil {
		t.Fatal("two Ctrl+C with a key between them quit")
	}

	cmd := m.key(ctrlC)
	if cmd == nil {
		t.Fatal("two Ctrl+C in a row did not quit")
	}

	if _, quit := cmd().(tea.QuitMsg); !quit {
		t.Fatal("two Ctrl+C in a row did something else")
	}

	// Too late is once again.
	m.quitAsked = time.Now().Add(-3 * time.Second)

	if cmd := m.key(ctrlC); cmd != nil {
		t.Fatal("a Ctrl+C long after the first quit")
	}
}
