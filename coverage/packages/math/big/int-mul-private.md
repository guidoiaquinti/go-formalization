# Independent review of `math/big.Int.mul`

**Verdict: FAITHFUL**

Distinct negative and positive operands yield a negative result. Squaring a negative operand in its own receiver clears the sign while retaining the expected storage, and zero multiplication also clears the sign. Suppressing the product sign changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,535 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all three registered properties. Five independently derived literals matched native Go and Lean. The restored executable passed after the injected faults.

Scope is canonical ordinary integer magnitudes and the recorded alias and stack profiles. The alternate 32-bit low-word layout was checked in Lean. Shifted overlap, stack scratch and direct native 32-bit execution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-mul-low/review
```
Evidence SHA-256: `a1a96b9f3177c7e21308267e44e4777f973ac98dc113d60dbddb4b8f073c2b98`

I independently replayed 1,535 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `76d4f09a6d0fb0b25f64955f8fe72721abb5d82b1b51e35d57a9358d0a7f9507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc55fc47fdd2d89c8fcc1c781ddf6f67af1aa846cbb3c124a52b1c3f7ea8dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc81ad4d5b1228af72711c9d47e0e3e5ef8751e5ef9838698adc3401ae1d6a52`.
