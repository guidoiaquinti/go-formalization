# Independent review of `math/big.karatsubaSqr`

**Verdict: FAITHFUL**

Pinned Go checks twice-length output before doing any writes. The middle term subtracts the squared half difference from the sum of the low and high squares. The control checks this identity above the recursive threshold with an odd-length split.

Pinned Go 1.27.0 and compiled Lean passed 60,304 shared fixtures on darwin/arm64, including 304 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checked five literal cases and rejected six altered observations. The native bridge checks untouched inputs, guard words and the full destination on documented pre-write errors. The scoped kernel audit passed the registered properties. Scope covers disjoint word windows through the registered bounds. Recursive products are modeled as exact values. [Independent control](../../../../difftest/math/big/karatsuba/review/main.go)

Run the control with `go run ./difftest/math/big/karatsuba/review`.

Evidence SHA-256: `39587dc1cefac914e317289a247e6933b08d50f57e85d55ffbd39860b571f6d3`

I independently replayed 304 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `6f17a28de83d77dbdb1ceff4db32f45aa8c86cea64c141617290b3df8d6cbcbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d2d0639e2287dfa4303e0ebf9b684a4d0987512d83e168d957a44e55da5755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9cac3b213bf66c077120cce07c571cbc5da9775672580b742fe2fb173490e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39929f3c75974474892dea9c646ba814c273280de84c258e62b4ad1651df04f`.
