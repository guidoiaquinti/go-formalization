# Independent review of `hash/adler32.digest.Size`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. The source returns the package’s size constant, four, without touching the receiver. The native control verifies nil and state preservation and distinguishes returning eight.

Evidence SHA-256: `0125d57373ef8f751461d6fbe328e5cea9a2b4e29e2dabeefc154ce20c6c642f`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `ab7399ef0d8e923b43253b0c592c5a69e207a5edd0044aea31e7e49e95307249`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked the four-byte result on nil and non-nil receivers and preservation of the state.


Size returns the constant byte count four without dereferencing the receiver. The Lean theorem applies to each optional word, including nil. The native control checks nil, zero and high-bit receivers and verifies the state stays unchanged. Returning eight disagreed on each nonnil fixture and failed size_fixed.

Exact Go 1.27.0 darwin/arm64 comparison passed 51,264 profiles per method, including nil, every low-byte word, high-bit boundaries and 17,000 arbitrary words per PCG seed (17,0), (103,0), and (2027,0). The independent overlay also passed via `go run ./difftest/hash/adler32/state/review`. Checksum updates and panic payloads are outside the claim.

The three pinned comparisons and three reviewer controls passed on Go 1.27.0, darwin/arm64. The state, binary and update drivers covered 51,264, 51,012 and 51,281 profiles respectively. The registered theorem covers the observable result within the model projection stated in the record.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `22f6ea086f160144641e4f105532ccaae984a29cbb9c1206bc8a716c463a3d08`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
