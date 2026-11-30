package main

// The settings the launcher shows on Tailscale's page in Settings → Services:
// "tailscale-service settings show|set ID VALUE|press ID", as bin/tailscale-settings
// runs it. It talks to tailscaled's LocalAPI over the service's socket and
// prints the page in the launcher's service-settings protocol
// (https://github.com/gizlet/os/blob/main/launcher/README.md#service-settings).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// A settings command finishes within commandBudget, inside the launcher's 20
// seconds, and a sign-in waits for tailscaled at most settingsWait of it.
// Variables so tests can shorten them.
var (
	commandBudget = 16 * time.Second
	settingsWait  = 12 * time.Second
)

// status is the part of tailscaled's ipnstate.Status the page shows.
type status struct {
	Version      string
	BackendState string
	HaveNodeKey  bool
	AuthURL      string
	TailscaleIPs []string
	Self         *struct {
		HostName string
		DNSName  string
		UserID   int64
	}
	CurrentTailnet *struct{ Name string }
	User           map[string]struct {
		LoginName   string
		DisplayName string
	}
}

// prefs is the part of tailscaled's ipn.Prefs the page shows and changes.
type prefs struct {
	WantRunning bool
	LoggedOut   bool
	ShieldsUp   bool
	RunSSH      bool
	Hostname    string
}

// localAPI is tailscaled's LocalAPI on its Unix socket; every request ends with ctx.
type localAPI struct {
	client *http.Client
	ctx    context.Context
}

func newLocalAPI(socket string) *localAPI {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", socket)
	}
	return &localAPI{client: &http.Client{Transport: &http.Transport{DialContext: dial}}, ctx: context.Background()}
}

// within is the same LocalAPI with its requests ending with ctx.
func (l *localAPI) within(ctx context.Context) *localAPI {
	c := *l
	c.ctx = ctx
	return &c
}

var (
	// errStopped is a LocalAPI that cannot be reached: tailscaled is not running.
	errStopped = errors.New("tailscaled is not running")
	// errLate is a LocalAPI that did not answer before the command's deadline.
	errLate = errors.New("tailscaled did not answer in time")
)

func (l *localAPI) call(method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(l.ctx, method, "http://local-tailscaled.sock/localapi/v0/"+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := l.client.Do(req)
	if err != nil {
		if l.ctx.Err() != nil {
			return errLate
		}
		var netErr *net.OpError
		if errors.As(err, &netErr) && netErr.Op == "dial" {
			return errStopped
		}
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		if l.ctx.Err() != nil {
			return errLate
		}
		return err
	}
	if res.StatusCode >= 300 {
		var problem struct{ Error string }
		if json.Unmarshal(data, &problem) == nil && problem.Error != "" {
			return errors.New(problem.Error)
		}
		return errors.New(strings.TrimSpace(string(data)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

func (l *localAPI) status() (*status, error) {
	var st status
	return &st, l.call(http.MethodGet, "status?peers=false", nil, &st)
}

func (l *localAPI) prefs() (*prefs, error) {
	var p prefs
	return &p, l.call(http.MethodGet, "prefs", nil, &p)
}

// edit changes one pref, as "tailscale set" does: {"Field": value, "FieldSet": true}.
func (l *localAPI) edit(field string, value any) error {
	return l.call(http.MethodPatch, "prefs", map[string]any{field: value, field + "Set": true}, nil)
}

// start starts the backend with the current prefs, set to run and signed in,
// as "tailscale up" does before a login; with an auth key, that key signs in.
func (l *localAPI) start(authKey string) error {
	var current map[string]any
	if err := l.call(http.MethodGet, "prefs", nil, &current); err != nil {
		return err
	}
	current["WantRunning"] = true
	current["LoggedOut"] = false
	options := map[string]any{"UpdatePrefs": current}
	if authKey != "" {
		options["AuthKey"] = authKey
	}
	return l.call(http.MethodPost, "start", options, nil)
}

// waitFor asks for the status until done says so, for at most settingsWait
// and never past the command's deadline: a request that hangs ends with it.
func (l *localAPI) waitFor(done func(*status) bool) bool {
	ctx, cancel := context.WithTimeout(l.ctx, settingsWait)
	defer cancel()
	waiting := l.within(ctx)
	for {
		if st, err := waiting.status(); err == nil && done(st) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// row is one row of the page, in the launcher's service-settings protocol.
type row struct {
	Type    string `json:"type"`
	ID      string `json:"id,omitempty"`
	Label   string `json:"label"`
	Value   any    `json:"value,omitempty"`
	Body    string `json:"body,omitempty"`
	URL     string `json:"url,omitempty"`
	Danger  bool   `json:"danger,omitempty"`
	Confirm string `json:"confirm,omitempty"`
	Secret  bool   `json:"secret,omitempty"`
	Max     int    `json:"max,omitempty"`
}

type page struct {
	Rows    []row `json:"rows"`
	Refresh int   `json:"refresh"`
}

// Strings in English and Simplified Chinese, the launcher's languages.
var texts = map[string][2]string{
	"account":        {"Account", "账户"},
	"settings":       {"Settings", "设置"},
	"stopped":        {"Tailscale is stopped", "Tailscale 未运行"},
	"stopped.body":   {"Start it to sign in and change its settings.", "启动后即可登录和更改设置。"},
	"start":          {"Start Tailscale", "启动 Tailscale"},
	"err.start":      {"Tailscale could not be started: ", "无法启动 Tailscale："},
	"starting":       {"Starting Tailscale", "正在启动 Tailscale"},
	"signedout":      {"Not signed in", "未登录"},
	"signedout.body": {"Sign in to add this handheld to your tailnet. Press Sign in, then scan the code with your phone.", "登录后，这台掌机会加入你的 tailnet。按“登录”，再用手机扫描二维码。"},
	"login":          {"Sign in", "登录"},
	"login.again":    {"Get a new sign-in code", "重新获取登录二维码"},
	"scan":           {"Scan with your phone and sign in to Tailscale", "用手机扫码并登录 Tailscale"},
	"authkey":        {"Sign in with an auth key", "使用 Auth Key 登录"},
	"approval":       {"Waiting for approval", "等待批准"},
	"approval.body":  {"An admin of your tailnet must approve this device in the Tailscale admin console.", "需要 tailnet 管理员在 Tailscale 管理后台批准这台设备。"},
	"user":           {"Signed in as", "登录账户"},
	"tailnet":        {"Tailnet", "Tailnet"},
	"state":          {"Connection", "连接"},
	"connected":      {"Connected", "已连接"},
	"connecting":     {"Connecting", "正在连接"},
	"disconnected":   {"Disconnected", "已断开"},
	"address":        {"Tailscale address", "Tailscale 地址"},
	"dnsname":        {"MagicDNS name", "MagicDNS 名称"},
	"logout":         {"Sign out", "退出登录"},
	"logout.confirm": {"Sign out of Tailscale? The handheld leaves your tailnet until you sign in again.", "退出 Tailscale 登录？在重新登录前，这台掌机会离开你的 tailnet。"},
	"connect":        {"Connect to the tailnet", "连接到 tailnet"},
	"ssh":            {"Tailscale SSH", "Tailscale SSH"},
	"shields":        {"Block incoming connections", "阻止传入连接"},
	"hostname":       {"Device name", "设备名称"},
	"version":        {"Tailscale version", "Tailscale 版本"},
	"err.link":       {"Tailscale did not get a sign-in code. Check the network and try again.", "Tailscale 没有获取到登录二维码，请检查网络后重试。"},
	"err.authkey":    {"The auth key was not accepted. Check it and try again.", "Auth Key 未被接受，请检查后重试。"},
	"err.hostname":   {"Use up to 63 letters, digits and hyphens for the device name.", "设备名称只能包含最多 63 个字母、数字和连字符。"},
	"err.stopped":    {"Tailscale is not running. Start it first.", "Tailscale 未运行，请先启动它。"},
	"err.late":       {"Tailscale did not answer in time. Try again.", "Tailscale 没有及时响应，请重试。"},
}

// text is the string for key in lang, English unless lang is Chinese.
func text(lang, key string) string {
	t := texts[key]
	if strings.HasPrefix(lang, "zh") {
		return t[1]
	}
	return t[0]
}

// buildPage is the page for tailscaled's status and prefs; st is nil when it cannot be reached.
func buildPage(lang string, st *status, p *prefs, osHostname string) page {
	t := func(key string) string { return text(lang, key) }
	rows := []row{{Type: "section", Label: t("account")}}
	if st == nil || p == nil {
		rows = append(rows,
			row{Type: "notice", Label: t("stopped"), Body: t("stopped.body")},
			row{Type: "button", ID: "start", Label: t("start")})
		return page{Rows: rows, Refresh: 3}
	}
	refresh := 5
	signedIn := false
	switch st.BackendState {
	case "NoState", "":
		rows = append(rows, row{Type: "busy", Label: t("starting")})
		return page{Rows: rows, Refresh: 1}
	case "NeedsLogin":
		if st.AuthURL != "" {
			rows = append(rows,
				row{Type: "link", Label: t("scan"), URL: st.AuthURL},
				row{Type: "button", ID: "login", Label: t("login.again")})
			refresh = 2
		} else {
			rows = append(rows,
				row{Type: "notice", Label: t("signedout"), Body: t("signedout.body")},
				row{Type: "button", ID: "login", Label: t("login")})
		}
		rows = append(rows, row{Type: "text", ID: "authkey", Label: t("authkey"), Secret: true, Max: 200})
	case "NeedsMachineAuth":
		rows = append(rows, row{Type: "notice", Label: t("approval"), Body: t("approval.body")})
		rows = appendAccount(rows, t, st)
		rows = append(rows, row{Type: "button", ID: "logout", Label: t("logout"), Danger: true, Confirm: t("logout.confirm")})
		refresh = 3
	default:
		signedIn = true
		rows = appendAccount(rows, t, st)
		state := map[string]string{"Running": "connected", "Starting": "connecting"}[st.BackendState]
		if state == "" {
			state = "disconnected"
		}
		rows = append(rows, row{Type: "info", Label: t("state"), Value: t(state)})
		if st.BackendState == "Running" {
			for _, ip := range st.TailscaleIPs {
				if !strings.Contains(ip, ":") {
					rows = append(rows, row{Type: "info", Label: t("address"), Value: ip})
					break
				}
			}
			if st.Self != nil && st.Self.DNSName != "" {
				rows = append(rows, row{Type: "info", Label: t("dnsname"), Value: strings.TrimSuffix(st.Self.DNSName, ".")})
			}
		} else {
			refresh = 2
		}
		rows = append(rows, row{Type: "button", ID: "logout", Label: t("logout"), Danger: true, Confirm: t("logout.confirm")})
	}

	rows = append(rows, row{Type: "section", Label: t("settings")})
	if signedIn {
		rows = append(rows, row{Type: "toggle", ID: "connected", Label: t("connect"), Value: p.WantRunning})
	}
	hostname := p.Hostname
	if hostname == "" {
		hostname = osHostname
	}
	rows = append(rows,
		row{Type: "toggle", ID: "ssh", Label: t("ssh"), Value: p.RunSSH},
		row{Type: "toggle", ID: "shields", Label: t("shields"), Value: p.ShieldsUp},
		row{Type: "text", ID: "hostname", Label: t("hostname"), Value: hostname, Max: 63})
	if version, _, _ := strings.Cut(st.Version, "-"); version != "" {
		rows = append(rows, row{Type: "info", Label: t("version"), Value: version})
	}
	return page{Rows: rows, Refresh: refresh}
}

// startService starts this service as the launcher's Running switch does,
// with Gizlet OS's gizlet command, and waits for tailscaled's socket.
var startService = func(ctx context.Context) error {
	gizlet, err := exec.LookPath("gizlet")
	if err != nil {
		gizlet = "/usr/bin/gizlet"
	}
	out, err := exec.CommandContext(ctx, gizlet, "service", "start", serviceID).CombinedOutput()
	if err != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
			return errors.New(strings.TrimPrefix(last, "gizlet: "))
		}
		return err
	}
	return nil
}

// appendAccount adds the signed-in user and tailnet, when tailscaled knows them.
func appendAccount(rows []row, t func(string) string, st *status) []row {
	if st.Self != nil {
		if user, ok := st.User[fmt.Sprint(st.Self.UserID)]; ok && user.LoginName != "" {
			rows = append(rows, row{Type: "info", Label: t("user"), Value: user.LoginName})
		}
	}
	if st.CurrentTailnet != nil && st.CurrentTailnet.Name != "" {
		rows = append(rows, row{Type: "info", Label: t("tailnet"), Value: st.CurrentTailnet.Name})
	}
	return rows
}

// validHostname reports whether name is empty (the system's name) or one DNS label.
func validHostname(name string) bool {
	if len(name) > 63 || strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// runSettings carries out a settings command within commandBudget and returns what to print.
func runSettings(api *localAPI, lang string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandBudget)
	defer cancel()
	api = api.within(ctx)
	t := func(key string) string { return text(lang, key) }
	stopped := func(err error) error {
		switch {
		case errors.Is(err, errStopped):
			return errors.New(t("err.stopped"))
		case errors.Is(err, errLate):
			return errors.New(t("err.late"))
		}
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "show":
		st, err := api.status()
		var p *prefs
		if err == nil {
			p, err = api.prefs()
		}
		if errors.Is(err, errStopped) {
			st, p = nil, nil
		} else if err != nil {
			return "", stopped(err)
		}
		host, _ := os.Hostname()
		data, err := json.Marshal(buildPage(lang, st, p, host))
		return string(data), err
	case len(args) == 2 && args[0] == "press" && args[1] == "login":
		if err := api.start(""); err != nil {
			return "", stopped(err)
		}
		if err := api.call(http.MethodPost, "login-interactive", nil, nil); err != nil {
			return "", stopped(err)
		}
		if !api.waitFor(func(st *status) bool { return st.AuthURL != "" || st.BackendState == "Running" }) {
			return "", errors.New(t("err.link"))
		}
		return "", nil
	case len(args) == 2 && args[0] == "press" && args[1] == "start":
		if err := startService(ctx); err != nil {
			return "", errors.New(t("err.start") + err.Error())
		}
		return "", nil
	case len(args) == 2 && args[0] == "press" && args[1] == "logout":
		return "", stopped(api.call(http.MethodPost, "logout", nil, nil))
	case len(args) == 3 && args[0] == "set":
		value := args[2]
		on := value == "true"
		switch args[1] {
		case "connected":
			return "", stopped(api.edit("WantRunning", on))
		case "ssh":
			return "", stopped(api.edit("RunSSH", on))
		case "shields":
			return "", stopped(api.edit("ShieldsUp", on))
		case "hostname":
			value = strings.TrimSpace(value)
			if !validHostname(value) {
				return "", errors.New(t("err.hostname"))
			}
			return "", stopped(api.edit("Hostname", value))
		case "authkey":
			key := strings.TrimSpace(value)
			if key == "" {
				return "", nil
			}
			if err := api.start(key); err != nil {
				return "", stopped(err)
			}
			if !api.waitFor(func(st *status) bool { return st.BackendState != "NeedsLogin" && st.BackendState != "NoState" }) {
				return "", errors.New(t("err.authkey"))
			}
			return "", nil
		}
	}
	return "", fmt.Errorf("unknown settings command %q", strings.Join(args, " "))
}
