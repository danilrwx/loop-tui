package loop

import (
	"encoding/base64"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// written keeps what was sent to the terminal.
type written struct{ strings.Builder }

func TestYCopiesTheTextAndShiftYTheLink(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")

	m := newApp(t.Context(), newClient("https://chat.example.org", "fixture"))

	var out written
	if err := copyText(t.Context(), &out, "https://chat.example.org/_redirect/pl/abc"); err != nil {
		t.Fatal(err)
	}

	want := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("https://chat.example.org/_redirect/pl/abc")) + "\x07"
	if out.String() != want {
		t.Errorf("the terminal was sent %q", out.String())
	}

	// No post under the cursor: nothing is copied and nothing is said.
	m.copyPermalink(post{})

	if m.status != "" {
		t.Errorf("status %q", m.status)
	}

	m.copyPermalink(post{ID: "abc"})

	if m.status != "Copied the link to the post" {
		t.Errorf("status %q", m.status)
	}

	// The keys, in a channel: y is the text, as in Telega, and Y the link.
	m.timeline.posts = []post{{ID: "xyz", Text: "hello"}}
	m.active, m.focus = "channel", channelPane

	for key, want := range map[string]string{"y": "Copied message text", "Y": "Copied the link to the post"} {
		m.status = ""

		m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})

		if m.status != want {
			t.Errorf("%s: status %q", key, m.status)
		}
	}

	// A post that is only a picture has no text to give.
	m.copyPostText(post{ID: "pic"})

	if m.status != "No text to copy" {
		t.Errorf("status %q", m.status)
	}
}
