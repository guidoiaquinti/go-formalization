# Independent review of `hash/adler32.digest.Reset`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. Reset stores one for every prior word and dereferences the receiver. The native control distinguishes a zero initializer on all three selected prior words and checks panic for nil.

Evidence SHA-256: `3e8d3a17db9d83c4de0e169fd9dfd5a525047576a9c2de75f993a55b9e02acf1`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `bd1eec9ee83f939ae91458c266aae549eed2294a07c252121dcc063be030e618`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked nil panic, overwriting an arbitrary receiver word, and repeat reset.


The pinned source writes the full word 1. Its pointer dereference on nil panics. The Lean model replaces the optional word with 1 or represents the nil panic. The native control checks first and second resets with an initially zero or high-bit word. Reset-to-zero disagreed on all three nonnil fixtures and failed reset_initial.

Exact Go 1.27.0 darwin/arm64 comparison passed 51,264 profiles per method, including nil, every low-byte word, high-bit boundaries and 17,000 arbitrary words per PCG seed (17,0), (103,0), and (2027,0). The independent overlay also passed via `go run ./difftest/hash/adler32/state/review`. Checksum updates and panic payloads are outside the claim.

The three pinned comparisons and three reviewer controls passed on Go 1.27.0, darwin/arm64. The state, binary and update drivers covered 51,264, 51,012 and 51,281 profiles respectively. The registered theorem covers the observable result within the model projection stated in the record.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `180375684251a8383305024e59ed8e34ee259b19259aff50d0dd7654a602d8f6`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
