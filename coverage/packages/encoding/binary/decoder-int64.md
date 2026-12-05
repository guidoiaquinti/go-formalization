# Independent review of `encoding/binary.decoder.int64`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 8-byte delegate view, offset commitment after successful delegation, and the signed interpretation. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `aa31c10cc1cfdaa6389cdee8288032665468335bf03c0ae7aec3cf288e978219`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `8ff20bf939a5e0fd173dcfb0ca5ba89c4e8b2c9fba5377c6dbac69ef955d2e1e`.

## Previous HOLLOW verdict

The theorem fixes the signed conversion of the delegated value. It does not establish the delegate’s 8-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `165c83f24647a49b76bfd9e30fb5ae214ed573e33d66395691a8a6bce315587a`.

Previous evidence digest `c35cf74bf02d6ce7bf0e3c20981a96d4051952e15f91c08441b6a7e3d54cbb89`.
