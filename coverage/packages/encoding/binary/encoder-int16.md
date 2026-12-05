# Independent review of `encoding/binary.encoder.int16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 2-byte delegate view, offset commitment after successful delegation, and the signed bit pattern. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `19bada2e21656656d07e51611454cbf9185f950e54e4cfd50c597bca93428930`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `a5a5fb40fb8a733c8f26fc92c06d1f84861453dc998cb80b87e0bab919cd544e`.

## Previous HOLLOW verdict

The theorem fixes delegation using the same fixed-width argument bits. It does not establish the delegate’s 2-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `4ec0b1d0e9c36d7a09f52c49ad704ab3ce071467d49de0ffb982b9a82c9bf20c`.

Previous evidence digest `19ad8b481225743767ce6fcdc9523cef93d1cff94e2d8fa2dad39380d2654434`.
