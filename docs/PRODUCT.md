# Product

## Purpose

MockForge is a standalone Go developer tool intended to simulate external HTTP
APIs and inject controlled failures. Its primary purpose is learning Go,
architecture, networking, concurrency, reliability, and system design.
Product usefulness is secondary to understanding the implementation.

## Intended use

Developers will be able to exercise applications against predictable mock APIs
and controlled failure conditions without depending on real external services.
These capabilities are planned, not currently available.

## Implemented scope: MF-001 and MF-002

- A command-line executable that loads `examples/basic.json`, prints its server
  address and endpoint count, and exits.
- Strict JSON configuration decoding and validation in `internal/config`.
- Server and endpoint definitions, optional response headers, and arbitrary JSON
  response bodies. Definitions are loaded but not served.
- Isolated configuration tests using temporary files.
- Basic build, run, architecture, roadmap, and learning documentation.
- Standard library only, with no external dependencies.

## Planned capabilities

- Serving configured static endpoints with request matching, response headers,
  and JSON bodies.
- Controlled delays, timeouts, random failures, and malformed responses.
- Stateful scenarios and concurrent request handling.
- Configuration reload, an administrative API, OpenAPI import, and an optional UI.

See [ROADMAP.md](ROADMAP.md) for release groupings.

## Current limitations

There is no HTTP listener, request matching, response generation, fault injection,
or scenario state. Configuration uses a hardcoded relative path, so the executable
must be run from the repository root. The summary does not indicate that a server
is running.
