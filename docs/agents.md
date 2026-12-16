# Setting up each agent

[日本語](ja/agents.md)

remotekeeper only starts the official CLIs. Do this one-time setup yourself, in a
normal terminal, as the same OS user that will run remotekeeper. Then run
`remotekeeper check`.

## Claude Code

Requirements: Claude Code installed and signed in with a claude.ai
subscription (Remote Control is not available with API-key sign-in).

1. Sign in: run `claude` and use `/login`. `remotekeeper check` shows the sign-in
   method and when the login expires.
2. Trust each folder: run `claude` once in every `dir` you configure and
   accept the workspace trust dialog. A folder inside an already trusted
   folder is trusted too.
3. Add an instance:
   ```yaml
   - name: my-laptop
     agent: claude
     dir: ~/projects/app
   ```
4. `remotekeeper run`, then open <https://claude.ai/code> or the Claude mobile app
   and pick the host named `my-laptop`.

Notes

- One host per folder. Two instances with the same `dir` are rejected.
- `remotekeeper status` shows sessions in use / capacity (for example `2/8`).
- When the host stops, its sessions stop too. remotekeeper restarts the host;
  `claude remote-control --continue` style reattaching is not used, new
  sessions start fresh.

## GitHub Copilot CLI (macOS / Linux, experimental)

Requirements: Copilot CLI installed, a Copilot plan, and remote control
allowed for your account/organization. Remote control only works for an
interactive session, so remotekeeper runs `copilot` inside a pseudo-terminal.

1. Sign in: `copilot login` (or a `COPILOT_GITHUB_TOKEN` / `GH_TOKEN`
   environment variable, or a signed-in `gh`).
2. Run `copilot` in the folder and choose **"Yes, and remember this folder"**.
   remotekeeper stops the instance and tells you if the trust question appears.
3. In the same session open `/environments`, switch to **Incoming
   connections** and turn on:
   - **Accept remote connections**
   - **Allow creating new sessions** (so you can start sessions from your phone)
4. Add an instance:
   ```yaml
   - name: my-laptop-copilot
     agent: copilot
     dir: ~/projects/app
   ```
5. `remotekeeper run`, then open github.com (Agents / Recent agent sessions) or
   GitHub Mobile.

If Copilot reports *"GitHub environment hosting is disabled by remote-control
policy"*, remote control is not allowed for your account or organization.
Check your Copilot settings on github.com (an organization admin may need to
allow session storage / remote control). remotekeeper cannot change this.

## Antigravity CLI (agy, experimental)

agy runs its own remote-control daemon. remotekeeper checks it every minute and
runs `agy remote-control start --name <name>` when it is not running.

1. Install agy and sign in.
2. Run `agy remote-control start` once by hand to see whether it needs
   anything (sign-in, permissions), then `agy remote-control stop` if you
   want remotekeeper to manage it.
3. Add an instance:
   ```yaml
   - name: my-laptop-agy
     agent: agy
     login_scoped: true   # optional
   ```

Notes from testing (Windows, agy 1.5):

- Remote control depends on the account. A personal Google account worked;
  a Google Workspace account answered "Remote control is not enabled for your
  account" (an administrator has to allow it). Run `agy`, type
  `/remote-control`, and agy tells you why it cannot connect.
- agy's daemon is one per computer and has no folder setting. A remote
  conversation starts in your home folder with no workspace; tell the agent
  which folder to work in at the start (for example "work in D:\\projects\\app").
- Use the same Google account in agy and in the browser where you open
  antigravity.google.com.
- Without administrator rights, agy registers the daemon to start at log-in
  instead of at boot. On Windows `agy remote-control status` may not report
  the daemon state at all; AI Remote Keeper then shows it as running and you can
  confirm it in the antigravity.google.com list.

## Not supported yet

| Agent | Why |
|---|---|
| Codex | Phone control requires the ChatGPT desktop app on macOS/Windows; no documented CLI host mode. |
| Gemini CLI | No official remote control. |

## Terms

Each user signs in with their own account through the vendor's own CLI, and
the CLI binaries run unmodified. remotekeeper never reads, stores or relays
credentials or session traffic. You remain responsible for following each
vendor's terms.
