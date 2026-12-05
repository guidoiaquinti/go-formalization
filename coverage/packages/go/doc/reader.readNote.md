# Independent review of `go/doc.reader.readNote`

**Verdict: FAITHFUL**

Evidence SHA-256: `d542e1984cbe7bac90af6c2e465086f8bbb63665c93a3f47a3fcdfd747070ff1`

The Lean theorems characterize appending exact note fields, leaving the map alone when no usable note is found, and propagating failures. Marker recognition is compared against the pinned regular expression, and the fixture supplies native comment text and endpoints. The independent control checked original bucket identity, marker anchoring, whitespace normalization, endpoints and nil-map panic. A pinned-Go source mutation replacing the bucket failed the append assertion.

The scoped comparison passed 51,018 profiles on Go 1.27.0, macOS/arm64, including 18 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Panic payload, allocation and concurrency are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ReadNote.lean) · [Comparison](../../../../difftest/go/doc/read-note/check.go) · [Reviewer control](../../../../difftest/go/doc/read-note/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readNote
```
