package loop

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestF1ListsTheKeysOfWhereOneIs(t *testing.T) {
	m := newApp(t.Context(), newDemoClient())
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	f1 := tea.KeyMsg{Type: tea.KeyF1}
	letter := func(r string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(r)} }

	m.focus = channelsPane
	m.key(f1)

	if m.help == nil || m.help[0] != "Among the chats" || !strings.Contains(strings.Join(m.help, "\n"), "only chats with something unread") {
		t.Fatalf("among the chats: %q", m.help)
	}

	if view := m.View(); !strings.Contains(view, "Keys") || !strings.Contains(view, "refresh") {
		t.Error("the list is not on the screen")
	}

	// j scrolls it; any other key puts it away and is not acted on.
	m.key(letter("j"))

	if m.help == nil || m.helpIndex != 1 {
		t.Fatalf("j did not scroll: %d", m.helpIndex)
	}

	before := m.preferences.HideReadChannels
	m.key(letter("c"))

	if m.help != nil || m.preferences.HideReadChannels != before {
		t.Fatal("a key closed the list and was acted on as well")
	}

	m.focus = channelPane
	m.key(f1)

	if m.help[0] != "In a chat" || !strings.Contains(strings.Join(m.help, "\n"), "copy the text / the link to the post") {
		t.Errorf("in a chat: %q", m.help[:2])
	}

	m.help, m.composing = nil, true
	m.key(f1)

	if m.help == nil || m.help[0] != "Writing" || strings.Contains(strings.Join(m.help, "\n"), "Everywhere") {
		t.Errorf("writing: %q", m.help)
	}
}

// f among the chats is "only unread" for the part of the list the cursor is
// in, as it is for the whole list in Telega; d and c stay what they were.
func TestFShowsOnlyUnreadInThePartOfTheListUnderTheCursor(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	m := newApp(t.Context(), newDemoClient())
	m.channels = []channel{{ID: "dm", DisplayName: "Anna", Direct: true}, {ID: "dev", DisplayName: "dev"}}
	m.focus = channelsPane
	m.preferences.HideReadDirect, m.preferences.HideReadChannels = false, false

	f := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")}

	m.channelCursor = "dm"
	m.key(f)

	if !m.preferences.HideReadDirect || m.preferences.HideReadChannels {
		t.Errorf("on a direct chat: direct %v, channels %v", m.preferences.HideReadDirect, m.preferences.HideReadChannels)
	}

	m.channelCursor = "dev"
	m.key(f)
	m.key(f)
	m.key(f)

	if !m.preferences.HideReadDirect || !m.preferences.HideReadChannels {
		t.Errorf("on a channel: direct %v, channels %v", m.preferences.HideReadDirect, m.preferences.HideReadChannels)
	}
}
