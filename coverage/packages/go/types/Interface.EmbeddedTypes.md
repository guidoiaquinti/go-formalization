# Independent review of `go/types.Interface.EmbeddedTypes`

**Verdict: FAITHFUL**

The iterator traverses stored entries in supplied order, retaining alias identity and respecting callback stop.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `169332d5b69e086a83f8b6a221d46b3a29f86899fe36c9a2ba873d67b31c9e88`

## Independent review, 2026-11-28

Embedded iteration preserves source order and honors the consumer stopping point. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `1d6fdd23115d11c5f19635f3fe8ea2dc5aee18cf898f17e5bf392da3d74d3433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `698e41dffdf23cfcce3a9bb65ccca89021d127a06d3943f534a80ac9975e24c5`.
