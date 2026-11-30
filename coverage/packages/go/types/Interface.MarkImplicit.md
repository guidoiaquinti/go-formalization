# Independent review of `go/types.Interface.MarkImplicit`

**Verdict: FAITHFUL**

The method sets the implicit flag. The control calls it only on separately allocated nonempty interfaces.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `5a692e60bc18b1bd56c48fa88ba5a95a686bd086d267f88ce7bc3ebfbb0267bb`

## Independent review, 2026-11-28

The flag changes for a populated interface, while the shared empty interface ignores the mark. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `b1d3478818c5eaaae0ed3f548b0ba854f0f58b5b7e9e54b83d58441fa6684783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `904838982c54f512dea1d60275f1d911f22416cb4862f0dd16b57e517151c504`.
