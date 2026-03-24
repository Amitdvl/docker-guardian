# docker-guardian

`docker-guardian` is a macOS-only local Go tool that watches host RAM pressure and root-disk usage, sends one notification per breach episode, and gracefully stops running Docker containers through the Docker SDK when thresholds are crossed.

## Behavior

- RAM monitoring uses `kqueue` `EVFILT_VM`; on current Darwin headers this is exposed as `NOTE_VM_PRESSURE`, which is the available VM-pressure warning registration.
- Disk monitoring uses `kqueue` `EVFILT_VNODE` with `NOTE_WRITE` on `/`.
- Each event triggers one real metric read and feeds a single select-based event loop.
- Breach thresholds are RAM `>= 95%` or root disk `>= 98%`.
- Recovery uses hysteresis and only re-arms after clean recovery below RAM `90%` and disk `95%`.
- The state machine uses only `StateNormal`, `StateBreached`, and `StateRecovering`.
- The current breach episode is persisted to `/tmp/docker-guardian.state`.
- Running containers with label `guardian.ignore=true` are skipped.
- Container stops are concurrent, graceful, and use a `5s` timeout.
- Notifications use bundled `terminal-notifier`; no `osascript` is used.

## Requirements

- macOS
- Go 1.26+
- Docker Desktop or a reachable local Docker socket

## Setup

```bash
make install
```

This installs:

- the binary into `~/Library/Application Support/docker-guardian/docker-guardian`
- bundled `terminal-notifier` into `~/Library/Application Support/docker-guardian/bin/terminal-notifier`
- a launch agent at `~/Library/LaunchAgents/com.docker-guardian.plist`

It also bootstraps the launch agent immediately.

## Usage

The app runs as a menu bar process under `launchd`.

- Menu bar title: `DG`
- Menu item: current monitoring state
- Menu item: current state and latest RAM/disk percentages
- Menu item: enable or disable monitoring

Logs are written to `~/Library/Logs/docker-guardian.log`.

## Dry Run

Set `DOCKER_GUARDIAN_DRY_RUN=true` in the launch agent environment before loading it if you want notifications and logging without stopping containers.

You can also override the notifier path with `DOCKER_GUARDIAN_NOTIFIER=/path/to/terminal-notifier`.

## Launchd Management

Reload after editing the plist:

```bash
launchctl bootout "gui/$(id -u)" ~/Library/LaunchAgents/com.docker-guardian.plist || true
launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.docker-guardian.plist
launchctl kickstart -k "gui/$(id -u)/com.docker-guardian"
```

Remove everything:

```bash
make uninstall
```

## Tests

```bash
make test
```
