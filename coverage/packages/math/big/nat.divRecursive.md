# Independent review of `math/big.nat.divRecursive`

**Verdict: FAITHFUL**

The source clears the supplied quotient before entering its recursive work routine. The model records completed windows. The literal control includes an initialized quotient window with zero result and a normalized 40-word divisor with a two-word quotient and nonzero remainder.

Pinned Go 1.27.0 and compiled Lean passed 61,050 shared rows on darwin/arm64, including 1,050 fixed cases and 20,000 per seed for 17, 2718 and 65537. The independent control passed five literal fixtures and rejected six altered expectations. The native division comparison also checks the divisor and guard words remain unchanged. The scoped kernel audit passed the registered properties. Division uses prepared disjoint windows and normalized divisors within the registered bounds. The registered model abstracts intermediate quotient correction and stack storage. [Independent control](../../../../difftest/math/big/nat-div-internal/review/main.go)

Run the control with `go run ./difftest/math/big/nat-div-internal/review`.

Evidence SHA-256: `3920e3e96c63eb5a40077bfbb6a8930113866bc1a0ec483f087d7b1998edba37`

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `fbf93af5f5348dfb1f6a4601db8d474eaff0a882c864dc25f5df4fecee2253a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a391523dd904be006ee2f077201324eb5c1f2dc2f5e92ee0dcc8808527e4271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bda6bbbe93bc8531beedfc3c7bc68e5f08578143d84055072b0add305a59eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5959bbf8943821781c877fd85b3f39eaea25363641153c3b49ecdd9eecc6138`.
