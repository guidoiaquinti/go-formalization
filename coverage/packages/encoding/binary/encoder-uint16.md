# Independent review of `encoding/binary.encoder.uint16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 2-byte delegate view, offset commitment after successful delegation, and the unsigned word. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `7d4c08ceed4fa099a4ca3c16510228da4ab352118e8b884d03cd2d069eb4ac01`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `0df0bd3ebd05bb01981c12ae70eb6ada252c4f3b64dfdba5acc4ed0eb2dc980c`.

## Previous HOLLOW verdict

The bounds equation fixes slice failure before any call. The registry lacks an equation for the requested 2-byte two-index view, the successful operation and offset advance, or the state after a delegate panic. Advancing before a panicking delegate preserves the registered bounds equation. The native control checks that delegate mutations survive the panic and the offset remains unchanged.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `20bedba01cfe29f9677401702f956fa8884a2ad4622bddca5a537bf4c640ee8d`.

Previous evidence digest `84cad9b6b8e75703a07fc653253f795f91a4fa96bbc38cd2282c050a909e8181`.
