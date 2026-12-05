# Independent review of `hash/adler32.digest.Sum32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. Sum32 loads the full unsigned word without a write. The native control detects a hypothetical low-lane-only return on two of three selected words and checks panic for nil.

Evidence SHA-256: `6b95e8d6a87c24e9a7c667558b3c27adce50f9fb59c2894b51fff302edfad005`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `6f15f0d50ed5a36724a91045a872d404543e3666e096c523b144fca57f8741ac`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked the nil panic and full-width result without changing the state. Lean rejected truncating the upper half.


The pinned source dereferences the receiver and returns the raw word. The Lean model returns the same time-independent word and represents the nil panic. The native control checks the resulting value and unmodified receiver, including both halves set. Returning only the low 16 bits disagreed on two nonnil fixtures and failed sum32_current.

Exact Go 1.27.0 darwin/arm64 comparison passed 51,264 profiles per method, including nil, every low-byte word, high-bit boundaries and 17,000 arbitrary words per PCG seed (17,0), (103,0), and (2027,0). The independent overlay also passed via `go run ./difftest/hash/adler32/state/review`. Checksum updates and panic payloads are outside the claim.

The three pinned comparisons and three reviewer controls passed on Go 1.27.0, darwin/arm64. The state, binary and update drivers covered 51,264, 51,012 and 51,281 profiles respectively. The registered theorem covers the observable result within the model projection stated in the record.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `0e6f793fa1b87078acec478f91afebe7ff35032bbf6d3fb54eb761dbfa9bf515`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
