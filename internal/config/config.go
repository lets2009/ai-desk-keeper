// Package config loads remotekeeper's YAML configuration.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

// Agent kinds supported by remotekeeper.
const (
	AgentClaude  = "claude"  // Claude Code: `claude remote-control`
	AgentAgy     = "agy"     // Antigravity CLI: `agy remote-control` daemon
	AgentCopilot = "copilot" // GitHub Copilot CLI kept open with incoming connections on
	AgentCodex   = "codex"   // OpenAI Codex CLI: `codex remote-control` daemon
	AgentGrok    = "grok"    // Grok Build: `grok agent leader` (relay to grok.com)
)

// Instance is one Remote Control host that remotekeeper keeps alive.
type Instance struct {
	Name     string `yaml:"name"`
	Agent    string `yaml:"agent"`
	Disabled bool   `yaml:"disabled,omitempty"`

	// claude and copilot
	Dir            string   `yaml:"dir,omitempty"`
	Spawn          string   `yaml:"spawn,omitempty"`           // same-dir | worktree | session
	Capacity       int      `yaml:"capacity,omitempty"`        // max concurrent sessions
	PermissionMode string   `yaml:"permission_mode,omitempty"` // passed through as-is
	ExtraArgs      []string `yaml:"extra_args,omitempty"`

	// agy only
	LoginScoped bool `yaml:"login_scoped,omitempty"` // `agy remote-control start --session`
}

// Config is the whole configuration file.
type Config struct {
	// Optional absolute paths; looked up in PATH when empty.
	ClaudePath  string `yaml:"claude_path,omitempty"`
	AgyPath     string `yaml:"agy_path,omitempty"`
	CopilotPath string `yaml:"copilot_path,omitempty"`
	CodexPath   string `yaml:"codex_path,omitempty"`
	GrokPath    string `yaml:"grok_path,omitempty"`
	// AllowSleep lets the computer sleep while hosts are standing by. By
	// default the desktop app keeps it awake (Windows, macOS), because a
	// sleeping computer drops every connection.
	AllowSleep bool       `yaml:"allow_sleep,omitempty"`
	Instances  []Instance `yaml:"instances"`
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// DefaultPath returns the config file path:
// Linux/macOS $XDG_CONFIG_HOME/remotekeeper/config.yaml (default ~/.config),
// Windows %AppData%\remotekeeper\config.yaml.
func DefaultPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		if runtime.GOOS == "windows" {
			base, _ = os.UserConfigDir()
		}
		if base == "" {
			base = filepath.Join(homeDir(), ".config")
		}
	}
	return filepath.Join(base, "remotekeeper", "config.yaml")
}

// StateDir returns where state and logs go:
// Linux/macOS $XDG_STATE_HOME/remotekeeper (default ~/.local/state),
// Windows %LocalAppData%\remotekeeper.
func StateDir() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		if runtime.GOOS == "windows" {
			base = os.Getenv("LOCALAPPDATA")
		}
		if base == "" {
			base = filepath.Join(homeDir(), ".local", "state")
		}
	}
	return filepath.Join(base, "remotekeeper")
}

// MigrateLegacy copies the configuration of an old name (AI Desk Keeper,
// directory "deskkeeper"; or Machiuke AI, directory "machiuke") to the new
// location, once, if only the old one exists. State and logs are not
// copied; they are recreated.
func MigrateLegacy() (bool, error) {
	newPath := DefaultPath()
	if _, err := os.Stat(newPath); err == nil {
		return false, nil
	}
	for _, old := range []string{"deskkeeper", "machiuke"} {
		oldPath := filepath.Join(filepath.Dir(filepath.Dir(newPath)), old, "config.yaml")
		b, err := os.ReadFile(oldPath)
		if err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
			return false, err
		}
		return true, os.WriteFile(newPath, b, 0o600)
	}
	return false, nil
}

func homeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

// ExpandHome expands a leading "~/".
func ExpandHome(p string) string {
	if p == "~" {
		return homeDir()
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		return filepath.Join(homeDir(), p[2:])
	}
	return p
}

// Load reads and validates the config file.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config not found: %s (create one with `remotekeeper init`)", path)
		}
		return nil, err
	}
	var c Config
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.normalize(false); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

// LoadForApp is Load for the desktop app: a missing file or an empty list
// of instances is fine.
func LoadForApp(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.normalize(true); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

// Validate checks and normalizes the configuration in place.
func (c *Config) Validate(allowEmpty bool) error { return c.normalize(allowEmpty) }

// Save writes the configuration atomically.
func Save(path string, c *Config) error {
	b, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	header := "# remotekeeper configuration (also edited by the AI Remote Keeper app)\n"
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append([]byte(header), b...), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *Config) normalize(allowEmpty bool) error {
	if len(c.Instances) == 0 && !allowEmpty {
		return errors.New("no instances defined")
	}
	names := map[string]bool{}
	dirs := map[string]string{}
	agyCount, copilotCount, codexCount, grokCount := 0, 0, 0, 0
	for i := range c.Instances {
		in := &c.Instances[i]
		if !nameRe.MatchString(in.Name) {
			return fmt.Errorf("instance %d: invalid name %q (letters, digits, . _ -)", i+1, in.Name)
		}
		if names[in.Name] {
			return fmt.Errorf("duplicate instance name %q", in.Name)
		}
		names[in.Name] = true
		switch in.Agent {
		case AgentClaude:
			if in.Dir == "" {
				return fmt.Errorf("%s: dir is required for claude", in.Name)
			}
			in.Dir = filepath.Clean(ExpandHome(in.Dir))
			if !filepath.IsAbs(in.Dir) {
				return fmt.Errorf("%s: dir must be an absolute path or start with ~/", in.Name)
			}
			if in.Spawn == "" {
				in.Spawn = "same-dir"
			}
			switch in.Spawn {
			case "same-dir", "worktree", "session":
			default:
				return fmt.Errorf("%s: spawn must be same-dir, worktree or session", in.Name)
			}
			if in.Capacity < 0 {
				return fmt.Errorf("%s: capacity must be >= 0", in.Name)
			}
			if !in.Disabled {
				// Claude allows only one Remote Control host per folder.
				key := in.Dir
				if runtime.GOOS == "windows" {
					key = strings.ToLower(key)
				}
				if other, ok := dirs[key]; ok {
					return fmt.Errorf("%s and %s use the same dir %s (one Remote Control host per folder)", other, in.Name, in.Dir)
				}
				dirs[key] = in.Name
			}
		case AgentCopilot:
			if in.Dir == "" {
				return fmt.Errorf("%s: dir is required for copilot", in.Name)
			}
			in.Dir = filepath.Clean(ExpandHome(in.Dir))
			if !filepath.IsAbs(in.Dir) {
				return fmt.Errorf("%s: dir must be an absolute path or start with ~/", in.Name)
			}
			if in.Spawn != "" || in.Capacity != 0 || in.PermissionMode != "" || in.LoginScoped {
				return fmt.Errorf("%s: copilot instances take only name, dir, extra_args and disabled", in.Name)
			}
			if !in.Disabled {
				copilotCount++
			}
		case AgentAgy:
			if in.Dir != "" || in.Capacity != 0 || in.PermissionMode != "" || len(in.ExtraArgs) > 0 || in.Spawn != "" {
				return fmt.Errorf("%s: agy instances take only name, login_scoped and disabled", in.Name)
			}
			if !in.Disabled {
				agyCount++
			}
		case AgentCodex:
			if in.Dir != "" || in.Capacity != 0 || in.PermissionMode != "" || len(in.ExtraArgs) > 0 || in.Spawn != "" || in.LoginScoped {
				return fmt.Errorf("%s: codex instances take only name and disabled", in.Name)
			}
			if !in.Disabled {
				codexCount++
			}
		case AgentGrok:
			if in.Dir != "" || in.Capacity != 0 || in.PermissionMode != "" || in.Spawn != "" || in.LoginScoped {
				return fmt.Errorf("%s: grok instances take only name, extra_args and disabled", in.Name)
			}
			if !in.Disabled {
				grokCount++
			}
		default:
			return fmt.Errorf("%s: unknown agent %q (claude, copilot, agy, codex or grok)", in.Name, in.Agent)
		}
	}
	if copilotCount > 1 {
		return errors.New("only one copilot instance is supported (incoming connections are per machine)")
	}
	if codexCount > 1 {
		return errors.New("only one codex instance is supported (codex runs one daemon per machine)")
	}
	if grokCount > 1 {
		return errors.New("only one grok instance is supported (one leader per machine)")
	}
	if agyCount > 1 {
		return errors.New("only one agy instance is supported (agy runs one daemon per machine)")
	}
	return nil
}

// Sample is written by `remotekeeper init`.
const Sample = `# remotekeeper configuration
# Each instance is one Remote Control host kept alive by ` + "`remotekeeper run`" + `.
# You operate the sessions from the vendor's own apps (claude.ai/code, the Claude
# mobile app, Antigravity). remotekeeper never touches your login or tokens.

instances:
  - name: my-laptop            # shown in claude.ai/code
    agent: claude
    dir: ~/projects/example    # run ` + "`claude`" + ` here once and accept the trust dialog
    spawn: same-dir            # same-dir | worktree | session
    capacity: 4                # max concurrent sessions (omit for Claude's default)
    # permission_mode: default # acceptEdits | auto | bypassPermissions | default | dontAsk | plan

  # - name: my-laptop-copilot
  #   agent: copilot           # macOS / Linux only for now
  #   dir: ~/projects/example  # run copilot here once: trust the folder ("remember"),
  #                            # then /environments > Incoming connections:
  #                            # Accept remote connections = On, Allow creating new sessions = On

  # - name: my-laptop-codex
  #   agent: codex             # pair once from the ChatGPT desktop app (Codex), then this keeps it connected

  # - name: my-laptop-grok
  #   agent: grok              # experimental; run ` + "`grok login`" + ` once first

  # - name: my-laptop-agy
  #   agent: agy
  #   login_scoped: true       # stop at logout instead of starting at boot
`
