# 002 — Configuration Loader

Development mode: `AI_IMPLEMENTS`.

## Scope and source files

`internal/config/config.go` introduces configuration types, exported `Load`, and
unexported `validate`. `internal/config/config_test.go` tests the public API.
`examples/basic.json` defines GET /health (200) and POST /items (201), using
127.0.0.1:9090. `cmd/mockforge/main.go` loads it, handles errors, and prints a
summary. No HTTP behavior is implemented.

The MF-001 learning note records the earlier foundation; its code example and
absence of tests describe that historical increment rather than the current app.

## Structs, tags, and visibility

- `Config` holds a server value and an endpoint slice.
- `ServerConfig` holds the host string and port integer.
- `EndpointConfig` holds method, path, and a nested response value.
- `ResponseConfig` holds status, optional headers, and an optional raw JSON body.

Names starting with an uppercase letter are exported. `Load` and the types are
available to the command; `validate` remains private to its package. The special
`internal` directory also restricts which projects can import the package.

A tag such as `json:"host"` supplies metadata to `encoding/json`; it is not
executable validation. The source surrounds the tag with backticks. `omitempty`
affects encoding: empty optional fields are omitted if the struct is marshaled.
It does not make decoding validate a field.

## Slices, maps, and zero values

`[]EndpointConfig` is a slice: a length/capacity descriptor referring to an array,
not a TypeScript Array object or C# List instance. `range` provides index/value
pairs, and the value is a copy of the element.

`map[string]string` stores headers. `validate` uses a local `map[string]int` to
record first endpoint indexes. The lookup `previous, exists := seen[key]`
distinguishes an absent key from an existing key with value zero. Maps are closer
to TypeScript Map or C# Dictionary than to class fields. Nil maps can be read but
cannot be assigned entries until initialized; `make` initializes the local map.

Zero values include empty strings, zero integers, and nil slices/maps. No
constructor is required. Missing required fields fail validation through these
values. Both nil and empty endpoint slices have length zero and are accepted.

## Pointers and value semantics

`decoder.Decode(&cfg)` passes the address of `cfg`. The decoder must update the
caller's destination, so it needs a pointer to that value. Go passes arguments by
value; passing the struct itself would not provide a writable destination.

Returning `Config` copies its struct value, but slices, maps, and `RawMessage`
refer to backing storage. Such copies are not deep copies. This differs from
assuming all structs behave like independent object graphs or that every Go
struct has C# class reference semantics.

## Multiple results and explicit errors

`Load(path string) (Config, error)` returns two values. On success the error is
nil. On failure it returns `Config{}` and a non-nil error. The caller must check
the error before using the configuration.

An error is an ordinary returned value; it does not unwind the stack like a
TypeScript throw or C# exception. Each caller chooses whether to return, recover,
or terminate. Here `main` prints to stderr and calls `os.Exit(1)`; the reusable
config package never exits the process.

`fmt.Errorf("read configuration %q: %w", path, err)` adds context and retains
the underlying error. `TestLoadMissingFile` demonstrates `errors.Is` finding
`os.ErrNotExist` through that wrapper. `%v` alone would format text without
preserving an unwrap relationship.

## File I/O and strict decoding

`os.ReadFile` reads and closes the file; no manually managed handle remains.
`Load` creates a decoder over the bytes, rejects unknown struct fields, and
decodes again to require EOF. A successful first decode alone would accept a
second JSON value. Trailing whitespace is valid; trailing values or junk are not.

Private `validate` then checks the explicit rules. HTTP methods are not uppercased,
paths are not cleaned, and the host is not trimmed or replaced. `TrimSpace` only
detects a whitespace-only host. No implicit defaults are introduced.

## Why json.RawMessage

`RawMessage` is a byte slice type that retains a valid JSON value for later use.
Bodies may be objects, arrays, strings, numbers, booleans, or null. Their internal
keys are data, so unknown-field checks do not reject them.

`map[string]any` would require a body object and eagerly convert nested values.
With default decoding, numbers in `any` become `float64`, potentially losing
precision for integers such as 9007199254740993. RawMessage preserves that number,
number spelling, and internal whitespace without a type assertion tree. An absent
body is nil; an explicit null is the bytes `null`.

This does not implement sending responses. It only avoids prematurely
interpreting JSON intended for a future response writer.

## Tests

Tests are in `package config_test`, exercising exported behavior. A table defines
input cases and expected outcomes; each iteration uses `t.Run` for an independent
named subtest. `writeConfig` uses `t.TempDir` and `os.WriteFile`, so tests neither
modify the example nor depend on repository-root execution. `t.Helper` makes
helper failures point at the caller.

- `TestLoadValid`: decoded fields and trailing whitespace.
- `TestLoadInvalid`: malformed JSON, unknown fields at all configuration levels,
  trailing data, invalid fields, duplicate endpoints, and zero results on failure.
- `TestLoadMissingFile`: wrapped filesystem errors and file context.
- `TestLoadEmptyEndpoints`: empty, omitted, and null endpoint lists.
- `TestLoadMethodsAndBoundaries`: supported methods and valid boundary values.
- `TestLoadDistinctEndpoints`: same path/different method and same method/different path.
- `TestLoadOptionalResponseFields`: omitted, independent, empty, and null fields.
- `TestLoadPreservesJSONBody`: byte preservation across all JSON value categories.

## Trade-offs and limitations

A simple function is enough for one file-loading use case. An interface would
introduce indirection without an actual alternative implementation or consumer
need. Reading the full file is straightforward but has no size limit. Standard
JSON behavior permits case-insensitive struct keys and repeated object keys.
Host/path/header validation does not promise full HTTP protocol validation.
See `docs/ARCHITECTURE.md` for implemented decisions and separate future proposals.

The command temporarily requires the repository root as its working directory.
There are no CLI flags, defaults, server, matcher, response writer, delays, or
stateful scenarios.

## Understanding checks

1. Why does Decode receive &cfg while validate receives cfg?
2. How do a missing body and an explicit null body differ after decoding?
3. Why is a second Decode needed after a successful first one?
4. What does %w preserve, and how does TestLoadMissingFile demonstrate it?
5. Which fields can still share backing storage after copying Config?

## Suggested independent exercise

In a separately authorized HUMAN_IMPLEMENTS task, add a table-driven test for
the accepted minimum status code and explain the map lookup's boolean result.
Do not extend validation rules without first agreeing on their requirements.
