package loop

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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
