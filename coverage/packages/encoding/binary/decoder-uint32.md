# Independent review of `encoding/binary.decoder.uint32`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 4-byte delegate view, offset commitment after successful delegation, and the unsigned word. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `1c679556f31d9f0979f62b8a6836a1a389ece849a9035248fed89f59062edfd1`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `321fa3949c6d8d22fa9df75171a6c1fd328f7131af2ca636cfc6736d60859dd6`.

## Previous HOLLOW verdict

The bounds equation fixes slice failure before any call. The registry lacks an equation for the requested 4-byte two-index view, the successful operation and offset advance, or the state after a delegate panic. Advancing before a panicking delegate preserves the registered bounds equation. The native control checks that delegate mutations survive the panic and the offset remains unchanged.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `9de524db73217bc83432580ad68d28e3fa46b265cd5a07a6e978fbf0e84aff57`.

Previous evidence digest `3d525e81ca7894888e0392bd5d50a3ef9812c72bf69dca41c7fdf9f12e316419`.
