package loop

import (
	"cmp"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type permalinkResult struct {
	channelID, rootID, readerID string
	focus                       focus
	messageLocation
}

func permalinkPostID(base, target *url.URL) string {
	if base == nil || target == nil || (base.Scheme != "https" && base.Scheme != "http") ||
		target.User != nil || target.Scheme != base.Scheme ||
		!strings.EqualFold(target.Hostname(), base.Hostname()) || target.Hostname() == "" {
		return ""
	}

	port := "443"
	if base.Scheme == "http" {
		port = "80"
	}

	if cmp.Or(base.Port(), port) != cmp.Or(target.Port(), port) {
		return ""
	}

	path, ok := strings.CutPrefix(target.Path, strings.TrimRight(base.Path, "/")+"/")
	if !ok {
		return ""
	}

	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] != "pl" {
		return ""
	}

	id := parts[2]
	for _, c := range id {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
			return ""
		}
	}

	return id
}

func (m *app) openPermalink(id string) tea.Cmd {
	origin := permalinkResult{channelID: m.active, rootID: m.root, readerID: m.reader.ID, focus: m.focus}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 12*time.Second)
		defer cancel()

		var p post

		result := origin

		result.err = m.api.request(ctx, http.MethodGet, "/posts/"+url.PathEscape(id)+"?include_file_metadata=true", nil, &p)
		if result.err == nil && p.ID == id && p.ChannelID != "" && p.DeletedAt == 0 {
			result.messageLocation = m.api.locateMessage(ctx, p, channel{})
		}

		return result
	}
}

func (m *app) receivePermalink(result permalinkResult) tea.Cmd {
	m.resourceOpening = false
	if m.status == "Opening…" {
		m.status = ""
	}

	if m.active != result.channelID || m.root != result.rootID || m.reader.ID != result.readerID ||
		m.focus != result.focus || m.composing || len(m.dialogPopup().Lines) > 0 {
		return nil
	}

	m.status = result.openError()
	if m.status != "" {
		return nil
	}

	return m.openMessageLocation(result.messageLocation)
}

// copyPostText puts the text of a post on the clipboard, as it was written.
func (m *app) copyPostText(p post) {
	if p.ID == "" {
		return
	}

	if strings.TrimSpace(p.Text) == "" {
		m.status = "No text to copy"

		return
	}

	if err := copyText(m.ctx, m.clipboardOut(), p.Text); err != nil {
		m.status = "Copy: " + err.Error()

		return
	}

	m.status = "Copied message text"
}

// clipboardOut is where the terminal is asked for the clipboard.
func (m *app) clipboardOut() io.StringWriter {
	if m.inlineImages != nil {
		return m.inlineImages
	}

	return os.Stdout
}

// copyPermalink puts the address of a post on the clipboard: the one that
// opens it in any Loop client, whichever team and channel it is in.
func (m *app) copyPermalink(p post) {
	if p.ID == "" {
		return
	}

	link := m.api.baseURL + "/_redirect/pl/" + p.ID

	if err := copyText(m.ctx, m.clipboardOut(), link); err != nil {
		m.status = "Copy: " + err.Error()

		return
	}

	m.status = "Copied the link to the post"
}

// copyText puts text on the clipboard: with the tool of the display there is,
// or else by asking the terminal (OSC 52), which over SSH is the only way home.
func copyText(ctx context.Context, out io.StringWriter, text string) error {
	for _, tool := range []struct {
		display, name string
		args          []string
	}{
		{"WAYLAND_DISPLAY", "wl-copy", []string{"--type", "text/plain;charset=utf-8"}},
		{"DISPLAY", "xclip", []string{"-in", "-selection", "clipboard"}},
	} {
		if os.Getenv(tool.display) == "" {
			continue
		}

		deadline, cancel := context.WithTimeout(ctx, time.Second)
		cmd := exec.CommandContext(deadline, tool.name, tool.args...)
		cmd.Stdin = strings.NewReader(text)
		err := cmd.Run()

		cancel()

		if err == nil {
			return nil
		}
	}

	_, err := out.WriteString("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07")

	return err
}
