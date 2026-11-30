# Independent review of `go/types.Interface.Underlying`

**Verdict: FAITHFUL**

The method returns the original interface identity, including for the shared empty singleton.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `16da89c9b4e4466890100124b8b855a3926cb3cb2d160bcf21848bdb6011562a`

## Independent review, 2026-11-28

The underlying interface is the receiver itself, including the nonempty receiver used in the identity control. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `c0097034549b1b211b5c9dc76d4f91cf3c85a9365555a05e6fc5671d3eea7464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `155e130270fa6d1e30cf35743d6ec86aedcf9dad61b2bbc065c98b6f0a882b7f`.
