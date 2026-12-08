# Architecture

## Implemented structure: MF-001

```text
cmd/mockforge/main.go                 Executable entry point
go.mod                               Module identity and Go version
README.md                            Build and run instructions
docs/PRODUCT.md                      Product purpose and scope
docs/ARCHITECTURE.md                  Current structure and future proposals
docs/ROADMAP.md                       Planned releases
docs/learning/001-project-foundation.md
                                     Foundation learning notes
```

The only Go package is `main` in `cmd/mockforge`. Its `main` function calls
`fmt.Println` from the standard library and returns. There is no application
framework, dependency injection, background work, or long-lived resource.

`cmd/mockforge` follows a common Go convention for an executable. Go does not
require this directory name. Using it gives the command a clear location without
creating speculative library packages.

## Proposed architecture: not implemented

The first server increment may use the standard library's `net/http`. A possible
request flow is:

```text
HTTP request -> request matching -> response writing
```

Configuration loading could prepare endpoint definitions before serving requests.
Later releases could extend request handling with fault behavior and scenario
state. Shared mutable state would require an explicit concurrency design when
introduced.

These are responsibilities to explore, not committed package names or interfaces.
Configuration format, matching rules, state ownership, cancellation, and shutdown
behavior remain undecided.

## Decisions and trade-offs

- Use one entry point and the standard library: less code to understand and no
  dependency management overhead.
- Keep the executable in `cmd/mockforge`: a conventional location at the cost of
  one extra directory level.
- Defer reusable packages and interfaces until concrete behavior requires them:
  future refactoring may be necessary, but current abstractions stay minimal.
- Do not add a test for a single fixed print statement. There are no test files
  in this increment; build, run, formatting, and vet checks verify the foundation.
