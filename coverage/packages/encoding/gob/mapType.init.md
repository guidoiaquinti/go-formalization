# Independent review of `encoding/gob.mapType.init`

**Verdict: FAITHFUL**

The pinned source first assigns an ID to the receiver if needed, then separately reads the key and element IDs. The Lean equations establish the resulting receiver fields for fresh, registered, and self-referencing descriptors. The native fixtures check actual registry growth and identities, including the distinction between a self-reference and a distinct descriptor with ID zero.

The exact Go 1.27.0 darwin/arm64 comparison passed 500 deterministic profiles. The independent native control initializes a map with itself as the key and an unregistered child as the element. It then registers that child and reinitializes the same receiver, checking that the receiver retains its original slot while reading the new IDs. Two Lean rows check the same transitions with symbolic registry IDs. Reading the old receiver ID for the self-reference or swapping the key and element fields fails the result equations.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=mapType.init
```

[Model](../../../../lean/GoLean/Encoding/Gob/MapTypeInit.lean) · [Comparison](../../../../difftest/encoding/gob/map-type-init/check.go) · [Independent control](../../../../difftest/encoding/gob/map-type-init/review/main.go)

Evidence SHA-256: `a66cdbf2b47b24fd12ba0d2372301d3a7376d4cde4299069918931ed2b2775d0`
