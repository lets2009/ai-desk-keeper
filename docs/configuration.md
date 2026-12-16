# Configuration reference

[日本語](ja/configuration.md)

`remotekeeper` reads one YAML file. Create a sample with `remotekeeper init`.

| OS | Default path |
|---|---|
| Linux / macOS | `~/.config/remotekeeper/config.yaml` (`$XDG_CONFIG_HOME/remotekeeper/config.yaml`) |
| Windows | `%AppData%\remotekeeper\config.yaml` |

Every command accepts `--config <path>` to use another file.
Unknown keys are rejected, so typos are reported instead of ignored.

## Top level

| Key | Type | Default | Meaning |
|---|---|---|---|
| `claude_path` | path | looked up in `PATH` | Claude Code binary |
| `copilot_path` | path | looked up in `PATH` | GitHub Copilot CLI binary |
| `agy_path` | path | looked up in `PATH` | Antigravity CLI binary |
| `instances` | list | — (required) | Hosts to keep running, see below |

Set the `*_path` keys when the CLI is not in the `PATH` of the service
(for example a user-local install under a background service).

## Instances

Common keys:

| Key | Type | Required | Meaning |
|---|---|---|---|
| `name` | string | yes | Unique. Letters, digits, `.`, `_`, `-` (max 64). Shown in the vendor's app for Claude Code and agy. |
| `agent` | `claude` \| `copilot` \| `agy` | yes | Which CLI to run |
| `disabled` | bool | no | Keep the entry but do not run it |

### `agent: claude`

Runs `claude remote-control` in `dir`.

| Key | Type | Default | Passed as |
|---|---|---|---|
| `dir` | path | — (required) | working directory. Absolute, or starting with `~/` |
| `spawn` | `same-dir` \| `worktree` \| `session` | `same-dir` | `--spawn=` |
| `capacity` | integer | Claude's default | `--capacity=` (max concurrent sessions) |
| `permission_mode` | string | Claude's default | `--permission-mode` (`acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk`, `plan`) |
| `extra_args` | list of strings | none | appended as-is |

Rule: one enabled Claude instance per folder (Claude Code registers one
Remote Control host per folder). Use git worktrees if you want several hosts
for the same repository.

### `agent: copilot` (macOS / Linux)

Runs `copilot` inside a pseudo-terminal in `dir`.

| Key | Type | Default | Meaning |
|---|---|---|---|
| `dir` | path | — (required) | working directory |
| `extra_args` | list of strings | none | appended to `copilot` |

Rule: at most one enabled Copilot instance (incoming connections are a
per-machine setting). Not supported on Windows yet.

### `agent: agy`

Makes sure the `agy remote-control` daemon is running.

| Key | Type | Default | Meaning |
|---|---|---|---|
| `login_scoped` | bool | `false` | start with `--session` (stops at logout instead of starting at boot) |

Rule: at most one enabled agy instance. `dir`, `capacity` and other Claude
keys are not allowed. remotekeeper never stops the agy daemon; use
`agy remote-control stop` for that.

## Example

```yaml
claude_path: ~/.local/bin/claude

instances:
  - name: workstation
    agent: claude
    dir: ~/projects/app
    capacity: 8
    permission_mode: default

  - name: workstation-review
    agent: claude
    dir: ~/projects/app-review      # a git worktree of the same repository
    spawn: worktree

  - name: workstation-copilot
    agent: copilot
    dir: ~/projects/app

  - name: workstation-agy
    agent: agy
    login_scoped: true

  - name: old-host
    agent: claude
    dir: ~/projects/legacy
    disabled: true
```

## State and logs

| OS | Path |
|---|---|
| Linux / macOS | `~/.local/state/remotekeeper/` (`$XDG_STATE_HOME/remotekeeper/`) |
| Windows | `%LocalAppData%\remotekeeper\` |

- `state.json` — what `remotekeeper status` shows
- `logs/<name>.log` — cleaned output of each instance (rotated to `.log.1` at 10 MB)
- `supervisor.lock` — prevents two `remotekeeper run` at once

## Restart behaviour

- After an exit, wait 5 s, then 10 s, 20 s … up to 5 minutes.
- If the process had been running for 10 minutes, the wait resets to 5 s.
- When the output shows a problem only you can fix (folder not trusted,
  not signed in, remote control disabled by policy), the instance is marked
  `error` and retried every 5 minutes.
