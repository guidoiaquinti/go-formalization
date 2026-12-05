# Independent review of `hash/adler32.update`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. The theorem relates the source-shaped four-byte unroll and 5,552-byte reductions to a bytewise recurrence for every raw word and finite input. The maximal high lane at the chunk boundary is 4,294,773,495, within uint32 even from a noncanonical word. The reviewer control crosses the boundary and checks that empty input preserves raw lanes.

Evidence SHA-256: `d528f8c830cbea47d9dafdc3ee8e0f12a0dd6e00f1dee82aa4f145ec7d860fb1`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `3463c4ae94a533ed8a66f717537721acda445cfda8cd9a2fb842e593f9c564bb`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked arbitrary raw words and chunk and unroll boundaries against the recurrence and the exact native entry point. Lean rejected increasing the chunk size from 5,552 to 5,553 at the high-lane bound.


The theorem equates the chunked source recurrence with the independent byte-wise recurrence for every raw starting word, including empty input. The pinned loop’s four-byte unroll agrees with the byte fold. The Lean bound covers up to 5,552 bytes even when both input lanes are 65,535. Neither accumulator wraps, and modular reduction commutes with the fold, so recomposing chunks gives the same result as per-byte reduction. Increasing the modeled chunk size to 5,553 caused the kernel to reject the accumulator-bound proof. [Model](../../../../lean/GoLean/Hash/Adler32/Update.lean)

On pinned Go 1.27.0, darwin/arm64, all 51,281 profiles for this declaration passed, including 281 fixed profiles and 17,000 per PCG seed 17, 103 and 2027, stream 0. The independent Go control checks raw starting lanes, unroll and chunk boundaries, input preservation and nil receiver behavior. Concrete addresses and panic payload are outside scope. [Comparison](../../../../difftest/hash/adler32/update/check.go) · [Control](../../../../difftest/hash/adler32/update/review/main.go)

Run `make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=update`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `3044a482fc041298ea9895c5f54518d4fe5197fd7a4746c4937d7902f803cf1f`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
