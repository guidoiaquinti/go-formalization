# Independent review of `encoding/gob.typeId.name`

**Verdict: FAITHFUL**

The receiver reserves zero and uses the live registry. On an absent interface it returns the literal `<nil>`. On a present interface it dispatches to the descriptor’s `name` method. The stable snapshot permits both source lookups to use one projected table. The Lean equations distinguish missing entries from present descriptors, including a typed-nil pointer whose concrete method dereference panics. The method result is a raw-byte value or a projected panic outcome. Concurrent mutation, name method side effects and wire behavior are outside the claim. [Pinned receiver and name method](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L207-L246) · [Lean model](../../../../lean/GoLean/Encoding/Gob/TypeIDName.lean)

On Darwin arm64, `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=typeId.name` passed 51,536 exact profiles. The corpus covers 280 boundary combinations, all 256 one-byte names, and 17,000 arbitrary raw-byte names per PCG seed (17,0), (103,0), and (2027,0). [Comparison](../../../../difftest/encoding/gob/type-id-name/check.go)

The independent Go control passed eight fixtures and rejected three plausible wrong implementations. Accepting slot zero failed one case. Calling the debug rendering method failed two, including a descriptor with an overridden name callback. Treating a typed-nil `*CommonType` as absent failed the panic case. The control restores the registry under the type lock. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/type-id-name/review`. [Reviewer control](../../../../difftest/encoding/gob/type-id-name/review/main.go)

Evidence SHA-256: `9d2e34aa6d765546cbf180408497192512e4fa6aebc6fef659a294d1c43473da`
