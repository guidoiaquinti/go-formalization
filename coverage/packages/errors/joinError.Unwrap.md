# Independent review of `errors.joinError.Unwrap`

**Verdict: FAITHFUL**

The pinned source returns the stored slice field. The model preserves the descriptor, including optional backing identity, capacity and ordered slots. The native bridge constructs the private receiver directly, tests nil receiver panic and nil versus nonnil storage, and checks the original backing address when capacity is positive. The model abstracts address values and does not specify the panic payload.

The independent control joins two equal-text errors with distinct identities, then changes a returned slot and verifies a subsequent call sees the change. A copy with identical contents, length and capacity fails that mutation observation. The control also checks panic on a typed nil receiver. Run `go run ./difftest/errors/join-error-unwrap/review/main.go`.

The exact check on pinned Go 1.27.0 darwin/arm64 covered 51,006 cases, including nil and empty descriptors, slot identity, and 17,000 slice profiles per PCG seed (17,0), (103,0), and (2027,0).

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/join-error-unwrap/check.go` and `go run ./difftest/errors/join-error-unwrap/review/main.go`. 51,006 exact profiles. Changing a returned slot was visible on a later call, distinguishing a stored descriptor from a fresh shallow copy. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/JoinErrorUnwrap.lean) · [Comparison](../../../difftest/errors/join-error-unwrap/check.go) · [Reviewer control](../../../difftest/errors/join-error-unwrap/review/main.go)

Evidence SHA-256: `53a4f4031ffe6d737a9d7f10a83899dac6180b938a15247e1af073337e922b1e`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
