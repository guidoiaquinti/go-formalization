# Independent review of `go/types.compareFunc`

**Verdict: FAITHFUL**

The pinned helper compares the embedded objects. Its order for genuine nonnil descriptors uses identity, then exported status, name bytes, and package-path bytes for equal unexported names. Equal exported names do not use package paths. The Lean order theorem covers all projected branches and uses lexicographic comparison for the two byte-list fields. Nil function operands panic during access to the embedded object, before the object comparison's nil handling can determine an order. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/go/types/typeset.go#L351-L353) · [Pinned object comparison](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L163-L201) · [Lean model](../../../../lean/GoLean/Go/Types/CompareFunc.lean)

The differential check passed all 3,721 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The ten independent controls cover Unicode exported-first ordering, raw package-path bytes, equal path strings on distinct package objects, equal exported names in different packages, prefix ordering, identical objects, and all three nil operand combinations. The proofs and control rejected mutants that compared names before exported status, skipped the package-path tie-breaker, or treated nil operands as equal. The restored model passed all controls. [Go comparison](../../../../difftest/go/types/compare-func/check.go) · [Reviewer control](../../../../difftest/go/types/compare-func/review/main.go)

The verdict covers nil function operands and genuine descriptors with packages. Fabricated nonnil descriptors lacking a package are outside scope. In the pinned source, equal unexported names on distinct objects can reach a package dereference, so the nil-package case is distinct from an empty package-path string.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=compareFunc
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/compare-func/review
```

Evidence SHA-256: `9d5eba88e646e17f1dc41ed98a9a087d698e68283fec32f1a40cd2173d2f6298`
