# Independent review of `hash/crc64.digest.Clone`

**Verdict: FAITHFUL**

Clone copies the checksum and the exact table reference and returns no error. The native fixture checks distinct receiver identity and mutation independence in both directions. The control checks the typed-nil panic as well. [Model](../../../../lean/GoLean/Hash/Crc64/Digest.lean)

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed on 51,264 profiles, including 264 fixed and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The native controls passed. Allocation independence is observed natively where applicable. Concrete backing addresses and panic payloads are outside the claim. [Comparison](../../../../difftest/hash/crc64/digest/check.go) · [Reviewer control](../../../../difftest/hash/crc64/state/control/main.go)

Evidence SHA-256: `08d18b8a99c1945266bcef53facb1a2fa7d395cc6b8bfa555817f3757ce4c5a2`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
