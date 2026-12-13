# AI Desk Keeper

[日本語](README.ja.md) · [Docs](docs/) · [Releases](https://github.com/lets2009/ai-desk-keeper/releases)

**Keep your AI coding agents reachable.** AI Desk Keeper (`deskkeeper`) runs and watches the
*Remote Control* hosts of AI coding CLIs on Windows, macOS and Linux, so
you can drive them from the vendors' own apps — on your phone, in a browser, or
in their desktop app. It keeps your desk ready for the AI while you are away.

> Formerly *Machiuke AI* (up to v0.1).

deskkeeper is a process supervisor. It does **not** talk to any AI service, does
**not** handle your login, tokens or traffic, and does **not** modify the agent
CLIs. You sign in to each CLI yourself; deskkeeper only starts the official
binary, restarts it when it exits, and tells you what is wrong.

Not affiliated with Anthropic, GitHub, Google or any other vendor.

> **Status: early (v0.2).** The desktop app is new in v0.2.
> Claude Code: tested on Windows 11, macOS and Ubuntu 24.04.
> agy (Antigravity): tested on Windows 11; experimental elsewhere.
> Copilot CLI: experimental. Reports are welcome.

## Desktop app

AI Desk Keeper is a normal desktop app: install it, open it from your
applications menu, add a project folder, pick the AI, and it keeps the host
running. Closing the window keeps the hosts running in the tray / menu bar;
quit from the tray menu to stop them.

| OS | Download | Notes |
|---|---|---|
| macOS 13+ (Apple silicon and Intel) | `AI-Desk-Keeper-<version>-macos-universal.dmg` | Not notarized yet: the first time, right-click the app → Open |
| Windows 10/11 | `AI-Desk-Keeper-<version>-windows-amd64-setup.exe` | Installer, no administrator rights needed (a portable `.zip` is also provided) |
| Ubuntu 22.04+ / Debian 12+ | `ai-desk-keeper_<version>_amd64.deb` (or arm64) | `sudo apt install ./ai-desk-keeper_*.deb` |

The same packages also contain the `deskkeeper` command for servers and
scripts. See [docs/app.md](docs/app.md).

## Supported agents

| Agent | How deskkeeper runs it | Status |
|---|---|---|
| Claude Code | `claude remote-control` per folder, restarted on exit | supported |
| Antigravity CLI (`agy`) | makes sure `agy remote-control` daemon is running | supported (experimental) |
| GitHub Copilot CLI | `copilot` in a pseudo-terminal with incoming connections on, restarted on exit | supported on macOS / Linux (experimental) |
| Codex | — | not yet: phone control needs the ChatGPT desktop app, no CLI host mode is documented |

## Command-line version

For servers without a desktop. Download a binary from [Releases](https://github.com/lets2009/ai-desk-keeper/releases), or:

```sh
go install github.com/lets2009/ai-desk-keeper/cmd/deskkeeper@latest
```

The command is `deskkeeper`.

## Quick start

```sh
deskkeeper init          # writes ~/.config/deskkeeper/config.yaml
$EDITOR ~/.config/deskkeeper/config.yaml
deskkeeper check         # CLIs found? signed in? folders trusted?
deskkeeper run           # foreground; Ctrl-C stops every host
```

Run it as a user service so it starts at login and survives crashes:

```sh
deskkeeper service install
```

It writes the service definition and prints the commands to enable it
(details, stopping and removing: [docs/service.md](docs/service.md)):

| OS | Service | Enable with |
|---|---|---|
| Linux | systemd user unit | `systemctl --user enable --now deskkeeper.service` (+ `loginctl enable-linger` on servers) |
| macOS | LaunchAgent | `launchctl bootstrap gui/$UID ~/Library/LaunchAgents/dev.deskkeeper.plist` |
| Windows | Task Scheduler (at logon, hidden console) | `schtasks /Create /TN deskkeeper /XML <file> /F` |

Then:

```sh
deskkeeper status
deskkeeper logs <name>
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
([docs/agents.md](docs/agents.md)). deskkeeper reads these settings to warn you,
but never changes them:

- Claude Code: run `claude` in the folder and accept the workspace trust dialog.
- Copilot CLI: run `copilot` in the folder and choose "Yes, and remember this
  folder"; then open `/environments` > Incoming connections and turn on
  "Accept remote connections" and "Allow creating new sessions". Remote control
  must also be allowed for your GitHub account / organization.

## Files

| | Linux / macOS | Windows |
|---|---|---|
| Config | `~/.config/deskkeeper/config.yaml` (`$XDG_CONFIG_HOME`) | `%AppData%\deskkeeper\config.yaml` |
| State, logs | `~/.local/state/deskkeeper/` (`$XDG_STATE_HOME`) | `%LocalAppData%\deskkeeper\` |

## Documentation

- [Desktop app](docs/app.md)
- [Configuration reference](docs/configuration.md)
- [Setting up each agent](docs/agents.md)
- [Running as a service](docs/service.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Changelog](CHANGELOG.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Terms of use

You are responsible for following each vendor's terms. deskkeeper is designed to
stay inside them: every user signs in with their own account through the
vendor's own CLI, the CLI binaries run unmodified, and deskkeeper never collects,
stores or relays credentials.

## License

Apache License 2.0
