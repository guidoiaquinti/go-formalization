# Independent review of `go/doc.reader.readType`

**Verdict: FAITHFUL**

Evidence SHA-256: `92e183ed140c660910315df57761f58cad9e252dafe5d4bebbce509f7d63d28b`

The native control checked documentation priority and fallback, PreserveAST behavior, direct anonymous pointer fields and blank names. A pinned-Go source mutation preferring declaration documentation over spec documentation failed the exact document assertion. The registered theorems cover skipped lookup, documentation priority and writes before a documentation panic. Struct classification and field integration are checked in the native comparison.

The scoped comparison passed 51,016 profiles on Go 1.27.0, macOS/arm64, including 16 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0.

[Model](../../../../lean/GoLean/Go/Doc/ReadType.lean) · [Comparison](../../../../difftest/go/doc/read-type/check.go) · [Reviewer control](../../../../difftest/go/doc/read-type/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readType
```
