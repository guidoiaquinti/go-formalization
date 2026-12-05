# Independent review of `encoding/binary.Write`

**Verdict: FAITHFUL**

## Current revalidation

The model issues one finite writer call, preserves a nonempty predeclared byte-slice alias and propagates the writer outcome independently of its count. The native control checks those observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `b7a8dc17dd0d4ee153cc2b7edd83fd0f0dfc90c7072f517c74969b49adc7b30f`

The independent reviewer checked the single callback, ignored count, and aliased nonempty byte slice against pinned Go. The layout equation fixes payload bytes and aliasing. The writer outcome is modeled by class and the comparison checks error and panic identity. Unsupported values use the unsupported form.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,644 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation fixes zero writer calls for unsupported input. Zeroing payloads for supported inputs preserves it. The control distinguishes writing existing byte slices by alias from writing defined-byte slices through an independent buffer.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,644 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 9 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/PublicStream.lean) · [Comparison](../../../../difftest/encoding/binary/public-stream/check.go) · [Reviewer control](../../../../difftest/encoding/binary/public-stream/review/main.go)

Previous evidence digest `1244793a954c442813be12dcd52a028b5d4c732ffa0215c1a4e60a8f68cd52ea`.

Previous evidence digest `6b9fbdb23ea17bb40d9105e2ba4e08d3cd3a54a4ea6f6b0e23496738e47515b9`.
