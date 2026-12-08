# MockForge

MockForge is a standalone developer tool written in Go for simulating external
HTTP APIs and injecting controlled failures. The project primarily supports
learning Go, software architecture, networking, concurrency, and system design.

## Current status

MF-001 provides only the project foundation. The executable prints
`MockForge starting...` and exits successfully. It does not start an HTTP server
or simulate an API yet.

## Requirements

- Go 1.27.4 or later (as declared in `go.mod`).
- No external dependencies.

Run all commands below from the repository root.

## Run

```powershell
go run ./cmd/mockforge
```

Expected output:

```text
MockForge starting...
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
go test ./...
go vet ./...
go run ./cmd/mockforge
```

There are currently no test files; `go test` checks that the package compiles
and reports `[no test files]`.

## Documentation

- [Product](docs/PRODUCT.md): purpose, planned capabilities, and current scope.
- [Architecture](docs/ARCHITECTURE.md): implemented structure and separate proposals.
- [Roadmap](docs/ROADMAP.md): planned releases; these are not implemented features.
- [Learning notes](docs/learning/001-project-foundation.md): Go foundation concepts.

Development and learning rules are defined in [AGENTS.md](AGENTS.md).
