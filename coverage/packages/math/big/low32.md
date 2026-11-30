# Independent review of `math/big.low32`

**Verdict: FAITHFUL**

A multiword example has low 32 bits 0x89abcdef and nonzero higher bits. Looking at the high end of the word list instead changes one fixture in each modeled word layout.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,535 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all three registered properties. Five independently derived literals matched native Go and Lean. The restored executable passed after the injected faults.

Scope is canonical ordinary integer magnitudes and the recorded alias and stack profiles. The alternate 32-bit low-word layout was checked in Lean. Shifted overlap, stack scratch and direct native 32-bit execution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-mul-low/review
```
Evidence SHA-256: `cd273bf39a3fb12ebcd0fb58fc2d718d0a7a6bac729628871d60918921fbedc7`

I independently replayed 1,535 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `47f52226c8ccc7d58339d7d3eb20b2073267bba68a9b7723d55616b116a5c8ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462d3da666ed897b35fcdd88363e692145b15b3dd2d704747c9f9b59cd300bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f215fb6bf6527319874dd6712d98966ac3bef650a9ea281f81c54cf11386a84`.
