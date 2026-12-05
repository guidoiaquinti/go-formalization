# Independent review of `encoding/binary.decoder.int32`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 4-byte delegate view, offset commitment after successful delegation, and the signed interpretation. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `951448311a6a2f142be59bac3ef8295c94ce4c69b59f0b0f5814d48f56db94c3`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `1d940a93c52e5a7ff53530424c6b4853f747b6f416879fb2ff4787370ff5c548`.

## Previous HOLLOW verdict

The theorem fixes the signed conversion of the delegated value. It does not establish the delegate’s 4-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `6b0bc696174786669f23c94aadf81c82788712fa8e85150a980c9e771cc74e88`.

Previous evidence digest `a2066cbbbd3320a589bf80e9f600138334f6e41d7858df9d2dc39a0f0e858ee4`.
