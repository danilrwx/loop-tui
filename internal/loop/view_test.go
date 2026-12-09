package loop

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestKeycapReactionsKeepTheThreadAligned(t *testing.T) {
	const (
		reactions = "↳ 4️⃣ 2  2️⃣ 2"
		draft     = "@fixture"
	)

	left := pane([]string{reactions}, 16)
	right := pane([]string{draft}, 10)
	got := ansi.Strip(joinPanes([]string{left, right}, 1))
	want := reactions + strings.Repeat(" ", 4) + "│" + draft + strings.Repeat(" ", 2)

	if got != want {
		t.Fatalf("conversation row = %q, want %q", got, want)
	}
}
