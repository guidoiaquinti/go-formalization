# Independent review of `encoding/binary.decoder.value`

**Verdict: FAITHFUL**

## Current revalidation

The value traversal proof orders fields and complete scalar or complex reads, skips blank fields, and retains earlier committed fields when a later access fails. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `2620f8acc1a9dfae33a1d256dd320c35f3c80e54a8a3d00ea932c33f6a9ffc15`

Checked scalar, complex, array, slice and struct traversal against the field component plan. Processing a blank field skips its bytes. A failing read does not advance the cursor and the equation retains previously completed effects.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 63,136 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation says a blank field is skipped. Changing every nonblank decoded scalar to zero still satisfies it. A control decodes the first complex component on a short view and observes that the second component remains unchanged.

Pinned Go 1.27.0 darwin/arm64 comparison passed 63,136 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 7 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/CoderValue.lean) · [Comparison](../../../../difftest/encoding/binary/coder-value/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-value/review/main.go)

Previous evidence digest `d4eceffb2d586efdc9f4de041e666b7b3e20a20cabf813760191e29c2043e45c`.

Previous evidence digest `5ad8d465ba3a2fe964b87bbf53c2c4405f35b71f23cf2a1b6d1db9002bdfb90d`.
