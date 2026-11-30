# Independent review of `go/types.NewInterfaceType`

**Verdict: FAITHFUL**

The constructor retains and sorts the supplied method slice, creates receiver variables only for missing receivers, and retains the embedded slice order and backing. The stored complete flag is distinct from a computed type set.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `5105f32c67c5653aa423c3da594dbb2aba2e93b89a67754fc579af74ddf87c72`

## Independent review, 2026-11-28

The direct constructor sorts explicit methods, fills missing receivers, retains existing ones, and reuses the empty singleton. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `94ec237d86f344a0737efcc2031962e456c7b04f1f5d3b23d662e036c83a5c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3251ac3488fe6791e4cd01c51cad6186b3f6b3458b3a53c7ac0633ebedcb2189`.
