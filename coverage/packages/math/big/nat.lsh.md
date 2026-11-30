# Independent review of `math/big.nat.lsh`

**Verdict: FAITHFUL**

Reviewed author commit `29ed6ea` against pinned Go 1.27.0. The same-start equal-length zero-shift returns without writes. A zero shift with a different view length can still write a carry word, and a whole-word shift clears the front gap. The native reallocation case verifies that a carry word can force growth even when all retained digits would fit in the old capacity. The corresponding theorem and scoped axiom audit passed.

Pinned Go and Lean agreed on 3,726 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Eight literal fixtures reject eleven incorrect state observations, including capacity decisions, exact backing, zero results, same-start views and panic. The native scope uses normalized sources up to four words and bounded shifts and bit indices. Shifted overlap, other native widths and resource-limit behavior remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-shift-grow/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-shift-grow/review`.
Evidence SHA-256: `3a7ebe8c251b7d4a6bc1f3bea82e12b2ed19f8f25234d26f9824d0d7cbc8e65a`

I independently replayed 3,726 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `62557c9eb02c59ca338e8f980f277d7e5b0221a3f63bb34502d4ab37b1eec34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8c78546908ce2ed1a48c40ef1d9735ef4b5ab07b965b6b36a89ac0d910cbc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2171cbe4623d7c9a74eddf6f97e8eaf07614f40271735acfb6cf9057d297c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f899770798d849ec035c902eebe4cb684962a617456518b462af7126134cb9b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3092166559b2993ef96854828f7299d22c312e71876336a6d2fff09d13dfe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484812ae265e2c088c964ca4bb398df02f0e35d0d6288d3810652b59e31ede07`.
