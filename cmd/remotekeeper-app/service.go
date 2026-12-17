package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/lets2009/ai-remote-keeper/internal/check"
	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/notify"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
	"github.com/lets2009/ai-remote-keeper/internal/supervisor"
)

// AppService is called from the window (frontend/app.js).
type AppService struct {
	app       *application.App
	cfgPath   string
	stateDir  string
	logger    *log.Logger
	onSummary func(string)

	firstCall sync.Once
	mu        sync.Mutex
	cfg       *config.Config
	mgr       *supervisor.Manager // nil when another supervisor holds the lock
	readOnly  string              // why the app only watches
	loadErr   string
	awake     awake
}

func newAppService(cfgPath, stateDir string, logger *log.Logger) *AppService {
	return &AppService{cfgPath: cfgPath, stateDir: stateDir, logger: logger, cfg: &config.Config{}}
}

// Instance is what the window shows and edits.
type Instance struct {
	Name           string `json:"name"`
	Agent          string `json:"agent"`
	Dir            string `json:"dir"`
	Spawn          string `json:"spawn"`
	Capacity       int    `json:"capacity"`
	PermissionMode string `json:"permissionMode"`
	LoginScoped    bool   `json:"loginScoped"`
	Enabled        bool   `json:"enabled"`

	Status     string `json:"status"`
	Sessions   string `json:"sessions"`
	Restarts   int    `json:"restarts"`
	Uptime     string `json:"uptime"`
	Hint       string `json:"hint"`
	LastError  string `json:"lastError"`
	SessionURL string `json:"sessionUrl"`
	RetryIn    string `json:"retryIn"`
	// Actions are buttons that lead to where the problem is fixed.
	Actions []supervisor.Action `json:"actions,omitempty"`
}

// Overview is the whole screen.
type Overview struct {
	Instances  []Instance `json:"instances"`
	ReadOnly   string     `json:"readOnly"`
	LoadError  string     `json:"loadError"`
	ConfigPath string     `json:"configPath"`
	Version    string     `json:"version"`
	OS         string     `json:"os"`
}

func (s *AppService) startup() {
	cfg, err := config.LoadForApp(s.cfgPath)
	if err != nil {
		s.loadErr = err.Error()
		cfg = &config.Config{}
	}
	s.cfg = cfg
	mgr, err := supervisor.NewManager(s.stateDir, s.logger)
	if err != nil {
		s.readOnly = err.Error()
	} else {
		s.mgr = mgr
		ja := systemLocaleJapanese()
		mgr.OnNeedsUser(func(name, hint string) {
			s.logger.Printf("%s needs you: %s", name, hint)
			if ja {
				_ = notify.Send("AI Remote Keeper", "「"+name+"」はあなたの操作が必要です。アプリを開いて確かめてください（その間も自動で試し続けます）")
			} else {
				_ = notify.Send("AI Remote Keeper: "+name+" needs you", hint)
			}
		})
		mgr.SetConfig(cfg)
		for _, in := range cfg.Instances {
			if !in.Disabled {
				_ = mgr.Start(in.Name)
			}
		}
	}
	go s.summaryLoop()
}

func (s *AppService) shutdown() {
	s.mu.Lock()
	mgr := s.mgr
	s.mu.Unlock()
	if mgr != nil {
		mgr.Close()
	}
	s.awake.Set(false)
}

func (s *AppService) summaryLoop() {
	last := ""
	for {
		ov := s.Overview()
		on, total, bad := 0, 0, 0
		for _, in := range ov.Instances {
			if !in.Enabled {
				continue
			}
			total++
			switch in.Status {
			case state.Connected, state.Running:
				on++
			case state.Error:
				bad++
			}
		}
		s.mu.Lock()
		keep := s.mgr != nil && !s.cfg.AllowSleep
		s.mu.Unlock()
		s.awake.Set(keep && total > 0)
		text := tr(fmt.Sprintf("%d of %d standing by", on, total), fmt.Sprintf("%d / %d 台が待ち受け中", on, total))
		if bad > 0 {
			text += tr(fmt.Sprintf(" · %d need attention", bad), fmt.Sprintf("・%d 台が要対応", bad))
		}
		if text != last && s.onSummary != nil {
			s.onSummary(text)
			last = text
		}
		time.Sleep(3 * time.Second)
	}
}

// Overview returns the configuration merged with live state.
func (s *AppService) Overview() Overview {
	s.firstCall.Do(func() { s.logger.Printf("window connected") })
	s.mu.Lock()
	defer s.mu.Unlock()
	var snap state.File
	if s.mgr != nil {
		snap = s.mgr.Snapshot()
	} else if f, err := state.Read(s.stateDir); err == nil {
		snap = *f
		if !proc.Alive(f.SupervisorPID) {
			for _, in := range snap.Instances {
				in.Status = "unknown"
			}
		}
	}
	ov := Overview{ReadOnly: s.readOnly, LoadError: s.loadErr, ConfigPath: s.cfgPath, Version: version, OS: goos()}
	for _, c := range s.cfg.Instances {
		in := Instance{
			Name: c.Name, Agent: c.Agent, Dir: c.Dir, Spawn: c.Spawn, Capacity: c.Capacity,
			PermissionMode: c.PermissionMode, LoginScoped: c.LoginScoped, Enabled: !c.Disabled,
			Status: state.Stopped,
		}
		if c.Disabled {
			in.Status = state.Disabled
		}
		if st := snap.Instances[c.Name]; st != nil && st.Status != "" {
			in.Status = st.Status
			if c.Disabled && st.Status == state.Stopped {
				in.Status = state.Disabled
			}
			in.Sessions, in.Restarts = st.Capacity, st.Restarts
			in.Hint, in.LastError, in.SessionURL = st.Hint, st.LastError, st.SessionURL
			if st.Status == state.Error || st.Status == state.Backoff {
				in.Actions = supervisor.ActionsFor(c.Agent, st.Hint, st.LastError)
			}
			if st.PID > 0 && !st.StartedAt.IsZero() {
				in.Uptime = since(st.StartedAt)
			}
			if !st.NextRetryAt.IsZero() && (st.Status == state.Error || st.Status == state.Backoff) {
				if d := time.Until(st.NextRetryAt); d > 0 {
					in.RetryIn = d.Round(time.Second).String()
				}
			}
		}
		ov.Instances = append(ov.Instances, in)
	}
	sort.SliceStable(ov.Instances, func(i, j int) bool { return ov.Instances[i].Name < ov.Instances[j].Name })
	return ov
}

// PickFolder shows a folder chooser.
func (s *AppService) PickFolder() (string, error) {
	return s.app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		SetTitle(tr("Choose a project folder", "プロジェクトのフォルダを選ぶ")).
		PromptForSingleSelection()
}

// SaveInstance adds (oldName == "") or updates an instance, then starts it
// if it is enabled.
func (s *AppService) SaveInstance(oldName string, in Instance) error {
	if err := s.writable(); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	c := config.Instance{
		Name: in.Name, Agent: in.Agent, Disabled: !in.Enabled,
	}
	switch in.Agent {
	case config.AgentClaude:
		c.Dir, c.Spawn, c.Capacity, c.PermissionMode = in.Dir, in.Spawn, in.Capacity, in.PermissionMode
	case config.AgentCopilot:
		c.Dir = in.Dir
	case config.AgentAgy:
		c.LoginScoped = in.LoginScoped
	}

	s.mu.Lock()
	next := *s.cfg
	next.Instances = append([]config.Instance(nil), s.cfg.Instances...)
	replaced := false
	for i := range next.Instances {
		if next.Instances[i].Name == oldName && oldName != "" {
			c.ExtraArgs = next.Instances[i].ExtraArgs // not editable in the app
			next.Instances[i] = c
			replaced = true
		}
	}
	if !replaced {
		next.Instances = append(next.Instances, c)
	}
	if err := next.Validate(true); err != nil {
		s.mu.Unlock()
		return err
	}
	if err := config.Save(s.cfgPath, &next); err != nil {
		s.mu.Unlock()
		return err
	}
	s.cfg = &next
	mgr := s.mgr
	s.mu.Unlock()

	if oldName != "" {
		mgr.Stop(oldName)
		if oldName != c.Name {
			mgr.Forget(oldName)
		}
	}
	mgr.SetConfig(&next)
	if !c.Disabled {
		// A missing CLI is shown on the card (needs attention); the
		// settings are saved either way so the dialog can close.
		_ = mgr.Start(c.Name)
	}
	return nil
}

// AgentInfo tells the window whether an agent's CLI can be found.
type AgentInfo struct {
	Agent      string `json:"agent"`
	Found      bool   `json:"found"`
	Path       string `json:"path"`
	Configured string `json:"configured"`
}

// Agents reports where each agent CLI is.
func (s *AppService) Agents() []AgentInfo {
	s.mu.Lock()
	cfg := *s.cfg
	s.mu.Unlock()
	var out []AgentInfo
	for _, a := range []struct{ name, configured string }{
		{config.AgentClaude, cfg.ClaudePath},
		{config.AgentCopilot, cfg.CopilotPath},
		{config.AgentAgy, cfg.AgyPath},
		{config.AgentCodex, cfg.CodexPath},
		{config.AgentGrok, cfg.GrokPath},
	} {
		info := AgentInfo{Agent: a.name, Configured: a.configured}
		if p, err := supervisor.ResolveBinary(a.configured, a.name); err == nil {
			info.Found, info.Path = true, p
		}
		out = append(out, info)
	}
	return out
}

// PickExecutable lets the user choose an agent CLI's executable.
func (s *AppService) PickExecutable(agent string) (string, error) {
	return s.app.Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		SetTitle(tr("Choose the "+agent+" executable", agent+" の実行ファイルを選ぶ")).
		PromptForSingleSelection()
}

// SetAgentPath stores where an agent CLI is ("" = look it up in PATH) and
// restarts that agent's hosts.
func (s *AppService) SetAgentPath(agent, path string) error {
	if err := s.writable(); err != nil {
		return err
	}
	path = strings.TrimSpace(path)
	if path != "" {
		if fi, err := os.Stat(path); err != nil || fi.IsDir() {
			return fmt.Errorf(tr("not a file: %s", "ファイルではありません：%s"), path)
		}
	}
	s.mu.Lock()
	next := *s.cfg
	switch agent {
	case config.AgentClaude:
		next.ClaudePath = path
	case config.AgentCopilot:
		next.CopilotPath = path
	case config.AgentAgy:
		next.AgyPath = path
	case config.AgentCodex:
		next.CodexPath = path
	case config.AgentGrok:
		next.GrokPath = path
	default:
		s.mu.Unlock()
		return fmt.Errorf("unknown agent %q", agent)
	}
	if err := config.Save(s.cfgPath, &next); err != nil {
		s.mu.Unlock()
		return err
	}
	s.cfg = &next
	mgr := s.mgr
	s.mu.Unlock()
	mgr.SetConfig(&next)
	for _, in := range next.Instances {
		if in.Agent == agent && !in.Disabled {
			mgr.Stop(in.Name)
			_ = mgr.Start(in.Name)
		}
	}
	return nil
}

// RemoveInstance stops and deletes an instance.
func (s *AppService) RemoveInstance(name string) error {
	if err := s.writable(); err != nil {
		return err
	}
	s.mu.Lock()
	next := *s.cfg
	next.Instances = nil
	for _, in := range s.cfg.Instances {
		if in.Name != name {
			next.Instances = append(next.Instances, in)
		}
	}
	if err := config.Save(s.cfgPath, &next); err != nil {
		s.mu.Unlock()
		return err
	}
	s.cfg = &next
	mgr := s.mgr
	s.mu.Unlock()
	mgr.Forget(name)
	mgr.SetConfig(&next)
	return nil
}

// Start enables and starts an instance (remembered across restarts).
func (s *AppService) Start(name string) error { return s.setEnabled(name, true) }

// Stop stops an instance and keeps it stopped.
func (s *AppService) Stop(name string) error { return s.setEnabled(name, false) }

// StartAll starts every instance.
func (s *AppService) StartAll() {
	for _, in := range s.Overview().Instances {
		_ = s.Start(in.Name)
	}
}

// StopAll stops every instance.
func (s *AppService) StopAll() {
	for _, in := range s.Overview().Instances {
		_ = s.Stop(in.Name)
	}
}

func (s *AppService) setEnabled(name string, on bool) error {
	if err := s.writable(); err != nil {
		return err
	}
	s.mu.Lock()
	next := *s.cfg
	next.Instances = append([]config.Instance(nil), s.cfg.Instances...)
	found := false
	for i := range next.Instances {
		if next.Instances[i].Name == name {
			next.Instances[i].Disabled = !on
			found = true
		}
	}
	if !found {
		s.mu.Unlock()
		return fmt.Errorf("unknown instance %q", name)
	}
	if err := next.Validate(true); err != nil {
		s.mu.Unlock()
		return err
	}
	if err := config.Save(s.cfgPath, &next); err != nil {
		s.mu.Unlock()
		return err
	}
	s.cfg = &next
	mgr := s.mgr
	s.mu.Unlock()
	mgr.SetConfig(&next)
	if on {
		return mgr.Start(name)
	}
	mgr.Stop(name)
	return nil
}

func (s *AppService) writable() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mgr == nil {
		return errors.New(tr(
			"another remotekeeper (probably the command-line service) is running; stop it to manage hosts here",
			"別の remotekeeper（コマンド版の常駐など）が動いています。止めるとここで操作できます"))
	}
	return nil
}

// Check runs the pre-flight checks.
func (s *AppService) Check() []check.Item {
	s.mu.Lock()
	cfg := *s.cfg
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return check.Items(ctx, &cfg)
}

// Logs returns the last lines of an instance log.
func (s *AppService) Logs(name string) string {
	b, err := os.ReadFile(supervisor.LogPath(s.stateDir, name))
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > 200 {
		lines = lines[len(lines)-200:]
	}
	return strings.Join(lines, "\n")
}

// RunAction runs one of the buttons shown for an instance's problem. The
// action is looked up again here from the current state, so only the
// actions remotekeeper itself offers can run.
func (s *AppService) RunAction(name, id string) error {
	var snap state.File
	if s.mgr != nil {
		snap = s.mgr.Snapshot()
	} else if f, err := state.Read(s.stateDir); err == nil {
		snap = *f
	}
	st := snap.Instances[name]
	if st == nil {
		return fmt.Errorf("unknown instance %q", name)
	}
	var act *supervisor.Action
	for _, a := range supervisor.ActionsFor(st.Agent, st.Hint, st.LastError) {
		if a.ID == id {
			a := a
			act = &a
		}
	}
	if act == nil {
		return errors.New("this problem is already gone; refresh the window")
	}
	switch act.Kind {
	case supervisor.ActURL:
		return s.OpenURL(act.URL)
	case supervisor.ActApp:
		return openApp(act.App)
	case supervisor.ActTerminal:
		_, bin, dir, err := s.instanceCLI(name)
		if err != nil {
			return err
		}
		return openTerminal(dir, bin, act.Args...)
	}
	return nil // ActEdit is handled by the window
}

// instanceCLI finds an instance, its agent's executable and its folder.
func (s *AppService) instanceCLI(name string) (*config.Instance, string, string, error) {
	s.mu.Lock()
	var in *config.Instance
	for i := range s.cfg.Instances {
		if s.cfg.Instances[i].Name == name {
			c := s.cfg.Instances[i]
			in = &c
		}
	}
	cfg := *s.cfg
	s.mu.Unlock()
	if in == nil {
		return nil, "", "", fmt.Errorf("unknown instance %q", name)
	}
	configured := map[string]string{
		config.AgentClaude: cfg.ClaudePath, config.AgentCopilot: cfg.CopilotPath,
		config.AgentAgy: cfg.AgyPath, config.AgentCodex: cfg.CodexPath, config.AgentGrok: cfg.GrokPath,
	}[in.Agent]
	bin, err := supervisor.ResolveBinary(configured, in.Agent)
	if err != nil {
		return nil, "", "", err
	}
	dir := in.Dir
	if dir == "" {
		dir, _ = os.UserHomeDir()
	}
	return in, bin, dir, nil
}

// Fix opens a terminal in the instance folder running the agent's CLI.
func (s *AppService) Fix(name string) error {
	s.mu.Lock()
	var in *config.Instance
	for i := range s.cfg.Instances {
		if s.cfg.Instances[i].Name == name {
			c := s.cfg.Instances[i]
			in = &c
		}
	}
	cfg := *s.cfg
	s.mu.Unlock()
	if in == nil {
		return fmt.Errorf("unknown instance %q", name)
	}
	var configured string
	switch in.Agent {
	case config.AgentClaude:
		configured = cfg.ClaudePath
	case config.AgentCopilot:
		configured = cfg.CopilotPath
	case config.AgentAgy:
		configured = cfg.AgyPath
	case config.AgentCodex:
		configured = cfg.CodexPath
	case config.AgentGrok:
		configured = cfg.GrokPath
	}
	bin, err := supervisor.ResolveBinary(configured, in.Agent)
	if err != nil {
		return err
	}
	dir := in.Dir
	if dir == "" {
		dir, _ = os.UserHomeDir()
	}
	if in.Agent == config.AgentAgy {
		// Run the same start command, so agy can show what it needs.
		return openTerminal(dir, bin, supervisor.AgyStartArgs(*in)...)
	}
	if in.Agent == config.AgentCodex {
		return openTerminal(dir, bin, supervisor.CodexStartArgs()...)
	}
	if in.Agent == config.AgentGrok {
		return openTerminal(dir, bin, "login")
	}
	return openTerminal(dir, bin)
}

// OpenURL opens a link in the default browser.
func (s *AppService) OpenURL(url string) error {
	if !strings.HasPrefix(url, "https://") {
		return errors.New("only https links")
	}
	return s.app.Browser.OpenURL(url)
}

// Autostart reports whether the app starts at login.
func (s *AppService) Autostart() bool {
	st, err := s.app.Autostart.Status()
	return err == nil && st.Enabled
}

// SetAutostart turns starting at login on or off.
func (s *AppService) SetAutostart(on bool) error {
	if on {
		return s.app.Autostart.EnableWithOptions(application.AutostartOptions{
			Arguments: []string{"--hidden"},
		})
	}
	return s.app.Autostart.Disable()
}

// KeepAwake reports whether the app keeps the computer from sleeping while
// hosts stand by.
func (s *AppService) KeepAwake() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.cfg.AllowSleep
}

// SetKeepAwake turns keeping the computer awake on or off.
func (s *AppService) SetKeepAwake(on bool) error {
	if err := s.writable(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := *s.cfg
	next.AllowSleep = !on
	if err := config.Save(s.cfgPath, &next); err != nil {
		return err
	}
	s.cfg = &next
	return nil
}

// OpenLogs shows the logs folder in the file manager, so the logs can be
// copied or sent.
func (s *AppService) OpenLogs() error {
	return openFolder(filepath.Join(s.stateDir, "logs"))
}

func since(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

func goos() string { return runtime.GOOS }
