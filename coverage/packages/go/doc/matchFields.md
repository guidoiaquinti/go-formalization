# Independent review of `go/doc.matchFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `c7967a4f6d3d97c48a0f2ddfdeaf68b4b8c64c5dc20c7a0fece1aa91028b990e`

The theorem identifies the ordered name bytes observed by the callback through the first decisive result, including acceptance, exhaustion, and a reached panic. The native control checked raw name bytes, anonymous fields, early termination before a nil entry, and the callback trace before a reached nil field. A pinned-Go source mutation skipping nil fields failed the expected panic assertion.

The scoped comparison passed 51,012 profiles on Go 1.27.0, macOS/arm64, including 12 boundaries and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Callbacks that mutate the traversed AST and panic payloads are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/MatchFields.lean) · [Comparison](../../../../difftest/go/doc/match-fields/check.go) · [Reviewer control](../../../../difftest/go/doc/match-fields/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=matchFields
```
