# Independent review of `hash/crc32.simplePopulateTable`

**Verdict: FAITHFUL**

The proof covers every destination entry using eight reflected reduction steps and includes absence for a nil receiver. The native control checks overwrite of the final index as well as all preceding entries. [Model](../../../../lean/GoLean/Hash/CRC32/TableBuild.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. All 52,480 indexed results and the nil panic passed. The replay used 205 polynomials, including seven fixed and 66 per PCG seed (17,0), (103,0), and (2027,0). The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/table-build/check.go) · [Reviewer control](../../../../difftest/hash/crc32/table-build/control/main.go)

Evidence SHA-256: `a9681d857a048383a77caf5b8ed5ff392592b58d261299c791979ba4ff7554ac`
