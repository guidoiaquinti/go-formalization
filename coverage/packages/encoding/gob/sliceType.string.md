# Independent review of `encoding/gob.sliceType.string`

**Verdict: FAITHFUL**

The pinned formatter starts with a fresh seen map, adds one pair of brackets per fresh descriptor, and stops at the first repeated ID or a non-slice leaf. The registered theorems characterize distinct chains and a repeat of any earlier ID in an arbitrary distinct prefix. They also exclude any suffix after the first repeat from the result. The independent Go control calls the same descriptor twice for a three-descriptor cycle beneath an additional outer slice. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L401-L409)

The exact comparison passed 68 deterministic profiles on Go 1.27.0 darwin/arm64. The independent Go and Lean controls passed. Recognizing only the newest seen ID failed `sliceTypeString_revisit`. Without the rejected proof, that mutation returned `[][][]` instead of `[][][]gobSliceDisplayFirst` on runner row `4`.

[Model](../../../lean/GoLean/Encoding/Gob/SliceTypeString.lean) · [Comparison](../../../difftest/encoding/gob/slice-type-string/check.go) · [Independent control](../../../difftest/encoding/gob/slice-type-string/review/main.go)

Evidence SHA-256: `0a47c0e290af8b29f616231ab18283890424e0f93ddf776ee7844fe3b515a2ec`
