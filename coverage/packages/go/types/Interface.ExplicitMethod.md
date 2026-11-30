# Independent review of `go/types.Interface.ExplicitMethod`

**Verdict: FAITHFUL**

The method returns the original pointer from the sorted explicit method slice at a valid index.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `c0fb0d5d4d2e65c67e75e966b71fd50db0c1874fcf180743f132655eeb286d70`

## Independent review, 2026-11-28

Positional selection returns the expected method identity after sorting. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `53948629ecad4bb6fc85eaac91b09853a09bcdb7e53ce0347ca4c7b1b68fddc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f21ed1532505f1cbb800fa6a44ac6d487e99936eecefee125984dc6699e7f5`.
