# Independent review of `go/doc.reader.readFunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `928aa91a6ffcc071554eaba1f1dcc7b431221612e080e4ec2bf92168ae8918fd`

The registered Lean theorems characterize empty receivers, no-result functions, and local method placeholders. The independent native control checked array and slice factory routing, type-parameter exclusion, two-result placeholder retention, pointer receivers, and body and doc consumption. A pinned-Go source mutation omitting array and slice element selection failed the factory association assertion.

The scoped comparison passed 51,017 profiles on Go 1.27.0, macOS/arm64, including 17 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Factory routing is covered by the differential. Detailed receiver formatting and the internals of the delegated method-set update are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ReadFunc.lean) · [Comparison](../../../../difftest/go/doc/read-func/check.go) · [Reviewer control](../../../../difftest/go/doc/read-func/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readFunc
```
