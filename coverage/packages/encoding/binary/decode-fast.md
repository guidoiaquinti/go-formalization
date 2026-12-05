# Independent review of `encoding/binary.decodeFast`

**Verdict: FAITHFUL**

## Current revalidation

The theorem fixes recognized pointer and slice selection, byte order, and the unchanged destination suffix on early failure. The direct comparison exercises each supported family. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `205f0fb8c64ee354bf867fc5cd922a3ad9cb62c5296ab9f345831619ad7ea177`

Checked the Go type switch and byte-order reads against the complete-field specification. Short multi-byte reads stop before updating their field. Byte slices use copy semantics while bool and int8 slices keep completed writes even on a bounds panic.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,640 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation covers rejection of scalar destinations. Reversing the ordering of successful decoded lanes leaves it true. The control fixes a float bit pattern decoded from 7f,80,00,01 and checks that unrelated destination cells survive.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,640 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 9 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/FastCodec.lean) · [Comparison](../../../../difftest/encoding/binary/fast-codec/check.go) · [Reviewer control](../../../../difftest/encoding/binary/fast-codec/review/main.go)

Previous evidence digest `57a9ae87f9562960e0fc38106d4f36fffea5da6b6aa978d5fdb20d2986fe23d7`.

Previous evidence digest `ffd40d509949f421ee9e23ea73e012fc01d7e873e11c8e30f8f39a2398e4ae3b`.
