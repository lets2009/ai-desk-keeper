package supervisor

import (
	"strings"

	"github.com/lets2009/ai-remote-keeper/internal/config"
)

// Action kinds.
const (
	ActTerminal = "terminal" // open a terminal running the agent's CLI with Args
	ActURL      = "url"      // open URL in the browser (https only)
	ActApp      = "app"      // open a desktop app by name (macOS)
	ActEdit     = "edit"     // open this instance's settings (choose the CLI)
)

// Action is a one-click way to the place where the user fixes a problem.
// The app shows them as buttons; it runs one by its ID, looked up again on
// its side, so the window can never ask for an arbitrary command.
type Action struct {
	ID    string   `json:"id"`
	Kind  string   `json:"kind"`
	Label string   `json:"label"` // English; the window translates by ID
	Args  []string `json:"args,omitempty"`
	URL   string   `json:"url,omitempty"`
	App   string   `json:"app,omitempty"`
}

var installURL = map[string]string{
	config.AgentClaude:  "https://claude.com/claude-code",
	config.AgentCopilot: "https://docs.github.com/copilot/how-tos/set-up/install-copilot-cli",
	config.AgentAgy:     "https://antigravity.google.com",
	config.AgentCodex:   "https://developers.openai.com/codex/cli",
	config.AgentGrok:    "https://docs.grok.com/build",
}

// ActionsFor returns the buttons for a problem, from the agent and the
// hint / last error the supervisor recorded. Most useful first.
func ActionsFor(agent, hint, lastError string) []Action {
	h := strings.ToLower(hint + " " + lastError)
	has := func(s ...string) bool {
		for _, x := range s {
			if strings.Contains(h, x) {
				return true
			}
		}
		return false
	}
	term := func(id, label string, args ...string) Action {
		return Action{ID: id, Kind: ActTerminal, Label: label, Args: args}
	}
	url := func(id, label, u string) Action { return Action{ID: id, Kind: ActURL, Label: label, URL: u} }
	if strings.TrimSpace(h) == "" {
		return nil
	}
	if has("not found in path", "install the cli", "executable file not found", "no such file") {
		var out []Action
		out = append(out, Action{ID: "choose-cli", Kind: ActEdit, Label: "Choose the CLI"})
		if u := installURL[agent]; u != "" {
			out = append(out, url("install", "How to install", u))
		}
		return out
	}
	switch agent {
	case config.AgentClaude:
		switch {
		case has("not trusted", "trust dialog"):
			return []Action{term("trust", "Open Claude Code to trust the folder")}
		case has("sign in", "log in", "logged in", "/login", "authentication"):
			return []Action{term("login", "Open Claude Code to sign in (/login)"),
				url("account", "Claude account", "https://claude.ai/settings")}
		}
	case config.AgentCopilot:
		switch {
		case has("remote-control policy", "turned off for this github account"):
			return []Action{url("copilot-settings", "Copilot settings on github.com", "https://github.com/settings/copilot")}
		case has("incoming connections", "accept remote connections"):
			return []Action{term("environments", "Open Copilot (then /environments)")}
		case has("trust", "remember this folder"):
			return []Action{term("trust", "Open Copilot to trust the folder")}
		case has("copilot login", "sign in", "log in"):
			return []Action{term("login", "Sign in to Copilot", "login")}
		}
	case config.AgentAgy:
		return []Action{term("agy-start", "Run agy remote-control start", "remote-control", "start"),
			url("agy-list", "Antigravity (is it online?)", "https://antigravity.google.com")}
	case config.AgentCodex:
		if has("desktop app is open") {
			return nil
		}
		if has("login", "log in", "sign in", "not authenticated", "unauthorized") {
			return []Action{term("login", "Sign in to Codex", "login")}
		}
		return []Action{{ID: "chatgpt", Kind: ActApp, Label: "Open ChatGPT to pair your phone", App: "ChatGPT"},
			term("login", "Sign in to Codex", "login"),
			url("help", "How remote connections work", "https://developers.openai.com/codex/remote-connections")}
	case config.AgentGrok:
		if has("not signed in", "relay is off", "login") {
			return []Action{term("login", "Sign in to Grok", "login")}
		}
	}
	return nil
}
