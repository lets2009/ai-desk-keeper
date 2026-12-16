package supervisor

import "testing"

func TestActionsFor(t *testing.T) {
	cases := []struct{ agent, hint, first string }{
		{"claude", "run `claude` once in /d and accept the workspace trust dialog", "trust"},
		{"claude", "sign in to Claude Code: run `claude` and use /login", "login"},
		{"copilot", "remote control is turned off for this GitHub account or organization (check Copilot settings on github.com)", "copilot-settings"},
		{"agy", "agy did not start its remote-control daemon", "agy-start"},
		{"codex", "codex remote-control is not connected: pair once", "chatgpt"},
		{"grok", "grok is not signed in, so the relay is off", "login"},
		{"codex", "`codex` not found in PATH (set codex_path ...)", "choose-cli"},
	}
	for _, c := range cases {
		a := ActionsFor(c.agent, c.hint, "")
		if len(a) == 0 || a[0].ID != c.first {
			t.Errorf("%s %q -> %+v, want first %s", c.agent, c.hint, a, c.first)
		}
		for _, x := range a {
			if x.Kind == ActURL && x.URL[:8] != "https://" {
				t.Errorf("non-https url %s", x.URL)
			}
		}
	}
	if a := ActionsFor("codex", "the ChatGPT desktop app is open and handles Codex remote control", ""); a != nil {
		t.Errorf("desktop app open is not a problem: %+v", a)
	}
}
