# Contributing

Bug reports and pull requests are welcome.

## Before opening an issue

Run `remotekeeper check`, `remotekeeper status` and `remotekeeper logs <name>` and include
the output (remove private paths and host names). See
[docs/troubleshooting.md](docs/troubleshooting.md).

## Development

Requires Go (version in `go.mod`).

```sh
go vet ./...
go test ./...
./build.sh            # binaries for every OS/arch into dist/
```

Code layout:

| Path | What |
|---|---|
| `cmd/remotekeeper` | command-line interface |
| `internal/config` | YAML config and validation |
| `internal/supervisor` | per-agent runners (`claude.go`, `copilot*.go`, `agy.go`) and restart loop |
| `internal/proc` | OS-specific process start/stop and locking |
| `internal/service` | systemd / launchd / Task Scheduler definitions |
| `internal/check` | read-only pre-flight checks |
| `internal/state` | state file shared with `remotekeeper status` |

## Adding an agent

1. Add the agent name and its config rules in `internal/config`.
2. Add a runner in `internal/supervisor` (use `loop()` for process-based
   agents) and checks in `internal/check`.
3. Document the one-time setup in `docs/agents.md`.

Ground rules: run the vendor CLI unmodified, never handle the user's
credentials or traffic, and never change the vendor's settings for the user.

## Releases

Push a tag `vX.Y.Z`; CI builds every OS/arch and publishes a GitHub Release.
Update `CHANGELOG.md` first.
