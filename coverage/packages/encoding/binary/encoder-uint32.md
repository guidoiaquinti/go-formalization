# Independent review of `encoding/binary.encoder.uint32`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 4-byte delegate view, offset commitment after successful delegation, and the unsigned word. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `f7408f92c898e32643883e270d4f442db96b99fb85fe3bad027d7802d64ac4a1`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `91d71d1894d4973c1eb2caca3d679d6e1655eb6a18340357a32dda5ee6f5f736`.

## Previous HOLLOW verdict

The bounds equation fixes slice failure before any call. The registry lacks an equation for the requested 4-byte two-index view, the successful operation and offset advance, or the state after a delegate panic. Advancing before a panicking delegate preserves the registered bounds equation. The native control checks that delegate mutations survive the panic and the offset remains unchanged.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `f8c3b2d9d7ea723efb0735be691b13bfe15116a822048e4b01ea4a2287f81fa3`.

Previous evidence digest `c6220e57fcfde5ab55e82f26443a9e4715e0f60b1bf7af517c7c974eb6249f47`.
