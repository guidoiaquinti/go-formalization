# Independent review of `hash/adler32.digest.BlockSize`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. The source returns four directly without touching the receiver. The native control verifies nil and state preservation and distinguishes returning one.

Evidence SHA-256: `7be395f8d5d53e2e86b7971f4ea024fddc75bf44558ecff9ff060488bc174dcb`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `99ed2e8dcddc1cda329155802d6ae148541351b37a32ee5c7e099de62114061b`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked the four-byte result on nil and non-nil receivers and preservation of the state.


BlockSize returns the literal four without dereferencing the receiver. The Lean theorem applies to each optional word, including nil. The native control checks nil, zero and high-bit receivers and verifies the state stays unchanged. Returning one disagreed on each nonnil fixture and failed blockSize_fixed.

Exact Go 1.27.0 darwin/arm64 comparison passed 51,264 profiles per method, including nil, every low-byte word, high-bit boundaries and 17,000 arbitrary words per PCG seed (17,0), (103,0), and (2027,0). The independent overlay also passed via `go run ./difftest/hash/adler32/state/review`. Checksum updates and panic payloads are outside the claim.

The three pinned comparisons and three reviewer controls passed on Go 1.27.0, darwin/arm64. The state, binary and update drivers covered 51,264, 51,012 and 51,281 profiles respectively. The registered theorem covers the observable result within the model projection stated in the record.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `56eb4d603db2023599232377b1993dc9a918b236951d94236df4cade128af48e`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
