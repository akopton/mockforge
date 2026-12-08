# 001 — Project Foundation

Development mode: `AI_IMPLEMENTS`.

## Learning objective

Understand a minimal Go executable, module identity, package organization, and
the basic build and verification commands before introducing HTTP behavior.

## Entry point

`cmd/mockforge/main.go` contains:

```go
package main

import "fmt"

func main() {
    fmt.Println("MockForge starting...")
}
```

`package main` identifies an executable package. `func main()` is its entry point:
it takes no arguments and returns no value. Returning normally ends this program
successfully. It does not need an explicit `os.Exit(0)`.

`fmt.Println` writes a line to standard output. There is no HTTP server behind
the message, and the process does not stay running.

## Modules, packages, and imports

`go.mod` declares the module path `github.com/aleksander.kopton/mockforge` and
Go version `1.27.4`. A module groups packages; a directory normally contains one
package. Source filenames do not define package identity.

Imports are declared per file. `import "fmt"` refers to a standard library
package, and `fmt.Println` selects its exported function. Exported Go identifiers
start with an uppercase letter. Unused imports cause compilation errors.

`cmd` is a convention, not a required Go keyword or directory. No `internal`
directory or reusable package is needed for this increment.

## Commands

Run these commands from the repository root:

| Command | Purpose |
| --- | --- |
| `go run ./cmd/mockforge` | Compile and run the command without keeping a named executable in the project. |
| `go build -o mockforge.exe ./cmd/mockforge` | Produce a reusable Windows executable without running it. |
| `go fmt ./...` | Apply Go's standard source formatting to packages in this module. |
| `go build ./...` | Check that all matched packages build. |
| `go test ./...` | Build packages and run discovered tests; currently reports no test files. |
| `go vet ./...` | Perform static checks for suspicious code; it is not a correctness proof. |

The `./...` package pattern includes packages below the current directory.
This increment introduces no automated test cases.

## Comparison with TypeScript and C#

- TypeScript commonly uses `package.json`, a compiler configuration, and a Node.js
  runtime. Here, `go.mod` identifies the module, and `go build` produces an
  executable that does not require Node.js.
- C# commonly uses a `.csproj` file, namespaces, and a `Main` method or top-level
  statements. Go uses a package-level `main` function without a containing class.
- A Go package is organized around a directory; it is not a C# namespace or a
  TypeScript file that explicitly exports each public declaration.
- Go imports are file-specific, and capitalization controls exported names.
- Go source formatting is standardized by the toolchain rather than chosen
  through a project-specific formatter configuration.

## Deliberately deferred

HTTP serving, configuration, request matching, responses, faults, state,
concurrency, interfaces, and helper packages are outside MF-001.

## Understanding checks

1. What is the difference between a module and a package?
2. Why does this executable use `package main` and `func main()`?
3. Is `cmd/mockforge` required by the Go compiler?
4. How does `go run` differ from `go build`?
5. What does a successful `go test` with `[no test files]` actually establish?

## Suggested independent exercise

In a separately authorized `HUMAN_IMPLEMENTS` task, extend the startup message
with a local version constant. Explain the difference between `const` and `var`,
then run the same verification commands. This exercise is not implemented here.
