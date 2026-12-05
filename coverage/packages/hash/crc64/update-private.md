# Independent review of `hash/crc64.update`

**Verdict: FAITHFUL**

The general equation proves selection by table contents and length, the exact number of eight-byte groups, reverse slicing-row order, the final byte tail and the initial and final complements. A mutation slicing the final eight bytes broke the general proof. [Model](../../../../lean/GoLean/Hash/Crc64/Update.lean)

Pinned Go 1.27.0 darwin/arm64 matched Lean and the independent normal-order polynomial oracle on 51,072 profiles, including 72 boundaries and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The controls cover threshold boundaries, distinct pointers to equal-content tables, short updates on a supplied sparse table, and Write results. The native generated-polynomial comparison tests final CRCs. The proof characterizes source-shaped behavior, and does not prove equivalence to polynomial division or cache synchronization. Nil receivers and tables are outside scope. [Comparison](../../../../difftest/hash/crc64/update/check.go) · [Reviewer control](../../../../difftest/hash/crc64/update/control/main.go)

Evidence SHA-256: `0dac4758b2458b4fd12a3ed2326b2628051eb938edd9e371f72b71486dd288d6`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=hash/crc64`. The verdict applies to the recorded scope.
