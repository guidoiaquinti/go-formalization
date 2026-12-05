# Independent review of `hash/crc64.digest.Sum`

**Verdict: FAITHFUL**

The general equation proves prefix preservation and every big-endian byte as an independently specified base-256 digit. The little-endian mutation broke the proof. Native controls include a raw prefix, a zero checksum, and the typed-nil panic. [Model](../../../../lean/GoLean/Hash/Crc64/Digest.lean)

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 51,264 profiles, including 264 fixed and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The native controls passed. Allocation independence is observed natively where applicable. Concrete backing addresses and panic payloads are outside the claim. [Comparison](../../../../difftest/hash/crc64/digest/check.go) · [Reviewer control](../../../../difftest/hash/crc64/state/control/main.go)

Evidence SHA-256: `b7a6a5240416f29b0180c7e14b971bed3d1497412277dd0815d440160fcf16f1`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
