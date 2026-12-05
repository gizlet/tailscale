package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// labels lists a page's rows as "type:id:label" for comparison.
func labels(p page) []string {
	out := make([]string, len(p.Rows))
	for i, r := range p.Rows {
		out[i] = r.Type + ":" + r.ID + ":" + r.Label
	}
	return out
}

func find(p page, id string) *row {
	for i := range p.Rows {
		if p.Rows[i].ID == id {
			return &p.Rows[i]
		}
	}
	return nil
}

func TestPageWhenStopped(t *testing.T) {
	p := buildPage("en", nil, nil, "gizlet-a1b2")
	if got := strings.Join(labels(p), "|"); got != "section::Account|notice::Tailscale is stopped|button:start:Start Tailscale" {
		t.Errorf("rows = %s", got)
	}
}

func TestPageSignedOutOffersSignIn(t *testing.T) {
	st := &status{Version: "1.104.7-tcbc74fe48", BackendState: "NeedsLogin"}
	p := buildPage("en", st, &prefs{}, "gizlet-a1b2")
	if find(p, "login") == nil || find(p, "authkey") == nil || find(p, "logout") != nil || find(p, "connected") != nil {
		t.Errorf("rows = %v", labels(p))
	}
	if host := find(p, "hostname"); host == nil || host.Value != "gizlet-a1b2" {
		t.Errorf("an unset device name shows the system's: %+v", host)
	}
	if last := p.Rows[len(p.Rows)-1]; last.Value != "1.104.7" {
		t.Errorf("version row = %+v", last)
	}

	st.AuthURL = "https://login.tailscale.com/a/abc"
	p = buildPage("zh-CN", st, &prefs{}, "gizlet-a1b2")
	if p.Rows[1].Type != "link" || p.Rows[1].URL != st.AuthURL || p.Refresh != 2 {
		t.Errorf("a sign-in link is shown as a code: %+v", p)
	}
	if p.Rows[0].Label != "账户" || find(p, "login").Label != "重新获取登录二维码" {
		t.Errorf("Chinese labels: %v", labels(p))
	}
}

func TestPageSignedIn(t *testing.T) {
	st := &status{
		BackendState: "Running",
		TailscaleIPs: []string{"fd7a:115c:a1e0::1", "100.101.102.103"},
		Self: &struct {
			HostName string
			DNSName  string
			UserID   int64
		}{HostName: "gizlet-a1b2", DNSName: "gizlet-a1b2.tail1234.ts.net.", UserID: 42},
		CurrentTailnet: &struct{ Name string }{Name: "player@example.com"},
		User: map[string]struct {
			LoginName   string
			DisplayName string
		}{"42": {LoginName: "player@example.com"}},
	}
	p := buildPage("en", st, &prefs{WantRunning: true, RunSSH: true, Hostname: "handheld"}, "gizlet-a1b2")
	want := []string{
		"section::Account",
		"info::Signed in as",
		"info::Tailnet",
		"info::Connection",
		"info::Tailscale address",
		"info::MagicDNS name",
		"button:logout:Sign out",
		"section::Settings",
		"toggle:connected:Connect to the tailnet",
		"toggle:ssh:Tailscale SSH",
		"toggle:shields:Block incoming connections",
		"text:hostname:Device name",
	}
	if got := strings.Join(labels(p), "|"); got != strings.Join(want, "|") {
		t.Errorf("rows =\n%s\nwant\n%s", got, strings.Join(want, "|"))
	}
	if p.Rows[4].Value != "100.101.102.103" || p.Rows[5].Value != "gizlet-a1b2.tail1234.ts.net" {
		t.Errorf("address rows = %+v %+v", p.Rows[4], p.Rows[5])
	}
	if logout := find(p, "logout"); !logout.Danger || logout.Confirm == "" {
		t.Errorf("signing out asks first: %+v", logout)
	}
	if find(p, "ssh").Value != true || find(p, "hostname").Value != "handheld" {
		t.Errorf("prefs not shown: %v", p.Rows)
	}
	data, _ := json.Marshal(p)
	if !strings.Contains(string(data), `"type":"toggle","id":"shields","label":"Block incoming connections","value":false`) {
		t.Errorf("an off switch must still say false or be read as off: %s", data)
	}
}

func TestValidHostname(t *testing.T) {
	for name, ok := range map[string]bool{"": true, "gizlet-a1b2": true, "R36S": true, "-a": false, "a-": false, "a.b": false, "a b": false, strings.Repeat("a", 64): false} {
		if validHostname(name) != ok {
			t.Errorf("validHostname(%q) = %v", name, !ok)
		}
	}
}

// fakeTailscaled is a LocalAPI on a Unix socket that keeps state as tailscaled would.
type fakeTailscaled struct {
	mu sync.Mutex
	// Requests for the status wait this long first, as a hung tailscaled would.
	stall   time.Duration
	state   string
	authURL string
	prefs   map[string]any
	started []map[string]any
	patches []map[string]any
}

func (f *fakeTailscaled) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/localapi/v0/status" && f.stall > 0 {
		select {
		case <-time.After(f.stall):
		case <-r.Context().Done():
			return
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Host != "local-tailscaled.sock" {
		http.Error(w, "bad host", http.StatusForbidden)
		return
	}
	body := map[string]any{}
	if data, _ := io.ReadAll(r.Body); len(data) > 0 {
		json.Unmarshal(data, &body)
	}
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, "/localapi/v0/") {
	case "GET status":
		if r.URL.Query().Get("peers") != "false" {
			http.Error(w, "peers wanted", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"BackendState": f.state, "AuthURL": f.authURL, "Version": "1.104.7"})
	case "GET prefs":
		json.NewEncoder(w).Encode(f.prefs)
	case "PATCH prefs":
		f.patches = append(f.patches, body)
		for k, v := range body {
			if !strings.HasSuffix(k, "Set") {
				f.prefs[k] = v
			}
		}
		if body["Hostname"] == "taken" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"Error": "hostname refused"})
			return
		}
		json.NewEncoder(w).Encode(f.prefs)
	case "POST start":
		f.started = append(f.started, body)
		if body["AuthKey"] == "tskey-good" {
			f.state = "Running"
		}
		w.WriteHeader(http.StatusNoContent)
	case "POST login-interactive":
		f.authURL = "https://login.tailscale.com/a/xyz"
		w.WriteHeader(http.StatusNoContent)
	case "POST logout":
		f.state = "NeedsLogin"
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func serveFake(t *testing.T, f *fakeTailscaled) string {
	dir, err := os.MkdirTemp("", "ts")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: f}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })
	return socket
}

func TestSettingsCommands(t *testing.T) {
	f := &fakeTailscaled{state: "NeedsLogin", prefs: map[string]any{"WantRunning": false, "LoggedOut": true, "Hostname": "kept"}}
	api := newLocalAPI(serveFake(t, f))

	out, err := runSettings(api, "en", []string{"show"})
	if err != nil || !strings.Contains(out, `"id":"login"`) {
		t.Fatalf("show = %s, %v", out, err)
	}
	if _, err := runSettings(api, "en", []string{"press", "login"}); err != nil {
		t.Fatal(err)
	}
	if len(f.started) != 1 {
		t.Fatalf("start calls = %v", f.started)
	}
	update := f.started[0]["UpdatePrefs"].(map[string]any)
	if update["WantRunning"] != true || update["LoggedOut"] != false || update["Hostname"] != "kept" {
		t.Errorf("signing in keeps the prefs and sets it running: %v", update)
	}
	if out, _ = runSettings(api, "en", []string{"show"}); !strings.Contains(out, `"url":"https://login.tailscale.com/a/xyz"`) {
		t.Errorf("the sign-in link is shown: %s", out)
	}

	if _, err := runSettings(api, "en", []string{"set", "ssh", "true"}); err != nil {
		t.Fatal(err)
	}
	if p := f.patches[len(f.patches)-1]; p["RunSSH"] != true || p["RunSSHSet"] != true || len(p) != 2 {
		t.Errorf("patch = %v", p)
	}
	if _, err := runSettings(api, "en", []string{"set", "hostname", "bad name"}); err == nil || !strings.Contains(err.Error(), "63 letters") {
		t.Errorf("an invalid name is refused before tailscaled: %v", err)
	}
	if _, err := runSettings(api, "en", []string{"set", "hostname", "taken"}); err == nil || err.Error() != "hostname refused" {
		t.Errorf("tailscaled's error is passed on: %v", err)
	}
	if _, err := runSettings(api, "en", []string{"set", "authkey", "tskey-good"}); err != nil {
		t.Fatal(err)
	}
	if f.started[1]["AuthKey"] != "tskey-good" {
		t.Errorf("start = %v", f.started[1])
	}
	if _, err := runSettings(api, "en", []string{"press", "logout"}); err != nil || f.state != "NeedsLogin" {
		t.Errorf("logout: %v, %s", err, f.state)
	}
	if _, err := runSettings(api, "en", []string{"press", "reboot"}); err == nil {
		t.Error("an unknown command fails")
	}
}

func TestSettingsWhenTailscaledIsStopped(t *testing.T) {
	api := newLocalAPI(filepath.Join(t.TempDir(), "missing.sock"))
	started := 0
	start := startService
	t.Cleanup(func() { startService = start })
	startService = func(context.Context) error { started++; return nil }
	if _, err := runSettings(api, "en", []string{"press", "start"}); err != nil || started != 1 {
		t.Errorf("start: %v, %d", err, started)
	}
	startService = func(context.Context) error { return errors.New("no systemd") }
	if _, err := runSettings(api, "zh-CN", []string{"press", "start"}); err == nil || err.Error() != "无法启动 Tailscale：no systemd" {
		t.Errorf("start = %v", err)
	}
	out, err := runSettings(api, "zh-CN", []string{"show"})
	if err != nil || !strings.Contains(out, "Tailscale 未运行") {
		t.Errorf("show = %s, %v", out, err)
	}
	if _, err := runSettings(api, "en", []string{"set", "ssh", "true"}); err == nil || !strings.Contains(err.Error(), "Start it first") {
		t.Errorf("set = %v", err)
	}
}

func TestSettingsCommandsKeepOneDeadline(t *testing.T) {
	budget, wait := commandBudget, settingsWait
	commandBudget, settingsWait = 1500*time.Millisecond, time.Second
	t.Cleanup(func() { commandBudget, settingsWait = budget, wait })
	f := &fakeTailscaled{state: "NeedsLogin", prefs: map[string]any{}, stall: time.Hour}
	api := newLocalAPI(serveFake(t, f))

	start := time.Now()
	_, err := runSettings(api, "en", []string{"press", "login"})
	if err == nil || !strings.Contains(err.Error(), "sign-in code") {
		t.Errorf("a hung status ends the wait with its own message: %v", err)
	}
	_, err = runSettings(api, "zh-CN", []string{"show"})
	if err == nil || err.Error() != "Tailscale 没有及时响应，请重试。" {
		t.Errorf("show = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("two commands took %s, past their deadlines", elapsed)
	}
}

func TestSettingsSeedCoversChineseTexts(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "settings", "src", "app.rs"))
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(src), "const SEED_ZH:")
	if start < 0 {
		t.Fatal("SEED_ZH not found in settings/src/app.rs")
	}
	end := strings.Index(string(src[start:]), "];")
	if end < 0 {
		t.Fatal("SEED_ZH end not found in settings/src/app.rs")
	}
	seed := string(src[start : start+end])
	for key, pair := range texts {
		for _, r := range pair[1] {
			if r >= 0x80 && !strings.ContainsRune(seed, r) {
				t.Errorf("Chinese char %q from texts[%q] is missing from SEED_ZH in settings/src/app.rs", r, key)
			}
		}
	}
}
