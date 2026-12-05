# Independent review of `encoding/gob.mapType.string`

**Verdict: FAITHFUL**

The pinned entry point initializes a fresh seen map. Its helper marks each fresh descriptor, renders the key before the element, and carries the key's updates into the element traversal. The Lean equations establish that ordering and the repeated-ID fallback within the modeled resolved maps. Display text for nonmap leaves is an input.

The exact Go 1.27.0 darwin/arm64 comparison passed 768 deterministic profiles covering all key and element edge assignments for two map nodes and two scalar leaves. Three naming profiles cover distinct names, identical Unicode names, and empty names. The independent control checks a shared child and a mutual cycle. In the first case, the child renders fully as the key and by name as the element. Discarding the key's marks fails the shared-child theorem and would render the child twice. The native control also calls the same root twice to check that each call starts with fresh state.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=mapType.string
```

[Model](../../../../lean/GoLean/Encoding/Gob/MapTypeString.lean) · [Comparison](../../../../difftest/encoding/gob/map-type-string/check.go) · [Independent control](../../../../difftest/encoding/gob/map-type-string/review/main.go)

Evidence SHA-256: `4af480294ff009ae312f3b4c02ab78fe62398ffe0960531f32b9a90051412ccc`
