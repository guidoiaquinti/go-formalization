# Independent review of `encoding/binary.encoder.uint8`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper writes the raw byte and advances only after a successful write. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `06d595352e8572e4bb92f1525474e5f2f24d50946298114ba0f65d75abaa4749`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `3f1b90f28aa93e8c8bc7dcac1cfdea8db7fd75a9cfd790bac8fbb59c7c287f16`.

## Previous HOLLOW verdict

The theorem fixes the successful byte write and offset. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing allowing a write into spare capacity beyond the logical length satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `87893aee463cc4b91ae1a426f718b83fc847e3e981aba4f02ff2950f77aa47bb`.

Previous evidence digest `d8b1fba61931f2d6b646276b0b85f1a2cfec889c12d77c158566a33f503fa563`.
