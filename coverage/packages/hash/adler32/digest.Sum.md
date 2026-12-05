# Independent review of `hash/adler32.digest.Sum`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `f4617ef5c4b3059aef9bf46ac95fa4f2d854e9e562eb4608ef8807b85e7d44c5`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked the big-endian suffix, backing writes, nil panic before append, and exact-fit reuse. Lean rejected skipping exact-fit reuse.


The pinned method loads the digest word before appending its four big-endian bytes. The general layout theorem fixes the result bytes and original backing bytes for both reuse and growth, including the unchanged prefix and the spare tail after any reuse. The nil theorem establishes panic without a backing write. The model reads the receiver word without updating it. The native fixture checks that the receiver, prefix, and untouched spare bytes are preserved. Allocator growth sizes and panic payloads are outside scope. [Model](../../../../lean/GoLean/Hash/Adler32/Binary.lean)

All 51,012 profiles passed on Go 1.27.0, darwin/arm64, with 12 fixed profiles and 17,000 per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The reviewer control checks digest `0102feff` with a one-byte prefix `ff` and no spare capacity. It verifies a new backing array, bytes `ff0102feff`, and the unchanged digest. The nil-receiver control checks every original backing byte. Reversing the model's byte order failed Lean's byte-layout proof. [Comparison](../../../../difftest/hash/adler32/binary/check.go) · [Reviewer control](../../../../difftest/hash/adler32/binary/review/main.go)

```sh
make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=digest.Sum
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `d345688691ffe573d4552faecd7fe43038a6d798d6f1cd21efb7b2a561e38d8d`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
