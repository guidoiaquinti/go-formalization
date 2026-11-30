# Independent review of `math/big.mulW`

**Verdict: FAITHFUL**

The pinned routine delegates the magnitude to multiply-add with addend zero, then assigns the raw sign by comparing the input signs. The control distinguishes zero-product sign, reused storage with a written zero carry, and growth with unchanged old aliased backing.

Pinned Go 1.27.0 and compiled Lean passed 63,584 shared cases on darwin/arm64, including 3,584 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal cases and rejected seven altered expectations. The scoped kernel audit passed the registered properties. Scope covers the registered native word arithmetic and normalized magnitudes, with disjoint or exact same-start storage. [Independent control](../../../../difftest/math/big/nat-scalar/review/main.go)

Run the control with `go run ./difftest/math/big/nat-scalar/review`.

Evidence SHA-256: `1a6f8e98ef217e9cbafc14a4f5319300a45f25dd76658809446d2d12a4d61363`

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `7d882938915bc21147c1ce8148adf282205e8401fbffbb3e35c13876f202b299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d504359623b875277977ce2ad73b05d1c89d9e4ece49bd4a96f1ab7690c6f472`.
