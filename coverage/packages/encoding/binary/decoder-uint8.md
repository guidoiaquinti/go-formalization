# Independent review of `encoding/binary.decoder.uint8`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper returns the raw byte and advances only after a successful read. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `243bbb2739506330e0ab60fbd595ad061957b4aa621a90d748fe61a92c90b716`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `40c77b0fc81c589a466d540309f529b02833dbd23897e151d2ac6e9897ea2ea3`.

## Previous HOLLOW verdict

The theorem fixes the successful unsigned byte and offset. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing accepting offset 2 in a two-byte logical view with spare capacity satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `5d8e6c4248bcbe1fc6bfba0430bfaec4c3bec225e135c27bdf309a596a812aa4`.

Previous evidence digest `9a066c14f2db573d1fdbb55f7b4dae539c4cd58936c9be4e7831d272d86731c1`.
