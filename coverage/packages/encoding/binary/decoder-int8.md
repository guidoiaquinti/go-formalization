# Independent review of `encoding/binary.decoder.int8`

**Verdict: FAITHFUL**

## Current revalidation

The byte helper returns the fixed-width signed interpretation and advances only after a successful read. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `a6347231ee3891a659438067ca0365e15461eda803473a5cc824f2845ca71afc`

The general equation decides the bounds result from the visible slice length and offset. A successful read or write fixes the value, exact cursor advance, and, for writes, the single changed byte with all other backing bytes preserved. The replay passed 67,171 profiles and all eight reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `2cda0c1a013ebb44d3f8d900bc05087cb4a923c78386c8fadceb4ebbf2bdfc97`.

## Previous HOLLOW verdict

The theorem fixes the conversion of a successful delegated byte read. The registered evidence lacks an equation guaranteeing panic before offset or backing changes for invalid offsets. A model allowing returning a value when the delegated read failed satisfies the registered theorem or its delegation equation. The native control checks that an offset equal to the logical length, with spare backing available, panics without changing the state.

On Go 1.27.0 darwin/arm64 the comparison and control passed 7,171 boundary profiles and 60,000 seeded profiles, plus eight control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderByte.lean) · [Comparison](../../../../difftest/encoding/binary/coder-byte/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-byte/review/main.go)

Previous evidence digest `7c1ff5ebb499e1752b38304f06835e888e8fe336d37fa2fc39062dc0a23964f6`.

Previous evidence digest `36c79e9beea47e23fcddeb69ace7621a01357a66c130b60c494ea057bc2be977`.
