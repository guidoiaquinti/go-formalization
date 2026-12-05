# Independent review of `go/doc.reader.lookupType`

**Verdict: FAITHFUL**

Evidence SHA-256: `1a1c872b4a083bda5ac9fc5baef8884b3920ae18d56bfaf58295162ed3bff3a7`

The Lean theorems characterize ignored names, existing entries, and the placeholder inserted on a miss. The independent native control checked ignored names on a nil receiver, a present nil entry, placeholder initialization, repeat identity, and a nil-map panic. A pinned-Go source mutation treating a present nil entry as missing failed the exact lookup assertion.

The scoped comparison passed 51,268 profiles on Go 1.27.0, macOS/arm64, including 256 single-byte names, 12 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Physical allocator identity, allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/LookupType.lean) · [Comparison](../../../../difftest/go/doc/lookup-type/check.go) · [Reviewer control](../../../../difftest/go/doc/lookup-type/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.lookupType
```
