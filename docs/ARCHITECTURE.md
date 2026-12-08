# Architecture

## Implemented structure: MF-001 and MF-002

```text
cmd/mockforge/main.go                 Executable and loading error handling
internal/config/config.go             Configuration types, Load, private validation
internal/config/config_test.go        Public API tests using temporary files
examples/basic.json                  Example server and endpoint definitions
go.mod                               Module identity and Go version
README.md                            Build and run instructions
docs/PRODUCT.md                      Product purpose and scope
docs/ARCHITECTURE.md                  Current structure and future proposals
docs/ROADMAP.md                       Planned releases
docs/learning/                       Increment-specific learning notes
```

The implemented flow is:

```text
main -> config.Load -> read file -> decode one JSON value -> validate
     -> print summary and exit, or print error to stderr and exit with status 1
```

`cmd/mockforge` follows the Go executable directory convention. `internal/config`
is importable within the parent project tree, but Go prevents unrelated external
projects from importing it. This package has no dependency on the command.

`Config` contains `ServerConfig` and a slice of `EndpointConfig` values. Each
endpoint contains a `ResponseConfig`, whose optional headers use a map and whose
optional body uses `json.RawMessage`. JSON tags describe external field names.

`Load(path string) (Config, error)` is the only exported operation. It reads the
whole file with `os.ReadFile`, which manages file closure. A `json.Decoder` with
`DisallowUnknownFields` rejects unknown configuration fields. A second decode
must reach `io.EOF`, ensuring no second value or malformed trailing data remains.
Unknown keys inside arbitrary body objects and header maps are valid data.

Private `validate` checks host, port, methods, paths, duplicate method/path pairs,
and status ranges. Errors identify validation fields and zero-based endpoint
indexes. Underlying read/decode errors are wrapped with `%w`. Any failure returns
a zero `Config`, so callers never receive partially validated configuration.

## Decisions and limitations

- Use only the standard library and a plain function. There is one concrete
  loading operation, so a loader interface adds no useful variation yet.
- Keep validation separate from decoding for readability without creating a
  public validation API or extra packages.
- Do not normalize values or introduce defaults. Missing required scalar fields
  retain zero values and fail validation. Omitted/null endpoints are empty;
  omitted/null headers are nil. An omitted body is nil; explicit JSON `null` is
  preserved as the bytes `null`.
- Host validation only rejects empty or whitespace-only values. It does not
  perform DNS lookup, bind a socket, or enforce hostname/IP syntax.
- Path checks enforce only the specified prefix and query/fragment restrictions;
  full URL validation and canonicalization are outside this increment.
- Duplicate endpoint checks use exact method/path strings. A local map records
  the first index. No shared mutable state or synchronization is needed.
- Reading the complete file is simple but uses memory proportional to file size.
  No file size limit or reload mechanism is implemented.
- Standard `encoding/json` struct decoding matches field names case-insensitively
  and accepts duplicate object keys (later values replace or merge earlier data).
  This loader does not add a custom JSON parser. Duplicate endpoint definitions
  are separately rejected by validation.
- The returned struct is a value, but its slice, map, and raw body contain shared
  backing storage when copied; it is not an immutable deep copy.
- The example path is temporarily hardcoded. Run from the repository root.

## Proposed architecture: not implemented

A future server increment may use `net/http` and validated configuration:

```text
HTTP request -> request matching -> response writing
```

Matching rules, HTTP handling, cancellation, and shutdown are not implemented.
Later faults and scenario state will need their own design, including explicit
ownership and synchronization for any shared mutable state. These proposals do
not define new interfaces or authorize future implementation.
