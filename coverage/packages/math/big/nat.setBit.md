# Independent review of `math/big.nat.setBit`

**Verdict: FAITHFUL**

Reviewed author commit `29ed6ea` against pinned Go 1.27.0. Setting a high bit clears the new intermediate words. Clearing a bit beyond the source length still copies the source into the destination and can require allocation, but does not lengthen the source word window. The native overlay checks that an invalid bit panics without changing the backing. The corresponding theorem and scoped axiom audit passed.

Pinned Go and Lean agreed on 3,726 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Eight literal fixtures reject eleven incorrect state observations, including capacity decisions, exact backing, zero results, same-start views and panic. The native scope uses normalized sources up to four words and bounded shifts and bit indices. Shifted overlap, other native widths and resource-limit behavior remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-shift-grow/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-shift-grow/review`.
Evidence SHA-256: `d47057d87f7f01ec733d208721aef215994b72a87f3cd11cfbd83fc84c2b8d68`

I independently replayed 3,726 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `b400fa570238b8cca14a4c90900e7c837f31cc62aee0a91f92fd838210782432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8abdabc9ba1c8933a9670e5c0e212f1a8d86e1c7944378e51d3f895dba6f1156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `023741e1f26b95ea5c60bae2db6a87f8f7406a0ad3f2a494dfeff3d4cf06d97a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a800c591b5c26372b87d9b3f8f7bb5ac4851376eecf2ed9f629b7a3721be2701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30d1f992019a4d5b58183a0bef7f8b1c38f67d40ee9d9438ca373ca61d22c7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d4b0dccd49a2a7d7a3b574f00561f59c01d9e79ad9c884c145e040b0ab440d`.
