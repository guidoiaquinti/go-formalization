# Independent review of `hash/crc64.New`

**Verdict: FAITHFUL**

The constructor initializes the CRC to zero and preserves the exact table reference. The native control distinguishes fresh receivers and equal-content tables at different addresses, and covers a nil table. [Model](../../../../lean/GoLean/Hash/Crc64/State.lean)

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 51,264 profiles, including 264 fixed and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The native controls passed. Allocation independence is observed natively where applicable. Concrete backing addresses and panic payloads are outside the claim. [Comparison](../../../../difftest/hash/crc64/state/check.go) · [Reviewer control](../../../../difftest/hash/crc64/state/control/main.go)

Evidence SHA-256: `90b1f1bd1befe3c6ebbc7c064a87143730732da2dd6e06e0bc25f95ee8e4653f`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
