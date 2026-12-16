# AI Remote Keeper

[日本語](README.ja.md) · [Docs](docs/) · [Releases](https://github.com/lets2009/ai-remote-keeper/releases)

**Keep your AI coding agents reachable.** AI Remote Keeper (`remotekeeper`) runs and watches the
*Remote Control* hosts of AI coding CLIs on Windows, macOS and Linux, so
you can drive them from the vendors' own apps — on your phone, in a browser, or
in their desktop app. It keeps your desk ready for the AI while you are away.

> Formerly *Machiuke AI* (up to v0.1).

remotekeeper is a process supervisor. It does **not** talk to any AI service, does
**not** handle your login, tokens or traffic, and does **not** modify the agent
CLIs. You sign in to each CLI yourself; remotekeeper only starts the official
binary, restarts it when it exits, and tells you what is wrong.

Not affiliated with Anthropic, GitHub, Google or any other vendor.

> **Status: early (v0.2).** The desktop app is new in v0.2.
> Claude Code: tested on Windows 11, macOS and Ubuntu 24.04.
> agy (Antigravity): tested on Windows 11; experimental elsewhere.
> Copilot CLI: experimental. Reports are welcome.

## Desktop app

AI Remote Keeper is a normal desktop app: install it, open it from your
applications menu, add a project folder, pick the AI, and it keeps the host
running. Closing the window keeps the hosts running in the tray / menu bar;
quit from the tray menu to stop them.

| OS | Download | Notes |
|---|---|---|
| macOS 13+ (Apple silicon and Intel) | `AI-Remote-Keeper-<version>-macos-universal.dmg` | Not notarized yet: the first time, right-click the app → Open |
| Windows 10/11 | `AI-Remote-Keeper-<version>-windows-amd64-setup.exe` | Installer, no administrator rights needed (a portable `.zip` is also provided) |
| Ubuntu 22.04+ / Debian 12+ | `ai-remote-keeper_<version>_amd64.deb` (or arm64) | `sudo apt install ./ai-remote-keeper_*.deb` |

The same packages also contain the `remotekeeper` command for servers and
scripts. See [docs/app.md](docs/app.md).

## Supported agents

| Agent | How remotekeeper runs it | Status |
|---|---|---|
| Claude Code | `claude remote-control` per folder, restarted on exit | supported |
| Antigravity CLI (`agy`) | makes sure `agy remote-control` daemon is running | supported (experimental) |
| OpenAI Codex CLI (`codex`) | keeps `codex remote-control` connected (pair once in the ChatGPT desktop app) | supported |
| Grok Build (`grok`) | keeps `grok agent leader` running (sign in with `grok login`) | experimental |
| GitHub Copilot CLI | `copilot` in a pseudo-terminal with incoming connections on, restarted on exit | supported on macOS / Linux (experimental) |
| Codex | — | not yet: phone control needs the ChatGPT desktop app, no CLI host mode is documented |

## Command-line version

For servers without a desktop. Download a binary from [Releases](https://github.com/lets2009/ai-remote-keeper/releases), or:

```sh
go install github.com/lets2009/ai-remote-keeper/cmd/remotekeeper@latest
```

The command is `remotekeeper`.

## Quick start

```sh
remotekeeper init          # writes ~/.config/remotekeeper/config.yaml
$EDITOR ~/.config/remotekeeper/config.yaml
remotekeeper check         # CLIs found? signed in? folders trusted?
remotekeeper run           # foreground; Ctrl-C stops every host
```

Run it as a user service so it starts at login and survives crashes:

```sh
remotekeeper service install
```

It writes the service definition and prints the commands to enable it
(details, stopping and removing: [docs/service.md](docs/service.md)):

| OS | Service | Enable with |
|---|---|---|
| Linux | systemd user unit | `systemctl --user enable --now remotekeeper.service` (+ `loginctl enable-linger` on servers) |
| macOS | LaunchAgent | `launchctl bootstrap gui/$UID ~/Library/LaunchAgents/dev.remotekeeper.plist` |
| Windows | Task Scheduler (at logon, hidden console) | `schtasks /Create /TN remotekeeper /XML <file> /F` |

Then:

```sh
remotekeeper status
remotekeeper logs <name>
```

## Configuration

```yaml
instances:
  - name: workstation          # shown in claude.ai/code
    agent: claude
    dir: ~/projects/app        # one Remote Control host per folder
    spawn: same-dir            # same-dir | worktree | session
    capacity: 8                # max concurrent sessions
    permission_mode: default   # passed to --permission-mode as-is

  - name: workstation-copilot
    agent: copilot             # macOS / Linux
    dir: ~/projects/app

  - name: workstation-agy
    agent: agy
    login_scoped: true         # agy remote-control start --session
```

All keys: [docs/configuration.md](docs/configuration.md).

Before the first run, do the one-time setup in each CLI yourself
([docs/agents.md](docs/agents.md)). remotekeeper reads these settings to warn you,
but never changes them:

- Claude Code: run `claude` in the folder and accept the workspace trust dialog.
- Copilot CLI: run `copilot` in the folder and choose "Yes, and remember this
  folder"; then open `/environments` > Incoming connections and turn on
  "Accept remote connections" and "Allow creating new sessions". Remote control
  must also be allowed for your GitHub account / organization.

## Files

| | Linux / macOS | Windows |
|---|---|---|
| Config | `~/.config/remotekeeper/config.yaml` (`$XDG_CONFIG_HOME`) | `%AppData%\remotekeeper\config.yaml` |
| State, logs | `~/.local/state/remotekeeper/` (`$XDG_STATE_HOME`) | `%LocalAppData%\remotekeeper\` |

## Documentation

- [Desktop app](docs/app.md)
- [Configuration reference](docs/configuration.md)
- [Setting up each agent](docs/agents.md)
- [Running as a service](docs/service.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Changelog](CHANGELOG.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Terms of use

You are responsible for following each vendor's terms. remotekeeper is designed to
stay inside them: every user signs in with their own account through the
vendor's own CLI, the CLI binaries run unmodified, and remotekeeper never collects,
stores or relays credentials.

## License

Apache License 2.0
