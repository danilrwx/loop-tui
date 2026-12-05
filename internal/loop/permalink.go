package loop

import (
	"context"
	"encoding/base64"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// copyPermalink puts the address of a post on the clipboard: the one that
// opens it in any Loop client, whichever team and channel it is in.
func (m *app) copyPermalink(p post) {
	if p.ID == "" {
		return
	}

	link := m.api.baseURL + "/_redirect/pl/" + p.ID

	var out io.StringWriter = os.Stdout
	if m.inlineImages != nil {
		out = m.inlineImages
	}

	if err := copyText(m.ctx, out, link); err != nil {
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
