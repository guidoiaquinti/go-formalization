# Independent review of `go/doc.customizeRecv`

**Verdict: FAITHFUL**

Evidence SHA-256: `37884b6cc99aab700c6d27cd4f098b0e1fcabaabd037a6dd268c9f845bfcfc5b`

The Lean proofs cover guarded returns, receiver star selection, and signed position updates. The independent native control checked fresh function and receiver layers, preservation of shared name pointers, exact receiver positions, and invalid input guards. A pinned-Go source mutation retaining the original star for a pointer-embedded receiver failed the exact type and position assertion.

The scoped comparison passed 51,272 profiles on Go 1.27.0, macOS/arm64, including 256 single-byte names, 16 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. The original type's position call is projected, and panic payload is outside scope.

[Model](../../../../lean/GoLean/Go/Doc/CustomizeRecv.lean) · [Comparison](../../../../difftest/go/doc/customize-recv/check.go) · [Reviewer control](../../../../difftest/go/doc/customize-recv/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=customizeRecv
```
