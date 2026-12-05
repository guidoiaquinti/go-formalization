# Independent review of `encoding/binary.decoder.int16`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 2-byte delegate view, offset commitment after successful delegation, and the signed interpretation. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `9e5cc0946a954a88aa77412184778ccc57bb13176276bfcc738988d47d93c8b4`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `54b6982831e23b690ab7b488baaf08a36838b7973c619550bdce5ef8518a1c1c`.

## Previous HOLLOW verdict

The theorem fixes the signed conversion of the delegated value. It does not establish the delegate’s 2-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `034b6f6819d29a60c4e5f326b69b44c62e0c5487028258236f8112572a738d86`.

Previous evidence digest `63f5fdfb9d66220fad63bbda79b9a00171fdf249401e73fc8c48e45d3a1c7c54`.
