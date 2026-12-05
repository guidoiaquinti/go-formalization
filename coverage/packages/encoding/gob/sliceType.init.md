# Independent review of `encoding/gob.sliceType.init`

**Verdict: FAITHFUL**

The pinned initializer registers the receiver before inspecting its element, reserves the next slot for a distinct fresh element, and stores the resolved element ID. The three registered equations cover self-reference, a distinct registered element, and a distinct fresh element, with fresh or registered receivers in each case. The independent native control checks registry slot identities, a fresh self-reference, and relinking the registered receiver without growing the registry. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L390-L399)

The exact comparison passed 120 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and three Lean rows passed. Reading the receiver's old ID for self-reference failed `sliceTypeInit_self`, and allocating the element before a distinct fresh receiver failed `sliceTypeInit_freshElement`. Without the rejected proofs, the witness rows produced `193 0 1;Ω;` instead of `193 193 1;Ω;` and `192 191 2;Ω;` instead of `191 192 2;Ω;`.

[Model](../../../lean/GoLean/Encoding/Gob/SliceTypeInit.lean) · [Comparison](../../../difftest/encoding/gob/slice-type-init/check.go) · [Independent control](../../../difftest/encoding/gob/slice-type-init/review/main.go)

Evidence SHA-256: `1a8d121750771b3bbe1273461f6566f873a69822c91ff3b1ff76ce986a29826a`
