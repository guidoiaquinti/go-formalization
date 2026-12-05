# Independent review of `index/suffixarray.induceL_64`

**Verdict: FAITHFUL**

Reviewed author commit `00f00f2` against pinned Go 1.27.0. The left pass seeds the last suffix as an L-type predecessor of the sentinel, follows positive queue entries and leaves sign markers where the right pass is needed. The bucket cursor is stored when the symbol changes, so the final cached cursor need not appear in the bucket backing. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean matched the suffix-order and cursor oracle on 9,840 fixed and 60,000 generated cases, with seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent fixtures reject eight incorrect state observations and check prepared queues, sign markers, nil or cached frequency, last-cursor behavior, and spare backing. The scope covers valid prepared work for texts of length 2 to 44 with sufficient bucket storage. Substring induction and invalid work layouts remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-final/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-final/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceFinal.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-final/check.go)

Evidence SHA-256: `9e846738cc7d6ab6c931dfd0a1618c26573a72392c5b687ed133cc0424e4fbc2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6624dd4ffb49d9f82db10a7b40d76c0e3bdc0095e5a0a550a72f2a5ce62d9f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b253e0639cd06547ff66e05348e53d6247d16d0ae0a3fcbcef2320e00f4bb47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e484da77680db6bee37d841ff1de9758997ae66dd97d94cb11176efe5dfeee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de0be3a1cdd7e69e4b2649f932169efb7c9983476eccace13679ebcf871a701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d46fbbf6f3b14bb798ee266305d948a7134eca80ef9d5343d8471fc7755be472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b018d8939ff8472825686acbc1ce78e34d35cd063f325e3162a8509b81819c`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The final left pass seeds the last suffix and walks positive work entries for int64 symbols, retaining established positions and flagging queued type transitions. The fixtures distinguish leaving the last suffix negative for [0,1] and check bucket cursors and cold-cache behavior. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,840 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `1eaefd1c7ff71fd70a967c6cec7cd581ab4a950e43bcd09d2cea11d971b19943`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
