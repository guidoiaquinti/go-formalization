# Independent review of `hash/adler32.digest.UnmarshalBinary`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `025e005cf7f7a06066146f280ef0ea8ee7720597c61af72ffc1f0f5f314a6030`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked error priority, word decoding, preservation on rejected input, and valid-frame nil panic. Lean rejected checking length before the identifier.


The source checks the identifier before size, writes only after both checks, and reads the word in big-endian order. The independent control checks both errors and digest preservation, then decodes a valid frame. Reversing the validation order failed the wrong-identifier proof.

The shared comparison covers 51,012 profiles per declaration on Go 1.27.0 darwin/arm64, including 12 boundaries and 17,000 profiles per PCG seed (17,0), (103,0), and (2027,0). The independent overlay runs via `go run ./difftest/hash/adler32/binary/review`.

The three pinned comparisons and three reviewer controls passed on Go 1.27.0, darwin/arm64. The state, binary and update drivers covered 51,264, 51,012 and 51,281 profiles respectively. The registered theorem covers the observable result within the model projection stated in the record.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e1c9df4303ce4d8042db66d8604659e2a8eaecffba567d36afc44695d1be1457`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
