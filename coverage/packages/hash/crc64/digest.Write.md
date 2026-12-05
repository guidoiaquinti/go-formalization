# Independent review of `hash/crc64.digest.Write`

**Verdict: FAITHFUL**

The theorem fixes the new accumulator, byte count and nil error. The native oracle also verifies the retained table pointer and unchanged input bytes. [Model](../../../../lean/GoLean/Hash/Crc64/Update.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent normal-order polynomial oracle on 51,072 profiles, including 72 boundaries and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The controls cover threshold boundaries, distinct pointers to equal-content tables, short updates on a supplied sparse table, and Write results. The native generated-polynomial comparison tests final CRCs. The proof characterizes source-shaped behavior, and does not prove equivalence to polynomial division or cache synchronization. Nil receivers and tables are outside scope. [Comparison](../../../../difftest/hash/crc64/update/check.go) · [Reviewer control](../../../../difftest/hash/crc64/update/control/main.go)

Evidence SHA-256: `e1fa51fffebe07ab63241b65e555c05022a57364a9feaf854a577f3c03aa7a5a`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
