# Independent review of `hash/crc64.digest.UnmarshalBinary`

**Verdict: FAITHFUL**

The proof fixes the marker, length, and table-checksum validation order, leaves the CRC unchanged on every rejection, and installs the final big-endian word on success. Swapping the marker and length tests broke the theorem. Native controls include a short marker, interacting validation failures, and acceptance with an equal-content table at a distinct address. [Model](../../../../lean/GoLean/Hash/Crc64/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 51,004 framing profiles, including four fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The binary control passed. This verdict covers nonnil receivers. Slice backing aliasing, allocation, and nil-receiver behavior remain outside scope. [Comparison](../../../../difftest/hash/crc64/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc64/binary/control/main.go)

Evidence SHA-256: `cafaa69022249929e235cfd264caab53e99d78207b91004471304e0b9be6ae02`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
