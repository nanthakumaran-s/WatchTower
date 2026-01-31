# WatchTower

WatchTower is a production-grade, CLI-driven Detection-as-Code platform. It ingests security events, normalizes them, and matches them against versioned detection rules to generate alerts.

## Architecture

WatchTower is designed as a backend-only system with a modular architecture:

1.  **Ingest Layer**: Accepts raw JSON events and converts them into a canonical `Event` schema.
2.  **Detection Engine**: Loads YAML-based detection rules and evaluates them against normalized events.
3.  **Alerting**: Generates `Alert` objects for matched rules and persists them to a BoltDB store.
4.  **CLI**: The primary interface for all interactions (ingestion, validation, management).

## Data Flow

1.  Raw events are read from a file via `watchtower ingest`.
2.  Each event is parsed and normalized (mapping common fields like `user`, `ip_address`).
3.  The normalized event is passed to the Engine.
4.  The Engine evaluates all loaded Rules against the event.
5.  If a Rule matches, an Alert is generated.
6.  The Alert is saved to `alerts.db`.

## Detection Rules

Rules are defined in YAML format.

```yaml
id: "rule-101"
version: "1.0"
name: "High Severity Login Failure"
description: "Detects failed logins with high severity"
severity: "high"
window: 60s
threshold: 1
conditions:
  all:
    - field: "type"
      operator: "eq"
      value: "login_failed"
```

## CLI Usage

### Build
```bash
go build -o watchtower cmd/watchtower/main.go
```

### Validate Rules
```bash
./watchtower validate examples/rules
```

### Ingest Events
```bash
./watchtower ingest examples/events/sample.json --rules examples/rules
```

### List Alerts
```bash
./watchtower alerts list
```

### View Stats
```bash
./watchtower stats
```

## Design Constraints & Trade-offs

-   **Backend-Only**: No UI was built, prioritizing CLI automation.
-   **Persistence**: BoltDB is used for a single-file, zero-dependency embedded database suitable for CLI tools.
-   **State Management**: In-memory state is used for the current implementation of sliding windows, which is reset on each CLI run. For a long-running daemon, this would need external persistence (e.g., Redis).
-   **No Comments**: The codebase contains strictly zero comments to enforce self-documenting code.
