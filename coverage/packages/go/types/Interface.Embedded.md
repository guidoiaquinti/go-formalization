# Independent review of `go/types.Interface.Embedded`

**Verdict: FAITHFUL**

The indexed method unaliases the selected entry before checking whether it is a named type. The literal control distinguishes a named alias result and a nil result for a basic entry.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `21180f55b347aaf7625f6e29a49139eddc1ca4c0a7fa3c7f8ed9f99e0ac610ef`

## Independent review, 2026-11-28

The legacy accessor returns the selected named embed or nil for an unnamed selected type. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `3b56a08912c1a678ecceb7bc54ecb308019d03c44c6c02d1e5c6952aff8ed3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dc539c5b5dcf15a84f1abfe285d9600f272fa8958d3d3d2aaf4b72ca6af8ee2`.
