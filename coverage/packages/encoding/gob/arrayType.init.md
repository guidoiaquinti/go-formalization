# Independent review of `encoding/gob.arrayType.init`

**Verdict: FAITHFUL**

The pinned source first assigns an ID if the descriptor is fresh, then reads the element ID and stores the length. The Lean equations specify every modeled output for fresh, registered, and self-referencing descriptors. The native fixtures check registry growth and the actual receiver pointer. The model represents the registration event and next ID explicitly and takes the ID of an ordinary resolved element as input.

The exact comparison passed 180 deterministic profiles with real descriptors on Go 1.27.0 darwin/arm64. The independent Go and Lean control initializes one descriptor with itself, then changes its element and length by calling the same method again. Reading the old receiver ID for the first element yields zero instead of the assigned ID and fails the self equation. Assigning a fresh ID on every call fails the registered-descriptor equation and would append twice.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=arrayType.init
```

[Model](../../../../lean/GoLean/Encoding/Gob/ArrayTypeInit.lean) · [Comparison](../../../../difftest/encoding/gob/array-type-init/check.go) · [Independent control](../../../../difftest/encoding/gob/array-type-init/review/main.go)

Evidence SHA-256: `2b094f4922abfe0d6c4b6f569a878cb98a1d20bfebc98be9af5cb203f147adf1`
