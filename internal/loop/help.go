package loop

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/danilrwx/telega/tui"
)

// helpKey is a key of one place: what is pressed and what it does. The places
// share their last rows, so that a key means one thing wherever it is, here
// and in Telega.
type helpKey struct{ keys, does string }

var (
	helpEverywhere = []helpKey{
		{"F1", "this list"},
		{"Ctrl+N  Ctrl+P", "the next and the previous chat"},
		{"/  Ctrl+K", "find a channel or a person"},
		{"?  Ctrl+F", "search this chat / all chats"},
		{"S", "settings"},
		{"Tab", "the next pane"},
		{"Esc  h", "back"},
		{"Ctrl+C", "once: back; twice in a row: quit"},
	}

	helpChatList = []helpKey{
		{"j  k", "move"},
		{"l  Enter", "open the chat"},
		{"f", "only chats with something unread, in this part of the list"},
		{"d  c", "the same for direct messages / for channels"},
		{"n", "the next unread thread"},
		{"N", "notify of every message of this chat, or stop"},
		{"R", "refresh"},
		{"q", "quit, or put Loop away where it is kept running"},
	}

	helpChat = []helpKey{
		{"j  k", "a line of a long post, or the post below and above"},
		{"J  K", "the post below and above at once"},
		{"Ctrl+U  Ctrl+D", "half a page"},
		{"i", "write here"},
		{"r", "reply in the thread"},
		{"t  Enter", "open the thread"},
		{"w  W", "follow the thread, or stop"},
		{"y  Y", "copy the text / the link to the post"},
		{"o  O", "open the picture / the links and attachments"},
		{"v", "the post on the whole screen"},
		{"V", "the attachments of what is loaded"},
		{"z  Z", "react / who reacted"},
		{"D", "delete your post"},
		{"x", "unfold or fold the long cells of a table"},
		{"a", "attach a file"},
		{"m  R", "mark as read / refresh"},
		{"n", "the next unread thread"},
		{"u", "the unread threads"},
		{"f", "in Discussions and Mentions: what is listed"},
		{"F", "this pane on the whole screen"},
	}

	helpComposer = []helpKey{
		{"Enter", "send"},
		{"Ctrl+J", "a new line"},
		{"Esc", "leave, and keep the draft"},
		{"Ctrl+X", "write in your editor"},
		{"Ctrl+V", "paste text or a picture"},
		{"Alt+A", "attach a file"},
		{"Ctrl+O", "what is attached to the draft"},
		{"@name  Tab", "find a colleague and put the name in"},
	}
)

// helpRows is the list for where one is now: writing, in a chat or a thread,
// or among the chats.
func (m *app) helpRows() []string {
	title, keys := "Among the chats", helpChatList

	switch {
	case m.composing:
		title, keys = "Writing", helpComposer
	case m.focus == threadPane:
		title, keys = "In a thread", helpChat
	case m.focus == channelPane:
		title, keys = "In a chat", helpChat
	}

	rows := []string{title}
	rows = append(rows, formatHelp(keys)...)

	if !m.composing {
		rows = append(rows, "", "Everywhere")
		rows = append(rows, formatHelp(helpEverywhere)...)
	}

	return rows
}

func formatHelp(keys []helpKey) []string {
	rows := make([]string, len(keys))
	for i, k := range keys {
		rows[i] = fmt.Sprintf("  %-16s %s", k.keys, k.does)
	}

	return rows
}

// helpKeyPressed scrolls the list with the keys that scroll, and puts it away
// with any other.
func (m *app) helpKeyPressed(key tea.KeyMsg) {
	switch commandKeyName(key) {
	case "j", "down":
		m.helpIndex = min(len(m.help)-1, m.helpIndex+1)
	case "k", "up":
		m.helpIndex = max(0, m.helpIndex-1)
	case "pgdown", "ctrl+d":
		m.helpIndex = min(len(m.help)-1, m.helpIndex+8)
	case "pgup", "ctrl+u":
		m.helpIndex = max(0, m.helpIndex-8)
	default:
		m.help = nil
	}
}

func (m *app) renderHelp(width, height int, row func(string, bool, bool, bool)) {
	tui.ListDialog("Keys", m.help, m.helpIndex, width, height, "", "jk scroll  any other key closes", row)
}

// toggleUnreadOnly shows only the chats with something unread, or all of them,
// in the part of the list the cursor is in: direct messages or channels.
func (m *app) toggleUnreadOnly() {
	if m.channelByID(m.channelCursor).Direct {
		m.preferences.HideReadDirect = !m.preferences.HideReadDirect
	} else {
		m.preferences.HideReadChannels = !m.preferences.HideReadChannels
	}

	m.savePreferences()
}
