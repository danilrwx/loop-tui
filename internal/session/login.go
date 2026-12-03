package session

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// saved is the session a browser sign-in left on this machine.
type saved struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

func savedPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(config, "loop-tui", "session.json"), nil
}

func readSaved() saved {
	var s saved

	path, err := savedPath()
	if err != nil {
		return s
	}

	text, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(text, &s) != nil {
		return saved{}
	}

	s.Server = strings.TrimRight(s.Server, "/")

	return s
}

// writeSaved replaces the saved session, private to the user and whole or not at all.
func writeSaved(s saved) error {
	path, err := savedPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	text, err := json.Marshal(s)
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".session-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(file.Name()) }()

	if _, err := file.Write(append(text, '\n')); err != nil {
		_ = file.Close()

		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}

// loginClient is the HTTP client of a sign-in; tests stand in for it.
var loginClient = func() *http.Client {
	return &http.Client{
		Timeout:       12 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// loginPath is where the server starts its browser sign-in for a desktop
// client, from what its public configuration says is switched on.
func loginPath(ctx context.Context, client *http.Client, server string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server+"/api/v4/config/client?format=old", nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ask the server how it signs in: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	var config map[string]string
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&config) != nil {
		return "", errors.New("the server did not say how it signs in")
	}

	for _, service := range []struct{ setting, path string }{
		{"EnableSignUpWithOpenId", "/oauth/openid/login"},
		{"EnableSignUpWithGitLab", "/oauth/gitlab/login"},
		{"EnableSignUpWithGoogle", "/oauth/google/login"},
		{"EnableSignUpWithOffice365", "/oauth/office365/login"},
		{"EnableSaml", "/login/sso/saml"},
	} {
		if config[service.setting] == "true" {
			return service.path, nil
		}
	}

	return "", errors.New("this server has no browser sign-in; set LOOP_TOKEN to an access token")
}

// serverToken takes the one-time token out of the address the browser ended
// on. The address has to be this server's and this sign-in's: one made by
// somebody else's sign-in would open their account here.
func serverToken(pasted, server, clientToken string) (string, error) {
	address, err := url.Parse(strings.TrimSpace(pasted))
	if err != nil || address.Scheme+"://"+address.Host != server || !strings.HasSuffix(strings.TrimRight(address.Path, "/"), "/login/desktop") {
		return "", fmt.Errorf("that is not the address of %s/login/desktop", server)
	}

	query := address.Query()
	if subtle.ConstantTimeCompare([]byte(query.Get("client_token")), []byte(clientToken)) != 1 {
		return "", errors.New("that address belongs to another sign-in; start again with loop --login")
	}

	token := query.Get("server_token")
	if token == "" {
		return "", errors.New("the address has no server_token; copy all of it")
	}

	return token, nil
}

// Login signs in the way the desktop application does: the browser, here or on
// any other computer, goes through the server's single sign-on and ends on an
// address that holds a one-time token; that token is exchanged for a session,
// which is saved for this machine. open is asked to show the address and may
// fail: it is printed as well.
func Login(ctx context.Context, server string, in io.Reader, out io.Writer, open func(string) error) error {
	client := loginClient()

	path, err := loginPath(ctx, client, server)
	if err != nil {
		return err
	}

	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return err
	}

	clientToken := hex.EncodeToString(random)
	start := server + path + "?desktop_token=" + clientToken

	_, _ = fmt.Fprintf(out, "Sign in to %s in a browser, on this computer or another:\n\n  %s\n\n"+
		"The browser ends on a page of %s/login/desktop. Paste its address here\nwithin three minutes: ", server, start, server)

	if open != nil {
		_ = open(start)
	}

	pasted, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && strings.TrimSpace(pasted) == "" {
		return errors.New("no address was given")
	}

	token, err := serverToken(pasted, server, clientToken)
	if err != nil {
		return err
	}

	body, _ := json.Marshal(map[string]string{"token": token})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server+"/api/v4/users/login/desktop_token", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("exchange the token: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	session := resp.Header.Get("Token")
	if resp.StatusCode != http.StatusOK || session == "" {
		return fmt.Errorf("the server did not take the token (%s); it lasts three minutes and works once", resp.Status)
	}

	if err := writeSaved(saved{Server: server, Token: session}); err != nil {
		return fmt.Errorf("save the session: %w", err)
	}

	_, _ = fmt.Fprintf(out, "Signed in to %s.\n", server)

	return nil
}
