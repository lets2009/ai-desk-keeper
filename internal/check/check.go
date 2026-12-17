// Package check inspects the machine before running: CLIs, sign-in, folders.
// It only reads; it never changes Claude's or agy's own settings.
package check

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/supervisor"
)

// Item is one line of the report.
type Item struct {
	Section string `json:"section"` // "Claude Code", "GitHub Copilot CLI", ...
	Level   string `json:"level"`   // "ok", "ng", "note"
	Text    string `json:"text"`
}

// Run prints a report and returns the number of problems found.
func Run(ctx context.Context, cfg *config.Config, w io.Writer) int {
	items := Items(ctx, cfg)
	section, problems := "", 0
	for _, it := range items {
		if it.Section != section {
			fmt.Fprintln(w, it.Section)
			section = it.Section
		}
		mark := map[string]string{"ok": "OK", "ng": "NG", "note": "--"}[it.Level]
		if it.Level == "ng" {
			problems++
		}
		fmt.Fprintf(w, "  %s  %s\n", mark, it.Text)
	}
	return problems
}

// Items runs every check and returns the results.
func Items(ctx context.Context, cfg *config.Config) []Item {
	var items []Item
	section := ""
	add := func(level, format string, a ...any) {
		items = append(items, Item{Section: section, Level: level, Text: fmt.Sprintf(format, a...)})
	}
	bad := func(format string, a ...any) { add("ng", format, a...) }
	ok := func(format string, a ...any) { add("ok", format, a...) }
	note := func(format string, a ...any) { add("note", format, a...) }

	needClaude, needAgy, needCopilot, needCodex, needGrok := false, false, false, false, false
	for _, in := range cfg.Instances {
		if in.Disabled {
			continue
		}
		needClaude = needClaude || in.Agent == config.AgentClaude
		needAgy = needAgy || in.Agent == config.AgentAgy
		needCopilot = needCopilot || in.Agent == config.AgentCopilot
		needCodex = needCodex || in.Agent == config.AgentCodex
		needGrok = needGrok || in.Agent == config.AgentGrok
	}

	if needClaude {
		section = "Claude Code"
		bin, err := supervisor.ResolveBinary(cfg.ClaudePath, "claude")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			checkClaudeAuth(ctx, bin, ok, bad)
		}
		trusted := claudeTrustedDirs()
		for _, in := range cfg.Instances {
			if in.Disabled || in.Agent != config.AgentClaude {
				continue
			}
			fi, err := os.Stat(in.Dir)
			switch {
			case err != nil || !fi.IsDir():
				bad("%s: folder not found: %s", in.Name, in.Dir)
			case trusted == nil:
				note("%s: %s (could not read trust settings; if it fails, run `claude` there once)", in.Name, in.Dir)
			case isTrusted(in.Dir, trusted):
				ok("%s: %s (workspace trusted)", in.Name, in.Dir)
			default:
				bad("%s: %s is not trusted yet: run `claude` there once and accept the trust dialog", in.Name, in.Dir)
			}
		}
	}

	if needCopilot {
		section = "GitHub Copilot CLI"
		checkCopilot(ctx, cfg, ok, bad, note)
	}

	if needCodex {
		section = "Codex CLI"
		bin, err := supervisor.ResolveBinary(cfg.CodexPath, "codex")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			note("remote control: pair once from the ChatGPT desktop app (Codex); after that `remotekeeper run` keeps the daemon connected. Do not run the desktop app and the daemon together.")
		}
	}

	if needGrok {
		section = "Grok Build"
		bin, err := supervisor.ResolveBinary(cfg.GrokPath, "grok")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			note("experimental: keeps `grok agent leader` running. Sign in once with `grok login`; operate it from Grok's mobile app")
		}
	}

	if needAgy {
		section = "Antigravity CLI (agy)"
		bin, err := supervisor.ResolveBinary(cfg.AgyPath, "agy")
		if err != nil {
			bad("%v", err)
		} else {
			ok("binary %s (%s)", bin, version(ctx, bin))
			status, raw, err := supervisor.AgyStatus(ctx, bin)
			switch {
			case err != nil && status == "":
				bad("`agy remote-control status` failed: %v %s", err, raw)
			case supervisor.AgyRunning(status):
				ok("remote-control daemon: running")
			default:
				note("remote-control daemon: %s (remotekeeper run will start it)", status)
			}
		}
	}
	return items
}

func version(ctx context.Context, bin string) string {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := proc.HideConsole(exec.CommandContext(cctx, bin, "--version")).Output()
	if err != nil {
		return "version unknown"
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}

// checkClaudeAuth uses `claude auth status`. The e-mail address in its output
// is deliberately not printed.
func checkClaudeAuth(ctx context.Context, bin string, ok, bad func(string, ...any)) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := proc.HideConsole(exec.CommandContext(cctx, bin, "auth", "status")).Output()
	var st struct {
		LoggedIn       bool   `json:"loggedIn"`
		AuthMethod     string `json:"authMethod"`
		LoginExpiresAt string `json:"loginExpiresAt"`
	}
	if jerr := json.Unmarshal(out, &st); jerr != nil {
		if err != nil {
			bad("`claude auth status` failed: %v", err)
		} else {
			bad("could not read `claude auth status` output")
		}
		return
	}
	if !st.LoggedIn {
		bad("not signed in: run `claude` and use /login")
		return
	}
	msg := "signed in (" + st.AuthMethod
	if t, err := time.Parse(time.RFC3339, st.LoginExpiresAt); err == nil {
		days := int(time.Until(t).Hours() / 24)
		msg += fmt.Sprintf(", login expires %s, in %d days", t.Local().Format("2006-01-02"), days)
	}
	ok("%s)", msg)
	if st.AuthMethod != "claude.ai" {
		ok("note: Remote Control needs a claude.ai subscription sign-in")
	}
}

// claudeTrustedDirs reads (never writes) the folders accepted in Claude
// Code's trust dialog. Returns nil when the file cannot be read.
func claudeTrustedDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		return nil
	}
	var cfg struct {
		Projects map[string]struct {
			HasTrustDialogAccepted bool `json:"hasTrustDialogAccepted"`
		} `json:"projects"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return nil
	}
	dirs := []string{}
	for p, v := range cfg.Projects {
		if v.HasTrustDialogAccepted {
			dirs = append(dirs, filepath.Clean(filepath.FromSlash(p)))
		}
	}
	return dirs
}

// isTrusted reports whether dir or one of its parents was trusted.
func isTrusted(dir string, trusted []string) bool {
	candidates := []string{filepath.Clean(dir)}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		candidates = append(candidates, filepath.Clean(real))
	}
	norm := func(p string) string {
		if runtime.GOOS == "windows" {
			return strings.ToLower(p)
		}
		return p
	}
	for _, d := range candidates {
		d = norm(d)
		for _, t := range trusted {
			t = norm(t)
			if d == t || strings.HasPrefix(d, strings.TrimSuffix(t, string(filepath.Separator))+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}

func checkCopilot(ctx context.Context, cfg *config.Config, ok, bad, note func(string, ...any)) {
	if runtime.GOOS == "windows" {
		bad("copilot instances are not supported on Windows yet")
		return
	}
	bin, err := supervisor.ResolveBinary(cfg.CopilotPath, "copilot")
	if err != nil {
		bad("%v", err)
		return
	}
	ok("binary %s (%s)", bin, version(ctx, bin))

	// Sign-in: Copilot uses these variables first, then its own login, then gh.
	switch {
	case os.Getenv("COPILOT_GITHUB_TOKEN") != "", os.Getenv("GH_TOKEN") != "", os.Getenv("GITHUB_TOKEN") != "":
		ok("token found in the environment (COPILOT_GITHUB_TOKEN / GH_TOKEN / GITHUB_TOKEN)")
	default:
		if gh, err := exec.LookPath("gh"); err == nil && proc.HideConsole(exec.CommandContext(ctx, gh, "auth", "status")).Run() == nil {
			ok("signed in through GitHub CLI (gh); `copilot login` also works")
		} else {
			note("sign-in not confirmed: if copilot asks, run `copilot login`")
		}
	}

	home := copilotHome()
	settings := readJSONC(filepath.Join(home, "settings.json"))
	accept, _ := dig(settings, "ahpEnvironment", "acceptRemoteConnections").(bool)
	if accept {
		ok("incoming connections: Accept remote connections = On")
	} else {
		bad("incoming connections are off: run `copilot`, open /environments > Incoming connections, turn on \"Accept remote connections\" and \"Allow creating new sessions\"")
	}

	trusted := copilotTrusted(readJSONC(filepath.Join(home, "config.json")))
	for _, in := range cfg.Instances {
		if in.Disabled || in.Agent != config.AgentCopilot {
			continue
		}
		fi, err := os.Stat(in.Dir)
		switch {
		case err != nil || !fi.IsDir():
			bad("%s: folder not found: %s", in.Name, in.Dir)
		case trusted == nil:
			note("%s: %s (no remembered folders yet; run `copilot` there once and choose \"Yes, and remember\")", in.Name, in.Dir)
		case isTrusted(in.Dir, trusted):
			ok("%s: %s (folder trusted)", in.Name, in.Dir)
		default:
			bad("%s: %s is not trusted yet: run `copilot` there once and choose \"Yes, and remember\"", in.Name, in.Dir)
		}
	}
}

func copilotHome() string {
	if h := os.Getenv("COPILOT_HOME"); h != "" {
		return h
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".copilot")
}

var jsoncLineComment = regexp.MustCompile(`(?m)^\s*//.*$`)

// readJSONC reads a JSON file that may contain whole-line // comments.
func readJSONC(path string) map[string]any {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(jsoncLineComment.ReplaceAll(b, nil), &m) != nil {
		return nil
	}
	return m
}

func dig(m map[string]any, keys ...string) any {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[k]
	}
	return cur
}

// copilotTrusted returns remembered folders, or nil if none are recorded.
func copilotTrusted(cfg map[string]any) []string {
	for _, key := range []string{"trusted_folders", "trustedFolders"} {
		list, ok := cfg[key].([]any)
		if !ok {
			continue
		}
		out := []string{}
		for _, v := range list {
			if s, ok := v.(string); ok {
				out = append(out, filepath.Clean(s))
			}
		}
		return out
	}
	return nil
}
