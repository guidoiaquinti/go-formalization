# Independent review of `errors.Unwrap`

**Verdict: FAITHFUL**

The pinned source asserts the exact single-result Unwrap interface, returns nil on assertion failure, and otherwise returns the outcome of one delegate call. Lean represents the assertion and delegate observation separately and proves both call counts and outcomes. Native fixtures test the assertion and callback behavior, including panics. The model projects away the runtime interface layout and delegate internals.

The independent control checks a multi-result delegate with a call counter, a two-level chain with a shared counter and a typed nil single-result receiver with a nil outcome. A mutant with a delegated call on assertion failure failed its call-count theorem. Run `go run ./difftest/errors/unwrap/review/main.go` and `make diff TARGET=errors PACKAGE=errors SYMBOL=Unwrap`.

The independent exact run agreed on all 13 projected profiles and the native typed nil receiver probe on Go 1.27.0 darwin/arm64.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/unwrap/check.go` and `go run ./difftest/errors/unwrap/review/main.go`. 13 exact profiles and a typed-nil receiver probe. The controls distinguished single-call dispatch from recursive unwrap or dispatch to a multi-result method. [Model](../../../lean/GoLean/Errors/Unwrap.lean) · [Comparison](../../../difftest/errors/unwrap/check.go) · [Reviewer control](../../../difftest/errors/unwrap/review/main.go)

Evidence SHA-256: `b79e13c1fa72c243fa7f7680598bf6d6bca7d8748d7dd10434347107f0f8c1dc`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
