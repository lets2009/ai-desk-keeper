// Package service writes a per-user service definition that runs
// `remotekeeper run` at login and restarts it: systemd (Linux), launchd (macOS),
// Task Scheduler (Windows).
package service

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"
)

const (
	systemdUnit = "remotekeeper.service"
	launchdName = "dev.remotekeeper"
)

// Result tells the user what was written and what to run next.
type Result struct {
	Path string
	Next []string
}

// Install writes the service file. It does not enable or start it.
// stateDir is used on Windows for the task definition and the log file.
func Install(exe, configPath, stateDir string) (*Result, error) {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	path := os.Getenv("PATH")
	switch runtime.GOOS {
	case "linux":
		return installSystemd(exe, configPath, path)
	case "darwin":
		return installLaunchd(exe, configPath, path)
	case "windows":
		return installTaskScheduler(exe, configPath, stateDir)
	}
	return nil, fmt.Errorf("unsupported OS %s", runtime.GOOS)
}

func installSystemd(exe, configPath, pathEnv string) (*Result, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	unit := fmt.Sprintf(`[Unit]
Description=AI Remote Keeper - keep Remote Control hosts running
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s run --config %s
Restart=always
RestartSec=10
# PATH captured at install time so agent CLIs (claude, agy) can be found.
Environment=PATH=%s
KillMode=mixed
TimeoutStopSec=30

[Install]
WantedBy=default.target
`, systemdQuote(exe), systemdQuote(configPath), pathEnv)
	p := filepath.Join(dir, systemdUnit)
	if err := os.WriteFile(p, []byte(unit), 0o644); err != nil {
		return nil, err
	}
	return &Result{Path: p, Next: []string{
		"systemctl --user daemon-reload",
		"systemctl --user enable --now " + systemdUnit,
		"# on a server without a desktop login, keep it running after logout:",
		"sudo loginctl enable-linger " + os.Getenv("USER"),
	}}, nil
}

func systemdQuote(s string) string {
	if strings.ContainsAny(s, " \t\"'\\") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
	}
	return s
}

func installLaunchd(exe, configPath, pathEnv string) (*Result, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	logDir := filepath.Join(home, "Library", "Logs")
	esc := html.EscapeString
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string><string>run</string><string>--config</string><string>%s</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict><key>PATH</key><string>%s</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, launchdName, esc(exe), esc(configPath), esc(pathEnv),
		esc(filepath.Join(logDir, "remotekeeper.log")), esc(filepath.Join(logDir, "remotekeeper.log")))
	dir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, launchdName+".plist")
	if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
		return nil, err
	}
	return &Result{Path: p, Next: []string{
		fmt.Sprintf("launchctl bootstrap gui/%d %s", os.Getuid(), p),
	}}, nil
}

// installTaskScheduler writes a Task Scheduler definition (at logon, restart
// on failure). conhost --headless keeps a console for the agent CLIs without
// showing a window.
func installTaskScheduler(exe, configPath, stateDir string) (*Result, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	esc := html.EscapeString
	args := fmt.Sprintf(`--headless "%s" run --config "%s" --log "%s"`,
		exe, configPath, filepath.Join(stateDir, "remotekeeper.log"))
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>AI Remote Keeper - keep Remote Control hosts running</Description></RegistrationInfo>
  <Triggers><LogonTrigger><Enabled>true</Enabled><UserId>%s</UserId></LogonTrigger></Triggers>
  <Principals><Principal id="Author"><UserId>%s</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <RestartOnFailure><Interval>PT1M</Interval><Count>999</Count></RestartOnFailure>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author"><Exec><Command>conhost.exe</Command><Arguments>%s</Arguments></Exec></Actions>
</Task>
`, esc(currentUser()), esc(currentUser()), esc(args))
	p := filepath.Join(stateDir, "remotekeeper-task.xml")
	if err := os.WriteFile(p, utf16le(xml), 0o600); err != nil {
		return nil, err
	}
	return &Result{Path: p, Next: []string{
		fmt.Sprintf(`schtasks /Create /TN remotekeeper /XML "%s" /F`, p),
		"schtasks /Run /TN remotekeeper",
	}}, nil
}

func currentUser() string {
	if d, u := os.Getenv("USERDOMAIN"), os.Getenv("USERNAME"); u != "" {
		if d != "" {
			return d + `\` + u
		}
		return u
	}
	return os.Getenv("USER")
}

// utf16le encodes s as UTF-16LE with a BOM, as schtasks expects.
func utf16le(s string) []byte {
	out := []byte{0xFF, 0xFE}
	for _, r := range utf16.Encode([]rune(s)) {
		out = append(out, byte(r), byte(r>>8))
	}
	return out
}
