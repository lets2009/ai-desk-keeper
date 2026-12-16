# Troubleshooting

[日本語](ja/troubleshooting.md)

Start with:

```sh
remotekeeper check          # prerequisites
remotekeeper status         # what the supervisor sees now
remotekeeper logs <name>    # recent output of one instance (-n 100 for more)
```

## What remotekeeper fixes by itself

remotekeeper keeps trying; it does not give up after a few failures.

- **CLI not found** (also after you change the settings): it looks for the
  CLI again on every try, in PATH and the usual install folders, and starts
  it as soon as it is there.
- **Claude host not connected for 15 minutes**: the host is restarted.
- **agy daemon that does not come up**: after two failed starts, it waits
  15 minutes, then stops agy's daemon and starts it again (and repeats).
- **Codex not connected three checks in a row**: `codex remote-control stop`,
  then start again. While the ChatGPT desktop app is open, Codex remote
  control is left to the app.
- **Problems only you can fix** (sign-in, folder trust, pairing): you get
  one desktop notification (macOS, and Linux with `notify-send`); retries go
  on slowly, so the host comes back by itself once you have fixed it.

## `remotekeeper check` reports NG

| Message | Fix |
|---|---|
| `` `claude` not found in PATH`` (or copilot / agy) | Install the CLI, or set `claude_path` / `copilot_path` / `agy_path` in the config |
| `not signed in: run claude and use /login` | Run `claude`, `/login` |
| `<dir> is not trusted yet` (Claude) | Run `claude` in that folder once and accept the trust dialog |
| `folder not found` | Create the folder or fix `dir` |
| `incoming connections are off` (Copilot) | `copilot` → `/environments` → Incoming connections → Accept remote connections = On |
| `<dir> is not trusted yet` (Copilot) | Run `copilot` there and choose "Yes, and remember this folder" |
| `copilot instances are not supported on Windows yet` | Use macOS/Linux for Copilot, or set `disabled: true` |
| `` `agy remote-control status` failed`` | Run it by hand to see the error |

Lines marked `--` are notes, not failures.

## `remotekeeper status` columns

| STATUS | Meaning |
|---|---|
| `starting` | process launched, no status yet |
| `connecting` | Claude is connecting or reconnecting |
| `connected` | Claude host is registered; usable from the app |
| `running` | Copilot process is up / agy daemon reports running |
| `backoff` | exited; waiting before the next start (see "retry in") |
| `error` | needs your action; DETAIL shows what to do; retried every 5 min |
| `stopped` | supervisor stopped it |
| `disabled` | `disabled: true` in the config |
| `unknown` | the supervisor is not running, values are from its last run |

`SESSIONS` (Claude only) is sessions in use / capacity. `RESTARTS` counts
unexpected exits since the supervisor started.

## Common problems

**The host does not appear in the app.** Check `remotekeeper status`. If it is
`connected`, sign in to the app with the same account as the CLI.

**"supervisor: NOT running".** Start `remotekeeper run`, or check the service
(see [service.md](service.md)).

**"another `remotekeeper run` is already running".** Only one supervisor per user
and state directory. Stop the other one (for example the service) first.

**Same folder used twice.** Claude Code allows one Remote Control host per
folder; use a git worktree for a second host.

**Copilot: "disabled by remote-control policy".** Remote control is not allowed
for your GitHub account or organization; see [agents.md](agents.md#github-copilot-cli-macos--linux-experimental).

**Works in a terminal but not as a service.** The service has a different
`PATH` or environment. Re-run `remotekeeper service install` from a shell where the
CLIs work, or set the `*_path` keys.

**Login expired.** Hosts stop with a sign-in error and are retried every 5
minutes. Sign in again in a terminal; remotekeeper picks it up on the next retry.

## Reporting a bug

Open an issue with your OS, `remotekeeper version`, the agent CLI version, the
output of `remotekeeper check` and `remotekeeper status`, and the relevant part of
`remotekeeper logs <name>`. Remove anything private (paths, host names) first.
