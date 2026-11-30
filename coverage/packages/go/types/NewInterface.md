# Independent review of `go/types.NewInterface`

**Verdict: FAITHFUL**

The legacy constructor converts the supplied named pointers to embedded Type identities in order, then delegates. The control checks empty singleton reuse and nonempty metadata.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `9893ddb89c653c5c1b3bc2686a65491786a60ff284b794ab565b733d58ce641c`

## Independent review, 2026-11-28

The legacy constructor preserves named embed identities and reuses the empty singleton. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `6c29b888cecc1362b111c158d28ed19d06e9a81022008ba0fa24ec12cf6689f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a06151cf73ca2e1ba76f8aafd44080d9f9fbf6c182bae00774c811c3ec112b35`.
