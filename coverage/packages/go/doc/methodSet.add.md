# Independent review of `go/doc.methodSet.add`

**Verdict: FAITHFUL**

Evidence SHA-256: `06f90013bb8c95af6448d6e9ac3bdb01ea214f66fcd170cc295f9567263a98b1`

The Lean proof characterizes insertion, signed-level comparison, and the fresh conflict record. The independent native control checked a stored nil entry, retention of the more prominent pointer, replacement of an equal-level entry by a zeroed conflict marker, and preservation of an unrelated key. A pinned-Go source mutation treating an equal level as a lower level failed the exact conflict assertion.

The scoped comparison passed 51,268 profiles on Go 1.27.0, macOS/arm64, including 256 one-byte names, 12 boundaries and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0.

[Model](../../../../lean/GoLean/Go/Doc/MethodSetAdd.lean) · [Comparison](../../../../difftest/go/doc/method-add/check.go) · [Reviewer control](../../../../difftest/go/doc/method-add/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=methodSet.add
```
