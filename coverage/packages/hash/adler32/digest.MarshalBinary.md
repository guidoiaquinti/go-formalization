# Independent review of `hash/adler32.digest.MarshalBinary`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `82ed8eb806e93b38e2f4aa0bc4726cb4fbb948db32743106cfc85093b14bea8a`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked all eight bytes of the frame and the nil receiver panic. Lean rejected a seven-byte frame.


The pinned method delegates to AppendBinary with an empty slice and capacity eight. The registered equations establish the exact header and four big-endian bytes for every digest word, and panic for the nil receiver. The projection covers returned bytes and panic occurrence. Concrete addresses, allocator behavior, and panic payloads are outside the claim. [Model](../../../../lean/GoLean/Hash/Adler32/Binary.lean)

All 51,012 pinned comparison profiles passed on Go 1.27.0, darwin/arm64, with 12 fixed profiles and 17,000 per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The reviewer control expects `61646c010102feff` from digest `0102feff` and verifies that unmarshal restores the same word. A Lean mutation reversing the byte order failed the byte-layout proof. [Comparison](../../../../difftest/hash/adler32/binary/check.go) · [Reviewer control](../../../../difftest/hash/adler32/binary/review/main.go)

```sh
make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=digest.MarshalBinary
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f1f98fafc2d01b85a2dc58af92687544fe8283371e9f7b219c281b414f4dcc06`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
