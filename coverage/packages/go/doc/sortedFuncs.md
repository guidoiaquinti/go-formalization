# Independent review of `go/doc.sortedFuncs`

**Verdict: FAITHFUL**

Evidence SHA-256: `a6740a22a686b55c14cce13c06ddb90e882cb5c0a68e1e2b8a06784de4f309bf`

The Lean proofs cover method selection and raw-byte name ordering, abstracting map enumeration and tie order. The independent native control checked conflict entries, Unicode exported and unexported embedded receivers, forced inclusion, and fresh result storage. A pinned-Go source mutation omitting receiver star removal failed the exact pointer assertion.

The scoped comparison passed 51,010 profiles on Go 1.27.0, macOS/arm64, including ten fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Equal-name ties, allocation behavior and panic payloads are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/SortedFuncs.lean) · [Comparison](../../../../difftest/go/doc/sorted-funcs/check.go) · [Reviewer control](../../../../difftest/go/doc/sorted-funcs/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=sortedFuncs
```
