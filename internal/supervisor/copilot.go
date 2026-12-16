package supervisor

import (
	"regexp"
	"strings"
)

// Copilot CLI is a full-screen terminal app: it only offers remote control in
// an interactive session, so remotekeeper runs it inside a pseudo-terminal and
// watches the screen text for problems the user has to fix.

var copilotAnsiRe = regexp.MustCompile(`\x1b\[[0-9;?<>=]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[()][A-Za-z0-9]|\x1b[=>78DEHM]`)

type copilotProblem struct {
	match string
	hint  string
}

var copilotProblems = []copilotProblem{
	{"do you trust the files in this folder",
		"run `copilot` once in %s and choose \"Yes, and remember this folder\""},
	{"disabled by remote-control policy",
		"remote control is turned off for this GitHub account or organization (check Copilot settings on github.com)"},
	{"enable incoming connections in /environments",
		"run `copilot`, open /environments > Incoming connections and turn on \"Accept remote connections\""},
	{"please log in",
		"sign in: run `copilot login` (remotekeeper never handles your login)"},
	{"not logged in",
		"sign in: run `copilot login` (remotekeeper never handles your login)"},
}

// copilotScreen accumulates cleaned screen text and reports the first problem.
type copilotScreen struct {
	tail string
}

func (c *copilotScreen) feed(b []byte) (problem *copilotProblem, text string) {
	text = copilotAnsiRe.ReplaceAllString(string(b), " ")
	c.tail += strings.ToLower(text)
	if len(c.tail) > 8192 {
		c.tail = c.tail[len(c.tail)-8192:]
	}
	flat := strings.Join(strings.Fields(c.tail), " ")
	for i := range copilotProblems {
		if strings.Contains(flat, copilotProblems[i].match) {
			c.tail = ""
			return &copilotProblems[i], text
		}
	}
	return nil, text
}
