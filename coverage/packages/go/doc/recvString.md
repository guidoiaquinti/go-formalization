# Independent review of `go/doc.recvString`

**Verdict: FAITHFUL**

Evidence SHA-256: `438b3649303aa7a1816170be7bb20c1740227f7716a7e5c84a3cd3d29623aa4e`

Renders raw identifier names, pointer stars and nested generic argument groups in order, preserving comma-space separators and bracket placement. Uses BADRECV for unsupported receivers or empty index lists and BADPARAM for unsupported parameters. Dereferencing a supported typed nil node panics; an empty index list does not inspect its base.

The independent native control checked eight receiver shapes and panic cases. A pinned-Go source mutation omitting the space between generic parameters failed the exact-byte assertion.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared with the same independent receiver-spine normalizer. Seventeen fixed cases and 60,000 PCG profiles using seeds 17, 2718 and 65537, stream 0. Covers pointer and generic nesting, nil interfaces and typed nils, invalid UTF-8 bytes, fallback values and empty index lists.

Models finite acyclic receiver spines and projects AST kinds, child fields and raw identifier bytes. Delegates parameter formatting to recvParam. The theorem characterizes a normalized successful byte layout and panic propagation. AST positions, pointer identity, allocation, stack exhaustion, and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/RecvString.lean) · [Comparison](../../../../difftest/go/doc/recv-string/check.go) · [Reviewer control](../../../../difftest/go/doc/recv-string/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=recvString
```
