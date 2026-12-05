# Independent review of `errors.joinError.Error`

**Verdict: FAITHFUL**

The proof covers an arbitrary successful prefix followed by the first failing slot. A nil interface contributes no delegate call, while a panicking delegate is the final call. In either case the suffix is never visited. Successful calls preserve exact bytes and newline placement. A mutation that resumed traversal after a late panic broke the new general proof. The native control requires the original panic marker to propagate and the fifth delegate to remain uncalled after a fourth-delegate panic. [Model](../../../lean/GoLean/Errors/JoinErrorError.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 51,265 profiles, including 265 fixed inputs and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The claim covers output bytes and call order. Buffer identity and kernel-level modeling of panic payloads remain outside scope. [Comparison](../../../difftest/errors/join-error-error/check.go) · [Reviewer control](../../../difftest/errors/join-error-error/review/main.go)

Evidence SHA-256: `de75da28d769cdf2fb4c396151efb78f55d143be90279e72480ceb78454e6b4d`

## Previous HOLLOW review

The source calls the first delegate and then interleaves newline bytes before later delegate output. A one-element list returns the first delegate outcome directly. The Lean proof covers exact output bytes and ordered call identities, and represents nil or empty malformed receivers and observed delegate panics. The native in-package comparison calls the exact method, including the branch that panics before consuming a later delegate. The model excludes physical byte storage and panic payload.

The independent control reaches the private method through Join, checks invalid UTF-8 bytes and an empty middle slot, then checks that a second delegate panic is propagated and the third delegate remains uncalled. A mutant removing separators failed the successful join theorem. Run `go run ./difftest/errors/join-error-error/review/main.go` and `make diff TARGET=errors PACKAGE=errors SYMBOL=joinError.Error`.

The independent exact run agreed on 51,265 profiles on Go 1.27.0 darwin/arm64, with PCG seeds (17,0), (103,0), and (2027,0).

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/join-error-error/check.go` and `go run ./difftest/errors/join-error-error/review/main.go`. 51,265 exact profiles. The control distinguished separator skipping and continued traversal after a child panics. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/JoinErrorError.lean) · [Comparison](../../../difftest/errors/join-error-error/check.go) · [Reviewer control](../../../difftest/errors/join-error-error/review/main.go)

The success theorem quantifies over any list of successful delegates. The failure theorem covers a panic at the second delegate. A proof for an arbitrary successful prefix followed by a nil child or panicking delegate is missing. For example, an implementation that wrongly calls the fifth child after the fourth child panics could satisfy all registered theorems.

Previous fingerprint: `70ac1439b85dfbd03d9ca885938c29d41315599de3ecafc31763013a3b928126`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
