# Independent review of `hash/crc64.digest.AppendBinary`

**Verdict: FAITHFUL**

The proof captures the original prefix, marker, eight big-endian bytes of the table checksum, and eight big-endian bytes of the digest. The differential snapshots the prefix before the call and checks that its bytes were preserved, including cases with spare capacity. [Model](../../../../lean/GoLean/Hash/Crc64/Binary.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 51,004 framing profiles, including four fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The binary control passed. This verdict covers nonnil receivers. Slice backing aliasing, allocation, and nil-receiver behavior remain outside scope. [Comparison](../../../../difftest/hash/crc64/binary/check.go) · [Reviewer control](../../../../difftest/hash/crc64/binary/control/main.go)

Evidence SHA-256: `c2bb349ba4b1ea1f5225d03f5fe4857876974b714852e7dfb19ad9718014648a`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
