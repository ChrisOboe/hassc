# AGENTS.md — hassc

## Commands

```sh
# Build
go build ./...

# Test (with coverage)
go test -cover ./...

# Lint
golangci-lint run

# Full CI (if Nix available)
nix flake check

# Dev shell (Go + golangci-lint + gopls)
nix develop
```

No Makefile or CI configs exist. `nix flake check` is the authoritative CI: it runs `go test -cover ./...`, `golangci-lint run ./...`, `nixpkgs-fmt --check`, and `statix check`.

## Architecture

Single Go binary (`main.go`) that presents the host as a Home Assistant device via MQTT discovery. One process = one config = one MQTT connection.

### Package dependency graph

```
main.go
 ├── internal/config      (JSON loading, validation, struct types)
 ├── internal/mqtt        (MQTT client + PublisherSubscriber interface)
 ├── internal/discovery   (HA discovery payload builder, topic helpers)
 ├── internal/button      (program-execution buttons, subscribes MQTT commands)
 ├── internal/sensor      (file-watching sensors via inotify/fsnotify)
 └── internal/dbus        (D-Bus method-call buttons, property-polling sensors)
```

All internal packages depend on `config` (for struct types) and `mqtt` (for the `PublisherSubscriber` interface). `discovery` depends only on `config`. No package depends on `main`.

### Data flow

1. `main.go` parses CLI flags, loads config via `config.Load()`, validates via `cfg.Validate()`
2. Creates MQTT client, connects, publishes discovery payload
3. Subscribes to HA birth topic for re-publish on HA restart
4. Wires three component runners: `button.ProgramRunner`, `sensor.FileWatcher`, `dbus.Manager`
5. Blocks forever on `select {}`

**MQTT topic structure** (all helpers in `internal/discovery/discovery.go`):
```
hassc/<uniqID>/availability           — LWT online/offline
hassc/<uniqID>/button/<id>/command    — button command subscription
hassc/<uniqID>/sensor/<id>/state      — sensor state publication
homeassistant/status                   — HA birth messages
homeassistant/device/<uniqID>/config  — discovery payload
```

## Key patterns

### Interface-driven testability

`internal/mqtt/interface.go` defines `PublisherSubscriber`:
```go
type PublisherSubscriber interface {
    Publish(topic string, qos byte, retained bool, payload []byte) error
    Subscribe(topic string, qos byte, handler func(topic string, payload []byte)) error
    IsConnected() bool
}
```

**Every component takes this interface**, never the concrete `*mqtt.Client`. Tests define their own `mockClient` struct implementing this interface.

### Mock client duplication

Each test file (`button_test.go`, `sensor_test.go`) defines its own `mockClient` struct with the same shape. There is no shared test helper. If adding a new component, copy the mock pattern from an existing test file — do not try to extract a shared mock.

### Config defaults via Validate()

`config.Validate()` is the single place where defaults are applied. It mutates the config in-place: sets `Name = ID` if empty, `TimeoutMs = 30000` if zero. Callers don't need to check for defaults after validation.

### Start/Stop lifecycle

- `button.ProgramRunner`: `Start()` subscribes to MQTT topic per button, returns error. No Stop method.
- `sensor.FileWatcher`: `Start()` launches background goroutine, `Stop()` closes quit channel and watcher.
- `dbus.Manager`: `Start()` launches goroutines per button/sensor, `Stop()` closes quit channel and D-Bus connections.

### Error handling

Errors from `Publish` calls are silently discarded (assigned to `_`) except in `readAndPublish` and `readProperty` which log warnings. This is intentional — MQTT publish failures are not fatal.

### Logging

Uses `log/slog` with text format to stderr. Levels used: `slog.Info` (normal operation), `slog.Warn` (recoverable), `slog.Error` (fatal/unexpected), `slog.Debug` (retry backoff).

## Gotchas

### Button execution is mutually exclusive
Buttons skip execution (`slog.Warn` and return) if a previous invocation is still running. Only `"PRESS"` payload triggers execution — everything else is silently ignored.

### File sensor publishes last non-empty line only
The entire file is read, but only the last non-empty line is published. Empty file → empty string publish. Content is published with QoS 1, retained=true (unlike README which says retained=false).

### Test timing
Tests for async components (file watcher, button execution) use `time.Sleep` with 50-500ms delays. When adding tests for async behavior, use similar sleep durations. Test files directly access unexported fields (e.g., `w.retryInterval`, `r.active`, `r.mu`).

### D-Bus Manager.Start() never returns error
Unlike `button.Start()`, `dbus.Manager.Start()` does not return an error. Subscription failures are logged but not surfaced. This is by design.

### gopls modernization hints
The codebase has several gopls hints that are intentionally unresolved:
- `interface{}` → `any` (3 locations)
- `[]byte(fmt.Sprintf(...))` → `fmt.Appendf`
- `strings.Split` → `strings.SplitSeq`

### No graceful shutdown
The process blocks on `select {}` — there's no signal handling. The only graceful shutdown mechanism is the MQTT LWT (Last Will Testament) which publishes `offline` on disconnect.

### MQTT session persistence
`SetCleanSession(false)` is used so the broker remembers subscriptions across disconnects. This is critical: without it, button command subscriptions are lost on reconnect and button presses silently fail. The `OnConnectHandler` only handles retained-message re-publishing (discovery, availability), not re-subscription.

### Go version is bleeding edge
`go.mod` specifies `go 1.26.1` which is very recent. The Nix flake uses `nixpkgs/nixos-unstable` to get a compatible Go toolchain.

## Code style

- Tabs for indentation (gofmt standard)
- JSON struct tags use snake_case
- Error wrapping: `fmt.Errorf("context: %w", err)`
- Single-return constructors, no options pattern
- Config structs use pointer receivers for mutation in Validate()
- No comments in source files (except README which serves as documentation)
