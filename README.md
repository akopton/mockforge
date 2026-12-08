# MockForge

MockForge is a standalone developer tool written in Go for simulating external
HTTP APIs and injecting controlled failures. The project primarily supports
learning Go, software architecture, networking, concurrency, and system design.

## Current status

MF-002 adds JSON configuration loading and validation. The executable loads
`examples/basic.json`, prints a configuration summary, and exits successfully.
It does not start an HTTP server or simulate an API yet. Loading failures are
printed to standard error and cause a nonzero exit status.

## Requirements

- Go 1.27.4 or later (as declared in `go.mod`).
- No external dependencies.

Run all commands below from the repository root. This is temporarily required
because the executable uses the relative path `examples/basic.json`; CLI argument
parsing is not implemented. Run the built executable from the repository root too.

## Run

```powershell
go run ./cmd/mockforge
```

Expected output:

```text
MockForge configuration loaded: host=127.0.0.1 port=9090 endpoints=2
```

## Build on Windows

```powershell
go build -o mockforge.exe ./cmd/mockforge
.\mockforge.exe
```

## Verify

```powershell
go fmt ./...
go build ./...
go test -v ./...
go vet ./...
go run ./cmd/mockforge
```

The config package has isolated, table-driven tests using temporary files.
The command package currently has no test files.

## Configuration

See [examples/basic.json](examples/basic.json) for two endpoint definitions.
`config.Load(path)` reads one JSON value, rejects unknown configuration fields
and trailing JSON values, then validates it without adding defaults.

- `server.host` must be nonempty and not whitespace-only.
- `server.port` must be an integer from 1 through 65535.
- `endpoints` may be empty; omitted or null endpoints are also treated as empty.
- Each endpoint requires an uppercase method: GET, POST, PUT, PATCH, DELETE,
  HEAD, or OPTIONS.
- Paths must start with `/` and contain neither `?` nor `#`.
- Method/path combinations must be unique, using exact string comparisons.
- `response.status` must be an integer from 200 through 599.
- `response.headers` is an optional string-to-string map.
- `response.body` is optional and may contain any valid JSON value.

Configuration values are not normalized. Body JSON is retained as
`json.RawMessage` rather than interpreted as configuration fields.

## Documentation

- [Product](docs/PRODUCT.md): purpose, planned capabilities, and current scope.
- [Architecture](docs/ARCHITECTURE.md): implemented structure and separate proposals.
- [Roadmap](docs/ROADMAP.md): planned releases; these are not implemented features.
- [Learning notes](docs/learning/001-project-foundation.md): Go foundation concepts.
- [Configuration learning notes](docs/learning/002-configuration-loader.md): types,
  JSON decoding, errors, and table-driven tests.

Development and learning rules are defined in [AGENTS.md](AGENTS.md).
