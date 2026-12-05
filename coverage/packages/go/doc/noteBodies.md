# Independent review of `go/doc.noteBodies`

**Verdict: FAITHFUL**

Evidence SHA-256: `17aaafc25ed7cdd44d3e859238ac3e20976c61f4be51f6b9e13dee8fd421d677`

The Lean theorem proves nil output on empty input, exact body bytes in input order for live notes, and panic when a nil note is reached. The independent native control checked nil and nonnil empty input, repeated notes, raw bytes, and result independence. A pinned-Go source mutation that silently skipped a nil note failed the panic assertion.

The scoped comparison passed 51,265 profiles on Go 1.27.0, macOS/arm64. The domain includes all 256 single-byte bodies, nine fixed cases, and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Panic payload and slice capacity are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/NoteBodies.lean) · [Comparison](../../../../difftest/go/doc/note-bodies/check.go) · [Reviewer control](../../../../difftest/go/doc/note-bodies/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=noteBodies
```
