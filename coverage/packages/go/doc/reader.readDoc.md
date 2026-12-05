# Independent review of `go/doc.reader.readDoc`

**Verdict: FAITHFUL**

Evidence SHA-256: `b9b8d88d9641213a83f4b0c1481907a23e5ab3b9c80e4822a2e0cdf9f2e33fd3`

The Lean theorems characterize replacement of empty documentation, insertion of a newline before subsequent text, and failure before any document update. The independent native control checked nil comment groups, raw bytes, repeated appends, and an unchanged document after a comment panic. A pinned-Go source mutation omitting the separator failed the exact-byte assertion.

The scoped comparison passed 51,014 profiles on Go 1.27.0, macOS/arm64, including 14 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Go supplies comment formatting. Allocation, concurrency and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ReadDoc.lean) · [Comparison](../../../../difftest/go/doc/read-doc/check.go) · [Reviewer control](../../../../difftest/go/doc/read-doc/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readDoc
```
