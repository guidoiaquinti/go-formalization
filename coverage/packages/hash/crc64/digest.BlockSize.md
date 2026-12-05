# Independent review of `hash/crc64.digest.BlockSize`

**Verdict: FAITHFUL**

The result is one byte independently of the checksum and table. The constant theorem and native control include a typed-nil receiver. [Model](../../../../lean/GoLean/Hash/Crc64/State.lean)

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 51,264 profiles, including 264 fixed and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The native controls passed. Allocation independence is observed natively where applicable. Concrete backing addresses and panic payloads are outside the claim. [Comparison](../../../../difftest/hash/crc64/state/check.go) · [Reviewer control](../../../../difftest/hash/crc64/state/control/main.go)

Evidence SHA-256: `32b02c051019d6593e89239c4a8f701970d77e5cd1059796e5bd285b109b2336`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
