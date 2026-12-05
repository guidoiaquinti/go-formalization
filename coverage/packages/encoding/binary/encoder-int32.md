# Independent review of `encoding/binary.encoder.int32`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 4-byte delegate view, offset commitment after successful delegation, and the signed bit pattern. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `45ae8048434742612e30a61a1cf6fef851079777ea7af47599a46cdc6f70a554`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `f81abd88aa62ed1f0b623547f794a92e3c888498f42d070c9f4a1a840ff25300`.

## Previous HOLLOW verdict

The theorem fixes delegation using the same fixed-width argument bits. It does not establish the delegate’s 4-byte view or the offset and backing state across success or delegate panic. The underlying word method registers a bounds equation only. Advancing before a panicking delegate preserves the wrapper equation. The native control verifies retention of delegate writes with an unchanged offset.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `9d76fef3a871cd088b8073aa3368903b05d1c8f0eb8a977b083886b34a8d6596`.

Previous evidence digest `a6497a496d3da01dc0a9706b86db216b787bff8f6f2f5a79c964a96c4961c945`.
