# Desktop app

[日本語](ja/app.md)

## Install

| OS | Package | How |
|---|---|---|
| macOS 13+ | `.dmg` (universal) | Open the dmg and drag **AI Remote Keeper** to Applications. The app is not notarized yet: the first time, right-click it and choose **Open**. |
| Windows 10/11 | `-setup.exe` | Run the installer (installs for your user only, no administrator rights; adds a Start menu entry and an uninstaller in Settings → Apps). SmartScreen may warn the first time: **More info → Run anyway**. A portable `.zip` is also available. |
| Ubuntu 22.04+ / Debian 12+ | `.deb` | `sudo apt install ./ai-remote-keeper_<version>_amd64.deb`, then open **AI Remote Keeper** from the applications menu. |

## Using it

1. **Add folder** → choose the AI, the project folder and a name (the name is
   what you will see in the vendor's app).
2. The first time, press **Fix in terminal**: a terminal opens in that folder
   running the AI's CLI. Sign in and trust the folder there
   ([what each AI needs](agents.md)). AI Remote Keeper never does this for you.
3. When the dot turns green (**Standing by**), open the vendor's app on your
   phone or in a browser and pick the host.

| Colour | Meaning |
|---|---|
| green | standing by / running |
| yellow | starting, connecting or restarting soon |
| red | needs your action — the card says what to do |
| grey | stopped |

- **Stop** keeps a host stopped, also after restarting the app; **Start**
  turns it back on.
- **Logs** shows the recent output of that host.
- **Check setup** runs the same checks as `remotekeeper check`.
- **Start at login** opens the app hidden in the tray when you log in.
- Closing the window keeps the hosts running. Use **Quit** in the tray menu to
  stop everything.

## With the command-line version

The app and the `remotekeeper` command share the same configuration file and
state. Only one of them can run the hosts at a time: if `remotekeeper run` (for
example as a service) is already running, the app shows its status read-only.
Stop the service to manage hosts from the app.
