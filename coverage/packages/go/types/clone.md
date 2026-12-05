# Independent review of `go/types.clone`

**Verdict: FAITHFUL**

The pinned helper dereferences the input into a new local value and returns its address. The polymorphic Lean equation preserves the complete copied value, including any opaque tokens representing referenced objects. A separate theorem distinguishes the outer pointer from its source for nonzero-sized values. The nil equation models the panic result confirmed by the native overlay. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/predicates.go#L565-L569) · [Lean model](../../../../lean/GoLean/Go/Types/Clone.lean)

The differential check passed all 60,021 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent native control checked that replacing the copy's outer fields leaves the source intact, while writes through its pointer, slice and map reach the same targets. It also checked a nonnil zero-sized value and a nil-pointer `runtime.Error`. The four Lean control rows passed. The proofs and controls rejected mutants that reused the source identity or treated nonnil zero-sized input as a nil-pointer panic. The restored model passed all controls. [Go comparison](../../../../difftest/go/types/clone/check.go) · [Reviewer control](../../../../difftest/go/types/clone/review/main.go)

Storage identity is relative to the source. Zero-sized pointer equality and allocation details are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=clone
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/clone/review
```

Evidence SHA-256: `b0e6633ba1735519a2c25f472f265aefaa8a9e261038b73bce3ad40480be70e0`
