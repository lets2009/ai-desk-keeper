# Running as a service

[日本語](ja/service.md)

`remotekeeper run` works in the foreground (Ctrl-C stops every host). To start it
at login and restart it after a crash, install a per-user service:

```sh
remotekeeper check                    # fix every NG first
remotekeeper service install          # add --config <path> for a non-default config
```

`service install` only writes the definition and prints the commands to
enable it. It never enables anything by itself.

The `PATH` of the shell you run it from is saved into the definition so the
service can find `claude`, `copilot` and `agy`. If you move those CLIs, run
`remotekeeper service install` again (or set `*_path` in the config).

## Linux (systemd user unit)

Written to `~/.config/systemd/user/remotekeeper.service`.

```sh
systemctl --user daemon-reload
systemctl --user enable --now remotekeeper.service
sudo loginctl enable-linger "$USER"     # servers: keep running without a login
```

| Task | Command |
|---|---|
| status | `systemctl --user status remotekeeper` / `remotekeeper status` |
| supervisor log | `journalctl --user -u remotekeeper -f` |
| restart after editing the config | `systemctl --user restart remotekeeper` |
| stop | `systemctl --user stop remotekeeper` |
| remove | `systemctl --user disable --now remotekeeper && rm ~/.config/systemd/user/remotekeeper.service && systemctl --user daemon-reload` |

Over SSH, `systemctl --user` may need `export XDG_RUNTIME_DIR=/run/user/$(id -u)`.

## macOS (LaunchAgent)

Written to `~/Library/LaunchAgents/dev.remotekeeper.plist`; the supervisor log
goes to `~/Library/Logs/remotekeeper.log`.

```sh
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/dev.remotekeeper.plist
```

| Task | Command |
|---|---|
| status | `launchctl print gui/$(id -u)/dev.remotekeeper` / `remotekeeper status` |
| restart after editing the config | `launchctl kickstart -k gui/$(id -u)/dev.remotekeeper` |
| stop and remove | `launchctl bootout gui/$(id -u)/dev.remotekeeper && rm ~/Library/LaunchAgents/dev.remotekeeper.plist` |

If your projects live on an external disk, macOS may ask for permission the
first time a background process opens it. Answer the prompt, or the hosts
cannot start.

## Windows (Task Scheduler) — not yet tested on real machines

Written to `%LocalAppData%\remotekeeper\remotekeeper-task.xml`: runs at logon as you,
without a window (`conhost --headless`), restarted by Task Scheduler on
failure. The supervisor log goes to `%LocalAppData%\remotekeeper\remotekeeper.log`.

```bat
schtasks /Create /TN remotekeeper /XML "%LocalAppData%\remotekeeper\remotekeeper-task.xml" /F
schtasks /Run /TN remotekeeper
```

| Task | Command |
|---|---|
| status | `schtasks /Query /TN remotekeeper` / `remotekeeper status` |
| stop | `schtasks /End /TN remotekeeper` |
| remove | `schtasks /End /TN remotekeeper` then `schtasks /Delete /TN remotekeeper /F` |

The task only runs while you are logged on. Keep the PC awake (power
settings) so hosts stay reachable.

## Keeping the machine reachable

All vendors require the host machine to be awake and online. Disable sleep on
machines you want to reach from your phone.
