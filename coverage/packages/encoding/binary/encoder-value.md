# Independent review of `encoding/binary.encoder.value`

**Verdict: FAITHFUL**

## Current revalidation

The value traversal proof visits fields in order, clears blank fields and preserves writes completed before a later bounds failure. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `e3b0b101949a8430624ef06df2daf3388cedd3c2ee9f21a7e1092676e466ddfc`

Checked component order and handling of blank fields against the field component plan. The equation specifies the state and cursor after complete components, including the effects that survive a later bounds panic.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 63,136 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation fixes zeroing a single blank field that fits. Reversing bytes for nonblank values or discarding their earlier writes on later panic still satisfies it. The control requires the first complex component write to survive a later bounds panic.

Pinned Go 1.27.0 darwin/arm64 comparison passed 63,136 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 7 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/CoderValue.lean) · [Comparison](../../../../difftest/encoding/binary/coder-value/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-value/review/main.go)

Previous evidence digest `2ea4788261ec54b3dc320be84cbddce39077ef8106d1ff130a56e0e198c2fab3`.

Previous evidence digest `6372b1986d47fc33eec861b5f1428266acd49b8b3d190115f5a5e4172ef90211`.
