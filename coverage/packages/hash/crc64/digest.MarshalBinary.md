# Independent review of `hash/crc64.digest.MarshalBinary`

**Verdict: FAITHFUL**

The proof specifies the complete big-endian frame with no prefix. Direct native controls cover both a nil table and a custom table and check that the receiver is unchanged. [Model](../../../../lean/GoLean/Hash/Crc64/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 51,004 framing profiles, including four fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The binary control passed. This verdict covers nonnil receivers. Slice backing aliasing, allocation, and nil-receiver behavior remain outside scope. [Comparison](../../../../difftest/hash/crc64/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc64/binary/control/main.go)

Evidence SHA-256: `33eea85fe3f2cba3b10de4b540b82faa32221bfb34999501630cfba3e3a9ad18`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
