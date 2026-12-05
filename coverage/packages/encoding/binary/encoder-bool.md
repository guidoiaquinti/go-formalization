# Independent review of `encoding/binary.encoder.bool`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper writes canonical zero or one and advances only after the backing write succeeds. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `3541a0b07216b5504cd4a95209bfbfc3924f2a7bcb22b9274ffe87052fb6efcd`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `0648c04adf329ad8c92ee4fe30d3e8281ff553055576cbfb9f421bf77bdf2c05`.

## Previous HOLLOW verdict

The theorem fixes the argument and delegation to the unsigned byte writer. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing allowing the unsigned byte writer to write beyond the logical slice length satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `5619c4e5760cb41ba9d0600a5f02f52bb57ad6350c9b373dc21d77beadf509aa`.

Previous evidence digest `73c4789b8dd6ce2b2032e826779f16f8674e2f0ea7e72d3c166b06655296d081`.
