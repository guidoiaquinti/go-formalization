# Independent review of `go/types.RelativeTo`

**Verdict: FAITHFUL**

The pinned source returns a nil qualifier for a nil reference. A nonnil reference captures a pointer and suppresses qualification only on pointer equality. The four Lean theorems characterize nil references, nil arguments, equal identity, and distinct identity with an arbitrary byte path. The differential passed 60,081 profiles on Go 1.27.0 and Lean 4.35.0 on Darwin arm64. PCG seeds were (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Go/Types/RelativeTo.lean) · [Comparison](../../../../difftest/go/types/relative-to/check.go)

Five independent Go controls cover nil reference and nil argument, the same pointer, and two distinct pointers with equal or different paths. The equal-path witness preserves a non-UTF-8 byte. A qualifier using path equality instead of pointer equality disagrees on that witness. Allocation and numerical pointer addresses are outside scope. [Reviewer control](../../../../difftest/go/types/relative-to/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=RelativeTo
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/relative-to/review
```

Evidence SHA-256: `08bd860aa08a9d3730ad3a9465bf5faf5117ca158d4a543c3c82f05d65cbf343`
