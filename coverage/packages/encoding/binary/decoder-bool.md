# Independent review of `encoding/binary.decoder.bool`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper checks one bounds position before advancing the cursor, and every nonzero byte decodes as true. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `f92cb98cbb12fddeb178917a8eab3d550049a09ed5388bc8357e316d169e14de`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `9ef3561e80d7cd1c20c81b72bf67b2b2ca7905f26bd0ad18ac437b3c3ee08262`.

## Previous HOLLOW verdict

The theorem fixes the conversion of a successful delegated byte read. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing returning a value when the delegated read failed satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `105eb1420eb2f0afff7ac7c377a1cf7476ed8354c3e5de1517577efaf9e0311e`.

Previous evidence digest `0b6607c8434ec4dc6d8df58142db791236e30b076931bd10097296b0e51311f9`.
