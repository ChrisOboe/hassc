# hassc — Home Assistant Sensor/Control

A Go application that presents the host as a device in
[Home Assistant](https://www.home-assistant.io/) via the
[MQTT integration](https://www.home-assistant.io/integrations/mqtt/).

Uses Nix flakes for dev environment, builds, and tests (`nix flake check`).
Logs via `slog` to stderr.

## Features

- **Program execution** — run programs with arguments, exposed as MQTT buttons
- **File monitoring** — watch files via inotify, expose content as MQTT sensors
- **MQTT discovery** — device discovery (single topic) with auto-reconnect
- **Availability** — LWT + periodic online, birth re-publish on HA restart
- Planned: D-Bus method call buttons, D-Bus property sensors, file watcher process

## Project layout

```
hassc/
  go.mod
  go.sum
  main.go                # entry point: parse flags, load config, wire components, run
  internal/
    config/
      config.go          # config struct, JSON loading, validation
      config_test.go
    mqtt/
      client.go          # MQTT connect/reconnect, publish, subscribe, LWT
      interface.go       # PublisherSubscriber interface for testability
      client_test.go
    discovery/
      discovery.go       # HA device discovery payload, topic helpers
      discovery_test.go
    button/
      program.go         # program execution buttons via MQTT
      button_test.go
    sensor/
      file.go            # file content sensors via inotify
      sensor_test.go
  examples/
    config.json          # comprehensive example configuration
  flake.nix              # dev shell, build, nix flake check (go test -cover + golangci-lint)
  .golangci.yml          # linter configuration
```

## Usage

```
hassc -config /etc/hassc.json [-broker localhost] [-port 1883] [-username ""] [-password ""] [-tls=false]
```

CLI flags override config file MQTT settings.

## Configuration

See [examples/config.json](examples/config.json) for a complete example.

```jsonc
{
  "mqtt": {
    "broker":     "localhost",
    "port":       1883,
    "username":   "",
    "password":   "",
    "tls":        false,
    "client_id":  "hassc-{hostname}"
  },
  "device": {
    "unique_id":  "chump",
    "name":       "chump"
  },
  "topic_prefix": "hassc",
  "buttons": [
    {
      "id":         "reboot",
      "name":       "Reboot",
      "program":    "/run/current-system/sw/bin/systemctl",
      "args":       ["reboot"],
      "timeout_ms": 30000
    }
  ],
  "file_sensors": [
    {
      "id":   "load_avg",
      "name": "Load Average",
      "path": "/proc/loadavg"
    }
  ]
}
```

- `mqtt.*` fields can be overridden by CLI flags
- `device.unique_id` and `device.name` default to hostname if omitted
- `topic_prefix` defaults to `"hassc"` if omitted
- Button `id` and sensor `id` must be alphanumeric + dash + underscore only
- Button `timeout_ms` defaults to 30000 (30 seconds) if omitted
- Button `name` defaults to `id` if omitted
- File sensor `name` defaults to `id` if omitted
- File sensor content: reads the entire file, publishes the last non-empty line

## MQTT Architecture

### Topics

```
hassc/<device_id>/availability                     # online/offline LWT
hassc/<device_id>/button/<id>/command              # button press commands
hassc/<device_id>/sensor/<id>/state                # file sensor state
hassc/<device_id>/sensor/<button_id>_state         # button stdout output
hassc/<device_id>/sensor/<button_id>_exit_code/state  # button exit code
homeassistant/status                                # HA birth messages
homeassistant/device/<device_id>/config             # device discovery payload
```

### Publication mode

- Button commands: subscribe QoS 1 (at least once)
- Sensor state: publish QoS 1 (at least once), retained=false
- Discovery: publish QoS 1, retained=true
- Availability: publish QoS 1, retained=true

### Reconnection

- Auto-reconnect with exponential backoff (1s to 5min) via paho's built-in reconnect
- Discovery topic is re-published on reconnect
- LWT publishes `offline` on disconnect

### Availability

- LWT sets `offline` on unexpected disconnect
- `online` is published on connection and every 5 minutes
- HA birth subscription: re-publishes discovery when HA sends `online` to `homeassistant/status`

## Button behavior

- Button press (`PRESS` payload) triggers program execution via `os/exec`
- Only `PRESS` is recognized; other payloads are ignored
- While a program is running, additional presses are skipped (debounced)
- Exit code is published as a sensor entity (`<button_id>_exit_code`)
- Stdout is captured and published as a sensor entity (`<button_id>_state`), one line per message
- Programs are killed on timeout (default 30s, configurable per button)

## File sensor behavior

- Watched via inotify (`fsnotify`)
- Full file is read on any change event, last non-empty line is published
- If file does not exist at startup, retries with the configured retry interval (default 5s)
- If file is deleted, the watch is retried

## Development

```sh
nix develop         # enter dev shell (Go + golangci-lint)
go test -cover ./... # run tests with coverage
golangci-lint run    # run linter
nix flake check      # run the check phase (go test -cover + golangci-lint)
```

## Decision Log

| # | Topic | Decision |
|---|-------|----------|
| 1 | Go module path | `github.com/ChrisOboe/hassc` |
| 2 | Config file path | `-config` CLI flag |
| 3 | MQTT connection | CLI flags override config file |
| 4 | Device identity | Configurable in config file (`device.unique_id`, `device.name`) |
| 5 | Single binary | One process = one config = one MQTT connection |
| 6 | Topic namespace | Fixed prefix `hassc/<device_id>/` |
| 7 | Button whitelist | No whitelist — config controls executables |
| 8 | Button stdout | Captured and published as sensor entities |
| 9 | Button concurrency | Skipped while running (one-at-a-time) |
| 10 | File sensor read mode | Full file, last non-empty line (initially) |
| 11 | File sensor missing | Retry watch with configurable interval |
| 12 | Logging | slog, text format to stderr |
| 13 | MQTT resilience | Auto-reconnect, re-publish discovery |
| 14 | Graceful shutdown | No — use LWT only |
| 15 | Availability | LWT + periodic online (5 min) + birth re-publish |
| 16 | Go version | nixpkgs go (stable) |
| 17 | D-Bus library | `github.com/godbus/dbus/v5` |
| 18 | inotify library | `github.com/fsnotify/fsnotify` |
| 19 | Test coverage | 100% target for all internal packages |
| 20 | MQTT QoS | QoS 1 (at least once) |
| 21 | D-Bus buttons | Deferred to later milestone |
| 22 | D-Bus sensors | Deferred to later milestone |
| 23 | File watcher process | Deferred to later milestone |
