# Independent review of `encoding/binary.decoder.uint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 2-byte delegate view, offset commitment after successful delegation, and the unsigned word. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `d8e7c25613cc50fc761f5cc0b2364327cd8d3b52ef327bfea905b0bd736e1010`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `b0e68f4facaccbc88bce26d33ecb9be421be2af5aa487ca9f278cf7422f81957`.

## Previous HOLLOW verdict

The bounds equation fixes slice failure before any call. The registry lacks an equation for the requested 2-byte two-index view, the successful operation and offset advance, or the state after a delegate panic. Advancing before a panicking delegate preserves the registered bounds equation. The native control checks that delegate mutations survive the panic and the offset remains unchanged.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `dc65ba89fee49c36747529c4b00c8fee30428ec2a1cf7bf87af29252e23f5a31`.

Previous evidence digest `35c30792ca0a5f4377cade64600488c56f1cef385ee4c5c4d67ed5d5308ad3cd`.
