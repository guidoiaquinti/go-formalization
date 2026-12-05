# Independent review of `errors.errorString.Error`

**Verdict: FAITHFUL**

The pinned source returns the single string field and dereferences the receiver during that field access. The Lean model preserves the stored byte sequence and represents nil receiver panic as absence of a return. The in-package test bridge calls the exact declaration and tests its nil and nonnil paths. Panic payload and string layouts remain outside the claim.

The independent control invokes the method returned by `errors.New`, with a payload containing a NUL, malformed UTF-8, and a CRLF. A repair that replaces the malformed bytes produces a distinct value and fails the exact byte assertion. It constructs a typed nil pointer to the same concrete type and requires the call to panic. Run `go run ./difftest/errors/error-string-error/review/main.go`.

The exact check on pinned Go 1.27.0 darwin/arm64 covered 51,264 cases, including all one-byte strings, a nil receiver and 17,000 arbitrary byte strings per PCG seed (17,0), (103,0), and (2027,0).

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/error-string-error/check.go` and `go run ./difftest/errors/error-string-error/review/main.go`. 51,264 exact profiles. The malformed byte control distinguished byte-preserving return from UTF-8 repair and checked typed-nil receiver panic. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/ErrorStringError.lean) · [Comparison](../../../difftest/errors/error-string-error/check.go) · [Reviewer control](../../../difftest/errors/error-string-error/review/main.go)

Evidence SHA-256: `c301c69bcbc64434c35f45f6027fdadd16d3a281da301bf4b8aea1fd6f6d5069`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
