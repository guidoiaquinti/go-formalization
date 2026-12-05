# Independent review of `go/doc.recvParam`

**Verdict: FAITHFUL**

Evidence SHA-256: `e9bb38fa18cee6638e1618d246587add18ae63a3ec04fd7ccc25576dd18d8402`

The three Lean equations cover successful type assertion with exact name bytes, a typed-nil identifier panic, and the fallback for every other dynamic type. The native control checked seven cases, including a raw name, a nil interface, a typed-nil selector, and a typed-nil identifier. A pinned-Go source mutation that treated the last case like the fallback failed the control.

The scoped comparison passed 51,267 profiles on Go 1.27.0, macOS/arm64. The domain includes all 256 one-byte names, 11 fixed profiles, and 51,000 names sampled from PCG seeds 17, 103, and 2027, stream 0. Panic payload and concurrency are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/RecvParam.lean) · [Comparison](../../../../difftest/go/doc/recv-param/check.go) · [Reviewer control](../../../../difftest/go/doc/recv-param/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=recvParam
```
