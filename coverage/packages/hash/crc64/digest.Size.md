# Independent review of `hash/crc64.digest.Size`

**Verdict: FAITHFUL**

The result is eight bytes independently of the checksum and table. The constant theorem and native control include a typed-nil receiver. [Model](../../../../lean/GoLean/Hash/Crc64/State.lean)

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 51,264 profiles, including 264 fixed and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The native controls passed. Allocation independence is observed natively where applicable. Concrete backing addresses and panic payloads are outside the claim. [Comparison](../../../../difftest/hash/crc64/state/check.go) · [Reviewer control](../../../../difftest/hash/crc64/state/control/main.go)

Evidence SHA-256: `16a57900676d01439826256d882b3ccc9d31b56e4b85fc03ae002d8b5cbcd9ed`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
