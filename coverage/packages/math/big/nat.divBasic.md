# Independent review of `math/big.nat.divBasic`

**Verdict: FAITHFUL**

The source walks quotient positions from high to low and reduces each partial dividend by an estimated, corrected quotient digit. The Lean model computes the exact digit and remainder at each column. The literal control checks zero, a smaller dividend, exact division and a quotient with two populated words.

Pinned Go 1.27.0 and compiled Lean passed 61,050 shared rows on darwin/arm64, including 1,050 fixed cases and 20,000 per seed for 17, 2718 and 65537. The independent control passed five literal fixtures and rejected six altered expectations. The native division comparison also checks the divisor and guard words remain unchanged. The scoped kernel audit passed the registered properties. Division uses prepared disjoint windows and normalized divisors within the registered bounds. The registered model abstracts intermediate quotient correction and stack storage. [Independent control](../../../../difftest/math/big/nat-div-internal/review/main.go)

Run the control with `go run ./difftest/math/big/nat-div-internal/review`.

Evidence SHA-256: `a43c4625896a87df9143e2c61cfbf398bb90c85ee8659efb4d505f1568e42de7`

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `5f7e1e298942a553dd247ff11bb1bd83485a5cc0f1e49e3b67902f2f4a4d463f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a67352a9e949addd2aa185ec517e1836b6410994a89088528197df9bb5f5c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60dd8a5b7b7a0d003784f16c90c8994e1bd40e35d287ccd1dc9d450d851dd7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a655b72d7ddeeee5ce35596d21328c87bf1b30231dc148247a773e82f4f9919d`.
