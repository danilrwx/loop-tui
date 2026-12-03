package session

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pipeAfter answers the prompt once the sign-in address has been printed.
type pipeAfter struct {
	out    *bytes.Buffer
	answer func(printed string) string
	rest   io.Reader
}

func (p *pipeAfter) Read(b []byte) (int, error) {
	if p.rest == nil {
		p.rest = strings.NewReader(p.answer(p.out.String()) + "\n")
	}

	return p.rest.Read(b)
}

func TestBrowserSignInIsExchangedForASavedSession(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HOME", config)
	t.Setenv("LOOP_SERVER", "")
	t.Setenv("LOOP_TOKEN", "")

	exchanged := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v4/config/client", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"EnableSignUpWithOpenId": "true", "EnableSaml": "false"})
	})
	mux.HandleFunc("POST /api/v4/users/login/desktop_token", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string

		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["token"] != "one-time" {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		exchanged++

		w.Header().Set("Token", "the-session")
		_, _ = w.Write([]byte("{}"))
	})

	server := httptest.NewTLSServer(mux)
	defer server.Close()

	loginClient = server.Client
	started := regexp.MustCompile(regexp.QuoteMeta(server.URL) + `/oauth/openid/login\?desktop_token=([0-9a-f]{64})`)

	login := func(answer func(clientToken string) string) (string, error) {
		var out bytes.Buffer

		opened := ""
		in := &pipeAfter{out: &out, answer: func(printed string) string {
			found := started.FindStringSubmatch(printed)
			if found == nil || opened != found[0] {
				t.Fatalf("sign-in address not shown and opened: %q %q", printed, opened)
			}

			return answer(found[1])
		}}

		err := Login(t.Context(), server.URL, in, &out, func(address string) error {
			opened = address

			return os.ErrNotExist
		})

		return out.String(), err
	}

	for name, answer := range map[string]func(string) string{
		"another sign-in": func(string) string {
			return server.URL + "/login/desktop?client_token=theirs&server_token=one-time"
		},
		"another server": func(client string) string {
			return "https://elsewhere.example.org/login/desktop?client_token=" + client + "&server_token=one-time"
		},
		"a spent token": func(client string) string {
			return server.URL + "/login/desktop?client_token=" + client + "&server_token=spent"
		},
	} {
		if _, err := login(answer); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}

	if exchanged != 0 || readSaved() != (saved{}) {
		t.Fatal("a refused sign-in left a session")
	}

	printed, err := login(func(client string) string {
		return "  " + server.URL + "/login/desktop?client_token=" + client + "&server_token=one-time  "
	})
	if err != nil || !strings.Contains(printed, "Signed in to "+server.URL) {
		t.Fatalf("sign-in failed: %v %q", err, printed)
	}

	path := filepath.Join(config, "loop-tui", "session.json")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("session not saved privately: %v", err)
	}

	if configured, err := Server(""); err != nil || configured != server.URL {
		t.Fatalf("the signed-in server is not the default: %s %v", configured, err)
	}

	// With --server too: the session is this server's own.
	if token, err := Token(t.Context(), server.URL, true); err != nil || token != "the-session" {
		t.Fatalf("saved session not used: %q %v", token, err)
	}

	if token, _ := Token(t.Context(), "https://another.example.org", false); token != "" {
		t.Fatal("saved session leaked to another server")
	}
}
