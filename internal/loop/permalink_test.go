package loop

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestPostPermalinkResources(t *testing.T) {
	const base = "https://loop.example.org"

	for _, tt := range []struct {
		target, id string
	}{
		{base + "/_redirect/pl/post123", "post123"},
		{base + "/team/pl/post123?from=link", "post123"},
		{"/team/pl/post123", "post123"},
		{"https://LOOP.example.org:443/team/pl/post123", "post123"},
		{base + ":8443/team/pl/post123", ""},
		{"https://loop.example.org.other.net/team/pl/post123", ""},
		{base + "/team/channels/post123", ""},
		{base + "/team/pl/invalid%2Fpost123", ""},
	} {
		items := messageResources(post{Text: "[post](" + tt.target + ")"}, base)
		if len(items) != 1 || items[0].postID != tt.id {
			t.Errorf("%s produces %+v, want post ID %q", tt.target, items, tt.id)
		}
	}

	local, external := base+"/team/pl/post123", "https://example.net/team/pl/post123"
	p := post{Text: "# [Local message](" + local + ") [External link](" + external + ")"}

	render := strings.Join(postLines(p, 100, messageFormatting{server: base}, false), "\n")
	if !strings.Contains(render, "Local message") || strings.Contains(render, ansi.SetHyperlink(local)) ||
		!strings.Contains(render, ansi.SetHyperlink(external)) {
		t.Fatalf("unexpected link rendering: %q", render)
	}
}

func TestOpenPostPermalink(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/api/v4/posts/root":
			_, _ = fmt.Fprint(w, `{"id":"root","channel_id":"target","create_at":10}`)
		case "/api/v4/posts/reply":
			_, _ = fmt.Fprint(w, `{"id":"reply","root_id":"root","channel_id":"target","create_at":50}`)
		case "/api/v4/channels/target":
			_, _ = fmt.Fprint(w, `{"name":"target","display_name":"Target","type":"O"}`)
		case "/api/v4/channels/target/posts":
			if q := req.URL.Query(); q.Get("after") != "root" && q.Get("before") != "root" {
				t.Errorf("history must be centered on the linked post: %s", req.URL)
			}

			_, _ = fmt.Fprint(w, `{"order":[],"posts":{}}`)
		case "/api/v4/posts/root/thread":
			_, _ = fmt.Fprint(w, `{"order":["root","reply","later"],"posts":{"root":{"id":"root","channel_id":"target","create_at":10},"reply":{"id":"reply","root_id":"root","channel_id":"target","create_at":50},"later":{"id":"later","root_id":"root","channel_id":"target","create_at":60}}}`)
		case "/api/v4/posts/missing":
			w.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	for _, target := range []string{"root", "reply", "missing"} {
		t.Run(target, func(t *testing.T) {
			m := newApp(t.Context(), newClient(server.URL, "fixture"))
			m.width, m.height = 100, 24
			m.active, m.focus = "source", channelPane
			p := post{ID: "sourcepost", Text: "[Linked message](/team/pl/" + target + ")"}
			m.timeline.posts = []post{p}

			var cmd tea.Cmd

			if target == "reply" {
				m.reader = p
				m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'O'}})
				cmd = m.key(tea.KeyMsg{Type: tea.KeyEnter})
			} else {
				cmd = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
			}

			if cmd == nil {
				t.Fatal("opening the link did not start a request")
			}

			result, ok := cmd().(permalinkResult)
			if !ok {
				t.Fatal("the resource opener did not return a permalink result")
			}

			m.Update(result)

			if m.resourceOpening || len(m.resources) != 0 {
				t.Fatal("the resource opener is still active")
			}

			switch target {
			case "root":
				if m.active != "target" || m.focus != channelPane || m.timeline.selectedPost().ID != target || !m.timeline.anchored {
					t.Fatal("the channel must open at the linked post")
				}
			case "reply":
				if m.active != "target" || m.focus != threadPane || m.root != "root" ||
					m.discussion.selectedPost().ID != target || m.reader.ID != "" {
					t.Fatal("the thread must open at the linked reply")
				}
			case "missing":
				if m.active != "source" || !strings.Contains(m.status, "404") {
					t.Fatalf("expected the original channel and an error, got %q with status %q", m.active, m.status)
				}
			}
		})
	}
}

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
