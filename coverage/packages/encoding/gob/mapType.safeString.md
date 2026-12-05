# Independent review of `encoding/gob.mapType.safeString`

**Verdict: FAITHFUL**

The pinned source returns a seen-true map's name and otherwise marks the root before rendering the key and element with shared seen state. The Lean equations establish the display and caller map for a seen root, a fresh root, and a shared-child graph. They preserve entries that traversal leaves untouched. A nil map panics on insertion. The claim covers resolved map descriptors and abstracts the display of nonmap leaves.

The exact Go 1.27.0 darwin/arm64 comparison passed 20,739 deterministic profiles. The independent Go and Lean control starts with false entries for the root and shared child, an already-true scalar, and a false unrelated entry. It checks both marks, both preserved entries, the child name in the element position, and the unchanged second call. A separate control checks the nil map. Treating false as seen or clearing unrelated entries fails the proof and changes the expected result in the shared-child control.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=mapType.safeString
```

[Model](../../../../lean/GoLean/Encoding/Gob/MapTypeSafeString.lean) · [Comparison](../../../../difftest/encoding/gob/map-type-safe-string/check.go) · [Independent control](../../../../difftest/encoding/gob/map-type-safe-string/review/main.go)

Evidence SHA-256: `60900869b40d8605bac2e69af8ccc20a47b2fe12065e341d4e694f9138d4a3f7`
