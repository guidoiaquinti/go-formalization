# Independent review of `math/big.nat.bit`

**Verdict: FAITHFUL**

The source separates the word index from its bit offset and returns zero outside the stored window. The control checks a set bit in the second word, its immediate successor and an index beyond all four fixture words.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `497066e593b5a3af6f317bc437de94e0b03d5f0260e927848db9ad76fb7d08e4`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `08fc8f80a1df5beb7296ccf04ea250aeea7693dafafb566e92779e67ef325e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a029b0b559872193ed411b2922d4dfd14bf3b53f864ac48259b7a52848be20be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7983f541e1d9f63259550fdfa2ee1134f3cc604885c6f87931a7355b45e8970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200d635f40b52c0839990ff0c16be1c8212a405953dec0e55e46e95dd0cb9707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdc730df315073c3b68b4d1d220dfc5e31b05c89a511d2456c17fe5807d6d39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794df6fa0b0ce0766f8da8508d697909d541a73bd50d0c9dd547f6f2a6e09713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79d3c497eb1de50dee38b68c0804e0ed64674a0b69aceeda3bdcd57b4810a77`.
