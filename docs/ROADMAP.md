# Roadmap

MF-001 and MF-002 are implemented. The v0.1 server is not implemented yet.

## Completed foundation

- MF-001: minimal executable, documentation, and build/run verification.
- MF-002: JSON configuration loading and validation, example configuration,
  tests, and minimal command integration.

## v0.1 — Static Mock Server (partially implemented)

- Endpoint configuration loading and validation: implemented in MF-002.
- Request matching: planned.
- Serving HTTP responses, headers, and JSON bodies: planned.
- Basic request logging: planned.

## v0.2 — Fault Simulation (planned)

- Delays and timeouts.
- Random failures.
- Malformed responses.

## v0.3 — Stateful Scenarios (planned)

- Sequential responses.
- Scenario state.
- Concurrent request handling.

## v0.4 — Developer Experience (planned)

- Configuration reload.
- Administrative API.
- OpenAPI import.
- Optional web interface.

Each implementation task must specify its learning mode. This roadmap does not
authorize implementing future tasks.
