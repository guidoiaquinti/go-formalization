# Independent review of `math/big.maxPow`

**Verdict: FAITHFUL**

The continuation guard divides the native maximum by the base before multiplying. The control checks base two at the final representable power and a near-maximum base that cannot be squared.

Pinned Go 1.27.0 and compiled Lean passed 63,584 shared cases on darwin/arm64, including 3,584 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal cases and rejected seven altered expectations. The scoped kernel audit passed the registered properties. Scope covers the registered native word arithmetic and normalized magnitudes, with disjoint or exact same-start storage. [Independent control](../../../../difftest/math/big/nat-scalar/review/main.go)

Run the control with `go run ./difftest/math/big/nat-scalar/review`.

Evidence SHA-256: `e0f7cc359bf0c66ca9e555cf25f8a662c981107bfd7c200f7db63c55dcc6683b`

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `39cb732e719c7b63a1663f0edaa03e94b973061a4f6ebe0533e6bcf0a9b119e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb4055aac492f0d808ea9f2c5e1e321a53d1337c4c46eb8bdcf669f3599c6d11`.
