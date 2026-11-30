# Independent review of `math/big.low64`

**Verdict: FAITHFUL**

A magnitude with a nonzero word above the low 64 bits retains 0x0123456789abcdef. Limiting to 32 bits changes one fixture in each modeled word layout.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,535 fixed and 60,000 generated cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all three registered properties. Five independently derived literals matched native Go and Lean. The restored executable passed after the injected faults.

Scope is canonical ordinary integer magnitudes and the recorded alias and stack profiles. The alternate 32-bit low-word layout was checked in Lean. Shifted overlap, stack scratch and direct native 32-bit execution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-mul-low/review
```
Evidence SHA-256: `f8dea027e751ebd8d16b2508f05ea801dc07a3e8bd0668e73882e2fee9c6c1f8`

I independently replayed 1,535 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `34f55fd38d65689ff59017851ebc65c0a02276a11da3aedf9753e61e63cfd945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3534e8def3fff1c3c0e3c483a03386c6376dbda9e4dfe4e58aacb2e7b16774b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f363a88393063da90755f88efc1384a2df83a1d3d90c699d67785c81d7d91c`.
