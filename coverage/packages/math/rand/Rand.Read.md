# Independent review of `math/rand.Rand.Read`

**Verdict: FAITHFUL**

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The installed-source and scripted Int63 scopes remain supported. Both comparisons and controls passed on the current tree.

Evidence SHA-256: `166bc2412e3fca98e7255a8114609308627b7773578f9c6b72ae0677a45cecd9`


The independent reviewer checked that Read consumes seven low bytes per Int63 word and retains unused bytes across calls. The kernel proves the refill, pending byte, full word, zero-length, and split-call results. The native oracle compares the stream, both destination guards, counts and errors, and exact Int63 call counts. In the control, reads of lengths zero, six, and two end with bytes [7, 17] and two source calls, distinguishing both an eight-byte implementation and discarded pending bytes. Go and Lean passed 51,162 profiles including 162 boundaries and 17,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=math/rand PACKAGE=math/rand SYMBOL=Rand.Read`. [Model](../../../../lean/GoLean/Math/Rand/Read.lean) · [Comparison](../../../../difftest/math/rand/read/check.go) · [Reviewer control](../../../../difftest/math/rand/read/review/main.go)

Previous evidence digest `419d30a4bc462bd79c78ce9c74cb27971c7a923e0a738f594e3904bebe552344`.
