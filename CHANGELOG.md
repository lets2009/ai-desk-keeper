# Changelog

## Unreleased

- **Windows: an old copy no longer starts next to this one.** After the
  rename, AI Desk Keeper (or Machiuke AI) left on the PC started at every
  logon as well. Both served the same folders, so one kept failing with
  "This folder is already served by a terminal `claude remote-control`", and
  quitting one left the other running. The installer now stops the old app,
  removes its logon entry, runs its uninstaller (or removes its folder,
  Start menu shortcut and uninstall entry), and keeps its settings and logs.
  The app itself also stops an old copy and removes its logon entry when it
  starts, in case the exe was replaced without the installer.
- **Windows: quitting takes seconds, not ten.** The app has no console, so
  Ctrl-Break could never reach the hosts and every stop waited 10 seconds
  before killing them. When Ctrl-Break cannot be sent the hosts (and their
  `claude`/`grok` children) are now killed at once; when it can (the
  `remotekeeper run` command) they get 3 seconds to stop by themselves.
- **Windows: no more console windows popping up.** Status checks (agy,
  Codex), the CLI checks (`--version`, `auth status`) and taskkill now run
  without a console window.
- **Windows: the hosts themselves no longer open a window.** Claude and
  Grok hosts were started with a hidden new console, but when Windows
  Terminal is the default terminal it shows a window or tab anyway (each
  restart, each new session), and closing it ended the host and dropped the
  connection. From the app the hosts now get a console with no window at
  all, which their own children (git, bash, node) share. The
  `remotekeeper run` command still shares its console, so Ctrl-Break works.
- **macOS/Linux: open sessions survive a restart.** Stopping a Claude host
  sent Ctrl-C (SIGINT) to its whole process group, so its sessions got it
  too, exited by themselves, counted as finished ("Session completed") and
  were not reattached after the restart: on the phone the conversation was
  cut. The first Ctrl-C now goes to the host alone, which stops its
  sessions itself and keeps them ("Environment preserved") to reattach
  them when it starts again; the group is forced only after 20 seconds.
- **The computer stays awake while folders stand by** (Windows and macOS;
  turn it off with "Keep the computer awake" or `allow_sleep: true`). Sleep
  dropped every connection. The display may still turn off.
- **Claude: reconnects soon after the computer wakes.** A host still
  unconnected 90 seconds after a wake from sleep is restarted, instead of
  after 15 minutes.
- **"Logs folder" button** opens the logs in the file manager, so they can
  be copied or sent.
- **Claude: an expired sign-in is noticed.** Claude Code says "Claude.ai
  login expired — run /login …" (or that the OAuth token expired or was
  revoked) without an `Error:` prefix and keeps running unconnected, so
  nothing happened. The host is now stopped, shown in red with the sign-in
  button, and you get one notification. A single session's 401 or a session
  whose title mentions /login does not count.
- **Logs stay small.** The Claude host redraws its status screen every
  second and every redraw was logged (about 50 MB a day per host). A line is
  now written again only after 30 minutes, connection changes are logged as
  one line, terminal hyperlinks are removed, and the log is moved to
  `.log.1` at 10 MB while the host runs, not only when it starts.

## 0.3.2

- **One-click fixes.** When a host needs you, its red problem box now has
  buttons that take you straight to the fix: open the CLI in a terminal to
  sign in or trust the folder, open the right settings page (for example
  Copilot settings on github.com, the Antigravity list), open the ChatGPT
  desktop app to pair Codex, or choose the CLI's location / see how to
  install it. The app decides which buttons exist; the window only sends
  the button's ID.

## 0.3.1

- **Fixes itself instead of stopping.** A settings change made running agy
  (and Codex/Copilot) watchers run an empty command (`exec: no command`) and
  agy then stopped for good; CLIs are now looked up again on every try.
- agy: after two failed starts it waits 15 minutes, then stops and starts
  the daemon by itself, again and again.
- Codex: restarts the daemon after three checks without a connection; leaves
  remote control to the ChatGPT desktop app while it is open.
- Claude: a host that stays unconnected for 15 minutes is restarted.
- A missing CLI no longer stops an instance: it keeps looking and starts
  when the CLI appears.
- agy 1.3 and later: its "Daemon state = running" answer is understood.
- Problems only you can fix (sign-in, trust, pairing) show one desktop
  notification; retries go on slowly meanwhile.

## 0.3.0

- **Renamed from AI Desk Keeper to AI Remote Keeper.** The command is now
  `remotekeeper` (was `deskkeeper`), the app is `AI Remote Keeper`, and the
  repository is `lets2009/ai-remote-keeper`. Settings are copied from
  `~/.config/deskkeeper` (or `machiuke`) on first start. Reinstall the
  background service with `remotekeeper service install`.
- **Codex CLI support** (`agent: codex`): keeps `codex remote-control` connected
  (pair once from the ChatGPT desktop app).
- **Grok Build support, experimental** (`agent: grok`): keeps
  `grok agent leader` running; sign in once with `grok login`.
- CLIs that are not on PATH are also looked for in usual install folders.

- agy: explain that remote conversations start in the home folder and the
  working folder should be named at the start (app note and docs).

## 0.2.0

- **Renamed from Machiuke AI to AI Desk Keeper.** The command is now
  `deskkeeper` (was `machiuke`) and the repository is
  `lets2009/ai-desk-keeper`. Settings are copied from the old location
  (`machiuke/config.yaml`) automatically on first start. If you installed the
  old command as a service, remove that service and run
  `deskkeeper service install` again.
- **Desktop app (AI Desk Keeper)** for macOS, Windows and Linux: add folders,
  pick the AI, start/stop, see status, problems and logs; tray / menu bar icon;
  start at login; "Fix in terminal" opens the agent CLI for one-time setup.
- Packages: macOS .dmg (universal), Windows installer (per-user, no admin) and .zip, Linux .deb and .tar.gz.
- Supervisor can now start and stop hosts one by one (shared by the app and
  `deskkeeper run`).
- The app shows when an agent CLI is missing and lets you choose its
  executable; save errors and common problems are shown in Japanese or
  English.
- "Must be logged in" and similar errors are treated as needing your action
  (slow retries, clear hint) instead of a fast restart loop.
- agy: logs its answers; stops calling `start` after repeated failures (no
  piled-up daemons); on Windows, where `agy remote-control status` can be
  wrong, trusts agy's own "daemon started". Docs note that remote control
  depends on the Google account (Workspace accounts may need admin approval).
- Japanese translations of all docs (`docs/ja/`).

## 0.1.1 (as Machiuke AI)

- Documentation: configuration reference, per-agent setup, services,
  troubleshooting, Japanese README, security policy, contributing guide,
  issue templates.

## 0.1.0 (as Machiuke AI)

First release.

- Supervise Claude Code (`claude remote-control`), GitHub Copilot CLI
  (macOS/Linux, in a pseudo-terminal) and Antigravity CLI (`agy`) hosts.
- Restart with backoff; slow retries when the user must act.
- `init`, `check`, `run`, `status`, `logs`, `service install`.
- Services: systemd (Linux), launchd (macOS), Task Scheduler (Windows).
- Builds for Linux, macOS and Windows on amd64 and arm64.
