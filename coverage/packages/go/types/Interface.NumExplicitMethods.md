# Independent review of `go/types.Interface.NumExplicitMethods`

**Verdict: FAITHFUL**

This method counts stored explicit methods. The fixture includes interfaces with no explicit methods but two embedded types.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `6b63cb96670f5e81324dccb6b2229c011b2c9c1a9139f8048ceeb12c7398af6e`

## Independent review, 2026-11-28

The explicit-method count matches the full method slice independently of the selected method or iteration quota. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `8737938591c3ae2011f2329a64a3e0a8ae062ec3dc14ce5fb4ce3aee63b3b265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff723bdc25020f650318b8a1f15151329adbb849276478c7c5f83ba23aef2248`.
