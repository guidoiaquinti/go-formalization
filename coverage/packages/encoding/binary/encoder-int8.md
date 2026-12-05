# Independent review of `encoding/binary.encoder.int8`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper stores the signed byte's fixed-width bit pattern and advances only after a successful write. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `e4f3279d0cc7104ba6c9501c9c8b129e68dba90b5b6ca58d9ce69d4dbfb6aa92`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `e57631cb7eed3e72ffac33ac053ccae76f401b8a6255f91058e64d2468ac020e`.

## Previous HOLLOW verdict

The theorem fixes the argument and delegation to the unsigned byte writer. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing allowing the unsigned byte writer to write beyond the logical slice length satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `0430f9c18dca445b019aaf9ce6efcae731e9b2c4ada7df9fe1a3a76b68f57669`.

Previous evidence digest `084a117315b281797e8e20aa28e293f77ff5d7074cb94e65668ee1bf113f3af9`.
