# Security policy

## Reporting a vulnerability

Please report security problems privately through GitHub:
**Security → Report a vulnerability** on this repository
(<https://github.com/lets2009/ai-remote-keeper/security/advisories/new>).
Do not open a public issue for them.

We aim to reply within 7 days.

## Scope

remotekeeper is a local process supervisor. By design it:

- never reads, stores or sends credentials, tokens or session traffic;
- starts the vendors' CLIs unmodified, as the current user;
- reads (never writes) a few vendor settings files to give hints in
  `remotekeeper check`;
- writes only its own config, state, logs and service definition.

Reports that remotekeeper breaks any of these are in scope, as are problems in
the service definitions it writes and in its handling of state and log files.

Vulnerabilities in Claude Code, Copilot CLI, Antigravity or other vendor
software should go to those vendors.

## Supported versions

Only the latest release receives fixes.
