# Independent review of `encoding/binary.encoder.int64`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 8-byte delegate view, offset commitment after successful delegation, and the signed bit pattern. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `70ea1d2ddb351dcc865ccbe31196a21e78a342782e595c9d6d50cce46ff3655f`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `b179433e393031f864c57654360e1f093c205e1f229932dcaecefbd639d92d6c`.

## Previous HOLLOW verdict

The theorem fixes delegation using the same fixed-width argument bits. It does not establish the delegate’s 8-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `e45dc5f061d0f7874c50bd31a0d0dcc02d172720a3e4a0d403376564f7c21e79`.

Previous evidence digest `38eb7fde939b8429f0ae1d0ea2d57cc0162a59ea6291b0593deb8d7d6909a5ff`.
