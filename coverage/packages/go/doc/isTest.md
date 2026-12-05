# Independent review of `go/doc.isTest`

**Verdict: FAITHFUL**

The independent reviewer checked that the pinned predicate first matches a raw byte prefix and then accepts an empty suffix or tests the first decoded rune. The theorem characterizes both branches relative to the pinned byte-prefix, UTF-8 and Unicode models. The Go oracle uses CutPrefix and the Unicode lowercase table. The ten controls distinguish ASCII-only classification on é and 𐐨, and exercise an incomplete UTF-8 sequence after slicing at the prefix boundary.

The exact comparison passed 125,803 cases on Go 1.27.0 darwin/arm64, including 65,803 boundaries and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0). All reviewer controls passed. [Model](../../../../lean/GoLean/Go/Doc/IsTest.lean) · [Comparison](../../../../difftest/go/doc/is-test/check.go) · [Reviewer control](../../../../difftest/go/doc/is-test/review/main.go)

Evidence SHA-256: `c7ef64dbffa87cb192997ac2a4466f9fa96c525ff379c2945d2523eccbe9f24e`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
