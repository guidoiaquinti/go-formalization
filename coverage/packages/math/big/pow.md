# Independent review of `math/big.pow`

**Verdict: FAITHFUL**

The word accumulator begins at one for all exponents and is multiplied only while the exponent is positive. The control compares negative and zero exponents, a square that wraps to zero and the square of the all-ones word that wraps to one.

Pinned Go 1.27.0 and compiled Lean passed 63,584 shared cases on darwin/arm64, including 3,584 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal cases and rejected seven altered expectations. The scoped kernel audit passed the registered properties. Scope covers the registered native word arithmetic and normalized magnitudes, with disjoint or exact same-start storage. [Independent control](../../../../difftest/math/big/nat-scalar/review/main.go)

Run the control with `go run ./difftest/math/big/nat-scalar/review`.

Evidence SHA-256: `ed3d72df0190c51342a5c23c80ed92b29d2d79044417711664fcacce478f9440`

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `479fddbdf1b988efffe398699d53ef7e6a67f94e277732e787589b9d0d738a41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fae31c4b14be783ea2a23fe3b6d4857bd0743cebfa42da183eb05882373d411`.
