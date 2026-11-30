# Independent review of `math/big.karatsuba`

**Verdict: FAITHFUL**

Pinned Go checks both equal source length and exact twice-length output before doing any writes. At the recursive threshold the model splits with the ceiling half and keeps the sign of the half-difference product, then recombines with the low and high products. The control checks both signs through explicit radix-polynomial coefficients, including an odd-length split.

Pinned Go 1.27.0 and compiled Lean passed 60,304 shared fixtures on darwin/arm64, including 304 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checked five literal cases and rejected six altered observations. The native bridge checks untouched inputs, guard words and the full destination on documented pre-write errors. The scoped kernel audit passed the registered properties. Scope covers disjoint word windows through the registered bounds. Recursive products are modeled as exact values. [Independent control](../../../../difftest/math/big/karatsuba/review/main.go)

Run the control with `go run ./difftest/math/big/karatsuba/review`.

Evidence SHA-256: `13f68521bf732ddd10879a4fee68b4e7981cea651ca38e6a9492c971f29f9f45`

I independently replayed 304 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `e4304b3ac9e1b218bbd1270621aa2b5313e86bd550ed485feb58bdf5450cd266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05661d7f39418c418baba9f839327252e49d14d16bf46705c71e0296a681403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7456c6b50d775e4bdc18dfb6d580a635cb4de6fbaf7acd9fc89c7822f461b13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298893e382348d7f949320dfbf7faba5d61f53022f09ad391fb95299160f5dc3`.
